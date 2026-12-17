/*******************************************************************************
 * @file
 * @brief Tests translation of Conan binary, package, and certificate errors.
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
	"fmt"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestErrorHandler_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

// ------------------------ MISSING PREBUILT PACKAGE ------------------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleMissingPrebuiltPackage_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleMissingPrebuiltPackage(originalErrorMsg, ERR_MISSING_PREBUILT_PKG_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with error, but not matching error
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleMissingPrebuiltPackage(originalErrorMsg, ERR_MISSING_PREBUILT_PKG_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleMissingPrebuiltPackage_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_MissingPrebuiltPackage_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleMissingPrebuiltPackage(originalErrorMsg, ERR_MISSING_PREBUILT_PKG_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_MissingPrebuiltPackage_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_MissingPrebuiltPackage_OrigErrMsg() string {
	return `ERROR: Missing binary: slc_component_expander/1.0.2@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709

	slc_component_expander/1.0.2@silabs: WARN: Can't find a 'slc_component_expander/1.0.2@silabs' package binary 'da39a3ee5e6b4b0d3255bfef95601890afd80709' for the configuration:

	ERROR: Missing prebuilt package for 'slc_component_expander/1.0.2@silabs'. You can try:
	- List all available packages using 'conan list slc_component_expander/1.0.2@silabs:* -r=remote'
	- Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
	- Try to build locally from sources using the '--build=slc_component_expander/1.0.2@silabs' argument
	 More Info at 'https://docs.conan.io/2/knowledge/faq.html#error-missing-prebuilt-package'	`
}

func GetTest_ErrHandler_MissingPrebuiltPackage_NewErrMsg() string {

	pkgsListArr := []string{"slc_component_expander/1.0.2@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709"}
	pkgIdsList := createPkgIdList(&pkgsListArr, ERROR_PKG_ID_LIST_PREFIX)

	return strings.Replace(
		strings.Replace(ERR_MISSING_PREBUILT_PKG_MSG_TEMPLATE,
			ERR_HANDLER_PKGS_LIST_VAR, pkgIdsList, 1),
		ERR_HANDLER_LOG_PATH_VAR, GetConanLogFilePath(), 1)
}

// ------------------------ MISSING BINARY ------------------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleMissingBinary_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleMissingBinary(originalErrorMsg, ERR_MISSING_BINARY_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleMissingBinary(originalErrorMsg, ERR_MISSING_BINARY_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleMissingBinary_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_MissingBinary_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleMissingBinary(originalErrorMsg, ERR_MISSING_BINARY_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_MissingBinary_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_MissingBinary_OrigErrMsg() string {
	return `Error:
	could not compute dependencies: conan engine dependencies
	details: ERROR: Missing binary: bluetooth_le_controller/0.0.2-0.dev@silabs:fed46c0a2cb411f6c8e2002e00ace3d808cda79b
	ERROR: Missing binary: bluetooth_le_host/0.0.2-0.dev@silabs:9045ca3d8dbb417cbbeae165342c99e8538b5100
	bluetooth_le_controller/0.0.2-0.dev@silabs: WARN: Can't find a 'bluetooth_le_controller/0.0.2-0.dev@silabs' package binary 'fed46c0a2cb411f6c8e2002e00ace3d808cda79b' for the configuration:
	`
}

func GetTest_ErrHandler_MissingBinary_NewErrMsg() string {

	pkgsListArr := []string{"bluetooth_le_controller/0.0.2-0.dev@silabs:fed46c0a2cb411f6c8e2002e00ace3d808cda79b",
		"bluetooth_le_host/0.0.2-0.dev@silabs:9045ca3d8dbb417cbbeae165342c99e8538b5100"}
	pkgIdsList := createPkgIdList(&pkgsListArr, ERROR_PKG_ID_LIST_PREFIX)

	return strings.Replace(
		strings.Replace(ERR_MISSING_BINARY_MSG_TEMPLATE, ERR_HANDLER_PKGS_LIST_VAR, pkgIdsList, 1),
		"{CONAN_HOME_LOG_PATH}", GetConanLogFilePath(), 1)
}

// ------------------------ NOT RESOLVED: VERSION RANGE ------------------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleNotResolved_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleNotResolved(originalErrorMsg, ERR_NOT_RESOLVED_VERSION_RANGE_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleNotResolved(originalErrorMsg, ERR_NOT_RESOLVED_VERSION_RANGE_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleNotResolved_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_HandleNotResolved_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleNotResolved(originalErrorMsg, ERR_NOT_RESOLVED_VERSION_RANGE_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_HandleNotResolved_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_HandleNotResolved_OrigErrMsg() string {
	return `Error:
	could not compute dependencies: conan engine dependencies
	details: ERROR: Package 'matter_extension/[>0]@silabs' not resolved: Version range '>0' from requirement 'matter_extension/[>0]@silabs' required by '' could not be resolved.
	exit status 1`
}

func GetTest_ErrHandler_HandleNotResolved_NewErrMsg() string {

	pkgsListArr := []string{"matter_extension/[>0]@silabs"}
	pkgIdsList := createPkgIdList(&pkgsListArr, ERROR_PKG_ID_LIST_PREFIX)

	return strings.Replace(
		strings.Replace(ERR_NOT_RESOLVED_VERSION_RANGE_MSG_TEMPLATE,
			ERR_HANDLER_PKGS_LIST_VAR, pkgIdsList, 1),
		ERR_HANDLER_LOG_PATH_VAR, GetConanLogFilePath(), 1)
}

// ------------------------ CERTIFICATE VERIFY FAILED ---------------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleCertificateVerifyFailed_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleCertificateVerifyFailed(originalErrorMsg, ERR_CERTIFICATE_VERIFY_FAILED_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleCertificateVerifyFailed(originalErrorMsg, ERR_CERTIFICATE_VERIFY_FAILED_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleCertificateVerifyFailed_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_HandleCertificateVerifyFailed_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleCertificateVerifyFailed(originalErrorMsg, ERR_CERTIFICATE_VERIFY_FAILED_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_HandleCertificateVerifyFailed_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_HandleCertificateVerifyFailed_OrigErrMsg() string {
	return `ERROR: Package 'platform_common/0.0.1@silabs' not resolved: HTTPSConnectionPool(host='artifactory.silabs.net', port=443): Max retries exceeded with url: /artifactory/api/conan/gsdk-conan-production/v1/ping (Caused by SSLError(SSLCertVerificationError(1, '[SSL: CERTIFICATE_VERIFY_FAILED] certificate verify failed: unable to get local issuer certificate (_ssl.c:1000)')))

	Unable to connect to remote stable=https://artifactory.silabs.net/artifactory/api/conan/gsdk-conan-production
	1. Make sure the remote is reachable or,
	2. Disable it with 'conan remote disable <remote>' or,
	3. Use the '-nr/--no-remote' argument
	Then try again..`
}

func GetTest_ErrHandler_HandleCertificateVerifyFailed_NewErrMsg() string {

	conanHomeDir := GetConanHomeDir()
	logFilePath := GetConanLogFilePath()
	unableToConnectErrorMsgFound := "Unable to connect to remote stable=https://artifactory.silabs.net/artifactory/api/conan/gsdk-conan-production"

	return strings.ReplaceAll(strings.Replace(strings.Replace(ERR_CERTIFICATE_VERIFY_FAILED_MSG_TEMPLATE,
		ERR_HANDLER_REMOTE_FAILED_VAR, unableToConnectErrorMsgFound, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1),
		ERR_HANDLER_CONAN_HOME_DIR_VAR, conanHomeDir)
}

// ------------------------ CONNECT REMOTE FAILED ---------------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleConnectRemoteFailed_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleConnectRemoteFailed(originalErrorMsg, ERR_CONNECT_REMOTE_FAILED_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleConnectRemoteFailed(originalErrorMsg, ERR_CONNECT_REMOTE_FAILED_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid inputs
*/
func TestErrorHandler_HandleConnectRemoteFailed_ErrorMatch(t *testing.T) {

	// A. valid error msg
	unableToConnectErrorMsgFound := "Unable to connect to remote public-conan-silabs-net=https://conan.silabs.net2"
	originalErrorMsg := fmt.Sprintf(`ERROR: Package 'simplicity-sdk/[>0]@silabs' not resolved: HTTPSConnectionPool(host='conan.silabs.net2', port=443): Max retries exceeded with url: /v1/ping (Caused by NameResolutionError("<urllib3.connection.HTTPSConnection object at 0x0000018E0DB76F50>: Failed to resolve 'conan.silabs.net2' ([Errno 11001] getaddrinfo failed)"))

%s
1. Make sure the remote is reachable or,
2. Disable it with 'conan remote disable <remote>' or,
3. Use the '-nr/--no-remote' argument
Then try again..`, unableToConnectErrorMsgFound)

	// A. execute method
	actualNewErrorMsg := HandleConnectRemoteFailed(originalErrorMsg, ERR_CONNECT_REMOTE_FAILED_MSG_TEMPLATE)

	// A. confirm new error
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// create expected error msg
	conanHomeDir := GetConanHomeDir()
	logFilePath := GetConanLogFilePath()
	expectedNewErrorMsg := strings.ReplaceAll(strings.Replace(strings.Replace(ERR_CONNECT_REMOTE_FAILED_MSG_TEMPLATE,
		ERR_HANDLER_REMOTE_FAILED_VAR, unableToConnectErrorMsgFound, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1),
		ERR_HANDLER_CONAN_HOME_DIR_VAR, conanHomeDir)

	// confirm error messages match
	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// test using translateErrorMsg()
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ------------------------ VERSION CONFLICT --------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleVersionConflict_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleVersionConflict(originalErrorMsg, ERR_VERSION_CONFLICT_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleVersionConflict(originalErrorMsg, ERR_VERSION_CONFLICT_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleVersionConflict_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_HandleVersionConflict_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleVersionConflict(originalErrorMsg, ERR_VERSION_CONFLICT_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_HandleVersionConflict_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_HandleVersionConflict_OrigErrMsg() string {
	return `Error:
	could not compute dependencies: conan engine dependencies
	details: ERROR: Version conflict: sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025,include_prerelease]@silabs.
	exit status 1`
}

func GetTest_ErrHandler_HandleVersionConflict_NewErrMsg() string {

	versionConflictErrorMsgFound := "sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025,include_prerelease]@silabs."
	logFilePath := GetConanLogFilePath()
	return strings.Replace(strings.Replace(ERR_VERSION_CONFLICT_MSG_TEMPLATE,
		ERR_HANDLER_VERSION_CONFLICT_VAR, versionConflictErrorMsgFound, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)
}

// ------------------------ MODULE NOT FOUND --------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleModuleNotFoundError_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleModuleNotFoundError(originalErrorMsg, ERR_MODULE_NOT_FOUND_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleModuleNotFoundError(originalErrorMsg, ERR_MODULE_NOT_FOUND_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleModuleNotFoundError_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_HandleModuleNotFoundError_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleModuleNotFoundError(originalErrorMsg, ERR_MODULE_NOT_FOUND_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_HandleModuleNotFoundError_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_HandleModuleNotFoundError_OrigErrMsg() string {
	return `Error:
	conan engine dependencies
	details: ERROR: Unable to load conanfile in /home/username/.silabs/slt/installs/conan/extensions/plugins/sign/sign.py
	File "<frozen importlib._bootstrap>", line 228, in _call_with_frames_removed
	File "/home/username/.silabs/slt/installs/conan/extensions/plugins/sign/sign.py", line 4, in <module>
	import ecdsa
	ModuleNotFoundError: No module named 'ecdsa'
	exit status 1`
}

func GetTest_ErrHandler_HandleModuleNotFoundError_NewErrMsg() string {
	cfgFilePath := "/home/username/.silabs/slt/installs/conan/extensions/plugins/sign/sign.py"
	missingModuleName := "No module named 'ecdsa'"
	logFilePath := GetConanLogFilePath()

	return strings.Replace(strings.Replace(strings.Replace(ERR_MODULE_NOT_FOUND_MSG_TEMPLATE,
		ERR_HANDLER_CFG_FILE_PATH_VAR, cfgFilePath, 1),
		ERR_HANDLER_MISSING_MODULE_VAR, missingModuleName, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)
}

// ------------------------ CORRUPTED MISSING FILE --------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleCorruptMissingFile_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleCorruptMissingFile(originalErrorMsg, ERR_CORRUPT_FILE_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleCorruptMissingFile(originalErrorMsg, ERR_CORRUPT_FILE_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleCorruptMissingFile_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_HandleCorruptMissingFile_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleCorruptMissingFile(originalErrorMsg, ERR_CORRUPT_FILE_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_HandleCorruptMissingFile_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_HandleCorruptMissingFile_OrigErrMsg() string {
	return `-------- Downloading 1 package --------
	gecko-sdk/2024.6.0-0.dev@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'gsdk-conan-development'
	gecko-sdk/2024.6.0-0.dev@silabs: ERROR: Exception while getting package: da39a3ee5e6b4b0d3255bfef95601890afd80709
	gecko-sdk/2024.6.0-0.dev@silabs: ERROR: Exception: <class 'conans.errors.ConanException'> Corrupted gecko-sdk/2024.6.0-0.dev@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709 in 'gsdk-conan-development' remote: no conan_package.tgz
	ERROR: Corrupted gecko-sdk/2024.6.0-0.dev@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709 in 'gsdk-conan-development' remote: no conan_package.tgz
	script returned exit code 1`
}

func GetTest_ErrHandler_HandleCorruptMissingFile_NewErrMsg() string {
	corruptFileMsg := "gecko-sdk/2024.6.0-0.dev@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709 in 'gsdk-conan-development' remote: no conan_package.tgz"
	logFilePath := GetConanLogFilePath()

	return strings.Replace(strings.Replace(ERR_CORRUPT_FILE_MSG_TEMPLATE,
		ERR_HANDLER_CORRUPT_PKG_VAR, corruptFileMsg, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)
}

// ------------------------ UNABLE TO FIND PKG --------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleUnableToFindPackage_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""

	// A. execute method
	newErrorMsg := HandleUnableToFindPackage(originalErrorMsg, ERR_UNABLE_TO_FIND_PKG_MSG_TEMPLATE)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()

	// B. execute method
	newErrMsg := HandleUnableToFindPackage(originalErrorMsg, ERR_UNABLE_TO_FIND_PKG_MSG_TEMPLATE)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleUnableToFindPackage_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_HandleUnableToFindPackage_OrigErrMsg()

	// A. execute method
	actualNewErrorMsg := HandleUnableToFindPackage(originalErrorMsg, ERR_UNABLE_TO_FIND_PKG_MSG_TEMPLATE)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_HandleUnableToFindPackage_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_HandleUnableToFindPackage_OrigErrMsg() string {
	return `ERROR: Package 'simplicity-sdk/2024.12.0-0.dev@silabs' not resolved: Unable to find 'simplicity-sdk/2024.12.0-0.dev@silabs#a81367765f19cf263d6b217b27c88ac3:da39a3ee5e6b4b0d3255bfef95601890afd80709#f8ce4a192053ec60e6b65f36b35eccb7' in remotes.
13:11:58.487863 common.go:40: exit status 1`
}

func GetTest_ErrHandler_HandleUnableToFindPackage_NewErrMsg() string {
	shortPkgId := "simplicity-sdk/2024.12.0-0.dev@silabs"
	fullPkgId := "simplicity-sdk/2024.12.0-0.dev@silabs#a81367765f19cf263d6b217b27c88ac3:da39a3ee5e6b4b0d3255bfef95601890afd80709#f8ce4a192053ec60e6b65f36b35eccb7"
	logFilePath := GetConanLogFilePath()

	return strings.Replace(strings.Replace(strings.Replace(ERR_UNABLE_TO_FIND_PKG_MSG_TEMPLATE,
		ERR_HANDLER_SHORT_PKG_ID_VAR, shortPkgId, 1),
		ERR_HANDLER_FULL_PKG_ID_VAR, fullPkgId, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)
}

// ------------------------ EXTRACTING DOWNLOADED FILE --------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleExtractingDownloadedFile_NoErrorMatch(t *testing.T) {

	// A. empty error msg
	originalErrorMsg := ""
	template := ""
	if IsWindowsOS() {
		template = ERR_EXTRACTING_DOWNLOADED_FILE_MSG_WINDOWS_TEMPLATE
	} else {
		template = ERR_EXTRACTING_DOWNLOADED_FILE_MSG_UNIX_TEMPLATE
	}

	// A. execute method
	newErrorMsg := HandleExtractingDownloadedFile(originalErrorMsg, template)

	// A. confirm empty new error
	if len(newErrorMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrorMsg)
	}

	// B. output with no errors
	originalErrorMsg = Get_ConanInstallStatus_Success_ThreePackages()

	// B. execute method
	newErrMsg := HandleExtractingDownloadedFile(originalErrorMsg, template)

	// B. confirm empty new error
	if len(newErrMsg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", newErrMsg)
	}
}

/*
Test valid input and confirm correct new error msg
*/
func TestErrorHandler_HandleExtractingDownloadedFile_ErrorMatch(t *testing.T) {

	// A. get original error msg
	originalErrorMsg := GetTest_ErrHandler_HandleExtractingDownloadedFile_OrigErrMsg()
	template := ""
	if IsWindowsOS() {
		template = ERR_EXTRACTING_DOWNLOADED_FILE_MSG_WINDOWS_TEMPLATE
	} else {
		template = ERR_EXTRACTING_DOWNLOADED_FILE_MSG_UNIX_TEMPLATE
	}

	// A. execute method
	actualNewErrorMsg := HandleExtractingDownloadedFile(originalErrorMsg, template)

	// A. confirm new error is set
	if len(actualNewErrorMsg) == 0 {
		t.Error("Expected new error msg to be non-empty.")
	}

	// A. confirm new error message matchs
	expectedNewErrorMsg := GetTest_ErrHandler_HandleExtractingDownloadedFile_NewErrMsg()

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}

	// B. test using translateErrorMsg
	actualNewErrorMsg = ""
	actualNewErrorMsg = TranslateErrorMessage(originalErrorMsg)

	if !strings.EqualFold(expectedNewErrorMsg, actualNewErrorMsg) {
		t.Errorf("Expected new error message from translateErrorMsg() to match.\nExected:\n'%s'\nActual:\n'%s'\n",
			expectedNewErrorMsg, actualNewErrorMsg)
	}
}

// ~~~~ HELPER METHODS ~~~~

func GetTest_ErrHandler_HandleExtractingDownloadedFile_OrigErrMsg() string {
	return `Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'stable'
	7-zip/22.01@silabs/stable: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
	7-zip/22.01@silabs/stable: Downloaded package revision ec3e2a8a4db1f87ce2221aaf4d738db7
	simplicity-sdk-full/2024.12.0@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'development'
	simplicity-sdk-full/2024.12.0@silabs: Downloading 1.78GB conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 341.3MB 19% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 696.8MB 39% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 1.05GB 59% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 1.37GB 76% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 1.66GB 93% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Decompressing 1.78GB conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: ERROR: Exception while getting package: da39a3ee5e6b4b0d3255bfef95601890afd80709
	simplicity-sdk-full/2024.12.0@silabs: ERROR: Exception: <class 'conans.errors.ConanException'> Error while extracting downloaded file 'C:\Users\username\.silabs\slt\installs\conan\p\simpl7487dca3419f5\d\conan_package.tgz' to C:\Users\username\.silabs\slt\installs\conan\p\simpl7487dca3419f5\p`
}

func GetTest_ErrHandler_HandleExtractingDownloadedFile_NewErrMsg() string {
	extractDownloadedFileErr := "Error while extracting downloaded file 'C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl7487dca3419f5\\d\\conan_package.tgz' to C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl7487dca3419f5\\p"
	logFilePath := GetConanLogFilePath()
	template := ""
	if IsWindowsOS() {
		template = ERR_EXTRACTING_DOWNLOADED_FILE_MSG_WINDOWS_TEMPLATE
	} else {
		template = ERR_EXTRACTING_DOWNLOADED_FILE_MSG_UNIX_TEMPLATE
	}

	return strings.Replace(strings.Replace(strings.Replace(template,
		ERR_HANDLER_EXTRACT_FILE_VAR, extractDownloadedFileErr, 1),
		ERR_HANDLER_SLT_UNC_ENV_VAR, ENV_VAR_SLT_UNC, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)
}

// ------------------------ VERSION CONFLICT: ORIGINATES LINE --------------------------

func versionConflictExpectedMsg(conflict string) string {
	return strings.Replace(strings.Replace(ERR_VERSION_CONFLICT_MSG_TEMPLATE,
		ERR_HANDLER_VERSION_CONFLICT_VAR, conflict, 1),
		ERR_HANDLER_LOG_PATH_VAR, GetConanLogFilePath(), 1)
}

/*
Test conflict message forms: with/without 'details: ', with/without
the 'Conflict originates' line and with blank lines between them
*/
func TestErrorHandler_HandleVersionConflict_Forms(t *testing.T) {
	conflict := "sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025,include_prerelease]@silabs."
	originates := "Conflict originates from sidewalk/2.4.0@silabs"

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "plain with originates",
			input:    "ERROR: Version conflict: " + conflict + "\n" + originates + "\n",
			expected: conflict + "\n" + originates,
		},
		{
			name:     "details prefix with originates",
			input:    "Error:\nconan engine install\ndetails: ERROR: Version conflict: " + conflict + "\n" + originates + "\nexit status 1",
			expected: conflict + "\n" + originates,
		},
		{
			name:     "details prefix on every line",
			input:    "details: ERROR: Version conflict: " + conflict + "\ndetails: " + originates + "\ndetails: exit status 1",
			expected: conflict + "\n" + originates,
		},
		{
			name:     "blank lines between conflict and originates",
			input:    "ERROR: Version conflict: " + conflict + "\n\n   \n  " + originates + "\n",
			expected: conflict + "\n" + originates,
		},
		{
			name:     "plain without originates",
			input:    "ERROR: Version conflict: " + conflict + "\nexit status 1",
			expected: conflict,
		},
		{
			name:     "details prefix without originates",
			input:    "details: ERROR: Version conflict: " + conflict + "\nexit status 1",
			expected: conflict,
		},
		{
			name:     "originates before conflict line is ignored",
			input:    originates + "\nERROR: Version conflict: " + conflict + "\n",
			expected: conflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := versionConflictExpectedMsg(tt.expected)

			actual := HandleVersionConflict(tt.input, ERR_VERSION_CONFLICT_MSG_TEMPLATE)
			if actual != expected {
				t.Errorf("Expected version conflict message to match.\nExpected:\n'%s'\nActual:\n'%s'\n", expected, actual)
			}

			translated := TranslateErrorMessage(tt.input)
			if translated != expected {
				t.Errorf("Expected TranslateErrorMessage() to match.\nExpected:\n'%s'\nActual:\n'%s'\n", expected, translated)
			}
		})
	}
}

// ------------------------ DETAILS PREFIX --------------------------

/*
Test stripping surrounding whitespace and a leading 'details:'
*/
func TestErrorHandler_StripDetailsPrefix(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty", "", ""},
		{"whitespace only", "  \t ", ""},
		{"details with space", "details: ERROR: x", "ERROR: x"},
		{"details no space", "details:ERROR: x", "ERROR: x"},
		{"leading whitespace", "  details:  ERROR: x  ", "ERROR: x"},
		{"no prefix", "ERROR: x", "ERROR: x"},
		{"only prefix", "details:", ""},
		{"details in the middle is unchanged", "ERROR: see details: x", "ERROR: see details: x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if actual := stripDetailsPrefix(tt.input); actual != tt.expected {
				t.Errorf("Expected '%s' but got '%s'", tt.expected, actual)
			}
		})
	}
}

