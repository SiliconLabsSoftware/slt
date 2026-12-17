/*******************************************************************************
 * @file
 * @brief Tests Conan package listing with version, prerelease, and channel filters.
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
	"runtime"
	"slices"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestList_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
System Level Test: No arguments. Test using rootCmd.
*/
func TestList_NoArgs(t *testing.T) {
	args := []string{"list"}
	expectedOutputStrings := []string{"Error: required flag(s) \"id\" not set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
System Level Test: list --id * searches prerelease packages as well as releases.
*/
func TestList_SystemTest_IdWildcard_SearchesPrereleasePackages(t *testing.T) {
	if !CONAN_TESTS_RUNNING {
		Setup_Tests(t)
		t.Cleanup(func() {
			Teardown_Tests(t)
		})
	}

	// Initialize Conan home before installing the test executor. Profile
	// detection during initialization also executes a Conan command.
	InitializeConanHomeDir()

	Reset_List_Test_GlobalVars()
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_List_Test_GlobalVars()
	}()

	Setup_Executor_For_Tests(&[]string{"list", "--id", "*"},
		"{}",
		"",
		"",
		"0ms",
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	testExecutor, ok := TestConanCmdExecutors[0].(*TestExecConanCmd)
	if !ok {
		t.Fatal("Expected list command to use TestExecConanCmd")
	}

	RootSystemLevelTester([]string{"list", "--id", "*"}, []string{}, t)

	if testExecutor.Executor.cmdArgs == nil {
		t.Fatal("Expected list --id * to execute a conan list command")
	}

	expectedCmdArgs := []string{
		"list", "--format", "json", "--remote", "*",
		"*/[>0,include_prerelease]@*",
	}
	actualCmdArgs := *testExecutor.Executor.cmdArgs
	if !reflect.DeepEqual(actualCmdArgs, expectedCmdArgs) {
		t.Errorf("Expected list --id * to search prerelease packages.\nExpected: %v\nActual: %v\n",
			expectedCmdArgs, actualCmdArgs)
	}
}

/*
Unit Test: wildcard listing returns recipes with and without channels from every remote.
*/
func TestList_SystemTest_IdWildcard_IncludesChannelAndChannellessRecipes(t *testing.T) {
	// Set up the Conan test environment when this test runs in isolation.
	if !CONAN_TESTS_RUNNING {
		Setup_Tests(t)
		t.Cleanup(func() {
			Teardown_Tests(t)
		})
	}

	// Initialize the Conan home before installing the simulated list executor.
	InitializeConanHomeDir()
	Reset_List_Test_GlobalVars()
	TestConanCmdExecutors = []IExecConanCmd{}
	defer func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_List_Test_GlobalVars()
	}()

	// Configure the raw Conan output containing channel-qualified and channelless recipes.
	stdoutSimulatedOutput := `{
"silabs-conan-production": {
"platform/6.2.0-alpha.72@silabs": {},
"platform/6.2.0-alpha.73@silabs/2026-12": {},
"platform_sixg302/1.3.0-alpha.72@silabs": {},
"platform_sixg302/1.3.0-alpha.73@silabs/2026-12": {},
"rail_library/3.1.0-alpha.2@silabs/task_rail_rail_lib-14846-switch-to-lockfile-based-build-flow_try-follow_symlinks-option": {},
"rail_library/3.1.0-alpha.6@silabs": {}
},
"studio-conan-development": {
"aiml/3.1.0@silabs": {},
"aiml2/3.0.2@silabs/2026-12": {},
"simplicity-sdk/2026.12.0@silabs": {},
"simplicity-sdk2/2026.6.2@silabs/2026-12": {}
},
"public-conan-silabs-net": {
"aiml/3.0.2@silabs": {},
"cmake/3.30.2@silabs": {},
"demo-sdk/2025.12.2@silabs": {},
"gcc-arm-none-eabi/12.2.rel1@silabs": {},
"gcc-arm-none-eabi/14.2.rel1@silabs": {},
"matter_extension/2.9.2@silabs": {},
"pintool_com.silabs.sdk.stack.sisdk_2025.6.3/2025.6.3@silabs": {},
"sidewalk/2.9.2@silabs": {},
"simplicity-sdk/2026.6.2@silabs": {},
"wiseconnect/3.4.1@silabs": {}
}
}`
	stderrSimulatedOutput := `Connecting to remote 'silabs-conan-production' anonymously
Found 16699 pkg/version recipes matching */*@* in silabs-conan-production
Connecting to remote 'studio-conan-development' anonymously
Found 112 pkg/version recipes matching */*@* in studio-conan-development
Connecting to remote 'public-conan-silabs-net' anonymously
Found 65 pkg/version recipes matching */*@* in public-conan-silabs-net`
	args := []string{"list", "--id", "*", "--remote", "*", "--all-pkgs", "--pretty-print", "--show-progress"}
	Setup_Executor_For_Tests(&args, stdoutSimulatedOutput, stderrSimulatedOutput, "", "0ms",
		&TestList_ProgressStdout_Logger, &TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters, &ListProgressStderrWriters)

	// Execute the wildcard list command through the root command.
	RootSystemLevelTester(args, []string{}, t)

	// Decode the engine output into package references grouped by remote.
	var actualData []ConanData
	if err := json.Unmarshal([]byte(TestList_SuccessOutput), &actualData); err != nil {
		t.Fatalf("Expected wildcard list output to be valid JSON: %v", err)
	}
	actualSources := make(map[string]string, len(actualData))
	for _, data := range actualData {
		actualSources[data.Reference] = data.Source
	}

	// Verify every supplied reference is returned from its source remote.
	expectedSources := map[string]string{
		"platform/6.2.0-alpha.72@silabs":                 "silabs-conan-production",
		"platform/6.2.0-alpha.73@silabs/2026-12":         "silabs-conan-production",
		"platform_sixg302/1.3.0-alpha.72@silabs":         "silabs-conan-production",
		"platform_sixg302/1.3.0-alpha.73@silabs/2026-12": "silabs-conan-production",
		"rail_library/3.1.0-alpha.2@silabs/task_rail_rail_lib-14846-switch-to-lockfile-based-build-flow_try-follow_symlinks-option": "silabs-conan-production",
		"rail_library/3.1.0-alpha.6@silabs":                           "silabs-conan-production",
		"aiml/3.1.0@silabs":                                           "studio-conan-development",
		"aiml2/3.0.2@silabs/2026-12":                                  "studio-conan-development",
		"simplicity-sdk/2026.12.0@silabs":                             "studio-conan-development",
		"simplicity-sdk2/2026.6.2@silabs/2026-12":                     "studio-conan-development",
		"aiml/3.0.2@silabs":                                           "public-conan-silabs-net",
		"cmake/3.30.2@silabs":                                         "public-conan-silabs-net",
		"demo-sdk/2025.12.2@silabs":                                   "public-conan-silabs-net",
		"gcc-arm-none-eabi/12.2.rel1@silabs":                          "public-conan-silabs-net",
		"gcc-arm-none-eabi/14.2.rel1@silabs":                          "public-conan-silabs-net",
		"matter_extension/2.9.2@silabs":                               "public-conan-silabs-net",
		"pintool_com.silabs.sdk.stack.sisdk_2025.6.3/2025.6.3@silabs": "public-conan-silabs-net",
		"sidewalk/2.9.2@silabs":                                       "public-conan-silabs-net",
		"simplicity-sdk/2026.6.2@silabs":                              "public-conan-silabs-net",
		"wiseconnect/3.4.1@silabs":                                    "public-conan-silabs-net",
	}
	if !reflect.DeepEqual(actualSources, expectedSources) {
		t.Errorf("Expected wildcard results to match supplied references and remotes.\nExpected: %v\nActual: %v",
			expectedSources, actualSources)
	}

	// Verify each Conan progress line is forwarded to stdout with the progress prefix.
	progressOutput := TestList_ProgressStdout_Logger.String()
	for _, line := range strings.Split(stderrSimulatedOutput, "\n") {
		if !strings.Contains(progressOutput, PROGRESS_PREFIX+line) {
			t.Errorf("Expected progress output to contain: %q\nActual: %s", PROGRESS_PREFIX+line, progressOutput)
		}
	}

	// Verify no progress was emitted to stderr.
	if TestList_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected progress stderr to be empty, got: %s", TestList_ProgressStderr_Logger.String())
	}
}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestList_SystemTest_RequiredArgs_WithProgress_WithLocalCache_WithOsArch_WithProps_WithRelNotes(t *testing.T) {
	// Flow of Execution:
	//  1) list cmd using local cache
	//  2) list cmd using all conan remotes

	// SETUP: Setup input arguments
	prefix := ""

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := GetList_ConanStdoutOutput_AllRemote_LocalCache_AllPkgs_WithOsArch_WithRelNotes()
	stderrSimulatedOutput2 := GetList_ConanStderrOutput_AllRemote_LocalCache_AllPkgs_WithOsArch_WithProps_WithRelNotes(prefix)
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"list", "--id", "*", "--remote", "*", "--local-cache",
		"--os-arch", "--props", "--release-notes", "--all-pkgs", "--pretty-print", "--show-progress"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"list", "--id", "*", "--remote", "*", "--local-cache",
		"--os-arch", "--props", "--release-notes", "--all-pkgs", "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// --- OUTPUT ---
	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestList_SuccessOutput) == 0 {
		t.Error("Expected List status message to be non-empty on success")
	}

	// Expected: remove all whitespace from expected JSON
	osName := runtime.GOOS
	osArch := runtime.GOARCH
	var expectedJsonBuffer bytes.Buffer
	expectedJsonErr := json.Compact(&expectedJsonBuffer,
		[]byte(GetList_ConanEngineOutput_Remote_AllPkgs_LocalCache_WithOsArch_WithProps_WithRelNotes(osName, osArch)))
	if expectedJsonErr != nil {
		t.Errorf("Failed to remove whitepsace from expected JSON.\nError: %s\n", expectedJsonErr.Error())
	}
	expectedOutputJsonStr := expectedJsonBuffer.String()

	// Actual: remove all whitespace from actual json
	var actualJsonBuffer bytes.Buffer
	actualJsonErr := json.Compact(&actualJsonBuffer, []byte(TestList_SuccessOutput))
	if actualJsonErr != nil {
		t.Errorf("Failed to remove whitepsace from actual JSON.\nError: %s\n", actualJsonErr.Error())
	}
	actualOutputJsonStr := actualJsonBuffer.String()

	// Validate: confirm compact (no whitespace) json strings match
	if !strings.EqualFold(actualOutputJsonStr, expectedOutputJsonStr) {
		t.Errorf("Expected list success output to have match.\nExpected: %s\nActual: %s\n",
			expectedOutputJsonStr, actualOutputJsonStr)
	}

	// --- PROGRESS ---
	// Confirm progress output matches
	if TestList_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}
	prefix = PROGRESS_PREFIX
	expectedProgressOutput := fmt.Sprintf("%s%s\n%s\n%s%s\n",
		PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR,
		GetList_ConanStderrOutput_AllRemote_LocalCache_AllPkgs_WithOsArch_WithProps_WithRelNotes(prefix),
		PROGRESS_PREFIX, PROGRESS_DONE)

	if !strings.Contains(expectedProgressOutput, TestList_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to contain list status.\n=== Expected output==\n'%s'\n=== Actual Output ===\n'%s'\n",
			expectedProgressOutput, TestList_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestList_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestList_ProgressStderr_Logger.String())
	}

	// Clean up - reset global vars
	Reset_List_Test_GlobalVars()

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestList_SystemTest_RequiredArgs_NoProgress_OnlyRemotePkgs_NoOsArch(t *testing.T) {
	// Flow of Execution:
	//  1) list cmd using all conan remotes

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := GetList_ConanStdoutOutput_Remote_AllPkgs_NoOsArch()
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"list", "--remote", "*", "--id", "*"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"list", "--id", "*", "--remote", "*", "--all-pkgs", "--pretty-print"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// --- OUTPUT ---
	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestList_SuccessOutput) == 0 {
		t.Error("Expected List status message to be non-empty on success")
	}

	// Expected: remove all whitespace from expected JSON
	var expectedJsonBuffer bytes.Buffer
	expectedJsonErr := json.Compact(&expectedJsonBuffer,
		[]byte(GetList_ConanEngineOutput_Remote_AllPkgs_NoOsArch()))
	if expectedJsonErr != nil {
		t.Errorf("Failed to remove whitepsace from expected JSON.\nError: %s\n", expectedJsonErr.Error())
	}
	expectedOutputJsonStr := expectedJsonBuffer.String()

	// Actual: remove all whitespace from actual json
	var actualJsonBuffer bytes.Buffer
	actualJsonErr := json.Compact(&actualJsonBuffer, []byte(TestList_SuccessOutput))
	if actualJsonErr != nil {
		t.Errorf("Failed to remove whitepsace from actual JSON.\nError: %s\n", actualJsonErr.Error())
	}
	actualOutputJsonStr := actualJsonBuffer.String()

	// Validate: confirm compact (no whitespace) json strings match
	if !strings.EqualFold(actualOutputJsonStr, expectedOutputJsonStr) {
		t.Errorf("Expected list success output to have match.\nExpected: %s\nActual: %s\n",
			expectedOutputJsonStr, actualOutputJsonStr)
	}

	// --- PROGRESS ---
	if TestList_ProgressStdout_Logger.Len() != 0 {
		t.Error("Expected Stdout have zero output, but length was non-zero.")
	}

	// Confirm Error output
	if TestList_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestList_ProgressStderr_Logger.String())
	}

	// Clean up - reset global vars
	Reset_List_Test_GlobalVars()

}

/*
System Level Test: provide required arguments and write JSON output to --output-file.
Test using rootCmd.
*/
func TestList_SystemTest_RequiredArgs_NoProgress_OnlyRemotePkgs_NoOsArch_OutputFile(t *testing.T) {
	stdoutSimulatedOutput1 := GetList_ConanStdoutOutput_Remote_AllPkgs_NoOsArch()
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"list", "--remote", "*", "--id", "*"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	outputFilePath := filepath.Join(slttestlib.TempDir(t), "list_output.json")
	originalFileContents := "Output file originalcontents"
	writeFileErr := os.WriteFile(outputFilePath, []byte(originalFileContents), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create test file: %s", outputFilePath)
	}

	mainArgs := []string{"list", "--id", "*", "--remote", "*", "--all-pkgs", "--pretty-print",
		"--output-file", outputFilePath}

	RootSystemLevelTester(mainArgs, []string{}, t)

	if len(TestList_SuccessOutput) == 0 {
		t.Error("Expected List status message to be non-empty on success")
	}

	assertListJsonSemanticallyEqual(t, TestList_SuccessOutput, GetList_ConanEngineOutput_Remote_AllPkgs_NoOsArch())

	fileContents, readErr := os.ReadFile(outputFilePath)
	if readErr != nil {
		t.Fatalf("Expected output file to exist and be readable, got error: %v", readErr)
	}

	if string(fileContents) == originalFileContents {
		t.Errorf("Expected output file contents to NOTmatch original file contents.\nOriginal: %s\nActual: %s\n",
			originalFileContents, string(fileContents))
	}

	if string(fileContents) != TestList_SuccessOutput {
		t.Errorf("Expected output file contents to match TestList_SuccessOutput.\nExpected: %s\nActual: %s\n",
			TestList_SuccessOutput, string(fileContents))
	}

	if TestList_ProgressStdout_Logger.Len() != 0 {
		t.Error("Expected Stdout have zero output, but length was non-zero.")
	}

	if TestList_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestList_ProgressStderr_Logger.String())
	}

	Reset_List_Test_GlobalVars()
}

// setupListExecuteListCmdRemoteAllPkgsTest configures a simulated conan list executor
// for ExecuteListCmd tests that search all packages on all remotes.
func setupListExecuteListCmdRemoteAllPkgsTest(t *testing.T) {
	t.Helper()
	stdoutSimulatedOutput := GetList_ConanStdoutOutput_Remote_AllPkgs_NoOsArch()
	args := []string{"list", "--remote", "*", "--id", "*"}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		"",
		"",
		"0ms",
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)
}

