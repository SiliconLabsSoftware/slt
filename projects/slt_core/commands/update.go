/*******************************************************************************
 * @file
 * @brief Package and recipe updates with lockfile backup and restoration.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	//"sync"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
)

// Update API implementation
func (context *Core) Update(args Args) ([]metadata.UpdatePkg, error) {
	ids := []string{}
	var list = false
	var all = false
	var path = ""
	var noCleanup = false

	if _, ok := args["ids"]; ok {
		ids = args["ids"].([]string)
	}
	if _, ok := args["list"]; ok {
		list = args["list"].(bool)
	}
	if _, ok := args["all"]; ok {
		all = args["all"].(bool)
	}
	if _, ok := args["path"]; ok {
		path = args["path"].(string)
	}
	if _, ok := args["noCleanup"]; ok {
		noCleanup = args["noCleanup"].(bool)
	}

	if len(ids) > 0 && path != "" {
		return nil, fmt.Errorf("wrong arguments: both id(s) and path cannot be used together")
	}
	if len(ids) > 0 {
		ids = removeDuplicateStr(ids)
	}

	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return nil, err
	}
	defer unlockFn()

	// MCUDT-36750 passthrus to engine
	engineOptions, err := createEngineOptions(args)
	if err != nil {
		return nil, err
	}

	if list {
		return context.listUpdatable(ids, path)
	} else {
		skipRunningCheck, err := extractOption(args, metadata.ArgSkipRunningCheck, false)
		if err != nil {
			return nil, wrongTypeWarning(args[metadata.ArgSkipRunningCheck], skipRunningCheck, metadata.ArgSkipRunningCheck)
		}
		if !skipRunningCheck {
			if err := checkRunningBeforeUpdate(context.Running, args); err != nil {
				return nil, err
			}
		}

		if all {
			return context.doUpdate(nil, "", noCleanup, engineOptions)
		} else if len(ids) > 0 || path != "" {
			return context.doUpdate(ids, path, noCleanup, engineOptions)
		}
	}

	return nil, nil
}

// UpdateRecipe implements early gates (version >= 1; empty stream
// rejected on read), lint the recipe (always; forward force), back up the sibling
// lock to <.lock>.bak (if present), then install from the recipe so dependencies
// re-resolve without lock-pinned install  On install success, remove the
// .bak; on install failure or cancel, restore the lock from .bak. When
// release-stream is non-empty, pass it to Conan dependencies + install via
// relstream. Lint failure stops before any lock backup.
func (context *Core) UpdateRecipe(args Args) (string, error) {
	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}
	if fileName == "" {
		return "", fmt.Errorf("recipe file path is required")
	}

	fileName, err = context.util.NormalizeLockRecipePath(fileName)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(filepath.Ext(fileName), ".lock") {
		return "", fmt.Errorf("recipe update does not accept a .lock file: %s", fileName)
	}
	if !context.util.FileExists(fileName) {
		return "", fmt.Errorf("recipe file does not exist: %s", fileName)
	}

	isJSON, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgJsonOutput], isJSON, metadata.ArgJsonOutput)
	}

	force, err := extractOption(args, metadata.ArgForce, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgForce], force, metadata.ArgForce)
	}

	engineOptions, err := createEngineOptions(args)
	if err != nil {
		return "", err
	}

	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	// Early gates before lint / lock backup: version >= 1; present-but-empty stream fails in ReadRecipeFile.
	recipe, err := context.ReadRecipeFile(fileName)
	if err != nil {
		return "", err
	}
	if err := validateRecipeEarlyGates(recipe, RecipeGateUpdate); err != nil {
		return "", err
	}

	lintReport, lintErr := context.PkgLint(Args{
		metadata.ArgFileName:   fileName,
		metadata.ArgForce:      force,
		metadata.ArgJsonOutput: isJSON,
	})
	if lintErr != nil {
		return formatUpdateLintBlock(lintReport), lintErr
	}
	emitUpdateLintReport(context, lintReport)

	return context.backupSiblingLockAndInstall(fileName, recipe, isJSON, &engineOptions)
}

const lockBackupSuffix = ".bak"

// backupSiblingLockAndInstall backs up the sibling lock (if present), sets relstream
// for update/pkg-add install, then installRecipe. Success deletes .bak; failure/cancel restores.
// Caller must already hold the core lock.
func (context *Core) backupSiblingLockAndInstall(fileName string, recipe *metadata.Recipe, isJSON bool, engineOptions *enginesapi.EngineOptions) (string, error) {
	lockFile := context.util.DeriveLockFilePath(fileName)
	lockBak := lockFile + lockBackupSuffix
	didBackup := false
	if lockFile != fileName && context.util.FileExists(lockFile) {
		if context.util.FileExists(lockBak) {
			if err := context.system.OSRemove(lockBak); err != nil {
				return "", fmt.Errorf("failed to remove existing lock backup %s: %w", lockBak, err)
			}
		}
		context.progressInfo.ReportProgess(fmt.Sprintf("Backing up lock file: %s -> %s", lockFile, lockBak))
		if err := context.system.OSRename(lockFile, lockBak); err != nil {
			return "", fmt.Errorf("failed to back up lock file %s: %w", lockFile, err)
		}
		didBackup = true
	}

	// Call installRecipe directly (already holding core.lock) to avoid double-lock via Install.
	res, installErr := context.installRecipe(fileName, false, isJSON, engineOptions)
	if didBackup {
		if installErr != nil {
			if restoreErr := context.restoreLockFromBackup(lockFile, lockBak); restoreErr != nil {
				return res, fmt.Errorf("%w; %v", installErr, restoreErr)
			}
		} else if err := context.system.OSRemove(lockBak); err != nil {
			return res, fmt.Errorf("install succeeded but failed to remove lock backup %s: %w", lockBak, err)
		}
	}
	return res, installErr
}

// restoreLockFromBackup removes any new sibling lock (partial install) and renames
// lockBak back to lockFile.
func (context *Core) restoreLockFromBackup(lockFile, lockBak string) error {
	context.progressInfo.ReportProgess(fmt.Sprintf("Restoring lock file: %s <- %s", lockFile, lockBak))
	if context.util.FileExists(lockFile) {
		if err := context.system.OSRemove(lockFile); err != nil {
			return fmt.Errorf("failed to remove lock file %s before restore: %w", lockFile, err)
		}
	}
	if err := context.system.OSRename(lockBak, lockFile); err != nil {
		return fmt.Errorf("failed to restore lock file from %s: %w", lockBak, err)
	}
	return nil
}

func checkRunningBeforeUpdate(runningFunc func(args Args) ([]metadata.RunningPackage, error), args Args) error {
	running, err := runningFunc(args)
	if err != nil {
		logger.LogError("Warning: encountered error(s) while looking for running processes: %v", err)
	}

	if len(running) > 0 {
		return fmt.Errorf("cannot update package(s) as they are currently in use:\n%s", metadata.FormatRunningPackagesForDisplay(running))
	}

	return nil
}

// localPkgsAll must be sorted by id
// picks the latest versuion for eeach item from localPkgsAll
func pickLatestVersion(localPkgsAll []metadata.LocalPackage) ([]metadata.LocalPackage, error) {
	localPkgs := []metadata.LocalPackage{}
	var curPkg *metadata.LocalPackage
	length := len(localPkgsAll)
	for i := 0; i < length; i++ {
		if localPkgsAll[i].PackageType == metadata.PackageTypeSystem {
			continue
		}
		curPkg = nil
		for i != length-1 && localPkgsAll[i].Id == localPkgsAll[i+1].Id {
			firstVer, err := metadata.PkgSemVer(localPkgsAll[i].Version, localPkgsAll[i].InstallerType)
			if err != nil {
				return nil, fmt.Errorf("error getting version for %s, version: %s; %w", localPkgsAll[i].Id, localPkgsAll[i].Version, err)
			}
			secondVer, err := metadata.PkgSemVer(localPkgsAll[i+1].Version, localPkgsAll[i+1].InstallerType)
			if err != nil {
				return nil, fmt.Errorf("error getting version for %s, version: %s; %w", localPkgsAll[i+1].Id, localPkgsAll[i+1].Version, err)
			}
			if firstVer.Compare(secondVer) > 0 {
				curPkg = &localPkgsAll[i]
			} else {
				curPkg = &localPkgsAll[i+1]
			}
			i++
		}
		if curPkg != nil {
			localPkgs = append(localPkgs, *curPkg)
			curPkg = nil
		} else {
			localPkgs = append(localPkgs, localPkgsAll[i])
		}
	}
	return localPkgs, nil
}

func (context *Core) listUpdatable(ids []string, path string) ([]metadata.UpdatePkg, error) {
	localPkgs := []metadata.LocalPackage{}
	var manifest []metadata.Package
	var errManifest error

	var wgManifest sync.WaitGroup
	wgManifest.Add(1)
	defer wgManifest.Wait() // Guarantees the goroutine is joined on every (including early-return) path.
	go func() {
		defer wgManifest.Done()
		manifest, errManifest = context.readManifest(nil, "")
	}()

	//read installed pkgs; shall be already sorted by id
	localPkgsAll, err := context.util.ReadLocals()
	if err != nil {
		wgManifest.Wait()
		return nil, fmt.Errorf("update cmd: error reading local packages info: %w", err)
	}

	wgManifest.Wait()
	if errManifest != nil {
		return nil, fmt.Errorf("update cmd: error reading manifest: %w", errManifest)
	}
	context.manifest = manifest

	updateNeeded := false
	for idx := range localPkgsAll {
		if localPkgsAll[idx].CompatibleVersion == "" {
			searchVersion := ">" + localPkgsAll[idx].Version
			mPkg, err := metadata.SearchManifestPackage(manifest, localPkgsAll[idx].Id, searchVersion, false)
			if err == nil {
				if mPkg.CompatibleVersion == "" {
					localPkgsAll[idx].CompatibleVersion = metadata.AnyCompatibleVersion
				} else {
					localPkgsAll[idx].CompatibleVersion = mPkg.CompatibleVersion
				}
				updateNeeded = true
			}
		}
	}
	if updateNeeded {
		//CompatibleVersion was added recently - some of previous pkgs may not have it, so save it
		if err := context.util.SaveLocals(localPkgsAll); err != nil {
			return nil, fmt.Errorf("updated cmd: error saving locals: %v", err)
		}
	}
	if path != "" {
		//if path specified - use it
		if context.system.OSIsNotExist(path) {
			return nil, fmt.Errorf("path %s does not exist", path)
		}
		idx := slices.IndexFunc(localPkgsAll, func(p metadata.LocalPackage) bool {
			return p.Path == path
		})
		if idx == -1 {
			return nil, fmt.Errorf("no pacakges found at %s path", path)
		}
		localPkgs = append(localPkgs, localPkgsAll[idx])
	} else {
		//pick latest version for each installed pkg
		if localPkgsAll, err = pickLatestVersion(localPkgsAll); err != nil {
			return nil, err
		}
		if len(ids) > 0 {
			for _, id := range ids {
				idx := slices.IndexFunc(localPkgsAll, func(p metadata.LocalPackage) bool {
					return p.Id == id
				})
				if idx != -1 {
					localPkgs = append(localPkgs, localPkgsAll[idx])
				}
			}
		} else {
			localPkgs = append(localPkgs, localPkgsAll...)
		}
	}

	updatePkgs, err := prepareUpdateablePkgs(localPkgs, manifest, len(ids) > 0)
	if err != nil {
		return nil, err
	}

	return updatePkgs, nil
}

const ERR_MSG_SYSTEM_PACKAGE_UPDATE_FAILED = "Unable to update system package '%s' directly. Use command 'slt update --self' to update it."

/*
Prepare the list of packages that need to be updated.

@param localPkgs - the list of local packages
@param manifest - the manifest of packages
@param sltVersion - the version of SLT; used to determine if system packages should be updated
@return on success, the list of packages that need to be updated and nil for the error;
on failure, nil for the list of packages and the error if any
*/
func prepareUpdateablePkgs(localPkgs []metadata.LocalPackage, manifest []metadata.Package, failOnSystemPkg bool) ([]metadata.UpdatePkg, error) {
	var latestIndex int
	updatePkgs := []metadata.UpdatePkg{}
	for i, localPkg := range localPkgs {
		latestIndex = -1
		isSystemLocalPkg := localPkg.PackageType == metadata.PackageTypeSystem
		if isSystemLocalPkg && !failOnSystemPkg {
			continue
		}
		manifestPkgs, err := metadata.SearchManifestPackages(manifest, localPkg.Id)
		if err == nil {
			curVer, err := metadata.PkgSemVer(localPkg.Version, localPkg.InstallerType)
			if err != nil {
				return nil, fmt.Errorf("pkg %s: error converting version %s: %v", localPkg.Id, localPkg.Version, err)
			}
			localVer := curVer
			for j, manifestPkg := range manifestPkgs {
				manifestVer, err := metadata.PkgSemVer(manifestPkg.Version, manifestPkg.InstallerType)
				if err != nil {
					return nil, fmt.Errorf("pkg %s: error converting version %s: %v", manifestPkg.Id, manifestPkg.Version, err)
				}
				// do not allow updates of system packages directly
				isSystemManifestPkg := manifestPkg.PackageType == metadata.PackageTypeSystem
				if isSystemLocalPkg || isSystemManifestPkg {
					if !failOnSystemPkg {
						continue
					}
					return nil, fmt.Errorf(ERR_MSG_SYSTEM_PACKAGE_UPDATE_FAILED, localPkgs[i].Id)
				}
				if manifestVer.Compare(curVer) > 0 && manifestPkg.IsCompatibleVersion(localVer) {
					curVer = manifestVer
					latestIndex = j
				}
			}
			if latestIndex != -1 {
				updatePkgs = append(updatePkgs, metadata.UpdatePkg{
					OriginalPkg: &localPkgs[i],
					UpdatedPkg:  manifestPkgs[latestIndex].ConvertToLocalPackage(),
				})
			}
		}
	}
	return updatePkgs, nil
}

