/*******************************************************************************
 * @file
 * @brief Registration of a Conan package from a local working directory.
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
	"strings"

	"github.com/spf13/cobra"
)

var editableAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add an editable conan package",
	Long:  `Add an editable conan package`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== EDITABLE ADD COMMAND ==========================")
		// indicate output written to stdout/stderr
		return ExecuteEditableAddCmd(getEditableAddArgs())

	},
}

// Unit Tests: can use this to inject values
var TestEditableAddCmdArgs *EditableAddCmdArgs

func getEditableAddArgs() *EditableAddCmdArgs {
	// for Unit Tests
	if CONAN_TESTS_RUNNING && TestEditableAddCmdArgs != nil {
		return TestEditableAddCmdArgs
	}

	return &EditableAddCmdArgs{
		Id:            EditableAddId,
		ReleaseStream: EditableAddReleaseStream,
		Path:          EditableAddPath,
		ShowProgress:  EditableAddShowProgress,
		PrettyPrint:   EditableAddPrettyPrint,
		Update:        EditableAddUpdate,
	}
}

func init() {
	//INput
	editableAddCmd.Flags().StringVar(&EditableAddId, "id", "", "Input: single package ID. Expected format is name/version@silabs")
	editableAddCmd.Flags().StringVar(&EditableAddPath, "path", "", "Input: path to editable conan package, which must contain conanfile.py in root directory")
	editableAddCmd.Flags().StringVar(&EditableAddReleaseStream, "release-stream", "", "Release stream of packages to target. Set as channel in package IDs provided in arguments --id or --ref when package IDs have no Channel defined.")
	editableAddCmd.Flags().BoolVar(&EditableAddUpdate, "update", false, "Input: update path of existing editable package. ID will remain the same.")
	editableAddCmd.MarkFlagRequired("id")
	editableAddCmd.MarkFlagRequired("path")
	//Output
	editableAddCmd.Flags().BoolVar(&EditableAddShowProgress, "show-progress", false, "Output: Show progress of command")
	editableAddCmd.Flags().BoolVar(&EditableAddPrettyPrint, "pretty-print", false, "Output: Print JSON output with indentation")

}

var EditableAddId string
var EditableAddReleaseStream string
var EditableAddPath string
var EditableAddShowProgress bool
var EditableAddPrettyPrint bool
var EditableAddUpdate bool

type EditableAddCmdArgs struct {
	Id                 string
	ReleaseStream      string
	Path               string
	ShowProgress       bool
	PrettyPrint        bool
	Update             bool
	TestEditablePkgs   []EditablePkg
	TestSuccessOutput  string
	TestErrorOutput    string
	TestProgressOutput *strings.Builder
}

func (r *EditableAddCmdArgs) toString() string {
	return fmt.Sprintf(`
ID: %s
ReleaseStream: %s
Path: %s
ShowProgress: %v
PrettyPrint: %v
Update: %v
`, r.Id, r.ReleaseStream, r.Path, r.ShowProgress, r.PrettyPrint, r.Update)
}

const ERR_MSG_EDITABLE_ADD_NO_PKG_ID string = "No package ID provided for editable package"
const ERR_MSG_EDITABLE_ADD_NO_PKG_PATH string = "No package path provided for editable package"

/*
Execute 'register' command, which executes conan 'editable add' to
set package in editable mode.

@param mainArgs object with input args, including unit tests
@return error for fatal error; otherwise nil
*/
func ExecuteEditableAddCmd(mainArgs *EditableAddCmdArgs) error {

	ConanLog("EditableAdd Cmd Arguments: %s\n", (*mainArgs).toString())

	EditableAddProgressStdoutWriters = append(EditableAddProgressStdoutWriters, os.Stdout)

	if CONAN_TESTS_RUNNING && mainArgs.TestProgressOutput != nil {
		EditableAddProgressStdoutWriters = append(EditableAddProgressStdoutWriters, mainArgs.TestProgressOutput)
	}

	// basic validation of inputs
	if len((*mainArgs).Id) == 0 {
		showEmptyResult := true
		HandleCmdError("", errors.New(ERR_MSG_EDITABLE_ADD_NO_PKG_ID), showEmptyResult)

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestErrorOutput) > 0 {
			mainArgs.TestErrorOutput = ERR_MSG_EDITABLE_ADD_NO_PKG_ID
		}

		return nil
	}
	if len((*mainArgs).Path) == 0 {
		showEmptyResult := true
		HandleCmdError("", errors.New(ERR_MSG_EDITABLE_ADD_NO_PKG_PATH), showEmptyResult)

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestErrorOutput) > 0 {
			mainArgs.TestErrorOutput = ERR_MSG_EDITABLE_ADD_NO_PKG_PATH
		}

		return nil
	}

	if mainArgs.ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR)
		getEditableAddProgressStdoutWriter().Write([]byte(progressMsg))
	}
	InitializeConanHomeDir()

	conanIdsArr := ParseConanRefs((*mainArgs).Id)

	if len(conanIdsArr) == 0 {
		showEmptyResult := true
		HandleCmdError("", errors.New(ERR_MSG_EDITABLE_ADD_NO_PKG_ID), showEmptyResult)

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestErrorOutput) > 0 {
			mainArgs.TestErrorOutput = ERR_MSG_EDITABLE_ADD_NO_PKG_ID
		}
		return nil
	}
	// Apply the requested release stream before duplicate checks and command creation.
	ApplyReleaseStream(conanIdsArr, mainArgs.ReleaseStream)
	// Persist the normalized reference for duplicate detection.
	mainArgs.Id = conanIdsArr[0].getPkgIdStr(false, false, false)

	// report duplicates
	duplicates := findDuplicateExistingPkgs(mainArgs)
	status := generateDuplicatePkgsStatus(duplicates)
	if len(status) > 0 {

		if mainArgs.ShowProgress {
			progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
			getEditableAddProgressStdoutWriter().Write([]byte(progressMsg))
		}
		showEmptyResult := false
		HandleCmdError("", errors.New(status), showEmptyResult)

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestErrorOutput) > 0 {
			mainArgs.TestErrorOutput = status
		}

		return nil
	}

	var cmdArgs []string
	if err := registerEditableAddCmdFunc(&cmdArgs, conanIdsArr[0], (*mainArgs).Path); err != nil {
		showEmptyResult := true
		HandleCmdError("", err, showEmptyResult)

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestErrorOutput) > 0 {
			mainArgs.TestErrorOutput = err.Error()
		}

		return nil
	}

	//remotesJsonStr := ""
	var err error
	// merge remotes.json files before executing command
	ConanLog("Temporarily merge remotes.json files.\n")
	_, err = mergeRemotesJson()
	if err != nil {
		return fmt.Errorf("failed to merge files '%s' and '%s'. Reason: %v",
			USER_REMOTES_JSON_FILENAME, SLT_REMOTES_JSON_FILENAME, err)
	}
	userRemotesMerged := true

	// 5. execute remove command and get output
	// listeners used to report conan cmd progress
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener

	if mainArgs.ShowProgress {
		// capture progress and print out stdout from conan
		stdoutListener = nil
		//progress output from conan cmds are sent to stderr, not stdout
		stderrListener = EditableAddProgressStderrListener
	}

	// execute conan "editable add" cmd and get output & error
	cmdOutput, cmdError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
		stdoutListener, stderrListener)

	if userRemotesMerged {
		ConanLog("Restore remotes.json back to original content.\n")
		if err := restoreRemotesJsonFileContent(); err != nil {
			return fmt.Errorf("failed to restore remotes.json.\nReason: %v", err)
		}
	}

	ConanLog("Execution Results - Error: %v\nCmd Output: '%s'\n", cmdError, cmdOutput)
	// 6. check for error while parsing output
	if cmdError != nil {
		showEmptyResult := true
		HandleCmdError("", cmdError, showEmptyResult)

		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestErrorOutput) > 0 {
			mainArgs.TestErrorOutput = cmdError.Error()
		}

		return nil
	}
	results, resultsErr := processEditableAddCmdOutput(cmdOutput, mainArgs.Path, mainArgs.PrettyPrint)

	if resultsErr != nil && mainArgs.ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, "Failure! Editable package not added")
		getEditableAddProgressStdoutWriter().Write([]byte(progressMsg))
	}

	if mainArgs.ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
		getEditableAddProgressStdoutWriter().Write([]byte(progressMsg))
	}

	if resultsErr != nil {
		ConanLog("Failure! Editable package not added. Reason: '%v'\n", resultsErr)
		// capture error for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestErrorOutput) > 0 {
			mainArgs.TestErrorOutput = resultsErr.Error()
		}

		showEmptyResult := true
		HandleCmdError("", resultsErr, showEmptyResult)
		return nil
	} else {
		ConanLog("Success! Editable package added. Results: \n%s\n", results)
		// capture output for unit tests
		if CONAN_TESTS_RUNNING && len(mainArgs.TestSuccessOutput) > 0 {
			mainArgs.TestSuccessOutput = results
		}

		fmt.Fprintln(os.Stdout, results)
	}

	return nil
}

