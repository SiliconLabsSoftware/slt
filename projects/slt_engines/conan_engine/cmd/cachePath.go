/*******************************************************************************
 * @file
 * @brief Conan cache queries for export and installed package paths.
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

/*
Purpose: get the 'exports' or 'package' path to a package's installation within CONAN_HOME cache directory, e.g. ~/.silabs/slt/installs/conan/p/

Conan Command Examples:
# 'Package' Path - directory with package content, e.g. SDK files, GCC executables, etc
> conan.exe cache path -f json simplicity-sdk/2025.6.0@silabs:b41be307c3591d551005764399eab73229840eb4
{"cache_path": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl34b44a756bd4a\\p"}

# 'Exports' Path - directory with package recipe conanfile.py
> conan.exe cache path -f json wiseconnect/3.5.0@silabs#767deb1af2c77066c68503a6f1b841a9
{"cache_path": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\wisecbc4b4ea4bb204\\e"}

# SLT Installed Packages - list all installed packages and their paths
> slt installedpkgs
{"installed_packages": [{"conan_pkg_ref": "wiseconnect/3.5.0@silabs#767deb1af2c77066c68503a6f1b841a9", "path": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\wisecbc4b4ea4bb204\\e"}, {"conan_pkg_ref": "simplicity-sdk/2025.6.0@silabs:b41be307c3591d551005764399eab73229840eb4", "path": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl34b44a756bd4a\\p"}]}
*/
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const ERR_MSG_CACHE_PATH_MISSING_PKG_ID string = "no package ID provide for command"
const ERR_MSG_CACHE_PATH_NO_REV string = "package ID missing recipe revision or conan package ID"
const ERR_MSG_CACHE_PATH_CMD_FAIL string = "failed to get '%s' path. Reason: %v"
const ERR_MSG_CACHE_PATH_JSON_ERR string = "failed to parse '%s' path from json. Reason: %v / Json: \n'%s'"
const ERR_MSG_INSTALLED_PATHS_CMD_FAIL string = "failed to get all installed packages' paths. Reason: %v"
const ERR_MSG_INSTALLED_PATHS_JSON_ERR string = "failed to parse all installed packages' paths from json. Reason: %v / Json: \n'%s'"

// pointers to function to override duing unit tests
var (
	cachePathBuildCmdFunc = BuildConanCachePathCmd
)

// ================ CACHE PATH CMD ================

/*
Create command args
@param mainArgs

	packageId string with package ID
		For 'exports' path, include recipe revision in package ID, e.g. wiseconnect/3.5.0@silabs#767deb1af2c77066c68503a6f1b841a9
		For 'package' path, include conan package id in package ID, e.g. wiseconnect/3.5.0@silabs:a4443aa2178320ab295ab6240695978ff5f24855
	IsInitialize - initialize conan configs at CONAN_HOME; when executed
		as sub-command of another command, set to false
	IsSuppressOutput - for true, print output to stdout. on false, do not
		write to stdout; used when executed as sub-command of another command.

@return on success, nil for error; on failure, reason for error
*/
func ExecuteCachePathCmd(mainArgs CachePathArgs) *CachePathOutput {

	ConanLog("Begin executing 'cache path' command. %v\n", mainArgs.toString())

	var output CachePathOutput
	output.Path = ""
	output.Errors = make([]string, 0)

	// validate pkg ID
	if len(mainArgs.PackageId) == 0 {
		ConanLogError("Error: %s\n", ERR_MSG_CACHE_PATH_MISSING_PKG_ID)
		output.Errors = append(output.Errors, ERR_MSG_CACHE_PATH_MISSING_PKG_ID)
		return &output
	}

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	if mainArgs.IsInitialize {
		InitializeConanHomeDir()
	}

	// VERIFY package ID has recipe rev or conan package ID
	// example: wiseconnect/3.5.0@silabs#<recipeRevision>:<conanPackageID>

	var pkgRef ConanPkgRef
	pkgRef.load(mainArgs.PackageId)
	hasRecipeRev := pkgRef.hasRecipeRevision()
	hasPkgFolder := pkgRef.hasConanPkgId()

	ConanLog("Package - hasRecipeRev: %t / hasPkgFolder: %t / ConanPkgRef: '%v'\n", hasRecipeRev, hasPkgFolder, pkgRef)

	if !hasRecipeRev && !hasPkgFolder {
		errMsg := fmt.Sprintf("%s. Package ID: %s", ERR_MSG_CACHE_PATH_NO_REV, mainArgs.PackageId)
		ConanLogError("Error: %s\n", errMsg)
		output.Errors = append(output.Errors, errMsg)
		return &output
	}

	pathType := "exports" // path for recipe revision
	if hasPkgFolder {
		pathType = "package" // path for conan package ID
	}

	// BUILD command with args
	var cmdArgs []string
	if err := cachePathBuildCmdFunc(&cmdArgs, mainArgs.PackageId); err != nil {
		argsAndErrMsg := fmt.Sprintf("Args: %v\nError: %v", strings.Join(cmdArgs, " "), err.Error())
		ConanLogError("Error building args for '%s cache path' command.\n%v\n", pathType, argsAndErrMsg)

		output.Errors = append(output.Errors, err.Error())

		return &output
	}

	// EXECUTE: leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	// HANDLE error executing command, e.g. conan exe not found
	if cmdExecuteError != nil {
		if !mainArgs.IsSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdExecuteError, showEmptyResult)
		}
		ConanLogError("Error executing 'cache path' command. Error: %v\n", cmdExecuteError)

		output.Errors = append(output.Errors, cmdExecuteError.Error())

		return &output
	}

	// PROCESS output for success or failure
	cmdOutput, cmdOutputErr := processCachePathCmdOutput(cmdStdoutStderr, pathType)

	// HANDLE cmd failure
	if cmdOutputErr != nil {
		if !mainArgs.IsSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdOutputErr, showEmptyResult)
		}
		ConanLogError("Error executing 'cache path' command. Error: %v\n", cmdOutputErr)

		output.Errors = append(output.Errors, cmdOutputErr.Error())

		return &output
	}

	// HANDLE cmd success
	ConanLog("Conan 'Cache Path' for package '%s' / path: %v\n",
		mainArgs.PackageId, cmdOutput)
	output.Path = cmdOutput

	return &output
}

