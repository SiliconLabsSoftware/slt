/*******************************************************************************
 * @file
 * @brief Dependency graph queries for Conan package references.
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
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"slices"
	"slt/slt_libs/engine_data"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

/*
dependenciesCmd represents the command to report dependencies for conan packages
*/
var dependenciesCmd = &cobra.Command{
	Use:   "dependencies",
	Short: "Show dependencies for conan packages",
	Long:  `Report dependencies for conan packages`,
	RunE: func(cmd *cobra.Command, args []string) error {

		ConanLog("========================== DEPENDENCIES COMMAND ==========================")
		params := installParams{
			ids:                 dependenciesIds,
			refs:                dependenciesRefs,
			deps:                dependenciesDeps,
			idFile:              dependenciesIdFile,
			isPrettyPrint:       dependenciesPrettyPrint,
			isShowProgress:      dependenciesShowProgress,
			outputFile:          dependenciesOutputFile,
			isInitialize:        dependenciesInitialize,
			isCheckUpdates:      dependenciesCheckUpdates,
			isUpdate:            dependenciesUpdate,
			isInsecure:          dependenciesInsecure,
			isOffline:           dependenciesOffline,
			useTargetOs:         dependenciesOs,
			useTargetArch:       dependenciesArch,
			useReleaseStream:    dependenciesReleaseStream,
			remotes:             dependenciesRemotes,
			remoteFiles:         dependenciesRemoteFiles,
			useSlconfPath:       dependenciesSlconfDir,
			useCompilerSettings: dependenciesCompilerSettings,
		}
		return ExecuteDependenciesCmd(&params, CreateDefaultDepsTestValues())
	},
}

var (
	// args - input - required
	dependenciesIds           string
	dependenciesRefs          string
	dependenciesDeps          string
	dependenciesIdFile        string
	dependenciesReleaseStream string

	// args - input - optional
	// var dependenciesRemote string
	// var dependenciesFormat string
	dependenciesPrettyPrint      bool
	dependenciesShowProgress     bool
	dependenciesOutputFile       string
	dependenciesInitialize       bool
	dependenciesCheckUpdates     bool
	dependenciesUpdate           bool
	dependenciesInsecure         bool
	dependenciesOs               string
	dependenciesArch             string
	dependenciesRemotes          string
	dependenciesRemoteFiles      []string
	dependenciesExecutionTime    time.Time
	dependenciesSlconfDir        string
	dependenciesCompilerSettings []string
	dependenciesOffline          bool
)

// Constants
const DEPS_CMD_OUTPUT_FORMAT_DEFAULT string = "json"
const DEPS_CONTENT_BEGIN_DELIMITER string = "--------"

// Error Messages
var zeroPkgIdsErrorMsg string = "'--id' argument is empty. Expected --ids <pkg/version@user/channel>[,<pkg/version@user/channel>,...]"
var noDepsContentErrorMsgTemplate string = "error: did not find delimiter '%s' indicating start of dependencies data not in output. Output:\n%s\n"

func init() {
	rootCmd.AddCommand(dependenciesCmd)
	// Required - Input
	dependenciesCmd.Flags().StringVar(&dependenciesIds, "id", "", "Input: Packages to find dependencies. Specify one or more package IDs separated by semicolons, e.g. 'pkgID1;pkgID2;pkgID3'. Package ID format is 'name/version@user/channel'.")
	dependenciesCmd.Flags().StringVar(&dependenciesRefs, "ref", "", "Input: Reference IDs of packages to find dependencies. Specify one or more package IDs separated by semicolons, e.g. 'pkgID1;pkgID2;pkgID3' <referenceID> pattern: 'name/version@user/channel|force|prerelease|escape|tool-requires#revision'")
	dependenciesCmd.Flags().StringVar(&dependenciesDeps, "deps", "", "Input: list of existing dependency conan package IDs. Specify one or more package IDs separated by semicolons, e.g. 'pkgID1;pkgID2;pkgID3'. Package ID format is 'name/version@user/channel#<recipe_revision>'.")
	dependenciesCmd.Flags().StringVar(&dependenciesIdFile, "id-file", "", "Input: Path to a text file whose contents are package IDs to find dependencies. Specify one or more package IDs separated by semicolons, e.g. 'pkgID1;pkgID2;pkgID3'. Package ID format is 'name/version@user/channel'. The file may contain the IDs on one or more lines.")
	dependenciesCmd.Flags().StringVar(&dependenciesReleaseStream, "release-stream", "", "Release stream of packages to target. Set as channel in package IDs provided in arguments --id or --ref when package IDs have no Channel defined.")
	dependenciesCmd.Flags().StringVar(&dependenciesOs, "os", "", "Input: Operating system for target package different than user's machine OS. Argument 'arch' is also required. Accepted values: windows, darwin (i.e. MacOS) or linux. Example: on Darwin/MacOS machine, get package dependencies for Windows package.")
	dependenciesCmd.Flags().StringVar(&dependenciesArch, "arch", "", "Input: Operating system architecture for target package different than user's machine OS architecture. Argument 'os' is also required. Accepted values: amd64 (i.e. x86_64) or arm64 (i.e. aarch64). Example: on MacOS/Darwin aarch64, get package dependencies for Windows x86_64 package.")
	dependenciesCmd.MarkFlagsRequiredTogether("os", "arch")

	// Optional - Input
	//dependenciesCmd.Flags().StringVar(&dependenciesFormat, "format", dependenciesFormatDefault, "Select the output format: json, plaintext")
	dependenciesCmd.Flags().BoolVar(&dependenciesPrettyPrint, "pretty-print", false, "Output: Print JSON with indentation")
	dependenciesCmd.Flags().BoolVar(&dependenciesShowProgress, "show-progress", false, "Output: Show progress of dependency operation")
	dependenciesCmd.Flags().StringVar(&dependenciesOutputFile, "output-file", "", "Output: Path to a file where command output (JSON) will be written instead of stdout. The file must have write access. If the file already exists, its contents will be overwritten without warning.")
	dependenciesCmd.Flags().BoolVar(&dependenciesInitialize, "initialize", false, "Input: Initialize Conan home directory")
	dependenciesCmd.Flags().BoolVar(&dependenciesCheckUpdates, "check-updates", false, "Output: Check for recipe updates")
	dependenciesCmd.Flags().BoolVar(&dependenciesUpdate, "update", false, "Output: Check for newer version or revision")
	dependenciesCmd.Flags().BoolVar(&dependenciesOffline, "offline", false, "Input: Offline mode. Use local cache only, no remote access. Default is false.")
	dependenciesCmd.Flags().BoolVar(&dependenciesInsecure, "insecure", false, "Input: Allow use of conan remotes with HTTP URLs or verify_ssl=false. By using this flag, you acknowledge and accept potential risks of using insecure connections.")
	dependenciesCmd.Flags().StringVar(&dependenciesRemotes, "remotes", "", "Input: List of one or more remote URLs delimited by | character.")
	dependenciesCmd.Flags().StringArrayVar(&dependenciesRemoteFiles, "remote-files", nil, "Input: Remote JSON file paths to temporarily merge before executing Conan.")
	dependenciesCmd.Flags().StringVar(&dependenciesSlconfDir, "of", "", "Output: Path to SLConf directory. Populates an SLT config file")
	dependenciesCmd.Flags().StringArrayVar(&dependenciesCompilerSettings, "compiler-settings", []string{}, "Input: one or more compiler settings in format 'key=value' for target toolchain . Example: --compiler-settings compiler=gcc --compiler-settings compiler.version=14.2.rel1")

}

