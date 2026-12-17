/*******************************************************************************
 * @file
 * @brief Installation of Conan packages and their resolved dependencies.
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
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// args - input - required
var (
	installId     string
	installRef    string
	installIdFile string

	// args - input - optional
	installGenerator        string
	installSlconfPath       string
	installRemotes          string
	installRemoteFiles      []string
	installInsecure         bool
	installCompilerSettings []string
	installReleaseStream    string

	// args - output - optional
	installPrettyPrint  bool
	installShowProgress bool
	installOutputFile   string
	installInitialize   bool
	installUpdate       bool
	installOs           string
	installArch         string

	installExecutionTime time.Time
)

// data  - output - store info about packages installed
// used to convert data into JSON format for SLT core
type InstalledPkgData struct {
	Id          string `json:"id"`
	Version     string `json:"version"`
	Path        string `json:"path"`
	Ref         string `json:"ref"`
	PackageType string `json:"packageType"`
	Remote      string `json:"remote"`
}

// data - store data about temp remote
type TempRemoteData struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	VerifySsl bool   `json:"verify_ssl"`
}

// Constants
const DEFAULT_GENERATOR string = "SLConf"
const INSTALL_TEMP_REMOTE_NAME_PREFIX string = "sltTempRemote"
const CONAN_CFG_GLOBAL_CONF_FILENAME string = "global.conf"
const CONAN_CFG_DOWNLOAD_CACHE_DIRNAME string = "download_cache"
const CLEAR_DWNLD_CACHE_VAR_NAME string = "clear_download_cache_on_install"
const CLEAR_DWNLD_CACHE_VAR_PREFIX string = "user.silabs.slt"

// Error Messages
const ERR_MSG_INSTALL_PARSE_DECODE = "Ignoring remote URL due to failure to decode."
const ERR_MSG_INSTALL_ID_REF_MISSING string = "either id, ref or id-file must be specified"
const ERR_MSG_INSTALL_ID_FILE_PERM string = "id-file '%s' must have read permission for group and others"

// PROGRESS_MSG is the format string used for progress output.
const PROGRESS_MSG = "%s%s\n"
const TERMINATE_INSTALL_CMD_BEFORE_CONAN_CMD_MSG = "Terminating install cmd before executing conan cmd"
const INSTALL_CMD_CANCELED_MSG = "Install command canceled by user"

var bytesDone = []byte(fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, PROGRESS_DONE))

func init() {
	rootCmd.AddCommand(installCmd)
	// Required - Input
	installCmd.Flags().StringVar(&installId, "id", "", "Input: List of IDs for packages to install. Each package reference ID is separated by semicolon. Reference IDs can include optional flags separated by pipe character: force, prerelease and/or tool-requires. Note: surround reference IDs in double quotes when semicolon or pipe characters are used. Example: reference IDs are <referenceID>;<referenceID>, where each <referenceID> pattern: 'pkg/version@user/channel#revision|force|prerelease|tool-requires'")
	installCmd.Flags().StringVar(&installRef, "ref", "", "Input: Reference IDs for packages to install.  <referenceID> pattern: 'name/version@user/channel|force|prerelease|tool-requires#revision'")
	installCmd.Flags().StringVar(&installIdFile, "id-file", "", "Input: Path to a text file whose contents are a list of IDs for packages to install. Each package reference ID is separated by semicolon. Reference IDs can include optional flags separated by pipe character: force, prerelease and/or tool-requires. The file may contain the IDs on one or more lines. Each <referenceID> pattern: 'pkg/version@user/channel#revision|force|prerelease|tool-requires'")
	installCmd.Flags().StringVar(&installReleaseStream, "release-stream", "", "Release stream of packages to target. Set as channel in package IDs provided in arguments --id or --ref when package IDs have no Channel defined.")

	// Optional - Input
	installCmd.Flags().StringVar(&installGenerator, "g", "", "Output: Generators to use")
	installCmd.Flags().StringVar(&installSlconfPath, "of", "", "Output: Path to SLConf. Populates an SLT config file")
	installCmd.Flags().StringVar(&installRemotes, "remotes", "", "Input: List of one or more remote URLs delimited by | character.")
	installCmd.Flags().StringArrayVar(&installRemoteFiles, "remote-files", nil, "Remote JSON file paths to temporarily merge before executing Conan.")
	// Optional - Output
	installCmd.Flags().BoolVar(&installPrettyPrint, "pretty-print", false, "Output: Print JSON output with indentation")
	installCmd.Flags().BoolVar(&installShowProgress, "show-progress", false, "Output: Show progress of installation")
	installCmd.Flags().StringVar(&installOutputFile, "output-file", "", "Output: Path to a file where command output (JSON) will be written instead of stdout. The file must have write access. If the file already exists, its contents will be overwritten without warning.")
	installCmd.Flags().BoolVar(&installInitialize, "initialize", false, "Input: Initialize Conan home directory")
	installCmd.Flags().BoolVar(&installUpdate, "update", false, "Input: Update package to latest version or revision")
	installCmd.Flags().BoolVar(&installInsecure, "insecure", false, "Input: Allow use of conan remotes with HTTP URLs or verify_ssl=false. By using this flag, you acknowledge and accept potential risks of using insecure connections.")

	installCmd.Flags().StringVar(&installOs, "os", "", "Input: Operating system for target package different than user's machine OS. Argument 'arch' is also required. Accepted values: windows, darwin (i.e. MacOS) or linux. Example: install package for Windows on Darwin/MacOS.")
	installCmd.Flags().StringVar(&installArch, "arch", "", "Input: Operating system architecture for target package different than user's machine OS architecture. Argument 'os' is also required. Accepted values: amd64 (i.e. x86_64) or arm64 (i.e. aarch64). Example: install package for Windows x86_64 on MacOS/Darwin aarch64.")
	installCmd.MarkFlagsRequiredTogether("os", "arch")
	installCmd.Flags().StringArrayVar(&installCompilerSettings, "compiler-settings", []string{}, "Input: one or more compiler settings in format 'key=value' for target toolchain . Example: --compiler-settings compiler=gcc --compiler-settings compiler.version=14.2.rel1")

}

// installCmd represents the install command
var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install packages and their dependencies.",
	Long: `Install packages by specifying package IDs. 
	Package dependencies will be resolved automatically and installed as well. 
	Conan recipe is used to install all packages simultaneously.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// flags were parsed successfully; errors from here on are install
		// failures, so do not print usage text after the error message
		cmd.SilenceUsage = true

		ConanLog("========================== INSTALL COMMAND ==========================")
		testValues := CreateDefaultInstallTestValues()
		return stripErrorPrefix(ExecuteInstallCmd(&installParams{
			ids:                 installId,
			refs:                installRef,
			deps:                "",
			idFile:              installIdFile,
			extraArgs:           args,
			useGenerator:        installGenerator,
			useSlconfPath:       installSlconfPath,
			remotes:             installRemotes,
			remoteFiles:         installRemoteFiles,
			isPrettyPrint:       installPrettyPrint,
			isShowProgress:      installShowProgress,
			outputFile:          installOutputFile,
			isInitialize:        installInitialize,
			isCheckUpdates:      false,
			isUpdate:            installUpdate,
			isUpdateSet:         cmd.Flags().Changed("update"),
			isInsecure:          installInsecure,
			isOffline:           false,
			useTargetOs:         installOs,
			useTargetArch:       installArch,
			useReleaseStream:    installReleaseStream,
			useCompilerSettings: installCompilerSettings,
		}, testValues))
	},
}

/*
Remove a leading "Error:" (any case) from the message of an error. Cobra
prefixes the error it prints with "Error: ", and translated conan error
messages already start with "Error:", which would print it twice.

@param err error returned by a command
@return nil when err is nil; err unchanged when its message has no leading
"Error:"; otherwise a new error with the message after the prefix
*/
func stripErrorPrefix(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.TrimSpace(err.Error())
	if len(msg) < len(ERROR_KEYWORD) || !strings.EqualFold(msg[:len(ERROR_KEYWORD)], ERROR_KEYWORD) {
		return err
	}
	rest := strings.TrimSpace(msg[len(ERROR_KEYWORD):])
	if len(rest) == 0 {
		return err
	}
	return errors.New(rest)
}

// Global Variables for Tests
var TestInstall_SystemTester *TestInstallCmd
var TestInstall_ErrorOutput string = ""
var TestInstall_SuccessOutput string = ""
var TestInstall_ProgressStdout_Logger strings.Builder
var TestInstall_ProgressStderr_Logger strings.Builder
var TestInstall_RecipeContents string
var TestInstall_ConanCmd string
var TestInstall_ParseAndDecodeErrorMsg string = ""
var TestInstall_TempRemoteNamesArr []string

type TestInstallCmd struct {
	IsInitialize                bool
	IsCancelCmdEarlyExecution   bool
	IsCancelCmdLateExecution    bool
	ConfirmCancellation         bool
	ErrorOutput                 string
	SuccessOutput               string
	ProgressStdout_Logger       strings.Builder
	ProgressStderr_Logger       strings.Builder
	RecipeContents              string
	ConanCmd                    string
	ParseAndDecodeErrorMsg      string
	TempRemoteNamesArr          []string
	OsArchProfile               string
	IdFileIds                   string
	OutputFile                  string
	PythonReqDepTypeSet         []string
	BuildReqDepTypeSet          []string
	BuildRequiresDepsFromOutput []ConanPkgRef
}

func CreateDefaultInstallTestValues() *TestInstallCmd {
	if TestInstall_SystemTester != nil {
		return TestInstall_SystemTester
	}

	return &TestInstallCmd{
		IsInitialize:                false,
		IsCancelCmdEarlyExecution:   false,
		IsCancelCmdLateExecution:    false,
		ConfirmCancellation:         false,
		ErrorOutput:                 "",
		SuccessOutput:               "",
		ProgressStdout_Logger:       strings.Builder{},
		ProgressStderr_Logger:       strings.Builder{},
		RecipeContents:              "",
		ConanCmd:                    "",
		ParseAndDecodeErrorMsg:      "",
		TempRemoteNamesArr:          []string{},
		OsArchProfile:               "",
		IdFileIds:                   "",
		OutputFile:                  "",
		PythonReqDepTypeSet:         []string{},
		BuildReqDepTypeSet:          []string{},
		BuildRequiresDepsFromOutput: []ConanPkgRef{},
	}
}

var isInstallCmdCanceled bool

