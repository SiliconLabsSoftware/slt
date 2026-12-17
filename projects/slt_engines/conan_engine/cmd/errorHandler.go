/*******************************************************************************
 * @file
 * @brief Translation of Conan binary, package, and certificate errors.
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
	"bufio"
	"regexp"
	"strings"
)

// New Error Message Variables
const ERR_HANDLER_PKGS_LIST_VAR string = "{PACKAGES_LIST}"
const ERR_HANDLER_LOG_PATH_VAR string = "{CONAN_HOME_LOG_PATH}"
const ERR_HANDLER_CONAN_HOME_DIR_VAR string = "{CONAN_HOME_DIR}"
const ERR_HANDLER_REMOTE_FAILED_VAR string = "{CONNECT_REMOTE_FAILED_ERR_MSG}"
const ERR_HANDLER_VERSION_CONFLICT_VAR string = "{PACKAGE_VERSION_CONFLICT}"
const ERR_HANDLER_CFG_FILE_PATH_VAR string = "{CONAN_CONFIG_FILE_PATH}"
const ERR_HANDLER_LOAD_CONANFILE_VAR string = "{LOAD_CONANFILE_FAILED_ERR_MSG}"
const ERR_HANDLER_MISSING_MODULE_VAR string = "{MISSING_MODULE_NAMED}"
const ERR_HANDLER_CORRUPT_PKG_VAR string = "{CORRUPT_PKG_ERR_MSG}"
const ERR_HANDLER_SHORT_PKG_ID_VAR string = "{SHORT_PKG_ID}"
const ERR_HANDLER_FULL_PKG_ID_VAR string = "{FULL_PKG_ID}"
const ERR_HANDLER_EXTRACT_FILE_VAR string = "{EXTRACTED_FILE_ERR}"
const ERR_HANDLER_EXTRACT_FILE_CAUSE2_VAR string = "{EXTRACT_DOWNLOAD_FAIL_CAUSE2}"
const ERR_HANDLER_SLT_UNC_ENV_VAR string = "{ENV_VAR_SLT_UNC}"

// Error Keyword
const ERR_KEY_ERROR string = "error"

/*
Translate error message from conan command into user-friendly error message (based on keywords in error message).

@param errorMessage original cmd output with original error message
@return improved, user-friendly error message based on original error
message. if original error message could not be translated, return empty
string.
*/
func TranslateErrorMessage(errorMessage string) string {

	// use lowercase to normalize text
	errMsgLc := strings.ToLower(errorMessage)

	if strings.Contains(errMsgLc, ERR_MISSING_PREBUILT_PKG_KEY) {
		return HandleMissingPrebuiltPackage(errorMessage, ERR_MISSING_PREBUILT_PKG_MSG_TEMPLATE)
	}

	if strings.Contains(errMsgLc, ERR_MISSING_BINARY_KEY) {
		return HandleMissingBinary(errorMessage, ERR_MISSING_BINARY_MSG_TEMPLATE)
	}

	if strings.Contains(errMsgLc, ERR_NOT_RESOLVED_VERSION_RANGE_KEY) {
		return HandleNotResolved(errorMessage, ERR_NOT_RESOLVED_VERSION_RANGE_MSG_TEMPLATE)
	}

	if strings.Contains(errMsgLc, ERR_CERTIFICATE_VERIFY_FAILED_KEY) {
		return HandleCertificateVerifyFailed(errorMessage, ERR_CERTIFICATE_VERIFY_FAILED_MSG_TEMPLATE)
	}

	if !strings.Contains(errMsgLc, ERR_CERTIFICATE_VERIFY_FAILED_KEY) &&
		strings.Contains(errMsgLc, strings.ToLower(ERR_UNABLE_TO_CONNECT_MSG_PREFIX)) {
		return HandleConnectRemoteFailed(errorMessage, ERR_CONNECT_REMOTE_FAILED_MSG_TEMPLATE)
	}

	if hasLineWithPrefixIgnoreCase(errorMessage, ERR_LOAD_CONANFILE_FAILED_MSG_PREFIX) &&
		strings.Contains(errMsgLc, strings.ToLower(ERR_LOAD_CONANFILE_FAILED_MSG_SUFFIX)) {
		newErrMsg := HandleLoadConanfileFailed(errorMessage, ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE)
		return newErrMsg
	}

	if strings.Contains(errMsgLc, ERR_VERSION_CONFLICT_KEY) {
		return HandleVersionConflict(errorMessage, ERR_VERSION_CONFLICT_MSG_TEMPLATE)
	}

	if strings.Contains(errMsgLc, ERR_MODULE_NOT_FOUND_KEY) {
		return HandleModuleNotFoundError(errorMessage, ERR_MODULE_NOT_FOUND_MSG_TEMPLATE)
	}

	if strings.Contains(errMsgLc, ERR_CORRUPT_FILE_KEY) {
		return HandleCorruptMissingFile(errorMessage, ERR_CORRUPT_FILE_MSG_TEMPLATE)
	}

	if strings.Contains(errMsgLc, ERR_UNABLE_TO_FIND_PKG_KEY) {
		return HandleUnableToFindPackage(errorMessage, ERR_UNABLE_TO_FIND_PKG_MSG_TEMPLATE)
	}

	if strings.Contains(errMsgLc, ERR_EXTRACTING_DOWNLOADED_FILE_KEY) {
		if IsWindowsOS() {
			return HandleExtractingDownloadedFile(errorMessage, ERR_EXTRACTING_DOWNLOADED_FILE_MSG_WINDOWS_TEMPLATE)
		} else {
			return HandleExtractingDownloadedFile(errorMessage, ERR_EXTRACTING_DOWNLOADED_FILE_MSG_UNIX_TEMPLATE)
		}
	}

	// no matching error keywords
	return ""
}

