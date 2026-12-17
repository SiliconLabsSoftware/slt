/*******************************************************************************
 * @file
 * @brief Checks on environment variables and transport security for Conan remotes.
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
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Error messages
const ERR_MSG_CONAN_REMOTES_INSECURE string = "Conan Remote URL Not Secure."
const ERR_MSG_CONAN_REMOTES_VERIFYSSL_FALSE string = "Conan Remote has flag 'verify_ssl' set to false."
const ERR_MSG_CONAN_ENV_VAR_VALID_PATH string = "Failed to validate path for environment variable."
const ERR_MSG_CONAN_ENV_VAR_RESOLVE_PATH string = "Failed to resolve path for environment variable."
const ERR_MSG_CONAN_ENV_VAR_PATH_NOT_DIR string = "Directory path should be set for environment variable."
const ERR_MSG_CONAN_ENV_VAR_REPORT_TMPLT string = "Error: %s | Cause: %v | Variable: %s | Path: %s\n"

// Unit Testing - global vars to capture values or inject values/errors
var TestSecurity_ConanRemotes *ConanRemoteJson = nil
var TestSecurity_Insecure_RemotesSkipped bool = false
var TestSecurity_EnvVar_ResolvePath_Err error = nil
var TestSecurity_EnvVar_AccessPath_Err error = nil
var TestSecurity_ReportErr_Msg string = ""

/*
Verify settings for security risks and report issues found
@return array of errors, where each error is a single problem; never nil
*/
func SecurityCheckWithDefaults() *[]error {
	// set default args
	externalRemotes := []string{}
	isAllowInsecureRemotes := false

	// execute with default args
	return SecurityCheck(&externalRemotes, isAllowInsecureRemotes)
}

/*
Verify settings for security risks and report issues found

@param isAllowInsecureRemotes when TRUE, do not verify conan
remotes have secure settings; when FALSE, verify conan remotes
have secure settings
@return array of errors, where each error is a single problem; never nil
*/
func SecurityCheckWithInsecureSetting(isAllowInsecureRemotes bool) *[]error {
	// set default args
	externalRemotes := []string{}

	// execute with default args
	return SecurityCheck(&externalRemotes, isAllowInsecureRemotes)
}

/*
Verify settings for security risks and report issues found

@param externalRemotes array of conan remotes from command,
.e.g. install cmd, to validate
@param isAllowInsecureRemotes when TRUE, do not verify conan
remotes have secure settings; when FALSE, verify conan remotes
have secure settings
@return array of errors, where each error is for either an
environment variable or conan remote.
*/
func SecurityCheck(externalRemotes *[]string, isAllowInsecureRemotes bool) *[]error {
	ConanLog("Security Check::Begin verification of env. variables and conan remotes.\nExternal Remotes: %v\nisAllowInsecureRemotes=%v",
		externalRemotes, isAllowInsecureRemotes)

	// array to capture errors found with env. vars and conan remotes
	errorsFound := []error{}

	// validate env variables and report issues
	verifyEnvironmentVariables(&errorsFound)

	// validate conan remotes, both external remotes provided by command or ones in remotes.json
	verifySecureRemotes(&errorsFound, externalRemotes, isAllowInsecureRemotes)

	return &errorsFound
}

