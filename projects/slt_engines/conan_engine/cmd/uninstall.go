/*******************************************************************************
 * @file
 * @brief Removal of installed Conan packages from the local cache.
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
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

// args - required - input
var uninstallId string
var uninstallReleaseStream string

// args - optional - output
var uninstallDryRun bool
var uninstallShowProgress bool
var uninstallFormat string
var uninstallPrettyPrint bool

// UninstallCmdArgs contains input arguments for ExecuteUninstallCmd.
type UninstallCmdArgs struct {
	Ids               string
	ReleaseStream     string
	DryRun            bool
	Confirm           bool
	ShowProgress      bool
	Format            string
	PrettyPrint       bool
	isInitialize      bool
	isSuppressOutput  bool
	outputForOtherCmd *strings.Builder
	errorForOtherCmd  *strings.Builder
}

func (a *UninstallCmdArgs) toString() string {
	return fmt.Sprintf(`Uninstall Command Args:
ids: %s
releaseStream: %s
dryRun: %t
showProgress: %t
format: %s
prettyPrint: %t
isInitialize: %t
isSuppressOutput: %t`, a.Ids, a.ReleaseStream, a.DryRun, a.ShowProgress, a.Format, a.PrettyPrint, a.isInitialize, a.isSuppressOutput)
}

// Uninstalled Package Data - subset of SLT's Json attributes
// within struct 'LocalPackage' within slt_core/commands/local.go
type UninstalledPkg struct {
	Name          string `json:"id"`
	Version       string `json:"version,omitempty"`
	InstalledPath string `json:"path,omitempty"`
	PackageId     string `json:"ref,omitempty"`
	InstallerType string `json:"installerType"`
}

type UninstallCmdOutput struct {
	Uninstalled []UninstalledPkg `json:"uninstalled"`
	Errors      []string         `json:"errors"`
}

func init() {
	rootCmd.AddCommand(uninstallCmd)
	// Required
	uninstallCmd.Flags().StringVar(&uninstallId, "id", "", "Input: List of package IDs separated by semicolon. Wildcard '*' for all packages. Package ID pattern is 'packageName/version@user/channel#revision'")
	uninstallCmd.MarkFlagRequired("id")
	uninstallCmd.Flags().StringVar(&uninstallReleaseStream, "release-stream", "", "Release stream of packages to target. Set as channel in package IDs provided in arguments --id or --ref when package IDs have no Channel defined.")
	// Optional
	uninstallCmd.Flags().BoolVar(&uninstallDryRun, "dry-run", false, "Input: Do not remove any items, only print those which would be removed")
	uninstallCmd.Flags().BoolVar(&uninstallShowProgress, "show-progress", false, "Output: Show progress when uninstalling packages")
	uninstallCmd.Flags().StringVar(&uninstallFormat, "format", "json", "Output: print formatted output. Accepted Values: json, text.")
	uninstallCmd.Flags().BoolVar(&uninstallPrettyPrint, "pretty-print", false, "Output: when format is json, print JSON output with indentation. Not applicable for other formats.")
}

// uninstallCmd represents the uninstall command
var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Remove installed packages from local cache.",
	Long:  `Remove installed packages from local cache.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== UNINSTALL COMMAND ==========================")
		testValues := CreateDefaultUninstallTestValues()
		mainArgs := UninstallCmdArgs{Ids: uninstallId, ReleaseStream: uninstallReleaseStream, DryRun: uninstallDryRun,
			ShowProgress: uninstallShowProgress, Format: uninstallFormat,
			PrettyPrint: uninstallPrettyPrint, isInitialize: true, isSuppressOutput: false,
			outputForOtherCmd: nil, errorForOtherCmd: nil}

		return ExecuteUninstallCmd(mainArgs, args, testValues)
	},
}

const SUCCESS_KEYWORD string = "Success"
const FAILURE_KEYWORD string = "Failure"
const FAILURE_MSG string = "Confirm package ID is valid (pkg/version@user/channel) or that package is installed. Then try again."
const UNINSTALL_ERR_MSG_MISSING_ID_ARG_VALUE string = "argument id must be specified"
const UNINSTALL_ERR_MSG_BUILD_CMD_MISSING_PKG_ID string = "uninstall command is missing required argument: --id <pkg/version@user/channel#revision>"
const UNINSTALL_SUCCESS_MSG_SUFFIX_LOWERCASE string = "removed recipe and all binaries"
const UNINSTALL_STATUS_MSG_FOUND_PKG_SUFFIX string = "in local cache"

// Global Variables for Tests
var TestUninstall_ErrorOutput string = ""
var TestUninstall_SuccessOutput string = ""
var TestUninstall_ProgressStdout_Logger strings.Builder
var TestUninstall_ProgressStderr_Logger strings.Builder
var TestUninstall_InstallPkgIds string = ""
var TestUninstall_ConanCmdArgs_Enable bool = false
var TestUninstall_ConanCmdArgs_Arr []string
var TestUninstall_InstalledPkgs_Arr []ConanPkgRef

type TestUninstall struct {
	IsCancelBeforeCmdExecution bool
	IsCancelAfterCmdExecution  bool
	ConfirmCancellation        bool
	TestInstalledPkgs          []ConanPkgRef // installed packages for unit tests
}

func CreateDefaultUninstallTestValues() *TestUninstall {
	return &TestUninstall{
		IsCancelBeforeCmdExecution: false,
		ConfirmCancellation:        false,
		IsCancelAfterCmdExecution:  false,
		TestInstalledPkgs:          []ConanPkgRef{},
	}
}

var (
	GetInstalledPackagesFunc = GetAllInstallPackagePaths
)

/*
Execute Uninstall command to remove one or more packages

Output: success or failure status from underlying conan 'remove'
command for each package is written stdout stream for caller

NB: each package ID format must be 'pkgName/pkgVersion@user/channel'

@param ids string with comma separated package IDs to remove
@param extraArgs array with extra arguments
@return error with status on failure during command execution;
nil if no error
*/
func ExecuteUninstallCmd(mainArgs UninstallCmdArgs, extraArgs []string, testValues *TestUninstall) error {
	ConanLog("Begin Uninstall command. %v\n", mainArgs.toString())

	UninstallProgressStdoutWriters = append(UninstallProgressStdoutWriters, os.Stdout)

	if mainArgs.ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR)
		getUninstallProgressStdoutWriter().Write([]byte(progressMsg))
	}
	if mainArgs.isInitialize {
		InitializeConanHomeDir()
	}

	// confirm pkg IDs are provided
	if len(mainArgs.Ids) == 0 {
		showEmptyResult := true
		HandleCmdError("", errors.New(UNINSTALL_ERR_MSG_MISSING_ID_ARG_VALUE), showEmptyResult)
		if len(TestUninstall_ErrorOutput) > 0 {
			TestUninstall_ErrorOutput = UNINSTALL_ERR_MSG_MISSING_ID_ARG_VALUE
		}
		return nil
	}
	// split pkg IDs as-is
	pkgValuesArr := strings.Split(mainArgs.Ids, ";")
	if len(mainArgs.ReleaseStream) > 0 {
		// Parse package references before applying the requested release stream.
		conanRefs := ParseConanRefs(mainArgs.Ids)
		if len(conanRefs) > 0 {
			ApplyReleaseStream(conanRefs, mainArgs.ReleaseStream)
			pkgValuesArr = make([]string, 0, len(conanRefs))
			// Rebuild raw package references with the applied channel.
			for _, conanRef := range conanRefs {
				pkgValuesArr = append(pkgValuesArr, conanRef.getPkgNameAndVersion())
			}
		}
	}

	ConanLog("Uninstall command parsed IDs: %v\n", pkgValuesArr)

	if len(TestUninstall_InstallPkgIds) > 0 {
		var sb strings.Builder
		for index, aPkg := range pkgValuesArr {
			sb.WriteString(aPkg)
			if index+1 < len(pkgValuesArr) {
				sb.WriteString(";")
			}
		}
		TestUninstall_InstallPkgIds = sb.String()
		return nil
	}

	// set up to handle cmd cancellation
	isUninstallCmdCanceled := false
	cancelUninstallCmdChan := make(chan os.Signal, 1)
	signal.Notify(cancelUninstallCmdChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(cancelUninstallCmdChan)
	handleCancellation := func() bool {
		if isUninstallCmdCanceled {
			return true
		}
		select {
		case <-cancelUninstallCmdChan:
			// set unit test var to confirm cancellation
			if testValues.IsCancelBeforeCmdExecution || testValues.IsCancelAfterCmdExecution {
				testValues.ConfirmCancellation = true
			}
			fmt.Println("Canceling uninstall command")
			ConanLog("Uninstall cmd received interrupt cancellation")
			isUninstallCmdCanceled = true
		default:
		}
		return isUninstallCmdCanceled
	}

	if mainArgs.ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, "Searching for installed packages")
		getUninstallProgressStdoutWriter().Write([]byte(progressMsg))
	}

	ConanLog("Searching for installed packages...\n")

	// Get Installed Packages from conan cache
	installedPkgs := []ConanPkgRef{}
	installedPkgsArgs := InstalledPkgsPathsArgs{IsInitialize: false, IsSuppressOutput: true}
	if CONAN_TESTS_RUNNING && len(testValues.TestInstalledPkgs) > 0 {
		// unit tests - inject predefined installed packages when set
		installedPkgsArgs.TestValues = append(installedPkgsArgs.TestValues, testValues.TestInstalledPkgs...)
	}
	installedPkgsOutput := GetInstalledPackagesFunc(installedPkgsArgs)
	if installedPkgsOutput.InstalledPackages != nil {
		installedPkgs = installedPkgsOutput.InstalledPackages
	}

	ConanLog("Installed Packages Found: %v\n", installedPkgs)

	if mainArgs.ShowProgress {
		progressMsg := fmt.Sprintf("%s%s %d %s\n", PROGRESS_PREFIX, "Found", len(installedPkgs), "installed packages")
		getUninstallProgressStdoutWriter().Write([]byte(progressMsg))
	}

	var uninstallOutput UninstallCmdOutput
	uninstallOutput.Errors = make([]string, 0)
	uninstallOutput.Uninstalled = make([]UninstalledPkg, 0)

	// 2. process each package ID
	for _, pkg := range pkgValuesArr {

		// unit test - user simulate user cancellation before cmd execution
		if testValues.IsCancelBeforeCmdExecution {
			cancelUninstallCmdChan <- os.Interrupt
		}

		if handleCancellation() {
			ConanLog("Terminating uninstall command...exit cmd execution")
			break
		}

		var cmdArgs []string

		ConanLog("Uninstall ID: %v\n", pkg)

		// 3. if possible, update package ID that is missing values
		packageId := updatePkgId(pkg, installedPkgs)

		ConanLog("Updated Package ID: %v ==> %v\n", pkg, packageId)

		// 4. build remove command for package ID
		if err := BuildConanUninstallCmd(&cmdArgs, packageId, mainArgs.DryRun, extraArgs); err != nil {
			uninstallOutput.Errors = append(uninstallOutput.Errors, err.Error())
			continue
		}

		// unit tests: capture conan cmd args for test
		if TestUninstall_ConanCmdArgs_Enable {
			TestUninstall_ConanCmdArgs_Arr = append(TestUninstall_ConanCmdArgs_Arr, strings.Join(cmdArgs, " "))
			continue
		}
		ConanLog("Uninstall command args: %v\n", cmdArgs)

		if mainArgs.ShowProgress {
			progressMsg := fmt.Sprintf("%s%s %s\n", PROGRESS_PREFIX, "Uninstalling", packageId)
			getUninstallProgressStdoutWriter().Write([]byte(progressMsg))
		}

		// 5. execute remove command and get output
		// listeners used to report conan cmd progress
		var stdoutListener ConanCmdOutputListener
		var stderrListener ConanCmdOutputListener

		if mainArgs.ShowProgress {
			// capture progress and print out stdout from conan
			stdoutListener = UninstallProgressStdoutListener
			//progress output from conan cmds are sent to stderr, not stdout
			stderrListener = UninstallProgressStderrListener
		}

		// execute conan "remove"  and get output & error
		cmdOutput, cmdError := ExecuteConanCmdWithProgress(nil, &cmdArgs,
			stdoutListener, stderrListener)

		// 6. check for error while parsing output
		if cmdError != nil {
			ConanLogError("Uninstall command status error: %v\n", cmdError)
			uninstallOutput.Errors = append(uninstallOutput.Errors, "Error: "+cmdError.Error())
			continue
		}

		// 7. parse output for status: success or failure
		status := getUninstallStatusFromOutput(cmdOutput, pkg, installedPkgs,
			&uninstallOutput)

		// 8. collect status from output
		if len(status) > 0 {
			ConanLog("Uninstall command status for ID(%v): %v\n", packageId, status)
			// Only report progress for failure here.
			// Error and Success messages were already reported by UninstallProgressStd___Listener
			if mainArgs.ShowProgress && strings.HasPrefix(status, FAILURE_KEYWORD) {
				progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, status)
				getUninstallProgressStdoutWriter().Write([]byte(progressMsg))
			}
		}

		// unit test - user simulate user cancellation after cmd execution
		if testValues.IsCancelAfterCmdExecution {
			cancelUninstallCmdChan <- os.Interrupt
		}

		if handleCancellation() {
			ConanLog("Terminating uninstall command...post-process last cmd execution output")
			break
		}
	} // end for loop over each pkg

	if mainArgs.ShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
		getUninstallProgressStdoutWriter().Write([]byte(progressMsg))
	}

	if mainArgs.Format == "text" {
		printOutputSuccessText(&uninstallOutput, mainArgs)
		printOutputFailures(&uninstallOutput, mainArgs)
	} else {
		printOutputSuccessJson(&uninstallOutput, mainArgs)
		printOutputFailures(&uninstallOutput, mainArgs)
	}

	return nil
}