// Global Variables for Tests
var TestDeps_ErrorOutput string = ""
var TestDeps_SuccessOutput string = ""
var TestDeps_RecipeContents string = ""
var TestDeps_ConanCmd string = ""
var TestDeps_ProgressStdout_Logger strings.Builder
var TestDeps_ProgressStderr_Logger strings.Builder

type testDepsCmd struct {
	errorOutput                 string
	isInitialize                bool
	isCancelCmdEarlyExecution   bool
	isCancelCmdLateExecution    bool
	confirmCancellation         bool
	conanHomeDirPath            string
	osArchProfile               string
	parseAndDecodeErrorMsg      string
	tempRemoteNamesArr          []string
	idFileIds                   string
	outputFile                  string
	existingConanLockFile       string
	updatedConanLockFile        string
	validateErr                 error
	isOffline                   bool
	conanLockfileContent        string
	conanLockfilePath           string
	buildRequiresDepsFromOutput []ConanPkgRef
	pythonReqDepTypeSet         []string
	buildReqDepTypeSet          []string
	duplicates                  DuplicateDepsById
}

func CreateDefaultDepsTestValues() *testDepsCmd {
	return &testDepsCmd{
		isInitialize:                false,
		isCancelCmdEarlyExecution:   false,
		isCancelCmdLateExecution:    false,
		confirmCancellation:         false,
		conanHomeDirPath:            "",
		osArchProfile:               "",
		errorOutput:                 "",
		idFileIds:                   "",
		outputFile:                  "",
		existingConanLockFile:       "",
		updatedConanLockFile:        "",
		validateErr:                 nil,
		isOffline:                   false,
		conanLockfileContent:        "",
		conanLockfilePath:           "",
		buildRequiresDepsFromOutput: []ConanPkgRef{},
		pythonReqDepTypeSet:         []string{},
		buildReqDepTypeSet:          []string{},
		duplicates:                  DuplicateDepsById{},
	}
}

const ERR_MSG_OFFLINE_MISSING_DEPS_TEMPLATE string = "Error: failed to resolve dependencies in local cache. Cause: "

const ERR_MSG_DUPLICATE_DEPS_FOUND string = `Error: duplicate dependencies found. Please revise your request and try again.
Duplicate Packages:
{DUPLICATE_PACKAGES_LIST}`

const ERR_MSG_DUPLICATE_DEPS_LIST_PLACEHOLDER string = "{DUPLICATE_PACKAGES_LIST}"

