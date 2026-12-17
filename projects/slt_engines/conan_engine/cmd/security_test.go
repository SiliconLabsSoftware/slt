/*******************************************************************************
 * @file
 * @brief Tests checks on environment variables and transport security for Conan remotes.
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
	"os"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestSecurity_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

func TestSecurity_SecurityCheckNoArgs_Success_AllSecure(t *testing.T) {

	securityErrors := SecurityCheckWithDefaults()

	if len(*securityErrors) > 0 {
		t.Errorf("Expected zero security errors. Errors Found:\n %v\n", *securityErrors)
	}

}

func TestSecurity_SecurityCheck_Success_AllowInsecure(t *testing.T) {
	// capture original conan remotes
	//conanRemotesOriginal := *TestSecurity_ConanRemotes

	// create conan remotes that have HTTP url or verifySsl=false
	remotesJsonArray := ExtractRemotesJsonArrayStr(GetInsecureRemotesJsonContents())
	conanRemotes, conanRemotesErr := ParseRemotesJson(remotesJsonArray)

	// check for errors creating remotes
	if conanRemotesErr != nil {
		t.Errorf("Unexpected failure creating insecure conan remotes. Error: %v\n", conanRemotesErr)
	}

	// set up inputs
	// isAllowInsecureRemotes=true should allow remotes with HTTP or verifySsl=false
	TestSecurity_ConanRemotes = conanRemotes
	TestSecurity_Insecure_RemotesSkipped = false
	isAllowInsecureRemotes := true
	externalRemotes := []string{}

	// execute method to test behavior
	securityErrors := SecurityCheck(&externalRemotes, isAllowInsecureRemotes)

	// confirm no errors
	if len(*securityErrors) > 0 {
		t.Errorf("Expected zero security errors. Errors Found:\n %v\n", *securityErrors)
	}

	if !TestSecurity_Insecure_RemotesSkipped {
		t.Error("Expected 'remotes skipped' flag=true, but was false")
	}

	// reset global var for tests
	TestSecurity_Insecure_RemotesSkipped = false
	TestSecurity_ConanRemotes = nil
}

func TestSecurity_SecurityCheck_Success_SecureExternalRemotes(t *testing.T) {
	// set up inputs
	// isAllowInsecureRemotes=true should allow remotes with HTTP or verifySsl=false
	TestSecurity_Insecure_RemotesSkipped = false
	isAllowInsecureRemotes := false
	externalRemotes := []string{"https://silabs.com/conan/prod", "https://silabs.com/conan/dev"}

	// execute method to test behavior
	securityErrors := SecurityCheck(&externalRemotes, isAllowInsecureRemotes)

	// confirm no errors
	if len(*securityErrors) > 0 {
		t.Errorf("Expected zero security errors. Errors Found:\n %v\n", *securityErrors)
	}

	if TestSecurity_Insecure_RemotesSkipped {
		t.Error("Expected 'remotes skipped' flag=false, but was true")
	}

	// reset global var for tests
	TestSecurity_Insecure_RemotesSkipped = false

}

func TestSecurity_SecurityCheck_Error_InsecureExternalRemotes(t *testing.T) {
	// set up inputs
	// isAllowInsecureRemotes=true should allow remotes with HTTP or verifySsl=false
	TestSecurity_Insecure_RemotesSkipped = false
	isAllowInsecureRemotes := false
	externalRemotes := []string{"http://silabs.com/conan/prod", "http://silabs.com/conan/dev"}

	// execute method to test behavior
	securityErrors := SecurityCheck(&externalRemotes, isAllowInsecureRemotes)

	// confirm no errors
	if len(*securityErrors) != 2 {
		t.Errorf("Expected two security errors. Errors Found:\n %v\n", *securityErrors)
	}

	// TODO check each error
	for index, anErr := range *securityErrors {
		if !strings.Contains(anErr.Error(), ERR_MSG_CONAN_REMOTES_INSECURE) &&
			!strings.Contains(anErr.Error(), externalRemotes[index]) {
			t.Errorf("Expected error message to match. Error: %v\n", anErr)
		}
	}

	if TestSecurity_Insecure_RemotesSkipped {
		t.Error("Expected 'remotes skipped' flag=false, but was true")
	}

	// reset global var for tests
	TestSecurity_Insecure_RemotesSkipped = false
	TestSecurity_ConanRemotes = nil

}

func TestSecurity_SecurityCheck_Error_InsecureRemotes(t *testing.T) {
	readRemotesJsonFnOriginal := readRemotesJsonFn
	defer func() {
		readRemotesJsonFn = readRemotesJsonFnOriginal
	}()

	// capture original conan remotes
	//conanRemotesOriginal := *TestSecurity_ConanRemotes

	// create conan remotes that have
	// 1) remote 'development' has verifySsl=false 2) remote 'testing' has HTTP url
	remotesJsonArray := ExtractRemotesJsonArrayStr(GetInsecureRemotesJsonContents())
	conanRemotes, conanRemotesErr := ParseRemotesJson(remotesJsonArray)
	readRemotesJsonFn = func() (*ConanRemoteJson, error) {
		return conanRemotes, nil
	}

	// check for errors creating remotes
	if conanRemotesErr != nil {
		t.Errorf("Unexpected failure creating insecure conan remotes. Error: %v\n", conanRemotesErr)
	}

	// set up inputs: do not allow remotes with HTTP or verifySsl=false
	TestSecurity_ConanRemotes = conanRemotes
	TestSecurity_Insecure_RemotesSkipped = false
	isAllowInsecureRemotes := false
	externalRemotes := []string{}

	// execute method to test behavior
	securityErrors := SecurityCheck(&externalRemotes, isAllowInsecureRemotes)

	// confirm error count
	if len(*securityErrors) != 2 {
		t.Errorf("Expected two security errors. Errors Found:\n %v\n", *securityErrors)
	}

	// confirm security error 1
	secError1 := (*securityErrors)[0]
	if !strings.Contains(secError1.Error(), ERR_MSG_CONAN_REMOTES_VERIFYSSL_FALSE) &&
		!strings.Contains(secError1.Error(), (*TestSecurity_ConanRemotes)[1].Name) {
		t.Errorf("Expected security to have matching values.\nExpected: %v\nActual: %v\n",
			(*TestSecurity_ConanRemotes)[1], secError1)
	}

	// confirm security error 2
	secError2 := (*securityErrors)[1]
	if !strings.Contains(secError2.Error(), ERR_MSG_CONAN_REMOTES_VERIFYSSL_FALSE) &&
		!strings.Contains(secError2.Error(), (*TestSecurity_ConanRemotes)[2].Name) {
		t.Errorf("Expected security to have matching values.\nExpected: %v\nActual: %v\n",
			(*TestSecurity_ConanRemotes)[2], secError2)
	}

	// reset global var for tests
	TestSecurity_Insecure_RemotesSkipped = false
	TestSecurity_ConanRemotes = nil

}

func TestSecurity_SecurityCheck_Error_EnvVar_ResolvePathError(t *testing.T) {
	// create temp dir for test
	conanDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, conanDir)

	// set up resolve path error to inject into method for test
	expectedErrMsg := "Failed to resolve absolute path"
	TestSecurity_EnvVar_ResolvePath_Err = errors.New(expectedErrMsg)

	// test method behavior and confirm error returned
	verify_Invalid_EnvVar_Path(t, ERR_MSG_CONAN_ENV_VAR_RESOLVE_PATH)

}

func TestSecurity_SecurityCheck_Error_EnvVar_AccessPathError(t *testing.T) {

	// set up path to non-existent directory for test
	conanDir := slttestlib.TempDir(t)

	var sb strings.Builder
	sb.WriteString(conanDir)
	sb.WriteString(string(os.PathSeparator))
	sb.WriteString("resources")
	sb.WriteString(string(os.PathSeparator))
	sb.WriteString("..")
	sb.WriteString(string(os.PathSeparator))
	sb.WriteString("resources")
	sb.WriteString(string(os.PathSeparator))
	sb.WriteString(".")
	nonExistPath := sb.String()

	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, nonExistPath)

	// set up access path error to inject into method for test
	TestSecurity_EnvVar_AccessPath_Err = os.ErrPermission

	verify_Invalid_EnvVar_Path(t, ERR_MSG_CONAN_ENV_VAR_VALID_PATH)

}

func TestSecurity_SecurityCheck_Error_EnvVar_NotDirError(t *testing.T) {

	// set up path to fake conan executable for test
	conanDir := slttestlib.TempDir(t)

	// create fake application executable
	appExePath := CreateFakeConanExeFile(conanDir, t)

	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, appExePath)

	verify_Invalid_EnvVar_Path(t, ERR_MSG_CONAN_ENV_VAR_PATH_NOT_DIR)

}

func TestSecurity_ReportSecurityErrors(t *testing.T) {

	// 1) ENV VAR: set up access path error to inject into method for test
	TestSecurity_EnvVar_AccessPath_Err = os.ErrPermission
	conanDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, conanDir)

	// 2) EXTERNAL REMOTE: set remote that uses insecure HTTP connection
	externalRemotes := []string{"http://silabs.com/conan/prod"}

	// 3) execute SecurityChec() to collect security errors
	isAllowInsecureRemotes := false
	securityErrors := SecurityCheck(&externalRemotes, isAllowInsecureRemotes)

	if len(*securityErrors) < 3 {
		t.Errorf("Expected at least 3 errors found. Errors:\n%v\n", securityErrors)
	}

	// 4) execute method to test behavior
	TestSecurity_ReportErr_Msg = "capture reported error msg"
	ReportSecurityErrors(securityErrors)

	// 5) confirm error message has expected errors reported
	expectedErrMsgs := []string{ERR_MSG_CONAN_ENV_VAR_VALID_PATH,
		ERR_MSG_CONAN_REMOTES_INSECURE}

	for _, expectedErrMsg := range expectedErrMsgs {
		if !strings.Contains(TestSecurity_ReportErr_Msg, expectedErrMsg) {
			t.Errorf("Error message did NOT contain error.\nExpected Error: %s\nError Message: %s\n",
				expectedErrMsg, TestSecurity_ReportErr_Msg)
		}
	}

	// 6) reset global var and env var
	TestSecurity_ReportErr_Msg = ""
	TestSecurity_EnvVar_ResolvePath_Err = nil
	TestSecurity_EnvVar_AccessPath_Err = nil
	os.Unsetenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)
}

func TestSecurity_ReportSecurityErrors_RemotesInRemotesJson(t *testing.T) {
	// 1) set up access path error to inject into method for test
	conanDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, conanDir)

	// 2) CONAN REMOTES: create conan remotes that have HTTP url or verifySsl=false
	remotesJsonArray := ExtractRemotesJsonArrayStr(GetInsecureRemotesJsonContents())
	conanRemotes, conanRemotesErr := ParseRemotesJson(remotesJsonArray)
	readRemotesJsonOriginal := readRemotesJsonFn
	defer func() {
		readRemotesJsonFn = readRemotesJsonOriginal
	}()
	readRemotesJsonFn = func() (*ConanRemoteJson, error) {
		return conanRemotes, nil
	}

	if conanRemotesErr != nil {
		t.Errorf("Unexpected failure creating insecure conan remotes. Error: %v\n", conanRemotesErr)
	}

	TestSecurity_ConanRemotes = conanRemotes

	// 3) execute SecurityChec() to collect security errors
	isAllowInsecureRemotes := false
	securityErrors := SecurityCheck(nil, isAllowInsecureRemotes)

	if len(*securityErrors) < 2 {
		t.Errorf("Expected at least 2 errors found. Errors:\n%v\n", securityErrors)
	}

	// 4) execute method to test behavior
	TestSecurity_ReportErr_Msg = "capture reported error msg"
	ReportSecurityErrors(securityErrors)

	// 5) confirm error message has expected errors reported
	expectedErrMsgs := []string{ERR_MSG_CONAN_REMOTES_VERIFYSSL_FALSE,
		ERR_MSG_CONAN_REMOTES_INSECURE}

	for _, expectedErrMsg := range expectedErrMsgs {
		if !strings.Contains(TestSecurity_ReportErr_Msg, expectedErrMsg) {
			t.Errorf("Error message did NOT contain error.\nExpected Error: %s\nError Message: %s\n",
				expectedErrMsg, TestSecurity_ReportErr_Msg)
		}
	}

	// 6) reset global var and env var
	TestSecurity_ReportErr_Msg = ""
	TestSecurity_EnvVar_ResolvePath_Err = nil
	TestSecurity_EnvVar_AccessPath_Err = nil
	os.Unsetenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)
}

/*
Test TearDown: create and setup resources for tests
*/
func TestSecurity_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ================= HELPER METHODS =================

func verify_Invalid_EnvVar_Path(t *testing.T, expectedErrorMsg string) {

	isAllowInsecureRemotes := false
	externalRemotes := []string{}

	// execute method to test behavior
	securityErrors := SecurityCheck(&externalRemotes, isAllowInsecureRemotes)

	// confirm error count
	if len(*securityErrors) == 0 {
		t.Error("Expected at least one security error, but found zero errors.")
	}

	// confirm security error for environment variable
	errorFound := false
	for _, secError := range *securityErrors {
		// find error for env var
		if strings.Contains(secError.Error(), ENV_VAR_CONAN_ENGINE_CFG_RESOURCES) {
			errorFound = true
			// confirm error message matches
			if !strings.Contains(secError.Error(), expectedErrorMsg) {
				t.Errorf("Expected security error to have matching values.\nExpected Error: %v\nActual Error: %v\n",
					expectedErrorMsg, secError)
			}
			break
		}
	}

	if !errorFound {
		t.Errorf("Failed to find error.\nEnv Var Name: %s / Expected Error Msg: %v\n",
			ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, expectedErrorMsg)
	}

	TestSecurity_EnvVar_ResolvePath_Err = nil
	TestSecurity_EnvVar_AccessPath_Err = nil
	os.Unsetenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

}
