/*******************************************************************************
 * @file
 * @brief Tests addition of named Conan package remotes.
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
func TestRemoteAdd_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
Cmd: remote add
System Level Test: No arguments. Test using rootCmd.
*/
func TestRemoteAdd_NoArgs(t *testing.T) {
	args := []string{"remote", "add"}
	expectedOutputStrings := []string{"Error: required flag(s) \"name\", \"url\" not set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote add
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestRemoteAdd_SystemTest_AddOneRemote_Success(t *testing.T) {

	// Set simulate output
	stdoutSimulatedOutput := "" // on success, conan.exe does not provide status msg
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// Set global test var to non-empty value to capture output returned to caller
	TestRemotesAdd_CmdArgs = "capture args"
	expectedCmdErrMsg := "catpure cmd error"
	TestRemotesAdd_CmdOutputError = expectedCmdErrMsg
	TestRemotesAdd_CmdOutputStatus = "capture cmd output"

	expectedRemoteName := "zigbee"
	expectedRemoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	args := []string{"remote", "add", "--name", expectedRemoteName, "--url", expectedRemoteUrl}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	expectedOutputStrings := []string{}

	RootSystemLevelTester(args, expectedOutputStrings, t)

	expectedArgs := strings.Join([]string{"remote", "add", expectedRemoteName, expectedRemoteUrl}, " ")
	if !strings.EqualFold(TestRemotesAdd_CmdArgs, expectedArgs) {
		t.Errorf("Expected 'remote add' args to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, TestRemotesAdd_CmdArgs)
	}

	// no error should have occurred, so global test var should remain the same
	if !strings.EqualFold(TestRemotesAdd_CmdOutputError, expectedCmdErrMsg) {
		t.Errorf("Expected 'remote add' to return no error, but one was set.\nExpected: '%s'\nActual: '%s'\n",
			expectedCmdErrMsg, TestRemotesAdd_CmdOutputError)
	}

	expectedOutput := fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, expectedRemoteName, expectedRemoteUrl)
	if !strings.EqualFold(expectedOutput, TestRemotesAdd_CmdOutputStatus) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, TestRemotesAdd_CmdOutputStatus)
	}

	Reset_RemoteAdd_Test_GlobalVars()

}

/*
Cmd: remote add
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestRemoteAdd_InvalidFlagArgs(t *testing.T) {
	args := []string{"remote", "add", "--name", "zigbee", "--url", "https://www.silabs.com/sdk/conan/zigbee", "--insecu"}
	expectedOutputStrings := []string{"Error: unknown flag: --insecu", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Unit Test: validate BuildConanRemoteAddCmd() correct args
for command
*/
func TestRemoteAdd_BuildConanRemoteAddCmd_CorrectArgs(t *testing.T) {

	//check error when required argument has no value
	var testCmdBldr []string
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	BuildConanRemoteAddCmd(&testCmdBldr, remoteName, remoteUrl)

	actualArgs := strings.Join(testCmdBldr, " ")
	expectedArgs := strings.Join([]string{"remote add", remoteName, remoteUrl}, " ")
	if !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args to match.\nExpected: %s\nActual: %s\n", expectedArgs, actualArgs)
	}

}

/*
Unit Test: validate BuildConanRemoteAddCmd() correct args
for command
*/
func TestRemoteAdd_BuildConanRemoteAddCmd_MissingName(t *testing.T) {

	//check error when required argument has no value
	RemoteAddName = ""
	var testCmdBldr []string
	remoteName := ""
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	err := BuildConanRemoteAddCmd(&testCmdBldr, remoteName, remoteUrl)

	if err == nil {
		t.Errorf("Expected error when 'name' is empty string, but error was nil.")
	}

	if !strings.EqualFold(REMOTE_ADD_MSG_MISSING_NAME_ERR, err.Error()) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
			REMOTE_ADD_MSG_MISSING_NAME_ERR, err.Error())
	}
}

/*
Unit Test: validate BuildConanRemoteAddCmd() correct args
for command
*/
func TestRemoteAdd_BuildConanRemoteAddCmd_MissingUrl(t *testing.T) {

	//check error when required argument has no value
	RemoteAddName = ""
	var testCmdBldr []string
	remoteName := "stable"
	remoteUrl := ""
	err := BuildConanRemoteAddCmd(&testCmdBldr, remoteName, remoteUrl)

	if err == nil {
		t.Errorf("Expected error when 'URL' is empty string, but error was nil.")
	}

	if !strings.EqualFold(REMOTE_ADD_MSG_MISSING_URL_ERR, err.Error()) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
			REMOTE_ADD_MSG_MISSING_URL_ERR, err.Error())
	}
}