/*
Execute Install command to install one or more packages

Output: on successful install, JSON string with package IDs is written
stdout stream for caller; on failed install, error message is written
stderr stream for caller

NB: each package ID format must be 'pkgName/pkgVersion@user/channel'
NB: recipe file (.py) with package IDs is used to install packages using conan

@param ids string with comma separated package IDs to install
@param extraArgs array with extra arguments
@return error with status on failure during command execution;
nil if no error
*/
func ExecuteInstallCmd(installParams *installParams, testValues *TestInstallCmd) error {
	go cleanupCancelFiles()

	installParams.log()
	ConanLog("Begin Install command. IDs: %v / Refs: %v\n", installParams.ids, installParams.refs)

	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, os.Stdout)

	// only initialize conan home directory if the user requested
	// it or the conan home directory is not initialized
	if installParams.isInitialize || !IsConanHomeInitializedWithRequiredFiles() {
		if installParams.isShowProgress {
			// write progress DONE statement to indicate final progress statement
			output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR)
			getProgressStdoutWriter().Write([]byte(output))
		}
		InitializeConanHomeDir()
		testValues.IsInitialize = true
	}

	if err := checkAndRestoreRemotesFromBackup(); err != nil {
		return fmt.Errorf("failed to restore remotes from backup: %w", err)
	}
	defer func() {
		isInstallCmdCanceled = false
	}()

	var tempRemoteUrls []string
	if len(installParams.remotes) > 0 {
		ConanLog("Temporary remote URLs provided: %v\n", installParams.remotes)
		parseAndDecodeRemoteUrls(installParams.remotes, &tempRemoteUrls, &testValues.ParseAndDecodeErrorMsg)
	}

	// set up resources to handle user cancellation
	isInstallCmdCanceled = false
	cancelInstallCmdChan := make(chan os.Signal, 1)
	signal.Notify(cancelInstallCmdChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		sig := <-cancelInstallCmdChan
		if sig != nil {
			isInstallCmdCanceled = true

			// set unit test var to confirm cancellation
			if testValues.IsCancelCmdEarlyExecution || testValues.IsCancelCmdLateExecution {
				testValues.ConfirmCancellation = true
			}

			fmt.Println("Canceling install command")
		}
	}()

	allIdsRefs, profileFilename, err := prepareForInstall(tempRemoteUrls, installParams, testValues)
	if err != nil {
		ConanLogError("Failed to prepare for install: %v\n", err)
		return nil
	}

	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, os.Stdout)

	// unit test - user simulate user cancellation after cmd execution
	if testValues.IsCancelCmdEarlyExecution {
		cancelInstallCmdChan <- os.Interrupt
	}

	if isInstallCmdCanceled {
		ConanLog(TERMINATE_INSTALL_CMD_BEFORE_CONAN_CMD_MSG)
		return nil
	}

	remotesBackupFilename := ""
	remotesFileName := ""
	remotesJsonStr := ""
	userRemotesMerged := false
	// replace or merge remotes
	if err := SetRemotes(tempRemoteUrls, installParams.remoteFiles, &remotesFileName, &remotesBackupFilename, &remotesJsonStr, &userRemotesMerged); err != nil {
		return fmt.Errorf("failed to set remotes: %w", err)
	}

	ConanLog("Install cmd: remotes.json content: \n%s\n", remotesJsonStr)

	cmdStdoutStderr, cmdError := buildAndExecuteConanCmd(&allIdsRefs, profileFilename, installParams, testValues)

	// restore remotes
	if err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged); err != nil {
		return fmt.Errorf("failed to restore remotes: %w", err)
	}

	if cmdError != nil {
		if installParams.isShowProgress {
			// write progress DONE statement to indicate final progress statement
			getProgressStdoutWriter().Write(bytesDone)
		}
		showEmptyResult := true
		(*testValues).ErrorOutput = HandleCmdError(cmdStdoutStderr, cmdError, showEmptyResult)
		return nil
	}

	// 5. parse output from install cmd to get success/failure status
	outErr := getInstallStatusFromOutput(cmdStdoutStderr)
	if outErr != nil {
		ConanLogError("Install cmd: getInstallStatusFromOutput; outErr: %v\n", outErr)
	}

	// 6. on Failure status, ...
	if outErr != nil {
		err := proceedFailedInstallation(cmdStdoutStderr, outErr, remotesJsonStr, profileFilename, installParams, allIdsRefs, tempRemoteUrls, testValues)
		if err != nil {
			ConanLogError("Install cmd: proceedFailedInstallation; err: %v\n", err)
		}
		return err
	}
	// 7. handle success status
	handleSuccessStatus(installParams, cmdStdoutStderr, remotesJsonStr, testValues)
	return nil
}

/*
Read package IDs from the file specified by the --id-file argument.

The file is read line-by-line so a user may specify package IDs on
multiple lines. Each line is trimmed of surrounding whitespace and
non-empty lines are joined with ';' to form a single string of
package IDs separated by semicolons.

Requirement: the file must have read permission for group and others.

@param idFilePath path to the text file with package IDs
@return single string of package IDs separated by ';'; error if the
file is missing, lacks group/others read permission, or cannot be read
*/
func readPackageIdsFromFile(idFilePath string) (string, error) {
	ConanLog("Get package IDs from file: %s\n", idFilePath)
	fileInfo, statErr := os.Stat(idFilePath)
	if statErr != nil {
		return "", statErr
	}
	if fileInfo.IsDir() {
		return "", fmt.Errorf("id-file '%s' is not a regular file", idFilePath)
	}
	if fileInfo.Mode().Perm()&0044 != 0044 {
		return "", fmt.Errorf(ERR_MSG_INSTALL_ID_FILE_PERM, idFilePath)
	}

	file, openErr := os.Open(idFilePath)
	if openErr != nil {
		return "", openErr
	}
	defer file.Close()

	var idLines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		ConanLog("Line with package IDs: '%s'\n", line)
		if len(line) > 0 {
			idLines = append(idLines, line)
		}
	}
	if scanErr := scanner.Err(); scanErr != nil {
		return "", scanErr
	}
	allIds := strings.Join(idLines, "")
	ConanLog("All IDs combined from file: %s\n", allIds)
	return allIds, nil
}

/*
Prepare for install command

@param tempRemoteUrls []string with temporary remote URLs
@param installParams *installParams with install parameters
@param testValues *TestInstallCmd with test values
@return []ConanPkgRef with package references, string with profile filename, error if any
*/
func prepareForInstall(tempRemoteUrls []string, installParams *installParams, testValues *TestInstallCmd) ([]ConanPkgRef, string, error) {
	if installParams.isShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_SECURITY_CHECK)
		getProgressStdoutWriter().Write([]byte(progressMsg))
	}
	securityErrors := SecurityCheck(&tempRemoteUrls, installParams.isInsecure)
	if len(*securityErrors) > 0 {
		ReportSecurityErrors(securityErrors)
		return nil, "", errors.New("security errors found")
	}

	// 1. parse comma separated package IDs into individual package objects
	//isSearchAllRemotes := false
	//pkgValuesArr := ParseIds(ids, isSearchAllRemotes)
	// conanRefIds, conanRefErr := SelectArgIdRefValue(ids, refs)
	// if conanRefErr != nil {
	// 	HandleCmdError("", conanRefErr)
	// 	return nil
	// }
	//conanRefsArr := ParseConanRefs(conanRefIds)

	if len(installParams.ids) == 0 && len(installParams.refs) == 0 && len(installParams.idFile) == 0 {
		showEmptyResult := true
		testValues.ErrorOutput = ERR_MSG_INSTALL_ID_REF_MISSING
		err := errors.New(ERR_MSG_INSTALL_ID_REF_MISSING)
		HandleCmdError("", err, showEmptyResult)
		return nil, "", err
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
		testValues.ErrorOutput = errMsg
		err := errors.New(errMsg)
		HandleCmdError("", err, showEmptyResult)
		return nil, "", err
	}

	idFileIds := ""
	if len(installParams.idFile) > 0 {
		var readErr error
		idFileIds, readErr = readPackageIdsFromFile(installParams.idFile)
		if readErr != nil {
			showEmptyResult := true
			testValues.ErrorOutput = readErr.Error()
			HandleCmdError("", readErr, showEmptyResult)
			return nil, "", readErr
		}
		testValues.IdFileIds = idFileIds
	}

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
		testValues.ErrorOutput = ERR_MSG_INSTALL_ID_REF_MISSING
		err := errors.New(ERR_MSG_INSTALL_ID_REF_MISSING)
		HandleCmdError("", err, showEmptyResult)
		return nil, "", err
	}
	ConanLog("Install command IDs/Refs Before Validation: %v\n", allIdsRefs)

	// validate package versions
	if installParams.isShowProgress {
		progressMsg := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_VALIDATE_PACKAGE_VERSIONS)
		getProgressStdoutWriter().Write([]byte(progressMsg))
	}
	ConanLog("Validating package versions...")
	validateErr := ValidateConanPkgVersions(allIdsRefs)
	if validateErr != nil {
		showEmptyResult := true
		testValues.ErrorOutput = validateErr.Error()
		HandleCmdError("", validateErr, showEmptyResult)
		return nil, "", validateErr
	}

	profileFilename := ""
	if len(installParams.useTargetOs) > 0 && len(installParams.useTargetArch) > 0 {
		profileFilename = findProfileFile(installParams.useTargetOs, installParams.useTargetArch)
		testValues.OsArchProfile = profileFilename
		ConanLog("Set profile %s for target OS '%s' and Arch '%s'\n", profileFilename, installParams.useTargetOs, installParams.useTargetArch)
	}

	if !installParams.isUpdateSet {
		// if update was not explicitly set, check if all the refs need checking for updates
		//and if so installParams.uisUpdate shall be set to false
		checkUpdatesNeeded := false
		for _, ref := range allIdsRefs {
			//check if ref is a Conan reference which does not need checking for updates
			if !ref.isCheckUpdatesNotNeeded() {
				ConanLog("prepareForInstall: that ref sets checkUpdatesNeeded to true: %s \n", ref.getPkgId())
				checkUpdatesNeeded = true
				break
			}
		}
		ConanLog("prepareForInstall: checkUpdatesNeeded: %v\n", checkUpdatesNeeded)
		installParams.isCheckUpdates = checkUpdatesNeeded
	} else {
		ConanLog("prepareForInstall: update flag was explicitly set to: %v\n", installParams.isUpdate)
	}

	return allIdsRefs, profileFilename, nil
}

const ERR_MSG_UNINSTALL_VERIFY_FAILURE string = "Uninstall cmd failed. Invalid package IDs not found in cmd output."
const PROGRESS_REINSTALL_CMD_MSG string = "Executing 'install' cmd again to install corrupted/invalid packages. Please wait..."
const PROGRESS_CORRUPTED_PKG_DETECTED_MSG string = "The following package was corrupted/invalid during installation:"
const PROGRESS_CORRUPTED_PKGS_DETECTED_MSG string = "The following packages were corrupted/invalid during installation:"
const PROGRESS_REMOVING_CORRUPTED_PKGS_MSG string = "Removing corrupted package(s)..."
const PROGRESS_FAILED_TO_UNINSTALL_CORRUPTED_PKGS_MSG string = "Failed to uninstall invalid/corrupted packages"
const PROGRESS_UNINSTALL_OUTPUT_MISSING_CORRUPTED_PKGS_MSG string = "Uninstall output missing corrupted/invalid packages"
const PROGRESS_UNINSTALLED_CORRUPTED_PKGS_SUCCESSFULLY_MSG string = "Uninstalled corrupted/invalid packages successfully"

