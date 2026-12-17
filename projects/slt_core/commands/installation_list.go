/*******************************************************************************
 * @file
 * @brief Catalog ordering, availability, and installation location confirmation.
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
	"slt/slt_libs/logger"
	"slt/slt_libs/settings"
)

// InstallationList returns the installation catalog with the active entry
// first. It reads a valid catalog without the Core lock; a pending migration or
// repair is persisted only after obtaining the global Core lock.
func (context *Core) InstallationList() (metadata.InstallationList, error) {
	globalSltDir := context.util.GlobalSltDir()
	api := installations.NewInstallationsAPI(globalSltDir)
	catalog, needsPersistence, err := api.PrepareLoadOrMigrate(globalSltDir)
	if err != nil {
		return metadata.InstallationList{}, err
	}
	if needsPersistence {
		unlock, err := context.lockCoreFn()
		if err != nil {
			return metadata.InstallationList{}, err
		}

		catalog, err = api.LoadOrMigrate(globalSltDir)
		unlock()
		if err != nil {
			return metadata.InstallationList{}, err
		}
	}
	result, err := installationListFromCatalog(catalog)
	result, confirmedErr := applyInstallationLocationConfirmed(globalSltDir, result)
	return result, errors.Join(err, confirmedErr)
}

// applyInstallationLocationConfirmed copies the persisted prompt flag onto a
// catalog listing. A missing installations section leaves the flag false.
func applyInstallationLocationConfirmed(globalSltDir string, result metadata.InstallationList) (metadata.InstallationList, error) {
	section, defined, err := settings.InspectInstallations(globalSltDir)
	if err != nil || !defined {
		return result, err
	}
	result.LocationConfirmed = section.LocationConfirmed
	return result, nil
}

// InstallationConfirmLocation records acceptance of the current active
// installation. The global Core lock is held while the catalog is read and
// the flag is written. A different path, a missing active directory, or a
// lock failure leaves the flag unset and does not change the catalog.
func (context *Core) InstallationConfirmLocation(path string) (metadata.InstallationList, error) {
	globalSltDir := context.util.GlobalSltDir()
	api := installations.NewInstallationsAPI(globalSltDir)
	if _, err := api.NormalizeSetInput(path); err != nil {
		return metadata.InstallationList{}, &InstallationValidationError{Err: fmt.Errorf("normalize installation confirm input: %w", err)}
	}

	unlock, err := context.lockCoreFn()
	if err != nil {
		return metadata.InstallationList{}, err
	}
	defer unlock()

	catalog, err := api.LoadOrMigrate(globalSltDir)
	if err != nil {
		return metadata.InstallationList{}, fmt.Errorf("load installations catalog: %w", err)
	}
	target, err := api.ResolveSet(catalog, path)
	if err != nil {
		return metadata.InstallationList{}, &InstallationValidationError{Err: fmt.Errorf("resolve installation confirm target: %w", err)}
	}
	if !installations.SamePath(target.Path, catalog.Active) {
		return metadata.InstallationList{}, &InstallationValidationError{Err: fmt.Errorf("installation %q is not the active installation", target.Path)}
	}
	missing, err := installationDirectoryMissing(target.Path)
	if err != nil {
		return metadata.InstallationList{}, err
	}
	if missing {
		return metadata.InstallationList{}, &InstallationValidationError{Err: fmt.Errorf("active installation %q is not present", target.Path)}
	}
	if err := settings.SetInstallationsLocationConfirmed(globalSltDir, true); err != nil {
		return metadata.InstallationList{}, fmt.Errorf("confirm installation location: %w", err)
	}
	logger.Log(
		"installation location confirmation: set location_confirmed=true after the active installation was confirmed; directory popup will be hidden; active=%q",
		catalog.Active,
	)

	result, err := installationListFromCatalog(catalog)
	result, confirmedErr := applyInstallationLocationConfirmed(globalSltDir, result)
	return result, errors.Join(err, confirmedErr)
}

// installationListFromCatalog preserves catalog creation order after moving
// the active entry to the front and marks entries whose directories are absent.
// Inspection failures retain every catalogued path and return an error; the
// affected rows have no count and are not asserted to be missing. Committed
// mutations can therefore report their actual catalog even with partial details.
func installationListFromCatalog(catalog installations.Catalog) (metadata.InstallationList, error) {
	result := metadata.InstallationList{Active: catalog.Active}
	var inspectionErrors []error
	appendEntry := func(path string) {
		entry := metadata.InstallationInfo{Path: path}
		missing, err := installationDirectoryMissing(path)
		if err != nil {
			inspectionErrors = append(inspectionErrors, err)
		} else {
			entry.Missing = missing
			entry.PackageCount = installationPackageCount(path, missing)
		}
		result.Installations = append(result.Installations, entry)
	}

	appendEntry(catalog.Active)
	for _, entry := range catalog.Entries {
		if installations.SamePath(entry.Path, catalog.Active) {
			continue
		}
		appendEntry(entry.Path)
	}
	return result, errors.Join(inspectionErrors...)
}

// installationPackageCount reads the target installation's persisted package
// records directly. It deliberately does not use Util.ReadLocals, which always
// resolves the active installation and performs active-local cleanup writes.
// Counts are best-effort so an unreadable or malformed local.json does not
// make an otherwise valid catalog entry unavailable to the UI.
func installationPackageCount(sltDir string, missing bool) *int {
	if missing {
		return nil
	}

	// Coordinate with Util.SaveLocals without following the active installation
	// or recreating a missing directory. Keep the lock file for other waiters.
	unlock, err := createLock(filepath.Join(sltDir, "local.lock"))
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(sltDir, "local.json"))
	// ReadFile has closed the handle: Windows replacement is safe once unlocked.
	// Parsing/counting below does not need to hold the writer's lock.
	unlock()
	if os.IsNotExist(err) {
		count := 0
		return &count
	}
	if err != nil {
		return nil
	}

	var packages []metadata.LocalPackage
	if err := json.Unmarshal(data, &packages); err != nil {
		return nil
	}

	count := 0
	for _, pkg := range packages {
		if pkg.Hidden || pkg.SubPackage || pkg.PackageType == "system" {
			continue
		}
		count++
	}
	return &count
}

// Listing inspection can be stubbed independently of catalog validation.
var statInstallationDirectory = os.Stat

// installationDirectoryMissing distinguishes a remembered missing directory
// from a filesystem error that must be returned to the caller. A non-directory
// path cannot be used as an installation and is therefore reported as missing.
func installationDirectoryMissing(path string) (bool, error) {
	info, err := statInstallationDirectory(path)
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("stat installation %q: %w", path, err)
	}
	return !info.IsDir(), nil
}
