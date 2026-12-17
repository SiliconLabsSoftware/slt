/*******************************************************************************
 * @file
 * @brief Removal of Conan editable package registrations.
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
Purpose: add an editable conan package without installing it from a conan remote.

Conan Command Examples:
TODO
*/
package cmd

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var editableRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an editable conan package",
	Long:  `Remove an editable conan package`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== EDITABLE REMOVE COMMAND ==========================")

		return ExecuteEditableRemoveCmd(getEditableRemoveArgs())

	},
}

func init() {
	//Input
	editableRemoveCmd.Flags().StringVar(&EditableRemoveId, "id", "", `Input: one or more package IDs separated by semicolon, e.g. "<pkg1>;<pkg2". Use "*" to remove all packages. Expected package ID format is name/version@silabs`)
	editableRemoveCmd.MarkFlagRequired("id")
	editableRemoveCmd.Flags().StringVar(&EditableRemoveReleaseStream, "release-stream", "", "Release stream of packages to target. Set as channel in package IDs provided in arguments --id or --ref when package IDs have no Channel defined.")
	//Output
	editableRemoveCmd.Flags().BoolVar(&EditableRemoveShowProgress, "show-progress", false, "Output: Show progress of command")
	editableRemoveCmd.Flags().BoolVar(&EditableRemovePrettyPrint, "pretty-print", false, "Output: Print JSON output with indentation")

}

const ERR_MSG_EDITABLE_REMOVE_ZERO_PKGS_REMOVE string = "Zero editable packages to remove"
const ERR_MSG_EDITABLE_REMOVE_RM_PKG_FAIL string = "Failed to remove editable package. ID: %s / Path: %s\n"
const ERR_MSG_EDITABLE_REMOVE_NO_PKG_PROVIDED string = "No editable package provided to unregister"
const ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID_PROVIDED string = "No package ID provided for editable package"
const ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID string = "No package ID provided for editable package"

var EditableRemoveId string
var EditableRemoveReleaseStream string
var EditableRemoveShowProgress bool
var EditableRemovePrettyPrint bool

type EditableRemoveCmdArgs struct {
	Ids                string
	ReleaseStream      string
	ShowProgress       bool
	PrettyPrint        bool
	TestEditablePkgs   []EditablePkg
	TestSuccessOutput  string
	TestErrorOutput    string
	TestProgressOutput *strings.Builder
}

// Unit Tests: tests use this to inject values
var TestEditableRemoveCmdArgs *EditableRemoveCmdArgs

func getEditableRemoveArgs() *EditableRemoveCmdArgs {
	// for Unit Tests
	if CONAN_TESTS_RUNNING && TestEditableRemoveCmdArgs != nil {
		return TestEditableRemoveCmdArgs
	}

	return &EditableRemoveCmdArgs{
		Ids:           EditableRemoveId,
		ReleaseStream: EditableRemoveReleaseStream,
		ShowProgress:  EditableRemoveShowProgress,
		PrettyPrint:   EditableRemovePrettyPrint,
	}
}

func (u *EditableRemoveCmdArgs) toString() string {
	return fmt.Sprintf(`
IDs: %s
ReleaseStream: %s
ShowProgress: %v
PrettyPrint: %v
`, u.Ids, u.ReleaseStream, u.ShowProgress, u.PrettyPrint)
}

