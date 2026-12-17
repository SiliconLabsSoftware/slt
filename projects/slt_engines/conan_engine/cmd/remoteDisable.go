/*******************************************************************************
 * @file
 * @brief Disabling Conan remotes matching a pattern.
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

// remoteDisableCmd represents the [remote disable] command
var remoteDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable all the remotes matching a pattern.",
	Long:  `Disable all the remotes matching a pattern in the Conan remote registry.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE DISABLE COMMAND ==========================")
		// indicate output written to stdout/stderr
		testRemoteDisable := CreateDefaultTestRemoteDisable()
		isSupressOutput := false
		isInitialize := true
		return ExecuteRemoteDisableCmd(RemoteDisableRemoteName, isInitialize,
			isSupressOutput, nil, nil, testRemoteDisable)

		/*InitializeConanHomeDir()

		var cmdArgs []string
		if err := BuildConanRemoteDisableCmd(&cmdArgs, args); err != nil {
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
var RemoteDisableRemoteName string

// GLOBAL VARS
// Writers used to print progress statements to stdout
var RemoteDisableProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var RemoteDisableProgressStderrWriters []io.Writer = []io.Writer{}

// VALIDATION MSGS
const REMOTE_DISABLE_MSG_DOES_NOT_EXIST string = "can't be found or is disabled"
const REMOTE_DISABLE_MSG_MISSING_NAME_ERR string = "'remote disable' cmd is missing required argument 'name': --name=<name>"

// Output Messages
const REMOTE_DISABLE_MSG_SUCCESS_DISABLE_TMPL string = "Success. Remote '%s' was disabled."
const REMOTE_DISABLE_MSG_DOES_NOT_EXIST_TMPL string = `Warning. Remote '%s' cannot be found or is disabled. 
Confirm the remote name exists or is disabled already; use command {conan_engine remote list} to view existing remotes. 
If the remote does not exist, add it using command {conan_engine remote add --name <remoteName> --url <remoteURL>}. Then execute this command again to disable it.`

// for system-level unit tests
var testRemoteDisableSystem *TestRemoteDisable

type TestRemoteDisable struct {
	TestRemotesDisable_CmdArgs               string
	TestRemotesDisable_BuildCmdArgsError     string
	TestRemotesDisable_CmdOutputError        string
	TestRemotesDisable_CmdOutputStatus       string
	TestRemotesDisable_ProgressStdout_Logger strings.Builder
	TestRemotesDisable_ProgressStderr_Logger strings.Builder
}

func CreateDefaultTestRemoteDisable() *TestRemoteDisable {
	return &TestRemoteDisable{
		TestRemotesDisable_CmdArgs:               "",
		TestRemotesDisable_BuildCmdArgsError:     "",
		TestRemotesDisable_CmdOutputError:        "",
		TestRemotesDisable_CmdOutputStatus:       "",
		TestRemotesDisable_ProgressStdout_Logger: strings.Builder{},
		TestRemotesDisable_ProgressStderr_Logger: strings.Builder{},
	}
}

func init() {
	//Required
	remoteDisableCmd.Flags().StringVar(&RemoteDisableRemoteName, "name", "", "Pattern of the remote/s to disable. The pattern uses 'fnmatch' style wildcards.")
	remoteDisableCmd.MarkFlagRequired("name")

	// optional
	//remoteDisableCmd.Flags().StringVar(&remoteDisableFormat, "f", "", "Select the output format: json")
}

/*
Execute {conan remote disable <remoteName>} command

@param remoteName name of remote to disable
@param isInitialize true to initialize conan home; false otherwise. when other
commands invoke this command, they can skip initialization since they already performed it.const
@param isSuppressOutput true to not show any output on stdout/stderr; false otherwise.
@param outputForOtherCmd used to collect output by another command invoking it
@param errorForOtherCmd used to collect error output by another command invoking it
@param testRemoteDisable used to inject values for unit tests; allow tests to control flow of
methods to test different functionality
*/
func ExecuteRemoteDisableCmd(remoteName string, isInitialize bool, isSuppressOutput bool,
	outputForOtherCmd *strings.Builder, errorForOtherCmd *strings.Builder, testRemoteDisable *TestRemoteDisable) error {

	ConanLog("Begin executing 'remote disable' command\n")

	// used to report progress to user. current not enabled
	RemoteDisableProgressStdoutWriters = append(RemoteDisableProgressStdoutWriters, os.Stdout)

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	if isInitialize {
		InitializeConanHomeDir()
	}

	// BUILD command with args
	var cmdArgs []string
	if err := BuildConanRemoteDisableCmd(&cmdArgs, remoteName); err != nil {
		argsAndErrMsg := fmt.Sprintf("Args: %v\nError: %v", strings.Join(cmdArgs, " "), err.Error())
		ConanLogError("Error building args for 'remote add' command.\n%v\n", argsAndErrMsg)
		if len((*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError) > 0 {
			(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = argsAndErrMsg
		}
		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(err.Error())
		}
		if isSuppressOutput {
			return nil
		}
		return err
	}

	ConanLog("Conan 'Remote Disable' args: %v\n", cmdArgs)

	// Unit Test: capture args for tests
	if len((*testRemoteDisable).TestRemotesDisable_CmdArgs) > 0 {
		(*testRemoteDisable).TestRemotesDisable_CmdArgs = strings.Join(cmdArgs, " ")
	}

	// leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener

	// EXECUTE conan command
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	if cmdExecuteError != nil {
		ConanLogError("Conan 'Remote Disable' cmd execution error: %v\n", cmdExecuteError)
		return cmdExecuteError

	}

	// PROCESS output and error
	cmdOutput, cmdOutputErr := processRemoteDisableOutput(cmdStdoutStderr,
		cmdExecuteError, remoteName)

	// REPORT error
	if cmdOutputErr != nil {
		if len((*testRemoteDisable).TestRemotesDisable_CmdOutputError) > 0 {
			(*testRemoteDisable).TestRemotesDisable_CmdOutputError = cmdOutputErr.Error()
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

	ConanLog("Conan 'Remote Disable' output: %v\n", cmdOutput)

	if len((*testRemoteDisable).TestRemotesDisable_CmdOutputStatus) > 0 {
		(*testRemoteDisable).TestRemotesDisable_CmdOutputStatus = cmdOutput
	}
	if testRemoteDisableSystem != nil && len((*testRemoteDisableSystem).TestRemotesDisable_CmdOutputStatus) > 0 {
		(*testRemoteDisableSystem).TestRemotesDisable_CmdOutputStatus = cmdOutput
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
Build args for command {conan remote disable <remoteName>}

@param cmdArgs array to add args
@param remoteName name of remote to disable
*/
func BuildConanRemoteDisableCmd(cmdArgs *[]string, remoteName string) error {
	//confirm required input is provided
	if len(remoteName) == 0 {
		return errors.New(REMOTE_DISABLE_MSG_MISSING_NAME_ERR)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "remote", "disable", "-f", "json")

	//if len(remoteDisableFormat) > 0 {
	//	*cmdArgs = append(*cmdArgs, "-f", remoteDisableFormat)
	//}

	// remote is last arg
	//if len(remoteName) > 0 {
	*cmdArgs = append(*cmdArgs, remoteName)
	//}

	return nil
}

/*
Process the output from {conan.exe remote disable} command. Convert
conan output to user-friendly output

@param disableRemoteStatus output from {conan.exe remote disable} command
@param disableRemoteStatusErr error from {conan.exe remote disable} command
@param remoteName name of remote
@param remoteUrl URL for the remote
@return pair of string and error; on success, string has user-friendly
output status and nil for error; on failure, string is empty-string
and error has cause for failure.
*/

func processRemoteDisableOutput(disableRemoteStatus string, disableRemoteStatusErr error,
	remoteName string) (string, error) {

	// check error indicates remote does not exists
	isNotExists := false
	if disableRemoteStatusErr != nil && strings.Contains(strings.ToLower(disableRemoteStatusErr.Error()), REMOTE_DISABLE_MSG_DOES_NOT_EXIST) {
		isNotExists = true
	}
	// check status output indicates remote does not exists
	if !isNotExists && strings.Contains(strings.ToLower(disableRemoteStatus), REMOTE_DISABLE_MSG_DOES_NOT_EXIST) {
		isNotExists = true
	}

	if isNotExists {
		return fmt.Sprintf(REMOTE_DISABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName), nil

	} else if disableRemoteStatusErr != nil {
		// provide cmd error as-is
		return "", disableRemoteStatusErr
	} else if strings.Contains(strings.ToLower(disableRemoteStatus), "error") {
		// provide status with error in cmd output
		return "", errors.New(disableRemoteStatus)
	}

	// indicate success disabling remote
	// when disableRemoteStatus has enable attribute with false state, it indicates success
	// Example: stable: https://www.silabs.com/conan/gsdk [Verify SSL: True, Enabled: False]
	statusLc := strings.ToLower(disableRemoteStatus)
	if strings.Contains(statusLc, "\"disabled\": true") {
		return fmt.Sprintf(REMOTE_DISABLE_MSG_SUCCESS_DISABLE_TMPL, remoteName), nil
	}

	// unknown status. return as-is
	return disableRemoteStatus, nil
}