/*
Execute Dependencies command to report dependencies for conan pacakges

NB: uses custom conan command registered in {CONAN_HOME_DIR}/extensions/commands

@param list of one or more package IDs separated by commas, e.g. 'pkgID1,pkgID2,pkgID3'
@return JSON string with array of packages that dependencies for
a given package written to stdout; error are written to stderr
*/
func ExecuteDependenciesCmd(installParams *installParams, testValues *testDepsCmd) error {

	installParams.log()

	ConanLog("Begin Dependencies command. IDs: %v / Refs: %v / Deps: %v\n", installParams.ids, installParams.refs, installParams.deps)
	if installParams.deps != "" {
		// Stub: accept lock-driven --deps without failing; resolution still uses --id / --ref.
		ConanLog("Dependencies --deps received (stub, not applied to resolution): %v\n", installParams.deps)
	}

	DepsProgressStdoutWriters = append(DepsProgressStdoutWriters, os.Stdout)

	if installParams.isInitialize || !IsConanHomeInitializedWithRequiredFiles() {
		if installParams.isShowProgress {
			progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR)
			getDepsProgressStdoutWriter().Write([]byte(progressMsg))
		}
		InitializeConanHomeDir()
		testValues.isInitialize = true
	}
	if err := checkAndRestoreRemotesFromBackup(); err != nil {
		return fmt.Errorf("failed to restore remotes from backup: %w", err)
	}

	var tempRemoteUrls []string
	if len(installParams.remotes) > 0 {
		ConanLog("Temporary remote URLs provided: %v\n", installParams.remotes)
		parseAndDecodeRemoteUrls(installParams.remotes, &tempRemoteUrls, &testValues.parseAndDecodeErrorMsg)
	}

	if installParams.isShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_SECURITY_CHECK)
		getDepsProgressStdoutWriter().Write([]byte(progressMsg))
	}
	securityErrors := SecurityCheck(&tempRemoteUrls, installParams.isInsecure)
	if len(*securityErrors) > 0 {
		ReportSecurityErrors(securityErrors)
		return nil
	}

	isDepsCmdCanceled := false
	cancelDepsCmdChan := make(chan os.Signal, 1)
	signal.Notify(cancelDepsCmdChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		sig := <-cancelDepsCmdChan
		if sig != nil {
			isDepsCmdCanceled = true
			// set unit test var to confirm cancellation
			if testValues.isCancelCmdEarlyExecution || testValues.isCancelCmdLateExecution {
				testValues.confirmCancellation = true
			}
			fmt.Println("Canceling dependencies command")
		}
	}()
	//defer signal.Stop(cancelDepsCmdChan)
	//defer close(cancelDepsCmdChan)

	// select package IDs
	// conanRefIds, conanRefErr := SelectArgIdRefValue(ids, refs)
	// if conanRefErr != nil {
	// 	HandleCmdError("", conanRefErr)
	// 	return nil
	// }
	if len(installParams.ids) == 0 && len(installParams.refs) == 0 && len(installParams.idFile) == 0 {
		errorMsg := ERR_MSG_INSTALL_ID_REF_MISSING
		showEmptyResult := true
		HandleCmdError("", errors.New(errorMsg), showEmptyResult)
		TestDeps_ErrorOutput = errorMsg
		return nil
	}
	// validate OS & Arch values
	if (len(installParams.useTargetOs) > 0 && len(installParams.useTargetArch) == 0) ||
		(len(installParams.useTargetOs) == 0 && len(installParams.useTargetArch) > 0) {
		showEmptyResult := true
		missingArgName := "arch"
		if len(installParams.useTargetOs) == 0 {
			missingArgName = "os"
		}
		errMsg := fmt.Sprintf(ERR_MSG_COMMON_OS_ARCH_MISSING_TMPLT, missingArgName)
		testValues.errorOutput = errMsg
		HandleCmdError("", errors.New(errMsg), showEmptyResult)
		return nil
	}

	// unit test - user simulate user cancellation after cmd execution
	if testValues.isCancelCmdEarlyExecution {
		cancelDepsCmdChan <- os.Interrupt
	}

	// Read package IDs from --id-file when provided. File must be a text file
	// with group/others read permission; contents are semicolon-separated IDs.
	idFileIds := ""
	if len(installParams.idFile) > 0 {
		var readErr error
		idFileIds, readErr = readPackageIdsFromFile(installParams.idFile)
		if readErr != nil {
			showEmptyResult := true
			testValues.errorOutput = readErr.Error()
			HandleCmdError("", readErr, showEmptyResult)
			return nil
		}
		testValues.idFileIds = idFileIds
	}

	// Parse package IDs from --id, --ref, and --id-file and merge into one list.
	conanIdArr := ParseConanRefs(installParams.ids)
	conanRefArr := ParseConanRefs(installParams.refs)
	conanIdFileArr := ParseConanRefs(idFileIds)
	allIdsRefs := []ConanPkgRef{}
	if len(conanIdArr) > 0 {
		allIdsRefs = append(allIdsRefs, conanIdArr...)
	}
	if len(conanRefArr) > 0 {
		allIdsRefs = append(allIdsRefs, conanRefArr...)
	}
	if len(conanIdFileArr) > 0 {
		allIdsRefs = append(allIdsRefs, conanIdFileArr...)
	}

	// Apply the requested release stream to references without a channel.
	ApplyReleaseStream(allIdsRefs, installParams.useReleaseStream)

	if len(allIdsRefs) == 0 {
		showEmptyResult := true
		errorMsg := ERR_MSG_INSTALL_ID_REF_MISSING
		testValues.errorOutput = errorMsg
		HandleCmdError("", errors.New(errorMsg), showEmptyResult)
		TestDeps_ErrorOutput = errorMsg
		return nil
	}

	// Latest Package Versions
	findLatestVersionIndex := slices.IndexFunc(allIdsRefs, func(pkg ConanPkgRef) bool {
		return pkg.Version == "" || pkg.Version == "~"
	})
	// For any packages with no version or version is ~, find its latest version
	if findLatestVersionIndex > -1 {
		//findLatestStatus := "Find Latest Package Versions"

		if installParams.isShowProgress {
			progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_FIND_LATEST_VERSIONS_STATUS)
			getDepsProgressStdoutWriter().Write([]byte(progressMsg))
		}

		ConanLog(PROGRESS_FIND_LATEST_VERSIONS_STATUS)

		// update package to latest version
		updatePackageIdToLatestVersion(allIdsRefs, tempRemoteUrls, installParams.remoteFiles)
	}

	ConanLog("Dependencies command IDs/Refs Before Validation: %v\n", allIdsRefs)

	// validate package versions
	if installParams.isShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_VALIDATE_PACKAGE_VERSIONS)
		getDepsProgressStdoutWriter().Write([]byte(progressMsg))
	}
	ConanLog("Validating package versions...")
	validateErr := ValidateConanPkgVersions(allIdsRefs)
	if validateErr != nil {
		showEmptyResult := true
		testValues.errorOutput = validateErr.Error()
		HandleCmdError("", validateErr, showEmptyResult)
		return nil
	}

	if isDepsCmdCanceled {
		ConanLog("Terminating dependencies cmd before recipe creation")
		return nil
	}

	profileFilename := ""
	if len(installParams.useTargetOs) > 0 && len(installParams.useTargetArch) > 0 {
		profileFilename = findProfileFile(installParams.useTargetOs, installParams.useTargetArch)
		testValues.osArchProfile = profileFilename
		ConanLog("Set profile %s for target OS '%s' and Arch '%s'\n", profileFilename, installParams.useTargetOs, installParams.useTargetArch)
	}
	activeProfile := resolveDependenciesProfileName(profileFilename)

	escapedRefs := collectEscapedConanRefs(allIdsRefs)
	conanProfile, profileEscapeRestore, escapePatchErr := applyEscapeReplaceRequiresToProfile(activeProfile, escapedRefs)
	if escapePatchErr != nil {
		showEmptyResult := true
		testValues.errorOutput = escapePatchErr.Error()
		HandleCmdError("", escapePatchErr, showEmptyResult)
		return escapePatchErr
	}
	if profileEscapeRestore != nil {
		progressMsg := fmt.Sprintf("%stemp profile %s is used\n", PROGRESS_PREFIX, conanProfile)
		getDepsProgressStdoutWriter().Write([]byte(progressMsg))
		defer func() {
			if restoreErr := restoreProfileEscapeBackup(profileEscapeRestore); restoreErr != nil {
				ConanLogError("Failed to remove escape temp conan profile: %v\n", restoreErr)
			}
		}()
	}

	// Create Recipe file (.py) with package IDs as
	// 'required' packages to find their dependencies
	recipeFuncName := "DependenciesRecipe"
	recipePath, createRecipeErr := CreateAndLogRecipe(allIdsRefs, recipeFuncName)
	if createRecipeErr != nil {
		return createRecipeErr
	}

	// create conan lockfile
	conanLockfilePath, conanLockfileErr := SetupConanLockfile(installParams, testValues, recipePath, allIdsRefs)
	if conanLockfileErr != nil {
		ConanLogError(conanLockfileErr.Error())
		return conanLockfileErr
	}

	// build slt dependencies command
	var cmdArgs []string
	buildCmdErr := BuildConanSltDependenciesCmd(&cmdArgs, installParams.isCheckUpdates,
		installParams.isUpdate, conanProfile, recipePath, installParams.useSlconfPath,
		installParams.useCompilerSettings, installParams.isOffline, conanLockfilePath)

	ConanLog("Dependencies command args: %v\n", cmdArgs)
	if len(TestDeps_ConanCmd) > 0 {
		TestDeps_ConanCmd = strings.Join(cmdArgs, " ")
	}

	if buildCmdErr != nil {
		ConanLogError("Dependencies build args error: %v\n", buildCmdErr)
		TestDeps_ErrorOutput = buildCmdErr.Error()
		showEmptyResult := true
		ReportExecuteCmdError(buildCmdErr, showEmptyResult)
		return nil
	}

	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener
	if installParams.isShowProgress {
		stdoutListener = DepsProgressStdoutListener
		stderrListener = DepsProgressStdoutListener
	}

	if isDepsCmdCanceled {
		ConanLog("Terminating dependencies cmd...Delete conan files and exit before cmd execution.")
		DeleteConanFile(recipePath)
		DeleteConanFile(conanLockfilePath)
		return nil
	}

	remotesBackupFilename := ""
	remotesFileName := ""
	userRemotesMerged := false
	remotesJsonStr := ""
	if len(tempRemoteUrls) > 0 {
		var err error
		remotesFileName, remotesBackupFilename, remotesJsonStr, err = replaceRemotes(true, tempRemoteUrls)
		if err != nil {
			return fmt.Errorf("error remotes update: %w", err)
		}
	} else {
		// merge remotes.json files before executing command
		ConanLog("Temporarily merge remotes.json files.\n")
		var err error
		remotesJsonStr, err = mergeRemotesJsonFromFiles(installParams.remoteFiles)
		if err != nil {
			return fmt.Errorf("failed to merge files '%s' and '%s'. Cause: %v",
				USER_REMOTES_JSON_FILENAME, SLT_REMOTES_JSON_FILENAME, err)
		}
		userRemotesMerged = true
	}

	ConanLog("Dependencies cmd: remotes.json content:\n%s\n", remotesJsonStr)

	if installParams.isShowProgress {
		dependenciesExecutionTime = time.Now()
	} else {
		dependenciesExecutionTime = time.Time{}
	}
	// execute dependencies command
	cmdStdoutStderr, cmdErr := ExecuteConanCmdWithProgress(nil, &cmdArgs, stdoutListener, stderrListener)

	if remotesBackupFilename != "" && remotesFileName != "" {
		// remove temporary remotes from remotes.json
		ConanLog("Restore remotes.json back to original content.\n")
		if err := restoreRemotes(remotesFileName, remotesBackupFilename); err != nil {
			return fmt.Errorf("error restoring remotes: %w", err)
		}
	}

	if userRemotesMerged {
		ConanLog("Restore remotes.json back to original content.\n")
		if err := restoreRemotesJsonFileContent(); err != nil {
			return fmt.Errorf("failed to restore remotes.json.\nReason: %v", err)
		}
	}

	// clean up - delete conan files
	DeleteConanFile(recipePath)
	DeleteConanFile(conanLockfilePath)

	if isDepsCmdCanceled {
		ConanLog("Terminating dependencies cmd...Exit after cmd execution.")
		return nil
	}

	if cmdErr != nil {
		ConanLogError("Dependencies execution error: %v\n", cmdErr)
		TestDeps_ErrorOutput = cmdErr.Error()
		showEmptyResult := true
		HandleCmdError(cmdStdoutStderr, cmdErr, showEmptyResult)
		return nil
	}

	if isDepsCmdCanceled {
		ConanLog("Terminating dependencies cmd...Exit after cmd execution err check.")
		return nil
	}

	// extract Build requirements references for diagnostic logging
	buildRequiresDeps := extractBuildRequiresDepsFromOutput(cmdStdoutStderr)
	testValues.buildRequiresDepsFromOutput = buildRequiresDeps
	ConanLog("Dependencies Build requirements: %v\n", buildRequiresDeps)

	// extract dependencies data from output; when output
	// contains error, it will be returned in depsErr
	depsArr := []ConanSltDepsJson{}
	depsErr := CollectDependenciesFromOutput(cmdStdoutStderr, DEPS_CMD_OUTPUT_FORMAT_DEFAULT, &depsArr)
	ConanLog("Collect dependencies output: %v\n", depsArr)

	if depsErr != nil {
		ConanLogError("Collect dependencies error: %v\n", depsErr)
		var errOutput error

		newErrMsg := TranslateErrorMessage(cmdStdoutStderr)
		if len(newErrMsg) > 0 {
			// provide user-friendly error message
			errOutput = errors.New(newErrMsg)
		} else if installParams.isOffline {
			// when offline is true, return user-friendly error message
			// when Conan fails to resolve dependencies in local cache
			originalErrMsg := depsErr.Error()
			// remove ERROR_KEYWORD from error message
			originalErrMsg = strings.TrimPrefix(originalErrMsg, ERROR_KEYWORD)
			originalErrMsg = strings.TrimSpace(originalErrMsg)
			errOutput = errors.New(ERR_MSG_OFFLINE_MISSING_DEPS_TEMPLATE + originalErrMsg)
		} else {
			// return original error message from Conan output
			errOutput = depsErr
		}
		TestDeps_ErrorOutput = errOutput.Error()
		showEmptyResult := true
		ReportExecuteCmdError(errOutput, showEmptyResult)
		return nil
	}

	if isDepsCmdCanceled {
		ConanLog("Terminating dependencies cmd...Exit after processing cmd execution output")
		return nil
	}

	// set dependency types before converting dependency data to JSON
	setDepsDependencyTypes(&depsArr, buildRequiresDeps, testValues)

	// detect duplicate conan packages by Id before converting to JSON output
	duplicates := findDuplicateDepsById(depsArr)
	testValues.duplicates = duplicates
	if len(duplicates) == 0 {
		ConanLog("No duplicate dependencies found in depsArr.\n")
	} else {
		ConanLogError("Duplicate dependencies found in depsArr: %v\n", duplicates)
		duplicateErr := createDuplicateDepsFoundError(duplicates)
		testValues.errorOutput = duplicateErr.Error()
		showEmptyResult := true
		ReportExecuteCmdError(duplicateErr, showEmptyResult)
		return nil
	}

	// convert dependencies data into JSON format
	jsonOutput, jsonErr := createJsonFromDepsFound(&depsArr, installParams.isPrettyPrint)

	if jsonErr != nil {
		ConanLogError("Collect dependencies json error: %v\n", jsonErr)
		TestDeps_ErrorOutput = jsonErr.Error()
		showEmptyResult := true
		ReportExecuteCmdError(jsonErr, showEmptyResult)
		return nil
	}

	if len(TestDeps_SuccessOutput) > 0 {
		TestDeps_SuccessOutput = string(jsonOutput)
	}

	ConanLog("Dependencies json output: %v\n", string(jsonOutput))

	if len(installParams.outputFile) > 0 {
		// write output to file
		writeErr := writeInstallJsonOutputToFile(installParams.outputFile, string(jsonOutput))
		if writeErr != nil {
			TestDeps_ErrorOutput = writeErr.Error()
			showEmptyResult := true
			errMsg := "Error: packages were found successfully, but " + writeErr.Error()
			ConanLogError("Dependencies Command Output. Writing JSON output to file error: %v\n", errMsg)
			ReportExecuteCmdError(errors.New(errMsg), showEmptyResult)
		} else {
			ConanLog("Dependencies Command output written to file: %s\n", installParams.outputFile)
		}
	} else {
		// write output to stdout
		fmt.Println(string(jsonOutput))
	}

	return nil
}

