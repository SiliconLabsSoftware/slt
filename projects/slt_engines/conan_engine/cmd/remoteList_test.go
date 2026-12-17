/*******************************************************************************
 * @file
 * @brief Tests querying and listing configured Conan remotes.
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
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestRemoteList_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
Cmd: remote list <invalid args>
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestRemoteList_SystemTest_InvalidFlagArgs(t *testing.T) {
	args := []string{"remote", "list", "--remote"}
	expectedOutputStrings := []string{"Error: unknown flag: --remote", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote list
System Level Test: provide all valid arguments and flag. Test using rootCmd.
*/
func TestRemoteList_SystemTest_AllValidArgs(t *testing.T) {

	// Set simulate output
	stdoutSimulatedOutput := GetRemoteList_ConanOutput_WithWarning_ThreeRemotes_TwoEnabled()
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set global test var to non-empty value to capture output returned to caller
	TestRemotesList_RemotesJson = "capture output"

	// Set input arguments
	args := []string{"remote", "list"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesList_ProgressStdout_Logger,
		&TestRemotesList_ProgressStderr_Logger,
		&RemoteListProgressStdoutWriters,
		&RemoteListProgressStderrWriters)

	expectedOutputStrings := []string{}

	RootSystemLevelTester(args, expectedOutputStrings, t)

	if len(TestRemotesList_RemotesJson) == 0 {
		t.Error("Expected JSON with SLT Remotes to be non-empty string\n")
	}

	// Confirm JSON output returned to caller
	verifyJsonOutput(GetRemoteList_RemotesJSONString_ThreeRemotes_TwoEnabled(), TestRemotesList_RemotesJson, t)

	Reset_RemoteList_Test_GlobalVars()
}

// ============== EXECUTE CMD ===========

func TestRemoteList_ExecuteRemoteListCmd_Success(t *testing.T) {

	// Set simulate output
	stdoutSimulatedOutput := GetRemoteList_ConanOutput_WithWarning_ThreeRemotes_TwoEnabled()
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set global test var to non-empty value to capture output returned to caller
	TestRemotesList_CmdArgs = "capture arguments"
	TestRemotesList_RawRemotes = "capture raw remotes"
	TestRemotesList_RemotesJson = "capture final JSON output"

	// Set input arguments
	args := []string{"remote", "list"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesList_ProgressStdout_Logger,
		&TestRemotesList_ProgressStderr_Logger,
		&RemoteListProgressStdoutWriters,
		&RemoteListProgressStderrWriters)

	var extraArgs []string

	// execute method to test behavior
	ExecuteRemoteListCmd(extraArgs)

	// Confirm cmd args are correct
	expectedCmdArgs := "remote list -f json"
	if !strings.EqualFold(expectedCmdArgs, TestRemotesList_CmdArgs) {
		t.Errorf("Expected command args to match.\nExpected: '%v'\nActual: '%s'\n",
			expectedCmdArgs, TestRemotesList_CmdArgs)
	}

	// Confirm JSON with SLT remotes is correct
	if len(TestRemotesList_RemotesJson) == 0 {
		t.Error("Expected JSON with SLT Remotes to be non-empty string\n")
	}

	// Confirm JSON output returned to caller
	verifyJsonOutput(GetRemoteList_RemotesJSONString_ThreeRemotes_TwoEnabled(), TestRemotesList_RemotesJson, t)

	Reset_RemoteList_Test_GlobalVars()
}

