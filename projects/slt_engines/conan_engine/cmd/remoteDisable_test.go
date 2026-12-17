/*******************************************************************************
 * @file
 * @brief Tests disabling Conan remotes matching a pattern.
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
func TestRemoteDisable_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
Cmd: remote disable
System Level Test: No arguments. Test using rootCmd.
*/
func TestRemoteDisable_NoArgs(t *testing.T) {
	args := []string{"remote", "disable"}
	expectedOutputStrings := []string{"Error: required flag(s) \"name\" not set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote disable
System Level Test: provide required arguments. Test using rootCmd.

func TestRemoteDisable_RequiredArgs(t *testing.T) {
	args := []string{"remote", "disable", "--name", "zigbee"}
	expectedOutputStrings := []string{"Executing: conan remote disable zigbee"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}*/

/*
Cmd: remote disable
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestRemoteDisable_InvalidFlagArgs(t *testing.T) {
	args := []string{"remote", "disable", "--name", "zigbee", "--format", "json"}
	expectedOutputStrings := []string{"Error: unknown flag: --format", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote disable
System Level Test: provide all valid arguments and flag. Test using rootCmd.
*/
func TestRemoteDisable_AllValidArgs(t *testing.T) {
	testRemoteDisable := CreateDefaultTestRemoteDisable()
	testRemoteDisableSystem = testRemoteDisable
	(*testRemoteDisableSystem).TestRemotesDisable_CmdOutputStatus = "capture status output"
	remoteName := "stable"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote enable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"disabled": true
		}
	]`
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "disable", "--name", remoteName}

	// EXECUTOR #2: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStdout_Logger,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStderr_Logger,
		&RemoteDisableProgressStdoutWriters,
		&RemoteDisableProgressStderrWriters)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	RootSystemLevelTester(args, expectedOutputStrings, t)

	// confirm output messages match
	actualOutputMsg := (*testRemoteDisableSystem).TestRemotesDisable_CmdOutputStatus
	expectedOutputMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_SUCCESS_DISABLE_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualOutputMsg) {
		t.Errorf("Expected output messages do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedOutputMsg, actualOutputMsg)
	}
}

// ===================== UNIT TESTS =======================

/*
Unit Test - BuildConanRemoteDisableCmd(): error due to no remote name
*/
func TestRemoteDisable_BuildConanRemoteDisableCmd_Error_NoRemoteName(t *testing.T) {

	//check error when required argument has no value
	remoteName = ""
	var testCmdBldr []string
	err := BuildConanRemoteDisableCmd(&testCmdBldr, remoteName)

	if err == nil {
		t.Errorf("Expected error, but error was nil.")
	}

	expectedErrMsg := REMOTE_DISABLE_MSG_MISSING_NAME_ERR
	if !strings.EqualFold(expectedErrMsg, err.Error()) {
		t.Errorf("Expected error message to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, err.Error())
	}

}

/*
Unit Test - BuildConanRemoteDisableCmd(): error due to no remote name
*/
func TestRemoteDisable_BuildConanRemoteDisableCmd_Success_RemoteName(t *testing.T) {

	//check error when required argument has no value
	remoteName = "stable"
	var testCmdBldr []string
	err := BuildConanRemoteDisableCmd(&testCmdBldr, remoteName)

	if err != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", err)
	}

	expectedArgs := strings.Join([]string{"remote", "disable", "-f", "json", remoteName}, " ")
	actualArgs := strings.Join(testCmdBldr, " ")

	if err != nil && !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args to match.\nExpected: '%s'\nActual: '%s'\n", expectedArgs, actualArgs)
	}

}

/*
Cmd: remote disable
Unit Test - ExecuteRemoteDisableCmd(): confirm test on success
*/
func TestRemoteDisable_ExecuteRemoteDisableCmd_Error_BuildCmdErr(t *testing.T) {
	// SET UP: input args
	remoteName := ""
	isInitialize := true
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	testRemoteDisable := CreateDefaultTestRemoteDisable()
	(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = "capture args error"

	// EXECUTE method to test behavior
	cmdErr := ExecuteRemoteDisableCmd(remoteName, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteDisable)

	if cmdErr == nil {
		t.Errorf("Expected error to not be nil, but was nil.")
	}

	// confirm error messages match
	actualErrMsg := cmdErr.Error()
	expectedErrMsg := REMOTE_DISABLE_MSG_MISSING_NAME_ERR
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
Cmd: remote disable
Unit Test - ExecuteRemoteDisableCmd(): confirm test on success
*/
func TestRemoteDisable_ExecuteRemoteDisableCmd_Error_RemoteNotFound(t *testing.T) {
	// SET UP: input args
	remoteName := "stable"
	isInitialize := true
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	testRemoteDisable := CreateDefaultTestRemoteDisable()
	(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = "capture args error"
	(*testRemoteDisable).TestRemotesDisable_CmdOutputStatus = "capture status output"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote disable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := "ERROR: Remote 'stable' can't be found or is disabled"
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "disable", "--name", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe remote disable -f json <remoteName>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStdout_Logger,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStderr_Logger,
		&RemoteDisableProgressStdoutWriters,
		&RemoteDisableProgressStderrWriters)

	// EXECUTE method to test behavior
	cmdErr := ExecuteRemoteDisableCmd(remoteName, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteDisable)

	if cmdErr != nil {
		t.Errorf("Expected error to be nil, but was NOT nil. Error: %v\n", cmdErr)
	}

	// confirm error messages match
	actualOutputMsg := (*testRemoteDisable).TestRemotesDisable_CmdOutputStatus
	expectedOutputMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName)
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
Cmd: remote disable
Unit Test - ExecuteRemoteDisableCmd(): confirm test on success
*/
func TestRemoteDisable_ExecuteRemoteDisableCmd_Success(t *testing.T) {
	// SET UP: input args
	remoteName := "stable"
	isInitialize := true
	isSuppressOutput := false
	outputForOtherCmd := strings.Builder{}
	errorForOtherCmd := strings.Builder{}

	testRemoteDisable := CreateDefaultTestRemoteDisable()
	(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = "capture args error"
	(*testRemoteDisable).TestRemotesDisable_CmdArgs = "capture args"
	(*testRemoteDisable).TestRemotesDisable_CmdOutputStatus = "capture output"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote disable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"disabled": true
		}
	]`
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "disable", "--name", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe remote disable -f json <remoteName>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStdout_Logger,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStderr_Logger,
		&RemoteDisableProgressStdoutWriters,
		&RemoteDisableProgressStderrWriters)

	// EXECUTE method to test behavior
	ExecuteRemoteDisableCmd(remoteName, isInitialize, isSuppressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteDisable)

	// confirm args match
	actualArgs := (*testRemoteDisable).TestRemotesDisable_CmdArgs
	expectedArgs := strings.Join([]string{"remote", "disable", "-f", "json", remoteName}, " ")
	if !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args do not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedArgs, actualArgs)
	}

	// confirm output messages match
	actualOutputMsg := (*testRemoteDisable).TestRemotesDisable_CmdOutputStatus
	expectedOutputMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_SUCCESS_DISABLE_TMPL, remoteName)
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