// *************************** MISSING BINARY *********************************

const ERR_MISSING_BINARY_KEY string = "missing binary"
const ERR_MISSING_BINARY_MSG_TEMPLATE string = `Error: failed to find or install packages. 
* Packages Not Found or Installed:
{PACKAGES_LIST}

* Possible ways to fix error(s) are: 
  - Cause: package not available for your Operating System (OS) and OS architecture. 
    Solution: execute {conan_engine list --id "*" --os-arch --show-progress --pretty-print} to find packages compatible with your OS
  - Cause: package settings may be misconfigured. 
    Solution: contact administrator of package to have them correct the package settings.
  - Cause: package ID may have changed. 
    Solution: execute {conan_engine list --id "*" --show-progress --pretty-print} to find correct package ID
  - Cause: package may have been deleted from repo or moved to another repo. 
    Solution: execute {conan_engine list --id "*" --show-progress --pretty-print} to find correct package

* If the error persists, please contact the administrator of the package(s) for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

/*
Handle 'Missing binary:' error message.

@param originalErrMsg original error message
@return on success, user-friendly error message about missing packages;
on failure, empty string if message is missing error keyword, package
info or invalid
*/
func HandleMissingBinary(originalErrorMsg string, newErrMsgTemplate string) string {
	/*  ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	 Error:
	could not compute dependencies: conan engine dependencies
	details: ERROR: Missing binary: bluetooth_le_controller/0.0.2-0.dev@silabs:fed46c0a2cb411f6c8e2002e00ace3d808cda79b
	ERROR: Missing binary: bluetooth_le_host/0.0.2-0.dev@silabs:9045ca3d8dbb417cbbeae165342c99e8538b5100
	bluetooth_le_controller/0.0.2-0.dev@silabs: WARN: Can't find a 'bluetooth_le_controller/0.0.2-0.dev@silabs' package binary 'fed46c0a2cb411f6c8e2002e00ace3d808cda79b' for the configuration:
	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	// find all occurances of keyword in message and collect
	missingBinaryArr := []string{}
	keyLen := len(ERR_MISSING_BINARY_KEY)

	// iterate over error message and find packages not installed
	scanner := bufio.NewScanner(strings.NewReader(originalErrorMsg))
	for scanner.Scan() {
		line := scanner.Text()
		lineLc := strings.ToLower(line)
		index := strings.Index(lineLc, ERR_MISSING_BINARY_KEY)
		if index > -1 {
			startIndex := index + keyLen + 1
			if len(line) > startIndex {
				pkgId := line[startIndex:]
				pkgId = strings.TrimSpace(pkgId)
				if len(pkgId) > 0 {
					missingBinaryArr = append(missingBinaryArr, pkgId)
				}
			}
		}
	}

	if len(missingBinaryArr) == 0 {
		return ""
	}

	pkgIdsList := createPkgIdList(&missingBinaryArr, ERROR_PKG_ID_LIST_PREFIX)
	logFilePath := GetConanLogFilePath()

	newErrMsg := strings.Replace(
		strings.Replace(newErrMsgTemplate, ERR_HANDLER_PKGS_LIST_VAR, pkgIdsList, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)

	return newErrMsg
}

// ************************** MISSING PREBUILT PACKAGE **********************************

const ERR_MISSING_PREBUILT_PKG_KEY string = "missing prebuilt package"
const ERR_MISSING_PREBUILT_PKG_MSG_TEMPLATE string = `Error: failed to find and/or install packages. 
* Packages Not Found or Installed:
{PACKAGES_LIST}

* Possible ways to fix error are: 
  - Cause: package not available for your Operating System (OS) and OS architecture. 
    Solution: execute {conan_engine list --id "*" --os-arch --show-progress --pretty-print} to find packages compatible with your OS
  - Cause: package settings may be misconfigured. 
    Solution: contact administrator of package to have them correct the package settings.
  - Cause: network error prevented the package from being found. 
    Solution: try installing the package again.

* If the error persists, please contact the administrator of the package(s) for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

/*
Handle 'Missing prebuilt package' error message.

@param originalErrMsg original error message
@return on success, user-friendly error message about missing packages;
on failure, empty string if message is missing error keyword, package
info or invalid
*/
func HandleMissingPrebuiltPackage(originalErrorMsg string, newErrMsgTemplate string) string {
	/* ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	   ERROR: Missing binary: slc_component_expander/1.0.2@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709

	   slc_component_expander/1.0.2@silabs: WARN: Can't find a 'slc_component_expander/1.0.2@silabs' package binary 'da39a3ee5e6b4b0d3255bfef95601890afd80709' for the configuration:

	   ERROR: Missing prebuilt package for 'slc_component_expander/1.0.2@silabs'. You can try:
	   - List all available packages using 'conan list slc_component_expander/1.0.2@silabs:* -r=remote'
	   - Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
	   - Try to build locally from sources using the '--build=slc_component_expander/1.0.2@silabs' argument
		More Info at 'https://docs.conan.io/2/knowledge/faq.html#error-missing-prebuilt-package'
	*/

	return HandleMissingBinary(originalErrorMsg, newErrMsgTemplate)
}