/*
Main: execute 'editable remove' cmd, which executes 'conan editable remove' cmd
to remove any editable packages

@param mainArgs object with input argument values; unit tests can
use additional fields to collect output for test evaluation
*/
func ExecuteEditableRemoveCmd(mainArgs *EditableRemoveCmdArgs) error {

	ConanLog("EditableRemove Cmd Arguments: %s\n", (*mainArgs).toString())

	EditableRemoveProgressStdoutWriters = append(EditableRemoveProgressStdoutWriters, os.Stdout)

	if CONAN_TESTS_RUNNING && (*mainArgs).TestProgressOutput != nil {
		EditableRemoveProgressStdoutWriters = append(EditableRemoveProgressStdoutWriters, (*mainArgs).TestProgressOutput)
	}

	// basic validation of ID
	if len((*mainArgs).Ids) == 0 {
		showEmptyResult := true
		HandleCmdError("", errors.New(ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID), showEmptyResult)

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len((*mainArgs).TestErrorOutput) > 0 {
			(*mainArgs).TestErrorOutput = ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID
		}

		return nil
	}

	if (*mainArgs).ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR)
		getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
	}
	InitializeConanHomeDir()

	var pkgsToRemove []EditablePkg
	var pkgsNotFound []ConanPkgRef

	// Prepare Package IDs
	if (*mainArgs).Ids == "*" {
		// Remove All
		existingEditablePkgs := GetExistingEditablePackages((*mainArgs).TestEditablePkgs)
		if len(existingEditablePkgs) > 0 {
			removeAllPkgs := EditablePkg{Id: "*", Path: ""}
			pkgsToRemove = append(pkgsToRemove, removeAllPkgs)
		}
	} else {
		// Remove Individuals
		conanIdsArr := ParseConanRefs((*mainArgs).Ids)

		if len(conanIdsArr) == 0 {
			showEmptyResult := true
			HandleCmdError("", errors.New(ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID_PROVIDED), showEmptyResult)
			return nil
		}
		// Apply the requested release stream before editable-package lookup.
		ApplyReleaseStream(conanIdsArr, mainArgs.ReleaseStream)
		existingEditablePkgs := GetExistingEditablePackages((*mainArgs).TestEditablePkgs)
		pkgsToRemove, pkgsNotFound = findEditablePkgsToRemove(conanIdsArr, existingEditablePkgs)

	}

	if len(pkgsNotFound) > 0 {
		// Report packages not found in editable pkgs list
		idsNotFound := ConcatConanRefs(pkgsNotFound, false, false, false, "; ")
		ConanLog("Failed to find matching editable packages for these IDs: [%v]\n", idsNotFound)
		if (*mainArgs).ShowProgress {
			progressMsg := fmt.Sprintf("%s%s%s\n", PROGRESS_PREFIX, "Packages Not Found: ", idsNotFound)
			getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
		}
	}

	if len(pkgsToRemove) == 0 {
		// Report ZERO editable packages to remove
		ConanLog(ERR_MSG_EDITABLE_REMOVE_ZERO_PKGS_REMOVE + "\n")
		if (*mainArgs).ShowProgress {
			progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, ERR_MSG_EDITABLE_REMOVE_ZERO_PKGS_REMOVE)
			getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))

			showProgressDone(mainArgs)
		}

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len((*mainArgs).TestErrorOutput) > 0 {
			(*mainArgs).TestErrorOutput = ERR_MSG_EDITABLE_REMOVE_ZERO_PKGS_REMOVE
		}
		fmt.Println("[]")
		return nil
	}

	if (*mainArgs).ShowProgress {
		count := strconv.Itoa(len(pkgsToRemove))
		if len(pkgsToRemove) == 1 && pkgsToRemove[0].Id == "*" {
			count = "all"
		}
		progressMsg := fmt.Sprintf("%s%s%s%s\n", PROGRESS_PREFIX, "Remove ", count, " editable packages")
		getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
	}

	success := []InstalledPkgData{}
	failures := []error{}
	for _, pkgToRemove := range pkgsToRemove {
		var cmdArgs []string
		if err := unregisterEditableRemoveCmdFunc(&cmdArgs, &pkgToRemove); err != nil {
			// Error creating 'editable remove <args>'
			showProgressDone(mainArgs)

			showEmptyResult := true
			HandleCmdError("", err, showEmptyResult)

			// capture error for unit tests
			if CONAN_TESTS_RUNNING && len((*mainArgs).TestErrorOutput) > 0 {
				(*mainArgs).TestErrorOutput = err.Error()
			}

			return nil
		}

		// listeners used to report conan cmd progress
		// leave listeners nil since 'editable remove' gives no progress
		var stdoutListener ConanCmdOutputListener
		var stderrListener ConanCmdOutputListener

		if (*mainArgs).ShowProgress {
			progressMsg := fmt.Sprintf("%s%s%s\n", PROGRESS_PREFIX, "Remove ", pkgToRemove.Id)
			getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
		}

		// execute conan "editable remove" cmd and get output & error
		cmdOutput, cmdError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
			stdoutListener, stderrListener)

		ConanLog("Execution Results:\nError: %v\nCmd Output: '%s'\n", cmdError, cmdOutput)

		// 6. check for error while parsing output
		if cmdError != nil {
			// Report error from executing 'editable remove' cmd
			if (*mainArgs).ShowProgress {
				progressMsg := fmt.Sprintf("%s%s%v\n", PROGRESS_PREFIX, "Failure! ", cmdError)
				getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
			}
			showProgressDone(mainArgs)

			showEmptyResult := true
			HandleCmdError("", cmdError, showEmptyResult)

			// capture error for unit tests
			if CONAN_TESTS_RUNNING && len((*mainArgs).TestErrorOutput) > 0 {
				(*mainArgs).TestErrorOutput = cmdError.Error()
			}
			return nil
		}

		removed, removeErr := processEditableRemoveCmdOutput(cmdOutput, &pkgToRemove)

		if removeErr != nil {
			// ERROR
			ConanLog("Failure! Editable package not removed. Package: %v Reason: '%v'\n", pkgToRemove, removeErr)

			// Collect error status
			failures = append(failures, removeErr)

			if (*mainArgs).ShowProgress {
				progressMsg := fmt.Sprintf("%s%s'%s'\n", PROGRESS_PREFIX, "Failure! Unable to remove ", pkgToRemove.Id)
				getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
			}
		} else {
			// SUCCESS
			ConanLog("Success! Editable package removed. Package: %v\n", pkgToRemove)

			// Collect success status
			success = append(success, (*removed)...)

			msg := pkgToRemove.Id
			if msg == "*" {
				msg = strconv.Itoa(len(success)) + " package(s)"
			}

			if (*mainArgs).ShowProgress {
				progressMsg := fmt.Sprintf("%s%s%s\n", PROGRESS_PREFIX, "Success! Removed ", msg)
				getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
			}
		}
	} //for

	showProgressDone(mainArgs)

	// Report failures
	if len(failures) > 0 {
		var failureStatus strings.Builder
		for fIndex, failure := range failures {
			if fIndex > 0 {
				failureStatus.WriteString("\n")
			}
			failureStatus.WriteString(failure.Error())
		}

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len((*mainArgs).TestErrorOutput) > 0 {
			(*mainArgs).TestErrorOutput = failureStatus.String()
		}

		fmt.Fprintln(os.Stderr, failureStatus.String())
	}
	// Report Success
	if len(success) > 0 {
		var jsonOutput []byte
		var jsonErr error
		if (*mainArgs).PrettyPrint {
			jsonOutput, jsonErr = json.MarshalIndent(success, "", "  ")
		} else {
			jsonOutput, jsonErr = json.Marshal(success)
		}
		// 10. report JSON output to caller
		successOutput := "[]"
		if jsonErr != nil {
			ConanLogError("Failed convert removed editable package(s) to JSON string. Error: %v\n", jsonErr)

			fmt.Fprintln(os.Stdout, successOutput)
		} else {
			successOutput = string(jsonOutput)
			fmt.Fprintln(os.Stdout, string(jsonOutput))
		}

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len((*mainArgs).TestSuccessOutput) > 0 {
			(*mainArgs).TestSuccessOutput = successOutput
		}
	}

	return nil
}

