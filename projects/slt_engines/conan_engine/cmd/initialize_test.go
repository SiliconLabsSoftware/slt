/*******************************************************************************
 * @file
 * @brief Tests initialization of the Conan environment used by the SLT engine.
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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
)

var INITIALIZE_ZIP_URL string = "https://artifactory-aus.silabs.net/artifactory/studio-generic-development/buildtools/conan/slt_conan_config_v0.2.0.zip"

/*
Set any settings for this test suite
*/
func TestInitalize_Setup(t *testing.T) {
	Setup_Tests(t)

	// Exclude: exclude config resources not installed by initialize command
	sltRemotesJson := filepath.Join(SLT_CONAN_TEST_RESOURCES_PATH, SLT_REMOTES_JSON_FILENAME)
	if _, err := os.Stat(sltRemotesJson); err == nil {
		// remove slt-remotes.json since it is not installed by initialize. it is
		// installed when manifest are installed. see copyConanRemotesJson() in slt_core/common.go
		os.Remove(sltRemotesJson)
	}
}

/*
System Level Test: No arguments. Test using rootCmd.
*/
func TestInitialize_NoArgs_Error_MissingSourceZip(t *testing.T) {
	// capture env var value
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// create path to non-existent conan config ZIP file, which should trigger error
	conanEngineDir := slttestlib.TempDir(t)
	conanConfigZip := filepath.Join(conanEngineDir, CONAN_CFG_ZIP_FILENAME)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, conanConfigZip)

	// confirm part of error message
	args := []string{"initialize"}
	expectedOutputStrings := []string{INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP}

	//test method ExecuteInitializeCmd() using system tester
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// reset env var value
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
}

/*
System Level Test: No arguments. Test using rootCmd.
*/
func TestInitialize_NoArgs_Success_UseSourceZip(t *testing.T) {
	args := []string{"initialize"}
	expectedOutputStrings := []string{}

	// capture env var value
	originalEnvVarValue := os.Getenv(ENV_VAR_SLT_CONAN_HOME)

	// use empty directory as conan home dir
	conanHomeDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	//test method ExecuteInitializeCmd() using system tester
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// restore env var value
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalEnvVarValue)
}

/*
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestInitialize_InvalidFlagArgs(t *testing.T) {
	args := []string{"initialize", "--sources", "/path/to/conan_config"}
	expectedOutputStrings := []string{"Error: unknown flag: --sources", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Unit Test - InitializeConanHomeDir(): test success when conan home dir
is NOT already initialized and must be configured
*/
func TestInitialize_InitializeConanHomeDir_Success_PartialInitialized(t *testing.T) {
	// set to enable/disable settings for tests, e.g. disable logging
	TestInitialize_ConanHome_Init_Status_Msg = "capture conan home init status msg"
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// SOURCE: create temp dir representing "config source" with all conan config resources
	configSourceDir := slttestlib.TempDir(t)
	// set config source dir in env var for testing
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, configSourceDir)
	// create all required config files in config source dir
	customContent := "ABC"
	isIncludeTimestampFiles := true
	timestampValue := "456"
	CreateConanConfigResources(configSourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// TARGET: create temp dir representing conan home dir
	conanHomeDir := slttestlib.TempDir(t)
	// set conan home dir
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)
	// create all required config files in conan home dir, but
	// then
	customContent = ""
	isIncludeTimestampFiles = true
	timestampValue = "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// MISSING: simulate missing file - remove files cmd_slt.py & cmd_slt.py.timestamp
	cmdSltPyFile := filepath.Join(conanHomeDir, "extensions", "commands", "cmd_slt.py")
	rmFileErr := os.Remove(cmdSltPyFile)
	if rmFileErr != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile)
	}
	rmFileErr = os.Remove(cmdSltPyFile + INITIALIZE_TIMESTAMP_FILE_EXT)
	if rmFileErr != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}

	// MISSING: simulate missing file - remove files global.conf & global.conf.timestamp
	globalConfFile := filepath.Join(conanHomeDir, "global.conf")
	rmFileErr = os.Remove(globalConfFile)
	if rmFileErr != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile)
	}
	rmFileErr = os.Remove(globalConfFile + INITIALIZE_TIMESTAMP_FILE_EXT)
	if rmFileErr != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}

	// execute method to test behavior
	InitializeConanHomeDir()

	// verify correct results - env variable is only set when
	// conan home directory is initialized. For this test,
	// env var should have been set because initialiation was executed
	acutalTestOutput := TestInitialize_ConanHome_Init_Status_Msg

	if !strings.EqualFold(CONAN_HOME_INIT_STATUS_MSG, acutalTestOutput) {
		t.Errorf("Expected output message from env var to match.\nExpected: %s\nActual: %s\n",
			CONAN_HOME_INIT_STATUS_MSG, acutalTestOutput)
	}

	// reset env var
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_HOME)
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test - InitializeConanHomeDir(): test success when conan home dir
is already initialized and SetDefaultProfile() is called via else branch
*/
func TestInitialize_InitializeConanHomeDir_Success_AlreadyInitialized_CallsSetDefaultProfile(t *testing.T) {
	TestInitialize_ConanHome_Init_Status_Msg = "capture conan home init status msg"
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// TARGET: create temp dir representing conan home dir with all required config files
	conanHomeDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)
	customContent := ""
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// SOURCE: create temp dir with matching source config files and timestamps
	sourceConanConfigFilesDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, sourceConanConfigFilesDir)
	CreateConanConfigResources(sourceConanConfigFilesDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// shortcut detect execution with test map values
	CONAN_TESTS_RUNNING = true
	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   "Linux",
		"arch": "x86_64",
	}
	defer disableDetectProfileInstallTests()

	// execute method to test behavior
	InitializeConanHomeDir()

	// verify init path was not executed
	if strings.EqualFold(CONAN_HOME_INIT_STATUS_MSG, TestInitialize_ConanHome_Init_Status_Msg) {
		t.Errorf("Expected init path to be skipped, but init status message was set.\nActual: %s\n",
			TestInitialize_ConanHome_Init_Status_Msg)
	}

	// verify SetDefaultProfile() updated profiles/default via else branch
	defaultProfilePath := filepath.Join(conanHomeDir, INITIALIZE_DEFAULT_PROFILE_REL_PATH)
	fileBytes, readErr := os.ReadFile(defaultProfilePath)
	if readErr != nil {
		t.Errorf("Failed to read default profile file. Error: %v\n", readErr)
	}
	fileContent := string(fileBytes)
	if !strings.Contains(fileContent, "os=Linux") || !strings.Contains(fileContent, "arch=x86_64") {
		t.Errorf("Expected default profile to contain detected values.\nContent:\n%s\n", fileContent)
	}

	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_HOME)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test - InitializeConanHomeDir(): test success when conan home dir
is already initialized and default profile already has concrete os/arch values
*/
func TestInitialize_InitializeConanHomeDir_Success_AlreadyInitialized_ProfileAlreadyUpdated(t *testing.T) {
	TestInitialize_ConanHome_Init_Status_Msg = "capture conan home init status msg"
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// TARGET: create temp dir representing conan home dir with all required config files
	conanHomeDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)
	customContent := ""
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// seed profiles/default with concrete os/arch values
	defaultProfilePath := filepath.Join(conanHomeDir, INITIALIZE_DEFAULT_PROFILE_REL_PATH)
	concreteProfileContent := `[settings]
os=Linux
arch=x86_64`
	writeErr := os.WriteFile(defaultProfilePath, []byte(concreteProfileContent), os.ModePerm)
	if writeErr != nil {
		t.Fatalf("Failed to write default profile file. Error: %v\n", writeErr)
	}

	// SOURCE: create temp dir with matching source config files and timestamps
	sourceConanConfigFilesDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, sourceConanConfigFilesDir)
	CreateConanConfigResources(sourceConanConfigFilesDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// execute method to test behavior without test map shortcut
	InitializeConanHomeDir()

	// verify init path was not executed
	if strings.EqualFold(CONAN_HOME_INIT_STATUS_MSG, TestInitialize_ConanHome_Init_Status_Msg) {
		t.Errorf("Expected init path to be skipped, but init status message was set.\nActual: %s\n",
			TestInitialize_ConanHome_Init_Status_Msg)
	}

	// verify profile values remain unchanged
	fileBytes, readErr := os.ReadFile(defaultProfilePath)
	if readErr != nil {
		t.Errorf("Failed to read default profile file. Error: %v\n", readErr)
	}
	fileContent := string(fileBytes)
	if !strings.Contains(fileContent, "os=Linux") || !strings.Contains(fileContent, "arch=x86_64") {
		t.Errorf("Expected default profile to retain concrete values.\nContent:\n%s\n", fileContent)
	}

	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_HOME)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test: validate IsConanHomeInitializedWithRequiredFiles() returns false
when GetConanHomeDir() returns empty directory that is not initialized.
*/
func TestInitialize_IsConanHomeInitializedWithRequiredFiles_False_ConanHomeDirIsEmpty(t *testing.T) {
	// get and restore original SLT_CONAN_HOME environment variable
	originalConanHome := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	defer func() {
		if originalConanHome != "" {
			os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalConanHome)
		} else {
			os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
		}
	}()

	// create path to non-existent conan home directory and set environment variable
	// GetConanHomeDir() will create empty directory if it does not exist
	missingConanHomeDir := filepath.Join(slttestlib.TempDir(t), "missing-conan-home")
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, missingConanHomeDir)

	// execute method to test behavior
	result := IsConanHomeInitializedWithRequiredFiles()

	// verify conan home is not initialized
	if result {
		t.Error("Expected false return value when conan home dir is empty, but was true.")
	}
}

/*
Unit Test: validate IsConanHomeInitializedWithRequiredFiles() returns false
when GetConanHomeDir() returns an empty string.
*/
func TestInitialize_IsConanHomeInitializedWithRequiredFiles_False_EmptyConanHomeDir(t *testing.T) {
	// save and restore function pointer override
	originalFunc := IsConanHomeInitGetConanHomeDirFunc
	defer func() { IsConanHomeInitGetConanHomeDirFunc = originalFunc }()

	// override GetConanHomeDir() to return empty string
	IsConanHomeInitGetConanHomeDirFunc = func() string { return "" }

	// execute method to test behavior
	result := IsConanHomeInitializedWithRequiredFiles()

	// verify conan home is not initialized
	if result {
		t.Error("Expected false return value when conan home dir is empty, but was true.")
	}
}

/*
Unit Test: validate IsConanHomeInitializedWithRequiredFiles() returns false
when GetConanHomeDir() returns a path to a non-existent directory.
*/
func TestInitialize_IsConanHomeInitializedWithRequiredFiles_False_MissingConanHomeDir(t *testing.T) {
	// create path to non-existent conan home directory
	missingConanHomeDir := filepath.Join(slttestlib.TempDir(t), "missing-conan-home")

	// save and restore function pointer override
	originalFunc := IsConanHomeInitGetConanHomeDirFunc
	defer func() { IsConanHomeInitGetConanHomeDirFunc = originalFunc }()

	// override GetConanHomeDir() to return non-existent path
	IsConanHomeInitGetConanHomeDirFunc = func() string { return missingConanHomeDir }

	// execute method to test behavior
	result := IsConanHomeInitializedWithRequiredFiles()

	// verify conan home is not initialized
	if result {
		t.Error("Expected false return value when conan home dir does not exist, but was true.")
	}
}

/*
Unit Test: validate IsConanHomeInitializedWithRequiredFiles() returns false
when GetConanHomeDir() returns a directory missing a required config file.
*/
func TestInitialize_IsConanHomeInitializedWithRequiredFiles_False_MissingRequiredFile(t *testing.T) {
	// create temp dir with conan config resources
	conanHomeDir := slttestlib.TempDir(t)
	customContent := ""
	isIncludeTimestampFiles := false
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// remove one required config file to simulate partial initialization
	globalConfFile := filepath.Join(conanHomeDir, "global.conf")
	if err := os.Remove(globalConfFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile)
	}

	// save and restore function pointer override
	originalFunc := IsConanHomeInitGetConanHomeDirFunc
	defer func() { IsConanHomeInitGetConanHomeDirFunc = originalFunc }()

	// override GetConanHomeDir() to return partially initialized path
	IsConanHomeInitGetConanHomeDirFunc = func() string { return conanHomeDir }

	// execute method to test behavior
	result := IsConanHomeInitializedWithRequiredFiles()

	// verify conan home is not initialized
	if result {
		t.Error("Expected false return value when required config file is missing, but was true.")
	}
}

/*
Unit Test: validate IsConanHomeInitializedWithRequiredFiles() returns true
when GetConanHomeDir() returns a directory with all required config files.
*/
func TestInitialize_IsConanHomeInitializedWithRequiredFiles_True_RequiredFilesExist(t *testing.T) {
	// create temp dir with all required conan config resources
	conanHomeDir := slttestlib.TempDir(t)
	customContent := ""
	isIncludeTimestampFiles := false
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// save and restore function pointer override
	originalFunc := IsConanHomeInitGetConanHomeDirFunc
	defer func() { IsConanHomeInitGetConanHomeDirFunc = originalFunc }()

	// override GetConanHomeDir() to return fully initialized path
	IsConanHomeInitGetConanHomeDirFunc = func() string { return conanHomeDir }

	// execute method to test behavior
	result := IsConanHomeInitializedWithRequiredFiles()

	// verify conan home is initialized
	if !result {
		t.Error("Expected true return value when all required config files exist, but was false.")
	}
}

/*
Unit Test - IsConanHomeInitialized(): test error when conan home dir
is empty string
*/
func TestInitialize_IsConanHomeInitialized_Error_ConanHomeDirEmptyString(t *testing.T) {
	// set user home directory to empty string to skip logic and
	// use default fallback path
	TestInitialize_ConanHome_Dir_Err = "error getting user home directory"
	TestInitialize_ConanHome_Init_Error_Msg = "capture conan home init status msg"

	// execute method to test behavior
	result := IsConanHomeInitialized()

	// verify correct results
	if result {
		t.Error("Expected false return value, but was true.")
	}

	// un-recoverable error should occur; get error message
	// from environment variable
	actualErrMsg := TestInitialize_ConanHome_Init_Error_Msg

	expectedErrMsg := fmt.Sprintf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
		ERR_MSG_CONAN_HOME_NO_PATH)

	if !strings.EqualFold(expectedErrMsg, actualErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %s\n", expectedErrMsg, actualErrMsg)
	}

	// clear env var
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test - IsConanHomeInitialized(): test success that all
required config files exist in conan home dir
*/
func TestInitialize_IsConanHomeInitialized_Success_AllLatestFiles(t *testing.T) {
	// TARGET: create temp dir representing conan home dir
	conanHomeDir := slttestlib.TempDir(t)
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// set conan home dir
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	// create all required config files in conan home dir
	customContent := ""
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// SOURCE: create temp dir representing dir with source conan config files
	sourceConanConfigFilesDir := slttestlib.TempDir(t)

	// set env var for config dir
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, sourceConanConfigFilesDir)
	// create all required config files in conan home dir
	CreateConanConfigResources(sourceConanConfigFilesDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	result := IsConanHomeInitialized()

	if !result {
		t.Errorf("Expected true for initialize state of conan home dir, but was false")
	}

	// clear env var
	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_HOME)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
}

/*
Unit Test - IsConanHomeInitialized(): test success that missing
required config files in conan home dir
*/
func TestInitialize_IsConanHomeInitialized_Success_ZeroFiles(t *testing.T) {
	// TARGET: create temp dir representing conan home dir
	conanHomeDir := slttestlib.TempDir(t)
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// set conan home dir with zero files
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	// SOURCE: create all required config files in source config dir
	sourceConfigDir := slttestlib.TempDir(t)
	customContent := "ABC"
	isIncludeTimestampFiles := true
	timestampValue := "456"
	CreateConanConfigResources(sourceConfigDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	// set env var for config dir
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, sourceConfigDir)

	result := IsConanHomeInitialized()

	if result {
		t.Errorf("Expected false for initialize state of conan home dir, but was true")
	}

	// clear env var
	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_HOME)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
}

/*
Unit Test - IsConanHomeInitialized(): test success that all
required config files exist in conan home dir
*/
func TestInitialize_IsConanHomeInitialized_Success_OlderFiles(t *testing.T) {
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// TARGET: create temp dir representing conan home dir
	conanHomeDir := slttestlib.TempDir(t)
	customContent := ""
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	// SOURCE: create temp dir representing dir with source conan config files
	sourceConanConfigFilesDir := slttestlib.TempDir(t)
	customContent = "New Content"
	timestampValue = "456"
	CreateConanConfigResources(sourceConanConfigFilesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, sourceConanConfigFilesDir)

	result := IsConanHomeInitialized()

	if result {
		t.Errorf("Expected false for initialize state of conan home dir, but was true")
	}

	// clear env var
	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
	os.Unsetenv(ENV_VAR_CONAN_HOME)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
}

/*
Unit test: test success when env var is set with path to files
with conan config resources
*/
func TestInitialize_GetConanHomeConfigSource_Success_EnvVarPath(t *testing.T) {
	// capture env var value and clear env var for test
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)
	os.Unsetenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// set env var with error to trigger conan engine exe error
	expectedPath := "/path/to/conan/config/resources.zip"
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, expectedPath)

	// execute method to test behavior
	actualPath, actualErr := GetConanHomeConfigSource()

	// ensure we have NO error
	if actualErr != nil {
		t.Errorf("Expected NO error, but error was set.\nError: %v\n", actualErr)
	}

	// verify correct results
	if !strings.EqualFold(expectedPath, actualPath) {
		t.Errorf("Expected paths to match.\nExpected: %s\nActual: %s\n", expectedPath, actualPath)
	}
	// clear env var
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
}

/*
Unit test: test error when path to conan engine executable cannot be
determined, so as to trigger locating path to files with conan config resources
*/
func TestInitialize_GetConanHomeConfigSource_Fail_InstallDirNotFound(t *testing.T) {
	// capture env var value and clear env var for test
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)
	os.Unsetenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// set global var with error to trigger conan engine exe error
	errMsg := "no conan engine executable found"
	TestInitialize_ConanEngine_Exe_Path_Err = errMsg

	// execute method to test behavior
	_, actualErr := GetConanHomeConfigSource()

	// ensure we have an error
	if errors.Is(actualErr, nil) {
		t.Error("Expected error, but error was nil. That's not right!")
	}

	// verify correct results
	expectedErrMsg := fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
		errMsg)

	if !strings.EqualFold(expectedErrMsg.Error(), actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %s\n", expectedErrMsg.Error(), actualErr.Error())
	}
	// clear env var
	Reset_TestInitialize_GlobalVars()
	// reset env var
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
}

/*
Unit test: test success when path to conan engine executable CAN be
determined, so as to locate path to ZIP file and dir with conan config files
*/
func TestInitialize_GetConanHomeConfigSource_Success_InstallDirFound(t *testing.T) {

	// capture env var value and clear env var for test
	originalEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)
	os.Unsetenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// mock conan engine install dir
	conanEngineInstallDir := slttestlib.TempDir(t)

	// create mock executable file
	mockExeFilename := "conan_engine"
	mockExePath := filepath.Join(conanEngineInstallDir, mockExeFilename)
	CreateConanConfigFile(conanEngineInstallDir, mockExeFilename, "mock executable file content", t)

	// create mock ZIP file
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "mock ZIP file content", t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// 2. set global var to inject path in GetConanEngineInstallDir()
	TestInitialize_ConanEngine_Exe_Path = mockExePath

	// execute method
	actualFilePath, actualErr := GetConanHomeConfigSource()

	// confirm no error
	if actualErr != nil {
		t.Errorf("Expected NO error, but error was set.\nError: %v\n", actualErr)
	}

	// verify correct results
	if !strings.EqualFold(sourceDir, actualFilePath) {
		t.Errorf("Expected paths to match.\nExpected: %s\nActual: %s\n", sourceDir, actualFilePath)
	}

	// clear env var
	Reset_TestInitialize_GlobalVars()
	// reset env var
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, originalEnvVarValue)
}

