/*******************************************************************************
 * @file
 * @brief Tests dependency graph queries for Conan package references.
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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slt/slt_libs/engine_data"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

/*
Test Setup: create and setup resources for tests
*/
func TestDependencies_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
System Level Test: get dependencies for one package successfully and
show progress for command
*/
func TestDependencies_SystemTest_WithProgress_Success(t *testing.T) {
	ids := "gecko-sdk/2024.6.0-0.dev@silabs"

	dependenciesIds = ids
	//isShowProgress := true
	dependenciesShowProgress = true
	stdoutSimulatedOutput := GetDeps_WithProgress_Success_DepsFoundResults()
	stderrSimulatedOutput := GetDeps_WithProgress_Success_RawProgressStatusOutput()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", ids, "--show-progress", "--check-updates", "--initialize", "--remotes", "https://test/remote-1|https://test/remote-2"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	//expectedOutputStrings := []string{"Error: either id or ref must be specified"}
	expectedOutputStrings := []string{}

	// set to non-empty value to trigger collecting success output
	TestDeps_SuccessOutput = "collect dependencies output"

	// use system level tester to execute {conan.exe dependencies} command
	RootSystemLevelTester(args, expectedOutputStrings, t)

	assert.False(t, dependenciesExecutionTime.IsZero(), "Expected dependenciesExecutionTime to be non-zero if show progress is true")

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestDeps_SuccessOutput) == 0 {
		t.Error("Expected Deps status message to non-empty on success")
	}
	if !strings.EqualFold(TestDeps_SuccessOutput, GetDeps_WithProgress_Success_FinalProcessedResults()) {
		t.Errorf("Expected deps success output to have match.\nExpected: %s\nActual: %s\n",
			TestDeps_SuccessOutput, GetDeps_WithProgress_Success_FinalProcessedResults())
	}

	//Confirm Progress
	if TestDeps_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}
	isInitialize := true
	if !strings.EqualFold(GetDeps_ProgressOutput(isInitialize), TestDeps_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n~~~ Expected output ~~~n'%s'\n~~~ Actual Output ~~~\n'%s'\n",
			GetDeps_ProgressOutput(isInitialize), TestDeps_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestDeps_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestDeps_ProgressStderr_Logger.String())
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()

}

/*
System Level Test: get dependencies for packages with version ranges successfully and
show progress for command
*/
func TestDependencies_SystemTest_IDsWithVersionRanges_Success(t *testing.T) {
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs|force;simplicity-sdk/>=2025.12.2 <2026.6.3@silabs|prerelease"

	//isShowProgress := true
	//dependenciesShowProgress = true
	stdoutSimulatedOutput := GetDeps_RefsWithVersionRanges_Stdout_Success()
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"dependencies", "--id", ids, "https://test/remote-1|https://test/remote-2"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	//expectedOutputStrings := []string{"Error: either id or ref must be specified"}
	expectedOutputStrings := []string{}

	// set to non-empty value to trigger collecting success output
	TestDeps_SuccessOutput = "collect dependencies output"

	// use system level tester to execute {conan.exe dependencies} command
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestDeps_SuccessOutput) == 0 {
		t.Error("Expected Deps status message to non-empty on success")
	}
	if !strings.EqualFold(TestDeps_SuccessOutput, GetDeps_RefsWithVersionRanges_Output_Success()) {
		t.Errorf("Expected deps success output to have match.\nExpected: %s\nActual: %s\n",
			GetDeps_RefsWithVersionRanges_Output_Success(), TestDeps_SuccessOutput)
	}

	// Confirm Error output
	if TestDeps_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestDeps_ProgressStderr_Logger.String())
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()

}

/*
System Level Test: get dependencies for packages with version ranges successfully
using --id-file instead of --id and writing JSON output to --output-file
*/
func TestDependencies_SystemTest_IDsWithVersionRanges_Success_IdFile_OutputFile(t *testing.T) {
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs|force;simplicity-sdk/>=2025.12.2 <2026.6.3@silabs|prerelease"

	tempDir := slttestlib.TempDir(t)
	idFilePath := filepath.Join(tempDir, "deps_ids.txt")
	writeErr := os.WriteFile(idFilePath, []byte(ids), 0644)
	if writeErr != nil {
		t.Fatalf("Failed to write id-file for test: %v", writeErr)
	}

	outputFilePath := filepath.Join(tempDir, "dependencies_output.json")

	stdoutSimulatedOutput := GetDeps_RefsWithVersionRanges_Stdout_Success()
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"dependencies", "--id-file", idFilePath, "--output-file", outputFilePath, "https://test/remote-1|https://test/remote-2"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	expectedOutputStrings := []string{}

	TestDeps_SuccessOutput = "collect dependencies output"

	RootSystemLevelTester(args, expectedOutputStrings, t)

	if len(TestDeps_SuccessOutput) == 0 {
		t.Error("Expected Deps status message to non-empty on success")
	}
	if !strings.EqualFold(TestDeps_SuccessOutput, GetDeps_RefsWithVersionRanges_Output_Success()) {
		t.Errorf("Expected deps success output to have match.\nExpected: %s\nActual: %s\n",
			GetDeps_RefsWithVersionRanges_Output_Success(), TestDeps_SuccessOutput)
	}

	fileContents, readErr := os.ReadFile(outputFilePath)
	if readErr != nil {
		t.Fatalf("Expected output file to exist and be readable, got error: %v", readErr)
	}
	expectedJson := GetDeps_RefsWithVersionRanges_Output_Success()
	if !strings.EqualFold(string(fileContents), expectedJson) {
		t.Errorf("Expected output file contents to match dependencies JSON.\nExpected: %s\nActual: %s\n",
			expectedJson, string(fileContents))
	}
	if !strings.EqualFold(string(fileContents), TestDeps_SuccessOutput) {
		t.Errorf("Expected output file contents to match TestDeps_SuccessOutput.\nExpected: %s\nActual: %s\n",
			TestDeps_SuccessOutput, string(fileContents))
	}

	if TestDeps_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestDeps_ProgressStderr_Logger.String())
	}

	Reset_Deps_Test_GlobalVars()

}

/*
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestDependencies_InvalidFlagArgs(t *testing.T) {
	args := []string{"dependencies", "--ids", "pkgID1;pkgID2"}
	expectedOutputStrings := []string{"Error: unknown flag: --ids", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Unit Test: test error when zero package IDs provided to BuildConanSltDependenciesCmd()
*/
func TestDependencies_BuildConanSltDependenciesCmd_Error_EmptyRecipePath(t *testing.T) {
	// create array of package IDs for command
	//var pkgs []ConanPkgRef

	// execute method to test behavior
	var cmdBldr []string
	isCheckForUpdates := false
	isUpdate := false
	profileFilename := ""
	recipeFilePath := ""
	conanLockfilePath := ""
	slconfDir := ""
	useCompilerSettings := []string{}
	isOffline := false
	cmdErr := BuildConanSltDependenciesCmd(&cmdBldr, isCheckForUpdates,
		isUpdate, profileFilename, recipeFilePath, slconfDir, useCompilerSettings, isOffline, conanLockfilePath)

	// verify correct results
	if errors.Is(cmdErr, nil) {
		t.Error("Expected cmd error to NOT be nil, but it was nil")
	}

	if !strings.EqualFold(ERR_MSG_RECIPE_PATH_EMPTY, cmdErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", zeroPkgIdsErrorMsg, cmdErr.Error())
	}
}

/*
Unit Test: test success when one package ID provided to BuildConanSltDependenciesCmd()
*/
func TestDependencies_BuildConanSltDependenciesCmd_Success(t *testing.T) {
	// create array with package IDs for command
	var pkgs []ConanPkgRef
	pkg1 := ConanPkgRef{Name: "gecko-sdk", Version: "~4", User: "silabs", Channel: "stable", Flags: []string{FLAG_PRERELEASE}, IsAll: false}
	pkgs = append(pkgs, pkg1)

	// execute method to test behavior
	var cmdBldr []string
	isCheckForUpdates := true
	isUpdate := true
	profileFilename := ""
	recipePath := "/path/to/recipe.py"
	conanLockfilePath := ""
	slconfDir := "/path/to/slconf"
	useCompilerSettings := []string{"toolchain=gcc", "compiler.version=14.2.rel1"}
	isOffline := false
	cmdErr := BuildConanSltDependenciesCmd(&cmdBldr, isCheckForUpdates,
		isUpdate, profileFilename, recipePath, slconfDir, useCompilerSettings, isOffline, conanLockfilePath)

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\n Error: %v\n", cmdErr)
	}
	expectedCmd := "slt dependencies --check-updates --update --profile default -s compiler=gcc -s compiler.version=14.2.rel1 -f " +
		DEPS_CMD_OUTPUT_FORMAT_DEFAULT + " " + recipePath + " --output-folder " + slconfDir
	actualCmd := strings.Join(cmdBldr, " ")
	if !strings.EqualFold(expectedCmd, actualCmd) {
		t.Errorf("Expected commands to match.\nExpected:'%s'\nActual: '%s'\n", expectedCmd, actualCmd)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test success when one package ID provided to BuildConanSltDependenciesCmd()
*/
func TestDependencies_BuildConanSltDependenciesCmd_Success_ProfileFilename(t *testing.T) {
	// set up args
	var cmdBldr []string
	isCheckForUpdates := true
	isUpdate := true
	profileFilename := OS_NAME_MAC + "_" + OS_ARCH_ARM64
	recipePath := "/path/to/recipe.py"
	conanLockfilePath := ""
	slconfDir := "/path/to/slconf"
	useCompilerSettings := []string{"toolchain=gcc", "compiler.version=14.2.rel1"}
	isOffline := false

	// execute method to test behavior
	cmdErr := BuildConanSltDependenciesCmd(&cmdBldr, isCheckForUpdates,
		isUpdate, profileFilename, recipePath, slconfDir, useCompilerSettings, isOffline, conanLockfilePath)

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\n Error: %v\n", cmdErr)
	}
	expectedCmd := strings.Join([]string{"slt", "dependencies", "--check-updates", "--update",
		"--profile", (OS_NAME_MAC + "_" + OS_ARCH_ARM64), "-s", "compiler=gcc",
		"-s", "compiler.version=14.2.rel1", "-f", DEPS_CMD_OUTPUT_FORMAT_DEFAULT, recipePath,
		"--output-folder", slconfDir}, " ")

	actualCmd := strings.Join(cmdBldr, " ")

	if !strings.EqualFold(expectedCmd, actualCmd) {
		t.Errorf("Expected commands to match.\nExpected:'%s'\nActual: '%s'\n", expectedCmd, actualCmd)
	}

	Reset_Deps_Test_GlobalVars()
}

// TestDependencies_BuildConanSltDependenciesCmd_Success_Offline verifies
// BuildConanSltDependenciesCmd adds --no-remote when isOffline is true.
func TestDependencies_BuildConanSltDependenciesCmd_Success_Offline(t *testing.T) {
	// set up command builder inputs for offline mode
	var cmdBldr []string
	isCheckForUpdates := false
	isUpdate := false
	profileFilename := ""
	recipePath := "/path/to/recipe.py"
	conanLockfilePath := ""
	slconfDir := ""
	useCompilerSettings := []string{}
	isOffline := true

	// execute method to test behavior
	cmdErr := BuildConanSltDependenciesCmd(&cmdBldr, isCheckForUpdates,
		isUpdate, profileFilename, recipePath, slconfDir, useCompilerSettings, isOffline, conanLockfilePath)

	// verify command includes --no-remote after format flag and before recipe path
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\n Error: %v\n", cmdErr)
	}
	expectedCmd := "slt dependencies --profile default -f " + DEPS_CMD_OUTPUT_FORMAT_DEFAULT + " --no-remote " + recipePath
	actualCmd := strings.Join(cmdBldr, " ")
	if !strings.EqualFold(expectedCmd, actualCmd) {
		t.Errorf("Expected commands to match.\nExpected:'%s'\nActual: '%s'\n", expectedCmd, actualCmd)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: validate BuildConanSltDependenciesCmd() includes a provided
conan lockfile path in the command arguments
*/
func TestDependencies_BuildConanSltDependenciesCmd_Success_Lockfile(t *testing.T) {
	// 1. set up command builder inputs with a lockfile path
	var cmdBldr []string
	recipePath := "/path/to/recipe.py"
	conanLockfilePath := "/path/to/conan.lock"

	// 2. build the dependencies command
	cmdErr := BuildConanSltDependenciesCmd(&cmdBldr, false, false, "", recipePath,
		"", []string{}, false, conanLockfilePath)

	// 3. confirm the lockfile arguments appear before the recipe path
	if cmdErr != nil {
		t.Errorf("Expected nil error. Actual: %v\n", cmdErr)
	}
	expectedCmd := "slt dependencies --profile default -f " + DEPS_CMD_OUTPUT_FORMAT_DEFAULT +
		" --lockfile " + conanLockfilePath + " " + recipePath
	actualCmd := strings.Join(cmdBldr, " ")
	if actualCmd != expectedCmd {
		t.Errorf("Expected commands to match.\nExpected: %s\nActual: %s\n", expectedCmd, actualCmd)
	}
}

/*
Unit Test: validate SetupConanLockfile() returns no lockfile when dependencies
are not provided
*/
func TestDependencies_SetupConanLockfile_EmptyDependencies(t *testing.T) {
	// 1. create install parameters without lockfile dependencies
	installParams := &installParams{deps: ""}
	testValues := CreateDefaultDepsTestValues()

	// 2. set up the lockfile
	conanLockfilePath, conanLockfileErr := SetupConanLockfile(installParams, testValues, "conanfile.py", nil)

	// 3. confirm no lockfile data or error is returned
	if conanLockfileErr != nil {
		t.Errorf("Expected nil error. Actual: %v\n", conanLockfileErr)
	}
	if conanLockfilePath != "" || testValues.conanLockfileContent != "" || testValues.conanLockfilePath != "" {
		t.Errorf("Expected empty lockfile values.\nPath: %s\nContent: %s\nTest Path: %s\n",
			conanLockfilePath, testValues.conanLockfileContent, testValues.conanLockfilePath)
	}
}

/*
Unit Test: validate SetupConanLockfile() rejects dependency values that cannot
be parsed into package references
*/
func TestDependencies_SetupConanLockfile_InvalidDependencies(t *testing.T) {
	// 1. create install parameters with whitespace-only dependencies
	installParams := &installParams{deps: "   "}
	testValues := CreateDefaultDepsTestValues()

	// 2. set up the lockfile
	conanLockfilePath, conanLockfileErr := SetupConanLockfile(installParams, testValues, "conanfile.py", nil)

	// 3. confirm the missing dependency error
	if conanLockfileErr == nil {
		t.Error("Expected error, but it was nil")
	} else if !strings.Contains(conanLockfileErr.Error(), engine_data.ERR_MSG_CONAN_DEPS_FILE_READ_FAILED) {
		t.Errorf("Expected error message to contain message.\nExpected: %s\nActual: %s\n",
			engine_data.ERR_MSG_CONAN_DEPS_FILE_READ_FAILED, conanLockfileErr.Error())
	}

	// 4. confirm empty lockfile values
	if conanLockfilePath != "" || testValues.conanLockfileContent != "" || testValues.conanLockfilePath != "" {
		t.Errorf("Expected empty lockfile values.\nPath: %s\nContent: %s\nTest Path: %s\n",
			conanLockfilePath, testValues.conanLockfileContent, testValues.conanLockfilePath)
	}
}

/*
Unit Test: validate SetupConanLockfile() returns an error when creating
lockfile content fails
*/
func TestDependencies_SetupConanLockfile_ContentError(t *testing.T) {
	// 1. replace the lockfile content creator with an error return
	expectedErr := errors.New("failed to create lockfile content")
	originalFunc := CreateConanLockfileContentFunc
	defer func() { CreateConanLockfileContentFunc = originalFunc }()
	CreateConanLockfileContentFunc = func(_ []ConanPkgRef, _ []ConanPkgRef, _ []ConanPkgRef, _ string) (string, error) {
		return "", expectedErr
	}

	// 2. create dependencies array
	depsArr := createTestDependenciesArray()

	// 3. create dependencies file
	depsFilePath, err := createTestDependenciesFile(depsArr, t)
	if err != nil {
		t.Errorf("Expected nil error. Actual: %v\n", err)
	}
	defer func() {
		if err := os.Remove(depsFilePath); err != nil {
			t.Errorf("Expected nil error. Actual: %v\n", err)
		}
	}()

	// 4. create install parameters
	installParams := &installParams{deps: depsFilePath}
	testValues := CreateDefaultDepsTestValues()

	// 5. set up the lockfile
	conanLockfilePath, conanLockfileErr := SetupConanLockfile(installParams, testValues, "conanfile.py", nil)

	// 6. confirm the wrapped error
	if conanLockfileErr == nil || !strings.Contains(conanLockfileErr.Error(), expectedErr.Error()) {
		t.Errorf("Expected lockfile content error. Actual: %v\n", conanLockfileErr)
	}

	// 7. confirm empty lockfile values
	if conanLockfilePath != "" || testValues.conanLockfileContent != "" || testValues.conanLockfilePath != "" {
		t.Errorf("Expected empty lockfile values.\nPath: %s\nContent: %s\nTest Path: %s\n",
			conanLockfilePath, testValues.conanLockfileContent, testValues.conanLockfilePath)
	}
}

/*
Unit Test: validate SetupConanLockfile() returns an error when writing the
lockfile fails after content is generated
*/
func TestDependencies_SetupConanLockfile_WriteError(t *testing.T) {
	// 1. replace the lockfile writer with an error return
	expectedErr := errors.New("failed to write conan lockfile")
	originalFunc := CreateConanLockfileFunc
	defer func() { CreateConanLockfileFunc = originalFunc }()
	CreateConanLockfileFunc = func(_ string, _ string) (string, error) {
		return "", expectedErr
	}

	// 2. create dependencies array
	depsArr := createTestDependenciesArray()

	// 3. create dependencies file
	depsFilePath, err := createTestDependenciesFile(depsArr, t)
	if err != nil {
		t.Errorf("Expected nil error. Actual: %v\n", err)
	}
	defer func() {
		if err := os.Remove(depsFilePath); err != nil {
			t.Errorf("Expected nil error. Actual: %v\n", err)
		}
	}()

	// 4. create install parameters
	installParams := &installParams{deps: depsFilePath}
	testValues := CreateDefaultDepsTestValues()

	// 5. set up the lockfile
	conanLockfilePath, conanLockfileErr := SetupConanLockfile(installParams, testValues, "conanfile.py", nil)

	// 6. confirm the write error and captured lockfile content
	if conanLockfileErr == nil || !strings.Contains(conanLockfileErr.Error(), expectedErr.Error()) {
		t.Errorf("Expected lockfile write error. Actual: %v\n", conanLockfileErr)
	}
	if conanLockfilePath != "" || testValues.conanLockfilePath != "" {
		t.Errorf("Expected empty lockfile paths.\nPath: %s\nTest Path: %s\n",
			conanLockfilePath, testValues.conanLockfilePath)
	}
	if testValues.conanLockfileContent == "" {
		t.Error("Expected generated lockfile content, but it was empty")
	}
}

/*
Unit Test: validate SetupConanLockfile() creates and captures a lockfile for
revision-pinned dependencies
*/
func TestDependencies_SetupConanLockfile_Success(t *testing.T) {
	// 1. create a recipe path and lockfile dependencies
	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "conanfile.py")

	// 2. create dependencies array
	depsArr := createTestDependenciesArray()

	// 3. create dependencies file
	depsFilePath, err := createTestDependenciesFile(depsArr, t)
	if err != nil {
		t.Errorf("Expected nil error. Actual: %v\n", err)
	}
	defer func() {
		if err := os.Remove(depsFilePath); err != nil {
			t.Errorf("Expected nil error. Actual: %v\n", err)
		}
	}()

	// 4. create install parameters
	installParams := &installParams{deps: depsFilePath}
	testValues := CreateDefaultDepsTestValues()

	// 5. set up the lockfile
	conanLockfilePath, conanLockfileErr := SetupConanLockfile(installParams, testValues, recipePath, nil)

	// 6. confirm the returned and captured lockfile paths
	expectedPath := filepath.Join(tempDir, "conan.lock")
	if conanLockfileErr != nil {
		t.Errorf("Expected nil error. Actual: %v\n", conanLockfileErr)
	}
	if conanLockfilePath != expectedPath || testValues.conanLockfilePath != expectedPath {
		t.Errorf("Expected lockfile paths to match.\nExpected: %s\nActual: %s\nTest Path: %s\n",
			expectedPath, conanLockfilePath, testValues.conanLockfilePath)
	}

	// 7. confirm the captured lockfile content contains references in order
	previousIndex := -1
	for _, expectedRef := range depsArr {
		currentIndex := strings.Index(testValues.conanLockfileContent, "\""+expectedRef.Ref+"\"")
		if currentIndex == -1 {
			t.Errorf("Expected lockfile content to contain package reference: %s\n", expectedRef)
		} else if currentIndex <= previousIndex {
			t.Errorf("Expected package reference to follow the previous reference: %s\n", expectedRef)
		}
		previousIndex = currentIndex
	}
}