// function pointers for unit tests
var (
	CreateConanLockfileContentFunc = CreateConanLockfileContent
	CreateConanLockfileFunc        = CreateConanLockfile
)

const ERR_MSG_CONAN_LOCKFILE_LOAD_FAILED = "failed to load conan dependencies from file"
const ERR_MSG_CONAN_LOCKFILE_NO_PARENT_DEPS = "no parent dependencies provided"
const ERR_MSG_CONAN_LOCKFILE_CREATE_CONTENT_FAILED = "failed to create conan lockfile content"
const ERR_MSG_CONAN_LOCKFILE_WRITE_FAILED = "failed to write conan lockfile content to file"

/*
Create conan lockfile

@param installParams install parameters
@param testValues capture values for unit tests
@param recipePath path to recipe file
@return on success, returns path to conan lockfile and nil for error; on failure, returns empty string and error
*/
func SetupConanLockfile(installParams *installParams, testValues *testDepsCmd, recipePath string, requestRefs []ConanPkgRef) (string, error) {
	if len(installParams.deps) > 0 {
		ConanLog("Loading conan dependencies from file: %s\n", installParams.deps)
		depsFromFile, err := engine_data.LoadConanDepsFromFile(installParams.deps)
		if err != nil {
			errMsg := fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_LOCKFILE_LOAD_FAILED, installParams.deps, err)
			ConanLogError(errMsg.Error())
			return "", errMsg
		}
		ConanLog("Loaded conan dependencies from file: %v\n", depsFromFile)
		if len(depsFromFile) == 0 {
			return "", errors.New(ERR_MSG_CONAN_LOCKFILE_NO_PARENT_DEPS)
		}

		requestToolRequireNames := collectRequestToolRequireNames(requestRefs)
		lockfileRequiresDeps := []ConanPkgRef{}
		lockfileBuildRequiresDeps := []ConanPkgRef{}
		lockfilePythonRequiresDeps := []ConanPkgRef{}
		for _, dep := range depsFromFile {
			if strings.TrimSpace(dep.Ref) == "" {
				continue
			}
			parsed := ParseConanRefs(dep.Ref)
			if len(parsed) == 0 {
				continue
			}
			pkgRef := parsed[0]
			switch {
			case isConanLockfileBuildRequire(pkgRef, requestToolRequireNames):
				lockfileBuildRequiresDeps = append(lockfileBuildRequiresDeps, pkgRef)
			case isConanLockfilePythonRequire(dep, pkgRef):
				lockfilePythonRequiresDeps = append(lockfilePythonRequiresDeps, pkgRef)
			default:
				lockfileRequiresDeps = append(lockfileRequiresDeps, pkgRef)
			}
		}
		if len(lockfileRequiresDeps) == 0 && len(lockfileBuildRequiresDeps) == 0 && len(lockfilePythonRequiresDeps) == 0 {
			return "", errors.New(ERR_MSG_CONAN_LOCKFILE_NO_PARENT_DEPS)
		}

		// create conan lockfile content
		conanLockfileContent, conanLockfileErr := CreateConanLockfileContentFunc(lockfileRequiresDeps, lockfileBuildRequiresDeps, lockfilePythonRequiresDeps, CONAN_LOCKFILE_TEMPLATE)
		if conanLockfileErr != nil {
			createLockfileContentErr := fmt.Errorf("%s Error: %v\n", ERR_MSG_CONAN_LOCKFILE_CREATE_CONTENT_FAILED, conanLockfileErr)
			return "", createLockfileContentErr
		}
		testValues.conanLockfileContent = conanLockfileContent
		ConanLog("Conan lockfile content:\n%s\n\n", conanLockfileContent)

		if len(conanLockfileContent) > 0 {
			// write lockfile contents to conan.lock file in same directory as recipe file
			conanLockfilePath, createConanLockfileErr := CreateConanLockfileFunc(conanLockfileContent, recipePath)
			if createConanLockfileErr != nil {
				writeLockfileErr := fmt.Errorf("%s %s: %w", ERR_MSG_CONAN_LOCKFILE_WRITE_FAILED, conanLockfilePath, createConanLockfileErr)
				return "", writeLockfileErr
			}
			testValues.conanLockfilePath = conanLockfilePath
			ConanLog("Created conan lockfile at %s\n", conanLockfilePath)
			return conanLockfilePath, nil
		}
	}
	return "", nil
}

