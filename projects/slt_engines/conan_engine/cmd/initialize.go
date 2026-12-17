/*******************************************************************************
 * @file
 * @brief Initialization of the Conan environment used by the SLT engine.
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
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"slt/wing/w_go"

	"github.com/spf13/cobra"
)

/*
InitializeCmd represents the command(s) to confirgure the
conan evnironment for executing conan commands
*/
var initializeCmd = &cobra.Command{
	Use:   "initialize",
	Short: "Intialize conan environment for SLT Conan Engine",
	Long: `Initialize conan environment to allow SLT Conan Engine to execute conan commands.
	This will set up conan remotes, profiles, default profile, etc. 
	Use environment variable SLT_CONAN_HOME to set location of Conan home folder; defaults to ` + SLT_CONAN_HOME_DEFAULT_DIR_PATH,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== INITIALIZE COMMAND ==========================")
		return ExecuteInitializeCmd(initializeSource, initializeSilent)
	},
}

// args - input - required
var initializeSource string

// args - output - optional
var initializeSilent bool

func init() {
	rootCmd.AddCommand(initializeCmd)
	// Required - Input
	initializeCmd.Flags().StringVar(&initializeSource, "source", "", "Path or URL to resource (e.g. file, folder, ZIP) with conan configuration settings")

	initializeCmd.Flags().BoolVar(&initializeSilent, "silent", false, "Do not show command output")
}

// Constants
const INITIALIZE_TIMESTAMP_FILE_EXT string = ".timestamp"
const INITIALIZE_SHA256_URL_EXT string = ".sha256"
const INITIALIZE_FILENAME_REMOTES_JSON string = "remotes.json"
const INITIALIZE_REMOTE_STATUS_DELIMITER string = " | "

// Messages
const INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE string = "Success. Add/update conan config file: %s\n"
const INITIALIZE_STATUS_MSG_SUCCESS_ALREADY_EXISTS string = "Success. File already exists. Skipping conan config file: %s\n"
const INITIALIZE_STATUS_MSG_MISSING_SRC_TIMESTAMP string = "Warning! Missing source timestamp file: '%s'. Skipping update for conan config file: '%s'\n"
const INITIALIZE_STATUS_MSG_REMOTE_ALREADY_EXISTS string = "Warning! Remote with URL already exists and was not modified. Values:  Name=%s | URL=%s | Secure=%t | Enabled=%v"
const INITIALIZE_ERR_MSG_FAIL_READ_TIMESTAMP string = "failed to read source config file timestamp."
const INITIALIZE_ERR_MSG_FAIL_CONVERT_TIMESTAMP string = "failed to convert source timestamp to float."
const INITIALIZE_ERR_MSG_NO_CONFIG_ZIP_URL string = "error initializing conan home directory. Failed to download ZIP file with conan config files. URL for ZIP file is empty"
const INITIALIZE_ERR_MSG_ENGINE_PATH_EMPTY string = "conan engine installation path is empty. please re-install conan engine."
const INITIALIZE_ERR_MSG_ZIP_HASH_MISMATCH string = "Error downloading ZIP archive with conan config files. Checksum hash did not match for downloaded ZIP archive."
const INITIALIZE_ERR_MSG_ZIP_EXTRACT_FAIL string = "failed to extract conan config resources from zip."
const INITIALIZE_ERR_MSG_INVALID_TIMESTAMP_PATH string = "path to conan config timestamp file is empty"
const INITIALIZE_ERR_MSG_VERIFY_CHECKSUM_MISTMATCH = "SHA256 checksum for resource file did not match expected checksum.\nExpected checksum: %s\nActual Checksum: %s\nResource File: %s"
const INITIALIZE_ERR_MSG_GET_ENGINE_INSTALL_DIR_FAIL string = "failed to get path to conan engine installation directory to store conan config files."
const INITIALIZE_ERR_MSG_CONAN_HOME_DIR_EMPTY string = "conan home directory cannot be empty string"
const INITIALIZE_ERR_MSG_CONAN_RESOURCES_DIR_EMPTY string = "conan resources directory cannot be empty string"
const INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP string = "ZIP file with conan configuration files is missing."
const INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP_PATH string = "missing conan config files ZIP at %s"

// Default profile detection messages
const ERR_MSG_DETECT_PROFILE_TEMP_DIR_NO_DIR string = "failed to set temp directory to detect profile. cause: no directory provided"
const ERR_MSG_DETECT_PROFILE_TEMP_DIR_MKDIR string = "failed to set temp directory to detect profile. cause: %s"
const ERR_MSG_DETECT_PROFILE_CMD string = "error occurred while detecting default profile os and arch. cause: %s"
const ERR_MSG_DETECT_PROFILE_PARSE string = "failed to detect default profile os and arch from conan cmd 'profile detect' output. cause: %s"
const ERR_MSG_DETECT_PROFILE_UPDATE string = "failed to updated default profile os and arch. cause: %s"
const ERR_MSG_DETECT_PROFILE_NO_OS_ARCH string = "no os & arch values provided to update default profile file"
const ERR_MSG_DETECT_PROFILE_NO_CONAN_HOME string = "no path to CONAN_HOME directory provided"
const ERR_MSG_DETECT_PROFILE_OS_ARCH_NOT_FOUND string = "os & arch not found in output"
const ERR_MSG_DETECT_PROFILE_READ_DEFAULT string = "failed to read default profile file. cause: %s"
const INITIALIZE_STATUS_MSG_DETECT_PROFILE_SUCCESS string = "Success. Default profile file updated with values os=%s and arch=%s"
const INITIALIZE_STATUS_MSG_DETECT_PROFILE_ALREADY_UPDATED string = "Success. Default profile file has been updated already with values os=%s and arch=%s"
const INITIALIZE_STATUS_MSG_DETECT_PROFILE_DELETE_TEMP_FAIL string = "failed to delete temp directory: %s.\n Success. Default profile file updated with values os=%s and arch=%s"
const INITIALIZE_DEFAULT_PROFILE_OS_TEMPLATE string = "{{ detect_api.detect_os() }}"
const INITIALIZE_DEFAULT_PROFILE_ARCH_TEMPLATE string = "{{ detect_api.detect_arch() }}"
const INITIALIZE_LOG_MSG_DETECT_PROFILE_MISSING_OS_ARCH string = "default profile is missing os and arch values"
const INITIALIZE_LOG_MSG_DETECT_PROFILE_HAS_SCRIPT_VALUES string = "default profile has script functions for os and arch values"
const INITIALIZE_DEFAULT_PROFILE_TEMPLATE string = `[settings]
os=<os_value>
arch=<arch_value>`
const INITIALIZE_DEFAULT_PROFILE_OS_PLACEHOLDER string = "<os_value>"
const INITIALIZE_DEFAULT_PROFILE_ARCH_PLACEHOLDER string = "<arch_value>"
const INITIALIZE_DEFAULT_PROFILE_SETTINGS_SECTION string = "[settings]"
const INITIALIZE_DEFAULT_PROFILE_SAVING_PREFIX string = "Saving detected profile to "
const INITIALIZE_DEFAULT_PROFILE_REL_PATH string = "profiles/default"
const INITIALIZE_DETECT_PROFILE_TEMP_SUBDIR string = "temp/detectprofile"

// Unit Tests: global Variables for Tests
var TestInitialize_Output_Status string = ""
var TestInitialize_Download_Err1 string = ""
var TestInitialize_Download_Err2 string = ""
var TestInitialize_Download_Err3 string = ""
var TestInitialize_Download_Err4 string = ""
var TestInitialize_Download_Err5 string = ""
var TestInitialize_ConanHome_SetDir bool = false
var TestInitialize_ConanHome_DirPath string = ""

var TestInitialize_ConanHome_Cfg_URL_Enabled bool = false
var TestInitialize_ConanHome_Cfg_URL string = ""
var TestInitialize_ConanHome_Cfg_URL_Err string = ""
var TestInitialize_ConanHome_Cfg_Download_Zip string = ""
var TestInitialize_ConanHome_Cfg_Download_Zip_Err string = ""
var TestInitialize_ConanHome_Cfg_Download_Zip_Hash string = ""
var TestInitialize_ConanHome_Cfg_Download_Zip_Hash_Err string = ""
var TestInitialize_ConanHome_Dir string = ""
var TestInitialize_ConanHome_Dir_Err string = ""

var TestInitialize_ConanHome_Init_Error_Msg string = ""
var TestInitialize_ConanHome_Init_Status_Msg string = ""

var TestInitialize_ConanEngine_Exe_Path string = ""
var TestInitialize_ConanEngine_Exe_Path_Err string = ""
var TestInitialize_ConanHome_DetectProfile_Map map[string]string = nil
var TestInitialize_ConanHome_DetectProfile_Err string = ""

// Function Pointers - used to override func in unit tests
var (
	initializeGetConanEngineInstallDir = GetConanEngineInstallDir
)

/*
Execute Initialize command to configure settings to execute conan.exe

Output: on successful initialization, conan config resources (e.g.
global.conf, remotes.json, profile files, etc) will saved to conan
home directory and output message to stdout will indicate status;
on failed initialize, error message to stderr indicates cause for error

@param source Path or URL to resource with config settings
@param isSilent false to show cmd output; true to NOT show cmd output
@return error with status on failure during command execution;
nil if no error; status message will be written to stdout/stderr
*/
func ExecuteInitializeCmd(cfgSource string, isSilent bool) error {

	ConanLog("Start Conan Home Directory Initialization.\nSource: %s\nSilent: %v\n", cfgSource, isSilent)

	// retrieve resources and extract archive resources if necessary
	conanCfgResourcesDir, configDirError := RetrieveConfigResources(cfgSource)
	if configDirError != nil {
		defer os.RemoveAll(conanCfgResourcesDir)

		ConanLogError("Failure!" + INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP + "Cause: " + configDirError.Error())
		// failed to install conan config files using default ZIP in conan_engine installation dir,
		// provide error msg with instructions to re-install conan_engine to get default ZIP
		if cfgSource == "" {
			return fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED, INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP)
		}

		return configDirError
	}

	// get conan home directory
	conanHomeDir := GetConanHomeDir()
	ConanLog("Initialize Conan Home Directory at %s\n", conanHomeDir)
	// tests - inject conan home dir for tests
	if TestInitialize_ConanHome_SetDir {
		conanHomeDir = TestInitialize_ConanHome_DirPath
	}
	// collect errors messages
	var errorBldr strings.Builder

	// collect install status msgs
	var installStatusBldr strings.Builder

	// FIRST, install conan config resources into conan home directory
	installStatus, installStatusErr := InstallConanConfigResources(conanHomeDir, conanCfgResourcesDir)

	// report install error
	if installStatusErr != nil {
		installStatusErrMsg := GetErrorFromOutput(installStatus)
		if installStatusErrMsg != nil && len(installStatusErrMsg.Error()) > 0 {
			errorBldr.WriteString(installStatusErrMsg.Error())
		} else {
			errorBldr.WriteString(installStatusErr.Error())
		}
	} else {
		installStatusBldr.WriteString(installStatus)
	}

	// write status to stdout and env var for tests
	if len(TestInitialize_Output_Status) > 0 {
		TestInitialize_Output_Status = installStatusBldr.String()
	}
	ConanLog("Initialize Conan Home Directory. Status: \n%s\n", installStatusBldr.String())

	// show output when isSilent==false
	if !isSilent {
		fmt.Println(installStatusBldr.String())
	}

	// determine type of source
	cfgSourceLc := strings.ToLower(cfgSource)
	isZip := strings.HasSuffix(cfgSourceLc, ".zip")
	isUrl := strings.HasPrefix(cfgSourceLc, "http")

	// clean up - remove copies of config resources that were
	// downloaded or extracted from ZIP archives
	if isUrl || isZip {
		removeAllErr := os.RemoveAll(conanCfgResourcesDir)
		//check for error during clean up
		if removeAllErr != nil {
			if errorBldr.Len() > 0 {
				errorBldr.WriteString("\n")
			}
			errorBldr.WriteString(removeAllErr.Error())
		}
	}

	// report errors to caller
	if errorBldr.Len() > 0 {
		ConanLogError("Initialize Conan Home Directory. Errors status: %s\n", errorBldr.String())
		return errors.New(errorBldr.String())
	}

	return nil
}