// -------- BUILD CMD --------

/*
Create command args
@param cmdArgs pointer to array with command args
@param packageId string with package ID.

	For exports path, include receip rev in package ID, e.g. wiseconnect/3.5.0@silabs#767deb1af2c77066c68503a6f1b841a9
	For folder path, include conan package id in package ID, e.g. wiseconnect/3.5.0@silabs:a4443aa2178320ab295ab6240695978ff5f24855

@return on success, nil for error; on failure, reason for error
*/
func BuildConanCachePathCmd(cmdArgs *[]string, packageId string) error {
	//confirm required input is provided
	if len(packageId) == 0 {
		return errors.New(ERR_MSG_CACHE_PATH_MISSING_PKG_ID)
	}

	*cmdArgs = append(*cmdArgs, "cache", "path", "-f", "json", packageId)

	return nil
}

/*
Process output for success or failure status

@param cmdStdoutStderr conan command stdout & stderr output
@param pathType type of cache path: exports, package
@return on success, cache path and nil for error; on failure, empty string
and error with cause for failure
*/
func processCachePathCmdOutput(cmdStdoutStderr string, pathType string) (string, error) {
	cmdOutput := strings.TrimSpace(cmdStdoutStderr)
	cmdOutputLc := strings.ToLower(cmdOutput)
	// FAILURE
	if strings.Contains(cmdOutputLc, "error") {
		err := fmt.Errorf(ERR_MSG_CACHE_PATH_CMD_FAIL, pathType, cmdStdoutStderr)
		return "", err
	}

	// SUCCESS convert json to object
	var jsonData CachePathCmdOutput

	jsonErr := json.Unmarshal([]byte(cmdOutput), &jsonData)
	if jsonErr != nil {
		err := fmt.Errorf(ERR_MSG_CACHE_PATH_JSON_ERR, pathType, jsonErr, cmdOutput)
		return "", err
	}

	return jsonData.CachePath, nil
}

// ----------- ARGS -----------
type CachePathArgs struct {
	PackageId        string
	IsInitialize     bool
	IsSuppressOutput bool
}

func (c *CachePathArgs) toString() string {
	return fmt.Sprintf(`Cache Path Args:
PackageId: %s
IsInitialize: %t
IsSuppressOutput: %t`, c.PackageId, c.IsInitialize, c.IsSuppressOutput)
}

// ---------- CMD OUTPUT ---------

// struct for output
type CachePathOutput struct {
	Path   string   `json:"path"`
	Errors []string `json:"errors"`
}

// --------- CONAN CMD OUTPUT -------
type CachePathCmdOutput struct {
	CachePath string `json:"cache_path"`
}

// ================ SLT INSTALLEDPKGSPATHS CMD ================

/*
Get all installed package paths using custom command 'slt installedpkgspaths'
defined in {CONAN_HOME}/extensions/commands/cmd_slt.py

@param mainArgs arguments for command
@return on success, object with map of installed package paths; on failure, nil
*/
func GetAllInstallPackagePaths(mainArgs InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput {

	ConanLog("Begin executing 'slt installedpkgspaths' command. %v\n", mainArgs.toString())

	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	output.Errors = make([]string, 0)

	// validate test values
	if CONAN_TESTS_RUNNING && mainArgs.TestValues != nil {
		ConanLog("Test values provided: %v\n", mainArgs.TestValues)
		output.InstalledPackages = mainArgs.TestValues
		return output
	}

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	if mainArgs.IsInitialize {
		InitializeConanHomeDir()
	}

	// BUILD command
	var cmdArgs []string
	cmdArgs = append(cmdArgs, "slt", "installedpkgspaths")

	// EXECUTE: leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	// HANDLE error executing command, e.g. conan exe not found
	if cmdExecuteError != nil {
		if !mainArgs.IsSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdExecuteError, showEmptyResult)
		}
		ConanLogError("Error executing 'slt installedpkgspaths' command. Error: %v\n", cmdExecuteError)

		output.Errors = append(output.Errors, cmdExecuteError.Error())

		return output
	}

	// PROCESS output for success or failure
	cmdOutput, cmdOutputErr := processAllInstalledPkgsPathsCmdOutput(cmdStdoutStderr)

	// HANDLE cmd failure
	if cmdOutputErr != nil {
		if !mainArgs.IsSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdOutputErr, showEmptyResult)
		}
		ConanLogError("Error processing 'slt installedpkgspaths' command output. Error: %v\n", cmdOutputErr)

		output.Errors = append(output.Errors, cmdOutputErr.Error())

		return output
	}

	// HANDLE cmd success
	ConanLog("Command 'slt installedpkgspaths' has %d installed packages\n", len(cmdOutput))
	output.InstalledPackages = cmdOutput

	return output
}

