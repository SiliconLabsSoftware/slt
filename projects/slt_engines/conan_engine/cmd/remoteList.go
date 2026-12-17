/*******************************************************************************
 * @file
 * @brief Querying and listing configured Conan remotes.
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
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// remoteListCmd represents the [remote list] command
var remoteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List current remotes.",
	Long:  `List all the remotes in the Conan remote registry.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== REMOTE LIST COMMAND ==========================")
		return ExecuteRemoteListCmd(args)
	},
}

// Error Messages
const ERR_MSG_REMOTELIST_NIL_DATA string = "SLT remotes data was nil."
const ERR_MSG_REMOTELIST_OUTPUT_NO_JSON string = "failed to find start of JSON array '[' in string. Output:"
const ERR_MSG_REMOTELIST_FAIL_GET_JSON string = "failed to retrieve conan remotes from remotes.json. Error: %v\n"
const ERR_MSG_REMOTELIST_FAIL_PARSE_JSON string = "failed to parse conan remotes data. Error: %v\n"

// GLOBAL VARS
// Writers used to print progress statements to stdout
var RemoteListProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var RemoteListProgressStderrWriters []io.Writer = []io.Writer{}

// UNIT TEST - Global vars to capture data
// for tests during command execution
var TestRemotesList_CmdArgs string
var TestRemotesList_RawRemotes string
var TestRemotesList_SltRemotesJsonError string
var TestRemotesList_RemotesJson string
var TestRemotesList_ProgressStdout_Logger strings.Builder
var TestRemotesList_ProgressStderr_Logger strings.Builder

func init() {
	// optional
}

func ExecuteRemoteListCmd(extraArgs []string) error {
	ConanLog("Begin exeucting 'remote list' command\n")

	// used to report progress to user. current not enabled
	RemoteListProgressStdoutWriters = append(RemoteListProgressStdoutWriters, os.Stdout)

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	InitializeConanHomeDir()

	// BUILD command with args
	conanRemotesData, conanRemotesError := BuildAndExecuteRemoteListCmd(extraArgs)

	if conanRemotesError != nil {
		// log and report error
		showEmptyResult := true
		ReportExecuteCmdError(conanRemotesError, showEmptyResult)
		ConanLogError("Failed to parse JSON with conan remotes. Error: %v\n", conanRemotesError)
		return conanRemotesError
	}

	// EXTRACT remotes data from JSON objects
	/*var sltRemotes []string
	collectRemotes(conanRemotesData, &sltRemotes)
	// log and report status
	ConanLog("Conan Raw Remotes: %v\n", sltRemotes)
	if len(TestRemotesList_RawRemotes) > 0 {
		TestRemotesList_RawRemotes = strings.Join(sltRemotes, ",")
	}

	// CONVERT extracted remote data into JSON as output to caller
	sltRemotesJson, sltRemotesJsonErr := createJsonFromSltRemotesFound(&sltRemotes)
	if sltRemotesJsonErr != nil {
		// log and report error
		showEmptyResult := true
		ReportExecuteCmdError(sltRemotesJsonErr, showEmptyResult)
		ConanLogError("Failed to create JSON with SLT Conan remotes. Error: %v\n", sltRemotesJsonErr)
		if len(TestRemotesList_SltRemotesJsonError) > 0 {
			TestRemotesList_SltRemotesJsonError = sltRemotesJsonErr.Error()
		}
		return sltRemotesJsonErr
	}

	// LOG AND CAPTURE output for caller
	ConanLog("SLT Conan remotes JSON: %v\n", sltRemotesJson)
	// unit test - capture SLT remotes json for verification
	if len(TestRemotesList_SltRemotesJson) > 0 {
		TestRemotesList_SltRemotesJson = sltRemotesJson
	}*/

	// search for index of first '[' at start of json,
	// in case warning messages proceed json
	jsonStr := "[]"
	jsonIndex := strings.Index(conanRemotesData, "[")
	if jsonIndex > -1 {
		jsonStr = conanRemotesData[jsonIndex:]
		// unit test - capture SLT remotes json for verification
		if len(TestRemotesList_RemotesJson) > 0 {
			TestRemotesList_RemotesJson = jsonStr
		}
	} else {
		// log and report error
		showEmptyResult := true
		outputErr := fmt.Errorf("%s %s\n", ERR_MSG_REMOTELIST_OUTPUT_NO_JSON, conanRemotesData)
		ReportExecuteCmdError(outputErr, showEmptyResult)
		ConanLog("Failed to parse JSON with conan remotes. Error: %v\n", outputErr)
		return nil
	}

	// PRINT JSON output from {conan remote list} to caller
	fmt.Println(jsonStr)

	// SUCCESS
	return nil
}