/*
Unit Test - GetUserHomeDir(): test success that user home dir
is provided using environment variable
*/
func TestInitialize_GetUserHomeDir_Success_EnvVarPath(t *testing.T) {
	// set user home dir in env var
	expectedPath := "/path/to/user/home/dir"
	TestInitialize_ConanHome_Dir = expectedPath

	actualPath, actualErr := GetUserHomeDir()
	// confirm we have NO error
	if actualErr != nil {
		t.Errorf("Expected NO error, but error was set.\nError: %v\n", actualErr)
	}

	// verify correct results
	if !strings.EqualFold(expectedPath, actualPath) {
		t.Errorf("Expected paths to match.\nExpected: %s\nActual: %s\n", expectedPath, actualPath)
	}

	// clear env var
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test - GetUserHomeDir(): test success that real user home dir
is provided
*/
func TestInitialize_GetUserHomeDir_Success_UserHomeDirPath(t *testing.T) {

	actualPath, actualErr := GetUserHomeDir()

	// confirm we have NO error
	if actualErr != nil {
		t.Errorf("Expected NO error, but error was set.\nError: %v\n", actualErr)
	}

	// verify correct results
	if len(actualPath) == 0 {
		t.Errorf("Expected paths to be non-empty string.\nActual: %s\n", actualPath)
	}
}

/*
Unit Test - GetUserHomeDir(): test success that real user home dir
is provided
*/
func TestInitialize_GetUserHomeDir_EnvVarUNC_NotSet(t *testing.T) {
	// A. SLT_ENV is NOT set
	actualPath, actualErr := GetUserHomeDir()

	// confirm no error
	if actualErr != nil {
		t.Errorf("Expected NO error, but error was set.\nError: %v\n", actualErr)
	}

	// confirm path is set
	if len(actualPath) == 0 {
		t.Error("Expected path to be non-empty string")
	}

	// confirm no prefix for all OS
	hasUncPrefix := strings.HasPrefix(actualPath, UNC_PATH_PREFIX)
	if hasUncPrefix {
		t.Errorf("Expected path to NOT have UNC prefix.\nPath: %s\n", actualPath)
	}

	// clear out env var
	os.Unsetenv(ENV_VAR_SLT_UNC)
}

func TestInitialize_GetUserHomeDir_EnvVarUNC_SetButNotEnabled(t *testing.T) {
	// B. SLT_ENV is set but not enabled
	os.Setenv(ENV_VAR_SLT_UNC, "0")
	actualPath, actualErr := GetUserHomeDir()

	// confirm no error
	if actualErr != nil {
		t.Errorf("Expected NO error, but error was set.\nError: %v\n", actualErr)
	}

	// confirm path is set
	if len(actualPath) == 0 {
		t.Error("Expected path to be non-empty string")
	}

	// confirm no prefix for all OS
	hasUncPrefix := strings.HasPrefix(actualPath, UNC_PATH_PREFIX)
	if hasUncPrefix {
		t.Errorf("Expected path to NOT have UNC prefix.\nPath: %s\n", actualPath)
	}

	// clear out env var
	os.Unsetenv(ENV_VAR_SLT_UNC)
}

func TestInitialize_GetUserHomeDir_EnvVarUNC_SetAndEnabled(t *testing.T) {
	// C. SLT_ENV is set and enabled
	os.Setenv(ENV_VAR_SLT_UNC, "1")
	actualPath, actualErr := GetUserHomeDir()

	// confirm no error
	if actualErr != nil {
		t.Errorf("Expected NO error, but error was set.\nError: %v\n", actualErr)
	}

	// confirm path is set
	if len(actualPath) == 0 {
		t.Error("Expected path to be non-empty string")
	}

	hasUncPrefix := strings.HasPrefix(actualPath, UNC_PATH_PREFIX)

	// confirm UNC prefix is set on Windows
	if IsWindowsOS() && !hasUncPrefix {
		t.Errorf("Expected path to have UNC prefix on Windows.\nPath: %s\n", actualPath)
	}

	// confirm UNC prefix is NOT set on Linux & MacOS
	if !IsWindowsOS() && hasUncPrefix {
		t.Errorf("Expected path to have NOT UNC prefix on Linux & MacOS.\nPath: %s\n", actualPath)
	}

	// clear out env var
	os.Unsetenv(ENV_VAR_SLT_UNC)
}

/*
Unit Test: test success for providing path from
GetConanHomeDir() when path set in  SLT_CONAN_HOME
environment variable
*/
func TestInitialize_GetConanHomeDir_Success_SltConanHomeValue(t *testing.T) {
	// use path to directory that already exists
	expectedHome := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, expectedHome)

	actualHome := GetConanHomeDir()

	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected Conan Home path to match.\nExpected: %s\nActual: %s\n", expectedHome, actualHome)
	}
}

/*
Unit Test: test success for providing path from
GetConanHomeDir() when path set in  SLT_CONAN_HOME
environment variable and directory does NOT exist already
*/
func TestInitialize_GetConanHomeDir_Success_SltConanHome_CreateNoExist(t *testing.T) {
	// use path to non-existent directory; directory should be automatically created
	expectedHome := slttestlib.TempDir(t)
	expectedHome = filepath.Join(expectedHome, "abc", "def")
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, expectedHome)

	actualHome := GetConanHomeDir()

	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected SLT Conan Home path to match.\nExpected: %s\nActual: %s\n", expectedHome, actualHome)
	}
	actualHomeInfo, actualHomeErr := os.Stat(expectedHome)
	if actualHomeErr != nil && errors.Is(actualHomeErr, os.ErrNotExist) {
		t.Errorf("Expected SLT conan home dir to exist, but it does NOT exist.\nPath: %s\n", expectedHome)
	}
	if !actualHomeInfo.IsDir() {
		t.Errorf("Error: SLT conan home dir is NOT a directory.\nPath: %s\n", expectedHome)
	}

	os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
}

/*
Unit Test: test success for providing path from
GetConanHomeDir() when create conan home directory
in user home directory
*/
func TestInitialize_GetConanHomeDir_Success_SltConanHome_CreateInUserHomeDir(t *testing.T) {
	// use path to non-existent directory; directory should be automatically created
	expectedHome := slttestlib.TempDir(t)
	sltConanHomeDir := filepath.Join(expectedHome, SLT_CONAN_HOME_DEFAULT_DIR_PATH)
	TestInitialize_ConanHome_Dir = expectedHome

	// run 2 times:
	// 1st time home directory does not exist already
	// 2nd time home directory should exist
	for testNum := range []int{1, 2} {

		actualHome := GetConanHomeDir()

		if !strings.EqualFold(sltConanHomeDir, actualHome) {
			t.Errorf("Test #%v - Expected SLT Conan Home path to match.\nExpected: %s\nActual: %s\n", testNum, expectedHome, actualHome)
		}
		actualHomeInfo, actualHomeErr := os.Stat(sltConanHomeDir)
		if actualHomeErr != nil && errors.Is(actualHomeErr, os.ErrNotExist) {
			t.Errorf("Test #%v - Expected SLT conan home dir to exist, but it does NOT exist.\nPath: %s\n", testNum, sltConanHomeDir)
		}
		if !actualHomeInfo.IsDir() {
			t.Errorf("Test #%v - Error: SLT conan home dir is NOT a directory.\nPath: %s\n", testNum, sltConanHomeDir)
		}
	}
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test: test success for providing path from
GetConanHomeDir() when unable to get user home
directory
*/
func TestInitialize_GetConanHomeDir_Success_SltConanHome_UseFallback(t *testing.T) {
	// when env var SLT_CONAN_HOME is not set, fallback to using
	// path {User.Home}/{SLT_CONAN_HOME_DEFAULT_DIR_NAME}
	userHomeDir, userHomeDirErr := os.UserHomeDir()
	if userHomeDirErr != nil {
		t.Errorf("Unepxected error getting user home directory. Error: %v\n", userHomeDirErr)
	}

	expectedHome := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH)
	if IsWindowsOS() && IsUseUNC() {
		expectedHome = UNC_PATH_PREFIX + expectedHome
	}
	actualHome := GetConanHomeDir()

	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected SLT Conan Home path directory name to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedHome, actualHome)
	}
}

/**
Unit Test: GetConanHomeDir() falls back to the user home directory when
getting the conan engine installation directory returns an error.
*/
func TestInitialize_GetConanHomeDir_EngineInstallDir_ErrorUsesUserHomeFallback(t *testing.T) {
	// save and restore the installation directory function override and test globals
	originalFunc := initializeGetConanEngineInstallDir
	defer func() {
		initializeGetConanEngineInstallDir = originalFunc
		Reset_TestInitialize_GlobalVars()
	}()

	// configure a sandboxed user home fallback and clear the explicit conan home
	fallbackUserHome := slttestlib.TempDir(t)
	expectedHome := filepath.Join(fallbackUserHome, SLT_CONAN_HOME_DEFAULT_DIR_PATH)
	TestInitialize_ConanHome_Dir = fallbackUserHome
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, "")

	// override the engine installation directory lookup to return an error
	initializeGetConanEngineInstallDir = func() (string, error) {
		return "", errors.New("simulated conan engine installation directory error")
	}

	// execute home directory resolution
	actualHome := GetConanHomeDir()

	// verify resolution falls back to the sandboxed user home directory
	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected fallback Conan Home path to match.\nExpected: %s\nActual: %s\n", expectedHome, actualHome)
	}
}

/**
Unit Test: GetConanHomeDir() falls back to the user home directory when
the conan engine installation directory result is empty.
*/
func TestInitialize_GetConanHomeDir_EngineInstallDir_EmptyUsesUserHomeFallback(t *testing.T) {
	// save and restore the installation directory function override and test globals
	originalFunc := initializeGetConanEngineInstallDir
	defer func() {
		initializeGetConanEngineInstallDir = originalFunc
		Reset_TestInitialize_GlobalVars()
	}()

	// configure a sandboxed user home fallback and clear the explicit conan home
	fallbackUserHome := slttestlib.TempDir(t)
	expectedHome := filepath.Join(fallbackUserHome, SLT_CONAN_HOME_DEFAULT_DIR_PATH)
	TestInitialize_ConanHome_Dir = fallbackUserHome
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, "")

	// override the engine installation directory lookup to return invalid empty data
	initializeGetConanEngineInstallDir = func() (string, error) {
		return "", nil
	}

	// execute home directory resolution
	actualHome := GetConanHomeDir()

	// verify resolution falls back to the sandboxed user home directory
	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected fallback Conan Home path to match.\nExpected: %s\nActual: %s\n", expectedHome, actualHome)
	}
}

/**
Unit Test: GetConanHomeDir() falls back to the user home directory when
the derived conan home directory does not exist.
*/
func TestInitialize_GetConanHomeDir_EngineInstallDir_MissingConanHomeUsesUserHomeFallback(t *testing.T) {
	// save and restore the installation directory function override and test globals
	originalFunc := initializeGetConanEngineInstallDir
	defer func() {
		initializeGetConanEngineInstallDir = originalFunc
		Reset_TestInitialize_GlobalVars()
	}()

	// configure a sandboxed user home fallback and clear the explicit conan home
	fallbackUserHome := slttestlib.TempDir(t)
	TestInitialize_ConanHome_Dir = fallbackUserHome
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, "")
	expectedHome := filepath.Join(fallbackUserHome, SLT_CONAN_HOME_DEFAULT_DIR_PATH)

	// override the engine installation directory with no derived conan home directory
	engineInstallDir := filepath.Join(slttestlib.TempDir(t), "engines", "conan")
	initializeGetConanEngineInstallDir = func() (string, error) {
		return engineInstallDir, nil
	}

	// execute home directory resolution
	actualHome := GetConanHomeDir()

	// verify resolution falls back to the sandboxed user home directory
	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected fallback Conan Home path to match.\nExpected: %s\nActual: %s\n", expectedHome, actualHome)
	}
}

/**
Unit Test: GetConanHomeDir() returns the existing conan home directory
derived from the conan engine installation directory.
*/
func TestInitialize_GetConanHomeDir_EngineInstallDir_ExistingConanHomeReturnsDerivedPath(t *testing.T) {
	// save and restore the installation directory function override
	originalFunc := initializeGetConanEngineInstallDir
	defer func() {
		initializeGetConanEngineInstallDir = originalFunc
		Reset_TestInitialize_GlobalVars()
	}()

	// create a sandboxed installation layout and clear the explicit conan home
	sltInstallDir := slttestlib.TempDir(t)
	engineInstallDir := filepath.Join(sltInstallDir, "engines", "conan")
	expectedHome := filepath.Join(sltInstallDir, "installs", "conan")
	if err := os.MkdirAll(expectedHome, os.ModePerm); err != nil {
		t.Fatalf("Failed to create derived Conan Home directory. Error: %v", err)
	}
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, "")

	// override the engine installation directory lookup with the sandboxed path
	initializeGetConanEngineInstallDir = func() (string, error) {
		return engineInstallDir, nil
	}

	// execute home directory resolution
	actualHome := GetConanHomeDir()

	// verify resolution returns the derived existing conan home directory
	if IsWindowsOS() && IsUseUNC() {
		expectedHome = UNC_PATH_PREFIX + expectedHome
	}
	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected derived Conan Home path to match.\nExpected: %s\nActual: %s\n", expectedHome, actualHome)
	}
}

/**
Unit Test: GetConanHomeDir() does not add a duplicate UNC prefix when the
conan engine installation directory path already uses a UNC prefix.
*/
func TestInitialize_GetConanHomeDir_EngineInstallDir_PrePrefixedUNCPathUnchanged(t *testing.T) {
	// skip because UNC paths are only valid for this test on Windows
	if !IsWindowsOS() {
		t.Skip("UNC paths are only supported on Windows")
	}

	// save and restore the installation directory function override
	originalFunc := initializeGetConanEngineInstallDir
	defer func() {
		initializeGetConanEngineInstallDir = originalFunc
		Reset_TestInitialize_GlobalVars()
	}()

	// create a sandboxed installation layout and enable UNC path handling
	sltInstallDir := slttestlib.TempDir(t)
	nativeEngineInstallDir := filepath.Join(sltInstallDir, "engines", "conan")
	nativeConanHome := filepath.Join(sltInstallDir, "installs", "conan")
	if err := os.MkdirAll(nativeConanHome, os.ModePerm); err != nil {
		t.Fatalf("Failed to create derived Conan Home directory. Error: %v", err)
	}
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, "")
	t.Setenv(ENV_VAR_SLT_UNC, "1")

	// override the engine directory lookup with a path that already has the UNC prefix
	engineInstallDir := UNC_PATH_PREFIX + nativeEngineInstallDir
	initializeGetConanEngineInstallDir = func() (string, error) {
		return engineInstallDir, nil
	}

	// execute home directory resolution
	actualHome := GetConanHomeDir()

	// verify resolution returns exactly one UNC prefix on the derived conan home
	expectedHome := UNC_PATH_PREFIX + nativeConanHome
	if !strings.EqualFold(expectedHome, actualHome) {
		t.Errorf("Expected UNC Conan Home path to match without a duplicate prefix.\nExpected: %s\nActual: %s\n",
			expectedHome, actualHome)
	}
}

/*
Unit Test: test when source is empty string in RetrieveConfigResources()
*/
func TestInitialize_RetrieveConfigResources_Success_EmptySource(t *testing.T) {
	source := ""

	actualPath, actualErr := RetrieveConfigResources(source)
	//expectedErrMsg := "conan config source is empty"

	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", actualErr)
	}
	expectedPath := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)
	if !strings.EqualFold(expectedPath, actualPath) {
		t.Errorf("Expected path to match.\nExpected: %s\nActual: %s\n", expectedPath, actualPath)
	}
}

/*
Unit Test: test success when source is regular file in RetrieveConfigResources()
*/
func TestInitialize_RetrieveConfigResources_Success_SourceFile(t *testing.T) {
	sourceDir := slttestlib.TempDir(t)
	expectedPath := filepath.Join(sourceDir, "remotes.json")
	// create empty file representing Conan config file remotes.json
	writeFileConfigFileErr := os.WriteFile(expectedPath, []byte(""), 0775)

	// check for errors creating file
	if writeFileConfigFileErr != nil {
		t.Errorf("Failed to create test file: %s", expectedPath)
	}

	actualPath, actualErr := RetrieveConfigResources(expectedPath)

	if actualErr != nil {
		t.Errorf("Expected error to be nil, but error was set.\nActualError: %v\n", actualErr)
	}

	if !strings.EqualFold(expectedPath, actualPath) {
		t.Errorf("Expected source directory did not match.\nExpected: %s\nActual: %s\n", expectedPath, actualPath)
	}
}

/*
Unit Test: test success when source is directory in RetrieveConfigResources()
*/
func TestInitialize_RetrieveConfigResources_Success_SourceDirectory(t *testing.T) {
	expectedPath := slttestlib.TempDir(t)

	actualPath, actualErr := RetrieveConfigResources(expectedPath)

	if actualErr != nil {
		t.Errorf("Expected error to be nil, but error was set.\nActualError: %v\n", actualErr)
	}

	if !strings.EqualFold(expectedPath, actualPath) {
		t.Errorf("Expected source directory did not match.\nExpected: %s\nActual: %s\n", expectedPath, actualPath)
	}
}

/*
Unit Test: test success when source is HTTP URL to ZIP on server in RetrieveConfigResources()

func TestInitialize_RetrieveConfigResources_Success_SourceHttpZip(t *testing.T) {
	// execute method to test behavior; method should download ZIP file
	// and extract contents to temp directory
	actualPath, actualErr := RetrieveConfigResources(INITIALIZE_ZIP_URL)

	// schedule clean up - delete directory with files extract from ZIP
	defer os.RemoveAll(actualPath)

	// verify no error occured during download and extraction of ZIP file
	if actualErr != nil {
		t.Errorf("Expected error to be nil, but error was set.\nActualError: %v\n", actualErr)
	}

	// confirm existence of key files extracted from downloaded ZIP file
	expectedFiles := []string{"global.conf", "remotes.json", "profiles/default"}

	for _, expectedFile := range expectedFiles {
		cfgFile := filepath.Join(actualPath, expectedFile)
		statFile, statFileErr := os.Stat(cfgFile)
		// confirm no error when getting file attributes
		if statFileErr != nil {
			t.Errorf("Expected no error when checking config file status, but error occurred.\nConfig File: %s\nError: %v\n", cfgFile, statFileErr)
		}
		// confirm file size is not zero
		if statFile.Size() == 0 {
			t.Errorf("Expected config file size to be greater than zero.\nConfig File: %s\n", cfgFile)
		}
	}
}*/

/*
Unit Test: test success when source is local ZIP in RetrieveConfigResources()

func TestInitialize_RetrieveConfigResources_Success_SourceLocalZip(t *testing.T) {
	// manually download ZIP file from server to local directory
	//source := "https://artifactory-aus.silabs.net/artifactory/studio-generic-development/buildtools/conan/slt-conan-config_win_v0.1.0.zip"
	tempDir := slttestlib.TempDir(t)
	destFilename := "" // use filename in URL
	downloadZipPath, downloadErr := DownloadFileFromServer(INITIALIZE_ZIP_URL, tempDir, destFilename)

	// validate no error during download
	if downloadErr != nil {
		t.Errorf("Failed to download ZIP file during test setup.\nDownload URL: %s\nDownload Error: %v", INITIALIZE_ZIP_URL, downloadErr)
	}
	// validate downloaded ZIP saved to temp directory provided
	if !strings.HasPrefix(downloadZipPath, tempDir) {
		t.Errorf("Expected directory with downloaded ZIP file to be same as temp directory.\nDownload Dir: %s\nTempDir: %s\n", downloadZipPath, tempDir)
	}

	// execute method to test behavior; method should ZIP file
	// extract local ZIP file contents to temp directory
	actualPath, actualErr := RetrieveConfigResources(downloadZipPath)

	// verify no error occured during download and extraction of ZIP file
	if actualErr != nil {
		t.Errorf("Expected error to be nil, but error was set.\nActualError: %v\n", actualErr)
	}

	// confirm existence of key files extracted from downloaded ZIP file
	expectedFiles := []string{"global.conf", "remotes.json", "profiles/default"}

	for _, expectedFile := range expectedFiles {
		cfgFile := filepath.Join(actualPath, expectedFile)
		statFile, statFileErr := os.Stat(cfgFile)
		// confirm no error when getting file attributes
		if statFileErr != nil {
			t.Errorf("Expected no error when checking config file status, but error occurred.\nConfig File: %s\nError: %v\n", cfgFile, statFileErr)
		}
		// confirm file size is not zero
		if statFile.Size() == 0 {
			t.Errorf("Expected config file size to be greater than zero.\nConfig File: %s\n", cfgFile)
		}
	}

	removeActualPathErr := os.RemoveAll(actualPath)
	if removeActualPathErr != nil {
		t.Errorf("Failed remove directory with config resources.\nError: %v\n", removeActualPathErr)
	}
}*/