/*
Verify valid values for conan engine environment variables.

@param errorsFound pointer to array to store error found with
environment variables used by conan engine
*/
func verifyEnvironmentVariables(errorsFound *[]error) {
	// gather array of env vars to verify
	envVars := []string{ENV_VAR_SLT_CONAN_HOME,
		ENV_VAR_SLT_CONAN_INSTALLATION,
		ENV_VAR_CONAN_ENGINE_CFG_RESOURCES,
	}
	ConanLog("Security Check::Do verification of environment variables.\nVariables: %v\n", envVars)

	// evaluate each env var for access errors
	for _, envVar := range envVars {
		path, exists := os.LookupEnv(envVar)
		if exists {
			// make path absolute
			path, absErr := filepath.Abs(path)

			// Unit testing: inject error for abs path
			if TestSecurity_EnvVar_ResolvePath_Err != nil {
				absErr = TestSecurity_EnvVar_ResolvePath_Err
			}

			// confirm path can be resolved to absolute path
			if absErr != nil {
				errMsg := fmt.Sprintf(ERR_MSG_CONAN_ENV_VAR_REPORT_TMPLT,
					ERR_MSG_CONAN_ENV_VAR_RESOLVE_PATH, absErr, envVar, path)
				err := errors.New(errMsg)
				ConanLog("Security Check::" + errMsg)
				*errorsFound = append(*errorsFound, err)
				continue
			}

			// check path for any access errors
			fileInfo, fileInfoErr := os.Stat(path)

			// Unit testing: inject access path error
			if TestSecurity_EnvVar_AccessPath_Err != nil {
				fileInfoErr = TestSecurity_EnvVar_AccessPath_Err
			}

			// evaluate for any errors
			if !errors.Is(fileInfoErr, nil) {
				errMsg := fmt.Sprintf(ERR_MSG_CONAN_ENV_VAR_REPORT_TMPLT,
					ERR_MSG_CONAN_ENV_VAR_VALID_PATH, fileInfoErr, envVar, path)
				ConanLog("Security Check::" + errMsg)
				err := errors.New(errMsg)
				*errorsFound = append(*errorsFound, err)
				continue
			}

			// confirm path is directory
			if fileInfo != nil && !fileInfo.IsDir() {
				errMsg := fmt.Sprintf("Error: %s | Variable: %s | Path: %s\n",
					ERR_MSG_CONAN_ENV_VAR_PATH_NOT_DIR, envVar, path)
				err := errors.New(errMsg)
				ConanLog("Security Check::" + errMsg)
				*errorsFound = append(*errorsFound, err)
				continue
			}
		}
	}
}

/*
Confirm conan remotes are secure when isAllowInsecureRemotes=false.
If isAllowInsecureRemotes=true, then skip verification of secure remotes

@param errorsFound pointer to array to store error found with
conan remotes that uses insecure (i.e. HTTP) connections
@param externalRemotes pointer to array of external conan
remote URLs
@param isAllowInsecureRemotes when false, verify remotes are secure;
when true, skip verification of secure remotes
*/
func verifySecureRemotes(errorsFound *[]error, externalRemotes *[]string, isAllowInsecureRemotes bool) {

	// verify conan remote URLs use HTTPS and if not, report issues
	if !isAllowInsecureRemotes {
		ConanLog("Security Check::isAllowInsecureRemotes=false - do verification of secure remotes.\n")

		if externalRemotes != nil && len(*externalRemotes) > 0 {
			verifyExternalRemotes(errorsFound, externalRemotes)
		} else {
			verifyRemotesInRemotesJson(errorsFound)
		}

	} else {
		ConanLog("Security Check::isAllowInsecureRemotes=true - skip verification of secure remotes.\n")
		// Unit test: set flag for tests
		TestSecurity_Insecure_RemotesSkipped = true
	}
}

/*
Verify external remotes use secure connections or not

@param errorsFound pointer to array to store error found with
conan remotes that uses insecure (i.e. HTTP) connections
@param externalRemotes pointer to array of external conan
remote URLs
*/
func verifyExternalRemotes(errorsFound *[]error, externalRemotes *[]string) {

	// check external remote URLs provided by command
	if externalRemotes != nil && len(*externalRemotes) > 0 {
		ConanLog("Security Check::Verify external conan remotes from command are secure.\nExternal Remotes: %v\n", *externalRemotes)

		// iterate over each remote URL
		for _, externalRemote := range *externalRemotes {
			// confirm non-empty URL
			if len(externalRemote) > 0 {
				// check URL for HTTPS connection
				isSecure := verifySecureConanRemote(externalRemote)
				// report insecure URLs
				if !isSecure {
					errMsg := fmt.Sprintf("Error: %s | URL: %s | Source: command\n",
						ERR_MSG_CONAN_REMOTES_INSECURE, externalRemote)
					ConanLog("Security Check::" + errMsg)
					*errorsFound = append(*errorsFound, errors.New(errMsg))
				}
			}
		}
	} else {
		ConanLog("Security Check::Zero external conan remotes provided from command.\n")
	}
}