/*
Unit Test: validate ExecuteListCmd() reports error when --output-file parent directory cannot be created
*/
func TestList_ExecuteListCmd_Error_OutputFile_MkdirFailure(t *testing.T) {
	Setup_Tests(t)
	setupListExecuteListCmdRemoteAllPkgsTest(t)

	origWriter := writeListJsonOutputToFile
	defer func() {
		writeListJsonOutputToFile = origWriter
		Reset_List_Test_GlobalVars()
	}()

	expectedErr := errors.New("simulated mkdir failure")
	writeListJsonOutputToFile = func(outputFilePath string, jsonOutput string) error {
		return expectedErr
	}

	outputFilePath := filepath.Join(slttestlib.TempDir(t), "nested", "list_output.json")
	err := ExecuteListCmd(ListCmdArgs{
		PackageIds:             "*",
		RemoteNamesToSearch:    "*",
		IsReturnAllPkgs:        true,
		IsPrettyPrintJson:      true,
		OutputFile:             outputFilePath,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	})

	if err != nil {
		t.Errorf("Expected ExecuteListCmd to return nil after output-file write error, got: %v", err)
	}
	if !strings.Contains(TestList_ErrorOutput, expectedErr.Error()) {
		t.Errorf("Expected TestList_ErrorOutput to contain mkdir failure, got: '%s'", TestList_ErrorOutput)
	}
	if len(TestList_SuccessOutput) == 0 {
		t.Error("Expected TestList_SuccessOutput to be set even when output-file write fails")
	}
}

/*
Unit Test: validate ExecuteListCmd() reports error when --output-file cannot be created
*/
func TestList_ExecuteListCmd_Error_OutputFile_CreateFileFailure(t *testing.T) {
	Setup_Tests(t)
	setupListExecuteListCmdRemoteAllPkgsTest(t)

	origWriter := writeListJsonOutputToFile
	defer func() {
		writeListJsonOutputToFile = origWriter
		Reset_List_Test_GlobalVars()
	}()

	expectedErr := errors.New("simulated create file failure")
	writeListJsonOutputToFile = func(outputFilePath string, jsonOutput string) error {
		return expectedErr
	}

	outputFilePath := filepath.Join(slttestlib.TempDir(t), "list_output.json")
	err := ExecuteListCmd(ListCmdArgs{
		PackageIds:             "*",
		RemoteNamesToSearch:    "*",
		IsReturnAllPkgs:        true,
		IsPrettyPrintJson:      true,
		OutputFile:             outputFilePath,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	})

	if err != nil {
		t.Errorf("Expected ExecuteListCmd to return nil after output-file write error, got: %v", err)
	}
	if !strings.Contains(TestList_ErrorOutput, expectedErr.Error()) {
		t.Errorf("Expected TestList_ErrorOutput to contain create file failure, got: '%s'", TestList_ErrorOutput)
	}
}

/*
Unit Test: validate ExecuteListCmd() reports error when writing to an existing --output-file fails
*/
func TestList_ExecuteListCmd_Error_OutputFile_WriteExistingFileFailure(t *testing.T) {
	Setup_Tests(t)
	setupListExecuteListCmdRemoteAllPkgsTest(t)

	origWriter := writeListJsonOutputToFile
	defer func() {
		writeListJsonOutputToFile = origWriter
		Reset_List_Test_GlobalVars()
	}()

	expectedErr := errors.New("simulated write to existing file failure")
	writeListJsonOutputToFile = func(outputFilePath string, jsonOutput string) error {
		return expectedErr
	}

	outputFilePath := filepath.Join(slttestlib.TempDir(t), "list_output.json")
	if writeErr := os.WriteFile(outputFilePath, []byte("existing"), 0644); writeErr != nil {
		t.Fatalf("Failed to create existing output file for test: %v", writeErr)
	}

	err := ExecuteListCmd(ListCmdArgs{
		PackageIds:             "*",
		RemoteNamesToSearch:    "*",
		IsReturnAllPkgs:        true,
		IsPrettyPrintJson:      true,
		OutputFile:             outputFilePath,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	})

	if err != nil {
		t.Errorf("Expected ExecuteListCmd to return nil after output-file write error, got: %v", err)
	}
	if !strings.Contains(TestList_ErrorOutput, expectedErr.Error()) {
		t.Errorf("Expected TestList_ErrorOutput to contain write failure, got: '%s'", TestList_ErrorOutput)
	}
}

/*
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestList_InvalidFlagArgs(t *testing.T) {
	args := []string{"list", "--id", "/path/to/conanfile.py", "--format", "json"}
	expectedOutputStrings := []string{"Error: unknown flag: --format", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Unit Test: validate BuildConanListCmd()
*/
func TestList_BuildConanListCmd_Error_ArgMissingValue(t *testing.T) {

	//check error when required argument has no value
	listId = ""
	var testCmdBldr []string
	packageId := ""
	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        true,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)
	if err == nil {
		t.Errorf("Expected error when 'id' is empty string, but error was nil.")
	}

	expectedErrMsg := ERR_MSG_LIST_MISSING_ID_ARG //"list command is missing argument: -id <pkg/version#revision:package_id#revision>"
	if err != nil && !strings.EqualFold(err.Error(), expectedErrMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}

}

/*
Unit Test: validate BuildConanListCmd()
*/
func TestList_BuildConanListCmd_Success_ArgMissingValue(t *testing.T) {

	//check error when required argument has no value
	listId = ""
	var testCmdBldr []string
	packageId := ""

	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)
	if err == nil {
		t.Errorf("Expected error when 'id' is empty string, but error was nil.")
	}

	expectedErrMsg := ERR_MSG_LIST_MISSING_ID_ARG //"list command is missing argument: -id <pkg/version#revision:package_id#revision>"
	if err != nil && !strings.EqualFold(err.Error(), expectedErrMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}

}

/*
Unit Test: validate BuildConanListCmd() when searching for
all packages including OS and Arch
*/
func TestList_BuildConanListCmd_Success_AllPkgs_IncludeOsArch(t *testing.T) {

	// create conan command to searh for all packages and
	// include OS and arch within conan output results
	listId = ""
	var testCmdBldr []string
	packageId := "*"

	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        true,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)

	// Confirm no error
	if err != nil {
		t.Errorf("Unexpected error when building command. Error: %s\n", err.Error())
	}

	// Confirm argument values
	expectedCmdArgs := []string{"list", "--format", "json", "--remote", "*", "*/*@*:*"}
	for index, expectedCmdArgValue := range expectedCmdArgs {
		if !strings.EqualFold(testCmdBldr[index], expectedCmdArgValue) {
			t.Errorf("Error arg value did not match.\nExpected: '%s'\nActual: '%s'\n", expectedCmdArgValue, testCmdBldr[index])
		}
	}
}

/*
Unit Test: validate BuildConanListCmd() when searching for
one package ID including OS and Arch
*/
func TestList_BuildConanListCmd_Success_OnePkgID_IncludeOsArch(t *testing.T) {

	// create conan command to searh for all packages and
	// include OS and arch within conan output results
	listId = ""
	var testCmdBldr []string
	packageId := "simplicity-commander/1.16.3"

	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "*stable*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        true,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)

	// Confirm no error
	if err != nil {
		t.Errorf("Unexpected error when building command. Error: %s\n", err.Error())
	}

	// Confirm argument values
	expectedCmdArgs := []string{"list", "--format", "json", "--remote", "*stable*", "simplicity-commander/1.16.3:*"}
	for index, expectedCmdArgValue := range expectedCmdArgs {
		if !strings.EqualFold(testCmdBldr[index], expectedCmdArgValue) {
			t.Errorf("Error arg value did not match.\nExpected: '%s'\nActual: '%s'\n", expectedCmdArgValue, testCmdBldr[index])
		}
	}
}

/*
Unit Test: validate BuildConanListCmd() when searching for
all packages including OS and Arch
*/
func TestList_BuildConanListCmd_Success_AllPkgs_IncludeProps(t *testing.T) {

	// create conan command to searh for all packages and
	// include OS and arch within conan output results
	listId = ""
	var testCmdBldr []string
	packageId := "*"

	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         true,
		IsIncludeReleaseNotes:  false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)

	// Confirm no error
	if err != nil {
		t.Errorf("Unexpected error when building command. Error: %s\n", err.Error())
	}

	// Confirm argument values
	expectedCmdArgs := []string{"list", "--format", "json", "--remote", "*", "*/*@*:*"}
	for index, expectedCmdArgValue := range expectedCmdArgs {
		if !strings.EqualFold(testCmdBldr[index], expectedCmdArgValue) {
			t.Errorf("Error arg value did not match.\nExpected: '%s'\nActual: '%s'\n", expectedCmdArgValue, testCmdBldr[index])
		}
	}
}

/*
Unit Test: validate BuildConanListCmd() when searching for
one package ID including OS and Arch
*/
func TestList_BuildConanListCmd_Success_OnePkgID_IncludeProps(t *testing.T) {

	// create conan command to searh for all packages and
	// include OS and arch within conan output results
	listId = ""
	var testCmdBldr []string
	packageId := "simplicity-commander/1.16.3"
	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "*stable*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         true,
		IsIncludeReleaseNotes:  false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)

	// Confirm no error
	if err != nil {
		t.Errorf("Unexpected error when building command. Error: %s\n", err.Error())
	}

	// Confirm argument values
	expectedCmdArgs := []string{"list", "--format", "json", "--remote", "*stable*", "simplicity-commander/1.16.3:*"}
	for index, expectedCmdArgValue := range expectedCmdArgs {
		if !strings.EqualFold(testCmdBldr[index], expectedCmdArgValue) {
			t.Errorf("Error arg value did not match.\nExpected: '%s'\nActual: '%s'\n", expectedCmdArgValue, testCmdBldr[index])
		}
	}
}

/*
Unit Test: validate BuildConanListCmd() when searching for
all packages including OS and Arch
*/
func TestList_BuildConanListCmd_Success_AllPkgs_IncludeRelNotes(t *testing.T) {

	// create conan command to searh for all packages and
	// include OS and arch within conan output results
	listId = ""
	var testCmdBldr []string
	packageId := "*"
	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  true,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)

	// Confirm no error
	if err != nil {
		t.Errorf("Unexpected error when building command. Error: %s\n", err.Error())
	}

	// Confirm argument values
	expectedCmdArgs := []string{"list", "--format", "json", "--remote", "*", "*/*@*:*"}
	for index, expectedCmdArgValue := range expectedCmdArgs {
		if !strings.EqualFold(testCmdBldr[index], expectedCmdArgValue) {
			t.Errorf("Error arg value did not match.\nExpected: '%s'\nActual: '%s'\n", expectedCmdArgValue, testCmdBldr[index])
		}
	}
}

/*
Unit Test: validate BuildConanListCmd() when searching for
one package ID including OS and Arch
*/
func TestList_BuildConanListCmd_Success_OnePkgID_IncludeRelNotes(t *testing.T) {

	// create conan command to searh for all packages and
	// include OS and arch within conan output results
	listId = ""
	var testCmdBldr []string
	packageId := "simplicity-commander/1.16.3"
	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "*stable*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  true,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	err := BuildConanListCmd(&testCmdBldr, packageId, mainArgs)

	// Confirm no error
	if err != nil {
		t.Errorf("Unexpected error when building command. Error: %s\n", err.Error())
	}

	// Confirm argument values
	expectedCmdArgs := []string{"list", "--format", "json", "--remote", "*stable*", "simplicity-commander/1.16.3:*"}
	for index, expectedCmdArgValue := range expectedCmdArgs {
		if !strings.EqualFold(testCmdBldr[index], expectedCmdArgValue) {
			t.Errorf("Error arg value did not match.\nExpected: '%s'\nActual: '%s'\n", expectedCmdArgValue, testCmdBldr[index])
		}
	}
}

/*
Unit Test: wildcard IDs without option properties use a channel-optional Conan pattern.
*/
func TestList_BuildConanListCmd_Success_AllPkgs_WithoutOptionProperties(t *testing.T) {
	// Set the wildcard package ID and list options without output properties.
	packageId := "*"
	mainArgs := ListCmdArgs{
		PackageIds:             packageId,
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	var command []string

	// Build the Conan list command.
	err := BuildConanListCmd(&command, packageId, mainArgs)

	// Verify command construction succeeded.
	if err != nil {
		t.Fatalf("Unexpected error when building wildcard command: %v", err)
	}

	// Verify the wildcard pattern includes recipes with and without channels.
	expectedCommand := []string{"list", "--format", "json", "--remote", "*", "*"}
	if !reflect.DeepEqual(command, expectedCommand) {
		t.Errorf("Expected wildcard command to omit a required channel.\nExpected: %v\nActual: %v",
			expectedCommand, command)
	}
}

/*
Unit Test: wildcard IDs preserve an empty version and channel while enabling prerelease searches.
*/
func TestList_PreProcessListIds_Wildcard_PreservesChannelOptionalReference(t *testing.T) {
	// Enable all-package results for an all-remotes package search.
	originalListPkgsAll := listPkgsAll
	listPkgsAll = true
	t.Cleanup(func() {
		listPkgsAll = originalListPkgsAll
	})

	// Parse the wildcard ID.
	pkgs := PreProcessListIds("*", true)

	// Verify exactly one wildcard package reference was created.
	if len(pkgs) != 1 {
		t.Fatalf("Expected one wildcard package reference, got %d: %v", len(pkgs), pkgs)
	}

	// Verify the wildcard reference does not require a version or channel.
	pkg := pkgs[0]
	if pkg.Name != "*" || pkg.Version != "" || pkg.User != "*" || pkg.Channel != "" {
		t.Errorf("Expected wildcard reference with empty version and channel, got: %v", pkg)
	}

	// Verify the wildcard search includes prerelease packages and all remote results.
	if !pkg.hasFlag(FLAG_PRERELEASE) || !pkg.IsAll {
		t.Errorf("Expected wildcard reference to include prereleases and all remotes, got: %v", pkg)
	}
}

func TestList_PreProcessListIds(t *testing.T) {
	// 0. empty string input
	input := ""
	isSearchAllRemotes := false
	result0Values := PreProcessListIds(input, isSearchAllRemotes)
	//result0 := &result0Values

	if len(result0Values) == 0 {
		t.Errorf("Error. Expected one pkg with default value\"*\" when input is: [%s]\n", input)
	}

	if !strings.EqualFold((result0Values)[0].Name, "*") {
		t.Errorf("Error. Expected pkg name to be set to default value '*'. Actual: %v", result0Values[0])
	}
	// use asterik without double quotes
	input = "*"

	isSearchAllRemotes = true
	result1Values := PreProcessListIds(input, isSearchAllRemotes)
	//result1 := &result1Values

	if len(result1Values) == 0 {
		t.Errorf("Error. Expected one pkg with default value '*' when input is: [%s]\n", input)
	}

	if !strings.EqualFold((result1Values)[0].Name, "*") {
		t.Errorf("Error. Expected pkg name to be set to default value '*'. Actual: %v", result1Values[0])
	}

	// surround asterik with double quotes
	input = "\"*\""

	isSearchAllRemotes = true
	result1Values = PreProcessListIds(input, isSearchAllRemotes)
	//result1 = &result1Values

	if len(result1Values) == 0 {
		t.Errorf("Error. Expected one pkg with default value '*' when input is: [%s]\n", input)
	}

	if !strings.EqualFold((result1Values)[0].Name, "*") {
		t.Errorf("Error. Expected pkg name to be set to default value '*'. Actual: %v", result1Values[0])
	}

	// unset so its false for other tests
	isSearchAllRemotes = false

	// 2. single package name
	name := "simplicity-commander"
	input2 := "simplicity-commander"
	result2Values := PreProcessListIds(input2, isSearchAllRemotes)
	//result2 := &result2Values

	if len(result2Values) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input2)
	}

	if !strings.EqualFold((result2Values)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, result2Values[0])
	}

	// 3. single package with name and version with wildcard
	version := "1.16.*"
	input = "simplicity-commander/1.16.*"
	result3Values := PreProcessListIds(input, isSearchAllRemotes)
	//result3 := &result3Values

	if len(result3Values) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((result3Values)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, result3Values[0])
	}

	if !strings.EqualFold((result3Values)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, result3Values[0])
	}

	// 4. single package with name and version
	version = "1.16.3"
	input = "simplicity-commander/1.16.3"
	result4Values := PreProcessListIds(input, isSearchAllRemotes)
	//result4 := &result4Values

	if len(result4Values) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((result4Values)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, result4Values[0])
	}

	if !strings.EqualFold((result4Values)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, result4Values[0])
	}

	// 5. single package with name, version and prerelease
	input = "simplicity-commander/1.16.3/prerelease"
	result5Values := PreProcessListIds(input, isSearchAllRemotes)
	//result5 := &result5Values

	if len(result5Values) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((result5Values)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, result5Values[0])
	}

	if !strings.EqualFold((result5Values)[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, result5Values[0])
	}

	// 6. single package with name and prerelease
	version = "*"
	input = "simplicity-commander/prerelease"
	result6Values := PreProcessListIds(input, isSearchAllRemotes)
	//result6 := &result6Values

	if len(result6Values) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold((result6Values)[0].Name, name) {
		t.Errorf("Error. Expected pkg name to be set. Expected: [%s]\nActual: %v\n", name, result6Values[0])
	}

	if !strings.EqualFold(result6Values[0].Version, version) {
		t.Errorf("Error. Expected pkg version to be set. Expected: [%s]\nActual: %v\n", version, result6Values[0])
	}

	// 7. single package with name, version, prerelease and force
	version = "1.16.3"
	input = "simplicity-commander/1.16.3/prerelease/force"
	result7Values := PreProcessListIds(input, isSearchAllRemotes)
	//result7 := &result7Values

	if len(result7Values) != 1 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold(result7Values[0].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, result7Values[0])
	}

	if !strings.EqualFold(result7Values[0].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, result7Values[0])
	}

	// 8. two packages
	input = "simplicity-commander/1.16.3/prerelease/force;gcc-arm-none-eabi/10.3-2021.10"
	result8Values := PreProcessListIds(input, isSearchAllRemotes)
	//result8 := &result8Values

	if len(result8Values) != 2 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold(result8Values[0].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, result8Values[0])
	}

	if !strings.EqualFold(result8Values[0].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, result8Values[0])
	}

	name = "gcc-arm-none-eabi"
	version = "10.3-2021.10"
	if !strings.EqualFold(result8Values[1].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, result8Values[1])
	}

	if !strings.EqualFold(result8Values[1].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, result8Values[1])
	}

	// 9. three packages
	input = "simplicity-commander/1.16.3/prerelease/force;gcc-arm-none-eabi/10.3-2021.10;gecko-sdk/4.4.0/force"
	result9Values := PreProcessListIds(input, isSearchAllRemotes)
	//result9 := &result9Values

	name = "gecko-sdk"
	version = "4.4.0"

	if len(result9Values) != 3 {
		t.Errorf("Error. Expected one pkg when input is: [%s]\n", input)
	}

	if !strings.EqualFold(result9Values[2].Name, name) {
		t.Errorf("Error. Expected pkg [name] to be set. Expected: [%s]\nActual: %v\n", name, result9Values[2])
	}

	if !strings.EqualFold(result9Values[2].Version, version) {
		t.Errorf("Error. Expected pkg [version] to be set. Expected: [%s]\nActual: %v\n", version, result9Values[2])
	}

}