/*
Test line search ignoring case and the 'details:' prefix
*/
func TestErrorHandler_HasLineWithPrefixIgnoreCase(t *testing.T) {
	prefix := ERR_LOAD_CONANFILE_FAILED_MSG_PREFIX

	if hasLineWithPrefixIgnoreCase("", prefix) {
		t.Error("Expected empty message to have no matching line")
	}
	if hasLineWithPrefixIgnoreCase("a line\n\nanother line", prefix) {
		t.Error("Expected message without matching line to not match")
	}
	if hasLineWithPrefixIgnoreCase("x ERROR: Error loading conanfile", prefix) {
		t.Error("Expected prefix in the middle of a line to not match")
	}
	if !hasLineWithPrefixIgnoreCase("line\n  error: error loading conanfile at 'x'", prefix) {
		t.Error("Expected case-insensitive match on a later line")
	}
	if !hasLineWithPrefixIgnoreCase("Error:\nengine\ndetails: ERROR: Error loading conanfile at 'x'", prefix) {
		t.Error("Expected match on a line with 'details:' prefix")
	}
}

/*
Test extracting a line when it has or does not have 'details: '
*/
func TestErrorHandler_ExtractLineWithErrorMsg_DetailsPrefix(t *testing.T) {
	line := "Unable to connect to remote stable=https://artifactory.silabs.net"

	for _, input := range []string{
		line,
		"details: " + line,
		"Error:\nengine\n  details:   " + line + "\nexit status 1",
	} {
		if actual := extractLineWithErrorMsg(input, ERR_UNABLE_TO_CONNECT_MSG_PREFIX); actual != line {
			t.Errorf("Expected '%s' but got '%s' for input:\n%s", line, actual, input)
		}
	}
	if actual := extractLineWithErrorMsg("details: other line", ERR_UNABLE_TO_CONNECT_MSG_PREFIX); actual != "" {
		t.Errorf("Expected no line, but got '%s'", actual)
	}
	if actual := extractLineWithErrorMsg("", ERR_UNABLE_TO_CONNECT_MSG_PREFIX); actual != "" {
		t.Errorf("Expected no line for empty message, but got '%s'", actual)
	}
}

