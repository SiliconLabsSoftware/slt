/*******************************************************************************
 * @file
 * @brief Updates to the configuration of an existing Conan remote.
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

// remoteUpdateCmd represents the [remote update] command
var remoteUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a remote.",
	Long:  `Update the remotes matching a pattern in the Conan remote registry.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE UPDATE COMMAND ==========================")
		// indicate output written to stdout/stderr
		testRemoteUpdate := CreateDefaultTestRemoteUpdate()
		isSupressOutput := false
		isInitialize := true
		return ExecuteRemoteUpdateCmd(remoteName, RemoteUpdateUrl,
			RemoteUpdateSecure, RemoteUpdateInsecure, isInitialize, isSupressOutput,
			nil, nil, testRemoteUpdate)
		/*InitializeConanHomeDir()

		var cmdArgs []string
		if err := BuildConanRemoteUpdateCmd(&cmdArgs, args); err != nil {
			return err
		}
		cmdStdoutStderr, cmdError := ExecuteConanCmd(&cmdArgs)
		if cmdError != nil {
			return cmdError
		}
		fmt.Println(cmdStdoutStderr)
		return nil*/
	},
}

// args - required - input
var remoteName string

// args - optional - input
var RemoteUpdateUrl string
var RemoteUpdateSecure bool
var RemoteUpdateInsecure bool

type TestRemoteUpdate struct {
	TestRemotesUpdate_CmdArgs               string
	TestRemotesUpdate_BuildCmdArgsError     string
	TestRemotesUpdate_CmdOutputError        string
	TestRemotesUpdate_CmdOutputStatus       string
	TestRemotesUpdate_ProgressStdout_Logger strings.Builder
	TestRemotesUpdate_ProgressStderr_Logger strings.Builder
}

func CreateDefaultTestRemoteUpdate() *TestRemoteUpdate {
	return &TestRemoteUpdate{
		TestRemotesUpdate_CmdArgs:               "",
		TestRemotesUpdate_BuildCmdArgsError:     "",
		TestRemotesUpdate_CmdOutputError:        "",
		TestRemotesUpdate_CmdOutputStatus:       "",
		TestRemotesUpdate_ProgressStdout_Logger: strings.Builder{},
		TestRemotesUpdate_ProgressStderr_Logger: strings.Builder{},
	}
}

// GLOBAL VARS
// Writers used to print progress statements to stdout
var RemoteUpdateProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var RemoteUpdateProgressStderrWriters []io.Writer = []io.Writer{}

// Error Messages
const ERR_MSG_REMOTE_UPDATE_MISSING_ARG_VALUE string = "Error: 'remote update' is missing required arguments: %s. Specify --name=<name> --url=<URL>"

// VALIDATION MSGS
const REMOTE_UPDATE_MSG_DOES_NOT_EXIST string = "doesn't exist"

//const REMOTE_UPDATE_MSG_MISSING_NAME_ERR string = "'remote add' cmd is missing required argument 'name': -name=<name> -url=<URL>"
//const REMOTE_UPDATE_MSG_MISSING_URL_ERR string = "'remote add' cmd is missing required argument 'url': -name=<name> -url=<URL>"

// OUTPUT MSGS
const REMOTE_UPDATE_MSG_SUCCESS_ADD_TMPL string = "Success. Remote was updated. Name=%s | URL=%s | Secure=%t | Insecure=%t"

const REMOTE_UPDATE_MSG_DOES_NOT_EXIST_TMPL string = `Warning. Remote '%s' does not exist. 
Confirm the remote name is correct; use command {conan_engine remote list} to view existing remotes. 
If it should be a new remote, add it using command {conan_engine remote add --name %s --url %s}`

//const REMOTE_UPDATE_MSG_SAME_NAME_TMPL string = "Warning. Remote name '%s' already exists in remotes and was not modified. Please choose another remote name for URL=%s"

func init() {
	//Required
	remoteUpdateCmd.Flags().StringVar(&remoteName, "name", "", "Pattern of the remote/s to update. The pattern uses 'fnmatch' style wildcards.")
	remoteUpdateCmd.MarkFlagRequired("name")
	//Optional - Input
	remoteUpdateCmd.Flags().StringVar(&RemoteUpdateUrl, "url", "", "New url for the remote")
	remoteUpdateCmd.MarkFlagRequired("url")
	remoteUpdateCmd.Flags().BoolVar(&RemoteUpdateSecure, "secure", false, "Don't allow insecure server connections when using SSL")
	remoteUpdateCmd.Flags().BoolVar(&RemoteUpdateInsecure, "insecure", false, "Allow insecure server connections when using SSL")
	remoteUpdateCmd.MarkFlagsMutuallyExclusive("secure", "insecure")
}

// function pointers: used by unit tests to trigger testing of errors
var (
	processRemoteUpdateCmdOutput = processRemoteUpdateOutput
)