/*
Retrieve any resource (e.g. ZIP, files, etc) from the provided source
and prepare them (e.g. extract ZIP) for configuring conan home.

@param cfgSource Path or URL to resource (e.g. file, folder, ZIP)
with conan configuration settings
@return pair of output and error; on success, status output
and nil for error; on failure, empty string for output and error
with cause for failure
*/
func RetrieveConfigResources(cfgSource string) (string, error) {

	if len(cfgSource) == 0 {
		// use default ZIP stored in conan_engine installation directory
		var sourceConfigFilesDirErr error
		cfgSource, sourceConfigFilesDirErr = GetConanHomeConfigSource()
		if sourceConfigFilesDirErr != nil {
			errMsg := fmt.Sprintf(INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP+" Source: %v / Error: %v", cfgSource, sourceConfigFilesDirErr)
			return "", errors.New(errMsg)
		}
	}

	// determine source input type, e.g. URL, directory, ZIP, etc
	// NOTE: only ZIP is supported; no algorithm for TAR
	cfgSourceLc := strings.ToLower(cfgSource)
	isZip := strings.HasSuffix(cfgSourceLc, ".zip")
	isUrl := strings.HasPrefix(cfgSourceLc, "http")
	isDir, _ := IsDirectory(cfgSource)

	// for regular file, e.g. remotes.json, return it as-is
	if !isUrl && !isZip && !isDir {
		return cfgSource, nil
	}

	// for directory, e.g. dir with config resources, return as-is
	if !isUrl && !isZip && isDir {
		return cfgSource, nil
	}

	// for ZIP archive, set path to archive
	// and directory for extracted contents
	source := ""
	sourceArtifactsDir := ""

	// set source as local ZIP file
	if !isUrl && isZip && !isDir {
		source = cfgSource
		// store extracted artifacts from ZIP to a temp directory, so
		// when deleting temp dir with artifacts, the ZIP is not deleted
		var sourceArtifactsDirErr error
		sourceArtifactsDir, sourceArtifactsDirErr = os.MkdirTemp("", "sltConanCfgResrc*")
		if sourceArtifactsDirErr != nil {
			fmt.Fprint(os.Stderr, sourceArtifactsDirErr)
		}
	}

	//download config resource (e.g. ZIP, file, etc) form server
	if isUrl {
		installDir, installDirErr := GetConanEngineInstallDir()
		if installDirErr != nil {
			return "", installDirErr
		}
		// download ZIP with config files to directory where conan engine executable is stored
		downloadErr := DownloadConfigZipFileWithVerification(installDir, cfgSource, cfgSource+INITIALIZE_SHA256_URL_EXT)
		if downloadErr != nil {
			return "", downloadErr
		}
		// on success, create expected path to ZIP
		source = filepath.Join(installDir, CONAN_CFG_ZIP_FILENAME)

		if isZip {
			// store extracted artifacts from ZIP to same temp directory as ZIP,
			// so when deleting temp dir with artifacts, the ZIP is also deleted
			sourceArtifactsDir = filepath.Dir(source)
		} else {
			// for regular files, e.g. remotes.json, use them as-is
			sourceArtifactsDir = source
		}
	}

	//extract contents from zip to temp dir
	if isZip {
		unzipErr := w_go.Unzip(source, sourceArtifactsDir)
		if unzipErr != nil {
			os.RemoveAll(sourceArtifactsDir)
			return "", unzipErr
		}
	}
	// delete downloaded ZIP so it is not copied to conan home dir
	// do not delete local ZIP; let user delete it
	if isUrl && isZip {
		rmSourceErr := os.Remove(source)
		if rmSourceErr != nil {
			fmt.Fprintln(os.Stderr, rmSourceErr)
		}
	}

	ConanLog("Conan Home config files retrieved. Location: %v\n", sourceArtifactsDir)

	return sourceArtifactsDir, nil
}

// =========== INITIALIZE  METHODS ============

/*
Intialize conan home directory with config files
*/
func InitializeConanHomeDir() {
	if !IsConanHomeInitialized() {
		// get source with config resources
		configSource, configSourceErr := GetConanHomeConfigSource()

		// handle case where no source with config resources was found
		if configSourceErr != nil {
			// testing - set error for tests to validate
			if len(TestInitialize_ConanHome_Init_Error_Msg) > 0 {
				TestInitialize_ConanHome_Init_Error_Msg = configSourceErr.Error()
				return
			} else {
				// print error to stderr stream and terminate
				fmt.Fprintln(os.Stderr, configSourceErr)
				CloseLogger()
				os.Exit(1)
			}
		}
		// execute initialize command
		isSilent := true
		ExecuteInitializeCmd(configSource, isSilent)
		// testing - set env var for tests to confirm behavior
		if len(TestInitialize_ConanHome_Init_Status_Msg) > 0 {
			TestInitialize_ConanHome_Init_Status_Msg = CONAN_HOME_INIT_STATUS_MSG
		}
	} else {
		// conan home already initialized; ensure default profile os/arch are set
		conanHomeDir := GetConanHomeDir()
		profileStatus := SetDefaultProfile(conanHomeDir)
		if len(profileStatus) > 0 {
			ConanLog("InitializeConanHomeDir: %s\n", profileStatus)
		}
	}
	ConanLog("Conan home directory initialized\n")
}

/*
Indicate if conan home directory is configured correctly
with required configuration files.

@return true if all required configuration files exist;
false if at least one configuration file does not exist
*/
func IsConanHomeInitialized() bool {
	// set path in env var CONAN_HOME, which will be used
	// by underlying conan executable to execute conan commands
	SetConanHomeEnvVar()
	conanHomeDir := os.Getenv(ENV_VAR_CONAN_HOME)

	// handle case when conan home dir cannot be determined
	if len(conanHomeDir) == 0 {
		// report error accessing conan home dir
		err := fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
			ERR_MSG_CONAN_HOME_NO_PATH)
		// testing - set error for tests to validate

		if len(TestInitialize_ConanHome_Init_Error_Msg) > 0 {
			TestInitialize_ConanHome_Init_Error_Msg = err.Error()
			return false
		} else {
			// print error to stderr stream and terminate
			fmt.Fprintln(os.Stderr, err)
			CloseLogger()
			os.Exit(1)
		}
	}

	// get required conan home config files
	isIncludeTimestampFiles := true
	conanHomeConfigFilesToFind := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// get directory with source conan config files
	sourceConfigFilesDir, sourceConfigFilesDirErr := GetConanHomeConfigSource()
	if sourceConfigFilesDirErr != nil {
		ConanLogError("Failed to verify CONAN_HOME directory is initialized. Error: \n%v\n",
			sourceConfigFilesDirErr)
		// print error to stderr stream and terminate
		fmt.Fprintln(os.Stderr, sourceConfigFilesDirErr)
		CloseLogger()
		os.Exit(1)
	}

	// verify target config files exist
	isInitialized := true
	for _, targetConfigFile := range conanHomeConfigFilesToFind {

		// A. confirm that ALL required config files exist in target directory
		if !IsFileExists(targetConfigFile) {
			isInitialized = false
			break
		} else {
			// B. compare source & target timestamps to determine if target file needs to be updated
			if strings.HasSuffix(targetConfigFile, INITIALIZE_TIMESTAMP_FILE_EXT) {
				relPath, relPathErr := filepath.Rel(conanHomeDir, targetConfigFile)
				if relPathErr != nil {
					isInitialized = false
					break
				}
				// compare timestamps
				sourceConfigFile := filepath.Join(sourceConfigFilesDir, relPath)
				if IsUpdateConfigFileRequired(sourceConfigFile, targetConfigFile) {
					isInitialized = false
					break
				}
			}
		}
	}

	return isInitialized
}

var (
	IsConanHomeInitGetConanHomeDirFunc = GetConanHomeDir
)

/*
Simple check to determine if conan home directory exists and is initialized
with required conan config files. NB: This is less expensive than IsConanHomeInitialized()
because it does not verify the timestamps of the config files and check for source config files.

@return true if conan home directory exists and is initialized with required conan config files;
false if conan home directory is not set, conan home directory does not exist,
or conan home directory is not fully initialized with required conan config files
*/
func IsConanHomeInitializedWithRequiredFiles() bool {
	conanHomeDir := IsConanHomeInitGetConanHomeDirFunc()

	// confirm conan home directory is set
	if len(conanHomeDir) == 0 {
		ConanLogError("Conan home directory path is empty. Initialization required\n")
		return false
	}

	// confirm conan home directory exists
	if !IsDirectoryExists(conanHomeDir) {
		ConanLogError("Conan home directory does not exist. Initialization required\n")
		return false
	}

	// confirm all required conan home config files exist
	isIncludeTimestampFiles := false
	conanHomeConfigFilesToFind := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)
	isInitialized := true
	for _, targetConfigFile := range conanHomeConfigFilesToFind {
		if !IsFileExists(targetConfigFile) {
			ConanLogError("Conan home directory is not initialized. Required config file missing: %s\n", targetConfigFile)
			isInitialized = false
			break
		}
	}

	ConanLog("Conan home directory initialized: %t\n", isInitialized)
	return isInitialized
}

// ================ CONAN HOME METHODS ===============

/*
Set CONAN_HOME env var for execution of conan
commands. Env var is set to value returned by
GetConanHomeDir().
*/
func SetConanHomeEnvVar() {
	// set path in env var CONAN_HOME, which will be used
	// by underlying conan executable to execute conan commands
	os.Setenv(ENV_VAR_CONAN_HOME, GetConanHomeDir())
}

/*
Provide path to Conan Home directory

@return if SLT_CONAN_HOME is set, return its value.
Otherwise, return {UserHomeDir}/.silabs/slt/installs/conan if available.
Return empty string if previous settings fail.
*/
func GetConanHomeDir() string {

	// provide value of env var SLT_CONAN_HOME if it is set to non-empty value
	sltConanHomeEnvVar, isSetsltConanHomeEnvVar := os.LookupEnv(ENV_VAR_SLT_CONAN_HOME)

	// tests - inject conan home dir for tests
	if TestInitialize_ConanHome_SetDir {
		isSetsltConanHomeEnvVar = true
		sltConanHomeEnvVar = TestInitialize_ConanHome_DirPath
	}

	if isSetsltConanHomeEnvVar && len(sltConanHomeEnvVar) > 0 {
		if !IsDirectoryExists(sltConanHomeEnvVar) {
			err := os.MkdirAll(sltConanHomeEnvVar, os.ModePerm)
			if errors.Is(err, nil) {
				return sltConanHomeEnvVar
			}
		} else {
			return sltConanHomeEnvVar
		}
	}

	// when user sets non-default SLT installation diretory and SLT_CONAN_HOME is not set,
	// derive CONAN_HOME path based on path to conan_engine.exe in SLT installation directory
	engineInstallDir, engineInstallDirErr := initializeGetConanEngineInstallDir()
	if errors.Is(engineInstallDirErr, nil) && len(engineInstallDir) > 0 {
		// navigate to ../../installs/conan
		sltInstallDir := filepath.Dir(filepath.Dir(engineInstallDir))
		conanHomeDir := filepath.Join(sltInstallDir, "installs", "conan")
		if IsDirectoryExists(conanHomeDir) {
			// when SLT installed conan_engine.exe, it should have also initialized
			// CONAN_HOME dir by default, so don't check for initialization here
			return PrependWinUNCPrefix(conanHomeDir)
		}
	}

	// provide {UserHomeDir}/.silabs/slt/installs/conan
	homeDir, homeDirErr := GetUserHomeDir()
	if errors.Is(homeDirErr, nil) && len(homeDir) > 0 {

		sltHomeDirPath := filepath.Join(homeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH)
		if !IsDirectoryExists(sltHomeDirPath) {
			err := os.MkdirAll(sltHomeDirPath, os.ModePerm)
			if errors.Is(err, nil) {
				return sltHomeDirPath
			}
		} else {
			return sltHomeDirPath
		}
	}

	return ""
}