/*
Unit Test - processRemoteAddOutput(): confirm correct error message when
{conan.exe remote add <args>} fails because remote name already exists
*/
func TestRemoteAdd_ProcessRemoteAddOutput_Error_NameAlreadyExists(t *testing.T) {

	// ARGS: create args as input
	expectedRemoteName := "zigbee"
	expectedRemoteUrl := "https://www.silabs.com/sdk/conan/zigbee"

	addRemoteStatus := ""
	addRemoteStatusErr := errors.New(GetRemoteAdd_Error_NameAlreadyExists(expectedRemoteName))

	// EXECUTE: execute method to test behavior
	actualMsg, actualErr := processRemoteAddOutput(addRemoteStatus, addRemoteStatusErr, expectedRemoteName, expectedRemoteUrl)

	// CONFIRM: no output message
	if len(actualMsg) != 0 {
		t.Errorf("Expected output message to be empty.\nOutput: %s\n", actualMsg)
	}
	// CONFIRM: expected error matches
	expectedError := fmt.Errorf(REMOTE_ADD_MSG_SAME_NAME_TMPL, expectedRemoteName, expectedRemoteUrl)
	if actualErr != nil && !strings.EqualFold(expectedError.Error(), actualErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %v\nActal: %v\n", expectedError, actualErr)
	}
}

/*
Unit Test - processRemoteAddOutput(): confirm correct status message when
{conan.exe remote add <args>} fails because remote with same URL already exists
*/
func TestRemoteAdd_ProcessRemoteAddOutput_Error_UrlAlreadyExists(t *testing.T) {

	// ARGS: create args as input
	expectedRemoteName := "zigbee"
	expectedRemoteUrl := "https://www.silabs.com/sdk/conan/zigbee"

	addRemoteStatus := GetRemoteAdd_Error_UrlAlreadyExisting(expectedRemoteName)
	var addRemoteStatusErr error

	// EXECUTE: execute method to test behavior
	actualMsg, actualErr := processRemoteAddOutput(addRemoteStatus, addRemoteStatusErr, expectedRemoteName, expectedRemoteUrl)

	// CONFIRM: no output error
	if actualErr != nil {
		t.Errorf("Expected output error to be nil.\nOutput Error: %v\n", actualErr)
	}
	// CONFIRM: expected status matches
	expectedMsg := fmt.Sprintf(REMOTE_ADD_MSG_SAME_URL_TMPL, expectedRemoteUrl, expectedRemoteName)
	if !strings.EqualFold(expectedMsg, actualMsg) {
		t.Errorf("Expected output message to match.\nExpected: %v\nActual: %v\n", expectedMsg, actualMsg)
	}
}

/*
Unit Test - processRemoteAddOutput(): confirm correct status message when
{conan.exe remote add <args>} succeeds
*/
func TestRemoteAdd_ProcessRemoteAddOutput_Success(t *testing.T) {

	// ARGS: create args as input
	expectedRemoteName := "zigbee"
	expectedRemoteUrl := "https://www.silabs.com/sdk/conan/zigbee"

	addRemoteStatus := "" // on success, status message is empty string
	var addRemoteStatusErr error

	// EXECUTE: execute method to test behavior
	actualMsg, actualErr := processRemoteAddOutput(addRemoteStatus, addRemoteStatusErr, expectedRemoteName, expectedRemoteUrl)

	// CONFIRM: no output error
	if actualErr != nil {
		t.Errorf("Expected output error to be nil.\nOutput Error: %v\n", actualErr)
	}
	// CONFIRM: expected status matches
	expectedMsg := fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, expectedRemoteName, expectedRemoteUrl)
	if !strings.EqualFold(expectedMsg, actualMsg) {
		t.Errorf("Expected output message to match.\nExpected: %v\nActual: %v\n", expectedMsg, actualMsg)
	}
}