/*
Report 'DONE' at end of progress output
@param mainArgs use ShowProgress value to indicate to print DONE
*/
func showProgressDone(mainArgs *EditableRemoveCmdArgs) {

	if (*mainArgs).ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
		getEditableRemoveProgressStdoutWriter().Write([]byte(progressMsg))
	}
}

// function pointers for unit tests to override behavior in tests
var (
	unregisterEditableRemoveCmdFunc = BuildConanEditableRemoveCmd
)

/*
Build 'editable remove <args>' command

@param cmdArgs array to store arguments
@param pkgToRemove editable package to remove or "*" to remove all at once
@return on success, nil for error; on failure, error with cause for failure
*/
func BuildConanEditableRemoveCmd(cmdArgs *[]string, pkgToRemove *EditablePkg) error {
	// confirm pkg IDs are provided
	if pkgToRemove == nil {
		return errors.New(ERR_MSG_EDITABLE_REMOVE_NO_PKG_PROVIDED)
	}
	if len((*pkgToRemove).Id) == 0 {
		return errors.New(ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID_PROVIDED)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "editable", "remove")

	*cmdArgs = append(*cmdArgs, "--refs", (*pkgToRemove).Id) // required

	if (*pkgToRemove).Id != "*" {
		// Escape Spaces in Path?
		if strings.Contains(pkgToRemove.Path, " ") {
			// Spaces
			if IsWindowsOS() {
				pkgPath := "\"" + pkgToRemove.Path + "\""
				*cmdArgs = append(*cmdArgs, pkgPath)
			} else {
				pkgPath := strings.ReplaceAll(pkgToRemove.Path, " ", "\\ ")
				*cmdArgs = append(*cmdArgs, pkgPath)
			}
		} else {
			//No Spaces
			*cmdArgs = append(*cmdArgs, pkgToRemove.Path)
		}
	}

	return nil
}

/*
Compare user's package IDs to list of editable packages to determine
which ones to remove

@param conanIds user's package IDs
@param existingEditablePkgs list of editable packages
@return two arrays:
 1. list of editable pkgs to remove
 2. list of user's packages IDs not found in list of editable packages
*/
func findEditablePkgsToRemove(conanIds []ConanPkgRef, existingEditablePkgs []EditablePkg) ([]EditablePkg, []ConanPkgRef) {
	pkgsToRemove := []EditablePkg{}
	pkgsNotFound := []ConanPkgRef{}
	if len(conanIds) == 0 || len(existingEditablePkgs) == 0 {
		return pkgsToRemove, pkgsNotFound
	}
	// store editable packages in map for quick lookup
	editables := make(map[string]EditablePkg)
	for _, editablePkg := range existingEditablePkgs {
		editables[editablePkg.Id] = editablePkg
	}

	for _, conanPkg := range conanIds {
		editable, found := editables[conanPkg.getPkgIdStr(false, false, false)]
		if found {
			pkgsToRemove = append(pkgsToRemove, editable)
		} else {
			pkgsNotFound = append(pkgsNotFound, conanPkg)
		}
	}

	return pkgsToRemove, pkgsNotFound
}

