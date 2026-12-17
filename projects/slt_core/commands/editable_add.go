/*******************************************************************************
 * @file
 * @brief Registration of editable package references and their local paths.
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
	"os"
	"path/filepath"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"
	"sync"
)

/*
Register a package on local filesystem instead of installing it from
server/remote. Acceptable packages: application, editable conan package.

See CoreAPI.EditableAdd() for arguments and outputs in slt_core\commands\api.go.
*/
func (context *Core) EditableAdd(args Args) (string, error) {

	logger.Log("EditableAdd::core:: execute EditableAdd command. Args: '%+v'", args)

	// Reset cancellation state and obtain core lock (mirrors other mutating operations when implemented later).
	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	// Package ID
	ref, err := extractPackageReferenceFromArgs(args)
	if err != nil {
		return "", err
	}
	statusMsg := fmt.Sprintf("Package(s) To Add: '%s' package...", ref)
	context.progressInfo.ReportProgess(statusMsg)

	// Path
	packagePath, err := extractPackagePathFromArgs(args)
	if err != nil {
		return "", err
	}

	// JSON Output
	isJson, err := extractJsonOutputFlagFromArgs(args)
	if err != nil {
		return "", err
	}

	// UNC Output
	isUncOutput, err := extractUncOutputFlagFromArgs(args)
	if err != nil {
		return "", err
	}

	// Engine
	packageType, err := extractPackageTypeFromArgs(args)
	if err != nil {
		return "", err
	}

	// Engine
	engine, err := extractEngineNameFromArgs(args)
	if err != nil {
		return "", err
	}

	// Determine engine type by package path
	selectedEngine, err := determineEngineTypeByPackagePath(packagePath)
	if err != nil {
		return "", err
	}

	// Verify Package Exists
	existLocalPkg, err := context.checkIfPackageAlreadyAdded(ref)
	if err != nil {
		return "", err
	}
	if len(existLocalPkg) > 0 {
		statusMsg := fmt.Sprintf("Package '%s' already added", ref)
		logger.Log("EditableAdd::core:: %s", statusMsg)
		context.progressInfo.ReportProgess(statusMsg)
		return context.generateInstallOutput(existLocalPkg, false, false, &strings.Builder{}, "Editable Packages")
	}

	// Override engine if provided
	selectedEngine = overrideSelectedEngineIfUserProvided(engine, selectedEngine)

	// Start async read of local packages
	waitForLocalPackages := context.startAsyncReadOfLocalPackages()

	// Get Manifest
	resolveFn := context.readManifestFn
	if resolveFn == nil {
		resolveFn = context.readManifest
	}
	manifest, err := resolveFn(nil, "")
	if err != nil {
		logger.LogError("EditableAdd::core:: failed to read manifest. Error: '%+v'", err)
		return "", err
	}

	// Resolve engine from manifest if unknown
	selectedEngine, err = resolveEngineFromManifestIfUnknown(selectedEngine, ref, manifest)
	if err != nil {
		return "", err
	}

	// Resolve package type from command arguments or manifest or apack file in directory
	packageType = resolvePackageType(packageType, ref, manifest, packagePath)

	// Execute EditableAdd command
	results, err := context.executeEditableAddCommandByEngine(selectedEngine, ref, packagePath, packageType, manifest)
	if err != nil {
		return "", err
	}

	// Save local and sync tools
	err = context.saveEditableAddPackagesAndSyncTools(results, waitForLocalPackages)
	if err != nil {
		return "", err
	}

	// Generate Success Output
	return context.generateEditableAddSuccessOutput(results, isUncOutput, isJson)
}

// =========== REGISTER HELPER FUNCTIONS ============

/*
Extract and validate a single package reference ID from the command
arguments. Ensures exactly one reference is provided.

@param args - the command arguments map containing the package reference
@return on success, the single package reference string and nil error;
on failure, empty string and error describing the validation failure
*/
func extractPackageReferenceFromArgs(args Args) (string, error) {
	refArr, err := extractOption(args, metadata.ArgRef, []string{})
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgRef], refArr, metadata.ArgRef)
	}

	if len(refArr) == 0 {
		errMsg := "no 'id' package reference supplied"
		return "", errors.New(errMsg)
	} else if len(refArr) > 1 {
		errMsg := fmt.Sprintf("multiple 'id' package references supplied. Only one is allowed. ID: '%v'", refArr)
		return "", errors.New(errMsg)
	}
	return refArr[0], nil
}