func TestRemoteList_ExecuteRemoteListCmd_Fail_CmdExecuteError(t *testing.T) {
	// Set simulate output
	stdoutSimulatedOutput := GetRemoteList_ConanOutput_WithWarning_ThreeRemotes_TwoEnabled()
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := "Failed to execute command because Conan executable not found."
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set input arguments
	args := []string{"remote", "list"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesList_ProgressStdout_Logger,
		&TestRemotesList_ProgressStderr_Logger,
		&RemoteListProgressStdoutWriters,
		&RemoteListProgressStderrWriters)

	var extraArgs []string

	// execute method to test behavior
	cmdExeError := ExecuteRemoteListCmd(extraArgs)
	// Confirm error is NOT nil
	if cmdExeError == nil {
		t.Error("Expected command execution error, but error was nil\n")
	}

	// Confirm error message
	if !strings.EqualFold(conanSimulatedErrorMsg, cmdExeError.Error()) {
		t.Errorf("Unexpected command execution error message to matchs.\nExpected: %v\nActual: %s\n",
			conanSimulatedErrorMsg, cmdExeError.Error())
	}

	// clear test env var and reset test variables
	Reset_RemoteList_Test_GlobalVars()

}

/*
Unit Test: test GetRemotesFromRemotesJson() error handling when failure to get remotes from remotes.json
*/
func TestRemoteList_GetRemotesFromRemotesJson_Fail_GetRemotesError(t *testing.T) {
	// disable test conan remotes for security checks
	TestSecurity_ConanRemotes = nil

	// set error message for conan execution
	expectedErrorMsg := "Failed to find conan executable"

	// Set simulate output
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := expectedErrorMsg
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set input arguments
	args := []string{"remote", "list"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesList_ProgressStdout_Logger,
		&TestRemotesList_ProgressStderr_Logger,
		&RemoteListProgressStdoutWriters,
		&RemoteListProgressStderrWriters)

	// execute method to test behavior
	conanRemotes, getRemotesJsonError := GetRemotesFromRemotesJson()

	// Confirm conan remotes is nil
	if conanRemotes != nil {
		t.Errorf("Expected conan remotes to be nil. Remotes: %v\n", conanRemotes)
	}

	// Confirm error message
	if !strings.EqualFold(expectedErrorMsg, getRemotesJsonError.Error()) {
		t.Errorf("Expected remotes JSON error message to match.\nExpected: %v\nActual: %s\n",
			expectedErrorMsg, getRemotesJsonError.Error())
	}

	// clear test env var and reset test variables
	Reset_RemoteList_Test_GlobalVars()

	// re-enable test conan remotes for security checks
	Init_TestSecurity_ConanRemotes()
}

/*
Unit Test: test GetRemotesFromRemotesJson() error handling when remotes JSON is malformed
*/
func TestRemoteList_GetRemotesFromRemotesJson_Fail_ParseJsonError(t *testing.T) {
	// disable test conan remotes for security checks
	TestSecurity_ConanRemotes = nil

	// create malformed JSON by excluding the last JSON character
	malformedJson := Create_MalformedJson_ConanOutput(t)

	// Set simulate output
	stdoutSimulatedOutput := malformedJson
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set input arguments
	args := []string{"remote", "list"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesList_ProgressStdout_Logger,
		&TestRemotesList_ProgressStderr_Logger,
		&RemoteListProgressStdoutWriters,
		&RemoteListProgressStderrWriters)

	// execute method to test behavior
	conanRemotes, parseJsonError := GetRemotesFromRemotesJson()

	// Confirm conan remotes is nil
	if conanRemotes != nil {
		t.Errorf("Expected conan remotes to be nil. Remotes: %v\n", conanRemotes)
	}

	// Confirm error message
	expectedErrorMsg := "unexpected end of JSON input"
	if !strings.EqualFold(expectedErrorMsg, parseJsonError.Error()) {
		t.Errorf("Expected parse JSON error message to match.\nExpected: %v\nActual: %s\n",
			expectedErrorMsg, parseJsonError.Error())
	}

	// clear test env var and reset test variables
	Reset_RemoteList_Test_GlobalVars()

	// re-enable test conan remotes for security checks
	Init_TestSecurity_ConanRemotes()
}