// ********************** NOT RESOLVED VERSION RANGE **************************************

const ERR_NOT_RESOLVED_VERSION_RANGE_KEY string = "not resolved: version range"
const ERR_NOT_RESOLVED_VERSION_RANGE_MSG_TEMPLATE string = `Error: Failed to find package with compatible version. 
* Packages Not Found:
{PACKAGES_LIST}

* Possible ways to fix error are: 
  - specify version or version range that matches package
    Note: find package versions by executing command {slt list <packageName> --versions}
  - confirm package exists on conan server(s)
    Note: verify package by executing command {conan_engine list --id "<packageName>" --show-progress --pretty-print}
  - specify full package IDs with all values set (e.g. simplicity-commander/1.17.3@silabs)
    Note: find full package IDs by executing command {conan_engine list --id "*" --show-progress --pretty-print}

* Please correct the package ID values and try again. If the error persists, please contact the administrator of the package(s) for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

// Regex used identify 'not resolved: Version range' error statement
var ErrorHandlerNotResolvedRegex *regexp.Regexp = regexp.MustCompile(`^[[:space:]]*[[:print:]]*[[:space:]]*ERROR: Package '(?P<pkgId>[[:print:]]+)' not resolved: Version range.*$`)

/*
Handle 'not resolved: Version range' error message.

@param originalErrMsg original error message
@return on success, user-friendly error message about missing packages;
on failure, empty string if message is missing error keyword, package
info or invalid
*/
func HandleNotResolved(originalErrorMsg string, newErrMsgTemplate string) string {
	/*   ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
		   Error:
		   could not compute dependencies: conan engine dependencies
		   details: ERROR: Package 'matter_extension/[>0]@silabs' not resolved: Version range '>0' from requirement 'matter_extension/[>0]@silabs' required by '' could not be resolved.
		   exit status 1
	  		---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
		   Error:
			conan engine dependencies
			details: ERROR: Package 'platform_core/[0.0.202503050834,include_prerelease]@silabs' not resolved: Version range '0.0.202503050834,include_prerelease' from requirement 'platform_core/[0.0.202503050834,include_prerelease]@silabs' required by '' could not be resolved.
			exit status 1
	*/

	if len(originalErrorMsg) == 0 {
		return ""
	}
	notResolvedPkgsArr := []string{}
	// iterate over error message and find package ID
	scanner := bufio.NewScanner(strings.NewReader(originalErrorMsg))
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if len(line) > 0 {
			notResolvedSubexpValues := ErrorHandlerNotResolvedRegex.FindStringSubmatch(line)
			if len(notResolvedSubexpValues) > 0 {
				// use regex to parse statement to extract pkgId
				stateSubexpNames := ErrorHandlerNotResolvedRegex.SubexpNames()
				// iterate over regex capturing groups
				for _, capGroupName := range stateSubexpNames {
					// find capture group with state name
					index := ErrorHandlerNotResolvedRegex.SubexpIndex(capGroupName)
					if index > -1 && len(strings.TrimSpace(notResolvedSubexpValues[index])) > 0 {
						// get extracted pkgId name
						pkgId := strings.TrimSpace(notResolvedSubexpValues[index])
						if len(pkgId) > 0 {
							notResolvedPkgsArr = append(notResolvedPkgsArr, pkgId)
						}
					}
				}
			}

		}
	}

	if len(notResolvedPkgsArr) == 0 {
		return ""
	}

	pkgIdsList := createPkgIdList(&notResolvedPkgsArr, ERROR_PKG_ID_LIST_PREFIX)
	logFilePath := GetConanLogFilePath()

	newErrMsg := strings.Replace(
		strings.Replace(newErrMsgTemplate, ERR_HANDLER_PKGS_LIST_VAR, pkgIdsList, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)

	return newErrMsg
}

// ********************* CERTIFICATE VERIFY FAILED ***************************************

const ERR_CERTIFICATE_VERIFY_FAILED_KEY string = "certificate verify failed"
const ERR_UNABLE_TO_CONNECT_MSG_PREFIX string = "Unable to connect to remote"
const ERR_CERTIFICATE_VERIFY_FAILED_MSG_TEMPLATE string = `Error: Failed to connect securely to conan server(s). Reason: certificate verification failed.
* Root Cause: {CONNECT_REMOTE_FAILED_ERR_MSG}

