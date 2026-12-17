/*******************************************************************************
 * @file
 * @brief Selection and removal of locally registered editable packages.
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
	"slices"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"
	"sync"
)

/*
Unregister a package on local filesystem not installed from
server/remote. Acceptable packages: editable conan package.

See CoreAPI.EditableRemove() for arguments and outputs.
*/
func (context *Core) EditableRemove(args Args) (string, error) {

	logger.Log("EditableRemove::core:: execute EditableRemove command. Args: '%+v'", args)
	// Reset cancellation state and obtain core lock (mirrors other mutating operations when implemented later).
	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	// Ref/Package ID
	refArr, err := extractPackageReferencesFromArgs(args)
	if err != nil {
		return "", err
	}

	// JSON Output
	isJsonOutput, err := extractJsonOutputFlagFromArgs(args)
	if err != nil {
		return "", err
	}

	// UNC Output
	isUncOutput, err := extractUncOutputFlagFromArgs(args)
	if err != nil {
		return "", err
	}

	// Engine
	engine, err := extractEngineNameFromArgs(args)
	if err != nil {
		return "", err
	}

	// Get local packages
	localPkgs, err := context.readLocalPackagesFromStore()
	if err != nil {
		return "", err
	}

	// Identify: Find Local Packages to EditableRemove
	editablePkgs, editablePkgIds, nonEditablePkgIds, err :=
		context.identifyPackagesToEditableRemove(refArr, localPkgs, engine)
	if err != nil {
		return "", err
	}

	// Status: Report non-registered packages
	context.reportNonEditablePackagesStatus(nonEditablePkgIds)

	// Status: Confirm at least one registered package exists
	err = context.validateRemovedPackagesExist(editablePkgs, refArr)
	if err != nil {
		return "", err
	}

	// Status: Report packages to unregister
	context.reportPackagesToEditableRemoveStatus(editablePkgIds)

	// Sort: Group packages by engine
	engineToPkgs := groupRemovedPackagesByEngine(editablePkgs)

	// Execute: EditableRemove packages by engine
	resultsArr, resultsErrArr, fatalErr := context.executeEditableRemoveCommandsByEngine(engineToPkgs)
	if fatalErr != nil {
		return "", fatalErr
	}

	if len(resultsErrArr) > 0 {
		return "", buildEditableRemoveErrorMessage(resultsErrArr)
	} else {
		syncErr := context.removeEditableRemovePackagesAndSyncTools(resultsArr, localPkgs)
		if syncErr != nil {
			return "", syncErr
		}
		return context.generateEditableRemoveSuccessOutput(resultsArr, isUncOutput, isJsonOutput)
	}
}

// =========== UNREGISTER HELPER FUNCTIONS ============

/*
Extract and validate one or more package reference IDs from the command
arguments. Validates that at least one reference is supplied. Accepts
multiple references or the wildcard "*" to target all packages.

@param args - the command arguments map containing the package references
@return on success, a string slice of package reference IDs and nil error;
on failure, nil slice and error describing the validation failure
*/
func extractPackageReferencesFromArgs(args Args) ([]string, error) {
	refArr, err := extractOption(args, metadata.ArgRef, []string{})
	if err != nil {
		logger.LogError("EditableRemove::core:: failed to obtain package ID. Cause: %w", err)
		return nil, wrongTypeWarning(args[metadata.ArgRef], refArr, metadata.ArgRef)
	}
	if len(refArr) == 0 {
		return nil, errors.New("no package ID supplied")
	}
	return refArr, nil
}

/*
Read the local packages from the local.json store synchronously.

@return on success, a slice of local packages and nil error;
on failure, nil slice and error describing the read failure
*/
func (context *Core) readLocalPackagesFromStore() ([]metadata.LocalPackage, error) {
	localPkgs, readLocalsErr := context.util.ReadLocals()
	if readLocalsErr != nil {
		logger.LogError("EditableRemove::core:: failed to read locals.json. Cause: %w", readLocalsErr)
		return nil, readLocalsErr
	}
	return localPkgs, nil
}

