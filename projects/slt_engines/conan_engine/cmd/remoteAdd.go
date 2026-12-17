/*******************************************************************************
 * @file
 * @brief Addition of named Conan package remotes.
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

// remoteAddCmd represents the [remote add] subcommand
var remoteAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a remote",
	Long:  `Add a remote repository to the Conan remote registry.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE ADD COMMAND ==========================")
		// indicate output written to stdout/stderr
		isSupressOutput := false
		isInitialize := true
		return ExecuteRemoteAddCmd(RemoteAddName, RemoteAddUrl, isInitialize, isSupressOutput, nil, nil)
		/*InitializeConanHomeDir()

		var cmdBldr []string
		if err := BuildConanRemoteAddCmd(&cmdBldr, args); err != nil {
			return err
		}
		cmdStdoutStderr, cmdError := ExecuteConanCmd(&cmdBldr)
		if cmdError != nil {
			return cmdError
		}
		fmt.Println(cmdStdoutStderr)
		return nil*/
	},
}

// args - required - input
var RemoteAddName string
var RemoteAddUrl string

// args - optional -input
//var RemoteAddShowProgress bool

//var RemoteAddIsSubCmd bool

// args - optional - output
//var remoteAddVerbose string

// GLOBAL VARS
// Writers used to print progress statements to stdout
var RemoteAddProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var RemoteAddProgressStderrWriters []io.Writer = []io.Writer{}

// UNIT TEST - Global vars to capture data
// for tests during command execution
var TestRemotesAdd_CmdArgs string
var TestRemotesAdd_BuildCmdArgsError string
var TestRemotesAdd_CmdOutputError string
var TestRemotesAdd_CmdOutputStatus string
var TestRemotesAdd_ProgressStdout_Logger strings.Builder
var TestRemotesAdd_ProgressStderr_Logger strings.Builder

// VALIDATION MSGS
const REMOTE_ADD_MSG_ALREADY_EXIST string = "already exist"
const REMOTE_ADD_MSG_MISSING_NAME_ERR string = "'remote add' cmd is missing required argument 'name': --name=<name> --url=<URL>"
const REMOTE_ADD_MSG_MISSING_URL_ERR string = "'remote add' cmd is missing required argument 'url': --name=<name> --url=<URL>"

// OUTPUT MSGS
const REMOTE_ADD_MSG_SUCCESS_ADD_TMPL string = "Success. Remote was added. Name=%s | URL=%s"
const REMOTE_ADD_MSG_SAME_URL_TMPL string = "Warning. Remote URL '%s' already exists for remote '%s' and was not modified. Having different remotes with same URL is not recommended."
const REMOTE_ADD_MSG_SAME_NAME_TMPL string = "Warning. Remote name '%s' already exists in remotes and was not modified. Please choose another remote name for URL=%s"

func init() {
	//Required
	remoteAddCmd.Flags().StringVar(&RemoteAddName, "name", "", "Name of the remote to add")
	remoteAddCmd.Flags().StringVar(&RemoteAddUrl, "url", "", "Url of the remote")
	remoteAddCmd.MarkFlagRequired("name")
	remoteAddCmd.MarkFlagRequired("url")
	//Optional - Input
	//remoteAddCmd.Flags().BoolVar(&RemoteAddShowProgress, "showprogress", false, "Show progress of command")
	//remoteAddCmd.Flags().BoolVar(&RemoteAddIsSubCmd, "subcmd", false, "Indicate if remote add is executed by another command")
	// Optional - Output
	//remoteAddCmd.Flags().StringVar(&remoteAddVerbose, "v", "", "Level of detail of the output. See Conan -v option for more details")
}

