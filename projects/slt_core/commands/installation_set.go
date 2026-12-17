/*******************************************************************************
 * @file
 * @brief Creation and selection of the active installation.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: LicenseRef-MSLA
 *
 * The licensor of this software is Silicon Laboratories Inc. Your use of this
 * software is governed by the terms of the Silicon Labs Master Software License
 * Agreement (MSLA) available at
 * www.silabs.com/about-us/legal/master-software-license-agreement
 * By installing, copying or otherwise using this software, you agree to the
 * terms of the MSLA.
 *
 ******************************************************************************/

//Package commands implementation
package commands

import (
	"errors"
	"fmt"
	"path/filepath"

	"slt/slt_core/metadata"
	"slt/slt_libs/installations"
	"slt/slt_libs/logger"
	"slt/slt_libs/settings"
)

// installationSetState is the locked state shared by InstallationSet helpers.
// Its catalog was loaded only after the global Core lock was acquired. The
// caller must release it exactly once.
type installationSetState struct {
	input           string
	installations   installations.InstallationsAPI
	catalog         installations.Catalog
	previousSltDir  string
	previousPkgs    []metadata.LocalPackage
	processState    targetProcessState
	target          installations.Target
	targetMissing   bool
	creation        installations.EmptyCreation
	needsProjection bool
	release         func()
}

// beginInstallationSet identifies the requested path without catalog access,
// then acquires the global Core lock before loading or repairing the current
// catalog. Callers retain the returned lock until the full operation completes.
func (context *Core) beginInstallationSet(input string) (*installationSetState, error) {
	globalSltDir := context.util.GlobalSltDir()
	installationsAPI := installations.NewInstallationsAPI(globalSltDir)
	normalizedInput, err := installationsAPI.NormalizeSetInput(input)
	if err != nil {
		return nil, &InstallationValidationError{Err: fmt.Errorf("normalize installation set input: %w", err)}
	}

	release, err := context.lockCoreFn()
	if err != nil {
		return nil, err
	}

	catalog, err := installationsAPI.LoadOrMigrate(globalSltDir)
	if err != nil {
		release()
		return nil, fmt.Errorf("load installations catalog: %w", err)
	}

	return &installationSetState{
		input:         normalizedInput,
		installations: installationsAPI,
		catalog:       catalog,
		release:       release,
	}, nil
}

// inspectInstallationSetPreviousActive captures the active installation being
// left and applies its process contract while beginInstallationSet's Core lock
// is still held. It performs no catalog or filesystem mutation. When stopping
// is not authorized, callers receive the target-specific conflict needed to
// prompt and retry.
func (context *Core) inspectInstallationSetPreviousActive(state *installationSetState, stopRunning bool) error {
	state.previousSltDir = state.catalog.Active
	previousPkgs, err := context.util.ReadLocals()
	if err != nil {
		return fmt.Errorf("read active installation local packages: %w", err)
	}
	state.previousPkgs = previousPkgs

	processState, err := context.inspectTargetProcesses(previousPkgs, state.previousSltDir)
	if err != nil {
		return fmt.Errorf("inspect active installation processes: %w", err)
	}
	state.processState = processState
	if len(processState.running) == 0 {
		return nil
	}
	if !stopRunning {
		return &InstallationProcessesRunningError{
			TargetSltDir: processState.targetSltDir,
			Running:      processState.running,
		}
	}
	if err := context.stopTargetProcesses(processState); err != nil {
		return fmt.Errorf("stop active installation processes: %w", err)
	}
	return nil
}

// resolveInstallationSetTarget determines the target without mutating the
// filesystem or catalog. This lets a healthy active-target request complete as
// a no-op before it reaches process handling.
func (context *Core) resolveInstallationSetTarget(state *installationSetState) error {
	target, err := state.installations.ResolveSet(state.catalog, state.input)
	if err != nil {
		return &InstallationValidationError{Err: fmt.Errorf("resolve installation set target: %w", err)}
	}
	state.target = target

	missing, err := installationDirectoryMissing(target.Path)
	if err != nil {
		return err
	}
	state.targetMissing = missing
	return nil
}

// createInstallationSetTarget creates a new target or repairs a remembered
// target that is missing from disk. It is called only after process handling.
func (context *Core) createInstallationSetTarget(state *installationSetState) error {
	if state.target.Existing && !state.targetMissing {
		return nil
	}
	creation, err := state.installations.CreateEmptyTracked(state.target.Path)
	if err != nil {
		return fmt.Errorf("create installation %q: %w", state.target.Path, err)
	}
	state.creation = creation
	state.needsProjection = creation.Created()
	return nil
}

// commitInstallationSetTarget atomically records the selected target as active.
// New targets are appended in creation order before the catalog is saved.
func (context *Core) commitInstallationSetTarget(state *installationSetState) error {
	if state.target.Path == "" {
		return fmt.Errorf("installation set target has not been resolved")
	}
	if installations.SamePath(state.catalog.Active, state.target.Path) {
		return nil
	}

	if !state.target.Existing {
		state.catalog.Entries = append(state.catalog.Entries, installations.Entry{Path: state.target.Path})
	}
	state.catalog.Active = state.target.Path
	if err := state.installations.Save(state.catalog); err != nil {
		saveErr := fmt.Errorf("save installations catalog: %w", err)
		if !state.target.Existing {
			if cleanupErr := state.installations.CleanupEmptyCreation(state.target.Path, state.creation); cleanupErr != nil {
				return errors.Join(saveErr, fmt.Errorf("remove uncommitted installation %q: %w", state.target.Path, cleanupErr))
			}
		}
		return saveErr
	}
	state.needsProjection = true
	return nil
}