/*
Build conan Uninstall command

@param cmdBldr string builder used to store command arguments
@param packageId package ID for package to uninstall using conan
@param args array with extra arguments
@return nil if no error; error with status on failure for invalid
argument values
*/
func BuildConanUninstallCmd(cmdArgs *[]string, packageId string, isDryRun bool, args []string) error {
	// confirm required arg inputs have values set
	if len(packageId) == 0 {
		return errors.New(UNINSTALL_ERR_MSG_BUILD_CMD_MISSING_PKG_ID)
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "remove")

	if isDryRun {
		*cmdArgs = append(*cmdArgs, "--dry-run")
	}

	*cmdArgs = append(*cmdArgs, "--confirm")

	*cmdArgs = append(*cmdArgs, packageId)

	return nil
}

/*
Parse output from uninstall command to get success or failure
status of command

NB: algorithm searches output for keywords to indicate success
or failure

@param cmdStdoutStderr string with stdout/stderr output from
command
@param pkg package ID values for the package that uninstall command
was executed for; this is used
to create success status message
@return on success, string with success status message;
on failure, string with error status message
*/
func getUninstallStatusFromOutput(cmdStdoutStderr string, pkg string,
	installedPkgs []ConanPkgRef, uninstallOutput *UninstallCmdOutput) string {

	// search output for keywords indicating success or failure
	successKeyword := "Removed"
	failureKeyword := "ERROR"
	var status strings.Builder
	outputScanner := bufio.NewScanner(strings.NewReader(cmdStdoutStderr))
	for outputScanner.Scan() {
		line := outputScanner.Text()
		// handle ERROR during uninstall, e.g. package not installed
		if strings.Contains(line, failureKeyword) {

			if status.Len() > 0 {
				status.WriteString("\n")
			}
			errMsg := fmt.Sprintf("%s%s%s", line, ". ", FAILURE_MSG)
			status.WriteString(errMsg)

			(*uninstallOutput).Errors = append((*uninstallOutput).Errors, errMsg)
		}
		// handle SUCCESS uninstall
		if strings.Contains(line, successKeyword) {

			if status.Len() > 0 {
				status.WriteString("\n")
			}

			extractedPkgId := extractPkgIdFromUninstallOutput(line)

			status.WriteString(SUCCESS_KEYWORD)
			status.WriteString(": Removed ")
			status.WriteString(extractedPkgId)

			isIncludeVersionConv := false
			isIncludeRev := true
			isIncludeConanPkgId := false
			for _, installedPkg := range installedPkgs {
				installedId := installedPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)

				if strings.EqualFold(installedId, extractedPkgId) {
					pkgData := UninstalledPkg{Name: installedPkg.Name,
						Version: installedPkg.Version, InstalledPath: installedPkg.InstallPath,
						PackageId: installedId, InstallerType: "conan"}

					(*uninstallOutput).Uninstalled = append((*uninstallOutput).Uninstalled, pkgData)

					break
				}
			}
		}
	}
	// handle FAILURE uninstall, e.g. package ID did not match
	if status.Len() == 0 {
		errMsg := fmt.Sprintf("%s: Failed to remove '%s'. %s", FAILURE_KEYWORD, pkg, FAILURE_MSG)
		status.WriteString(errMsg)
		(*uninstallOutput).Errors = append((*uninstallOutput).Errors, errMsg)
	}

	ConanLog("Uninstall Status: %s\n", status.String())
	return status.String()
}

