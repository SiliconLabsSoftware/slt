/*******************************************************************************
 * @file
 * @brief Enabling Conan remotes matching a pattern.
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

// remoteEnableCmd represents the [remote enable] command
var remoteEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable all the remotes matching a pattern.",
	Long:  `Enable all the remotes matching a pattern in the Conan remote registry.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE ENABLE COMMAND ==========================")
		testRemoteEnable := CreateDefaultTestRemoteEnable()
		isSupressOutput := false
		isInitialize := true
		return ExecuteRemoteEnableCmd(remoteEnableRemote, isInitialize,
			isSupressOutput, nil, nil, testRemoteEnable)
		/*InitializeConanHomeDir()

		var cmdArgs []string
		if err := BuildConanRemoteEnableCmd(&cmdArgs, args); err != nil {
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
var remoteEnableRemote string

// GLOBAL VARS
// Writers used to print progress statements to stdout
var RemoteEnableProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var RemoteEnableProgressStderrWriters []io.Writer = []io.Writer{}

// VALIDATION MSGS
const REMOTE_ENABLE_MSG_DOES_NOT_EXIST string = "can't be found or is disabled"
const REMOTE_ENABLE_MSG_MISSING_NAME_ERR string = "'remote enable' cmd is missing required argument 'name': --name=<name>"

// Output Messages
const REMOTE_ENABLE_MSG_SUCCESS_ENABLE_TMPL string = "Success. Remote '%s' was enabled."
const REMOTE_ENABLE_MSG_DOES_NOT_EXIST_TMPL string = `Warning. Remote '%s' cannot be found or is disabled. 
Confirm the remote name exists or is disabled; use command {conan_engine remote list} to view existing remotes. 
If the remote does not exist, add it using command {conan_engine remote add --name <remoteName> --url <remoteURL>}. Then execute this command again to enable it.`
const REMOTE_ENABLE_FALSE string = "Enabled=false"
const REMOTE_ENABLE_TRUE string = "Enabled=true"

// for system level tests
var testRemoteEnableSystem *TestRemoteEnable

type TestRemoteEnable struct {
	TestRemotesEnable_CmdArgs               string
	TestRemotesEnable_BuildCmdArgsError     string
	TestRemotesEnable_CmdOutputError        string
	TestRemotesEnable_CmdOutputStatus       string
	TestRemotesEnable_ProgressStdout_Logger strings.Builder
	TestRemotesEnable_ProgressStderr_Logger strings.Builder
}

func CreateDefaultTestRemoteEnable() *TestRemoteEnable {
	return &TestRemoteEnable{
		TestRemotesEnable_CmdArgs:               "",
		TestRemotesEnable_BuildCmdArgsError:     "",
		TestRemotesEnable_CmdOutputError:        "",
		TestRemotesEnable_CmdOutputStatus:       "",
		TestRemotesEnable_ProgressStdout_Logger: strings.Builder{},
		TestRemotesEnable_ProgressStderr_Logger: strings.Builder{},
	}
}

func init() {
	//Required
	remoteEnableCmd.Flags().StringVar(&remoteEnableRemote, "name", "", "Pattern of the remote name to enable. The pattern uses 'fnmatch' style wildcards.")
	remoteEnableCmd.MarkFlagRequired("name")
	// optional
	//remoteEnableCmd.Flags().StringVar(&remoteEnableFormat, "f", "", "Select the output format: json")
}

var (
	processRemoteEnableCmdOutput = processRemoteEnableOutput
)

/*
Execute {conan remote enable <remoteName>} command

@param remoteName name of remote to enable
@param isInitialize true to initialize conan home; false otherwise. when other
commands invoke this command, they can skip initialization since they already performed it.const
@param isSuppressOutput true to not show any output on stdout/stderr; false otherwise.
@param outputForOtherCmd used to collect output by another command invoking it
@param errorForOtherCmd used to collect error output by another command invoking it
@param testRemoteEnable used to inject values for unit tests; allow tests to control flow of
methods to test different functionality
*/
func ExecuteRemoteEnableCmd(remoteName string, isInitialize bool, isSuppressOutput bool,
	outputForOtherCmd *strings.Builder, errorForOtherCmd *strings.Builder, testRemoteEnable *TestRemoteEnable) error {

	ConanLog("Begin executing 'remote enable' command\n")

	// used to report progress to user. current not enabled
	RemoteEnableProgressStdoutWriters = append(RemoteEnableProgressStdoutWriters, os.Stdout)

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	if isInitialize {
		InitializeConanHomeDir()
	}

	// BUILD command with args
	var cmdArgs []string
	if err := BuildConanRemoteEnableCmd(&cmdArgs, remoteName); err != nil {
		argsAndErrMsg := fmt.Sprintf("Args: %v\nError: %v", strings.Join(cmdArgs, " "), err.Error())
		ConanLogError("Error building args for 'remote add' command.\n%v\n", argsAndErrMsg)
		if len((*testRemoteEnable).TestRemotesEnable_BuildCmdArgsError) > 0 {
			(*testRemoteEnable).TestRemotesEnable_BuildCmdArgsError = argsAndErrMsg
		}
		if errorForOtherCmd != nil {
			errorForOtherCmd.WriteString(err.Error())
		}
		if isSuppressOutput {
			return nil
		}
		return err
	}

	ConanLog("Conan 'Remote Enable' args: %v\n", cmdArgs)

	// Unit Test: capture args for tests
	if len((*testRemoteEnable).TestRemotesEnable_CmdArgs) > 0 {
		(*testRemoteEnable).TestRemotesEnable_CmdArgs = strings.Join(cmdArgs, " ")
	}

	// leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener

	// EXECUTE conan command
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	if cmdExecuteError != nil {
		ConanLogError("Conan 'Remote Enable' cmd execution error: %v\n", cmdExecuteError)
		return cmdExecuteError

	}

	// PROCESS output and error
	cmdOutput, cmdOutputErr := processRemoteEnableCmdOutput(cmdStdoutStderr,
		cmdExecuteError, remoteName)

	// REPORT error
	if cmdOutputErr != nil {
		if len((*testRemoteEnable).TestRemotesEnable_CmdOutputError) > 0 {
			(*testRemoteEnable).TestRemotesEnable_CmdOutputError = cmdOutputErr.Error()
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

	ConanLog("Conan 'Remote Enable' output: %v\n", cmdOutput)

	if len((*testRemoteEnable).TestRemotesEnable_CmdOutputStatus) > 0 {
		(*testRemoteEnable).TestRemotesEnable_CmdOutputStatus = cmdOutput
	}

	if testRemoteEnableSystem != nil && len((*testRemoteEnableSystem).TestRemotesEnable_CmdOutputStatus) > 0 {
		(*testRemoteEnableSystem).TestRemotesEnable_CmdOutputStatus = cmdOutput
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
Build args for command {conan remote enable <remoteName>}

@param cmdArgs array to add args
@param remoteName name of remote to enable
*/
func BuildConanRemoteEnableCmd(cmdArgs *[]string, remoteName string) error {
	//confirm required input is provided
	if len(remoteName) == 0 {
		return errors.New(REMOTE_ENABLE_MSG_MISSING_NAME_ERR)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "remote", "enable", "-f", "json")

	*cmdArgs = append(*cmdArgs, remoteName)

	return nil
}

/*
Process the output from {conan.exe remote enable} command. Convert
conan output to user-friendly output

@param enableRemoteStatus output from {conan.exe remote enable} command
@param enableRemoteStatusErr error from {conan.exe remote enable} command
@param remoteName name of remote
@param remoteUrl URL for the remote
@return pair of string and error; on success, string has user-friendly
output status and nil for error; on failure, string is empty-string
and error has cause for failure.
*/

func processRemoteEnableOutput(enableRemoteStatus string, enableRemoteStatusErr error,
	remoteName string) (string, error) {

	// check error indicates remote does not exists
	isNotExists := false
	if enableRemoteStatusErr != nil && strings.Contains(strings.ToLower(enableRemoteStatusErr.Error()), REMOTE_ENABLE_MSG_DOES_NOT_EXIST) {
		isNotExists = true
	}
	// check status output indicates remote does not exists
	if !isNotExists && strings.Contains(strings.ToLower(enableRemoteStatus), REMOTE_ENABLE_MSG_DOES_NOT_EXIST) {
		isNotExists = true
	}

	if isNotExists {
		return fmt.Sprintf(REMOTE_ENABLE_MSG_DOES_NOT_EXIST_TMPL, remoteName), nil

	} else if enableRemoteStatusErr != nil {
		// provide cmd error as-is
		return "", enableRemoteStatusErr
	} else if strings.Contains(strings.ToLower(enableRemoteStatus), "error") {
		// provide status with error in cmd output
		return "", errors.New(enableRemoteStatus)
	}

	// indicate success disabling remote
	// when enableRemoteStatus has enable attribute with false state, it indicates success
	// Example: stable: https://www.silabs.com/conan/gsdk [Verify SSL: True, Enabled: False]
	statusLc := strings.ToLower(enableRemoteStatus)
	if strings.Contains(statusLc, "\"enabled\": true") {
		return fmt.Sprintf(REMOTE_ENABLE_MSG_SUCCESS_ENABLE_TMPL, remoteName), nil
	}

	// unknown status. return as-is
	return enableRemoteStatus, nil
}