/*
Unit Test: test success when two package IDs provided to
CreateAndLogRecipe() in common.go
*/
func TestDependencies_CreateAndLogRecipe_Success_TwoPkgIDs(t *testing.T) {

	// create array with package IDs for command
	var pkgs []ConanPkgRef
	pkg1 := ConanPkgRef{Name: "7-zip", Version: "22.01", User: "", Channel: "", Flags: []string{}, IsAll: false}
	pkg2 := ConanPkgRef{Name: "gcc-arm-none-eabi", Version: "12.2.rel1", User: "silabs", Channel: "stable", Flags: []string{}, IsAll: false}
	pkgs = append(pkgs, pkg1)
	pkgs = append(pkgs, pkg2)

	// execute method to test behavior
	TestCommon_CreateRecipe_Contents = "capture recipe contents"
	recipeClassName := "DependenciesRecipe"
	recipeFilePath, cmdErr := CreateAndLogRecipe(pkgs, recipeClassName)

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\n Error: %v\n", cmdErr)
	}

	// 4. convert receipe contents from byte[] to string
	recipeContents := TestCommon_CreateRecipe_Contents

	// 5. test recipe for package ID: 7-zip/22.01@silabs/stable
	keyword := "self.requires(\"" + pkgs[0].getPkgId() + "\")"
	if !strings.Contains(recipeContents, keyword) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			keyword, recipeContents)
	}

	// 6. test recipe for package ID: gcc-arm-none-eabi/12.2.rel1@silabs/stable
	keyword = "self.requires(\"" + pkgs[1].getPkgId() + "\")"
	if !strings.Contains(recipeContents, keyword) {
		t.Errorf("Expected recipe file to contain: '%s'\nActualRecipe: %s\n",
			keyword, recipeContents)
	}

	// 7. verify class name is correct
	if !strings.Contains(recipeContents, recipeClassName) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			recipeClassName, recipeContents)
	}

	// 8. clean up - delete recipe file
	rmRecipeFileErr := os.Remove(recipeFilePath)
	if rmRecipeFileErr != nil {
		t.Errorf("Failed deleting recipe file. Error: %s\n", rmRecipeFileErr.Error())
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate both --os and --arch are specified for ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_Error_MissingArch(t *testing.T) {

	// set IDs and Refs - ID has no revision, which will trigger
	// adding --check-updates flag in command args
	pkgIds := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	refIds := "simplicity-sdk/2024.6.0-0.dev@silabs#f30a69505f26ff1a2e6177ddacad386c"

	// ensure variable is set to false before executing method
	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := OS_NAME_LINUX
	targetArch := ""
	testValues := CreateDefaultDepsTestValues()

	// execute method to test behavior
	ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	// confirm error msg match
	expectedErrMsg := fmt.Sprintf(ERR_MSG_COMMON_OS_ARCH_MISSING_TMPLT, "arch")
	if !strings.EqualFold(expectedErrMsg, testValues.errorOutput) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nAcutal:'%s'\n",
			expectedErrMsg, testValues.errorOutput)
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate both --os and --arch are specified for ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_Error_MissingOS(t *testing.T) {

	// set IDs and Refs - ID has no revision, which will trigger
	// adding --check-updates flag in command args
	pkgIds := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	refIds := "simplicity-sdk/2024.6.0-0.dev@silabs#f30a69505f26ff1a2e6177ddacad386c"

	// ensure variable is set to false before executing method
	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := OS_ARCH_ARM64
	testValues := CreateDefaultDepsTestValues()

	// execute method to test behavior
	ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	// confirm error msg match
	expectedErrMsg := fmt.Sprintf(ERR_MSG_COMMON_OS_ARCH_MISSING_TMPLT, "os")
	if !strings.EqualFold(expectedErrMsg, testValues.errorOutput) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nAcutal:'%s'\n",
			expectedErrMsg, testValues.errorOutput)
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test error when zero package IDs provided to ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_Error_ZeroPkgIDs(t *testing.T) {
	// indicate unit test is running. avoid executing conan executable
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"
	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              "",
		refs:             "",
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v", cmdErr)
	}

	actualErrMsg := TestDeps_ErrorOutput

	zeroPkgIdsErrorMsg := ERR_MSG_INSTALL_ID_REF_MISSING
	if !strings.EqualFold(zeroPkgIdsErrorMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", zeroPkgIdsErrorMsg, actualErrMsg)
	}

	expectedOutput := "[]"
	actualOutput := TestCommon_ReportExecuteCmdError_StdOutput
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: ExecuteDependenciesCmd() stops before recipe creation when package versions
fail validation and reports the aggregated validation error in testValues.errorOutput.
*/
func TestDependencies_ExecuteDependenciesCmd_Error_InvalidPackageVersion(t *testing.T) {
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"
	testValues := CreateDefaultDepsTestValues()

	pkgIds := "gecko-sdk/1.2.3-Beta@silabs"
	pkgRefs := ParseConanRefs(pkgIds)
	expectedErrMsg := ValidateConanPkgVersions(pkgRefs).Error()

	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             "",
		isPrettyPrint:    false,
		isShowProgress:   false,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         false,
		isInsecure:       false,
		isOffline:        false,
		useTargetOs:      "",
		useTargetArch:    "",
		useReleaseStream: "",
	}, testValues)

	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v", cmdErr)
	}
	if !strings.EqualFold(expectedErrMsg, testValues.errorOutput) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, testValues.errorOutput)
	}
	if len(TestDeps_ConanCmd) > 0 {
		t.Errorf("Expected no conan command when validation fails, got: %s", TestDeps_ConanCmd)
	}

	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: ExecuteDependenciesCmd() writes validate-package-versions progress output
before stopping on invalid package versions and reports the validation error.
*/
func TestDependencies_ExecuteDependenciesCmd_Error_InvalidPackageVersion_WithProgress(t *testing.T) {
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"
	DepsProgressStdoutWriters = append(DepsProgressStdoutWriters, &TestDeps_ProgressStdout_Logger)
	testValues := CreateDefaultDepsTestValues()

	pkgIds := "gecko-sdk/1.2.3-Beta@silabs"
	pkgRefs := ParseConanRefs(pkgIds)
	expectedErrMsg := ValidateConanPkgVersions(pkgRefs).Error()

	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             "",
		isPrettyPrint:    false,
		isShowProgress:   true,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         false,
		isInsecure:       false,
		isOffline:        false,
		useTargetOs:      "",
		useTargetArch:    "",
		useReleaseStream: "",
	}, testValues)

	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v", cmdErr)
	}
	if !strings.EqualFold(expectedErrMsg, testValues.errorOutput) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, testValues.errorOutput)
	}

	expectedProgress := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_VALIDATE_PACKAGE_VERSIONS)
	if !strings.Contains(TestDeps_ProgressStdout_Logger.String(), expectedProgress) {
		t.Errorf("Expected progress output to contain %q, got: %s",
			expectedProgress, TestDeps_ProgressStdout_Logger.String())
	}

	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test error when conan execution returns error for ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_WithProgress_ExecuteError(t *testing.T) {

	// set IDs and Refs
	pkgIds := ""
	refIds := "simplicity-sdk/2024.6.0-0.dev@silabs#f30a69505f26ff1a2e6177ddacad386c"

	// Set up input for test executor
	dependenciesIds = pkgIds
	dependenciesRefs = refIds

	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := GetDeps_WithProgress_Error_FullRawOutput()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--ref", refIds, "--show-progress"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := true
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// confirm no error during execution
	if cmdErr != nil {
		t.Errorf("Unexpected error during execution of command. Error: %v\n", cmdErr)
	}

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestDeps_SuccessOutput) != 0 {
		t.Error("Expected Deps status message to empty due to error")
	}

	//Confirm Progress
	if TestDeps_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}

	isInitialize := false
	if !strings.EqualFold(GetDeps_ProgressOutput(isInitialize), TestDeps_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n~~~ Expected Progress ~~~\n'%s'\n~~~ Actual Progress ~~~\n'%s'\n",
			GetDeps_ProgressOutput(isInitialize), TestDeps_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestDeps_ProgressStderr_Logger.Len() != 0 {
		// error message is not reported during progress, so expect this to be empty
		t.Error("Expected Stderr to have empty output.")
	}

	if len(TestDeps_ErrorOutput) == 0 {
		t.Error("Expected Deps cmd error message to non-empty")
	}

	if !strings.EqualFold(GetDeps_WithProgress_ErrorMessage(), TestDeps_ErrorOutput) {
		t.Errorf("Expected error output to match.\n~~~ Expected Error Msg ~~~\n'%s'\n~~~ Actual Error Msg ~~~\n'%s'\n",
			GetDeps_WithProgress_ErrorMessage(), TestDeps_ErrorOutput)
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()

}

/*
Unit Testv - ExecuteDependenciesCmd(): test when conan command fails
with `not resolved: version range` error
*/
func TestDependencies_ExecuteDependenciesCmd_CmdFails(t *testing.T) {

	// set IDs and Refs
	pkgIds := ""
	refIds := "7-zip/22.01@silabs/stable#f30a69505f26ff1a2e6177ddacad386c"

	// Set up input for test executor
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := GetDeps_ConanOutput_Stderr_OnePkg_Error_NotResolved_VersionRange()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"dependencies", "--ref", refIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	if cmdErr != nil {
		t.Errorf("Unexpected error during execution of command. Error: %v\n", cmdErr)
	}

	if len(TestDeps_ErrorOutput) == 0 {
		t.Error("Expected Deps cmd error message to non-empty")
	}

	newErrMsg := TranslateErrorMessage(GetDeps_ConanOutput_Stderr_OnePkg_Error_NotResolved_VersionRange())
	if !strings.EqualFold(newErrMsg, TestDeps_ErrorOutput) {
		t.Errorf("Expected error message to match.\n~~~ Expected Error Msg ~~~\n'%s'\n~~~ Actual Error Msg ~~~\n'%s'\n",
			newErrMsg, TestDeps_ErrorOutput)
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()

}

/*
Unit Test: verifies ExecuteDependenciesCmd reports the offline-specific
user-friendly error message when Conan fails to resolve dependencies in local cache.
*/
func TestDependencies_ExecuteDependenciesCmd_Offline_Failure(t *testing.T) {
	pkgIds := "matter_extension/2.8.0@silabs"
	refIds := ""

	// configure executor with empty stdout and offline failure stderr
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := GetDeps_ConanStderr_Offline_Failure_NoRemoteDefined()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// capture built conan command for offline flag verification
	TestDeps_ConanCmd = "capture conan cmd"
	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := true
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// verify command execution returns nil and reports error output
	if cmdErr != nil {
		t.Errorf("Unexpected error during execution of command. Error: %v\n", cmdErr)
	}

	if len(TestDeps_ErrorOutput) == 0 {
		t.Error("Expected Deps cmd error message to non-empty")
	}

	expectedErrMsg := GetDeps_Offline_Failure_ErrorMessage()
	if !strings.EqualFold(expectedErrMsg, TestDeps_ErrorOutput) {
		t.Errorf("Expected error message to match.\n~~~ Expected Error Msg ~~~\n'%s'\n~~~ Actual Error Msg ~~~\n'%s'\n",
			expectedErrMsg, TestDeps_ErrorOutput)
	}

	if !strings.Contains(TestDeps_ConanCmd, "--no-remote") {
		t.Errorf("Expected captured conan command to include --no-remote.\nActual: '%s'\n", TestDeps_ConanCmd)
	}

	// clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test error when error occurs convering output to JSON format for ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_Error_FailCreateJson(t *testing.T) {
	// indicate unit test is running. avoid executing conan executable
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"

	// set cmd output with malformed JSON (missing final closing '}')
	// to trigger error converting output to JSON format
	cmdOutputMsg := `
	--------
	{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null
		},
		"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d": {
			"name": "matter_extension",
			"version": "2.3.0-0.test",
			"user": "silabs",
			"channel": null
		}
	`

	pkgIds := "matter_extension/2.3.0-0.test@silabs"
	refIds := ""

	// Set up input for test executor
	stdoutSimulatedOutput := cmdOutputMsg
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--ref", refIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v", cmdErr)
	}

	actualErrMsg := TestDeps_ErrorOutput
	expectedErrorMsg := "unexpected end of JSON input"
	if !strings.EqualFold(expectedErrorMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", expectedErrorMsg, actualErrMsg)
	}

	expectedOutput := "[]"
	actualOutput := TestCommon_ReportExecuteCmdError_StdOutput
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: ExecuteDependenciesCmd() resolves a package ID without a version to
the latest package version before collecting dependencies.
*/
func TestDependencies_ExecuteDependenciesCmd_Success_PkgWithoutVersion(t *testing.T) {
	// Configure a package ID that requires latest-version resolution.
	pkgIds := "matter_extension" // no version
	refIds := ""

	// Configure the Conan list response used to find the latest package version.
	stdoutSimulatedOutput1 := `{
"public-conan-silabs-net": {
"matter_extension/3.4.1@silabs": {},
"matter_extension/3.5.0@silabs": {},
"matter_extension/3.5.2@silabs": {}
},
"studio-conan-development": {
"matter_extension/3.4.0@silabs": {},
"matter_extension/3.4.1@silabs": {},
"matter_extension/3.4.2@silabs": {},
"matter_extension/3.5.0@silabs": {},
"matter_extension/3.5.1@silabs": {},
"matter_extension/3.5.2@silabs": {},
"matter_extension/4.0.0-latest@silabs": {},
"matter_extension/4.0.0@silabs": {}
}
}`
	stderrSimulatedOutput1 := `Connecting to remote 'public-conan-silabs-net' anonymously
Found 3 pkg/version recipes matching wiseconnect/* in public-conan-silabs-net
Connecting to remote 'studio-conan-development' anonymously
Found 8 pkg/version recipes matching wiseconnect/* in studio-conan-development`
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "3ms"

	args1 := []string{"list", "--format", "json", "--remote", "*", "matter_extension/*"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// Configure the Conan dependencies response after version resolution.
	stdoutSimulatedOutput2 := GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs()
	stderrSimulatedOutput2 := GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs()
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "3ms"

	args2 := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// Enable test output capture for the resolved recipe and dependencies result.
	TestCommon_CreateRecipe_Contents = "capture recipe contents"
	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	// Configure dependencies execution with progress enabled.
	isPrettyPrint := false
	isShowProgress := true
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// Execute dependencies, including latest-version resolution.
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	// Verify initialization was not requested.
	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// Verify the command completed successfully.
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	// Verify the resolved latest version was written to the generated recipe.
	if !strings.Contains(TestCommon_CreateRecipe_Contents, "matter_extension/4.0.0@silabs") {
		t.Errorf("Expected recipe to use resolved latest package version.\nRecipe: %s",
			TestCommon_CreateRecipe_Contents)
	}

	// Verify the latest-version progress status was reported.
	expectedProgress := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_FIND_LATEST_VERSIONS_STATUS)
	if !strings.Contains(TestDeps_ProgressStdout_Logger.String(), expectedProgress) {
		t.Errorf("Expected progress output to contain %q.\nActual: %s",
			expectedProgress, TestDeps_ProgressStdout_Logger.String())
	}

	// Verify both the lookup and dependencies executors were consumed.
	if len(TestConanCmdExecutors) != 0 {
		t.Errorf("Expected latest-version lookup and dependencies executors to be consumed, remaining: %d",
			len(TestConanCmdExecutors))
	}

	// Verify the processed dependencies result contains the resolved package.
	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"matter_extension","version":"4.0.0-latest","ref":"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":""},{"id":"simplicity-sdk","version":"2025.12.0-latest","ref":"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// Clean up test state.
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: updatePackageIdToLatestVersion() resolves an empty package version
to the latest version returned from Conan.
*/
func TestDependencies_UpdatePackageIdToLatestVersion_EmptyVersion(t *testing.T) {
	// Configure the Conan list response used for latest-version resolution.
	createTempConanHomeWithRemotes(t)
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_List_Test_GlobalVars()
	}()

	// List Cmd: simulate finding multiple versions across all remotes.
	listArgs := []string{"list", "--format", "json", "--remote", "*", "aiml/[>=0]@*"}
	Setup_Executor_For_Tests(&listArgs, latestAIMLListOutput, "",
		"", "0ms", &TestList_ProgressStdout_Logger, &TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters, &ListProgressStderrWriters)
	testExecutor, ok := TestConanCmdExecutors[0].(*TestExecConanCmd)
	if !ok {
		t.Fatal("Expected latest-version lookup to use TestExecConanCmd")
	}

	// Create a package reference with no version.
	pkgRefs := []ConanPkgRef{{Name: "aiml", Version: ""}}

	// Resolve the package reference to its latest version.
	updatePackageIdToLatestVersion(pkgRefs, []string{})

	// Verify the lookup uses the temporary range and user wildcard.
	assert.Equal(t, listArgs, *testExecutor.Executor.cmdArgs)

	// Verify the package reference was updated to the highest returned version.
	if pkgRefs[0].Version != "3.0.2" {
		t.Errorf("Expected empty version to resolve to 3.0.2, got %q", pkgRefs[0].Version)
	}
	if pkgRefs[0].User != "silabs" {
		t.Errorf("Expected empty version to resolve with user silabs, got %q", pkgRefs[0].User)
	}
}

/*
Unit Test: updatePackageIdToLatestVersion() includes prereleases when resolving
an empty package version marked with the prerelease flag.
*/
func TestDependencies_UpdatePackageIdToLatestVersion_EmptyVersionPrerelease(t *testing.T) {
	// Configure the Conan list response to include a version newer than the latest stable release.
	createTempConanHomeWithRemotes(t)
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_List_Test_GlobalVars()
	}()

	// List Cmd: simulate finding stable and prerelease versions across all remotes.
	listArgs := []string{"list", "--format", "json", "--remote", "*", "aiml/[>=0,include_prerelease]@*"}
	Setup_Executor_For_Tests(&listArgs, latestAIMLPrereleaseListOutput, "",
		"", "0ms", &TestList_ProgressStdout_Logger, &TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters, &ListProgressStderrWriters)
	testExecutor, ok := TestConanCmdExecutors[0].(*TestExecConanCmd)
	if !ok {
		t.Fatal("Expected latest-version lookup to use TestExecConanCmd")
	}

	// Create a package reference with no version and prerelease resolution enabled.
	pkgRefs := []ConanPkgRef{{Name: "aiml", Version: "", Flags: []string{FLAG_PRERELEASE}}}

	// Resolve the package reference to its latest version, including prereleases.
	updatePackageIdToLatestVersion(pkgRefs, []string{})

	// Verify the lookup includes the prerelease setting and user wildcard.
	assert.Equal(t, listArgs, *testExecutor.Executor.cmdArgs)

	// Verify the package reference was updated to the highest prerelease version.
	if pkgRefs[0].Version != "3.0.3-alpha.47" {
		t.Errorf("Expected prerelease version to resolve to 3.0.3-alpha.47, got %q", pkgRefs[0].Version)
	}
	if pkgRefs[0].User != "silabs" {
		t.Errorf("Expected prerelease version to resolve with user silabs, got %q", pkgRefs[0].User)
	}
}