/*
@param cmdStdoutStderr string with stdout/stderr output from Conan command
@param outErr error with error from Conan command
@param remotesJsonStr string with remotes JSON string
@param profileFilename string with profile filename
@param installParams *installParams with install parameters
@param allIdsRefs []ConanPkgRef with all IDs/Refs
@param testValues *TestInstallCmd with test values
@return error if any
*/
func proceedFailedInstallation(cmdStdoutStderr string, outErr error, remotesJsonStr string, profileFilename string,
	installParams *installParams, allIdsRefs []ConanPkgRef, tempRemoteUrls []string, testValues *TestInstallCmd) error {
	// Flow of Logic:
	// A) getPkgsInstalledFromOutput() - Identify valid and invalid/corrupt packages from output
	// B) Uninstall Cmd - Remove invalid packages, e.g. pkgs corrupted during user cancellation
	// C) Install Cmd - install removed pkgs and get list of all successfully installed pkgs
	//isInstallCmdCanceled := false
	// despite error, check if any packages installed successfully
	// also check for corrupted packages and reinstall them - if any
	ConanLog("Despite error, checking output for successful or invalid/corrupt package installations")

	// A) identify valid & invalid pkgs
	pkgsFound := getPkgsInstalledFromOutput(cmdStdoutStderr, allIdsRefs)
	pkgsFound.log()

	//var reInstalledPkgs *PkgsInFailedOutput

	invalidPkgs := pkgsFound.InvalidPkgs
	invalidPkgsSize := len(*invalidPkgs)
	if invalidPkgsSize > 0 {
		pkgIds := ConcatConanRefs(*invalidPkgs, false, true, false, ";")
		var extraArgs []string

		// run uninstall cmd for invalid pkgs
		ConanLog("Found %v invalid/corrupt package installation(s).\n", len(*invalidPkgs))
		ConanLog("Execute uninstall cmd to remove invalid/corrupt packages with IDs: %v\n", pkgIds)
		testValuesUninstall := CreateDefaultUninstallTestValues()

		if installParams.isShowProgress {
			if invalidPkgsSize == 1 {
				stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_CORRUPTED_PKG_DETECTED_MSG))
			} else {
				stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_CORRUPTED_PKGS_DETECTED_MSG))
			}
			for _, pkg := range *invalidPkgs {
				stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, pkg.getPkgId()))
			}

			stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_REMOVING_CORRUPTED_PKGS_MSG))
		}

		// Prepare to Uninstall invalid/corrupted packages
		uninstallMainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
			Confirm: true, ShowProgress: false,
			PrettyPrint: false, isInitialize: false, isSuppressOutput: true,
			outputForOtherCmd: &strings.Builder{}, errorForOtherCmd: &strings.Builder{}}

		// B) Execute uninstall command
		ConanLog("============= FAILED INSTALL: UNINSTALL COMMAND =============")
		if err := ExecuteUninstallCmd(uninstallMainArgs, extraArgs, testValuesUninstall); err != nil {
			ConanLogError("Failed to uninstall invalid/corrupted packages: %v\n", err)
			return err
		}

		// report errors from uninstall command
		if uninstallMainArgs.errorForOtherCmd != nil && uninstallMainArgs.errorForOtherCmd.Len() > 0 {
			if installParams.isShowProgress {
				stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_FAILED_TO_UNINSTALL_CORRUPTED_PKGS_MSG))
			}
			testValues.ErrorOutput = uninstallMainArgs.errorForOtherCmd.String()
			ConanLogError("%s: %v\n", PROGRESS_FAILED_TO_UNINSTALL_CORRUPTED_PKGS_MSG, uninstallMainArgs.errorForOtherCmd.String())
			return errors.New(uninstallMainArgs.errorForOtherCmd.String())
		}
		// confirm invalid package IDs are in Uninstall success output
		if uninstallMainArgs.outputForOtherCmd != nil && uninstallMainArgs.outputForOtherCmd.Len() > 0 {
			successStatus := uninstallMainArgs.outputForOtherCmd.String()
			includeVersionConv := false
			isIncludeRev := true
			isIncludeConanPkgId := false
			notFoundPkgs := []string{}
			for _, invalidPkg := range *invalidPkgs {
				pkgId := invalidPkg.getPkgIdStr(includeVersionConv, isIncludeRev, isIncludeConanPkgId)
				if !strings.Contains(successStatus, pkgId) {
					notFoundPkgs = append(notFoundPkgs, pkgId)
				}
			}
			// report error if invalid package IDs are not found in Uninstall success output
			if len(notFoundPkgs) > 0 {
				if installParams.isShowProgress {
					stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_UNINSTALL_OUTPUT_MISSING_CORRUPTED_PKGS_MSG))
				}
				errMsg := fmt.Sprintf("%s Missing IDs: %v\n", ERR_MSG_UNINSTALL_VERIFY_FAILURE, strings.Join(notFoundPkgs, ", "))
				ConanLogError(errMsg)
				testValues.ErrorOutput = errMsg
				return errors.New(errMsg)
			} else {
				if installParams.isShowProgress {
					stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_UNINSTALLED_CORRUPTED_PKGS_SUCCESSFULLY_MSG))
				}
				ConanLog("All corrupt/invalid package IDs were uninstalled successfully\n")
			}
		}

		if isInstallCmdCanceled {
			ConanLog(TERMINATE_INSTALL_CMD_BEFORE_CONAN_CMD_MSG)
			return errors.New(INSTALL_CMD_CANCELED_MSG)
		}
	}

	var installedCmdError error
	installedCmdStdoutStderr := ""

	if isInstallCmdCanceled {
		ConanLog(TERMINATE_INSTALL_CMD_BEFORE_CONAN_CMD_MSG)
		return errors.New(INSTALL_CMD_CANCELED_MSG)
	}

	// C) Install Cmd - execute install command again to install corrupted/invalid packages,
	// and then retrieve data for ALL installed packages
	ConanLog("Executing 'install' cmd again to install corrupted/invalid packages.\n")
	if installParams.isShowProgress {
		stdOutWrite(fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_REINSTALL_CMD_MSG))
	}

	remotesBackupFilename := ""
	remotesFileName := ""
	reinstallRemotesJsonStr := ""
	userRemotesMerged := false
	// replace or merge remotes
	if err := SetRemotes(tempRemoteUrls, installParams.remoteFiles, &remotesFileName, &remotesBackupFilename, &reinstallRemotesJsonStr, &userRemotesMerged); err != nil {
		return fmt.Errorf("failed to set remotes for reinstall after removing corrupted/invalid packages: %w", err)
	}

	ConanLog("============= FAILED INSTALL: REINSTALL COMMAND =============")
	installedCmdStdoutStderr, installedCmdError = buildAndExecuteConanCmd(&allIdsRefs, profileFilename, installParams, testValues)

	// restore remotes
	if err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged); err != nil {
		return fmt.Errorf("failed to restore remotes for reinstall after removing corrupted/invalid packages: %w", err)
	}

	// handle output and error
	if installedCmdError != nil {
		// report 2nd error but do not show empty JSON results
		errMsg := HandleCmdError(installedCmdStdoutStderr, installedCmdError, false)
		testValues.ErrorOutput = errMsg
		if len(TestInstall_ErrorOutput) > 0 {
			TestInstall_ErrorOutput = errMsg
		}
		return installedCmdError
	}

	// Process 2nd install cmd output; check for error or success
	reinstallErr := getInstallStatusFromOutput(installedCmdStdoutStderr)
	if reinstallErr != nil {
		ConanLogError("Reinstall failed with error: %v\nOriginal error: %v\n", reinstallErr, outErr)
		translatedErrMsg := TranslateErrorMessage(reinstallErr.Error())
		if len(translatedErrMsg) > 0 {
			testValues.ErrorOutput = translatedErrMsg
			if len(TestInstall_ErrorOutput) > 0 {
				TestInstall_ErrorOutput = translatedErrMsg
			}
			return errors.New(translatedErrMsg)
		}
		testValues.ErrorOutput = reinstallErr.Error()
		if len(TestInstall_ErrorOutput) > 0 {
			TestInstall_ErrorOutput = reinstallErr.Error()
		}
		return reinstallErr
	}

	handleSuccessStatus(installParams, installedCmdStdoutStderr, remotesJsonStr, testValues)
	return nil
}

var (
	writeInstallJsonOutputOsMkdirAllFunc  = os.MkdirAll
	writeInstallJsonOutputOsWriteFileFunc = os.WriteFile
)

/*
Write the install command JSON output to the file specified by --output-file.

Any parent directories in outputFilePath that do not exist are created, and
the file is created if it does not exist. If the file already exists, its
contents are overwritten without warning.

@param outputFilePath path to the file to write the JSON output to
@param jsonOutput the JSON string to write
@return nil on success; on IO failure an error indicating packages were
installed successfully but writing the JSON output to file failed, wrapping
the exact IO error
*/
func writeInstallJsonOutputToFile(outputFilePath string, jsonOutput string) error {
	parentDir := filepath.Dir(outputFilePath)
	if mkdirErr := writeInstallJsonOutputOsMkdirAllFunc(parentDir, 0755); mkdirErr != nil {
		return fmt.Errorf("error occurred creating parent directories for output file '%s': %w", outputFilePath, mkdirErr)
	}
	if writeErr := writeInstallJsonOutputOsWriteFileFunc(outputFilePath, []byte(jsonOutput), 0644); writeErr != nil {
		return fmt.Errorf("error occurred writing JSON output to file '%s': %w", outputFilePath, writeErr)
	}
	return nil
}

/*
Report install success by marshaling installed package data to JSON and writing
it to stdout, or to the path specified by --output-file when set. On JSON
marshal failure or file write failure, reports the error to stderr like a
failed install output step.
*/
func handleSuccessStatus(installParams *installParams, cmdStdoutStderr string, remotesJsonStr string, testValues *TestInstallCmd) {

	if IsClearDownloadCache() {
		if installParams.isShowProgress {
			// indicate download_cache clean up in progress
			stdOutWrite(fmt.Sprintf("%sClear download cache\n", PROGRESS_PREFIX))
		}
		clearCacheErr := clearDownloadCache(GetConanHomeDir(), CONAN_CFG_DOWNLOAD_CACHE_DIRNAME)
		if clearCacheErr != nil {
			ConanLog(clearCacheErr.Error())
			stdOutWrite(fmt.Sprintf("%sFailure to clear download cache. See error in log file.\n", PROGRESS_PREFIX))
		}
		// re-create directory since clearDownloadCache() removes directory too
		downloadCacheDirname := filepath.Join(GetConanHomeDir(), CONAN_CFG_DOWNLOAD_CACHE_DIRNAME)
		recreateDirErr := os.Mkdir(downloadCacheDirname, 0766)
		if recreateDirErr != nil {
			ConanLog("Failed to re-create directory '%s'. Reason: %v\n", CONAN_CFG_DOWNLOAD_CACHE_DIRNAME, recreateDirErr)
		}
	}

	// write progress DONE statement to indicate final progress statement
	if installParams.isShowProgress {
		ioWriter := getProgressStdoutWriter()
		if !installExecutionTime.IsZero() && !CONAN_TESTS_RUNNING {
			progressMsg := fmt.Sprintf("%s%s%d\n", PROGRESS_PREFIX, "conan install execution time (ms): ",
				time.Since(installExecutionTime).Milliseconds())
			ioWriter.Write([]byte(progressMsg))
		}
		// write progress DONE statement to indicate final progress statement
		ioWriter.Write(bytesDone)
	}

	// extract Build requirements references for diagnostic logging
	buildRequiresDeps := extractBuildRequiresDepsFromOutput(cmdStdoutStderr)
	testValues.BuildRequiresDepsFromOutput = buildRequiresDeps
	ConanLog("Install Build requirements: %v\n", buildRequiresDeps)

	//  extract json from output
	installStatusJson := extractJsonFromInstallSuccessStatus(cmdStdoutStderr)

	// 8. create objects with package IDs for JSON output expected by caller
	installPkgsArr := collectInstalledPackageInfoFromJson(installStatusJson, remotesJsonStr)

	// set dependency types before creating JSON output
	setInstalledDependencyTypes(installPkgsArr, buildRequiresDeps, testValues)

	// 9. create JSON output with installed packages data
	var jsonOutput []byte
	var jsonErr error
	if installParams.isPrettyPrint {
		jsonOutput, jsonErr = json.MarshalIndent(installPkgsArr, "", "  ")
	} else {
		jsonOutput, jsonErr = json.Marshal(installPkgsArr)
	}
	// 10. report JSON output to caller
	if jsonErr != nil {
		if CONAN_TESTS_RUNNING {
			if len(TestCommon_HandleCmdErr) > 0 {
				TestCommon_HandleCmdErr = jsonErr.Error()
			}
		}
		// 11. on JSON failure, report error status to stderr as expected by caller
		testValues.ErrorOutput = jsonErr.Error()
		fmt.Fprintln(os.Stderr, jsonErr.Error())
		ConanLogError("Install Command Output. JSON Error: %v\n", jsonErr)
	} else if len(installParams.outputFile) > 0 {
		testValues.SuccessOutput = string(jsonOutput)

		if len(TestInstall_SuccessOutput) > 0 {
			TestInstall_SuccessOutput = string(jsonOutput)
		}
		writeErr := writeInstallJsonOutputToFile(installParams.outputFile, string(jsonOutput))
		if writeErr != nil {
			if CONAN_TESTS_RUNNING {
				if len(TestCommon_HandleCmdErr) > 0 {
					TestCommon_HandleCmdErr = writeErr.Error()
				}
			}
			testValues.ErrorOutput = writeErr.Error()
			fmt.Fprintln(os.Stderr, "Error: packages were installed successfully, but "+writeErr.Error())
			ConanLogError("Install Command Output. Writing JSON output to file error: %v\n", writeErr)
		} else {
			ConanLog("Install Command output written to file: %s\n", installParams.outputFile)
		}
	} else {
		// 12. on JSON success, report status in JSON format to
		// stdout as expected by caller
		testValues.SuccessOutput = string(jsonOutput)

		if len(TestInstall_SuccessOutput) > 0 {
			TestInstall_SuccessOutput = string(jsonOutput)
		}
		fmt.Fprintln(os.Stdout, string(jsonOutput))
		ConanLog("Install Command return output:\n%s\n", string(jsonOutput))
	}
}