/*
Identify which local packages should be unregistered. When the wildcard
"*" reference is provided, all registered packages are selected
(optionally filtered by engine). When specific references are provided,
packages are located and partitioned into registered and non-registered
sets. Logs a summary of identified packages.

@param refArr - the package reference IDs to unregister (or "*" for all)
@param localPkgs - the full list of local packages from local.json
@param engine - the engine name to filter by (empty string for no filter)
@return on success, the registered packages slice, registered package ID
strings, non-registered package ID strings, and nil error; on failure,
nil slices and error describing the cause
*/
func (context *Core) identifyPackagesToEditableRemove(refArr []string, localPkgs []metadata.LocalPackage, engine string) (regPkgs []metadata.LocalPackage, regPkgIds []string, nonRegPkgIds []string, err error) {
	nonEditablePkgIds := []string{}
	editablePkgIds := []string{}
	editablePkgs := []metadata.LocalPackage{}

	if len(refArr) == 1 && refArr[0] == "*" {
		// Remove all
		// search for registered packages
		for index, localPkg := range localPkgs {
			if localPkg.Editable {
				// filter by engine if necessary
				if len(engine) == 0 {
					editablePkgs = append(editablePkgs, localPkgs[index])
					editablePkgIds = append(editablePkgIds, localPkg.IdVersion())
				} else if engine == localPkg.InstallerType {
					editablePkgs = append(editablePkgs, localPkgs[index])
					editablePkgIds = append(editablePkgIds, localPkg.IdVersion())
				}
			}
		}

	} else {
		// Prepare: ensure valid package IDs are provided to doLocate
		searchIds := []string{}
		for _, ref := range refArr {
			if ref != "*" {
				searchIds = append(searchIds, ref)
			}
		}
		// Verify Package Exists
		existLocalPkgs, existErr := context.doLocate(searchIds)
		if existErr != nil {
			logger.LogError("EditableRemove::core:: failed to verify editable packages exists. Error: '%+v'", existErr)
			return nil, nil, nil, existErr
		}

		// Missing: report missing packages as non-registered packages
		if len(existLocalPkgs) != len(searchIds) {
			// for some reason, values in searchIds is mutated by doLocate()
			// use refArr instead of searchIds to ensure the correct packages are checked
			for _, searchRef := range refArr {
				if searchRef != "*" {
					if !slices.ContainsFunc(existLocalPkgs, func(p metadata.LocalPackage) bool {
						return locatePkgSatisfiesRef(p, searchRef)
					}) {
						nonEditablePkgIds = append(nonEditablePkgIds, searchRef)
						logger.Log("EditableRemove::core:: package '%s' not found", searchRef)
					}
				}
			}
		}

		// Filter: Exclude non-registered packages
		for _, existLocalPkg := range existLocalPkgs {
			if !existLocalPkg.Editable {
				nonEditablePkgIds = append(nonEditablePkgIds, existLocalPkg.IdVersion())
			} else {
				editablePkgs = append(editablePkgs, existLocalPkg)
				editablePkgIds = append(editablePkgIds, existLocalPkg.IdVersion())
			}
		}
	}
	logger.Log("EditableRemove::core:: non-editable packages: '%+v' / editable packages: '%+v'", nonEditablePkgIds, editablePkgIds)

	return editablePkgs, editablePkgIds, nonEditablePkgIds, nil
}

const ERR_MSG_EDITABLE_REMOVE_NON_REGISTERED_PACKAGES = "Skipping non-editable packages"