/*
Extract the package file path from the command arguments. If the path
is relative, it is resolved to an absolute path and verified to exist
on the filesystem.

@param args - the command arguments map containing the file path
@return on success, the resolved package path string and nil error;
on failure, empty string and error describing the cause
*/
func extractPackagePathFromArgs(args Args) (string, error) {
	packagePath, pathErr := extractOption(args, metadata.ArgFileName, "")
	if pathErr != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], packagePath, metadata.ArgFileName)
	}

	if len(packagePath) > 0 && !filepath.IsAbs(packagePath) {
		absFileName, absErr := filepath.Abs(packagePath)
		if absErr != nil {
			return "", absErr
		}
		packagePath = absFileName
		exists, _, err := PathInfo(packagePath)
		if err != nil {
			return "", err
		}
		if !exists {
			return "", fmt.Errorf("path does not exist. Path: '%s'", packagePath)
		}
	}

	return packagePath, nil
}

/*
Extract the JSON output flag from the command arguments.

@param args - the command arguments map containing the JSON output flag
@return on success, true if JSON output is requested or false otherwise,
and nil error; on failure, false and error describing the type mismatch
*/
func extractJsonOutputFlagFromArgs(args Args) (bool, error) {
	isJson, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return false, wrongTypeWarning(args[metadata.ArgJsonOutput], isJson, metadata.ArgJsonOutput)
	}
	return isJson, nil
}

/*
Extract the UNC output flag from the command arguments.

@param args - the command arguments map containing the UNC output flag
@return on success, true if UNC output is requested or false otherwise,
and nil error; on failure, false and error describing the type mismatch
*/
func extractUncOutputFlagFromArgs(args Args) (bool, error) {
	isUncOutput, err := extractOption(args, metadata.UseUnc, false)
	if err != nil {
		return false, wrongTypeWarning(args[metadata.UseUnc], isUncOutput, metadata.UseUnc)
	}
	return isUncOutput, nil
}

/*
Extract the engine name from the command arguments.

@param args - the command arguments map containing the engine name
@return on success, the engine name string (may be empty if not provided)
and nil error; on failure, empty string and error describing the type
mismatch
*/
func extractEngineNameFromArgs(args Args) (string, error) {
	engine, err := extractOption(args, metadata.ArgEngine, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgEngine], engine, metadata.ArgEngine)
	}
	return engine, nil
}

/*
Extract the package type from the command arguments.

@param args - the command arguments map containing the package type
@return on success, the package type string (may be empty if not provided)
and nil error; on failure, empty string and error describing the type
mismatch
*/
func extractPackageTypeFromArgs(args Args) (string, error) {
	pkgType, err := extractOption(args, "type", "")
	if err != nil {
		return "", wrongTypeWarning(args["type"], pkgType, "type")
	}
	return pkgType, nil
}

/*
Determine the installer engine type based on whether the package at the
given path is an editable conan package or an archive package.

@param packagePath - the filesystem path to the package
@return on success, the engine type string (metadata.ArchiveEngine or
metadata.ConanEngine) and nil error; on failure, empty string and error
describing the cause
*/
func determineEngineTypeByPackagePath(packagePath string) (string, error) {
	isEditablePackage, pkgErr := isEditableConanPackage(packagePath)
	if pkgErr != nil {
		logger.LogError("EditableAdd::core:: failed to check if package is editable conan package. Error: '%+v'", pkgErr)
		return "", pkgErr
	} else if !isEditablePackage {
		logger.Log("EditableAdd::core:: use archive engine to add editable package")
		return metadata.ArchiveEngine, nil
	} else {
		logger.Log("EditableAdd::core:: use Conan engine to add editable package")
		return metadata.ConanEngine, nil
	}
}