/*
Get user home directory

@returns pair of string and error; on success,
string is path to user home directory and error
is nil; on failure, path is empty string and
error indicates cause for failure
*/
func GetUserHomeDir() (string, error) {

	// unit test simulate error getting home dir
	if len(TestInitialize_ConanHome_Dir_Err) > 0 {
		return "", errors.New(TestInitialize_ConanHome_Dir_Err)
	}

	// testing - provide path to directory used for tests
	if len(TestInitialize_ConanHome_Dir) > 0 {
		return TestInitialize_ConanHome_Dir, nil
	}

	// on windows, add UNC \\?\ prefix to paths, so that SDK files with
	// long paths (> 260 chars) can be installed without errors
	if IsWindowsOS() && IsUseUNC() {
		dir, dirErr := os.UserHomeDir()
		return UNC_PATH_PREFIX + dir, dirErr
	}

	return os.UserHomeDir()
}

// ================== CONAN CONFIG METHODS =================

/*
Provide paths to required conan config resources

@param configDir root directory where config resources are stored
@param isIncludeTimestampFiles on true, include timestamp files paths; on false, do not include timestamp file paths
@return array of paths; never null
*/
func GetConanConfigResourcesPaths(configDir string, isIncludeTimestampFiles bool) []string {
	// profiles/
	profilesDir := filepath.Join(configDir, "profiles")

	// extensions/commands
	commandsDir := filepath.Join(configDir, "extensions", "commands")

	// extensions/commands
	generatorsDir := filepath.Join(configDir, "extensions", "generators")
	if isIncludeTimestampFiles {

		return []string{
			filepath.Clean(filepath.Join(commandsDir, "cmd_slt.py")),
			filepath.Clean(filepath.Join(commandsDir, "cmd_slt.py"+INITIALIZE_TIMESTAMP_FILE_EXT)),
			filepath.Clean(filepath.Join(generatorsDir, "slconf.py")),
			filepath.Clean(filepath.Join(generatorsDir, "slconf.py"+INITIALIZE_TIMESTAMP_FILE_EXT)),
			filepath.Clean(filepath.Join(configDir, "global.conf")),
			filepath.Clean(filepath.Join(configDir, "global.conf"+INITIALIZE_TIMESTAMP_FILE_EXT)),
			filepath.Clean(filepath.Join(profilesDir, "default")),
			filepath.Clean(filepath.Join(profilesDir, "default"+INITIALIZE_TIMESTAMP_FILE_EXT)),
			//filepath.Clean(filepath.Join(profilesDir, "gcc-arm")),
			//filepath.Clean(filepath.Join(profilesDir, "gcc-arm"+INITIALIZE_TIMESTAMP_FILE_EXT)),
			filepath.Clean(filepath.Join(configDir, "remotes.json")),
			filepath.Clean(filepath.Join(configDir, "remotes.json"+INITIALIZE_TIMESTAMP_FILE_EXT)),
			filepath.Clean(filepath.Join(configDir, "settings.yml")),
			filepath.Clean(filepath.Join(configDir, "settings.yml"+INITIALIZE_TIMESTAMP_FILE_EXT)),
		}
	} else {
		return []string{
			filepath.Clean(filepath.Join(commandsDir, "cmd_slt.py")),
			filepath.Clean(filepath.Join(generatorsDir, "slconf.py")),
			filepath.Clean(filepath.Join(configDir, "global.conf")),
			filepath.Clean(filepath.Join(profilesDir, "default")),
			//filepath.Clean(filepath.Join(profilesDir, "gcc-arm")),
			filepath.Clean(filepath.Join(configDir, "remotes.json")),
			filepath.Clean(filepath.Join(configDir, "settings.yml")),
		}
	}
}

/*
Provide path or URL to file with conan config resources for
configuring conan home directory.

@return pair with string and error; on success, string with
path or URL to file and error is nil; on failure, empty string
and error with cause for failure
*/
func GetConanHomeConfigSource() (string, error) {

	// use path to dir with config files set in env var, e.g. unit tests, developer environment
	cfgRscEnvVar, cfgRscEnvVarExists := os.LookupEnv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)
	if cfgRscEnvVarExists && len(cfgRscEnvVar) > 0 {
		return cfgRscEnvVar, nil
	}
	// initialize needed variables
	conanEngineInstallDir := ""

	// get path to conan engine executable install
	var conanEngineInstallDirErr error
	conanEngineInstallDir, conanEngineInstallDirErr = GetConanEngineInstallDir()
	if conanEngineInstallDirErr != nil {
		return "", conanEngineInstallDirErr
	}

	// within conan engine installation, there should be ZIP file
	// with resources to configure conan home directory. if they exist,
	// return path to one of the files
	if len(conanEngineInstallDir) > 0 {
		var sourceConfigDir string
		var setupErr error
		sourceConfigDir, setupErr = SetUpSourceConanConfigFiles(conanEngineInstallDir)
		// report error while setting up source config files
		if setupErr != nil {
			return "", setupErr
		}

		// provide path to dir with source config files
		return sourceConfigDir, nil
	}

	// report failure to find any config resources
	errMsg := fmt.Sprintf(ERR_MSG_NO_CONFIG_RESOURCES_FOUND, conanEngineInstallDir)
	return "", fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED, errMsg)
}

/*
Install conan config resources provided into conan home
directory

@param conanHomeDir conan home directory to install conan
config resources (e.g. profile files, remotes.json, etc)
@param configResourcesDir directory with conan config resources
@return pair of output and error; on success, status output
and nil for error; on failure, empty string for output and error
with cause for failure
*/
func InstallConanConfigResources(conanHomeDir string, configResourcesDir string) (string, error) {
	// validate input
	if len(conanHomeDir) == 0 {
		return "", errors.New(INITIALIZE_ERR_MSG_CONAN_HOME_DIR_EMPTY)
	}
	if len(configResourcesDir) == 0 {
		return "", errors.New(INITIALIZE_ERR_MSG_CONAN_RESOURCES_DIR_EMPTY)
	}
	// capture status output
	var statusOutput strings.Builder
	if len(configResourcesDir) > 0 {
		// visitor function to process each conan config file or dir within the {configResourcesDir}
		visitorFunc := func(sourcePath string, sourcePathInfo fs.DirEntry, err error) error {
			//* Config File Add/Update When:
			// A) {conanHomeDir}/file Missing
			// B) {conanHomeDir}/file Missing Timestamp
			// C) {configResourcesDir}/file Newer Timestamp or {conanHomeDir}/file Older Timestamp
			//* No Config File Update When:
			// D) {configResourcesDir}/file Missing Timestamp
			// E) {configResourcesDir}/file & {conanHomeDir}/file Timestamp Match
			// F) {configResourcesDir}/file Older Timestamp [e.g. Developer set {conanHomeDir}/file Newer Timestamp to test new config settings]

			// IGNORE: skip configResourcesDir path and timestamp files
			if strings.EqualFold(configResourcesDir, sourcePath) ||
				strings.HasSuffix(sourcePath, INITIALIZE_TIMESTAMP_FILE_EXT) {
				return nil
			}

			// SOURCE: get relative path to config {resource} with respect to {configResourcesDir}/{resource}
			sourcePathTimestamp := sourcePath + INITIALIZE_TIMESTAMP_FILE_EXT
			isSourcePathTimestampExists := IsFileExists(sourcePathTimestamp)
			sourceRelPath, sourceRelErr := filepath.Rel(configResourcesDir, sourcePath)
			if sourceRelErr != nil {
				return sourceRelErr
			}

			// TARGET: create path {conanHomeDir}/{resource}
			targetFullPath := filepath.Join(conanHomeDir, sourceRelPath)
			targetTimestamp := sourceRelPath + INITIALIZE_TIMESTAMP_FILE_EXT
			targetFullPathTimestamp := filepath.Join(conanHomeDir, targetTimestamp)
			isTargetExists := IsFileExists(targetFullPath)
			isTargetTimestampExists := IsFileExists(targetFullPathTimestamp)

			// determine if config resource exists in conan home directory already
			//_, fileInfoErr := os.Stat(targetFullPath)
			//isTargetFullPathNotExist := fileInfoErr != nil && errors.Is(fileInfoErr, os.ErrNotExist)
			// identify remotes.json file, which is handled in special way
			isRemotesJson := strings.EqualFold(sourceRelPath, INITIALIZE_FILENAME_REMOTES_JSON)
			isAddRemotesJson := !isTargetExists && isRemotesJson

			// confirm C) or E) or F)
			isSourceNewerTimestamp := isSourcePathTimestampExists && isTargetTimestampExists &&
				IsUpdateConfigFileRequired(sourcePathTimestamp, targetFullPathTimestamp)
			// when (A, B, C) is true, update resource
			isUpdateTarget := !isTargetExists || !isTargetTimestampExists || isSourceNewerTimestamp

			if sourcePathInfo.IsDir() {
				//create {conanHomeDir}/{directory}
				if !IsDirectoryExists(targetFullPath) {
					mkdirErr := os.Mkdir(targetFullPath, os.ModePerm)
					if mkdirErr != nil {
						return mkdirErr
					}
				}
			} else if !isSourcePathTimestampExists && isTargetExists {
				// D) when source timestamp is missing and target file exists, skip it
				msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_MISSING_SRC_TIMESTAMP, sourcePathTimestamp, targetFullPath)
				statusOutput.WriteString(msg)
				//statusOutput.WriteString(INITIALIZE_STATUS_MSG_MISSING_SRC_TIMESTAMP)
				//statusOutput.WriteString(sourceRelPath)
				//statusOutput.WriteString("\n")

			} else if (isUpdateTarget && !isRemotesJson) || isAddRemotesJson {
				//copy {configResourcesDir}/file to {conanHomeDir}/file
				copyConanConfigFile(sourcePath, targetFullPath, &statusOutput)

				//copy {configResourcesDir}/file.timestamp to {conanHomeDir}/file.timestamp
				copyConanConfigFile(sourcePathTimestamp, targetFullPathTimestamp, &statusOutput)

			} else if isUpdateTarget && isRemotesJson {
				// merge remotes.json files. this will read and parse its JSON contents to
				// obtain remotes. Then it will try to add remotes using {conan.exe remote add}
				// command, if remotes does not exist already
				updateRemotesJsonError := updateExistingRemotesJson(sourcePath, targetFullPath, &statusOutput)
				if updateRemotesJsonError != nil {
					// report non-critical error and continue
					fmt.Fprintln(os.Stderr, updateRemotesJsonError.Error())
					statusOutput.WriteString(updateRemotesJsonError.Error())
				}
				copyConanConfigFile(sourcePathTimestamp, targetFullPathTimestamp, &statusOutput)
			} else {
				// for config files (excluding remotes.json) that do NOT need to be
				// updated, inform user file has been skipped
				if isDir, isDirErr := IsDirectory(sourcePath); !isDir && errors.Is(isDirErr, nil) {
					msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ALREADY_EXISTS, targetFullPath)
					statusOutput.WriteString(msg)
					//statusOutput.WriteString(targetFullPath)
					//statusOutput.WriteString("\n")
				}
			}

			return nil
		}
		// SINGLE FILE: determine if path is for single file, not a directory
		if isDir, isDirErr := IsDirectory(configResourcesDir); !isDir && errors.Is(isDirErr, nil) {
			//for single file, set up variables for visitorFunc()
			pathToFile := configResourcesDir
			configResourcesDir = filepath.Dir(configResourcesDir)
			// process single file
			visitorFunc(pathToFile, nil, nil)
		} else {
			// DIRECTORY OF FILES
			// visit and process each file & directory within {configResourcesDir}
			filepath.WalkDir(configResourcesDir, visitorFunc)
		}
	}

	// detect and update default profile os and arch values
	profileStatus := SetDefaultProfile(conanHomeDir)
	if len(profileStatus) > 0 {
		statusOutput.WriteString(profileStatus)
	}

	// provide output to caller
	return statusOutput.String(), nil
}