func buildAndExecuteConanCmd(allIdsRefs *[]ConanPkgRef, profileFilename string, installParams *installParams,
	testValues *TestInstallCmd) (string, error) {
	// 2. create recipe file (.py) with package IDs as 'required' packages to install
	recipeClassName := "InstallRecipe"
	recipePath, rerr := CreateAndLogRecipe(*allIdsRefs, recipeClassName)
	if rerr != nil {
		return "", rerr
	}

	// 3. build command to execute install cmd using recipe file
	//var cmdArgs strings.Builder
	var cmdArgs []string
	if err := BuildConanInstallCmd(&cmdArgs, recipePath, installParams.extraArgs,
		installParams.useGenerator, installParams.useSlconfPath, installParams.isUpdate, profileFilename, installParams.useCompilerSettings); err != nil {
		testValues.ErrorOutput = err.Error()
		return "", err
	}
	if len(cmdArgs) > 0 {
		ConanLog("Install command arguments: %v\n", cmdArgs)
		if len(testValues.ConanCmd) > 0 {
			testValues.ConanCmd = strings.Join(cmdArgs, " ")
		}
		// TODO update system level tests to use TestInstallCmd obj instead of global test vars
		if len(TestInstall_ConanCmd) > 0 {
			TestInstall_ConanCmd = strings.Join(cmdArgs, " ")
		}
	}
	// 4. execute install cmd using recipe file
	var stdoutListener ConanCmdOutputListener
	var stderrListener ConanCmdOutputListener

	if installParams.isShowProgress {
		stdoutListener = nil //InstallProgressStderrListener
		stderrListener = InstallProgressStderrListener
		// reset array used to report progress of packages installed
		InstallProgressComputingPkgs = []string{}
		installExecutionTime = time.Now()
	} else {
		installExecutionTime = time.Time{}
	}
	cmdStdoutStderr, cmdError := ExecuteConanCmdWithProgress(nil, &cmdArgs, stdoutListener, stderrListener)

	// clean up - delete recipe file
	DeleteConanFile(recipePath)

	return cmdStdoutStderr, cmdError
}

// ============= BUILD COMMAND ARGS ===============

/*
Build conan Install command

@param cmdBldr string builder used to store command arguments
@param recipePath path to recipe file (.py) with package IDs is used
to install packages using conan
@param args array with extra arguments
@return nil if no error; error with status on failure for invalid
argument values
*/
func BuildConanInstallCmd(cmdArgs *[]string, recipePath string, args []string,
	useGenerator string, useSlconfPath string, isUpdate bool, profileFilename string, useCompilerSettings []string) error {
	//confirm required input is provided
	if len(recipePath) == 0 {
		return errors.New(ERR_MSG_RECIPE_PATH_EMPTY)
	}

	if len(useGenerator) > 0 && len(useSlconfPath) == 0 {
		return errors.New("install command has value for generator argument {--g}, but is missing value for SLConf argument {--of}")
	}

	if len(useSlconfPath) > 0 && len(useGenerator) == 0 {
		useGenerator = DEFAULT_GENERATOR
	}

	// build conan command
	// always get success output in JSON format so we can extract
	// package versions and package installation locations
	*cmdArgs = append(*cmdArgs, "install", recipePath, "-f", "json")

	if len(profileFilename) > 0 {
		*cmdArgs = append(*cmdArgs, "--profile", profileFilename)
	} else {
		*cmdArgs = append(*cmdArgs, "--profile", "default")
	}

	if isUpdate {
		*cmdArgs = append(*cmdArgs, "--update")
	}

	if len(useGenerator) > 0 {
		*cmdArgs = append(*cmdArgs, "-g")
		*cmdArgs = append(*cmdArgs, useGenerator)
	}

	if len(useSlconfPath) > 0 {
		*cmdArgs = append(*cmdArgs, "-of")
		*cmdArgs = append(*cmdArgs, useSlconfPath)
	}

	if len(useCompilerSettings) > 0 {
		convertCompilerSettingsToConanCommandArguments(cmdArgs, useCompilerSettings, installCompilerSettingsMappingFunc())
	}

	return nil
}

/*
Convert compiler settings to conan command arguments and add to command arguments array
@param cmdArgs *[]string with command arguments
@param compilerSettings string with compiler settings
@param compilerSettingsMapping map to convert general key to conan command argument key
@return nil if no error; error with status on failure for invalid
argument values
*/
func convertCompilerSettingsToConanCommandArguments(cmdArgs *[]string, compilerSettings []string, compilerSettingsMapping map[string]string) {
	if cmdArgs == nil || len(compilerSettings) == 0 || compilerSettingsMapping == nil {
		ConanLog("Skip adding compiler settings. Nil or empty input provided. cmdArgs: %v, compilerSettings: [%s], compilerSettingsMapping: %v\n",
			cmdArgs, strings.Join(compilerSettings, " "), compilerSettingsMapping)
		return
	}

	// loop over compiler settings
	for _, compilerSetting := range compilerSettings {
		cSetting := strings.TrimSpace(compilerSetting)
		if len(cSetting) > 0 {
			// parse by delimiter '='
			compilerSettingKey, compilerSettingValue, found := strings.Cut(cSetting, "=")
			if found && len(compilerSettingKey) > 0 && len(compilerSettingValue) > 0 {
				compilerSettingKey = strings.TrimSpace(compilerSettingKey)
				compilerSettingValue = strings.TrimSpace(compilerSettingValue)

				if len(compilerSettingKey) > 0 && len(compilerSettingValue) > 0 {
					// convert general key to conan command argument key, if it exists
					conanKey, conanKeyExists := compilerSettingsMapping[compilerSettingKey]
					if conanKeyExists {
						// use conan command argument key
						compilerSettingKey = conanKey
					}
					// add compiler setting to command arguments
					ConanLog("Add compiler setting to command arguments: %s=%s\n", compilerSettingKey, compilerSettingValue)
					*cmdArgs = append(*cmdArgs, "-s")
					*cmdArgs = append(*cmdArgs, fmt.Sprintf("%s=%s", compilerSettingKey, compilerSettingValue))
				}
			} else {
				ConanLogError("Convert Compiler Settings to Conan Command Arguments. Failed to parse compiler setting: %s\n", cSetting)
			}
		}
	}
}

var (
	installCompilerSettingsMappingFunc = getCompilerSettingsMapping
)

/*
Get mapping of general compiler setting keys to conan command argument keys
@return map[string]string where key is general compiler setting ID and value is conan command argument ID
*/
func getCompilerSettingsMapping() map[string]string {
	return map[string]string{
		"toolchain": "compiler",
	}
}

// ============ OUTPUT PROCESSING =============

/*
Parse output from install command to get success or failure
status of command

NB: algorithm searches output for keywords to indicate success
or failure

@param cmdStdoutStderr string with stdout/stderr output from
command
@return tuple on success, true boolean and nil for error;
on failure, false boolean and error with failure status
*/
func getInstallStatusFromOutput(cmdStdoutStderr string) error {
	// search output for keywords indicating success or failure
	successKeyword := "successfully"

	var multiLineErrorMsg strings.Builder
	isMultiLineErrorMsg := false
	outputScanner := bufio.NewScanner(strings.NewReader(cmdStdoutStderr))
	for outputScanner.Scan() {
		line := outputScanner.Text()
		// We found an error so lets start marking it
		if strings.Contains(line, ERROR_KEYWORD) {
			isMultiLineErrorMsg = true
		}
		// Check if we need to exit now
		isExitStatus := hasErrorExitStatus(strings.ToLower(line))

		// Now store off the error message
		if isMultiLineErrorMsg || isExitStatus {
			multiLineErrorMsg.WriteString(line)
			multiLineErrorMsg.WriteString("\n")
		}

		// Check for the sentinels
		if isExitStatus {
			break
		} else if strings.Contains(line, successKeyword) {
			return nil
		}
	}
	if multiLineErrorMsg.Len() > 0 {
		return errors.New(multiLineErrorMsg.String())
	}
	return errors.New("no success message found")
}

/*
Indicate if output text has 'exit status <code>'

@param line line of text from conan command output
@return true if has exist status <code> where <code> != 0; false otherwise
*/
func hasErrorExitStatus(line string) bool {
	line = strings.TrimSpace(line)
	if len(line) == 0 {
		return false

	}
	failureKeyword := "exit status"

	if suffix, prefixFound := strings.CutPrefix(line, failureKeyword); prefixFound {
		value := strings.TrimSpace(suffix)
		if len(value) > 0 {
			intValue, intErr := strconv.Atoi(value)
			if intErr != nil {
				ConanLogError("Get Install Status from Output. Failed to detected error status. Status: %s / Error: %v\n", line, intErr)
			} else {
				ConanLogError("Get Install Status from Output. Detected error status: %s\n", line)
				return intValue != 0
			}

		}
	}
	return strings.Contains(line, "signal") && strings.Contains(line, "killed")
}

// PkgsInFailedOutput struct to track packages installed from failed cmd output
type PkgsInFailedOutput struct {
	InstalledPkgs *[]ConanPkgRef
	InvalidPkgs   *[]ConanPkgRef
}

func (p *PkgsInFailedOutput) log() {
	printPkgs := func(pkgs *[]ConanPkgRef) {
		for _, pkg := range *pkgs {
			ConanLog(" - %s\n", pkg.getPkgId())
		}
	}
	if len(*p.InstalledPkgs) > 0 {
		ConanLog("PkgsInFailedOutput: InstalledPkgs packages:\n")
		printPkgs(p.InstalledPkgs)
	} else {
		ConanLog("PkgsInFailedOutput: no InstalledPkgs found\n")
	}
	if len(*p.InvalidPkgs) > 0 {
		ConanLog("PkgsInFailedOutput: Invalid packages:\n")
		printPkgs(p.InvalidPkgs)
	} else {
		ConanLog("PkgsInFailedOutput: no InvalidPkgs found\n")
	}
}