/*
Report skipped non-registered packages via progress status. Only reports
when there are non-registered package IDs to skip.

@param nonEditablePkgIds - the IDs of packages that are not registered
@return none
*/
func (context *Core) reportNonEditablePackagesStatus(nonEditablePkgIds []string) {
	if len(nonEditablePkgIds) > 0 {
		statusMsg := fmt.Sprintf("%s: %+v", ERR_MSG_EDITABLE_REMOVE_NON_REGISTERED_PACKAGES, strings.Join(nonEditablePkgIds, ", "))
		logger.Log("EditableRemove::core:: %s", statusMsg)
		context.progressInfo.ReportProgess(statusMsg)
	}
}

const ERR_MSG_EDITABLE_REMOVE_NO_REMOVED_PACKAGES = "Remove failed. No editable packages found with provided IDs"

/*
Confirm that at least one registered package was found for the provided
reference IDs. Reports progress and returns an error if no registered
packages exist.

@param editablePkgs - the slice of registered packages found
@param refArr - the original reference IDs provided by the user
@return on success, nil when at least one registered package exists;
on failure, error describing that no registered packages were found
*/
func (context *Core) validateRemovedPackagesExist(editablePkgs []metadata.LocalPackage, refArr []string) error {
	if len(editablePkgs) == 0 {
		statusMsg := fmt.Sprintf("%s: '%+v'", ERR_MSG_EDITABLE_REMOVE_NO_REMOVED_PACKAGES, strings.Join(refArr, ", "))
		logger.Log("EditableRemove::core:: %s", statusMsg)
		context.progressInfo.ReportProgess(statusMsg)
		return errors.New(statusMsg)
	}
	return nil
}

/*
Report which packages will be unregistered via progress status.

@param editablePkgIds - the IDs of packages that will be unregistered
@return none
*/
func (context *Core) reportPackagesToEditableRemoveStatus(editablePkgIds []string) {
	statusMsg := fmt.Sprintf("Packages To Remove: %s", strings.Join(editablePkgIds, ", "))
	logger.Log("EditableRemove::core:: %s", statusMsg)
	context.progressInfo.ReportProgess(statusMsg)
}

/*
Group registered packages into a map keyed by their installer engine
type. Each key maps to a slice of packages that use that engine.

@param editablePkgs - the registered packages to group
@return a map from engine type string to the slice of local packages
for that engine
*/
func groupRemovedPackagesByEngine(editablePkgs []metadata.LocalPackage) map[string][]metadata.LocalPackage {
	engineToPkgs := make(map[string][]metadata.LocalPackage)
	for _, editablePkg := range editablePkgs {
		if engineToPkgs[editablePkg.InstallerType] == nil {
			engineToPkgs[editablePkg.InstallerType] = []metadata.LocalPackage{}
		}
		engineToPkgs[editablePkg.InstallerType] = append(engineToPkgs[editablePkg.InstallerType], editablePkg)
	}
	return engineToPkgs
}