var readRemotesJsonFn = readRemotesJson

/*
Verify conan remotes defined in remotes.json with CONAN_HOME
directory uses secure connection.

@param errorsFound pointer to array to store error found with
conan remotes that uses insecure (i.e. HTTP) connections
*/
func verifyRemotesInRemotesJson(errorsFound *[]error) {

	// load conan remotes from remotes.json
	conanRemotesData, _ := readRemotesJsonFn()

	if conanRemotesData != nil {
		// iterate over each conan remote
		for _, conanRemoteData := range *conanRemotesData {
			ConanLog("Security Check::Verify conan remote from remotes.json. Remote: %v\n", conanRemoteData)
			errMsgValue := ""
			// consider remote enabled==true when property is not set or explicity set to true
			isEnabled := conanRemoteData.Enabled == nil || (conanRemoteData.Enabled != nil && *conanRemoteData.Enabled)
			// consider remote disabled==true when property is explicity set to true
			isDisabled := (conanRemoteData.Disabled != nil && *conanRemoteData.Disabled)
			if isDisabled {
				// skip remote when disabled=true
				ConanLog("Security Check::Skip remote when disabled: %v\n", conanRemoteData)
				continue
			}
			// when remote is enabled, report when VerifySSL=false
			if isEnabled && !conanRemoteData.VerifySsl {
				errMsgValue = ERR_MSG_CONAN_REMOTES_VERIFYSSL_FALSE
			}

			// confirm remote URL uses HTTPS
			if isEnabled && !verifySecureConanRemote(conanRemoteData.Url) {
				errMsgValue = ERR_MSG_CONAN_REMOTES_INSECURE
			}
			// create error for issue
			if len(errMsgValue) > 0 {
				errMsg := fmt.Sprintf("Error: %s | Remote Name: %s | URL: %s | Source: remotes.json\n",
					errMsgValue, conanRemoteData.Name, conanRemoteData.Url)
				ConanLog("Security Check::" + errMsg)
				*errorsFound = append(*errorsFound, errors.New(errMsg))
			}
		}
	} else {
		ConanLog("Security Check::Conan remotes data returned from remotes.json was nil")
	}
}

/*
Verify conan remote URL uses HTTPS protocol

@param remoteUrl conan remote URL to verify
@return true if URL uses HTTPS protocol; false otherwise
*/
func verifySecureConanRemote(remoteUrl string) bool {
	if len(remoteUrl) == 0 {
		return false
	}
	ConanLog("Security Check::Verify secure conan remote uses HTTPS: %s", remoteUrl)

	return strings.HasPrefix(strings.ToLower(remoteUrl), "https")
}

/*
Write error message to stderr about security errors found.

@param secErrors pointer to array contains errors found with
conan remotes that uses insecure (i.e. HTTP) connections or
invalid environment variable values
*/
func ReportSecurityErrors(secErrors *[]error) {
	// confirm errors exists
	if secErrors != nil && len(*secErrors) > 0 {
		ConanLog("Security Check::%v errors to report.\n", len(*secErrors))

		envVarErrors := []error{}
		conanRemoteErrors := []error{}
		splityErrorByType(secErrors, &envVarErrors, &conanRemoteErrors)

		ConanLog("Security Check::Build error message.\n")

		// create error message
		var sb strings.Builder
		// Title
		createReportTitle(&sb, len(*secErrors))
		// Env Vars
		createReportEnvVarSection(&sb, &envVarErrors)
		// Conan Remotes
		createReportConanRemotesSection(&sb, &conanRemoteErrors)

		if len(TestSecurity_ReportErr_Msg) > 0 {
			TestSecurity_ReportErr_Msg = sb.String()
		}

		ConanLog("Security Check::Report errors found to user.\n%s\n", sb.String())

		fmt.Fprintln(os.Stderr, sb.String())
	} else {
		ConanLog("Security Check::Zero errors to report.\n")
	}
}

