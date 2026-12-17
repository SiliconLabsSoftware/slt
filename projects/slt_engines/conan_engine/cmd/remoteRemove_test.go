/*******************************************************************************
 * @file
 * @brief Tests removal of Conan remotes by name or URL.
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
	"io"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestRemoteRemove_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
Cmd: remote remove
System Level Test: No arguments. Test using rootCmd.
*/
func TestRemoteRemove_NoArgs(t *testing.T) {
	args := []string{"remote", "remove"}
	expectedOutputStrings := []string{"Error: at least one of the flags in the group [name url] is required", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote remove
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestRemoteRemove_RequiredArgs_ArgName(t *testing.T) {

	// ARGS: create input args
	expectedRemoteName := "zigbee"
	expectedRemoteUrl := "https://www.silabs.com/ga/conan/zigbee"
	args := []string{"remote", "remove", "--name", expectedRemoteName}

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote remove --name <name>}
	stdoutSimulatedOutput := GetRemoteRemove_Success_Remove_Output(expectedRemoteName, expectedRemoteUrl)
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// VARS: Set global test var to non-empty value to capture output returned to caller
	TestRemotesRemove_CmdArgs = "capture args"
	expectedCmdErrMsg := "catpure cmd error"
	TestRemotesRemove_CmdOutputError = expectedCmdErrMsg
	TestRemotesRemove_CmdOutputStatus = "capture cmd output"

	// EXECUTOR: create executor that simulates executing {conan.exe remote remove --name <name>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	// TESTER: used to test invalid args; leave empty since args are valid
	expectedOutputStrings := []string{}

	// EXECUTE: test execution of {conan_engine.exe remote remove --name <name>}
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// CONFIRM: check args for {conan.exe remote remove <name>}
	expectedArgs := strings.Join([]string{"remote", "remove", expectedRemoteName}, " ")
	if !strings.EqualFold(TestRemotesRemove_CmdArgs, expectedArgs) {
		t.Errorf("Expected 'remote remove' args to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, TestRemotesRemove_CmdArgs)
	}

	// CONFIRM: no error should have occurred, so global test var should remain the same
	if !strings.EqualFold(TestRemotesRemove_CmdOutputError, expectedCmdErrMsg) {
		t.Errorf("Expected 'remote remove' to return no error, but one was set.\nExpected: '%s'\nActual: '%s'\n",
			expectedCmdErrMsg, TestRemotesRemove_CmdOutputError)
	}

	// CONFIRM: confirm success output message
	expectedOutput := fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, expectedRemoteName, expectedRemoteUrl)
	if !strings.EqualFold(expectedOutput, TestRemotesRemove_CmdOutputStatus) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, TestRemotesRemove_CmdOutputStatus)
	}

	// CLEAN UP: reset global vars and env vars
	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Cmd: remote remove
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestRemoteRemove_RequiredArgs_ArgUrl(t *testing.T) {
	// Note: TestSecurity_ConanRemotes is global test variable returned by
	// GetRemotesFromRemotesJson(), which is called by findRemoteNameByUrl().

	// Background: TestSecurity_ConanRemotes is initialized with test conan remotes for
	// all unit tests for commands that have security checks. The initialization
	// is done by Init_TestSecurity_ConanRemotes() in Setup_Tests() within
	// common_test.go.

	// TestSecurity_ConanRemotes provides test remote values below, which are set
	// within GetRemotesJsonContents() in initialize_test.go
	expectedRemoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	expectedRemoteName := "stable"
	args := []string{"remote", "remove", "--url", expectedRemoteUrl}

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote remove --url <url>}
	stdoutSimulatedOutput := GetRemoteRemove_Success_Remove_Output(expectedRemoteName, expectedRemoteUrl)
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// VARS: Set global test var to non-empty value to capture output returned to caller
	TestRemotesRemove_CmdArgs = "capture args"
	expectedCmdErrMsg := "catpure cmd error"
	TestRemotesRemove_CmdOutputError = expectedCmdErrMsg
	TestRemotesRemove_CmdOutputStatus = "capture cmd output"

	// EXECUTOR: create executor that simulates executing {conan.exe remote remove --url <url>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	// TESTER: used to test invalid args; leave empty since args are valid
	expectedOutputStrings := []string{}

	// EXECUTE: test execution of {conan_engine.exe remote remove --url <url>}
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// CONFIRM: check args for {conan.exe remote remove <name>}
	expectedArgs := strings.Join([]string{"remote", "remove", expectedRemoteName}, " ")
	if !strings.EqualFold(TestRemotesRemove_CmdArgs, expectedArgs) {
		t.Errorf("Expected 'remote remove' args to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, TestRemotesRemove_CmdArgs)
	}

	// CONFIRM: no error should have occurred, so global test var should remain the same
	if !strings.EqualFold(TestRemotesRemove_CmdOutputError, expectedCmdErrMsg) {
		t.Errorf("Expected 'remote remove' to return no error, but one was set.\nExpected: '%s'\nActual: '%s'\n",
			expectedCmdErrMsg, TestRemotesRemove_CmdOutputError)
	}

	// CONFIRM: confirm success output message
	expectedOutput := fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, expectedRemoteName, expectedRemoteUrl)
	if !strings.EqualFold(expectedOutput, TestRemotesRemove_CmdOutputStatus) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, TestRemotesRemove_CmdOutputStatus)
	}

	// CLEAN UP: reset global vars and env vars
	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Cmd: remote remove
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestRemoteRemove_InvalidFlagArgs(t *testing.T) {
	args := []string{"remote", "remove", "--name", "zigbee", "--format", "json"}
	expectedOutputStrings := []string{"Error: unknown flag: --format", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Unit Test: test error when remove by URL fails to match
remote with URL
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_ArgUrl_NoUrlMatch(t *testing.T) {
	// Note: TestSecurity_ConanRemotes is global test variable returned by
	// GetRemotesFromRemotesJson(), which is called by findRemoteNameByUrl().

	// Background: TestSecurity_ConanRemotes is initialized with test conan remotes for
	// all unit tests for commands that have security checks. The initialization
	// is done by Init_TestSecurity_ConanRemotes() in Setup_Tests() within
	// common_test.go.

	// TestSecurity_ConanRemotes provides test remote values, which are set
	// within GetRemotesJsonContents() in initialize_test.go.
	// URL does not match remote values.
	expectedRemoteUrl := "https://domain/artifactory/conan/studio-dev"
	expectedRemoteName := ""
	isSuppressOutput := false

	TestCommon_ReportExecuteCmdError_Err = "capture error output"

	// execute method to test behavior
	ExecuteRemoteRemoveCmd(expectedRemoteName, expectedRemoteUrl, isSuppressOutput, nil, nil)

	// confirm error message matches
	expectedErrMsg := fmt.Sprintf(ERR_MSG_REMOTE_RM_NO_NAME_FOR_URL, expectedRemoteUrl)
	actualErrMsg := TestCommon_ReportExecuteCmdError_Err
	if !strings.EqualFold(expectedErrMsg, actualErrMsg) {
		t.Errorf("Expected error message to match. Expected: %s\nActual: %s\n",
			expectedErrMsg, actualErrMsg)
	}
}

/*
Unit Test: test error when remove by URL fails to match
remote with URL
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_ArgUrl_ErrorGettingRemotes(t *testing.T) {
	// disable test conan remotes for security checks
	TestSecurity_ConanRemotes = nil

	// ARGS: create input args
	args := []string{"remote", "list"}
	getRemotesErrMsg := "Failed to find conan executable"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote remove}
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := getRemotesErrMsg
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe remote remove}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	expectedRemoteName := ""
	expectedRemoteUrl := "https://www.silabs.com/ga/conan/zigbee"
	isSuppressOutput := false
	TestCommon_ReportExecuteCmdError_Err = "capture error output"

	// execute method to test behavior
	ExecuteRemoteRemoveCmd(expectedRemoteName, expectedRemoteUrl, isSuppressOutput, nil, nil)

	// confirm error message matches
	expectedErrMsg := fmt.Sprintf(ERR_MSG_REMOTELIST_FAIL_GET_JSON, getRemotesErrMsg)
	actualErrMsg := TestCommon_ReportExecuteCmdError_Err
	if !strings.EqualFold(expectedErrMsg, actualErrMsg) {
		t.Errorf("Expected error message to match. Expected: %s\nActual: %s\n",
			expectedErrMsg, actualErrMsg)
	}

	// re-enable test conan remotes for security checks
	Init_TestSecurity_ConanRemotes()
}

/*
Unit Test: validate BuildConanRemoteRemoveCmd()
*/
func TestRemoteRemove_BuildConanRemoteRemoveCmd(t *testing.T) {

	//check error when required argument has no value
	RemoteRemoveName = ""
	var testCmdBldr []string
	//var testArgs []string
	err := BuildConanRemoteRemoveCmd(&testCmdBldr, RemoteRemoveName)
	if err == nil {
		t.Errorf("Expected error when 'remote' is empty string, but error was nil.")
	}

	expectedErrMsg := REMOTE_RM_MSG_MISSING_NAME_ERR //"remote remove sub-command is missing required argument 'remote': -remote=<remote>"
	if err != nil && !strings.EqualFold(err.Error(), expectedErrMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}

}

/*
Unit Test: identify error when error message in stdout/stderr within
processRemoteRemoveOutput()
*/
func TestRemoteRemove_processRemoteRemoveOutput_ErrorFromStdout(t *testing.T) {
	expectedRemoteName := "gsdk-conan-production"
	remoteUrl := ""
	removeRemoteStatus := GetRemoteRemove_Error_Remove_Output(expectedRemoteName)
	var remoteRemoveStatusErr error

	actualStatus, actualErr := processRemoteRemoveOutput(removeRemoteStatus, remoteRemoveStatusErr,
		expectedRemoteName, remoteUrl)

	if len(actualStatus) != 0 {
		t.Errorf("Expected status to be empty string.\nStatus: %s\n", actualStatus)
	}

	if !strings.EqualFold(actualErr.Error(), removeRemoteStatus) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", removeRemoteStatus, actualErr.Error())
	}

}

/*
Unit Test: identify error when error message in error within
processRemoteRemoveOutput()
*/
func TestRemoteRemove_processRemoteRemoveOutput_ErrorFromError(t *testing.T) {
	expectedRemoteName := "gsdk-conan-production"
	remoteUrl := ""
	removeRemoteStatus := ""
	remoteRemoveStatusErr := errors.New(GetRemoteRemove_Error_Remove_Output(expectedRemoteName))

	actualStatus, actualErr := processRemoteRemoveOutput(removeRemoteStatus, remoteRemoveStatusErr,
		expectedRemoteName, remoteUrl)

	if len(actualStatus) != 0 {
		t.Errorf("Expected status to be empty string.\nStatus: %s\n", actualStatus)
	}

	if !strings.EqualFold(actualErr.Error(), remoteRemoveStatusErr.Error()) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", remoteRemoveStatusErr.Error(), actualErr.Error())
	}

}