/*
Test that every handler produces the same translated message when the
conan error lines have 'details: ' and when they do not. Variants:
  - bare: message as printed by conan
  - wrapped: message as wrapped by SLT, 'details: ' on the first conan line
  - every line: 'details: ' on every line
*/
func TestErrorHandler_Handlers_WithAndWithoutDetailsPrefix(t *testing.T) {
	extractTemplate := ERR_EXTRACTING_DOWNLOADED_FILE_MSG_UNIX_TEMPLATE
	if IsWindowsOS() {
		extractTemplate = ERR_EXTRACTING_DOWNLOADED_FILE_MSG_WINDOWS_TEMPLATE
	}

	tests := []struct {
		name        string
		bare        string
		handler     func(string) string
		mustContain string
	}{
		{
			name: "module not found",
			bare: `ERROR: Unable to load conanfile in /home/username/.silabs/sign.py
File "/home/username/.silabs/sign.py", line 4, in <module>
import ecdsa
ModuleNotFoundError: No module named 'ecdsa'`,
			handler: func(m string) string {
				return HandleModuleNotFoundError(m, ERR_MODULE_NOT_FOUND_MSG_TEMPLATE)
			},
			mustContain: "/home/username/.silabs/sign.py",
		},
		{
			name: "corrupt file",
			bare: `ERROR: Corrupted gecko-sdk/2024.6.0@silabs:da39a3ee in 'gsdk' remote: no conan_package.tgz
gecko-sdk/2024.6.0@silabs: ERROR: Exception: <class 'conans.errors.ConanException'> Corrupted gecko-sdk/2024.6.0@silabs:da39a3ee in 'gsdk' remote: no conan_package.tgz
script returned exit code 1`,
			handler: func(m string) string {
				return HandleCorruptMissingFile(m, ERR_CORRUPT_FILE_MSG_TEMPLATE)
			},
			mustContain: "gecko-sdk/2024.6.0@silabs:da39a3ee in 'gsdk' remote: no conan_package.tgz",
		},
		{
			name: "unable to find package",
			bare: `ERROR: Package 'simplicity-sdk/2024.12.0@silabs' not resolved: Unable to find 'simplicity-sdk/2024.12.0@silabs#a8136' in remotes.
exit status 1`,
			handler: func(m string) string {
				return HandleUnableToFindPackage(m, ERR_UNABLE_TO_FIND_PKG_MSG_TEMPLATE)
			},
			mustContain: "simplicity-sdk/2024.12.0@silabs#a8136",
		},
		{
			name: "certificate verify failed",
			bare: `ERROR: Package 'platform_common/0.0.1@silabs' not resolved: HTTPSConnectionPool(host='artifactory.silabs.net', port=443): (Caused by SSLError(SSLCertVerificationError(1, '[SSL: CERTIFICATE_VERIFY_FAILED] certificate verify failed')))
Unable to connect to remote stable=https://artifactory.silabs.net/artifactory/api/conan/gsdk
1. Make sure the remote is reachable or,
Then try again..`,
			handler: func(m string) string {
				return HandleCertificateVerifyFailed(m, ERR_CERTIFICATE_VERIFY_FAILED_MSG_TEMPLATE)
			},
			mustContain: "Unable to connect to remote stable=https://artifactory.silabs.net/artifactory/api/conan/gsdk",
		},
		{
			name: "connect remote failed",
			bare: `ERROR: Package 'simplicity-sdk/[>0]@silabs' not resolved: HTTPSConnectionPool(host='conan.silabs.net2', port=443): Max retries exceeded
Unable to connect to remote public=https://conan.silabs.net2
1. Make sure the remote is reachable or,
Then try again..`,
			handler: func(m string) string {
				return HandleConnectRemoteFailed(m, ERR_CONNECT_REMOTE_FAILED_MSG_TEMPLATE)
			},
			mustContain: "Unable to connect to remote public=https://conan.silabs.net2",
		},
		{
			name: "load conanfile failed",
			bare: `ERROR: Error loading conanfile at '/repos/bluetooth_mesh/conanfile.py': Version range '>=1.0.7' from requirement 'silabs_package_assistant/[>=1.0.7]@silabs' required by 'python_requires' could not be resolved`,
			handler: func(m string) string {
				return HandleLoadConanfileFailed(m, ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE)
			},
			mustContain: "Error loading conanfile at '/repos/bluetooth_mesh/conanfile.py'",
		},
		{
			name: "version conflict",
			bare: `ERROR: Version conflict: sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025]@silabs.
Conflict originates from sidewalk/2.4.0@silabs`,
			handler: func(m string) string {
				return HandleVersionConflict(m, ERR_VERSION_CONFLICT_MSG_TEMPLATE)
			},
			mustContain: "Conflict originates from sidewalk/2.4.0@silabs",
		},
		{
			name: "missing binary (unchanged handler)",
			bare: `ERROR: Missing binary: bluetooth_le_controller/0.0.2@silabs:fed46c0a2cb411f6
ERROR: Missing binary: bluetooth_le_host/0.0.2@silabs:9045ca3d8dbb417c`,
			handler: func(m string) string {
				return HandleMissingBinary(m, ERR_MISSING_BINARY_MSG_TEMPLATE)
			},
			mustContain: "bluetooth_le_host/0.0.2@silabs:9045ca3d8dbb417c",
		},
		{
			name: "not resolved version range (unchanged handler)",
			bare: `ERROR: Package 'matter_extension/[>0]@silabs' not resolved: Version range '>0' from requirement 'matter_extension/[>0]@silabs' required by '' could not be resolved.
exit status 1`,
			handler: func(m string) string {
				return HandleNotResolved(m, ERR_NOT_RESOLVED_VERSION_RANGE_MSG_TEMPLATE)
			},
			mustContain: "matter_extension/[>0]@silabs",
		},
		{
			name: "extracting downloaded file (unchanged handler)",
			bare: `simplicity-sdk-full/2024.12.0@silabs: ERROR: Exception: <class 'conans.errors.ConanException'> Error while extracting downloaded file '/p/d/conan_package.tgz' to /p/p`,
			handler: func(m string) string {
				return HandleExtractingDownloadedFile(m, extractTemplate)
			},
			mustContain: "Error while extracting downloaded file '/p/d/conan_package.tgz' to /p/p",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := tt.handler(tt.bare)
			if len(expected) == 0 {
				t.Fatalf("Expected handler to translate bare message.\nMessage:\n%s", tt.bare)
			}
			if !strings.Contains(expected, tt.mustContain) {
				t.Fatalf("Expected translated message to contain '%s'.\nActual:\n%s", tt.mustContain, expected)
			}

			// SLT wraps the engine's stderr: 'details: ' is on the first conan line
			wrapped := "Error:\nconan engine install\ndetails: " + tt.bare + "\nexit status 1"
			// 'details: ' on every line
			everyLine := "details: " + strings.ReplaceAll(tt.bare, "\n", "\ndetails: ")

			for variant, message := range map[string]string{"bare": tt.bare, "wrapped": wrapped, "every line": everyLine} {
				if actual := tt.handler(message); actual != expected {
					t.Errorf("[%s] Expected handler result to match bare result.\nExpected:\n'%s'\nActual:\n'%s'\n", variant, expected, actual)
				}
				if actual := TranslateErrorMessage(message); actual != expected {
					t.Errorf("[%s] Expected TranslateErrorMessage() result to match bare result.\nExpected:\n'%s'\nActual:\n'%s'\n", variant, expected, actual)
				}
			}
		})
	}
}

