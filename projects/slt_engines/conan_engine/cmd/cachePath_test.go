/*******************************************************************************
 * @file
 * @brief Tests Conan cache queries for export and installed package paths.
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

package cmd

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestCachePath_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

func TestCachePath_ExecuteCachePathCmd_Error_InvalidPkgId(t *testing.T) {

	cachePathArgs := CachePathArgs{PackageId: "",
		IsInitialize:     false,
		IsSuppressOutput: true}
	cachePathOutput := ExecuteCachePathCmd(cachePathArgs)

	if len(cachePathOutput.Path) != 0 {
		t.Errorf("Expected path to be empty. Path: %v\n", cachePathOutput.Path)
	}

	if len(cachePathOutput.Errors) != 1 {
		t.Errorf("Expected error for invalid package ID. Errors: %v\n", cachePathOutput.Errors)
	}

	if len(cachePathOutput.Errors) == 1 && cachePathOutput.Errors[0] != ERR_MSG_CACHE_PATH_MISSING_PKG_ID {
		t.Errorf("Expected different error for invalid package ID. Expected: %s / Errors: %v\n",
			ERR_MSG_CACHE_PATH_MISSING_PKG_ID, cachePathOutput.Errors)
	}
}

func TestCachePath_ExecuteCachePathCmd_Error_MissingPkgRev(t *testing.T) {
	// Missing recipe rev and conan pkg ID, e.g. wiseconnect/3.5.0@silabs#<recipeRev>:<conanPkgId>
	cachePathArgs := CachePathArgs{PackageId: "wiseconnect/3.5.0@silabs",
		IsInitialize:     false,
		IsSuppressOutput: true}
	cachePathOutput := ExecuteCachePathCmd(cachePathArgs)

	if len(cachePathOutput.Path) != 0 {
		t.Errorf("Expected path to be empty. Path: %v\n", cachePathOutput.Path)
	}

	if len(cachePathOutput.Errors) != 1 {
		t.Errorf("Expected error for invalid package ID. Errors: %v\n", cachePathOutput.Errors)
	}

	if len(cachePathOutput.Errors) == 1 && !strings.Contains(cachePathOutput.Errors[0], ERR_MSG_CACHE_PATH_NO_REV) {
		t.Errorf("Expected different error for missing recipeRev and conan PKG ID.\nExpected: %s\nErrors: %v\n",
			ERR_MSG_CACHE_PATH_NO_REV, cachePathOutput.Errors)
	}
}

func TestCachePath_ExecuteCachePathCmd_Error_BuildCmdFail(t *testing.T) {
	// Missing recipe rev and conan pkg ID, e.g. wiseconnect/3.5.0@silabs#<recipeRev>:<conanPkgId>
	cachePathArgs := CachePathArgs{PackageId: "simplicity-sdk/2024.12.0@silabs:b41be307c3591d551005764399eab73229840eb4",
		IsInitialize:     false,
		IsSuppressOutput: true}

	// temporarily replace BuildConanCachePathCmd() function pointer with func that returns temp path
	expectedErrMsg := "error building command"
	originalFunc := cachePathBuildCmdFunc
	defer func() { cachePathBuildCmdFunc = originalFunc }()
	cachePathBuildCmdFunc = func(*[]string, string) error { return errors.New(expectedErrMsg) }

	cachePathOutput := ExecuteCachePathCmd(cachePathArgs)

	if len(cachePathOutput.Path) != 0 {
		t.Errorf("Expected path to be empty. Path: %v\n", cachePathOutput.Path)
	}

	if len(cachePathOutput.Errors) != 1 {
		t.Errorf("Expected error for invalid package ID. Errors: %v\n", cachePathOutput.Errors)
	}

	if len(cachePathOutput.Errors) == 1 && !strings.Contains(cachePathOutput.Errors[0], "error building command") {
		t.Errorf("Expected error message to contain '%s'.\nActual Errors: %v\n",
			expectedErrMsg, cachePathOutput.Errors)
	}
}

func TestCachePath_ExecuteCachePathCmd_Fail_PkgNotInstalled(t *testing.T) {
	packageId := "simplicity-sdk/2024.12.0@silabs:b41be307c3591d551005764399eab73229840eb4"
	cachePathArgs := CachePathArgs{PackageId: packageId,
		IsInitialize:     false,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := `ERROR: Recipe 'simplicity-sdk/2024.12.0@silabs' not found`
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"cache", "path", "-f", "json", packageId}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	cachePathOutput := ExecuteCachePathCmd(cachePathArgs)

	pathType := "package"
	expectedErr := fmt.Errorf(ERR_MSG_CACHE_PATH_CMD_FAIL, pathType, stdoutSimulatedOutput1)

	if len(cachePathOutput.Errors) != 1 {
		t.Errorf("Expected error for package not found. Errors: %v\n", cachePathOutput.Errors)
	}

	if len(cachePathOutput.Errors) == 1 && !strings.EqualFold(cachePathOutput.Errors[0], expectedErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %v\nErrors: %v\n",
			expectedErr, cachePathOutput.Errors)
	}
}

func TestCachePath_ExecuteCachePathCmd_Fail_ConanExeNotFound(t *testing.T) {
	packageId := "simplicity-sdk/2024.12.0@silabs:b41be307c3591d551005764399eab73229840eb4"
	cachePathArgs := CachePathArgs{PackageId: packageId,
		IsInitialize:     false,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe cache path -f json <packageId>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := "conan executable not found"
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"cache", "path", "-f", "json", packageId}

	// EXECUTOR #1: create executor that simulates executing {conan.exe cache path -f json <packageId>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	cachePathOutput := ExecuteCachePathCmd(cachePathArgs)

	//pathType := "package"
	//expectedErr := fmt.Errorf(ERR_MSG_CACHE_PATH_CMD_FAIL, pathType, stdoutSimulatedOutput1)

	if len(cachePathOutput.Errors) != 1 {
		t.Errorf("Expected error for conan executable not found. Errors: %v\n", cachePathOutput.Errors)
	}

	if len(cachePathOutput.Errors) == 1 && !strings.EqualFold(cachePathOutput.Errors[0], conanSimulatedErrorMsg1) {
		t.Errorf("Expected error message to match.\nExpected: %v\nErrors: %v\n",
			conanSimulatedErrorMsg1, cachePathOutput.Errors)
	}
}

func TestCachePath_ExecuteCachePathCmd_Success_PkgPathFound(t *testing.T) {
	packageId := "simplicity-sdk/2025.6.2@silabs:9dac02514ee82df6dd58151c0c1905d99b7fbc42"
	packagePath := "/Users/username/.silabs/slt/installs/conan/p/simpleb526998f4a4d/p"
	cachePathArgs := CachePathArgs{PackageId: packageId,
		IsInitialize:     true,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := fmt.Sprintf(`{"cache_path": "%s"}`, packagePath)
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"cache", "path", "-f", "json", packageId}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	cachePathOutput := ExecuteCachePathCmd(cachePathArgs)

	if len(cachePathOutput.Errors) != 0 {
		t.Errorf("Expected no error for package.\nErrors: %v\n", cachePathOutput.Errors)
	}

	if !strings.EqualFold(cachePathOutput.Path, packagePath) {
		t.Errorf("Expected paths to match.\nExpected: %v\nActual: %v\n",
			packagePath, cachePathOutput.Path)
	}
}

func TestCachePath_BuildConanCachePathCmd_Error_NoPkgId(t *testing.T) {
	packageId := ""
	cmdArgs := []string{}
	actual := BuildConanCachePathCmd(&cmdArgs, packageId)

	if actual == nil {
		t.Error("Expected error to be set, but was nil")
	}

	if !strings.Contains(actual.Error(), ERR_MSG_CACHE_PATH_MISSING_PKG_ID) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nErrors: %v\n",
			ERR_MSG_CACHE_PATH_MISSING_PKG_ID, actual.Error())
	}
}

func TestCachePath_ProcessCachePathCmdOutput_Error_ParseJsonFail(t *testing.T) {

	//malformed json - missing leading '{'
	cmdStdoutStderr := `"cache_path": "/Users/username/.silabs/slt/installs/conan/p/simpleb526998f4a4d/p"}`
	pathType := "package"

	_, actualErr := processCachePathCmdOutput(cmdStdoutStderr, pathType)

	if actualErr == nil {
		t.Error("Expected error to be set, but was nil")
	}

	if !strings.Contains(actualErr.Error(), "failed to parse") {
		t.Errorf("Expected error messages to match.\nExpected: %s\nErrors: %v\n",
			ERR_MSG_CACHE_PATH_MISSING_PKG_ID, actualErr.Error())
	}
}

// ======================= GetAllInstallPackagePaths =======================

/*
Test Case:  command fails when conan executable is not found
*/
func TestCachePath_GetAllInstallPackagePaths_Fail_ConanExeNotFound(t *testing.T) {

	cmdArgs := InstalledPkgsPathsArgs{
		IsInitialize:     false,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe slt installedpkgspaths}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := "conan executable not found"
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"slt", "installedpkgspaths"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe slt installedpkgspaths}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	pkgPathsOutput := GetAllInstallPackagePaths(cmdArgs)

	if len(pkgPathsOutput.Errors) != 1 {
		t.Errorf("Expected error for conan executable not found. Errors: %v\n", pkgPathsOutput.Errors)
	}

	if len(pkgPathsOutput.Errors) == 1 && !strings.EqualFold(pkgPathsOutput.Errors[0], conanSimulatedErrorMsg1) {
		t.Errorf("Expected error message to match.\nExpected: %v\nErrors: %v\n",
			conanSimulatedErrorMsg1, pkgPathsOutput.Errors)
	}
}