var (
	registerEditableAddCmdFunc = BuildConanEditableAddCmd
)

/*
Create conan 'editable add' command

@param cmdArgs array to store cmd arguments
@param pkgId package ID for editable package
@param pkgPath path to editable package; paths with
spaces will be adjusted to escape spaces
@return on success, nil for error; on failure, error
for cause of failure
*/
func BuildConanEditableAddCmd(cmdArgs *[]string, pkgId ConanPkgRef, pkgPath string) error {
	// confirm pkg IDs are provided
	if len(pkgId.Name) == 0 {
		return errors.New(ERR_MSG_EDITABLE_ADD_NO_PKG_ID)
	}
	if len(pkgPath) == 0 {
		return errors.New(ERR_MSG_EDITABLE_ADD_NO_PKG_PATH)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "editable", "add")

	*cmdArgs = append(*cmdArgs, "--name", pkgId.Name)

	*cmdArgs = append(*cmdArgs, "--version", pkgId.Version)

	*cmdArgs = append(*cmdArgs, "--user", pkgId.User)
	// Include the channel when the package reference specifies one.
	if len(pkgId.Channel) > 0 {
		*cmdArgs = append(*cmdArgs, "--channel", pkgId.Channel)
	}

	if strings.Contains(pkgPath, " ") {
		if IsWindowsOS() {
			pkgPath = "\"" + pkgPath + "\""
			*cmdArgs = append(*cmdArgs, pkgPath)
		} else {
			pkgPath = strings.ReplaceAll(pkgPath, " ", "\\ ")
			*cmdArgs = append(*cmdArgs, pkgPath)
		}
	} else {
		*cmdArgs = append(*cmdArgs, pkgPath)
	}

	return nil
}