/*
Unit Test: test GetRemotesFromRemotesJson() success when retrieving remotes from remotes.json
*/
func TestRemoteList_GetRemotesFromRemotesJson_Success(t *testing.T) {
	// disable test conan remotes for security checks
	TestSecurity_ConanRemotes = nil

	// Set simulate output
	stdoutSimulatedOutput := GetRemoteList_ConanOutput_WithWarning_ThreeRemotes_TwoEnabled()
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set input arguments
	args := []string{"remote", "list"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesList_ProgressStdout_Logger,
		&TestRemotesList_ProgressStderr_Logger,
		&RemoteListProgressStdoutWriters,
		&RemoteListProgressStderrWriters)

	// execute method to test behavior
	conanRemotes, remotesError := GetRemotesFromRemotesJson()

	// Confirm conan remotes is nil
	if remotesError != nil {
		t.Errorf("Expected no error getting conan remotes. Error: %v\n", remotesError)
	}

	// confirm correct count of remotes
	if len(*conanRemotes) != 3 {
		t.Errorf("Expected 3 conan remotes. Count: %d\nRemotes: %v\n", len(*conanRemotes), *conanRemotes)
	}

	// Confirm remote names exist in remotes returned
	expectedRemoteNames := []string{"stable", "testing", "development"}
	for _, expectedRemoteName := range expectedRemoteNames {
		found := false
		for _, conanRemote := range *conanRemotes {
			if strings.EqualFold(expectedRemoteName, conanRemote.Name) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected conan remote name to be found.\nExpected Name: %v\nRemotes: %v\n",
				expectedRemoteName, *conanRemotes)
		}
	}

	// clear test env var and reset test variables
	Reset_RemoteList_Test_GlobalVars()

	// re-enable test conan remotes for security checks
	Init_TestSecurity_ConanRemotes()
}

// ============== BUILD COMMAND ===========

func TestRemoteList_BuildConanRemoteListCmd(t *testing.T) {
	var cmdArgs []string
	var extraArgs []string

	BuildConanRemoteListCmd(&cmdArgs, extraArgs)

	// Confirm args are correct
	expectedArgs := "remote list -f json"
	actualArgs := strings.Join(cmdArgs, " ")
	if !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args to match.\nExpected: '%v'\nActual: '%v'\n",
			expectedArgs, actualArgs)
	}

}

// =============== CONVERT SLT TO JSON ==============

/*func TestRemoteList_createJsonFromSltRemotesFound_NilRemotes(t *testing.T) {

	actualOutput, actualErr := createJsonFromSltRemotesFound(nil)
	if actualErr == nil {
		t.Error("Expected error for nil remotes, but error was nil\n")
	}
	expectedErrorMsg := ERR_MSG_REMOTELIST_NIL_DATA
	if !strings.EqualFold(expectedErrorMsg, actualErr.Error()) {
		t.Errorf("Expected errors tto match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedErrorMsg, actualErr.Error())
	}
	expectedOutput := ""
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, actualOutput)
	}

}

func TestRemoteList_createJsonFromSltRemotesFound_ZeroRemotes(t *testing.T) {

	var sltRemotes []string

	actualOutput, actualErr := createJsonFromSltRemotesFound(&sltRemotes)
	if actualErr != nil {
		t.Errorf("Expected no error for zero remotes. Error: %v\n", actualErr)
	}
	expectedOutput := "[]"
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, actualOutput)
	}
}

func TestRemoteList_createJsonFromSltRemotesFound_TwoRemotes_NoPrettyprint(t *testing.T) {
	// Inputs
	var sltRemotes []string
	sltRemotes = append(sltRemotes, "https://silabs.com/conan/stable")
	sltRemotes = append(sltRemotes, "https://silabs.com/conan/dev")

	// NO Prettyprint
	remoteListPrettyPrint = false
	actualOutput, actualErr := createJsonFromSltRemotesFound(&sltRemotes)
	if actualErr != nil {
		t.Errorf("Expected no error for two remotes. Error: %v\n", actualErr)
	}
	expectedOutput := `["https://silabs.com/conan/stable","https://silabs.com/conan/dev"]`
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, actualOutput)
	}

	// Prettyprint
	remoteListPrettyPrint = true
	actualOutput, actualErr = createJsonFromSltRemotesFound(&sltRemotes)
	if actualErr != nil {
		t.Errorf("Expected no error for two remotes. Error: %v\n", actualErr)
	}
	expectedOutput = `[
  "https://silabs.com/conan/stable",
  "https://silabs.com/conan/dev"
]`
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, actualOutput)
	}
}*/