func filterUpdateablePkgs(updatePkgs []metadata.UpdatePkg) []metadata.UpdatePkg {
	//one more check for the updatePkgs before sending them
	//check if there is no case when this slice contains the update for both parent pkg and its child packages
	//if such found - child pkgs shall be removed from this slice
	ret := updatePkgs

	// Create a map of subpackage IDs that belong to parent packages in the update list
	subPackageRefs := make(map[string]bool)
	for _, updatePkg := range updatePkgs {
		if updatePkg.OriginalPkg != nil && len(updatePkg.OriginalPkg.Subpackages) > 0 {
			for _, subPkg := range updatePkg.OriginalPkg.Subpackages {
				subPackageRefs[fmt.Sprintf("%s/%s", subPkg.Id, subPkg.Version)] = true
			}
		}
	}

	// Remove subpackages from updatePkgs list if they are already covered by their parent package
	if len(subPackageRefs) > 0 {
		filteredUpdatePkgs := []metadata.UpdatePkg{}
		for _, updatePkg := range updatePkgs {
			if updatePkg.OriginalPkg != nil {
				if len(updatePkg.OriginalPkg.Subpackages) == 0 {
					// If this package is a subpackage of another package in the list, skip it
					if _, isSubPackage := subPackageRefs[fmt.Sprintf("%s/%s", updatePkg.OriginalPkg.Id, updatePkg.OriginalPkg.Version)]; !isSubPackage {
						filteredUpdatePkgs = append(filteredUpdatePkgs, updatePkg)
					}
				} else {
					filteredUpdatePkgs = append(filteredUpdatePkgs, updatePkg)
				}
			}
		}
		ret = filteredUpdatePkgs
	}
	return ret
}