/*
Process conan 'editable add' command output

@param cmdOutput string with stderr + stdout from conan command
@param pkgPath path to editable package
@param isPrettyPrint true to indent JSON output; false for compact JSON output
@return on success, string with JSON representation of editable package
(see struct InstalledPkgData for format) and nil for error; on failure, empty string
for output and error with cause
*/
func processEditableAddCmdOutput(cmdOutput string, pkgPath string, isPrettyPrint bool) (string, error) {
	result := ""
	var resultErr error
	errorKeywordIndex := strings.Index(cmdOutput, ERROR_KEYWORD)
	if errorKeywordIndex > -1 {
		// extract error message in output starting from index
		resultErr = processCmdOutputError(cmdOutput[errorKeywordIndex:])
	} else {
		result = processCmdOutputSuccess(cmdOutput, pkgPath, isPrettyPrint)
	}

	return result, resultErr
}

/*
Process error from cmd output

@param cmdOutputErr string with cmd error
@return if error is known, return user-friendly version of
error message; if error is not known, return cmd error
as-is/unchanged
*/
func processCmdOutputError(cmdOutputErr string) error {
	errMsg := cmdOutputErr
	translatedMsg := TranslateErrorMessage(cmdOutputErr)
	if len(translatedMsg) > 0 {
		errMsg = translatedMsg
	}

	return errors.New(errMsg)
}