/*
Unit Test: identify success from status message in stdout within
processRemoteRemoveOutput()
*/
func TestRemoteRemove_processRemoteRemoveOutput_SuccessFromStdout(t *testing.T) {
	// SETUP: set input params
	expectedRemoteName := "gsdk-conan-production"
	expectedRemoteUrl := "https://www.silabs.com/ga/conan/zigbee"
	removeRemoteStatus := GetRemoteRemove_Success_Remove_Output(expectedRemoteName, expectedRemoteUrl)
	var remoteRemoveStatusErr error

	// EXECUTE: execute to test behavior
	actualStatus, actualErr := processRemoteRemoveOutput(removeRemoteStatus, remoteRemoveStatusErr,
		expectedRemoteName, expectedRemoteUrl)

	// CONFIRM: no error
	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", actualErr)
	}

	// CONFIRM: success status
	expectedSuccessMsg := fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, expectedRemoteName, expectedRemoteUrl)
	if !strings.EqualFold(actualStatus, expectedSuccessMsg) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedSuccessMsg, actualStatus)
	}

}

/*
Unit Test: test successful URL extraction  in extractUrlFromRemoveCmdOutput()
*/
func TestRemoteRemove_ExtractUrlFromRemoveCmdOutput_Success(t *testing.T) {
	remoteName := "studio-conan-development"
	output := `Removed remotes:
	studio-conan-development:  https://domain/conan/repo/studio-conan-dev   [Verify SSL: True, Enabled: True]`

	// execute method to test behavior
	acutalUrl := extractUrlFromRemoveCmdOutput(remoteName, output)

	expectedUrl := "https://domain/conan/repo/studio-conan-dev"

	if !strings.EqualFold(expectedUrl, acutalUrl) {
		t.Errorf("Expected extracted URL to match.\nExpected: '%s'\nActual: '%s'\n", expectedUrl, acutalUrl)
	}

}