/*
Provide path to directory with conan_engine executable

@return pair of path and error. on success, path to directory with executable
or default path {UserHomeDir}/{SLT_CONAN_ENGINE_DEFAULT_INSTALL_PATH} when
executable is not found and nil for error. on failure, empty string for path
and error with reason for failure
*/
func GetConanEngineInstallDir() (string, error) {
	conanEngineInstallDir := ""

	// get path to conan engine executable
	conanEngineExePath, conanEngineExePathErr := os.Executable()

	// tests - inject path for conan engine exe path
	if len(TestInitialize_ConanEngine_Exe_Path) > 0 {
		conanEngineExePath = TestInitialize_ConanEngine_Exe_Path
		conanEngineExePathErr = nil
	}

	// tests - inject error for conan engine exe path
	if len(TestInitialize_ConanEngine_Exe_Path_Err) > 0 {
		conanEngineExePath = ""
		conanEngineExePathErr = errors.New(TestInitialize_ConanEngine_Exe_Path_Err)
	}

	if conanEngineExePathErr != nil {
		// report error to caller
		return "", fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
			conanEngineExePathErr)
	}

	// get path to directory of conan engine installation
	if errors.Is(conanEngineExePathErr, nil) && len(conanEngineExePath) > 0 &&
		strings.HasPrefix(filepath.Base(conanEngineExePath), "conan_engine") {
		conanEngineInstallDir = filepath.Dir(conanEngineExePath)
	}

	if len(conanEngineInstallDir) == 0 {
		// fallback: use default conan engine installation directory
		userHomeDir, userHomeDirErr := GetUserHomeDir()

		if userHomeDirErr != nil {
			errMsg := INITIALIZE_ERR_MSG_GET_ENGINE_INSTALL_DIR_FAIL
			errMsg = errMsg + fmt.Sprintf(" Error: %v\n", userHomeDirErr)

			fmt.Fprint(os.Stderr, errMsg)

			ConanLogError(errMsg)

			return "", errors.New(errMsg)
		} else {
			// create default dir path
			conanEngineInstallDir = filepath.Join(userHomeDir, SLT_CONAN_ENGINE_DEFAULT_INSTALL_PATH)
			if !IsDirectoryExists(conanEngineInstallDir) {
				mkDirErr := os.MkdirAll(conanEngineInstallDir, os.ModePerm)
				if mkDirErr != nil {
					fmt.Fprint(os.Stderr, mkDirErr)
					ConanLogError("failed to set up path to conan engine installation directory to store conan config files. Error: %v\n", mkDirErr)
					// set to empty string to trigger error and notify user of issue
					conanEngineInstallDir = ""
				}
			}
		}
	}

	return conanEngineInstallDir, nil
}

/*
Indicate if 2 required resources exist in conan engine installation directory

@param conanEngineInstallDir path to directory with conan engine installation
@return true when both ZIP and dir with config files exist; false otherwise
*/
func IsSourceConanConfigFilesSetUp(conanEngineInstallDir string) bool {
	if len(conanEngineInstallDir) > 0 {
		//check for ZIP with config files
		conanConfigZipPath := filepath.Join(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME)
		isZipFileExists := IsFileExists(conanConfigZipPath)
		if !isZipFileExists {
			return false
		}

		// Check for dir with config files extracted from local ZIP
		configResourcesDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
		if !IsDirectoryExists(configResourcesDir) {
			return false
		}

		hasAllRequiredFiles := true
		isIncludeTimestampFiles := true

		// check for required config files
		for _, requiredCfgFile := range GetConanConfigResourcesPaths(configResourcesDir, isIncludeTimestampFiles) {
			if !IsFileExists(requiredCfgFile) {
				hasAllRequiredFiles = false
				break
			} else {
				// MCUDT-38668 redeploy source config files when timestamp is invalid
				if strings.HasSuffix(requiredCfgFile, INITIALIZE_TIMESTAMP_FILE_EXT) &&
					IsSourceTimestampInvalid(requiredCfgFile) {
					hasAllRequiredFiles = false
					break
				}
			}

		}

		return isZipFileExists && hasAllRequiredFiles
	}

	return false
}

/*
Indicate if source config timestamp is older than engine timestamp.

@param requiredCfgFilePath path to conan config file; specific timestamp
files are validated
@return on true, source timestamp is older than engine timestamp or error
occurred during validation; on false, source timestamp is equal to or newer
than engine timestamp or file is not timestamp file.
*/
func IsSourceTimestampInvalid(requiredCfgFilePath string) bool {
	// validate input
	if len(requiredCfgFilePath) == 0 {
		ConanLog("cannot validate source tmestamp. empty file path provided")
		return false //skip
	}
	if isDir, dirErr := IsDirectory(requiredCfgFilePath); dirErr != nil || isDir {
		ConanLog("cannot validate source tmestamp. directory path provided. Path: '%s' / Error: %v\n", requiredCfgFilePath, dirErr)
		return false //skip
	}

	// get engine timestamp set within engine executable in variable 'conanConfigFilesTimestamp'
	// when building executable: go build -ldflags "-X slt/slt_engines/conan_engine/cmd.conanConfigFilesTimestamp=20260207161407000000336"
	engineTimestamp, engineTimestampErr := convertTimestampStrToNum(conanConfigFilesTimestamp)
	if engineTimestampErr != nil {
		ConanLog(engineTimestampErr.Error() + "\n")
		return true // on error, indicate invalid
	}

	// timestamp files to use to validate timestamp
	globalConfFilename := "global.conf" + INITIALIZE_TIMESTAMP_FILE_EXT
	defaultFilename := "default" + INITIALIZE_TIMESTAMP_FILE_EXT
	remotesFilename := "remotes.json" + INITIALIZE_TIMESTAMP_FILE_EXT
	settingsFilename := "settings.yml" + INITIALIZE_TIMESTAMP_FILE_EXT

	// identify source file and get source timestamp
	sourceFilename := filepath.Base(requiredCfgFilePath)
	var sourceTimestamp float64
	var sourceTimestampErr error
	if sourceFilename == globalConfFilename ||
		sourceFilename == defaultFilename ||
		sourceFilename == remotesFilename ||
		sourceFilename == settingsFilename {
		sourceTimestamp, sourceTimestampErr = getConfigFileTimestampValue(requiredCfgFilePath)
		if sourceTimestampErr != nil {
			ConanLog(sourceTimestampErr.Error() + "\n")
			return true // on error, indicate invalid
		}

	} else {
		// no file match
		return false
	}

	// source cfg files are old. clear dir and extract from ZIP again
	return engineTimestamp > sourceTimestamp
}

/*
Provide path to directory with conan config files

@param conanEngineInstallDir directory for storing source conan config files
@return pair of path and error. on success, return path to source directory and
nil for error; on failure, empty string for source directory and error for cause
of failure
*/
func SetUpSourceConanConfigFiles(conanEngineInstallDir string) (string, error) {

	// within conan engine installation dir, there should be 1 resources:
	// 1) ZIP file with conan config files to configure conan home directory.
	// 2) source directory with conan config files extracted from ZIP file
	if len(conanEngineInstallDir) > 0 {

		// create path to dir with source config files
		configResourcesDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)

		// assume source is set up when conan engine install dir has:
		// 1) config file ZIP
		// 2) dir with source config files extracted from ZIP
		if IsSourceConanConfigFilesSetUp(conanEngineInstallDir) {
			return configResourcesDir, nil
		}

		// create dir for source config files
		if !IsDirectoryExists(configResourcesDir) {
			mkCfgRsrcDirErr := os.MkdirAll(configResourcesDir, os.ModePerm)
			if mkCfgRsrcDirErr != nil {
				fmt.Fprint(os.Stderr, mkCfgRsrcDirErr)
				ConanLogError("failed to get path to conan engine installation directory to store conan config files. Error: %v\n", mkCfgRsrcDirErr)

				return "", fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
					mkCfgRsrcDirErr)
			}
		} else {

			ConanLog("delete directory with existing conan config files. Path: %v\n", configResourcesDir)
			// delete existing dir with source config files to update files
			deleteExistingFilesErr := os.RemoveAll(configResourcesDir)
			if deleteExistingFilesErr != nil {
				errMsg := fmt.Sprintf("failed to delete directory with existing conan config files. Error: %v\n", deleteExistingFilesErr)
				ConanLog(errMsg)
				return "", errors.New(errMsg)
			}
		}

		// get path to local ZIP with config resources
		conanConfigZipPath := filepath.Join(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME)

		if !IsFileExists(conanConfigZipPath) {
			errMsg := fmt.Sprintf(INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP_PATH, conanConfigZipPath)
			ConanLogError(errMsg + "\n")
			return "", fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED, errMsg)
			// download file using URL
			/*	downloadConfigZipErr := DownloadConfigZipFileWithVerification(
					conanEngineInstallDir, zipUrl, zipHashUrl)

				if downloadConfigZipErr != nil {
					return "", downloadConfigZipErr
				}*/
		}

		// validate path to local ZIP
		if IsFileExists(conanConfigZipPath) {
			// extract zip to local config dir
			unzipErr := w_go.Unzip(conanConfigZipPath, configResourcesDir)
			if unzipErr != nil {
				return "", fmt.Errorf(INITIALIZE_ERR_MSG_ZIP_EXTRACT_FAIL+" Reason: %w\n", unzipErr)
			}
			return configResourcesDir, nil
		}

	}
	// report failure to find any config resources
	errMsg := fmt.Sprintf(ERR_MSG_NO_CONFIG_RESOURCES_FOUND, conanEngineInstallDir)
	return "", fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED, errMsg)
}