/*
Process cmd output after successful cmd execution

@param cmdOutputSuccess string with stderr+stdout from cmd;
search for success output and convert to JSON representation of output
@param pkgPath path to editable package that was added
@param isPrettyPrint true to indent JSON output; false for compact JSON output
@return on success, string with JSON representation of editable package
(see struct InstalledPkgData for format) and nil for error; on failure, empty string
for output and error with cause

Exameple of Success Output:

	Reference 'bluetooth_mess/1.0.0@silabs' in editable mode
*/
func processCmdOutputSuccess(cmdOutputSuccess string, pkgPath string, isPrettyPrint bool) string {
	if len(cmdOutputSuccess) > 0 {
		cmdOutputSuccess = strings.TrimSpace(cmdOutputSuccess)
		outputScanner := bufio.NewScanner(strings.NewReader(cmdOutputSuccess))
		for outputScanner.Scan() {
			line := outputScanner.Text()
			line = strings.TrimSpace(line)
			// confirm match of success output statement:
			// Reference 'name/version@silabs' in editable mode
			if IsEditableAddSuccessMsg(line) {
				pkgIdStr := extractPkgIdFromEditableAddOutput(line)
				if len(pkgIdStr) > 0 {
					var pkgData ConanPkgRef
					pkgData.load(pkgIdStr)

					editablePkgData := InstalledPkgData{Id: pkgData.Name,
						Version: pkgData.Version, Path: pkgPath,
						Ref:         pkgIdStr,
						PackageType: "conan",
						Remote:      ""}

					var editablePkgs []InstalledPkgData
					editablePkgs = append(editablePkgs, editablePkgData)
					var jsonOutput []byte
					var jsonErr error
					if isPrettyPrint {
						jsonOutput, jsonErr = json.MarshalIndent(editablePkgs, "", "  ")
					} else {
						jsonOutput, jsonErr = json.Marshal(editablePkgs)
					}
					// 10. report JSON output to caller
					if jsonErr != nil {
						ConanLogError("Failed convert editable package to JSON string. Error: %v\n", jsonErr)
						return "[]"
					} else {
						return string(jsonOutput)
					}
				}
			}

		}
	}
	return ""
}

/*
Extract package ID from success statement from cmd output

@param cmdOutputLine single line with success statement
@return package ID extract from success statement; empty
string if package ID could not be extracted (e.g. wrong format)
*/
func extractPkgIdFromEditableAddOutput(cmdOutputLine string) string {

	_, after1, found1 := strings.Cut(cmdOutputLine, "'")
	if found1 && len(after1) > 0 {
		pkgId, _, found2 := strings.Cut(after1, "'")
		if found2 && len(pkgId) > 0 {
			return pkgId
		}
	}
	return ""
}

/*
Confirm if line from cmd output matches statement indicating cmd success

@param outputLine single line from cmd output
@return true when cmd statement indicates success; false otherwise
*/
func IsEditableAddSuccessMsg(outputLine string) bool {
	// confirm match of success output statement:
	// Reference 'name/version@silabs' in editable mode
	return strings.HasPrefix(outputLine, "Reference") &&
		strings.HasSuffix(outputLine, "in editable mode")
}

type DuplicateEditablePkgs struct {
	SameId     []InstalledPkgData
	SamePath   []InstalledPkgData
	SameIdPath []InstalledPkgData
}