/*
Unit Test: test successful URL extraction  in extractUrlFromRemoveCmdOutput()
*/
func TestRemoteRemove_ExtractUrlFromRemoveCmdOutput_Error_InvalidInput(t *testing.T) {
	remoteName := ""
	output := `Removed remotes:
	studio-conan-development:  https://domain/conan/repo/studio-conan-dev   [Verify SSL: True, Enabled: True]`

	// execute method to test behavior
	acutalUrl := extractUrlFromRemoveCmdOutput(remoteName, output)

	expectedUrl := ""
	if !strings.EqualFold(expectedUrl, acutalUrl) {
		t.Errorf("Expected extracted URL to match.\nExpected: '%s'\nActual: '%s'\n", expectedUrl, acutalUrl)
	}

	remoteName = "studio-conan-development"
	output = ""

	// execute method to test behavior
	acutalUrl = extractUrlFromRemoveCmdOutput(remoteName, output)

	expectedUrl = ""
	if !strings.EqualFold(expectedUrl, acutalUrl) {
		t.Errorf("Expected extracted URL to match.\nExpected: '%s'\nActual: '%s'\n", expectedUrl, acutalUrl)
	}

}

/*
Unit Test: test successful URL extraction  in extractUrlFromRemoveCmdOutput()
*/
func TestRemoteRemove_ExtractUrlFromRemoveCmdOutput_Error_MalformedInput(t *testing.T) {
	remoteName := "studio-conan-development"
	// output is missing delimiter '[' in values [Verify SSL: True, Enabled: True] at end of output
	output := `Removed remotes:
	studio-conan-development:  https://domain/conan/repo/studio-conan-dev `

	// execute method to test behavior
	acutalUrl := extractUrlFromRemoveCmdOutput(remoteName, output)

	expectedUrl := ""
	if !strings.EqualFold(expectedUrl, acutalUrl) {
		t.Errorf("Expected extracted URL to match.\nExpected: '%s'\nActual: '%s'\n", expectedUrl, acutalUrl)
	}

	remoteName = "stable"
	// remote name 'stable' does not occur in output
	output = `Removed remotes:
	studio-conan-development:  https://domain/conan/repo/studio-conan-dev   [Verify SSL: True, Enabled: True]`

	// execute method to test behavior
	acutalUrl = extractUrlFromRemoveCmdOutput(remoteName, output)

	expectedUrl = ""
	if !strings.EqualFold(expectedUrl, acutalUrl) {
		t.Errorf("Expected extracted URL to match.\nExpected: '%s'\nActual: '%s'\n", expectedUrl, acutalUrl)
	}

	remoteName = "stable"
	// error message has matching output format, but url in different location
	output = `Error: no data found for studio-conan-development: [URL: "https://domain/conan/repo/studio-conan-dev", Verify SSL: True, Enabled: True]`

	// execute method to test behavior
	acutalUrl = extractUrlFromRemoveCmdOutput(remoteName, output)

	expectedUrl = ""
	if !strings.EqualFold(expectedUrl, acutalUrl) {
		t.Errorf("Expected extracted URL to match.\nExpected: '%s'\nActual: '%s'\n", expectedUrl, acutalUrl)
	}

}