// ============== COLLECT REMOTES ===========

/*
Unit test: verify behavior of collectRemotes() when remotes is
empyt JSON array []

func TestRemoteList_collectRemotes_NoRemotes(t *testing.T) {
	conanRemotes, conanRemotesError := ParseRemotesJson("[]")
	if conanRemotesError != nil {
		t.Errorf("Unexpected parse JSON error. Error: %v\n", conanRemotesError)
	}
	var sltRemotes []string
	collectRemotes(conanRemotes, &sltRemotes)

	if len(sltRemotes) != 0 {
		t.Errorf("Unexpected SLT remotes to be empty, but it had values: %v\n", sltRemotes)
	}
}*/

/*
Unit test: verify behavior of collectRemotes() when remotes is
empyt JSON array []

func TestRemoteList_collectRemotes_TwoEnabledRemotes(t *testing.T) {
	conanRemotes, conanRemotesError := ParseRemotesJson(
		GetRemoteList_ConanOutput_Warning_ThreeRemotes_AllEnabled())
	if conanRemotesError != nil {
		t.Errorf("Unexpected parse JSON error. Error: %v\n", conanRemotesError)
	}
	var sltRemotes []string
	collectRemotes(conanRemotes, &sltRemotes)

	if len(sltRemotes) == 0 {
		t.Error("Unexpected SLT remotes to be NOT empty, but it had ZERO values\n")
	}

	expectedRemotes := []string{
		"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development"}

	// verify expected remote URLs exist in SLT remotes found
	Verify_SltRemotes_Exist(&expectedRemotes, &sltRemotes, t)
}*/

// ============== PARSE REMOTES ===========

/*
Unit test: verify behavior of collectRemotes() when
{conan.exe remote list} output has no JSON array []
*/
func TestRemoteList_parseRemotesJson_NoJson(t *testing.T) {
	// provide string with no JSON
	conanRemotes, conanRemotesError := ParseRemotesJson("WARN: Downgrading cache from Conan 2.2.2 to 2.0.14")

	// Confirm error is NOT nil
	if conanRemotesError == nil {
		t.Error("Expected parse JSON error, but error was nil\n")
	}

	// Confirm error message
	if !strings.HasPrefix(conanRemotesError.Error(), ERR_MSG_REMOTELIST_OUTPUT_NO_JSON) {
		t.Errorf("Unexpected parse error message to begin with '%s', but error was: %v\n",
			ERR_MSG_REMOTELIST_OUTPUT_NO_JSON, conanRemotesError.Error())
	}

	// Confirm remotes is nil
	if conanRemotes != nil {
		t.Errorf("Unexpected conanRemotes to nil, but it was: %v\n", conanRemotes)
	}
}

/*
Unit test: verify behavior of collectRemotes() when
{conan.exe remote list} output has no JSON array []
*/
func TestRemoteList_parseRemotesJson_MalformedJson(t *testing.T) {
	// create malformed JSON by excluding the last JSON character
	malformedJson := Create_MalformedJson_ConanOutput(t) //jsonStr[:jsonEndIndex-1]

	// provide string with malformed JSON
	conanRemotes, conanRemotesError := ParseRemotesJson(malformedJson)

	// Confirm error is NOT nil
	if conanRemotesError == nil {
		t.Error("Expected parse JSON error, but error was nil\n")
	}

	// Confirm error message
	expectedErrorMsg := "unexpected end of JSON input"
	if !strings.HasPrefix(conanRemotesError.Error(), expectedErrorMsg) {
		t.Errorf("Unexpected parse error message to be '%s', but error was: %v\n",
			expectedErrorMsg, conanRemotesError.Error())
	}

	// Confirm remotes is nil
	if conanRemotes != nil {
		t.Errorf("Unexpected conanRemotes to nil, but it was: %v\n", conanRemotes)
	}
}