/*
Scan output for statements that indicate which packages were installed successfully
and return them

@param cmdStdoutStderr full output from conan command
@return array of conan packages installed successfully; never nil
*/
func getPkgsInstalledFromOutput(cmdStdoutStderr string, allIdsRefs []ConanPkgRef) *PkgsInFailedOutput {
	var pkgsInstalled []ConanPkgRef
	var invalidPkgsInstalled []ConanPkgRef
	pkgsInfoDownloaded := make(map[string]string)

	// set up scanner
	outputScanner := bufio.NewScanner(strings.NewReader(cmdStdoutStderr))

	// scan output line by line looking for statements indicating installed packages
	computedDepGraphSectionActive := false
	for outputScanner.Scan() {
		outputLine := outputScanner.Text()
		outputLine = strings.TrimSpace(outputLine)

		// stop when JSON output or error message is encountered
		// if strings.HasPrefix(outputLine, "{") || strings.Contains(outputLine, "ERROR") {
		// 	break
		// }

		// A1: collected PkgId and its RecipeRevision from 'Downloaded recipe revision' statement
		extractDownloadedRecipeDataFromLine(outputLine, &pkgsInfoDownloaded)

		// A2: if A1 fails, collect PkgIds from == Computing Dependency Graph == section
		extractPkgIdFromComputeDepGraphSectionFromLine(&computedDepGraphSectionActive, outputLine, &pkgsInfoDownloaded)

		// identify any incomplete/corrupt installations and remove from pkgsInfoDownloaded
		invalidInstallPkgId := collectInvalidInstallPkgFromLine(outputLine)
		if len(invalidInstallPkgId) > 0 {
			// find invalid pkg in map
			pkgRev, pkgExist := pkgsInfoDownloaded[invalidInstallPkgId]
			if pkgExist { //|| len(pkgsInfoDownloaded) == 0 {
				// add invalid pkg to invalid array
				var invalidPkg ConanPkgRef
				invalidPkg.load(invalidInstallPkgId + "#" + pkgRev)
				idx := slices.IndexFunc(invalidPkgsInstalled, func(p ConanPkgRef) bool { return p.isEqual(&invalidPkg) })
				if idx == -1 {
					ConanLog("Invalid pkg found using pkgsInfoDownloaded: %s\n", invalidPkg.getPkgIdStr(false, true, false))
					invalidPkgsInstalled = append(invalidPkgsInstalled, invalidPkg)
					// remove invalid pkg from map
					delete(pkgsInfoDownloaded, invalidInstallPkgId)
				}
			} else if !pkgExist {
				// find invalid pkg in allIdsRefs
				var invalidPkgRef ConanPkgRef
				invalidPkgRef.load(invalidInstallPkgId)
				for _, idRef := range allIdsRefs {
					// Match every specified identity field when the output includes a channel.
					isMatchingChannelRef := invalidPkgRef.hasChannel() &&
						strings.EqualFold(idRef.Name, invalidPkgRef.Name) &&
						strings.EqualFold(idRef.Version, invalidPkgRef.Version) &&
						strings.EqualFold(idRef.User, invalidPkgRef.User) &&
						strings.EqualFold(idRef.Channel, invalidPkgRef.Channel)
					// Retain prefix matching for legacy output that omits a channel.
					isMatchingLegacyRef := !invalidPkgRef.hasChannel() &&
						strings.HasPrefix(idRef.getPkgId(), invalidInstallPkgId)
					if isMatchingChannelRef || isMatchingLegacyRef {
						invalidPkg := ConanPkgRef{}
						invalidPkg.load(idRef.getPkgIdStr(false, true, false))
						idx := slices.IndexFunc(invalidPkgsInstalled, func(p ConanPkgRef) bool { return p.isEqual(&invalidPkg) })
						if idx == -1 {
							ConanLog("Invalid pkg found using allIdsRefs: %s\n", invalidPkg.getPkgIdStr(false, true, false))
							invalidPkgsInstalled = append(invalidPkgsInstalled, invalidPkg)
							break
						}
					}
				}
			} else {
				ConanLogError("GetPkgsInstalledFromOutput. Invalid pkg not found in pkgsInfoDownloaded or allIdsRefs. Invalid PkgId: %s\n", invalidInstallPkgId)
			}
		}

		// B: if A1 or A2 is successful, then check for 'Package installed' statement and collect installed package data
		collectPkgInstalledDataFromLine(outputLine, &pkgsInfoDownloaded, &pkgsInstalled)

		// C: if Ax and B fail, check for '<pkgId> - Cache' statement and collect installed package data
		extractPkgInstalledCacheDataFromLine(outputLine, &pkgsInstalled)
	} // done Scan()

	// remove any invalid pkgs from step C
	updatedPkgsInstalled := []ConanPkgRef{}
	isIncludeVersionConv := false
	isIncludeRev := true
	isIncludeConanPkgId := false
	// At this point, pkgsInstalled contains all valid & invalid pkgs
	// Move all valid pkgs to updatedPkgsInstalled, and isolate invalid pkgs in invalidPkgsInstalled
	for _, installedPkg := range pkgsInstalled {

		if len(invalidPkgsInstalled) > 0 {
			// exclude invalid pkgs
			isInvalidPkg := false
			for _, invalidPkg := range invalidPkgsInstalled {
				isInvalidPkg = strings.EqualFold(
					invalidPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId),
					installedPkg.getPkgIdStr(isIncludeVersionConv, isIncludeRev, isIncludeConanPkgId))
				if isInvalidPkg {
					break
				}

			}
			if !isInvalidPkg {
				updatedPkgsInstalled = append(updatedPkgsInstalled, installedPkg)
			}
		} else {
			updatedPkgsInstalled = append(updatedPkgsInstalled, installedPkg)
		}
	}

	// add arrays to struct
	var pkgsFound PkgsInFailedOutput
	pkgsFound.InstalledPkgs = &updatedPkgsInstalled
	pkgsFound.InvalidPkgs = &invalidPkgsInstalled

	return &pkgsFound
}

// InstallDownloadRecipeRegex Regex used identify 'Downloaded recipe revision' statement to get data
// a) Capture group <pkgid> is used to extract package ID
// b) Capture group <reciperev> is used to extract recipe revision
// Example: 7-zip/22.01@silabs/stable: Downloaded recipe revision 9a91407b12ed13df39179d2328539ec7
var InstallDownloadRecipeRegex *regexp.Regexp = regexp.MustCompile(`^(?P<pkgid>[[:print:]]+):[[:space:]]+Downloaded recipe revision[[:space:]]+(?P<reciperev>[[:print:]]+)$`)

/*
Verify if line of text has 'Downloaded recipe revision' statement and if
found, extract PkgId and its RecipeRevision from it

@param outputLine text from conan command output
@param dataFound map to store PkgId and its RecipeRevision extracted
*/
func extractDownloadedRecipeDataFromLine(outputLine string, dataFound *map[string]string) {
	if len(outputLine) == 0 {
		return
	}
	// use regex to check output line for 'Downloaded recipe revision' pattern
	pkgInstalledSubexpValues := InstallDownloadRecipeRegex.FindStringSubmatch(outputLine)
	if len(pkgInstalledSubexpValues) > 0 {
		// get regex capturing groups found
		recipeRevSubexpNames := InstallDownloadRecipeRegex.SubexpNames()

		pkgIdFound := ""
		recipeRevFound := ""
		// loop over capturing groups
		for _, capGroupName := range recipeRevSubexpNames {
			index := InstallDownloadRecipeRegex.SubexpIndex(capGroupName)
			// get capturing group from statement
			if index > -1 && len(strings.TrimSpace(pkgInstalledSubexpValues[index])) > 0 {
				// extract package ID and recipe revision values
				value := strings.TrimSpace(pkgInstalledSubexpValues[index])

				if strings.EqualFold(capGroupName, "pkgid") {
					pkgIdFound = value

				} else if strings.EqualFold(capGroupName, "reciperev") {
					recipeRevFound = value
				}
			}
		}

		// store package ID and recipe revision values in a map when found
		if len(pkgIdFound) > 0 && len(recipeRevFound) > 0 {
			(*dataFound)[pkgIdFound] = recipeRevFound
		}
	}
}

// Regex used identify required package dependencies in statements section
// '======== computing dependency graph ========'
// Requirements
// a) Capture group <pkgid> is used to extract package ID
// b) Capture group <remotename> is used to extract remote name
//
// General Pattern to Match: <pkgName/version@user/channel>#<recipeRev>:<pkgId>#<pkgRev> - Cache|Downloaded (<remoteName>)
// Example: matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af - Cache (studio-conan-development)
// Example: wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6:016bfe07dbae264f0c73d78c695d9091277cf1c1#b02c0651ed4ae1043d8a00f1c79529fd - Downloaded (studio-conan-development)
var InstallPkgRequiredDepRegex *regexp.Regexp = regexp.MustCompile(`^(?P<pkgid>[[:print:]]+#[[:print:]]+)[[:space:]]+-[[:space:]]+[[:print:]]+[[:space:]]+(?P<remotename>[[:print:]]+)$`)

/*
Verify if line of text has 'Downloaded recipe revision' statement and if
found, extract PkgId and its RecipeRevision from it

@param outputLine text from conan command output
@param conanPkgs list to store installed pkgs
*/
func extractPkgIdFromComputeDepGraphSectionFromLine(isGraphSectionActive *bool, outputLine string, dataFound *map[string]string) {
	if len(outputLine) == 0 {
		return
	}

	// enable or disable flag used to execute logic below to extract package IDs
	outputLineLc := strings.ToLower(outputLine)
	if strings.EqualFold(outputLineLc, "======== computing dependency graph ========") {
		// Indicate 'computing dependency graph' section has started
		*isGraphSectionActive = true
		return

	} else if strings.EqualFold(outputLineLc, "======== computing necessary packages ========") {
		// Indicate 'computing dependency graph' section has completed
		*isGraphSectionActive = false
		return
	}

	// Grab packages IDs from 'computing dependency graph' section
	if *isGraphSectionActive {

		// use regex to check output line for patterns '<pkgId> - Cache (<remoteName>)' or '<pkgId> - Downloaded (<remoteName>)'
		pkgIdSubexpValues := InstallPkgRequiredDepRegex.FindStringSubmatch(outputLine)
		if len(pkgIdSubexpValues) > 0 {

			// get regex capturing groups found
			pkgCacheSubexpNames := InstallPkgRequiredDepRegex.SubexpNames()

			pkgIdFound := ""
			// loop over capturing groups
			for _, capGroupName := range pkgCacheSubexpNames {
				index := InstallPkgRequiredDepRegex.SubexpIndex(capGroupName)
				// get capturing group from statement
				if index > -1 && len(strings.TrimSpace(pkgIdSubexpValues[index])) > 0 {

					// extract <packageID>#<recipeRevision> value
					value := strings.TrimSpace(pkgIdSubexpValues[index])
					if strings.EqualFold(capGroupName, "pkgid") {
						pkgIdFound = value
					}
				}
			}

			// store package ID and recipe revision values in a map when found
			if len(pkgIdFound) > 0 {
				pkgId := ""
				pkgRecipeRev := ""
				// handle Example: matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af
				id, revs, pkgCutSuccess := strings.Cut(pkgIdFound, "#")
				if len(id) > 0 {
					pkgId = id
				}
				if pkgCutSuccess && len(revs) > 0 {
					// Example: wiseconnect/3.4.0@silabs#<recipeRev>:016bfe07dbae264f0c73d78c695d9091277cf1c1#b02c0651ed4ae1043d8a00f1c79529fd
					recipeRev, _, _ := strings.Cut(revs, ":")
					if len(recipeRev) > 0 {
						pkgRecipeRev = recipeRev
					}
				}
				pkgExists := false
				// check if pkg was found and already stored in list
				if len((*dataFound)) > 0 {
					for existinPkgId, _ := range *dataFound {
						if strings.EqualFold(pkgId, existinPkgId) {
							pkgExists = true
							break
						}
					}
				}
				if !pkgExists {
					// store package ID and recipe revision values in a map when found
					if len(pkgId) > 0 && len(pkgRecipeRev) > 0 {
						(*dataFound)[pkgId] = pkgRecipeRev
					}
				}
			}
		}
	}
}

var ERR_REGEX_FOLDER_MUST_EXIST = regexp.MustCompile(`pkg\s+'([^']+)' folder must exist`)

const ERR_MSG_PKG_BINARY_CORRUPT string = "package binary is corrupted"
const ERR_MSG_MISSING_BINARY string = "missing binary:"

/*
Detect if conan reports installed pkg as corrupt or invalid

@param outputLine line of output from conan command
@return invalid pkg ID; otherwise empty string if no invalid pkg found
*/
func collectInvalidInstallPkgFromLine(outputLine string) string {
	if len(outputLine) > 0 {
		outputLineLc := strings.ToLower(outputLine)
		id := ""
		// check for 'package binary is corrupted' error message
		if index := strings.Index(outputLineLc, ERR_MSG_PKG_BINARY_CORRUPT); index > -1 && len(outputLine) > index {
			id = outputLine[:index]
			// check for 'pkg 'folder must exist' error message
		} else if match := ERR_REGEX_FOLDER_MUST_EXIST.FindStringSubmatch(outputLineLc); len(match) > 1 {
			id = match[1]
		} else if index := strings.Index(outputLineLc, ERR_MSG_MISSING_BINARY); index > -1 && len(outputLine) > index {
			startIndex := index + len(ERR_MSG_MISSING_BINARY) + 1 //
			if len(outputLine) > startIndex {
				id = outputLine[startIndex:]
			}
		}
		pkgId, _, _ := strings.Cut(id, ":")
		if len(pkgId) > 0 {
			return pkgId
		}
	}
	return ""
}

// Regex used identify 'Package installed' statement to get data
// a) Capture group <pkgid> is used to extract package ID
// Example: 7-zip/22.01@silabs/stable: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
var InstallPkgInstalledRegex *regexp.Regexp = regexp.MustCompile(`^(?P<pkgid>[[:print:]]+):[[:space:]]+Package installed[[:space:]]+[[:print:]]+$`)

/*
Verify if line of text has 'Package installed' statement and if
found, gather conan pkg ID data from data into pkgs array

@param outputLine text from conan command output
@param dataFound map that store PkgId and its RecipeRevision
@param conanPkgs list to store installed pkgs
*/