/*
Execute conan {remote update} command.
*/
func ExecuteRemoteUpdateCmd(remoteName string, remoteUrl string, remoteSecure bool,
	remoteInsecure bool, isInitialize bool, isSuppressOutput bool,
	outputForOtherCmd *strings.Builder, errorForOtherCmd *strings.Builder,
	testRemoteUpdate *TestRemoteUpdate) error {

	ConanLog("Begin executing 'remote update' command\n")

	// used to report progress to user. current not enabled
	RemoteUpdateProgressStdoutWriters = append(RemoteUpdateProgressStdoutWriters, os.Stdout)

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	if isInitialize {
		InitializeConanHomeDir()
	}

	// BUILD command with args
	var cmdArgs []string
	if err := BuildConanRemoteUpdateCmd(&cmdArgs, remoteName, remoteUrl, remoteSecure, remoteInsecure); err != nil {
		argsAndErrMsg := fmt.Sprintf("Args: %v\nError: %v", strings.Join(cmdArgs, " "), err.Error())
		ConanLogError("Error building args for 'remote update' command.\n%v\n", argsAndErrMsg)
		if len((*testRemoteUpdate).TestRemotesUpdate_BuildCmdArgsError) > 0 {
			(*testRemoteUpdate).TestRemotesUpdate_BuildCmdArgsError = argsAndErrMsg
		}
		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(err.Error())
		}
		if isSuppressOutput {
			return nil
		}
		return err
	}

	ConanLog("Conan 'Remote Update' args: %v\n", cmdArgs)

	// Unit Test: capture args for tests
	if len((*testRemoteUpdate).TestRemotesUpdate_CmdArgs) > 0 {
		(*testRemoteUpdate).TestRemotesUpdate_CmdArgs = strings.Join(cmdArgs, " ")
	}

	// leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener

	// EXECUTE conan command
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)
	if cmdExecuteError != nil {
		ConanLogError("Conan 'Remote Update' cmd execution error: %v\n", cmdExecuteError)
		return cmdExecuteError

	}

	// PROCESS output and error
	cmdOutput, cmdOutputErr := processRemoteUpdateCmdOutput(cmdStdoutStderr,
		cmdExecuteError, remoteName, remoteUrl, remoteSecure, remoteInsecure)

	// REPORT error
	if cmdOutputErr != nil {
		if len((*testRemoteUpdate).TestRemotesUpdate_CmdOutputError) > 0 {
			(*testRemoteUpdate).TestRemotesUpdate_CmdOutputError = cmdOutputErr.Error()
		}
		// log and report error
		if !isSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdOutputErr, showEmptyResult)
		}
		ConanLogError("Error executing 'remote update' command. Error: %v\n", cmdOutputErr)

		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(cmdOutputErr.Error())
		}

		return nil
	}

	ConanLog("Conan 'Remote Update' output: %v\n", cmdOutput)

	if len((*testRemoteUpdate).TestRemotesUpdate_CmdOutputStatus) > 0 {
		(*testRemoteUpdate).TestRemotesUpdate_CmdOutputStatus = cmdOutput
	}

	if outputForOtherCmd != nil {
		outputForOtherCmd.WriteString(cmdOutput)
	}

	// REPORT output status
	if !isSuppressOutput {
		fmt.Println(cmdOutput)
	}

	return nil
}

/*
Build args for command {conan remote update --url <remoteURL> <remoteName>}

@param cmdArgs array to add args
@param remoteName name of remote to update
@param remoteUrl URL of remote to update
@param remoteSecure true if remote attribute 'verify_ssl=true'
@param remoteInsecure true if remote attribute 'verify_ssl=false'
*/
func BuildConanRemoteUpdateCmd(cmdArgs *[]string, remoteName, remoteUrl string,
	remoteSecure, remoteInsecure bool) error {

	//confirm required input is provided
	if len(remoteName) == 0 {
		errMsg := fmt.Sprintf(ERR_MSG_REMOTE_UPDATE_MISSING_ARG_VALUE, "name")
		return errors.New(errMsg)
	}

	if len(remoteUrl) == 0 {
		errMsg := fmt.Sprintf(ERR_MSG_REMOTE_UPDATE_MISSING_ARG_VALUE, "url")
		return errors.New(errMsg)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "remote", "update")

	if len(remoteUrl) > 0 {
		*cmdArgs = append(*cmdArgs, "--url", remoteUrl)
	}

	if remoteSecure {
		*cmdArgs = append(*cmdArgs, "--secure")
	}

	if remoteInsecure {
		*cmdArgs = append(*cmdArgs, "--insecure")
	}

	// remote is last arg
	if len(remoteName) > 0 {
		*cmdArgs = append(*cmdArgs, remoteName)
	}

	return nil
}

/*
Process the output from {conan.exe remote update} command. Convert
conan output to user-friendly output

@param updateRemoteStatus output from {conan.exe remote update} command
@param updateRemoteStatusErr error from {conan.exe remote update} command
@param remoteName name of remote
@param remoteUrl URL for the remote
@return pair of string and error; on success, string has user-friendly
output status and nil for error; on failure, string is empty-string
and error has cause for failure.
*/

func processRemoteUpdateOutput(updateRemoteStatus string, updateRemoteStatusErr error,
	remoteName string, remoteUrl string, isSecure bool, isInsecure bool) (string, error) {

	// check error indicates remote does not exists
	isNotExists := false
	if updateRemoteStatusErr != nil && strings.Contains(strings.ToLower(updateRemoteStatusErr.Error()), REMOTE_UPDATE_MSG_DOES_NOT_EXIST) {
		isNotExists = true
	}
	// check status output indicates remote does not exists
	if !isNotExists && strings.Contains(strings.ToLower(updateRemoteStatus), REMOTE_UPDATE_MSG_DOES_NOT_EXIST) {
		isNotExists = true
	}

	if isNotExists {
		return fmt.Sprintf(REMOTE_UPDATE_MSG_DOES_NOT_EXIST_TMPL, remoteName, remoteName, remoteUrl), nil

	} else if updateRemoteStatusErr != nil {
		// provide cmd error as-is
		return "", updateRemoteStatusErr
	} else if strings.Contains(strings.ToLower(updateRemoteStatus), "error") {
		// provide status with error in cmd output
		return "", errors.New(updateRemoteStatus)
	}

	// indicate success updating remote
	// when updateRemoteStatus is empty string or does not contain error keyword, it indicates success
	return fmt.Sprintf(REMOTE_UPDATE_MSG_SUCCESS_ADD_TMPL, remoteName, remoteUrl, isSecure, isInsecure), nil
}