/*
Split up errors by type and store in provided arrays

@param secErrors pointer to array contains errors found with
conan remotes that uses insecure (i.e. HTTP) connections or
invalid environment variable values
@param envVarErrors pointer to array to store errors found
for invalid environment variable values
@param conanRemoteErrors pointer to array to store errors
found for conan remotes that uses insecure
*/
func splityErrorByType(secErrors *[]error, envVarErrors *[]error, conanRemoteErrors *[]error) {
	if secErrors != nil && len(*secErrors) > 0 {
		ConanLog("Security Check::split up errors by type.\n")

		// loop over errors and organize errors by type: env var or conan remotes
		for _, anErr := range *secErrors {
			// conan remote
			if strings.Contains(anErr.Error(), ERR_MSG_CONAN_REMOTES_INSECURE) ||
				strings.Contains(anErr.Error(), ERR_MSG_CONAN_REMOTES_VERIFYSSL_FALSE) {
				*conanRemoteErrors = append(*conanRemoteErrors, anErr)
			} else {
				// env variable
				*envVarErrors = append(*envVarErrors, anErr)
			}
		}
	}
}

/*
Create message title for security report

@param sb string builder to append message
@param issuesCount count of security issues found
*/
func createReportTitle(sb *strings.Builder, issuesCount int) {

	// create title with instructions
	(*sb).WriteString("=== Security Errors ===\n* Please correct the ")
	// indicate total count of issues

	if issuesCount > 1 {
		(*sb).WriteString(strconv.Itoa(issuesCount))
		(*sb).WriteString(" errors found.")
	} else {
		(*sb).WriteString(strconv.Itoa(issuesCount))
		(*sb).WriteString(" error found.")
	}
	(*sb).WriteString(" Then execute the command again.\n\n")
}

/*
Create message about invalid environment variable values for security
report

@param sb string builder to append message
@param conanRemoteErrors pointer to array with errors
about invalid environment variable values
*/
func createReportEnvVarSection(sb *strings.Builder, envVarErrors *[]error) {
	//var sb strings.Builder
	if len(*envVarErrors) > 0 {
		// Title
		(*sb).WriteString("--- Environment Variables ---\n")
		// list of errors
		for _, envVarErr := range *envVarErrors {
			(*sb).WriteString("  - ")
			(*sb).WriteString(envVarErr.Error())
		}
		(*sb).WriteString("\n")
	}
}

/*
Create message about insecure conan remotes for security
report

@param sb string builder to append message
@param conanRemoteErrors pointer to array with errors
about insecure conan remotes
*/
func createReportConanRemotesSection(sb *strings.Builder, conanRemoteErrors *[]error) {
	if len(*conanRemoteErrors) > 0 {
		// Title
		(*sb).WriteString("--- Conan Remotes ---\n")
		(*sb).WriteString("* Conan remotes with HTTPS URLs and setting Verify_SSL=true are encouraged.\n")
		(*sb).WriteString("* To use conan remotes with HTTP URLs or Verify_SSL=false, you may use flag --insecure when executing command.\n")
		(*sb).WriteString("* By using the flag --insecure, you acknowledge and accept the potential risks of using insecure connections.\n")
		// list of errors
		for _, conanRemoteErrors := range *conanRemoteErrors {
			(*sb).WriteString("  - ")
			(*sb).WriteString(conanRemoteErrors.Error())
		}
		(*sb).WriteString("\n")
	}
}