* Possible ways to fix error are:
  - your company's IT policy may block the communication with the conan servers. Workaround: add your company's root certificate to the end of {CONAN_HOME_DIR}/cacert.pem
  - confirm conan remotes defined in {CONAN_HOME_DIR}/remotes.json are reachable
  - confirm {CONAN_HOME_DIR}/*.pem file exists and {CONAN_HOME_DIR}/global.conf references the *.pem file
  - delete {CONAN_HOME_DIR}/*.pem file and {CONAN_HOME_DIR}/global.conf file. When slt and its conan_engine are invoked the next time, they will re-initialize these files.
  - when using a script to set up the environment, the conan config files may become invalid. workaround is to delete ~/.silabs, and run script to initialize environment again.

* If the error persists, please contact the administrator of the conan server(s) for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

func HandleCertificateVerifyFailed(originalErrorMsg, newErrorMsgTemplate string) string {

	/*   ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	ERROR: Package 'platform_common/0.0.1@silabs' not resolved: HTTPSConnectionPool(host='artifactory.silabs.net', port=443): Max retries exceeded with url: /artifactory/api/conan/gsdk-conan-production/v1/ping (Caused by SSLError(SSLCertVerificationError(1, '[SSL: CERTIFICATE_VERIFY_FAILED] certificate verify failed: unable to get local issuer certificate (_ssl.c:1000)')))

	Unable to connect to remote stable=https://artifactory.silabs.net/artifactory/api/conan/gsdk-conan-production
	1. Make sure the remote is reachable or,
	2. Disable it with 'conan remote disable <remote>' or,
	3. Use the '-nr/--no-remote' argument
	Then try again..
	---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	Error:
	conan engine dependencies
	details: ERROR: Package 'simplicity-sdk/2024.6.0-0.dev@silabs' not resolved: HTTPSConnectionPool(host='artifactory.silabs.net', port=443): Max retries exceeded with url: /artifactory/api/conan/gsdk-conan-production/v1/ping (Caused by SSLError(SSLCertVerificationError(1, '[SSL: CERTIFICATE_VERIFY_FAILED] certificate verify failed: unable to get local issuer certificate (_ssl.c:1129)')))
	Unable to connect to remote stable=https://artifactory.silabs.net/artifactory/api/conan/gsdk-conan-production
	1. Make sure the remote is reachable or,
	2. Disable it with 'conan remote disable <remote>' or,
	3. Use the '-nr/--no-remote' argument
	Then try again..
	exit status 1
	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	unableToConnectErrorMsgFound := extractLineWithErrorMsg(originalErrorMsg, ERR_UNABLE_TO_CONNECT_MSG_PREFIX)

	if len(unableToConnectErrorMsgFound) == 0 {
		return ""
	}

	conanHomeDir := GetConanHomeDir()
	logFilePath := GetConanLogFilePath()

	newErrMsg := strings.ReplaceAll(strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_REMOTE_FAILED_VAR, unableToConnectErrorMsgFound, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1),
		ERR_HANDLER_CONAN_HOME_DIR_VAR, conanHomeDir)

	return newErrMsg
}

// ********************* CONNECT REMOTE FAILED ***************************************

const ERR_CONNECT_REMOTE_FAILED_MSG_TEMPLATE string = `Error: Failed to connect to conan remote(s). Reason: invalid conan remote settings or network failure
* Root Cause: {CONNECT_REMOTE_FAILED_ERR_MSG}

* Possible ways to fix error are:
  - confirm conan remotes defined in {CONAN_HOME_DIR}/remotes.json have correct settings, e.g. valid URL
  - confirm conan remotes defined in {CONAN_HOME_DIR}/slt-remotes.json have correct settings, e.g. valid URL
  - confirm you can access the conan remotes using your network connection

* If the error persists, please contact the administrator of the conan remote(s) for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

func HandleConnectRemoteFailed(originalErrorMsg, newErrorMsgTemplate string) string {

	/*   ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	ERROR: Package 'simplicity-sdk/[>0]@silabs' not resolved: HTTPSConnectionPool(host='conan.silabs.net2', port=443): Max retries exceeded with url: /v1/ping (Caused by NameResolutionError("<urllib3.connection.HTTPSConnection object at 0x0000018E0DB76F50>: Failed to resolve 'conan.silabs.net2' ([Errno 11001] getaddrinfo failed)"))

	Unable to connect to remote public-conan-silabs-net=https://conan.silabs.net2
	1. Make sure the remote is reachable or,
	2. Disable it with 'conan remote disable <remote>' or,
	3. Use the '-nr/--no-remote' argument
	Then try again..

	---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	ERROR: Error loading conanfile at 'C:\dev\v6\repos\bluetooth-le\bluetooth_mesh\conanfile.py': HTTPSConnectionPool(host='conan.silabs.net2', port=443): Max retries exceeded with url: /v1/ping (Caused by NameResolutionError("<urllib3.connection.HTTPSConnection object at 0x0000021E2541DAD0>: Failed to resolve 'conan.silabs.net2' ([Errno 11001] getaddrinfo failed)"))

	Unable to connect to remote public-conan-silabs-net=https://conan.silabs.net2
	1. Make sure the remote is reachable or,
	2. Disable it with 'conan remote disable <remote>' or,
	3. Use the '-nr/--no-remote' argument
	Then try again.
	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	// iterate over error message and find package ID
	unableToConnectErrorMsgFound := extractLineWithErrorMsg(originalErrorMsg, ERR_UNABLE_TO_CONNECT_MSG_PREFIX)

	if len(unableToConnectErrorMsgFound) == 0 {
		return ""
	}

	conanHomeDir := GetConanHomeDir()
	logFilePath := GetConanLogFilePath()

	newErrMsg := strings.ReplaceAll(strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_REMOTE_FAILED_VAR, unableToConnectErrorMsgFound, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1),
		ERR_HANDLER_CONAN_HOME_DIR_VAR, conanHomeDir)

	return newErrMsg
}

// ********************* LOAD CONANFILE FAILED ***************************************
const ERR_LOAD_CONANFILE_FAILED_MSG_PREFIX string = "ERROR: Error loading conanfile"
const ERR_LOAD_CONANFILE_FAILED_MSG_SUFFIX string = "could not be resolved"
const ERR_LOAD_CONANFILE_FAILED_MSG_TEMPLATE string = `Error: failed to load package conanfile. Reason: Cannot resolve dependencies.
* Root Cause: {LOAD_CONANFILE_FAILED_ERR_MSG}

* Possible ways to fix error are:
  - confirm all required dependency packages are available in conan remotes.
  - provide any missing conan remotes in *.slt file or add them to {CONAN_HOME_DIR}/remotes.json (use cmd 'conan_engine remote add').
  
* If the error persists, please contact the administrator of the conan remote(s) for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

func HandleLoadConanfileFailed(originalErrorMsg, newErrorMsgTemplate string) string {

	/*   ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	ERROR: Error loading conanfile at 'C:\dev\v6\repos\bluetooth-le\bluetooth_mesh\conanfile.py': Version range '>=1.0.7' from requirement 'silabs_package_assistant/[>=1.0.7]@silabs' required by 'python_requires' could not be resolved
	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	loadConanfileErrorMsgFound := ""

	originalErrorMsg = strings.TrimSpace(originalErrorMsg)

	// iterate over error message and find error line; the line is returned
	// without any leading "details: "
	errorLine := extractLineWithErrorMsg(originalErrorMsg, ERR_LOAD_CONANFILE_FAILED_MSG_PREFIX)

	if len(errorLine) > 0 {
		cause := strings.TrimSpace(errorLine[len(ERROR_KEYWORD):])
		if len(cause) > 0 {
			loadConanfileErrorMsgFound = cause
		}
	}

	if len(loadConanfileErrorMsgFound) == 0 {
		return ""
	}

	conanHomeDir := GetConanHomeDir()
	logFilePath := GetConanLogFilePath()

	newErrMsg := strings.ReplaceAll(strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_LOAD_CONANFILE_VAR, loadConanfileErrorMsgFound, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1),
		ERR_HANDLER_CONAN_HOME_DIR_VAR, conanHomeDir)

	return newErrMsg
}

/*
Remove surrounding whitespace and a leading "details:" from a line of
an error message. SLT adds "details: " to the first line of the stderr
from an engine, so the same conan line may or may not have the prefix.

@param line a single line from an error message
@return line without surrounding whitespace and without a leading "details:"
*/
func stripDetailsPrefix(line string) string {
	line = strings.TrimSpace(line)
	if rest, found := strings.CutPrefix(line, ERR_DETAILS_PREFIX); found {
		return strings.TrimSpace(rest)
	}
	return line
}