/*
Test Case:  command fails when custom command cmd_slt.py fails to execute due to syntax error
*/
func TestCachePath_GetAllInstallPackagePaths_Fail_InvalidCustomCmdScript(t *testing.T) {

	cmdArgs := InstalledPkgsPathsArgs{
		IsInitialize:     false,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe slt installedpkgspaths}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := `ERROR: Error loading custom command 'cmd_slt.py': '(' was never closed (cmd_slt.py, line 248)
'slt' is not a Conan command. See 'conan --help'.

ERROR: Unknown command 'slt'`
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"slt", "installedpkgspaths"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe slt installedpkgspaths}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	pkgPathsOutput := GetAllInstallPackagePaths(cmdArgs)

	if len(pkgPathsOutput.Errors) != 1 {
		t.Errorf("Expected error for conan executable not found. Errors: %v\n", pkgPathsOutput.Errors)
	}

	if !strings.Contains(pkgPathsOutput.Errors[0], "Error loading custom command") {
		t.Errorf("Expected error message to contain 'Error loading custom command'. Errors: %v\n", pkgPathsOutput.Errors)
	}
}

/*
Test Case:  command fails when malformed json is returned
*/
func TestCachePath_GetAllInstallPackagePaths_Fail_MalformedJson(t *testing.T) {

	cmdArgs := InstalledPkgsPathsArgs{
		IsInitialize:     false,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe slt installedpkgspaths}
	// progress is written to stderr and output is written to stdout
	// error: malformed json - missing closing '}'
	basePkgId := "base_sdk/2026.6.0@silabs#a804a13d1e8eac07aa3e2b923dd34b5e"
	basePkgPath := "/path/to/conan_home/base_c70f828aa62c7/p"
	bgapiPkgId := "bgapi_protocol/11.1.0-beta.1@silabs#90c8ea78c2591678a06cda5e6769658f5e6456bb"
	bgapiPkgPath := "/path/to/conan_home/bgapi7f012a7a5dd5b/p"
	stdoutSimulatedOutput1 := fmt.Sprintf(`{
"%s": "%s",
"%s": "%s"
`, basePkgId, basePkgPath, bgapiPkgId, bgapiPkgPath)
	stderrSimulatedOutput1 := "Found 2 pkg/version recipes matching */* in local cache"
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"slt", "installedpkgspaths"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe cache path -f json <packageId>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	pkgPathsOutput := GetAllInstallPackagePaths(cmdArgs)

	if len(pkgPathsOutput.Errors) != 1 {
		t.Errorf("Expected zero errors. Errors: %v\n", pkgPathsOutput.Errors)
	}

	if !strings.Contains(pkgPathsOutput.Errors[0], "failed to parse") {
		t.Errorf("Expected error message to match. Actual Errors: %v\n", pkgPathsOutput.Errors)
	}

}