func TestRemoteDisable_ProcessRemoteDisableOutput_Error_ErrInStatus(t *testing.T) {
	remoteName := "stable"
	actualStatusMsg := fmt.Sprintf("ERROR: Remote '%s' can't be found or is disabled", remoteName)

	actualStatusMsg, statusMsgErr := processRemoteDisableOutput(actualStatusMsg, nil, remoteName)

	// Confirm no error
	if statusMsgErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}

	// Confirm output message match
	expectedOutputMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualStatusMsg) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}

}

func TestRemoteDisable_ProcessRemoteDisableOutput_Error_KnownStatusError(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := ""
	originalError := errors.New(fmt.Sprintf("ERROR: Remote '%s' can't be found or is disabled", remoteName))

	actualStatusMsg, statusMsgErr := processRemoteDisableOutput(originalStatusMsg, originalError, remoteName)

	// Confirm no error
	if statusMsgErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}

	// Confirm output message match
	expectedOutputMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualStatusMsg) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}
}

func TestRemoteDisable_ProcessRemoteDisableOutput_Error_UnknownErrInStatus(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := "ERROR: conan cmd failed. conan executable not found."

	_, statusMsgErr := processRemoteDisableOutput(originalStatusMsg, nil, remoteName)

	// Confirm no error
	if statusMsgErr == nil {
		t.Error("Expected error to not be nil")
	}

	// Confirm output message match
	expectedOutputMsg := originalStatusMsg
	if !strings.EqualFold(expectedOutputMsg, statusMsgErr.Error()) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, statusMsgErr.Error())
	}
}

func TestRemoteDisable_ProcessRemoteDisableOutput_Error_UnknownStatusError(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := ""
	originalError := errors.New("ERROR: conan cmd failed. conan executable not found.")

	_, statusMsgErr := processRemoteDisableOutput(originalStatusMsg, originalError, remoteName)

	// Confirm no error
	if statusMsgErr == nil {
		t.Error("Expected error to not be nil")
	}

	// Confirm output message match
	expectedOutputMsg := originalError.Error()
	if !strings.EqualFold(expectedOutputMsg, statusMsgErr.Error()) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, statusMsgErr.Error())
	}
}

func TestRemoteDisable_ProcessRemoteDisableOutput_Success(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"disabled": true
		}
	]`

	actualStatusMsg, statusMsgErr := processRemoteDisableOutput(originalStatusMsg, nil, remoteName)

	// Confirm no error
	if statusMsgErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", statusMsgErr)
	}

	// Confirm output message match
	expectedOutputMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_SUCCESS_DISABLE_TMPL, remoteName)
	if !strings.EqualFold(expectedOutputMsg, actualStatusMsg) {
		t.Errorf("Expected output message to match.\nExpected: %s\nActual: %s\n",
			expectedOutputMsg, actualStatusMsg)
	}
}

func TestRemoteDisable_ProcessRemoteDisableOutput_UnknownStatus(t *testing.T) {
	remoteName := "stable"
	originalStatusMsg := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled_remote": true
		}
	]`

	actualStatusMsg, statusMsgErr := processRemoteDisableOutput(originalStatusMsg, nil, remoteName)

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
func TestRemoteDisable_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}