/*
Process output for success or failure status

@param cmdStdoutStderr conan command stdout & stderr output
@return on success, map of installed package paths; on failure, nil
*/
func processAllInstalledPkgsPathsCmdOutput(cmdStdoutStderr string) ([]ConanPkgRef, error) {
	// validate input
	if len(cmdStdoutStderr) == 0 {
		return nil, fmt.Errorf(ERR_MSG_INSTALLED_PATHS_JSON_ERR, "no data found in output", cmdStdoutStderr)
	}

	cmdOutput := strings.TrimSpace(cmdStdoutStderr)
	cmdOutputLc := strings.ToLower(cmdOutput)
	// verify failure
	if strings.Contains(cmdOutputLc, "error") {
		return nil, fmt.Errorf(ERR_MSG_INSTALLED_PATHS_CMD_FAIL, cmdStdoutStderr)
	}

	// Extract JSON
	allInstalledPkgsPathsContent := parseAllInstalledPkgsPathsContentFromOutput(cmdOutput)
	if len(allInstalledPkgsPathsContent) == 0 {
		return nil, fmt.Errorf(ERR_MSG_INSTALLED_PATHS_JSON_ERR, "no data found in output", cmdStdoutStderr)
	}

	// Parse JSON
	var data map[string]string
	jsonErr := json.Unmarshal([]byte(allInstalledPkgsPathsContent), &data)
	if jsonErr != nil {
		return nil, fmt.Errorf(ERR_MSG_INSTALLED_PATHS_JSON_ERR, "malformed json or unexpected stdout data", jsonErr)
	}

	// Convert JSON to map
	var output []ConanPkgRef
	output = make([]ConanPkgRef, 0)
	for pkgId, path := range data {
		var ref ConanPkgRef
		ref.load(pkgId)
		ref.InstallPath = path
		output = append(output, ref)
	}

	return output, nil
}

/*
Parse and extract JSON string with installed packages paths data from output.

NB: output begins with conan status followed by delimiter
(see variable DEPS_CONTENT_BEGIN_DELIMITER) followed by
JSON string with installed packages paths data.

@return JSON string with installed packages paths data extracted from output; empty
string if invalid input or error occurred during extraction
*/
func parseAllInstalledPkgsPathsContentFromOutput(output string) string {
	// validate input
	if len(output) == 0 {
		return ""
	}
	// find delimiter that is followed by JSON string with installed packages paths data
	delimiterIndex := strings.Index(output, DEPS_CONTENT_BEGIN_DELIMITER)

	jsonContent := ""
	if delimiterIndex > -1 {
		// extract JSON string from output starting after delimiter
		jsonContent = output[delimiterIndex+len(DEPS_CONTENT_BEGIN_DELIMITER):]
	} else {
		// if no delimiter found, try to find JSON string manually
		jsonStartIndex := strings.Index(output, "{")
		if jsonStartIndex >= 0 {
			jsonContent = output[jsonStartIndex:]
		}
	}

	return jsonContent
}

// --------- INSTALLED PKGS PATHS - ARGS -------
type InstalledPkgsPathsArgs struct {
	IsInitialize     bool
	IsSuppressOutput bool
	TestValues       []ConanPkgRef
}

func (i *InstalledPkgsPathsArgs) toString() string {
	return fmt.Sprintf(`Installed Packages Paths Args:
IsInitialize: %t
IsSuppressOutput: %t`, i.IsInitialize, i.IsSuppressOutput)
}

// --------- INSTALLED PKGS PATHS - JSON OUTPUT -------
//type InstalledPkgsPathsOutput struct {
//	Data map[string]string
//}

// ---------- INSTALLED PKGS PATHS - CMD OUTPUT ---------
type AllInstalledPkgsPathsOutput struct {
	InstalledPackages []ConanPkgRef `json:"installed_packages"` // array of installed packages with their paths
	Errors            []string      `json:"errors"`
}

// --------- INSTALLED PKGS PATHS - CMD DATA -------
//type InstallPackagePath struct {
//	ConanPkgRef ConanPkgRef
//}