/*
Unit Test - processRemoteAddOutput(): generic command error is returned as-is
*/
func TestRemoteAdd_ProcessRemoteAddOutput_Error_Generic(t *testing.T) {
	expectedRemoteName := "zigbee"
	expectedRemoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	addRemoteStatusErr := errors.New("ERROR: unexpected remote failure")

	actualMsg, actualErr := processRemoteAddOutput("", addRemoteStatusErr, expectedRemoteName, expectedRemoteUrl)

	if len(actualMsg) != 0 {
		t.Errorf("Expected output message to be empty.\nOutput: %s\n", actualMsg)
	}
	if actualErr == nil || !strings.EqualFold(addRemoteStatusErr.Error(), actualErr.Error()) {
		t.Errorf("Expected generic error to match.\nExpected: %v\nActual: %v\n", addRemoteStatusErr, actualErr)
	}
}

/*
Unit Test - processRemoteAddOutput(): status text containing "error" is returned as status
*/
func TestRemoteAdd_ProcessRemoteAddOutput_StatusContainsError(t *testing.T) {
	expectedRemoteName := "zigbee"
	expectedRemoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	addRemoteStatus := "ERROR: temporary remote warning from conan"

	actualMsg, actualErr := processRemoteAddOutput(addRemoteStatus, nil, expectedRemoteName, expectedRemoteUrl)

	if actualErr != nil {
		t.Errorf("Expected output error to be nil.\nOutput Error: %v\n", actualErr)
	}
	if !strings.EqualFold(addRemoteStatus, actualMsg) {
		t.Errorf("Expected output message to match.\nExpected: %v\nActual: %v\n", addRemoteStatus, actualMsg)
	}
}