func ExecuteRemoteAddCmd(remoteName string, remoteUrl string, isInitialize bool, isSuppressOutput bool,
	outputForOtherCmd *strings.Builder, errorForOtherCmd *strings.Builder) error {

	ConanLog("Begin executing 'remote add' command\n")

	// used to report progress to user. current not enabled
	RemoteAddProgressStdoutWriters = append(RemoteAddProgressStdoutWriters, os.Stdout)

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	if isInitialize {
		InitializeConanHomeDir()
	}

	// BUILD command with args
	var cmdArgs []string
	if err := BuildConanRemoteAddCmd(&cmdArgs, remoteName, remoteUrl); err != nil {
		argsAndErrMsg := fmt.Sprintf("Args: %v\nError: %v", strings.Join(cmdArgs, " "), err.Error())
		ConanLogError("Error building args for 'remote add' command.\n%v\n", argsAndErrMsg)
		if len(TestRemotesAdd_BuildCmdArgsError) > 0 {
			TestRemotesAdd_BuildCmdArgsError = argsAndErrMsg
		}
		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(err.Error())
		}
		if isSuppressOutput {
			return nil
		}
		return err
	}

	// Unit Test: capture args for tests
	if len(TestRemotesAdd_CmdArgs) > 0 {
		TestRemotesAdd_CmdArgs = strings.Join(cmdArgs, " ")
	}

	// leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	cmdOutput, cmdOutputErr := processRemoteAddOutput(cmdStdoutStderr, cmdExecuteError, remoteName, remoteUrl)

	//cmdStdoutStderr, cmdError := ExecuteConanCmd(&cmdBldr)
	if cmdOutputErr != nil {
		if len(TestRemotesAdd_CmdOutputError) > 0 {
			TestRemotesAdd_CmdOutputError = cmdOutputErr.Error()
		}
		// log and report error
		if !isSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdOutputErr, showEmptyResult)
		}
		ConanLogError("Error executing 'remote add' command. Error: %v\n", cmdOutputErr)

		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(cmdOutputErr.Error())
		}

		return nil
	}
	ConanLog("Conan 'Remote Add' output: %v\n", cmdOutput)

	if len(TestRemotesAdd_CmdOutputStatus) > 0 {
		TestRemotesAdd_CmdOutputStatus = cmdOutput
	}

	if outputForOtherCmd != nil {
		outputForOtherCmd.WriteString(cmdOutput)
	}

	if !isSuppressOutput {
		fmt.Println(cmdOutput)
	}

	return nil
}

func BuildConanRemoteAddCmd(cmdArgs *[]string, remoteName string, remoteUrl string) error {
	//confirm required input is provided
	if len(remoteName) == 0 {
		return errors.New(REMOTE_ADD_MSG_MISSING_NAME_ERR)
	}

	if len(remoteUrl) == 0 {
		return errors.New(REMOTE_ADD_MSG_MISSING_URL_ERR)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "remote", "add")

	// 'name url' are last 2 args
	*cmdArgs = append(*cmdArgs, remoteName, remoteUrl)

	return nil
}

/*
Process the output from {conan.exe remote add} command. Convert
conan output to user-friendly output

@param addRemoteStatus output from {conan.exe remote add} command
@param addRemoteStatusErr error from {conan.exe remote add} command
@param remoteName name of remote
@param remoteUrl URL for the remote
@return pair of string and error; on success, string has user-friendly
output status and nil for error; on failure, string is empty-string
and error has cause for failure.
*/

func processRemoteAddOutput(addRemoteStatus string, addRemoteStatusErr error, remoteName string, remoteUrl string) (string, error) {

	// verify if cmd error/status output indictes remote already exists
	existsMsg := ""
	isExists := false
	if addRemoteStatusErr != nil && strings.Contains(strings.ToLower(addRemoteStatusErr.Error()), REMOTE_ADD_MSG_ALREADY_EXIST) {
		existsMsg = addRemoteStatusErr.Error()
		isExists = true
	}
	if !isExists && strings.Contains(strings.ToLower(addRemoteStatus), REMOTE_ADD_MSG_ALREADY_EXIST) {
		existsMsg = addRemoteStatus
		isExists = true
	}

	if isExists {
		// provide status indicating remote name already exists
		existMsgLc := strings.ToLower(existsMsg)
		if strings.Contains(existMsgLc, remoteName) && !strings.Contains(existMsgLc, "url") {
			return "", fmt.Errorf(REMOTE_ADD_MSG_SAME_NAME_TMPL, remoteName, remoteUrl)
		}
		// provide status indicating remote URL already exists
		existingRemoteName := "in remotes.json"

		// existing remote name is surrounded by single quotes '. split by ' and extract name from 2nd position in array
		addRemoteStatusParts := strings.Split(existsMsg, "'")
		if len(addRemoteStatusParts) >= 2 {
			existingRemoteName = strings.TrimSpace(addRemoteStatusParts[1])
		}
		return fmt.Sprintf(REMOTE_ADD_MSG_SAME_URL_TMPL, remoteUrl, existingRemoteName), nil

	} else if addRemoteStatusErr != nil {
		// provide status with cmd error occurred adding remote
		return "", addRemoteStatusErr
	} else if strings.Contains(strings.ToLower(addRemoteStatus), "error") {
		// provide status with error in cmd output
		return addRemoteStatus, nil
	}

	// indicate success adding remote as new remote.
	// when addRemoteStatus is empty string or contains error keyword, it indicates success
	return fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, remoteName, remoteUrl), nil
}