// collectRequestToolRequireNames returns names of top-level request packages that
// are tool/build requires (those become recipe tool_requires).
func collectRequestToolRequireNames(requestRefs []ConanPkgRef) map[string]struct{} {
	names := make(map[string]struct{})
	for _, ref := range requestRefs {
		if ref.hasFlag(FLAG_TOOL_REQUIRES) || ref.hasFlag(FLAG_BUILD_REQUIRES) {
			if name := strings.TrimSpace(ref.Name); name != "" {
				names[name] = struct{}{}
			}
		}
	}
	return names
}

// isConanLockfileBuildRequire reports whether a deps.json entry belongs in Conan's
// build_requires section. Child type "tools" alone is not enough: transitive tools
// packages are often regular requires. Use ref flags and top-level request
// tool-requires names instead.
func isConanLockfileBuildRequire(pkgRef ConanPkgRef, requestToolRequireNames map[string]struct{}) bool {
	if pkgRef.hasFlag(FLAG_BUILD_REQUIRES) || pkgRef.hasFlag(FLAG_TOOL_REQUIRES) {
		return true
	}
	_, isRequestToolRequire := requestToolRequireNames[pkgRef.Name]
	return isRequestToolRequire
}

// isConanLockfilePythonRequire reports whether a deps.json entry belongs in Conan's
// python_requires section.
func isConanLockfilePythonRequire(dep engine_data.ConanDeps, pkgRef ConanPkgRef) bool {
	if pkgRef.hasFlag(FLAG_PYTHON_REQUIRES) {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(dep.Child), "python_requires")
}

/*
Build 'slt dependencies' command, which is custom conan
command registered in {CONAN_HOME_DIR}/extensions/commands

@param cmdBldr store generated command
@param packageIds array of package IDs to include in command
@return nil when no error occurs; error indicating failure
to build command
*/
func BuildConanSltDependenciesCmd(cmdArgs *[]string, isCheckForUpdates bool, isUpdate bool, profileFilename string,
	recipePath string, slconfDir string, useCompilerSettings []string, isOffline bool, conanLockfilePath string) error {

	//confirm required input is provided
	if len(recipePath) == 0 {
		return errors.New(ERR_MSG_RECIPE_PATH_EMPTY)
	}

	// set SLT dependencies command
	*cmdArgs = append(*cmdArgs, "slt", "dependencies")

	if isCheckForUpdates {
		*cmdArgs = append(*cmdArgs, "--check-updates")
	}
	if isUpdate {
		*cmdArgs = append(*cmdArgs, "--update")
	}

	if len(profileFilename) > 0 {
		*cmdArgs = append(*cmdArgs, "--profile", profileFilename)
	} else {
		*cmdArgs = append(*cmdArgs, "--profile", dependenciesDefaultProfileName)
	}

	if len(useCompilerSettings) > 0 {
		convertCompilerSettingsToConanCommandArguments(cmdArgs, useCompilerSettings, installCompilerSettingsMappingFunc())
	}

	// for now, always set output format to JSON for
	// consistent parsing of output. support for 'plaintext'
	// format can be added later
	//if isJsonFormat(dependenciesFormat) {
	*cmdArgs = append(*cmdArgs, "-f", DEPS_CMD_OUTPUT_FORMAT_DEFAULT)
	//}

	// when offline is true, only use local cache and do not use remotes
	if isOffline {
		*cmdArgs = append(*cmdArgs, "--no-remote")
	}

	if len(conanLockfilePath) > 0 {
		*cmdArgs = append(*cmdArgs, "--lockfile", conanLockfilePath)
	}

	// add path to recipe file at end of command
	*cmdArgs = append(*cmdArgs, recipePath)

	if slconfDir != "" {
		*cmdArgs = append(*cmdArgs, "--output-folder", slconfDir)
	}

	return nil
}