/*
Find existing editable packages that have duplicated values (i.e. ID or path)
with the ones provided by the client

@param mainArgs values provided by client, i.e. ID and path
@return object with existing editable packages with dup values; empty
if no duplicate editable packages; never null
*/
func findDuplicateExistingPkgs(mainArgs *EditableAddCmdArgs) *DuplicateEditablePkgs {
	var duplicates DuplicateEditablePkgs
	duplicates.SameId = []InstalledPkgData{}
	duplicates.SamePath = []InstalledPkgData{}
	duplicates.SameIdPath = []InstalledPkgData{}

	existingPkgs := GetExistingEditablePackages((*mainArgs).TestEditablePkgs)
	if len(existingPkgs) == 0 {
		return &duplicates
	}

	var pkgId ConanPkgRef
	pkgId.load(mainArgs.Id)
	for _, editablePkgId := range existingPkgs {

		existingPath := normalizeEditablePkgPath(editablePkgId.Path)
		if filepath.Base(existingPath) == "conanfile.py" {
			existingPath = filepath.Dir(existingPath)
		}
		userProvidedPath := normalizeEditablePkgPath(mainArgs.Path)
		if filepath.Base(userProvidedPath) == "conanfile.py" {
			userProvidedPath = filepath.Dir(userProvidedPath)
		}
		pkgIdStr := pkgId.getPkgIdStr(false, false, false)

		isSameIdPath := pkgIdStr == editablePkgId.Id && strings.Contains(strings.ToLower(existingPath), strings.ToLower(userProvidedPath))
		isSameId := pkgIdStr == editablePkgId.Id && editablePkgId.Path != mainArgs.Path
		isSamePath := pkgIdStr != editablePkgId.Id && strings.Contains(strings.ToLower(existingPath), strings.ToLower(userProvidedPath))

		if isSameIdPath {
			// ID & Path
			pkg := InstalledPkgData{Id: pkgId.Name, Version: pkgId.Version,
				Path: existingPath, Ref: pkgIdStr, PackageType: "conan", Remote: ""}
			duplicates.SameIdPath = append(duplicates.SameIdPath, pkg)
		} else if isSameId {
			// ID
			if !(*mainArgs).Update {
				pkg := InstalledPkgData{Id: pkgId.Name, Version: pkgId.Version,
					Path: existingPath, Ref: pkgIdStr, PackageType: "conan", Remote: ""}
				duplicates.SameId = append(duplicates.SameId, pkg)
			}
		} else if isSamePath {
			// Path
			var existingPkg ConanPkgRef
			existingPkg.load(editablePkgId.Id)
			pkg := InstalledPkgData{Id: existingPkg.Name, Version: existingPkg.Version,
				Path: existingPath, Ref: editablePkgId.Id, PackageType: "conan", Remote: ""}
			duplicates.SamePath = append(duplicates.SamePath, pkg)
		}
	}
	return &duplicates
}

/*
Normalize file path for comparison with another file path

@param aPath path to normalize, e.g. Abs() > Clean()
@return on success, normalized path; on error, original path
with no changes
*/
func normalizeEditablePkgPath(aPath string) string {
	if len(aPath) > 0 {
		aPath, absErr := filepath.Abs(aPath) // on success, does clean() too
		if absErr != nil {
			ConanLogError("fail to get absolute path of '%s'. error: %v\n", aPath, absErr)
			// return as-is
			return aPath
		}
		return aPath
	}
	return ""
}

/*
Get existing editable packgages. See editableList.go for more details

@param testEditablePkgs array with editable pkgs for unit tests
@return array with existing editable paths; never nil
*/
func GetExistingEditablePackages(testEditablePkgs []EditablePkg) []EditablePkg {
	// For Unit tests
	if CONAN_TESTS_RUNNING && testEditablePkgs != nil {
		return testEditablePkgs
	}

	// Execute conan command 'editable list'
	var args EditableListArgs
	args.IsInitialize = false
	args.IsSuppressOutput = true
	editablePkgOutput := ExecuteEditableListCmd(args)

	if len((*editablePkgOutput).Errors) == 0 && len((*editablePkgOutput).Pkgs) > 0 {
		return (*editablePkgOutput).Pkgs
	}

	return []EditablePkg{}
}