/*
Unit Test: test error handling in findRemoteNameByUrl()
*/
func TestRemoteRemove_FindRemoteNameByUrl_ErrorGettingRemotes(t *testing.T) {
	// disable test conan remotes for security checks
	TestSecurity_ConanRemotes = nil

	// ARGS: create input args
	expectedRemoteUrl := "https://www.silabs.com/ga/conan/zigbee"
	args := []string{"remote", "list"}
	expectedErrMsg := "Failed to find conan executable"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote remove}
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := expectedErrMsg
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe remote remove}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	actualRemoteName, actualErr := findRemoteNameByUrl(expectedRemoteUrl)

	if len(actualRemoteName) > 0 {
		t.Errorf("Expected remote name to be empty string. Actual:'%s'\n", actualRemoteName)
	}

	if actualErr == nil {
		t.Error("Expected to be set but it was nil.")
	}

	expectedErr := fmt.Errorf(ERR_MSG_REMOTELIST_FAIL_GET_JSON, expectedErrMsg)
	if !strings.EqualFold(expectedErr.Error(), actualErr.Error()) {
		t.Errorf("Expected error message to match. Expected: %s\nActual:%s\n", expectedErr.Error(), actualErr.Error())

	}

	// re-enable test conan remotes for security checks
	Init_TestSecurity_ConanRemotes()
}