/*
Test Case:  command succeeds when output does not contain delimiter -------- before JSON string
*/
func TestCachePath_GetAllInstallPackagePaths_Success_MissingOutputDelimiter(t *testing.T) {

	cmdArgs := InstalledPkgsPathsArgs{
		IsInitialize:     false,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe slt installedpkgspaths}
	// progress is written to stderr and output is written to stdout
	// error: output does not contain delimiter -------- before JSON string
	basePkgId := "base_sdk/2026.6.0@silabs#a804a13d1e8eac07aa3e2b923dd34b5e"
	basePkgPath := "/path/to/conan_home/base_c70f828aa62c7/p"
	bgapiPkgId := "bgapi_protocol/11.1.0-beta.1@silabs#90c8ea78c2591678a06cda5e6769658f5e6456bb"
	bgapiPkgPath := "/path/to/conan_home/bgapi7f012a7a5dd5b/p"
	stdoutSimulatedOutput1 := fmt.Sprintf(`{
"%s": "%s",
"%s": "%s"
}`, basePkgId, basePkgPath, bgapiPkgId, bgapiPkgPath)
	stderrSimulatedOutput1 := "Found 2 pkg/version recipes matching */* in local cache"
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"slt", "installedpkgspaths"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe cache path -f json <packageId>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	pkgPathsOutput := GetAllInstallPackagePaths(cmdArgs)

	if len(pkgPathsOutput.Errors) != 0 {
		t.Errorf("Expected zero errors. Errors: %v\n", pkgPathsOutput.Errors)
	}

	if len(pkgPathsOutput.InstalledPackages) != 2 {
		t.Errorf("Expected 2 installed packages. InstalledPackages: %v\n", pkgPathsOutput.InstalledPackages)
	}

	verifyInstalledPackages(t, pkgPathsOutput, basePkgId, basePkgPath, bgapiPkgId, bgapiPkgPath)
}

