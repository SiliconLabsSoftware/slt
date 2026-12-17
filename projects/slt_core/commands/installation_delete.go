/*******************************************************************************
 * @file
 * @brief Validation, deletion, and reconciliation of installation roots.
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
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"slt/slt_core/metadata"
	"slt/slt_libs/installations"
)

// installationDeleteState is the locked state shared by InstallationDelete
// helpers. Its catalog was loaded only after the global Core lock was acquired.
// The caller must release it exactly once.
type installationDeleteState struct {
	input                  string
	defaultSltDir          string
	installations          installations.InstallationsAPI
	catalog                installations.Catalog
	target                 installations.Target
	targetPkgs             []metadata.LocalPackage
	processState           targetProcessState
	remainingEntries       []installations.Entry
	nextActive             string
	activeChanged          bool
	recreateDefault        bool
	activeContentsReplaced bool
	release                func()
}

// beginInstallationDelete validates the complete delete input without catalog
// access, then acquires the global Core lock before loading the current
// catalog. Callers retain the returned lock until the full operation completes.
func (context *Core) beginInstallationDelete(input string) (*installationDeleteState, error) {
	globalSltDir := context.util.GlobalSltDir()
	installationsAPI := installations.NewInstallationsAPI(globalSltDir)
	normalizedInput, err := installationsAPI.NormalizeSetInput(input)
	if err != nil {
		return nil, &InstallationValidationError{Err: fmt.Errorf("normalize installation delete input: %w", err)}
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

	return &installationDeleteState{
		input:         normalizedInput,
		defaultSltDir: globalSltDir,
		installations: installationsAPI,
		catalog:       catalog,
		release:       release,
	}, nil
}

// resolveInstallationDeleteTarget requires the complete normalized input to
// identify an exact catalogued installation. It performs no mutation.
func (context *Core) resolveInstallationDeleteTarget(state *installationDeleteState) error {
	target, err := state.installations.ResolveDelete(state.catalog, state.input)
	if err != nil {
		return &InstallationValidationError{Err: fmt.Errorf("resolve installation delete target: %w", err)}
	}
	state.target = target
	return nil
}

// inspectInstallationDeleteTarget reads packages from the exact delete target
// and applies its target-process contract before any filesystem or catalog
// mutation. It deliberately does not use Util.ReadLocals, which follows the
// dynamically active installation and can therefore select the wrong target.
func (context *Core) inspectInstallationDeleteTarget(state *installationDeleteState, stopRunning bool) error {
	targetPkgs, err := readInstallationDeleteTargetLocals(state.target.Path)
	if err != nil {
		return fmt.Errorf("read installation delete target local packages: %w", err)
	}
	state.targetPkgs = targetPkgs

	processState, err := context.inspectTargetProcesses(targetPkgs, state.target.Path)
	if err != nil {
		return fmt.Errorf("inspect installation delete target processes: %w", err)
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
		return fmt.Errorf("stop installation delete target processes: %w", err)
	}
	return nil
}

// readInstallationDeleteTargetLocals reads an explicit target's local.json.
// Unlike Util.ReadLocals, it never follows active state or cleans up stale
// package rows, because the caller is about to decide how to delete this exact
// target. A missing local.json represents an empty or already-missing target.
func readInstallationDeleteTargetLocals(targetSltDir string) ([]metadata.LocalPackage, error) {
	filename := filepath.Join(targetSltDir, "local.json")
	data, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		return []metadata.LocalPackage{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", filename, err)
	}

	var pkgs []metadata.LocalPackage
	if err := json.Unmarshal(data, &pkgs); err != nil {
		return nil, fmt.Errorf("parse %q: %w", filename, err)
	}
	return filterMissingInstallationDeleteTargetPackages(pkgs)
}

// filterMissingInstallationDeleteTargetPackages ignores stale package and
// subpackage paths for process inspection without changing local.json. Missing
// paths cannot contain a running process; other filesystem errors remain
// failures so delete does not proceed when a present target cannot be checked.
func filterMissingInstallationDeleteTargetPackages(pkgs []metadata.LocalPackage) ([]metadata.LocalPackage, error) {
	filtered := make([]metadata.LocalPackage, 0, len(pkgs))
	pathMissing := func(path string) (bool, error) {
		if path == "" {
			return false, nil
		}
		_, err := os.Stat(path)
		if os.IsNotExist(err) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		return false, nil
	}

	for _, pkg := range pkgs {
		missing, err := pathMissing(pkg.Path)
		if err != nil {
			return nil, fmt.Errorf("inspect local package %q path %q: %w", pkg.Id, pkg.Path, err)
		}
		if missing {
			continue
		}
		if pkg.Content != "" && pkg.Path != "" {
			missing, err = pathMissing(filepath.Join(pkg.Path, pkg.Content))
			if err != nil {
				return nil, fmt.Errorf("inspect local package %q content: %w", pkg.Id, err)
			}
			if missing {
				continue
			}
		}

		pkg.Subpackages = append([]metadata.LocalSubPackage(nil), pkg.Subpackages...)
		for index := len(pkg.Subpackages) - 1; index >= 0; index-- {
			missing, err = pathMissing(pkg.Subpackages[index].Path)
			if err != nil {
				return nil, fmt.Errorf("inspect subpackage %q path %q: %w", pkg.Subpackages[index].Id, pkg.Subpackages[index].Path, err)
			}
			if missing {
				pkg.Subpackages = append(pkg.Subpackages[:index], pkg.Subpackages[index+1:]...)
			}
		}
		filtered = append(filtered, pkg)
	}
	return filtered, nil
}

// planInstallationDelete determines the post-delete catalog state without
// mutating the filesystem or persisted catalog. An active deletion selects the
// oldest remaining entry; deleting the final entry recreates the default
// installation, even when that retains the same active path.
func (context *Core) planInstallationDelete(state *installationDeleteState) error {
	if state.target.Path == "" {
		return fmt.Errorf("installation delete target has not been resolved")
	}

	remaining := make([]installations.Entry, 0, len(state.catalog.Entries))
	found := false
	for _, entry := range state.catalog.Entries {
		if installations.SamePath(entry.Path, state.target.Path) {
			found = true
			continue
		}
		remaining = append(remaining, entry)
	}
	if !found {
		return fmt.Errorf("installation delete target %q is not in the catalog", state.target.Path)
	}
	state.remainingEntries = remaining

	if !installations.SamePath(state.catalog.Active, state.target.Path) {
		state.nextActive = state.catalog.Active
		return nil
	}
	if len(remaining) > 0 {
		state.nextActive = remaining[0].Path
		state.activeChanged = true
		return nil
	}

	state.nextActive = state.defaultSltDir
	state.recreateDefault = true
	state.activeChanged = !installations.SamePath(state.catalog.Active, state.nextActive)
	state.activeContentsReplaced = !state.activeChanged
	return nil
}

// deleteInstallationDeleteTarget removes the target's installation-dependent
// filesystem content before the catalog is changed. DeleteContent preserves
// global control state for the default installation and removes a non-default
// installation tree completely.
func (context *Core) deleteInstallationDeleteTarget(state *installationDeleteState) error {
	if state.target.Path == "" {
		return fmt.Errorf("installation delete target has not been resolved")
	}
	if err := state.installations.DeleteContent(state.target.Path, state.defaultSltDir); err != nil {
		return fmt.Errorf("delete installation %q content: %w", state.target.Path, err)
	}
	return nil
}

// commitInstallationDelete records the already-deleted target's replacement
// catalog atomically. When deleting the final entry, it first recreates the
// default installation so the persisted catalog always has one active entry.
// A save failure intentionally leaves the pre-delete catalog persisted, with
// its deleted target remembered as missing for a later retry.
func (context *Core) commitInstallationDelete(state *installationDeleteState) error {
	if state.target.Path == "" {
		return fmt.Errorf("installation delete target has not been resolved")
	}
	if state.nextActive == "" {
		return fmt.Errorf("installation delete has not been planned")
	}

	entries := append([]installations.Entry(nil), state.remainingEntries...)
	if state.recreateDefault {
		if err := state.installations.CreateEmpty(state.defaultSltDir); err != nil {
			return fmt.Errorf("recreate default installation %q: %w", state.defaultSltDir, err)
		}
		entries = append(entries, installations.Entry{Path: state.defaultSltDir})
	}

	state.catalog.Entries = entries
	state.catalog.Active = state.nextActive
	if err := state.installations.Save(state.catalog); err != nil {
		return fmt.Errorf("save installations catalog: %w", err)
	}
	return nil
}

// syncInstallationDeleteProjections refreshes shared discovery after an active
// selection change or after recreating the retained default installation. The
// caller already holds the Core lock; neither projection acquires it again.
func (context *Core) syncInstallationDeleteProjections(state *installationDeleteState) error {
	if !state.activeChanged && !state.activeContentsReplaced {
		return nil
	}
	if _, err := context.syncToolsInstallation(state.target.Path); err != nil {
		return fmt.Errorf("sync installation tools projection: %w", err)
	}
	if _, err := context.syncSDKsInstallation(); err != nil {
		return fmt.Errorf("sync installation SDK projection: %w", err)
	}
	return nil
}

// reconcileInstallationDeleteShortcuts updates OS shortcuts after deleting the
// active installation or recreating the retained default installation. A
// non-active deletion leaves the selected installation unchanged.
func (context *Core) reconcileInstallationDeleteShortcuts(state *installationDeleteState) error {
	if !state.activeChanged && !state.activeContentsReplaced {
		return nil
	}

	activePkgs, err := context.util.ReadLocals()
	if err != nil {
		return fmt.Errorf("read new active installation local packages: %w", err)
	}
	shortcutErr := context.shortcutsManager.ReconcileInstallationShortcuts(state.targetPkgs, activePkgs)
	if shortcutErr != nil {
		shortcutErr = fmt.Errorf("reconcile installation shortcuts: %w", shortcutErr)
	}
	assocErr := context.fileAssocReconcile(state.targetPkgs, activePkgs)
	if assocErr != nil {
		assocErr = fmt.Errorf("reconcile installation file associations: %w", assocErr)
	}
	return joinFirstOrBoth(shortcutErr, assocErr)
}

// InstallationDelete removes an exact catalogued installation. It retains a
// committed catalog change when a later discovery projection fails, returning
// the committed state together with that partial failure.
func (context *Core) InstallationDelete(path string, stopRunning bool) (metadata.InstallationList, error) {
	context.resetCancel()
	defer context.lockCleanUp()

	state, err := context.beginInstallationDelete(path)
	if err != nil {
		return metadata.InstallationList{}, err
	}
	defer state.release()

	if err := context.resolveInstallationDeleteTarget(state); err != nil {
		return metadata.InstallationList{}, err
	}
	if err := context.inspectInstallationDeleteTarget(state, stopRunning); err != nil {
		return metadata.InstallationList{}, err
	}
	if err := context.planInstallationDelete(state); err != nil {
		return metadata.InstallationList{}, err
	}
	if err := context.deleteInstallationDeleteTarget(state); err != nil {
		return metadata.InstallationList{}, err
	}
	if err := context.commitInstallationDelete(state); err != nil {
		return metadata.InstallationList{}, err
	}

	result, listErr := installationListFromCatalog(state.catalog)
	result, confirmedErr := applyInstallationLocationConfirmed(context.util.GlobalSltDir(), result)
	listErr = errors.Join(listErr, confirmedErr)
	if listErr != nil {
		listErr = fmt.Errorf("installation delete completed with incomplete installation listing: %w", listErr)
	}
	projectionErr := context.syncInstallationDeleteProjections(state)
	if projectionErr != nil {
		projectionErr = fmt.Errorf("installation delete committed with incomplete discovery projection: %w", projectionErr)
	}
	shortcutErr := error(nil)
	if projectionErr == nil {
		shortcutErr = context.reconcileInstallationDeleteShortcuts(state)
		if shortcutErr != nil {
			shortcutErr = fmt.Errorf("installation delete committed with incomplete shortcut reconciliation: %w", shortcutErr)
		}
	}
	if listErr != nil || projectionErr != nil || shortcutErr != nil {
		return result, errors.Join(listErr, projectionErr, shortcutErr)
	}
	return result, nil
}