/*
Unit Test: test no matching remote for URL in findRemoteNameByUrl()
*/
func TestRemoteRemove_FindRemoteNameByUrl_NoRemoteMatch(t *testing.T) {

	// Note: TestSecurity_ConanRemotes is global test variable returned by
	// GetRemotesFromRemotesJson(), which is called by findRemoteNameByUrl().
	// Background: TestSecurity_ConanRemotes is initialized with test conan remotes for
	// all unit tests for commands that have security checks. The initialization
	// is done by Init_TestSecurity_ConanRemotes() in Setup_Tests() within
	// common_test.go.
	expectedRemoteUrl := "https://domain/conan/unknown"

	actualRemoteName, actualErr := findRemoteNameByUrl(expectedRemoteUrl)

	if actualRemoteName != "" {
		t.Errorf("Expected remote name to be empty string. Actual:'%s'\n", actualRemoteName)
	}

	if actualErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", actualErr)
	}

}

/*
Unit Test: test matching remote for URL in findRemoteNameByUrl()
*/
func TestRemoteRemove_FindRemoteNameByUrl_RemoteMatch(t *testing.T) {

	// Note: TestSecurity_ConanRemotes is global test variable returned by
	// GetRemotesFromRemotesJson(), which is called by findRemoteNameByUrl().
	// Background: TestSecurity_ConanRemotes is initialized with test conan remotes for
	// all unit tests for commands that have security checks. The initialization
	// is done by Init_TestSecurity_ConanRemotes() in Setup_Tests() within
	// common_test.go. Test remote values are set within GetRemotesJsonContents() in initialize_test.go
	expectedRemoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	expectedRemoteName := "stable"
	actualRemoteName, actualErr := findRemoteNameByUrl(expectedRemoteUrl)

	if !strings.EqualFold(expectedRemoteName, actualRemoteName) {
		t.Errorf("Expected remote name to be match. Expected: '%s'\nActual:'%s'\n",
			expectedRemoteName, actualRemoteName)
	}

	if actualErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", actualErr)
	}

}

/*
Unit Test - processRemoteRemoveOutput(): generic command error without ERROR keyword
*/
func TestRemoteRemove_processRemoteRemoveOutput_Error_Generic(t *testing.T) {
	expectedRemoteName := "zigbee"
	remoteUrl := ""
	remoteRemoveStatusErr := errors.New("failed to remove remote unexpectedly")

	actualStatus, actualErr := processRemoteRemoveOutput("", remoteRemoveStatusErr,
		expectedRemoteName, remoteUrl)

	if len(actualStatus) != 0 {
		t.Errorf("Expected status to be empty string.\nStatus: %s\n", actualStatus)
	}
	if actualErr == nil || !strings.EqualFold(remoteRemoveStatusErr.Error(), actualErr.Error()) {
		t.Errorf("Expected generic error to match.\nExpected: %v\nActual: %v\n", remoteRemoveStatusErr, actualErr)
	}
}

