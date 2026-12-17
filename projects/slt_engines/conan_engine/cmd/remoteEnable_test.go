/*******************************************************************************
 * @file
 * @brief Tests enabling Conan remotes matching a pattern.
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
func TestRemoteEnable_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

// ===================== SYSTEM LEVEL TESTS =======================

/*
Cmd: remote enable
System Level Test: No arguments. Test using rootCmd.
*/
func TestRemoteEnable_NoArgs(t *testing.T) {
	args := []string{"remote", "enable"}
	expectedOutputStrings := []string{"Error: required flag(s) \"name\" not set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote enable
System Level Test: provide required arguments. Test using rootCmd.

func TestRemoteEnable_RequiredArgs(t *testing.T) {
	args := []string{"remote", "enable", "--name", "zigbee"}
	expectedOutputStrings := []string{"Executing: conan remote enable zigbee"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}*/

/*
Cmd: remote enable
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestRemoteEnable_InvalidFlagArgs(t *testing.T) {
	args := []string{"remote", "enable", "--name", "zigbee", "--format", "json"}
	expectedOutputStrings := []string{"Error: unknown flag: --format", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote enable
System Level Test: provide all valid arguments and flag. Test using rootCmd.
*/
func TestRemoteEnable_AllValidArgs(t *testing.T) {
	testRemoteEnable := CreateDefaultTestRemoteEnable()
	testRemoteEnableSystem = testRemoteEnable

	(*testRemoteEnableSystem).TestRemotesEnable_CmdOutputStatus = "capture status output"
	remoteName := "stable"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote enable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "enable", "--name", remoteName}

	// EXECUTOR #1: create executor that simulates executing {conan.exe remote enable --format json <remoteName>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	RootSystemLevelTester(args, expectedOutputStrings, t)

	// confirm output messages match
	actualOutputMsg := (*testRemoteEnableSystem).TestRemotesEnable_CmdOutputStatus
	expectedOutputMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_SUCCESS_ENABLE_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualOutputMsg) {
		t.Errorf("Expected output messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutputMsg, actualOutputMsg)
	}

	testRemoteEnableSystem = nil
}

// ===================== UNIT TESTS =======================

/*
Unit Test: invalid input for BuildConanRemoteEnableCmd()
*/
func TestRemoteEnable_BuildConanRemoteEnableCmd_Error_NoRemoteName(t *testing.T) {

	//check error when required argument has no value
	remoteName = ""
	var testCmdBldr []string
	err := BuildConanRemoteEnableCmd(&testCmdBldr, remoteName)

	if err == nil {
		t.Errorf("Expected error when 'name' is empty string, but error was nil.")
	}

	expectedErrMsg := REMOTE_ENABLE_MSG_MISSING_NAME_ERR
	if err != nil && !strings.EqualFold(err.Error(), expectedErrMsg) {
		t.Errorf("Expected error message to match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}

}

/*
Unit Test: validate BuildConanRemoteEnableCmd()
*/
func TestRemoteEnable_BuildConanRemoteEnableCmd_Success_RemoteName(t *testing.T) {

	//check error when required argument has no value
	remoteName = "stable"
	var testCmdBldr []string
	err := BuildConanRemoteEnableCmd(&testCmdBldr, remoteName)

	if err != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", err)
	}

	expectedArgs := strings.Join([]string{"remote", "enable", "-f", "json", remoteName}, " ")
	actualArgs := strings.Join(testCmdBldr, " ")

	if err != nil && !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args to match.\nExpected: '%s'\nActual: '%s'\n", expectedArgs, actualArgs)
	}

}

/*
Cmd: remote enable
Unit Test - ExecuteRemoteEnableCmd(): confirm test on success
*/
func TestRemoteEnable_ExecuteRemoteEnableCmd_Error_BuildCmdErr(t *testing.T) {
	// SET UP: input args
	remoteName := ""
	isInitialize := true
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	testRemoteEnable := CreateDefaultTestRemoteEnable()
	(*testRemoteEnable).TestRemotesEnable_BuildCmdArgsError = "capture args error"

	// EXECUTE method to test behavior
	cmdErr := ExecuteRemoteEnableCmd(remoteName, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteEnable)

	if cmdErr == nil {
		t.Errorf("Expected error to not be nil, but was nil.")
	}

	// confirm error messages match
	actualErrMsg := cmdErr.Error()
	expectedErrMsg := REMOTE_ENABLE_MSG_MISSING_NAME_ERR
	if !strings.EqualFold(expectedErrMsg, actualErrMsg) {
		t.Errorf("Expected error messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, actualErrMsg)
	}

	actualErrMsg2 := errorForOtherCmd.String()
	if !strings.EqualFold(expectedErrMsg, actualErrMsg2) {
		t.Errorf("Expected error messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, actualErrMsg)
	}

}

/*
Cmd: remote enable
Unit Test - ExecuteRemoteEnableCmd(): confirm error when remote is not found
*/
func TestRemoteEnable_ExecuteRemoteEnableCmd_Error_RemoteNotFound(t *testing.T) {
	// SET UP: input args
	remoteName := "stable"
	isInitialize := true
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	testRemoteEnable := CreateDefaultTestRemoteEnable()
	(*testRemoteEnable).TestRemotesEnable_BuildCmdArgsError = "capture args error"
	(*testRemoteEnable).TestRemotesEnable_CmdOutputStatus = "capture cmd status"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote enable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := "ERROR: Remote 'stable' can't be found or is disabled"
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "enable", "--name", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe remote enable -f json }
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// EXECUTE method to test behavior
	cmdErr := ExecuteRemoteEnableCmd(remoteName, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteEnable)

	if cmdErr != nil {
		t.Errorf("Expected error to be nil, but was NOT nil. Error: %v\n", cmdErr)
	}

	// confirm error messages match
	actualOutputMsg := (*testRemoteEnable).TestRemotesEnable_CmdOutputStatus
	expectedOutputMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualOutputMsg) {
		t.Errorf("Expected output messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutputMsg, actualOutputMsg)
	}

	actualOutputMsg2 := outputForOtherCmd.String()
	if !strings.EqualFold(expectedOutputMsg, actualOutputMsg2) {
		t.Errorf("Expected output messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutputMsg, actualOutputMsg2)
	}

}

/*
Cmd: remote enable
Unit Test - ExecuteRemoteEnableCmd(): confirm error handling when processing
output fails
*/
func TestRemoteEnable_ExecuteRemoteEnableCmd_Error_ProcessOutputFail(t *testing.T) {
	// temporarily replace processRemoteEnableCmdOutput() function pointer with func that returns error
	originalFunc := processRemoteEnableCmdOutput
	defer func() { processRemoteEnableCmdOutput = originalFunc }()
	errMsg := "Failed to process cmd output"
	processRemoteEnableCmdOutput = func(_ string, _ error, _ string) (string, error) { return "", errors.New(errMsg) }

	// SET UP: input args
	remoteName := "stable"
	isInitialize := false
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	testRemoteEnable := CreateDefaultTestRemoteEnable()
	(*testRemoteEnable).TestRemotesEnable_CmdOutputError = "capture error message"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote enable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "enable", "--name", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// EXECUTE method to test behavior
	ExecuteRemoteEnableCmd(remoteName, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteEnable)

	// confirm error match
	actualErrorMsg2 := errorForOtherCmd.String()
	if actualErrorMsg2 != errMsg {
		t.Errorf("Expected output error messages match.\nExpected: %s\nActual: %s\n", errMsg, actualErrorMsg2)
	}

}

/*
Cmd: remote enable
Unit Test - ExecuteRemoteEnableCmd(): confirm test on success
*/
func TestRemoteEnable_ExecuteRemoteEnableCmd_Success(t *testing.T) {
	// SET UP: input args
	remoteName := "stable"
	isInitialize := true
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	testRemoteEnable := CreateDefaultTestRemoteEnable()
	(*testRemoteEnable).TestRemotesEnable_BuildCmdArgsError = "capture args error"
	(*testRemoteEnable).TestRemotesEnable_CmdArgs = "capture args"
	(*testRemoteEnable).TestRemotesEnable_CmdOutputStatus = "capture output"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote enable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "enable", "--name", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// EXECUTE method to test behavior
	ExecuteRemoteEnableCmd(remoteName, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteEnable)

	// confirm args match
	actualArgs := (*testRemoteEnable).TestRemotesEnable_CmdArgs
	expectedArgs := strings.Join([]string{"remote", "enable", "-f", "json", remoteName}, " ")
	if !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, actualArgs)
	}

	// confirm output messages match
	actualOutputMsg := (*testRemoteEnable).TestRemotesEnable_CmdOutputStatus
	expectedOutputMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_SUCCESS_ENABLE_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualOutputMsg) {
		t.Errorf("Expected output messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutputMsg, actualOutputMsg)
	}

	actualOutputMsg2 := outputForOtherCmd.String()
	if !strings.EqualFold(expectedOutputMsg, actualOutputMsg2) {
		t.Errorf("Expected output messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutputMsg, actualOutputMsg2)
	}
}

func TestRemoteEnable_ProcessRemoteEnableOutput_Error_ErrInStatus(t *testing.T) {
	remoteName := "stable"
	actualStatusMsg := fmt.Sprintf("ERROR: Remote '%s' can't be found or is disabled", remoteName)

	actualStatusMsg, statusMsgErr := processRemoteEnableOutput(actualStatusMsg, nil, remoteName)

	// Confirm no error
	if statusMsgErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}

	// Confirm output message match
	expectedOutputMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualStatusMsg) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}

}