/*
Execute the EditableRemove command for each engine group. For the archive
engine, packages are collected directly without invoking an engine
command. For other engines (e.g., conan), retrieves the engine instance
and delegates the unregister operation. Engine retrieval or validation
failures are returned as a fatal error causing immediate abort. API
execution errors are collected in the error slice for aggregated
reporting.

@param engineToPkgs - a map from engine type string to the slice of
local packages to unregister for that engine
@return on success, a slice of unregistered local packages, an empty
error slice, and nil fatal error; on API execution failure, a partial
results slice, a non-empty error slice, and nil fatal error; on engine
retrieval or validation failure, nil results, nil error slice, and the
fatal error
*/
func (context *Core) executeEditableRemoveCommandsByEngine(engineToPkgs map[string][]metadata.LocalPackage) ([]metadata.LocalPackage, []error, error) {
	resultsArr := []metadata.LocalPackage{}
	resultsErrArr := []error{}
	for anEngine, pkgsList := range engineToPkgs {
		if anEngine == metadata.ArchiveEngine {
			resultsArr = append(resultsArr, pkgsList...)
		} else {

			// Get engines info
			logger.Log("EditableRemove::core:: read manifest to get engines info")
			enginesInfoArr, getEnginesErr := context.engineManager.GetEngines(anEngine, nil)
			if getEnginesErr != nil {
				logger.LogError("EditableRemove::core:: failed to get engines info. Cause: %w", getEnginesErr)
				return nil, nil, getEnginesErr
			}

			// Validate engines info
			if len(enginesInfoArr) == 0 {
				errMsg := fmt.Sprintf("no engines info found for engine: %s", anEngine)
				logger.LogError("EditableRemove::core:: %s", errMsg)
				return nil, nil, errors.New(errMsg)
			} else if len(enginesInfoArr) > 1 {
				errMsg := fmt.Sprintf("found multiple '%s' engines. Engines: %+v", anEngine, enginesInfoArr)
				logger.LogError("EditableRemove::core:: %s", errMsg)
				return nil, nil, errors.New(errMsg)
			}

			// Prepare ref IDs
			refIds := []string{}
			for _, pkg := range pkgsList {
				refIds = append(refIds, pkg.InstallIdentity())
			}
			refs := ""
			if len(refIds) > 1 {
				// conan engine expects list of IDs separated by semicolon
				refs = "\"" + strings.Join(refIds, ";") + "\""
			} else {
				refs = refIds[0]
			}

			// Execute Engine EditableRemove command
			logger.Log("EditableRemove::core:: execute EditableRemove command using '%s' engine with ID '%s'", enginesInfoArr[0].Name, strings.Join(refIds, ","))
			results, resultsErr := enginesInfoArr[0].API.EditableRemove(refs)

			// Log results
			logger.Log("EditableRemove::core:: '%s' engine command results: '%+v' / Error: '%+v'", enginesInfoArr[0].Name, results, resultsErr)

			// Collect errors
			if resultsErr != nil {
				logger.LogError("EditableRemove::core:: failed to execute EditableRemove command using '%s' engine with ID '%s'. Cause: %w", enginesInfoArr[0].Name, strings.Join(refIds, ","), resultsErr)
				resultsErrArr = append(resultsErrArr, resultsErr)
			}

			// Collect unregistered packages
			if len(results) > 0 {
				resultsArr = append(resultsArr, results...)
			}
		}
	}
	return resultsArr, resultsErrArr, nil
}

/*
Aggregate multiple engine errors from unregister operations into a
single combined error message.

@param resultsErrArr - the slice of errors collected from engine
unregister invocations
@return a single error containing all error messages concatenated
*/
func buildEditableRemoveErrorMessage(resultsErrArr []error) error {
	var statusMsg strings.Builder
	statusMsg.WriteString("'editable remove' command failed with errors:\n")
	for _, resultsErr := range resultsErrArr {
		statusMsg.WriteString(fmt.Sprintf("Error: '%+v'\n", resultsErr))
	}
	logger.LogError("EditableRemove::core::  %s", statusMsg.String())
	return errors.New(statusMsg.String())
}

/*
Remove unregistered packages from local.json and synchronize tools.json
by delegating to doRemoveLocalAndSyncTools.

@param resultsArr - the unregistered packages to remove
@param localPkgs - the full list of local packages from local.json
@return none
*/
func (context *Core) removeEditableRemovePackagesAndSyncTools(resultsArr []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	return context.doRemoveLocalAndSyncTools(resultsArr, localPkgs)
}

/*
Generate the formatted success output for unregistered packages.

@param resultsArr - the unregistered local packages to include in output
@param isUncOutput - true to convert paths to UNC format; false otherwise
@param isJsonOutput - true to generate JSON output; false for plain text
@return on success, the formatted output string and nil error;
on failure, empty string and error describing the output generation
failure
*/
func (context *Core) generateEditableRemoveSuccessOutput(resultsArr []metadata.LocalPackage, isUncOutput bool, isJsonOutput bool) (string, error) {
	var unregisterErrors strings.Builder
	successOutput, successOutputErr := context.generateInstallOutput(resultsArr, isUncOutput, isJsonOutput, &unregisterErrors, "Editable Packages")
	if successOutputErr != nil {
		logger.LogError("EditableRemove::core:: failed to generate success output. Error: '%+v'", successOutputErr)
		return "", successOutputErr
	}
	logger.Log("EditableRemove::core:: success output: '%s'", successOutput)
	return successOutput, nil
}