/*
Unit Test - processRemoteRemoveOutput(): success without URL uses name-only template
when output has no extractable URL
*/
func TestRemoteRemove_processRemoteRemoveOutput_Success_NameOnly(t *testing.T) {
	expectedRemoteName := "zigbee"
	removeRemoteStatus := fmt.Sprintf("Removed remotes:\n%s", expectedRemoteName)

	actualStatus, actualErr := processRemoteRemoveOutput(removeRemoteStatus, nil,
		expectedRemoteName, "")

	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", actualErr)
	}
	expectedSuccessMsg := fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_TMPL, expectedRemoteName)
	if !strings.EqualFold(actualStatus, expectedSuccessMsg) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedSuccessMsg, actualStatus)
	}
}

/*
Unit Test - processRemoteRemoveOutput(): unexpected status when remove keyword is missing
*/
func TestRemoteRemove_processRemoteRemoveOutput_UnexpectedStatus(t *testing.T) {
	expectedRemoteName := "zigbee"
	removeRemoteStatus := "Remote operation completed without expected keywords"

	actualStatus, actualErr := processRemoteRemoveOutput(removeRemoteStatus, nil,
		expectedRemoteName, "")

	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", actualErr)
	}
	expectedMsg := fmt.Sprintf(REMOTE_RM_MSG_UNEXPECTED_STATUS_TMPL, expectedRemoteName, removeRemoteStatus)
	if !strings.EqualFold(actualStatus, expectedMsg) {
		t.Errorf("Unexpected status message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedMsg, actualStatus)
	}
}