/*
Indicate if source timestamp is newer than target timestamp

@param sourceTimestampPath path to source timestamp file
@param targetTimestampPath path to target timestamp file
@return true if source > target or error occurred getting
timestamp values; false if source <= target
*/
func IsUpdateConfigFileRequired(sourceTimestampPath, targetTimestampPath string) bool {
	if IsFileExists(sourceTimestampPath) && IsFileExists(targetTimestampPath) {

		// convert timestamp string to float
		sourceTimestamp, sourceTimestampErr := getConfigFileTimestampValue(sourceTimestampPath)
		if sourceTimestampErr != nil {
			ConanLogError(sourceTimestampErr.Error() + "\n")

			return true
		}
		targetTimestamp, targetTimestampErr := getConfigFileTimestampValue(targetTimestampPath)
		if targetTimestampErr != nil {
			ConanLogError(targetTimestampErr.Error() + "\n")

			return true
		}

		// compare timestamps to determine if update is required
		isUpdate := sourceTimestamp > targetTimestamp
		ConanLog("Update config file timestamp status. Update File: %t / SourceTimestamp: %f / TargetTimestamp: %f\nTimestamp File: %s\n",
			isUpdate, sourceTimestamp, targetTimestamp, sourceTimestampPath)

		return isUpdate

	}

	// indicate file update by default
	return true
}

/*
Get timestamp value from .timestamp file

@param timestampFilePath path to file with timestamp for config file
@return pair of float & error. on success, timestamp value and nil for
error; on failure, -1 and error with cause of failure
*/
func getConfigFileTimestampValue(timestampFilePath string) (float64, error) {
	if len(timestampFilePath) == 0 {
		return -1, errors.New(INITIALIZE_ERR_MSG_INVALID_TIMESTAMP_PATH)
	}

	// read timestamp string from file
	timestampBytes, tmstmpErr := os.ReadFile(timestampFilePath)
	if tmstmpErr != nil {
		errMsg := INITIALIZE_ERR_MSG_FAIL_READ_TIMESTAMP
		errMsg = errMsg + fmt.Sprintf(" File: %s / Error: %v",
			timestampFilePath, tmstmpErr)
		return -1.0, errors.New(errMsg)
	}

	// convert timestamp string to float
	timestampStr := strings.TrimSpace(string(timestampBytes))
	timestamp, convertTimestampErr := convertTimestampStrToNum(timestampStr)

	return timestamp, convertTimestampErr
}

/*
Convert string with timestamp to numeric value

@param timestampStr string with timestamp
@return on success, numeric timestamp value and nil for error; on failure
-1.0 and error with cause for failure
*/
func convertTimestampStrToNum(timestampStr string) (float64, error) {
	timestamp, convertTimestampErr := strconv.ParseFloat(timestampStr, 64)
	if convertTimestampErr != nil {
		errMsg := INITIALIZE_ERR_MSG_FAIL_CONVERT_TIMESTAMP
		errMsg = errMsg + fmt.Sprintf(" Timestamp String: %s / Error: %v", timestampStr, convertTimestampErr)
		return -1.0, errors.New(errMsg)
	}

	return timestamp, nil
}

/*
Download ZIP with conan config files plus ZIP's SHA256 hash, then verify
checksum hashes match

@param conanEngineInstallDir dir path to store ZIP file and ZIP hash file
@param url URL to ZIP file
@param hashUrl URL to ZIP hash file
@return on success, return nil for error; on failure, error with reason
*/
func DownloadConfigZipFileWithVerification(conanEngineInstallDir string,
	url string, hashUrl string) error {
	if len(conanEngineInstallDir) == 0 {
		return errors.New(INITIALIZE_ERR_MSG_ENGINE_PATH_EMPTY)
	}

	if len(url) > 0 && len(hashUrl) > 0 {
		// get URL as string
		url := strings.TrimSpace(url)

		// download ZIP to conan engine install dir using
		downloadZipPath := ""
		var downloadZipErr error
		zipHashPath := ""
		var zipHashDownloadErr error

		downloadZipPath, downloadZipErr = DownloadFileFromServer(url, conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME)

		// report error downloading file
		if downloadZipErr != nil {
			return fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
				downloadZipErr)
		}
		// download ZIP checksum hash
		zipFilenameHash := CONAN_CFG_ZIP_FILENAME + INITIALIZE_SHA256_URL_EXT
		zipHashPath, zipHashDownloadErr = DownloadFileFromServer(hashUrl, conanEngineInstallDir, zipFilenameHash)

		// report error downloading file
		if zipHashDownloadErr != nil {
			return fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
				zipHashDownloadErr)
		}

		// verify resource's checksum hashes matches the one from its companion hash file
		checksumStatus, checksumErr := verifyResourceChecksum(downloadZipPath, zipHashPath)

		// verify that checksum matches for downloaded file and downloaded file hash
		if checksumErr != nil {
			return checksumErr
		} else if !checksumStatus {
			// get checksum hash from downloaded hash file
			serverHashBytes, serverHashErr := os.ReadFile(zipHashPath)
			serverHash := string(serverHashBytes)
			if serverHashErr != nil {
				serverHash = "Error reading hash from resource checksum hash file"
			}
			// delete checksum hash file from server
			if removeResourceHashErr := os.Remove(zipHashPath); removeResourceHashErr != nil {
				fmt.Fprintln(os.Stderr, removeResourceHashErr)
			}
			// create error message with details
			errMsg := INITIALIZE_ERR_MSG_ZIP_HASH_MISMATCH
			errMsg = errMsg + fmt.Sprintf("\nResource Path: %s\nResource Hash From Server:%s\n",
				downloadZipPath, serverHash)

			return errors.New(errMsg)
		}

		// delete checksum hash file
		if removeResourceHashErr := os.Remove(zipHashPath); removeResourceHashErr != nil {
			fmt.Fprintln(os.Stderr, removeResourceHashErr)
		}

		return nil
	} else {
		return errors.New(INITIALIZE_ERR_MSG_NO_CONFIG_ZIP_URL)
	}
}

/*
Download resources from server

@param aUrl URL to resource to download
@return pair of path and error; on success, path to downloaded
resource and nil for error; on failure, empty string for path
and error giving reason for failure

func DownloadConfigZipFile(aUrl string) (string, error) {
	resource := ""
	var downloadErr error

	tempDir, tempDirErr := os.MkdirTemp("", "sltConanCfgDwnld*")

	// testing - inject error for unit test
	if len(TestInitialize_Download_Err1) > 0 {
		tempDirErr = errors.New(TestInitialize_Download_Err1)
		os.RemoveAll(tempDir)
	}

	if tempDirErr != nil {
		return "", tempDirErr
	}

	//download archive
	destFilename := "" // use filename in URL
	resource, downloadErr = DownloadFileFromServer(aUrl, tempDir, destFilename)

	// testing - inject error for unit test
	if len(TestInitialize_Download_Err2) > 0 {
		downloadErr = errors.New(TestInitialize_Download_Err2)
		os.RemoveAll(tempDir)
	}

	if downloadErr != nil {
		os.RemoveAll(tempDir)
		return "", downloadErr
	}

	//download resource sha256
	resourceUrl := aUrl + INITIALIZE_SHA256_URL_EXT
	resourceHash, downloadErr := DownloadFileFromServer(resourceUrl, tempDir, destFilename)

	// testing - inject error for unit test
	if len(TestInitialize_Download_Err3) > 0 {
		downloadErr = errors.New(TestInitialize_Download_Err3)
		os.RemoveAll(tempDir)
	}

	if downloadErr != nil {
		return "", downloadErr
	}

	// verify resource's checksum hashes matches the one from its companion hash file
	checksumStatus, checksumErr := verifyResourceChecksum(resource, resourceHash)

	// testing - inject error for unit test
	if len(TestInitialize_Download_Err4) > 0 {
		checksumErr = errors.New(TestInitialize_Download_Err4)
		os.RemoveAll(tempDir)
	}
	// confirm no error while calculating checksum for downloaded file
	if checksumErr != nil {
		return "", checksumErr
	}

	// testing - inject error for unit test
	if len(TestInitialize_Download_Err5) > 0 {
		checksumStatus = false
		checksumErr = nil
		os.RemoveAll(tempDir)
	}

	// verify that checksum matches for downloaded file and downloaded file hash
	if !checksumStatus && errors.Is(checksumErr, nil) {
		// get checksum hash from downloaded hash file
		serverHashBytes, serverHashErr := os.ReadFile(resourceHash)
		serverHash := string(serverHashBytes)
		if serverHashErr != nil {
			serverHash = "Error reading hash from resource checksum hash file"
		}
		// delete checksum hash file from server
		if removeResourceHashErr := os.Remove(resourceHash); removeResourceHashErr != nil {
			fmt.Fprintln(os.Stderr, removeResourceHashErr)
		}
		// create error message with details
		errMsgTmplt := "Checksum hash did not match for downloaded resource.\nResource Path: %s\nResource Hash From Server:%s\n"
		errMsg := fmt.Sprintf(errMsgTmplt, resource, serverHash)
		return "", errors.New(errMsg)
	}

	// delete checksum hash file from server
	if removeResourceHashErr := os.Remove(resourceHash); removeResourceHashErr != nil {
		fmt.Fprintln(os.Stderr, removeResourceHashErr)
	}

	// provide path to downloaded resource with no error
	return resource, nil
}*/

/*
Verify checksum of downloaded resource and its companion checksum
hash (also downloaded from server) match

NB: currently SHA256 is the checksum hash used for verification

@param pathToResource path to resource that needs to be verified
@param pathToResourceHash path to file with checksum hash to verify
resource
@return pair of boolean and error; on successful match of checksum
hash, true boolean and nil for error; on failed match of checksum
or other failure, false boolean and error with reason for failure
*/
func verifyResourceChecksum(pathToResource string, pathToResourceHash string) (bool, error) {
	// read checksum hash from checksum file
	sha256Bytes, sha256ReadErr := os.ReadFile(pathToResourceHash)
	if sha256ReadErr != nil {
		return false, sha256ReadErr
	}
	// read contents from resource file
	sourceBytes, sourceReadErr := os.ReadFile(pathToResource)
	if sourceReadErr != nil {
		return false, sourceReadErr
	}

	// use golang library to calculate checksum has for resource
	archiveSha256 := sha256.Sum256(sourceBytes)

	// convert checksum hashes to lowercase strings for comparison
	localArchiveSha256 := strings.ToLower(fmt.Sprintf("%x", archiveSha256))
	serverArchiveSha256 := strings.ToLower(strings.TrimSpace(string(sha256Bytes)))

	// verify match of checksum hashes
	if !strings.EqualFold(localArchiveSha256, serverArchiveSha256) {
		errMsg := fmt.Sprintf(INITIALIZE_ERR_MSG_VERIFY_CHECKSUM_MISTMATCH, serverArchiveSha256, localArchiveSha256, pathToResource)
		return false, errors.New(errMsg)
	}

	// indicate successful match of checksum hashes
	return true, nil
}

/*
Copy conan config file from source directory to destination directory
and log status of copy

@param sourceFile path to file in source directory
@param destFile path to file in destination directory, which may or
may not exist
@param statusOutput string builder to log status of copy operation
@return error if copy operation fails for any reason; nil if copy
operation is successful
*/
func copyConanConfigFile(sourceFile string, destFile string, statusOutput *strings.Builder) error {
	// read contents from source config file
	srcBytes, srcErr := os.ReadFile(sourceFile)
	if srcErr != nil {
		return srcErr
	}
	// create destination config file handle
	destFileHandle, destFileErr := os.Create(destFile)

	if destFileErr != nil {
		return destFileErr
	}
	// write contents to destination config file
	destFileHandle.Write(srcBytes)

	// close handle to destination config file
	destFileHandleErr := destFileHandle.Close()

	if destFileHandleErr != nil {
		fmt.Fprintln(os.Stderr, destFileHandleErr)
	}

	// add status of copy operation to string builder
	msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, destFile)
	statusOutput.WriteString(msg)
	//statusOutput.WriteString(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE)
	//statusOutput.WriteString(destFile)
	//statusOutput.WriteString("\n")

	return nil
}

