/*******************************************************************************
 * @file
 * @brief Querying and decoding Conan's list of editable packages.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

/*
Purpose: provide list of editable conan packages. These packages are tracked by
file in CONAN_HOME, i.e. ~/.silabs/slt/installs/conan/editable_packages.json
*/
package cmd

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const ERR_MSG_EDITABLE_LIST_CMD_FAIL string = "failed to get list of editable conan packages. Reason: %v"

// pointers to function to override duing unit tests
var (
	editableListBuildCmdFunc = BuildConanEditableListCmd
)

/*
Create command args
@param mainArgs

	IsInitialize - initialize conan configs at CONAN_HOME; when executed
		as sub-command of another command, set to false
	IsSuppressOutput - for true, print output to stdout. on false, do not
		write to stdout; used when executed as sub-command of another command.

@return on success, nil for error; on failure, reason for error
*/
func ExecuteEditableListCmd(mainArgs EditableListArgs) *EditablePkgsOutput {
	cmdTitle := "Editable List"
	ConanLog("Begin executing '%s' command. %v\n", cmdTitle, mainArgs.toString())

	var output EditablePkgsOutput
	output.Pkgs = make([]EditablePkg, 0)
	output.Errors = make([]string, 0)

	// INITIALIZE conan home directory with
	// resources needed to execute conan commands
	if mainArgs.IsInitialize {
		InitializeConanHomeDir()
	}

	// BUILD command with args
	var cmdArgs []string
	editableListBuildCmdFunc(&cmdArgs)

	// EXECUTE: leave listeners nil since we do not need to
	// listen to progress status output
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener
	cmdStdoutStderr, cmdExecuteError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	// HANDLE error executing command, e.g. conan exe not found
	if cmdExecuteError != nil {
		if !mainArgs.IsSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdExecuteError, showEmptyResult)
		}
		ConanLogError("Error executing 'cache path' command. Error: %v\n", cmdExecuteError)

		output.Errors = append(output.Errors, cmdExecuteError.Error())

		return &output
	}

	// PROCESS output for success or failure
	editablePkgs, cmdOutputErr := processEditableListCmdOutput(cmdStdoutStderr)

	// HANDLE cmd failure
	if cmdOutputErr != nil {
		if !mainArgs.IsSuppressOutput {
			showEmptyResult := true
			ReportExecuteCmdError(cmdOutputErr, showEmptyResult)
		}
		ConanLogError("Error executing '%s' command. Error: %v\n", cmdTitle, cmdOutputErr)

		output.Errors = append(output.Errors, cmdOutputErr.Error())

		return &output
	}

	// HANDLE cmd success
	ConanLog("Conan '%s' output: %+v\n", cmdTitle, *editablePkgs)
	output.Pkgs = *editablePkgs

	return &output
}

// -------- BUILD CMD --------

/*
Create command args
@param cmdArgs pointer to array with command args
@return on success, nil for error; on failure, reason for error
*/
func BuildConanEditableListCmd(cmdArgs *[]string) {
	*cmdArgs = append(*cmdArgs, "editable", "list", "-f", "json")
}

/*
Process output for success or failure status

@param cmdStdoutStderr conan command stdout & stderr output
@param pathType type of cache path: exports, package
@return on success, cache path and nil for error; on failure, empty string
and error with cause for failure
*/
func processEditableListCmdOutput(cmdStdoutStderr string) (*[]EditablePkg, error) {
	cmdOutput := strings.TrimSpace(cmdStdoutStderr)

	// FAILURE
	errorIndex := strings.Index(cmdOutput, ERROR_KEYWORD)
	if errorIndex > -1 {
		err := fmt.Errorf(ERR_MSG_EDITABLE_LIST_CMD_FAIL, cmdOutput[errorIndex:])
		return nil, err
	}

	// SUCCESS: convert json to objects
	editablePkgs := processCmdOutputJson(cmdStdoutStderr)

	return editablePkgs, nil
}

func processCmdOutputJson(cmdOutput string) *[]EditablePkg {

	editablePkgs := []EditablePkg{}

	if len(cmdOutput) > 0 {
		// ignore status before JSON data
		jsonStr := extractJsonContent(cmdOutput)

		// convert JSON string to JSON objects
		// Data Format Example: { "bluetooth_mesh/1.0.0@silabs": {"path":"/path/to/pkg/conanfile.py", "output_folder":null}, ...}
		var jsonData map[string]interface{}
		err := json.Unmarshal([]byte(jsonStr), &jsonData)

		if err == nil {
			// loop over each package node
			for pkgId, pkgNode := range jsonData {
				if len(pkgId) > 0 {
					var pkgEntry EditablePkg
					pkgEntry.Id = pkgId
					pkgEntry.Path = ""
					if pkgNode != nil {
						pkgValues := pkgNode.(map[string]interface{})
						if pkgValues != nil {
							pkgPath, pkgPathExist := pkgValues["path"]
							if pkgPathExist && (len(pkgPath.(string))) > 0 {
								pkgEntry.Path = pkgPath.(string)
							}
						}
					}
					editablePkgs = append(editablePkgs, pkgEntry)
				}
			}
		}
	}
	// sorting function
	sorter := func(a, b EditablePkg) int {
		// SORT: package IDs
		isIdMatch := cmp.Compare(a.Id, b.Id)
		if isIdMatch != 0 {
			return isIdMatch
		}
		// SORT: paths
		return cmp.Compare(a.Path, b.Path)
	}
	//sort elements by ID > Path
	slices.SortFunc(editablePkgs, sorter)

	return &editablePkgs
}

// ----------- ARGS -----------
type EditableListArgs struct {
	IsInitialize     bool
	IsSuppressOutput bool
}

func (e *EditableListArgs) toString() string {
	return fmt.Sprintf(`Cache Path Args:
IsInitialize: %t
IsSuppressOutput: %t`, e.IsInitialize, e.IsSuppressOutput)
}

// ---------- CMD OUTPUT ---------

// struct for output
type EditablePkgsOutput struct {
	Pkgs   []EditablePkg `json:"packages"`
	Errors []string      `json:"errors"`
}

type EditablePkg struct {
	Id   string `json:"id"`
	Path string `json:"path"`
}