/*
Indicate if output format is JSON or not

@param selected output format: json, plaintext
@return true if selected format is json; false otherwise
*/
func isJsonFormat(outputFormat string) bool {
	return len(outputFormat) > 0 && strings.EqualFold(strings.ToLower(outputFormat), DEPS_CMD_OUTPUT_FORMAT_DEFAULT)
}

/*
Extract dependencies data from output and store in provided
data structure

@param output with dependencies data from slt dependencies
command output
@param selected output format: json, plaintext
@param depsData data structure to store dependencies data in
@return on success, error is nil; otherwise error indicates cause for failure
*/
func CollectDependenciesFromOutput(output string, outputFormat string, depsData *[]ConanSltDepsJson) error {
	// check output for error messages and report errors, if any
	errorInOutput := GetErrorFromOutput(output)
	if errorInOutput != nil {
		return errorInOutput
	}

	// search for substring that indicates start of dependencies content in output
	depsContent := parseDepsContentFromOutput(output)

	// report that dependencies content was not found in output
	if len(depsContent) == 0 {
		return fmt.Errorf(noDepsContentErrorMsgTemplate, DEPS_CONTENT_BEGIN_DELIMITER, output)
	}

	// parse dependencies from formatted content
	if isJsonFormat(outputFormat) {
		jsonErr := extractDepsFromJsonOutput(depsContent, depsData)
		if jsonErr != nil {
			return jsonErr
		}
	} else {
		outputErr := fmt.Errorf("error: unsupported output format.\nFormat: %s\nOutput: %s", outputFormat, output)
		showEmptyResult := true
		ReportExecuteCmdError(outputErr, showEmptyResult)
	}

	return nil
}

/*
Parse and extract dependencies data from output.

NB: output begins with conan status followed by delimiter
(see variable depsContentStartDelimiter) followed by
dependencies data.

@return dependencies data extracted from output; empty
string if invalid input or error occurred during
extraction
*/
func parseDepsContentFromOutput(output string) string {
	// validate input
	if len(output) == 0 {
		return ""
	}
	// find delimiter that is followed by dependencies data
	depsContentStartIdx := strings.Index(output, DEPS_CONTENT_BEGIN_DELIMITER)

	depsContent := ""
	if depsContentStartIdx > -1 {
		// extract text from output starting after delimiter
		depsContent = output[depsContentStartIdx+len(DEPS_CONTENT_BEGIN_DELIMITER):]
	}

	return depsContent
}

// --- Data Storage for SLT Dependencies Cmd Data ---
// Struct with package fields for one package within
// dependencies data returned by SLT dependencies command.
// This is used to convert JSON string with dependencies
// data (from command output) into JSON objects, which
// can be transformed into a JSON format usable by
// SLT Core.
type ConanDepJsonData struct {
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	User            string            `json:"user"`
	Channel         string            `json:"channel"`
	RecipeRevision  string            `json:"recipe_revision"`
	PackageId       string            `json:"package_id"`
	PackageRevision string            `json:"package_revision"`
	RemoteName      string            `json:"remote_name"`
	RemoteUrl       string            `json:"remote_url"`
	BinaryStatus    string            `json:"binary_status"`
	PackageFolder   string            `json:"package_folder"`
	PackageType     string            `json:"package_type"`
	Installed       bool              `json:"installed"`
	SltRequirements map[string]string `json:"slt_requirements"`
	PythonRequires  string            `json:"python_requires,omitempty"`
}

// --- Data Storage for SLT Core ---
// Struct with package fields for one package used by SLT Core.
// This will be used to transforme dependencies data from SLT
// dependencies command output into a JSON format usable by SLT Core.
type ConanSltDepsJson struct {
	Id            string                 `json:"id"`
	Version       string                 `json:"version"`
	Ref           string                 `json:"ref"`
	InstallerType string                 `json:"type"`
	InstalledPath string                 `json:"path"`
	PackageType   string                 `json:"package_type"`
	CrossBoundary []SltCrossBoundaryJson `json:"crossBoundary,omitempty"`
}

// DuplicateDepsById maps duplicate package Id values to their Ref values.
type DuplicateDepsById map[string][]string

// --- Data Storage for SLT Core Cross Boundaries ---
// Cross Boundary dependencies are tools/software pkg in other repos
// (i.e git, P2) that are needed by packages from Conan repos.
// Struct with package fields for one tool/software pkg.
// This will be used to transforme dependencies data from SLT
// dependencies command output into a JSON format usable by SLT Core.
type SltCrossBoundaryJson struct {
	Id      string `json:"id"`
	Version string `json:"version"`
}