/*
Unit Test: updatePackageIdToLatestVersion() resolves the ~ version sentinel
to the latest version returned from Conan.
*/
func TestDependencies_UpdatePackageIdToLatestVersion_TildeVersion(t *testing.T) {
	// Configure the Conan list response used for latest-version resolution.
	createTempConanHomeWithRemotes(t)
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_List_Test_GlobalVars()
	}()

	// List Cmd: simulate finding multiple versions across all remotes.
	listArgs := []string{"list", "--format", "json", "--remote", "*", "aiml/[>=0]@*"}
	Setup_Executor_For_Tests(&listArgs, latestAIMLListOutput, "",
		"", "0ms", &TestList_ProgressStdout_Logger, &TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters, &ListProgressStderrWriters)
	testExecutor, ok := TestConanCmdExecutors[0].(*TestExecConanCmd)
	if !ok {
		t.Fatal("Expected latest-version lookup to use TestExecConanCmd")
	}

	// Create a package reference using the latest-version sentinel.
	pkgRefs := []ConanPkgRef{{Name: "aiml", Version: "~"}}

	// Resolve the package reference to its latest version.
	updatePackageIdToLatestVersion(pkgRefs, []string{})

	// Verify the lookup uses the temporary range and user wildcard.
	assert.Equal(t, listArgs, *testExecutor.Executor.cmdArgs)

	// Verify the sentinel was replaced by the highest returned reference.
	if pkgRefs[0].Version != "3.0.2" {
		t.Errorf("Expected ~ version to resolve to 3.0.2, got %q", pkgRefs[0].Version)
	}
	if pkgRefs[0].User != "silabs" {
		t.Errorf("Expected ~ version to resolve with user silabs, got %q", pkgRefs[0].User)
	}
}

// TestDependencies_UpdatePackageIdToLatestVersion_NotFound preserves the original reference when lookup is empty.
func TestDependencies_UpdatePackageIdToLatestVersion_NotFound(t *testing.T) {
	// Configure an empty Conan list response for latest-version resolution.
	createTempConanHomeWithRemotes(t)
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_List_Test_GlobalVars()
	}()
	listArgs := []string{"list", "--format", "json", "--remote", "*", "aiml/[>=0]@*"}
	Setup_Executor_For_Tests(&listArgs, `{}`, "", "", "0ms",
		&TestList_ProgressStdout_Logger, &TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters, &ListProgressStderrWriters)

	// Preserve a copy of every original field before attempting lookup.
	originalPkgRef := ConanPkgRef{
		Name: "aiml", Version: "", User: "original-user", Channel: "original-channel",
		IsPrerelease: true, IsForce: true,
	}
	pkgRefs := []ConanPkgRef{originalPkgRef}

	// Resolve the package when Conan has no matching latest version.
	updatePackageIdToLatestVersion(pkgRefs, []string{})

	// Verify the temporary lookup values did not modify the original reference.
	assert.Equal(t, originalPkgRef, pkgRefs[0])
}

/*
Unit Test: updatePackageIdToLatestVersion() leaves a concrete package version
unchanged without executing a latest-version lookup.
*/
func TestDependencies_UpdatePackageIdToLatestVersion_ConcreteVersion(t *testing.T) {
	// Start with no Conan executors to detect an unexpected lookup.
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_List_Test_GlobalVars()
	}()

	// Create a package reference with a concrete version.
	pkgRefs := []ConanPkgRef{{Name: "aiml", Version: "1.0.0"}}

	// No Action: no version search since concrete version is set
	updatePackageIdToLatestVersion(pkgRefs, []string{})

	// Verify the concrete version and executor queue were unchanged.
	if pkgRefs[0].Version != "1.0.0" {
		t.Errorf("Expected concrete version to remain 1.0.0, got %q", pkgRefs[0].Version)
	}
	if len(TestConanCmdExecutors) != 0 {
		t.Errorf("Expected no latest-version lookup for concrete version, remaining executors: %d",
			len(TestConanCmdExecutors))
	}
}

/*
Unit Test: ExecuteDependenciesCmd() resolves the ~ version sentinel before
collecting dependencies and reports the latest-version progress status.
*/
func TestDependencies_ExecuteDependenciesCmd_Success_PkgTildeVersion(t *testing.T) {
	// Configure the latest-version lookup and dependencies command responses.
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_Deps_Test_GlobalVars()
		Reset_TestCommon_GlobalVars()
	}()

	// List Cmd: find latest version
	pkgIds := "matter_extension/~"
	listArgs := []string{"list", "--format", "json", "--remote", "*", "matter_extension/*"}
	Setup_Executor_For_Tests(&listArgs,
		`{"stable":{"matter_extension/4.0.0-latest@silabs":{}}}`, "", "", "0ms",
		&TestDeps_ProgressStdout_Logger, &TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters, &DepsProgressStderrWriters)

	// Dependencies Cmd: collect dependencies
	depsArgs := []string{"dependencies", "--id", pkgIds}
	Setup_Executor_For_Tests(&depsArgs, GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs(),
		GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs(), "", "0ms",
		&TestDeps_ProgressStdout_Logger, &TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters, &DepsProgressStderrWriters)

	// Enable recipe and progress capture for dependencies execution.
	TestCommon_CreateRecipe_Contents = "capture recipe contents"
	TestDeps_SuccessOutput = "capture dependencies output"
	testValues := CreateDefaultDepsTestValues()

	// Execute dependencies for the latest-version sentinel.
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		isShowProgress:   true,
		useReleaseStream: "",
	}, testValues)

	// Verify the command resolved the sentinel and completed successfully.
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil, got: %v", cmdErr)
	}
	if !strings.Contains(TestCommon_CreateRecipe_Contents, "matter_extension/4.0.0-latest@silabs") {
		t.Errorf("Expected recipe to use the latest resolved version.\nRecipe: %s",
			TestCommon_CreateRecipe_Contents)
	}

	// Verify the latest-version progress status was reported.
	expectedProgress := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_FIND_LATEST_VERSIONS_STATUS)
	if !strings.Contains(TestDeps_ProgressStdout_Logger.String(), expectedProgress) {
		t.Errorf("Expected progress output to contain %q.\nActual: %s",
			expectedProgress, TestDeps_ProgressStdout_Logger.String())
	}
}