/*
Indicate if any line of the error message starts with prefix, ignoring
case, surrounding whitespace and a leading "details:".

@param fullErrorMsg multi-line string with full error message
@param linePrefix prefix of line to find
@return true if a line starts with prefix; false otherwise
*/
func hasLineWithPrefixIgnoreCase(fullErrorMsg, linePrefix string) bool {
	prefixLc := strings.ToLower(linePrefix)
	scanner := bufio.NewScanner(strings.NewReader(fullErrorMsg))
	for scanner.Scan() {
		line := strings.ToLower(stripDetailsPrefix(scanner.Text()))
		if len(line) > 0 && strings.HasPrefix(line, prefixLc) {
			return true
		}
	}
	return false
}

/*
Iterate over full error message, line by line, to find line
that starts with prefix. A leading "details: " on a line is ignored.

@param fullErrorMsg multi-line string with full error message
@param errorLinePrefix string with prefix of line to find
@return on success, line with error matching prefix substring, without
any leading "details: "; on failure, empty string if line with prefix not found
*/
func extractLineWithErrorMsg(fullErrorMsg, errorLinePrefix string) string {
	if len(fullErrorMsg) > 0 {
		scanner := bufio.NewScanner(strings.NewReader(fullErrorMsg))
		for scanner.Scan() {
			line := stripDetailsPrefix(scanner.Text())
			if len(line) > 0 && strings.HasPrefix(line, errorLinePrefix) {
				return line
			}
		}
	}
	return ""
}

// *************************** VERSION CONFLICT *********************************