func collectPkgInstalledDataFromLine(outputLine string, dataFound *map[string]string, conanPkgs *[]ConanPkgRef) {
	if len(outputLine) == 0 {
		return
	}
	// use regex to check output line for 'Package installed' pattern
	recipeRevSubexpValues := InstallPkgInstalledRegex.FindStringSubmatch(outputLine)
	if len(recipeRevSubexpValues) > 0 {
		// get regex capturing groups found
		recipeRevSubexpNames := InstallPkgInstalledRegex.SubexpNames()

		pkgIdFound := ""
		// loop over capturing groups
		for _, capGroupName := range recipeRevSubexpNames {
			index := InstallPkgInstalledRegex.SubexpIndex(capGroupName)
			// get capturing group from statement
			if index > -1 && len(strings.TrimSpace(recipeRevSubexpValues[index])) > 0 {

				// extract package ID value
				value := strings.TrimSpace(recipeRevSubexpValues[index])
				if strings.EqualFold(capGroupName, "pkgid") {
					pkgIdFound = value
					break
				}
			}
		}

		// store package ID and recipe revision values in conanPkgs list
		if len(pkgIdFound) > 0 {
			// get package data from dataFound map
			recipeRevFound, exists := (*dataFound)[pkgIdFound]
			if exists && len(recipeRevFound) > 0 {
				// store package data in conanPkgs list
				var pkgFound ConanPkgRef
				pkgFound.load(pkgIdFound + "#" + recipeRevFound)
				(*conanPkgs) = append((*conanPkgs), pkgFound)
			}
		}
	}
}

// Regex used identify 'Cache' statement to get data
// a) Capture group <pkgiinfo> is used to extract package info
// b)
// b) Capture group <reciperev> is used to extract recipe revision
// General Pattern to Match: <pkgName/version@user/channel>#<recipeRev>:<pkgId>#<pkgRev> - Cache
// Example: 7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715#ec3e2a8a4db1f87ce2221aaf4d738db7 - Cache
var InstallPkgCacheDataRegex *regexp.Regexp = regexp.MustCompile(`^(?P<pkgid>[[:print:]]+#[[:print:]]+):[[:print:]]+#[[:print:]]+[[:space:]]+-[[:space:]]+Cache$`)

/*
Verify if line of text has 'Downloaded recipe revision' statement and if
found, extract PkgId and its RecipeRevision from it

@param outputLine text from conan command output
@param conanPkgs list to store installed pkgs
*/
func extractPkgInstalledCacheDataFromLine(outputLine string, conanPkgs *[]ConanPkgRef) {
	if len(outputLine) == 0 {
		return
	}

	// use regex to check output line for 'Cache' pattern
	pkgCacheSubexpValues := InstallPkgCacheDataRegex.FindStringSubmatch(outputLine)
	if len(pkgCacheSubexpValues) > 0 {
		// get regex capturing groups found
		pkgCacheSubexpNames := InstallPkgCacheDataRegex.SubexpNames()

		pkgIdFound := ""
		// loop over capturing groups
		for _, capGroupName := range pkgCacheSubexpNames {
			index := InstallPkgCacheDataRegex.SubexpIndex(capGroupName)
			// get capturing group from statement
			if index > -1 && len(strings.TrimSpace(pkgCacheSubexpValues[index])) > 0 {

				// extract <packageID>#<recipeRevision> value
				value := strings.TrimSpace(pkgCacheSubexpValues[index])
				if strings.EqualFold(capGroupName, "pkgid") {
					pkgIdFound = value

				}
			}
		}

		// store package ID and recipe revision values in a map when found
		if len(pkgIdFound) > 0 {
			pkgExists := false
			// check if pkg was found and already stored in list
			if len((*conanPkgs)) > 0 {
				for _, existingPkgId := range *conanPkgs {
					if strings.EqualFold(pkgIdFound, existingPkgId.getPkgId()) {
						pkgExists = true
						break
					}
				}
			}
			if !pkgExists {
				// store package data in conanPkgs list
				var pkgFound ConanPkgRef
				pkgFound.load(pkgIdFound)
				(*conanPkgs) = append((*conanPkgs), pkgFound)
			}
		}
	}
}

/*
Extract JSON from Install success status

@param cmdOutput output from {conan.exe install} command with
JSON string containing data about installed packages
@return JSON string extracted from cmd output; string with empty
json object if no JSON extracted in cmd output
*/
func extractJsonFromInstallSuccessStatus(cmdOutput string) string {
	json := "{}"
	if len(cmdOutput) > 0 {
		// output ends with this statement before json begins;
		// use statement as delimiter between output status & json
		delimiterMsg := "install finished successfully"

		// find delimiter statement
		delimiterIndex := strings.Index(strings.ToLower(cmdOutput), delimiterMsg)

		if delimiterIndex > -1 {
			// get section with json after delimtier statement from output
			jsonSectionStr := cmdOutput[delimiterIndex+len(delimiterMsg):]
			// find start of json
			jsonStartIndex := strings.Index(jsonSectionStr, "{")
			if jsonStartIndex >= 0 {
				// 3. get substring with JSON data
				json = string(jsonSectionStr[jsonStartIndex:])
			}
		}
	}
	return json
}

var TestInstall_InvalidJsonErr string = ""

/*
Collect installed package data from output of
{conan.exe install} command

@param installStatusJson string with JSON data for installed packages
@return pointer to array of installed package data
*/
func collectInstalledPackageInfoFromJson(installStatusJson string, remotesJsonStr string) *[]InstalledPkgData {
	// convert remote JSON string to remote objects
	var decodedRemotes ConanRemotes
	if len(remotesJsonStr) > 0 {
		decodedRemotes = DecodeRemotesJson([]byte(remotesJsonStr))
	}

	// store data for installed packgages
	installedPkgs := []InstalledPkgData{}

	// basic structure of json {"graphs":{"nodes":{"0":{"pkgKey":"pkgValue"}}}}
	var jsonData map[string](map[string](map[string]interface{}))

	// conver JSON string to JSON objects
	jsonErr := json.Unmarshal([]byte(installStatusJson), &jsonData)

	// handle errors
	if jsonErr != nil {
		fmt.Fprintln(os.Stderr, jsonErr)
		// unit test: capture error for test
		if len(TestInstall_InvalidJsonErr) > 0 {
			TestInstall_InvalidJsonErr = jsonErr.Error()
		}
		return &installedPkgs
	}
	allPythonRequiresSet := make(map[string]string) // using struct{} as the value consumes zero bytes
	// access 'nodes' data
	nodesData := (jsonData["graph"])["nodes"]
	// loop over each node. each node key format is "0", "1",...
	for _, nodeDataValue := range nodesData {
		//process each node
		if nodeDataValue != nil {
			pkgData := nodeDataValue.(map[string]interface{})
			if pkgData != nil {
				// confirm ref has non-empty string value, otherwise
				// it is not an installed package
				pkgRef := pkgData["ref"] // e.g. "doxygen/1.9.4@silabs/stable#2c8aa217fff59d2ceffe7a64c76f62ef"
				if pkgRef != nil && len(pkgRef.(string)) > 0 {
					pkgRefStr := pkgRef.(string)

					idx := slices.IndexFunc(installedPkgs, func(p InstalledPkgData) bool { return p.Ref == pkgRefStr })
					if idx != -1 {
						ConanLog("collectInstalledPackageInfoFromJson %s already exists in installedPkgs array, skipping duplicate\n", pkgRefStr)
						continue
					}

					//pkgLabel := ""
					pkgName := ""
					pkgVersion := ""
					pkgFolder := ""
					pkgType := ""
					//pkgUser := ""
					//pkgChannel := ""
					pkgRemote := ""

					//if pkgData["label"] != nil && len(pkgData["label"].(string)) > 0 {
					//	pkgLabel = pkgData["label"].(string) // e.g."doxygen/1.9.4@silabs/stable"
					//}
					if pkgData["name"] != nil && len(pkgData["name"].(string)) > 0 {
						pkgName = pkgData["name"].(string) // e.g. "doxygen"
					}
					if pkgData["version"] != nil && len(pkgData["version"].(string)) > 0 {
						pkgVersion = pkgData["version"].(string) // e.g. "1.9.4"
					}
					if pkgData["package_folder"] != nil && len(pkgData["package_folder"].(string)) > 0 {
						pkgFolder = pkgData["package_folder"].(string) // e.g. "/path/to/conanHomeDir/p/doxyg61c229d0972eb/p"
					}
					if pkgData["options"] != nil { // e.g. "options":{"compatibleVersion":"2.3.0","subPackage": "False", "release_notes":"<URL>", "packageType":"sdk"}
						pkgOptionsMap := pkgData["options"].(map[string]interface{})
						if len(pkgOptionsMap) > 0 && pkgOptionsMap["packageType"] != nil && len(pkgOptionsMap["packageType"].(string)) > 0 {
							pkgType = pkgOptionsMap["packageType"].(string) // e.g. "sdk", "apack","toolchain","tools"
						}
					}
					if pkgData["remote"] != nil && len(pkgData["remote"].(string)) > 0 {
						pkgRemoteName := pkgData["remote"].(string) //e.g. "conan-silabs-net
						pkgRemote = findRemoteUrlByName(pkgRemoteName, decodedRemotes)
					} else if pkgData["binary_remote"] != nil && len(pkgData["binary_remote"].(string)) > 0 {
						pkgRemoteName := pkgData["binary_remote"].(string) //e.g. "conan-silabs-net
						pkgRemote = findRemoteUrlByName(pkgRemoteName, decodedRemotes)
					}
					if pkgData["python_requires"] != nil {
						// e.g. "python_requires": {"silabs-package-assistant/1.26.4@silabs#abcdef1234":{<props>},...}
						pythonRequiresMap := pkgData["python_requires"].(map[string]interface{})
						if len(pythonRequiresMap) > 0 {
							pythonRequiresRefPath := ""
							for pythonRequiresRef, pythonRequiresNode := range pythonRequiresMap {
								pythonRequiresNodeMap := pythonRequiresNode.(map[string]interface{})
								if len(pythonRequiresNodeMap) > 0 {
									if pythonRequiresNodeMap["path"] != nil && len(pythonRequiresNodeMap["path"].(string)) > 0 {
										pythonRequiresRefPath = pythonRequiresNodeMap["path"].(string)
									}
								}
								// e.g. "silabs-package-assistant/1.26.4@silabs#abcdef1234": "/path/to/conanHomeDir/p/silabs-package-assistant61c229d0972eb/p"
								allPythonRequiresSet[pythonRequiresRef] = pythonRequiresRefPath
							}
						}
					}
					//if pkgData["user"] != nil && len(pkgData["user"].(string)) > 0 {
					//	pkgUser = pkgData["user"].(string) //e.g. "silabs"
					//}
					//if pkgData["channel"] != nil && len(pkgData["channel"].(string)) > 0 {
					//	pkgChannel = pkgData["channel"].(string) // e.g. "stable"
					//}
					//fmt.Printf("=== Installed Package - Label: %s\nName: %s\nVersion: %s\nFolder: %s\nUser: %s\nChannel: %s\n",
					//	pkgLabel, pkgName, pkgVersion, pkgFolder, pkgUser, pkgChannel)
					//store package data in array
					pkgData := InstalledPkgData{Id: pkgName, Version: pkgVersion, Path: pkgFolder, Ref: pkgRefStr, PackageType: pkgType, Remote: pkgRemote}
					installedPkgs = append(installedPkgs, pkgData)
				}
			}
		}
	}

	// PythonRequires packages are child dependency packages of installedPkgs.
	// Include them as installedPkgs with specific PackageType 'python_requires' to
	// distinguish from other installed packages. They are needed when generating
	// conan lockfiles for SLT lockfile generation.
	for pythonRequireRef, pythonRequireRefPath := range allPythonRequiresSet {
		var pkgRef ConanPkgRef
		pkgRef.load(pythonRequireRef)
		pkgData := InstalledPkgData{Id: pkgRef.Name, Version: pkgRef.Version, Path: pythonRequireRefPath, Ref: pythonRequireRef, PackageType: "python_requires", Remote: ""}
		installedPkgs = append(installedPkgs, pkgData)
	}

	sort.Slice(installedPkgs, func(a, b int) bool {
		return installedPkgs[a].Id < installedPkgs[b].Id
	})
	return &installedPkgs
}