/*
Unit Test: test success when conan returns dependencies WITHOUT slt_requirements in output for ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_Success_DepsWithoutSltRequirements(t *testing.T) {

	// 1. set package IDs and revision-pinned lockfile dependencies
	pkgIds := "matter_extension/4.0.0-latest@silabs"
	refIds := ""

	// 2. create dependencies array
	depsArr := []engine_data.ConanDeps{
		//{Ref: "cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090", Child: "apack"},
		//{Ref: "gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25", Child: "toolchain"},
		//{Ref: "ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d", Child: "apack"},
		{Ref: "matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb769", Child: "sdk"},
		{Ref: "simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661", Child: "sdk"},
		//{Ref: "silabs_package_assistant/1.4.0@silabs#1234567890", Child: "python_requires"},
	}

	// 3. create dependencies file
	lockfileDeps, err := createTestDependenciesFile(depsArr, t)
	if err != nil {
		t.Errorf("Expected nil error. Actual: %v\n", err)
	}
	defer func() {
		if err := os.Remove(lockfileDeps); err != nil {
			t.Errorf("Expected nil error. Actual: %v\n", err)
		}
	}()

	// 2. set up executor output without slt requirements
	stdoutSimulatedOutput := GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs()
	stderrSimulatedOutput := GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// 3. enable capture of the built Conan command and success output
	TestDeps_ConanCmd = "capture conan cmd"
	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// 4. execute the dependencies command with lockfile dependencies
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		deps:             lockfileDeps,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	// 5. confirm Conan home initialization was not requested
	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// 6. confirm the command completed successfully
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	// 7. confirm the lockfile content and path were captured
	/*expectedLockfileRefs := []string{
		"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661",
		"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76",
	}*/
	for _, expectedRef := range depsArr {
		if !strings.Contains(testValues.conanLockfileContent, "\""+expectedRef.Ref+"\"") {
			t.Errorf("Expected lockfile content to contain package reference: %s\n", expectedRef)
		}
	}
	if testValues.conanLockfilePath == "" || filepath.Base(testValues.conanLockfilePath) != "conan.lock" {
		t.Errorf("Expected conan.lock path. Actual: %s\n", testValues.conanLockfilePath)
	}

	// 8. confirm the captured command uses the generated lockfile
	expectedLockfileArgs := "--lockfile " + testValues.conanLockfilePath
	if !strings.Contains(TestDeps_ConanCmd, expectedLockfileArgs) {
		t.Errorf("Expected command to contain lockfile arguments.\nExpected: %s\nActual: %s\n",
			expectedLockfileArgs, TestDeps_ConanCmd)
	}

	// 9. confirm the dependency output is correct
	/*expectedOutputArr := []ConanSltDepsJson{}
	for _, expectedRef := range depsArr {
		var pkgRef ConanPkgRef
		pkgRef.load(expectedRef.Ref)
		expectedOutputArr = append(expectedOutputArr, ConanSltDepsJson{
			Id:            pkgRef.Name,
			Version:       pkgRef.Version,
			Ref:           expectedRef.Ref,
			InstallerType: "conan",
			InstalledPath: "",
			PackageType:   expectedRef.Child,
		})
	}
	expectedOutputJsonBytes, expectedOutputJsonErr := json.Marshal(expectedOutputArr)
	if expectedOutputJsonErr != nil {
		t.Errorf("Expected nil error. Actual: %v\n", expectedOutputJsonErr)
	}
	expectedOutput := string(expectedOutputJsonBytes)*/
	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"matter_extension","version":"4.0.0-latest","ref":"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":""},{"id":"simplicity-sdk","version":"2025.12.0-latest","ref":"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 10. reset global test values
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate ExecuteDependenciesCmd() does not create a lockfile when
the --deps argument is not provided.
*/
func TestDependencies_ExecuteDependenciesCmd_Success_WithoutDepsFile(t *testing.T) {
	// 1. configure simulated Conan command output without a dependencies file
	stdoutSimulatedOutput := GetDeps_ConanStdout_BuildAndPythonRequirements()
	stderrSimulatedOutput := GetDeps_ConanStderr_BuildAndPythonRequirements()
	args := []string{"dependencies", "--id", "bluetooth_le/11.2.0-alpha.42@silabs"}
	Setup_Executor_For_Tests(&args, stdoutSimulatedOutput, stderrSimulatedOutput, "", "3ms",
		&TestDeps_ProgressStdout_Logger, &TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters, &DepsProgressStderrWriters)
	TestDeps_ConanCmd = "capture conan command"
	TestDeps_SuccessOutput = "capture dependencies output"
	testValues := CreateDefaultDepsTestValues()

	// 2. execute the dependencies command without --deps
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids: "bluetooth_le/11.2.0-alpha.42@silabs",
	}, testValues)

	// 3. verify the command succeeded without creating or using a lockfile
	assert.NoError(t, cmdErr)
	assert.Empty(t, testValues.conanLockfileContent)
	assert.Empty(t, testValues.conanLockfilePath)
	assert.NotContains(t, TestDeps_ConanCmd, "--lockfile")

	// 4. reset shared test state
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate ExecuteDependenciesCmd() creates a typed lockfile from
--deps and records Build and Python requirement dependencies.
*/
func TestDependencies_ExecuteDependenciesCmd_Success_DepsFileWithBuildAndPythonRequirements(t *testing.T) {
	// 1. decode the supplied dependencies JSON and create the --deps file
	var depsArr []engine_data.ConanDeps
	err := json.Unmarshal([]byte(GetDeps_Json_BuildAndPythonRequirements()), &depsArr)
	if !assert.NoError(t, err) {
		return
	}
	depsFilePath, err := createTestDependenciesFile(depsArr, t)
	if !assert.NoError(t, err) {
		return
	}

	// 2. configure simulated Conan command output with the dependencies file
	stdoutSimulatedOutput := GetDeps_ConanStdout_BuildAndPythonRequirements()
	stderrSimulatedOutput := GetDeps_ConanStderr_BuildAndPythonRequirements()
	args := []string{"dependencies", "--id", "bluetooth_le/11.2.0-alpha.42@silabs", "--deps", depsFilePath}
	Setup_Executor_For_Tests(&args, stdoutSimulatedOutput, stderrSimulatedOutput, "", "3ms",
		&TestDeps_ProgressStdout_Logger, &TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters, &DepsProgressStderrWriters)
	TestDeps_ConanCmd = "capture conan command"
	TestDeps_SuccessOutput = "capture dependencies output"
	testValues := CreateDefaultDepsTestValues()

	// 3. execute the dependencies command with --deps
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:  "bluetooth_le/11.2.0-alpha.42@silabs",
		deps: depsFilePath,
	}, testValues)

	// 4. verify a lockfile was created and passed to the Conan command
	if !assert.NoError(t, cmdErr) {
		return
	}
	assert.NotEmpty(t, testValues.conanLockfilePath)
	assert.Contains(t, TestDeps_ConanCmd, "--lockfile "+testValues.conanLockfilePath)

	// 5. parse and verify the typed lockfile sections
	var lockfileContent struct {
		Requires       []string `json:"requires"`
		BuildRequires  []string `json:"build_requires"`
		PythonRequires []string `json:"python_requires"`
	}
	if !assert.NoError(t, json.Unmarshal([]byte(testValues.conanLockfileContent), &lockfileContent)) {
		return
	}
	assert.Equal(t, []string{
		"bluetooth_le/11.2.0-alpha.42@silabs#8c790b093ee32c0556a10255ad2c6abfcedcd896",
		"platform/6.2.0-alpha.40@silabs#e5ad2cc2dfbaf33abe221f69263743eb",
	}, lockfileContent.Requires)
	assert.Equal(t, []string{
		"bluetooth_bgbuild/11.2.0-alpha.39@silabs#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
	}, lockfileContent.BuildRequires)
	assert.Equal(t, []string{
		"silabs_package_assistant/1.3.2@silabs#62f6b6074a84dce77c1fdcba0dcf44d9",
		"silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
	}, lockfileContent.PythonRequires)

	// 6. verify extracted Build requirements and tagged dependency references
	assert.Len(t, testValues.buildRequiresDepsFromOutput, 1)
	verifyConanPkgRef(&testValues.buildRequiresDepsFromOutput[0],
		"bluetooth_bgbuild/11.2.0-alpha.39@silabs#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
		map[string]bool{}, "2aad3bba090decc53c3528b51d5ca4fb7c5248ea", t)
	assert.Equal(t, []string{
		"bluetooth_bgbuild/11.2.0-alpha.39@silabs|build_requires#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
	}, testValues.buildReqDepTypeSet)
	assert.ElementsMatch(t, []string{
		"silabs_package_assistant/1.3.2@silabs|python_requires#62f6b6074a84dce77c1fdcba0dcf44d9",
		"silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
	}, testValues.pythonReqDepTypeSet)

	// 7. verify duplicate Python requirements are skipped
	assert.Empty(t, testValues.duplicates)

	// 8. reset shared test state
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate ExecuteDependenciesCmd() returns lockfile setup errors
before invoking the Conan dependencies command
*/
func TestDependencies_ExecuteDependenciesCmd_Error_SetupConanLockfile(t *testing.T) {
	// 1. define valid package IDs and revision-pinned lockfile dependencies
	pkgIds := "cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090"
	/*lockfileDeps := "cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090;" +
	"gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25;" +
	"ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d;" +
	"pintool_com.silabs.sdk.stack.sisdk_2025.6.3/2025.6.3@silabs#55f2000b00a6c12370857b4051d2c6d9;" +
	"simplicity-sdk/2025.6.3@silabs#d46ff30f22baba239cd97ecebd35d83f"*/
	// 3. create dependencies file
	lockfileDeps, err := createTestDependenciesFile(createTestDependenciesArray(), t)
	if err != nil {
		t.Errorf("Expected nil error. Actual: %v\n", err)
	}
	defer func() {
		if err := os.Remove(lockfileDeps); err != nil {
			t.Errorf("Expected nil error. Actual: %v\n", err)
		}
	}()

	// 2. test failures from lockfile content creation and lockfile writing
	testCases := []struct {
		name        string
		contentErr  error
		writeErr    error
		expectedErr string
	}{
		{
			name:        "content creation",
			contentErr:  errors.New("failed to create lockfile content"),
			expectedErr: "failed to create lockfile content",
		},
		{
			name:        "lockfile writing",
			writeErr:    errors.New("failed to write conan lockfile"),
			expectedErr: "failed to write conan lockfile",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// 3. replace the required lockfile function with an error return
			originalContentFunc := CreateConanLockfileContentFunc
			originalWriteFunc := CreateConanLockfileFunc
			defer func() {
				CreateConanLockfileContentFunc = originalContentFunc
				CreateConanLockfileFunc = originalWriteFunc
				Reset_Deps_Test_GlobalVars()
				Reset_TestCommon_GlobalVars()
			}()
			if testCase.contentErr != nil {
				CreateConanLockfileContentFunc = func(_ []ConanPkgRef, _ []ConanPkgRef, _ []ConanPkgRef, _ string) (string, error) {
					return "", testCase.contentErr
				}
			}
			if testCase.writeErr != nil {
				CreateConanLockfileFunc = func(_ string, _ string) (string, error) {
					return "", testCase.writeErr
				}
			}

			// 4. execute the dependencies command with lockfile dependencies
			TestDeps_ConanCmd = "capture conan cmd"
			testValues := CreateDefaultDepsTestValues()
			cmdErr := ExecuteDependenciesCmd(&installParams{
				ids:            pkgIds,
				deps:           lockfileDeps,
				isPrettyPrint:  false,
				isShowProgress: false,
				isInitialize:   false,
				isCheckUpdates: false,
				isUpdate:       false,
				isInsecure:     false,
				isOffline:      false,
				useTargetOs:    "",
				useTargetArch:  "",
			}, testValues)

			// 5. confirm the setup error is returned before Conan command execution
			if cmdErr == nil || !strings.Contains(cmdErr.Error(), testCase.expectedErr) {
				t.Errorf("Expected lockfile setup error containing %q. Actual: %v\n",
					testCase.expectedErr, cmdErr)
			}
			if TestDeps_ConanCmd != "capture conan cmd" {
				t.Errorf("Expected Conan command to remain unexecuted. Actual: %s\n", TestDeps_ConanCmd)
			}
		})
	}
}

/*
Unit Test: test error when ExecuteDependenciesCmd() detects duplicate dependencies by Id
*/
func TestDependencies_ExecuteDependenciesCmd_Error_DuplicateDeps(t *testing.T) {
	pkgIds := "wisun/2.14.0-alpha.47@silabs"
	refIds := ""

	// configure executor with duplicate dependency command output
	stdoutSimulatedOutput := GetDeps_ConanStdout_DuplicateDeps_Wisun()
	stderrSimulatedOutput := GetDeps_ConanStderr_DuplicateDeps_Wisun()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"
	testValues := CreateDefaultDepsTestValues()

	lockfileDeps := ""
	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		deps:             lockfileDeps,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// verify command execution reports duplicate dependency error
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	expectedErrMsg := GetDeps_DuplicateDeps_ErrorMessage()
	if !strings.EqualFold(expectedErrMsg, testValues.errorOutput) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, testValues.errorOutput)
	}

	if len(TestDeps_SuccessOutput) != 0 {
		t.Errorf("Expected success output to be empty on duplicate error, but got: '%s'\n", TestDeps_SuccessOutput)
	}

	if !strings.EqualFold("[]", TestCommon_ReportExecuteCmdError_StdOutput) {
		t.Errorf("Expected stdout to be empty JSON array, but got: '%s'\n",
			TestCommon_ReportExecuteCmdError_StdOutput)
	}

	// clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: verifies ExecuteDependenciesCmd succeeds when --offline is true