/*
Unit test: verify behavior of collectRemotes() when remotes is
empty JSON array []
*/
func TestRemoteList_parseRemotesJson_ThreeRemotes(t *testing.T) {
	conanRemotes, conanRemotesError := ParseRemotesJson(
		GetRemoteList_ConanOutput_WithWarning_ThreeRemotes_TwoEnabled())
	if conanRemotesError != nil {
		t.Errorf("Unexpected parse JSON error. Error: %v\n", conanRemotesError)
	}

	if len(*conanRemotes) != 3 {
		t.Errorf("Expected to parse 3 remotes from JSON.\nActual Remotes: %v\n", conanRemotes)
	}

	expectedRemotes := []string{
		"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-staging",
		"https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development"}

	// verify expected remote URLs exist in SLT remotes found
	Verify_ConanRemotes_Exist(&expectedRemotes, *conanRemotes, t)
}

/*
Unit test: validate enabled and disabled remotes using return value from
GetRemoteList_RemotesJSONString_ThreeRemotes_TwoEnabled() as input.
*/
func TestRemoteList_ParseRemotesJson_ThreeRemotes_TwoEnabled_ValidatesEnabledAndDisabled(t *testing.T) {
	jsonStr := GetRemoteList_RemotesJSONString_ThreeRemotes_TwoEnabled()
	conanRemotes, err := ParseRemotesJson(jsonStr)
	if err != nil {
		t.Errorf("Unexpected parse JSON error. Error: %v\n", err)
	}
	if conanRemotes == nil {
		t.Fatal("ParseRemotesJson returned nil remotes")
	}
	if len(*conanRemotes) != 3 {
		t.Errorf("Expected to parse 3 remotes from JSON. Got: %d\nRemotes: %v\n", len(*conanRemotes), *conanRemotes)
	}

	findByName := func(remotes ConanRemoteJson, name string) (int, bool) {
		for i, r := range remotes {
			if strings.EqualFold(r.Name, name) {
				return i, true
			}
		}
		return -1, false
	}
	isRemoteEnabled := func(enabled, disabled *bool) bool {
		if disabled != nil && *disabled {
			return false
		}
		return enabled == nil || (enabled != nil && *enabled)
	}

	remotes := *conanRemotes

	// stable: enabled
	if idx, found := findByName(remotes, "stable"); !found {
		t.Errorf("Expected remote 'stable' to be found. Remotes: %v\n", remotes)
	} else if !isRemoteEnabled(remotes[idx].Enabled, remotes[idx].Disabled) {
		t.Errorf("Expected remote 'stable' to be enabled. Enabled: %v, Disabled: %v\n",
			remotes[idx].Enabled, remotes[idx].Disabled)
	}

	// testing: disabled
	if idx, found := findByName(remotes, "testing"); !found {
		t.Errorf("Expected remote 'testing' to be found. Remotes: %v\n", remotes)
	} else if remotes[idx].Disabled == nil || !*remotes[idx].Disabled {
		t.Errorf("Expected remote 'testing' to be disabled. Enabled: %v, Disabled: %v\n",
			remotes[idx].Enabled, remotes[idx].Disabled)
	}

	// development: enabled
	if idx, found := findByName(remotes, "development"); !found {
		t.Errorf("Expected remote 'development' to be found. Remotes: %v\n", remotes)
	} else if !isRemoteEnabled(remotes[idx].Enabled, remotes[idx].Disabled) {
		t.Errorf("Expected remote 'development' to be enabled. Enabled: %v, Disabled: %v\n",
			remotes[idx].Enabled, remotes[idx].Disabled)
	}
}