func TestInitalize_GetConanEngineInstallDir_Fail_ExePathMissing(t *testing.T) {
	// set global var to trigger error
	TestInitialize_ConanEngine_Exe_Path_Err = "error getting path to conan_engine executable"

	// execute method
	installDir, installDirErr := GetConanEngineInstallDir()

	// confirm error is set
	if errors.Is(installDirErr, nil) {
		t.Error("Expected error but it was nil")
	}

	if installDir != "" {
		t.Errorf("Expected install dir to be empty string. Dir: %s\n", installDir)
	}

	// verify error message
	expectedErr := fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
		TestInitialize_ConanEngine_Exe_Path_Err)

	if !strings.EqualFold(expectedErr.Error(), installDirErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected:\n %v\nActual: \n%v\n",
			expectedErr, installDirErr)
	}
	// reset
	Reset_TestInitialize_GlobalVars()
}

func TestInitalize_GetConanEngineInstallDir_Fail_UserHomeDirNotFound(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create mock executable
	CreateConanConfigFile(conanEngineInstallDir, "engine.exe", "mock engine executable - different exe name", t)

	// set global var to path with mock executable
	TestInitialize_ConanEngine_Exe_Path = conanEngineInstallDir

	// set global var to trigger error getting UserHomeDir
	TestInitialize_ConanHome_Dir_Err = "fail to get user home directory path"

	// execute method
	_, installDirErr := GetConanEngineInstallDir()

	// confirm error is set
	if errors.Is(installDirErr, nil) {
		t.Error("Expected error but it was nil")
	}

	// verify paths match
	expectedErrMsgPrefix := INITIALIZE_ERR_MSG_GET_ENGINE_INSTALL_DIR_FAIL

	if !strings.HasPrefix(installDirErr.Error(), expectedErrMsgPrefix) {
		t.Errorf("Expected error message to have prefix.\nExpected Prefix:\n %v\nActual: \n%v\n",
			expectedErrMsgPrefix, installDirErr)
	}

	// reset
	Reset_TestInitialize_GlobalVars()
}

func TestInitalize_GetConanEngineInstallDir_Success_DefaultDir(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create mock executable
	CreateConanConfigFile(conanEngineInstallDir, "engine.exe", "mock engine executable - different exe name", t)

	// set global var to path with mock executable
	TestInitialize_ConanEngine_Exe_Path = conanEngineInstallDir

	// set global var to test user home directory
	userHomeDir := slttestlib.TempDir(t)
	TestInitialize_ConanHome_Dir = userHomeDir

	// execute method
	installDir, installDirErr := GetConanEngineInstallDir()

	// confirm error is not set
	if installDirErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", installDirErr)
	}

	// verify paths match
	expectedDirPath := filepath.Join(userHomeDir, SLT_CONAN_ENGINE_DEFAULT_INSTALL_PATH)
	if !strings.EqualFold(expectedDirPath, installDir) {
		t.Errorf("Expected paths to match.\nExpected:\n %v\nActual: \n%v\n",
			expectedDirPath, installDir)
	}

	// reset
	Reset_TestInitialize_GlobalVars()
}

func TestInitalize_GetConanEngineInstallDir_Success_ExePathFound(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create mock executable
	exeFilename := "conan_engine"
	exePath := filepath.Join(conanEngineInstallDir, exeFilename)
	CreateConanConfigFile(conanEngineInstallDir, exeFilename, "mock conan_engine execuable", t)

	// set global var to path with mock executable
	TestInitialize_ConanEngine_Exe_Path = exePath

	// execute method
	installDir, installDirErr := GetConanEngineInstallDir()

	// confirm error is not set
	if installDirErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", installDirErr)
	}

	// verify paths match
	if !strings.EqualFold(conanEngineInstallDir, installDir) {
		t.Errorf("Expected paths to match.\nExpected:\n %v\nActual: \n%v\n",
			conanEngineInstallDir, installDir)
	}

	// reset
	Reset_TestInitialize_GlobalVars()
}

func TestInitalize_IsSourceConanConfigFilesSetUp_Fail_MissingSrcDir_MissingZip(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// execute method - success result
	result := IsSourceConanConfigFilesSetUp(conanEngineInstallDir)

	// verify result == false
	if result {
		t.Error("Expected result to be true, but was false")
	}
}

func TestInitalize_IsSourceConanConfigFilesSetUp_Fail_MissingSrcDir_HasZip(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create mock ZIP
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	result := IsSourceConanConfigFilesSetUp(conanEngineInstallDir)

	// verify result == false
	if result {
		t.Error("Expected result to be true, but was false")
	}
}

func TestInitalize_IsSourceConanConfigFilesSetUp_Fail_SrcDirMissingFiles_HasZip(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// MISSING: simulate missing required file - remove files cmd_slt.py & cmd_slt.py.timestamp
	cmdSltPyFile := filepath.Join(sourceDir, "extensions", "commands", "cmd_slt.py")
	rmFileErr := os.Remove(cmdSltPyFile)
	if rmFileErr != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile)
	}
	rmFileErr = os.Remove(cmdSltPyFile + INITIALIZE_TIMESTAMP_FILE_EXT)
	if rmFileErr != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}

	// create mock ZIP
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	result := IsSourceConanConfigFilesSetUp(conanEngineInstallDir)

	// verify result == false
	if result {
		t.Error("Expected result to be true, but was false")
	}
}

func TestInitalize_IsSourceConanConfigFilesSetUp_Success_HasSrcDir_HasZip(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// create mock ZIP
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	result := IsSourceConanConfigFilesSetUp(conanEngineInstallDir)

	// verify result == true
	if !result {
		t.Error("Expected result to be true, but was false")
	}
}

func TestInitalize_IsSourceConanConfigFilesSetUp_Success_SourceDirHasOldConfigFiles(t *testing.T) {
	// MCUDT-38668 redeploy source conan config files in cache at ~/.silabs/slt/engines/conan/slt-conan-config
	// when they are older than engine timestamp

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "20250207161407000000336" // old source timestamp
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// newer engine timestamp
	conanConfigFilesTimestamp = "20260207161407000000336"

	// create mock ZIP
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	result := IsSourceConanConfigFilesSetUp(conanEngineInstallDir)

	// verify result == false
	if result {
		t.Error("Expected result to be false, but was true")
	}

	// unset global variable
	conanConfigFilesTimestamp = "0"
}

func TestInitalize_IsSourceTimestampInvalid_Error_InvalidEngineTimestamp(t *testing.T) {
	// MCUDT-38668 redeploy source conan config files in cache at ~/.silabs/slt/engines/conan/slt-conan-config
	// when they are older than engine timestamp

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "20250207161407000000336" // old source timestamp
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// invalid engine timestamp
	conanConfigFilesTimestamp = "ABC"

	// create mock ZIP
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	sourceFileWithTimestamp := filepath.Join(sourceDir, "global.conf"+INITIALIZE_TIMESTAMP_FILE_EXT)
	result := IsSourceTimestampInvalid(sourceFileWithTimestamp)

	// verify result == true
	if !result {
		t.Error("Expected result to be true, but was false")
	}

	// unset global variable
	conanConfigFilesTimestamp = "0"
}

func TestInitalize_IsSourceTimestampInvalid_Error_InvalidSourceTimestamp(t *testing.T) {
	// MCUDT-38668 redeploy source conan config files in cache at ~/.silabs/slt/engines/conan/slt-conan-config
	// when they are older than engine timestamp

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "ABC" // invalid source timestamp
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// newer engine timestamp
	conanConfigFilesTimestamp = "20260207161407000000336"

	// create mock ZIP
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	sourceFileWithTimestamp := filepath.Join(sourceDir, "global.conf"+INITIALIZE_TIMESTAMP_FILE_EXT)
	result := IsSourceTimestampInvalid(sourceFileWithTimestamp)

	// verify result == true
	if !result {
		t.Error("Expected result to be true, but was false")
	}

	// unset global variable
	conanConfigFilesTimestamp = "0"
}

func TestInitalize_IsSourceTimestampInvalid_Success_SameSourceTimestamp(t *testing.T) {
	// MCUDT-38668 redeploy source conan config files in cache at ~/.silabs/slt/engines/conan/slt-conan-config
	// when they are older than engine timestamp

	//same timestamp
	timestamp := "20260207161407000000336"

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := timestamp // same source timestamp
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// same engine timestamp
	conanConfigFilesTimestamp = timestamp

	// create mock ZIP
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	sourceFileWithTimestamp := filepath.Join(sourceDir, "global.conf"+INITIALIZE_TIMESTAMP_FILE_EXT)
	result := IsSourceTimestampInvalid(sourceFileWithTimestamp)

	// verify result == false
	if result {
		t.Error("Expected result to be false, but was true")
	}

	// unset global variable
	conanConfigFilesTimestamp = "0"
}

func TestInitalize_IsSourceTimestampInvalid_Skip_InvalidFilepath(t *testing.T) {
	t.Run("empty path", func(t *testing.T) {
		result := IsSourceTimestampInvalid("")
		if result {
			t.Error("Expected false but was true for empty path")
		}
	})

	sourceDir := slttestlib.TempDir(t)
	t.Run("directory path", func(t *testing.T) {
		result := IsSourceTimestampInvalid(sourceDir)
		if result {
			t.Error("Expected false but was true for directory path")
		}
	})
}

func TestInitalize_GetConfigFileTimestampValue_Success_ValidTimestamp(t *testing.T) {

	// create timestamp file
	sourceDir := slttestlib.TempDir(t)
	timestampFilename := "global.conf" + INITIALIZE_TIMESTAMP_FILE_EXT
	customContent := "20260207161407000000336"
	CreateConanConfigFile(sourceDir, timestampFilename, customContent, t)

	// execute method - success result
	sourceFileWithTimestamp := filepath.Join(sourceDir, timestampFilename)
	timestampValue, tmstmpErr := getConfigFileTimestampValue(sourceFileWithTimestamp)

	if tmstmpErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", tmstmpErr)
	}

	// verify result
	var expectedValue float64 = 20260207161407000000336
	if timestampValue != expectedValue {
		t.Errorf("Expected timestamp value to match. Expected: %v / Actual: %v\n", expectedValue, timestampValue)
	}

	// unset global variable
	conanConfigFilesTimestamp = "0"
}

func TestInitalize_SetUpSourceConanConfigFiles_Fail_InvalidPath(t *testing.T) {
	conanEngineInstallDir := ""

	// execute method
	_, setUpErr := SetUpSourceConanConfigFiles(conanEngineInstallDir)

	if errors.Is(setUpErr, nil) {
		t.Error("Expected error but it was nil")
	}

	errMsg := fmt.Sprintf(ERR_MSG_NO_CONFIG_RESOURCES_FOUND, conanEngineInstallDir)
	expectedErr := fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED, errMsg)

	if !strings.EqualFold(expectedErr.Error(), setUpErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %v\nActual: %v\n",
			expectedErr, setUpErr)
	}
}

func TestInitalize_SetUpSourceConanConfigFiles_Fail_HasSrcDir_MissingZip(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	configZipPath := filepath.Join(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME)

	// execute method - result in error failing to extract from mock slt_conan_config.zip
	_, setUpErr := SetUpSourceConanConfigFiles(conanEngineInstallDir)

	if errors.Is(setUpErr, nil) {
		t.Error("Expected error but it was nil")
	}

	errMsg := fmt.Sprintf(INITIALIZE_ERR_MSG_MISSING_CONFIG_ZIP_PATH, configZipPath)
	expectedErr := fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED, errMsg)
	if expectedErr.Error() != setUpErr.Error() {
		t.Errorf("Expected error message to match.\nExpected: %v\nActual: %v\n",
			expectedErr, setUpErr)
	}
}

func TestInitalize_SetUpSourceConanConfigFiles_Success_MissingSrcDir_HasZip(t *testing.T) {
	// create test directory for resources
	conanEngineInstallDir := slttestlib.TempDir(t)

	// define config file content
	isIncludeTimestampFiles := false
	configFilenamesArr := GetConanConfigResourcesPaths(conanEngineInstallDir, isIncludeTimestampFiles)
	configFilesContentArr := GetConanConfigResourcesContents()
	timestampValue := "456"

	// organize content for ZIP
	zipContents := []ZipContent{}
	for index, cfgFilePath := range configFilenamesArr {
		cfgFilename, cfgFilenameErr := filepath.Rel(conanEngineInstallDir, cfgFilePath)
		if cfgFilenameErr != nil {
			t.Errorf("Error getting relative path for config file. Error: %v\n", cfgFilenameErr)
		}
		cfgFileContent := ZipContent{Filename: cfgFilename, FileContent: configFilesContentArr[index]}
		zipContents = append(zipContents, cfgFileContent)
		timestampContent := ZipContent{Filename: cfgFilename + INITIALIZE_TIMESTAMP_FILE_EXT,
			FileContent: timestampValue}
		zipContents = append(zipContents, timestampContent)
	}
	// create ZIP file
	_, createZipErr := CreateZip(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, &zipContents)
	if createZipErr != nil {
		t.Errorf("%v", createZipErr)
	}

	// execute method - success result
	_, setUpErr := SetUpSourceConanConfigFiles(conanEngineInstallDir)

	// confirm no error
	if setUpErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", setUpErr)
	}

	// confirm source dir has all required files
	isSrcDirSetUp := IsSourceConanConfigFilesSetUp(conanEngineInstallDir)

	if !isSrcDirSetUp {
		t.Error("Expected source dir to be set up.\n")
	}
}

func TestInitalize_SetUpSourceConanConfigFiles_Success_HasSrcDir_HasZip(t *testing.T) {

	conanEngineInstallDir := slttestlib.TempDir(t)

	// create source dir with config files
	sourceDir := filepath.Join(conanEngineInstallDir, CONAN_CFG_SOURCE_DIRNAME)
	mkdirErr := os.MkdirAll(sourceDir, os.ModePerm)
	if mkdirErr != nil {
		t.Errorf("failed to make source config dir. Error: %v\n", mkdirErr)
	}
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(sourceDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// create mock ZIP
	//mockZip := filepath.Join(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME)
	CreateConanConfigFile(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME, "ZIP file with conan config files", t)

	// execute method - success result
	actualDir, setUpErr := SetUpSourceConanConfigFiles(conanEngineInstallDir)

	if setUpErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", setUpErr)
	}

	// verify paths match
	if !strings.HasPrefix(sourceDir, actualDir) {
		t.Errorf("Expected source dir paths to match.\nExpected: %v\nActual: %v\n",
			sourceDir, actualDir)
	}
}

func TestInitalize_IsUpdateConfigFileRequired_Fail_InvalidPaths(t *testing.T) {
	// empty file path
	sourceTimestampPath := ""
	targetTimestampPath := ""

	// execute method to test behavior
	result := IsUpdateConfigFileRequired(sourceTimestampPath, targetTimestampPath)

	if !result {
		t.Error("Expected result to be true since both timestamp paths are empty, but was false")
	}

	// path to non-existent files
	configDir := slttestlib.TempDir(t)
	sourceTimestampPath = filepath.Join(configDir, "source.timestamp")
	targetTimestampPath = filepath.Join(configDir, "target.timestamp")

	result = IsUpdateConfigFileRequired(sourceTimestampPath, targetTimestampPath)

	if !result {
		t.Error("Expected result to be true since both timestamp paths are empty, but was false")
	}

}

func TestInitalize_IsUpdateConfigFileRequired_Fail_InvalidTimestamps(t *testing.T) {

	// source
	configDir := slttestlib.TempDir(t)
	sourceFilename := "source.timestamp"
	sourceTimestampPath := filepath.Join(configDir, sourceFilename)
	CreateConanConfigFile(configDir, sourceFilename, "ABC", t)

	// target
	targetFilename := "target.timestamp"
	targetTimestampPath := filepath.Join(configDir, targetFilename)
	CreateConanConfigFile(configDir, targetFilename, "ABC", t)

	// expect true returned because of error due to invalid source timestamp value
	result := IsUpdateConfigFileRequired(sourceTimestampPath, targetTimestampPath)

	if !result {
		t.Error("Expected result to be true due to invalid source timestamp value, but was false")
	}

	// set valid value
	CreateConanConfigFile(configDir, sourceFilename, "456", t)

	// expect true returned because of error due to invalid target timestamp value
	result = IsUpdateConfigFileRequired(sourceTimestampPath, targetTimestampPath)

	if !result {
		t.Error("Expected result to be true due to invalid target timestamp value, but was false")
	}
}

func TestInitalize_IsUpdateConfigFileRequired_Success_ValidTimestamps(t *testing.T) {

	// source
	configDir := slttestlib.TempDir(t)
	sourceFilename := "source.timestamp"
	sourceTimestampPath := filepath.Join(configDir, sourceFilename)
	CreateConanConfigFile(configDir, sourceFilename, "456", t)

	// target
	targetFilename := "target.timestamp"
	targetTimestampPath := filepath.Join(configDir, targetFilename)
	CreateConanConfigFile(configDir, targetFilename, "123", t)

	// true == source(large) > target(small)
	result := IsUpdateConfigFileRequired(sourceTimestampPath, targetTimestampPath)

	if !result {
		t.Error("Expected result to be true because source > target, but was false")
	}

	// reverse values. false == target(small) > source (large)
	result = IsUpdateConfigFileRequired(targetTimestampPath, sourceTimestampPath)

	if result {
		t.Error("Expected result to be false because target > source, but was false")
	}

}

func TestInitalize_GetConfigFileTimestampValue_Fail_EmptyPath(t *testing.T) {
	// empty file path
	timestampFilePath := ""

	// execute method to test behavior
	_, valueErr := getConfigFileTimestampValue(timestampFilePath)

	if errors.Is(valueErr, nil) {
		t.Error("Expected error to be returned, but was nil")
	}

	if !strings.EqualFold(valueErr.Error(), INITIALIZE_ERR_MSG_INVALID_TIMESTAMP_PATH) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %v\n",
			INITIALIZE_ERR_MSG_INVALID_TIMESTAMP_PATH, valueErr)
	}
}

func TestInitalize_GetConfigFileTimestampValue_Fail_InvalidPath(t *testing.T) {
	sourceConfigDir := slttestlib.TempDir(t)

	// path to non-existent file
	timestampFilePath := filepath.Join(sourceConfigDir, "global.conf.timestamp")

	// execute method to test behavior
	_, valueErr := getConfigFileTimestampValue(timestampFilePath)

	if errors.Is(valueErr, nil) {
		t.Error("Expected error to be returned, but was nil")
	}

	if !strings.Contains(valueErr.Error(), INITIALIZE_ERR_MSG_FAIL_READ_TIMESTAMP) {
		t.Errorf("Expected error message to contain expected error.\nExpected: %s\nActual: %v\n",
			INITIALIZE_ERR_MSG_FAIL_READ_TIMESTAMP, valueErr)
	}
}