/*
Resolve the package type from the command arguments or manifest.
@param packageType - the package type provided by the user (may be empty)
@param ref - the package reference string to search for in manifest
@param manifest - the manifest packages used to retrieve package type
@param packagePath - the filesystem path to the package to check for apack file
@return on success, type provided by user or the resolved package type string;
on failure, defaults to tools package type and logs error describing the cause.
*/
func resolvePackageType(packageType string, ref string, manifest []metadata.Package, packagePath string) string {
	// 1 Provided by user
	if len(packageType) > 0 {
		logger.Log("EditableAdd::core:: package type provided by user: '%s'", packageType)
		return packageType
	}
	// 2 Resolve from manifest
	logger.Log("EditableAdd::core:: package type not provided by user. resolving package type from manifest")
	parsedRef, err := metadata.MakeRef(ref)
	if err != nil {
		logger.LogError("EditableAdd::core:: failed to parse ref. Use default package type: '%s'. Error: '%+v'", metadata.PackageTypeTools, err)
		return metadata.PackageTypeTools
	}
	manifestPkg, err := metadata.SearchManifestPackage(manifest, parsedRef.Id, "", false)
	if err != nil {
		logger.LogError("EditableAdd::core:: failed to search manifest. Use default package type: '%s'. Error: '%+v'", metadata.PackageTypeTools, err)
		return metadata.PackageTypeTools
	}
	if manifestPkg.PackageType != "" {
		logger.Log("EditableAdd::core:: package type resolved from manifest: '%s'", manifestPkg.PackageType)
		return manifestPkg.PackageType
	}

	// 3 Check for apack file
	if len(packagePath) > 0 {
		apackFile := filepath.Join(packagePath, "apack-link.json")
		exists, isDir, err := PathInfo(apackFile)
		if err != nil {
			logger.LogError("EditableAdd::core:: failed to check if package is apack. Use default package type: '%s'. Error: '%+v'", metadata.PackageTypeTools, err)
			return metadata.PackageTypeTools
		}
		if exists && !isDir {
			return metadata.PackageTypeApack
		}
	}

	logger.Log("EditableAdd::core:: package type not resolved. Use default package type: '%s'", metadata.PackageTypeTools)
	return metadata.PackageTypeTools
}

/*
Check if a package with the given reference is already registered
locally by searching through the local package store.

@param ref - the package reference ID to search for
@return on success, a slice of matching local packages (empty if not
found) and nil error; on failure, nil slice and error describing the
cause
*/
func (context *Core) checkIfPackageAlreadyAdded(ref string) ([]metadata.LocalPackage, error) {
	existLocalPkg, existErr := context.doLocate([]string{ref})
	if existErr != nil {
		logger.LogError("EditableAdd::core:: failed to verify package exists. Error: '%+v'", existErr)
		return nil, existErr
	}
	return existLocalPkg, nil
}

/*
Override the automatically selected engine with the user-provided
engine name when one is supplied.

@param userEngine - the engine name provided by the user (may be empty)
@param selectedEngine - the currently selected engine name
@return the user-provided engine if non-empty; otherwise the original
selected engine
*/
func overrideSelectedEngineIfUserProvided(userEngine string, selectedEngine string) string {
	if len(userEngine) > 0 {
		selectedEngine = userEngine
		logger.Log("EditableAdd::core:: selected engine provided by user: '%s'", selectedEngine)
	}
	return selectedEngine
}

/*
Start an asynchronous read of local packages from local.json. Returns
a wait function that blocks until the read completes and returns the
results.

@return a wait function that, when called, returns the local packages
slice and any error encountered during the read
*/
func (context *Core) startAsyncReadOfLocalPackages() func() ([]metadata.LocalPackage, error) {
	var localPkgs []metadata.LocalPackage
	var errLocal error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		localPkgs, errLocal = context.util.ReadLocals()
	}()
	return func() ([]metadata.LocalPackage, error) {
		wg.Wait()
		return localPkgs, errLocal
	}
}