/*
Update Conan remotes by using {conan.exe remote add} command to add
remotes from source remotes.json file

NB: this is used when conan home directory has an existing remotes.json
file, so as to avoid destroying existing remotes set by user

@param sourceJsonFile path to source remotes.json, which contains
remotes to be added
@param statusOutput strinb builder to add status of remote added or not
@return error if {conan.exe remote add} command fails or another failure
occurs (e.g. problem reading source remotes.json); nil if no failure
*/
func updateExistingRemotesJson(sourceJsonFile string, targetJsonFile string,
	statusOutput *strings.Builder) error {

	//read content from source remotes.json file
	sourceJsonData, readRemotesErr := os.ReadFile(sourceJsonFile)
	if readRemotesErr != nil {
		return readRemotesErr
	}

	//convert source JSON string to JSON objects
	sourceConanRemotes := DecodeRemotesJson(sourceJsonData)

	//read content from target remotes.json file
	targetJsonData, readRemotesErr := os.ReadFile(targetJsonFile)
	if readRemotesErr != nil {
		return readRemotesErr
	}

	//convert target JSON string to JSON objects
	targetConanRemotes := DecodeRemotesJson(targetJsonData)

	if len(sourceConanRemotes.Remotes) > 0 {
		//process each 'remote' entry from JSON objects
		for _, aSourceRemote := range sourceConanRemotes.Remotes {

			// find corresponding target remote
			var aTargetRemote ConanRemote
			updateIt := false
			skipIt := false
			for _, aTargetRemote = range targetConanRemotes.Remotes {
				// check if 'enabled' property is set true (either nil or explicitly set to true)
				targetRemoteEnabled := aTargetRemote.Enabled == nil || (aTargetRemote.Enabled != nil && *aTargetRemote.Enabled)
				sourceRemoteEnabled := aSourceRemote.Enabled == nil || (aSourceRemote.Enabled != nil && *aSourceRemote.Enabled)
				skipDisabled := (aTargetRemote.Disabled == nil && aSourceRemote.Disabled == nil) ||
					(aTargetRemote.Disabled != nil && aSourceRemote.Disabled != nil && *aTargetRemote.Disabled == *aSourceRemote.Disabled)
				updateDisabled := (aTargetRemote.Disabled == nil && aSourceRemote.Disabled != nil) ||
					(aTargetRemote.Disabled != nil && aSourceRemote.Disabled == nil) ||
					(aTargetRemote.Disabled != nil && aSourceRemote.Disabled != nil && *aTargetRemote.Disabled != *aSourceRemote.Disabled)

				// 1) skip remote with no changes
				skipIt = aTargetRemote.Name == aSourceRemote.Name &&
					aTargetRemote.Url == aSourceRemote.Url &&
					aTargetRemote.Verify_ssl == aSourceRemote.Verify_ssl &&
					targetRemoteEnabled == sourceRemoteEnabled &&
					skipDisabled
				// 2) update remote when URL, verify_ssl or enabled status has changed
				updateIt = aTargetRemote.Name == aSourceRemote.Name &&
					((aTargetRemote.Url != aSourceRemote.Url) ||
						(aTargetRemote.Verify_ssl != aSourceRemote.Verify_ssl) ||
						targetRemoteEnabled != sourceRemoteEnabled ||
						updateDisabled)

				if skipIt || updateIt {
					break
				}
				// 3) add remote when existing remote name not found
			}
			var remoteStatus string

			if skipIt {
				ConanLog("Remote: SKIP existing remote with same URL and disable status in target.\nTarget Values: %v\nSource Values: %v\n", aTargetRemote, aSourceRemote)
				enabled := aTargetRemote.Enabled == nil || (aTargetRemote.Enabled != nil && *aTargetRemote.Enabled)
				remoteStatus = fmt.Sprintf(INITIALIZE_STATUS_MSG_REMOTE_ALREADY_EXISTS,
					aTargetRemote.Name, aTargetRemote.Url, aTargetRemote.Verify_ssl, enabled)
			} else if updateIt {
				ConanLog("Remote: UPDATE existing remote in target.\nOld Values: %v\nNew Values: %v\n", aTargetRemote, aSourceRemote)
				//update remote if it already exists
				remoteStatus = updateConanRemote(aSourceRemote)
			} else {
				ConanLog("Remote: ADD new remote in target: %v\n", aSourceRemote)
				// add remote if it does not exist already
				remoteStatus = addConanRemote(aSourceRemote)
			}
			if len(remoteStatus) > 0 {
				//store status
				statusOutput.WriteString(remoteStatus)
				statusOutput.WriteString("\n")
			}
		}
	}
	return nil
}

/*
Add conan remote to conan environment using {conan.exe remote add}
command

@param aRemote  object with remote data
@return status of adding remote
*/
func addConanRemote(sourceRemote ConanRemote) string {
	// execute conan command to add remote
	var addStatusMsg strings.Builder
	var addStatusErr strings.Builder
	isSuppressOutput := true
	isInitialize := false
	ExecuteRemoteAddCmd(sourceRemote.Name, sourceRemote.Url, isInitialize, isSuppressOutput,
		&addStatusMsg, &addStatusErr)

	if addStatusErr.Len() > 0 {
		ConanLogError("Remote: ADD new remote - updateStatus: %v\n", addStatusErr)
		return addStatusErr.String()
	}

	// when status does not indicate success in adding remote and provide caller with status
	if addStatusMsg.Len() > 0 && !(strings.Contains(addStatusMsg.String(), "Success") && strings.Contains(addStatusMsg.String(), "added")) {
		ConanLog("Remote: ADD new remote - missing keyword success or added - addStatus: %s. Return now\n", addStatusMsg.String())
		return addStatusMsg.String()
	}

	// after successfully updating remote, execute to set enable/disable state
	ableStatusMsg := ""
	if sourceRemote.Disabled != nil && *sourceRemote.Disabled {
		ConanLog("Remote: ADD new remote - disable remote: %v\n", sourceRemote)
		ableStatusMsg = executeConanDisableRemoteCmd(sourceRemote)
	} else {
		ConanLog("Remote: ADD new remote - enable remote: %v\n", sourceRemote)
		ableStatusMsg = executeConanEnableRemoteCmd(sourceRemote)
	}

	//provide caller with status of disabled remote that was added
	finalStatus := addStatusMsg.String() + INITIALIZE_REMOTE_STATUS_DELIMITER + ableStatusMsg
	ConanLog("Remote: ADD new remote - final status: %v\n", finalStatus)
	return finalStatus
}

/*
Add conan remote to conan environment using {conan.exe remote update <args>}
command

@param aRemote  object with remote data
@return status of updating remote
*/
func updateConanRemote(sourceRemote ConanRemote) string {
	// execute conan command to add remote
	var testRemoteUpdate TestRemoteUpdate
	var updateStatusMsg strings.Builder
	var updateStatusErr strings.Builder
	isSuppressOutput := true
	isInitialize := false
	ExecuteRemoteUpdateCmd(sourceRemote.Name, sourceRemote.Url, sourceRemote.Verify_ssl,
		!sourceRemote.Verify_ssl, isInitialize, isSuppressOutput,
		&updateStatusMsg, &updateStatusErr, &testRemoteUpdate)

	if updateStatusErr.Len() > 0 {
		ConanLogError("Remote: UPDATE existing remote - updateStatus: %v\n", updateStatusErr)
		return updateStatusErr.String()
	}

	// when status does not indicate success in adding remote and provide caller with status
	if updateStatusMsg.Len() > 0 && !(strings.Contains(updateStatusMsg.String(), "Success") && strings.Contains(updateStatusMsg.String(), "updated")) {
		ConanLog("Remote: UPDATE existing remote- missing keyword success or updated - updateStatus: %s. Return now\n", updateStatusMsg.String())
		return updateStatusMsg.String()
	}

	// after successfully updating remote, execute to set enable/disable state
	ableStatusMsg := ""
	if sourceRemote.Enabled != nil && !*sourceRemote.Enabled {
		ConanLog("Remote: UPDATE existing remote - disable remote: %v\n", sourceRemote)
		ableStatusMsg = executeConanDisableRemoteCmd(sourceRemote)
	} else {
		ConanLog("Remote: UPDATE existing remote - enable remote: %v\n", sourceRemote)
		ableStatusMsg = executeConanEnableRemoteCmd(sourceRemote)
	}

	//provide caller with full status
	finalStatus := updateStatusMsg.String() + INITIALIZE_REMOTE_STATUS_DELIMITER + ableStatusMsg
	ConanLog("Remote: UPDATE existing remote - final status: %v\n", finalStatus)
	return finalStatus
}

/*
Execute {conan.exe remote add} command

@param aRemote object with remote data
@return status of adding remote or not

func executeConanAddRemoteCmd(aRemote ConanRemote) string {
	// update remoteAddCmd fields
	RemoteAddName = aRemote.Name
	RemoteAddUrl = aRemote.Url
	if !aRemote.Verify_ssl {
		RemoteAddInsecure = true
	}

	// build command
	var cmdArgs []string
	extraArgs := []string{}
	BuildConanRemoteAddCmd(&cmdArgs, extraArgs)

	// execute command
	addRemoteStatus, addRemoteStatusErr := ExecuteConanCmd(&cmdArgs)

	// reset remoteAddCmd fields
	RemoteAddName = ""
	RemoteAddUrl = ""
	RemoteAddInsecure = false

	// verify if cmd error/status output indictes remote already exists
	isExists := addRemoteStatusErr != nil && strings.Contains(strings.ToLower(addRemoteStatusErr.Error()), "already exist")
	isExists = isExists || strings.Contains(strings.ToLower(addRemoteStatus), "already exist")

	if isExists {
		// provide status indicating remote already exists
		return fmt.Sprintf("Success. Remote '%s' already exists in remotes and was not modified.", aRemote.Name)
	} else if addRemoteStatusErr != nil {
		// provide status with cmd error occurred adding remote
		return addRemoteStatusErr.Error()
	} else if strings.Contains(strings.ToLower(addRemoteStatus), "error") {
		// provide status with error in cmd output
		return addRemoteStatus
	}

	// indicate success adding remote as new remote
	return fmt.Sprintf("Success. Remote '%s' was added", aRemote.Name)
}*/

/*
Execute {conan.exe remote disable} command. Called after remote is
added successfully as new remote in addConanRemote()

@param aRemote object with remote data
@return status of disabling remote or not
*/
func executeConanDisableRemoteCmd(aRemote ConanRemote) string {
	// execute conan command
	testRemoteDisable := CreateDefaultTestRemoteDisable()
	isSupressOutput := true
	isInitialize := false
	var outputForOtherCmd strings.Builder
	var errorForOtherCmd strings.Builder
	ExecuteRemoteDisableCmd(aRemote.Name, isInitialize, isSupressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteDisable)

	// verify if cmd error/status output indictes cannot be found or is disabled already
	expectedErrMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_DOES_NOT_EXIST_TMPL, aRemote.Name)
	isDisable := outputForOtherCmd.Len() > 0 && strings.EqualFold(outputForOtherCmd.String(), expectedErrMsg)
	isDisable = isDisable || errorForOtherCmd.Len() > 0 && strings.EqualFold(errorForOtherCmd.String(), expectedErrMsg)
	isDisable = isDisable || strings.Contains(strings.ToLower(outputForOtherCmd.String()), REMOTE_DISABLE_MSG_DOES_NOT_EXIST)

	if isDisable {
		// provide status indicating remote may or may not be disabled based on output status
		return REMOTE_ENABLE_TRUE
	}

	expectedSuccessMsg := fmt.Sprintf(REMOTE_DISABLE_MSG_SUCCESS_DISABLE_TMPL, aRemote.Name)
	if strings.EqualFold(outputForOtherCmd.String(), expectedSuccessMsg) {
		// provide status indicating remote was successfully disabled based on output status
		return REMOTE_ENABLE_FALSE
	}

	// at this point, the remote's disable state is unknown
	return ""
}