func TestInitalize_GetConfigFileTimestampValue_Fail_InvalidValue(t *testing.T) {
	sourceConfigDir := slttestlib.TempDir(t)

	// path to timestamp file
	timestampFilePath := filepath.Join(sourceConfigDir, "global.conf.timestamp")

	// create file with non-float value
	CreateConanConfigFile(sourceConfigDir, "global.conf.timestamp", "ABC", t)

	// execute method to test behavior
	_, valueErr := getConfigFileTimestampValue(timestampFilePath)

	if errors.Is(valueErr, nil) {
		t.Error("Expected error to be returned, but was nil")
	}

	if !strings.Contains(valueErr.Error(), INITIALIZE_ERR_MSG_FAIL_CONVERT_TIMESTAMP) {
		t.Errorf("Expected error message to contain cause.\nExpected: %s\nActual: %v\n",
			INITIALIZE_ERR_MSG_FAIL_CONVERT_TIMESTAMP, valueErr)
	}
}

func TestInitalize_GetConfigFileTimestampValue_Success_ValidValue(t *testing.T) {
	sourceConfigDir := slttestlib.TempDir(t)

	// path to timestamp file
	timestampFilePath := filepath.Join(sourceConfigDir, "global.conf.timestamp")

	// create file with numerical timestamp value
	CreateConanConfigFile(sourceConfigDir, "global.conf.timestamp", "20250322151000", t)

	// execute method to test behavior
	value, valueErr := getConfigFileTimestampValue(timestampFilePath)

	if valueErr != nil {
		t.Errorf("Expected error to be nil, but was not. Error: %v\n", valueErr)
	}

	// confirm expected value
	expectedValue := float64(20250322151000)
	if value != expectedValue {
		t.Errorf("Expected timestamp values to match.\nExpected: %f\nActual: %f\n",
			expectedValue, value)
	}
}

func TestInitialize_DownloadConfigZipFileWithVerification_Fail_InvalidEngineDirPath(t *testing.T) {
	conanEngineInstallDir := ""
	url := ""
	hashUrl := ""

	// execute method to test behavior
	err := DownloadConfigZipFileWithVerification(conanEngineInstallDir, url, hashUrl)

	if errors.Is(err, nil) {
		t.Error("Expected error, but was nil")
	}

	if !strings.EqualFold(err.Error(), INITIALIZE_ERR_MSG_ENGINE_PATH_EMPTY) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %v\n",
			INITIALIZE_ERR_MSG_ENGINE_PATH_EMPTY, err)
	}
}

func TestInitialize_DownloadConfigZipFileWithVerification_Fail_InvalidURL(t *testing.T) {
	conanEngineInstallDir := slttestlib.TempDir(t)
	url := ""
	urlHash := ""

	// execute method to test behavior
	err := DownloadConfigZipFileWithVerification(conanEngineInstallDir, url, urlHash)

	if errors.Is(err, nil) {
		t.Error("Expected error, but was nil")
	}

	if !strings.EqualFold(err.Error(), INITIALIZE_ERR_MSG_NO_CONFIG_ZIP_URL) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %v\n",
			INITIALIZE_ERR_MSG_NO_CONFIG_ZIP_URL, err)
	}

	url = "https://domain.com"
	err = DownloadConfigZipFileWithVerification(conanEngineInstallDir, url, urlHash)

	if errors.Is(err, nil) {
		t.Error("Expected error, but was nil")
	}

	if !strings.EqualFold(err.Error(), INITIALIZE_ERR_MSG_NO_CONFIG_ZIP_URL) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %v\n",
			INITIALIZE_ERR_MSG_NO_CONFIG_ZIP_URL, err)
	}

	Reset_TestInitialize_GlobalVars()
}

func TestInitialize_DownloadConfigZipFileWithVerification_Fail_ZipHttpError(t *testing.T) {
	conanEngineInstallDir := slttestlib.TempDir(t)
	//TestInitialize_ConanHome_Cfg_URL_Enabled = true
	configZipMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("ABC"))
	}))

	defer configZipMockServer.Close()
	configZipHashMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("HashValue"))
	}))

	defer configZipHashMockServer.Close()

	// execute method to test behavior
	err := DownloadConfigZipFileWithVerification(conanEngineInstallDir,
		configZipMockServer.URL, configZipHashMockServer.URL)

	if errors.Is(err, nil) {
		t.Error("Expected error, but was nil")
	}
	expectedErrSubstring := "returned HTTP response: 400 Bad Request"
	if !strings.Contains(err.Error(), expectedErrSubstring) {
		t.Errorf("Expected error message did not contain error substring.\nExpected Substring: %s\nActual: %v\n",
			expectedErrSubstring, err)
	}

	Reset_TestInitialize_GlobalVars()
}

func TestInitialize_DownloadConfigZipFileWithVerification_Fail_ZipHashHttpError(t *testing.T) {
	conanEngineInstallDir := slttestlib.TempDir(t)
	//TestInitialize_ConanHome_Cfg_URL_Enabled = true
	zipMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ZIP file contents"))
	}))

	defer zipMockServer.Close()
	zipHashMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("ZIP HashValue"))
	}))

	defer zipHashMockServer.Close()

	// execute method to test behavior
	err := DownloadConfigZipFileWithVerification(conanEngineInstallDir,
		zipMockServer.URL, zipHashMockServer.URL)

	if errors.Is(err, nil) {
		t.Error("Expected error, but was nil")
	}
	expectedErrSubstring := "returned HTTP response: 400 Bad Request"
	if !strings.Contains(err.Error(), expectedErrSubstring) {
		t.Errorf("Expected error message did not contain error substring.\nExpected Substring: %s\nActual: %v\n",
			expectedErrSubstring, err)
	}

	Reset_TestInitialize_GlobalVars()
}

func TestInitialize_DownloadConfigZipFileWithVerification_Fail_InvalidZipHash(t *testing.T) {
	conanEngineInstallDir := slttestlib.TempDir(t)
	zipHashLocal := "E535AD32A0E2E9852EEEC14742CC7BF0D0E8CDBE387B20A2151A14F568A51D16"
	zipHashFromServer := "ABCDEFGHIJKLMMOPQRSTUVWXYZ123456789"
	zipPath := filepath.Join(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME)

	zipMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ZIP file contents"))
	}))

	defer zipMockServer.Close()
	zipHashMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(zipHashFromServer)) // incorrect hash
	}))

	defer zipHashMockServer.Close()

	// execute method to test behavior
	err := DownloadConfigZipFileWithVerification(conanEngineInstallDir,
		zipMockServer.URL, zipHashMockServer.URL)

	// expect error
	if errors.Is(err, nil) {
		t.Error("Expected error, but was nil")
	}

	// confirm error
	expectedErrMsg := fmt.Sprintf(INITIALIZE_ERR_MSG_VERIFY_CHECKSUM_MISTMATCH,
		strings.ToLower(zipHashFromServer), strings.ToLower(zipHashLocal), zipPath)
	if !strings.HasPrefix(err.Error(), expectedErrMsg) {
		t.Errorf("Expected error message did not contain error prefix.\nExpected: %s\nActual: %v\n",
			expectedErrMsg, err)
	}

	Reset_TestInitialize_GlobalVars()
}

func TestInitialize_DownloadConfigZipFileWithVerification_Success_ValidZipDownload(t *testing.T) {
	conanEngineInstallDir := slttestlib.TempDir(t)
	//TestInitialize_ConanHome_Cfg_URL_Enabled = true
	zipMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ZIP file contents")) // <= file named slt_conan_config.zip has this content
	}))

	defer zipMockServer.Close()
	zipHashMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Define the mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("E535AD32A0E2E9852EEEC14742CC7BF0D0E8CDBE387B20A2151A14F568A51D16")) // correct hash for slt_conan_config.zip
	}))

	defer zipHashMockServer.Close()

	// execute method to test behavior
	err := DownloadConfigZipFileWithVerification(conanEngineInstallDir,
		zipMockServer.URL, zipHashMockServer.URL)

	if err != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", err)
	}
	expectedZipPath := filepath.Join(conanEngineInstallDir, CONAN_CFG_ZIP_FILENAME)
	if !IsFileExists(expectedZipPath) {
		t.Errorf("Expected zip file to exists, but did not.\nExpected ZIP Path: %s\n",
			expectedZipPath)
	}

	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test: test error when no hash file exists in verifyResourceChecksum()
*/
func TestInitialize_VerifyResourceChecksum_Error_NoHashFile(t *testing.T) {
	resourcePath := ""
	resourcePathHashFile := ""

	_, verifyStatusErr := verifyResourceChecksum(resourcePath, resourcePathHashFile)

	// confirm error for hash file
	verifyErrMsg := "no such file or directory"
	if IsWindowsOS() {
		verifyErrMsg = "The system cannot find the file specified."
	}
	if errors.Is(verifyStatusErr, nil) || (verifyStatusErr != nil && !strings.HasSuffix(verifyStatusErr.Error(), verifyErrMsg)) {
		t.Errorf("Expected make Temp Dir error to match. Expected Suffix:%s\nActual: %s\n", verifyErrMsg, verifyStatusErr.Error())
	}
}

/*
Unit Test: test error when no resource file exists in verifyResourceChecksum()
*/
func TestInitialize_VerifyResourceChecksum_Error_NoResourceFile(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	resourcePath := filepath.Join(tempDir, "global.conf")
	resourcePathHashFile := filepath.Join(tempDir, "global.conf.sha256")
	// create hash file for Conan config file global.conf
	writeFileConfigFileErr := os.WriteFile(resourcePathHashFile, []byte("abc"), 0775)

	// check for errors creating file
	if writeFileConfigFileErr != nil {
		t.Errorf("Failed to create test has file: %s", resourcePathHashFile)
	}

	_, verifyStatusErr := verifyResourceChecksum(resourcePath, resourcePathHashFile)

	// confirm error for resource file that does not exist
	verifyErrMsg := "no such file or directory"
	if IsWindowsOS() {
		verifyErrMsg = "The system cannot find the file specified."
	}
	if errors.Is(verifyStatusErr, nil) || (verifyStatusErr != nil && !strings.HasSuffix(verifyStatusErr.Error(), verifyErrMsg)) {
		t.Errorf("Expected make Temp Dir error to match. Expected Suffix:%s\nActual: %s\n", verifyErrMsg, verifyStatusErr.Error())
	}
}

/*
Unit Test: test error when checksum does not match in verifyResourceChecksum()
*/
func TestInitialize_VerifyResourceChecksum_Error_ChecksumNoMatch(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	// create resource file for Conan config file global.conf
	resourcePath := filepath.Join(tempDir, "global.conf")
	writeFileConfigFileErr := os.WriteFile(resourcePath, []byte("core:default_profile=gcc-arm"), 0775)
	if writeFileConfigFileErr != nil {
		t.Errorf("Failed to create test has file: %s", resourcePath)
	}

	// create hash file with invalid checksum has for Conan config file global.conf
	resourcePathHashFile := filepath.Join(tempDir, "global.conf.sha256")
	writeFileConfigFileErr = os.WriteFile(resourcePathHashFile, []byte("abcdefghijklmnopqrstuvwxyz"), 0775)
	if writeFileConfigFileErr != nil {
		t.Errorf("Failed to create test has file: %s", resourcePathHashFile)
	}

	_, verifyStatusErr := verifyResourceChecksum(resourcePath, resourcePathHashFile)

	// confirm error for resource file that does not exist
	verifyErrMsg := "SHA256 checksum for resource file"
	if errors.Is(verifyStatusErr, nil) || (verifyStatusErr != nil && !strings.HasPrefix(verifyStatusErr.Error(), verifyErrMsg)) {
		t.Errorf("Expected error for no match of checksum hash. Expected Error Msg Prefix:%s\nActual Error Msg: %s\n", verifyErrMsg, verifyStatusErr.Error())
	}
}

/*
Unit Test: test success when checksum does match in verifyResourceChecksum()
*/
func TestInitialize_VerifyResourceChecksum_Success_ChecksumMatch(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	// create resource file for Conan config file global.conf
	resourcePath := filepath.Join(tempDir, "global.conf")
	writeFileConfigFileErr := os.WriteFile(resourcePath, []byte("core:default_profile=gcc-arm"), 0775)
	if writeFileConfigFileErr != nil {
		t.Errorf("Failed to create test has file: %s", resourcePath)
	}

	// create hash file with invalid checksum has for Conan config file global.conf
	resourcePathHashFile := filepath.Join(tempDir, "global.conf.sha256")
	writeFileConfigFileErr = os.WriteFile(resourcePathHashFile, []byte("6b4fc7fef7d8ad052cc4510623c962a04950c32bf8ba7b8ff852a9ce4e170408"), 0775)
	if writeFileConfigFileErr != nil {
		t.Errorf("Failed to create test has file: %s", resourcePathHashFile)
	}

	verifyStatus, verifyStatusErr := verifyResourceChecksum(resourcePath, resourcePathHashFile)

	// confirm no error for resource file checksum match
	if verifyStatusErr != nil {
		t.Errorf("Expected nil error for matching checksum hash. Error Msg: %v\n", verifyStatusErr)
	}

	if !verifyStatus {
		t.Error("Expected true result for matching checksum hash, but false result")
	}
}

/*
Unit Test: test error when source file is invalid for copyConanConfigFile()
*/
func TestInitialize_copyConanConfigFile_Error_InvalidSourceFile(t *testing.T) {
	sourceFile := ""
	destFile := ""
	var statusOutput strings.Builder

	copyError := copyConanConfigFile(sourceFile, destFile, &statusOutput)

	// confirm error for resource file that does not exist
	copyErrMsg := "no such file or directory"
	if IsWindowsOS() {
		copyErrMsg = "The system cannot find the file specified."
	}
	if errors.Is(copyError, nil) || (copyError != nil && !strings.HasSuffix(copyError.Error(), copyErrMsg)) {
		t.Errorf("Expected error for no match of checksum hash. Expected Error Msg Prefix:%s\nActual Error Msg: %s\n", copyErrMsg, copyError.Error())
	}
}

/*
Unit Test: test error when destination file is invalid for copyConanConfigFile()
*/
func TestInitialize_copyConanConfigFile_Error_InvalidDestFile(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	sourceFile := filepath.Join(tempDir, "sourceFile.txt")
	destFile := ""
	var statusOutput strings.Builder

	copyError := copyConanConfigFile(sourceFile, destFile, &statusOutput)

	// confirm error for resource file that does not exist
	copyErrMsg := "no such file or directory"
	if IsWindowsOS() {
		copyErrMsg = "The system cannot find the file specified."
	}
	if errors.Is(copyError, nil) || (copyError != nil && !strings.HasSuffix(copyError.Error(), copyErrMsg)) {
		t.Errorf("Expected error for no match of checksum hash. Expected Error Msg Prefix:%s\nActual Error Msg: %s\n", copyErrMsg, copyError.Error())
	}
}

/*
Unit Test: test success of copy source file to destination file for copyConanConfigFile()
*/
func TestInitialize_copyConanConfigFile_Success_CopyDestFile(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	sourceFile := filepath.Join(tempDir, "sourceFile.txt")
	destFile := filepath.Join(tempDir, "destFile.txt")
	var statusOutput strings.Builder

	sourceFileContents := "core:default_profile=gcc-arm"
	writeFileErr := os.WriteFile(sourceFile, []byte(sourceFileContents), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create source file: %s", sourceFile)
	}

	copyError := copyConanConfigFile(sourceFile, destFile, &statusOutput)

	// confirm no error for copy file
	if copyError != nil {
		t.Errorf("Expected no error for copy file.\nSourceFile: %s\nDestFile: %s\nError: %s\n", sourceFile, destFile, copyError)
	}

	destFileContents, destFileReadErr := os.ReadFile(destFile)
	if destFileReadErr != nil {
		t.Errorf("Error reading dest file contents.\nDestFile: %s\nError: %s\n", destFile, destFileReadErr)
	}

	if len(destFileContents) == 0 {
		t.Errorf("Expected dest file size to be greater than zero bytes.\nDestFile: %s\n", destFile)
	}

	if !strings.EqualFold(sourceFileContents, string(destFileContents)) {
		t.Errorf("Source file and dest file contents did NOT match.\nSourceFileContents: '%s'\nDestFileContents: '%s'\n", sourceFileContents, destFileContents)
	}

	if statusOutput.Len() == 0 {
		t.Error("Expected statusOutput size to be greater than zero bytes.")
	}
	expectedStatusOutput := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, destFile)
	if !strings.EqualFold(expectedStatusOutput, statusOutput.String()) {
		t.Errorf("Expected and actual statusOutput contents did NOT match.\nExpected: '%s'\nActual: '%s'\n", expectedStatusOutput, statusOutput.String())
	}
}

/*
Unit Test: test error when cannot be found message from cmd output for executeConanDisableRemoteCmd()

NB: The difference from this method and next one is error message is from stdout
returned by command.
*/
func TestInitialize_executeConanDisableRemoteCmd_Error_CannotBeFoundMsg(t *testing.T) {
	CONAN_TESTS_RUNNING = true

	// set env vars used to control flow of logic within
	// GetConanExePathFromSltInstallation()
	testRemoteDisable := CreateDefaultTestRemoteDisable()
	(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = "capture args error"
	(*testRemoteDisable).TestRemotesDisable_CmdArgs = "capture args"
	(*testRemoteDisable).TestRemotesDisable_CmdOutputStatus = "capture output"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote disable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := "ERROR: Remote 'gsdk-conan-production' " + REMOTE_DISABLE_MSG_DOES_NOT_EXIST
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "disable", "--remote", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe remote disable -f json <remoteName>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStdout_Logger,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStderr_Logger,
		&RemoteDisableProgressStdoutWriters,
		&RemoteDisableProgressStderrWriters)
	// set cmd output indicating that remote already exists
	//TestRoot_ExecuteConanCmd_Cmd1_Output = "ERROR: Remote 'gsdk-conan-production' can't be found or is disabled"

	// set input for method
	aRemote := ConanRemote{Name: "gsdk-conan-production", Url: "http://path/to/conan/repo", Verify_ssl: true, Enabled: nil}

	// execute cmd to test behavior
	actualOutput := executeConanDisableRemoteCmd(aRemote)

	// verify correct output
	expectedOutput := REMOTE_ENABLE_TRUE

	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: %s\nActual Output: %s\n", expectedOutput, actualOutput)
	}

	// 5. clear out env vars
	TestRoot_ExecuteConanCmd_Cmd1_Output = ""
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test: test error when cannot be found error from for executeConanDisableRemoteCmd()