/*
Set dependency types for installed packages using Conan package metadata.

@param installedPkgs installed package data to classify
@param buildReqDeps Build requirements package references from Conan output
*/
func setInstalledDependencyTypes(installedPkgs *[]InstalledPkgData, buildReqDeps []ConanPkgRef, testValues *TestInstallCmd) {
	// return when there are no installed packages to classify
	if installedPkgs == nil || len(*installedPkgs) == 0 {
		return
	}

	// classify every installed package by its dependency source
	for pkgIndex := range *installedPkgs {
		installedPkg := &(*installedPkgs)[pkgIndex]

		// insert Python requires type before the recipe revision
		if installedPkg.PackageType == "python_requires" {
			var pkgRef ConanPkgRef
			pkgRef.load(installedPkg.Ref)
			installedPkg.Ref = pkgRef.getPkgIdStr(false, false, false) + "|python_requires#" + pkgRef.RecipeRevision
			testValues.PythonReqDepTypeSet = append(testValues.PythonReqDepTypeSet, installedPkg.Ref)
			ConanLog("Add dependency type 'python_requires' to reference: %s\n", installedPkg.Ref)
			continue
		}

		// skip Build requirements matching when no references were extracted
		if len(buildReqDeps) == 0 {
			continue
		}

		// compare installed package data with each Build requirements reference
		for _, buildReqDep := range buildReqDeps {
			buildReqRef := buildReqDep.getPkgIdStr(false, true, false)
			if installedPkg.Id == buildReqDep.Name &&
				installedPkg.Version == buildReqDep.Version &&
				installedPkg.Ref == buildReqRef {
				// insert Build requires type before the recipe revision
				var pkgRef ConanPkgRef
				pkgRef.load(installedPkg.Ref)
				installedPkg.Ref = pkgRef.getPkgIdStr(false, false, false) + "|build_requires#" + pkgRef.RecipeRevision
				testValues.BuildReqDepTypeSet = append(testValues.BuildReqDepTypeSet, installedPkg.Ref)
				ConanLog("Add dependency type 'build_requires' to reference: %s\n", installedPkg.Ref)
				break
			}
		}
	}
}

// ============= PROGRESS REPORTING =================

// Regex used identify each major state of installation progress.
// Capture group <state> is used to extract state name
// Example: ======== Computing necessary packages ========
var InstallProgressStateRegex *regexp.Regexp = regexp.MustCompile(`^[[:space:]]*======== (?P<state>[[:print:]]+) ========[[:space:]]*$`)

// Regex used identify Downloading state of installation progress.
// Capture group <install> is used to extract Downloading state
// Example: -------- Downloading 2 packages --------
var InstallProgressInstallRegex *regexp.Regexp = regexp.MustCompile(`^[[:space:]]*-------- (?P<install>[[:print:]]+) --------[[:space:]]*$`)

// when variable flag is true indicates pacakges are actively being installed
// Example: ======== Installing packages ========
var InstallProgressInstallActive bool = false

// when variable flag is true indicates pacakges are actively being installed
// Example: ======== Computing necessary packages ========
var InstallProgressComputingActive bool = false

// use array to store package IDs identified in ======== Computing necessary packages ========
// state. on successful install of pkg, remove package ID from array and
// report success status. on install failure/error, use package IDs remaining in array
// to report failure to install status.
var InstallProgressComputingPkgs []string = []string{}

// when variable flag is true indicates installation encountered error/failure
var InstallProgressInstallError bool = false

// Writers used to print progress statements to stdout
var InstallProgressStdoutWriters []io.Writer = []io.Writer{}

// Writers used to print progress statements to stderr
var InstallProgressStderrWriters []io.Writer = []io.Writer{}

/*
Listener/handler for reporting progress of command.

NB: implements function type ConanCmdOutputListener
for type IExecConanCmd interface. See common.go for definitions

@param line output from {conan.exe command <args>}
@return true indicates progress reporting is complete either due to
termination of successful or failed installation; false indicates
progress reporting is active
*/
func InstallProgressStderrListener(line string) bool {

	failureKeyword := "ERROR"
	// confirm statement indicating failed installation of one or more packagess in recipe
	if InstallProgressInstallError || strings.Contains(line, failureKeyword) {
		// check if this is the first time error statment has been encountered
		//if !InstallProgressInstallError {
		// write progress DONE statement to indicate final progress statement
		//	output := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
		//	getProgressStdoutWriter().Write([]byte(output))
		//}
		// set flag indicating installation encountered error/failure
		InstallProgressInstallError = true

		// on install error, report packages not installed with failed status
		reportFailedToInstallPkgStatus()

		// true indicates progress reporting is complete
		return true
	}

	// confirm final statement indicating successful installation of all packages in recipe
	if strings.EqualFold("Install finished successfully", line) {
		// write progress statement to indicate successful installation
		stdOutWrite(fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, line))
		// write progress DONE statement to indicate final progress statement
		//output = fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_DONE)
		//getProgressStdoutWriter().Write([]byte(output))
		// true indicates progress reporting is complete
		return true
	}

	// STATE
	// Output Flow pattern: write progress statements to stdout for each state
	// 1) ======== STATE 1 ========
	// 2) ======== STATE 2 ========
	// 3) ======== STATE 3 ========
	// 4) ======== STATE 4 ========
	// use regex to parse statement
	stateSubexpValues := InstallProgressStateRegex.FindStringSubmatch(line)
	if len(stateSubexpValues) > 0 {
		// toggle variable that indicates packages are actively being installed
		if InstallProgressInstallActive {
			InstallProgressInstallActive = false
		}
		if InstallProgressComputingActive {
			// indicate end of 'Computing necessary packages' state reached
			InstallProgressComputingActive = false

			stdOutWrite(fmt.Sprintf("%sInstalling %d package(s)\n", PROGRESS_PREFIX, len(InstallProgressComputingPkgs)))
		}
		// use regex to parse statement to extract state name
		stateSubexpNames := InstallProgressStateRegex.SubexpNames()
		// iterate over regex capturing groups
		for _, capGroupName := range stateSubexpNames {
			// find capture group with state name
			index := InstallProgressStateRegex.SubexpIndex(capGroupName)
			if index > -1 && len(strings.TrimSpace(stateSubexpValues[index])) > 0 {
				// get extracted state name
				state := strings.TrimSpace(stateSubexpValues[index])
				// write progress statement with state name
				stdOutWrite(fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, state))
				if strings.Contains(strings.ToLower(state), "installing") {
					InstallProgressInstallActive = true
				}
				if strings.Contains(strings.ToLower(state), "computing necessary packages") {
					InstallProgressComputingActive = true
				}
				return false
			}
		}
	}

	// COMPUTING NECESSARY PACKAGES
	// collect pkg IDs for packages to be installed
	if InstallProgressComputingActive && len(line) > 0 {
		index := strings.Index(line, "#")
		if index > -1 {
			pkgIdToInstall := line[:index]
			if len(pkgIdToInstall) > 0 {
				InstallProgressComputingPkgs = append(InstallProgressComputingPkgs, pkgIdToInstall)
			}
		}
	}

	// DOWNLOADING
	// Output Flow pattern: show progress statements for downloading statement in 2)
	// 1) ======== Installing ========
	// 2) -------- Downloading --------
	// 3) <Package install progress>
	// 4)  ======== Finalizing Install ========
	// use regex to parse statement
	installSubexpValues := InstallProgressInstallRegex.FindStringSubmatch(line)
	// confirm regex pattern matches statement
	if len(installSubexpValues) > 0 {
		installSubexpNames := InstallProgressStateRegex.SubexpNames()
		// get regex capturing groups found
		for _, capGroupName := range installSubexpNames {
			index := InstallProgressStateRegex.SubexpIndex(capGroupName)
			// get capturing group for downloading statement
			if index > -1 && len(strings.TrimSpace(installSubexpValues[index])) > 0 {
				// get downloading state and write progress state to stdout
				state := strings.TrimSpace(installSubexpValues[index])
				stdOutWrite(fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, state))
				// set variable flag to true indicating pacakges are actively being installed
				InstallProgressInstallActive = true
				return false
			}
		}
	}

	// Output Flow pattern: show progress statements for each package being installed in 3)
	// 1) ======== Installing ========
	// 2) -------- Downloading --------
	// 3) <Package install progress>
	// 4)  ======== Finalizing Install ========
	// when variable flag is true indicates pacakges are actively being installed
	if InstallProgressInstallActive {
		if len(line) > 0 {
			// write progress statement about current package being installed right now
			stdOutWrite(fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, line))
			// status message for SLT progress
			reportSuccessToInstallPkgStatus(line)
			return false
		}
	}
	return false

}

/*
Used to write command prgoress output to 1+ writers
*/
var ProgressStdoutWriter io.Writer

/*
Provider writer to capture output to stdout

NB: ProgressStdoutWriter is a Multiwriter that contains writers added to
InstallProgressStdoutWriters, which is an array of writers used to capture output
to streams such as os.stdout / application logging / writer for tests
*/
func getProgressStdoutWriter() io.Writer {
	if ProgressStdoutWriter == nil {
		ProgressStdoutWriter = io.MultiWriter(InstallProgressStdoutWriters...)
	}
	return ProgressStdoutWriter
}

/*
Report status of packages that failed to install; status
output is written to stdout with other progress output
*/
func reportFailedToInstallPkgStatus() {
	for _, pkgId := range InstallProgressComputingPkgs {
		atIndex := strings.Index(pkgId, "@")
		if atIndex > -1 {
			pkgId = pkgId[:atIndex]
		}
		stdOutWrite(fmt.Sprintf("%s%s%s%s\n", PROGRESS_PREFIX, PROGRESS_STATUS, PROGRESS_FAIL, pkgId))
	}
}

/*
Report status of packages that installed successfully; status
output is written to stdout with other progress output

@param line line of output from conan command output
*/
func reportSuccessToInstallPkgStatus(line string) {
	completeIndex := strings.Index(line, "Package installed")
	if completeIndex == -1 {
		completeIndex = strings.Index(line, "Already installed!")
	}
	if completeIndex > -1 {
		// write progress statement about current package being installed right now
		pkgId := line[:completeIndex-2]
		pkgNameVersion := pkgId
		atIndex := strings.Index(pkgId, "@")
		if atIndex > -1 {
			pkgNameVersion = pkgId[:atIndex]
		}
		stdOutWrite(fmt.Sprintf("%s%s%s%s\n", PROGRESS_PREFIX, PROGRESS_STATUS, PROGRESS_SUCCESS, pkgNameVersion))
		computingIndex := -1
		for index, id := range InstallProgressComputingPkgs {
			if id == pkgId {
				computingIndex = index
				break
			}
		}
		if computingIndex > -1 {
			// assign last value to index where matching pkgId was stored
			InstallProgressComputingPkgs[computingIndex] =
				InstallProgressComputingPkgs[len(InstallProgressComputingPkgs)-1]
			// remove last value
			InstallProgressComputingPkgs =
				InstallProgressComputingPkgs[:len(InstallProgressComputingPkgs)-1]
		}
	}
}

// ============== HANDLE REMOTES ===============

/*
Parse and decode remote URLs

NB: any URLs that fail to decode will be ignored and a
failure is written to the log file

@param inputURLs string with one or more URLs separated
by '|' characters; URLs with encoded special characters
(e.g. %26 => &) are decoded
@param processedUrls array to store parsed and decoded URLs
*/
func parseAndDecodeRemoteUrls(inputUrls string, processedUrls *[]string, parseAndDecodeErrorMsg *string) {
	// nothing to process
	if len(inputUrls) == 0 {
		return
	}
	// remove quotes if present
	if strings.HasPrefix(inputUrls, "\"") && strings.HasSuffix(inputUrls, "\"") {
		inputUrls = inputUrls[1 : len(inputUrls)-1]
	}
	// parse by delimiter into individual URLs
	unprocessedUrls := strings.Split(inputUrls, "|")

	for _, unprocessedUrl := range unprocessedUrls {
		// unescape any encoded chars such as:
		updatedUrl, processErr := url.QueryUnescape(unprocessedUrl)

		if processErr != nil {
			errorMsg := fmt.Sprintf("%s URL: %v / Error: %v", ERR_MSG_INSTALL_PARSE_DECODE, unprocessedUrl, processErr)

			ConanLogError(errorMsg)
			if len(*parseAndDecodeErrorMsg) > 0 {
				*parseAndDecodeErrorMsg = errorMsg
			}
		} else {
			*processedUrls = append(*processedUrls, updatedUrl)
		}
	}
}