/*
Test module not found when the config file path line has no 'details: '
prefix (second documented form of the error)
*/
func TestErrorHandler_HandleModuleNotFoundError_NoDetailsPrefix(t *testing.T) {
	originalErrorMsg := `ERROR: Unable to load conanfile in /home/username/.silabs/slt/installs/conan/extensions/plugins/sign/sign.py
File "<frozen importlib._bootstrap>", line 228, in _call_with_frames_removed
ModuleNotFoundError: No module named 'ecdsa'`

	expected := GetTest_ErrHandler_HandleModuleNotFoundError_NewErrMsg()
	if actual := HandleModuleNotFoundError(originalErrorMsg, ERR_MODULE_NOT_FOUND_MSG_TEMPLATE); actual != expected {
		t.Errorf("Expected config file path to be set.\nExpected:\n'%s'\nActual:\n'%s'\n", expected, actual)
	}
}

// ------------------------ LOAD CONANFILE FAILED --------------------------

/*
Test invalid inputs
*/
func TestErrorHandler_HandleLoadConanfileFailed_NoErrorMatch(t *testing.T) {
	if msg := HandleLoadConanfileFailed("", ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE); len(msg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", msg)
	}

	originalErrorMsg := GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()
	if msg := HandleLoadConanfileFailed(originalErrorMsg, ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE); len(msg) > 0 {
		t.Errorf("Expected new error msg to be empty. Error: %s\n", msg)
	}

	// prefix without any cause
	if msg := HandleLoadConanfileFailed("ERROR: Error loading conanfile", ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE); len(msg) == 0 {
		t.Error("Expected new error msg for prefix line with text after 'ERROR:'")
	}

	// TranslateErrorMessage does not translate unrelated messages
	if msg := TranslateErrorMessage("ERROR: Error loading conanfile at 'x': something else"); len(msg) > 0 {
		t.Errorf("Expected no translation without suffix. Error: %s\n", msg)
	}
}