func TestRemoteList_BuildAndExecuteRemoteListCmd_Success(t *testing.T) {
	// 1. SIMULATE OUTPUT for conan_engine.exe remote list
	// disable test conan remotes for security checks
	TestSecurity_ConanRemotes = nil

	// Set simulate output
	stdoutSimulatedOutput := `{"remotes":[{"name":"studio-conan-development","url":"https://silabs.net/studio-conan-development","verify_ssl":true},{"name":"silabs-internal-prod","url":"https://artifactory.silabs.net/silabs-conan-production","verify_ssl":true,"disabled":true},{"name":"conan-silabs-net","url":"https://conan.silabs.net","verify_ssl":true}]}`
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set input arguments
	args := []string{"remote", "list"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesList_ProgressStdout_Logger,
		&TestRemotesList_ProgressStderr_Logger,
		&RemoteListProgressStdoutWriters,
		&RemoteListProgressStderrWriters)

	// 2. create remotes.json and slt-remotes.json for merged remotes
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)
	// delete slt-remotes.json to simulate missing file
	sltRemotesJsonFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, SLT_REMOTES_JSON_FILENAME)
	rmFileErr := os.Remove(sltRemotesJsonFile)
	if rmFileErr != nil {
		t.Errorf("Failed to delete %s. Error: %v", sltRemotesJsonFile, rmFileErr)
	}

	// temporarily replace the Conan-home resolver with the temporary installation path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) {
		return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil
	}

	// 3. execute cmd to test behavior
	var extraArgs []string
	cmdOutput, cmdErr := BuildAndExecuteRemoteListCmd(extraArgs)

	// 4. verify no error
	if cmdErr != nil {
		t.Errorf("Unexpected error getting remotes list. Error: %v\n", cmdErr)
	}

	// 5. verify merged remotes are returned
	remote1 := `{"name":"studio-conan-development","url":"https://silabs.net/studio-conan-development","verify_ssl":true}`
	remote2 := `{"name":"silabs-internal-prod","url":"https://artifactory.silabs.net/silabs-conan-production","verify_ssl":true,"disabled":true}`
	remote3 := `{"name":"conan-silabs-net","url":"https://conan.silabs.net","verify_ssl":true}`
	expectedMergedJson := fmt.Sprintf(`{"remotes":[%s,%s,%s]}`, remote1, remote2, remote3)

	if cmdOutput != expectedMergedJson {
		t.Errorf("Expected merged JSON to match.\nExpected:'%s'\nActual:'%s'\n", expectedMergedJson, cmdOutput)
	}

	setRemotesJsonContent("")
}

func TestRemoteList_BuildAndExecuteRemoteListCmd_MergeError(t *testing.T) {

	// temporarily replace the Conan-home resolver with one that returns an error
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	errMsg := fmt.Sprintf("%s not found", USER_REMOTES_JSON_FILENAME)
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return "", errors.New(errMsg) }

	// 2. execute cmd to test behavior
	var extraArgs []string
	cmdOutput, cmdErr := BuildAndExecuteRemoteListCmd(extraArgs)

	// 3. verify output
	expectedErrMsg := fmt.Sprintf("failed to merge files '%s' and '%s'. Reason: failed to find file '%s'. Reason: %v",
		USER_REMOTES_JSON_FILENAME, SLT_REMOTES_JSON_FILENAME, USER_REMOTES_JSON_FILENAME, errMsg)
	if !strings.EqualFold(expectedErrMsg, cmdErr.Error()) {
		t.Errorf("Expected error messages to match. \nExpected:'%s'\nActual:'%s'\n", expectedErrMsg, cmdErr.Error())
	}

	if cmdOutput != "" {
		t.Errorf("Expected cmd output to be empty string. Output: '%s'\n", cmdOutput)
	}

	setRemotesJsonContent("")
}

/*
Test TearDown: create and setup resources for tests
*/
func TestRemoteList_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ========= HELPER FUNCTIONS =========

func Verify_SltRemotes_Exist(expectedRemotes *[]string, sltRemotes *[]string,
	t *testing.T) {
	for _, expectedRemote := range *expectedRemotes {
		found := false
		for _, actualRemote := range *sltRemotes {
			if strings.EqualFold(expectedRemote, actualRemote) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Error: did NOT find SLT remote.\nExpected Remote: %v\nActual Remotes: %v\n",
				expectedRemote, sltRemotes)
		}
	}
}