// syncInstallationSetProjections refreshes discovery data after a committed
// active-installation change or local installation repair. The caller already
// holds the Core lock; neither projection acquires it again.
func (context *Core) syncInstallationSetProjections(state *installationSetState) error {
	if !state.needsProjection {
		return nil
	}
	if _, err := context.syncToolsInstallation(); err != nil {
		return fmt.Errorf("sync installation tools projection: %w", err)
	}
	if _, err := context.syncSDKsInstallation(); err != nil {
		return fmt.Errorf("sync installation SDK projection: %w", err)
	}
	return nil
}

// reconcileInstallationSetShortcuts updates OS shortcuts after an active
// installation change. A repair of the current active installation does not
// change selection, so it does not reconcile shortcuts.
func (context *Core) reconcileInstallationSetShortcuts(state *installationSetState) error {
	if installations.SamePath(state.previousSltDir, state.target.Path) {
		return nil
	}

	activePkgs, err := context.util.ReadLocals()
	if err != nil {
		return fmt.Errorf("read new active installation local packages: %w", err)
	}
	shortcutErr := context.shortcutsManager.ReconcileInstallationShortcuts(state.previousPkgs, activePkgs)
	if shortcutErr != nil {
		shortcutErr = fmt.Errorf("reconcile installation shortcuts: %w", shortcutErr)
	}
	assocErr := context.fileAssocReconcile(state.previousPkgs, activePkgs)
	if assocErr != nil {
		assocErr = fmt.Errorf("reconcile installation file associations: %w", assocErr)
	}
	return joinFirstOrBoth(shortcutErr, assocErr)
}

// InstallationSet selects an existing installation or creates and selects a
// new one. It preserves the committed catalog change when a later discovery
// projection fails, returning the committed state together with that partial
// failure.
func (context *Core) InstallationSet(path string, stopRunning bool) (metadata.InstallationList, error) {
	return context.installationSet(path, stopRunning, false)
}

// InstallationCreate shares set's process and commit flow, but rejects a
// registered destination rather than switching to it.
func (context *Core) InstallationCreate(path string, stopRunning bool) (metadata.InstallationList, error) {
	return context.installationSet(path, stopRunning, true)
}

func confirmSuccessfulInstallationSet(globalSltDir, operation string, result *metadata.InstallationList) error {
	if err := settings.SetInstallationsLocationConfirmed(globalSltDir, true); err != nil {
		return fmt.Errorf("confirm installation location: %w", err)
	}
	result.LocationConfirmed = true
	logger.Log(
		"installation location confirmation: set location_confirmed=true after successful installation %s; directory popup will be hidden; active=%q",
		operation,
		result.Active,
	)
	return nil
}

func (context *Core) installationSet(path string, stopRunning, createOnly bool) (metadata.InstallationList, error) {
	context.resetCancel()
	defer context.lockCleanUp()
	if createOnly && !filepath.IsAbs(path) {
		return metadata.InstallationList{}, &InstallationValidationError{Err: fmt.Errorf("enter an absolute installation path")}
	}

	state, err := context.beginInstallationSet(path)
	if err != nil {
		return metadata.InstallationList{}, err
	}
	defer state.release()

	if err := context.resolveInstallationSetTarget(state); err != nil {
		return metadata.InstallationList{}, err
	}
	if createOnly && state.target.Existing {
		return metadata.InstallationList{}, &InstallationValidationError{Err: fmt.Errorf("installation %q is already registered; select it from the list to activate it", state.target.Path)}
	}
	operation := "set"
	if createOnly {
		operation = "create"
	}
	if installations.SamePath(state.catalog.Active, state.target.Path) && !state.targetMissing {
		result, err := installationListFromCatalog(state.catalog)
		if err != nil {
			// No mutation occurred: do not return an active result that callers
			// would interpret as a committed partial failure.
			return metadata.InstallationList{}, err
		}
		result, err = applyInstallationLocationConfirmed(context.util.GlobalSltDir(), result)
		if err != nil {
			return metadata.InstallationList{}, err
		}
		if err := confirmSuccessfulInstallationSet(context.util.GlobalSltDir(), operation, &result); err != nil {
			return result, err
		}
		return result, nil
	}
	if err := context.inspectInstallationSetPreviousActive(state, stopRunning); err != nil {
		return metadata.InstallationList{}, err
	}
	if err := context.createInstallationSetTarget(state); err != nil {
		return metadata.InstallationList{}, err
	}
	if err := context.commitInstallationSetTarget(state); err != nil {
		return metadata.InstallationList{}, err
	}

	result, listErr := installationListFromCatalog(state.catalog)
	result, confirmedErr := applyInstallationLocationConfirmed(context.util.GlobalSltDir(), result)
	listErr = errors.Join(listErr, confirmedErr)
	if listErr != nil {
		listErr = fmt.Errorf("installation set completed with incomplete installation listing: %w", listErr)
	}
	// Listing is presentation work. Its failure must not skip the committed
	// installation's discovery and shortcut reconciliation.
	projectionErr := context.syncInstallationSetProjections(state)
	if projectionErr != nil {
		projectionErr = fmt.Errorf("installation set committed with incomplete discovery projection: %w", projectionErr)
	}
	var shortcutErr error
	if projectionErr == nil {
		shortcutErr = context.reconcileInstallationSetShortcuts(state)
		if shortcutErr != nil {
			shortcutErr = fmt.Errorf("installation set committed with incomplete shortcut reconciliation: %w", shortcutErr)
		}
	}
	joined := errors.Join(listErr, projectionErr, shortcutErr)
	if joined == nil {
		if err := confirmSuccessfulInstallationSet(context.util.GlobalSltDir(), operation, &result); err != nil {
			return result, err
		}
	}
	return result, joined
}