/*
Add temp remotes for URLs from remotes.json using ExecuteRemoteAddCmd()

NB: this should be called before {conan.exe install <args>}, and
removeTempRemotesForInstall() should be called after to remove temp
remotes.
@param processedUrls pointer to array with remote URLs
@param tempRemotes pointer to map to store temp remotes, where key
is temp Remote name and value is URL
*/
func addTempRemotesForInstall(processedUrls *[]string, tempRemotes *[]TempRemoteData, testValues *TestInstallCmd) {
	if len(*processedUrls) == 0 {
		return
	}

	t := time.Now()
	for index, tempRemoteUrl := range *processedUrls {
		// generate temp remote name;
		tempRemoteName := getTempRemoteName(t, index, testValues)

		// execute 'add remote'
		//executeConanAddRemoteCmd(tempRemoteNamePrefix, remoteUrl)
		addTempRemoteMsg := fmt.Sprintf("Adding temporary remote to remotes.json. Name='%s' / URL='%s'\n", tempRemoteName, tempRemoteUrl)
		ConanLog(addTempRemoteMsg)

		if installShowProgress {
			stdOutWrite(fmt.Sprintf("%s%s", PROGRESS_PREFIX, addTempRemoteMsg))
		}

		// execute {conan.exe remote add <tempRemoteName> <tempRemoteUrl>}
		// suppress writing output/errors to os.stdout/os.stderr and capture
		// output/errors from command using strings.Builders
		isSupressOutput := true
		isInitialize := true
		var remoteAddCmdOutputMsg strings.Builder
		var remoteAddCmdErrorMsg strings.Builder
		ExecuteRemoteAddCmd(tempRemoteName, tempRemoteUrl, isInitialize, isSupressOutput,
			&remoteAddCmdOutputMsg, &remoteAddCmdErrorMsg)

		// process output
		if remoteAddCmdErrorMsg.Len() > 0 {
			// show error result of 'remote add' command in progress
			output := fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, remoteAddCmdErrorMsg.String())
			ConanLog(output)
			if installShowProgress {
				getProgressStdoutWriter().Write([]byte(output))
			}
			//TODO handle error: keep going or halt

		} else if remoteAddCmdOutputMsg.Len() > 0 {
			// show non-error result of 'remote add' command in progress
			output := fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, remoteAddCmdOutputMsg.String())
			ConanLog(output)
			if installShowProgress {
				getProgressStdoutWriter().Write([]byte(output))
			}
			// on success, add temp remote to map
			if strings.HasPrefix(strings.ToLower(remoteAddCmdOutputMsg.String()), "success") {
				(*tempRemotes) = append((*tempRemotes), TempRemoteData{Name: tempRemoteName, URL: tempRemoteUrl})
			}
		}
	}
}

/*
Create unique name for temp remote

@param currentTime timestamp used to create unique name;
@param currentRemoteIndex integer representing remote name

@return generated remote name; for unit tests, pre-created remote
names set within TestInstall_TempRemoteNamesArr are returned
using the currentRemoteIndex
*/
func getTempRemoteName(currentTime time.Time, currentRemoteIndex int, testValues *TestInstallCmd) string {
	// use pre-generated names for unit tests; this allows for consistent names for tests
	if CONAN_TESTS_RUNNING &&
		len((*testValues).TempRemoteNamesArr) > 0 &&
		currentRemoteIndex <= len((*testValues).TempRemoteNamesArr)-1 {
		return (*testValues).TempRemoteNamesArr[currentRemoteIndex]
	} else if CONAN_TESTS_RUNNING &&
		len(TestInstall_TempRemoteNamesArr) > 0 &&
		currentRemoteIndex <= len(TestInstall_TempRemoteNamesArr)-1 {
		// TODO update system level tests to use TestInstallCmd object instead of global test vars
		return TestInstall_TempRemoteNamesArr[currentRemoteIndex]
	}

	tempRemoteName := fmt.Sprintf("%s%d%02d%02d%02d%02d%02d", INSTALL_TEMP_REMOTE_NAME_PREFIX,
		currentTime.Year(), currentTime.Month(), currentTime.Day(), currentTime.Hour(), currentTime.Minute(), currentTime.Second()+currentRemoteIndex)

	return tempRemoteName
}

/*
Remove temp remotes for URLs from remotes.json using ExecuteRemoteRemoveCmd()

NB: this should be called AFTER {conan.exe install <args>}
remotes.
@param tempRemotes pointer to array with temp remotes objects, which contain
temp Remote name and  URL
*/
func removeTempRemotesForInstall(tempRemotes *[]TempRemoteData) {
	if len(*tempRemotes) == 0 {
		return
	}

	for _, tempRemote := range *tempRemotes {
		removeTempRemoteMsg := fmt.Sprintf("Remove temporary remote. Name='%s' / URL='%s'\n", tempRemote.Name, tempRemote.URL)
		ConanLog(removeTempRemoteMsg)

		if installShowProgress {
			stdOutWrite(fmt.Sprintf("%s%s", PROGRESS_PREFIX, removeTempRemoteMsg))
		}

		// execute {conan.exe remote remove <tempRemoteName>}
		// suppress writing output/errors to os.stdout/os.stderr and capture
		// output/errors from command using strings.Builders
		isSupressOutput := true
		var remoteRemoveCmdOutputMsg strings.Builder
		var remoteRemoveCmdErrorMsg strings.Builder
		ExecuteRemoteRemoveCmd(tempRemote.Name, tempRemote.URL, isSupressOutput,
			&remoteRemoveCmdOutputMsg, &remoteRemoveCmdErrorMsg)

		// process output
		if remoteRemoveCmdErrorMsg.Len() > 0 {
			// show error result of 'remote add' command in progress
			output := fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, remoteRemoveCmdErrorMsg.String())
			ConanLog(output)
			if installShowProgress {
				getProgressStdoutWriter().Write([]byte(output))
			}
		} else if remoteRemoveCmdOutputMsg.Len() > 0 {
			// show non-error result of 'remote add' command in progress
			output := fmt.Sprintf(PROGRESS_MSG, PROGRESS_PREFIX, remoteRemoveCmdOutputMsg.String())
			ConanLog(output)
			if installShowProgress {
				getProgressStdoutWriter().Write([]byte(output))
			}
			// on success, remove temp remote from map
			//if strings.HasPrefix(strings.ToLower(remoteRemoveCmdOutputMsg.String()), "success") {
			//	if index+1 <= len(*tempRemotes) {
			//		(*tempRemotes) = (*tempRemotes)[index+1:]
			//	}
			//}
		}
	}
}

func clearDownloadCache(conanHomeDirPath, downloadCacheDirName string) error {
	if len(conanHomeDirPath) > 0 && len(downloadCacheDirName) > 0 && IsDirectoryExists(conanHomeDirPath) {
		dirPath := filepath.Join(conanHomeDirPath, downloadCacheDirName)
		if IsDirectoryExists(dirPath) {
			ConanLog("Delete all files and directories within '%s'\n", dirPath)
			rmAllErr := os.RemoveAll(dirPath)
			if rmAllErr != nil {
				return fmt.Errorf("Failure while eleting directory '%s'. Error: %v\n", dirPath, rmAllErr)
			}
		} else {
			return fmt.Errorf("Failed to clear download_cache. Directory does not exist: '%s'", dirPath)
		}
	} else {
		return errors.New("Failed to clear download_cache. Invalid inputs provided.")
	}

	return nil
}

/*
Indicate if download cache should be cleared when
CLEAR_DWNLD_CACHE_VAR_NAME is set to true in config file
CONAN_CFG_GLOBAL_CONF_FILENAME

@return true to clear download cache; false to not
clear download cache
*/
func IsClearDownloadCache() bool {

	configVarName := CLEAR_DWNLD_CACHE_VAR_NAME
	configPrefix := CLEAR_DWNLD_CACHE_VAR_PREFIX
	contents := getConanConfigFileContents(CONAN_CFG_GLOBAL_CONF_FILENAME)
	configVar := extractClearDonwloadCacheVar(contents, configPrefix, configVarName)
	if len(configVar) > 0 {
		value := parseClearDonwloadCacheVar(configVar, configPrefix, configVarName)
		return value
	} else {
		ConanLog("Config '%s' value not found. Downloaded package files will remain in download_cache folder.", configVarName)
	}

	return false
}

var (
	installGetConfigFileReadFunc = os.ReadFile
)

/*
Get contents of config file within CONAN_HOME directory

@param filename filename of file, including relative path if in subdirectory
@return string contents of file; empty string if invalid filename or error
getting file contents
*/
func getConanConfigFileContents(filename string) string {
	if len(filename) > 0 {
		file := filepath.Join(GetConanHomeDir(), filename)
		if IsFileExists(file) {
			fileBytes, fileErr := installGetConfigFileReadFunc(file)
			if fileErr != nil {
				ConanLog("Failed to read config file contents. File: '%s' / Cause: %v\n", file, fileErr)
			} else if len(fileBytes) == 0 {
				ConanLog("Empty config file '%s'\n", file)
			} else {
				return string(fileBytes)
			}

		} else {
			ConanLog("Config file not found. File: %s\n", file)
		}
	}
	return ""
}

/*
Extract string with 'clear download cache' variable from file contents

@configFileContents multiline string that contains variable on its own line
@configPrefix string with prefix of variable
@configVarName string with variable name in variable
@return on success, string with variable; on falilure, empty string due
to no variable or invalid input
*/
func extractClearDonwloadCacheVar(configFileContents string, configPrefix string, configVarName string) string {

	if len(configFileContents) > 0 && len(configPrefix) > 0 && len(configVarName) > 0 {
		scanner := bufio.NewScanner(strings.NewReader(configFileContents))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			if strings.HasPrefix(line, configPrefix) && strings.Contains(line, configVarName) {
				return line
			}
		}
	}
	return ""
}

/*
Parse value for 'clear download cache' variable

@param configVariable string with variable and value
Example: user.silabs.slt:clear_download_cache=true
@configPrefix string with prefix of variable
@configVarName string with variable name in variable
@return boolean version of variable value; true if
value is set to true; false if value is set to false
or failure to parse value
*/
func parseClearDonwloadCacheVar(configVariable string, configPrefix string, configVarName string) bool {
	if len(configVariable) > 0 {
		ConanLog("Parse '%s' value with prefix '%s' from variable '%s'\n", configVarName, configPrefix, configVariable)
		suffix, prefixFound := strings.CutPrefix(configVariable, configPrefix+":")
		suffix = strings.TrimSpace(suffix)
		if prefixFound && len(suffix) > 0 {
			varName, varValueStr, sepFound := strings.Cut(suffix, "=")
			if sepFound && varName == configVarName && len(varValueStr) > 0 {
				value, parseErr := strconv.ParseBool(varValueStr)
				if parseErr == nil {
					return value
				}
				ConanLog("Failed to parse boolean value from variable '%s'. Reason: %v\n", configVariable, parseErr)
			}
		}
	}
	return false
}

func cleanupCancelFiles() {
	//cleanup - remove old *.cancel files which do not correspond to the current PID
	myPid := strconv.Itoa(os.Getpid())
	exePath, err := os.Executable()
	if err != nil {
		ConanLogError("Error getting executable path: %v\n", err)
		fmt.Fprintf(os.Stderr, "Error getting executable path: %v\n", err)
		return
	}
	dir := filepath.Dir(exePath)
	matches, err := filepath.Glob(filepath.Join(dir, "*.cancel"))
	if err != nil {
		ConanLogError("Error getting cancel files in %s: %v\n", dir, err)
		fmt.Fprintf(os.Stderr, "Error getting cancel files in %s: %v\n", dir, err)
		return
	}
	for _, fileName := range matches {
		// Match the base name only. The directory from os.Executable() can
		// contain the PID digits (common under the Go test build cache), and
		// a substring check would also keep files such as 1234.cancel when
		// the current PID is 123.
		if filepath.Base(fileName) != myPid+".cancel" {
			if err := os.Remove(fileName); err != nil && !os.IsNotExist(err) {
				ConanLogError("Error removing old cancel file %s: %v\n", fileName, err)
				fmt.Fprintf(os.Stderr, "Error removing old cancel file %s: %v\n", fileName, err)
			}
		}
	}
}

func stdOutWrite(str string) {
	getProgressStdoutWriter().Write([]byte(str))
}