const ERR_VERSION_CONFLICT_KEY string = "version conflict"
// ERR_DETAILS_PREFIX is added by SLT to the first line of the stderr from an engine
const ERR_DETAILS_PREFIX string = "details:"
const ERR_VERSION_CONFLICT_MSG_PREFIX string = "ERROR: Version conflict:"
const ERR_VERSION_CONFLICT_ORIGINATES_PREFIX string = "Conflict originates"
const ERR_VERSION_CONFLICT_MSG_TEMPLATE string = `Error: version conflict of dependency package was detected. This can occur when two or more non-compatible versions of the same dependency package are required.
* Version Conflict: {PACKAGE_VERSION_CONFLICT}

* Possible ways to fix error are:
  1) install packages that require compatible versions of the same dependency package
  2) reorder install packages, so that packages that require specific version of dependency package (e.g. simplicity-sdk/2024.6.1) occur before packages that require version in range of dependency package (e.g. simplicity-sdk/2024.*)
  3) use the {conan_engine.exe dependencies --id <packageName> --show-progress --pretty-print} to identify dependencies of packages and find compatible versions

* If the error persists, please contact the administrator of the conan server(s) and its packages for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

func HandleVersionConflict(originalErrorMsg, newErrorMsgTemplate string) string {
	/*   ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	Error:
	could not compute dependencies: conan engine dependencies
	details: ERROR: Version conflict: sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025,include_prerelease]@silabs.
	exit status 1
	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	var versionConflictErrorMsgFound strings.Builder

	// iterate over error message and find package ID
	scanner := bufio.NewScanner(strings.NewReader(originalErrorMsg))
	for scanner.Scan() {
		// Strip out the potential "details: " blob
		line := stripDetailsPrefix(scanner.Text())

		// Continue processing if there's nothing to look at
		if len(line) <= 0 {
			continue
		}
		// Try to find the conflict line
		if versionConflictErrorMsgFound.Len() == 0 && strings.HasPrefix(line, ERR_VERSION_CONFLICT_MSG_PREFIX) {
			versionConflictErrorMsgFound.WriteString(strings.TrimSpace(line[len(ERR_VERSION_CONFLICT_MSG_PREFIX):]))
		} else if versionConflictErrorMsgFound.Len() > 0 && strings.HasPrefix(line, ERR_VERSION_CONFLICT_ORIGINATES_PREFIX) {
			versionConflictErrorMsgFound.WriteString("\n")
			versionConflictErrorMsgFound.WriteString(strings.TrimSpace(line))
			break // We're done if we found the origination
		}
	}

	if versionConflictErrorMsgFound.Len() == 0 {
		return ""
	}

	logFilePath := GetConanLogFilePath()
	newErrMsg := strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_VERSION_CONFLICT_VAR, versionConflictErrorMsgFound.String(), 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)

	return newErrMsg
}

// ************************** MODULE NOT FOUND **********************************

const ERR_MODULE_NOT_FOUND_KEY string = "modulenotfounderror"
const ERR_MODULE_NOT_FOUND_CFG_FILE_PATH_MSG_PREFIX string = "ERROR: Unable to load conanfile in"
const ERR_MODULE_NOT_FOUND_MSG_PREFIX string = "ModuleNotFoundError:"
const ERR_MODULE_NOT_FOUND_MSG_TEMPLATE string = `Error: module was not found for conan configuration file, which caused conan to fail to load configuration file
* Possible ways to fix error are:
  1) Install the missing module: {MISSING_MODULE_NAMED} 
    Note: SLT and the conan_engine only support the conan installation bundled with it. Custom installations of conan are not supported.
  2) Verify that the configuration file exists at {CONAN_CONFIG_FILE_PATH}

* For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