/*
Build 'remote list' cmd and execute cmd.

@param extraArgs array of any extra arguments
@return pair on Success, array of struct ConanRemoteJson
with conan remote data and nil error; on Failure, nil array
and error with cause for failure
*/
func BuildAndExecuteRemoteListCmd(extraArgs []string) (string, error) {
	var cmdArgs []string
	BuildConanRemoteListCmd(&cmdArgs, extraArgs)

	if len(TestRemotesList_CmdArgs) > 0 {
		TestRemotesList_CmdArgs = strings.Join(cmdArgs, " ")
	}

	userRemotesMerged := false
	// merge remotes.json and slt-remotes.json files before executing command
	ConanLog("Temporarily merge remotes.json files.\n")
	_, err := mergeRemotesJson()
	if err != nil {
		return "", fmt.Errorf("failed to merge files '%s' and '%s'. Reason: %v",
			USER_REMOTES_JSON_FILENAME, SLT_REMOTES_JSON_FILENAME, err)
	} else {
		userRemotesMerged = true
	}

	// EXECUTION Command
	// leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener
	cmdOutput, cmdErr := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	// restore remotes.json to original state
	if userRemotesMerged {
		ConanLog("Restore remotes.json back to original content.\n")
		if err := restoreRemotesJsonFileContent(); err != nil {
			return "", fmt.Errorf("failed to restore remotes.json.\nReason: %v", err)
		}
	}

	return cmdOutput, cmdErr
	//if cmdExecuteError != nil {
	// log and report error
	//	showEmptyResult := true
	//	ReportExecuteCmdError(cmdExecuteError, showEmptyResult)
	//	ConanLog("Error executing 'remote list' command. Error: %v\n", cmdExecuteError)
	//	return nil, cmdExecuteError
	//}

	// PARSE remotes data from Conan output and convert to JSON objects
	//conanRemotesData, conanRemotesError := ParseRemotesJson(cmdStdoutStderr)

	//return conanRemotesData, conanRemotesError
}

/*
Build command args

@param cmdArgs array to store args
@param args array with extra arguments
@return error due to error setting up args
*/
func BuildConanRemoteListCmd(cmdArgs *[]string, args []string) {
	// add main arguments
	*cmdArgs = append(*cmdArgs, "remote", "list")
	// indicate output format
	*cmdArgs = append(*cmdArgs, "-f", "json")
}