and Conan returns dependencies from local cache.
*/
func TestDependencies_ExecuteDependenciesCmd_Success_Offline(t *testing.T) {
	pkgIds := "matter_extension/4.0.0-latest@silabs"
	refIds := ""

	// configure executor with successful offline command output
	stdoutSimulatedOutput := GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs()
	stderrSimulatedOutput := GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// capture built conan command and success output
	TestDeps_ConanCmd = "capture conan cmd"
	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	lockfileDeps := ""
	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := true
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		deps:             lockfileDeps,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// verify command execution succeeds with offline flag in built command
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	if !strings.Contains(TestDeps_ConanCmd, "--no-remote") {
		t.Errorf("Expected captured conan command to include --no-remote.\nActual: '%s'\n", TestDeps_ConanCmd)
	}

	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"matter_extension","version":"4.0.0-latest","ref":"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":""},{"id":"simplicity-sdk","version":"2025.12.0-latest","ref":"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: verifies ExecuteDependenciesCmd succeeds when --offline and --of are
specified with an existing SLConf directory path.
*/
func TestDependencies_ExecuteDependenciesCmd_Success_Offline_WithOf(t *testing.T) {
	pkgIds := "matter_extension/4.0.0-latest@silabs"
	refIds := ""

	// create existing SLConf output directory for --of argument
	slconfDir := slttestlib.TempDir(t)

	// configure executor with successful offline command output
	stdoutSimulatedOutput := GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs()
	stderrSimulatedOutput := GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// capture built conan command and success output
	TestDeps_ConanCmd = "capture conan cmd"
	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := true
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
		useSlconfPath:    slconfDir,
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// verify command execution succeeds with offline and output-folder flags
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	if !strings.Contains(TestDeps_ConanCmd, "--no-remote") {
		t.Errorf("Expected captured conan command to include --no-remote.\nActual: '%s'\n", TestDeps_ConanCmd)
	}
	if !strings.Contains(TestDeps_ConanCmd, "--output-folder "+slconfDir) {
		t.Errorf("Expected captured conan command to include --output-folder %s.\nActual: '%s'\n", slconfDir, TestDeps_ConanCmd)
	}

	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"matter_extension","version":"4.0.0-latest","ref":"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":""},{"id":"simplicity-sdk","version":"2025.12.0-latest","ref":"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test success when conan returns dependencies WITH slt_requirements in output for ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_Success_DepsWithSltRequirements(t *testing.T) {

	// set cmd output; when executing slt cmd, output may contain
	// dependencies WITHOUT slt_requirements set
	cmdStderrOutput := GetDeps_ConanStderr_Success_TwoPkgs()
	cmdStdoutOutput := GetDeps_ConanStdout_Success_TwoPkgs()

	pkgIds := "matter_extension/2.3.0-0.test@silabs"
	refIds := ""

	// Set up input for test executor
	stdoutSimulatedOutput := cmdStdoutOutput
	stderrSimulatedOutput := cmdStderrOutput
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// set variable to be non-empty string to trigger collecting output
	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	lockfileDeps := ""
	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		deps:             lockfileDeps,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"gecko-sdk","version":"2024.6.0-0.dev","ref":"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"},` +
		`{"id":"matter_extension","version":"2.3.0-0.test","ref":"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":"","crossBoundary":[{"id":"sdm","version":"1.2.3"},{"id":"slc","version":"~1"}]},` +
		`{"id":"silabs_package_assistant","version":"1.4.1","ref":"silabs_package_assistant/1.4.1@silabs|python_requires#a3dbda401281efc2e4dd9bff0ea7dcd4","type":"conan","path":"","package_type":"python_requires"}]`

	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// Clean up - reset global vars and clear env var
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test success when conan returns dependencies WITH slt_requirements in output for ExecuteDependenciesCmd()
*/
func TestDependencies_ExecuteDependenciesCmd_UserCancel(t *testing.T) {

	// set cmd output; when executing slt cmd, output may contain
	// dependencies WITHOUT slt_requirements set
	cmdStderrOutput := GetDeps_ConanStderr_Success_TwoPkgs()
	cmdStdoutOutput := GetDeps_ConanStdout_Success_TwoPkgs()

	pkgIds := "matter_extension/2.3.0-0.test@silabs"
	refIds := ""

	// EXECUTOR: Set up input for test executor
	stdoutSimulatedOutput := cmdStdoutOutput
	stderrSimulatedOutput := cmdStderrOutput
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	// EXECUTOR: add test executor to queue to simulate execution of {conan slt dependencies <args>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	// set variable to be non-empty string to trigger collecting output
	TestDeps_SuccessOutput = "collect stdout for caller"

	// set test var to indicate to simulate user cancel early into cmd execution
	testValues := CreateDefaultDepsTestValues()
	testValues.isCancelCmdEarlyExecution = true

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	// 6. confirm test flag was set to true in cancel logic
	if !testValues.confirmCancellation {
		t.Error("Expected test cancellation flag == true, but was false")
	}

	// Clean up - reset global vars and clear env var
	TestConanCmdExecutors = []IExecConanCmd{}
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate that ExecuteDependenciesCmd() does NOT invoke
InitializeConanHomeDir() when installParams.isInitialize is false.
Asserts testValues.isInitialize remains false.
*/
func TestDependencies_ExecuteDependenciesCmd_Initialize_False(t *testing.T) {
	pkgIds := "matter_extension/4.0.0-latest@silabs"
	refIds := ""

	stdoutSimulatedOutput := GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs()
	stderrSimulatedOutput := GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false when isInitialize=false, but was true")
	}

	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"matter_extension","version":"4.0.0-latest","ref":"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":""},{"id":"simplicity-sdk","version":"2025.12.0-latest","ref":"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate that ExecuteDependenciesCmd() invokes
InitializeConanHomeDir() when conan home is not initialized.
Asserts testValues.isInitialize remains false and that
TestInitialize_ConanHome_Init_Status_Msg == CONAN_HOME_INIT_STATUS_MSG
to confirm initialization actually executed.
*/
func TestDependencies_ExecuteDependenciesCmd_AutoInitialize_UninitializedConanHome(t *testing.T) {
	// set test var to capture conan home initialization status message
	TestInitialize_ConanHome_Init_Status_Msg = "capture conan home init status msg"
	defer func() {
		Reset_TestInitialize_GlobalVars()
	}()

	// get and restore original SLT_CONAN_HOME environment variable
	originalConanHome := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	defer func() {
		if originalConanHome != "" {
			os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalConanHome)
		} else {
			os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
		}
	}()

	// create path to non-existent conan home directory and set environment variable
	missingConanHomeDir := filepath.Join(slttestlib.TempDir(t), "missing-conan-home")
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, missingConanHomeDir)

	// save and restore function pointer override
	/*originalFunc := IsConanHomeInitGetConanHomeDirFunc
	defer func() { IsConanHomeInitGetConanHomeDirFunc = originalFunc }()

	// override GetConanHomeDir() to return non-existent path
	IsConanHomeInitGetConanHomeDirFunc = func() string { return missingConanHomeDir }

	// remove required config files from setup conan home so initialization executes
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	cmdSltPyFile := filepath.Join(conanHomeDir, "extensions", "commands", "cmd_slt.py")
	if err := os.Remove(cmdSltPyFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile)
	}
	if err := os.Remove(cmdSltPyFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}
	globalConfFile := filepath.Join(conanHomeDir, "global.conf")
	if err := os.Remove(globalConfFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile)
	}
	if err := os.Remove(globalConfFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}*/

	pkgIds := "matter_extension/4.0.0-latest@silabs"
	refIds := ""

	// set up input for test executor
	stdoutSimulatedOutput := GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs()
	stderrSimulatedOutput := GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	// verify testValues.isInitialize is false before command execution
	if testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == false before ExecuteDependenciesCmd(), but was true")
	}

	// execute method to test behavior
	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	// verify testValues.isInitialize remains false after command execution
	if !testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == true after ExecuteDependenciesCmd(), but was false")
	}

	if !IsConanHomeInitializedWithRequiredFiles() {
		t.Error("Expected conan home to be initialized with required files, but was false")
	}

	// verify initialization was executed
	if !strings.EqualFold(TestInitialize_ConanHome_Init_Status_Msg, CONAN_HOME_INIT_STATUS_MSG) {
		t.Errorf("Expected init status message.\nExpected: '%s'\nActual: '%s'\n",
			CONAN_HOME_INIT_STATUS_MSG, TestInitialize_ConanHome_Init_Status_Msg)
	}

	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"matter_extension","version":"4.0.0-latest","ref":"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":""},{"id":"simplicity-sdk","version":"2025.12.0-latest","ref":"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate that ExecuteDependenciesCmd() invokes
InitializeConanHomeDir() when installParams.isInitialize is true.
Asserts testValues.isInitialize == true and that
TestInitialize_ConanHome_Init_Status_Msg == CONAN_HOME_INIT_STATUS_MSG
to confirm initialization actually executed.
*/
func TestDependencies_ExecuteDependenciesCmd_Initialize_True(t *testing.T) {
	TestInitialize_ConanHome_Init_Status_Msg = "capture conan home init status msg"
	originalConanHome := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	defer func() {
		if originalConanHome != "" {
			os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalConanHome)
		} else {
			os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
		}
		os.Unsetenv(ENV_VAR_CONAN_HOME)
		Reset_TestInitialize_GlobalVars()
	}()

	conanHomeDir := slttestlib.TempDir(t)
	CreateConanConfigResources(conanHomeDir, "", true, "123", t)

	cmdSltPyFile := filepath.Join(conanHomeDir, "extensions", "commands", "cmd_slt.py")
	if err := os.Remove(cmdSltPyFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile)
	}
	if err := os.Remove(cmdSltPyFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}
	globalConfFile := filepath.Join(conanHomeDir, "global.conf")
	if err := os.Remove(globalConfFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile)
	}
	if err := os.Remove(globalConfFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}

	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	pkgIds := "matter_extension/4.0.0-latest@silabs"
	refIds := ""

	stdoutSimulatedOutput := GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs()
	stderrSimulatedOutput := GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	args := []string{"dependencies", "--id", pkgIds}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestDeps_ProgressStdout_Logger,
		&TestDeps_ProgressStderr_Logger,
		&DepsProgressStdoutWriters,
		&DepsProgressStderrWriters)

	TestDeps_SuccessOutput = "collect stdout for caller"
	testValues := CreateDefaultDepsTestValues()

	isPrettyPrint := false
	isShowProgress := false
	isCheckForUpdates := false
	isUpdate := false
	isOffline := false
	isAllowInsecureNetworkConn := false
	targetOS := ""
	targetArch := ""

	cmdErr := ExecuteDependenciesCmd(&installParams{
		ids:              pkgIds,
		refs:             refIds,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     true,
		isCheckUpdates:   isCheckForUpdates,
		isUpdate:         isUpdate,
		isInsecure:       isAllowInsecureNetworkConn,
		isOffline:        isOffline,
		useTargetOs:      targetOS,
		useTargetArch:    targetArch,
		useReleaseStream: "",
	}, testValues)

	if !testValues.isInitialize {
		t.Error("Expected testValues.isInitialize == true when isInitialize=true, but was false")
	}
	if !strings.EqualFold(TestInitialize_ConanHome_Init_Status_Msg, CONAN_HOME_INIT_STATUS_MSG) {
		t.Errorf("Expected init status message.\nExpected: '%s'\nActual: '%s'\n",
			CONAN_HOME_INIT_STATUS_MSG, TestInitialize_ConanHome_Init_Status_Msg)
	}

	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\nError: %v\n", cmdErr)
	}

	actualOutput := TestDeps_SuccessOutput
	expectedOutput := `[{"id":"matter_extension","version":"4.0.0-latest","ref":"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":""},{"id":"simplicity-sdk","version":"2025.12.0-latest","ref":"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
	if !strings.Contains(actualOutput, expectedOutput) {
		t.Errorf("Expected output to contain package.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

func TestDependencies_SecurityCheckFailed(t *testing.T) {
	// Save the original os.Stderr
	oldStderr := os.Stderr

	// Create a pipe
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := ExecuteDependenciesCmd(&installParams{
		remotes:          "https://test/remote-1|http://test/remote-2",
		isInitialize:     false,
		isOffline:        false,
		useReleaseStream: "",
	}, CreateDefaultDepsTestValues())

	if err != nil {
		t.Error("Expected nil but got error")
	}

	// Close the writer to signal EOF
	w.Close()

	// Read the output
	var buf bytes.Buffer
	io.Copy(&buf, r)

	// Restore the original os.Stderr
	os.Stderr = oldStderr

	// Now you can use buf.String() to check the output in your assertions
	output := buf.String()

	assert.True(t, strings.Contains(output, "Conan Remote URL Not Secure"), output)

	// Clean up - reset global vars and clear env var
	TestConanCmdExecutors = []IExecConanCmd{}
	Reset_Deps_Test_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: test success for isJsonFormat()
*/
func TestDependencies_isJsonFormat_Success(t *testing.T) {

	// execute method to test behavior
	outputFormat := ""
	isJson := isJsonFormat(outputFormat)

	// verify correct results
	if isJson {
		t.Errorf("Expected false for isJsonFormat('%s')\n", outputFormat)
	}
	// execute method to test behavior
	outputFormat = "plaintext"
	isJson = isJsonFormat(outputFormat)

	// verify correct results
	if isJson {
		t.Errorf("Expected false for isJsonFormat('%s')\n", outputFormat)
	}

	// execute method to test behavior
	outputFormat = "json"
	isJson = isJsonFormat(outputFormat)

	// verify correct results
	if !isJson {
		t.Errorf("Expected true for isJsonFormat('%s')\n", outputFormat)
	}

	// execute method to test behavior
	outputFormat = "JsOn"
	isJson = isJsonFormat(outputFormat)

	// verify correct results
	if !isJson {
		t.Errorf("Expected true for isJsonFormat('%s')\n", outputFormat)
	}
}

/*
Unit Test: test error when output has error message for CollectDependenciesFromOutput()
*/
func TestDependencies_CollectDependenciesFromOutput_Error_OutputWithErrMsg(t *testing.T) {

	// set cmd error in output msg; when executing slt cmd, error msg is given from conan
	outputWithErrorMsg := `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c - Cache
	
	======== Computing necessary packages ========
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c:d5e276b6d77d167ce200cac6b8175f682ea97a14 - Invalid
	ERROR: There are invalid packages:
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Invalid: 'settings.os' value not defined`

	// execute method to test behavior
	depsArr := []ConanSltDepsJson{}
	actualErr := CollectDependenciesFromOutput(outputWithErrorMsg, DEPS_CMD_OUTPUT_FORMAT_DEFAULT, &depsArr)

	expectedErrorMsg := `ERROR: There are invalid packages:
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Invalid: 'settings.os' value not defined`
	if !strings.EqualFold(expectedErrorMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", expectedErrorMsg, actualErr.Error())
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test error when output has no dependencies data for CollectDependenciesFromOutput()
*/
func TestDependencies_CollectDependenciesFromOutput_Error_OutputNoDepsData(t *testing.T) {

	// set output msg without dependencies data
	outputWithoutDepsData := `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c - Cache
	
	======== Computing necessary packages ========
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c:d5e276b6d77d167ce200cac6b8175f682ea97a14 - Invalid`

	// execute method to test behavior
	depsArr := []ConanSltDepsJson{}
	actualErr := CollectDependenciesFromOutput(outputWithoutDepsData, DEPS_CMD_OUTPUT_FORMAT_DEFAULT, &depsArr)

	// verify correct output
	expectedErrorMsg := fmt.Sprintf(noDepsContentErrorMsgTemplate, DEPS_CONTENT_BEGIN_DELIMITER, outputWithoutDepsData)
	if !strings.EqualFold(expectedErrorMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", expectedErrorMsg, actualErr.Error())
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test error when output has malformed JSON dependencies data for CollectDependenciesFromOutput()
*/
func TestDependencies_CollectDependenciesFromOutput_Error_MalformedJsonDepsData(t *testing.T) {

	// set cmd output with malformed JSON (missing final closing '}')
	// to trigger error converting output to JSON format
	cmdOutputMsg := `
	--------
	{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null
		},
		"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d": {
			"name": "matter_extension",
			"version": "2.3.0-0.test",
			"user": "silabs",
			"channel": null
		}
	`

	// execute method to test behavior
	depsArr := []ConanSltDepsJson{}
	actualErr := CollectDependenciesFromOutput(cmdOutputMsg, DEPS_CMD_OUTPUT_FORMAT_DEFAULT, &depsArr)

	// verify correct output
	expectedErrorMsg := "unexpected end of JSON input"
	if !strings.EqualFold(expectedErrorMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", expectedErrorMsg, actualErr.Error())
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test error when output format is unsupported format for CollectDependenciesFromOutput()
*/
func TestDependencies_CollectDependenciesFromOutput_Error_UnsupportedFormat(t *testing.T) {
	// set to enable/disable settings for tests, e.g. disable logging
	TestCommon_ReportExecuteCmdError_Err = "capture cmd err during test"
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"

	// set cmd output with valid JSON
	cmdOutputMsg := `
	--------
	{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null
		},
		"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d": {
			"name": "matter_extension",
			"version": "2.3.0-0.test",
			"user": "silabs",
			"channel": null
		}
	}`

	// execute method to test behavior
	depsArr := []ConanSltDepsJson{}
	outputFormat := "plaintext"
	actualErr := CollectDependenciesFromOutput(cmdOutputMsg, outputFormat, &depsArr)

	// verify correct output
	if actualErr != nil {
		t.Errorf("Unexpected error returned.\nError: %v\n", actualErr)
	}

	// verify correct output

	actualErrMsg := TestCommon_ReportExecuteCmdError_Err
	expectedErrorMsg := fmt.Sprintf("error: unsupported output format.\nFormat: %s\nOutput: %s", outputFormat, cmdOutputMsg)
	if !strings.EqualFold(expectedErrorMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", expectedErrorMsg, actualErrMsg)
	}

	expectedOutput := "[]"
	actualOutput := TestCommon_ReportExecuteCmdError_StdOutput
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test success when dependencies data is extracted from output in CollectDependenciesFromOutput()
*/
func TestDependencies_CollectDependenciesFromOutput_Success_GetDepsData(t *testing.T) {

	// set cmd output with valid JSON to allow
	// converting output to JSON format
	cmdOutputMsg := `
	--------
	{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null
		},
		"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d": {
			"name": "matter_extension",
			"version": "2.3.0-0.test",
			"user": "silabs",
			"channel": null
		}
	}`

	// execute method to test behavior
	depsArr := []ConanSltDepsJson{}
	actualErr := CollectDependenciesFromOutput(cmdOutputMsg, DEPS_CMD_OUTPUT_FORMAT_DEFAULT, &depsArr)

	// verify correct output
	if actualErr != nil {
		t.Errorf("Unexpected error returned.\nError: %v\n", actualErr)
	}

	if len(depsArr) != 2 {
		t.Errorf("Expected 2 dependencies but returned count of '%v'.\nDepsArr: %v\n", len(depsArr), depsArr)
	}
	for _, depObj := range depsArr {
		if strings.EqualFold(depObj.Id, "gecko-sdk") {
			expectedVersion := "2024.6.0-0.dev"
			if !strings.EqualFold(depObj.Version, expectedVersion) {
				t.Errorf("Expected version '%s' for depObj.\nDepObj: %v\n", expectedVersion, depObj)
			}
		}
		if strings.EqualFold(depObj.Id, "matter_extension") {
			expectedVersion := "2.3.0-0.test"
			if !strings.EqualFold(depObj.Version, expectedVersion) {
				t.Errorf("Expected version '%s' for depObj.\nDepObj: %v\n", expectedVersion, depObj)
			}
		}
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test findDuplicateDepsById() returns empty map when all package Ids are unique
*/
func TestDependencies_findDuplicateDepsById_NoDuplicates(t *testing.T) {
	// create dependencies array with unique package Ids
	depsArr := []ConanSltDepsJson{
		{Id: "wisun", Ref: "wisun/2.14.0-alpha.47@silabs#e8e317c695effd2f2f925d43ea63732aa5bf76e3"},
		{Id: "matter_extension", Ref: "matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76"},
	}

	// execute method to test behavior
	duplicates := findDuplicateDepsById(depsArr)

	// verify no duplicates were found
	if len(duplicates) != 0 {
		t.Errorf("Expected zero duplicates, but found: %v\n", duplicates)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test findDuplicateDepsById() returns duplicate Ids and their Ref values
*/
func TestDependencies_findDuplicateDepsById_WithDuplicates(t *testing.T) {
	// create dependencies array with duplicate base_sdk and boards Ids
	depsArr := []ConanSltDepsJson{
		{Id: "boards", Ref: "boards/1.2.0@silabs#6526dc2044a601741762c12366074f21"},
		{Id: "boards", Ref: "boards/1.1.1@silabs#39cc9109ecaf2812ec908d854e0c17e6"},
		{Id: "base_sdk", Ref: "base_sdk/2026.6.1@silabs#81c154a32241f3ac1b471f511ce18793"},
		{Id: "base_sdk", Ref: "base_sdk/2026.12.0@silabs#716052badc1ee855a7abbf99407f2d41"},
		{Id: "wisun", Ref: "wisun/2.14.0-alpha.47@silabs#e8e317c695effd2f2f925d43ea63732aa5bf76e3"},
	}

	// execute method to test behavior
	duplicates := findDuplicateDepsById(depsArr)

	// verify duplicate Ids were found
	if len(duplicates) != 2 {
		t.Errorf("Expected 2 duplicate Ids, but found: %v\n", duplicates)
	}

	expectedBoardsRefs := []string{
		"boards/1.2.0@silabs#6526dc2044a601741762c12366074f21",
		"boards/1.1.1@silabs#39cc9109ecaf2812ec908d854e0c17e6",
	}
	if !reflect.DeepEqual(duplicates["boards"], expectedBoardsRefs) {
		t.Errorf("Expected boards refs to match.\nExpected: %v\nActual: %v\n",
			expectedBoardsRefs, duplicates["boards"])
	}

	expectedBaseSdkRefs := []string{
		"base_sdk/2026.6.1@silabs#81c154a32241f3ac1b471f511ce18793",
		"base_sdk/2026.12.0@silabs#716052badc1ee855a7abbf99407f2d41",
	}
	if !reflect.DeepEqual(duplicates["base_sdk"], expectedBaseSdkRefs) {
		t.Errorf("Expected base_sdk refs to match.\nExpected: %v\nActual: %v\n",
			expectedBaseSdkRefs, duplicates["base_sdk"])
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test createDuplicateDepsFoundError() formats duplicate package error message
*/
func TestDependencies_createDuplicateDepsFoundError_Success(t *testing.T) {
	// create duplicate map with base_sdk and boards refs
	duplicates := DuplicateDepsById{
		"boards": {
			"boards/1.2.0@silabs#6526dc2044a601741762c12366074f21",
			"boards/1.1.1@silabs|build_requires#39cc9109ecaf2812ec908d854e0c17e6",
		},
		"base_sdk": {
			"base_sdk/2026.6.1@silabs|build_requires#81c154a32241f3ac1b471f511ce18793",
			"base_sdk/2026.12.0@silabs#716052badc1ee855a7abbf99407f2d41",
		},
	}

	// execute method to test behavior
	actualErr := createDuplicateDepsFoundError(duplicates)

	// verify formatted error message matches expected output
	if actualErr == nil {
		t.Fatal("Expected error to be non-nil")
	}
	expectedErrMsg := GetDeps_DuplicateDeps_ErrorMessage()
	if !strings.EqualFold(expectedErrMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, actualErr.Error())
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test createDuplicateDepsFoundError() returns nil when duplicate map is empty
*/
func TestDependencies_createDuplicateDepsFoundError_EmptyDuplicates(t *testing.T) {
	// create empty duplicate map
	duplicates := DuplicateDepsById{}

	// execute method to test behavior
	actualErr := createDuplicateDepsFoundError(duplicates)

	// verify no error is returned
	if actualErr != nil {
		t.Errorf("Expected nil error, but got: %v\n", actualErr)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test error when invalid input or no delimiter in output for parseDepsContentFromOutput()
*/
func TestDependencies_parseDepsContentFromOutput_Error_InvalidData(t *testing.T) {

	expectedOutput := ""

	// empty output string
	input := ""
	actualOutput := parseDepsContentFromOutput(input)
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Unexpected output for invalid input '%s'.\nExpected: %s\nActual: %s\n", input, expectedOutput, actualOutput)
	}

	// output without expected delimiter
	input = `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c - Cache
	
	======== Computing necessary packages ========
	Requirements
		gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c:d5e276b6d77d167ce200cac6b8175f682ea97a14 - Invalid`

	// execute method to test behavior
	actualOutput = parseDepsContentFromOutput(input)
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Unexpected output for invalid input '%s'.\nExpected: %s\nActual: %s\n", input, expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test success when output has delimiter with dependencies data for parseDepsContentFromOutput()
*/
func TestDependencies_parseDepsContentFromOutput_Success_OutputWithDepsData(t *testing.T) {

	// set output msg with status followed by delimiter '--------' followed by dependencies data
	outputWithoutErrorMsg := `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661 - Cache
	
	======== Computing necessary packages ========
	Requirements
		gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5 - Download
	--------
	{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null
		}
	}`

	// execute method to test behavior
	actualOutput := parseDepsContentFromOutput(outputWithoutErrorMsg)
	expectedOutput := `{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null
		}
	}`
	// verify correct output
	actualOutput = strings.TrimSpace(actualOutput)
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected: '%s'\nActual: '%s'\nInput '%s'\n", expectedOutput, actualOutput, outputWithoutErrorMsg)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test error when invalid input like malformed JSON for extractDepsFromJsonOutput()
*/
func TestDependencies_extractDepsFromJsonOutput_Error_InvalidJson(t *testing.T) {

	// set input with malformed JSON (missing final closing '}')
	// to trigger error converting JSON output to JSON objects
	invalidJsonInput := `{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null,
			"recipe_revision": "4fb19bcb0d580afecf3db1fb6093c661",
			"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
			"package_revision": "c39a5532c4119c3c7baecf58e9ffa6f5",
			"remote_name": "silabs-conan-production",
			"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production",
			"binary_status": "Download",
			"package_folder": null,
			"package_type": "sdk",
			"installed": false
		}`

	depsArr := []ConanSltDepsJson{}
	actualErr := extractDepsFromJsonOutput(invalidJsonInput, &depsArr)

	// verify correct output
	expectedErrorMsg := "unexpected end of JSON input"
	if !strings.EqualFold(expectedErrorMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", expectedErrorMsg, actualErr.Error())
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test success when extracting dependencies data from JSON input for extractDepsFromJsonOutput()
*/
func TestDependencies_extractDepsFromJsonOutput_Success_OutputWithDepsData(t *testing.T) {

	// set cmd output with valid JSON to allow
	// converting output to JSON format
	validJsonInput := `{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null,
			"recipe_revision": "4fb19bcb0d580afecf3db1fb6093c661",
			"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
			"package_revision": "c39a5532c4119c3c7baecf58e9ffa6f5",
			"remote_name": "silabs-conan-production",
			"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production",
			"binary_status": "Cache",
			"package_folder": "/path/to/conanHomeDir/p/gecko-sdk/p",
			"package_type": "sdk",
			"installed": true
		},
		"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d": {
			"name": "matter_extension",
			"version": "2.3.0-0.test",
			"user": "silabs",
			"channel": null,
			"recipe_revision": "e24b905652c65a8180cf1153630acb76",
			"package_id": "4b857fdeb3cb329acdecd4549c85c2ddef0a8e97",
			"package_revision": "cbbdcb06e4acf1ffc937802b74e61f6d",
			"remote_name": "silabs-conan-production",
			"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production",
			"binary_status": "Download",
			"package_folder": null,
			"package_type": "",
			"installed": false,
		   "slt_requirements": {
				"slc": "~1", "sdm" : "1.2.3"
			}
		}
	}`

	// execute method to test behavior
	depsArr := []ConanSltDepsJson{}
	actualErr := extractDepsFromJsonOutput(validJsonInput, &depsArr)

	// verify correct output
	if actualErr != nil {
		t.Errorf("Unexpected error returned.\nError: %v\n", actualErr)
	}

	if len(depsArr) != 2 {
		t.Errorf("Expected 2 dependencies but returned count of '%v'.\nDepsArr: %v\n", len(depsArr), depsArr)
	}
	for _, depObj := range depsArr {
		if strings.EqualFold(depObj.Id, "gecko-sdk") {
			expectedVersion := "2024.6.0-0.dev"
			if !strings.EqualFold(depObj.Version, expectedVersion) {
				t.Errorf("Expected version '%s' for depObj.\nDepObj: %v\n", expectedVersion, depObj)
			}
			expectedRef := "gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661"
			if !strings.EqualFold(depObj.Ref, expectedRef) {
				t.Errorf("Expected ref '%s' for depObj.\nDepObj: %v\n", expectedRef, depObj)
			}
			expectedInstalledPath := "/path/to/conanHomeDir/p/gecko-sdk/p"
			if !strings.EqualFold(depObj.InstalledPath, expectedInstalledPath) {
				t.Errorf("Expected installed path '%s' for depObj.\nDepObj: %v\n", expectedInstalledPath, depObj)
			}
			expectedPackageType := "sdk"
			if !strings.EqualFold(depObj.PackageType, expectedPackageType) {
				t.Errorf("Expected package type '%s' for depObj.\nDepObj: %v\n", expectedPackageType, depObj)
			}
		}
		if strings.EqualFold(depObj.Id, "matter_extension") {
			expectedVersion := "2.3.0-0.test"
			if !strings.EqualFold(depObj.Version, expectedVersion) {
				t.Errorf("Expected version '%s' for depObj.\nDepObj: %v\n", expectedVersion, depObj)
			}
			expectedRef := "matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76"
			if !strings.EqualFold(depObj.Ref, expectedRef) {
				t.Errorf("Expected ref '%s' for depObj.\nDepObj: %v\n", expectedRef, depObj)
			}
			expectedInstalledPath := ""
			if !strings.EqualFold(depObj.InstalledPath, expectedInstalledPath) {
				t.Errorf("Expected installed path '%s' for depObj.\nDepObj: %v\n", expectedInstalledPath, depObj)
			}
			expectedPackageType := ""
			if !strings.EqualFold(depObj.PackageType, expectedPackageType) {
				t.Errorf("Expected package type '%s' for depObj.\nDepObj: %v\n", expectedPackageType, depObj)
			}
			if len(depObj.CrossBoundary) != 2 {
				t.Errorf("Expected 2 cross boundary object, but count was '%v' for depObj.\nDepObj: %v\n", len(depObj.CrossBoundary), depObj)
			}
		}
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test error reporting when error occurs using reportDepsExecuteError()
*/
func TestDependencies_reportDepsExecuteError_Error(t *testing.T) {
	TestCommon_ReportExecuteCmdError_Err = "capture error during test"
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"

	cmdErrMsg := "error occurred while processing dependencies command"
	cmdErr := errors.New(cmdErrMsg)

	showEmptyResult := true
	ReportExecuteCmdError(cmdErr, showEmptyResult)

	actualErrMsg := TestCommon_ReportExecuteCmdError_Err
	if !strings.EqualFold(cmdErrMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected Error:'%s'\nActual Error: '%s'\n", cmdErrMsg, actualErrMsg)
	}

	expectedOutput := "[]"
	actualOutput := TestCommon_ReportExecuteCmdError_StdOutput
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test error when converting zero Deps JSON objects into JSON string using createJsonFromDepsFound()
*/
func TestDependencies_createJsonFromDepsFound_Success_ZeroDeps(t *testing.T) {

	depsData := []ConanSltDepsJson{}
	isPrettyPrint := false

	jsonOutput, jsonErr := createJsonFromDepsFound(&depsData, isPrettyPrint)

	if jsonErr != nil {
		t.Errorf("Unexpected error converting JSON objects to JSON string.\nError: %v\n", jsonErr)
	}

	actualOutput := string(jsonOutput)
	expectedOutput := "[]"
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected JSON output to match.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test success when converting one Deps JSON objects into JSON pretty print string using createJsonFromDepsFound()
*/
func TestDependencies_createJsonFromDepsFound_Success_OneDepsPrettyPrint(t *testing.T) {

	// create dep input
	depsData := []ConanSltDepsJson{}
	aDep := ConanSltDepsJson{Id: "matter_extension", Version: "2.3.0-0.test", Ref: "matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76",
		InstallerType: "conan", CrossBoundary: []SltCrossBoundaryJson{SltCrossBoundaryJson{Id: "slc", Version: "~1"}}}
	depsData = append(depsData, aDep)

	// execute methods to test behavior
	isPrettyPrint := true
	jsonOutput, jsonErr := createJsonFromDepsFound(&depsData, isPrettyPrint)

	// verify correct results
	if jsonErr != nil {
		t.Errorf("Unexpected error converting JSON objects to JSON string.\nError: %v\n", jsonErr)
	}

	actualOutput := string(jsonOutput)
	//two-space indention
	expectedOutput := `[
  {
    "id": "matter_extension",
    "version": "2.3.0-0.test",
    "ref": "matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76",
    "type": "conan",
    "path": "",
    "package_type": "",
    "crossBoundary": [
      {
        "id": "slc",
        "version": "~1"
      }
    ]
  }
]`
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected JSON output to match.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit Test: test success when converting one Deps JSON objects into JSON string using createJsonFromDepsFound()
*/
func TestDependencies_createJsonFromDepsFound_Success_OneDeps(t *testing.T) {

	// create dep input
	depsData := []ConanSltDepsJson{}
	aDep := ConanSltDepsJson{Id: "matter_extension", Version: "2.3.0-0.test", Ref: "matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76", InstallerType: "conan", CrossBoundary: []SltCrossBoundaryJson{SltCrossBoundaryJson{Id: "slc", Version: "~1"}}, PackageType: "sdk"}
	depsData = append(depsData, aDep)

	// execute methods to test behavior
	isPrettyPrint := false
	jsonOutput, jsonErr := createJsonFromDepsFound(&depsData, isPrettyPrint)

	// verify correct results
	if jsonErr != nil {
		t.Errorf("Unexpected error converting JSON objects to JSON string.\nError: %v\n", jsonErr)
	}

	actualOutput := string(jsonOutput)
	expectedOutput := `[{"id":"matter_extension","version":"2.3.0-0.test","ref":"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76","type":"conan","path":"","package_type":"sdk","crossBoundary":[{"id":"slc","version":"~1"}]}]`
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected JSON output to match.\nExpected:'%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Deps_Test_GlobalVars()
}

/*
Unit test - setDepsDependencyTypes appends Build requirements and Python
requires types to dependency references.
*/
func TestDependencies_setDepsDependencyTypes_Success_ClassifiesDependencies(t *testing.T) {
	// create dependency data and the matching Build requirements reference
	depsArr := createTestDepsForDependencyTypes()
	buildRequiresDeps := createTestBuildRequiresDepsForDependencyTypes()
	testValues := CreateDefaultDepsTestValues()

	// classify dependency types
	setDepsDependencyTypes(&depsArr, buildRequiresDeps, testValues)

	// verify each dependency has the expected reference
	expectedRefs := map[string]string{
		"bluetooth_bgbuild":        "bluetooth_bgbuild/11.2.0-alpha.38@silabs|build_requires#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
		"bluetooth_common":         "bluetooth_common/1.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
		"bluetooth_le":             "bluetooth_le/11.2.0-alpha.40@silabs#4f653a2017c413caf7feaaaed2dfd57cda366ad4",
		"platform":                 "platform/6.2.0-alpha.39@silabs#e2e97655b8f52a4cbbff98ed615861a6",
		"silabs_package_assistant": "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
	}
	for _, dep := range depsArr {
		assert.Equal(t, expectedRefs[dep.Id], dep.Ref, dep.Id)
	}
}

/*
Unit test - setDepsDependencyTypes appends Python requires type
when no Build requirements references are available.
*/
func TestDependencies_setDepsDependencyTypes_Success_EmptyBuildRequirements(t *testing.T) {
	// create dependency data without Build requirements references
	depsArr := createTestDepsForDependencyTypes()
	buildRequiresDeps := []ConanPkgRef{}
	testValues := CreateDefaultDepsTestValues()

	// classify dependency types
	setDepsDependencyTypes(&depsArr, buildRequiresDeps, testValues)

	// verify only the Python requires dependency reference is updated
	for _, dep := range depsArr {
		if dep.Id == "silabs_package_assistant" {
			assert.Equal(t, "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7", dep.Ref)
		} else {
			assert.NotContains(t, dep.Ref, "|", dep.Id)
		}
	}
}

/*
Unit test - setDepsDependencyTypes safely handles nil and empty dependency
data.
*/
func TestDependencies_setDepsDependencyTypes_Success_NilAndEmptyDependencies(t *testing.T) {
	// create Build requirements references for no dependency data
	buildRequiresDeps := createTestBuildRequiresDepsForDependencyTypes()
	emptyDepsArr := []ConanSltDepsJson{}
	testValues := CreateDefaultDepsTestValues()

	// execute classification with nil and empty dependency data
	assert.NotPanics(t, func() {
		setDepsDependencyTypes(nil, buildRequiresDeps, testValues)
		setDepsDependencyTypes(&emptyDepsArr, buildRequiresDeps, testValues)
	})

	// verify the empty dependency data remains empty
	assert.Empty(t, emptyDepsArr)
}

/*
Test TearDown: create and setup resources for tests
*/
func TestDependencies_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

//================ HELPER METHODS ================

func createTestDepsForDependencyTypes() []ConanSltDepsJson {
	return []ConanSltDepsJson{
		{
			Id: "bluetooth_bgbuild", Version: "11.2.0-alpha.38",
			Ref:           "bluetooth_bgbuild/11.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
			InstallerType: "conan", InstalledPath: "/path/to/conanHomeDir/p/bluetdd31a7f64b948/p", PackageType: "sdk",
		},
		{
			Id: "bluetooth_common", Version: "1.2.0-alpha.38",
			Ref:           "bluetooth_common/1.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
			InstallerType: "conan", InstalledPath: "/path/to/conanHomeDir/p/bluet77134bd845cd9/p", PackageType: "sdk",
		},
		{
			Id: "bluetooth_le", Version: "11.2.0-alpha.40",
			Ref:           "bluetooth_le/11.2.0-alpha.40@silabs#4f653a2017c413caf7feaaaed2dfd57cda366ad4",
			InstallerType: "conan", InstalledPath: "/path/to/conanHomeDir/p/bluetd0a211481b2bf/p", PackageType: "sdk",
		},
		{
			Id: "platform", Version: "6.2.0-alpha.39",
			Ref:           "platform/6.2.0-alpha.39@silabs#e2e97655b8f52a4cbbff98ed615861a6",
			InstallerType: "conan", InstalledPath: "/path/to/conanHomeDir/p/platf00386cfd4d0ce/p", PackageType: "sdk",
		},
		{
			Id: "silabs_package_assistant", Version: "1.8.0",
			Ref:           "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			InstallerType: "conan", InstalledPath: "/path/to/conanHomeDir/p/silab39c9921f597a6/e", PackageType: "python_requires",
		},
	}
}

func createTestBuildRequiresDepsForDependencyTypes() []ConanPkgRef {
	var buildRequiresDep ConanPkgRef
	buildRequiresDep.load("bluetooth_bgbuild/11.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5")
	return []ConanPkgRef{buildRequiresDep}
}

func Reset_Deps_Test_GlobalVars() {
	dependenciesShowProgress = false
	dependenciesCheckUpdates = false
	dependenciesUpdate = false
	dependenciesIds = ""
	dependenciesIdFile = ""
	dependenciesOutputFile = ""

	TestDeps_ProgressStdout_Logger.Reset()
	TestDeps_ProgressStderr_Logger.Reset()
	TestDeps_ErrorOutput = ""
	TestDeps_SuccessOutput = ""
	TestDeps_RecipeContents = ""
	TestDeps_ConanCmd = ""

	DepsProgressError = false
	DepsProgressStdoutWriters = []io.Writer{}
	DepsProgressStderrWriters = []io.Writer{}

	// Clean up - clear env var
	TestCommon_ReportExecuteCmdError_Err = ""
	TestCommon_ReportExecuteCmdError_StdOutput = ""
}

func GetDeps_WithProgress_Success_FullOutput() string {
	return `======== Computing dependency graph ========
Graph root
	cli
Requirements
	gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661 - Cache

======== Computing necessary packages ========
Requirements
	gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#fd494a745206ceaea962d966e85c5009 - Download (development)
--------
{
	"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#fd494a745206ceaea962d966e85c5009": {
		"name": "gecko-sdk",
		"version": "2024.6.0-0.dev",
		"user": "silabs",
		"channel": null,
		"recipe_revision": "4fb19bcb0d580afecf3db1fb6093c661",
		"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
		"package_revision": "fd494a745206ceaea962d966e85c5009"
	}
}`
}

func GetDeps_WithProgress_Success_RawProgressStatusOutput() string {
	return `======== Computing dependency graph ========
Graph root
	cli
Requirements
	gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661 - Cache

======== Computing necessary packages ========
Requirements
	gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#fd494a745206ceaea962d966e85c5009 - Download (development)
`
}

func GetDeps_ProgressOutput(isInitalize bool) string {

	if isInitalize {
		return strings.Replace(strings.Replace(strings.ReplaceAll(`{PREFIX}{INIT_CONAN_HOME_DIR}
{PREFIX}{SECURITY_CHECK}
{PREFIX}Validate Package Versions
{PREFIX}Computing dependency graph
{PREFIX}Computing necessary packages
{PREFIX}DONE
`, "{PREFIX}", PROGRESS_PREFIX), "{INIT_CONAN_HOME_DIR}", PROGRESS_INIT_CONAN_HOME_DIR, 1), "{SECURITY_CHECK}", PROGRESS_SECURITY_CHECK, 1)
	} else {
		return strings.Replace(strings.ReplaceAll(`{PREFIX}{SECURITY_CHECK}
{PREFIX}Validate Package Versions
{PREFIX}Computing dependency graph
{PREFIX}Computing necessary packages
{PREFIX}DONE
`, "{PREFIX}", PROGRESS_PREFIX), "{SECURITY_CHECK}", PROGRESS_SECURITY_CHECK, 1)
	}

}

func GetDeps_WithProgress_Success_DepsFoundResults() string {
	return `--------
{
	"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#fd494a745206ceaea962d966e85c5009": {
		"name": "gecko-sdk",
		"version": "2024.6.0-0.dev",
		"user": "silabs",
		"channel": null,
		"recipe_revision": "4fb19bcb0d580afecf3db1fb6093c661",
		"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
		"package_revision": "fd494a745206ceaea962d966e85c5009",
		"package_type": "sdk"
	}
}`
}
func GetDeps_WithProgress_Success_FinalProcessedResults() string {
	return `[{"id":"gecko-sdk","version":"2024.6.0-0.dev","ref":"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661","type":"conan","path":"","package_type":"sdk"}]`
}

func GetDeps_RefsWithVersionRanges_Stdout_Success() string {
	return `--------
{
	"simplicity-sdk/2026.6.0-alpha3@silabs#c71c5dd245bbe537b5df0da000a75ada:3e639762e9c92b2b0d687609e96329eee11608e2#819eefb2500cba9cdc293fad3cb389fe": {
	"name": "simplicity-sdk",
	"version": "2026.6.0-alpha3",
	"user": "silabs",
	"channel": null,
	"recipe_revision": "c71c5dd245bbe537b5df0da000a75ada",
	"package_id": "3e639762e9c92b2b0d687609e96329eee11608e2",
	"package_revision": "819eefb2500cba9cdc293fad3cb389fe",
	"package_type": "sdk"
	},
	"gcc-arm-none-eabi/12.2.rel1@silabs#952ed6d0ddd7d7ce2024b93d7d3b299a:3e639762e9c92b2b0d687609e96329eee11608e2#d97617717f99f46cdebd0cd25dbe00a9": {
	"name": "gcc-arm-none-eabi",
	"version": "12.2.rel1",
	"user": "silabs",
	"channel": null,
	"recipe_revision": "952ed6d0ddd7d7ce2024b93d7d3b299a",
	"package_id": "3e639762e9c92b2b0d687609e96329eee11608e2",
	"package_revision": "d97617717f99f46cdebd0cd25dbe00a9",
	"package_type": "toolchain"
	}
}`
}

func GetDeps_RefsWithVersionRanges_Output_Success() string {
	return `[{"id":"gcc-arm-none-eabi","version":"12.2.rel1","ref":"gcc-arm-none-eabi/12.2.rel1@silabs#952ed6d0ddd7d7ce2024b93d7d3b299a","type":"conan","path":"","package_type":"toolchain"},{"id":"simplicity-sdk","version":"2026.6.0-alpha3","ref":"simplicity-sdk/2026.6.0-alpha3@silabs#c71c5dd245bbe537b5df0da000a75ada","type":"conan","path":"","package_type":"sdk"}]`
}

func GetDeps_WithProgress_Error_FullRawOutput() string {
	return `======== Computing dependency graph ========
Graph root
	cli
Requirements
	simplicity-sdk/2024.6.0-0.dev@silabs#f30a69505f26ff1a2e6177ddacad386c - Cache

======== Computing necessary packages ========
Requirements
	simplicity-sdk/2024.6.0-0.dev@silabs#f30a69505f26ff1a2e6177ddacad386c:da39a3ee5e6b4b0d3255bfef95601890afd80709#f83dd244f56281bfa390ac14b95ab2d5 - Cache
[]
ERROR: 'settings.os' doesn't exist for 'settings'
'settings' possible configurations are none`
}

func GetDeps_WithProgress_ErrorMessage() string {
	return `ERROR: 'settings.os' doesn't exist for 'settings'
'settings' possible configurations are none`
}

func GetDeps_ConanOutput_Stderr_OnePkg_Error_NotResolved_VersionRange() string {
	return `detect_api: Found gcc 7.3
	detect_api: Found gcc 7.3
	
	======== Computing dependency graph ========
	Graph root
	sltConanRecipe3998492669.py: C:\Users\daperez\AppData\Local\Temp\sltConanRecipe3998492669.py
	ERROR: Package '7-zip/[>0]@silabs' not resolved: Version range '>0' from requirement '7-zip/[>0]@silabs' required by '' could not be resolved.`
}

func GetDeps_ConanStderr_Success_TwoPkgs() string {

	return `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661 - Cache
		matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76 - Cache
	
	======== Computing necessary packages ========
	Requirements
		gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5 - Download (development)
		matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d - Download (development)
	`
}

func GetDeps_ConanStdout_Success_TwoPkgs() string {
	return `--------
	{
		"gecko-sdk/2024.6.0-0.dev@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "gecko-sdk",
			"version": "2024.6.0-0.dev",
			"user": "silabs",
			"channel": null,
			"recipe_revision": "4fb19bcb0d580afecf3db1fb6093c661",
			"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
			"package_revision": "c39a5532c4119c3c7baecf58e9ffa6f5",
			"package_type": "sdk",
			"python_requires": "silabs_package_assistant/1.4.1@silabs#a3dbda401281efc2e4dd9bff0ea7dcd4"
		},
		"matter_extension/2.3.0-0.test@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d": {
			"name": "matter_extension",
			"version": "2.3.0-0.test",
			"user": "silabs",
			"channel": null,
			"recipe_revision": "e24b905652c65a8180cf1153630acb76",
			"package_id": "4b857fdeb3cb329acdecd4549c85c2ddef0a8e97",
			"package_revision": "cbbdcb06e4acf1ffc937802b74e61f6d",
		   "slt_requirements": {
				"slc": "~1", "sdm" : "1.2.3"
			},
			"package_type": ""
		}
	}`

}
func GetDeps_ConanStderr_Success_TwoPkgs_WithoutSltReqs() string {
	return `======== Computing dependency graph ========
	Graph root
		cli
	Requirements
		simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661 - Cache
		matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76 - Cache
	
	======== Computing necessary packages ========
	Requirements
		simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5 - Download (development)
		matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d - Download (development)
	`
}

func GetDeps_ConanStderr_Offline_Failure_NoRemoteDefined() string {
	return `======== Computing dependency graph ========
matter_extension/2.8.0@silabs: Not found in local cache, looking in remotes...
Graph root
sltConanRecipe335790563.py: C:\Users\username\.silabs\slt\installs\conan\temp\sltConanRecipe335790563.py
ERROR: Package 'matter_extension/2.8.0@silabs' not resolved: No remote defined.`
}

func GetDeps_Offline_Failure_ErrorMessage() string {
	errMsg := `Package 'matter_extension/2.8.0@silabs' not resolved: No remote defined.`
	return fmt.Sprintf("%s%s", ERR_MSG_OFFLINE_MISSING_DEPS_TEMPLATE, errMsg)
}

func GetDeps_DuplicateDeps_ErrorMessage() string {
	// list of duplicate deps found
	msg := `* base_sdk:
  - base_sdk/2026.12.0@silabs#716052badc1ee855a7abbf99407f2d41
  - base_sdk/2026.6.1@silabs|build_requires#81c154a32241f3ac1b471f511ce18793
* boards:
  - boards/1.1.1@silabs|build_requires#39cc9109ecaf2812ec908d854e0c17e6
  - boards/1.2.0@silabs#6526dc2044a601741762c12366074f21`

	return strings.Replace(ERR_MSG_DUPLICATE_DEPS_FOUND, ERR_MSG_DUPLICATE_DEPS_LIST_PLACEHOLDER, msg, 1)
}

func GetDeps_ConanStderr_DuplicateDeps_Wisun() string {
	return `======== Computing dependency graph ========
Connecting to remote 'sltTempRemote_0' anonymously
base_sdk/2026.6.1@silabs: Not found in local cache, looking in remotes...
base_sdk/2026.6.1@silabs: Checking remote: sltTempRemote_0
base_sdk/2026.6.1@silabs: Downloaded recipe revision 81c154a32241f3ac1b471f511ce18793
boards/1.1.1@silabs: Not found in local cache, looking in remotes...
boards/1.1.1@silabs: Checking remote: sltTempRemote_0
boards/1.1.1@silabs: Downloaded recipe revision 39cc9109ecaf2812ec908d854e0c17e6

Graph root
sltConanRecipe1746960060.py: C:\Users\username\.silabs\slt\installs\conan\temp\sltConanRecipe1746960060.py
Requirements
base_sdk/2026.12.0@silabs#716052badc1ee855a7abbf99407f2d41 - Cache
boards/1.2.0@silabs#6526dc2044a601741762c12366074f21 - Cache
wisun/2.14.0-alpha.47@silabs#e8e317c695effd2f2f925d43ea63732aa5bf76e3 - Cache
Build requirements
base_sdk/2026.6.1@silabs#81c154a32241f3ac1b471f511ce18793 - Downloaded (sltTempRemote_0)
boards/1.1.1@silabs#39cc9109ecaf2812ec908d854e0c17e6 - Downloaded (sltTempRemote_0)
Python requires
silabs_package_assistant/1.4.1@silabs#a3dbda401281efc2e4dd9bff0ea7dcd4 - Downloaded (sltTempRemote_0)
wisun/[~2.14,include_prerelease]@silabs: wisun/2.14.0-alpha.47@silabs

======== Computing necessary packages ========
Requirements
base_sdk/2026.12.0@silabs#716052badc1ee855a7abbf99407f2d41:3e639762e9c92b2b0d687609e96329eee11608e2#82ae22148ef7f7952d8eaff5dba7f870 - Cache
boards/1.2.0@silabs#6526dc2044a601741762c12366074f21:3e639762e9c92b2b0d687609e96329eee11608e2#a54bb826c658353ec7278034d00d7ef0 - Cache
wisun/2.14.0-alpha.47@silabs#e8e317c695effd2f2f925d43ea63732aa5bf76e3:da39a3ee5e6b4b0d3255bfef95601890afd80709#4a6c7b199c42c0320156cd67494aedb0 - Cache
Build requirements
base_sdk/2026.6.1@silabs#81c154a32241f3ac1b471f511ce18793:3e639762e9c92b2b0d687609e96329eee11608e2#7e3389c16ffe50566a3988161cea261f - Download (sltTempRemote_0)
boards/1.1.1@silabs#39cc9109ecaf2812ec908d854e0c17e6:3e639762e9c92b2b0d687609e96329eee11608e2#c7885afc70a8b257ed82ce7c01140b27 - Download (sltTempRemote_0)
Skipped binaries
delta_dfu/1.1.0@silabs`
}

func GetDeps_ConanStdout_DuplicateDeps_Wisun() string {
	return `--------
{
"boards/1.1.1@silabs#39cc9109ecaf2812ec908d854e0c17e6:3e639762e9c92b2b0d687609e96329eee11608e2#c7885afc70a8b257ed82ce7c01140b27": {
"name": "boards",
"version": "1.1.1",
"user": "silabs",
"channel": null,
"recipe_revision": "39cc9109ecaf2812ec908d854e0c17e6",
"package_id": "3e639762e9c92b2b0d687609e96329eee11608e2",
"package_revision": "c7885afc70a8b257ed82ce7c01140b27",
"package_type": "sdk",
"remote_name": "sltTempRemote_0",
"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production/",
"binary_status": "Download",
"package_folder": null,
"installed": false
},
"boards/1.2.0@silabs#6526dc2044a601741762c12366074f21:3e639762e9c92b2b0d687609e96329eee11608e2#a54bb826c658353ec7278034d00d7ef0": {
"name": "boards",
"version": "1.2.0",
"user": "silabs",
"channel": null,
"recipe_revision": "6526dc2044a601741762c12366074f21",
"package_id": "3e639762e9c92b2b0d687609e96329eee11608e2",
"package_revision": "a54bb826c658353ec7278034d00d7ef0",
"package_type": "sdk",
"remote_name": "None",
"remote_url": "None",
"binary_status": "Cache",
"package_folder": "C:\\Users\\daperez\\.silabs\\slt\\installs\\conan\\p\\boardce531d291d7f7\\p",
"installed": true
},
"base_sdk/2026.12.0@silabs#716052badc1ee855a7abbf99407f2d41:3e639762e9c92b2b0d687609e96329eee11608e2#82ae22148ef7f7952d8eaff5dba7f870": {
"name": "base_sdk",
"version": "2026.12.0",
"user": "silabs",
"channel": null,
"recipe_revision": "716052badc1ee855a7abbf99407f2d41",
"package_id": "3e639762e9c92b2b0d687609e96329eee11608e2",
"package_revision": "82ae22148ef7f7952d8eaff5dba7f870",
"package_type": "sdk",
"remote_name": "None",
"remote_url": "None",
"binary_status": "Cache",
"package_folder": "C:\\Users\\daperez\\.silabs\\slt\\installs\\conan\\p\\base_5d0f86d6353de\\p",
"installed": true,
"slt_requirements": {
"slc-cli": "~",
"commander": "~"
}
},
"base_sdk/2026.6.1@silabs#81c154a32241f3ac1b471f511ce18793:3e639762e9c92b2b0d687609e96329eee11608e2#7e3389c16ffe50566a3988161cea261f": {
"name": "base_sdk",
"version": "2026.6.1",
"user": "silabs",
"channel": null,
"recipe_revision": "81c154a32241f3ac1b471f511ce18793",
"package_id": "3e639762e9c92b2b0d687609e96329eee11608e2",
"package_revision": "7e3389c16ffe50566a3988161cea261f",
"package_type": "sdk",
"remote_name": "sltTempRemote_0",
"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production/",
"binary_status": "Download",
"package_folder": null,
"installed": false,
"slt_requirements": {
"slc-cli": "~",
"commander": "~"
}
},
"wisun/2.14.0-alpha.47@silabs#e8e317c695effd2f2f925d43ea63732aa5bf76e3:da39a3ee5e6b4b0d3255bfef95601890afd80709#4a6c7b199c42c0320156cd67494aedb0": {
"name": "wisun",
"version": "2.14.0-alpha.47",
"user": "silabs",
"channel": null,
"recipe_revision": "e8e317c695effd2f2f925d43ea63732aa5bf76e3",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "4a6c7b199c42c0320156cd67494aedb0",
"package_type": "sdk",
"remote_name": "None",
"remote_url": "None",
"binary_status": "Cache",
"package_folder": "C:\\Users\\daperez\\.silabs\\slt\\installs\\conan\\p\\wisun69264a478607a\\p",
"installed": true
}
}`
}

func GetDeps_ConanStderr_BuildAndPythonRequirements() string {
	return `======== Computing dependency graph ========
Connecting to remote 'sltTempRemote_0' anonymously
Connecting to remote 'sltTempRemote_1' anonymously
bluetooth_le/11.2.0-alpha.42@silabs: Not found in local cache, looking in remotes...
bluetooth_le/11.2.0-alpha.42@silabs: Downloaded recipe revision 8c790b093ee32c0556a10255ad2c6abfcedcd896
silabs_package_assistant/1.8.0@silabs: Not found in local cache, looking in remotes...
silabs_package_assistant/1.8.0@silabs: Downloaded recipe revision 1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7
platform/6.2.0-alpha.40@silabs: Not found in local cache, looking in remotes...
platform/6.2.0-alpha.40@silabs: Downloaded recipe revision e5ad2cc2dfbaf33abe221f69263743eb
bluetooth_bgbuild/11.2.0-alpha.39@silabs: Not found in local cache, looking in remotes...
bluetooth_bgbuild/11.2.0-alpha.39@silabs: Downloaded recipe revision 2aad3bba090decc53c3528b51d5ca4fb7c5248ea
Graph root
sltConanRecipe1110789978.py: C:\Users\daperez\.silabs\slt\installs\conan\temp\sltConanRecipe1110789978.py
Requirements
bluetooth_le/11.2.0-alpha.42@silabs#8c790b093ee32c0556a10255ad2c6abfcedcd896 - Downloaded (sltTempRemote_0)
platform/6.2.0-alpha.40@silabs#e5ad2cc2dfbaf33abe221f69263743eb - Downloaded (sltTempRemote_1)
Build requirements
bluetooth_bgbuild/11.2.0-alpha.39@silabs#2aad3bba090decc53c3528b51d5ca4fb7c5248ea - Downloaded (sltTempRemote_1)
Python requires
silabs_package_assistant/1.3.2@silabs|python_requires#62f6b6074a84dce77c1fdcba0dcf44d9 - Downloaded (sltTempRemote_0)
silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7 - Downloaded (sltTempRemote_1)
Resolved version ranges
bluetooth_bgbuild/[>=11.1.0 <11.3.0,include_prerelease]@silabs: bluetooth_bgbuild/11.2.0-alpha.39@silabs
bluetooth_le/[~11.2.0,include_prerelease]@silabs: bluetooth_le/11.2.0-alpha.42@silabs
platform/[>=6.2.0-alpha.3 <6.2.1, include_prerelease]@silabs: platform/6.2.0-alpha.40@silabs
silabs_package_assistant/[>=1.0.7]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[>=1]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[^1.3.2]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[^1.5.2]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[~1.8]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[~1]@silabs: silabs_package_assistant/1.8.0@silabs

======== Computing necessary packages ========`
}

func GetDeps_ConanStdout_BuildAndPythonRequirements() string {
	return `--------
{
"bluetooth_bgbuild/11.2.0-alpha.39@silabs#2aad3bba090decc53c3528b51d5ca4fb7c5248ea:da39a3ee5e6b4b0d3255bfef95601890afd80709#d5033ab0d9c77bee71167a7fe738f920": {
"name": "bluetooth_bgbuild",
"version": "11.2.0-alpha.39",
"user": "silabs",
"channel": null,
"recipe_revision": "2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "d5033ab0d9c77bee71167a7fe738f920",
"package_type": "sdk",
"remote_name": "sltTempRemote_1",
"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production",
"binary_status": "Download",
"package_folder": null,
"installed": false,
"python_requires": "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7|C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\silab39c9921f597a6\\e"
},
"platform/6.2.0-alpha.40@silabs#e5ad2cc2dfbaf33abe221f69263743eb:3e639762e9c92b2b0d687609e96329eee11608e2#c0de411e98a23d0bc3de1ac1f56ddeea": {
"name": "platform",
"version": "6.2.0-alpha.40",
"user": "silabs",
"channel": null,
"recipe_revision": "e5ad2cc2dfbaf33abe221f69263743eb",
"package_id": "3e639762e9c92b2b0d687609e96329eee11608e2",
"package_revision": "c0de411e98a23d0bc3de1ac1f56ddeea",
"package_type": "sdk",
"remote_name": "sltTempRemote_1",
"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production",
"binary_status": "Download",
"package_folder": null,
"installed": false,
"python_requires": "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7|C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\silab39c9921f597a6\\e"
},
"bluetooth_le/11.2.0-alpha.42@silabs#8c790b093ee32c0556a10255ad2c6abfcedcd896:da39a3ee5e6b4b0d3255bfef95601890afd80709#ab62484d74264dab489b02ce02922d9a": {
"name": "bluetooth_le",
"version": "11.2.0-alpha.42",
"user": "silabs",
"channel": null,
"recipe_revision": "8c790b093ee32c0556a10255ad2c6abfcedcd896",
"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
"package_revision": "ab62484d74264dab489b02ce02922d9a",
"package_type": "sdk",
"remote_name": "sltTempRemote_0",
"remote_url": "https://artifactory.silabs.net/artifactory/api/conan/bluetooth-le-sdk-conan-dev",
"binary_status": "Download",
"package_folder": null,
"installed": false,
"python_requires": "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7|C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\silab39c9921f597a6\\e;silabs_package_assistant/1.3.2@silabs|python_requires#62f6b6074a84dce77c1fdcba0dcf44d9|C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\silaba5c374950f123a3\\e"
}
}`
}

func GetDeps_Json_BuildAndPythonRequirements() string {
	return `[
{"ref":"bluetooth_bgbuild/11.2.0-alpha.39@silabs|build_requires#2aad3bba090decc53c3528b51d5ca4fb7c5248ea","child":"sdk"},
{"ref":"bluetooth_le/11.2.0-alpha.42@silabs#8c790b093ee32c0556a10255ad2c6abfcedcd896","child":"sdk"},
{"ref":"platform/6.2.0-alpha.40@silabs#e5ad2cc2dfbaf33abe221f69263743eb","child":"sdk"},
{"ref":"silabs_package_assistant/1.3.2@silabs|python_requires#62f6b6074a84dce77c1fdcba0dcf44d9","child":"python_requires"},
{"ref":"silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7","child":"python_requires"}
]`
}

func GetDeps_ConanStdout_Success_TwoPkgs_WithoutSltReqs() string {
	return `--------
	{
		"simplicity-sdk/2025.12.0-latest@silabs#4fb19bcb0d580afecf3db1fb6093c661:da39a3ee5e6b4b0d3255bfef95601890afd80709#c39a5532c4119c3c7baecf58e9ffa6f5": {
			"name": "simplicity-sdk",
			"version": "2025.12.0-latest",
			"user": "silabs",
			"channel": null,
			"recipe_revision": "4fb19bcb0d580afecf3db1fb6093c661",
			"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
			"package_revision": "c39a5532c4119c3c7baecf58e9ffa6f5",
			"package_type": "sdk"
		},
		"matter_extension/4.0.0-latest@silabs#e24b905652c65a8180cf1153630acb76:4b857fdeb3cb329acdecd4549c85c2ddef0a8e97#cbbdcb06e4acf1ffc937802b74e61f6d": {
			"name": "matter_extension",
			"version": "4.0.0-latest",
			"user": "silabs",
			"channel": null,
			"recipe_revision": "e24b905652c65a8180cf1153630acb76",
			"package_id": "4b857fdeb3cb329acdecd4549c85c2ddef0a8e97",
			"package_revision": "cbbdcb06e4acf1ffc937802b74e61f6d",
			"package_type": ""
		}
	}`
}

/*
Helper function: Create dependencies array with test values

@return dependencies array
*/
func createTestDependenciesArray() []engine_data.ConanDeps {
	return []engine_data.ConanDeps{
		{Ref: "cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090", Child: "apack"},
		{Ref: "gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25", Child: "toolchain"},
		{Ref: "ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d", Child: "apack"},
		{Ref: "pintool_com.silabs.sdk.stack.sisdk_2025.6.3/2025.6.3@silabs#55f2000b00a6c12370857b4051d2c6d9", Child: "sdk"},
		{Ref: "simplicity-sdk/2025.6.3@silabs#d46ff30f22baba239cd97ecebd35d83f", Child: "sdk"},
		{Ref: "silabs_package_assistant/1.4.0@silabs#1234567890", Child: "python_requires"},
	}
}

/*
Helper function: Create dependencies file with test values

@return dependencies file path
*/
func createTestDependenciesFile(depsArr []engine_data.ConanDeps, t *testing.T) (string, error) {
	tempDir := slttestlib.TempDir(t)
	depsFilePath := filepath.Join(tempDir, "deps.json")
	if _, err := engine_data.WriteConanDepsToFile(depsArr, depsFilePath); err != nil {
		return "", err
	}
	return depsFilePath, nil
}

func TestDependencies_SetupConanLockfile_ClassifiesToolsAndFlags(t *testing.T) {
	tests := []struct {
		name               string
		deps               []engine_data.ConanDeps
		requestRefs        []ConanPkgRef
		wantRequires       []string
		wantBuildRequires  []string
		wantPythonRequires []string
	}{
		{
			name: "top-level tools request maps tools child to build_requires",
			deps: []engine_data.ConanDeps{
				{Ref: "cpc/4.10.0-alpha.18@silabs#8cde4b17bf9287f6cb1c4a7e5f1d26e0acf221e7", Child: "sdk"},
				{Ref: "radio_config_generator/1.0.5-rc.2@silabs#2d0d40218ffa6009ca584e34912f14e5905aa02b", Child: "tools"},
				{Ref: "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7", Child: "python_requires"},
			},
			requestRefs: []ConanPkgRef{
				{Name: "cpc", Flags: []string{FLAG_PRERELEASE}},
				{Name: "radio_config_generator", Flags: []string{FLAG_TOOL_REQUIRES}},
			},
			wantRequires: []string{
				"cpc/4.10.0-alpha.18@silabs#8cde4b17bf9287f6cb1c4a7e5f1d26e0acf221e7",
			},
			wantBuildRequires: []string{
				"radio_config_generator/1.0.5-rc.2@silabs#2d0d40218ffa6009ca584e34912f14e5905aa02b",
			},
			wantPythonRequires: []string{
				"silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			},
		},
		{
			name: "transitive tools child stays in requires without top-level tool-requires",
			deps: []engine_data.ConanDeps{
				{Ref: "rail/3.2.0-alpha.9@silabs#69b70142448ccd910c2e0053707d4c4de900f61a", Child: "sdk"},
				{Ref: "radio_config_generator/1.2.0@silabs#864b36f43bcb10ee870e422ba94ef029a4a7458a", Child: "tools"},
				{Ref: "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7", Child: "python_requires"},
			},
			requestRefs: []ConanPkgRef{
				{Name: "rail", Flags: []string{FLAG_ESCAPE, FLAG_PRERELEASE}},
			},
			wantRequires: []string{
				"rail/3.2.0-alpha.9@silabs#69b70142448ccd910c2e0053707d4c4de900f61a",
				"radio_config_generator/1.2.0@silabs#864b36f43bcb10ee870e422ba94ef029a4a7458a",
			},
			wantBuildRequires: []string{},
			wantPythonRequires: []string{
				"silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			},
		},
		{
			name: "tool-requires and build_requires flags go to build_requires",
			deps: []engine_data.ConanDeps{
				{Ref: "wisun/2.14.0-alpha.88@silabs#5f12457044b747a27689a13c05abb358b31ddcf4", Child: "sdk"},
				{Ref: "radio_config_generator/1.0.5-rc.2@silabs|tool-requires#2d0d40218ffa6009ca584e34912f14e5905aa02b", Child: ""},
				{Ref: "bluetooth_bgbuild/11.2.0-alpha.39@silabs|build_requires#2aad3bba090decc53c3528b51d5ca4fb7c5248ea", Child: ""},
				{Ref: "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7", Child: ""},
			},
			wantRequires: []string{
				"wisun/2.14.0-alpha.88@silabs#5f12457044b747a27689a13c05abb358b31ddcf4",
			},
			wantBuildRequires: []string{
				"radio_config_generator/1.0.5-rc.2@silabs#2d0d40218ffa6009ca584e34912f14e5905aa02b",
				"bluetooth_bgbuild/11.2.0-alpha.39@silabs#2aad3bba090decc53c3528b51d5ca4fb7c5248ea",
			},
			wantPythonRequires: []string{
				"silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recipePath := filepath.Join(slttestlib.TempDir(t), "conanfile.py")
			depsFilePath, err := createTestDependenciesFile(tt.deps, t)
			assert.NoError(t, err)

			testValues := CreateDefaultDepsTestValues()
			conanLockfilePath, setupErr := SetupConanLockfile(&installParams{deps: depsFilePath}, testValues, recipePath, tt.requestRefs)
			assert.NoError(t, setupErr)
			assert.NotEmpty(t, conanLockfilePath)
			assert.NotEmpty(t, testValues.conanLockfileContent)

			var lockfileContent struct {
				Requires       []string `json:"requires"`
				BuildRequires  []string `json:"build_requires"`
				PythonRequires []string `json:"python_requires"`
			}
			assert.NoError(t, json.Unmarshal([]byte(testValues.conanLockfileContent), &lockfileContent))
			assert.Equal(t, tt.wantRequires, lockfileContent.Requires)
			assert.Equal(t, tt.wantBuildRequires, lockfileContent.BuildRequires)
			assert.Equal(t, tt.wantPythonRequires, lockfileContent.PythonRequires)
		})
	}
}

func TestIsConanLockfileBuildRequireAndPythonRequire(t *testing.T) {
	tests := []struct {
		name                    string
		dep                     engine_data.ConanDeps
		requestToolRequireNames map[string]struct{}
		wantBuild               bool
		wantPython              bool
	}{
		{
			name:                    "tools child alone stays requires",
			dep:                     engine_data.ConanDeps{Ref: "radio_config_generator/1.0.5-rc.2@silabs#abc", Child: "tools"},
			requestToolRequireNames: nil,
			wantBuild:               false,
			wantPython:              false,
		},
		{
			name:                    "tools child with matching top-level request",
			dep:                     engine_data.ConanDeps{Ref: "radio_config_generator/1.0.5-rc.2@silabs#abc", Child: "tools"},
			requestToolRequireNames: map[string]struct{}{"radio_config_generator": {}},
			wantBuild:               true,
			wantPython:              false,
		},
		{
			name:                    "tool-requires flag",
			dep:                     engine_data.ConanDeps{Ref: "radio_config_generator/1.0.5-rc.2@silabs|tool-requires#abc", Child: "sdk"},
			requestToolRequireNames: nil,
			wantBuild:               true,
			wantPython:              false,
		},
		{
			name:                    "build_requires flag",
			dep:                     engine_data.ConanDeps{Ref: "pkg/1.0@silabs|build_requires#abc", Child: ""},
			requestToolRequireNames: nil,
			wantBuild:               true,
			wantPython:              false,
		},
		{
			name:                    "python_requires child",
			dep:                     engine_data.ConanDeps{Ref: "silabs_package_assistant/1.8.0@silabs#abc", Child: "python_requires"},
			requestToolRequireNames: nil,
			wantBuild:               false,
			wantPython:              true,
		},
		{
			name:                    "python_requires flag",
			dep:                     engine_data.ConanDeps{Ref: "silabs_package_assistant/1.8.0@silabs|python_requires#abc", Child: ""},
			requestToolRequireNames: nil,
			wantBuild:               false,
			wantPython:              true,
		},
		{
			name:                    "regular sdk",
			dep:                     engine_data.ConanDeps{Ref: "cpc/4.10.0@silabs#abc", Child: "sdk"},
			requestToolRequireNames: nil,
			wantBuild:               false,
			wantPython:              false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := ParseConanRefs(tt.dep.Ref)
			assert.Len(t, parsed, 1)
			assert.Equal(t, tt.wantBuild, isConanLockfileBuildRequire(parsed[0], tt.requestToolRequireNames))
			assert.Equal(t, tt.wantPython, isConanLockfilePythonRequire(tt.dep, parsed[0]))
		})
	}
}

const latestAIMLListOutput = `{
	"studio-conan-production": {},
	"studio-conan-development": {
	"aiml/2.0.0@silabs": {},
	"aiml/2.0.1@silabs": {},
	"aiml/2.1.0@silabs": {},
	"aiml/2.1.1@silabs": {},
	"aiml/2.1.2@silabs": {},
	"aiml/2.1.3@silabs": {},
	"aiml/2.2.0@silabs": {},
	"aiml/2.2.1@silabs": {},
	"aiml/2.2.2@silabs": {},
	"aiml/3.0.0@silabs": {},
	"aiml/3.0.1@silabs": {},
	"aiml/3.0.2@silabs": {}
	},
	"sw-arch-channels-conan-development": {},
	"conan-silabs-net": {
	"aiml/2.0.0@silabs": {},
	"aiml/2.1.0@silabs": {},
	"aiml/2.1.2@silabs": {},
	"aiml/2.1.3@silabs": {},
	"aiml/2.2.0@silabs": {},
	"aiml/2.2.1@silabs": {},
	"aiml/2.2.2@silabs": {},
	"aiml/3.0.0@silabs": {},
	"aiml/3.0.1@silabs": {}
	}
	}`

const latestAIMLPrereleaseListOutput = `{
	"studio-conan-production": {},
	"studio-conan-development": {
	"aiml/3.0.0@silabs": {},
	"aiml/3.0.1@silabs": {},
	"aiml/3.0.2@silabs": {}
	},
	"sw-arch-channels-conan-development": {},
	"conan-silabs-net": {
	"aiml/2.2.2@silabs": {},
	"aiml/3.0.0@silabs": {},
	"aiml/3.0.1@silabs": {},
	"aiml/3.0.3-alpha.47@silabs": {}
	}
	}`