/*
Extract package ID from conan output indicating package has been removed.

@param removedMsg conan output statement '<pkg>: Removed recipe and all binaries'
@return package ID <pkg> extracted from removeMsg; empty string if output does not
*/
func extractPkgIdFromUninstallOutput(removedMsg string) string {
	if len(removedMsg) > 0 {
		removedMsgLc := strings.ToLower(removedMsg)
		// identify msg: <pkg>: Removed recipe and all binaries
		if strings.HasSuffix(removedMsgLc, UNINSTALL_SUCCESS_MSG_SUFFIX_LOWERCASE) {
			// extract <pkg> from msg
			endIndex := strings.LastIndex(removedMsgLc, UNINSTALL_SUCCESS_MSG_SUFFIX_LOWERCASE)
			if endIndex >= 0 && endIndex < len(removedMsgLc) {
				return strings.TrimSpace(removedMsg[:endIndex-2])
			}
		}
		// identify msg: <pkgID>#<recipeRev>: Removed binaries:<conanPkgId>
		/*if strings.Contains(removedMsgLc, "removed binaries") {
			// extract <pkg> from msg
			endIndex := strings.LastIndex(removedMsgLc, "removed binaries")
			if endIndex >= 0 && endIndex < len(removedMsgLc) {
				return strings.TrimSpace(removedMsg[:endIndex-2])
			}
		}*/
	}
	return ""
}