const WARN_MSG_DUPLICATE_TMPLT string = `Warning! Editable package with same '%s' already exists. %s
%s
`
const WARN_MSG_DUPLICATE_OVRWRT_MSG string = `Use '--update' argument to update package path.`

/*
Generate warning message about duplicate existing editable packages based
on package values (ID, Path) from user.

@param duplicates object with existing editable packages known as duplicates
@return on 1+ duplicates, warning message; on zero duplicates, empty string
*/
func generateDuplicatePkgsStatus(duplicates *DuplicateEditablePkgs) string {
	var status strings.Builder

	if len((*duplicates).SameId) > 0 {
		addExistingPkgMessage(&status, &(*duplicates).SameId, "ID", WARN_MSG_DUPLICATE_OVRWRT_MSG)
	}
	if len((*duplicates).SamePath) > 0 {
		addExistingPkgMessage(&status, &(*duplicates).SamePath, "Path", "")
	}
	if len((*duplicates).SameIdPath) > 0 {
		addExistingPkgMessage(&status, &(*duplicates).SameIdPath, "ID & Path", "")
	}
	return status.String()
}

/*
Add warning messsage about duplicate existing editable package to status

@param status string builder to add warning message
@param existingPkgs array of duplicate existing editable package
@param statuType string indicating which values are duplicated, i.e. ID & Path, ID, Path
@param msgHelp string with extra instructions to user to handle duplicate values
*/
func addExistingPkgMessage(status *strings.Builder, existingPkgs *[]InstalledPkgData, statusType string, msgHelp string) {
	if len((*existingPkgs)) > 0 && status != nil {
		existPkgsJson := ""
		existPkgsJsonBytes, jsonErr := json.MarshalIndent(*existingPkgs, "", "  ")
		if jsonErr != nil {
			existPkgsJson = "[" + jsonErr.Error() + "]"
		} else {
			existPkgsJson = string(existPkgsJsonBytes)
		}
		errMsg := fmt.Sprintf(WARN_MSG_DUPLICATE_TMPLT, statusType, msgHelp, existPkgsJson)
		status.WriteString(errMsg)
	}
}

// ============= PROGRESS REPORTING =================

// Writers used to print progress statements to stdout
var EditableAddProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var EditableAddProgressStderrWriters []io.Writer = []io.Writer{}

/*
Used to write command prgoress output to 1+ writers
*/
var EditableAddProgressStdoutWriter io.Writer

/*
Provider writer to capture output to stdout

NB: EditableAddProgressStdoutWriter is a Multiwriter that contains writers added to
EditableAddProgressStdoutWriters, which is an array of writers used to capture output
to streams such as os.stdout / application logging / writer for tests
*/
func getEditableAddProgressStdoutWriter() io.Writer {
	if EditableAddProgressStdoutWriter == nil {
		EditableAddProgressStdoutWriter = io.MultiWriter(EditableAddProgressStdoutWriters...)
	}
	return EditableAddProgressStdoutWriter
}

/*
Listener/handler for reporting progress of command.

NB: implements function type ConanCmdOutputListener
for type IExecConanCmd interface. See common.go for definitions

@param line output from {conan.exe command <args>}
@return true indicates progress reporting is complete either due to
termination of successful or failed installation; false indicates
progress reporting is active
*/
func EditableAddProgressStderrListener(line string) bool {

	if strings.Contains(line, "Downloaded recipe revision") {
		// report downloads
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, line)
		getEditableAddProgressStdoutWriter().Write([]byte(progressMsg))

	} else if IsEditableAddSuccessMsg(line) {
		// report success output
		progressMsg := fmt.Sprintf("%s%s! %s\n", PROGRESS_PREFIX, SUCCESS_KEYWORD, line)
		getEditableAddProgressStdoutWriter().Write([]byte(progressMsg))
	}

	return false
}
