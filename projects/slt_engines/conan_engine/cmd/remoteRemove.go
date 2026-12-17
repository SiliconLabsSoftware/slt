/*******************************************************************************
 * @file
 * @brief Removal of Conan remotes by name or URL.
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
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// remoteRemoveCmd represents the [remote remove] command
var remoteRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove remotes.",
	Long:  `Remove the remotes matching a pattern in the Conan remote registry.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE REMOVE COMMAND ==========================")
		// indicate output written to stdout/stderr
		isSupressOutput := false
		return ExecuteRemoteRemoveCmd(RemoteRemoveName, RemoteRemoveUrl, isSupressOutput, nil, nil)
	},
}

// args - required - input
var RemoteRemoveName string
var RemoteRemoveUrl string

// GLOBAL VARS
// Writers used to print progress statements to stdout
var RemoteRemoveProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var RemoteRemoveProgressStderrWriters []io.Writer = []io.Writer{}

// UNIT TEST - Global vars to capture data
// for tests during command execution
var TestRemotesRemove_CmdArgs string
var TestRemotesRemove_BuildCmdArgsError string
var TestRemotesRemove_CmdOutputError string
var TestRemotesRemove_CmdOutputStatus string
var TestRemotesRemove_ProgressStdout_Logger strings.Builder
var TestRemotesRemove_ProgressStderr_Logger strings.Builder

// VALIDATION MSGS
const REMOTE_RM_MSG_BUILD_CMD_ERR_TMPL string = "Error building args for 'Remote Remove' command.\nArgs: %v\nError: %v\n"
const REMOTE_RM_MSG_EXECUTE_CMD_ERR_TMPL string = "Error executing 'Remote Remove' command. Error: %v\n"
const REMOTE_RM_MSG_MISSING_NAME_ERR string = "remote remove sub-command is missing required argument 'name'"
const ERR_MSG_REMOTE_RM_NO_NAME_FOR_URL string = "Error: no remote name found for URL '%v'. Please use command 'remote list' to list registered conan remotes.\n"

// OUTPUT MSGS
const REMOTE_RM_MSG_ERR_KEYWORD string = "ERROR"
const REMOTE_RM_MSG_FAILED_RM_KEYWORD string = "removed remotes"
const REMOTE_RM_MSG_SUCCESS_RM_NAME_TMPL string = "Success. Remote was removed. Name=%s"
const REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL string = "Success. Remote was removed. Name=%s / URL=%s"
const REMOTE_RM_MSG_UNEXPECTED_STATUS_TMPL string = "Unexpected result removing remote '%s'. Result: %s"

func init() {
	//Required
	remoteRemoveCmd.Flags().StringVar(&RemoteRemoveName, "name", "", "Name of the remote to remove. The pattern uses 'fnmatch' style wildcards.")
	remoteRemoveCmd.Flags().StringVar(&RemoteRemoveUrl, "url", "", "URL of the remote to remove.")
	remoteRemoveCmd.MarkFlagsOneRequired("name", "url")
}

func ExecuteRemoteRemoveCmd(remoteName string, remoteUrl string, isSuppressOutput bool,
	outputForOtherCmd *strings.Builder, errorForOtherCmd *strings.Builder) error {

	ConanLog("Begin executing 'Remote Remove' command\n")

	// used to report progress to user. current not enabled
	RemoteRemoveProgressStdoutWriters = append(RemoteRemoveProgressStdoutWriters, os.Stdout)

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	InitializeConanHomeDir()

	// use URL to find remote name
	if len(remoteName) == 0 && len(remoteUrl) > 0 {
		ConanLog("Search for remote by URL: %s\n", RemoteRemoveUrl)

		name, findRemoteNameErr := findRemoteNameByUrl(RemoteRemoveUrl)

		// failed to find remote name
		if findRemoteNameErr != nil {
			// log and report error
			showEmptyResult := false
			ReportExecuteCmdError(findRemoteNameErr, showEmptyResult)
			return nil
		}

		// success. set remote name
		if len(name) > 0 {
			remoteName = name
			ConanLog("Set remote name='%s'\n", remoteName)
		} else {
			// name not found. log and report error
			showEmptyResult := false
			noNameErr := fmt.Errorf(ERR_MSG_REMOTE_RM_NO_NAME_FOR_URL, remoteUrl)
			ReportExecuteCmdError(noNameErr, showEmptyResult)
			return nil
		}
	}

	// BUILD command with args
	var cmdArgs []string
	if err := BuildConanRemoteRemoveCmd(&cmdArgs, remoteName); err != nil {
		errMsg := fmt.Sprintf(REMOTE_RM_MSG_BUILD_CMD_ERR_TMPL, strings.Join(cmdArgs, " "), err.Error())
		ConanLogError(errMsg)

		if len(TestRemotesRemove_BuildCmdArgsError) > 0 {
			TestRemotesRemove_BuildCmdArgsError = errMsg
		}
		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(err.Error())
		}
		if isSuppressOutput {
			return nil
		}
		return err
	}

	ConanLog("Cmd Args: %v\n", cmdArgs)

	// Unit Test: capture args for tests
	if len(TestRemotesRemove_CmdArgs) > 0 {
		TestRemotesRemove_CmdArgs = strings.Join(cmdArgs, " ")
	}

	// leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	// process command output to determine success/failure status
	cmdOutput, cmdOutputErr := processRemoteRemoveOutput(cmdStdoutStderr, cmdExecuteError, remoteName, remoteUrl)

	//cmdStdoutStderr, cmdError := ExecuteConanCmd(&cmdBldr)
	if cmdOutputErr != nil {
		if len(TestRemotesRemove_CmdOutputError) > 0 {
			TestRemotesRemove_CmdOutputError = cmdOutputErr.Error()
		}
		// log and report error
		if !isSuppressOutput {
			showEmptyResult := false
			ReportExecuteCmdError(cmdOutputErr, showEmptyResult)
		}
		ConanLogError(REMOTE_RM_MSG_EXECUTE_CMD_ERR_TMPL, cmdOutputErr)

		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(cmdOutputErr.Error())
		}

		return nil
	}
	ConanLog("Conan 'Remote Remove' output: %v\n", cmdOutput)

	if len(TestRemotesRemove_CmdOutputStatus) > 0 {
		TestRemotesRemove_CmdOutputStatus = cmdOutput
	}

	if outputForOtherCmd != nil {
		outputForOtherCmd.WriteString(cmdOutput)
	}

	if !isSuppressOutput {
		fmt.Println(cmdOutput)
	}

	return nil
}

/*
Build command with args
@param cmdArgs array to store command arguments
@param remoteName string with remote name to remove
@return nil on success; error on failure
*/
func BuildConanRemoteRemoveCmd(cmdArgs *[]string, remoteName string) error {
	//confirm required input is provided
	if len(remoteName) == 0 {
		return errors.New(REMOTE_RM_MSG_MISSING_NAME_ERR)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "remote", "remove")

	// remote name is last arg
	if len(remoteName) > 0 {
		*cmdArgs = append(*cmdArgs, remoteName)
	}

	return nil
}