/*
Extract JSON dependencies data from SLT dependencies
command output and store in data structure for
further post-processing

@param jsonOutput string with JSON dependencies data
@param depsData array to store extracted dependencies data
@return on success, nil for error; on failure, error with cause
for failure
*/
func extractDepsFromJsonOutput(jsonOutput string, depsData *[]ConanSltDepsJson) error {

	// create data structure to store JSON objects
	var jsonData map[string]ConanDepJsonData

	// convert JSON string with dependencies data in JSON objects
	jsonErr := json.Unmarshal([]byte(jsonOutput), &jsonData)

	// report error creating JSON objects to caller, e.g. malformed JSON?
	if jsonErr != nil {
		return jsonErr
	}

	// process each JSON object with package data for each dependency
	pythonRequiresMap := make(map[string]string)
	for _, pkgObj := range jsonData {
		// create ref for JSON output
		var refBldr strings.Builder
		if len(pkgObj.Name) > 0 {
			refBldr.WriteString(pkgObj.Name)
		}
		if len(pkgObj.Version) > 0 {
			refBldr.WriteString("/")
			refBldr.WriteString(pkgObj.Version)
		}
		if len(pkgObj.User) > 0 {
			refBldr.WriteString("@")
			refBldr.WriteString(pkgObj.User)
		}
		if len(pkgObj.Channel) > 0 {
			refBldr.WriteString("/")
			refBldr.WriteString(pkgObj.Channel)
		}
		if len(pkgObj.RecipeRevision) > 0 {
			refBldr.WriteString("#")
			refBldr.WriteString(pkgObj.RecipeRevision)
		}
		packageFolder := ""
		if len(pkgObj.PackageFolder) > 0 {
			packageFolder = pkgObj.PackageFolder
		}
		packageType := ""
		if len(pkgObj.PackageType) > 0 {
			packageType = pkgObj.PackageType
		}

		if len(pkgObj.PythonRequires) > 0 {
			// store uniquie python_requires package IDs in map
			// add later as unique package dependencies
			pythonRequires := strings.Split(pkgObj.PythonRequires, ";")
			for _, pythonReq := range pythonRequires {
				pythonReqRefVals := strings.TrimSpace(pythonReq)
				// e.g. pkgName/pkgVersion@user/channel#recipe_revision|/path/to/python_requires/pkg
				pythonReqRef := pythonReqRefVals
				pythonReqRefPath := ""
				pythonReqRefPathIndex := strings.LastIndex(pythonReqRefVals, "|")
				if pythonReqRefPathIndex > -1 {
					pythonReqRef = pythonReqRefVals[:pythonReqRefPathIndex]
					pythonReqRefPath = pythonReqRefVals[pythonReqRefPathIndex+1:]
				}
				pythonRequiresMap[pythonReqRef] = pythonReqRefPath
			}
		}

		// convert dependency data for package into SLT Core compatible object
		aDep := ConanSltDepsJson{Id: pkgObj.Name, Version: pkgObj.Version, Ref: refBldr.String(), InstallerType: "conan", InstalledPath: packageFolder, CrossBoundary: []SltCrossBoundaryJson{}, PackageType: packageType}

		if len(pkgObj.SltRequirements) > 0 {
			// process any Cross Boundary dependencies
			for sltReqId, sltReqVers := range pkgObj.SltRequirements {
				// store Cross Boundary dependencies in SLT Core compatible object
				sltReq := SltCrossBoundaryJson{Id: sltReqId, Version: sltReqVers}
				aDep.CrossBoundary = append(aDep.CrossBoundary, sltReq)
			}
		}

		// update array with extracted data
		*depsData = append(*depsData, aDep)
	}

	// add python_requires packages to dependencies
	if len(pythonRequiresMap) > 0 {
		for pythonReqDepRef, pythonReqDepRefPath := range pythonRequiresMap {
			var pkgRef ConanPkgRef
			pkgRef.load(pythonReqDepRef)
			pythonReq := ConanSltDepsJson{Id: pkgRef.Name, Version: pkgRef.Version, Ref: pkgRef.getPkgIdStr(false, true, false), InstallerType: "conan", InstalledPath: pythonReqDepRefPath, CrossBoundary: []SltCrossBoundaryJson{}, PackageType: "python_requires"}
			*depsData = append(*depsData, pythonReq)
		}
	}

	if len(*depsData) > 0 {
		// sort and order by package ID
		sort.Slice(*depsData, func(a, b int) bool {
			return (*depsData)[a].Id < (*depsData)[b].Id
		})
		// sort and order CrossBoundary values by ID
		for index, _ := range *depsData {
			if len((*depsData)[index].CrossBoundary) > 1 {
				sort.Slice((*depsData)[index].CrossBoundary, func(a, b int) bool {
					return ((*depsData)[index].CrossBoundary)[a].Id < ((*depsData)[index].CrossBoundary)[b].Id
				})
			}
		}
	}

	return nil
}

/*
Set dependency types for Conan dependencies using Build requirements metadata.

@param depsArr dependency data to classify
@param buildRequiresDeps Build requirements package references from Conan output
*/
func setDepsDependencyTypes(depsArr *[]ConanSltDepsJson, buildRequiresDeps []ConanPkgRef, testValues *testDepsCmd) {
	// return when there are no dependencies to classify
	if depsArr == nil || len(*depsArr) == 0 {
		return
	}

	// classify every dependency by its dependency source
	for depIndex := range *depsArr {
		dep := &(*depsArr)[depIndex]

		// rebuild Python requires reference with its type before the recipe revision
		if dep.PackageType == "python_requires" {
			var pkgRef ConanPkgRef
			pkgRef.load(dep.Ref)
			dep.Ref = pkgRef.getPkgIdStr(false, false, false) + "|python_requires#" + pkgRef.RecipeRevision
			testValues.pythonReqDepTypeSet = append(testValues.pythonReqDepTypeSet, dep.Ref)
			ConanLog("Add dependency type 'python_requires' to reference: %s\n", dep.Ref)
			continue
		}

		// skip Build requirements matching when no references were extracted
		if len(buildRequiresDeps) == 0 {
			continue
		}

		// compare dependency data with each Build requirements reference
		for _, buildRequiresDep := range buildRequiresDeps {
			buildRequiresRef := buildRequiresDep.getPkgIdStr(false, true, false)
			if dep.Id == buildRequiresDep.Name &&
				dep.Version == buildRequiresDep.Version &&
				dep.Ref == buildRequiresRef {
				// rebuild Build requires reference with its type before the recipe revision
				var pkgRef ConanPkgRef
				pkgRef.load(dep.Ref)
				dep.Ref = pkgRef.getPkgIdStr(false, false, false) + "|build_requires#" + pkgRef.RecipeRevision
				testValues.buildReqDepTypeSet = append(testValues.buildReqDepTypeSet, dep.Ref)
				ConanLog("Add dependency type 'build_requires' to reference: %s\n", dep.Ref)
				break
			}
		}
	}
}

/*
Find duplicate conan packages in dependencies array by Id.

@param depsArr array of dependencies extracted from Conan output
@return map of duplicate package Ids to their Ref values; empty map when no duplicates
*/
func findDuplicateDepsById(depsArr []ConanSltDepsJson) DuplicateDepsById {
	// group refs by package Id
	refsById := make(map[string][]string)
	for _, dep := range depsArr {
		refsById[dep.Id] = append(refsById[dep.Id], dep.Ref)
	}

	// collect only Ids with two or more refs
	duplicates := DuplicateDepsById{}
	for id, refs := range refsById {
		if len(refs) > 1 {
			isSkip := false
			// skip duplicate dependencies that are python_requires
			for _, ref := range refs {
				var pkgRef ConanPkgRef
				pkgRef.load(ref)
				isSkip = isSkip || pkgRef.hasFlag(FLAG_PYTHON_REQUIRES)
			}
			if isSkip {
				continue
			}
			duplicates[id] = refs
		}
	}

	return duplicates
}

/*
Create user-facing error for duplicate dependencies found in request.

@param duplicates map of duplicate package Ids to their Ref values
@return nil when duplicates map is empty; otherwise error with formatted message
*/
func createDuplicateDepsFoundError(duplicates DuplicateDepsById) error {
	if len(duplicates) == 0 {
		return nil
	}

	// sort duplicate Ids for stable output
	duplicateIds := make([]string, 0, len(duplicates))
	for id := range duplicates {
		duplicateIds = append(duplicateIds, id)
	}
	sort.Strings(duplicateIds)

	// build two-level bulleted list for duplicate packages
	var bulletList strings.Builder
	for _, id := range duplicateIds {
		refs := duplicates[id]
		sort.Strings(refs)
		bulletList.WriteString("* ")
		bulletList.WriteString(id)
		bulletList.WriteString(":\n")
		for _, ref := range refs {
			bulletList.WriteString("  - ")
			bulletList.WriteString(ref)
			bulletList.WriteString("\n")
		}
	}

	// replace placeholder in template with bulleted list
	errMsg := strings.Replace(ERR_MSG_DUPLICATE_DEPS_FOUND,
		ERR_MSG_DUPLICATE_DEPS_LIST_PLACEHOLDER, strings.TrimRight(bulletList.String(), "\n"), 1)
	return errors.New(errMsg)
}