/*
Resolve the engine type from the manifest when the selected engine has
not been determined by other means. Parses the package reference and
searches the manifest for the closest matching package to determine
its installer type.

@param selectedEngine - the currently selected engine name (may be empty)
@param ref - the package reference string to search for
@param manifest - the list of manifest packages to search
@return on success, the resolved engine type string and nil error;
on failure, empty string and error describing the cause. Returns
the original selectedEngine unchanged if it is already set.
*/
func resolveEngineFromManifestIfUnknown(selectedEngine string, ref string, manifest []metadata.Package) (string, error) {
	if len(selectedEngine) == 0 {
		logger.Log("EditableAdd::core:: engine is not set. resolving engine from manifest")

		parsedRef, err := metadata.MakeRef(ref)
		if err != nil {
			logger.LogError("EditableAdd::core:: failed to parse ref. Error: '%+v'", err)
			return "", err
		}

		engineInfo, err := metadata.SearchManifestPackage(manifest, parsedRef.Id, parsedRef.Version, false)
		if err != nil {
			logger.LogError("EditableAdd::core:: failed to search manifest. Error: '%+v'", err)
			return "", err
		}
		selectedEngine = engineInfo.InstallerType
		logger.Log("EditableAdd::core:: selected engine from manifest: '%s'", selectedEngine)
	}
	return selectedEngine, nil
}

/*
Execute the EditableAdd command using the selected engine. For the archive
engine, creates a local package entry directly. For other engines (e.g.,
conan), retrieves the engine instance from the engine manager and
delegates the register operation.

@param selectedEngine - the engine type to use for registration
@param ref - the package reference string
@param packagePath - the filesystem path to the package
@param packageType - the package type to use for registration, e.g. apack, sdk, toolchain, tools
@param manifest - the manifest packages used to retrieve engine info
@return on success, a slice of registered local packages and nil error;
on failure, nil slice and error describing the cause
*/
func (context *Core) executeEditableAddCommandByEngine(selectedEngine string, ref string, packagePath string, packageType string, manifest []metadata.Package) ([]metadata.LocalPackage, error) {
	var results []metadata.LocalPackage
	var resultsErr error
	if len(selectedEngine) > 0 {
		if selectedEngine == metadata.ArchiveEngine {
			// Skip invoking the Archive engine EditableAdd command
			// and add the package here
			pkgRef, pkgRefErr := metadata.MakeRef(ref)

			if pkgRefErr != nil {
				errMsg := fmt.Sprintf("EditableAdd cmd failed to parse package ID. ID: %s / Error: %v\n", ref, pkgRefErr)
				logger.LogError("Archive Engine::EditableAdd:: %s", errMsg)

				return nil, errors.New(errMsg)
			}

			newPackageEntry := metadata.LocalPackage{
				Package: metadata.Package{Id: pkgRef.Id,
					Version:       pkgRef.Version,
					InstallerType: "archive",
					PackageType:   packageType,
				},
				Path:     packagePath,
				Editable: true,
			}

			results = []metadata.LocalPackage{newPackageEntry}
		} else {
			// Get engine info
			enginesInfo, getEnginesErr := context.engineManager.GetEngines(selectedEngine, manifest)
			if getEnginesErr != nil {
				logger.LogError("EditableAdd::core:: failed to get '%s' engine info. Error: '%+v'", selectedEngine, getEnginesErr)
				return nil, getEnginesErr
			} else if len(enginesInfo) == 0 {
				errMsg := fmt.Sprintf("no engines info found for engine: %s", selectedEngine)
				logger.LogError("EditableAdd::core:: %s", errMsg)
				return nil, errors.New(errMsg)
			} else if len(enginesInfo) > 1 {
				errMsg := fmt.Sprintf("found multiple '%s' engines. Engines: %+v", selectedEngine, enginesInfo)
				logger.LogError("EditableAdd::core:: %s", errMsg)
				return nil, errors.New(errMsg)
			}

			// Execute Engine EditableAdd command
			results, resultsErr = enginesInfo[0].API.EditableAdd(ref, packagePath)
			// Set package type when it is provided
			if resultsErr == nil && len(results) > 0 && len(packageType) > 0 {
				results[0].PackageType = packageType
			}
		}
		logger.Log("EditableAdd::core:: execute '%s' engine command results: '%+v' / Error: '%v'", selectedEngine, results, resultsErr)

	} else {
		errMsg := fmt.Sprintf("no engine selected for package '%s'", ref)
		logger.LogError("EditableAdd::core:: %s", errMsg)
		return nil, errors.New(errMsg)
	}
	if results == nil && resultsErr == nil {
		errMsg := fmt.Sprintf("no results returned for package '%s'. check log file for errors", ref)
		logger.LogError("EditableAdd::core:: unexpected state. results and error returned are nil")
		return nil, errors.New(errMsg)
	}

	if resultsErr != nil {
		logger.LogError("EditableAdd::core:: failed to add editable package. Error: '%+v'", resultsErr)
		return nil, resultsErr
	}

	return results, nil
}