/*
Separate update candidates into editable packages (skipped from uninstall)
and non-editable packages (sent through the normal uninstall path). SDK
packages and packages with an empty PackageType are excluded from both groups
because they are never uninstalled during update.

@param pkgsToUpdate - the full list of packages identified for update
@return skippedEditablePkgIds - id/version strings of editable packages that
were excluded from uninstall; nonEditableRefs - id/version ref strings of
non-editable packages eligible for uninstall
*/
func separateEditablePackagesForUpdate(pkgsToUpdate []metadata.UpdatePkg) (skippedEditablePkgIds []string, nonEditableRefs []string) {
	for _, pkg := range pkgsToUpdate {
		if pkg.OriginalPkg.PackageType == metadata.PackageTypeSdk || pkg.OriginalPkg.PackageType == "" {
			continue
		}
		if pkg.OriginalPkg.Editable {
			skippedEditablePkgIds = append(skippedEditablePkgIds, pkg.OriginalPkg.IdVersion())
		} else {
			nonEditableRefs = append(nonEditableRefs, fmt.Sprintf("%s/%s", pkg.OriginalPkg.Id, pkg.OriginalPkg.Version))
		}
	}
	return
}

func (context *Core) doUpdate(ids []string, path string, noCleanup bool, engineOptions enginesapi.EngineOptions) ([]metadata.UpdatePkg, error) {
	pkgsToUpdate, err := context.listUpdatable(ids, path)
	if err != nil {
		return nil, err
	}
	if len(pkgsToUpdate) == 0 {
		return nil, nil
	}
	pkgsToUpdate = filterUpdateablePkgs(pkgsToUpdate)

	pkgsByEngineMap, err := pkgsToEngines(pkgsToUpdate)
	if err != nil {
		return nil, err
	}

	context.progressInfo.ReportProgess("Building dependencies...")
	enginesDepsMap, err := context.splitIntoDependentRefsFn(&installParams{
		pkgsByEngine:                  pkgsByEngineMap,
		manifest:                      context.manifest,
		remoteFilesByEngine:           context.remoteFilesByEngine(pkgsByEngineMap),
		restrictedRemoteFilesByEngine: context.restrictedRemoteFilesByEngine(pkgsByEngineMap),
		userRecipe:                    nil,
		noLock:                        true,
		fileNameRecipe:                "",
		isJSON:                        true,
		force:                         false,
	})
	if err != nil {
		return nil, fmt.Errorf("could not compute dependencies: %v", err)
	}

	var updateErrors strings.Builder

	if !noCleanup {
		skippedEditablePkgIds, nonEditableRefs := separateEditablePackagesForUpdate(pkgsToUpdate)

		if len(skippedEditablePkgIds) > 0 {
			logger.Log("Update::core:: skipping uninstall for editable packages (use 'editable remove' command to remove them): %v", skippedEditablePkgIds)
			context.progressInfo.ReportProgess(fmt.Sprintf("Skipping uninstall for %d editable package(s)", len(skippedEditablePkgIds)))
		}

		if _, err = context.doUninstallFn(uninstallParams{
			refs:          nonEditableRefs,
			isJSON:        false,
			includeDeps:   false,
			force:         true,
			engineOptions: engineOptions,
			isUpdate:      true,
		}); err != nil {
			updateErrors.WriteString(err.Error() + "\n")
		}
	}

	installedPkgs := []metadata.LocalPackage{}
	jsonStr, errInstall := context.doInstallFn(&installParams{
		pkgsByEngine:                  pkgsByEngineMap,
		enginesDepsMap:                enginesDepsMap,
		manifest:                      context.manifest,
		remoteFilesByEngine:           context.remoteFilesByEngine(pkgsByEngineMap),
		restrictedRemoteFilesByEngine: context.restrictedRemoteFilesByEngine(pkgsByEngineMap),
		userRecipe:                    nil,
		noLock:                        true,
		fileNameRecipe:                "",
		isJSON:                        true,
		force:                         false,
		resolveRestrictedURL:          makeRestrictedURLResolver(),
	})
	if errInstall != nil {
		updateErrors.WriteString(errInstall.Error())
	}
	if jsonStr != "" {
		if err := json.Unmarshal([]byte(jsonStr), &installedPkgs); err != nil {
			return nil, fmt.Errorf("update cmd: error during update, JSON parsing: %v", err)
		}
	}

	ret := []metadata.UpdatePkg{}
	for i := range pkgsToUpdate {
		if pkgsToUpdate[i].UpdatedPkg != nil {
			idx := slices.IndexFunc(installedPkgs, func(p metadata.LocalPackage) bool {
				return p.Id == pkgsToUpdate[i].UpdatedPkg.Id
			})
			if idx != -1 {
				ret = append(ret, metadata.UpdatePkg{
					OriginalPkg: pkgsToUpdate[i].OriginalPkg,
					UpdatedPkg:  installedPkgs[idx].Copy(),
				})
				if len(installedPkgs) == 1 {
					installedPkgs = []metadata.LocalPackage{}
				} else {
					installedPkgs = append(installedPkgs[:idx], installedPkgs[idx+1:]...)
				}
			} else {
				updateErrors.WriteString(fmt.Sprintf("no updates found for %s\n", pkgsToUpdate[i].OriginalPkg.Id))
			}
		}
	}
	if len(installedPkgs) > 0 {
		for i := range installedPkgs {
			ret = append(ret, metadata.UpdatePkg{UpdatedPkg: &installedPkgs[i]})
		}
	}
	if updateErrors.Len() > 0 {
		return ret, fmt.Errorf("%s", updateErrors.String())
	}
	return ret, nil
}