/*
--- JSON For Remote Entry ---

	Struct with package fields for one "remote" entry.
	This will be used to transforme "remote" data from
	{conan.exe remote list} command output into a JSON
	format for extracting data.
*/
type ConanRemoteJson []struct {
	Name      string `json:"name"`
	Url       string `json:"url"`
	VerifySsl bool   `json:"verify_ssl"`
	// Enabled uses bool pointer to indicate if property has been set or not set in json
	// when pointer is nil, json does not have property set, so caller can assume enabled == true by default
	// when pointer is set, json has property set to value to use
	Enabled  *bool `json:"enabled,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

/*
Extract and parse JSON string that contains remotes data
from Conan cmd output

@param cmdOutput string with JSON that contains remotes data
from Conan cmd output
@return on success, pair of JSON objects with remotes data and
nil for error; on failure, pair with nil for JSON objects with
remotes data and error for cause of failure
*/
func ParseRemotesJson(cmdOutput string) (*ConanRemoteJson, error) {

	// search for index of first '[' at start of json,
	// in case warning messages proceed json
	jsonStr := "[]"
	jsonIndex := strings.Index(cmdOutput, "[")
	if jsonIndex > -1 {
		jsonStr = cmdOutput[jsonIndex:]
	} else {
		return nil, fmt.Errorf("%s %s\n", ERR_MSG_REMOTELIST_OUTPUT_NO_JSON, cmdOutput)
	}
	// create data structure to store JSON objects
	var jsonData ConanRemoteJson

	// convert JSON string with remotes data in JSON objects
	jsonErr := json.Unmarshal([]byte(jsonStr), &jsonData)

	// report error creating JSON objects to caller, e.g. malformed JSON?
	if jsonErr != nil {
		return nil, jsonErr
	}

	return &jsonData, nil
}

/*
Provide conan remotes data from remotes.json file

@return on SUCCESS, 1st element is pointer to array of struct
ConanRemoteJson with remotes data and error is nil; on FAILURE,
pointer is nil and error indicates causes of failure
*/
func GetRemotesFromRemotesJson() (*ConanRemoteJson, error) {
	// Unit testing: return test data
	if TestSecurity_ConanRemotes != nil {
		return TestSecurity_ConanRemotes, nil
	}

	ConanLog("Retrieve conan remotes from remotes.json\n")

	// execute conan engine command to retrieve data from remotes.json
	extraArgs := make([]string, 0)
	conanRemotesData, conanRemotesError := BuildAndExecuteRemoteListCmd(extraArgs)

	// log any errors from command
	if conanRemotesError != nil {
		ConanLogError(ERR_MSG_REMOTELIST_FAIL_GET_JSON, conanRemotesError)
		return nil, conanRemotesError
	}
	// convert output string from {conan remote list} to JSON objects
	conanRemoteJson, conanRemoteJsonErr := ParseRemotesJson(conanRemotesData)

	// log any errors from command
	if conanRemoteJsonErr != nil {
		ConanLogError(ERR_MSG_REMOTELIST_FAIL_PARSE_JSON, conanRemotesError)
		return nil, conanRemoteJsonErr
	}

	ConanLog("Conan remotes from remotes.json. Remotes: %v\n", conanRemoteJson)

	return conanRemoteJson, conanRemotesError
}

/*
Collect remotes values from remotes JSON objects

@param conanRemotes JSON objects with remotes values obtained from Conan cmd output
@param sltRemotes data structure to store collected remotes values

func collectRemotes(conanRemotes *ConanRemoteJson, sltRemotes *[]string) {
	if len(*conanRemotes) > 0 {
		for _, aRemote := range *conanRemotes {
			if aRemote.Enabled { //|| remoteListIncludeAll {
				*sltRemotes = append(*sltRemotes, aRemote.Url)
			}
		}
	}
}*/

/*
Convert SLT remotes data to JSON string

@param sltRemotes pointer to array with remotes data
@return pair of string and error; on success, string is remote data in JSON
format and error is nil; on failure, string is empty and error is cause for
failure

func createJsonFromSltRemotesFound(sltRemotes *[]string) (string, error) {
	if sltRemotes == nil {
		return "", errors.New(SLT_REMOTELIST_NIL_ERROR)
	}

	if len(*sltRemotes) == 0 {
		return "[]", nil
	}

	var jsonOutput []byte
	var jsonErr error
	if remoteListPrettyPrint {
		// create JSON with 2-space indentation
		jsonOutput, jsonErr = json.MarshalIndent(sltRemotes, "", "  ")
	} else {
		// create JSON without indentation
		jsonOutput, jsonErr = json.Marshal(sltRemotes)
	}

	return string(jsonOutput), jsonErr
}*/