/*
Test Case:  command succeeds when output does not contain delimiter -------- before JSON string
*/
func TestCachePath_GetAllInstallPackagePaths_Success_WithOutputDelimiter(t *testing.T) {

	cmdArgs := InstalledPkgsPathsArgs{
		IsInitialize:     true,
		IsSuppressOutput: false}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe slt installedpkgspaths}
	// progress is written to stderr and output is written to stdout
	basePkgId := "base_sdk/2026.6.0@silabs#a804a13d1e8eac07aa3e2b923dd34b5e"
	basePkgPath := "/path/to/conan_home/base_c70f828aa62c7/p"
	bgapiPkgId := "bgapi_protocol/11.1.0-beta.1@silabs#90c8ea78c2591678a06cda5e6769658f5e6456bb"
	bgapiPkgPath := "/path/to/conan_home/bgapi7f012a7a5dd5b/p"
	stdoutSimulatedOutput1 := fmt.Sprintf(`--------
{
"%s": "%s",
"%s": "%s"
}`, basePkgId, basePkgPath, bgapiPkgId, bgapiPkgPath)
	stderrSimulatedOutput1 := "Found 2 pkg/version recipes matching */* in local cache"
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"slt", "installedpkgspaths"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe cache path -f json <packageId>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	pkgPathsOutput := GetAllInstallPackagePaths(cmdArgs)

	if len(pkgPathsOutput.Errors) != 0 {
		t.Errorf("Expected zero errors. Errors: %v\n", pkgPathsOutput.Errors)
	}

	if len(pkgPathsOutput.InstalledPackages) != 2 {
		t.Errorf("Expected 2 installed packages. InstalledPackages: %v\n", pkgPathsOutput.InstalledPackages)
	}

	verifyInstalledPackages(t, pkgPathsOutput, basePkgId, basePkgPath, bgapiPkgId, bgapiPkgPath)

}

/*
Test Case:  command fails when input is empty
*/
func TestCachePath_ProcessAllInstalledPkgsPathsCmdOutput_Error_EmptyInput(t *testing.T) {

	cmdStdoutStderr := ""
	_, actualErr := processAllInstalledPkgsPathsCmdOutput(cmdStdoutStderr)

	if actualErr == nil {
		t.Error("Expected error to be set, but was nil")
	}

	if !strings.Contains(actualErr.Error(), "no data found in output") {
		t.Errorf("Expected error messages to match.\nExpected: %s\nErrors: %v\n",
			ERR_MSG_INSTALLED_PATHS_JSON_ERR, actualErr.Error())
	}
}

/*
Test Case:  empty input returns empty string
*/
func TestCachePath_ParseAllInstalledPkgsPathsContentFromOutput_EmptyInput(t *testing.T) {

	cmdStdoutStderr := ""
	output := parseAllInstalledPkgsPathsContentFromOutput(cmdStdoutStderr)

	if output != "" {
		t.Errorf("Expected output to be empty, but was not. Output: %s\n", output)
	}
}

/*
Test TearDown: create and setup resources for tests
*/
func TestCachePath_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// -------- HELPER FUNCTIONS --------
func verifyInstalledPackages(t *testing.T, pkgPathsOutput AllInstalledPkgsPathsOutput,
	basePkgId string, basePkgPath string, bgapiPkgId string, bgapiPkgPath string) {

	for _, installedPkg := range pkgPathsOutput.InstalledPackages {
		if installedPkg.Name == "base_sdk" {
			if installedPkg.getPkgIdStr(false, true, false) != basePkgId {
				t.Errorf("Expected installed package ID to match. InstalledPackage: %v\n", installedPkg)
			}
			if installedPkg.InstallPath != basePkgPath {
				t.Errorf("Expected installed package path to match. InstalledPackage: %v\n", installedPkg)
			}
		} else if installedPkg.Name == "bgapi_protocol" {
			if installedPkg.getPkgIdStr(false, true, false) != bgapiPkgId {
				t.Errorf("Expected installed package ID to match. InstalledPackage: %v\n", installedPkg)
			}
			if installedPkg.InstallPath != bgapiPkgPath {
				t.Errorf("Expected installed package path to match. InstalledPackage: %v\n", installedPkg)
			}
		} else {
			t.Errorf("Expected installed package name to match. InstalledPackage: %v\n", installedPkg)
		}
	}
}