func TestList_SearchForPackage_OnePkgFound(t *testing.T) {
	// Flow of Execution:
	//  1) list cmd using all conan remotes

	// SETUP: Setup input arguments
	listPrettyPrint = true

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := `{
		"stable": {},
		"testing": {},
		"development": {
			"simplicity-commander/1.16.3@silabs/slt-demo": {}
		}
	}`
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"list", "--remote", "*", "--id", "simplicity-commander/1.16.3|prerelease|force"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	// --- VALID INPUT --
	// 2. Set input args
	pkgValue := ConanPkgRef{Name: "simplicity-commander", Version: "1.16.3", IsPrerelease: true, IsForce: true, IsAll: false}
	var dataFound []ConanData
	remotesStr := ""

	// 3. execute method to test behavior
	listCmdArgs := ListCmdArgs{
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsReturnLatestPkgs:     false,
		IsReturnAllPkgs:        true,
		IsShowProgress:         false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	searchErrors := ListSearchForPackage(pkgValue, &dataFound, listCmdArgs, remotesStr)

	// 4. verify output values
	if searchErrors != nil {
		t.Errorf("Unexpected error returned. Error: [%v]\n", searchErrors)
	}

	if len(dataFound) != 1 {
		t.Errorf("Error list search to return 1 result, but was %d items. Actual: %v\n", len(dataFound), dataFound)
	}
	// verify individual ConanData found
	var expectedDataFound []ConanData
	expectedData1 := ConanData{Id: "simplicity-commander", Version: "1.16.3", Installed: false, Source: "development", PkgId: "simplicity-commander/1.16.3@silabs/slt-demo"}
	expectedDataFound = append(expectedDataFound, expectedData1)

	verifyConanDataFound(expectedDataFound, dataFound, t)

	// Clean up - reset global vars
	Reset_List_Test_GlobalVars()
}

func TestList_SearchForPackage_InvalidPkg(t *testing.T) {
	// --- INVALID INPUT --
	// 5. Set input args. no pkg name set
	pkgValue2 := ConanPkgRef{Name: "", Version: "", IsPrerelease: false, IsForce: false, IsAll: false}
	var dataFound2 []ConanData
	remotesStr := ""

	// 6. execute method to test behavior
	listCmdArgs := ListCmdArgs{
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsReturnLatestPkgs:     false,
		IsReturnAllPkgs:        true,
		IsShowProgress:         false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	searchErrors2 := ListSearchForPackage(pkgValue2, &dataFound2, listCmdArgs, remotesStr)

	// 7. verify output values
	if len(dataFound2) != 0 {
		t.Errorf("Error list search to return 0 result, but was %d items. Actual: %v\n", len(dataFound2), dataFound2)
	}

	if searchErrors2 == nil {
		t.Error("Error list search to return 1 error, but was nil.\n")
	}

	expectedErrorPrefix := ERR_MSG_LIST_MISSING_ID_ARG // "list command is missing argument: -id "
	if searchErrors2 == nil || !strings.EqualFold(searchErrors2.Error(), expectedErrorPrefix) {
		if searchErrors2 == nil {
			t.Errorf("Error! Expected BuildConanListCmd() returned error due missing pkgID. Expected: [%s]\nActutal: [%s]\n", expectedErrorPrefix, searchErrors2)
		} else {
			t.Errorf("Error! Expected BuildConanListCmd() returned error due missing pkgID. Expected: [%s]\nActutal: [%s]\n", expectedErrorPrefix, searchErrors2.Error())
		}
	}
}

func TestList_SearchForPackage_LatestPkgVersion(t *testing.T) {
	// Flow of Execution:
	//  1) list cmd using all conan remotes

	// SETUP: Setup input arguments
	listPrettyPrint = true

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := `{
		"stable": {},
		"testing": {},
		"development": {
			"simplicity-commander/1.16.2@silabs/slt-demo": {},
			"simplicity-commander/1.16.3@silabs/slt-demo": {},
			"simplicity-commander/1.17.3@silabs/slt-demo": {}
		}
	}`
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"list", "--remote", "*", "--id", "simplicity-commander"}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	// --- INVALID INPUT --
	// 8. Set input args.
	pkgValue3 := ConanPkgRef{Name: "simplicity-commander", Version: "*", IsPrerelease: false, IsForce: false, IsAll: false}
	var dataFound []ConanData
	remotesStr := ""

	// execute method to test behavior
	listCmdArgs := ListCmdArgs{
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsReturnLatestPkgs:     true,
		IsReturnAllPkgs:        true,
		IsShowProgress:         false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	searchError := ListSearchForPackage(pkgValue3, &dataFound, listCmdArgs, remotesStr)

	if searchError != nil {
		t.Errorf("Expected return error to be nil.\nError: %v\n", searchError)
	}

	// verify output values
	if len(dataFound) != 1 {
		t.Errorf("Error list search to return 1 result, but was %d items. Actual: %v\n", len(dataFound), dataFound)
	}

	// prepare expected data for verification: latest version
	var expectedDataFound []ConanData
	data1 := ConanData{Id: "simplicity-commander", Version: "1.17.3", Installed: false, Source: "development", PkgId: "simplicity-commander/1.17.3@silabs/slt-demo"}
	expectedDataFound = append(expectedDataFound, data1)

	// loop over expected data to verify actual data
	verifyConanDataFound(expectedDataFound, dataFound, t)

	// Clean up - reset global vars
	Reset_List_Test_GlobalVars()
}

func TestList_SearchForPackage_ErrorExecuteCmd(t *testing.T) {
	// Flow of Execution:
	//  1) list cmd using all conan remotes

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe list --format json --remote * *}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := `Local Cache
	ERROR: Recipe 'gecko-sdk/1.' not found`
	conanSimulatedErrorMsg1 := "list command failed due to invalid input"
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"list", "--id", "gecko-sdk/1."}

	// EXECUTOR #1: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestList_ProgressStdout_Logger,
		&TestList_ProgressStderr_Logger,
		&ListProgressStdoutWriters,
		&ListProgressStderrWriters)

	// --- INVALID INPUT --
	// 8. Set input args.
	pkgValue3 := ConanPkgRef{Name: "gecko-sdk", Version: "1.", IsPrerelease: false, IsForce: false, IsAll: false}
	var dataFound []ConanData
	remotesStr := ""
	TestList_ErrorOutput = "capture error during test"
	TestCommon_ReportExecuteCmdError_StdOutput = "capture cmd output during test"

	// execute method to test behavior
	listCmdArgs := ListCmdArgs{
		RemoteNamesToSearch:    "*",
		IsIncludeLocalCache:    false,
		IsIncludeOsArch:        false,
		IsIncludeProps:         false,
		IsIncludeReleaseNotes:  false,
		IsReturnLatestPkgs:     true,
		IsReturnAllPkgs:        true,
		IsShowProgress:         false,
		IsIncludeReleaseStream: false,
		ExtraArgs:              []string{},
	}
	searchError := ListSearchForPackage(pkgValue3, &dataFound, listCmdArgs, remotesStr)

	// verify results for correctness
	if errors.Is(searchError, nil) {
		t.Error("Expected error message, but error was nil")
	}

	expectedErrMsg := "ERROR: Recipe 'gecko-sdk/1.' not found"
	actualErrMsg := TestList_ErrorOutput
	if !strings.EqualFold(expectedErrMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %v\nActual: %v\n", expectedErrMsg, actualErrMsg)
	}

	expectedOutput := "[]"
	actualOutput := TestCommon_ReportExecuteCmdError_StdOutput
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected: %v\nActual: %v\n", expectedOutput, actualOutput)
	}

	// Clean up - reset global vars
	Reset_List_Test_GlobalVars()
}

func TestList_PostProcessListOutput_OneVersionFound(t *testing.T) {

	// 1. Set up inputs
	cmdOutput := `{
		"gsdk-conan-production": {},
		"gsdk-conan-staging": {},
		"gsdk-conan-development": {
			"simplicity-commander/1.16.3@silabs/slt-demo": {}
		}
	}`
	var dataFound []ConanData
	isIncludeOsArch := false
	isIncludeProps := false
	isIncludeReleaseNotes := false
	isReturnLatestPkgs := false
	isReturnAllPkgs := true
	remotesStr := `{"remotes":[{"name":"gsdk-conan-production","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true},{"name":"gsdk-conan-staging","url":"https://artifactory.silabs.net/gsdk-conan-staging","verify_ssl":true},{"name":"gsdk-conan-development","url":"https://silabs.net/gsdk-conan-development","verify_ssl":true}]}`

	// 2. execute method to test behavior
	PostProcessListOutput(cmdOutput, ListCmdArgs{
		IsReturnLatestPkgs:    isReturnLatestPkgs,
		IsReturnAllPkgs:       isReturnAllPkgs,
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	}, &dataFound, remotesStr)

	// 3. Verify extract data for one package
	if len(dataFound) != 1 {
		t.Errorf("Error list search to return 1 result, but was %d items. Actual: %v\n", len(dataFound), dataFound)
	}

	var expectedDataFound []ConanData
	// when 2 or more packages of the same type for same remote
	// are found, it should return the oldest and newest packages by version
	data1 := ConanData{Id: "simplicity-commander", Version: "1.16.3", Installed: false, Source: "gsdk-conan-development", PkgId: "simplicity-commander/1.16.3@silabs/slt-demo", SourceUrl: "https://silabs.net/gsdk-conan-development"}

	expectedDataFound = append(expectedDataFound, data1)

	verifyConanDataFound(expectedDataFound, dataFound, t)
}

func TestList_PostProcessListOutput_EmitsConanReference(t *testing.T) {
	const ref = "boards/1.1.0@silabs/2026-12"
	cmdOutput := `{"remote":{"` + ref + `":{}}}`
	dataFound := []ConanData{}
	PostProcessListOutput(cmdOutput, ListCmdArgs{IsReturnAllPkgs: true}, &dataFound, "")

	if len(dataFound) != 1 {
		t.Fatalf("expected one package, got %d", len(dataFound))
	}

	jsonOutput, err := createJsonFromDataFound(&dataFound, false)
	if err != nil {
		t.Fatalf("failed to encode package list: %v", err)
	}
	var packages []struct {
		PkgId     string `json:"pkgId"`
		Reference string `json:"ref"`
	}
	if err := json.Unmarshal(jsonOutput, &packages); err != nil {
		t.Fatalf("failed to decode package list: %v", err)
	}
	if len(packages) != 1 {
		t.Fatalf("expected one serialized package, got %d", len(packages))
	}
	if packages[0].PkgId != ref {
		t.Errorf("expected pkgId %q, got %q", ref, packages[0].PkgId)
	}
	if packages[0].Reference != ref {
		t.Errorf("expected ref %q, got %q", ref, packages[0].Reference)
	}
}

func TestList_PostProcessListOutput_MultipleVersionsFound(t *testing.T) {

	// 1. Set up inputs
	cmdOutput := `{
		"gsdk-conan-production": {},
		"gsdk-conan-staging": {},
		"gsdk-conan-development": {
			"simplicity-commander/1.16.2@silabs/slt-demo": {},
			"simplicity-commander/1.16.3@silabs/slt-demo": {},
			"simplicity-commander/1.17.3@silabs/slt-demo": {}
		}
	}`
	var dataFound []ConanData
	isIncludeOsArch := false
	isIncludeProps := false
	isIncludeReleaseNotes := false
	isReturnLatestPkgs := false
	isReturnAllPkgs := false
	remotesStr := `{"remotes":[{"name":"gsdk-conan-production","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true},{"name":"gsdk-conan-staging","url":"https://artifactory.silabs.net/gsdk-conan-staging","verify_ssl":true},{"name":"gsdk-conan-development","url":"https://silabs.net/gsdk-conan-development","verify_ssl":true}]}`

	// 2. execute method to test behavior
	PostProcessListOutput(cmdOutput, ListCmdArgs{
		IsReturnLatestPkgs:    isReturnLatestPkgs,
		IsReturnAllPkgs:       isReturnAllPkgs,
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	}, &dataFound, remotesStr)

	// 3. prepare expected data for verification: oldest and newsest versions
	var expectedDataFound []ConanData
	// when 2 or more packages of the same type for same remote
	// are found, it should return the oldest and newest packages by version
	data1 := ConanData{Id: "simplicity-commander", Version: "1.16.2", Installed: false, Source: "gsdk-conan-development", PkgId: "simplicity-commander/1.16.2@silabs/slt-demo", SourceUrl: "https://silabs.net/gsdk-conan-development"}
	data2 := ConanData{Id: "simplicity-commander", Version: "1.17.3", Installed: false, Source: "gsdk-conan-development", PkgId: "simplicity-commander/1.17.3@silabs/slt-demo", SourceUrl: "https://silabs.net/gsdk-conan-development"}

	expectedDataFound = append(expectedDataFound, data1)
	expectedDataFound = append(expectedDataFound, data2)

	// 4. verify results
	if len(dataFound) != 2 {
		t.Errorf("Error list search to return 2 results, but was %d items. Actual: %v\n", len(dataFound), dataFound)
	}

	// 5. loop over expected data to verify actual data
	verifyConanDataFound(expectedDataFound, dataFound, t)
}