func Verify_ConanRemotes_Exist(expectedRemotes *[]string, actualRemotes ConanRemoteJson,
	t *testing.T) {
	for _, expectedRemoteUrl := range *expectedRemotes {
		found := false
		for _, actualRemote := range actualRemotes {
			if strings.EqualFold(expectedRemoteUrl, actualRemote.Url) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Error: did NOT find SLT remote.\nExpected Remote: %v\nActual Remotes: %v\n",
				expectedRemoteUrl, actualRemotes)
		}
	}
}

func verifyJsonOutput(expectedJson string, actualJson string, t *testing.T) {
	//expectedOutput := GetRemoteList_RemotesJSON()
	// convert expected JSON to compact JSON without whitespace
	var expectedJsonBuffer bytes.Buffer
	expectedJsonErr := json.Compact(&expectedJsonBuffer,
		[]byte(expectedJson))
	if expectedJsonErr != nil {
		t.Errorf("Failed to remove whitepsace from expected JSON.\nError: %s\n", expectedJsonErr.Error())
	}
	expectedOutputJsonStr := expectedJsonBuffer.String()

	// convert actual JSON to compact JSON without whitespace
	var actualJsonBuffer bytes.Buffer
	actualJsonErr := json.Compact(&actualJsonBuffer,
		[]byte(actualJson))
	if actualJsonErr != nil {
		t.Errorf("Failed to remove whitepsace from expected JSON.\nError: %s\n", actualJsonErr.Error())
	}
	actualOutputJsonStr := actualJsonBuffer.String()

	if !strings.EqualFold(expectedOutputJsonStr, actualOutputJsonStr) {
		t.Errorf("Expected cmd JSON output to match.\n===Expected JSON===\n'%s'\n===Actual JSON===\n'%s'\n",
			expectedOutputJsonStr, actualOutputJsonStr)
	}
}

func Reset_RemoteList_Test_GlobalVars() {

	TestRemotesList_ProgressStdout_Logger.Reset()
	TestRemotesList_ProgressStderr_Logger.Reset()

	// reset global vars used to capture errors & output
	TestRemotesList_CmdArgs = ""
	TestRemotesList_RawRemotes = ""
	TestRemotesList_RemotesJson = ""
	TestRemotesList_RawRemotes = ""

	RemoteListProgressStdoutWriters = []io.Writer{}
	RemoteListProgressStderrWriters = []io.Writer{}
}

// create malformed JSON by excluding the last JSON character
func Create_MalformedJson_ConanOutput(t *testing.T) string {
	// get string with JSON output
	jsonStr := GetRemoteList_ConanOutput_WithWarning_ThreeRemotes_TwoEnabled()

	// find index of last JSON character in output
	jsonEndIndex := strings.Index(jsonStr, "]")
	if jsonEndIndex == -1 {
		t.Errorf("Expected to have non-negative index for start of JSON string. JSON: %v\n", jsonStr)
	}
	// create malformed JSON by excluding the last JSON character
	return jsonStr[:jsonEndIndex-1]
}

func GetRemoteList_ConanOutput_WithWarning_ThreeRemotes_TwoEnabled() string {
	return `WARN: Downgrading cache from Conan 2.2.2 to 2.0.14
	[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		},
		{
			"name": "testing",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-staging",
			"verify_ssl": true,
			"disabled": true
		},
		{
			"name": "development",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development",
			"verify_ssl": true,
			"enabled": true
		}
	]`
}

func GetRemoteList_RemotesJSONString_ThreeRemotes_TwoEnabled() string {
	return `[
	{
		"name": "stable",
		"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		"verify_ssl": true,
		"enabled": true
	},
	{
		"name": "testing",
		"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-staging",
		"verify_ssl": true,
		"disabled": true
	},
	{
		"name": "development",
		"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development",
		"verify_ssl": true,
		"enabled": true
	}
]`
}