/*
Test valid input, with and without 'details: ', and confirm the message
*/
func TestErrorHandler_HandleLoadConanfileFailed_ErrorMatch(t *testing.T) {
	cause := "Error loading conanfile at 'C:\\dev\\bluetooth_mesh\\conanfile.py': Version range '>=1.0.7' from requirement 'silabs_package_assistant/[>=1.0.7]@silabs' required by 'python_requires' could not be resolved"
	line := "ERROR: " + cause

	expected := strings.ReplaceAll(strings.Replace(strings.Replace(ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE,
		ERR_HANDLER_LOAD_CONANFILE_VAR, cause, 1),
		ERR_HANDLER_LOG_PATH_VAR, GetConanLogFilePath(), 1),
		ERR_HANDLER_CONAN_HOME_DIR_VAR, GetConanHomeDir())

	for name, input := range map[string]string{
		"plain":          line,
		"details prefix": "details: " + line,
		"wrapped":        "Error:\nconan engine install\ndetails: " + line + "\nexit status 1",
		"later line":     "some output\n   " + line + "\nexit status 1",
	} {
		if actual := HandleLoadConanfileFailed(input, ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE); actual != expected {
			t.Errorf("[%s] Expected handler message to match.\nExpected:\n'%s'\nActual:\n'%s'\n", name, expected, actual)
		}
		if actual := TranslateErrorMessage(input); actual != expected {
			t.Errorf("[%s] Expected TranslateErrorMessage() message to match.\nExpected:\n'%s'\nActual:\n'%s'\n", name, expected, actual)
		}
	}
}

// ----------------------- TEARDOWN ------------------------
func TestErrorHandler_Teardown_Tests(t *testing.T) {
	Teardown_Tests(t)
}