/*
Unit test - PostProcessListOutput() - when multiple versions are
found for a package, return the latest version of the package
*/
func TestList_PostProcessListOutput_MultipleVersionsFound_LatestVersion(t *testing.T) {

	// 1. Set up inputs
	cmdOutput := `{
		"gsdk-conan-production": {},
		"gsdk-conan-staging": {},
		"gsdk-conan-development": {
			"simplicity-commander/1.16.2@silabs/slt-demo": {},
			"simplicity-commander/1.16.3@silabs/slt-demo": {},
			"simplicity-commander/1.17.3@silabs/slt-demo": {}
		}
	}`
	var dataFound []ConanData
	isIncludeOsArch := false
	isIncludeProps := false
	isIncludeReleaseNotes := false
	isReturnLatestPkgs := true
	isReturnAllPkgs := false
	remotesStr := `{"remotes":[{"name":"gsdk-conan-production","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true},{"name":"gsdk-conan-staging","url":"https://artifactory.silabs.net/gsdk-conan-staging","verify_ssl":true},{"name":"gsdk-conan-development","url":"https://silabs.net/gsdk-conan-development","verify_ssl":true}]}`

	// 2. execute method to test behavior
	PostProcessListOutput(cmdOutput, ListCmdArgs{
		IsReturnLatestPkgs:    isReturnLatestPkgs,
		IsReturnAllPkgs:       isReturnAllPkgs,
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	}, &dataFound, remotesStr)

	// 3. prepare expected data for verification: oldest and newsest versions
	var expectedDataFound []ConanData
	// when 2 or more packages of the same type for same remote
	// are found, it should return the newest packages by version
	// when the argument latest==true
	data1 := ConanData{Id: "simplicity-commander", Version: "1.17.3",
		Installed: false, Source: "gsdk-conan-development",
		PkgId:     "simplicity-commander/1.17.3@silabs/slt-demo",
		SourceUrl: "https://silabs.net/gsdk-conan-development",
	}

	expectedDataFound = append(expectedDataFound, data1)

	// 4. verify results
	if len(dataFound) != 1 {
		t.Errorf("Error list search to return 1 results, but was %d items. Actual: %v\n", len(dataFound), dataFound)
	}

	// 5. loop over expected data to verify actual data
	verifyConanDataFound(expectedDataFound, dataFound, t)
}

func TestList_PostProcessListOutput_LocalOneVersionFound(t *testing.T) {

	// 1. Set up inputs
	cmdOutput := `{
		"Local Cache": {
			"simplicity-commander/1.17.3@silabs/slt-demo": {}
		}
	}`
	var dataFound []ConanData
	isIncludeOsArch := false
	isIncludeProps := false
	isIncludeReleaseNotes := false
	isReturnLatestPkgs := false
	isReturnAllPkgs := false
	remotesStr := `{"remotes":[{"name":"gsdk-conan-production","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true},{"name":"gsdk-conan-staging","url":"https://artifactory.silabs.net/gsdk-conan-staging","verify_ssl":true},{"name":"gsdk-conan-development","url":"https://silabs.net/gsdk-conan-development","verify_ssl":true}]}`

	// 2. execute method to test behavior
	PostProcessListOutput(cmdOutput, ListCmdArgs{
		IsReturnLatestPkgs:    isReturnLatestPkgs,
		IsReturnAllPkgs:       isReturnAllPkgs,
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	}, &dataFound, remotesStr)

	// 3. prepare expected data for verification
	var expectedDataFound []ConanData
	data1 := ConanData{Id: "simplicity-commander", Version: "1.17.3", Installed: true, Source: "Local Cache", PkgId: "simplicity-commander/1.17.3@silabs/slt-demo",
		SourceUrl: "https://silabs.net/gsdk-conan-development"}

	expectedDataFound = append(expectedDataFound, data1)

	// 4. verify results
	if len(dataFound) != 1 {
		t.Errorf("Error list search to return 1 result, but was %d items. Actual: %v\n", len(dataFound), dataFound)
	}
	// 5. loop over expected data to verify actual data
	verifyConanDataFound(expectedDataFound, dataFound, t)
}