/*
Execute {conan.exe remote disable} command. Called after remote is
added successfully as new remote in addConanRemote()

@param aRemote object with remote data
@return status of disabling remote or not
*/
func executeConanEnableRemoteCmd(aRemote ConanRemote) string {
	// execute conan command
	testRemoteEnable := CreateDefaultTestRemoteEnable()
	isSupressOutput := true
	isInitialize := false
	var outputForOtherCmd strings.Builder
	var errorForOtherCmd strings.Builder
	ExecuteRemoteEnableCmd(aRemote.Name, isInitialize, isSupressOutput,
		&outputForOtherCmd, &errorForOtherCmd, testRemoteEnable)

	// verify if cmd error/status output indictes cannot be found or is disabled already
	expectedErrMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_DOES_NOT_EXIST_TMPL, aRemote.Name)
	isDisable := errorForOtherCmd.Len() > 0 && strings.EqualFold(errorForOtherCmd.String(), expectedErrMsg)
	isDisable = isDisable || strings.Contains(strings.ToLower(outputForOtherCmd.String()), REMOTE_ENABLE_MSG_DOES_NOT_EXIST)

	if isDisable {
		// provide status indicating remote may or may not be disabled based on output status
		return REMOTE_ENABLE_FALSE
	}

	expectedSuccessMsg := fmt.Sprintf(REMOTE_ENABLE_MSG_SUCCESS_ENABLE_TMPL, aRemote.Name)
	if strings.EqualFold(outputForOtherCmd.String(), expectedSuccessMsg) {
		// provide status indicating remote was successfully disabled based on output status
		return REMOTE_ENABLE_TRUE
	}

	// at this point, the remote's disable state is unknown
	return ""
}

// ================== DEFAULT PROFILE METHODS =================

/*
GetTempProfileDirPath creates the isolated Conan home directory used for
conan profile detect.

@param conanHomeDir base Conan home directory path
@return pair of temp directory path and error; on success, full path to
temp/detectprofile and nil for error; on failure, empty string and error
with cause for failure
*/
func GetTempProfileDirPath(conanHomeDir string) (string, error) {
	ConanLog("GetTempProfileDirPath: start. conanHomeDir=%s\n", conanHomeDir)

	// resolve base directory from input or test fallback
	baseDir := conanHomeDir
	if len(baseDir) == 0 {
		if CONAN_TESTS_RUNNING && len(TestInitialize_ConanHome_DirPath) > 0 {
			baseDir = TestInitialize_ConanHome_DirPath
			ConanLog("GetTempProfileDirPath: using test fallback dir %s\n", baseDir)
		} else {
			errMsg := ERR_MSG_DETECT_PROFILE_TEMP_DIR_NO_DIR
			ConanLogError("GetTempProfileDirPath: %s\n", errMsg)
			return "", errors.New(errMsg)
		}
	}

	// build temp profile detect path and create directory
	tempProfileDir := filepath.Join(baseDir, INITIALIZE_DETECT_PROFILE_TEMP_SUBDIR)
	mkdirErr := os.MkdirAll(tempProfileDir, os.ModePerm)
	if mkdirErr != nil {
		errMsg := fmt.Sprintf(ERR_MSG_DETECT_PROFILE_TEMP_DIR_MKDIR, mkdirErr.Error())
		ConanLogError("GetTempProfileDirPath: %s\n", errMsg)
		return "", errors.New(errMsg)
	}

	ConanLog("GetTempProfileDirPath: success. tempProfileDir=%s\n", tempProfileDir)
	return tempProfileDir, nil
}

/*
ReadDefaultProfileOsArchValues reads os and arch values from the existing
default profile file to determine whether profile detection is needed.

@param conanHomeDir path to Conan home directory
@return pair of map and error; on success, map contains found os/arch keys
and nil for error; on failure, nil map and error when file cannot be read
*/
func ReadDefaultProfileOsArchValues(conanHomeDir string) (map[string]string, error) {
	ConanLog("ReadDefaultProfileOsArchValues: start. conanHomeDir=%s\n", conanHomeDir)

	// build path to default profile file
	defaultProfilePath := filepath.Join(conanHomeDir, INITIALIZE_DEFAULT_PROFILE_REL_PATH)

	// read default profile file contents
	fileBytes, readErr := os.ReadFile(defaultProfilePath)
	if readErr != nil {
		errMsg := fmt.Errorf(ERR_MSG_DETECT_PROFILE_READ_DEFAULT, readErr)
		ConanLogError("ReadDefaultProfileOsArchValues: %s\n", errMsg.Error())
		return nil, errMsg
	}

	// parse os and arch lines from file content
	values := map[string]string{}
	for _, line := range strings.Split(string(fileBytes), "\n") {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "os=") {
			values["os"] = strings.TrimSpace(strings.TrimPrefix(trimmedLine, "os="))
		} else if strings.HasPrefix(trimmedLine, "arch=") {
			values["arch"] = strings.TrimSpace(strings.TrimPrefix(trimmedLine, "arch="))
		}
	}

	ConanLog("ReadDefaultProfileOsArchValues: success. values=%v\n", values)
	return values, nil
}

/*
SetDefaultProfile detects os and arch values and applies them to the real
default profile file in Conan home. Previously, os & arch were dynamically
detected during each use, which was slow. By hardcoding values, this will
improve performance.

@param conanHomeDir path to Conan home directory
@return status message on success or failure; empty string when no status
message is produced
*/
func SetDefaultProfile(conanHomeDir string) string {
	ConanLog("SetDefaultProfile: start. conanHomeDir=%s\n", conanHomeDir)

	// read existing os/arch values from default profile file
	existingValues, readErr := ReadDefaultProfileOsArchValues(conanHomeDir)
	if readErr != nil {
		ConanLogError("SetDefaultProfile: %s\n", readErr.Error())
		return readErr.Error()
	}

	osValue, hasOs := existingValues["os"]
	archValue, hasArch := existingValues["arch"]

	// determine whether profile detection is needed
	switch {
	case len(existingValues) == 0 || !hasOs || !hasArch:
		// profile detection is needed
		ConanLog("SetDefaultProfile: %s\n", INITIALIZE_LOG_MSG_DETECT_PROFILE_MISSING_OS_ARCH)
	case osValue == INITIALIZE_DEFAULT_PROFILE_OS_TEMPLATE && archValue == INITIALIZE_DEFAULT_PROFILE_ARCH_TEMPLATE:
		// profile detection is needed
		ConanLog("SetDefaultProfile: %s\n", INITIALIZE_LOG_MSG_DETECT_PROFILE_HAS_SCRIPT_VALUES)
	default:
		// profile detection is not needed
		if hasOs && hasArch &&
			osValue != INITIALIZE_DEFAULT_PROFILE_OS_TEMPLATE &&
			archValue != INITIALIZE_DEFAULT_PROFILE_ARCH_TEMPLATE {
			statusMsg := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_ALREADY_UPDATED, osValue, archValue)
			ConanLog("SetDefaultProfile: %s\n", statusMsg)
			return statusMsg
		}
	}

	// get path to temp directory for profile detection
	tempProfileDir, tempDirErr := GetTempProfileDirPath(conanHomeDir)
	if tempDirErr != nil {
		ConanLogError("SetDefaultProfile: %s\n", tempDirErr.Error())
		return tempDirErr.Error()
	}

	var profileValues map[string]string

	// get test profile values if available
	if testProfileValues := getTestDetectProfileValuesIfAvailable(); testProfileValues != nil {
		ConanLog("SetDefaultProfile: using test profile values os=%s arch=%s\n",
			testProfileValues["os"], testProfileValues["arch"])
		profileValues = testProfileValues
	}

	if profileValues == nil {
		// execute 'conan profile detect' command to detect os and arch values
		cmdStderrStdout, cmdErr := ExecuteDetectDefaultProfile(tempProfileDir)
		if cmdErr != nil {
			statusMsg := fmt.Sprintf(ERR_MSG_DETECT_PROFILE_CMD, cmdErr.Error())
			ConanLogError("SetDefaultProfile: %s\n", statusMsg)
			return statusMsg
		}

		// parse os and arch values from command output and put into map
		var parseErr error
		profileValues, parseErr = ParseDefaultProfileOutput(cmdStderrStdout)
		if parseErr != nil {
			statusMsg := fmt.Sprintf(ERR_MSG_DETECT_PROFILE_PARSE, parseErr.Error())
			ConanLogError("SetDefaultProfile: %s\n", statusMsg)
			return statusMsg
		}
	}

	osValue = profileValues["os"]
	archValue = profileValues["arch"]
	if len(osValue) == 0 || len(archValue) == 0 {
		statusMsg := fmt.Sprintf(ERR_MSG_DETECT_PROFILE_PARSE, ERR_MSG_DETECT_PROFILE_OS_ARCH_NOT_FOUND)
		ConanLogError("SetDefaultProfile: %s\n", statusMsg)
		return statusMsg
	}

	// update default profile file with detected os and arch values to hardcode them
	updateErr := UpdateDefaultProfileOsArch(profileValues, conanHomeDir)
	if updateErr != nil {
		statusMsg := fmt.Sprintf(ERR_MSG_DETECT_PROFILE_UPDATE, updateErr.Error())
		ConanLogError("SetDefaultProfile: %s\n", statusMsg)
		return statusMsg
	}

	// delete temp directory
	removeErr := os.RemoveAll(tempProfileDir)
	if removeErr != nil {
		statusMsg := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_DELETE_TEMP_FAIL,
			tempProfileDir, osValue, archValue)
		ConanLogError("SetDefaultProfile: failed to delete temp dir %s. cause: %s\n",
			tempProfileDir, removeErr.Error())
		return statusMsg
	}

	// indicate success
	statusMsg := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_SUCCESS, osValue, archValue)
	ConanLog("SetDefaultProfile: success. %s\n", statusMsg)
	return statusMsg
}