/*
Process output from 'conan.exe editable remove <args>'. Determine
success or failure of command and return results

@param cmdOutput string with stderr + stdout from 'editable remove' cmd
@param pkgToRemove editable package to remove or "*" for remove all
@return pair of results
 1. pointer to array with any removed editable packages;
    format of data is struct InstalledPkgData; nil when error
 2. on success, nil for no error; on failure, error with cause

'editable remove' Output Examples:
Success - Removed editable 'bt_le_host/4.0.0@silabs': C:\dev\v6\repos\bluetooth-le\bluetooth_le_host\conanfile.py
Failure - WARN: No editables were removed
*/
func processEditableRemoveCmdOutput(cmdOutput string, pkgToRemove *EditablePkg) (*[]InstalledPkgData, error) {

	cmdOutputLc := strings.ToLower(strings.TrimSpace(cmdOutput))
	if strings.Contains(cmdOutputLc, "warn: no editables were removed") {
		// ERROR
		return nil, fmt.Errorf(ERR_MSG_EDITABLE_REMOVE_RM_PKG_FAIL, pkgToRemove.Id, pkgToRemove.Path)
	} else if strings.Contains(cmdOutputLc, "removed editable") {
		// SUCCESS
		removedPkgs := []InstalledPkgData{}
		// parse package data from output - 1+ line for "*" remove all
		outputScanner := bufio.NewScanner(strings.NewReader(cmdOutput))
		for outputScanner.Scan() {
			line := outputScanner.Text()
			line = strings.TrimSpace(line)

			// parse values from line, e.g. Removed editable '<pkgID>': <path>
			id, path, found := strings.Cut(line, ":")
			if found {
				path = strings.TrimSpace(path)
				if strings.HasSuffix(path, "conanfile.py") {
					// SLT local.json and tools.json stores the path to the package
					// directory, excluding the conanfile.py. So remove the conanfile.py
					// from the path to match path for removal from local.json and tools.json
					path = filepath.Dir(path)
				}
				id = strings.TrimSpace(id)
				// get <pkgID>
				pkgIdStr := extractPkgIdFromEditableAddOutput(id)

				if len(pkgIdStr) > 0 {
					var pkgData ConanPkgRef
					pkgData.load(pkgIdStr)
					removed := InstalledPkgData{Id: pkgData.Name,
						Version: pkgData.Version, Path: path,
						Ref: pkgIdStr, PackageType: "conan", Remote: ""}
					removedPkgs = append(removedPkgs, removed)
				}
			} else if pkgToRemove.Id != "*" {
				// in the event we fail to parse values from line, e.g. new output format,
				// rely on pkgToRemove values to create object
				var pkgData ConanPkgRef
				pkgData.load(pkgToRemove.Id)
				removed := InstalledPkgData{Id: pkgData.Name,
					Version: pkgData.Version, Path: pkgToRemove.Path,
					Ref: pkgToRemove.Id, PackageType: "conan", Remote: ""}
				removedPkgs = append(removedPkgs, removed)
			}
		} //for
		return &removedPkgs, nil
	}

	// unexpected output format?
	return nil, fmt.Errorf("Unexpected output format for package ID: '%s' / Path: %s. See log for error.", pkgToRemove.Id, pkgToRemove.Path)
}

// ============= PROGRESS REPORTING =================

// Writers used to print progress statements to stdout
var EditableRemoveProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var EditableRemoveProgressStderrWriters []io.Writer = []io.Writer{}

/*
Used to write command prgoress output to 1+ writers
*/
var EditableRemoveProgressStdoutWriter io.Writer

/*
Provider writer to capture output to stdout

NB: EditableRemoveProgressStdoutWriter is a Multiwriter that contains writers added to
EditableRemoveProgressStdoutWriters, which is an array of writers used to capture output
to streams such as os.stdout / application logging / writer for tests
*/
func getEditableRemoveProgressStdoutWriter() io.Writer {
	if EditableRemoveProgressStdoutWriter == nil {
		EditableRemoveProgressStdoutWriter = io.MultiWriter(EditableRemoveProgressStdoutWriters...)
	}
	return EditableRemoveProgressStdoutWriter
}