func TestRemoteEnable_ProcessRemoteEnableOutput_Error_KnownStatusError(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := ""
	originalError := errors.New(fmt.Sprintf("ERROR: Remote '%s' can't be found or is disabled", remoteName))

	actualStatusMsg, statusMsgErr := processRemoteEnableOutput(originalStatusMsg, originalError, remoteName)

	// Confirm no error
	if statusMsgErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}

	// Confirm output message match
	expectedOutputMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualStatusMsg) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}
}

func TestRemoteEnable_ProcessRemoteEnableOutput_Error_UnknownErrInStatus(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := "ERROR: conan cmd failed. conan executable not found."

	actualStatusMsg, statusMsgErr := processRemoteEnableOutput(originalStatusMsg, nil, remoteName)

	// Confirm no error
	if statusMsgErr == nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}
	if actualStatusMsg != "" {
		t.Errorf("Expected status message to be empty string, but was: %v\n", actualStatusMsg)

	}

	// Confirm output message match
	expectedOutputMsg := originalStatusMsg
	if !strings.EqualFold(expectedOutputMsg, statusMsgErr.Error()) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %v\n",
			expectedOutputMsg, statusMsgErr)
	}
}

func TestRemoteEnable_ProcessRemoteEnableOutput_Error_UnknownStatusError(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := ""
	originalError := errors.New("ERROR: conan cmd failed. conan executable not found.")

	actualStatusMsg, statusMsgErr := processRemoteEnableOutput(originalStatusMsg, originalError, remoteName)

	// Confirm no error
	if statusMsgErr == nil {
		t.Error("Expected error to not be nil")
	}

	// Confirm output message match
	expectedOutputMsg := originalError.Error()
	if !strings.EqualFold(expectedOutputMsg, statusMsgErr.Error()) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}
}

func TestRemoteEnable_ProcessRemoteEnableOutput_Success(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`

	actualStatusMsg, statusMsgErr := processRemoteEnableOutput(originalStatusMsg, nil, remoteName)

	// Confirm no error
	if statusMsgErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}

	// Confirm output message match
	expectedOutputMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_SUCCESS_ENABLE_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualStatusMsg) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}
}

func TestRemoteEnable_ProcessRemoteEnableOutput_UnknownStatus(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled_remote": true
		}
	]`

	actualStatusMsg, statusMsgErr := processRemoteEnableOutput(originalStatusMsg, nil, remoteName)

	// Confirm no error
	if statusMsgErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}

	// Confirm output message match
	expectedOutputMsg := originalStatusMsg
	if !strings.EqualFold(expectedOutputMsg, actualStatusMsg) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}
}

/*
Test TearDown: create and setup resources for tests
*/
func TestRemoteEnable_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}