/*
Transform conan dependencies found to JSON format

@param depsData array with SLT dependencies data for packages,
including cross boundary dependencies (e.g. tools not stored
in Conan repo)
@return pair of byte array with data in JSON format and error
if one occurred during transformation
*/
func createJsonFromDepsFound(depsData *[]ConanSltDepsJson, isPrettyPrint bool) ([]byte, error) {
	var jsonOutput []byte
	var jsonErr error
	if isPrettyPrint {
		// create JSON with 2-space indentation
		jsonOutput, jsonErr = json.MarshalIndent(depsData, "", "  ")
	} else {
		// create JSON without indentation
		jsonOutput, jsonErr = json.Marshal(depsData)
	}

	return jsonOutput, jsonErr
}

/*
When package ID only has name, find and update it to latest version
of package found from all remotes.

@param allPkgIds array with package to update
@param tempRemoteUrls temporary remote URLs to use during lookup
@param remoteFiles optional remote configuration files to merge during lookup
*/
func updatePackageIdToLatestVersion(allPkgIds []ConanPkgRef, tempRemoteUrls []string, remoteFiles ...[]string) {

	for pkgIndex := range allPkgIds {
		// find latest version from all remotes when version is empty or ~
		if allPkgIds[pkgIndex].Version == "" || allPkgIds[pkgIndex].Version == "~" {
			// Create a wildcard lookup copy while preserving the original reference.
			originalPkgRef := allPkgIds[pkgIndex]
			lookupPkgRef := originalPkgRef
			lookupPkgRef.Version = "[>=0]"
			if allPkgIds[pkgIndex].hasFlag(FLAG_PRERELEASE) {
				lookupPkgRef.Version = "[>=0,include_prerelease]"
			}
			lookupPkgRef.User = "*"
			lookupPkgRefs := []ConanPkgRef{lookupPkgRef}

			// asterisk means search all remotes
			searchAllRemotes := "*"

			// when package ID is missing version, search for latest package version
			// within all remotes
			latestPkgRefs := UpdatePackageIdsWithLatestVersion(
				lookupPkgRefs, searchAllRemotes, tempRemoteUrls, remoteFiles...)

			// confirm latest version was found
			if len(latestPkgRefs) == 0 {
				ConanLog("No latest package version found for '%s'; keeping original package reference '%s'.\n",
					originalPkgRef.Name, originalPkgRef.getPkgNameAndVersion())
				continue
			}

			// Update the package core fields with the latest resolved reference.
			allPkgIds[pkgIndex].UpdatePkgData(latestPkgRefs[0])
			ConanLog("Found latest package version and updated package reference: '%s' -> '%s'.\n",
				originalPkgRef.getPkgNameAndVersion(), allPkgIds[pkgIndex].getPkgNameAndVersion())
		}
	}
}

// ============= PROGRESS REPORTING =================

// Regex used identify each major state of installation progress.
// Capture group <state> is used to extract state name
var DepsProgressStateRegex *regexp.Regexp = regexp.MustCompile(`^[[:space:]]*======== (?P<state>[[:print:]]+) ========[[:space:]]*$`)

// when variable flag is true indicates installation encountered error/failure
var DepsProgressError bool = false

// Writers used to print progress statements to stdout
var DepsProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var DepsProgressStderrWriters []io.Writer = []io.Writer{}

/*
Listener/handler for reporting progress of command.

NB: implements function type ConanCmdOutputListener
for type IExecConanCmd interface. See common.go for definitions

@param line output from {conan.exe command <args>}
@return true indicates progress reporting is complete either due to
termination of successful or failed installation; false indicates
progress reporting is active
*/
func DepsProgressStdoutListener(line string) bool {

	failureKeyword := "error"
	// confirm statement indicating failed installation of one or more packagess in recipe
	if DepsProgressError || strings.Contains(strings.ToLower(line), failureKeyword) {
		// check if this is the first time error statment has been encountered
		if !DepsProgressError {
			// write progress DONE statement to indicate final progress statement
			output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
			getDepsProgressStdoutWriter().Write([]byte(output))
		}
		// set flag indicating command encountered error/failure
		DepsProgressError = true
		// true indicates progress reporting is complete
		return true
	}

	// confirm delimiter statement indicating end of progress statements and
	// begin of output with command results
	if strings.EqualFold(DEPS_CONTENT_BEGIN_DELIMITER, line) {
		ioWriter := getDepsProgressStdoutWriter()

		if !dependenciesExecutionTime.IsZero() && !CONAN_TESTS_RUNNING {
			progressMsg := fmt.Sprintf("%s%s%d\n", PROGRESS_PREFIX, "conan slt dependencies execution time (ms): ",
				time.Since(dependenciesExecutionTime).Milliseconds())
			ioWriter.Write([]byte(progressMsg))
		}

		// write progress DONE statement to indicate final progress statement
		output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
		ioWriter.Write([]byte(output))
		// true indicates progress reporting is complete
		return true
	}

	// STATE
	// Output Flow pattern: write progress statements to stdout for each state
	// 1) ======== STATE 1 ========
	// 2) ======== STATE 2 ========
	// 3) ======== STATE 3 ========
	// use regex to parse statement
	stateSubexpValues := DepsProgressStateRegex.FindStringSubmatch(line)
	if len(stateSubexpValues) > 0 {
		// use regex to parse statement to extract state name
		stateSubexpNames := DepsProgressStateRegex.SubexpNames()
		// iterate over regex capturing groups
		for _, capGroupName := range stateSubexpNames {
			// find capture group with state name
			index := DepsProgressStateRegex.SubexpIndex(capGroupName)
			if index > -1 && len(strings.TrimSpace(stateSubexpValues[index])) > 0 {
				// get extracted state name
				state := strings.TrimSpace(stateSubexpValues[index])
				// write progress statement with state name
				output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, state)
				getDepsProgressStdoutWriter().Write([]byte(output))
				return false
			}
		}
	}
	return false

}

/*
Provider writer to capture output to stdout

NB: ProgressStdoutWriter is a Multiwriter that contains writers added to
InstallProgressStdoutWriters, which is an array of writers used to capture output
to streams such as os.stdout / application logging / writer for tests
*/
var DepsProgressStdoutWriter io.Writer

func getDepsProgressStdoutWriter() io.Writer {
	if DepsProgressStdoutWriter == nil {
		DepsProgressStdoutWriter = io.MultiWriter(DepsProgressStdoutWriters...)
	}
	return DepsProgressStdoutWriter
}