/*
Wait for the asynchronous local packages read to complete, then save
the registered packages to local.json and synchronize tools.json.

@param results - the newly registered packages to save
@param waitForLocalPackages - a wait function that returns the previously
read local packages and any error from the async read
@return on success, nil; on failure, error describing the save or sync
failure
*/
func (context *Core) saveEditableAddPackagesAndSyncTools(results []metadata.LocalPackage, waitForLocalPackages func() ([]metadata.LocalPackage, error)) error {
	var registerErrors strings.Builder
	if len(results) == 0 {
		return fmt.Errorf("zero packages registered. check log file for errors")
	}

	localPkgs, errLocal := waitForLocalPackages()
	if errLocal != nil {
		registerErrors.WriteString(fmt.Sprintf("%s\n", errLocal))
	}

	localPkgsAfterInstall, hasSDK := mergeInstalledLocalPackages(localPkgs, results)

	logger.Log("EditableAdd::core:: save package to local.json and sync tools.json")
	//hasSDK := false
	context.doSaveLocalAndSyncTools(localPkgsAfterInstall, results, localPkgs, &registerErrors, hasSDK)
	if registerErrors.Len() > 0 {
		return fmt.Errorf("failed to save local and sync tools. Error: '%+v'", registerErrors.String())
	}
	return nil
}

/*
Generate the formatted success output for registered packages.

@param results - the registered local packages to include in the output
@param isUncOutput - true to convert paths to UNC format; false otherwise
@param isJson - true to generate JSON output; false for plain text
@return on success, the formatted output string and nil error;
on failure, empty string and error describing the output generation
failure
*/
func (context *Core) generateEditableAddSuccessOutput(results []metadata.LocalPackage, isUncOutput bool, isJson bool) (string, error) {
	var installErrors strings.Builder
	successOutput, successOutputErr := context.generateInstallOutput(results, isUncOutput, isJson, &installErrors, "Editable Packages")
	if successOutputErr != nil {
		logger.LogError("EditableAdd::core:: failed to generate success output. Error: '%+v'", successOutputErr)
		return "", successOutputErr
	}
	logger.Log("EditableAdd::core:: success output: '%s'", successOutput)
	return successOutput, nil
}

/*
Indicate if package is an editable conan package
@param packagePath path to package
@return true if package is an editable conan package; false otherwise
@return on success, true for editable conan package or false for
non-editable conan package and nil error; on failure, false and error
with cause
*/
func isEditableConanPackage(packagePath string) (bool, error) {
	if len(packagePath) > 0 {

		exists, isDir, err := PathInfo(packagePath)
		if err != nil {
			return false, fmt.Errorf("failed to get path info. Error: '%+v'", err)
		}

		if exists && isDir {
			conanfile := filepath.Join(packagePath, "conanfile.py")
			exists, isDir, pathErr2 := PathInfo(conanfile)
			return (exists && !isDir), pathErr2
		} else if exists && !isDir {
			if strings.HasSuffix(strings.ToLower(packagePath), "conanfile.py") {
				return true, nil
			}
			return false, nil
		} else if !exists {
			return false, fmt.Errorf("path does not exist. Path: '%s'", packagePath)
		}
		// exists, but is not conan package
		return false, nil
	}

	return false, fmt.Errorf("package path is empty")
}

// =========== DIR AND FILES METHODS ============

var (
	coreEditableAddOsStatFunc = os.Stat
)

/*
Indicate path is a directory path or not
@param dirPath path to directory
@return triple set of values:
(1) true or false if path exists,
(2) true or false if path is a directory,
(3) error if getting filesystem info fails
*/
func PathInfo(aPath string) (exists bool, isDir bool, err error) {
	pathInfo, pathErr := coreEditableAddOsStatFunc(aPath)
	if pathErr != nil {
		if os.IsNotExist(pathErr) {
			return false, false, nil
		}
		return false, false, pathErr
	}

	return true, pathInfo.IsDir(), nil
}