/*
Unit Test - ExecuteRemoteAddCmd(): BuildConanRemoteAddCmd failure returns error
and captures shared builders when output is not suppressed.
*/
func TestRemoteAdd_ExecuteRemoteAddCmd_Error_BuildCmdErr(t *testing.T) {
	Reset_RemoteAdd_Test_GlobalVars()

	remoteName := ""
	remoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	isInitialize := false
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}
	TestRemotesAdd_BuildCmdArgsError = "capture build error"

	cmdErr := ExecuteRemoteAddCmd(remoteName, remoteUrl, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr == nil {
		t.Errorf("Expected error to not be nil, but was nil.")
	}
	expectedErrMsg := REMOTE_ADD_MSG_MISSING_NAME_ERR
	if cmdErr != nil && !strings.EqualFold(expectedErrMsg, cmdErr.Error()) {
		t.Errorf("Expected error messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, cmdErr.Error())
	}
	if !strings.EqualFold(expectedErrMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, errorForOtherCmd.String())
	}
	if len(TestRemotesAdd_BuildCmdArgsError) == 0 ||
		!strings.Contains(TestRemotesAdd_BuildCmdArgsError, expectedErrMsg) {
		t.Errorf("Expected TestRemotesAdd_BuildCmdArgsError to capture build failure.\nActual: '%s'\n",
			TestRemotesAdd_BuildCmdArgsError)
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteAddCmd(): BuildConanRemoteAddCmd failure is suppressed
when isSuppressOutput is true.
*/
func TestRemoteAdd_ExecuteRemoteAddCmd_Error_BuildCmdErr_SuppressOutput(t *testing.T) {
	Reset_RemoteAdd_Test_GlobalVars()

	remoteName := "zigbee"
	remoteUrl := ""
	isInitialize := false
	isSuppressOutput := true
	errorForOtherCmd := strings.Builder{}
	TestRemotesAdd_BuildCmdArgsError = "capture build error"

	cmdErr := ExecuteRemoteAddCmd(remoteName, remoteUrl, isInitialize, isSuppressOutput,
		nil, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected suppressed build error to return nil, but got: %v\n", cmdErr)
	}
	expectedErrMsg := REMOTE_ADD_MSG_MISSING_URL_ERR
	if !strings.EqualFold(expectedErrMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, errorForOtherCmd.String())
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteAddCmd(): successful add captures args/status and
writes status into outputForOtherCmd.
*/
func TestRemoteAdd_ExecuteRemoteAddCmd_Success(t *testing.T) {
	Reset_RemoteAdd_Test_GlobalVars()

	remoteName := "zigbee"
	remoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	isInitialize := false
	isSuppressOutput := true
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	TestRemotesAdd_CmdArgs = "capture args"
	TestRemotesAdd_CmdOutputStatus = "capture cmd output"
	TestRemotesAdd_CmdOutputError = "capture cmd error"

	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"
	args := []string{"remote", "add", "--name", remoteName, "--url", remoteUrl}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	cmdErr := ExecuteRemoteAddCmd(remoteName, remoteUrl, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected error to be nil, but was NOT nil. Error: %v\n", cmdErr)
	}

	expectedArgs := strings.Join([]string{"remote", "add", remoteName, remoteUrl}, " ")
	if !strings.EqualFold(TestRemotesAdd_CmdArgs, expectedArgs) {
		t.Errorf("Expected 'remote add' args to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, TestRemotesAdd_CmdArgs)
	}

	expectedOutput := fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, remoteName, remoteUrl)
	if !strings.EqualFold(expectedOutput, TestRemotesAdd_CmdOutputStatus) {
		t.Errorf("Expected cmd output to match.\n===Expected===\n'%s'\n===Actual===\n'%s'\n",
			expectedOutput, TestRemotesAdd_CmdOutputStatus)
	}
	if !strings.EqualFold(expectedOutput, outputForOtherCmd.String()) {
		t.Errorf("Expected outputForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutput, outputForOtherCmd.String())
	}
	if len(errorForOtherCmd.String()) != 0 {
		t.Errorf("Expected errorForOtherCmd to be empty, but was '%s'\n", errorForOtherCmd.String())
	}
	if !strings.EqualFold(TestRemotesAdd_CmdOutputError, "capture cmd error") {
		t.Errorf("Expected cmd output error capture sentinel to remain unchanged.\nActual: '%s'\n",
			TestRemotesAdd_CmdOutputError)
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteAddCmd(): command execution failure is captured and
does not fail the returned error (matches ExecuteRemoteAddCmd contract).
*/
func TestRemoteAdd_ExecuteRemoteAddCmd_Error_CmdExecute(t *testing.T) {
	Reset_RemoteAdd_Test_GlobalVars()

	remoteName := "zigbee"
	remoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	isInitialize := false
	isSuppressOutput := true
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	TestRemotesAdd_CmdArgs = "capture args"
	TestRemotesAdd_CmdOutputError = "capture cmd error"
	TestRemotesAdd_CmdOutputStatus = "capture cmd output"

	conanSimulatedErrorMsg := "Failed to execute command because Conan executable not found."
	args := []string{"remote", "add", "--name", remoteName, "--url", remoteUrl}

	Setup_Executor_For_Tests(&args,
		"",
		"",
		conanSimulatedErrorMsg,
		"0ms",
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	cmdErr := ExecuteRemoteAddCmd(remoteName, remoteUrl, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected ExecuteRemoteAddCmd to return nil on processed cmd error, but got: %v\n", cmdErr)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, TestRemotesAdd_CmdOutputError) {
		t.Errorf("Expected TestRemotesAdd_CmdOutputError to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, TestRemotesAdd_CmdOutputError)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, errorForOtherCmd.String())
	}
	if len(outputForOtherCmd.String()) != 0 {
		t.Errorf("Expected outputForOtherCmd to be empty on failure, but was '%s'\n", outputForOtherCmd.String())
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteAddCmd(): remote name already exists is reported through
shared error builders while ExecuteRemoteAddCmd still returns nil.
*/
func TestRemoteAdd_ExecuteRemoteAddCmd_Error_NameAlreadyExists(t *testing.T) {
	Reset_RemoteAdd_Test_GlobalVars()

	remoteName := "zigbee"
	remoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	isInitialize := false
	isSuppressOutput := true
	errorForOtherCmd := strings.Builder{}

	TestRemotesAdd_CmdOutputError = "capture cmd error"

	conanSimulatedErrorMsg := GetRemoteAdd_Error_NameAlreadyExists(remoteName)
	args := []string{"remote", "add", "--name", remoteName, "--url", remoteUrl}

	Setup_Executor_For_Tests(&args,
		"",
		"",
		conanSimulatedErrorMsg,
		"0ms",
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	cmdErr := ExecuteRemoteAddCmd(remoteName, remoteUrl, isInitialize, isSuppressOutput,
		nil, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected ExecuteRemoteAddCmd to return nil, but got: %v\n", cmdErr)
	}
	expectedErrMsg := fmt.Sprintf(REMOTE_ADD_MSG_SAME_NAME_TMPL, remoteName, remoteUrl)
	if !strings.EqualFold(expectedErrMsg, TestRemotesAdd_CmdOutputError) {
		t.Errorf("Expected TestRemotesAdd_CmdOutputError to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, TestRemotesAdd_CmdOutputError)
	}
	if !strings.EqualFold(expectedErrMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, errorForOtherCmd.String())
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteAddCmd(): remote URL already exists returns warning status
through outputForOtherCmd.
*/
func TestRemoteAdd_ExecuteRemoteAddCmd_Warning_UrlAlreadyExists(t *testing.T) {
	Reset_RemoteAdd_Test_GlobalVars()

	remoteName := "zigbee"
	remoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	isInitialize := false
	isSuppressOutput := true
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	TestRemotesAdd_CmdOutputStatus = "capture cmd output"

	stdoutSimulatedOutput := GetRemoteAdd_Error_UrlAlreadyExisting(remoteName)
	args := []string{"remote", "add", "--name", remoteName, "--url", remoteUrl}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		"",
		"",
		"0ms",
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	cmdErr := ExecuteRemoteAddCmd(remoteName, remoteUrl, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected ExecuteRemoteAddCmd to return nil, but got: %v\n", cmdErr)
	}
	expectedOutput := fmt.Sprintf(REMOTE_ADD_MSG_SAME_URL_TMPL, remoteUrl, remoteName)
	if !strings.EqualFold(expectedOutput, TestRemotesAdd_CmdOutputStatus) {
		t.Errorf("Expected cmd output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutput, TestRemotesAdd_CmdOutputStatus)
	}
	if !strings.EqualFold(expectedOutput, outputForOtherCmd.String()) {
		t.Errorf("Expected outputForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutput, outputForOtherCmd.String())
	}
	if len(errorForOtherCmd.String()) != 0 {
		t.Errorf("Expected errorForOtherCmd to be empty, but was '%s'\n", errorForOtherCmd.String())
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - ExecuteRemoteAddCmd(): non-suppressed command failure still returns nil
after reporting the processed error.
*/
func TestRemoteAdd_ExecuteRemoteAddCmd_Error_CmdExecute_ReportOutput(t *testing.T) {
	Reset_RemoteAdd_Test_GlobalVars()

	remoteName := "zigbee"
	remoteUrl := "https://www.silabs.com/sdk/conan/zigbee"
	isInitialize := false
	isSuppressOutput := false
	errorForOtherCmd := strings.Builder{}

	TestRemotesAdd_CmdOutputError = "capture cmd error"

	conanSimulatedErrorMsg := "ERROR: remote add failed unexpectedly"
	args := []string{"remote", "add", "--name", remoteName, "--url", remoteUrl}

	Setup_Executor_For_Tests(&args,
		"",
		"",
		conanSimulatedErrorMsg,
		"0ms",
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	cmdErr := ExecuteRemoteAddCmd(remoteName, remoteUrl, isInitialize, isSuppressOutput,
		nil, &errorForOtherCmd)

	if cmdErr != nil {
		t.Errorf("Expected ExecuteRemoteAddCmd to return nil, but got: %v\n", cmdErr)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, TestRemotesAdd_CmdOutputError) {
		t.Errorf("Expected TestRemotesAdd_CmdOutputError to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, TestRemotesAdd_CmdOutputError)
	}
	if !strings.EqualFold(conanSimulatedErrorMsg, errorForOtherCmd.String()) {
		t.Errorf("Expected errorForOtherCmd to match.\nExpected: '%s'\nActual: '%s'\n",
			conanSimulatedErrorMsg, errorForOtherCmd.String())
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Test TearDown: create and setup resources for tests
*/
func TestRemoteAdd_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ========== HELPER METHODS ===========

func Reset_RemoteAdd_Test_GlobalVars() {
	// reset cmd variables

	TestRemotesAdd_ProgressStdout_Logger.Reset()
	TestRemotesAdd_ProgressStderr_Logger.Reset()

	// reset global vars used to capture errors & output
	TestRemotesAdd_CmdArgs = ""
	TestRemotesAdd_BuildCmdArgsError = ""
	TestRemotesAdd_CmdOutputError = ""
	TestRemotesAdd_CmdOutputStatus = ""

	RemoteAddProgressStdoutWriters = []io.Writer{}
	RemoteAddProgressStderrWriters = []io.Writer{}
}

func GetRemoteAdd_Error_UrlAlreadyExisting(remoteName string) string {
	return fmt.Sprintf("ERROR: Remote url already existing in remote '%s'. Having different remotes with same URL is not recommended. Use '--force' to override", remoteName)
}

func GetRemoteAdd_Error_NameAlreadyExists(remoteName string) string {
	return fmt.Sprintf("ERROR: Remote '%s' already exists in remotes (use --force to continue)", remoteName)
}