func pkgsToEngines(pkgsToUpdate []metadata.UpdatePkg) (pkgsByEngineMap, error) {
	var pkgsByEngine = make(pkgsByEngineMap)
	for _, pkgsToUpdate := range pkgsToUpdate {
		if pkgsToUpdate.UpdatedPkg != nil {
			addIdToMap(pkgsByEngine, &metadata.RecipePackage{
				Id:            pkgsToUpdate.UpdatedPkg.Id,
				Version:       pkgsToUpdate.UpdatedPkg.Version,
				InstallerType: pkgsToUpdate.UpdatedPkg.InstallerType,
				PackageType:   pkgsToUpdate.UpdatedPkg.PackageType,
				Reference:     pkgsToUpdate.UpdatedPkg.Reference,
			})
		}
	}
	return pkgsByEngine, nil
}

func removeDuplicateStr(strSlice []string) []string {
	allKeys := make(map[string]bool)
	list := []string{}
	for _, item := range strSlice {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}

// setReleaseStreamInEngineOptions sets conan_engine ${relstream} when the recipe has a
// non-empty release-stream. No-op when stream is absent or whitespace-only (legacy install).
func setReleaseStreamInEngineOptions(engineOptions *enginesapi.EngineOptions, recipe *metadata.Recipe) {
	if engineOptions == nil || recipe == nil {
		return
	}
	stream := strings.TrimSpace(recipe.ReleaseStream)
	if stream == "" {
		return
	}
	if engineOptions.Options == nil {
		engineOptions.Options = make(map[string]any)
	}
	engineOptions.Options[enginesapi.EngineOptionsReleaseStream] = stream
}

// emitReleaseStreamInstallInfo reports whether recipe release-stream is applied for this
// install via progressInfo (CLI prints when consumer is nil; UI/daemon receive the callback).
// No-op when stream is absent/empty. used=true → Using; used=false → Ignoring (legacy helper;
// sibling lock-install now uses used=true).
func (context *Core) emitReleaseStreamInstallInfo(used bool, recipe *metadata.Recipe) {
	if context == nil || context.progressInfo == nil || recipe == nil {
		return
	}
	stream := strings.TrimSpace(recipe.ReleaseStream)
	if stream == "" {
		return
	}
	if used {
		context.progressInfo.ReportProgess(fmt.Sprintf("Using release-stream: %s", stream))
		return
	}
	context.progressInfo.ReportProgess(fmt.Sprintf("Ignoring release-stream %q: sibling lock install uses lock-pinned refs", stream))
}

// emitUsingLockFile reports that a sibling/direct lock file is being used for install.
func (context *Core) emitUsingLockFile(lockFile string) {
	if context == nil || context.progressInfo == nil || lockFile == "" {
		return
	}
	context.progressInfo.ReportProgess(fmt.Sprintf("Using lock file: %s", lockFile))
}

// emitUpdateLintReport prints lint output that did not fail the command (e.g. --force
// warnings). "lint - OK" / empty / version-0 skip messages are omitted to avoid noise.
func emitUpdateLintReport(context *Core, lintReport string) {
	report := strings.TrimSpace(lintReport)
	if report == "" || report == "lint - OK" || strings.HasPrefix(report, "lint - skipped") {
		return
	}
	if context == nil || context.progressInfo == nil {
		return
	}
	// Leading blank before the block; trailing blank after (Print path when suffix is \n).
	context.progressInfo.ReportProgess(formatUpdateLintBlock(report) + "\n")
}

// formatUpdateLintBlock wraps a human lint report with a leading blank line so the
// whole block is separated from prior output. JSON payloads are unchanged.
func formatUpdateLintBlock(lintReport string) string {
	report := strings.TrimSpace(lintReport)
	if report == "" {
		return ""
	}
	if strings.HasPrefix(report, "{") {
		return report
	}
	return "\n" + report
}