/*
Remove packages from local.json and sync tools and update registry

@param removedPkgs - the removed packages
@param localPkgs - the local packages
@param registerErrors - the register errors
*/
func (context *Core) doRemoveLocalAndSyncTools(removedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	numRoutines := 2
	var wg sync.WaitGroup
	errorsChan := make(chan error, numRoutines)
	wg.Add(numRoutines)

	go context.doRemoveSaveLocal(removedPkgs, localPkgs, &wg, errorsChan)
	go context.doRemoveSyncToolsAndUpdateRegistry(removedPkgs, &wg, errorsChan)

	wg.Wait()

	// Close channel
	close(errorsChan)

	// Collect errors
	var errMsgs strings.Builder
	for errCount := 0; errCount < numRoutines; errCount++ {
		err := <-errorsChan
		if err != nil {
			if errMsgs.Len() == 0 {
				errMsgs.WriteString("errors occurred while updating local.json and sync tools.json.\n")
			}
			errMsgs.WriteString("Error: ")
			errMsgs.WriteString(err.Error())
			errMsgs.WriteString("\n")
		}
	}

	// Report errors
	if errMsgs.Len() > 0 {
		logger.LogError("EditableRemove::core:: %s", errMsgs.String())
		return errors.New(errMsgs.String())
	}

	return nil
}

/*
Remove packages from local packages and save updates to local.json

@param removedPkgs - the removed packages
@param localPkgs - the local packages
@param wg - the wait group
@param errCh - the error channel
*/
func (context *Core) doRemoveSaveLocal(removedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage, wg *sync.WaitGroup, errCh chan error) {
	defer wg.Done()

	logger.Log("EditableRemove::core:: remove packages from local.json")

	// Log the exact installed identities being removed. Matching local rows by
	// id/version alone could also discard a different channel or editable path.
	for _, removePkg := range removedPkgs {
		logger.Log("EditableRemove::core:: removing package from local.json: '%s'", removePkg.InstallIdentity())
	}

	// Create list of packages to save to local.json
	var savedPkgs []metadata.LocalPackage
	for _, localPkg := range localPkgs {
		isRemoved := slices.ContainsFunc(removedPkgs, func(removePkg metadata.LocalPackage) bool {
			return localPkg.Editable && localPkg.PartialEqual(removePkg)
		})
		if !isRemoved {
			savedPkgs = append(savedPkgs, localPkg)
		}
	}

	logger.Log("EditableRemove::core:: save local.json with packages removed")
	errCh <- context.util.SaveLocals(savedPkgs)
}

/*
Remove packages from tools.json and sync tools and update registry

@param removedPkgs - the removed packages
@param wg - the wait group
@param errCh - the error channel
*/
func (context *Core) doRemoveSyncToolsAndUpdateRegistry(removedPkgs []metadata.LocalPackage, wg *sync.WaitGroup, errCh chan error) {
	defer wg.Done()

	logger.Log("EditableRemove::core:: sync tools.json with removed packages")
	toolsPkg, err := context.SyncTools([]metadata.LocalPackage{}, removedPkgs)

	if err != nil {
		logger.LogError("EditableRemove::core:: failed to sync tools. Cause: %w", err)
		errCh <- err
	} else {
		logger.Log("EditableRemove::core:: sync tools and update registry")
		_, err := context.apack.CreateApackRegistry(toolsPkg)
		if err != nil {
			logger.LogError("EditableRemove::core:: failed to update registry. Cause: %w", err)
			errCh <- err
		}
	}
}