/*
Process the output from {conan.exe remote remove} command. Convert
conan output to user-friendly output

@param rmRemoteStatus output from {conan.exe remote remove} command
@param rmRemoteStatusErr error from {conan.exe remote remove} command
@param remoteName name of remote
@param remoteUrl URL for the remote
@return pair of string and error; on success, string has user-friendly
output status and nil for error; on failure, string is empty-string
and error has cause for failure.
*/

func processRemoteRemoveOutput(rmRemoteStatus string, rmRemoteStatusErr error, remoteName string, remoteUrl string) (string, error) {

	// verify if cmd error/status output has error keyword
	errorMsg := ""

	// check for ERROR keyword in cmd Error or cmd status
	hasErr := rmRemoteStatusErr != nil &&
		strings.Contains(strings.ToLower(rmRemoteStatusErr.Error()), strings.ToLower(REMOTE_RM_MSG_ERR_KEYWORD))
	hasStatusErr := strings.Contains(strings.ToLower(rmRemoteStatus), strings.ToLower(REMOTE_RM_MSG_ERR_KEYWORD))

	// set error msg
	if hasErr {
		errorMsg = rmRemoteStatusErr.Error()
	} else if hasStatusErr {
		errorMsg = rmRemoteStatus
	}

	// ERROR -  report error occurred
	if len(errorMsg) > 0 {
		// provide error message as-is
		return "", fmt.Errorf("%s", errorMsg)

	} else if rmRemoteStatusErr != nil {
		// provide status with cmd error occurred removing remote
		return "", rmRemoteStatusErr
	}

	// SUCCESS - confirm remote was removed successfully
	addRemoteStatusLc := strings.ToLower(rmRemoteStatus)
	isSuccess := strings.Contains(addRemoteStatusLc, REMOTE_RM_MSG_FAILED_RM_KEYWORD) &&
		strings.Contains(addRemoteStatusLc, strings.ToLower(remoteName))

	if isSuccess {
		if len(remoteUrl) > 0 {
			return fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, remoteName, remoteUrl), nil
		} else {
			url := extractUrlFromRemoveCmdOutput(remoteName, rmRemoteStatus)
			if len(url) > 0 {
				return fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, remoteName, url), nil
			} else {
				return fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_TMPL, remoteName), nil
			}
		}
	}

	// UNEXPECTED indicate unexpected status removing remote
	return fmt.Sprintf(REMOTE_RM_MSG_UNEXPECTED_STATUS_TMPL, remoteName, rmRemoteStatus), nil
}