func TestList_PostProcessListOutput_AllVersionsFound(t *testing.T) {

	// 1. Set up inputs
	cmdOutput := `{
		"gsdk-conan-production": {},
		"gsdk-conan-staging": {},
		"gsdk-conan-development": {
			"gcc-arm-none-eabi/12.2.rel1@silabs/slt-demo": {},
			"gecko-sdk/4.4.0@silabs/slt-demo": {},
			"simplicity-commander/1.17.3@silabs/slt-demo": {},
			"slc_cli/5.8.0.0@silabs/slt-demo": {}
		}
	}`
	var dataFound []ConanData
	isIncludeOsArch := false
	isIncludeProps := false
	isIncludeReleaseNotes := false
	isReturnLatestPkgs := false
	isReturnAllPkgs := false
	remotesStr := `{"remotes":[{"name":"gsdk-conan-production","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true},{"name":"gsdk-conan-staging","url":"https://artifactory.silabs.net/gsdk-conan-staging","verify_ssl":true},{"name":"gsdk-conan-development","url":"https://silabs.net/gsdk-conan-development","verify_ssl":true}]}`

	// 2. execute method to test behavior
	PostProcessListOutput(cmdOutput, ListCmdArgs{
		IsReturnLatestPkgs:    isReturnLatestPkgs,
		IsReturnAllPkgs:       isReturnAllPkgs,
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	}, &dataFound, remotesStr)

	// 3. prepare expected data for verification: oldest and newsest versions
	var expectedDataFound []ConanData
	data1 := ConanData{Id: "gcc-arm-none-eabi", Version: "12.2.rel1", Installed: false, Source: "gsdk-conan-development", PkgId: "gcc-arm-none-eabi/12.2.rel1@silabs/slt-demo", SourceUrl: "https://silabs.net/gsdk-conan-development"}
	data2 := ConanData{Id: "gecko-sdk", Version: "4.4.0", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/4.4.0@silabs/slt-demo", SourceUrl: "https://silabs.net/gsdk-conan-development"}
	data3 := ConanData{Id: "simplicity-commander", Version: "1.17.3", Installed: false, Source: "gsdk-conan-development", PkgId: "simplicity-commander/1.17.3@silabs/slt-demo", SourceUrl: "https://silabs.net/gsdk-conan-development"}
	data4 := ConanData{Id: "slc_cli", Version: "5.8.0.0", Installed: false, Source: "gsdk-conan-development", PkgId: "slc_cli/5.8.0.0@silabs/slt-demo", SourceUrl: "https://silabs.net/gsdk-conan-development"}

	expectedDataFound = append(expectedDataFound, data1)
	expectedDataFound = append(expectedDataFound, data2)
	expectedDataFound = append(expectedDataFound, data3)
	expectedDataFound = append(expectedDataFound, data4)

	// 4. verify results
	if len(dataFound) != 4 {
		t.Errorf("Error list search to return 4 results, but was %d items. Actual: %v\n", len(dataFound), dataFound)
	}

	// 5. loop over expected data to verify actual data
	verifyConanDataFound(expectedDataFound, dataFound, t)
}

func TestList_SortConanDataByVersion_CommanderVersions(t *testing.T) {

	data1 := ConanData{Id: "simplicity-commander", Version: "1.16.2", Installed: false, Source: "gsdk-conan-development", PkgId: "simplicity-commander/1.16.2@silabs/slt-demo"}
	data2 := ConanData{Id: "simplicity-commander", Version: "1.16.8", Installed: false, Source: "gsdk-conan-development", PkgId: "simplicity-commander/1.16.8@silabs/slt-demo"}
	data3 := ConanData{Id: "simplicity-commander", Version: "1.17.3", Installed: false, Source: "gsdk-conan-development", PkgId: "simplicity-commander/1.17.3@silabs/slt-demo"}

	var originalData []ConanData
	originalData = append(originalData, data3)
	originalData = append(originalData, data1)
	originalData = append(originalData, data2)

	SortConanDataByNameAndVersion(&originalData)

	var expectedSortedData []ConanData
	expectedSortedData = append(expectedSortedData, data1)
	expectedSortedData = append(expectedSortedData, data2)
	expectedSortedData = append(expectedSortedData, data3)

	verifyConanDataFound(expectedSortedData, originalData, t)

}

/*
Unit Test: sort matching package references by source as the final tie-breaker.

@param t test context.
*/
func TestList_SortConanDataByVersion_SamePkgIds_DifferentSources(t *testing.T) {
	// 1. Create identical package references with different sources.
	data1 := ConanData{Id: "simplicity-commander", Version: "1.16.2", Installed: false, Source: "Local Cache", PkgId: "simplicity-commander/1.16.2@silabs/slt-demo"}
	data2 := ConanData{Id: "simplicity-commander", Version: "1.16.2", Installed: false, Source: "stable", PkgId: "simplicity-commander/1.16.2@silabs/slt-demo"}
	data3 := ConanData{Id: "simplicity-commander", Version: "1.16.2", Installed: false, Source: "development", PkgId: "simplicity-commander/1.16.2@silabs/slt-demo"}

	// 2. Arrange the data out of source order.
	var originalData []ConanData
	originalData = append(originalData, data3)
	originalData = append(originalData, data1)
	originalData = append(originalData, data2)

	// 3. Sort the data.
	SortConanDataByNameAndVersion(&originalData)

	// 4. Define source-ordered expected data.
	var expectedSortedData []ConanData
	expectedSortedData = append(expectedSortedData, data1)
	expectedSortedData = append(expectedSortedData, data3)
	expectedSortedData = append(expectedSortedData, data2)

	// 5. Verify source is the final tie-breaker.
	verifyConanDataFound(expectedSortedData, originalData, t)

}

/*
Unit Test: sort matching package names and versions by reference user and channel.

@param t test context.
*/
func TestList_SortConanDataByVersion_SameNameVersion_ReferenceFields(t *testing.T) {
	// 1. Create references with different users, numeric channels, and an alphanumeric channel.
	userAlpha := ConanData{Id: "gecko-sdk", Version: "5.0.0", Source: "z-remote", PkgId: "gecko-sdk/5.0.0@alpha/2027-06"}
	channel2025_12_2 := ConanData{Id: "gecko-sdk", Version: "5.0.0", Source: "z-remote", PkgId: "gecko-sdk/5.0.0@silabs/2025.12.2"}
	channel2025_2_10 := ConanData{Id: "gecko-sdk", Version: "5.0.0", Source: "y-remote", PkgId: "gecko-sdk/5.0.0@silabs/2025.2.10"}
	channel2026q4 := ConanData{Id: "gecko-sdk", Version: "5.0.0", Source: "x-remote", PkgId: "gecko-sdk/5.0.0@silabs/2026q4"}
	channel2027_06 := ConanData{Id: "gecko-sdk", Version: "5.0.0", Source: "a-remote", PkgId: "gecko-sdk/5.0.0@silabs/2027-06"}

	// 2. Arrange the data so source ordering conflicts with reference ordering.
	originalData := []ConanData{channel2027_06, channel2026q4, channel2025_12_2, userAlpha, channel2025_2_10}

	// 3. Sort the data.
	SortConanDataByNameAndVersion(&originalData)

	// 4. Define the expected user and numerically ordered channel sequence.
	expectedSortedData := []ConanData{userAlpha, channel2025_2_10, channel2025_12_2, channel2026q4, channel2027_06}

	// 5. Verify user precedes channel and numeric channel segments are not compared lexically.
	verifyConanDataFound(expectedSortedData, originalData, t)
}

func TestList_SortConanDataByVersion_GsdkVersions(t *testing.T) {
	// 1. Create data with GSDK versions
	gsdkData1 := ConanData{Id: "gecko-sdk", Version: "4.4.0", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/4.4.0@silabs/slt-demo"}
	gsdkData2 := ConanData{Id: "gecko-sdk", Version: "4.5.0-0.dev", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/4.5.0-0.dev@silabs"}
	gsdkData3 := ConanData{Id: "gecko-sdk", Version: "4.5.0-ifc1", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/4.5.0-ifc1@silabs/develop"}
	gsdkData4 := ConanData{Id: "gecko-sdk", Version: "5.0.0-0.dev", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/5.0.0-0.dev@silabs"}
	gsdkData5 := ConanData{Id: "gecko-sdk", Version: "2024.6.0-0.dev", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/2024.6.0-0.dev@silabs"}

	// 2. Load GSDK data into array for sorting
	var originalData []ConanData
	originalData = append(originalData, gsdkData3)
	originalData = append(originalData, gsdkData4)
	originalData = append(originalData, gsdkData2)
	originalData = append(originalData, gsdkData5)
	originalData = append(originalData, gsdkData1)

	// 3. Sort data
	SortConanDataByNameAndVersion(&originalData)

	// 4. Create array with values
	var expectedSortedData []ConanData
	expectedSortedData = append(expectedSortedData, gsdkData1)
	expectedSortedData = append(expectedSortedData, gsdkData2)
	expectedSortedData = append(expectedSortedData, gsdkData3)
	expectedSortedData = append(expectedSortedData, gsdkData4)
	expectedSortedData = append(expectedSortedData, gsdkData5)

	// 5. verify correct order of sorted data
	verifyConanDataFound(expectedSortedData, originalData, t)
}

func TestList_SortConanDataByVersion_GccVersions(t *testing.T) {
	// 1. Create data with GSDK versions
	gccData1 := ConanData{Id: "gcc-arm-none-eabi", Version: "7.2-2017.q4", Installed: false, Source: "gsdk-conan-production", PkgId: "gcc-arm-none-eabi/7.2-2017.q4@silabs/stable"}
	gccData2 := ConanData{Id: "gcc-arm-none-eabi", Version: "10.3-2021.10", Installed: false, Source: "gsdk-conan-production", PkgId: "gcc-arm-none-eabi/10.3-2021.10@silabs/stable"}
	gccData3 := ConanData{Id: "gcc-arm-none-eabi", Version: "12.2.rel1", Installed: false, Source: "gsdk-conan-production", PkgId: "gcc-arm-none-eabi/12.2.rel1@silabs/latests"}
	gccData4 := ConanData{Id: "gcc-arm-none-eabi", Version: "13.2.Rel1", Installed: false, Source: "gsdk-conan-production", PkgId: "gcc-arm-none-eabi/13.2.Rel1@silabs/latest"}

	// 2. Load GSDK data into array for sorting
	var originalData []ConanData
	originalData = append(originalData, gccData3)
	originalData = append(originalData, gccData4)
	originalData = append(originalData, gccData2)
	originalData = append(originalData, gccData1)

	// 3. Sort data
	SortConanDataByNameAndVersion(&originalData)

	// 4. Create array with values
	var expectedSortedData []ConanData
	expectedSortedData = append(expectedSortedData, gccData1)
	expectedSortedData = append(expectedSortedData, gccData2)
	expectedSortedData = append(expectedSortedData, gccData3)
	expectedSortedData = append(expectedSortedData, gccData4)

	// 5. verify correct order of sorted data
	verifyConanDataFound(expectedSortedData, originalData, t)
}

func TestList_SortConanDataByVersion_InvalidVersions(t *testing.T) {
	// 1. Create data with GSDK versions
	invalidData1 := ConanData{Id: "gcc-arm-none-eabi", Version: "", Installed: false, Source: "gsdk-conan-production", PkgId: "gcc-arm-none-eabi/@silabs/stable"}
	invalidData2 := ConanData{Id: "gcc-arm-none-eabi", Version: "2024-04-11", Installed: false, Source: "gsdk-conan-production", PkgId: "gcc-arm-none-eabi/2024-04-11@silabs/latests"}
	invalidData3 := ConanData{Id: "gcc-arm-none-eabi", Version: "a.b.c", Installed: false, Source: "gsdk-conan-production", PkgId: "gcc-arm-none-eabi/a.b.c@silabs/stable"}

	// 2. Load GSDK data into array for sorting
	var originalData []ConanData
	originalData = append(originalData, invalidData3)
	originalData = append(originalData, invalidData1)
	originalData = append(originalData, invalidData2)

	// 3. Sort data
	SortConanDataByNameAndVersion(&originalData)

	// 4. Create array with values
	var expectedSortedData []ConanData
	expectedSortedData = append(expectedSortedData, invalidData1)
	expectedSortedData = append(expectedSortedData, invalidData2)
	expectedSortedData = append(expectedSortedData, invalidData3)

	// 5. verify correct order of sorted data
	verifyConanDataFound(expectedSortedData, originalData, t)
}

// Test Case: verifies segment-wise alphanumeric ordering for openthread_internal versions (canonical ascending order).
func TestList_SortConanDataByVersion_OpenthreadInternalExamples(t *testing.T) {
	const pkgID = "openthread_internal"
	const src = "test-remote"

	wantVersions := []string{
		"0.1.3",
		"0.1.4",
		"1.0.0-rc.1",
		"1.0.0-rc-1", // We only split on '.' not '-'
		"1.0.0.0.0.0",
		"1.0.0",
		"1.0",
		"1.2",
		"1.2.3-0.dev",
		"1.2.3-rc.1",
		"1.2.3-rc.2",
		"1.2.3-rc.10",
		"1.2.3+b123",
		"1.2.3.1.dev",
		"1.2.3.4",
		"1.2.c",
		"1.2.d",
		"1.a",
		"1.a.2",
		"1.a.3",
		"1.b",
		"3.0.0-rc.1",
		"3.0.0-rc.2",
		"3.0.0-rc.3",
		"3.0.0",
		"3.0.1",
		"9.1.0-alpha.1",
		"9.1.0-alpha.2",
		"9.1.0",
	}

	var originalData []ConanData
	for _, v := range slices.Backward(wantVersions) {
		originalData = append(originalData, ConanData{
			Id:      pkgID,
			Version: v,
			Source:  src,
			PkgId:   pkgID + "/" + v + "@silabs/stable",
		})
	}

	SortConanDataByNameAndVersion(&originalData)

	if len(originalData) != len(wantVersions) {
		t.Fatalf("length mismatch: got %d want %d", len(originalData), len(wantVersions))
	}

	// Turn the sorted data into a list of versions so we can print them nicely
	var versionStr strings.Builder
	for _, v := range originalData {
		versionStr.WriteString(fmt.Sprintf("  %s\n", v.Version))
	}

	failed := false
	for i := range wantVersions {
		if originalData[i].Version != wantVersions[i] {
			t.Errorf("index %d: got version %q want %q", i, originalData[i].Version, wantVersions[i])
			failed = true
		}
	}
	if failed {
		t.Errorf("Got:\n%s", versionStr.String())
	}
}

// Test Case: numeric-dot release versions sort after prereleases with the same numeric prefix.
func TestList_SortConanDataByVersion_ReleaseSortsAfterPrerelease(t *testing.T) {
	const pkgID = "example-pkg"
	const src = "test-remote"

	wantVersions := []string{
		"2.9.0-alpha.1",
		"2.9.0-beta.1",
		"2.9.0-rc.1",
		"2.9.0",
	}

	var originalData []ConanData
	for i := len(wantVersions) - 1; i >= 0; i-- {
		v := wantVersions[i]
		originalData = append(originalData, ConanData{
			Id:      pkgID,
			Version: v,
			Source:  src,
			PkgId:   pkgID + "/" + v + "@silabs/stable",
		})
	}

	SortConanDataByNameAndVersion(&originalData)

	if len(originalData) != len(wantVersions) {
		t.Fatalf("length mismatch: got %d want %d", len(originalData), len(wantVersions))
	}
	for i := range wantVersions {
		if originalData[i].Version != wantVersions[i] {
			t.Errorf("index %d: got version %q want %q (full order: %#v)", i, originalData[i].Version, wantVersions[i], originalData)
		}
	}
}

// Test Case: release-vs-prerelease ordering applies only when numeric prefixes match.
func TestList_SortConanDataByVersion_ReleasePrereleaseDifferentPrefix(t *testing.T) {
	const pkgID = "example-pkg"
	const src = "test-remote"

	wantVersions := []string{
		"2.9.0-beta.1",
		"2.9.0",
		"2.9.1-beta.1",
	}

	var originalData []ConanData
	for i := len(wantVersions) - 1; i >= 0; i-- {
		v := wantVersions[i]
		originalData = append(originalData, ConanData{
			Id:      pkgID,
			Version: v,
			Source:  src,
			PkgId:   pkgID + "/" + v + "@silabs/stable",
		})
	}

	SortConanDataByNameAndVersion(&originalData)

	if len(originalData) != len(wantVersions) {
		t.Fatalf("length mismatch: got %d want %d", len(originalData), len(wantVersions))
	}
	for i := range wantVersions {
		if originalData[i].Version != wantVersions[i] {
			t.Errorf("index %d: got version %q want %q (full order: %#v)", i, originalData[i].Version, wantVersions[i], originalData)
		}
	}
}

func TestList_ExtractJsonContent_EmptyInput(t *testing.T) {
	// 1. set empty output that does not contain command output in JSON format
	cmdOutput := ""

	// 2. execute method to test behavior
	actualJson := extractJsonContent(cmdOutput)

	// 3. confirm output for JSON extraction
	expectedJson := "{}"

	if !strings.EqualFold(expectedJson, actualJson) {
		t.Errorf("Results for JSON extraction did not match.\nExpected: %s\nActual: %s\n", expectedJson, actualJson)
	}
}

func TestList_ExtractJsonContent_InvalidInput(t *testing.T) {
	// 1. set output that does not contain command output in JSON format
	cmdOutput := `Found 10 pkg/version recipes matching * in gsdk-conan-production
	Found 0 pkg/version recipes matching * in gsdk-conan-staging
	Found 21 pkg/version recipes matching * in gsdk-conan-development
	gsdk-conan-production
	  7-zip
		7-zip/22.01@silabs/stable
	  doxygen
		doxygen/1.9.4@silabs/stable
		doxygen/1.9.5@silabs/stable
		doxygen/1.9.6@silabs/stable
	  gcc-arm-none-eabi
		gcc-arm-none-eabi/10.3-2021.10@silabs/stable
		gcc-arm-none-eabi/12.2.rel1@silabs/latest
	  suds-cli
		suds-cli/1.7.0@silabs/stable
		suds-cli/1.12.0@silabs/stable
		suds-cli/1.13.0@silabs/stable
		suds-cli/1.14.0@silabs/stable`

	// 2. execute method to test behavior
	actualJson := extractJsonContent(cmdOutput)

	// 3. confirm output for JSON extraction
	expectedJson := "{}"

	if !strings.EqualFold(expectedJson, actualJson) {
		t.Errorf("Results for JSON extraction did not match.\nExpected: %s\nActual: %s\n", expectedJson, actualJson)
	}
}

func TestList_ExtractJsonContent_ValidInput(t *testing.T) {
	// 1. set output that does not contain command output in JSON format
	cmdOutput := `Found 10 pkg/version recipes matching * in gsdk-conan-production
	Found 0 pkg/version recipes matching * in gsdk-conan-staging
	Found 21 pkg/version recipes matching * in gsdk-conan-development
	{
		"gsdk-conan-production": {
			"7-zip/22.01@silabs/stable": {},
			"doxygen/1.9.6@silabs/stable": {},
			"gcc-arm-none-eabi/12.2.rel1@silabs/latest": {},
			"suds-cli/1.14.0@silabs/stable": {}
		}
	}`

	// 2. execute method to test behavior
	actualJson := extractJsonContent(cmdOutput)

	// 3. prepare expected JSON
	expectedJson := `{
		"gsdk-conan-production": {
			"7-zip/22.01@silabs/stable": {},
			"doxygen/1.9.6@silabs/stable": {},
			"gcc-arm-none-eabi/12.2.rel1@silabs/latest": {},
			"suds-cli/1.14.0@silabs/stable": {}
		}
	}`

	// 4. confirm expected results
	if !strings.EqualFold(expectedJson, actualJson) {
		t.Errorf("Results for JSON extraction did not match.\nExpected: %s\nActual: %s\n", expectedJson, actualJson)
	}
}

func TestList_CreateJsonFromDataFound_Success_ZeroDataPkgs(t *testing.T) {
	// 1. provide empty array for data
	dataFound := []ConanData{}
	isPrettyPrint := false

	// 2. execute method to test behavior
	jsonOutput, jsonError := createJsonFromDataFound(&dataFound, isPrettyPrint)

	// 3. confirm no error
	if jsonError != nil {
		t.Errorf("Expected JSON error to be nil.\nError: %s\n", jsonError.Error())
	}

	// 4. confirm json output matches expected json
	actualJson := string(jsonOutput)
	expectedJson := "[]"
	if !strings.EqualFold(expectedJson, actualJson) {
		t.Errorf("Expected JSON to match.\nExpected: %s\nActal: %s\n", expectedJson, actualJson)
	}
}

func TestList_CreateJsonFromDataFound_Success_OneDataPkg(t *testing.T) {
	// 1. provide array with data
	data1 := ConanData{Id: "gecko-sdk", Version: "4.4.0", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/4.4.0@silabs/slt-demo", InstallerType: "conan"}

	dataFound := []ConanData{}
	dataFound = append(dataFound, data1)

	// 2. execute method to test behavior
	isPrettyPrint := true
	jsonOutput, jsonError := createJsonFromDataFound(&dataFound, isPrettyPrint)

	// 3. confirm no error
	if jsonError != nil {
		t.Errorf("Expected JSON error to be nil.\nError: %s\n", jsonError.Error())
	}

	// 4. confirm json output matches expected json
	actualJson := string(jsonOutput)
	expectedJson2, _ := json.MarshalIndent(dataFound, "", "  ")
	if !strings.EqualFold(string(expectedJson2), actualJson) {
		t.Errorf("Expected JSON to match.\nExpected: \n'%s'\nActual: \n'%s'\n", expectedJson2, actualJson)
	}
}

func TestList_CreateJsonFromDataFound_Success_MultipleDataPkgs(t *testing.T) {
	// 1. provide array with data
	data1 := ConanData{Id: "gcc-arm-none-eabi", Version: "12.2.rel1", Installed: false, Source: "gsdk-conan-development", PkgId: "gcc-arm-none-eabi/12.2.rel1@silabs/slt-demo", InstallerType: "conan", Archives: []Archive{}, SourceUrl: "https://silabs.net/gsdk-conan-development"}
	data2 := ConanData{Id: "gecko-sdk", Version: "4.4.0", Installed: false, Source: "gsdk-conan-development", PkgId: "gecko-sdk/4.4.0@silabs/slt-demo", InstallerType: "conan", Archives: []Archive{}, SourceUrl: "https://silabs.net/gsdk-conan-development"}

	dataFound := []ConanData{}
	dataFound = append(dataFound, data1)
	dataFound = append(dataFound, data2)
	isPrettyPrint := false

	// 2. execute method to test behavior
	jsonOutput, jsonError := createJsonFromDataFound(&dataFound, isPrettyPrint)

	// 3. confirm no error
	if jsonError != nil {
		t.Errorf("Expected JSON error to be nil.\nError: %s\n", jsonError.Error())
	}

	// 4. confirm json output matches expected json
	actualJson := string(jsonOutput)
	expectedJson := "[{\"id\":\"gcc-arm-none-eabi\",\"version\":\"12.2.rel1\",\"source\":\"gsdk-conan-development\",\"installed\":false,\"pkgId\":\"gcc-arm-none-eabi/12.2.rel1@silabs/slt-demo\",\"installerType\":\"conan\",\"archives\":[],\"sourceUrl\":\"https://silabs.net/gsdk-conan-development\"},{\"id\":\"gecko-sdk\",\"version\":\"4.4.0\",\"source\":\"gsdk-conan-development\",\"installed\":false,\"pkgId\":\"gecko-sdk/4.4.0@silabs/slt-demo\",\"installerType\":\"conan\",\"archives\":[],\"sourceUrl\":\"https://silabs.net/gsdk-conan-development\"}]"
	if !strings.EqualFold(expectedJson, actualJson) {
		t.Errorf("Expected JSON to match.\nExpected: %s\nActal: %s\n", expectedJson, actualJson)
	}
}

func TestList_NormalizeOsName(t *testing.T) {

	// MAC
	names := []string{"OSX", "MACosX", "DaRwIn"}
	expected := OS_NAME_MAC
	for _, input := range names {
		actual := normalizeOsName(input)
		if !strings.EqualFold(actual, expected) {
			t.Errorf("Expected OS name to match.\nExpected: %s\nActal: %s\n", expected, actual)
		}
	}

	// LINUX
	names = []string{"lINux", "Unix"}
	expected = OS_NAME_LINUX
	for _, input := range names {
		actual := normalizeOsName(input)
		if !strings.EqualFold(actual, expected) {
			t.Errorf("Expected ARCH to match.\nExpected: %s\nActal: %s\n", expected, actual)
		}
	}

	// WIN
	names = []string{"WIndoWs", "WIN64"}
	expected = OS_NAME_WIN
	for _, input := range names {
		actual := normalizeOsName(input)
		if !strings.EqualFold(actual, expected) {
			t.Errorf("Expected ARCH to match.\nExpected: %s\nActal: %s\n", expected, actual)
		}
	}

	// NO MATCH
	unknown := []string{"freebsd", "openbsd", "android", "ios"}
	for _, input := range unknown {
		actual := normalizeArchName(input)
		if !strings.EqualFold(actual, input) {
			t.Errorf("Expected unknown ARCH to match original value.\nExpected: %s\nActal: %s\n", expected, actual)
		}
	}
}
func TestList_NormalizeArchName(t *testing.T) {

	// X86_64
	x86_64 := []string{"X86", "aMd64", "X64", "x86_64", "amd64p32"}
	expected := OS_ARCH_AMD64
	for _, input := range x86_64 {
		actual := normalizeArchName(input)
		if !strings.EqualFold(actual, expected) {
			t.Errorf("Expected ARCH to match.\nExpected: %s\nActal: %s\n", expected, actual)
		}
	}

	// ARM64
	arm64 := []string{"AARCH64", "ARm64", "aRmV8", "arm64be"}
	expected = OS_ARCH_ARM64
	for _, input := range arm64 {
		actual := normalizeArchName(input)
		if !strings.EqualFold(actual, expected) {
			t.Errorf("Expected ARCH to match.\nExpected: %s\nActal: %s\n", expected, actual)
		}
	}

	// NO MATCH
	unknown := []string{"mips", "sparc64", "riscv64"}
	for _, input := range unknown {
		actual := normalizeArchName(input)
		if !strings.EqualFold(actual, input) {
			t.Errorf("Expected unknown ARCH to match original value.\nExpected: %s\nActal: %s\n", expected, actual)
		}
	}
}

func TestList_SortOsAndArch_NoValues(t *testing.T) {
	// NONE
	archives := make([]Archive, 0)
	SortOsAndArch(&archives)
	if len(archives) != 0 {
		t.Errorf("Expected archives to be empty, length was %d", len(archives))
	}
}

func TestList_SortOsAndArch_OnlyOSNames(t *testing.T) {

	// ONLY OS NAMES
	archives := make([]Archive, 3)
	archives[0].OS = "windows"
	archives[0].Arch = ""
	archives[1].OS = "darwin"
	archives[1].Arch = ""
	archives[2].OS = "linux"
	archives[2].Arch = ""

	SortOsAndArch(&archives)

	expectedOsNamesOrder := []string{"darwin", "linux", "windows"}
	expectedArchNamesOrder := []string{"", "", ""}

	Archive_Validate_OS_Arch_Values(t, expectedOsNamesOrder, expectedArchNamesOrder,
		archives)

}

func TestList_SortOsAndArch_AllOsAndArchNames(t *testing.T) {

	// ALL COMBOS OF OS & ARCH NAMES
	archives := make([]Archive, 6)
	archives[0].OS = "windows"
	archives[0].Arch = "amd64"
	archives[1].OS = "darwin"
	archives[1].Arch = "arm64"
	archives[2].OS = "linux"
	archives[2].Arch = "arm64"
	archives[3].OS = "windows"
	archives[3].Arch = "arm64"
	archives[4].OS = "darwin"
	archives[4].Arch = "amd64"
	archives[5].OS = "linux"
	archives[5].Arch = "amd64"

	SortOsAndArch(&archives)

	expectedOsNamesOrder := []string{OS_NAME_MAC, OS_NAME_MAC,
		OS_NAME_LINUX, OS_NAME_LINUX, OS_NAME_WIN, OS_NAME_WIN}
	expectedArchNamesOrder := []string{OS_ARCH_AMD64, OS_ARCH_ARM64,
		OS_ARCH_AMD64, OS_ARCH_ARM64, OS_ARCH_AMD64, OS_ARCH_ARM64}

	Archive_Validate_OS_Arch_Values(t, expectedOsNamesOrder, expectedArchNamesOrder,
		archives)
}

func TestList_ExtractOsAndArchFromJson_InfoWithPropsValues(t *testing.T) {
	// 1. set JSON string snippet - 'info' node has zero OS & Arch values
	pkgRevJsonStr := `{
		"revisions": {
			"a81367765f19cf263d6b217b27c88ac3": {
				"timestamp": 1719606597.15,
				"packages": {
					"da39a3ee5e6b4b0d3255bfef95601890afd80709": {
						"info": {
							"options": {
								"compatibleVersion": "2024.12",
								"subPackage": "True",
								"packageType": "sdk",
								"sdkLtsTag": "2024.12.1",
								"releaseStream": "2026-12",
								"releaseNotes": "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0"
							}
						}
					}
				}
			}
		}
	}`

	// 2. convert JSON to json object
	var pkgRevJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract OS & arch values from JSON
	var conanData ConanData
	isIncludeOsArch := true
	isIncludeProps := true
	isIncludeReleaseNotes := true

	// execute method to test behavior
	// Note: implicitly tests extractOsArchFromJson() & extractOptionPropsFromJson()
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeOsArch:        isIncludeOsArch,
		IsIncludeProps:         isIncludeProps,
		IsIncludeReleaseNotes:  isIncludeReleaseNotes,
		IsIncludeReleaseStream: true,
	})

	// 4. confirm OS & arch values match
	if len(conanData.Archives) != 0 {
		t.Errorf("Expected archives array to be zero.\nContent %v\n", conanData.Archives)
	}

	expectedKeys := []string{"compatibleVersion", "subPackage", "packageType", "releaseNotesUrl", "sdkLtsTag", "releaseStream"}
	expectedValues := []string{"2024.12", "True", "sdk", "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0", "2024.12.1", "2026-12"}

	if len(conanData.SltPropertyMap) != len(expectedKeys) {
		t.Errorf("Expected SltPropertyMap to be length %d.\nContent %v\n", len(expectedKeys), conanData.SltPropertyMap)
	}

	for index, expectedKey := range expectedKeys {
		// 5. confirm values match
		expectedValue := expectedValues[index]
		actualValue, valueExists := conanData.SltPropertyMap[expectedKey]
		if valueExists && actualValue != expectedValue {
			t.Errorf("Expected compatibleVersion to exist and match.\nExepected: %v\nMapContent: %v\n",
				expectedValue, conanData.SltPropertyMap)
		}
	}
}

/*
Unit Test: validate ExtractInfoDataFromJson() when extracting only the release stream
*/
func TestList_ExtractInfoDataFromJson_ReleaseStreamOnly(t *testing.T) {
	// 1. Define package revision JSON with a release stream option.
	pkgRevJsonStr := `{
		"revisions": {
			"recipe-revision": {
				"packages": {
					"package-id": {
						"info": {
							"options": {
								"releaseStream": "2026-12",
								"packageType": "sdk"
							}
						}
					}
				}
			}
		}
	}`

	// 2. Decode the package revision JSON.
	var pkgRevJson map[string]interface{}
	if err := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson); err != nil {
		t.Fatalf("Expected to convert JSON string to json object. Error: %v", err)
	}

	// 3. Extract only the release stream.
	var conanData ConanData
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeReleaseStream: true,
	})

	// 4. Verify only the release stream was extracted.
	if len(conanData.SltPropertyMap) != 1 {
		t.Fatalf("Expected one extracted property. Actual: %v", conanData.SltPropertyMap)
	}
	if actualValue := conanData.SltPropertyMap["releaseStream"]; actualValue != "2026-12" {
		t.Errorf("Expected release stream to be %q. Actual: %q", "2026-12", actualValue)
	}
}

/*
*
Unit Test: derive the release stream from a package reference channel when options omit it.
*/
func TestList_ExtractInfoDataFromJson_ReleaseStreamFromPkgChannel(t *testing.T) {
	// 1. Define package revision JSON without a release stream option.
	pkgRevJsonStr := `{
		"revisions": {
			"recipe-revision": {
				"packages": {
					"package-id": {
						"info": {
							"options": {
								"packageType": "sdk"
							}
						}
					}
				}
			}
		}
	}`

	// 2. Decode the package revision JSON.
	var pkgRevJson map[string]interface{}
	if err := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson); err != nil {
		t.Fatalf("Expected to convert JSON string to json object. Error: %v", err)
	}

	// 3. Extract the release stream using a channel-qualified package reference.
	conanData := ConanData{PkgId: "package/1.0@silabs/2026q4"}
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeReleaseStream: true,
	})

	// 4. Verify the package reference channel is used as the release stream.
	if actualValue := conanData.SltPropertyMap["releaseStream"]; actualValue != "2026q4" {
		t.Errorf("Expected release stream to be %q. Actual: %q", "2026q4", actualValue)
	}
}