func HandleModuleNotFoundError(originalErrorMsg, newErrorMsgTemplate string) string {
	/*  ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
			Error:
			conan engine dependencies
			details: ERROR: Unable to load conanfile in /home/username/.silabs/slt/installs/conan/extensions/plugins/sign/sign.py
			File "<frozen importlib._bootstrap>", line 228, in _call_with_frames_removed
			File "/home/username/.silabs/slt/installs/conan/extensions/plugins/sign/sign.py", line 4, in <module>
			import ecdsa
			ModuleNotFoundError: No module named 'ecdsa'
			exit status 1
	  		---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
			ERROR: Unable to load conanfile in C:\Users\sasomalr\.conan2\extensions\plugins\sign\sign.py
			File "<frozen importlib._bootstrap>", line 228, in _call_with_frames_removed
			File "C:\Users\sasomalr\.conan2\extensions\plugins\sign\sign.py", line 5, in <module>
				from conans.model.recipe_ref import RecipeReference
			ModuleNotFoundError: No module named 'conans.model'
	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	cfgFilePath := ""
	cfgFilePathFound := false
	missingModuleName := ""
	missingModuleNameFound := false

	// iterate over error message and find module & config file path
	scanner := bufio.NewScanner(strings.NewReader(originalErrorMsg))
	for scanner.Scan() {
		line := stripDetailsPrefix(scanner.Text())
		if len(line) > 0 && strings.HasPrefix(line, ERR_MODULE_NOT_FOUND_CFG_FILE_PATH_MSG_PREFIX) {
			cfgFilePath = strings.TrimSpace(line[len(ERR_MODULE_NOT_FOUND_CFG_FILE_PATH_MSG_PREFIX):])
			cfgFilePathFound = true
		} else if len(line) > 0 && strings.HasPrefix(line, ERR_MODULE_NOT_FOUND_MSG_PREFIX) {
			missingModuleName = strings.TrimSpace(line[len(ERR_MODULE_NOT_FOUND_MSG_PREFIX):])
			missingModuleNameFound = true
		}
		if cfgFilePathFound && missingModuleNameFound {
			break
		}
	}

	if len(cfgFilePath) == 0 && len(missingModuleName) == 0 {
		return ""
	}

	logFilePath := GetConanLogFilePath()
	newErrMsg := strings.Replace(strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_CFG_FILE_PATH_VAR, cfgFilePath, 1),
		ERR_HANDLER_MISSING_MODULE_VAR, missingModuleName, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)

	return newErrMsg
}

// ************************* CORRUPTED FILE ***********************************

const ERR_CORRUPT_FILE_KEY string = "conanexception'> corrupted"
const ERR_CORRUPT_FILE_MSG_PREFIX string = "ERROR: Corrupted "
const ERR_CORRUPT_FILE_MSG_TEMPLATE string = `Error: corrupted file detected during installation.
* Error Details: {CORRUPT_PKG_ERR_MSG}

* Possible ways to fix error are:
  1) contact the administrator of the package to resolve issue
  2) use another available version of the package that is compatible with your installation

* For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

func HandleCorruptMissingFile(originalErrorMsg, newErrorMsgTemplate string) string {
	/*  ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
		   wisun/2.5: ERROR: Exception while getting package: 05401aa73bcbbc25d768ca46a2f9814f99b0bd43
		   wisun/2.5: ERROR: Exception: <class 'conan.errors.ConanException'> Corrupted wisun/2.5:05401aa73bcbbc25d768ca46a2f9814f99b0bd43 in 'wisun-conan-staging' remote: no conanmanifest.txt

		---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------

		ERROR: Corrupted wisun/2.5:05401aa73bcbbc25d768ca46a2f9814f99b0bd43 in 'wisun-conan-staging' remote: no conanmanifest.txt
		   ERROR: Missing prebuilt package for 'wisun/2.5'.
		   - You can try:
		   - List all available packages using 'conan list "{ref}:*" -r=remote'
		   - Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
		   - Try to build locally from sources using the '--build=wisun/2.5' argument
		   More Info at 'https://docs.conan.io/en/2/knowledge/faq.html#error-missing-prebuilt-package

	  	---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------

		   ======== Computing dependency graph ========
		   gecko-sdk/2024.6.0-0.dev@silabs: Not found in local cache, looking in remotes...
		   gecko-sdk/2024.6.0-0.dev@silabs: Checking remote: sidewalk-conan-development
		   gecko-sdk/2024.6.0-0.dev@silabs: Checking remote: sidewalk-conan-testing
		   gecko-sdk/2024.6.0-0.dev@silabs: Checking remote: sidewalk-conan-rainier
		   gecko-sdk/2024.6.0-0.dev@silabs: Checking remote: sidewalk-conan-stable
		   gecko-sdk/2024.6.0-0.dev@silabs: Checking remote: gsdk-conan-development
		   gecko-sdk/2024.6.0-0.dev@silabs: Downloaded recipe revision 09b3ddc1054a2238ee7c2690d805df25
		   Graph root
		       conanfile.py (sidewalk/None): /home/buildengineer/workspace/Package_Manager_conan/sidewalk/package/conanfile.py
		   Requirements
		       gecko-sdk/2024.6.0-0.dev@silabs#09b3ddc1054a2238ee7c2690d805df25 - Downloaded (gsdk-conan-development)

		   ======== Computing necessary packages ========
		   Requirements
		       gecko-sdk/2024.6.0-0.dev@silabs#09b3ddc1054a2238ee7c2690d805df25:da39a3ee5e6b4b0d3255bfef95601890afd80709#532e3a774df2c6a91a90417b59f4474c - Download (gsdk-conan-development)

		   ======== Installing packages ========

		   -------- Downloading 1 package --------
		   gecko-sdk/2024.6.0-0.dev@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'gsdk-conan-development'
		   gecko-sdk/2024.6.0-0.dev@silabs: ERROR: Exception while getting package: da39a3ee5e6b4b0d3255bfef95601890afd80709
		   gecko-sdk/2024.6.0-0.dev@silabs: ERROR: Exception: <class 'conans.errors.ConanException'> Corrupted gecko-sdk/2024.6.0-0.dev@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709 in 'gsdk-conan-development' remote: no conan_package.tgz
		   ERROR: Corrupted gecko-sdk/2024.6.0-0.dev@silabs:da39a3ee5e6b4b0d3255bfef95601890afd80709 in 'gsdk-conan-development' remote: no conan_package.tgz
		   script returned exit code 1

	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	corruptFileMsg := ""

	// iterate over error message and find module & config file path
	scanner := bufio.NewScanner(strings.NewReader(originalErrorMsg))
	for scanner.Scan() {
		line := stripDetailsPrefix(scanner.Text())
		if len(line) > 0 && strings.HasPrefix(line, ERR_CORRUPT_FILE_MSG_PREFIX) {
			corruptFileMsg = strings.TrimSpace(line[len(ERR_CORRUPT_FILE_MSG_PREFIX):])
			break
		}
	}

	if len(corruptFileMsg) == 0 {
		return ""
	}

	logFilePath := GetConanLogFilePath()
	newErrMsg := strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_CORRUPT_PKG_VAR, corruptFileMsg, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)

	return newErrMsg
}

// ************************ UNABLE TO FIND PKG ************************************

const ERR_UNABLE_TO_FIND_PKG_KEY string = "not resolved: unable to find"
const ERR_UNABLE_TO_FIND_PKG_MSG_TEMPLATE string = `Error: failed to find package '{SHORT_PKG_ID}'.
* Full Package ID: {FULL_PKG_ID}.

* Possible ways to fix error are:
  1) confirm package name, version and/or recipe revision are correct
  2) confirm package exists on conan server(s)

* If the error persists, please contact the administrator of the package(s) for assistance. 
For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

// Regex used identify 'not resolved: Version range' error statement
var ErrorHandlerNoFindPkgRegex *regexp.Regexp = regexp.MustCompile(`^[[:space:]]*ERROR: Package '(?P<shortPkgId>[[:print:]]+)' not resolved: Unable to find '(?P<fullPkgId>.+)' in remotes.$`)

func HandleUnableToFindPackage(originalErrorMsg, newErrorMsgTemplate string) string {
	/*  ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	ERROR: Package 'simplicity-sdk/2024.12.0-0.dev@silabs' not resolved: Unable to find 'simplicity-sdk/2024.12.0-0.dev@silabs#a81367765f19cf263d6b217b27c88ac3:da39a3ee5e6b4b0d3255bfef95601890afd80709#f8ce4a192053ec60e6b65f36b35eccb7' in remotes.
	[2024-07-25T13:11:58.515Z] 13:11:58.487863 common.go:40: exit status 1
	*/

	if len(originalErrorMsg) == 0 {
		return ""
	}
	shortPkgId := ""
	shortPkgIdFound := false
	fullPkgId := ""
	fullPkgIdFound := false
	// iterate over error message and find package ID
	scanner := bufio.NewScanner(strings.NewReader(originalErrorMsg))
	for scanner.Scan() {
		line := stripDetailsPrefix(scanner.Text())
		if len(line) > 0 {
			errorMsgSubexpValues := ErrorHandlerNoFindPkgRegex.FindStringSubmatch(line)
			if len(errorMsgSubexpValues) > 0 {
				// use regex to parse statement to extract pkgId
				errMsgCaptureGroupSubexpNames := ErrorHandlerNoFindPkgRegex.SubexpNames()
				// iterate over regex capturing groups
				for _, capGroupName := range errMsgCaptureGroupSubexpNames {
					// find capture group with state name
					index := ErrorHandlerNoFindPkgRegex.SubexpIndex(capGroupName)
					if index > -1 && len(strings.TrimSpace(errorMsgSubexpValues[index])) > 0 {
						// get extracted pkgId name
						pkgId := strings.TrimSpace(errorMsgSubexpValues[index])
						if len(pkgId) > 0 && strings.EqualFold(capGroupName, "shortPkgId") {
							shortPkgId = pkgId
							shortPkgIdFound = true
						} else if len(pkgId) > 0 && strings.EqualFold(capGroupName, "fullPkgId") {
							fullPkgId = pkgId
							fullPkgIdFound = true
						}
					}
					if shortPkgIdFound && fullPkgIdFound {
						break
					}
				}
			}
		}
	}

	if len(shortPkgId) == 0 && len(fullPkgId) == 0 {
		return ""
	}

	logFilePath := GetConanLogFilePath()

	newErrMsg := strings.Replace(strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_SHORT_PKG_ID_VAR, shortPkgId, 1),
		ERR_HANDLER_FULL_PKG_ID_VAR, fullPkgId, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)

	return newErrMsg
}