/*
Extract URL from {conan remote remove <remoteName>} output
Output Example:
Removed remotes:
studio-conan-development: https://domain/conan/repo/studio-conan-dev [Verify SSL: True, Enabled: True]

@param remoteName name of remote
@param output command output
@return on success, URL of remote; on failure, empty string
*/
func extractUrlFromRemoveCmdOutput(remoteName string, output string) string {
	if len(output) == 0 || len(remoteName) == 0 {
		return ""
	}

	// get index for start of remoteName
	startIndex := strings.Index(output, remoteName)
	// get index for '[' after URL
	endIndex := strings.Index(output, "[")

	if startIndex > -1 {
		// adjust index to be position after remoteName plus ":" char. this is where URL begins
		startIndex = startIndex + len(remoteName) + 1
	}

	// confirm valid indices
	areAllIndicesValid := startIndex > -1 && startIndex < len(output) &&
		endIndex > -1 && endIndex > startIndex && endIndex < len(output)

	// extract URL from output
	if areAllIndicesValid {
		url := output[startIndex:endIndex]

		if len(url) > 0 {
			return strings.TrimSpace(url)
		}
	}

	// no URL extracted
	return ""
}

/*
Find remote name for given URL
NB: this retrieves remotes from {CONAN_HOME_DIR}/remotes.json to find
matching URL and its remote name
@param remoteUrl URL for the remote
@return (1) on success, remote name and nil for error; (2) on failure,
empty string for remote name and nil for error; (3) on error, empty
string for remote name and cause for error
*/
func findRemoteNameByUrl(remoteUrl string) (string, error) {

	// get remotes from {CONAN_HOME_DIR}/remotes.json
	conanRemotes, conanRemotesErr := GetRemotesFromRemotesJson()

	// check for errors
	if conanRemotesErr != nil {
		outputErr := fmt.Errorf(ERR_MSG_REMOTELIST_FAIL_GET_JSON, conanRemotesErr)
		return "", outputErr
	}

	// loop over remotes to find matching URL and return name
	for _, conanRemote := range *conanRemotes {
		if len(conanRemote.Url) > 0 && strings.EqualFold(conanRemote.Url, remoteUrl) {
			ConanLog("Found remote in remotes.json. Remote: %v\n", conanRemote)
			return conanRemote.Name, nil
		}
	}

	// no remote with matching URL
	return "", nil
}