/*
*
Unit Test: retain the JSON release stream when the package reference channel differs.
*/
func TestList_ExtractInfoDataFromJson_ReleaseStreamOptionTakesPrecedence(t *testing.T) {
	// 1. Define package revision JSON with a release stream option.
	pkgRevJsonStr := `{
		"revisions": {
			"recipe-revision": {
				"packages": {
					"package-id": {
						"info": {
							"options": {
								"releaseStream": "2025.12.2"
							}
						}
					}
				}
			}
		}
	}`

	// 2. Decode the package revision JSON.
	var pkgRevJson map[string]interface{}
	if err := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson); err != nil {
		t.Fatalf("Expected to convert JSON string to json object. Error: %v", err)
	}

	// 3. Extract the release stream using a package reference with a different channel.
	conanData := ConanData{PkgId: "package/1.0@silabs/2026q4"}
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeReleaseStream: true,
	})

	// 4. Verify the JSON release stream is not overwritten by the package channel.
	if actualValue := conanData.SltPropertyMap["releaseStream"]; actualValue != "2025.12.2" {
		t.Errorf("Expected release stream to be %q. Actual: %q", "2025.12.2", actualValue)
	}
}

/*
*
Unit Test: omit the release stream when neither options nor the package reference provides it.
*/
func TestList_ExtractInfoDataFromJson_ReleaseStreamMissingChannel(t *testing.T) {
	// 1. Define package revision JSON without a release stream option.
	pkgRevJsonStr := `{
		"revisions": {
			"recipe-revision": {
				"packages": {
					"package-id": {
						"info": {
							"options": {
								"packageType": "sdk"
							}
						}
					}
				}
			}
		}
	}`

	// 2. Decode the package revision JSON.
	var pkgRevJson map[string]interface{}
	if err := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson); err != nil {
		t.Fatalf("Expected to convert JSON string to json object. Error: %v", err)
	}

	// 3. Extract the release stream using a package reference without a channel.
	conanData := ConanData{PkgId: "package/1.0@silabs"}
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeReleaseStream: true,
	})

	// 4. Verify no release stream is added.
	if _, exists := conanData.SltPropertyMap["releaseStream"]; exists {
		t.Errorf("Expected release stream to be absent. Actual: %q", conanData.SltPropertyMap["releaseStream"])
	}
}

func TestList_ExtractOsAndArchFromJson_PkgWithNoValues(t *testing.T) {
	// 1. set JSON string snippet - 'packages' node has no compatibleVersion, subPackage, OS & arch values
	pkgRevJsonStr := `{
		"revisions": {
			"535ae693ddd32390e0ef08f50b8333d2": {
				"timestamp": 1705912828.883,
				"packages": {}
			}
		}
	}`

	// 2. convert JSON to json object
	var pkgRevJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract compatibleVersion, subPackage, OS & arch values from JSON
	var conanData ConanData
	isIncludeOsArch := true
	isIncludeProps := true
	isIncludeReleaseNotes := true

	// execute method to test behavior
	// Note: implicitly tests extractOsArchFromJson() & extractOptionPropsFromJson()
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	})

	if len(conanData.SltPropertyMap) != 0 {
		t.Errorf("Expected SltPropertyMap to be empty.\nContent %v\n", conanData.SltPropertyMap)
	}

}

func TestList_ExtractOsAndArchFromJson_PkgWithOnlyOSValues(t *testing.T) {
	// 1. set JSON string snippet - 'packages' node with only OS values
	pkgRevJsonStr := Get_PkgRevisionsJson_OnlyOsValues()

	// 2. convert JSON to json object
	var pkgRevJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract OS & arch values from JSON
	var conanData ConanData
	isIncludeOsArch := true
	isIncludeProps := false
	isIncludeReleaseNotes := false

	// execute method to test behavior
	// Note: implicitly tests extractOsArchFromJson() & extractOptionPropsFromJson()
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	})

	// 4. sort values for consistent order
	SortOsAndArch(&conanData.Archives)

	// 5. confirm OS & arch values match
	expectedOsNamesOrder := []string{OS_NAME_MAC, OS_NAME_LINUX, OS_NAME_WIN}
	expectedArchNamesOrder := []string{"", "", ""}

	Archive_Validate_OS_Arch_Values(t, expectedOsNamesOrder, expectedArchNamesOrder,
		conanData.Archives)

	if len(conanData.SltPropertyMap) != 0 {
		t.Errorf("Expected SltPropertyMap to be empty.\nContent %v\n", conanData.SltPropertyMap)
	}
}

func TestList_ExtractOsAndArchFromJson_PkgWithOsAndArchValues(t *testing.T) {
	// 1. set JSON string snippet - 'packages' node with only OS values
	pkgRevJsonStr := Get_PkgRevisionsJson_OsAndArchValues()

	// 2. convert JSON to json object
	var pkgRevJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract OS & arch values from JSON
	var conanData ConanData
	isIncludeOsArch := true
	isIncludeProps := false
	isIncludeReleaseNotes := false

	// execute method to test behavior
	// Note: implicitly tests extractOsArchFromJson() & extractOptionPropsFromJson()
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	})

	// 4. sort values for consistent order
	SortOsAndArch(&conanData.Archives)

	// 5. confirm OS & arch values match
	expectedOsNamesOrder := []string{OS_NAME_MAC, OS_NAME_MAC,
		OS_NAME_LINUX, OS_NAME_LINUX, OS_NAME_WIN}
	expectedArchNamesOrder := []string{OS_ARCH_AMD64, OS_ARCH_ARM64,
		OS_ARCH_AMD64, OS_ARCH_ARM64, OS_ARCH_AMD64}

	Archive_Validate_OS_Arch_Values(t, expectedOsNamesOrder, expectedArchNamesOrder,
		conanData.Archives)

	if len(conanData.SltPropertyMap) != 0 {
		t.Errorf("Expected SltPropertyMap to be empty.\nContent %v\n", conanData.SltPropertyMap)
	}
}

func TestList_ExtractOsAndArchFromJson_InfoWithNoValues(t *testing.T) {
	// 1. set JSON string snippet - 'info' node has zero OS & Arch values
	pkgRevJsonStr := `{
		"revisions": {
			"a81367765f19cf263d6b217b27c88ac3": {
				"timestamp": 1719606597.15,
				"packages": {
					"da39a3ee5e6b4b0d3255bfef95601890afd80709": {
						"info": {}
					}
				}
			}
		}
	}`

	// 2. convert JSON to json object
	var pkgRevJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(pkgRevJsonStr), &pkgRevJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract OS & arch values from JSON
	var conanData ConanData
	isIncludeOsArch := true
	isIncludeProps := true
	isIncludeReleaseNotes := true

	// execute method to test behavior
	// Note: implicitly tests extractOsArchFromJson() & extractOptionPropsFromJson()
	extractInfoDataFromJson(pkgRevJson, &conanData, ListCmdArgs{
		IsIncludeOsArch:       isIncludeOsArch,
		IsIncludeProps:        isIncludeProps,
		IsIncludeReleaseNotes: isIncludeReleaseNotes,
	})

	// 4. confirm OS & arch values match
	if len(conanData.Archives) != 0 {
		t.Errorf("Expected archives array to be zero.\nContent %v\n", conanData.Archives)
	}

	if len(conanData.SltPropertyMap) != 0 {
		t.Errorf("Expected SltPropertyMap to be empty.\nContent %v\n", conanData.SltPropertyMap)
	}
}

func TestList_ExtractOptionPropsFromJson_OptionsNode_ZeroPropsValues(t *testing.T) {
	// 1. set JSON string snippet - 'info' node has zero props & release notes values
	infoNodeJsonStr := `{
		"options": {
		}
	}`

	// 2. convert JSON to json object
	var infoNodeJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(infoNodeJsonStr), &infoNodeJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract OS & arch values from JSON
	var conanData ConanData
	isIncludeProps := true
	isIncludeReleaseNotes := true
	isIncludeReleaseStream := false

	extractOptionPropsFromJson(&infoNodeJson, isIncludeProps, isIncludeReleaseNotes, isIncludeReleaseStream, &conanData)

	if len(conanData.SltPropertyMap) != 0 {
		t.Errorf("Expected SltPropertyMap to be empty.\nContent %v\n", conanData.SltPropertyMap)
	}
}

func TestList_ExtractOptionPropsFromJson_OptionsNode_AllPropsValues_IncludeRelNotes(t *testing.T) {
	// 1. set JSON string snippet - 'info' node has all props & release notes values
	infoNodeJsonStr := `{
		"options": {
			"compatibleVersion": "2024.12",
			"subPackage": "True",
			"packageType": "sdk",
			"sdkLtsTag": "2024.12.1",
			"releaseStream": "2026-12",
			"releaseNotes": "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0"
		}
	}`

	// 2. convert JSON to json object
	var infoNodeJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(infoNodeJsonStr), &infoNodeJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract OS & arch values from JSON
	var conanData ConanData
	isIncludeProps := true
	isIncludeReleaseNotes := true
	isIncludeReleaseStream := false

	extractOptionPropsFromJson(&infoNodeJson, isIncludeProps, isIncludeReleaseNotes, isIncludeReleaseStream, &conanData)

	if _, exists := conanData.SltPropertyMap["releaseStream"]; exists {
		t.Error("Expected release stream to be omitted when not requested")
	}

	expectedKeys := []string{"compatibleVersion", "subPackage", "packageType", "releaseNotesUrl", "sdkLtsTag"}
	expectedValues := []string{"2024.12", "True", "sdk", "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0", "2024.12.1"}

	if len(conanData.SltPropertyMap) != len(expectedKeys) {
		t.Errorf("Expected SltPropertyMap to be length %d.\nContent %v\n", len(expectedKeys), conanData.SltPropertyMap)
	}

	for index, expectedKey := range expectedKeys {
		// 5. confirm compatibleVersion values match
		expectedValue := expectedValues[index]
		actualValue, valueExists := conanData.SltPropertyMap[expectedKey]
		if valueExists && actualValue != expectedValue {
			t.Errorf("Expected compatibleVersion to exist and match.\nExepected: %v\nMapContent: %v\n",
				expectedValue, conanData.SltPropertyMap)
		}
	}

}