/*
ExecuteDetectDefaultProfile runs conan profile detect inside an isolated
temp Conan home directory.

@param tempProfileDir path to temp Conan home directory
@return pair of command output and error; on success, combined stdout/stderr
output and nil for error; on failure, empty string and error with cause
*/
func ExecuteDetectDefaultProfile(tempProfileDir string) (string, error) {
	ConanLog("ExecuteDetectDefaultProfile: start. tempProfileDir=%s\n", tempProfileDir)

	// return test error hook when configured
	if len(TestInitialize_ConanHome_DetectProfile_Err) > 0 {
		errMsg := errors.New(TestInitialize_ConanHome_DetectProfile_Err)
		ConanLogError("ExecuteDetectDefaultProfile: test error hook. %s\n", errMsg.Error())
		return "", errMsg
	}

	// temporarily set SLT_CONAN_HOME to isolated temp profile directory
	originalSltConanHome, isSltConanHomeSet := os.LookupEnv(ENV_VAR_SLT_CONAN_HOME)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, tempProfileDir)
	ConanLog("ExecuteDetectDefaultProfile: set %s=%s\n", ENV_VAR_SLT_CONAN_HOME, tempProfileDir)

	// restore original SLT_CONAN_HOME before returning
	defer func() {
		if isSltConanHomeSet {
			os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalSltConanHome)
			ConanLog("ExecuteDetectDefaultProfile: restored %s=%s\n",
				ENV_VAR_SLT_CONAN_HOME, originalSltConanHome)
		} else {
			os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
			ConanLog("ExecuteDetectDefaultProfile: unset %s\n", ENV_VAR_SLT_CONAN_HOME)
		}
	}()

	// execute conan profile detect command
	cmdArgs := []string{"profile", "detect"}
	ConanLog("ExecuteDetectDefaultProfile: executing conan command: %v\n", cmdArgs)
	cmdStderrStdout, cmdError := ExecuteConanCmdWithProgress(nil, &cmdArgs, nil, nil)

	if cmdError != nil {
		ConanLogError("ExecuteDetectDefaultProfile: command failed. %s\n", cmdError.Error())
		return "", cmdError
	}

	ConanLog("ExecuteDetectDefaultProfile: command succeeded.\n")
	return cmdStderrStdout, nil
}

/*
ParseDefaultProfileOutput extracts os and arch values from conan profile
detect command output. When values are not present in output, it falls
back to reading the saved profile file path from output.

@param output combined stdout/stderr output from conan profile detect
@return pair of map and error; on success, map with os and arch keys and
nil for error; on failure, nil map and error with cause for failure
*/
func ParseDefaultProfileOutput(output string) (map[string]string, error) {
	ConanLog("ParseDefaultProfileOutput: start.\n")

	// try to extract os and arch directly from command output
	osValue, archValue, found := extractOsArchFromContent(output)
	if found {
		ConanLog("ParseDefaultProfileOutput: found os=%s arch=%s in command output.\n", osValue, archValue)
		return map[string]string{"os": osValue, "arch": archValue}, nil
	}

	// fallback: read os and arch from saved profile file path in output
	savedProfilePath := extractSavedProfilePath(output)
	if len(savedProfilePath) > 0 && IsFileExists(savedProfilePath) {
		ConanLog("ParseDefaultProfileOutput: reading saved profile file %s\n", savedProfilePath)
		fileBytes, readErr := os.ReadFile(savedProfilePath)
		if readErr != nil {
			ConanLogError("ParseDefaultProfileOutput: failed to read saved profile file. %s\n", readErr.Error())
			return nil, readErr
		}
		osValue, archValue, found = extractOsArchFromContent(string(fileBytes))
		if found {
			ConanLog("ParseDefaultProfileOutput: found os=%s arch=%s in saved profile file.\n", osValue, archValue)
			return map[string]string{"os": osValue, "arch": archValue}, nil
		}
	}

	// report failure when os and arch cannot be found
	errMsg := errors.New(ERR_MSG_DETECT_PROFILE_OS_ARCH_NOT_FOUND)
	ConanLogError("ParseDefaultProfileOutput: %s\n", errMsg.Error())
	return nil, errMsg
}

/*
UpdateDefaultProfileOsArch creates or updates profiles/default with detected
os and arch values.

@param values map with os and arch keys
@param conanHomeDir path to Conan home directory
@return error with cause for failure; nil on success
*/
func UpdateDefaultProfileOsArch(values map[string]string, conanHomeDir string) error {
	ConanLog("UpdateDefaultProfileOsArch: start. conanHomeDir=%s\n", conanHomeDir)

	// validate map and conan home directory input
	if len(values) == 0 || len(values["os"]) == 0 || len(values["arch"]) == 0 {
		ConanLog("UpdateDefaultProfileOsArch: empty map or missing os/arch values.\n")
		return errors.New(ERR_MSG_DETECT_PROFILE_NO_OS_ARCH)
	}
	if len(conanHomeDir) == 0 {
		ConanLogError("UpdateDefaultProfileOsArch: %s\n", ERR_MSG_DETECT_PROFILE_NO_CONAN_HOME)
		return errors.New(ERR_MSG_DETECT_PROFILE_NO_CONAN_HOME)
	}

	osValue := values["os"]
	archValue := values["arch"]
	defaultProfilePath := filepath.Join(conanHomeDir, INITIALIZE_DEFAULT_PROFILE_REL_PATH)
	ConanLog("UpdateDefaultProfileOsArch: target profile file=%s\nvalues: os=%s arch=%s\n", defaultProfilePath, osValue, archValue)

	if IsFileExists(defaultProfilePath) {
		// update existing default profile file
		originalBytes, readErr := os.ReadFile(defaultProfilePath)
		if readErr != nil {
			ConanLogError("UpdateDefaultProfileOsArch: failed to read profile file. original content:\n%s\nerror: %s\n",
				string(originalBytes), readErr.Error())
			return readErr
		}
		original := string(originalBytes)
		updatedContent, updateOk := updateProfileContentOsArch(original, osValue, archValue)
		if !updateOk {
			// replace malformed profile content with template values
			ConanLog("UpdateDefaultProfileOsArch: profile file missing expected structure. replacing with template.\n")
			updatedContent = INITIALIZE_DEFAULT_PROFILE_TEMPLATE
			updatedContent = strings.ReplaceAll(updatedContent, INITIALIZE_DEFAULT_PROFILE_OS_PLACEHOLDER, osValue)
			updatedContent = strings.ReplaceAll(updatedContent, INITIALIZE_DEFAULT_PROFILE_ARCH_PLACEHOLDER, archValue)
		}

		writeErr := os.WriteFile(defaultProfilePath, []byte(updatedContent), os.ModePerm)
		if writeErr != nil {
			ConanLogError("UpdateDefaultProfileOsArch: failed to write profile file. original content:\n%s\nerror: %s\n",
				original, writeErr.Error())
			return writeErr
		}

		ConanLog("UpdateDefaultProfileOsArch: profile file updated successfully. updated content:\n%s\n", updatedContent)
		return nil
	}

	// create profiles directory and new default profile file
	profilesDir := filepath.Dir(defaultProfilePath)
	mkdirErr := os.MkdirAll(profilesDir, os.ModePerm)
	if mkdirErr != nil {
		ConanLogError("UpdateDefaultProfileOsArch: failed to create profiles directory. error: %s\n", mkdirErr.Error())
		return mkdirErr
	}

	newContent := INITIALIZE_DEFAULT_PROFILE_TEMPLATE
	newContent = strings.ReplaceAll(newContent, INITIALIZE_DEFAULT_PROFILE_OS_PLACEHOLDER, osValue)
	newContent = strings.ReplaceAll(newContent, INITIALIZE_DEFAULT_PROFILE_ARCH_PLACEHOLDER, archValue)

	writeErr := os.WriteFile(defaultProfilePath, []byte(newContent), os.ModePerm)
	if writeErr != nil {
		ConanLogError("UpdateDefaultProfileOsArch: failed to write new profile file. file content not changed. original content:\n\nerror: %s\n",
			writeErr.Error())
		return writeErr
	}

	ConanLog("UpdateDefaultProfileOsArch: profile file created successfully. new content:\n%s\n", newContent)
	return nil
}

/*
extractOsArchFromContent parses os and arch values from profile content.

@param content profile file or command output content
@return os value, arch value, and true when both values were found
*/
func extractOsArchFromContent(content string) (string, string, bool) {
	osValue := ""
	archValue := ""

	// scan each line for os= and arch= settings
	for _, line := range strings.Split(content, "\n") {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "os=") {
			osValue = strings.TrimSpace(strings.TrimPrefix(trimmedLine, "os="))
		} else if strings.HasPrefix(trimmedLine, "arch=") {
			archValue = strings.TrimSpace(strings.TrimPrefix(trimmedLine, "arch="))
		}
	}

	return osValue, archValue, len(osValue) > 0 && len(archValue) > 0
}

/*
extractSavedProfilePath parses the saved profile path from conan profile
detect command output.

@param output combined stdout/stderr output from conan profile detect
@return saved profile file path or empty string when not found
*/
func extractSavedProfilePath(output string) string {
	// locate saved profile path line in command output
	for _, line := range strings.Split(output, "\n") {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, INITIALIZE_DEFAULT_PROFILE_SAVING_PREFIX) {
			return strings.TrimSpace(strings.TrimPrefix(trimmedLine, INITIALIZE_DEFAULT_PROFILE_SAVING_PREFIX))
		}
	}
	return ""
}

/*
updateProfileContentOsArch replaces os and arch lines below [settings].

@param content original profile file content
@param osValue os value to write
@param archValue arch value to write
@return updated content and true when update succeeded
*/
func updateProfileContentOsArch(content string, osValue string, archValue string) (string, bool) {
	lines := strings.Split(content, "\n")

	// locate [settings] section in profile content
	settingsIndex := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == INITIALIZE_DEFAULT_PROFILE_SETTINGS_SECTION {
			settingsIndex = i
			break
		}
	}
	if settingsIndex < 0 {
		return content, false
	}

	// replace os= and arch= lines below [settings]
	osUpdated := false
	archUpdated := false
	for i := settingsIndex + 1; i < len(lines); i++ {
		trimmedLine := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmedLine, "os=") {
			lines[i] = "os=" + osValue
			osUpdated = true
		} else if strings.HasPrefix(trimmedLine, "arch=") {
			lines[i] = "arch=" + archValue
			archUpdated = true
		}
	}

	if !osUpdated || !archUpdated {
		return content, false
	}

	return strings.Join(lines, "\n"), true
}

/*
getTestDetectProfileValuesIfAvailable returns detect profile values from test
hooks when unit tests are running.

@return map with os and arch values during tests; nil when tests are not running
*/
func getTestDetectProfileValuesIfAvailable() map[string]string {
	// skip test hooks when not running unit tests
	if !CONAN_TESTS_RUNNING {
		return nil
	}

	// use configured test map when os and arch values are present
	if TestInitialize_ConanHome_DetectProfile_Map != nil {
		osValue := TestInitialize_ConanHome_DetectProfile_Map["os"]
		archValue := TestInitialize_ConanHome_DetectProfile_Map["arch"]
		if len(osValue) > 0 && len(archValue) > 0 {
			return TestInitialize_ConanHome_DetectProfile_Map
		}
	}

	// fallback to current runtime os/arch during tests
	return map[string]string{
		"os":   runtime.GOOS,
		"arch": runtime.GOARCH,
	}
}

/*
Parse output from {conan.exe profile detect} command
to identify success or failure messages, and report message

@param outputFromCmd string with output from {conan.exe profile detect}
command
@return pair with status message and error; on success, status message
is non-empty string and error is nil; on failure, status message is
empty string and error contains cause for failure
*/
func GetProfileDetectStatusMsg(outputFromCmd string) (string, error) {
	// search output for keywords indicating success or failure
	successKeyword := "Saving detected profile"
	failureKeyword := "ERROR"
	success := ""
	var errMsg error
	outputScanner := bufio.NewScanner(strings.NewReader(outputFromCmd))
	for outputScanner.Scan() {
		line := outputScanner.Text()
		if strings.Contains(line, failureKeyword) {
			if strings.HasPrefix(line, "ERROR: Profile") && strings.HasSuffix(line, "already exists") {
				// profile already exists is treated as success
				success = line
				break
			} else {
				// unexpected error to report
				errMsg = errors.New(line)
				break
			}
		}
		if strings.Contains(line, successKeyword) {
			// success keyword found in command output
			success = line
			break
		}
	}
	return success, errMsg
}