NB: The difference from this method and previous one is error message is from error
returned by command.
*/
func TestInitialize_executeConanDisableRemoteCmd_Error_CannotBeFoundErr(t *testing.T) {
	CONAN_TESTS_RUNNING = true

	// set cmd output indicating that remote already exists
	testRemoteDisable := CreateDefaultTestRemoteDisable()
	(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = "capture args error"
	(*testRemoteDisable).TestRemotesDisable_CmdArgs = "capture args"
	(*testRemoteDisable).TestRemotesDisable_CmdOutputStatus = "capture output"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote disable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := "ERROR: Remote 'gsdk-conan-production' " + REMOTE_DISABLE_MSG_DOES_NOT_EXIST
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "disable", "--remote", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe remote disable -f json <remoteName>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStdout_Logger,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStderr_Logger,
		&RemoteDisableProgressStdoutWriters,
		&RemoteDisableProgressStderrWriters)
	// set input for method
	aRemote := ConanRemote{Name: "gsdk-conan-production", Url: "http://path/to/conan/repo", Verify_ssl: true, Enabled: nil}

	// execute cmd to test behavior
	actualOutput := executeConanDisableRemoteCmd(aRemote)

	// verify correct output from command
	expectedOutput := REMOTE_ENABLE_TRUE

	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: %s\nActual Output: %s\n", expectedOutput, actualOutput)
	}

	// 5. clear out env vars
	TestRoot_ExecuteConanCmd_Cmd1_Error = ""
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test: test success when remote is disabled successfully for executeConanDisableRemoteCmd()
*/
func TestInitialize_executeConanDisableRemoteCmd_Success_RemoteDisabledMsg(t *testing.T) {
	CONAN_TESTS_RUNNING = true

	// set cmd output indicating that remote already exists
	testRemoteDisable := CreateDefaultTestRemoteDisable()
	(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = "capture args error"
	(*testRemoteDisable).TestRemotesDisable_CmdArgs = "capture args"
	(*testRemoteDisable).TestRemotesDisable_CmdOutputStatus = "capture output"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote disable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"disabled": true
		}
	]`
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "disable", "--remote", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe remote disable -f json <remoteName>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStdout_Logger,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStderr_Logger,
		&RemoteDisableProgressStdoutWriters,
		&RemoteDisableProgressStderrWriters)
	// set input for method
	remoteDisabled := true
	aRemote := ConanRemote{Name: "stable",
		Url:        "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
		Verify_ssl: true,
		Disabled:   &remoteDisabled}

	// execute cmd to test behavior
	actualOutput := executeConanDisableRemoteCmd(aRemote)

	// verify correct output
	expectedOutput := REMOTE_ENABLE_FALSE

	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: %s\nActual Output: %s\n", expectedOutput, actualOutput)
	}

	// 5. clear out env vars
	TestRoot_ExecuteConanCmd_Cmd1_Output = ""
	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test: test error when unknown output is returned from cmd for executeConanDisableRemoteCmd()
*/
func TestInitialize_executeConanDisableRemoteCmd_Error_UnknownOutput(t *testing.T) {
	CONAN_TESTS_RUNNING = true
	// 2. set env vars used to control flow of logic within
	// GetConanExePathFromSltInstallation()
	testRemoteDisable := CreateDefaultTestRemoteDisable()
	(*testRemoteDisable).TestRemotesDisable_BuildCmdArgsError = "capture args error"
	(*testRemoteDisable).TestRemotesDisable_CmdArgs = "capture args"
	(*testRemoteDisable).TestRemotesDisable_CmdOutputStatus = "capture output"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote disable -f json <remoteName>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := "Unknown error executing command"
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "disable", "--remote", remoteName}

	// EXECUTOR: create executor that simulates executing {conan.exe remote disable -f json <remoteName>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStdout_Logger,
		&(*testRemoteDisable).TestRemotesDisable_ProgressStderr_Logger,
		&RemoteDisableProgressStdoutWriters,
		&RemoteDisableProgressStderrWriters)
	// set cmd output indicating that remote already exists
	//TestRoot_ExecuteConanCmd_Cmd1_Output = "Unknown error executing command"

	// set input for method
	aRemote := ConanRemote{Name: "gsdk-conan-production", Url: "http://path/to/conan/repo", Verify_ssl: true, Enabled: nil}

	// execute cmd to test behavior
	actualOutput := executeConanDisableRemoteCmd(aRemote)

	// verify correct output
	expectedOutput := ""

	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: %s\nActual Output: %s\n", expectedOutput, actualOutput)
	}

	// 5. clear out env vars
	TestRoot_ExecuteConanCmd_Cmd1_Output = ""
	Reset_TestInitialize_GlobalVars()
	// clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test: test error when remote.json file is invalid for updateExistingRemotesJson()
*/
func TestInitialize_updateExistingRemotesJson_Error_InvalidInputFile(t *testing.T) {
	// execute cmd to test behavior
	var statusOutput strings.Builder
	updateError := updateExistingRemotesJson("", "", &statusOutput)

	// verify correct error message from command
	expectedErrMsg := "no such file or directory"
	if IsWindowsOS() {
		expectedErrMsg = "The system cannot find the file specified."
	}
	if !strings.HasSuffix(updateError.Error(), expectedErrMsg) {
		t.Errorf("Expected error to match.\nExpected Error Suffix: %s\nActual Error: %s\n", expectedErrMsg, updateError.Error())
	}
	// clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - updateExistingRemotesJson(): test success when no update for remote that already existsa
*/
func TestInitialize_updateExistingRemotesJson_Success_RemoteExistsNoUpdate(t *testing.T) {
	expectedRemoteName := "stable"
	expectedRemoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	isSecureRemote := true
	expectedRemoteEnabled := true

	// get path to source remotes.json in CONAN_HOME directory with conan cfg resources
	sourceConfigDir := SLT_CONAN_TEST_RESOURCES_PATH
	sourceRemotesJsonFile := filepath.Join(sourceConfigDir, "remotes.json")

	// get path to target remotes.json
	targetConfigDir := slttestlib.TempDir(t)
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(targetConfigDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	targetRemotesJsonFile := filepath.Join(targetConfigDir, "remotes.json")

	// set test global vars that point to CONAN_HOME directory
	TestInitialize_ConanHome_SetDir = true
	TestInitialize_ConanHome_DirPath = sourceConfigDir

	// set global var to capture command error output
	TestRemotesAdd_CmdOutputError = "capture add remote cmd error output"

	// execute cmd to test behavior
	var statusOutput strings.Builder
	updateExistingRemotesJson(sourceRemotesJsonFile, targetRemotesJsonFile, &statusOutput)

	// verify correct output from command
	expectedOutput := fmt.Sprintf(INITIALIZE_STATUS_MSG_REMOTE_ALREADY_EXISTS, expectedRemoteName,
		expectedRemoteUrl, isSecureRemote, expectedRemoteEnabled)
	actualOutput := strings.TrimSpace(statusOutput.String())
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: '%s'\nActual Output: '%s'\n", expectedOutput, actualOutput)
	}

	// clear out global vars
	TestInitialize_ConanHome_SetDir = false
	TestInitialize_ConanHome_DirPath = ""
	TestInitialize_Output_Status = ""
	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test: test success when remote already exists for updateExistingRemotesJson()
*/
func TestInitialize_updateExistingRemotesJson_Success_RemoteUpdate(t *testing.T) {

	// EXECUTOR #1: Set simulate {conan remote update --url <remoteURL> <remoteName>}
	stdoutSimulatedOutput1 := "" // on success, conan.exe does not provide status msg
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	expectedRemoteName := "stable"
	expectedRemoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	isSecureRemote := true
	isInsecureRemote := false
	args1 := []string{"remote", "add", "--name", expectedRemoteName, "--url", expectedRemoteUrl}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// EXECUTOR #2: Set simulate {conan remote enable -f json <remoteName>}
	stdoutSimulatedOutput2 := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput2 := ""
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"remote", "enable", expectedRemoteName}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// get path to source remotes.json in CONAN_HOME directory with conan cfg resources
	sourceConfigDir := SLT_CONAN_TEST_RESOURCES_PATH
	sourceRemotesJsonFile := filepath.Join(sourceConfigDir, "remotes.json")

	// get path to target remotes.json
	targetConfigDir := slttestlib.TempDir(t)
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(targetConfigDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	targetRemotesJsonFile := filepath.Join(targetConfigDir, "remotes.json")
	// For Target Remote: use different URL and enable status to trigger update
	targetRemotesJsonContent := `{
		"remotes": [
{
	"name": "stable",
	"url": "https://conan.silabs.net/production",
	"verify_ssl": true,
	"enabled": false
}
]
}`
	writeFileRemotesJsonErr := os.WriteFile(targetRemotesJsonFile, []byte(targetRemotesJsonContent), os.ModePerm)
	if writeFileRemotesJsonErr != nil {
		t.Errorf("Error setting up target remotes.json. Error: %v\n", writeFileRemotesJsonErr)
	}

	// set test global vars that point to CONAN_HOME directory
	TestInitialize_ConanHome_SetDir = true
	TestInitialize_ConanHome_DirPath = sourceConfigDir

	// set global var to capture command error output
	TestRemotesAdd_CmdOutputError = "capture add remote cmd error output"

	// execute cmd to test behavior
	var statusOutput strings.Builder
	updateExistingRemotesJson(sourceRemotesJsonFile, targetRemotesJsonFile, &statusOutput)

	// verify correct output from command
	expectedOutput := fmt.Sprintf(REMOTE_UPDATE_MSG_SUCCESS_ADD_TMPL, expectedRemoteName,
		expectedRemoteUrl, isSecureRemote, isInsecureRemote) + INITIALIZE_REMOTE_STATUS_DELIMITER + REMOTE_ENABLE_TRUE
	actualOutput := strings.TrimSpace(statusOutput.String())
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: '%s'\nActual Output: '%s'\n", expectedOutput, actualOutput)
	}

	// clear out global vars
	TestInitialize_ConanHome_SetDir = false
	TestInitialize_ConanHome_DirPath = ""
	TestInitialize_Output_Status = ""
	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test: test success when remote is added for updateExistingRemotesJson()
*/
func TestInitialize_updateExistingRemotesJson_Success_RemoteAdded(t *testing.T) {
	// EXECUTOR #1: set up simulated cmd {conan remote add <remoteName> <remoteURL> }
	stdoutSimulatedOutput := "" // on success, conan.exe does not provide status msg
	stderrSimulatedOutput := "" // on success, conan.exe does not provide status msg
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	expectedRemoteName := "stable"
	expectedRemoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	args := []string{"remote", "add", "--name", expectedRemoteName, "--url", expectedRemoteUrl}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// EXECUTOR #2: Set simulate {conan remote enable -f json <remoteName>}
	stdoutSimulatedOutput2 := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput2 := ""
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"remote", "enable", expectedRemoteName}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)
	// get path to remotes.json in CONAN_HOME directory with conan cfg resources
	sourceRemotesJsonFile := filepath.Join(SLT_CONAN_TEST_RESOURCES_PATH, "remotes.json")

	// get path to target remotes.json
	targetRemotesJsonContent := `{
		"remotes": [
{
	"name": "testing",
	"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-testing",
	"verify_ssl": true,
	"enabled": true
}
]
}`
	targetConfigDir := slttestlib.TempDir(t)
	CreateConanConfigFile(targetConfigDir, INITIALIZE_FILENAME_REMOTES_JSON, targetRemotesJsonContent, t)
	targetRemotesJsonFile := filepath.Join(targetConfigDir, "remotes.json")

	// set test global vars that point to CONAN_HOME directory
	TestInitialize_ConanHome_SetDir = true
	TestInitialize_ConanHome_DirPath = SLT_CONAN_TEST_RESOURCES_PATH

	// EXECUTE: execute cmd to test behavior
	var statusOutput strings.Builder
	updateExistingRemotesJson(sourceRemotesJsonFile, targetRemotesJsonFile, &statusOutput)

	// VERIFY: verify correct output from command
	expectedOutput := fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, expectedRemoteName, expectedRemoteUrl) +
		INITIALIZE_REMOTE_STATUS_DELIMITER + REMOTE_ENABLE_TRUE
	actualOutput := strings.TrimSpace(statusOutput.String())
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: '%s'\nActual Output: '%s'\n", expectedOutput, actualOutput)
	}

	// CLEAN UP: clear out env vars global vars
	TestInitialize_ConanHome_SetDir = false
	TestInitialize_ConanHome_DirPath = ""
	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test: test success when remote already exists for addConanRemote()

func TestInitialize_addConanRemote_Success_RemoteAlreadyExists(t *testing.T) {
	// SETUP: Set simulate output
	stdoutSimulatedOutput := "" // on success, conan.exe does not provide status msg
	stderrSimulatedOutput := "ERROR: Remote 'stable' already exists in remotes (use --force to continue)"
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	expectedRemoteName := "stable"
	expectedRemoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	args := []string{"remote", "add", "--name", expectedRemoteName, "--url", expectedRemoteUrl}
	//expectedOutputStrings := []string{"Executing: conan remote add zigbee https://www.silabs.com/sdk/conan/zigbee"}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// REMOTE: create remote object
	aRemote := ConanRemote{Name: expectedRemoteName, Url: expectedRemoteUrl, Verify_ssl: true, Disabled: false}

	// EXECUTE: execute cmd to test behavior
	actualOutput := addConanRemote(aRemote)

	// VERIFY: verify correct output from command
	expectedOutput := fmt.Sprintf(REMOTE_ADD_MSG_SAME_NAME_TMPL, expectedRemoteName, expectedRemoteUrl) //"Success. Remote 'stable' already exists in remotes and was not modified.\n"
	//actualOutput := strings.TrimSpace(statusOutput.String())
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: '%s'\nActual Output: '%s'\n", expectedOutput, actualOutput)
	}

	// clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()
}*/

/*
Unit Test: test success when remote is added for addConanRemote()
*/
func TestInitialize_addConanRemote_Success_RemoteAdded(t *testing.T) {
	// SETUP: Set simulated output
	stdoutSimulatedOutput := "" // on success, conan.exe does not provide status msg
	stderrSimulatedOutput := "" // on success, conan.exe does not provide status msg
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	// EXECUTOR: setup executor to simulate execution of {conan.exe remote add <args>} command
	expectedRemoteName := "stable"
	expectedRemoteUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	args := []string{"remote", "add", "--name", expectedRemoteName, "--url", expectedRemoteUrl}

	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// EXECUTOR #2: Set simulate {conan remote disable -f json <remoteName>}
	stdoutSimulatedOutput2 := fmt.Sprintf(REMOTE_DISABLE_MSG_SUCCESS_DISABLE_TMPL, expectedRemoteName)
	stderrSimulatedOutput2 := ""
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"remote", "disable", expectedRemoteName}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)
	// REMOTE: create remote object
	remoteDisabled := true
	aRemote := ConanRemote{Name: expectedRemoteName, Url: expectedRemoteUrl, Verify_ssl: true, Disabled: &remoteDisabled}

	// EXECUTE: execute cmd to test behavior
	actualOutput := addConanRemote(aRemote)

	// VERIFY: verify correct output from command
	expectedOutput := fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, expectedRemoteName, expectedRemoteUrl) +
		INITIALIZE_REMOTE_STATUS_DELIMITER + REMOTE_ENABLE_FALSE
	//actualOutput := strings.TrimSpace(statusOutput.String())
	if !strings.EqualFold(expectedOutput, actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output: '%s'\nActual Output: '%s'\n", expectedOutput, actualOutput)
	}

	// CLEAN UP: clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test: test error when conan home directory is invalid for InstallConanConfigResources()
*/
func TestInitialize_InstallConanConfigResources_Fail_InvalidHomeDir(t *testing.T) {
	// Test #1: conanHomeDir is empty
	conanHomeDir := ""
	configResourcesDir := ""
	_, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// confirm error is set
	if errors.Is(installStatusErr, nil) {
		t.Error("Expected error to be set, but it was nil")
	}

	// verify error msg
	expectedErrMsg := INITIALIZE_ERR_MSG_CONAN_HOME_DIR_EMPTY
	if !strings.EqualFold(installStatusErr.Error(), expectedErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %v\n", expectedErrMsg, installStatusErr)
	}
}

/*
Unit Test: test error when conan resources directory is invalid for InstallConanConfigResources()
*/
func TestInitialize_InstallConanConfigResources_Fail_InvalidResourcDir(t *testing.T) {

	// Test #2: configResourcesDir is empty
	conanHomeDir := "{UserHomeDir}/" + SLT_CONAN_ENGINE_DEFAULT_INSTALL_PATH
	configResourcesDir := ""

	// execute method
	_, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// confirm error is set
	if errors.Is(installStatusErr, nil) {
		t.Error("Expected error to be set, but it was nil")
	}

	// verify error msg
	expectedErrMsg := INITIALIZE_ERR_MSG_CONAN_RESOURCES_DIR_EMPTY
	if !strings.EqualFold(installStatusErr.Error(), expectedErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %v\n", expectedErrMsg, installStatusErr)
	}
}

/*
Unit Test: test success when all config files added for InstallConanConfigResources()
*/
func TestInitialize_InstallConanConfigResources_Update_ConanHomeEmpty_AddAllFiles(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// TARGET: empty {CONAN_HOME}
	conanHomeDir := slttestlib.TempDir(t)

	// SOURCE: dir with config files
	configResourcesDir := slttestlib.TempDir(t)
	customContent := "config file contents"
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// execute method
	actualOutput, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to empty conan home directory.\nError:%v\n", installStatusErr)
	}

	// create expected paths to config files in conan home directory
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, aFilepath)
		expectedOutput.WriteString(msg)
	}
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify output messages
	if !strings.EqualFold(expectedOutput.String(), actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n", expectedOutput.String(), actualOutput)
	}

	//verify config file contents
	isSkipVerifyRemotesJson := false
	isSkipVeritfyTimestamps := false
	verifyConfigFileContents(configFilepaths, conanHomeDir, configResourcesDir,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)
}

/*
Unit Test - InstallConanConfigResources(): test success when config files exist but are missing timestamp files
*/
func TestInitialize_InstallConanConfigResources_Update_ConanHomeMissingTimestamps(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	expectedRemoteName := "stable"
	expectedRemoteUrl := "https://conan.silabs.net/conan-production"
	expectedRemoteSecure := true
	expectedRemoteInsecure := false

	// EXECUTOR #1: Set simulated succcess output of {conan.exe remote update --url <remoteUrl> <remoteName>} command
	testRemoteUpdate := CreateDefaultTestRemoteUpdate()
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"remote", "add", "--name", expectedRemoteName, "--url", expectedRemoteUrl}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&(*testRemoteUpdate).TestRemotesUpdate_ProgressStdout_Logger,
		&(*testRemoteUpdate).TestRemotesUpdate_ProgressStderr_Logger,
		&RemoteUpdateProgressStdoutWriters,
		&RemoteUpdateProgressStderrWriters)

	// EXECUTOR #2: Set simulated succcess output of {conan.exe remote enable -f json <remoteName>} command
	testRemoteEnable := CreateDefaultTestRemoteEnable()
	stdoutSimulatedOutput2 := `[
		{
			"name": "stable",
			"url": "https://conan.silabs.net/conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput2 := ""
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"remote", "enable", "-f", "json", expectedRemoteName}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// TARGET: create config files but zero timestamp files
	conanHomeDir := slttestlib.TempDir(t)
	customContent := "" //use default content
	isIncludeTimestampFiles := false
	timestampValue := ""
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// SOURCE: dir with config files
	sourceRemotesJsonContent := `{
		"remotes": [
			{
				"name": "stable",
				"url": "https://conan.silabs.net/conan-production",
				"verify_ssl": true
			}
		]
	  }`
	configResourcesDir := slttestlib.TempDir(t)
	customContent = "config file contents"
	isIncludeTimestampFiles = true
	timestampValue = "123"
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(configResourcesDir, INITIALIZE_FILENAME_REMOTES_JSON, sourceRemotesJsonContent, t)

	// execute cmd to test behavior
	actualOutput, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to conan home directory.\nError:%v\n", installStatusErr)
	}
	// create expected paths to config files in conan home directory
	isIncludeTimestampFiles = true
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		if strings.EqualFold(filepath.Base(aFilepath), INITIALIZE_FILENAME_REMOTES_JSON) {
			// remotes.json
			outputMsg := fmt.Sprintf(REMOTE_UPDATE_MSG_SUCCESS_ADD_TMPL, expectedRemoteName,
				expectedRemoteUrl, expectedRemoteSecure, expectedRemoteInsecure) +
				INITIALIZE_REMOTE_STATUS_DELIMITER + REMOTE_ENABLE_TRUE

			expectedOutput.WriteString(outputMsg)
			expectedOutput.WriteString("\n")
		} else {
			// other config files
			msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, aFilepath)
			expectedOutput.WriteString(msg)
		}
	}
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify correct output from command
	if !strings.EqualFold(expectedOutput.String(), actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n", expectedOutput.String(), actualOutput)
	}

	//verify config file contents
	isSkipVerifyRemotesJson := true // skip verification since remotes were not updated and content of remotes.json will not match
	isSkipVeritfyTimestamps := false
	verifyConfigFileContents(configFilepaths, conanHomeDir, configResourcesDir,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)

	// CLEAN UP: clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()

}