/*
Unit Test: validate ExtractOptionPropsFromJson() when extracting the release stream and non-string values
*/
func TestList_ExtractOptionPropsFromJson_ReleaseStreamAndNonStringValues(t *testing.T) {
	// 1. Define options JSON with release stream and non-string values.
	infoNodeJsonStr := `{
		"options": {
			"releaseStream": "2026-12",
			"numericProperty": 42,
			"booleanProperty": true,
			"nullProperty": null
		}
	}`

	// 2. Decode the options JSON.
	var infoNodeJson map[string]interface{}
	if err := json.Unmarshal([]byte(infoNodeJsonStr), &infoNodeJson); err != nil {
		t.Fatalf("Expected to convert JSON string to json object. Error: %v", err)
	}

	// 3. Extract properties with release stream enabled.
	var conanData ConanData
	isIncludeReleaseStream := true
	extractOptionPropsFromJson(&infoNodeJson, true, false, isIncludeReleaseStream, &conanData)

	// 4. Verify release stream and converted values.
	expectedValues := map[string]string{
		"releaseStream":   "2026-12",
		"numericProperty": "42",
		"booleanProperty": "true",
	}
	for key, expectedValue := range expectedValues {
		if actualValue := conanData.SltPropertyMap[key]; actualValue != expectedValue {
			t.Errorf("Expected %s to be %q. Actual: %q", key, expectedValue, actualValue)
		}
	}
	if _, exists := conanData.SltPropertyMap["nullProperty"]; exists {
		t.Error("Expected null property to be omitted")
	}
}

func TestList_ExtractOptionPropsFromJson_OptionsNode_ZeroPropsValues_IncludeRelNotes(t *testing.T) {
	// 1. set JSON string snippet - 'info' node has all props & release notes values
	infoNodeJsonStr := `{
		"options": {
			"compatibleVersion": "2024.12",
			"subPackage": "True",
			"packageType": "sdk",
			"sdkLtsTag": "2024.12.1",
			"releaseNotes": "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0"
		}
	}`

	// 2. convert JSON to json object
	var infoNodeJson map[string]interface{}
	jsonErr := json.Unmarshal([]byte(infoNodeJsonStr), &infoNodeJson)

	if jsonErr != nil {
		t.Errorf("Expected to convert JSON string to json object.\nError: %v\n", jsonErr)
	}

	// 3. extract OS & arch values from JSON
	var conanData ConanData
	isIncludeProps := false
	isIncludeReleaseNotes := true
	isIncludeReleaseStream := false

	extractOptionPropsFromJson(&infoNodeJson, isIncludeProps, isIncludeReleaseNotes, isIncludeReleaseStream, &conanData)

	expectedKeys := []string{"releaseNotesUrl"}
	expectedValues := []string{"https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0"}

	if len(conanData.SltPropertyMap) == len(expectedKeys) {
		t.Errorf("Expected SltPropertyMap to be length %d.\nContent %v\n", len(expectedKeys), conanData.SltPropertyMap)
	}

	for index, expectedKey := range expectedKeys {
		// 5. confirm compatibleVersion values match
		expectedValue := expectedValues[index]
		actualValue, valueExists := conanData.SltPropertyMap[expectedKey]
		if valueExists && actualValue != expectedValue {
			t.Errorf("Expected compatibleVersion to exist and match.\nExepected: %v\nMapContent: %v\n",
				expectedValue, conanData.SltPropertyMap)
		}
	}
}

func TestList_GetConanDataLatestVersionPkgs_Success_0Pkgs(t *testing.T) {
	// list of zero conan data
	conanData := []ConanData{}

	// execute method to test behavior
	latestPkgs := GetConanDataLatestVersionPkgs(&conanData)

	// confirm zero latest pkgs
	if len(*latestPkgs) != 0 {
		t.Errorf("Expected zero latest pkgs. Latest Pkgs: %v\n", *latestPkgs)
	}
}

func TestList_GetConanDataLatestVersionPkgs_Success_9Pkgs(t *testing.T) {
	// list of sorted conan data
	conanData := Get_ConanData_For_Sorting()

	// execute method to test behavior
	latestPkgs := GetConanDataLatestVersionPkgs(conanData)

	// sorted list of latest PkgIds
	expectedPkgIds := []string{"7-zip/22.01@silabs", "aiml/2.0.0@silabs",
		"demo-sdk/2024.12.1@silabs", "matter_extension/2.5.1@silabs", "ninja/1.12.1@silabs",
		"sidewalk/2.4.0@silabs", "simplicity-sdk/2025.06.0@silabs", "wiseconnect/3.5.0@silabs",
		"zap/2024.02.29-nightly@silabs/matter-demo"}

	// confirm correct latest pkgs
	if len(*latestPkgs) != len(expectedPkgIds) {
		t.Errorf("Expected %d latest packages, but count was %d\n. Packages: %v\n",
			len(expectedPkgIds), len(*latestPkgs), *latestPkgs)
	}

	for index, latestPkg := range *latestPkgs {
		if !strings.EqualFold(latestPkg.PkgId, expectedPkgIds[index]) {
			t.Errorf("Expected latest PkgId to match. Expected: %s\nActual: %v\n",
				expectedPkgIds[index], latestPkg)
		}
	}

}

func TestList_GetConanDataOldestAndLatestVersionPkgs_Success(t *testing.T) {
	// list of sorted conan data
	conanData := Get_ConanData_For_Sorting()

	// execute method to test behavior
	latestPkgs := GetConanDataOldestAndLatestVersionPkgs(conanData)

	// sorted list of latest PkgIds
	expectedPkgIds := []string{
		"7-zip/22.01@silabs",
		"aiml/2.0.0@silabs",
		"demo-sdk/2024.12.0@silabs",
		"demo-sdk/2024.12.1@silabs",
		"matter_extension/2.5.0@silabs",
		"matter_extension/2.5.1@silabs",
		"ninja/1.12.1@silabs",
		"sidewalk/2.3.0@silabs",
		"sidewalk/2.4.0@silabs",
		"simplicity-sdk/2024.12.0@silabs",
		"simplicity-sdk/2025.06.0@silabs",
		"wiseconnect/3.4.0@silabs",
		"wiseconnect/3.5.0@silabs",
		"zap/2024.02.29-nightly@silabs/matter-demo"}

	// confirm correct latest pkgs
	if len(*latestPkgs) != len(expectedPkgIds) {
		t.Errorf("Expected %d latest packages, but count was %d\n. Packages: %v\n",
			len(expectedPkgIds), len(*latestPkgs), *latestPkgs)
	}

	for index, latestPkg := range *latestPkgs {
		if !strings.EqualFold(latestPkg.PkgId, expectedPkgIds[index]) {
			t.Errorf("Expected latest PkgId to match. Expected: %s\nActual: %v\n",
				expectedPkgIds[index], latestPkg)
		}
	}

}

/*
Test TearDown: create and setup resources for tests
*/
func TestList_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ===================== HELPER METHODS ====================

func verifyConanDataFound(expectedDataFound []ConanData, dataFound []ConanData, t *testing.T) {
	for index, expectedData := range expectedDataFound {

		if !strings.EqualFold(dataFound[index].Id, expectedData.Id) {
			t.Errorf("Error! Expected package [ID] to match. \nExpected: [%s]\nActual: [%s]\n", expectedData.Id, dataFound[index].Id)
		}

		if !strings.EqualFold(dataFound[index].Version, expectedData.Version) {
			t.Errorf("Error! Expected package [version] to match. \nExpected: [%s]\nActual: [%s]\n", expectedData.Version, dataFound[index].Version)
		}

		if !strings.EqualFold(dataFound[index].Source, expectedData.Source) {
			t.Errorf("Error! Expected package [source] to match. \nExpected: [%s]\nActual: [%s]\n", expectedData.Source, dataFound[index].Source)
		}

		if !strings.EqualFold(dataFound[index].PkgId, expectedData.PkgId) {
			t.Errorf("Error! Expected package [PkgId] to match. \nExpected: [%s]\nActual: [%s]\n", expectedData.PkgId, dataFound[index].PkgId)
		}

		if dataFound[index].Installed != expectedData.Installed {
			t.Errorf("Error! Expected package [Installed] to match. \nExpected: [%t]\nActual: [%t]\n", expectedData.Installed, dataFound[index].Installed)
		}
	}
}

func Archive_Validate_OS_Arch_Values(t *testing.T, expectedOsNames []string,
	expectedArchNames []string, actualValues []Archive) {
	// Confirm OS names & Archive array lengths match
	if len(expectedOsNames) != len(actualValues) {
		t.Errorf("Expected OS name arrays to match size.\nExpected: %v\nActual: %v\n",
			expectedOsNames, actualValues)
	}

	// Confirm Arch names & Archive array lengths match
	if len(expectedArchNames) != len(actualValues) {
		t.Errorf("Expected OS name arrays to match size.\nExpected: %v\nActual: %v\n",
			expectedArchNames, actualValues)
	}

	// Confirm OS & Arch names array lengths match
	if len(expectedOsNames) != len(expectedArchNames) {
		t.Errorf("Expected OS name arrays to match size.\nOS: %v\nArch: %v\n",
			expectedOsNames, expectedArchNames)
	}

	// Confirm actual OS & Arch values match expected ones
	for index, expectedOsName := range expectedOsNames {
		actualOsName := actualValues[index].OS
		if !strings.EqualFold(actualOsName, expectedOsName) {
			t.Errorf("Expected OS name to match\nExpected: %s\nActual: %s\n",
				expectedOsName, actualOsName)
		}
		actualArchName := actualValues[index].Arch
		if !strings.EqualFold(actualArchName, expectedArchNames[index]) {
			t.Errorf("Expected Arch name to match\nExpected: %s\nActual: %s\n",
				expectedArchNames[index], actualArchName)
		}
	}
}

func Reset_List_Test_GlobalVars() {
	listRemote = ""
	listRemoteFiles = nil
	listReleaseStream = false
	listShowProgress = false
	listOsArch = false
	listProps = false
	listReleaseNotes = false
	listInsecure = false
	listLocalCache = false
	listPrettyPrint = false
	listPkgsAll = false
	listPkgsLatest = false
	listOutputFile = ""

	listId = ""
	TestList_ProgressStdout_Logger.Reset()
	TestList_ProgressStderr_Logger.Reset()

	TestList_ErrorOutput = ""
	TestList_SuccessOutput = ""

	TestList_ParseAndDecodeErrorMsg = ""
	TestList_ConanCmd = ""

	writeListJsonOutputToFile = writeInstallJsonOutputToFile

	ListProgressListActive = true
	ListProgressListError = false

	ListProgressStdoutWriters = []io.Writer{}
	ListProgressStderrWriters = []io.Writer{}

	TestCommon_ReportExecuteCmdError_StdOutput = ""

}