// ********************** EXTRACTING DOWNLOADED FILE **************************************

const ERR_EXTRACTING_DOWNLOADED_FILE_KEY string = "extracting downloaded file"
const ERR_EXTRACTING_DOWNLOADED_FILE_MSG_PREFIX string = "Error while extracting downloaded file"
const ERR_EXTRACTING_DOWNLOADED_FILE_MSG_WINDOWS_TEMPLATE string = `Error: Failed to extract downloaded file.
* Error Details: {EXTRACTED_FILE_ERR}

* Possible ways to fix error are:
  - Cause: on Windows OS, this error can occur when a package's archive has files with path lengths > 260 characters
    Solution #1: set SLT environment variable {ENV_VAR_SLT_UNC}=1 to enable UNC paths on Windows OS. Then try installing package again.
    Solution #2: enable setting 'LongPathsEnabled' = 1 in Windows Registry. Then try installing package again. 
  - Cause: invalid download
    Solution: try installing package again. If error persists, contact the administrator of the package to report issue
* For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`
const ERR_EXTRACTING_DOWNLOADED_FILE_MSG_UNIX_TEMPLATE string = `Error: Failed to extract downloaded file.
* Error Details: {EXTRACTED_FILE_ERR}

* Possible ways to fix error are:
  - Cause: invalid download
    Solution: try installing package again. If error persists, contact the administrator of the package to report issue

* For more details about the error, see the log file: {CONAN_HOME_LOG_PATH}`

func HandleExtractingDownloadedFile(originalErrorMsg, newErrorMsgTemplate string) string {
	/*  ---- EXAMPLE OF ORIGINAL ERROR ESSAGE ------
	Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'stable'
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

	*/
	if len(originalErrorMsg) == 0 {
		return ""
	}

	extractDownloadedFileErr := ""

	// iterate over output and search for error message
	scanner := bufio.NewScanner(strings.NewReader(originalErrorMsg))
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		errorIndex := strings.Index(line, ERR_EXTRACTING_DOWNLOADED_FILE_MSG_PREFIX)
		if errorIndex > -1 {
			extractDownloadedFileErr = strings.TrimSpace(line[errorIndex:])
			break
		}
	}

	if len(extractDownloadedFileErr) == 0 {
		return ""
	}

	logFilePath := GetConanLogFilePath()
	newErrMsg := strings.Replace(strings.Replace(strings.Replace(newErrorMsgTemplate,
		ERR_HANDLER_EXTRACT_FILE_VAR, extractDownloadedFileErr, 1),
		ERR_HANDLER_SLT_UNC_ENV_VAR, ENV_VAR_SLT_UNC, 1),
		ERR_HANDLER_LOG_PATH_VAR, logFilePath, 1)

	return newErrMsg
}

//=================== HELPER METHODS =====================

const ERROR_PKG_ID_LIST_PREFIX string = "  - "

func createPkgIdList(pkgIds *[]string, listItemPrefix string) string {
	// translate error message
	var pkgIdsList strings.Builder
	if len((*pkgIds)) > 0 {
		for _, pkgId := range *pkgIds {
			pkgIdsList.WriteString(listItemPrefix)
			pkgIdsList.WriteString(pkgId)
			pkgIdsList.WriteString(GetOsNewline())
		}
	}
	return pkgIdsList.String()
}