/*
Unit Test - InstallConanConfigResources(): test success when target timestamp files are
older than source timestamp files
*/
func TestInitialize_InstallConanConfigResources_Update_ConanHomeOldConfigFiles(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	expectedRemoteName1 := "stable"
	expectedRemoteUrl1 := "https://conan.silabs.net/production"
	expectedRemoteSecure1 := true
	expectedRemoteInsecure1 := false

	// SETUP #1: Set simulated output of {conan.exe remote update --url <remoteUrl> <remoteName>} command
	stdoutSimulatedOutput1 := "" // on success, output is empty string
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// EXECUTOR #1: setup executor to simulate execution of {conan.exe remote add <args>} command
	args1 := []string{"remote", "update", "--name", expectedRemoteName1, "--url", expectedRemoteUrl1}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// EXECUTOR #2: Set simulated succcess output of {conan.exe remote enable -f json <remoteName>} command
	testRemoteEnable := CreateDefaultTestRemoteEnable()
	stdoutSimulatedOutput2 := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput2 := ""
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"remote", "enable", "-f", "json", expectedRemoteName1}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// SETUP #3: Set simulated output of {conan.exe remote add <args>} command
	stdoutSimulatedOutput3 := ""
	stderrSimulatedOutput3 := ""
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "0ms"

	// EXECUTOR #2: setup executor to simulate execution of {conan.exe remote add <args>} command
	expectedRemoteName3 := "development"
	expectedRemoteUrl3 := "https://conan.silabs.net/development"
	args3 := []string{"remote", "add", "--name", expectedRemoteName3, "--url", expectedRemoteUrl3}

	Setup_Executor_For_Tests(&args3,
		stdoutSimulatedOutput3,
		stderrSimulatedOutput3,
		conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// EXECUTOR #4: Set simulated succcess output of {conan.exe remote enable -f json <remoteName>} command
	testRemoteEnable2 := CreateDefaultTestRemoteEnable()
	stdoutSimulatedOutput4 := `[
		{
			"name": "development",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput4 := ""
	conanSimulatedErrorMsg4 := ""
	timeBetweenSimulatedStdxxxOutput4 := "0ms"

	args4 := []string{"remote", "enable", "-f", "json", expectedRemoteName3}

	Setup_Executor_For_Tests(&args4,
		stdoutSimulatedOutput4,
		stderrSimulatedOutput4,
		conanSimulatedErrorMsg4,
		timeBetweenSimulatedStdxxxOutput4,
		&(*testRemoteEnable2).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable2).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// TARGET: create config files
	conanHomeDir := slttestlib.TempDir(t)
	customContent := "old content"
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(conanHomeDir, INITIALIZE_FILENAME_REMOTES_JSON, GetRemotesJsonContents(), t)

	// SOURCE: dir with config files
	sourceRemotesJsonContent := `{
		"remotes": [
			{
				"name": "stable",
				"url": "https://conan.silabs.net/production",
				"verify_ssl": true
			},
			{
				"name": "development",
				"url": "https://conan.silabs.net/development",
				"verify_ssl": true
			}
		]
		}`
	configResourcesDir := slttestlib.TempDir(t)
	customContent = "new content"
	timestampValue = "456"
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(configResourcesDir, INITIALIZE_FILENAME_REMOTES_JSON, sourceRemotesJsonContent, t)

	// execute cmd to test behavior
	actualOutput, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to conan home directory.\nError:%v\n", installStatusErr)
	}

	// create expected paths to config files in conan home directory
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		if strings.EqualFold(filepath.Base(aFilepath), INITIALIZE_FILENAME_REMOTES_JSON) {
			// remotes.json
			// remote update stable
			outputMsg := fmt.Sprintf(REMOTE_UPDATE_MSG_SUCCESS_ADD_TMPL, expectedRemoteName1,
				expectedRemoteUrl1, expectedRemoteSecure1, expectedRemoteInsecure1) +
				INITIALIZE_REMOTE_STATUS_DELIMITER + REMOTE_ENABLE_TRUE
			expectedOutput.WriteString(outputMsg)
			expectedOutput.WriteString("\n")
			// remote add development
			outputMsg = fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, expectedRemoteName3, expectedRemoteUrl3) +
				INITIALIZE_REMOTE_STATUS_DELIMITER + REMOTE_ENABLE_TRUE
			expectedOutput.WriteString(outputMsg)
			expectedOutput.WriteString("\n")
		} else {
			// other config files
			msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, aFilepath)
			expectedOutput.WriteString(msg)
		}
	}
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify correct output from command
	if !strings.EqualFold(expectedOutput.String(), actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n", expectedOutput.String(), actualOutput)
	}

	//verify config file contents
	isSkipVerifyRemotesJson := true
	isSkipVeritfyTimestamps := false
	verifyConfigFileContents(configFilepaths, conanHomeDir, configResourcesDir,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)

	// CLEAN UP: clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()

}

/*
Unit Test - InstallConanConfigResources(): test success when source timestamp files are
missing; in this case, target config files are not modified
*/
func TestInitialize_InstallConanConfigResources_NoUpdate_SourceMissingTimestamps(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// TARGET: create config files
	conanHomeDir := slttestlib.TempDir(t)
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// SOURCE: dir with config files but missing timestamps
	configResourcesDir := slttestlib.TempDir(t)
	customContent = "new content"
	isIncludeTimestampFiles = false
	timestampValue = ""
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(configResourcesDir, INITIALIZE_FILENAME_REMOTES_JSON,
		GetRemotesJsonContents_Stable_Development(), t)

	// execute cmd to test behavior
	actualOutput, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to conan home directory.\nError:%v\n", installStatusErr)
	}

	// create expected paths to config files in conan home directory
	isIncludeTimestampFiles = true
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		// skip timestamp files
		if strings.HasSuffix(aFilepath, INITIALIZE_TIMESTAMP_FILE_EXT) {
			continue
		}
		// get relative path to config file
		relPath, relPathErr := filepath.Rel(conanHomeDir, aFilepath)
		if relPathErr != nil {
			t.Errorf("Error getting config file relative path. File: %s\nError: %s\n", aFilepath, relPathErr)
		}
		// create path to missing source timestamp file
		sourcePathTimestamp := filepath.Join(configResourcesDir, relPath) + INITIALIZE_TIMESTAMP_FILE_EXT

		// create expected message for config file
		msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_MISSING_SRC_TIMESTAMP, sourcePathTimestamp, aFilepath)
		expectedOutput.WriteString(msg)
	}
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify correct output from command
	if !strings.EqualFold(expectedOutput.String(), actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n", expectedOutput.String(), actualOutput)
	}

	//verify config file contents - SLT_CONAN_TEST_RESOURCES_PATH has same content as TARGET conanHomeDir
	isSkipVerifyRemotesJson := false
	isSkipVeritfyTimestamps := false
	verifyConfigFileContents(configFilepaths, conanHomeDir, SLT_CONAN_TEST_RESOURCES_PATH,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)

	// CLEAN UP: clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()

}

/*
Unit Test - InstallConanConfigResources(): test no update when source and target timestamp values match
*/
func TestInitialize_InstallConanConfigResources_NoUpdate_TimestampsMatch(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// TARGET: create config files
	conanHomeDir := slttestlib.TempDir(t)
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// SOURCE: dir with config files with timestamp matches target. target content should remain the same.
	configResourcesDir := slttestlib.TempDir(t)
	customContent = "new content" // set different content to verify target content remains the same.
	timestampValue = "123"
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(configResourcesDir, INITIALIZE_FILENAME_REMOTES_JSON,
		GetRemotesJsonContents_Stable_Development(), t)

	// execute cmd to test behavior
	actualOutput, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to conan home directory.\nError:%v\n", installStatusErr)
	}

	// create expected paths to config files in conan home directory
	isIncludeTimestampFiles = true
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		// skip timestamp files
		if strings.HasSuffix(aFilepath, INITIALIZE_TIMESTAMP_FILE_EXT) {
			continue
		}

		// create expected message for config file
		msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ALREADY_EXISTS, aFilepath)
		expectedOutput.WriteString(msg)
	}
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify correct output from command
	if !strings.EqualFold(expectedOutput.String(), actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n", expectedOutput.String(), actualOutput)
	}

	//verify config file contents - SLT_CONAN_TEST_RESOURCES_PATH has same content as TARGET conanHomeDir
	isSkipVerifyRemotesJson := false
	isSkipVeritfyTimestamps := false
	verifyConfigFileContents(configFilepaths, conanHomeDir, SLT_CONAN_TEST_RESOURCES_PATH,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)

	// CLEAN UP: clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()

}

/*
Unit Test - InstallConanConfigResources(): test no update when source has timestamp values
that are older than target timestamp values
*/
func TestInitialize_InstallConanConfigResources_NoUpdate_SourceOlderTimestamps(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// TARGET: create config files
	conanHomeDir := slttestlib.TempDir(t)
	customContent := "" // leave empty to use default content
	isIncludeTimestampFiles := true
	timestampValue := "456"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	// SOURCE: dir with config files with older timestamp. target content should remain the same.
	configResourcesDir := slttestlib.TempDir(t)
	customContent = "new content" // set different content to verify target content remains the same.
	timestampValue = "123"
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(configResourcesDir, INITIALIZE_FILENAME_REMOTES_JSON,
		GetRemotesJsonContents_Stable_Development(), t)

	// execute cmd to test behavior
	actualOutput, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to conan home directory.\nError:%v\n", installStatusErr)
	}

	// create expected paths to config files in conan home directory
	isIncludeTimestampFiles = true
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		// skip timestamp files
		if strings.HasSuffix(aFilepath, INITIALIZE_TIMESTAMP_FILE_EXT) {
			continue
		}

		// create expected message for config file
		msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ALREADY_EXISTS, aFilepath)
		expectedOutput.WriteString(msg)
	}
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify correct output from command
	if !strings.EqualFold(expectedOutput.String(), actualOutput) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n", expectedOutput.String(), actualOutput)
	}

	//verify config file contents - SLT_CONAN_TEST_RESOURCES_PATH has same content as TARGET conanHomeDir
	isSkipVerifyRemotesJson := false
	isSkipVeritfyTimestamps := true
	verifyConfigFileContents(configFilepaths, conanHomeDir, SLT_CONAN_TEST_RESOURCES_PATH,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)

	// CLEAN UP: clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()

}

/*
Unit Test: test success when adding single config file for InstallConanConfigResources()
*/
func TestInitialize_InstallConanConfigResources_Success_AddSingleFile(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// create empty conan home dir
	conanHomeDir := slttestlib.TempDir(t)

	// create single config file
	configResourcesDir := slttestlib.TempDir(t)
	CreateConanConfigFile(configResourcesDir, "global.conf", GetGlobalConfContents(), t)

	// execute cmd to test behavior
	actualOutput, installStatusErr := InstallConanConfigResources(conanHomeDir, configResourcesDir)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to empty conan home directory.\nError:%v\n", installStatusErr)
	}
	// create expected paths to config file in conan home directory
	configFilepaths := []string{filepath.Clean(filepath.Join(conanHomeDir, "global.conf"))}

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, aFilepath)
		expectedOutput.WriteString(msg)
	}
	expectedOutput.WriteString(fmt.Sprintf(ERR_MSG_DETECT_PROFILE_READ_DEFAULT,
		fmt.Errorf("open %s: ",
			filepath.Join(conanHomeDir, INITIALIZE_DEFAULT_PROFILE_REL_PATH))))

	// verify correct output from command
	if !strings.Contains(actualOutput, expectedOutput.String()) {
		t.Errorf("Expected output to contain message.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n", expectedOutput.String(), actualOutput)
	}

	//verify config file contents
	configFileContents := []string{GetGlobalConfContents()}
	for aFileIndex, aFilepath := range configFilepaths {
		actualFileContents, actualFileContentsErr := os.ReadFile(aFilepath)
		if actualFileContentsErr != nil {
			t.Errorf("Error reading config file contents.\nConfig File: %s\nError: %v\n", aFilepath, actualFileContentsErr)
		}
		if !strings.EqualFold(configFileContents[aFileIndex], string(actualFileContents)) {
			t.Errorf("Config file contents did not match.\nConfig File: %s\nExpectedContents:\n'%s'\nActual Contents:\n'%s'\n",
				aFilepath, configFileContents[aFileIndex], string(actualFileContents))
		}
	}
}

/*
Unit Test: test  when source is empty string in ExecuteInitializeCmd()
*/
func TestInitialize_ExecuteInitializeCmd_Success_EmptySource(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// capture env var value
	origConanHomeEnvVarValue := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	origEngineResourceEnvVarValue := os.Getenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES)

	// use empty directory as conan home dir
	conanHomeDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	// set path to ZIP with conan config files
	configZipPath := filepath.Join(origEngineResourceEnvVarValue, CONAN_CFG_ZIP_FILENAME)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, configZipPath)

	source := ""
	isSilent := false

	//test method behavior
	actualErr := ExecuteInitializeCmd(source, isSilent)
	//expectedErrMsg := "conan config source is empty"

	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nError: %v\n", actualErr)
	}

	isIncludeTimestampFiles := true
	cfgFilePaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)
	for _, cfgFilePath := range cfgFilePaths {
		if !IsFileExists(cfgFilePath) {
			t.Errorf("Expected conan config file to exist, but does not. File: %v\n", cfgFilePath)
		}
	}

	// restore env var value
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, origConanHomeEnvVarValue)
	os.Setenv(ENV_VAR_CONAN_ENGINE_CFG_RESOURCES, origEngineResourceEnvVarValue)
}

/*
Unit Test: test error when install resources fails in ExecuteInitializeCmd()
*/
func TestInitialize_ExecuteInitializeCmd_Fail_RetrieveError(t *testing.T) {
	// Goal: trigger failure in call to RetrieveConfigResources(cfgSource)
	// to cause ExecuteInitializeCmd() to fail

	// global var to capture output status
	TestInitialize_Output_Status = "capture cmd output status"

	//conanEngineInstallDir := ""

	// SOURCE: set source as URL to zip
	source := "https://www.domain.com/" + CONAN_CFG_ZIP_FILENAME

	// set global var to trigger error getting ZIP
	TestInitialize_ConanEngine_Exe_Path_Err = "fail to get conan engine installation dir"

	isSilent := false

	actualErr := ExecuteInitializeCmd(source, isSilent)

	expectedErr := fmt.Errorf(ERR_MSG_TMPLT_CONAN_HOME_CFG_FAILED,
		TestInitialize_ConanEngine_Exe_Path_Err)

	if errors.Is(actualErr, nil) {
		t.Error("Expected error but was nil.")
	}

	if !strings.EqualFold(expectedErr.Error(), actualErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %v\nActual: %v\n", expectedErr, actualErr)
	}

	Reset_TestInitialize_GlobalVars()
}

/*
Unit Test - ExecuteInitializeCmd(): test success when adding all config files to empty conan home dir
*/
func TestInitialize_ExecuteInitializeCmd_Success_AddAllFiles(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// capture env var value and reset later
	originalEnvVarValue := os.Getenv(ENV_VAR_SLT_CONAN_HOME)

	// global var to capture output status
	TestInitialize_Output_Status = "capture cmd output status"

	// TARGET: create empty directory as CONAN_HOME for config files
	conanHomeDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	// SOURCE: use directory with conan config files
	source := SLT_CONAN_TEST_RESOURCES_PATH

	// execute method to test behavior
	isSilent := false
	actualErr := ExecuteInitializeCmd(source, isSilent)

	// confirm no error
	if actualErr != nil {
		t.Errorf("Unexpected error when adding config resources to conan home directory.\nError: %s\n", actualErr)
	}

	// create expected paths to config files in conan home directory
	isIncludeTimestampFiles := true
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, aFilepath)
		expectedOutput.WriteString(msg)
	}
	// add ZIP just for tests
	msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, filepath.Join(conanHomeDir, CONAN_CFG_ZIP_FILENAME))
	expectedOutput.WriteString(msg)
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify output messages
	if !strings.EqualFold(expectedOutput.String(), TestInitialize_Output_Status) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n",
			expectedOutput.String(), TestInitialize_Output_Status)
	}

	//verify config file contents
	isSkipVerifyRemotesJson := false
	isSkipVeritfyTimestamps := false
	verifyConfigFileContents(configFilepaths, conanHomeDir, source,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)

	// reset global test vars and env var
	Reset_TestInitialize_GlobalVars()
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalEnvVarValue)
}

/*
Unit Test: test success when all config files are updated for ExecuteInitializeCmd()
*/
func TestInitialize_ExecuteInitializeCmd_Success_UpdateOldFiles(t *testing.T) {
	enableDetectProfileInstallTests()
	defer disableDetectProfileInstallTests()

	// capture env var value and reset later
	originalEnvVarValue := os.Getenv(ENV_VAR_SLT_CONAN_HOME)

	// capture output status
	TestInitialize_Output_Status = "capture cmd output status"

	expectedRemoteName1 := "stable"
	expectedRemoteUrl1 := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	expectedRemoteSecure1 := true
	expectedRemoteEnabled1 := true

	/* SETUP #1: Set simulated output of {conan.exe remote update --url <remoteUrl> <remoteName>} command
	stdoutSimulatedOutput1 := "" // on success, output is empty string
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// EXECUTOR #1: setup executor to simulate execution of {conan.exe remote add <args>} command
	args1 := []string{"remote", "update", "--name", expectedRemoteName1, "--url", expectedRemoteUrl1}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// EXECUTOR #2: Set simulated succcess output of {conan.exe remote enable -f json <remoteName>} command
	testRemoteEnable := CreateDefaultTestRemoteEnable()
	stdoutSimulatedOutput2 := `[
		{
			"name": "stable",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput2 := ""
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"remote", "enable", "-f", "json", expectedRemoteName1}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)*/

	// SETUP #3: Set simulated output of {conan.exe remote add <args>} command
	stdoutSimulatedOutput3 := ""
	stderrSimulatedOutput3 := ""
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "0ms"

	// EXECUTOR #2: setup executor to simulate execution of {conan.exe remote add <args>} command
	expectedRemoteName3 := "development"
	expectedRemoteUrl3 := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development"
	args3 := []string{"remote", "add", "--name", expectedRemoteName3, "--url", expectedRemoteUrl3}

	Setup_Executor_For_Tests(&args3,
		stdoutSimulatedOutput3,
		stderrSimulatedOutput3,
		conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// EXECUTOR #4: Set simulated succcess output of {conan.exe remote enable -f json <remoteName>} command
	testRemoteEnable2 := CreateDefaultTestRemoteEnable()
	stdoutSimulatedOutput4 := `[
		{
			"name": "development",
			"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development",
			"verify_ssl": true,
			"enabled": true
		}
	]`
	stderrSimulatedOutput4 := ""
	conanSimulatedErrorMsg4 := ""
	timeBetweenSimulatedStdxxxOutput4 := "0ms"

	args4 := []string{"remote", "enable", "-f", "json", expectedRemoteName3}

	Setup_Executor_For_Tests(&args4,
		stdoutSimulatedOutput4,
		stderrSimulatedOutput4,
		conanSimulatedErrorMsg4,
		timeBetweenSimulatedStdxxxOutput4,
		&(*testRemoteEnable2).TestRemotesEnable_ProgressStdout_Logger,
		&(*testRemoteEnable2).TestRemotesEnable_ProgressStderr_Logger,
		&RemoteEnableProgressStdoutWriters,
		&RemoteEnableProgressStderrWriters)

	// TARGET: create config files
	conanHomeDir := slttestlib.TempDir(t)
	customContent := "old content"
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(conanHomeDir, INITIALIZE_FILENAME_REMOTES_JSON, GetRemotesJsonContents(), t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	// SOURCE: dir with config files
	configResourcesDir := slttestlib.TempDir(t)
	customContent = "new content"
	timestampValue = "456"
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(configResourcesDir, INITIALIZE_FILENAME_REMOTES_JSON,
		GetRemotesJsonContents_Stable_Development(), t)

	// execute cmd to test behavior
	isSilent := false
	installStatusErr := ExecuteInitializeCmd(configResourcesDir, isSilent)

	// verify no error
	if installStatusErr != nil {
		t.Errorf("Unexpected error when installing conan config resources to conan home directory.\nError:%v\n", installStatusErr)
	}

	// create expected paths to config files in conan home directory
	configFilepaths := GetConanConfigResourcesPaths(conanHomeDir, isIncludeTimestampFiles)

	// create expected output message
	var expectedOutput strings.Builder
	for _, aFilepath := range configFilepaths {
		if strings.EqualFold(filepath.Base(aFilepath), INITIALIZE_FILENAME_REMOTES_JSON) {
			// remotes.json
			// remote update stable
			outputMsg := fmt.Sprintf(INITIALIZE_STATUS_MSG_REMOTE_ALREADY_EXISTS, expectedRemoteName1,
				expectedRemoteUrl1, expectedRemoteSecure1, expectedRemoteEnabled1)
			expectedOutput.WriteString(outputMsg)
			expectedOutput.WriteString("\n")
			// remote add development
			outputMsg = fmt.Sprintf(REMOTE_ADD_MSG_SUCCESS_ADD_TMPL, expectedRemoteName3, expectedRemoteUrl3) +
				INITIALIZE_REMOTE_STATUS_DELIMITER + REMOTE_ENABLE_TRUE
			expectedOutput.WriteString(outputMsg)
			expectedOutput.WriteString("\n")
		} else {
			// other config files
			msg := fmt.Sprintf(INITIALIZE_STATUS_MSG_SUCCESS_ADD_UPDATE, aFilepath)
			expectedOutput.WriteString(msg)
		}
	}
	expectedOutput.WriteString(getExpectedDetectProfileInstallStatus())

	// verify correct output from command
	if !strings.EqualFold(expectedOutput.String(), TestInitialize_Output_Status) {
		t.Errorf("Expected output to match.\nExpected Output:\n'%s'\nActual Output:\n'%s'\n",
			expectedOutput.String(), TestInitialize_Output_Status)
	}

	//verify config file contents
	isSkipVerifyRemotesJson := true
	isSkipVeritfyTimestamps := false
	verifyConfigFileContents(configFilepaths, conanHomeDir, configResourcesDir,
		isSkipVerifyRemotesJson, isSkipVeritfyTimestamps, t)

	// CLEAN UP: reset or clear out env vars
	Reset_RemoteAdd_Test_GlobalVars()
	Reset_TestInitialize_GlobalVars()
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalEnvVarValue)
}

/*
Unit Test: test success when all config files are updated for ExecuteInitializeCmd()
*/
func TestInitialize_ExecuteInitializeCmd_Fail_InstallError(t *testing.T) {

	// capture env var value and reset later
	originalEnvVarValue := os.Getenv(ENV_VAR_SLT_CONAN_HOME)

	// capture output status
	TestInitialize_Output_Status = "capture cmd output status"

	// TARGET: set global var to trigger install error with invalid conan home dir path
	TestInitialize_ConanHome_SetDir = true
	TestInitialize_ConanHome_DirPath = ""
	conanHomeDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	// SOURCE: dir with config files
	configResourcesDir := slttestlib.TempDir(t)
	customContent := "new content"
	isIncludeTimestampFiles := true
	timestampValue := "456"
	CreateConanConfigResources(configResourcesDir, customContent, isIncludeTimestampFiles, timestampValue, t)
	CreateConanConfigFile(configResourcesDir, INITIALIZE_FILENAME_REMOTES_JSON,
		GetRemotesJsonContents_Stable_Development(), t)

	// execute cmd to test behavior
	isSilent := false
	installStatusErr := ExecuteInitializeCmd(configResourcesDir, isSilent)
	// confirm error is set
	if errors.Is(installStatusErr, nil) {
		t.Error("Expected error to be set, but it was nil")
	}

	// verify error msg
	expectedErrMsg := INITIALIZE_ERR_MSG_CONAN_HOME_DIR_EMPTY
	if !strings.EqualFold(installStatusErr.Error(), expectedErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %v\n", expectedErrMsg, installStatusErr)
	}

	// CLEAN UP: reset or clear out env vars
	TestInitialize_ConanHome_SetDir = false
	Reset_RemoteAdd_Test_GlobalVars()
	Reset_TestInitialize_GlobalVars()
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalEnvVarValue)
}