func assertListJsonSemanticallyEqual(t *testing.T, actualJson string, expectedJson string) {
	t.Helper()
	var expectedData interface{}
	var actualData interface{}
	if err := json.Unmarshal([]byte(expectedJson), &expectedData); err != nil {
		t.Fatalf("Failed to unmarshal expected JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(actualJson), &actualData); err != nil {
		t.Fatalf("Failed to unmarshal actual JSON: %v", err)
	}
	if !reflect.DeepEqual(expectedData, actualData) {
		t.Errorf("Expected list JSON output to match.\nExpected: %s\nActual: %s\n",
			expectedJson, actualJson)
	}
}

// ================ Local Cache ==================
func GetList_StdoutOutput_LocalCache_OnePkg_NoOsArch() string {
	return `{
"Local Cache": {
"7-zip/22.01@silabs/stable": {}
}
}`
}

func GetList_StderrOutput_LocalCache_OnePkg_NoOsArch(prefix string) string {
	return strings.ReplaceAll(`{PREFIX}Found 1 pkg/version recipes matching * in local cache`, "{PREFIX}", prefix)
}

// ============ Output WITHOUT OS & Arch ===============

func GetList_ConanStderrOutput_Remote_AllPkgs_NoOsArch(prefix string) string {
	return strings.ReplaceAll(`{PREFIX}Found 2 pkg/version recipes matching * in stable
{PREFIX}Found 0 pkg/version recipes matching * in testing
{PREFIX}Found 4 pkg/version recipes matching * in development`,
		"{PREFIX}", prefix)
}

func GetList_ConanStdoutOutput_Remote_AllPkgs_NoOsArch() string {
	return `{
"stable": {
"7-zip/22.01@silabs/stable": {},
"gcc-arm-none-eabi/12.2.rel1@silabs/latest": {}
},
"testing": {},
"development": {
"ninja/1.12.1@silabs": {},
"simplicity-commander/1.16.3@silabs/slt-demo": {},
"simplicity-sdk/2024.12.0-0.dev@silabs": {},
"zap/2024.02.29-nightly@silabs/matter-demo": {}
}
}`
}

func GetList_ConanEngineOutput_Remote_AllPkgs_NoOsArch() string {
	return `[
	{
		"id": "7-zip",
		"version": "22.01",
		"source": "stable",
		"installed": false,
		"pkgId": "7-zip/22.01@silabs/stable",
		"ref": "7-zip/22.01@silabs/stable",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	},
	{
		"id": "gcc-arm-none-eabi",
		"version": "12.2.rel1",
		"source": "stable",
		"installed": false,
		"pkgId": "gcc-arm-none-eabi/12.2.rel1@silabs/latest",
		"ref": "gcc-arm-none-eabi/12.2.rel1@silabs/latest",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	},
	{
		"id": "ninja",
		"version": "1.12.1",
		"source": "development",
		"installed": false,
		"pkgId": "ninja/1.12.1@silabs",
		"ref": "ninja/1.12.1@silabs",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":""
	},
	{
		"id": "simplicity-commander",
		"version": "1.16.3",
		"source": "development",
		"installed": false,
		"pkgId": "simplicity-commander/1.16.3@silabs/slt-demo",
		"ref": "simplicity-commander/1.16.3@silabs/slt-demo",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":""
	},
	{
		"id": "simplicity-sdk",
		"version": "2024.12.0-0.dev",
		"source": "development",
		"installed": false,
		"pkgId": "simplicity-sdk/2024.12.0-0.dev@silabs",
		"ref": "simplicity-sdk/2024.12.0-0.dev@silabs",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":""
	},
	{
		"id": "zap",
		"version": "2024.02.29-nightly",
		"source": "development",
		"installed": false,
		"pkgId": "zap/2024.02.29-nightly@silabs/matter-demo",
		"ref": "zap/2024.02.29-nightly@silabs/matter-demo",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":""
	}
]`
}

// ============ Output WITH OS & Arch ===================

func GetList_ConanStderrOutput_AllRemote_LocalCache_AllPkgs_WithOsArch_WithProps_WithRelNotes(prefix string) string {
	// NOTE: unmodified progress output - counts are higher than actual cmd output
	return strings.ReplaceAll(`{PREFIX}Found 1 pkg/version recipes matching */*@* in Local Cache
{PREFIX}Found 17 pkg/version recipes matching */*@* in stable
{PREFIX}Listing revisions of gcc-arm-none-eabi/12.2.rel1@silabs/latest in stable (5/17)
{PREFIX}Listing revisions of suds-cli/1.7.0@silabs/stable in stable (13/17)
{PREFIX}Found 0 pkg/version recipes matching */*@* in testing
{PREFIX}Found 40 pkg/version recipes matching */*@* in development
{PREFIX}Listing revisions of gecko-sdk/5.0.0-0.dev@silabs in development (7/40)
{PREFIX}Listing revisions of ninja/1.11.1@silabs in development (14/40)
{PREFIX}Listing revisions of silabs_sample_library/1.0.0-0.dev@silabs in development (22/40)
{PREFIX}Listing revisions of simplicity-sdk/2024.12.1-0.dev@silabs in development (28/40)
{PREFIX}Listing revisions of wiseconnect/3.2.0-test.rev3@silabs in development (36/40)`,
		"{PREFIX}", prefix)
}

func GetList_ConanStdoutOutput_AllRemote_LocalCache_AllPkgs_WithOsArch_WithRelNotes() string {
	// NOTE: MODIFIED cmd output - counts are lower than actual progress output
	return `{
	"Local Cache": {
		"7-zip/22.01@silabs/stable": {}
	},
	"stable": {
		"7-zip/22.01@silabs/stable": {
			"revisions": {
				"9a91407b12ed13df39179d2328539ec7": {
					"timestamp": 1682948410.926,
					"packages": {
						"ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715": {
							"info": {
								"settings": {
									"os": "Windows"
								},
								"options": {
									"packageType": "tools"
								}
							}
						},
						"9a4eb3c8701508aa9458b1a73d0633783ecc2270": {
							"info": {
								"settings": {
									"os": "Linux"
								},
								"options": {
									"packageType": "tools"
								}
							}
						},
						"9e5323c65b94ae38c3c733fe12637776db0119a5": {
							"info": {
								"settings": {
									"os": "Macos"
								},
								"options": {
									"packageType": "tools"
								}
							}
						}
					}
				}
			}
		},
		"gcc-arm-none-eabi/12.2.rel1@silabs/latest": {
			"revisions": {
				"d39e57903bc4398f4a8fc0ba86aab24c": {
					"timestamp": 1695313419.595,
					"packages": {
						"522dcea5982a3f8a5b624c16477e47195da2f84f": {
							"info": {
								"settings": {
									"arch": "x86_64",
									"os": "Windows"
								},
								"options": {
									"packageType": "toolchain"
								}
							}
						},
						"dcf68e932572755309a5f69f3cee1bede410e907": {
							"info": {
								"settings": {
									"arch": "armv8",
									"os": "Macos"
								},
								"options": {
									"packageType": "toolchain"
								}
							}
						},
						"c93719558cf197f1df5a7f1d071093e26f0e44a0": {
							"info": {
								"settings": {
									"arch": "armv8",
									"os": "Linux"
								},
								"options": {
									"packageType": "toolchain"
								}
							}
						},
						"82339cc4d6db7990c1830d274cd12e7c91ab18a1": {
							"info": {
								"settings": {
									"arch": "x86_64",
									"os": "Macos"
								},
								"options": {
									"packageType": "toolchain"
								}
							}
						},
						"63fead0844576fc02943e16909f08fcdddd6f44b": {
							"info": {
								"settings": {
									"arch": "x86_64",
									"os": "Linux"
								},
								"options": {
									"packageType": "toolchain"
								}
							}
						}
					}
				}
			}
		}
	},
	"testing": {},
	"development": {
		"ninja/1.12.1@silabs": {
			"revisions": {
				"9ce59e07a142d4da1c532b49742fe16d": {
					"timestamp": 1725540353.702,
					"packages": {
						"522dcea5982a3f8a5b624c16477e47195da2f84f": {
							"info": {
								"settings": {
									"arch": "x86_64",
									"os": "Windows"
								}
							}
						},
						"dcf68e932572755309a5f69f3cee1bede410e907": {
							"info": {
								"settings": {
									"arch": "armv8",
									"os": "Macos"
								}
							}
						},
						"a0cd51c51fe9010370187244af885b0efcc5b69b": {
							"info": {
								"settings": {
									"arch": "armv8",
									"os": "Windows"
								}
							}
						},
						"c93719558cf197f1df5a7f1d071093e26f0e44a0": {
							"info": {
								"settings": {
									"arch": "armv8",
									"os": "Linux"
								}
							}
						},
						"82339cc4d6db7990c1830d274cd12e7c91ab18a1": {
							"info": {
								"settings": {
									"arch": "x86_64",
									"os": "Macos"
								}
							}
						},
						"63fead0844576fc02943e16909f08fcdddd6f44b": {
							"info": {
								"settings": {
									"arch": "x86_64",
									"os": "Linux"
								}
							}
						}
					}
				}
			}
		},
		"simplicity-commander/1.16.3@silabs/slt-demo": {
			"revisions": {
				"535ae693ddd32390e0ef08f50b8333d2": {
					"timestamp": 1705912828.883,
					"packages": {
						"ad933aeee5b64bd0352b5ef9f651098a0df08907": {
							"info": {
								"options": {
									"packageType": "tools"
								}
							}
						}
					}
				}
			}
		},
		"simplicity-sdk/2024.12.0-0.dev@silabs": {
			"revisions": {
				"a81367765f19cf263d6b217b27c88ac3": {
					"timestamp": 1719606597.15,
					"packages": {
						"da39a3ee5e6b4b0d3255bfef95601890afd80709": {
							"info": {}
						}
					}
				}
			}
		},
		"simplicity-sdk/2024.12.1@silabs": {
			"revisions": {
				"a81367765f19cf263d6b217b27c88ac3": {
					"timestamp": 1719606597.15,
					"packages": {
						"da39a3ee5e6b4b0d3255bfef95601890afd80709": {
							"info": {
                                "options": {
                                    "compatibleVersion": "2024.12",
                                    "subPackage": "True",
									"packageType": "sdk",
									"releaseNotes": "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0"
                                }
                            }
						}
					}
				}
			}
		},
		"zap/2024.02.29-nightly@silabs/matter-demo": {
			"revisions": {
				"4c9f41097caac83a327bffbc17f6e29e": {
					"timestamp": 1710537590.477,
					"packages": {}
				}
			}
		}
	}
}`
}

func GetList_ConanEngineOutput_Remote_AllPkgs_LocalCache_WithOsArch_WithProps_WithRelNotes(osName, osArch string) string {
	// NOTE: MODIFIED cmd output - counts are lower than actual progress output
	return strings.ReplaceAll(strings.ReplaceAll(`[
	{
		"id": "7-zip",
		"version": "22.01",
		"source": "Local Cache",
		"installed": true,
		"pkgId": "7-zip/22.01@silabs/stable",
		"ref": "7-zip/22.01@silabs/stable",
		"installerType": "conan",
		"archives": [
			{
				"os": "{OSNAME}",
				"arch": "{OSARCH}"
			}
		],
		"sourceUrl":""
	},
	{
		"id": "7-zip",
		"version": "22.01",
		"source": "stable",
		"installed": false,
		"pkgId": "7-zip/22.01@silabs/stable",
		"ref": "7-zip/22.01@silabs/stable",
		"installerType": "conan",
		"archives": [
			{
				"os": "darwin",
				"arch": "",
				"conanPkgId": "9e5323c65b94ae38c3c733fe12637776db0119a5"
			},
			{
				"os": "linux",
				"arch": "",
				"conanPkgId": "9a4eb3c8701508aa9458b1a73d0633783ecc2270"
			},
			{
				"os": "windows",
				"arch": "",
				"conanPkgId": "ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715"
			}
		],
		"sltPropertyMap": {
		  "packageType": "tools"
		},
		"sourceUrl":"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		"recipeRev": "9a91407b12ed13df39179d2328539ec7"
	},
	{
		"id": "gcc-arm-none-eabi",
		"version": "12.2.rel1",
		"source": "stable",
		"installed": false,
		"pkgId": "gcc-arm-none-eabi/12.2.rel1@silabs/latest",
		"ref": "gcc-arm-none-eabi/12.2.rel1@silabs/latest",
		"installerType": "conan",
		"archives": [
			{
				"os": "darwin",
				"arch": "amd64",
				"conanPkgId": "82339cc4d6db7990c1830d274cd12e7c91ab18a1"
			},
			{
				"os": "darwin",
				"arch": "arm64",
				"conanPkgId": "dcf68e932572755309a5f69f3cee1bede410e907"
			},
			{
				"os": "linux",
				"arch": "amd64",
				"conanPkgId": "63fead0844576fc02943e16909f08fcdddd6f44b"
			},
			{
				"os": "linux",
				"arch": "arm64",
				"conanPkgId": "c93719558cf197f1df5a7f1d071093e26f0e44a0"
			},
			{
				"os": "windows",
				"arch": "amd64",
				"conanPkgId": "522dcea5982a3f8a5b624c16477e47195da2f84f"
			}
		],
		"sltPropertyMap": {
		  "packageType": "toolchain"
		},
		"sourceUrl":"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		"recipeRev": "d39e57903bc4398f4a8fc0ba86aab24c"
	},
	{
		"id": "ninja",
		"version": "1.12.1",
		"source": "development",
		"installed": false,
		"pkgId": "ninja/1.12.1@silabs",
		"ref": "ninja/1.12.1@silabs",
		"installerType": "conan",
		"archives": [
			{
				"os": "darwin",
				"arch": "amd64",
				"conanPkgId": "82339cc4d6db7990c1830d274cd12e7c91ab18a1"
			},
			{
				"os": "darwin",
				"arch": "arm64",
				"conanPkgId": "dcf68e932572755309a5f69f3cee1bede410e907"
			},
			{
				"os": "linux",
				"arch": "amd64",
				"conanPkgId": "63fead0844576fc02943e16909f08fcdddd6f44b"
			},
			{
				"os": "linux",
				"arch": "arm64",
				"conanPkgId": "c93719558cf197f1df5a7f1d071093e26f0e44a0"
			},
			{
				"os": "windows",
				"arch": "amd64",
				"conanPkgId": "522dcea5982a3f8a5b624c16477e47195da2f84f"
			},
			{
				"os": "windows",
				"arch": "arm64",
				"conanPkgId": "a0cd51c51fe9010370187244af885b0efcc5b69b"
			}
		],
		"sourceUrl":"",
		"recipeRev": "9ce59e07a142d4da1c532b49742fe16d"
	},
	{
		"id": "simplicity-commander",
		"version": "1.16.3",
		"source": "development",
		"installed": false,
		"pkgId": "simplicity-commander/1.16.3@silabs/slt-demo",
		"ref": "simplicity-commander/1.16.3@silabs/slt-demo",
		"installerType": "conan",
		"archives": [],
		"sltPropertyMap": {
		  "packageType": "tools"
		},"sourceUrl":"",
		"recipeRev": "535ae693ddd32390e0ef08f50b8333d2",
		"conanPkgId": "ad933aeee5b64bd0352b5ef9f651098a0df08907"
	},
	{
		"id": "simplicity-sdk",
		"version": "2024.12.0-0.dev",
		"source": "development",
		"installed": false,
		"pkgId": "simplicity-sdk/2024.12.0-0.dev@silabs",
		"ref": "simplicity-sdk/2024.12.0-0.dev@silabs",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":"",
		"recipeRev": "a81367765f19cf263d6b217b27c88ac3",
		"conanPkgId": "da39a3ee5e6b4b0d3255bfef95601890afd80709"
	},
	{
		"id": "simplicity-sdk",
		"version": "2024.12.1",
		"source": "development",
		"installed": false,
		"pkgId": "simplicity-sdk/2024.12.1@silabs",
		"ref": "simplicity-sdk/2024.12.1@silabs",
		"installerType": "conan",
		"archives": [],
		"sltPropertyMap": {
		  "compatibleVersion": "2024.12",
		  "packageType": "sdk",
		  "releaseNotes": "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2024.12.1-0",
		  "subPackage": "True"
		},
		"sourceUrl":"",
		"recipeRev": "a81367765f19cf263d6b217b27c88ac3",
		"conanPkgId": "da39a3ee5e6b4b0d3255bfef95601890afd80709"	
	},
	{
		"id": "zap",
		"version": "2024.02.29-nightly",
		"source": "development",
		"installed": false,
		"pkgId": "zap/2024.02.29-nightly@silabs/matter-demo",
		"ref": "zap/2024.02.29-nightly@silabs/matter-demo",
		"installerType": "conan",
		"archives": [],
		"sourceUrl":"",
		"recipeRev": "4c9f41097caac83a327bffbc17f6e29e"
	}
]`,
		"{OSNAME}", osName),
		"{OSARCH}", osArch)
}

func Get_PkgRevisionsJson_OnlyOsValues() string {
	return `{
		"revisions": {
			"9a91407b12ed13df39179d2328539ec7": {
				"timestamp": 1682948410.926,
				"packages": {
					"ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715": {
						"info": {
							"settings": {
								"os": "Windows"
							}
						}
					},
					"9a4eb3c8701508aa9458b1a73d0633783ecc2270": {
						"info": {
							"settings": {
								"os": "Linux"
							}
						}
					},
					"9e5323c65b94ae38c3c733fe12637776db0119a5": {
						"info": {
							"settings": {
								"os": "Macos"
							}
						}
					}
				}
			}
		}
	}`
}

func Get_PkgRevisionsJson_OsAndArchValues() string {
	return `{
		"revisions": {
			"d39e57903bc4398f4a8fc0ba86aab24c": {
				"timestamp": 1695313419.595,
				"packages": {
					"522dcea5982a3f8a5b624c16477e47195da2f84f": {
						"info": {
							"settings": {
								"arch": "x86_64",
								"os": "Windows"
							}
						}
					},
					"dcf68e932572755309a5f69f3cee1bede410e907": {
						"info": {
							"settings": {
								"arch": "armv8",
								"os": "Macos"
							}
						}
					},
					"c93719558cf197f1df5a7f1d071093e26f0e44a0": {
						"info": {
							"settings": {
								"arch": "armv8",
								"os": "Linux"
							}
						}
					},
					"82339cc4d6db7990c1830d274cd12e7c91ab18a1": {
						"info": {
							"settings": {
								"arch": "x86_64",
								"os": "Macos"
							}
						}
					},
					"63fead0844576fc02943e16909f08fcdddd6f44b": {
						"info": {
							"settings": {
								"arch": "x86_64",
								"os": "Linux"
							}
						}
					}
				}
			}
		}
	}`
}

func Get_ConanData_For_Sorting() *[]ConanData {
	conanData := []ConanData{}
	// 7-ZIP
	cData := ConanData{Id: "7-zaip", Version: "22.01", Source: "studio-conan-development", Installed: false, PkgId: "7-zip/22.01@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// AIML
	cData = ConanData{Id: "aiml", Version: "2.0.0", Source: "studio-conan-development", Installed: false, PkgId: "aiml/2.0.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// Demo-SDK
	cData = ConanData{Id: "demo-sdk", Version: "2024.12.0", Source: "studio-conan-development", Installed: false, PkgId: "demo-sdk/2024.12.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	cData = ConanData{Id: "demo-sdk", Version: "2024.12.1", Source: "studio-conan-development", Installed: false, PkgId: "demo-sdk/2024.12.1@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// Matter_Extension
	cData = ConanData{Id: "matter_extension", Version: "2.5.0", Source: "studio-conan-development", Installed: false, PkgId: "matter_extension/2.5.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	cData = ConanData{Id: "matter_extension", Version: "2.5.1", Source: "studio-conan-development", Installed: false, PkgId: "matter_extension/2.5.1@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// Ninja
	cData = ConanData{Id: "ninja", Version: "1.12.1", Source: "studio-conan-development", Installed: false, PkgId: "ninja/1.12.1@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// Sidewalk
	cData = ConanData{Id: "sidewalk", Version: "2.3.0", Source: "studio-conan-development", Installed: false, PkgId: "sidewalk/2.3.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	cData = ConanData{Id: "sidewalk", Version: "2.4.0", Source: "studio-conan-development", Installed: false, PkgId: "sidewalk/2.4.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// Simplicity-SDK
	cData = ConanData{Id: "simplicity-sdk", Version: "2024.12.0", Source: "studio-conan-development", Installed: false, PkgId: "simplicity-sdk/2024.12.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	cData = ConanData{Id: "simplicity-sdk", Version: "2024.12.1", Source: "studio-conan-development", Installed: false, PkgId: "simplicity-sdk/2024.12.1@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	cData = ConanData{Id: "simplicity-sdk", Version: "2025.06.0", Source: "studio-conan-development", Installed: false, PkgId: "simplicity-sdk/2025.06.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// Wiseconnect
	cData = ConanData{Id: "wiseconnect", Version: "3.4.0", Source: "studio-conan-development", Installed: false, PkgId: "wiseconnect/3.4.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	cData = ConanData{Id: "wiseconnect", Version: "3.4.1", Source: "studio-conan-development", Installed: false, PkgId: "wiseconnect/3.4.1@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	cData = ConanData{Id: "wiseconnect", Version: "3.5.0", Source: "studio-conan-development", Installed: false, PkgId: "wiseconnect/3.5.0@silabs", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)
	// ZAP
	cData = ConanData{Id: "zap", Version: "2024.02.29-nightly", Source: "studio-conan-development", Installed: false, PkgId: "zap/2024.02.29-nightly@silabs/matter-demo", InstallerType: "conan", Archives: []Archive{}, SltPropertyMap: make(map[string]string)}
	conanData = append(conanData, cData)

	return &conanData
}
