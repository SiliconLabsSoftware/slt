/*******************************************************************************
 * @file
 * @brief Tests updates to the configuration of an existing Conan remote.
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
func TestRemoteUpdate_Test_Setup(t *testing.T) {

	Setup_Tests(t)
}

// ===================== SYSTEM LEVEL TESTS =======================

/*
Cmd: remote update
System Level Test: No arguments. Test using rootCmd.
*/
func TestRemoteUpdate_NoArgs(t *testing.T) {
	args := []string{"remote", "update"}
	expectedOutputStrings := []string{"Error: required flag(s) \"name\", \"url\" not set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote update
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestRemoteUpdate_RequiredArgs(t *testing.T) {
	args := []string{"remote", "update", "--name", "zigbee", "--url", "https://www.silabs.com/sdks/conan/zigbee"}
	// Flow of Execution:
	//  1) list cmd using local cache
	//  2) list cmd using all conan remotes

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote update --url <url> <name>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe remote update -f json * *}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		nil,
		nil,
		nil,
		nil)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote update
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestRemoteUpdate_InvalidFlagArgs(t *testing.T) {
	args := []string{"remote", "update", "--name", "zigbee", "--urls", "https://www.silabs.com/sdks/conan/zigbee"}
	expectedOutputStrings := []string{"Error: unknown flag: --urls", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote update

NB: This only happens during test runs. When using --insecure xor --secure,
the tests always fails with error returned by TestRemoteUpdateMutallyExclusiveFlagArgs(t *testing.T).
This seems to be a bug with the Cobra-CLI framework. For the time being, this test will EXCLUDE those flags.

System Level Test: provide all valid arguments and flag. Test using rootCmd.
*/
func TestRemoteUpdate_AllValidArgs(t *testing.T) {
	args := []string{"remote", "update", "--name", "zigbee", "--url", "https://www.silabs.com/sdk/conan/zigbee", "--insecure"}

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote update --url <url> <name>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe list --format json --remote * *}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		nil,
		nil,
		nil,
		nil)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Cmd: remote update
System Level Test: use two mutally exclusive flags (insecure & secure). Test using rootCmd.
*/
func TestRemoteUpdate_MutallyExclusiveFlagArgs(t *testing.T) {
	args := []string{"remote", "update", "--name", "zigbee", "--insecure", "--secure"}
	expectedOutputStrings := []string{"Error: if any flags in the group [secure insecure] are set none of the others can be; [insecure secure] were all set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

// ===================== UNIT TESTS =======================

/*
Unit Test - ExecuteRemoteUpdateCmd(): confirm error when remoteName is missing
*/
func TestRemoteUpdate_ExecuteRemoteUpdateCmd_Error_InvalidInput(t *testing.T) {

	//check error when required argument has no value
	remoteName := ""
	remoteUrl := ""
	remoteSecure := true
	remoteInsecure := false
	var testRemoteUpdate TestRemoteUpdate
	var updateStatusMsg strings.Builder
	var updateStatusErr strings.Builder
	isSuppressOutput := false
	isInitialize := false

	// Confirm error is set
	err := ExecuteRemoteUpdateCmd(remoteName, remoteUrl, remoteSecure, remoteInsecure, isInitialize, isSuppressOutput,
		&updateStatusMsg, &updateStatusErr, &testRemoteUpdate)
	if err == nil {
		t.Errorf("Expected error when 'remote' is empty string, but error was nil.")
	}

	// Confirm correct error message
	expectedErrMsg := fmt.Sprintf(ERR_MSG_REMOTE_UPDATE_MISSING_ARG_VALUE, "name")
	if err != nil && !strings.EqualFold(expectedErrMsg, err.Error()) {
		t.Errorf("Expected error message to match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}
}

/*
Unit Test - ExecuteRemoteUpdateCmd(): confirm error when remoteName is missing
*/
func TestRemoteUpdate_ExecuteRemoteUpdateCmd_Error_ProcessOutputFail(t *testing.T) {
	// temporarily replace processRemoteUpdateCmdOutput() function pointer with func that returns error
	originalFunc := processRemoteUpdateCmdOutput
	defer func() { processRemoteUpdateCmdOutput = originalFunc }()
	errMsg := "Failed to process cmd output"
	processRemoteUpdateCmdOutput = func(_ string, _ error, _ string, _ string, _ bool, _ bool) (string, error) {
		return "", errors.New(errMsg)
	}

	args := []string{"remote", "update", "--name", "zigbee", "--url", "https://www.silabs.com/sdks/conan/zigbee"}
	// Flow of Execution:
	//  1) list cmd using local cache
	//  2) list cmd using all conan remotes

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote update --url <url> --name <name>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe remote update -f json <name> <url>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		nil,
		nil,
		nil,
		nil)

	//check error when required argument has no value
	remoteName := "production"
	remoteUrl := "https://conan.silabs.net/production"
	remoteSecure := true
	remoteInsecure := false
	var testRemoteUpdate TestRemoteUpdate
	var updateStatusMsg strings.Builder
	var updateStatusErr strings.Builder
	isSuppressOutput := false
	isInitialize := false

	// Confirm error is set
	err := ExecuteRemoteUpdateCmd(remoteName, remoteUrl, remoteSecure, remoteInsecure, isInitialize, isSuppressOutput,
		&updateStatusMsg, &updateStatusErr, &testRemoteUpdate)

	if err != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", err)
	}

	// Confirm correct error message
	actualErrorMsg2 := updateStatusErr.String()
	if actualErrorMsg2 != errMsg {
		t.Errorf("Expected output error messages match.\nExpected: %s\nActual: %s\n", errMsg, actualErrorMsg2)
	}

}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm error when remoteName is missing
*/
func TestRemoteUpdate_BuildConanRemoteUpdateCmd_Error_NoRemoteName(t *testing.T) {

	//check error when required argument has no value
	remoteName := ""
	remoteUrl := ""
	remoteSecure := true
	remoteInsecure := false
	var testCmdBldr []string

	// Confirm error is set
	err := BuildConanRemoteUpdateCmd(&testCmdBldr, remoteName, remoteUrl, remoteSecure, remoteInsecure)
	if err == nil {
		t.Errorf("Expected error when 'remote' is empty string, but error was nil.")
	}

	// Confirm correct error message
	expectedErrMsg := fmt.Sprintf(ERR_MSG_REMOTE_UPDATE_MISSING_ARG_VALUE, "name")
	if err != nil && !strings.EqualFold(expectedErrMsg, err.Error()) {
		t.Errorf("Expected error message to match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm error when remoteUrl is missing
*/
func TestRemoteUpdate_BuildConanRemoteUpdateCmd_Error_NoRemoteUrl(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := ""
	remoteSecure := true
	remoteInsecure := false
	var testCmdBldr []string
	//var testArgs []string
	err := BuildConanRemoteUpdateCmd(&testCmdBldr, remoteName, remoteUrl, remoteSecure, remoteInsecure)

	// Confirm error is set
	if err == nil {
		t.Errorf("Expected error when 'url' is not set, but error was nil.")
	}

	// Confirm correct error message
	expectedErrMsg := fmt.Sprintf(ERR_MSG_REMOTE_UPDATE_MISSING_ARG_VALUE, "url")
	if err != nil && !strings.EqualFold(expectedErrMsg, err.Error()) {
		t.Errorf("Expected error message to match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm success when required values provided
*/
func TestRemoteUpdate_BuildConanRemoteUpdateCmd_Success_UpdateSecureRemote(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteSecure := true
	remoteInsecure := false
	var testCmdBldr []string
	//var testArgs []string
	err := BuildConanRemoteUpdateCmd(&testCmdBldr, remoteName, remoteUrl, remoteSecure, remoteInsecure)
	if err != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", err)
	}

	expectedArgs := strings.Join([]string{"remote", "update", "--url", remoteUrl, "--secure", remoteName}, " ")
	actualArgs := strings.Join(testCmdBldr, " ")
	if err != nil && !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args to match.\nExpected: '%s'\nActual: '%s'\n", expectedArgs, actualArgs)
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm success when required values provided
*/
func TestRemoteUpdate_BuildConanRemoteUpdateCmd_Success_UpdateInsecureRemote(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteSecure := false
	remoteInsecure := true
	var testCmdBldr []string
	//var testArgs []string
	err := BuildConanRemoteUpdateCmd(&testCmdBldr, remoteName, remoteUrl, remoteSecure, remoteInsecure)
	if err != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", err)
	}

	expectedArgs := strings.Join([]string{"remote", "update", "--url", remoteUrl, "--insecure", remoteName}, " ")
	actualArgs := strings.Join(testCmdBldr, " ")
	if err != nil && !strings.EqualFold(expectedArgs, actualArgs) {
		t.Errorf("Expected args to match.\nExpected: '%s'\nActual: '%s'\n", expectedArgs, actualArgs)
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm success when required values provided
*/
func TestRemoteUpdate_ProcessRemoteUpdateOutput_Error_ErrorInStatusMsg(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteSecure := true
	remoteInsecure := false
	originalUpdateStatus := "ERROR: Remote 'stable' doesn't exist"
	//updateStatusErr
	//var testArgs []string

	actualStatus, actualStatusErr := processRemoteUpdateOutput(originalUpdateStatus,
		nil, remoteName, remoteUrl, remoteSecure, remoteInsecure)

	if actualStatusErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", actualStatusErr)
	}

	expectedStatus := fmt.Sprintf(REMOTE_UPDATE_MSG_DOES_NOT_EXIST_TMPL, remoteName, remoteName, remoteUrl)
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected status messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedStatus, actualStatus)
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm error status
*/
func TestRemoteUpdate_ProcessRemoteUpdateOutput_Error_StatusError(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteSecure := true
	remoteInsecure := false
	originalUpdateStatus := ""
	updateStatusErr := errors.New("ERROR: Remote 'stable' doesn't exist")
	//var testArgs []string

	actualStatus, actualStatusErr := processRemoteUpdateOutput(originalUpdateStatus,
		updateStatusErr, remoteName, remoteUrl, remoteSecure, remoteInsecure)

	if actualStatusErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", actualStatusErr)
	}

	expectedStatus := fmt.Sprintf(REMOTE_UPDATE_MSG_DOES_NOT_EXIST_TMPL, remoteName, remoteName, remoteUrl)
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected status messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedStatus, actualStatus)
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm error returned for unexpected error
*/
func TestRemoteUpdate_ProcessRemoteUpdateOutput_Error_UnexpectedError(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteSecure := true
	remoteInsecure := false
	originalUpdateStatus := ""
	unknownErrorMsg := "Failed to update remote 'stable'. It could not be found."
	updateStatusErr := errors.New(unknownErrorMsg)
	//var testArgs []string

	actualStatus, actualStatusErr := processRemoteUpdateOutput(originalUpdateStatus,
		updateStatusErr, remoteName, remoteUrl, remoteSecure, remoteInsecure)

	if actualStatusErr == nil {
		t.Errorf("Expected error to NOT be nil, but was nil. Error: %v\n", actualStatusErr)
	}

	if actualStatus != "" {
		t.Errorf("Expected status to be empty string, but was not empty. Error: %v\n", actualStatus)
	}

	expectedStatus := unknownErrorMsg
	if !strings.EqualFold(expectedStatus, actualStatusErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%v'\n",
			expectedStatus, actualStatusErr)
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm error  returned for unknown status with error keyword
*/
func TestRemoteUpdate_ProcessRemoteUpdateOutput_Error_UnknownErrorStatus(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteSecure := true
	remoteInsecure := false
	originalUpdateStatus := "Error: Failed to update remote 'stable'. It could not be found."

	//var testArgs []string

	actualStatus, actualStatusErr := processRemoteUpdateOutput(originalUpdateStatus,
		nil, remoteName, remoteUrl, remoteSecure, remoteInsecure)

	if actualStatusErr == nil {
		t.Errorf("Expected error to NOT be nil, but was nil. Error: %v\n", actualStatusErr)
	}

	if actualStatus != "" {
		t.Errorf("Expected status to be empty string, but was not empty. Error: %v\n", actualStatus)
	}

	expectedStatus := originalUpdateStatus
	if !strings.EqualFold(expectedStatus, actualStatusErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%v'\n",
			expectedStatus, actualStatusErr)
	}
}

/*
Unit Test - BuildConanRemoteUpdateCmd(): confirm error  returned for unknown status with error keyword
*/
func TestRemoteUpdate_ProcessRemoteUpdateOutput_Success(t *testing.T) {

	//check error when required argument has no value
	remoteName := "stable"
	remoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	remoteSecure := true
	remoteInsecure := false
	originalUpdateStatus := ""

	//var testArgs []string

	actualStatus, actualStatusErr := processRemoteUpdateOutput(originalUpdateStatus,
		nil, remoteName, remoteUrl, remoteSecure, remoteInsecure)

	if actualStatusErr != nil {
		t.Errorf("Expected error to be nil, but was not nil. Error: %v\n", actualStatusErr)
	}

	expectedStatus := fmt.Sprintf(REMOTE_UPDATE_MSG_SUCCESS_ADD_TMPL, remoteName, remoteUrl, remoteSecure, remoteInsecure)
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%v'\n",
			expectedStatus, actualStatus)
	}
}

/*
Test TearDown: create and setup resources for tests
*/
func TestRemoteUpdate_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ===================== HELPER METHODS =======================