/*
Reset or unset any settings for this test suite
*/
func TestInitalize_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ================ HELPER METHODS ===================

func Reset_TestInitialize_GlobalVars() {
	TestInitialize_ConanHome_Cfg_URL = ""
	TestInitialize_ConanHome_Cfg_URL_Enabled = false
	TestInitialize_ConanHome_Cfg_URL_Err = ""

	TestInitialize_ConanHome_Cfg_Download_Zip = ""
	TestInitialize_ConanHome_Cfg_Download_Zip_Err = ""

	TestInitialize_ConanHome_Dir = ""
	TestInitialize_ConanHome_Dir_Err = ""

	TestInitialize_ConanHome_Init_Error_Msg = ""
	TestInitialize_ConanHome_Init_Status_Msg = ""

	TestInitialize_ConanEngine_Exe_Path = ""
	TestInitialize_ConanEngine_Exe_Path_Err = ""

	TestInitialize_ConanHome_DetectProfile_Err = ""
}

func enableDetectProfileInstallTests() {
	CONAN_TESTS_RUNNING = true
	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   runtime.GOOS,
		"arch": runtime.GOARCH,
	}
	TestInitialize_ConanHome_DetectProfile_Err = ""
}

func disableDetectProfileInstallTests() {
	CONAN_TESTS_RUNNING = false
	TestInitialize_ConanHome_DetectProfile_Map = nil
	TestInitialize_ConanHome_DetectProfile_Err = ""
}

func getExpectedDetectProfileInstallStatus() string {
	return fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_SUCCESS, runtime.GOOS, runtime.GOARCH)
}

func createDefaultProfileFile(conanHomeDir string, content string, t *testing.T) string {
	profilesDir := filepath.Join(conanHomeDir, "profiles")
	mkdirErr := os.MkdirAll(profilesDir, os.ModePerm)
	if mkdirErr != nil {
		t.Fatalf("Failed to create profiles directory. Error: %v\n", mkdirErr)
	}

	defaultProfilePath := filepath.Join(profilesDir, "default")
	writeErr := os.WriteFile(defaultProfilePath, []byte(content), os.ModePerm)
	if writeErr != nil {
		t.Fatalf("Failed to create default profile file. Error: %v\n", writeErr)
	}

	return defaultProfilePath
}

/*
 */
func CreateConanConfigResources(configDir string, customContent string,
	isIncludeTimestamps bool, timestampValue string, t *testing.T) {

	// Profiles
	profilesDir := filepath.Join(configDir, "profiles")
	os.MkdirAll(profilesDir, os.ModePerm)

	// extensions/commands
	commandsDir := filepath.Join(configDir, "extensions", "commands")
	os.MkdirAll(commandsDir, os.ModePerm)

	// extensions/commands
	generatorsDir := filepath.Join(configDir, "extensions", "generators")
	os.MkdirAll(generatorsDir, os.ModePerm)

	if len(customContent) > 0 {
		// create files with custom content
		CreateConanConfigFile(profilesDir, "default", customContent, t)
		//CreateConanConfigFile(profilesDir, "gcc-arm", customContent, t)
		CreateConanConfigFile(commandsDir, "cmd_slt.py", customContent, t)
		CreateConanConfigFile(generatorsDir, "slconf.py", customContent, t)
		CreateConanConfigFile(configDir, "settings.yml", customContent, t)
		CreateConanConfigFile(configDir, "remotes.json", customContent, t)
		CreateConanConfigFile(configDir, "global.conf", customContent, t)
	} else {
		// create files with default content
		CreateConanConfigFile(profilesDir, "default", GetDefaultProfileContents(), t)
		//CreateConanConfigFile(profilesDir, "gcc-arm", GetGccArmProfileContents(), t)
		CreateConanConfigFile(commandsDir, "cmd_slt.py", GetCmdSltPyContents(), t)
		CreateConanConfigFile(generatorsDir, "slconf.py", GetSlconfPyContents(), t)
		CreateConanConfigFile(configDir, "settings.yml", GetSettingYmlContents(), t)
		CreateConanConfigFile(configDir, "remotes.json", GetRemotesJsonContents(), t)
		CreateConanConfigFile(configDir, "slt-remotes.json", GetRemotesJsonContents(), t)
		CreateConanConfigFile(configDir, "global.conf", GetGlobalConfContents(), t)
	}

	if isIncludeTimestamps {
		CreateConanConfigFile(profilesDir, "default"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
		//CreateConanConfigFile(profilesDir, "gcc-arm"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
		CreateConanConfigFile(commandsDir, "cmd_slt.py"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
		CreateConanConfigFile(generatorsDir, "slconf.py"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
		CreateConanConfigFile(configDir, "settings.yml"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
		CreateConanConfigFile(configDir, "remotes.json"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
		CreateConanConfigFile(configDir, "slt-remotes.json"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
		CreateConanConfigFile(configDir, "global.conf"+INITIALIZE_TIMESTAMP_FILE_EXT, timestampValue, t)
	}
}

func GetConanConfigResourcesContents() []string {
	return []string{GetCmdSltPyContents(),
		GetSlconfPyContents(),
		GetGlobalConfContents(),
		GetDefaultProfileContents(),
		//GetGccArmProfileContents(),
		GetRemotesJsonContents(),
		GetSltRemotesJsonContents(),
		GetSettingYmlContents()}
}

func verifyConfigFileContents(targetFilePaths []string, targetParentDir string,
	sourceRootDir string, isSkipVerifyRemotesJson bool, isSkipVeritfyTimestamps bool, t *testing.T) {

	// iterate over target file paths
	for _, targetFilePath := range targetFilePaths {
		// skip remotes.json
		if isSkipVerifyRemotesJson && strings.HasSuffix(targetFilePath, INITIALIZE_FILENAME_REMOTES_JSON) {
			continue
		}
		// skip default profile since SetDefaultProfile updates os/arch after install
		if strings.HasSuffix(targetFilePath, filepath.Join("profiles", "default")) {
			continue
		}
		// skip .timestamp verification
		if isSkipVeritfyTimestamps && strings.HasSuffix(targetFilePath, INITIALIZE_TIMESTAMP_FILE_EXT) {
			continue
		}
		// get relative path for file
		relPath, relPathErr := filepath.Rel(targetParentDir, targetFilePath)
		if relPathErr != nil {
			t.Errorf("Error getting target file relative path. Error: %v\nTarget Path: %s\nParent Path: %s\n",
				relPathErr, targetFilePath, targetParentDir)
		}

		// source: path to corresponding file
		sourceFilePath := filepath.Join(sourceRootDir, relPath)

		// read contents
		targetFileContents, readTargetErr := os.ReadFile(targetFilePath)
		sourceFileContents, readSourceErr := os.ReadFile(sourceFilePath)

		// confirm read file success
		if readTargetErr != nil {
			t.Errorf("Failed to read target file contents.\nConfig File: %s\nError: %v\n", targetFilePath, readTargetErr)
		}

		// confirm read file success
		if readSourceErr != nil {
			t.Errorf("Failed to read source file contents.\nConfig File: %s\nError: %v\n", sourceFilePath, readSourceErr)
		}

		// compare file contents
		if !strings.EqualFold(string(sourceFileContents), string(targetFileContents)) {
			t.Errorf("Config file contents did not match.\nConfig File: %s\nSource:\n'%s'\nTarget:\n'%s'\n",
				filepath.Base(targetFilePath), string(sourceFileContents), string(targetFileContents))
		}
	}
}

func GetSettingYmlContents() string {
	return `os:
    Windows:
        subsystem: [null, cygwin, msys, msys2, wsl]
    Linux:
    Macos:
        version: [null, "13.0", "13.1", "13.2", "13.3", "13.4", "13.5", "13.6",
                    "14.0", "14.1"]
arch: [x86, x86_64,
       armv6, armv7, armv7hf, armv7s, armv7k, armv8, armv8_32, armv8.3, arm64ec,
       armv6m, armv7m, armv7em, armv8m, armv8.1m,
       riscv64, riscv32]
compiler:
    gcc-arm:
        version: ["12.2.1", "12.3.1", "13.2.1"]
build_type: [null, Debug, Release, RelWithDebInfo, MinSizeRel]`
}

func GetGlobalConfContents() string {
	return "core:default_profile=gcc-arm"
}

func GetRemotesJsonContents() string {
	return `{
		"remotes": [
			{
				"name": "stable",
				"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
				"verify_ssl": true
			}
		]
	  }`

}

func GetSltRemotesJsonContents() string {
	return `{
		"remotes": [
			{
				"name": "production",
				"url": "https://conan.silabs.net/production",
				"verify_ssl": true
			}
		]
	  }`

}

func GetRemotesJsonContents_Stable_Development() string {
	return `{
		"remotes": [
			{
				"name": "stable",
				"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
				"verify_ssl": true
			},
			{
				"name": "development",
				"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development",
				"verify_ssl": true
			}
		]
		}`

}

func GetInsecureRemotesJsonContents() string {
	return `{
		"remotes": [
			{
				"name": "stable",
				"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production",
				"verify_ssl": true
			},
			{
				"name": "development",
				"url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-development",
				"verify_ssl": false
			},
			{
				"name": "testing",
				"url": "http://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-testing",
				"verify_ssl": true
			}
		]
	  }`
}

func CreateConanConfigDefaultProfile(profilesDir string, t *testing.T) string {
	defaultProfileFile := filepath.Join(profilesDir, "default")

	writeFileErr := os.WriteFile(defaultProfileFile, []byte(GetDefaultProfileContents()), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create test file: %s", defaultProfileFile)
	}

	return defaultProfileFile
}

func GetDefaultProfileContents() string {
	return `{% set compiler, version, compiler_exe = detect_api.detect_default_compiler() -%}
	[settings]
	os={{ detect_api.detect_os() }}
	arch={{ detect_api.detect_arch() }}`
}

func CreateConanConfigGccArmProfile(profilesDir string, t *testing.T) string {
	file := filepath.Join(profilesDir, "gcc-arm")

	writeFileErr := os.WriteFile(file, []byte(GetGccArmProfileContents()), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create test file: %s", file)
	}

	return file
}

func GetGccArmProfileContents() string {
	return `[settings]
	arch=armv8m
	compiler=gcc-arm`
}

func CreateConanConfigFile(parentDir string, fileName string, fileTxt string, t *testing.T) string {
	file := filepath.Join(parentDir, fileName)
	writeFileErr := os.WriteFile(file, []byte(fileTxt), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create test file: %s", file)
	}

	return file
}

func CreateConanDownloadCache(conanHomeDir string, filenames []string, t *testing.T) *[]string {
	dcFilepaths := []string{}
	// create download cache dir in CONAN_HOME dir
	downloadCacheDir := filepath.Join(conanHomeDir, CONAN_CFG_DOWNLOAD_CACHE_DIRNAME)
	createDwnldCacheDirErr := os.MkdirAll(downloadCacheDir, os.ModePerm)
	if createDwnldCacheDirErr != nil {
		t.Errorf("Error creating download cache in test CONAN_HOME dir. Error: %v\n", createDwnldCacheDirErr)
	}

	// create files in download cache dir to simulate downloaded pkg files
	fileContent := ""
	for _, dcFilename := range filenames {
		CreateConanConfigFile(downloadCacheDir, dcFilename, fileContent, t)
		dcFilepath := filepath.Join(downloadCacheDir, dcFilename)
		if !IsFileExists(dcFilepath) {
			t.Errorf("Expected download_cache file '%s' to exist.\n", dcFilename)
		} else {
			dcFilepaths = append(dcFilepaths, dcFilepath)
		}
	}
	return &dcFilepaths
}

func GetSlconfPyContents() string {
	return `from conan import ConanFile
from conan.tools.files import save
from conan.tools.env.virtualbuildenv import VirtualBuildEnv


class SLConf:
  def __init__(self, conanfile):
    self._conanfile = conanfile`
}

func GetCmdSltPyContents() string {
	return `import json
	import os
	import fnmatch
	from collections import OrderedDict
	
	from conan.api.conan_api import ConanAPI
	from conan.api.output import ConanOutput, cli_out_write, Color
	
	from conan.cli.command import conan_command, conan_subcommand
	from conan.cli.args import common_graph_args, validate_common_graph_args
	from conan.cli.printers.graph import print_graph_packages, print_graph_basic
	
	from conans.client.graph.install_graph import InstallGraph
	from conans.errors import ConanException
	
	
	def _serial_pretty_printer(data, indent=""):
		for k, v in data.items():
			if isinstance(v, dict):
				cli_out_write(f"{indent}{k}:")
				_serial_pretty_printer(v, indent=indent+"  ")
			else:
				cli_out_write(f"{indent}{k}: {v}")`
}

func GetProfileDetectSuccessOutputTemplate(detectedProfilePath string) string {
	return fmt.Sprintf(`detect_api: Found gcc 7.3
detect_api: gcc>=5, using the major as version
detect_api: gcc C++ standard library: libstdc++11

Detected profile:
[settings]
arch=x86_64
build_type=Release
compiler=gcc
compiler.cppstd=gnu14
compiler.libcxx=libstdc++11
compiler.version=7
os=Windows

WARN: This profile is a guess of your environment, please check it.
WARN: The output of this command is not guaranteed to be stable and can change in future Conan versions.
WARN: Use your own profile files for stability.
Saving detected profile to %s`, detectedProfilePath)

}

func GetProfileDetectFailureOutputTemplate(profileName string) string {
	return fmt.Sprintf("ERROR: Profile '%s' already exists", profileName)
}

// ================== DEFAULT PROFILE TESTS =================

/*
Unit Test: verify GetTempProfileDirPath creates temp/detectprofile under Conan home
*/
func TestInitialize_GetTempProfileDirPath_Success(t *testing.T) {
	// create temp Conan home directory
	conanHomeDir := slttestlib.TempDir(t)

	// execute method to test behavior
	actualPath, actualErr := GetTempProfileDirPath(conanHomeDir)
	expectedPath := filepath.Join(conanHomeDir, INITIALIZE_DETECT_PROFILE_TEMP_SUBDIR)

	// verify no error and expected path was created
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if actualPath != expectedPath {
		t.Errorf("Expected path %s. Actual: %s\n", expectedPath, actualPath)
	}
	if !IsDirectoryExists(expectedPath) {
		t.Errorf("Expected temp profile directory to exist. Path: %s\n", expectedPath)
	}
}

/*
Unit Test: verify GetTempProfileDirPath uses test fallback directory when input is empty
*/
func TestInitialize_GetTempProfileDirPath_TestFallback(t *testing.T) {
	// enable test fallback behavior
	CONAN_TESTS_RUNNING = true
	defer func() { CONAN_TESTS_RUNNING = false }()

	fallbackDir := slttestlib.TempDir(t)
	TestInitialize_ConanHome_DirPath = fallbackDir
	defer func() { TestInitialize_ConanHome_DirPath = "" }()

	// execute method with empty input
	actualPath, actualErr := GetTempProfileDirPath("")
	expectedPath := filepath.Join(fallbackDir, INITIALIZE_DETECT_PROFILE_TEMP_SUBDIR)

	// verify fallback path is used
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if actualPath != expectedPath {
		t.Errorf("Expected path %s. Actual: %s\n", expectedPath, actualPath)
	}
}

/*
Unit Test: verify GetTempProfileDirPath returns error when no directory is available
*/
func TestInitialize_GetTempProfileDirPath_Fail_NoDir(t *testing.T) {
	// disable test fallback behavior
	CONAN_TESTS_RUNNING = false
	TestInitialize_ConanHome_DirPath = ""
	defer func() { TestInitialize_ConanHome_DirPath = "" }()

	// execute method with empty input
	_, actualErr := GetTempProfileDirPath("")

	// verify expected error message
	if actualErr == nil {
		t.Error("Expected error but was nil.")
	}
	if !strings.EqualFold(ERR_MSG_DETECT_PROFILE_TEMP_DIR_NO_DIR, actualErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %s\n",
			ERR_MSG_DETECT_PROFILE_TEMP_DIR_NO_DIR, actualErr.Error())
	}
}

/*
Unit Test: verify ReadDefaultProfileOsArchValues returns os and arch from default profile file
*/
func TestInitialize_ReadDefaultProfileOsArchValues_Success(t *testing.T) {
	// create default profile file with os and arch values
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, `[settings]
os=Linux
arch=x86_64`, t)

	// execute method to test behavior
	actualMap, actualErr := ReadDefaultProfileOsArchValues(conanHomeDir)

	// verify both values were parsed
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if actualMap["os"] != "Linux" {
		t.Errorf("Expected os=Linux. Actual: %s\n", actualMap["os"])
	}
	if actualMap["arch"] != "x86_64" {
		t.Errorf("Expected arch=x86_64. Actual: %s\n", actualMap["arch"])
	}
}

/*
Unit Test: verify ReadDefaultProfileOsArchValues returns partial map when only os is present
*/
func TestInitialize_ReadDefaultProfileOsArchValues_Success_Partial(t *testing.T) {
	// create profile file with only os value
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, `[settings]
os=Linux`, t)

	// execute method to test behavior
	actualMap, actualErr := ReadDefaultProfileOsArchValues(conanHomeDir)

	// verify partial map is returned
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if actualMap["os"] != "Linux" {
		t.Errorf("Expected os=Linux. Actual: %s\n", actualMap["os"])
	}
	if _, hasArch := actualMap["arch"]; hasArch {
		t.Errorf("Expected arch key to be missing. Actual map: %v\n", actualMap)
	}
}

/*
Unit Test: verify ReadDefaultProfileOsArchValues returns empty map when os/arch lines are missing
*/
func TestInitialize_ReadDefaultProfileOsArchValues_Success_EmptyMap(t *testing.T) {
	// create profile file without os/arch lines
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, `[settings]
compiler=gcc`, t)

	// execute method to test behavior
	actualMap, actualErr := ReadDefaultProfileOsArchValues(conanHomeDir)

	// verify empty map is returned
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if len(actualMap) != 0 {
		t.Errorf("Expected empty map. Actual: %v\n", actualMap)
	}
}

/*
Unit Test: verify ReadDefaultProfileOsArchValues returns error when default profile file is missing
*/
func TestInitialize_ReadDefaultProfileOsArchValues_Fail_ReadError(t *testing.T) {
	// execute method without creating default profile file
	actualMap, actualErr := ReadDefaultProfileOsArchValues(slttestlib.TempDir(t))

	// verify read error is returned
	if actualErr == nil {
		t.Error("Expected error but was nil.")
	}
	if actualMap != nil {
		t.Errorf("Expected nil map. Actual: %v\n", actualMap)
	}
	expectedErr := fmt.Sprintf(ERR_MSG_DETECT_PROFILE_READ_DEFAULT, "open profiles/default: no such file or directory")
	if !strings.Contains(actualErr.Error(), "failed to read default profile file. cause:") {
		t.Errorf("Expected read error message.\nExpected to contain: %s\nActual: %s\n",
			expectedErr, actualErr.Error())
	}
}

/*
Unit Test: verify ParseDefaultProfileOutput extracts os and arch from command output
*/
func TestInitialize_ParseDefaultProfileOutput_Success_FromOutput(t *testing.T) {
	// use sample successful profile detect output
	output := GetProfileDetectSuccessOutputTemplate("/tmp/detected/profile")

	// execute method to test behavior
	actualMap, actualErr := ParseDefaultProfileOutput(output)

	// verify parsed os and arch values
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if actualMap["os"] != "Windows" {
		t.Errorf("Expected os=Windows. Actual: %s\n", actualMap["os"])
	}
	if actualMap["arch"] != "x86_64" {
		t.Errorf("Expected arch=x86_64. Actual: %s\n", actualMap["arch"])
	}
}

/*
Unit Test: verify ParseDefaultProfileOutput falls back to saved profile file path
*/
func TestInitialize_ParseDefaultProfileOutput_Success_FromSavedProfileFile(t *testing.T) {
	// create saved profile file referenced by command output
	savedProfilePath := filepath.Join(slttestlib.TempDir(t), "profiles", "default")
	os.MkdirAll(filepath.Dir(savedProfilePath), os.ModePerm)
	savedProfileContent := `[settings]
os=Macos
arch=armv8`
	os.WriteFile(savedProfilePath, []byte(savedProfileContent), os.ModePerm)

	// use output containing saved profile path only
	output := fmt.Sprintf("Saving detected profile to %s", savedProfilePath)
	actualMap, actualErr := ParseDefaultProfileOutput(output)

	// verify values were read from saved profile file
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if actualMap["os"] != "Macos" {
		t.Errorf("Expected os=Macos. Actual: %s\n", actualMap["os"])
	}
	if actualMap["arch"] != "armv8" {
		t.Errorf("Expected arch=armv8. Actual: %s\n", actualMap["arch"])
	}
}

/*
Unit Test: verify ParseDefaultProfileOutput returns error when os and arch are not found
*/
func TestInitialize_ParseDefaultProfileOutput_Fail_NotFound(t *testing.T) {
	// execute method with output that has no os/arch values
	actualMap, actualErr := ParseDefaultProfileOutput("no profile values here")

	// verify parse error is returned
	if actualErr == nil {
		t.Error("Expected error but was nil.")
	}
	if actualMap != nil {
		t.Errorf("Expected nil map. Actual: %v\n", actualMap)
	}
	if !strings.EqualFold(ERR_MSG_DETECT_PROFILE_OS_ARCH_NOT_FOUND, actualErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %s\n",
			ERR_MSG_DETECT_PROFILE_OS_ARCH_NOT_FOUND, actualErr.Error())
	}
}

/*
Unit Test: verify UpdateDefaultProfileOsArch updates os and arch in existing profile file
*/
func TestInitialize_UpdateDefaultProfileOsArch_Success_UpdateExisting(t *testing.T) {
	// create existing default profile file with template content
	conanHomeDir := slttestlib.TempDir(t)
	profilesDir := filepath.Join(conanHomeDir, "profiles")
	os.MkdirAll(profilesDir, os.ModePerm)
	defaultProfilePath := filepath.Join(profilesDir, "default")
	originalContent := GetDefaultProfileContents()
	os.WriteFile(defaultProfilePath, []byte(originalContent), os.ModePerm)

	// execute method with detected os/arch values
	values := map[string]string{"os": "Linux", "arch": "x86_64"}
	actualErr := UpdateDefaultProfileOsArch(values, conanHomeDir)

	// verify profile file was updated
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}

	updatedBytes, readErr := os.ReadFile(defaultProfilePath)
	if readErr != nil {
		t.Errorf("Failed to read updated profile file. Error: %v\n", readErr)
	}
	updatedContent := string(updatedBytes)
	if !strings.Contains(updatedContent, "os=Linux") {
		t.Errorf("Expected updated os value in profile file.\nContent:\n%s\n", updatedContent)
	}
	if !strings.Contains(updatedContent, "arch=x86_64") {
		t.Errorf("Expected updated arch value in profile file.\nContent:\n%s\n", updatedContent)
	}
}