/*
Unit Test - ExecuteRemoteRemoveCmd(): BuildConanRemoteRemoveCmd failure returns error
and captures shared builders when output is not suppressed.
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_Error_BuildCmdErr(t *testing.T) {
	Reset_RemoteRemove_Test_GlobalVars()

	remoteName := ""
	remoteUrl := ""
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}
	TestRemotesRemove_BuildCmdArgsError = "capture build error"

	cmdErr := ExecuteRemoteRemoveCmd(remoteName, remoteUrl, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr == nil {
		t.Errorf("Expected error to not be nil, but was nil.")
	}
	expectedErrMsg := REMOTE_RM_MSG_MISSING_NAME_ERR
	if cmdErr != nil && !strings.EqualFold(expectedErrMsg, cmdErr.Error()) {
		t.Errorf("Expected error messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, cmdErr.Error())
	}
	if !strings.EqualFold(expectedErrMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, errorForOtherCmd.String())
	}
	if len(TestRemotesRemove_BuildCmdArgsError) == 0 ||
		!strings.Contains(TestRemotesRemove_BuildCmdArgsError, expectedErrMsg) {
		t.Errorf("Expected TestRemotesRemove_BuildCmdArgsError to capture build failure.\nActual: '%s'\n",
			TestRemotesRemove_BuildCmdArgsError)
	}

	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteRemoveCmd(): BuildConanRemoteRemoveCmd failure is suppressed
when isSuppressOutput is true.
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_Error_BuildCmdErr_SuppressOutput(t *testing.T) {
	Reset_RemoteRemove_Test_GlobalVars()

	errorForOtherCmd := strings.Builder{}
	TestRemotesRemove_BuildCmdArgsError = "capture build error"

	cmdErr := ExecuteRemoteRemoveCmd("", "", true, nil, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected suppressed build error to return nil, but got: %v\n", cmdErr)
	}
	expectedErrMsg := REMOTE_RM_MSG_MISSING_NAME_ERR
	if !strings.EqualFold(expectedErrMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, errorForOtherCmd.String())
	}

	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteRemoveCmd(): successful remove captures args/status and
writes status into outputForOtherCmd.
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_Success(t *testing.T) {
	Reset_RemoteRemove_Test_GlobalVars()

	remoteName := "zigbee"
	remoteUrl := "https://www.silabs.com/ga/conan/zigbee"
	isSuppressOutput := true
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	TestRemotesRemove_CmdArgs = "capture args"
	TestRemotesRemove_CmdOutputStatus = "capture cmd output"
	TestRemotesRemove_CmdOutputError = "capture cmd error"

	stdoutSimulatedOutput := GetRemoteRemove_Success_Remove_Output(remoteName, remoteUrl)
	args := []string{"remote", "remove", "--name", remoteName}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		"",
		"",
		"0ms",
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	cmdErr := ExecuteRemoteRemoveCmd(remoteName, remoteUrl, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected error to be nil, but was NOT nil. Error: %v\n", cmdErr)
	}

	expectedArgs := strings.Join([]string{"remote", "remove", remoteName}, " ")
	if !strings.EqualFold(TestRemotesRemove_CmdArgs, expectedArgs) {
		t.Errorf("Expected 'remote remove' args to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, TestRemotesRemove_CmdArgs)
	}

	expectedOutput := fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, remoteName, remoteUrl)
	if !strings.EqualFold(expectedOutput, TestRemotesRemove_CmdOutputStatus) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, TestRemotesRemove_CmdOutputStatus)
	}
	if !strings.EqualFold(expectedOutput, outputForOtherCmd.String()) {
		t.Errorf("Expected outputForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutput, outputForOtherCmd.String())
	}
	if len(errorForOtherCmd.String()) != 0 {
		t.Errorf("Expected errorForOtherCmd to be empty, but was '%s'\n", errorForOtherCmd.String())
	}
	if !strings.EqualFold(TestRemotesRemove_CmdOutputError, "capture cmd error") {
		t.Errorf("Expected cmd output error capture sentinel to remain unchanged.\nActual: '%s'\n",
			TestRemotesRemove_CmdOutputError)
	}

	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteRemoveCmd(): command execution failure is captured and
does not fail the returned error (matches ExecuteRemoteRemoveCmd contract).
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_Error_CmdExecute(t *testing.T) {
	Reset_RemoteRemove_Test_GlobalVars()

	remoteName := "zigbee"
	isSuppressOutput := true
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	TestRemotesRemove_CmdArgs = "capture args"
	TestRemotesRemove_CmdOutputError = "capture cmd error"
	TestRemotesRemove_CmdOutputStatus = "capture cmd output"

	conanSimulatedErrorMsg := GetRemoteRemove_Error_Remove_Output(remoteName)
	args := []string{"remote", "remove", "--name", remoteName}

	Setup_Executor_For_Tests(&args,
		"",
		"",
		conanSimulatedErrorMsg,
		"0ms",
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	cmdErr := ExecuteRemoteRemoveCmd(remoteName, "", isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected ExecuteRemoteRemoveCmd to return nil on processed cmd error, but got: %v\n", cmdErr)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, TestRemotesRemove_CmdOutputError) {
		t.Errorf("Expected TestRemotesRemove_CmdOutputError to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, TestRemotesRemove_CmdOutputError)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, errorForOtherCmd.String())
	}
	if len(outputForOtherCmd.String()) != 0 {
		t.Errorf("Expected outputForOtherCmd to be empty on failure, but was '%s'\n", outputForOtherCmd.String())
	}

	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteRemoveCmd(): non-suppressed command failure still returns nil
after reporting the processed error.
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_Error_CmdExecute_ReportOutput(t *testing.T) {
	Reset_RemoteRemove_Test_GlobalVars()

	remoteName := "zigbee"
	isSuppressOutput := false
	errorForOtherCmd := strings.Builder{}

	TestRemotesRemove_CmdOutputError = "capture cmd error"
	TestCommon_ReportExecuteCmdError_Err = "capture error output"

	conanSimulatedErrorMsg := "ERROR: remote remove failed unexpectedly"
	args := []string{"remote", "remove", "--name", remoteName}

	Setup_Executor_For_Tests(&args,
		"",
		"",
		conanSimulatedErrorMsg,
		"0ms",
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	cmdErr := ExecuteRemoteRemoveCmd(remoteName, "", isSuppressOutput,
		nil, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected ExecuteRemoteRemoveCmd to return nil, but got: %v\n", cmdErr)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, TestRemotesRemove_CmdOutputError) {
		t.Errorf("Expected TestRemotesRemove_CmdOutputError to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, TestRemotesRemove_CmdOutputError)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, errorForOtherCmd.String())
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, TestCommon_ReportExecuteCmdError_Err) {
		t.Errorf("Expected ReportExecuteCmdError capture to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, TestCommon_ReportExecuteCmdError_Err)
	}

	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteRemoveCmd(): remove-by-URL success uses RemoteRemoveUrl global
(current implementation) and writes status into outputForOtherCmd.
*/
func TestRemoteRemove_ExecuteRemoteRemoveCmd_Success_ByUrl(t *testing.T) {
	Reset_RemoteRemove_Test_GlobalVars()

	// Current source looks up remotes via global RemoteRemoveUrl, not the remoteUrl arg.
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteName := "stable"
	RemoteRemoveUrl = remoteUrl

	isSuppressOutput := true
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	TestRemotesRemove_CmdArgs = "capture args"
	TestRemotesRemove_CmdOutputStatus = "capture cmd output"

	stdoutSimulatedOutput := GetRemoteRemove_Success_Remove_Output(remoteName, remoteUrl)
	args := []string{"remote", "remove", "--url", remoteUrl}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		"",
		"",
		"0ms",
		&TestRemotesRemove_ProgressStdout_Logger,
		&TestRemotesRemove_ProgressStderr_Logger,
		&RemoteRemoveProgressStdoutWriters,
		&RemoteRemoveProgressStderrWriters)

	cmdErr := ExecuteRemoteRemoveCmd("", remoteUrl, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected error to be nil, but was NOT nil. Error: %v\n", cmdErr)
	}

	expectedArgs := strings.Join([]string{"remote", "remove", remoteName}, " ")
	if !strings.EqualFold(TestRemotesRemove_CmdArgs, expectedArgs) {
		t.Errorf("Expected 'remote remove' args to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, TestRemotesRemove_CmdArgs)
	}

	expectedOutput := fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, remoteName, remoteUrl)
	if !strings.EqualFold(expectedOutput, TestRemotesRemove_CmdOutputStatus) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, TestRemotesRemove_CmdOutputStatus)
	}
	if !strings.EqualFold(expectedOutput, outputForOtherCmd.String()) {
		t.Errorf("Expected outputForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutput, outputForOtherCmd.String())
	}
	if len(errorForOtherCmd.String()) != 0 {
		t.Errorf("Expected errorForOtherCmd to be empty, but was '%s'\n", errorForOtherCmd.String())
	}

	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Test TearDown: create and setup resources for tests
*/
func TestRemoteRemove_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ========== HELPER METHODS ===========

func Reset_RemoteRemove_Test_GlobalVars() {
	// reset cmd variables
	RemoteRemoveName = ""
	RemoteRemoveUrl = ""

	TestRemotesRemove_ProgressStdout_Logger.Reset()
	TestRemotesRemove_ProgressStderr_Logger.Reset()

	// reset global vars used to capture errors & output
	TestRemotesRemove_CmdArgs = ""
	TestRemotesRemove_BuildCmdArgsError = ""
	TestRemotesRemove_CmdOutputError = ""
	TestRemotesRemove_CmdOutputStatus = ""

	RemoteRemoveProgressStdoutWriters = []io.Writer{}
	RemoteRemoveProgressStderrWriters = []io.Writer{}

}

func GetRemoteRemove_Success_Remove_Output(remoteName string, remoteUrl string) string {
	return fmt.Sprintf(`Removed remotes:
%s: %s [Verify SSL: True, Enabled: True]`, remoteName, remoteUrl)
}

func GetRemoteRemove_Error_Remove_Output(remoteName string) string {
	return fmt.Sprintf(`ERROR: Remote '%s' can't be found or is disabled`, remoteName)
}