/*
Update package ID to include missing values.
Examples: raw=gcc-arm-none-eabi/12.2.rel1 ==> updated=gcc-arm-none-eabi/12.2.rel1@silabs/latest

	raw=wiseconnect/3.4.0 ==> updated=wiseconnect/3.4.0@silabs

@param rawPkgId raw package ID that may be missing values
@param installedPkgs array of installed packages
@return When raw package ID is missing values, search installed package IDs
for 1st closest match and return it. When no installed pkg IDs provided or
rawPkgId is pkg name ONLY or includes a recipe revision, return rawPkgId as-is.
An explicit channel is used to find an exact installed-package match.
*/
func updatePkgId(rawPkgId string, installedPkgs []ConanPkgRef) string {
	// BACKGROUND: conan remove <args> <pkgId> is sensitive about the format of the
	// <pkgId>. The cmd seems to work correctly when rawPkgId is either only pkg Name
	// or the full pkg ID is specified. For <pkgId> that is missing values (e.g. user, channel),
	// find and use an ID from installed package IDs that best matches <pkgId>.
	if len(rawPkgId) == 0 {
		return rawPkgId
	}
	if len(installedPkgs) == 0 {
		return rawPkgId
	}

	var pId ConanPkgRef
	pId.load(rawPkgId)

	// these combinations of field values work with {conan remove} command without error
	hasOnlyName := pId.hasName() && !pId.hasVersion() && !pId.hasUser() && !pId.hasChannel()
	hasNameVersionUserRev := pId.hasName() && pId.hasVersion() && pId.hasUser() && pId.hasRecipeRevision()

	// Name or name/version@user[#recipeRevision]
	if hasOnlyName || hasNameVersionUserRev {
		return rawPkgId
	}

	// conan.exe remove <pkgId>#<recipeRev> - remove recipe and all binaries (PREFERRED)
	// conan.exe remove <pkgId>#<recipeRev>:<conanPkgId> - removes all binaries only
	isIncludeVersionConv := true
	isIncludeRev := true
	isIncludeConanPkgId := false

	// Name + Version
	hasNameVersion := pId.hasName() && pId.hasVersion() && !pId.hasUser() && !pId.hasChannel()
	if hasNameVersion {
		matchingPkgIds := []string{}
		for _, installedPkg := range installedPkgs {
			isNameVersionMatch := strings.EqualFold(pId.Name, installedPkg.Name) &&
				strings.EqualFold(pId.Version, installedPkg.Version)
			// Collect every matching reference to detect channel ambiguity.
			if isNameVersionMatch {
				matchingPkgIds = append(matchingPkgIds, installedPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
			}
		}
		// Resolve a unique match without broadening across channels.
		if len(matchingPkgIds) == 1 {
			return matchingPkgIds[0]
		}
	}

	// Name + Version + User
	hasNameVersionUser := pId.hasName() && pId.hasVersion() && pId.hasUser() && !pId.hasChannel()
	if hasNameVersionUser {
		matchingPkgIds := []string{}
		for _, installedPkg := range installedPkgs {
			isNameVersionMatch := strings.EqualFold(pId.Name, installedPkg.Name) &&
				strings.EqualFold(pId.Version, installedPkg.Version) &&
				strings.EqualFold(pId.User, installedPkg.User)
			// Collect every matching reference to detect channel ambiguity.
			if isNameVersionMatch {
				matchingPkgIds = append(matchingPkgIds, installedPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
			}
		}
		// Resolve a unique match without broadening across channels.
		if len(matchingPkgIds) == 1 {
			return matchingPkgIds[0]
		}
	}

	// Name + Version + User + Channel
	hasNameVersionUserChannel := pId.hasName() && pId.hasVersion() && pId.hasUser() && pId.hasChannel()
	if hasNameVersionUserChannel {
		matchingPkgIds := []string{}
		for _, installedPkg := range installedPkgs {
			isExactMatch := strings.EqualFold(pId.Name, installedPkg.Name) &&
				strings.EqualFold(pId.Version, installedPkg.Version) &&
				strings.EqualFold(pId.User, installedPkg.User) &&
				strings.EqualFold(pId.Channel, installedPkg.Channel)
			if isExactMatch {
				matchingPkgIds = append(matchingPkgIds, installedPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
			}
		}
		if len(matchingPkgIds) == 1 {
			return matchingPkgIds[0]
		}
	}
	// leave as-is
	return rawPkgId
}

/*
Provide installed packages data.

NB: This uses ListSearchForPackage() in list.go to execute cmd equivalent to
{conan_engine list --id "*"" --installed} to retrieve data about installed
packages in conan local cache.

@return array with installed packages in conan local cache. never null.
*/
func GetInstalledPackages() *[]ConanPkgRef {
	// handle unit tests
	if CONAN_TESTS_RUNNING && TestUninstall_InstalledPkgs_Arr != nil {
		return &TestUninstall_InstalledPkgs_Arr
	}

	// find all packages installed
	pkgsToFind := ConanPkgRef{Name: "*", Version: "", User: "", Channel: "",
		IsPrerelease: false, IsForce: false, IsAll: false}
	var installedPkgsFound []ConanData
	remotesJsonStr := ""

	// use list command's search function to find latest version of package
	listCmdArgs := ListCmdArgs{
		RemoteNamesToSearch:   "", // leave empty to search only local cache
		IsIncludeLocalCache:   true,
		IsIncludeOsArch:       false,
		IsIncludeProps:        true,
		IsIncludeReleaseNotes: false,
		IsReturnLatestPkgs:    false,
		IsReturnAllPkgs:       true,
		IsShowProgress:        false,
		ExtraArgs:             []string{},
	}
	ListSearchForPackage(pkgsToFind, &installedPkgsFound, listCmdArgs, remotesJsonStr)
	var installedPkgs []ConanPkgRef
	for _, installedPkgFound := range installedPkgsFound {
		var installedPkg ConanPkgRef
		installedPkg.load(installedPkgFound.PkgId)
		if len(installedPkgFound.RecipeRev) > 0 {
			installedPkg.RecipeRevision = installedPkgFound.RecipeRev
		}
		if len(installedPkgFound.ConanPkgId) > 0 {
			installedPkg.ConanPkgId = installedPkgFound.ConanPkgId
			isIncludeVersionConv := false
			isIncludeRev := false
			isIncludeConanPkgId := true
			installedId := installedPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId)
			installedPkg.InstallPath = GetCachePackagePath(installedId)
		}
		installedPkgs = append(installedPkgs, installedPkg)
	}

	return &installedPkgs
}

/*
Get cache path to package's "package" path

@param installedPkgId - package ID with recipe revision to get 'package' path
@return on success, path to installed package; on failure, empty string
*/
func GetCachePackagePath(installedPkgId string) string {
	cachePathArgs := CachePathArgs{PackageId: installedPkgId, IsInitialize: false, IsSuppressOutput: true}
	cachePath := ExecuteCachePathCmd(cachePathArgs)
	return cachePath.Path
}

/*
Print output package uninstall failures to stderr

@param output - object with failures; stored within Errors array
*/
func printOutputFailures(output *UninstallCmdOutput, mainArgs UninstallCmdArgs) {
	// FAILURE: create text
	var failureStatus strings.Builder
	for _, failure := range output.Errors {
		if failureStatus.Len() > 0 {
			failureStatus.WriteString("\n")
		}
		failureStatus.WriteString(failure)

	}
	ConanLog("Uninstall output error status:\n'%v'\n", failureStatus.String())

	if !mainArgs.isSuppressOutput && failureStatus.Len() > 0 {
		fmt.Fprintln(os.Stderr, failureStatus.String())
	}
	if mainArgs.errorForOtherCmd != nil {
		mainArgs.errorForOtherCmd.WriteString(failureStatus.String())
	}
	// for unit tests
	if failureStatus.Len() > 0 && len(TestUninstall_ErrorOutput) > 0 {
		TestUninstall_ErrorOutput = failureStatus.String()
	}
}

/*
Print output successful uninstalled packages as plain text to stdout

@param output - object with successful uninstalled pkgs; stored within Uninstalled array
*/
func printOutputSuccessText(output *UninstallCmdOutput, mainArgs UninstallCmdArgs) {
	var successStatus strings.Builder

	for _, uninstalled := range (*output).Uninstalled {
		if successStatus.Len() > 0 {
			successStatus.WriteString("\n")
		}
		successStatus.WriteString(SUCCESS_KEYWORD)
		successStatus.WriteString(": Removed ")
		successStatus.WriteString(uninstalled.PackageId)
	}

	// 9. print statuses to stdout
	if successStatus.Len() > 0 {
		if !mainArgs.isSuppressOutput {
			fmt.Fprintln(os.Stdout, successStatus.String())
		}
		if mainArgs.outputForOtherCmd != nil {
			mainArgs.outputForOtherCmd.WriteString(successStatus.String())
		}
		if len(TestUninstall_SuccessOutput) > 0 {
			TestUninstall_SuccessOutput = successStatus.String()
		}
		ConanLog("Uninstall output success status:\n%v\n", successStatus.String())
	}
}

/*
Print output successful uninstalled packages as JSON to stdout

@param isPrettyPrint - on true, print json with indentation;
on false, print compat json (no identation or whitespace)
@param output - object with successful uninstalled pkgs; stored within Uninstalled array
*/
func printOutputSuccessJson(output *UninstallCmdOutput, mainArgs UninstallCmdArgs) {
	// 9. create JSON output with ininstalled packages data
	var jsonOutput []byte
	var jsonErr error

	if mainArgs.PrettyPrint {
		jsonOutput, jsonErr = json.MarshalIndent((*output).Uninstalled, "", "  ")
	} else {
		jsonOutput, jsonErr = json.Marshal((*output).Uninstalled)
	}

	// 10. report JSON output to caller
	if jsonErr != nil {
		//if CONAN_TESTS_RUNNING {
		//	if len(TestCommon_HandleCmdErr) > 0 {
		//		TestCommon_HandleCmdErr = jsonErr.Error()
		//	}
		//}
		// 11. on JSON failure, report error status to stderr as expected by caller
		//testValues.ErrorOutput = jsonErr.Error()
		if !mainArgs.isSuppressOutput {
			fmt.Fprintln(os.Stderr, jsonErr.Error())
		}
		if mainArgs.errorForOtherCmd != nil {
			mainArgs.errorForOtherCmd.WriteString(jsonErr.Error())
		}
		ConanLogError("Uninstall Command Output. JSON Error: %v / Data: %v\n", jsonErr, (*output))
	} else {
		// 12. on JSON success, report status in JSON format to
		// stdout as expected by caller
		//testValues.SuccessOutput = string(jsonOutput)

		if !mainArgs.isSuppressOutput {
			fmt.Fprintln(os.Stdout, string(jsonOutput))
		}
		if mainArgs.outputForOtherCmd != nil {
			mainArgs.outputForOtherCmd.WriteString(string(jsonOutput))
		}
		ConanLog("Uninstall Command return output:\n%s\n", string(jsonOutput))
		if len(TestUninstall_SuccessOutput) > 0 {
			TestUninstall_SuccessOutput = string(jsonOutput)
		}
	}
}

// ============= PROGRESS REPORTING =================

// Writers used to print progress statements to stdout
var UninstallProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var UninstallProgressStderrWriters []io.Writer = []io.Writer{}

/*
Listener/handler for reporting progress of command.

NB: implements function type ConanCmdOutputListener
for type IExecConanCmd interface. See common.go for definitions

@param line output from {conan.exe command <args>}
@return true indicates progress reporting is complete either due to
termination of successful or failed installation; false indicates
progress reporting is active
*/
func UninstallProgressStderrListener(line string) bool {
	line = strings.TrimSpace(line)
	//fmt.Printf("stderrListener::Raw::%s\n", line)
	if len(line) > 0 {
		lineLc := strings.ToLower(line)
		// report msg: 'Found <Count> pkg/version recipes matching <pkg> in local cache'
		if strings.HasPrefix(lineLc, "found") && strings.HasSuffix(lineLc, UNINSTALL_STATUS_MSG_FOUND_PKG_SUFFIX) {
			output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, line)
			getUninstallProgressStdoutWriter().Write([]byte(output))
			// report msg: ERROR: Recipe '<pkg>' not found
		} else if strings.HasPrefix(lineLc, "error") {
			output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, line)
			getUninstallProgressStdoutWriter().Write([]byte(output))
		}
	}

	return false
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
func UninstallProgressStdoutListener(line string) bool {
	line = strings.TrimSpace(line)
	// extract '<pkg>#<revision>' from output message
	pkgId := extractPkgIdFromUninstallOutput(line)
	if len(pkgId) > 0 {
		// report removed <pkg>#<revision>
		output := fmt.Sprintf("%s%s: Removed %s\n", PROGRESS_PREFIX, SUCCESS_KEYWORD, pkgId)
		getUninstallProgressStdoutWriter().Write([]byte(output))
	}

	return false
}

/*
Used to write command prgoress output to 1+ writers
*/
var UninstallProgressStdoutWriter io.Writer

/*
Provider writer to capture output to stdout

NB: UninstallProgressStdoutWriter is a Multiwriter that contains writers added to
UninstallProgressStdoutWriters, which is an array of writers used to capture output
to streams such as os.stdout / application logging / writer for tests
*/
func getUninstallProgressStdoutWriter() io.Writer {
	if UninstallProgressStdoutWriter == nil {
		UninstallProgressStdoutWriter = io.MultiWriter(UninstallProgressStdoutWriters...)
	}
	return UninstallProgressStdoutWriter
}