/*
Unit Test: verify UpdateDefaultProfileOsArch creates default profile file when missing
*/
func TestInitialize_UpdateDefaultProfileOsArch_Success_CreateNew(t *testing.T) {
	// use empty Conan home directory
	conanHomeDir := slttestlib.TempDir(t)
	values := map[string]string{"os": "Macos", "arch": "armv8"}

	// execute method to create new profile file
	actualErr := UpdateDefaultProfileOsArch(values, conanHomeDir)

	// verify new profile file was created with concrete values
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}

	defaultProfilePath := filepath.Join(conanHomeDir, INITIALIZE_DEFAULT_PROFILE_REL_PATH)
	if !IsFileExists(defaultProfilePath) {
		t.Errorf("Expected default profile file to exist. Path: %s\n", defaultProfilePath)
	}

	fileBytes, readErr := os.ReadFile(defaultProfilePath)
	if readErr != nil {
		t.Errorf("Failed to read created profile file. Error: %v\n", readErr)
	}
	fileContent := string(fileBytes)
	if strings.Contains(fileContent, INITIALIZE_DEFAULT_PROFILE_OS_PLACEHOLDER) ||
		strings.Contains(fileContent, INITIALIZE_DEFAULT_PROFILE_ARCH_PLACEHOLDER) {
		t.Errorf("Expected placeholders to be replaced.\nContent:\n%s\n", fileContent)
	}
	if !strings.Contains(fileContent, "os=Macos") || !strings.Contains(fileContent, "arch=armv8") {
		t.Errorf("Expected os/arch values in created profile file.\nContent:\n%s\n", fileContent)
	}
}

/*
Unit Test: verify UpdateDefaultProfileOsArch replaces malformed profile content with template
*/
func TestInitialize_UpdateDefaultProfileOsArch_Success_ReplaceMalformedProfile(t *testing.T) {
	// create malformed default profile file
	conanHomeDir := slttestlib.TempDir(t)
	profilesDir := filepath.Join(conanHomeDir, "profiles")
	os.MkdirAll(profilesDir, os.ModePerm)
	os.WriteFile(filepath.Join(profilesDir, "default"), []byte("invalid profile content"), os.ModePerm)

	// execute method with detected os/arch values
	values := map[string]string{"os": "Linux", "arch": "x86_64"}
	actualErr := UpdateDefaultProfileOsArch(values, conanHomeDir)

	// verify malformed profile was replaced
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}

	fileBytes, readErr := os.ReadFile(filepath.Join(profilesDir, "default"))
	if readErr != nil {
		t.Errorf("Failed to read profile file. Error: %v\n", readErr)
	}
	fileContent := string(fileBytes)
	if !strings.Contains(fileContent, "os=Linux") || !strings.Contains(fileContent, "arch=x86_64") {
		t.Errorf("Expected malformed profile to be replaced with template values.\nContent:\n%s\n", fileContent)
	}
}

/*
Unit Test: verify UpdateDefaultProfileOsArch returns error when map is empty
*/
func TestInitialize_UpdateDefaultProfileOsArch_Fail_EmptyMap(t *testing.T) {
	// execute method with empty map
	actualErr := UpdateDefaultProfileOsArch(map[string]string{}, slttestlib.TempDir(t))

	// verify validation error is returned
	if actualErr == nil {
		t.Error("Expected error but was nil.")
	}
	if !strings.EqualFold(ERR_MSG_DETECT_PROFILE_NO_OS_ARCH, actualErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %s\n",
			ERR_MSG_DETECT_PROFILE_NO_OS_ARCH, actualErr.Error())
	}
}

/*
Unit Test: verify UpdateDefaultProfileOsArch returns error when Conan home path is empty
*/
func TestInitialize_UpdateDefaultProfileOsArch_Fail_EmptyConanHome(t *testing.T) {
	// execute method with empty Conan home path
	values := map[string]string{"os": "Linux", "arch": "x86_64"}
	actualErr := UpdateDefaultProfileOsArch(values, "")

	// verify validation error is returned
	if actualErr == nil {
		t.Error("Expected error but was nil.")
	}
	if !strings.EqualFold(ERR_MSG_DETECT_PROFILE_NO_CONAN_HOME, actualErr.Error()) {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual: %s\n",
			ERR_MSG_DETECT_PROFILE_NO_CONAN_HOME, actualErr.Error())
	}
}

/*
Unit Test: verify ExecuteDetectDefaultProfile restores SLT_CONAN_HOME after test error hook
*/
func TestInitialize_ExecuteDetectDefaultProfile_TestErrorHook_RestoresEnv(t *testing.T) {
	// set original env var value before executing command
	originalEnvValue := "original-conan-home-path"
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalEnvValue)
	defer os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)

	// configure test error hook
	TestInitialize_ConanHome_DetectProfile_Err = "simulated profile detect error"
	defer Reset_TestInitialize_GlobalVars()

	// execute method to test behavior
	_, actualErr := ExecuteDetectDefaultProfile(slttestlib.TempDir(t))

	// verify error hook was used and env var was restored
	if actualErr == nil {
		t.Error("Expected error but was nil.")
	}
	if !strings.EqualFold("simulated profile detect error", actualErr.Error()) {
		t.Errorf("Expected simulated error. Actual: %v\n", actualErr)
	}
	if os.Getenv(ENV_VAR_SLT_CONAN_HOME) != originalEnvValue {
		t.Errorf("Expected env var to be restored.\nExpected: %s\nActual: %s\n",
			originalEnvValue, os.Getenv(ENV_VAR_SLT_CONAN_HOME))
	}
}

/*
Unit Test: verify SetDefaultProfile updates profile using test map values
*/
func TestInitialize_SetDefaultProfile_Success_UsesTestMap(t *testing.T) {
	// create profile file with template os/arch values
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, GetDefaultProfileContents(), t)

	// configure test detect profile values
	CONAN_TESTS_RUNNING = true
	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   "Macos",
		"arch": "armv8",
	}
	defer disableDetectProfileInstallTests()

	// execute method to test behavior
	actualStatus := SetDefaultProfile(conanHomeDir)
	expectedStatus := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_SUCCESS, "Macos", "armv8")

	// verify success status and updated profile file
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected status to match.\nExpected: %s\nActual: %s\n",
			expectedStatus, actualStatus)
	}

	defaultProfilePath := filepath.Join(conanHomeDir, INITIALIZE_DEFAULT_PROFILE_REL_PATH)
	fileBytes, readErr := os.ReadFile(defaultProfilePath)
	if readErr != nil {
		t.Errorf("Failed to read default profile file. Error: %v\n", readErr)
	}
	fileContent := string(fileBytes)
	if !strings.Contains(fileContent, "os=Macos") || !strings.Contains(fileContent, "arch=armv8") {
		t.Errorf("Expected default profile to contain detected values.\nContent:\n%s\n", fileContent)
	}
}

/*
Unit Test: verify SetDefaultProfile returns read error when default profile file is missing
*/
func TestInitialize_SetDefaultProfile_Fail_TempDir(t *testing.T) {
	// disable test fallback behavior
	CONAN_TESTS_RUNNING = false
	TestInitialize_ConanHome_DirPath = ""
	defer func() {
		CONAN_TESTS_RUNNING = false
		TestInitialize_ConanHome_DirPath = ""
	}()

	// execute method with empty Conan home path
	actualStatus := SetDefaultProfile("")

	// verify read error occurs before temp directory creation
	if !strings.Contains(actualStatus, "failed to read default profile file. cause:") {
		t.Errorf("Expected read error status when default profile file is missing.\nActual: %s\n", actualStatus)
	}
}

/*
Unit Test: verify SetDefaultProfile returns detect command error from test hook
*/
func TestInitialize_SetDefaultProfile_Fail_DetectCommand(t *testing.T) {
	// create profile file with template os/arch values
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, GetDefaultProfileContents(), t)

	// configure detect command test error hook
	CONAN_TESTS_RUNNING = false
	TestInitialize_ConanHome_DetectProfile_Map = nil
	TestInitialize_ConanHome_DetectProfile_Err = "simulated detect command failure"
	defer Reset_TestInitialize_GlobalVars()

	// execute method to test behavior
	actualStatus := SetDefaultProfile(conanHomeDir)
	expectedStatus := fmt.Sprintf(ERR_MSG_DETECT_PROFILE_CMD, "simulated detect command failure")

	// verify detect command failure status
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected status to match.\nExpected: %s\nActual: %s\n",
			expectedStatus, actualStatus)
	}
}

/*
Unit Test: verify SetDefaultProfile returns update error when profile file is read-only
*/
func TestInitialize_SetDefaultProfile_Fail_UpdateProfile(t *testing.T) {
	// Skip this test if running on Windows
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		// Windows does not honor file permissions
		// Linux does not honor the file's read-only permission, for some unknown reason.
		t.Skip("Skipping test on Windows and Linux")
	}
	// create read-only malformed profile file
	conanHomeDir := slttestlib.TempDir(t)
	profilesDir := filepath.Join(conanHomeDir, "profiles")
	os.MkdirAll(profilesDir, os.ModePerm)
	readOnlyProfilePath := filepath.Join(profilesDir, "default")
	os.WriteFile(readOnlyProfilePath, []byte("invalid profile content without settings section"), 0444)

	// configure test detect profile values
	CONAN_TESTS_RUNNING = true
	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   "Macos",
		"arch": "armv8",
	}
	defer disableDetectProfileInstallTests()

	// execute method to test behavior
	actualStatus := SetDefaultProfile(conanHomeDir)

	// verify update failure status
	if !strings.Contains(actualStatus, "failed to updated default profile os and arch") {
		t.Errorf("Expected update failure status.\nActual: %s\n", actualStatus)
	}

	// restore file permissions for cleanup
	os.Chmod(readOnlyProfilePath, os.ModePerm)
}

/*
Unit Test: verify InstallConanConfigResources includes default profile success status
*/
func TestInitialize_InstallConanConfigResources_IncludesDefaultProfileStatus(t *testing.T) {
	// create target Conan home and source config resources
	conanHomeDir := slttestlib.TempDir(t)
	sourceDir := slttestlib.TempDir(t)
	CreateConanConfigResources(sourceDir, "", true, "123", t)

	// configure test detect profile values
	CONAN_TESTS_RUNNING = true
	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   "Linux",
		"arch": "x86_64",
	}
	defer disableDetectProfileInstallTests()

	// execute install method
	actualStatus, actualErr := InstallConanConfigResources(conanHomeDir, sourceDir)
	expectedProfileStatus := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_SUCCESS, "Linux", "x86_64")

	// verify install status includes default profile success message
	if actualErr != nil {
		t.Errorf("Expected no error. Error: %v\n", actualErr)
	}
	if !strings.Contains(actualStatus, expectedProfileStatus) {
		t.Errorf("Expected install status to include default profile success message.\nExpected to contain: %s\nActual: %s\n",
			expectedProfileStatus, actualStatus)
	}
}

/*
Unit Test: verify SetDefaultProfile skips detect when default profile already has concrete os/arch values
*/
func TestInitialize_SetDefaultProfile_SkipDetect_AlreadyUpdated(t *testing.T) {
	// create profile file with concrete os/arch values
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, `[settings]
os=Linux
arch=x86_64`, t)

	// execute method to test behavior
	actualStatus := SetDefaultProfile(conanHomeDir)
	expectedStatus := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_ALREADY_UPDATED, "Linux", "x86_64")

	// verify detect flow is skipped
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected status to match.\nExpected: %s\nActual: %s\n",
			expectedStatus, actualStatus)
	}
}

/*
Unit Test: verify SetDefaultProfile continues detect flow when profile has template os/arch values
*/
func TestInitialize_SetDefaultProfile_ContinueDetect_TemplateValues(t *testing.T) {
	// create profile file with template os/arch values
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, GetDefaultProfileContents(), t)

	// configure test detect profile values
	CONAN_TESTS_RUNNING = true
	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   "Macos",
		"arch": "armv8",
	}
	defer disableDetectProfileInstallTests()

	// execute method to test behavior
	actualStatus := SetDefaultProfile(conanHomeDir)
	expectedStatus := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_SUCCESS, "Macos", "armv8")

	// verify detect flow continues and updates profile
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected status to match.\nExpected: %s\nActual: %s\n",
			expectedStatus, actualStatus)
	}
}

/*
Unit Test: verify SetDefaultProfile continues detect flow when profile is missing os/arch values
*/
func TestInitialize_SetDefaultProfile_ContinueDetect_MissingOsArch(t *testing.T) {
	// create profile file without os/arch values
	conanHomeDir := slttestlib.TempDir(t)
	createDefaultProfileFile(conanHomeDir, `[settings]
compiler=gcc`, t)

	// configure test detect profile values
	CONAN_TESTS_RUNNING = true
	TestInitialize_ConanHome_DetectProfile_Map = map[string]string{
		"os":   "Macos",
		"arch": "armv8",
	}
	defer disableDetectProfileInstallTests()

	// execute method to test behavior
	actualStatus := SetDefaultProfile(conanHomeDir)
	expectedStatus := fmt.Sprintf(INITIALIZE_STATUS_MSG_DETECT_PROFILE_SUCCESS, "Macos", "armv8")

	// verify detect flow continues and updates profile
	if !strings.EqualFold(expectedStatus, actualStatus) {
		t.Errorf("Expected status to match.\nExpected: %s\nActual: %s\n",
			expectedStatus, actualStatus)
	}
}

/*
Unit Test: verify SetDefaultProfile returns read error when default profile file is missing
*/
func TestInitialize_SetDefaultProfile_Fail_ReadDefaultProfile(t *testing.T) {
	// execute method without creating default profile file
	actualStatus := SetDefaultProfile(slttestlib.TempDir(t))

	// verify read error status is returned
	if !strings.Contains(actualStatus, "failed to read default profile file. cause:") {
		t.Errorf("Expected read error status.\nActual: %s\n", actualStatus)
	}
}
