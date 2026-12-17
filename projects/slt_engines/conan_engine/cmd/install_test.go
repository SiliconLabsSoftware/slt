/*******************************************************************************
 * @file
 * @brief Tests installation of Conan packages and their resolved dependencies.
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
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

/*
Test Setup: create and setup resources for tests
*/
func TestInstall_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

// *********** SYSTEM TESTS ****************

/*
NB: these tests use rootCmd to execute the install cmd, which has a similar
flow of execution as executing {conan_engine.exe install} from command line
*/

/*
System Level Test: test install command with IDs and show progress

NB: this test similar to TestInstall_ExecuteInstallCmd_WithProgress_Success(),
except it uses rootCmd to execute the install cmd
*/
func TestInstall_SystemTest_WithProgress_Success(t *testing.T) {

	// 1. Setup input arguments
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	refs := ""
	TestInstall_SuccessOutput = "capture success output"
	installId = ids
	isShowProgress := true
	installShowProgress = true

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	// set up 'download cache' directory
	dcFilenames := []string{"package1.tgz", "package2.tgz"}
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	dcFilePaths := CreateConanDownloadCache(conanHomeDir, dcFilenames, t)
	/*downloadCacheDir := filepath.Join(conanHomeDir, CONAN_CFG_DOWNLOAD_CACHE_DIRNAME)
	createDwnldCacheDirErr := os.MkdirAll(downloadCacheDir, os.ModePerm)
	if createDwnldCacheDirErr != nil {
		t.Errorf("Error creating download cache in test CONAN_HOME dir. Error: %v\n", createDwnldCacheDirErr)
	}
	fileContent := ""
	for _, dcFilename := range downloadCacheFilenames {
		CreateConanConfigFile(downloadCacheDir, dcFilename, fileContent, t)
		if !IsFileExists(filepath.Join(downloadCacheDir, dcFilename)) {
			t.Errorf("Expected download_cache file '%s' to exist.\n", dcFilename)
		}
	}*/

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	args := []string{"install", "--id", ids, "--show-progress", "--initialize"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

	assert.False(t, installExecutionTime.IsZero(), "Expected installExecutionTime to be non-zero if show progress is true")

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestInstall_SuccessOutput) == 0 {
		t.Error("Expected Install status message to non-empty on success")
	}
	if !strings.EqualFold(TestInstall_SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), TestInstall_SuccessOutput)
	}

	//Confirm Progress
	if TestInstall_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}

	includeProgressDoneInOutputStatus := true
	isInitialize := true
	expectedProgressOutput := Get_ConanInstallProgress_Success_ThreePackages(includeProgressDoneInOutputStatus, isInitialize)
	if !strings.EqualFold(expectedProgressOutput, TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n=== Expected output==\n'%s'\n=== Actual Output ===\n'%s'\n",
			expectedProgressOutput, TestInstall_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestInstall_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestInstall_ProgressStderr_Logger.String())
	}

	// verify 'download cache'
	if len(*dcFilePaths) == 0 {
		t.Error("Expected at least one 'download cache' file, but size == 0")
	} else {
		// confirm all files in 'download cache' were deleted after successful install
		for _, dcFilepath := range *dcFilePaths {
			if !IsFileExists(dcFilepath) {
				t.Errorf("Expected download_cache file '%s' to NOT exist.\n", dcFilepath)
			}
		}
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
System Level Test: test install command with package IDs read from --id-file,
show progress, initialize, and JSON output written to --output-file

NB: this test is similar to TestInstall_SystemTest_WithProgress_Success(),
except it uses --id-file instead of --id as input
*/
func TestInstall_SystemTest_WithProgress_Success_IdFile(t *testing.T) {
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	refs := ""
	TestInstall_SuccessOutput = "capture success output"
	installId = ""
	isShowProgress := true
	installShowProgress = true

	idFilePath := filepath.Join(slttestlib.TempDir(t), "install_ids.txt")
	writeErr := os.WriteFile(idFilePath, []byte(ids), 0644)
	if writeErr != nil {
		t.Fatalf("Failed to write id-file for test: %v", writeErr)
	}

	outputFilePath := filepath.Join(slttestlib.TempDir(t), "install_output.json")

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	dcFilenames := []string{"package1.tgz", "package2.tgz"}
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	dcFilePaths := CreateConanDownloadCache(conanHomeDir, dcFilenames, t)

	expectedOutputStrings := []string{}
	args := []string{"install", "--id-file", idFilePath, "--show-progress", "--initialize", "--output-file", outputFilePath}

	RootSystemLevelTester(args, expectedOutputStrings, t)

	assert.False(t, installExecutionTime.IsZero(), "Expected installExecutionTime to be non-zero if show progress is true")

	if len(TestInstall_SuccessOutput) == 0 {
		t.Error("Expected Install status message to non-empty on success")
	}
	if !strings.EqualFold(TestInstall_SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), TestInstall_SuccessOutput)
	}

	fileContents, readErr := os.ReadFile(outputFilePath)
	if readErr != nil {
		t.Fatalf("Expected output file to exist and be readable, got error: %v", readErr)
	}
	expectedJson := Get_ConanEngineInstallResultsJson_Success_ThreePackages()
	if !strings.EqualFold(string(fileContents), expectedJson) {
		t.Errorf("Expected output file contents to match install JSON.\nExpected: %s\nActual: %s\n",
			expectedJson, string(fileContents))
	}
	if !strings.EqualFold(string(fileContents), TestInstall_SuccessOutput) {
		t.Errorf("Expected output file contents to match TestInstall_SuccessOutput.\nExpected: %s\nActual: %s\n",
			TestInstall_SuccessOutput, string(fileContents))
	}

	if TestInstall_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}

	includeProgressDoneInOutputStatus := true
	isInitialize := true
	expectedProgressOutput := Get_ConanInstallProgress_Success_ThreePackages(includeProgressDoneInOutputStatus, isInitialize)
	if !strings.EqualFold(expectedProgressOutput, TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n=== Expected output==\n'%s'\n=== Actual Output ===\n'%s'\n",
			expectedProgressOutput, TestInstall_ProgressStdout_Logger.String())
	}

	if TestInstall_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestInstall_ProgressStderr_Logger.String())
	}

	if len(*dcFilePaths) == 0 {
		t.Error("Expected at least one 'download cache' file, but size == 0")
	} else {
		for _, dcFilepath := range *dcFilePaths {
			if !IsFileExists(dcFilepath) {
				t.Errorf("Expected download_cache file '%s' to NOT exist.\n", dcFilepath)
			}
		}
	}

	Reset_Install_GlobalVars()
}

/*
System Level Test: test install command with IDs and show progress

NB: this test similar to TestInstall_ExecuteInstallCmd_WithProgress_Success(),
except it uses rootCmd to execute the install cmd and remotes are provided
*/
func TestInstall_SystemTest_WithProgress_WithRemotes_Success(t *testing.T) {
	// Flow of Execution:
	//  install cmd

	// SETUP: Setup input arguments
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	refs := ""
	TestInstall_TempRemoteNamesArr = []string{"tempRemoteA", "tempRemoteB"}
	TestInstall_SuccessOutput = "capture success output"

	// REMOTE URLs
	remoteUrl1 := "https://www.silabs.com/conan/repos/ga"
	remoteUrl2 := "https://www.silabs.com/conan/repos/%24p%3Acial+ch%40r%24%2B%2B"
	remoteUrls := fmt.Sprintf("%s|%s", remoteUrl1, remoteUrl2)

	installId = ids
	isShowProgress := true
	installShowProgress = true
	installInitialize = false
	installRemotes = remoteUrls

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe install <args>}
	stdoutSimulatedOutput3 := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput3 := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput3, stderrSimulatedOutput3, conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3)

	// set up 'download cache' directory
	dcFilenames := []string{"package1.tgz", "package2.tgz"}
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	dcFilePaths := CreateConanDownloadCache(conanHomeDir, dcFilenames, t)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"install", "--id", ids, "--show-progress", "--remotes", remoteUrls}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestInstall_SuccessOutput) == 0 {
		t.Error("Expected Install status message to be non-empty on success")
	}
	if !strings.EqualFold(TestInstall_SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), TestInstall_SuccessOutput)
	}

	//Confirm Progress
	if TestInstall_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}

	// create progress output for cmd run
	expectedInitConanHomeDir := PROGRESS_PREFIX + PROGRESS_INIT_CONAN_HOME_DIR
	// 3) cmd: install
	includeProgressDoneInOutputStatus := false
	isInitialize := false
	expectedInstallProgressOutput := Get_ConanInstallProgress_Success_ThreePackages(includeProgressDoneInOutputStatus, isInitialize)

	// create complete progress output from each sub-progress
	expectedProgressOutput := fmt.Sprintf("%s\n%s%s%s\n",
		expectedInitConanHomeDir,
		expectedInstallProgressOutput,
		PROGRESS_PREFIX, PROGRESS_DONE)

	if !strings.Contains(expectedProgressOutput, TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n=== Expected output==\n'%s'\n=== Actual Output ===\n'%s'\n",
			expectedProgressOutput, TestInstall_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestInstall_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr output: %s\n", TestInstall_ProgressStderr_Logger.String())
	}

	// verify 'download cache'
	if len(*dcFilePaths) == 0 {
		t.Error("Expected at least one 'download cache' file, but size == 0")
	} else {
		// confirm all files in 'download cache' were deleted after successful install
		for _, dcFilepath := range *dcFilePaths {
			if !IsFileExists(dcFilepath) {
				t.Errorf("Expected download_cache file '%s' to NOT exist.\n", dcFilepath)
			}
		}
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestInstall_SystemTest_Error_InvalidFlagArgs(t *testing.T) {

	args := []string{"install", "--id", "zigbee/1.2.3", "--format", "json"}
	expectedOutputStrings := []string{"Error: unknown flag: --format", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

	Reset_Install_GlobalVars()
}

/*
System Level Test: provide all valid arguments and flag using. Test using rootCmd.
to confirm recipe contents are correct and command line args are correct.
*/
func TestInstall_SystemTest_Success_RecipeAndCmdArgs(t *testing.T) {
	// 1. Setup input arguments
	idsList := []string{"gcc-arm-none-eabi/12.2.rel1@silabs/latest", "gecko-sdk/4.5.0-0.dev@silabs", "suds-cli/1.12.0@silabs/stable"}
	ids := strings.Join(idsList, ";")
	//ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	refs := ""

	installId = ids
	isShowProgress := false
	installShowProgress = false
	installUpdate = false

	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "5ms"

	// IMPORTANT: initialize global with non-empty strings to trigger
	// capturing their recipe content and cmd args during tests
	TestCommon_CreateRecipe_Contents = "capture contents"
	TestInstall_ConanCmd = "capture cmd args"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	slconfTempDir := slttestlib.TempDir(t)
	args := []string{"install", "--id", ids, "--update", "--g", "SLConf", "--of", slconfTempDir}

	// Execute method to test behavior
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// Recipe Contents: confirm they are valid
	if len(TestCommon_CreateRecipe_Contents) == 0 {
		t.Error("Expected Install receipe contents to be non-empty")
	}

	for _, anId := range idsList {
		if !strings.Contains(TestCommon_CreateRecipe_Contents, anId) {
			t.Errorf("Expected recipe contents to contain package ID.\nExpected ID: %s\nRecipe Contents: %s\n",
				anId, TestCommon_CreateRecipe_Contents)
		}
	}

	// Command Args: check for expected values
	if len(TestInstall_ConanCmd) == 0 {
		t.Error("Expected install command to be set, but length was zero.")
	}

	expectedCmdPrefix := "install " + os.TempDir()
	if !strings.HasPrefix(TestInstall_ConanCmd, expectedCmdPrefix) {
		t.Errorf("Expected command prefix to match.\n=== Expected Prefix==\n'%s'\n=== Actual Cmd ===\n'%s'\n",
			expectedCmdPrefix, TestInstall_ConanCmd)
	}

	expecedCmdSuffix := "-f json --profile default --update -g SLConf -of " + slconfTempDir
	if !strings.HasSuffix(TestInstall_ConanCmd, expecedCmdSuffix) {
		t.Errorf("Expected command suffix to match.\n=== Expected Suffix==\n'%s'\n=== Actual Cmd ===\n'%s'\n",
			expecedCmdSuffix, TestInstall_ConanCmd)
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()

}

func TestInstall_SystemTest_UserCancel_Success_OnePkgInstalled(t *testing.T) {
	// Executor #1 - Setup input arguments
	idsList := []string{"matter_extension/2.5.0@silabs"}
	ids := strings.Join(idsList, ";")

	refs := ""
	TestInstall_SuccessOutput = "capture success output"
	installId = ids
	isShowProgress := false
	installShowProgress = false
	installUpdate = false

	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := GetInstall_Conan_StderrOutput_UserCancel_1stCmd()
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// IMPORTANT: initialize global with non-empty strings to trigger
	// capturing their recipe content and cmd args during tests
	//TestCommon_CreateRecipe_Contents = "capture contents"
	//TestInstall_ConanCmd = "capture cmd args"

	// Executor #1 - set executor to simulate install command cancelled by user
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput1, stderrSimulatedOutput1, conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1)

	// Executor #2 - Setup input arguments
	stdoutSimulatedOutput2 := GetInstall_Conan_StdoutOutput_UserCancel_2ndCmd_FindPkgInstalled()
	stderrSimulatedOutput2 := GetInstall_Conan_StderrOutput_UserCancel_2ndCmd_FindPkgInstalled()
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	// Executor #2 - set executor to simulate command to find installed pkgs after user cancellation
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput2, stderrSimulatedOutput2, conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	slconfTempDir := slttestlib.TempDir(t)
	args := []string{"install", "--id", ids, "--update", "--g", "SLConf", "--of", slconfTempDir}

	// Execute method to test behavior
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// confirm output - one pkg installed successfully before user cancellation
	if len(TestInstall_SuccessOutput) == 0 {
		t.Error("Expected Install receipe contents to be non-empty")
	}

	expectedStdout := `[{"id":"simplicity-sdk","version":"2024.12.0","path":"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl6e4cd85d505af\\p","ref":"simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23","packageType":"","remote":""}]`
	if !strings.HasPrefix(expectedStdout, TestInstall_SuccessOutput) {
		t.Errorf("Expected output for success pkg install to match.\n=== Expected Output==\n'%s'\n=== Actual Output ===\n'%s'\n",
			expectedStdout, TestInstall_SuccessOutput)
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()

}

func TestInstall_SystemTest_UserCancel_OneInvalidPkg_OnePkgInstalled(t *testing.T) {
	// EXECUTOR #1 - Setup input arguments
	//idsList := []string{"matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af"}
	installedPkgIds := []string{"matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af",
		"simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23",
		"wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6"}
	refs := strings.Join(installedPkgIds, ";")

	ids := ""
	TestInstall_SuccessOutput = "capture success output"
	TestInstall_ErrorOutput = "capture error output"
	installId = ids
	isShowProgress := false
	installShowProgress = false
	installUpdate = false
	// CMD #1 - simulate install command cancelled by user that results in:
	// A) one successful simplicity-sdk pkg installation - triggers Executor #4
	// B) one invalid (corrupt) wiseconnect pkg with corrupt installation - triggers Executors #2 & #3

	// EXECUTOR #1 - set up {conan_engine install <args>} args for 1st cmd (1/4)
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := GetInstall_Conan_StderrOutput_UserCancel_OneCorrupt()
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// IMPORTANT: initialize global with non-empty strings to trigger
	// capturing their recipe content and cmd args during tests
	//TestCommon_CreateRecipe_Contents = "capture contents"
	//TestInstall_ConanCmd = "capture cmd args"

	// set executor to simulate install command
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput1, stderrSimulatedOutput1, conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1)

	// EXECUTOR #2 - Setup {conan_engine list --local-cache} for {conan_engine uninstall <args>} input arguments (2/4)
	// temporarily replace GetAllInstallPackagePaths() function pointer with func that returns test installed packages
	originalFunc := GetInstalledPackagesFunc
	defer func() { GetInstalledPackagesFunc = originalFunc }()
	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	for _, installedPkgId := range installedPkgIds {
		var installedPkg ConanPkgRef
		installedPkg.load(installedPkgId)
		output.InstalledPackages = append(output.InstalledPackages, installedPkg)
	}
	output.Errors = make([]string, 0)
	GetInstalledPackagesFunc = func(any InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput { return output }
	/*stdoutSimulatedOutput2 := `{
		"Local Cache": {
		"matter_extension/2.5.0@silabs": {},
		"simplicity-sdk/2024.12.0@silabs": {},
		"wiseconnect/3.4.0@silabs": {}
		}
		}`
	stderrSimulatedOutput2 := ""
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	// EXECUTOR #2 - set executor to simulate command to uninstall invalid/corrupt pkgs during user cancellation
	ids = "wiseconnect/3.4.0@silabs"
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput2, stderrSimulatedOutput2, conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2)*/

	// EXECUTOR #3 - Setup {conan_engine uninstall <args>} input arguments (3/4)
	stdoutSimulatedOutput3 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}: Removed recipe and all binaries`, "{PKG_ID}", installedPkgIds[2])
	stderrSimulatedOutput3 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", strings.Split(installedPkgIds[2], "#")[0])
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "0ms"

	ids = "wiseconnect/3.4.0@silabs"
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput3, stderrSimulatedOutput3, conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3)

	// EXECUTOR #4 - 2nd install canceled by user - Setup {conan_engine install <args>} input arguments (3/4)
	stdoutSimulatedOutput4 := ""                                                //GetInstall_Conan_StdoutOutput_UserCancel_2ndCmd_FindPkgInstalled()
	stderrSimulatedOutput4 := GetInstall_Conan_StderrOutput_UserCancel_1stCmd() //GetInstall_Conan_StderrOutput_UserCancel_2ndCmd_FindPkgInstalled()
	conanSimulatedErrorMsg4 := ""
	timeBetweenSimulatedStdxxxOutput4 := "0ms"

	// EXECUTOR #4 - set executor to simulate command to re-install pkg
	ids = ""
	refs = strings.Join(installedPkgIds, ";")
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput4, stderrSimulatedOutput4, conanSimulatedErrorMsg4,
		timeBetweenSimulatedStdxxxOutput4)

	// EXECUTOR #5 - set executor to simulate command to find pkgs installed successfully before user cancellation
	/*ids = "simplicity-sdk/2024.12.0@silabs"
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput4, stderrSimulatedOutput4, conanSimulatedErrorMsg4,
		timeBetweenSimulatedStdxxxOutput4)*/

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	slconfTempDir := slttestlib.TempDir(t)
	args := []string{"install", "--ref", strings.Join(installedPkgIds, ";"), "--update", "--g", "SLConf", "--of", slconfTempDir}

	// Execute method to test behavior
	RootSystemLevelTester(args, expectedOutputStrings, t)

	// confirm output - one pkg installed successfully before user cancellation
	if len(TestInstall_ErrorOutput) == 0 {
		t.Error("Expected Install error output to be non-empty")
	}

	expectedErrorKeyword := `SystemExit`
	if !strings.Contains(TestInstall_ErrorOutput, expectedErrorKeyword) {
		t.Errorf("Expected error output to contain keyword.\n=== Expected Keyword==\n'%s'\n=== Actual Error Output ===\n'%s'\n",
			expectedErrorKeyword, TestInstall_ErrorOutput)
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

// *************** UNIT TESTS ****************

// ================= ExecuteInstallCmd() ===============

/*
Unit Test: validate create recipe error from ExecuteInstallCmd()
*/
func TestInstall_ExecuteInstallCmd_CreateRecipeError(t *testing.T) {
	// 1. set inputs
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	refs := ""
	//isShowProgress := false
	var extraArgs []string

	// 2. Test - create recipe fails - manually set env var to trigger failure
	errorMsg := "Error creating requirements for recipe"
	TestCommon_CreateRecipe_Error1 = errorMsg
	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isShowProgress := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	// 3. execute method to test behavior
	err := ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	if err != nil {
		// error returned should be nil since it is manually written to stderr
		// and installCmd returns nil for error to avoid double error reporting
		t.Errorf("Expected error to be nil.\nError: '%s'\n", err.Error())
	}

	// 4. Confirm error message creating recipe file
	if !strings.EqualFold(TestCommon_CreateRecipe_ErrorOutput, errorMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
			errorMsg, TestCommon_CreateRecipe_ErrorOutput)
	}

	if len(TestCommon_CreateRecipe_Contents) != 0 {
		t.Errorf("Expected recipe contents to be empty.\nContent: '%s'\n",
			TestCommon_CreateRecipe_Contents)
	}

	// 5. validate error from ExecuteInstallCmd()
	if !strings.EqualFold((*testValues).ErrorOutput, errorMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", errorMsg, err.Error())
	}

	// 6. clear up env var
	Reset_Install_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: ExecuteInstallCmd() stops before recipe creation when package versions fail
validation and reports the aggregated validation error in testValues.ErrorOutput.
*/
func TestInstall_ExecuteInstallCmd_Error_InvalidPackageVersion(t *testing.T) {
	pkgIds := "gecko-sdk/1.2.3-Beta@silabs"
	pkgRefs := ParseConanRefs(pkgIds)
	expectedErrMsg := ValidateConanPkgVersions(pkgRefs).Error()

	testValues := CreateDefaultInstallTestValues()

	err := ExecuteInstallCmd(&installParams{
		ids:              pkgIds,
		refs:             "",
		extraArgs:        nil,
		useGenerator:     "",
		useSlconfPath:    "",
		remotes:          "",
		isPrettyPrint:    false,
		isShowProgress:   false,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         false,
		isInsecure:       false,
		isOffline:        false,
		useTargetOs:      "",
		useTargetArch:    "",
		useReleaseStream: "",
	}, testValues)

	if err != nil {
		t.Errorf("Expected ExecuteInstallCmd() to return nil after validation error.\nError: %v", err)
	}
	if !strings.EqualFold(expectedErrMsg, testValues.ErrorOutput) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, testValues.ErrorOutput)
	}
	if len(TestInstall_ConanCmd) > 0 {
		t.Errorf("Expected no conan command when validation fails, got: %s", TestInstall_ConanCmd)
	}

	Reset_Install_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: ExecuteInstallCmd() writes validate-package-versions progress output before
stopping on invalid package versions and reports the validation error.
*/
func TestInstall_ExecuteInstallCmd_Error_InvalidPackageVersion_WithProgress(t *testing.T) {
	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, &TestInstall_ProgressStdout_Logger)

	pkgIds := "gecko-sdk/1.2.3-Beta@silabs"
	pkgRefs := ParseConanRefs(pkgIds)
	expectedErrMsg := ValidateConanPkgVersions(pkgRefs).Error()

	testValues := CreateDefaultInstallTestValues()

	err := ExecuteInstallCmd(&installParams{
		ids:              pkgIds,
		refs:             "",
		extraArgs:        nil,
		useGenerator:     "",
		useSlconfPath:    "",
		remotes:          "",
		isPrettyPrint:    false,
		isShowProgress:   true,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         false,
		isInsecure:       false,
		isOffline:        false,
		useTargetOs:      "",
		useTargetArch:    "",
		useReleaseStream: "",
	}, testValues)

	if err != nil {
		t.Errorf("Expected ExecuteInstallCmd() to return nil after validation error.\nError: %v", err)
	}
	if !strings.EqualFold(expectedErrMsg, testValues.ErrorOutput) {
		t.Errorf("Expected error messages to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrMsg, testValues.ErrorOutput)
	}

	expectedProgress := fmt.Sprintf("%s%s\n", PROGRESS_PREFIX, PROGRESS_VALIDATE_PACKAGE_VERSIONS)
	if !strings.Contains(TestInstall_ProgressStdout_Logger.String(), expectedProgress) {
		t.Errorf("Expected progress output to contain %q, got: %s",
			expectedProgress, TestInstall_ProgressStdout_Logger.String())
	}

	Reset_Install_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

/*
Unit Test: validate install cmd error for ExecuteInstallCmd()
with progress shown and empty JSON output
*/
func TestInstall_ExecuteInstallCmd_WithProgress_Error(t *testing.T) {
	pkgsToInstall := []string{
		"amazon-corretto/17@silabs/slt-demo#a85b6fb5c4db1365af7b9bfd6ff2a19a",
		"zap/2024.02.29-nightly@silabs/matter-demo#4c9f41097caac83a327bffbc17f6e29e",
	}
	// 2. set arguments
	refs := strings.Join(pkgsToInstall, ";")
	ids := "" //"amazon-corretto/17@silabs/slt-demo;zap/2024.02.29-nightly@silabs/matter-demo"
	var extraArgs []string
	installId = refs
	isShowProgress := true
	//installShowProgress = true

	// =====1) 1st install cmd with error
	stdoutSimulatedOutput := ""
	stderrSimulatedOutput := Get_ConanInstallStatus_Error_TwoPackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	// ===== 2) uninstall corrupted/invalid packages
	// temporarily replace GetAllInstallPackagePaths() function pointer with func that returns test installed packages
	originalFunc := GetInstalledPackagesFunc
	defer func() { GetInstalledPackagesFunc = originalFunc }()
	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	for _, pkgId := range pkgsToInstall {
		var installedPkg ConanPkgRef
		installedPkg.load(pkgId)
		output.InstalledPackages = append(output.InstalledPackages, installedPkg)
	}
	output.Errors = make([]string, 0)
	GetInstalledPackagesFunc = func(any InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput { return output }

	// EXECUTOR: simulate {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := fmt.Sprintf(`Remove summary:
Local Cache
%s: Removed recipe and all binaries`, pkgsToInstall[0])
	stderrSimulatedOutput2 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", strings.Split(pkgsToInstall[0], "#")[0])
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput2, stderrSimulatedOutput2, conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2)

	stdoutSimulatedOutput2 = fmt.Sprintf(`Remove summary:
		Local Cache
		%s: Removed recipe and all binaries`, pkgsToInstall[1])
	stderrSimulatedOutput2 = strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", strings.Split(pkgsToInstall[1], "#")[0])
	conanSimulatedErrorMsg2 = ""
	timeBetweenSimulatedStdxxxOutput2 = "0ms"
	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput2, stderrSimulatedOutput2, conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2)

	// ===== 3) 2nd install cmd with error
	stdoutSimulatedOutput3 := ""
	stderrSimulatedOutput3 := Get_ConanInstallStatus_Error_TwoPackages()
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput3, stderrSimulatedOutput3, conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3)

	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	// 3. execute method to test behavior
	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.IsInitialize {
		t.Error("Expected testValues.IsInitialize == false when isInitialize=false, but was true")
	}

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len(TestInstall_SuccessOutput) != 0 {
		t.Error("Expected Install status message to empty due to error")
	}

	//Confirm Progress
	if TestInstall_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}

	includeProgressDoneInOutputStatus := false
	isInitialize := false
	expectedProgressOutput := Get_ConanInstallProgress_Error_TwoPackages(includeProgressDoneInOutputStatus, isInitialize)
	expectedProgressOutput = fmt.Sprintf(`%s%s%s
%s%s
%s%s
%s%s
%s%s
%s%s
`, expectedProgressOutput,
		PROGRESS_PREFIX, PROGRESS_CORRUPTED_PKGS_DETECTED_MSG,
		PROGRESS_PREFIX, pkgsToInstall[0],
		PROGRESS_PREFIX, pkgsToInstall[1],
		PROGRESS_PREFIX, PROGRESS_REMOVING_CORRUPTED_PKGS_MSG,
		PROGRESS_PREFIX, PROGRESS_UNINSTALLED_CORRUPTED_PKGS_SUCCESSFULLY_MSG,
		PROGRESS_PREFIX, PROGRESS_REINSTALL_CMD_MSG)
	if !strings.EqualFold(expectedProgressOutput, TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n=== Expected Progress ==\n'%s'\n=== Actual Progress ===\n'%s'\n",
			expectedProgressOutput, TestInstall_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestInstall_ProgressStderr_Logger.Len() != 0 {
		// error message is not reported during progress, so expect this to be empty
		t.Error("Expected Stderr have empty output.")
	}

	if len((*testValues).ErrorOutput) == 0 {
		t.Error("Expected Install error message to non-empty")
	}
	newErrMsg := TranslateErrorMessage(Get_ConanInstall_ErrorMessage_TwoPackages())
	if !strings.EqualFold(newErrMsg, (*testValues).ErrorOutput) {
		t.Errorf("Expected error output to match.\n=== Expected Error Msg==\n'%s'\n=== Actual Error Msg ===\n'%s'\n",
			newErrMsg, (*testValues).ErrorOutput)
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
Unit Test: validate install cmd success for ExecuteInstallCmd()
with progress shown and JSON output
*/
func TestInstall_ExecuteInstallCmd_WithProgress_Success(t *testing.T) {
	// 2. set arguments
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := true
	installShowProgress = true

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	// set up 'download cache' directory
	dcFilenames := []string{"package1.tgz", "package2.tgz"}
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	dcFilePaths := CreateConanDownloadCache(conanHomeDir, dcFilenames, t)

	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	// 3. execute method to test behavior
	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     true,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	// confirm Build Requirements found in output
	if len((*testValues).BuildReqDepTypeSet) != 1 {
		t.Error("Expected Build Requirements to be found in output")
	}
	expectedBuildReqDepFromOutput := "gcc-arm-none-eabi/12.2.rel1@silabs/latest#2c8aa217fff59d2ceffe7a64c76f62ef"
	actualBuildReqDepFromOutput := (*testValues).BuildRequiresDepsFromOutput[0].getPkgIdStr(false, true, false)
	if !strings.EqualFold(actualBuildReqDepFromOutput, expectedBuildReqDepFromOutput) {
		t.Errorf("Expected Build Requirements package ref to match.\nExpected:%s\nActual: %s\n",
			expectedBuildReqDepFromOutput, actualBuildReqDepFromOutput)
	}

	// Confirm Python Requires type set
	if len((*testValues).PythonReqDepTypeSet) != 1 {
		t.Error("Expected Python Requires to be found in output")
	}
	expectedPythonReqDep := "silabs_package_assistant/1.4.1@silabs|python_requires#a3dbda401281efc2e4dd9bff0ea7dcd4"
	actualPythonReqDep := (*testValues).PythonReqDepTypeSet[0]
	if !strings.EqualFold(actualPythonReqDep, expectedPythonReqDep) {
		t.Errorf("Expected Python Requires package ref to match.\nExpected:%s\nActual: %s\n",
			expectedPythonReqDep, actualPythonReqDep)
	}

	// Confirm Build Requirements type set
	if len((*testValues).BuildReqDepTypeSet) != 1 {
		t.Error("Expected Build Requirements to be found in output")
	}
	expectedBuildReqDep := "gcc-arm-none-eabi/12.2.rel1@silabs/latest|build_requires#2c8aa217fff59d2ceffe7a64c76f62ef"
	actualBuildReqDep := (*testValues).BuildReqDepTypeSet[0]
	if !strings.EqualFold(actualBuildReqDep, expectedBuildReqDep) {
		t.Errorf("Expected Build Requirements package ref to match.\nExpected:%s\nActual: %s\n",
			expectedBuildReqDep, actualBuildReqDep)
	}

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len((*testValues).SuccessOutput) == 0 {
		t.Error("Expected Install status message to non-empty on success")
	}
	if !strings.EqualFold((*testValues).SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), (*testValues).SuccessOutput)
	}

	//Confirm Progress
	if TestInstall_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}

	includeProgressDoneInOutputStatus := true
	isInitialize := true
	expectedProgressOutput := Get_ConanInstallProgress_Success_ThreePackages(includeProgressDoneInOutputStatus, isInitialize)
	if !strings.EqualFold(expectedProgressOutput, TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n=== Expected Progress ==\n'%s'\n=== Actual Progress ===\n'%s'\n",
			expectedProgressOutput, TestInstall_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestInstall_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr Error: %s\n", TestInstall_ProgressStderr_Logger.String())
	}

	// verify 'download cache'
	if len(*dcFilePaths) == 0 {
		t.Error("Expected at least one 'download cache' file, but size == 0")
	} else {
		// confirm all files in 'download cache' were deleted after successful install
		for _, dcFilepath := range *dcFilePaths {
			if !IsFileExists(dcFilepath) {
				t.Errorf("Expected download_cache file '%s' to NOT exist.\n", dcFilepath)
			}
		}
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
Unit Test: validate install cmd success for ExecuteInstallCmd()
with progress shown and JSON output
*/
func TestInstall_ExecuteInstallCmd_WithoutProgress_Success(t *testing.T) {
	// 2. set arguments
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := false

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	// set up 'download cache' directory
	dcFilenames := []string{"package1.tgz", "package2.tgz"}
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	dcFilePaths := CreateConanDownloadCache(conanHomeDir, dcFilenames, t)

	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	// 3. execute method to test behavior
	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.IsInitialize {
		t.Error("Expected testValues.IsInitialize == false when isInitialize=false, but was true")
	}

	// Confirm Success output (data returned from conan_engine.exe to slt.exe)
	if len((*testValues).SuccessOutput) == 0 {
		t.Error("Expected Install status message to non-empty on success")
	}
	if !strings.EqualFold((*testValues).SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), (*testValues).SuccessOutput)
	}

	//Confirm NO Progress
	if TestInstall_ProgressStdout_Logger.Len() > 0 {
		t.Errorf("Expected Stdout have empty output.\n=== Actual Progress ==\n%s\n", TestInstall_ProgressStdout_Logger.String())
	}

	// Confirm Error output
	if TestInstall_ProgressStderr_Logger.Len() != 0 {
		t.Errorf("Expected Stderr have zero output.\nStderr Error: %s\n", TestInstall_ProgressStderr_Logger.String())
	}

	// verify 'download cache'
	if len(*dcFilePaths) == 0 {
		t.Error("Expected at least one 'download cache' file, but size == 0")
	} else {
		// confirm all files in 'download cache' were deleted after successful install
		for _, dcFilepath := range *dcFilePaths {
			if !IsFileExists(dcFilepath) {
				t.Errorf("Expected download_cache file '%s' to NOT exist.\n", dcFilepath)
			}
		}
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
Unit Test: validate that ExecuteInstallCmd() does NOT invoke
InitializeConanHomeDir() when installParams.isInitialize is false.
Asserts (*testValues).IsInitialize remains false.
*/
func TestInstall_ExecuteInstallCmd_Initialize_False(t *testing.T) {
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := false

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	dcFilenames := []string{"package1.tgz", "package2.tgz"}
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	dcFilePaths := CreateConanDownloadCache(conanHomeDir, dcFilenames, t)

	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.IsInitialize {
		t.Error("Expected testValues.IsInitialize == false when isInitialize=false, but was true")
	}

	if len((*testValues).SuccessOutput) == 0 {
		t.Error("Expected Install status message to non-empty on success")
	}
	if !strings.EqualFold((*testValues).SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), (*testValues).SuccessOutput)
	}

	if len(*dcFilePaths) == 0 {
		t.Error("Expected at least one 'download cache' file, but size == 0")
	} else {
		for _, dcFilepath := range *dcFilePaths {
			if !IsFileExists(dcFilepath) {
				t.Errorf("Expected download_cache file '%s' to NOT exist.\n", dcFilepath)
			}
		}
	}

	Reset_Install_GlobalVars()
}

/*
Unit Test: validate that ExecuteInstallCmd() invokes
InitializeConanHomeDir() when conan home is not initialized.
Asserts that TestInitialize_ConanHome_Init_Status_Msg == CONAN_HOME_INIT_STATUS_MSG
to confirm initialization actually executed.
*/
func TestInstall_ExecuteInstallCmd_AutoInitialize_UninitializedConanHome(t *testing.T) {
	// set test var to capture conan home initialization status message
	TestInitialize_ConanHome_Init_Status_Msg = "capture conan home init status msg"
	defer func() {
		Reset_TestInitialize_GlobalVars()
	}()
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
	missingConanHomeDir := filepath.Join(slttestlib.TempDir(t), "missing-conan-home")
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, missingConanHomeDir)

	// save and restore function pointer override
	/*originalFunc := IsConanHomeInitGetConanHomeDirFunc
	defer func() { IsConanHomeInitGetConanHomeDirFunc = originalFunc }()

	// override GetConanHomeDir() to return non-existent path
	IsConanHomeInitGetConanHomeDirFunc = func() string { return missingConanHomeDir }

	// remove required config files from setup conan home so initialization executes
	conanHomeDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	cmdSltPyFile := filepath.Join(conanHomeDir, "extensions", "commands", "cmd_slt.py")
	if err := os.Remove(cmdSltPyFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile)
	}
	if err := os.Remove(cmdSltPyFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}
	globalConfFile := filepath.Join(conanHomeDir, "global.conf")
	if err := os.Remove(globalConfFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile)
	}
	if err := os.Remove(globalConfFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}*/

	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := false

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	// verify testValues.IsInitialize is false before command execution
	if testValues.IsInitialize {
		t.Error("Expected testValues.IsInitialize == false before ExecuteInstallCmd(), but was true")
	}

	// execute method to test behavior
	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	// verify testValues.IsInitialize remains false after command execution
	if !testValues.IsInitialize {
		t.Error("Expected testValues.IsInitialize == true after ExecuteInstallCmd(), but was false")
	}

	if !IsConanHomeInitializedWithRequiredFiles() {
		t.Error("Expected conan home to be initialized with required files, but was false")
	}

	// verify initialization was executed
	if !strings.EqualFold(TestInitialize_ConanHome_Init_Status_Msg, CONAN_HOME_INIT_STATUS_MSG) {
		t.Errorf("Expected init status message.\nExpected: '%s'\nActual: '%s'\n",
			CONAN_HOME_INIT_STATUS_MSG, TestInitialize_ConanHome_Init_Status_Msg)
	}

	if len((*testValues).SuccessOutput) == 0 {
		t.Error("Expected Install status message to non-empty on success")
	}
	if !strings.EqualFold((*testValues).SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), (*testValues).SuccessOutput)
	}

	Reset_Install_GlobalVars()
}

/*
Unit Test: validate that ExecuteInstallCmd() invokes
InitializeConanHomeDir() when installParams.isInitialize is true.
Asserts (*testValues).IsInitialize == true and that
TestInitialize_ConanHome_Init_Status_Msg == CONAN_HOME_INIT_STATUS_MSG
to confirm initialization actually executed.
*/
func TestInstall_ExecuteInstallCmd_Initialize_True(t *testing.T) {
	TestInitialize_ConanHome_Init_Status_Msg = "capture conan home init status msg"
	originalConanHome := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	defer func() {
		if originalConanHome != "" {
			os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalConanHome)
		} else {
			os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
		}
		os.Unsetenv(ENV_VAR_CONAN_HOME)
		Reset_TestInitialize_GlobalVars()
	}()

	conanHomeDir := slttestlib.TempDir(t)
	customContent := ""
	isIncludeTimestampFiles := true
	timestampValue := "123"
	CreateConanConfigResources(conanHomeDir, customContent, isIncludeTimestampFiles, timestampValue, t)

	cmdSltPyFile := filepath.Join(conanHomeDir, "extensions", "commands", "cmd_slt.py")
	if err := os.Remove(cmdSltPyFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile)
	}
	if err := os.Remove(cmdSltPyFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", cmdSltPyFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}
	globalConfFile := filepath.Join(conanHomeDir, "global.conf")
	if err := os.Remove(globalConfFile); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile)
	}
	if err := os.Remove(globalConfFile + INITIALIZE_TIMESTAMP_FILE_EXT); err != nil {
		t.Errorf("Failed to remove required conan config file: %s\n", globalConfFile+INITIALIZE_TIMESTAMP_FILE_EXT)
	}

	os.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHomeDir)

	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := false

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	dcFilenames := []string{"package1.tgz", "package2.tgz"}
	dcFilePaths := CreateConanDownloadCache(conanHomeDir, dcFilenames, t)

	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     true,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	if !testValues.IsInitialize {
		t.Error("Expected testValues.IsInitialize == true when isInitialize=true, but was false")
	}
	if !strings.EqualFold(TestInitialize_ConanHome_Init_Status_Msg, CONAN_HOME_INIT_STATUS_MSG) {
		t.Errorf("Expected init status message.\nExpected: '%s'\nActual: '%s'\n",
			CONAN_HOME_INIT_STATUS_MSG, TestInitialize_ConanHome_Init_Status_Msg)
	}

	if len((*testValues).SuccessOutput) == 0 {
		t.Error("Expected Install status message to non-empty on success")
	}
	if !strings.EqualFold((*testValues).SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected install success output to have match.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), (*testValues).SuccessOutput)
	}

	if len(*dcFilePaths) == 0 {
		t.Error("Expected at least one 'download cache' file, but size == 0")
	} else {
		for _, dcFilepath := range *dcFilePaths {
			if !IsFileExists(dcFilepath) {
				t.Errorf("Expected download_cache file '%s' to NOT exist.\n", dcFilepath)
			}
		}
	}

	Reset_Install_GlobalVars()
}

/*
Unit Test: validate user cancellation of install cmd for ExecuteInstallCmd()
*/
func TestInstall_ExecuteInstallCmd_UserCancel(t *testing.T) {
	// 2. set arguments
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := false
	//installShowProgress = false

	stdoutSimulatedOutput := Get_ConanInstallResultsJson_Success_ThreePackages()
	stderrSimulatedOutput := Get_ConanInstallStatus_Success_ThreePackages()
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "3ms"

	Setup_Install_Executor(ids, refs, isShowProgress,
		stdoutSimulatedOutput, stderrSimulatedOutput, conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput)

	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()
	(*testValues).IsCancelCmdEarlyExecution = true

	// 3. execute method to test behavior
	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	if testValues.IsInitialize {
		t.Error("Expected testValues.IsInitialize == false when isInitialize=false, but was true")
	}

	// 6. confirm test flag was set to true in cancel logic
	if !(*testValues).ConfirmCancellation {
		t.Error("Expected test cancellation flag == true, but was false")
	}

	// Clean up - reset global vars
	TestConanCmdExecutors = []IExecConanCmd{}
	Reset_Install_GlobalVars()
}

/*
Unit Test: validate user cancellation of install cmd for ExecuteInstallCmd()
*/
func TestInstall_ExecuteInstallCmd_MissingArch(t *testing.T) {
	// 1. set arguments
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := false
	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := OS_NAME_MAC
	useTargetArch := ""
	testValues := CreateDefaultInstallTestValues()

	// 2. execute method to test behavior
	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	// 3. confirm error msg set
	if len((*testValues).ErrorOutput) == 0 {
		t.Error("Expected test error message for missing --arch argument, but was empty")
	}

	// 4. confirm error msg
	expectedErrMsg := fmt.Sprintf(ERR_MSG_COMMON_OS_ARCH_MISSING_TMPLT, "arch")
	if (*testValues).ErrorOutput != expectedErrMsg {
		t.Errorf("Expected error message to match.\nExpected: '%s'\nActua: '%s'\n",
			expectedErrMsg, (*testValues).ErrorOutput)
	}

	// Clean up - reset global vars
	//TestConanCmdExecutors = []IExecConanCmd{}
	Reset_Install_GlobalVars()
}

/*
Unit Test: validate user cancellation of install cmd for ExecuteInstallCmd()
*/
func TestInstall_ExecuteInstallCmd_MissingOS(t *testing.T) {
	// 1. set arguments
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs;suds-cli/1.12.0@silabs/stable"
	var extraArgs []string
	installId = ids
	refs := ""
	isShowProgress := false
	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := OS_ARCH_ARM64
	testValues := CreateDefaultInstallTestValues()

	// 2. execute method to test behavior
	ExecuteInstallCmd(&installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}, testValues)

	// 3. confirm error msg set
	if len((*testValues).ErrorOutput) == 0 {
		t.Error("Expected test error message for missing --os argument, but was empty")
	}

	// 4. confirm error msg
	expectedErrMsg := fmt.Sprintf(ERR_MSG_COMMON_OS_ARCH_MISSING_TMPLT, "os")
	if (*testValues).ErrorOutput != expectedErrMsg {
		t.Errorf("Expected error message to match.\nExpected: '%s'\nActua: '%s'\n",
			expectedErrMsg, (*testValues).ErrorOutput)
	}

	// Clean up - reset global vars
	//TestConanCmdExecutors = []IExecConanCmd{}
	Reset_Install_GlobalVars()
}

// This test is generated by GitHub Copilot
func TestExecuteInstallCmd_CancelFileCleanup(t *testing.T) {
	// This test covers the goroutine that cleans up old *.cancel files
	// Setup: create a fake old cancel file and a current PID cancel file
	exePath, err := os.Executable()
	if err != nil {
		t.Fatalf("Failed to get executable path: %v", err)
	}
	dir := filepath.Dir(exePath)
	myPid := os.Getpid()
	oldCancelFile := filepath.Join(dir, "999999.cancel")
	myCancelFile := filepath.Join(dir, fmt.Sprintf("%d.cancel", myPid))

	// Create both files. The current PID file must survive cleanup.
	for _, name := range []string{oldCancelFile, myCancelFile} {
		f, err := os.Create(name)
		if err != nil {
			t.Fatalf("Failed to create cancel file %s: %v", name, err)
		}
		f.Close()
	}
	t.Cleanup(func() {
		os.Remove(oldCancelFile)
		os.Remove(myCancelFile)
	})

	// Call ExecuteInstallCmd (minimal args, will trigger cleanup goroutine)
	_ = ExecuteInstallCmd(&installParams{
		ids:              "",
		refs:             "",
		extraArgs:        nil,
		useGenerator:     "",
		useSlconfPath:    "",
		remotes:          "",
		isPrettyPrint:    false,
		isShowProgress:   false,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         false,
		isInsecure:       false,
		isOffline:        false,
		useTargetOs:      "",
		useTargetArch:    "",
		useReleaseStream: ""},
		CreateDefaultInstallTestValues())

	oldDeleted := false
	for i := 0; i < 30; i++ {
		if _, err := os.Stat(oldCancelFile); os.IsNotExist(err) {
			oldDeleted = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !oldDeleted {
		t.Errorf("Old cancel file was not deleted: %s", oldCancelFile)
	}
	if _, err := os.Stat(myCancelFile); err != nil {
		t.Errorf("Current PID cancel file should remain: %s: %v", myCancelFile, err)
	}

	// Clean up - reset global vars
	//TestConanCmdExecutors = []IExecConanCmd{}
	Reset_Install_GlobalVars()
}

func TestCleanupCancelFiles_KeepsOnlyCurrentPidFile(t *testing.T) {
	exePath, err := os.Executable()
	if err != nil {
		t.Fatalf("Failed to get executable path: %v", err)
	}
	dir := filepath.Dir(exePath)
	myPid := os.Getpid()
	oldCancelFile := filepath.Join(dir, "999999.cancel")
	prefixCancelFile := filepath.Join(dir, fmt.Sprintf("%d4.cancel", myPid))
	myCancelFile := filepath.Join(dir, fmt.Sprintf("%d.cancel", myPid))

	for _, name := range []string{oldCancelFile, prefixCancelFile, myCancelFile} {
		f, err := os.Create(name)
		if err != nil {
			t.Fatalf("Failed to create cancel file %s: %v", name, err)
		}
		f.Close()
	}
	t.Cleanup(func() {
		os.Remove(oldCancelFile)
		os.Remove(prefixCancelFile)
		os.Remove(myCancelFile)
	})

	cleanupCancelFiles()

	if _, err := os.Stat(oldCancelFile); !os.IsNotExist(err) {
		t.Errorf("Old cancel file was not deleted: %s", oldCancelFile)
	}
	if _, err := os.Stat(prefixCancelFile); !os.IsNotExist(err) {
		t.Errorf("Cancel file whose name only contains the PID was not deleted: %s", prefixCancelFile)
	}
	if _, err := os.Stat(myCancelFile); err != nil {
		t.Errorf("Current PID cancel file should remain: %s: %v", myCancelFile, err)
	}
}

//===================== BuildConanInstallCmd() =======================
/*
Unit Test -  BuildConanInstallCmd(): test case where generator
argument is set, but SLConfPath argument is NOT set
*/
func TestInstall_BuildConanInstallCmd_Error_MissingSLConfPathValue(t *testing.T) {

	// 1. setup input variables; set installId to empty string
	installId = "simplicity-commander/1.17.3/@silabs/stable"
	useGenerator := "SLConf"
	useSlconfPath := ""
	isUpdate := false
	profileFilename := ""
	recipePath := ""
	compilerSettings := []string{}
	var testCmdBldr []string
	var testArgs []string

	// 2. execute method to confirm behavior when recipePath == ""
	err := BuildConanInstallCmd(&testCmdBldr, recipePath, testArgs,
		useGenerator, useSlconfPath, isUpdate, profileFilename, compilerSettings)

	// 3. confirm error when recipePath == ""
	if err != nil && !strings.EqualFold(err.Error(), ERR_MSG_RECIPE_PATH_EMPTY) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
			ERR_MSG_RECIPE_PATH_EMPTY, err.Error())
	}

	// 4. execute method to confirm behavior when installSlconfPath == ""
	recipePath = "/path/to/installRecipe.py"
	err = BuildConanInstallCmd(&testCmdBldr, recipePath, testArgs,
		useGenerator, useSlconfPath, isUpdate, profileFilename, compilerSettings)

	// 5. confirm error when installSlconfPath == ""
	if err == nil {
		t.Errorf("Expected error when generator argument is set, but SLConfPath argument is NOT set, but error was nil.")
	}

	// 6. check error when required argument has no value
	expectedErrMsg := "install command has value for generator argument {--g}, but is missing value for SLConf argument {--of}"
	if err != nil && !strings.EqualFold(err.Error(), expectedErrMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}

	// 7. unset values in cmd argument fields within install.go
	installId = ""
	installGenerator = ""
	installSlconfPath = ""

	Reset_Install_GlobalVars()
}

/*
Unit Test -  BuildConanInstallCmd(): test case where generator
argument is NOT set, but SLConfPath argument is set
*/
func TestInstall_BuildConanInstallCmd_Success_MissingGeneratorValue(t *testing.T) {
	// 1. setup input variables; set installId to empty string
	installId = "simplicity-commander/1.17.3/@silabs/stable"
	useGenerator := ""
	useSlconfPath := "/path/to/project/slconf"
	isUpdate := false
	profileFilename := ""
	compilerSettings := []string{}
	var testCmdBldr []string
	recipePath := "/path/to/conanfile.py"
	var testArgs []string

	// 2. execute method to confirm behavior
	err := BuildConanInstallCmd(&testCmdBldr, recipePath, testArgs,
		useGenerator, useSlconfPath, isUpdate, profileFilename, compilerSettings)

	// 3. confirm error when installId == ""
	if err != nil {
		t.Errorf("Unexpected error building command.\nError: %v\n", err)
	}

	// 4. verify command is correct
	expectedCmd := fmt.Sprintf("install %s -f json --profile default -g SLConf -of %s", recipePath, useSlconfPath)
	actualCmd := strings.Join(testCmdBldr, " ")
	if !strings.EqualFold(expectedCmd, actualCmd) {
		t.Errorf("Error - command args did NOT match.\nExpected: '%s'\nActual: '%s'\n", expectedCmd, actualCmd)
	}

	// unset values in cmd argument fields within install.go
	installId = ""
	installGenerator = ""
	installSlconfPath = ""

	Reset_Install_GlobalVars()
}

/*
Unit Test -  BuildConanInstallCmd(): test case where generator
argument is NOT set, but SLConfPath argument is set
*/
func TestInstall_BuildConanInstallCmd_Success_OsArchProfile(t *testing.T) {
	// 1. setup input variables; set installId to empty string
	installId = "simplicity-commander/1.17.3/@silabs/stable"
	useGenerator := "SLConf"
	useSlconfPath := "/path/to/project/slconf"
	isUpdate := false
	profileFilename := OS_NAME_MAC + "_" + OS_ARCH_ARM64
	compilerSettings := []string{}
	var testCmdBldr []string
	recipePath := "/path/to/conanfile.py"
	var testArgs []string

	// 2. execute method to confirm behavior
	err := BuildConanInstallCmd(&testCmdBldr, recipePath, testArgs,
		useGenerator, useSlconfPath, isUpdate, profileFilename, compilerSettings)

	// 3. confirm error when installId == ""
	if err != nil {
		t.Errorf("Unexpected error building command.\nError: %v\n", err)
	}

	// 4. verify command is correct
	expectedCmd := fmt.Sprintf("install %s -f json --profile %s -g SLConf -of %s", recipePath, profileFilename, useSlconfPath)
	actualCmd := strings.Join(testCmdBldr, " ")
	if !strings.EqualFold(expectedCmd, actualCmd) {
		t.Errorf("Error - command args did NOT match.\nExpected: '%s'\nActual: '%s'\n", expectedCmd, actualCmd)
	}

	// unset values in cmd argument fields within install.go

	Reset_Install_GlobalVars()
}

/*
Unit Test -  BuildConanInstallCmd(): test case where compiler settings are provided
*/
func TestInstall_BuildConanInstallCmd_Success_CompilerSettings(t *testing.T) {
	// 1. setup input variables; set installId to empty string
	installId = "simplicity-sdk/2026.6.3/@silabs"
	useGenerator := "SLConf"
	useSlconfPath := "/path/to/project/slconf"
	isUpdate := false
	profileFilename := "default"
	compilerSettings := []string{"compiler.name=gcc", "build.type =Debug", "arch= armv8"}
	var testCmdBldr []string
	recipePath := "/path/to/conanfile.py"
	var testArgs []string

	compilerSettingsMapping := map[string]string{
		"compiler.name": "compiler",
		"build.type":    "build_type",
	}
	// temporarily replace getCompilerSettingsMapping() function pointer with func that returns compiler settings mapping
	originalFunc := installCompilerSettingsMappingFunc
	defer func() { installCompilerSettingsMappingFunc = originalFunc }()
	installCompilerSettingsMappingFunc = func() map[string]string { return compilerSettingsMapping }

	// 2. execute method to confirm behavior
	err := BuildConanInstallCmd(&testCmdBldr, recipePath, testArgs,
		useGenerator, useSlconfPath, isUpdate, profileFilename, compilerSettings)

	// 3. confirm error when installId == ""
	if err != nil {
		t.Errorf("Unexpected error building command.\nError: %v\n", err)
	}

	// 4. verify command is correct
	expectedCmd := fmt.Sprintf("install %s -f json --profile %s -g SLConf -of %s -s compiler=gcc -s build_type=Debug -s arch=armv8", recipePath, profileFilename, useSlconfPath)
	actualCmd := strings.Join(testCmdBldr, " ")
	if !strings.EqualFold(expectedCmd, actualCmd) {
		t.Errorf("Error - command args did NOT match.\nExpected: '%s'\nActual: '%s'\n", expectedCmd, actualCmd)
	}

	// unset values in cmd argument fields within install.go

	Reset_Install_GlobalVars()
}

// ===================== getInstallStatusFromOutput() =====================

/*
Unit Test: validate failure from getInstallStatusFromOutput()
*/
func TestInstall_getInstallStatusFromOutput_Failure(t *testing.T) {
	// 1. create sample of output from failed install command
	cmdStdoutStderr := `Graph root
    sltConanRecipe.py: /path/to/sltConanRecipe.py
Requirements
    gcc-arm-none-eabi/12.2.rel1@silabs/latest#d39e57903bc4398f4a8fc0ba86aab24c - Downloaded (gsdk-conan-production)
ERROR: Package '7-zip/22.01' not resolved: Unable to find '7-zip/22.01' in remotes.`

	// 2. execute method to test behavior
	actualErr := getInstallStatusFromOutput(cmdStdoutStderr)

	// 3. confirm error status is correct: nil for success / not nil for failure
	if actualErr == nil {
		t.Errorf("Expected error to be non-nil, but was nil.\n")
	}

	// 5. confirm error message is correct
	expectedErrMsg := `ERROR: Package '7-zip/22.01' not resolved: Unable to find '7-zip/22.01' in remotes.
`
	if !strings.EqualFold(expectedErrMsg, actualErr.Error()) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, actualErr.Error())
	}
}

/*
Unit Test: validate success for getInstallStatusFromOutput()
*/
func TestInstall_getInstallStatusFromOutput_Success(t *testing.T) {
	// 1. create sample of output from successfully install command
	cmdStdoutStderr := `-------- Downloading 2 packages --------
	7-zip/22.01@silabs/stable: Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'gsdk-conan-production'
	7-zip/22.01@silabs/stable: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
	7-zip/22.01@silabs/stable: Downloaded package revision ec3e2a8a4db1f87ce2221aaf4d738db7
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Retrieving package 522dcea5982a3f8a5b624c16477e47195da2f84f from remote 'gsdk-conan-production'
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloading 321.3MB conan_package.tgz
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloaded 291.8MB 90% conan_package.tgz
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Decompressing 321.3MB conan_package.tgz
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Package installed 522dcea5982a3f8a5b624c16477e47195da2f84f
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloaded package revision 50d412cbb259453a8880519f9aed8868
	
	======== Finalizing install (deploy, generators) ========
	sltConanRecipe1637810300.py: Generating aggregated env files
	sltConanRecipe1637810300.py: Generated aggregated env files: ['conanbuild.bat', 'conanrun.bat']
	Install finished successfully`

	// 2. execute method to test behavior
	actualErr := getInstallStatusFromOutput(cmdStdoutStderr)

	// 3. confirm error status is correct: nil for success / not nil for failure
	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nActual: '%s'\n", actualErr.Error())
	}
}

/*
Unit Test - getInstallStatusFromOutput(): validate failure even when pkg ID has keyword 'error'
*/
func TestInstall_getInstallStatusFromOutput_Error_PkgWithErrorKeyword(t *testing.T) {
	// 1. conan stderr output that has failure keyword: ERROR (case-sensitive)
	cmdStdoutStderr := GetInstall_Conan_StderrOutput_Error_PkgWithErrorKeyword()

	// 2. execute method to test behavior
	actualErr := getInstallStatusFromOutput(cmdStdoutStderr)

	// 3. confirm error status is correct: nil for success / not nil for failure
	if actualErr == nil {
		t.Errorf("Expected error to be non-nil, but was nil.\n")
	}

	// 5. confirm error message is correct
	expectedErrMsg := `freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: ERROR: Exception while getting package: 016bfe07dbae264f0c73d78c695d9091277cf1c1
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: ERROR: Exception: <class 'SystemExit'> 3
ERROR: Exiting with code: 3
You pressed Ctrl+C!
`
	if !strings.EqualFold(expectedErrMsg, actualErr.Error()) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, actualErr.Error())
	}
}

/*
Unit Test - getInstallStatusFromOutput(): validate success even when pkg ID contain keyword 'error'
*/
func TestInstall_getInstallStatusFromOutput_Success_PkgWithErrorKeyword(t *testing.T) {
	// 1. conan stderr output that has success even though pkg ID contains keyword: error (case-sensitive)
	cmdStdoutStderr := GetInstall_Conan_StderrOutput_Success_PkgWithErrorKeyword()

	// 2. execute method to test behavior
	actualErr := getInstallStatusFromOutput(cmdStdoutStderr)

	// 3. confirm error status is correct: nil for success / not nil for failure
	if actualErr != nil {
		t.Errorf("Expected error to be nil.\nActual: '%s'\n", actualErr.Error())
	}
}

/*
Unit Test - getInstallStatusFromOutput(): validate failure keeps the multi-line
conan error (conflict line and 'Conflict originates' line) up to and including
'exit status', and nothing after it
*/
func TestInstall_getInstallStatusFromOutput_Failure_VersionConflict(t *testing.T) {
	cmdStdoutStderr := `======== Computing dependency graph ========
Graph root
ERROR: Version conflict: sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025]@silabs.
Conflict originates from sidewalk/2.4.0@silabs
exit status 1
this line is after the exit status`

	actualErr := getInstallStatusFromOutput(cmdStdoutStderr)
	if actualErr == nil {
		t.Fatal("Expected error to be non-nil, but was nil.")
	}

	expectedErrMsg := `ERROR: Version conflict: sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025]@silabs.
Conflict originates from sidewalk/2.4.0@silabs
exit status 1
`
	if expectedErrMsg != actualErr.Error() {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, actualErr.Error())
	}
}

/*
Unit Test - getInstallStatusFromOutput(): validate failure with only an exit status
*/
func TestInstall_getInstallStatusFromOutput_Failure_ExitStatusOnly(t *testing.T) {
	actualErr := getInstallStatusFromOutput("some output\nexit status 1\n")
	if actualErr == nil {
		t.Fatal("Expected error to be non-nil, but was nil.")
	}
	if expected := "exit status 1\n"; expected != actualErr.Error() {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expected, actualErr.Error())
	}
}

// ================== stripErrorPrefix() ===============

/*
Unit Test: validate removal of a leading 'Error:' from an error message
*/
func TestInstall_stripErrorPrefix(t *testing.T) {
	if stripErrorPrefix(nil) != nil {
		t.Error("Expected nil error to stay nil")
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"error prefix", "Error: x", "x"},
		{"lowercase with whitespace", "  error:   x", "x"},
		{"uppercase", "ERROR: x", "x"},
		{"no prefix", "failed to set remotes: x", "failed to set remotes: x"},
		{"keyword in the middle", "x Error: y", "x Error: y"},
		{"only prefix is kept", "Error:", "Error:"},
		{"shorter than prefix", "Err", "Err"},
		{"multi-line", "Error: version conflict\n* Conflict: a->b\n\n* Fix it", "version conflict\n* Conflict: a->b\n\n* Fix it"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := stripErrorPrefix(errors.New(tt.input))
			if err == nil {
				t.Fatal("Expected non-nil error")
			}
			if err.Error() != tt.expected {
				t.Errorf("Expected '%s' but got '%s'", tt.expected, err.Error())
			}
		})
	}
}

// ================== install cmd error output (cobra) ===============

/*
System Level Test: a version conflict during install prints the conan error
once, as a single 'Error: ' line, without usage text, and returns an error
(i.e. exit code 1). Test using rootCmd.
*/
func TestInstall_SystemTest_Error_VersionConflict_NoUsage(t *testing.T) {
	ids := "sidewalk/2.4.0@silabs"
	conflictOutput := `======== Computing dependency graph ========
ERROR: Version conflict: sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025]@silabs.
Conflict originates from sidewalk/2.4.0@silabs
exit status 1`

	// 1st install cmd and re-install cmd (after failed install) both fail
	Setup_Install_Executor(ids, "", false, "", conflictOutput, "", "0ms")
	Setup_Install_Executor(ids, "", false, "", conflictOutput, "", "0ms")
	installId = ids

	initSystemTest(t)
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"install", "--id", ids})
	installCmd.SilenceUsage = false
	t.Cleanup(func() { installCmd.SilenceUsage = false })

	execErr := rootCmd.Execute()
	output := actual.String()
	Reset_Install_GlobalVars()
	TestConanCmdExecutors = []IExecConanCmd{}

	if execErr == nil {
		t.Fatal("Expected install to return an error (exit code 1), but got nil")
	}
	if strings.HasPrefix(execErr.Error(), "Error:") {
		t.Errorf("Expected returned error to not have 'Error:' prefix, since cobra adds it.\nError: %s", execErr.Error())
	}

	for _, unexpected := range []string{"Usage:", "Flags:", "Error: Error:"} {
		if strings.Contains(output, unexpected) {
			t.Errorf("Expected output to not contain '%s'.\nOutput:\n%s", unexpected, output)
		}
	}
	for _, expected := range []string{
		"Error: version conflict of dependency package was detected",
		"sidewalk/2.4.0@silabs->simplicity-sdk/2024.12.1@silabs, ->simplicity-sdk/[~2025]@silabs.\nConflict originates from sidewalk/2.4.0@silabs",
	} {
		if !strings.Contains(output, expected) {
			t.Errorf("Expected output to contain '%s'.\nOutput:\n%s", expected, output)
		}
	}
	if count := strings.Count(output, "Error: version conflict"); count != 1 {
		t.Errorf("Expected 'Error: version conflict' exactly once, but found %d.\nOutput:\n%s", count, output)
	}
	if !strings.HasPrefix(output, "Error: version conflict") {
		t.Errorf("Expected output to start with the single error line.\nOutput:\n%s", output)
	}
}

/*
System Level Test: an install error message without an 'Error:' prefix is
printed by cobra with the 'Error: ' prefix and without usage text.
*/
func TestInstall_SystemTest_Error_NoErrorPrefix_NoUsage(t *testing.T) {
	ids := "sidewalk/2.4.0@silabs"
	// output has neither success nor error text
	noStatusOutput := "======== Computing dependency graph ========"

	Setup_Install_Executor(ids, "", false, "", noStatusOutput, "", "0ms")
	Setup_Install_Executor(ids, "", false, "", noStatusOutput, "", "0ms")
	installId = ids

	initSystemTest(t)
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"install", "--id", ids})
	installCmd.SilenceUsage = false
	t.Cleanup(func() { installCmd.SilenceUsage = false })

	execErr := rootCmd.Execute()
	output := actual.String()
	Reset_Install_GlobalVars()
	TestConanCmdExecutors = []IExecConanCmd{}

	if execErr == nil {
		t.Fatal("Expected install to return an error (exit code 1), but got nil")
	}
	if !strings.HasPrefix(output, "Error: no success message found") {
		t.Errorf("Expected 'Error: no success message found' message.\nOutput:\n%s", output)
	}
	if strings.Contains(output, "Usage:") || strings.Contains(output, "Flags:") {
		t.Errorf("Expected output to not contain usage text.\nOutput:\n%s", output)
	}
}

// ================== extractJsonFromSuccessStatus() ===============

/*
Unit test extractJsonFromSuccessStatus(): test empty json due to
empty cmd output
*/
func TestInstall_extractJsonFromSuccessStatus_EmptyOutput(t *testing.T) {
	// set output
	cmdOutput := ""

	// execute method to test behavior
	acutalJson := extractJsonFromInstallSuccessStatus(cmdOutput)

	expectedJson := "{}"
	if !strings.EqualFold(expectedJson, acutalJson) {
		t.Errorf("Expected json status to match.\nExpected: %s\nActual: %s\n", expectedJson, acutalJson)
	}
}

/*
Unit test extractJsonFromSuccessStatus(): test empty json due to
no delimiter in cmd output
*/
func TestInstall_extractJsonFromSuccessStatus_NoDelimiterInOutput(t *testing.T) {
	// set output
	cmdOutput := `======== Finalizing install (deploy, generators) ========
	sltConanRecipe2137491755.py: Writing generators to C:\dev\v6\repos\conan_engine_win_amd64_2024June12_2351\slconf_test
	sltConanRecipe2137491755.py: Generator 'SLConf' calling 'generate()'
	sltConanRecipe2137491755.py: Generating aggregated env files
	sltConanRecipe2137491755.py: Generated aggregated env files: ['conanrun.bat']`

	// execute method to test behavior
	acutalJson := extractJsonFromInstallSuccessStatus(cmdOutput)

	expectedJson := "{}"
	if !strings.EqualFold(expectedJson, acutalJson) {
		t.Errorf("Expected json status to match.\nExpected: %s\nActual: %s\n", expectedJson, acutalJson)
	}
}

/*
Unit test extractJsonFromSuccessStatus(): test empty json due to
delimiter, but no json in cmd output
*/
func TestInstall_extractJsonFromSuccessStatus_DelimiterButNoJson(t *testing.T) {
	// set output
	cmdOutput := `======== Finalizing install (deploy, generators) ========
	sltConanRecipe2137491755.py: Writing generators to C:\dev\v6\repos\conan_engine_win_amd64_2024June12_2351\slconf_test
	sltConanRecipe2137491755.py: Generator 'SLConf' calling 'generate()'
	sltConanRecipe2137491755.py: Generating aggregated env files
	sltConanRecipe2137491755.py: Generated aggregated env files: ['conanrun.bat']
	Install finished successfully`

	// execute method to test behavior
	acutalJson := extractJsonFromInstallSuccessStatus(cmdOutput)

	expectedJson := "{}"
	if !strings.EqualFold(expectedJson, acutalJson) {
		t.Errorf("Expected json status to match.\nExpected: %s\nActual: %s\n", expectedJson, acutalJson)
	}
}

/*
Unit test extractJsonFromSuccessStatus(): test status json due to
delimiter and json in cmd output
*/
func TestInstall_extractJsonFromSuccessStatus_DelimiterAndJson(t *testing.T) {
	// set output
	cmdOutputTemplate := `======== Finalizing install (deploy, generators) ========
	sltConanRecipe2137491755.py: Writing generators to C:\dev\v6\repos\conan_engine_win_amd64_2024June12_2351\slconf_test
	sltConanRecipe2137491755.py: Generator 'SLConf' calling 'generate()'
	sltConanRecipe2137491755.py: Generating aggregated env files
	sltConanRecipe2137491755.py: Generated aggregated env files: ['conanrun.bat']
	Install finished successfully
	%s`
	expectedJson := `{
		"ref": "gecko-sdk/4.5.0-0.dev@silabs",
		"run": false,
		"libs": true,
		"skip": false,
		"test": false,
		"force": false,
		"direct": true,
		"build": false,
		"transitive_headers": null,
		"transitive_libs": null,
		"headers": true,
		"package_id_mode": "semver_mode",
		"visible": true
	}`

	// execute method to test behavior
	acutalJson := extractJsonFromInstallSuccessStatus(fmt.Sprintf(cmdOutputTemplate, expectedJson))

	if !strings.EqualFold(expectedJson, acutalJson) {
		t.Errorf("Expected json status to match.\nExpected: %s\nActual: %s\n", expectedJson, acutalJson)
	}
}

// ==================== CollectInstalledPackageInfo() =================

/*
Unit test - CollectInstalledPackageInfo(): test success extracting installed package
data from JSON within {conan.exe install} command output
*/
func TestInstall_CollectInstalledPackageInfo_Success_GetInstalledPkgData(t *testing.T) {
	// get json from stored output
	var fullOutput strings.Builder
	fullOutput.WriteString(GetInstall_ConanStderrOutput_Success_ThreePackages())
	fullOutput.WriteString(GetInstall_ConanStdoutOutput_Success_ThreePackages())
	installStatusJson := extractJsonFromInstallSuccessStatus(fullOutput.String())
	remotesStr := `{"remotes":[{"name":"stable","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true},{"name":"testing","url":"https://artifactory.silabs.net/gsdk-conan-staging","verify_ssl":true},{"name":"development","url":"https://silabs.net/gsdk-conan-development","verify_ssl":true}]}`

	// execute method to test behavior
	installedPkgsArr := collectInstalledPackageInfoFromJson(installStatusJson, remotesStr)

	// verify at least one installed pkg
	if len(*installedPkgsArr) != 3 {
		t.Errorf("Expected array with 3 installed pkgs.\nPkgs: %v\n", installedPkgsArr)
	}

	// 3 installed pkgs:
	//	gecko-sdk/4.5.0-0.dev@silabs
	//	suds-cli/1.12.0@silabs/stable
	//	doxygen/1.9.4@silabs/stable
	for index, _ := range *installedPkgsArr {
		// gecko-sdk/4.5.0-0.dev@silabs
		if strings.EqualFold((*installedPkgsArr)[index].Id, "gecko-sdk") {
			if !strings.EqualFold((*installedPkgsArr)[index].Version, "4.5.0-0.dev") {
				t.Errorf("Expected version to match.\nExpected: %s\nActual: %v\n", "4.5.0-0.dev", (*installedPkgsArr)[index])
			}
			if !strings.Contains((*installedPkgsArr)[index].Path, "geckof557d1ec3eea1") {
				t.Errorf("Expected path to contain folder name.\nFolderName: %s\nActual: %v\n", "geckof557d1ec3eea1", (*installedPkgsArr)[index])
			}
			if !strings.Contains((*installedPkgsArr)[index].Ref, "09b3ddc1054a2238ee7c2690d805df25") {
				t.Errorf("Expected ref to contain ref revision.\nRef Revision: %s\nActual: %v\n", "09b3ddc1054a2238ee7c2690d805df25", (*installedPkgsArr)[index])
			}
		} else
		// suds-cli/1.12.0@silabs/stable
		if strings.EqualFold((*installedPkgsArr)[index].Id, "suds-cli") {
			if !strings.EqualFold((*installedPkgsArr)[index].Version, "1.12.0") {
				t.Errorf("Expected version to match.\nExpected: %s\nActual: %v\n", "1.12.0", (*installedPkgsArr)[index])
			}
			if !strings.Contains((*installedPkgsArr)[index].Ref, "1d325e1f369e1a7182a9d4424f6aba59") {
				t.Errorf("Expected ref to contain ref revision.\nRef Revision: %s\nActual: %v\n", "1d325e1f369e1a7182a9d4424f6aba59", (*installedPkgsArr)[index])
			}
		} else
		// doxygen/1.9.4@silabs/stable
		if strings.EqualFold((*installedPkgsArr)[index].Id, "doxygen") {
			if !strings.EqualFold((*installedPkgsArr)[index].Version, "1.9.4") {
				t.Errorf("Expected version to match.\nExpected: %s\nActual: %v\n", "1.9.4", (*installedPkgsArr)[index])
			}
			if !strings.Contains((*installedPkgsArr)[index].Path, "doxyg61c229d0972eb") {
				t.Errorf("Expected path to contain folder name.\nFolderName: %s\nActual: %v\n", "doxyg61c229d0972eb", (*installedPkgsArr)[index])
			}
			if !strings.Contains((*installedPkgsArr)[index].Ref, "2c8aa217fff59d2ceffe7a64c76f62ef") {
				t.Errorf("Expected ref to contain ref revision.\nRef Revision: %s\nActual: %v\n", "2c8aa217fff59d2ceffe7a64c76f62ef", (*installedPkgsArr)[index])
			}
		} else {
			// Unknown pkg
			t.Errorf("Installed Pkg did not match any Id. Pkg: %v\n", (*installedPkgsArr)[index])
		}
	}
}

/*
Unit test - CollectInstalledPackageInfo(): test success extracting installed package
data from JSON within {conan.exe install} command output
*/
func TestInstall_CollectInstalledPackageInfo_Success_InvalidJsonZeroPkgData(t *testing.T) {
	// set to enable/disable settings for tests, e.g. disable logging
	TestInstall_InvalidJsonErr = "capture cmd err"

	// malformed json - missing terminateing brace '}'
	installStatusJson := `{"graph":{"nodes":{"0":{"name":"gecko-sdk"}}}`
	remotesStr := `{"remotes":[{"name":"stable","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true},{"name":"testing","url":"https://artifactory.silabs.net/gsdk-conan-staging","verify_ssl":true},{"name":"development","url":"https://silabs.net/gsdk-conan-development","verify_ssl":true}]}`

	// execute method to test behavior
	installedPkgsArr := collectInstalledPackageInfoFromJson(installStatusJson, remotesStr)

	// verify at least one installed pkg
	if len(*installedPkgsArr) != 0 {
		t.Errorf("Expected array with zero installed pkgs.\nPkgs: %v\n", installedPkgsArr)
	}

	// verify error message
	expectedErrMsg := "unexpected end of JSON input"
	jsonErrMsg := TestInstall_InvalidJsonErr
	if !strings.EqualFold(expectedErrMsg, jsonErrMsg) {
		t.Errorf("Expected error messages to match.\nExpected: %s\nActual: %s\n", expectedErrMsg, jsonErrMsg)
	}

	// clear env vars and global vars
	Reset_Install_GlobalVars()
}

/*
Unit test - setDependencyTypes appends Build requirements and Python
requires types to installed package references.
*/
func TestInstall_setDependencyTypes_Success_ClassifiesInstalledPackages(t *testing.T) {
	// create installed package data and the matching Build requirements reference
	installedPkgs := createTestInstalledPkgsForDependencyTypes()
	buildReqDeps := createTestBuildReqDepsForDependencyTypes()
	testValues := CreateDefaultInstallTestValues()
	// classify installed package references
	setInstalledDependencyTypes(&installedPkgs, buildReqDeps, testValues)

	// verify each package has the expected reference
	expectedRefs := map[string]string{
		"bluetooth_bgbuild":        "bluetooth_bgbuild/11.2.0-alpha.38@silabs|build_requires#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
		"bluetooth_common":         "bluetooth_common/1.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
		"bluetooth_le":             "bluetooth_le/11.2.0-alpha.40@silabs#4f653a2017c413caf7feaaaed2dfd57cda366ad4",
		"platform":                 "platform/6.2.0-alpha.39@silabs#e2e97655b8f52a4cbbff98ed615861a6",
		"silabs_package_assistant": "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
	}
	for _, installedPkg := range installedPkgs {
		assert.Equal(t, expectedRefs[installedPkg.Id], installedPkg.Ref, installedPkg.Id)
	}
}

/*
Unit test - setDependencyTypes appends Python requires type
when no Build requirements references are available.
*/
func TestInstall_setDependencyTypes_Success_EmptyBuildRequirements(t *testing.T) {
	// create installed package data without Build requirements references
	installedPkgs := createTestInstalledPkgsForDependencyTypes()
	buildReqDeps := []ConanPkgRef{}
	testValues := CreateDefaultInstallTestValues()

	// classify installed package references
	setInstalledDependencyTypes(&installedPkgs, buildReqDeps, testValues)

	// verify only the Python requires package reference is updated
	for _, installedPkg := range installedPkgs {
		if installedPkg.Id == "silabs_package_assistant" {
			assert.Equal(t, "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7", installedPkg.Ref)
		} else {
			assert.NotContains(t, installedPkg.Ref, "|", installedPkg.Id)
		}
	}
}

/*
Unit test - setDependencyTypes safely handles nil and empty installed
package data.
*/
func TestInstall_setDependencyTypes_Success_NilAndEmptyInstalledPackages(t *testing.T) {
	// create Build requirements references for no installed packages
	buildReqDeps := createTestBuildReqDepsForDependencyTypes()
	emptyInstalledPkgs := []InstalledPkgData{}
	testValues := CreateDefaultInstallTestValues()

	// execute classification with nil and empty installed package data
	assert.NotPanics(t, func() {
		setInstalledDependencyTypes(nil, buildReqDeps, testValues)
		setInstalledDependencyTypes(&emptyInstalledPkgs, buildReqDeps, testValues)
	})

	// verify the empty installed package data remains empty
	assert.Empty(t, emptyInstalledPkgs)
}

func createTestInstalledPkgsForDependencyTypes() []InstalledPkgData {
	return []InstalledPkgData{
		{
			Id: "bluetooth_bgbuild", Version: "11.2.0-alpha.38",
			Ref:  "bluetooth_bgbuild/11.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
			Path: "/path/to/conanHomeDir/p/bluetdd31a7f64b948/p", PackageType: "sdk",
		},
		{
			Id: "bluetooth_common", Version: "1.2.0-alpha.38",
			Ref:  "bluetooth_common/1.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5",
			Path: "/path/to/conanHomeDir/p/bluet77134bd845cd9/p", PackageType: "sdk",
		},
		{
			Id: "bluetooth_le", Version: "11.2.0-alpha.40",
			Ref:  "bluetooth_le/11.2.0-alpha.40@silabs#4f653a2017c413caf7feaaaed2dfd57cda366ad4",
			Path: "/path/to/conanHomeDir/p/bluetd0a211481b2bf/p", PackageType: "sdk",
		},
		{
			Id: "platform", Version: "6.2.0-alpha.39",
			Ref:  "platform/6.2.0-alpha.39@silabs#e2e97655b8f52a4cbbff98ed615861a6",
			Path: "/path/to/conanHomeDir/p/platf00386cfd4d0ce/p", PackageType: "sdk",
		},
		{
			Id: "silabs_package_assistant", Version: "1.8.0",
			Ref:  "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			Path: "/path/to/conanHomeDir/p/silab39c9921f597a6/e", PackageType: "python_requires",
		},
	}
}

func createTestBuildReqDepsForDependencyTypes() []ConanPkgRef {
	var buildReqDep ConanPkgRef
	buildReqDep.load("bluetooth_bgbuild/11.2.0-alpha.38@silabs#2e090e3f48ede4bb945396f43e722bdc2e5201c5")
	return []ConanPkgRef{buildReqDep}
}

/*
Unit test: confirm stdout output can be captured and is correct
*/
func TestInstall_GetProgressStdoutWriter_OneWriter(t *testing.T) {
	// Confirm we have zero writers
	if len(InstallProgressStdoutWriters) > 0 {
		t.Errorf("Expected len(InstallProgressStdoutWriters)==0, but count was %v\n", len(InstallProgressStdoutWriters))
	}

	// Add one writer to list of writers capture output
	// this writer may be accompanied by
	TestInstall_ProgressStdout_Logger.Reset()
	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, &TestInstall_ProgressStdout_Logger)

	// Create test progress output message
	expectedTestMsg := "Progress::Installing packages"

	// Execute method to test behavior
	getProgressStdoutWriter().Write([]byte(expectedTestMsg))

	// Confirm output message
	if TestInstall_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected progress message to non-empty, but it was zero length.")
	}

	if !strings.EqualFold(TestInstall_ProgressStdout_Logger.String(), expectedTestMsg) {
		t.Errorf("Expected progress message to match.\nExpected Msg: %s\nActual Msg: %s\n",
			expectedTestMsg, TestInstall_ProgressStdout_Logger.String())
	}
	// Reset Global vars
	Reset_Install_GlobalVars()
}

/*
Unit test: test InstallProgressStdoutListener() with status output
from successful installation
*/
func TestInstall_InstallProgressStdoutListener_Success(t *testing.T) {

	// RAW OUTPUT: raw success output from {conan.exe install <args>} before processing
	statusOutputFromInstall := Get_ConanInstallStatus_Success_ThreePackages()

	// TERMINATE: last status message expected
	expectedFinalOutputStatusMsg := "Install finished successfully"

	// PROGRESS OUTPUT: get progress output
	includeProgressDoneInOutputStatus := false
	isInitialize := false
	progressOutputFromInstall := Get_ConanInstallProgress_Success_ThreePackages(includeProgressDoneInOutputStatus, isInitialize)

	// Before testing, remove progress output for states not performed by
	// conan_engine and not by {conan install} cmd
	// 1) remove Progress::Security Check
	newlineIndex := strings.Index(progressOutputFromInstall, "\n")
	progressOutputFromInstall = progressOutputFromInstall[newlineIndex+1:]
	// 2) remove Progress::Validate Package Versions
	newlineIndex = strings.Index(progressOutputFromInstall, "\n")
	progressOutputFromInstall = progressOutputFromInstall[newlineIndex+1:]

	InstallProgressStdoutListener_Tester(t, statusOutputFromInstall,
		expectedFinalOutputStatusMsg, progressOutputFromInstall)

}

/*
Unit test: test InstallProgressStdoutListener() with status output
from failed installation
*/
func TestInstall_InstallProgressStdoutListener_Error(t *testing.T) {

	// RAW OUTPUT: raw failure output from {conan.exe install <args>} before processing
	statusOutputFromInstall := Get_ConanInstallStatus_Error_TwoPackages()

	// TERMINATE: last status message expected
	expectedFinalOutputStatusMsg := "ERROR: Missing binary: amazon-corretto/17@silabs/slt-demo:522dcea5982a3f8a5b624c16477e47195da2f84f"

	// PROGRESS OUTPUT: get progress output
	includeProgressDoneInOutputStatus := false
	isInitialize := true
	progressOutputFromInstall := Get_ConanInstallProgress_Error_TwoPackages(includeProgressDoneInOutputStatus, isInitialize)

	// Before testing, remove progress output for states not performed by
	// conan_engine and not by {conan install} cmd
	// 1) remove Progress::Security Check
	newlineIndex := strings.Index(progressOutputFromInstall, "\n")
	progressOutputFromInstall = progressOutputFromInstall[newlineIndex+1:]
	// 2) remove Progress::Validate Package Versions
	newlineIndex = strings.Index(progressOutputFromInstall, "\n")
	progressOutputFromInstall = progressOutputFromInstall[newlineIndex+1:]

	InstallProgressStdoutListener_Tester(t, statusOutputFromInstall,
		expectedFinalOutputStatusMsg, progressOutputFromInstall)

}

// ============ parseAndDecodeInstallRemoteUrls() ==========

/*
Unit Test - parseAndDecodeInstallRemoteUrls(): test with valid and
invalid remote URLs
*/
func TestInstall_ParseAndDecodeRemoteUrls_ValidAndInvalidUrls(t *testing.T) {

	testValues := CreateDefaultInstallTestValues()
	(*testValues).ParseAndDecodeErrorMsg = "capture error msg"

	// URL without any encodings
	unencodedUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production"
	// add % without two-character hex value. this cause url.QueryUnescape()
	invalidUrl := "https://artifactory-local.silabs.net/artifactory/api/conan/%gsdk-conan-staging"
	urlToEncode := "https://artifactory-local.silabs.net/restricted?username=abc&authId=123"
	validUrlToEncode := url.QueryEscape(urlToEncode)

	urls := []string{
		unencodedUrl,
		invalidUrl,
		validUrlToEncode,
	}
	inputUrls := strings.Join(urls, "|")

	processedUrls := []string{}

	parseAndDecodeRemoteUrls(inputUrls, &processedUrls, &testValues.ParseAndDecodeErrorMsg)

	// confirm correct count of URLs
	expectedUrlCount := 2
	actualUrlCount := len(processedUrls)
	if expectedUrlCount != actualUrlCount {
		t.Errorf("Expected %d processed URLs, but count was %d", expectedUrlCount, actualUrlCount)
	}

	// verify correct URLs
	expectedUrls := []string{unencodedUrl, urlToEncode}
	for _, expectedUrl := range expectedUrls {
		found := false
		for _, processedUrl := range processedUrls {
			if strings.EqualFold(expectedUrl, processedUrl) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Error: did NOT find expected URL in processed URLs.\nExpected URL: %v\nProcessed URLs: %v\n", expectedUrl, processedUrls)
		}
	}

	// verify error message is set
	if !strings.HasPrefix((*testValues).ParseAndDecodeErrorMsg, ERR_MSG_INSTALL_PARSE_DECODE) {
		t.Errorf("Expected error message with matching prefix for invalid URL.\nError Msg: %v\nPrefix: %v\n",
			(*testValues).ParseAndDecodeErrorMsg, ERR_MSG_INSTALL_PARSE_DECODE)
	}

	if !strings.Contains((*testValues).ParseAndDecodeErrorMsg, invalidUrl) {
		t.Errorf("Expected error message to contain invalid URL.\nError Msg: %v\nInvalid URL: %v\n",
			(*testValues).ParseAndDecodeErrorMsg, invalidUrl)
	}
}

/*
Unit Test - parseAndDecodeInstallRemoteUrls(): test with zero remote URLs
*/
func TestInstall_ParseAndDecodeRemoteUrls_ZeroUrls(t *testing.T) {

	inputUrls := ""

	processedUrls := []string{}
	testValues := CreateDefaultInstallTestValues()

	parseAndDecodeRemoteUrls(inputUrls, &processedUrls, &testValues.ParseAndDecodeErrorMsg)

	if len(processedUrls) != 0 {
		t.Errorf("Expected processedUrls array to be size == 0.\nSize==%d\nContents: %v\n", len(processedUrls), processedUrls)
	}

}

/*
Unit Test - parseAndDecodeInstallRemoteUrls(): test with 1 remote URL
that does NOT have any encoded characters
*/
func TestInstall_ParseAndDecodeRemoteUrls_OneUnencodedUrl(t *testing.T) {
	inputUrls := []string{"https://www.silabs.com/conan/repos/ga"}

	processedUrls := []string{}
	testValues := CreateDefaultInstallTestValues()

	parseAndDecodeRemoteUrls(inputUrls[0], &processedUrls, &testValues.ParseAndDecodeErrorMsg)

	if len(processedUrls) != 1 {
		t.Errorf("Expected processedUrls array to be size == 1.\nSize==%d\nContents: %v\n", len(processedUrls), processedUrls)
	}

	if !strings.EqualFold(inputUrls[0], processedUrls[0]) {
		t.Errorf("Expected URLs to match.\nInput: %v\nProcessed: %v\n", inputUrls[0], processedUrls[0])
	}

}

/*
Unit Test - parseAndDecodeInstallRemoteUrls(): test with 1 remote URL
that DOES have encoded characters
*/
func TestInstall_ParseAndDecodeRemoteUrls_OneEncodedUrl(t *testing.T) {
	// set to enable/disable settings for tests, e.g. disable logging
	unencodedUri := "$p:cial ch@r$++"
	encodedUri := url.QueryEscape(unencodedUri)
	baseUrl := "https://www.silabs.com/conan/repo/"

	expectedEncodedUrl := baseUrl + "%24p%3Acial+ch%40r%24%2B%2B"
	if !strings.EqualFold(expectedEncodedUrl, baseUrl+encodedUri) {
		t.Errorf("Expected encoded URL to match.\nExpected: '%v'\nActual:   '%v'\n", expectedEncodedUrl, baseUrl+encodedUri)
	}

	processedUrls := []string{}
	testValues := CreateDefaultInstallTestValues()
	parseAndDecodeRemoteUrls(baseUrl+encodedUri, &processedUrls, &testValues.ParseAndDecodeErrorMsg)

	if len(processedUrls) != 1 {
		t.Errorf("Expected processedUrls array to be size == 1.\nSize==%d\nContents: %v\n", len(processedUrls), processedUrls)
	}

	if !strings.EqualFold(baseUrl+unencodedUri, processedUrls[0]) {
		t.Errorf("Expected URLs to match.\nInput: %v\nProcessed: %v\n", baseUrl+unencodedUri, processedUrls[0])
	}

}

/*
Unit Test - parseAndDecodeInstallRemoteUrls(): test with 2 remote URLs,
one WITH encoded chars and one WITHOUT encoded chars
*/
func TestInstall_ParseAndDecodeRemoteUrls_TwoMixedUrls(t *testing.T) {
	// set to enable/disable settings for tests, e.g. disable logging
	baseUrl := "https://www.silabs.com/conan/repo/"
	normalUri := "ga"
	specialUri := "$p:cial ch@r$++"
	encodedSpecialUri := url.QueryEscape(specialUri)

	inputUrlsArr := []string{baseUrl + normalUri, baseUrl + encodedSpecialUri}
	inputUrls := strings.Join(inputUrlsArr, "|")

	expectedEncodedUrls := fmt.Sprintf("%s%s|%s%s", baseUrl, normalUri, baseUrl, "%24p%3Acial+ch%40r%24%2B%2B")
	if !strings.EqualFold(expectedEncodedUrls, inputUrls) {
		t.Errorf("Expected encoded URL to match.\nExpected: '%v'\nActual:   '%v'\n", expectedEncodedUrls, inputUrls)
	}

	processedUrls := []string{}
	testValues := CreateDefaultInstallTestValues()
	parseAndDecodeRemoteUrls(inputUrls, &processedUrls, &testValues.ParseAndDecodeErrorMsg)

	if len(processedUrls) != 2 {
		t.Errorf("Expected processedUrls array to be size == 2.\nSize==%d\nContents: %v\n", len(processedUrls), processedUrls)
	}

	if !strings.EqualFold(baseUrl+normalUri, processedUrls[0]) {
		t.Errorf("Expected processed URL WITHOUT encoding to match.\nInput: %v\nProcessed: %v\n", baseUrl+normalUri, processedUrls[0])
	}

	if !strings.EqualFold(baseUrl+specialUri, processedUrls[1]) {
		t.Errorf("Expected processed URL WITHOUT encoding to match.\nInput: %v\nProcessed: %v\n", baseUrl+specialUri, processedUrls[0])
	}

}

// ============== addTempRemotesForInstall() ==============

/*
Unit Test - addTempRemotesForInstall(): test with zero remote URLs
*/
func TestInstall_addTempRemotes_ZeroUrls(t *testing.T) {
	// set to enable/disable settings for tests, e.g. disable logging
	processedUrls := []string{}
	//tempRemotes := make(map[string]string)
	tempRemotes := []TempRemoteData{}
	testValues := CreateDefaultInstallTestValues()

	addTempRemotesForInstall(&processedUrls, &tempRemotes, testValues)

	if len(tempRemotes) != 0 {
		t.Errorf("Expected tempRemotes to be size == 0.\nSize==%d\nContents: %v\n", len(tempRemotes), tempRemotes)
	}

}

/*
Unit Test - addTempRemotesForInstall(): test with zero remote URLs
*/
func TestInstall_addTempRemotes_OneUrlSuccess(t *testing.T) {

	// SETUP: Set simulate output
	stdoutSimulatedOutput := "" // on success, conan.exe does not provide status msg
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	expectedRemoteName := "to_be_determined"
	expectedRemoteUrl := "https://www.silabs.com/conan/repos/ga"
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

	processedUrls := []string{expectedRemoteUrl}
	tempRemotes := []TempRemoteData{}
	testValues := CreateDefaultInstallTestValues()

	addTempRemotesForInstall(&processedUrls, &tempRemotes, testValues)

	if len(tempRemotes) != 1 {
		t.Errorf("Expected tempRemotes to be size == 1.\nSize==%d\nContents: %v\n", len(tempRemotes), tempRemotes)
	}

	for index, remote := range tempRemotes {
		if !strings.HasPrefix(remote.Name, INSTALL_TEMP_REMOTE_NAME_PREFIX) {
			t.Errorf("Expected temp remoteName to start with prefix '%s'.\nActual Temp Remote Name: %s\n", INSTALL_TEMP_REMOTE_NAME_PREFIX, remote.Name)
		}
		if !strings.HasPrefix(processedUrls[index], remote.URL) {
			t.Errorf("Expected temp remote URL to match. \nExpected: '%s'\nActual: %s\n", processedUrls[index], remote.URL)
		}
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

/*
Unit Test - addTempRemotesForInstall(): test with zero remote URLs
*/
func TestInstall_addTempRemotes_TwoUrl_SuccessAndFail(t *testing.T) {

	// SETUP #1: Set simulated output of {conan.exe remote add <args>} command
	stdoutSimulatedOutput := "" // on success, conan.exe does not provide status msg
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"
	expectedRemoteName1 := "to_be_determined"
	expectedRemoteUrl1 := "https://www.silabs.com/conan/repos/ga"
	args := []string{"remote", "add", "--name", expectedRemoteName1, "--url", expectedRemoteUrl1}

	// EXECUTOR #1:  setup executor to simulate 1st execution of {conan.exe remote add <args>} command
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	// SETUP #2: Set simulated output of 2nd {conan.exe remote add <args>} command
	expectedRemoteName2 := "to_be_determined"
	expectedRemoteUrl2 := "https://www.silabs.com/conan/repos/ea"
	stdoutSimulatedOutput = ""
	stderrSimulatedOutput = fmt.Sprintf("ERROR: Remote url already existing in remote '%s'. Having different remotes with same URL is not recommended. Use '--force' to override", INSTALL_TEMP_REMOTE_NAME_PREFIX)
	args2 := []string{"remote", "add", "--name", expectedRemoteName2, "--url", expectedRemoteUrl2}

	// EXECUTOR #2:  setup executor to simulate 2nd execution of {conan.exe remote add <args>} command
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestRemotesAdd_ProgressStdout_Logger,
		&TestRemotesAdd_ProgressStderr_Logger,
		&RemoteAddProgressStdoutWriters,
		&RemoteAddProgressStderrWriters)

	processedUrls := []string{expectedRemoteUrl1, expectedRemoteUrl2}
	tempRemotes := []TempRemoteData{}
	testValues := CreateDefaultInstallTestValues()

	addTempRemotesForInstall(&processedUrls, &tempRemotes, testValues)

	// CONFIRM: temp remote added for 1st URL by {conan.exe remote add <args>}
	if len(tempRemotes) != 1 {
		t.Errorf("Expected tempRemotes to be size == 1.\nSize==%d\nContents: %v\n", len(tempRemotes), tempRemotes)
	}

	// CONFIRM: check temp remote values in map
	for index, remote := range tempRemotes {
		// CONFIRM: CHECK that each tempRemoteName starts with prefix
		if !strings.HasPrefix(remote.Name, INSTALL_TEMP_REMOTE_NAME_PREFIX) {
			t.Errorf("Expected temp remoteName to start with prefix '%s'.\nActual Temp Remote Name: %s\n",
				INSTALL_TEMP_REMOTE_NAME_PREFIX, remote.Name)
		}
		// CONFIRM: check that both URLs are in map
		if !strings.EqualFold(processedUrls[index], remote.URL) {
			t.Errorf("Expected temp remote URL to match.\nExpected: %s\nActual: %s\n",
				processedUrls[index], remote.URL)
		}
	}

	Reset_RemoteAdd_Test_GlobalVars()
}

// =========== removeTempRemotesForInstall() =============

/*
Unit Test - removeTempRemotesForInstall(): test with zero remote URLs
*/
func TestInstall_removeTempRemotes_ZeroUrls(t *testing.T) {
	// set to enable/disable settings for tests, e.g. disable logging
	tempRemotes := []TempRemoteData{}

	removeTempRemotesForInstall(&tempRemotes)

	if len(tempRemotes) != 0 {
		t.Errorf("Expected tempRemotes to be size == 0.\nSize==%d\nContents: %v\n", len(tempRemotes), tempRemotes)
	}

}

/*
Unit Test - removeTempRemotesForInstall(): test with zero remote URLs
*/
func TestInstall_RemoveTempRemotes_OneUrlSuccess(t *testing.T) {
	// REMOTE: set up name and URL
	expectedRemoteName := INSTALL_TEMP_REMOTE_NAME_PREFIX + "01234"
	expectedRemoteUrl := "https://www.silabs.com/conan/repos/ga"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe remote remove}
	stdoutSimulatedOutput := GetRemoteRemove_Success_Remove_Output(expectedRemoteName, expectedRemoteUrl)
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "add", "--name", expectedRemoteName, "--url", expectedRemoteUrl}

	// EXECUTOR: create executor that simulates executing {conan.exe remote remove}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestInstall_ProgressStdout_Logger,
		&TestInstall_ProgressStderr_Logger,
		&InstallProgressStdoutWriters,
		&InstallProgressStderrWriters)

	// MAP: set map with temp remotes
	tempRemotes := []TempRemoteData{}
	tempRemotes = append(tempRemotes, TempRemoteData{Name: expectedRemoteName, URL: expectedRemoteUrl})

	// PROGRESS
	installShowProgress = true

	// EXECUTOR: create executor that simulates executing {conan.exe remote remove}
	removeTempRemotesForInstall(&tempRemotes)

	// CONFIRM: check success message from {conan.exe remote remove <args>}
	expectedProgressSuccessMsg := GetInstall_ProgressStatus_RemoteRemove_Success(expectedRemoteName, expectedRemoteUrl) + "\n"
	if !strings.EqualFold(expectedProgressSuccessMsg, TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected success message to match.\nExpected: %v\nAcutal: %v\n",
			expectedProgressSuccessMsg, TestInstall_ProgressStdout_Logger.String())
	}

	// CLEAN UP: reset global vars and env vars
	installShowProgress = false
	Reset_RemoteRemove_Test_GlobalVars()
}

/*
Unit Test - removeTempRemotesForInstall(): test with 2 remote URLs
where success in removing 1st one and failure removing 2nd one
*/
func TestInstall_RemoveTempRemotes_TwoUrls_SuccessAndFailure(t *testing.T) {
	// REMOTE #1: set up name and URL
	expectedRemoteName1 := INSTALL_TEMP_REMOTE_NAME_PREFIX + "01234"
	expectedRemoteUrl1 := "https://www.silabs.com/conan/repos/ga"

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe remote remove}
	stdoutSimulatedOutput := GetRemoteRemove_Success_Remove_Output(expectedRemoteName1, expectedRemoteUrl1)
	stderrSimulatedOutput := ""
	conanSimulatedErrorMsg := ""
	timeBetweenSimulatedStdxxxOutput := "0ms"

	args := []string{"remote", "add", "--name", expectedRemoteName1, "--url", expectedRemoteUrl1}

	// EXECUTOR #1: create executor that simulates executing {conan.exe remote remove}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput,
		stderrSimulatedOutput,
		conanSimulatedErrorMsg,
		timeBetweenSimulatedStdxxxOutput,
		&TestInstall_ProgressStdout_Logger,
		&TestInstall_ProgressStderr_Logger,
		&InstallProgressStdoutWriters,
		&InstallProgressStderrWriters)

	// REMOTE #2: set up name and URL
	expectedRemoteName2 := INSTALL_TEMP_REMOTE_NAME_PREFIX + "56789"
	expectedRemoteUrl2 := "https://www.silabs.com/conan/repos/ea"

	// EXECUTOR OUTPUT #2: set output for simulated execution of {conan.exe remote remove}
	stdoutSimulatedOutput2 := ""
	stderrSimulatedOutput2 := GetRemoteRemove_Error_Remove_Output(expectedRemoteName2)
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"remote", "add", "--name", expectedRemoteName2, "--url", expectedRemoteUrl2}

	// EXECUTOR #2: create executor that simulates executing {conan.exe remote remove}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestInstall_ProgressStdout_Logger,
		&TestInstall_ProgressStderr_Logger,
		&InstallProgressStdoutWriters,
		&InstallProgressStderrWriters)

	// REMOTES: set array with temp remotes
	tempRemotes := []TempRemoteData{}
	tempRemotes = append(tempRemotes, TempRemoteData{Name: expectedRemoteName1, URL: expectedRemoteUrl1})
	tempRemotes = append(tempRemotes, TempRemoteData{Name: expectedRemoteName2, URL: expectedRemoteUrl2})

	// PROGRESS: track progress to confirm success and failure
	installShowProgress = true

	// EXECUTOR: create executor that simulates executing {conan.exe remote remove}
	removeTempRemotesForInstall(&tempRemotes)

	stdoutOutputLc := strings.ToLower(TestInstall_ProgressStdout_Logger.String())

	// CONFIRM: check stdout for success message from {conan.exe remote remove <args>}
	if !strings.Contains(stdoutOutputLc, strings.ToLower(PROGRESS_PREFIX+"success")) {
		t.Errorf("Expected success message.\nAcutal: %v\n", TestInstall_ProgressStdout_Logger.String())
	}

	// CONFIRM: check stdout for error message from {conan.exe remote remove <args>}
	if !strings.Contains(stdoutOutputLc, strings.ToLower(REMOTE_RM_MSG_ERR_KEYWORD)) {
		t.Errorf("Expected error message.\nAcutal: %v\n", TestInstall_ProgressStdout_Logger.String())
	}
	// CLEAN UP: reset global vars and env vars
	installShowProgress = false
	Reset_Install_GlobalVars()
}

/*
Unit Test - getTempRemoteName() - confirm that remote names set for
unit tests are returned
*/
func TestInstall_GetTempRemoteName_NamesForUnitTests(t *testing.T) {
	// SETUP: set to values
	testValues := CreateDefaultInstallTestValues()
	(*testValues).TempRemoteNamesArr = append((*testValues).TempRemoteNamesArr, "tempRemote123", "tempRemote456")
	currentTime := time.Now()

	// CONFIRM: 1st temp remote name
	index := 0
	remoteName := getTempRemoteName(currentTime, index, testValues)

	if !strings.EqualFold((*testValues).TempRemoteNamesArr[index], remoteName) {
		t.Errorf("Expected remote names to match.\nExpected: %s\nActual: %s\n",
			(*testValues).TempRemoteNamesArr[index], remoteName)
	}

	// CONFIRM: 2nd temp remote name
	index++
	remoteName = getTempRemoteName(currentTime, index, testValues)

	if !strings.EqualFold((*testValues).TempRemoteNamesArr[index], remoteName) {
		t.Errorf("Expected remote names to match.\nExpected: %s\nActual: %s\n",
			(*testValues).TempRemoteNamesArr[index], remoteName)
	}

	// CONFIRM: generic remote name since index is invalid
	index++
	expectedRemoteNamePrefix := fmt.Sprintf("%s%d%02d%02d", INSTALL_TEMP_REMOTE_NAME_PREFIX,
		currentTime.Year(), currentTime.Month(), currentTime.Day())

	remoteName = getTempRemoteName(currentTime, index, testValues)

	if !strings.HasPrefix(remoteName, expectedRemoteNamePrefix) {
		t.Errorf("Expected remote name prefix to match.\nExpected Name Prefix: %s\nActual Name: %s\n",
			expectedRemoteNamePrefix, remoteName)
	}

	// CLEAN UP: reset global vars and env vars
	Reset_Install_GlobalVars()
}

/*
Unit Test - getTempRemoteName() - confirm that unique remote names
created using current time is returned
*/
func TestInstall_GetTempRemoteName_UniqueName(t *testing.T) {
	// SETUP: input values to method
	index := 0
	currentTime := time.Now()
	testValues := CreateDefaultInstallTestValues()

	// EXECUTE: execute method to test behavior
	remoteName := getTempRemoteName(currentTime, index, testValues)

	// CONFIRM: generic remote name
	expectedRemoteName := fmt.Sprintf("%s%d%02d%02d%02d%02d%02d", INSTALL_TEMP_REMOTE_NAME_PREFIX,
		currentTime.Year(), currentTime.Month(), currentTime.Day(), currentTime.Hour(), currentTime.Minute(), currentTime.Second()+index)

	if !strings.EqualFold(expectedRemoteName, remoteName) {
		t.Errorf("Expected remote names to match.\nExpected: %s\nActual: %s\n",
			expectedRemoteName, remoteName)
	}

}

/*
Unit Test: test success when two package IDs provided to
CreateAndLogRecipe() in common.go
*/
func TestInstall_CreateAndLogRecipe_Success_TwoPkgIDs(t *testing.T) {

	// create array with package IDs for command
	var pkgs []ConanPkgRef
	pkg1 := ConanPkgRef{Name: "7-zip", Version: "22.01", User: "", Channel: "", Flags: []string{FLAG_PRERELEASE, FLAG_FORCE}, IsAll: false}
	pkg2 := ConanPkgRef{Name: "gcc-arm-none-eabi", Version: "12.2.rel1", User: "silabs", Channel: "stable", Flags: []string{FLAG_PRERELEASE, FLAG_TOOL_REQUIRES}, IsAll: false}
	pkgs = append(pkgs, pkg1)
	pkgs = append(pkgs, pkg2)

	// execute method to test behavior
	TestCommon_CreateRecipe_Contents = "capture recipe contents"
	recipeClassName := "InstallRecipe"
	recipeFilePath, cmdErr := CreateAndLogRecipe(pkgs, recipeClassName)

	// verify correct results
	if cmdErr != nil {
		t.Errorf("Expected cmd error to be nil.\n Error: %v\n", cmdErr)
	}

	// 4. convert receipe contents from byte[] to string
	recipeContents := TestCommon_CreateRecipe_Contents

	// REQUIRES
	// 5. test recipe for package ID: 7-zip/[22.01,include_prerelease]@silabs/stable,force=True
	keyword := "self.requires(\"" + pkgs[0].getPkgId() + "\",force=True)"
	if !strings.Contains(recipeContents, keyword) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			keyword, recipeContents)
	}

	requirementsFuncName := "def requirements(self):"
	if !strings.Contains(recipeContents, requirementsFuncName) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			requirementsFuncName, recipeContents)
	}
	// TOOL-REQUIRES
	// 6. test recipe for package ID: gcc-arm-none-eabi/[12.2.rel1,include_prerelease]@silabs/stable, visible=True
	keyword = "self.tool_requires(\"" + pkgs[1].getPkgId() + "\", visible=True)"
	if !strings.Contains(recipeContents, keyword) {
		t.Errorf("Expected recipe file to contain: '%s'\nActualRecipe: %s\n",
			keyword, recipeContents)
	}

	// 7. verify class name is correct
	if !strings.Contains(recipeContents, recipeClassName) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			recipeClassName, recipeContents)
	}

	buildRequirementsFuncName := "def build_requirements(self):"
	if !strings.Contains(recipeContents, buildRequirementsFuncName) {
		t.Errorf("Expected recipe file to contain: '%s' / Actual: %s\n",
			buildRequirementsFuncName, recipeContents)
	}

	// 8. clean up - delete recipe file
	rmRecipeFileErr := os.Remove(recipeFilePath)
	if rmRecipeFileErr != nil {
		t.Errorf("Failed deleting recipe file. Error: %s\n", rmRecipeFileErr.Error())
	}

	// Clean up - reset global vars and clear env var
	Reset_Install_GlobalVars()
	Reset_TestCommon_GlobalVars()
}

// =========== GetPkgsInstalledFromOutput() ========
func TestInstall_GetPkgsInstalledFromOutput_TwoPkgIDs_OneSuccess_OneFail(t *testing.T) {
	// 0. Setup all IDs refs
	allIdsRefs := []ConanPkgRef{}
	pkgIdStrs := []string{
		"7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7",
		"simplicity-sdk-full/2024.12.0@silabs#e03983cd1d4b0bedab4927b96e08bc13",
	}
	for _, pkgIdStr := range pkgIdStrs {
		var pkg ConanPkgRef
		pkg.load(pkgIdStr)
		allIdsRefs = append(allIdsRefs, pkg)
	}
	// 1. set up inputs
	output := GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed()
	var expectedInstalledPkg ConanPkgRef
	expectedInstalledPkg.load("7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7")

	// 2. execute methods to test behavior
	pkgsInstalled := getPkgsInstalledFromOutput(output, allIdsRefs)

	conanPkgsFound := pkgsInstalled.InstalledPkgs

	// 3. confirm correct count of installed pkgs found
	if len((*conanPkgsFound)) != 1 {
		t.Errorf("Expected one installed package found.\nPkgs Found: %v\n", (*conanPkgsFound))
	}

	// 4. confirm correct pkg ID of installed pkg
	expectedPkgId := expectedInstalledPkg.getPkgId()
	actualPkgId := (*conanPkgsFound)[0].getPkgId()
	if !strings.EqualFold(expectedPkgId, actualPkgId) {
		t.Errorf("Expected installed package IDs to match.\nExpected: %s\nActual: %s\n",
			expectedPkgId, actualPkgId)
	}
}

func TestInstall_GetPkgsInstalledFromOutput_ThreePkgIDs_OneInvalidPkgs(t *testing.T) {
	// 0. Setup all IDs refs
	allIdsRefs := []ConanPkgRef{}
	pkgIdStrs := []string{
		"matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af",
		"simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23",
		"wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6",
	}

	for _, pkgIdStr := range pkgIdStrs {
		var pkg ConanPkgRef
		pkg.load(pkgIdStr)
		allIdsRefs = append(allIdsRefs, pkg)
	}

	// 1. set up inputs
	output := GetInstall_Conan_StderrOutput_UserCancel_OneCorrupt()

	// 2. execute methods to test behavior
	pkgsInstalled := getPkgsInstalledFromOutput(output, allIdsRefs)

	// -- Installed Pkg
	conanPkgsFound := pkgsInstalled.InstalledPkgs

	// 3. confirm correct count of installed pkgs found
	if len((*conanPkgsFound)) != 1 {
		t.Errorf("Expected one installed package found.\nPkgs Found: %v\n", (*conanPkgsFound))
	}

	// 4. confirm correct pkg ID of installed pkg
	var expectedInstalledPkg ConanPkgRef
	expectedInstalledPkg.load("simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23")
	expectedPkgId := expectedInstalledPkg.getPkgId()

	actualPkgId := (*conanPkgsFound)[0].getPkgId()
	if !strings.EqualFold(expectedPkgId, actualPkgId) {
		t.Errorf("Expected installed package IDs to match.\nExpected: %s\nActual: %s\n",
			expectedPkgId, actualPkgId)
	}

	// -- Invalid Pkg
	var expectedInvalidPkg ConanPkgRef
	expectedInvalidPkg.load("wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6")

	conanInvalidPkgsFound := pkgsInstalled.InvalidPkgs

	// 3. confirm correct count of installed pkgs found
	if len((*conanInvalidPkgsFound)) != 1 {
		t.Errorf("Expected one invalid package found.\nActual Pkgs Found: %v\n", (*conanInvalidPkgsFound))
	}

	// 4. confirm correct pkg ID of installed pkg
	expectedPkgId = expectedInvalidPkg.getPkgId()
	actualPkgId = (*conanInvalidPkgsFound)[0].getPkgId()
	if !strings.EqualFold(expectedPkgId, actualPkgId) {
		t.Errorf("Expected invalid package IDs to match.\nExpected: %s\nActual: %s\n",
			expectedPkgId, actualPkgId)
	}
}

func TestInstall_GetPkgsInstalledFromOutput_Error_FolderMustExist(t *testing.T) {
	// 0. Setup all IDs refs
	allIdsRefs := setupAllIdsRefs()
	pkgIdStrs := setupPkgIdStrsForTest()

	// 1. set up inputs
	output := GetInstall_Conan_StderrOutput_Error_FolderMustExist()

	// 2. execute methods to test behavior
	pkgsInstalled := getPkgsInstalledFromOutput(output, allIdsRefs)

	// 3. confirm correct count of valid pkgs found
	expectedValidPkgsCount := len(pkgIdStrs) - 1 // minus one because one pkg is invalid
	if len((*pkgsInstalled.InstalledPkgs)) != expectedValidPkgsCount {
		t.Errorf("Expected %d valid packages found.\nPkgs Found: %+v\n", expectedValidPkgsCount, (*pkgsInstalled.InstalledPkgs))
	}

	// 4. confirm correct pkg ID of invalid pkg

	var expectedInvalidPkg ConanPkgRef
	expectedInvalidPkg.load(pkgIdStrs[1])
	if pkgsInstalled.InvalidPkgs != nil && !(len((*pkgsInstalled.InvalidPkgs)) == 1 && (*pkgsInstalled.InvalidPkgs)[0].isEqual(&expectedInvalidPkg)) {
		t.Errorf("Expected invalid package IDs to match.\nExpected: %s\nActual: %s\n",
			pkgIdStrs[1], (*pkgsInstalled.InvalidPkgs)[0].getPkgIdStr(false, true, false))
	}
}

// Setup all IDs refs for test cases
func setupAllIdsRefs() []ConanPkgRef {
	allIdsRefs := []ConanPkgRef{}

	for _, pkgIdStr := range setupPkgIdStrsForTest() {
		var pkg ConanPkgRef
		pkg.load(pkgIdStr)
		allIdsRefs = append(allIdsRefs, pkg)
	}
	return allIdsRefs
}

func setupPkgIdStrsForTest() []string {
	return []string{
		"base_sdk/2026.6.0@silabs#5e925b599c37d3e00d84d4caf1206c4a",
		"boards/1.1.0@silabs#5a9d53a2033191a208fe6e2c7d97e1a3",
		"bootloader/3.3.0@silabs#2aa5d00d88766dfb3dbb666cde951e37",
		"cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090",
		"cmsis/1.1.0@silabs#ffa80dea438cc109c927f807fda3d505",
		"coremark/1.1.0@silabs#18f9ee91c773959888b0ca1fa914139a",
		"delta_dfu/1.1.0@silabs#1ebba4a316f35b36228125a8942d772c72943ec6",
		"freertos/1.1.0@silabs#be38adcbcedd1ae236a70a9d2c66d908",
		"gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b",
		"llvm-arm-toolchain-for-embedded/21.1.1@silabs#877f3e0faf9658c618b4c2fe80bbb9fa",
		"mbedtls/1.1.0@silabs#d22dbac764038ab686c76178f553306c",
		"micriumos/6.1.0@silabs#690711e09534755dc2dc85cf7e2dc2a8",
		"ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d",
		"platform/6.1.0-beta.2@silabs#6c7e01ab3c6a5930f97cc495bd03f3e3",
		"platform_core/1.1.0@silabs#1e5d3fda487111b8455bad74ced95cf1",
		"printf/1.1.0@silabs#fe75a71a35412431d99f4848883c965b",
		"proprietary_default_radio_confs/1.2.0-alpha.6@silabs#042f2f24b7a206a08bfe99e1a957740e81a16a68",
		"radio_config_generator/1.1.1-rc.3@silabs#f67e5030a1a64a6db696d2057773e2f29b3c3138",
		"rail_library/3.1.0-rc.4@silabs#a2c7dc8e093182f5f1299d967ded1e62fcb09d3a",
		"security_libcryptosoc/1.1.0@silabs#a41bcce963865004cdd183d9f003fd37",
		"security_sxsymcrypt/1.1.0@silabs#a9053c3f70f2a4f66d827993bac5bb2b",
		"security_tfm/1.1.0@silabs#b76dd871fe6a57faeeda2f99fcfdbca4",
		"segger/1.1.0@silabs#6559985830a5b6662a7a588e9823fb99",
		"unity_test_framework/1.1.0@silabs#f418a9460d44f860469de8d9aba3d723",
		"usb/1.7.0@silabs#7cbc8f1f2a9d31ac04595a1be7d0ba9f",
		"wisun/2.14.0-alpha.14@silabs#f4b5a486129b05dcec3388ce5f4a25f73166a471",
		"wisun_config_generator/1.1.0-alpha.28@silabs#c39ee7f84195525c0c1904857bd8fd3e",
		"wisun_sdk/2.14.0-alpha.1@silabs#7b0c0f470f6a5e5c127f8d469fb0dae0",
	}
}

//
// =========== proceedFailedInstallation() ========

/*
Test Case: Installation fails due to error (i.e."folder must exist") from invalid/corrupt
package during installation. This test exercises logic to uninstall invalid/corrupt packages,
which fails.
*/
func TestInstall_ProceedFailedInstallation_Uninstall_CmdError(t *testing.T) {
	//=================
	// === A) setup inputs to proceedFailedInstallation() ===
	// 0. Setup all IDs refs
	allIdsRefs := setupAllIdsRefs()
	//pkgIdStrs := setupPkgIdStrsForTest()

	// 1. set up inputs
	cmdOutputStderr := GetInstall_Conan_StderrOutput_Error_FolderMustExist()
	outputError := GetInstall_ProceedFailedInstallation_Reinstall_OutputError()
	remotesJsonStr := GetInstall_ProceedFailedInstallation_Reinstall_RemotesJsonStr()
	profileFilename := "default"
	// 1. set inputs
	ids := ConcatConanRefs(allIdsRefs, false, true, false, ";")
	refs := ""
	//isShowProgress := false
	var extraArgs []string

	// 2. Test - create recipe fails - manually set env var to trigger failure
	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := true
	isShowProgress := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	tempRemoteUrls := []string{"https://silabs.com/remote1", "https://silabs.com/remote2"}

	// 3. execute method to test behavior
	installParams := &installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}
	testValues := CreateDefaultInstallTestValues()

	//=================
	// === B) Setup to Simulate uninstall cmd of invalid/corrupt packages ===
	// 0. set up installed packages found during Uninstall cmd
	installedPkgs := setupAllIdsRefs()
	for _, installedPkg := range installedPkgs {
		installedPkg.InstallPath = "/path/to/conan_home/" + installedPkg.Name + "/p"
	}
	// temporarily replace GetAllInstallPackagePaths() function pointer with func that returns test installed packages
	originalFunc := GetInstalledPackagesFunc
	defer func() { GetInstalledPackagesFunc = originalFunc }()
	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	output.InstalledPackages = append(output.InstalledPackages, installedPkgs...)
	output.Errors = make([]string, 0)
	GetInstalledPackagesFunc = func(any InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput { return output }
	//TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkgs...)

	// 1. set up uninstall cmd Executor
	invalidPkgId := "boards/1.1.0@silabs#5a9d53a2033191a208fe6e2c7d97e1a3"
	args1 := []string{"uninstall", "--id", invalidPkgId, "--show-progress", "--format", "json"}
	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := `Remove summary:
Local Cache`
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 0 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", strings.Split(invalidPkgId, "#")[0])
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// ADD EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	TestUninstall_SuccessOutput = "collect success output"
	TestUninstall_ErrorOutput = "confirm no error output"

	//=================
	// C) execute methods to test behavior
	reinstallErr := proceedFailedInstallation(cmdOutputStderr, outputError, remotesJsonStr, profileFilename, installParams, allIdsRefs, tempRemoteUrls, testValues)

	//=================
	// D) Validate Results
	if reinstallErr == nil {
		t.Errorf("Expected error, but got: %v\n", reinstallErr)
	}

	if len(testValues.SuccessOutput) > 0 {
		t.Errorf("Expected no success output, but got: %v\n", testValues.SuccessOutput)
	}

	if len(testValues.ErrorOutput) == 0 {
		t.Errorf("Expected error output, but got: %v\n", testValues.ErrorOutput)
	}
	expectedErrKeyword := fmt.Sprintf("%s '%s'", "Failed to remove", invalidPkgId)
	if !strings.Contains(testValues.ErrorOutput, expectedErrKeyword) {
		t.Errorf("Expected error message to contain keywords.\nKeywords: %v\nActual: %v\n", expectedErrKeyword, testValues.ErrorOutput)
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
Test Case: Installation fails due to error (i.e."folder must exist") from invalid/corrupt
package during installation. This test exercises logic to uninstall invalid/corrupt packages,
but verification fails when a uninstalled package is not found in Uninstall success output.
*/
func TestInstall_ProceedFailedInstallation_Uninstall_VerifyFailure(t *testing.T) {
	//=================
	// === A) setup inputs to proceedFailedInstallation() ===
	// 0. Setup all IDs refs
	allIdsRefs := setupAllIdsRefs()
	//pkgIdStrs := setupPkgIdStrsForTest()

	// 1. set up inputs
	cmdOutputStderr := GetInstall_Conan_StderrOutput_Error_FolderMustExist()
	outputError := GetInstall_ProceedFailedInstallation_Reinstall_OutputError()
	remotesJsonStr := GetInstall_ProceedFailedInstallation_Reinstall_RemotesJsonStr()
	profileFilename := "default"
	// 1. set inputs
	ids := ConcatConanRefs(allIdsRefs, false, true, false, ";")
	refs := ""
	//isShowProgress := false
	var extraArgs []string

	// 2. Test - create recipe fails - manually set env var to trigger failure
	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := true
	isShowProgress := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	tempRemoteUrls := []string{"https://silabs.com/remote1", "https://silabs.com/remote2"}

	// 3. execute method to test behavior
	installParams := &installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}
	testValues := CreateDefaultInstallTestValues()

	//=================
	// === B) Setup to Simulate uninstall cmd of invalid/corrupt packages ===
	// 0. set up installed packages found during Uninstall cmd
	installedPkgs := setupAllIdsRefs()
	for _, installedPkg := range installedPkgs {
		installedPkg.InstallPath = "/path/to/conan_home/" + installedPkg.Name + "/p"
	}
	// temporarily replace GetAllInstallPackagePaths() function pointer with func that returns test installed packages
	originalFunc := GetInstalledPackagesFunc
	defer func() { GetInstalledPackagesFunc = originalFunc }()
	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	output.InstalledPackages = append(output.InstalledPackages, installedPkgs...)
	output.Errors = make([]string, 0)
	GetInstalledPackagesFunc = func(any InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput { return output }
	//TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkgs...)

	// 1. set up uninstall cmd Executor
	// Output should have boards/1.1.0@silabbs#<recipeRev> but output has another package ID
	// this should trigger failure from logic that confirms success output has all uninstalled package IDs
	wrongInvalidPkgId := "gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b"
	args1 := []string{"uninstall", "--id", wrongInvalidPkgId, "--show-progress", "--format", "json"}
	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}: Removed recipe and all binaries`, "{PKG_ID}", wrongInvalidPkgId)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", strings.Split(wrongInvalidPkgId, "#")[0])
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// ADD EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	TestUninstall_SuccessOutput = "collect success output"
	TestUninstall_ErrorOutput = "confirm no error output"

	// C) execute methods to test behavior
	reinstallErr := proceedFailedInstallation(cmdOutputStderr, outputError, remotesJsonStr, profileFilename, installParams, allIdsRefs, tempRemoteUrls, testValues)

	// D) Validate Results
	if reinstallErr == nil {
		t.Errorf("Expected error, but got: %v\n", reinstallErr)
	}

	if len(testValues.SuccessOutput) > 0 {
		t.Errorf("Expected no success output, but got: %v\n", testValues.SuccessOutput)
	}

	if len(testValues.ErrorOutput) == 0 {
		t.Errorf("Expected error output, but got: %v\n", testValues.ErrorOutput)
	}

	if !strings.Contains(testValues.ErrorOutput, ERR_MSG_UNINSTALL_VERIFY_FAILURE) {
		t.Errorf("Expected error message to contain expected message.\nExpected Msg: %v\nActual: %v\n", ERR_MSG_UNINSTALL_VERIFY_FAILURE, testValues.ErrorOutput)
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
Test Case: Installation fails due to error (i.e."folder must exist") from invalid/corrupt
package during installation. This test exercises logic to uninstall invalid/corrupt packages
and then reinstall them. Final result is outcome from reinstall is failure.
*/
func TestInstall_ProceedFailedInstallation_Reinstall_Error(t *testing.T) {
	//=================
	// === A) setup inputs to proceedFailedInstallation() ===
	// 0. Setup all IDs refs
	allIdsRefs := setupAllIdsRefs()
	//pkgIdStrs := setupPkgIdStrsForTest()

	// 1. set up inputs
	cmdOutputStderr := GetInstall_Conan_StderrOutput_Error_FolderMustExist()
	outputError := GetInstall_ProceedFailedInstallation_Reinstall_OutputError()
	remotesJsonStr := GetInstall_ProceedFailedInstallation_Reinstall_RemotesJsonStr()
	profileFilename := "default"
	// 1. set inputs
	ids := ConcatConanRefs(allIdsRefs, false, true, false, ";")
	refs := ""
	//isShowProgress := false
	var extraArgs []string

	// 2. Test - create recipe fails - manually set env var to trigger failure
	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := true
	isShowProgress := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	tempRemoteUrls := []string{"https://silabs.com/remote1", "https://silabs.com/remote2"}

	// 3. execute method to test behavior
	installParams := &installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}
	testValues := CreateDefaultInstallTestValues()

	//=================
	// === B) Setup to Simulate uninstall cmd of invalid/corrupt packages ===
	// 0. set up installed packages found during Uninstall cmd
	installedPkgs := setupAllIdsRefs()
	for _, installedPkg := range installedPkgs {
		installedPkg.InstallPath = "/path/to/conan_home/" + installedPkg.Name + "/p"
	}
	// temporarily replace GetAllInstallPackagePaths() function pointer with func that returns test installed packages
	originalFunc := GetInstalledPackagesFunc
	defer func() { GetInstalledPackagesFunc = originalFunc }()
	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	output.InstalledPackages = append(output.InstalledPackages, installedPkgs...)
	output.Errors = make([]string, 0)
	GetInstalledPackagesFunc = func(any InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput { return output }
	//TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkgs...)

	// 1. set up uninstall cmd Executor
	invalidPkgId := "boards/1.1.0@silabs#5a9d53a2033191a208fe6e2c7d97e1a3"
	args1 := []string{"uninstall", "--id", invalidPkgId, "--show-progress", "--format", "json"}
	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}: Removed recipe and all binaries`, "{PKG_ID}", invalidPkgId)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", strings.Split(invalidPkgId, "#")[0])
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// ADD EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	TestUninstall_SuccessOutput = "collect success output"
	TestUninstall_ErrorOutput = "confirm no error output"

	//=================
	// === C) Setup to Simulate 2nd install cmd of invalid/corrupt packages ===
	// 0. set up installed packages found during install cmd
	reinstalledPkgs := setupAllIdsRefs()
	for _, reinstalledPkg := range installedPkgs {
		reinstalledPkg.InstallPath = "/path/to/conan_home/" + reinstalledPkg.Name + "/p"
	}

	// 1. set up 2nd install cmd Executor
	args2 := []string{"install", "--ref", ConcatConanRefs(reinstalledPkgs, false, true, false, ";"), "--pretty-print"}
	// EXECUTOR OUTPUT #2: set output for simulated execution of {conan.exe install --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := GenerateInstall_Conan_StdoutOutput_Reinstall_Success(reinstalledPkgs)
	stderrSimulatedOutput2 := `======== Input profiles ========
	======== Computing dependency graph ========
======== Computing necessary packages ========
Requirements
	gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b:522dcea5982a3f8a5b624c16477e47195da2f84f - Missing
ERROR: Missing binary: gcc-arm-none-eabi/14.2.rel1@silabs:522dcea5982a3f8a5b624c16477e47195da2f84f

gcc-arm-none-eabi/14.2.rel1@silabs: WARN: Can't find a 'gcc-arm-none-eabi/14.2.rel1@silabs' package binary '522dcea5982a3f8a5b624c16477e47195da2f84f' for the configuration:
[settings]
arch=x86_64
os=Windows

ERROR: Missing prebuilt package for 'gcc-arm-none-eabi/14.2.rel1@silabs'. You can try:
	- List all available packages using 'conan list gcc-arm-none-eabi/14.2.rel1@silabs:* -r=remote'
	- Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
	- Try to build locally from sources using the '--build=gcc-arm-none-eabi/14.2.rel1@silabs' argument

More Info at 'https://docs.conan.io/2/knowledge/faq.html#error-missing-prebuilt-package'`
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	// ADD EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// D) execute methods to test behavior
	reinstallErr := proceedFailedInstallation(cmdOutputStderr, outputError, remotesJsonStr, profileFilename, installParams, allIdsRefs, tempRemoteUrls, testValues)

	// E) Validate Results
	if reinstallErr == nil {
		t.Errorf("Expected error, but got: %v\n", reinstallErr)
	}

	if len(testValues.SuccessOutput) > 0 {
		t.Errorf("Expected no success output, but got: %v\n", testValues.SuccessOutput)
	}

	if len(testValues.ErrorOutput) == 0 {
		t.Errorf("Expected error output, but got: %v\n", testValues.ErrorOutput)
	}

	translatedErrMsg := TranslateErrorMessage(getInstallStatusFromOutput(stderrSimulatedOutput2).Error())
	if !strings.EqualFold(translatedErrMsg, testValues.ErrorOutput) {
		t.Errorf("Expected error message to match.\nExpected: %v\nActual: %v\n", translatedErrMsg, testValues.ErrorOutput)
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

/*
Test Case: Installation fails due to error (i.e."folder must exist") from invalid/corrupt
package during installation. This test exercises logic to uninstall invalid/corrupt packages
and then reinstall them. Final result is outcome from reinstall is successful.
*/
func TestInstall_ProceedFailedInstallation_Reinstall_Success(t *testing.T) {
	//=================
	// === A) setup inputs to proceedFailedInstallation() ===
	// 0. Setup all IDs refs
	allIdsRefs := setupAllIdsRefs()
	//pkgIdStrs := setupPkgIdStrsForTest()

	// 1. set up inputs
	cmdOutputStderr := GetInstall_Conan_StderrOutput_Error_FolderMustExist()
	outputError := GetInstall_ProceedFailedInstallation_Reinstall_OutputError()
	remotesJsonStr := GetInstall_ProceedFailedInstallation_Reinstall_RemotesJsonStr()

	profileFilename := "default"
	// 1. set inputs
	ids := ConcatConanRefs(allIdsRefs, false, true, false, ";")
	refs := ""
	//isShowProgress := false
	var extraArgs []string

	// 2. Test - create recipe fails - manually set env var to trigger failure
	generator := ""
	slconfPath := ""
	remotes := ""
	isPrettyPrint := true
	isShowProgress := false
	isUpdate := false
	isInsecure := false
	useTargetOs := ""
	useTargetArch := ""
	tempRemoteUrls := []string{"https://silabs.com/remote1", "https://silabs.com/remote2"}

	// 3. execute method to test behavior
	installParams := &installParams{
		ids:              ids,
		refs:             refs,
		extraArgs:        extraArgs,
		useGenerator:     generator,
		useSlconfPath:    slconfPath,
		remotes:          remotes,
		isPrettyPrint:    isPrettyPrint,
		isShowProgress:   isShowProgress,
		isInitialize:     false,
		isCheckUpdates:   false,
		isUpdate:         isUpdate,
		isInsecure:       isInsecure,
		isOffline:        false,
		useTargetOs:      useTargetOs,
		useTargetArch:    useTargetArch,
		useReleaseStream: "",
	}
	testValues := CreateDefaultInstallTestValues()

	//=================
	// === B) Setup to Simulate uninstall cmd of invalid/corrupt packages ===
	// 0. set up installed packages found during Uninstall cmd
	installedPkgs := setupAllIdsRefs()
	for _, installedPkg := range installedPkgs {
		installedPkg.InstallPath = "/path/to/conan_home/" + installedPkg.Name + "/p"
	}
	// temporarily replace GetAllInstallPackagePaths() function pointer with func that returns test installed packages
	originalFunc := GetInstalledPackagesFunc
	defer func() { GetInstalledPackagesFunc = originalFunc }()
	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	output.InstalledPackages = append(output.InstalledPackages, installedPkgs...)
	output.Errors = make([]string, 0)
	GetInstalledPackagesFunc = func(any InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput { return output }

	// 1. set up uninstall cmd Executor
	invalidPkgId := "boards/1.1.0@silabs#5a9d53a2033191a208fe6e2c7d97e1a3"
	args1 := []string{"uninstall", "--id", invalidPkgId, "--show-progress", "--format", "json"}
	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}: Removed recipe and all binaries`, "{PKG_ID}", invalidPkgId)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", strings.Split(invalidPkgId, "#")[0])
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// ADD EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	TestUninstall_SuccessOutput = "collect success output"
	TestUninstall_ErrorOutput = "confirm no error output"

	//=================
	// === C) Setup to Simulate 2nd install cmd of invalid/corrupt packages ===
	// 0. set up installed packages found during install cmd
	reinstalledPkgs := setupAllIdsRefs()
	for _, reinstalledPkg := range installedPkgs {
		reinstalledPkg.InstallPath = "/path/to/conan_home/" + reinstalledPkg.Name + "/p"
	}

	// 1. set up 2nd install cmd Executor
	args2 := []string{"install", "--ref", ConcatConanRefs(reinstalledPkgs, false, true, false, ";"), "--pretty-print"}
	// EXECUTOR OUTPUT #2: set output for simulated execution of {conan.exe install --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := GenerateInstall_Conan_StdoutOutput_Reinstall_Success(reinstalledPkgs)
	stderrSimulatedOutput2 := `======== Input profiles ========
	======== Computing dependency graph ========
	======== Computing necessary packages ========
	======== Installing packages ========	
	======== Finalizing install (deploy, generators) ========
	Install finished successfully`
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	// ADD EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// D) execute methods to test behavior
	reinstallErr := proceedFailedInstallation(cmdOutputStderr, outputError, remotesJsonStr, profileFilename, installParams, allIdsRefs, tempRemoteUrls, testValues)

	// E) Validate Results
	if reinstallErr != nil {
		t.Errorf("Expected no error, but got: %v\n", reinstallErr)
	}

	if len(testValues.ErrorOutput) > 0 {
		t.Errorf("Expected no error output, but got: %v\n", testValues.ErrorOutput)
	}

	if len(testValues.SuccessOutput) == 0 {
		t.Errorf("Expected success output, but got: %v\n", testValues.SuccessOutput)
	}
	// scan success output for installed packages
	for _, reinstalledPkg := range reinstalledPkgs {
		// confirm installed package is in success output
		if !strings.Contains(testValues.SuccessOutput, reinstalledPkg.getPkgIdStr(false, true, false)) {
			t.Errorf("Expected installed package '%s' to be in success output.\n==== Success Output ==== %v===============\n", reinstalledPkg.getPkgIdStr(false, true, false), testValues.SuccessOutput)
		}
	}

	// Clean up - reset global vars
	Reset_Install_GlobalVars()
}

// ========== ExtractDownloadedRecipeDataFromLine() ========
func TestInstall_ExtractDownloadedRecipeDataFromLine_ZeroData(t *testing.T) {
	// A1. set up inputs - line no match
	outputLine := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7 - Downloaded (stable)"
	var dataFound = make(map[string]string)

	// A2. execute methods to test behavior
	extractDownloadedRecipeDataFromLine(outputLine, &dataFound)

	// A3. confirm results - no installed pkg found
	if len(dataFound) != 0 {
		t.Errorf("Expected zero installed package found.\nPkgs Found: %v\n", dataFound)
	}
}

func TestInstall_ExtractDownloadedRecipeDataFromLine_OnePkgData(t *testing.T) {
	// B1. set up inputs - line no match
	outputLine :=
		"7-zip/22.01@silabs/stable: Downloaded recipe revision 9a91407b12ed13df39179d2328539ec7"
	var dataFound = make(map[string]string)

	// B2. execute methods to test behavior
	extractDownloadedRecipeDataFromLine(outputLine, &dataFound)

	expectedRecipeRev := "9a91407b12ed13df39179d2328539ec7"
	pkgId := "7-zip/22.01@silabs/stable"
	actualRecipeRev, actualRecipeRevExists := dataFound[pkgId]

	// B3. confirm pkgId extracted matches
	if !actualRecipeRevExists {
		t.Error("Expected installed package recipe to exist in dataFound map.")
	}

	// B4. confirm recipe rev extracted for pkgId matches
	if !strings.EqualFold(expectedRecipeRev, actualRecipeRev) {
		t.Errorf("Expected installed package recipe rev to match.\nExpected: %s\nActual: %s\n",
			expectedRecipeRev, actualRecipeRev)
	}
}

func TestInstall_ExtractPkgIdFromComputeDepGraphSectionFromLine_EmptyOutputLine(t *testing.T) {
	// A1. set up inputs - empty line
	outputLine := ""
	var dataFound = make(map[string]string)
	isGraphSectionActive := false

	// A2. execute methods to test behavior
	extractPkgIdFromComputeDepGraphSectionFromLine(&isGraphSectionActive, outputLine, &dataFound)

	// A3. confirm results - no installed pkg found
	if len(dataFound) != 0 {
		t.Errorf("Expected zero installed package found.\nPkgs Found: %v\n", dataFound)
	}
}

func TestInstall_ExtractPkgIdFromComputeDepGraphSectionFromLine_ZeroPkgData(t *testing.T) {
	// A1. set up inputs - missing pkg ID after Requirements *and* before == Computing necessary packages ==
	outputLines := []string{"======== computing dependency graph ========",
		"matter_extension/2.5.0@silabs: Checking remote: studio-conan-development",
		"Graph root",
		"sltConanRecipe765723136.py: C:\\Users\\username\\AppData\\Local\\Temp\\sltConanRecipe765723136.py",
		"Requirements",
		"",
		"======== Computing necessary packages ========",
	}

	var dataFound = make(map[string]string)
	isGraphSectionActive := false

	// A2. execute methods to test behavior
	for index, outputLine := range outputLines {
		// validate state of isGraphSectionActive
		if index == 0 && isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==false, but was true before method call")
		} else if index > 0 && !isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==true, but was false before method call")
		}
		extractPkgIdFromComputeDepGraphSectionFromLine(&isGraphSectionActive, outputLine, &dataFound)

		// validate state of isGraphSectionActive
		if index < 6 && !isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==true for index < 6, but was false before after call")
		} else if index == 6 && isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==false for index 6, but was false before after call")
		}
	}

	// A3. confirm results - no installed pkg found
	if len(dataFound) != 0 {
		t.Errorf("Expected zero installed package found.\nPkgs Found: %v\n", dataFound)
	}
}

func TestInstall_ExtractPkgIdFromComputeDepGraphSectionFromLine_TwoPkgData(t *testing.T) {
	// A1. set up inputs - missing pkg ID after Requirements *and* before == Computing necessary packages ==
	pkgId1 := "matter_extension/2.5.0@silabs"
	pkgRev1 := "bb62a3af7d50e129e8c13f44ae6fc4af"
	pkgId2 := "simplicity-sdk/2024.12.0@silabs"
	pkgRev2 := "865c8d53b5989759cd01aa4db4190f23"
	outputLines := []string{"======== computing dependency graph ========",
		pkgId1 + ": Checking remote: studio-conan-development",
		pkgId2 + ": Checking remote: studio-conan-development",
		"Graph root",
		"sltConanRecipe765723136.py: C:\\Users\\username\\AppData\\Local\\Temp\\sltConanRecipe765723136.py",
		"Requirements",
		pkgId1 + "#" + pkgRev1 + " - Cache (studio-conan-development)",
		pkgId2 + "#" + pkgRev2 + " - Cache (studio-conan-development)",
		"",
		"======== Computing necessary packages ========",
	}

	var dataFound = make(map[string]string)
	isGraphSectionActive := false

	// A2. execute methods to test behavior
	for index, outputLine := range outputLines {
		// validate state of isGraphSectionActive
		if index == 0 && isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==false, but was true before method call")
		} else if index > 0 && !isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==true, but was false before method call")
		}
		extractPkgIdFromComputeDepGraphSectionFromLine(&isGraphSectionActive, outputLine, &dataFound)

		// validate state of isGraphSectionActive
		if index < 9 && !isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==true for index < 9, but was false before after call")
		} else if index == 9 && isGraphSectionActive {
			t.Error("Expected isGraphSectionActive==false for index 9, but was false before after call")
		}
	}

	// A3. confirm results - 2 installed pkg found
	if len(dataFound) != 2 {
		t.Errorf("Expected two installed package found.\nPkgs Found: %v\n", dataFound)
	}

	// A4. confirm correct values in map for pkgId1
	value, valueExists := dataFound[pkgId1]
	if !valueExists || value != pkgRev1 {
		t.Errorf("Expected map to contain [%s]==%s, but map has %v\n", pkgId1, pkgRev1, dataFound)
	}

	// A5. confirm correct values in map for pkgId2
	value, valueExists = dataFound[pkgId2]
	if !valueExists || value != pkgRev2 {
		t.Errorf("Expected map to contain [%s]==%s, but map has %v\n", pkgId2, pkgRev2, dataFound)
	}

}

// ========== CollectInvalidInstallPkgFromLine() ========

func TestInstall_CollectInvalidInstallPkgFromLine_EmptyOutput(t *testing.T) {
	// A1. empty input string
	invalidPkgFound := collectInvalidInstallPkgFromLine("")

	// A2. confirm results - no invalid installed pkg found
	if len(invalidPkgFound) != 0 {
		t.Errorf("Expected no invalid installed package found.\nPkgs Found: %v\n", invalidPkgFound)
	}
}

func TestInstall_CollectInvalidInstallPkgFromLine_ZeroInvalidPkgs(t *testing.T) {
	// B1. set up inputs - output that does not have invalid pkg error
	outputLines := []string{"======== Computing necessary packages ========",
		"simplicity-sdk/2024.12.0@silabs: Current package revision is newer than the remote one",
		"Requirements",
		"matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af:97a0a2f752a50eb202cfef7d2da1cf9b1f1373b5#af4946d20e8b04256246090a0c78874b - Download (studio-conan-development)",
		"simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Download (studio-conan-development)",
		"wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6:016bfe07dbae264f0c73d78c695d9091277cf1c1#b02c0651ed4ae1043d8a00f1c79529fd - Download (studio-conan-development)",
		"",
		"======== Installing packages ========",
	}

	var invalidPkgFound string

	// B2. execute methods to test behavior
	for _, outputLine := range outputLines {
		invalidPkgFound = collectInvalidInstallPkgFromLine(outputLine)
	}

	// B3. confirm results - no invalid installed pkg found
	if len(invalidPkgFound) != 0 {
		t.Errorf("Expected no invalid installed package found.\nPkgs Found: %v\n", invalidPkgFound)
	}
}

func TestInstall_CollectInvalidInstallPkgFromLine_OneInvalidPkgs(t *testing.T) {

	// A1. set up inputs - output that does not have invalid pkg error
	outputLines := []string{"======== Computing necessary packages ========",
		"simplicity-sdk/2024.12.0@silabs: Current package revision is newer than the remote one",
		"wiseconnect/3.4.0@silabs: WARN: Package binary is corrupted, removing: 016bfe07dbae264f0c73d78c695d9091277cf1c1",
		"wiseconnect/3.4.0@silabs: Current package revision is newer than the remote one",
		"Requirements",
		"matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af:97a0a2f752a50eb202cfef7d2da1cf9b1f1373b5#af4946d20e8b04256246090a0c78874b - Download (studio-conan-development)",
		"simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Download (studio-conan-development)",
		"wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6:016bfe07dbae264f0c73d78c695d9091277cf1c1#b02c0651ed4ae1043d8a00f1c79529fd - Download (studio-conan-development)",
		"",
		"======== Installing packages ========",
	}

	var invalidPkgFound string

	// A2. execute methods to test behavior
	for _, outputLine := range outputLines {
		invalidPkgFound = collectInvalidInstallPkgFromLine(outputLine)
		if len(invalidPkgFound) > 0 {
			break
		}
	}

	// B3. confirm results - confirm invalid installed pkg found
	expectedInvalidPkgId := "wiseconnect/3.4.0@silabs"
	if !strings.EqualFold(expectedInvalidPkgId, invalidPkgFound) {
		t.Errorf("Expected invalid installed package IDs to match.\nExpected: %s\nActual: %s\n", expectedInvalidPkgId, invalidPkgFound)
	}
}

func TestInstall_CollectPkgInstalledDataFromLine_ZeroData(t *testing.T) {
	// A1. set up inputs - line no match
	outputLine := "simplicity-sdk-full/2024.12.0@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'development'"
	var dataFound = make(map[string]string)
	var conanPkgRefs []ConanPkgRef

	// A2. execute methods to test behavior
	collectPkgInstalledDataFromLine(outputLine, &dataFound, &conanPkgRefs)

	// A3. confirm results - no installed pkg found
	if len(conanPkgRefs) != 0 {
		t.Errorf("Expected zero installed package found.\nPkgs Found: %v\n", conanPkgRefs)
	}
}

func TestInstall_CollectPkgInstalledDataFromLine_OnePkgData(t *testing.T) {
	// B1. set up inputs - line has match
	outputLine := "7-zip/22.01@silabs/stable: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715"
	var dataFound = make(map[string]string)
	dataFound["7-zip/22.01@silabs/stable"] = "9a91407b12ed13df39179d2328539ec7"
	var conanPkgRefs []ConanPkgRef

	// B2. execute methods to test behavior
	collectPkgInstalledDataFromLine(outputLine, &dataFound, &conanPkgRefs)

	// B3. confirm correct count of conan pkgs found
	if len(conanPkgRefs) != 1 {
		t.Errorf("Expected conan pkgs found to be size == 1. Actual size: %d\n", len(conanPkgRefs))
	}

	// B4. confirm pkgId matches
	actualPkgId := conanPkgRefs[0].getPkgId()
	expectedPkgId := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7"

	if !strings.EqualFold(expectedPkgId, actualPkgId) {
		t.Errorf("Expected installed package ID to match.\nExpected: %s\nActual: %s\n",
			expectedPkgId, actualPkgId)
	}
}

func TestInstall_ExtractPkgInstalledCacheDataFromLine_ZeroData(t *testing.T) {
	// A1. set up inputs - line no match
	outputLine := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715#ec3e2a8a4db1f87ce2221aaf4d738db7 - Download (stable)"
	var conanPkgRefs []ConanPkgRef

	// A2. execute methods to test behavior
	extractPkgInstalledCacheDataFromLine(outputLine, &conanPkgRefs)

	// A3. confirm results - no installed pkg found
	if len(conanPkgRefs) != 0 {
		t.Errorf("Expected zero installed package found with Cache pattern.\nPkgs Found: %v\n", conanPkgRefs)
	}
}

func TestInstall_ExtractPkgInstalledCacheDataFromLine_OnePkgData(t *testing.T) {
	// B1. set up inputs - line has match
	outputLine := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715#ec3e2a8a4db1f87ce2221aaf4d738db7 - Cache"
	var conanPkgRefs []ConanPkgRef

	// B2. execute methods to test behavior
	extractPkgInstalledCacheDataFromLine(outputLine, &conanPkgRefs)

	// B3. confirm correct count of conan pkgs found
	if len(conanPkgRefs) != 1 {
		t.Errorf("Expected conan pkgs found to be size == 1. Actual size: %d\n", len(conanPkgRefs))
	}

	// B4. confirm pkgId matches
	actualPkgId := conanPkgRefs[0].getPkgId()
	expectedPkgId := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7"

	if !strings.EqualFold(expectedPkgId, actualPkgId) {
		t.Errorf("Expected installed package ID to match.\nExpected: %s\nActual: %s\n",
			expectedPkgId, actualPkgId)
	}
}

func TestInstall_ExtractPkgInstalledCacheDataFromLine_PkgExists(t *testing.T) {
	// B1. set up inputs - line has match
	outputLine := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715#ec3e2a8a4db1f87ce2221aaf4d738db7 - Cache"
	var conanPkgRefs []ConanPkgRef

	// B2. add existing pkg to array
	expectedPkgId := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7"
	var existingConanRef ConanPkgRef
	existingConanRef.load(expectedPkgId)
	conanPkgRefs = append(conanPkgRefs, existingConanRef)

	// B3. confirm correct count
	if len(conanPkgRefs) != 1 {
		t.Errorf("Expected conan pkgs to be size == 1. Actual size: %d\n", len(conanPkgRefs))
	}

	// B4. execute methods to test behavior
	extractPkgInstalledCacheDataFromLine(outputLine, &conanPkgRefs)

	// B5. confirm correct count of conan pkgs - remains unchanged
	if len(conanPkgRefs) != 1 {
		t.Errorf("Expected conan pkgs to be size == 1. Actual size: %d\n", len(conanPkgRefs))
	}

	// B6. confirm pkgId matches
	actualPkgId := conanPkgRefs[0].getPkgId()

	if !strings.EqualFold(expectedPkgId, actualPkgId) {
		t.Errorf("Expected installed package ID to match.\nExpected: %s\nActual: %s\n",
			expectedPkgId, actualPkgId)
	}
	Reset_Install_GlobalVars()
}

func TestInstall_ReportFailedToInstallPkgStatus(t *testing.T) {
	// load pkg IDs into array
	InstallProgressComputingPkgs = append(InstallProgressComputingPkgs, "7-zip/22.01@silabs/stable")
	InstallProgressComputingPkgs = append(InstallProgressComputingPkgs, "simplicity-sdk-full/2024.12.0@silabs")

	// io.writer to collect status output
	//var failedStatus strings.Builder
	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, &TestInstall_ProgressStdout_Logger)
	// call to add to add writer failedStatus
	//getProgressStdoutWriter()

	// execute method
	reportFailedToInstallPkgStatus()

	// build expected status output
	var expectedOutput strings.Builder
	pkgIds := []string{"7-zip/22.01", "simplicity-sdk-full/2024.12.0"}
	for _, pkgId := range pkgIds {
		output := fmt.Sprintf("%s%s%s%s\n", PROGRESS_PREFIX, PROGRESS_STATUS, PROGRESS_FAIL, pkgId)
		expectedOutput.WriteString(output)
	}

	// verify status output
	if !strings.EqualFold(expectedOutput.String(), TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected status output to match.\nExpected:\n%s\nActual:\n%s\n",
			expectedOutput.String(), TestInstall_ProgressStdout_Logger.String())
	}

	Reset_Install_GlobalVars()
}

func TestInstall_ReportSuccessToInstallPkgStatus(t *testing.T) {
	// load pkg IDs into array
	InstallProgressComputingPkgs = append(InstallProgressComputingPkgs, "7-zip/22.01@silabs/stable")
	InstallProgressComputingPkgs = append(InstallProgressComputingPkgs, "simplicity-sdk-full/2024.12.0@silabs")
	InstallProgressComputingPkgs = append(InstallProgressComputingPkgs, "suds-cli/1.14.0@silabs/stable")

	// mock lines of output - order of pkgIds differs than in InstallProgressComputingPkgs
	output := []string{
		"simplicity-sdk-full/2024.12.0@silabs: Already installed! (1 of 2)",
		"7-zip/22.01@silabs/stable: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715",
		"suds-cli/1.14.0@silabs/stable: Already installed! (2 of 2)",
	}

	// io.writer to collect status output
	//var failedStatus strings.Builder
	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, &TestInstall_ProgressStdout_Logger)
	// call to add to add writer failedStatus
	//getProgressStdoutWriter()

	// -------- execute method - time #1
	reportSuccessToInstallPkgStatus(output[0])
	// confirm ID was removed
	if len(InstallProgressComputingPkgs) != 2 {
		t.Errorf("Expected InstallProgressComputingPkgs size to match. Expected: %d\nActual: %d\n", 2, len(InstallProgressComputingPkgs))
	}
	// confirm correct pkgIDs remaining
	if InstallProgressComputingPkgs[0] != "7-zip/22.01@silabs/stable" &&
		InstallProgressComputingPkgs[1] != "suds-cli/1.14.0@silabs/stable" {
		t.Errorf("Expected InstallProgressComputingPkgs values to match. Expected: %s\nActual: %v\n",
			"[ 7-zip/22.01@silabs/stable, suds-cli/1.14.0@silabs/stable ]", InstallProgressComputingPkgs)

	}

	//---------- execute method - time #2
	reportSuccessToInstallPkgStatus(output[1])
	// confirm ID was removed
	if len(InstallProgressComputingPkgs) != 1 {
		t.Errorf("Expected InstallProgressComputingPkgs size to match. Expected: %d\nActual: %d\n", 1, len(InstallProgressComputingPkgs))
	}
	// confirm correct pkgIDs remaining
	if InstallProgressComputingPkgs[0] != "suds-cli/1.14.0@silabs/stable" {
		t.Errorf("Expected InstallProgressComputingPkgs values to match. Expected: %s\nActual: %v\n",
			"[ suds-cli/1.14.0@silabs/stable ]", InstallProgressComputingPkgs)

	}

	//---------- execute method - time #3
	reportSuccessToInstallPkgStatus(output[2])
	// confirm ID was removed
	if len(InstallProgressComputingPkgs) != 0 {
		t.Errorf("Expected InstallProgressComputingPkgs size to match. Expected: %d\nActual: %d\n", 0, len(InstallProgressComputingPkgs))
	}

	// build expected status output
	var expectedOutput strings.Builder
	pkgIds := []string{"simplicity-sdk-full/2024.12.0", "7-zip/22.01", "suds-cli/1.14.0"}
	for _, pkgId := range pkgIds {
		output := fmt.Sprintf("%s%s%s%s\n", PROGRESS_PREFIX, PROGRESS_STATUS, PROGRESS_SUCCESS, pkgId)
		expectedOutput.WriteString(output)
	}

	// verify status output
	if !strings.EqualFold(expectedOutput.String(), TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected status output to match.\nExpected:\n%s\nActual:\n%s\n",
			expectedOutput.String(), TestInstall_ProgressStdout_Logger.String())
	}

	Reset_Install_GlobalVars()
}

func TestInstall_HasErrorExitStatus(t *testing.T) {
	// empty string
	line := ""
	hasError := hasErrorExitStatus(line)
	if hasError {
		t.Errorf("Expected error exist status to NOT be found, but it was hasError==true.\nOutput Line: '%s'\n", line)
	}

	// success exist status
	line = "exit status 0"
	hasError = hasErrorExitStatus(line)
	if hasError {
		t.Errorf("Expected error exist status to NOT be found, but it was hasError==true.\nOutput Line: '%s'\n", line)
	}

	// invalid status code
	line = "exit status A"
	hasError = hasErrorExitStatus(line)
	if hasError {
		t.Errorf("Expected error exist status to NOT be found, but it was hasError==true.\nOutput Line: '%s'\n", line)
	}

	// error message without status
	line = "ERROR: Exiting with code: 3"
	hasError = hasErrorExitStatus(line)
	if hasError {
		t.Errorf("Expected error exist status to NOT be found, but it was hasError==true.\nOutput Line: '%s'\n", line)
	}

	// valid error code
	line = "exit status 7"
	hasError = hasErrorExitStatus(line)
	if !hasError {
		t.Errorf("Expected error exist status to be found, but it was hasError==false.\nOutput Line: '%s'\n", line)
	}

	// valid error code
	line = "exit status -1"
	hasError = hasErrorExitStatus(line)
	if !hasError {
		t.Errorf("Expected error exist status to be found, but it was hasError==false.\nOutput Line: '%s'\n", line)
	}

	// actual output
	outputLines := []string{
		"-------- Downloading 1 package --------",
		"matter_extension/2.5.0@silabs: Retrieving package 97a0a2f752a50eb202cfef7d2da1cf9b1f1373b5 from remote 'studio-conan-development'",
		"matter_extension/2.5.0@silabs: Downloading 82.9MB conan_package.tgz",
		"matter_extension/2.5.0@silabs: Decompressing 82.9MB conan_package.tgz",
		"exit status 1",
	}

	for index, outputLine := range outputLines {
		hasError = hasErrorExitStatus(outputLine)
		if index < 4 && hasError {
			t.Errorf("Expected error exist status to NOT be found, but it was hasError==true.\nOutput Line: %s\n", outputLine)
		} else if index == 4 && !hasError {
			t.Errorf("Expected error exist status to be found, but it was hasError==falsee.\nOutput Line: %s\n", outputLine)
		}
	}
}

func TestInstall_GetConanConfigFileContents_Fail_InvalidFilename(t *testing.T) {
	// Empty filename
	filename := ""
	actualContents := getConanConfigFileContents(filename)
	expectedContents := ""

	if actualContents != expectedContents {
		t.Errorf("Expected contents to match. \nExpected: '%s'\nActual: '%s'\n",
			expectedContents, actualContents)
	}

	// File Does Not Exist
	filename = "unknown.json"
	actualContents = getConanConfigFileContents(filename)

	if actualContents != expectedContents {
		t.Errorf("Expected contents to match. \nExpected: '%s'\nActual: '%s'\n",
			expectedContents, actualContents)
	}
}

func TestInstall_GetConanConfigFileContents_Fail_ReadFileErr(t *testing.T) {
	// temporarily replace os.Read() function pointer with func that returns error
	originalFunc := installGetConfigFileReadFunc
	defer func() { installGetConfigFileReadFunc = originalFunc }()
	errMsg := "fail to read global.conf file"
	installGetConfigFileReadFunc = func(name string) ([]byte, error) { return nil, errors.New(errMsg) }

	filename := "global.conf"
	actualContents := getConanConfigFileContents(filename)
	expectedContents := ""

	if actualContents != expectedContents {
		t.Errorf("Expected contents to match. \nExpected: '%s'\nActual: '%s'\n",
			expectedContents, actualContents)
	}
}

func TestInstall_GetConanConfigFileContents_Success_ValidFile(t *testing.T) {
	// Valid file with config values
	filename := "global.conf"
	actualContents := getConanConfigFileContents(filename)
	expectedContents := GetGlobalConfContents()

	if actualContents != expectedContents {
		t.Errorf("Expected contents to match. \nExpected: '%s'\nActual: '%s'\n",
			expectedContents, actualContents)
	}
}

func TestInstall_GetConanConfigFileContents_Success_ValidEmptyFile(t *testing.T) {
	originalConfigDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)

	// Valid Empty file
	tempConfigDir := slttestlib.TempDir(t)
	filename := "global.conf"
	customContent := ""
	CreateConanConfigFile(tempConfigDir, "global.conf", customContent, t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, tempConfigDir)

	actualContents := getConanConfigFileContents(filename)
	expectedContents := ""

	if actualContents != expectedContents {
		t.Errorf("Expected contents to match. \nExpected: '%s'\nActual: '%s'\n",
			expectedContents, actualContents)
	}

	os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalConfigDir)
}

func TestInstall_GetClearDonwloadCacheVar_Error_InvalidInputs(t *testing.T) {
	configFileContents := ""
	configPrefix := ""
	configVarName := ""
	expectedVariable := ""

	// Empty config file contents
	actualVariable := extractClearDonwloadCacheVar(configFileContents, configPrefix, configVarName)
	if expectedVariable != actualVariable {
		t.Errorf("Expected variable to match.\nExpected: '%s'\nActual: '%s'\n", expectedVariable, actualVariable)
	}

	// Empty prefix
	configFileContents = GetGlobalConfContents()
	actualVariable = extractClearDonwloadCacheVar(configFileContents, configPrefix, configVarName)
	if expectedVariable != actualVariable {
		t.Errorf("Expected variable to match.\nExpected: '%s'\nActual: '%s'\n", expectedVariable, actualVariable)
	}

	// Empty variable name
	configPrefix = "core"
	actualVariable = extractClearDonwloadCacheVar(configFileContents, configPrefix, configVarName)
	if expectedVariable != actualVariable {
		t.Errorf("Expected variable to match.\nExpected: '%s'\nActual: '%s'\n", expectedVariable, actualVariable)
	}

	// No match for variable name
	configVarName = ""
	actualVariable = extractClearDonwloadCacheVar(configFileContents, configPrefix, configVarName)
	if expectedVariable != actualVariable {
		t.Errorf("Expected variable to match.\nExpected: '%s'\nActual: '%s'\n", expectedVariable, actualVariable)
	}
}

func TestInstall_GetClearDonwloadCacheVar_Fail_VarNotExist(t *testing.T) {
	configFileContents := `core.net.http:cacert_path={{os.path.join(conan_home_folder, "cacert.pem")}}
core.download:download_cache={{os.path.join(conan_home_folder, "download_cache")}}
core.download:retry=5
core.download:retry_wait=5
core.download:parallel=6`
	configPrefix := CLEAR_DWNLD_CACHE_VAR_PREFIX
	configVarName := CLEAR_DWNLD_CACHE_VAR_NAME
	expectedVariable := ""

	// No var exists in config file contents
	actualVariable := extractClearDonwloadCacheVar(configFileContents, configPrefix, configVarName)
	if expectedVariable != actualVariable {
		t.Errorf("Expected variable to match.\nExpected: '%s'\nActual: '%s'\n", expectedVariable, actualVariable)
	}
}

func TestInstall_GetClearDonwloadCacheVar_Fail_VarNoMatch(t *testing.T) {
	configFileContents := `core.net.http:cacert_path={{os.path.join(conan_home_folder, "cacert.pem")}}
core.download:download_cache={{os.path.join(conan_home_folder, "download_cache")}}
core.download:retry=5
core.download:retry_wait=5
core.download:parallel=6
user.silabs.slt:clear_cache=true`
	configPrefix := CLEAR_DWNLD_CACHE_VAR_PREFIX
	configVarName := CLEAR_DWNLD_CACHE_VAR_NAME
	expectedVariable := ""

	// Different var name
	actualVariable := extractClearDonwloadCacheVar(configFileContents, configPrefix, configVarName)
	if expectedVariable != actualVariable {
		t.Errorf("Expected variable to match.\nExpected: '%s'\nActual: '%s'\n", expectedVariable, actualVariable)
	}
}

func TestInstall_GetClearDonwloadCacheVar_Success_VarMatch(t *testing.T) {
	expectedVariable := "user.silabs.slt:clear_download_cache_on_install=true"
	configFileContents := fmt.Sprintf(`core.net.http:cacert_path={{os.path.join(conan_home_folder, "cacert.pem")}}
core.download:download_cache={{os.path.join(conan_home_folder, "download_cache")}}
core.download:retry=5
core.download:retry_wait=5
core.download:parallel=6
%s`, expectedVariable)
	configPrefix := CLEAR_DWNLD_CACHE_VAR_PREFIX
	configVarName := CLEAR_DWNLD_CACHE_VAR_NAME

	// var match in config file contents
	actualVariable := extractClearDonwloadCacheVar(configFileContents, configPrefix, configVarName)
	if expectedVariable != actualVariable {
		t.Errorf("Expected variable to match.\nExpected: '%s'\nActual: '%s'\n", expectedVariable, actualVariable)
	}
}

func TestInstall_ParseClearDonwloadCacheVar_Success_VarMatch(t *testing.T) {
	configPrefix := CLEAR_DWNLD_CACHE_VAR_PREFIX
	configVarName := CLEAR_DWNLD_CACHE_VAR_NAME
	variable := "user.silabs.slt:clear_download_cache_on_install=true"

	actualValue := parseClearDonwloadCacheVar(variable, configPrefix, configVarName)

	expectedValue := true
	if actualValue != expectedValue {
		t.Errorf("Variable value does not match. Expected: %t / Actual: %t\n", expectedValue, actualValue)
	}
}

func TestInstall_ParseClearDonwloadCacheVar_Fail_VarNoMatch(t *testing.T) {
	configPrefix := CLEAR_DWNLD_CACHE_VAR_PREFIX
	configVarName := CLEAR_DWNLD_CACHE_VAR_NAME
	variable := "user.silabs.slt:clear_download_cache=true" // different var name

	actualValue := parseClearDonwloadCacheVar(variable, configPrefix, configVarName)

	expectedValue := false
	if actualValue != expectedValue {
		t.Errorf("Variable value does not match. Expected: %t / Actual: %t\n", expectedValue, actualValue)
	}
}

func TestInstall_ParseClearDonwloadCacheVar_Fail_MalformedInput(t *testing.T) {
	configPrefix := CLEAR_DWNLD_CACHE_VAR_PREFIX
	configVarName := CLEAR_DWNLD_CACHE_VAR_NAME

	// malformed input
	variables := []string{
		"clear_download_cache=true",                  // no prefix
		"user.silabs.slt:true",                       // no var name
		"user.silabs.slt:clear_download_cache",       // no value
		"user.silabs.slt:clear_download_cache::true", // wrong separator
	}

	expectedValue := false
	for _, variable := range variables {
		actualValue := parseClearDonwloadCacheVar(variable, configPrefix, configVarName)

		if actualValue != expectedValue {
			t.Errorf("Variable value does not match. Expected: %t / Actual: %t\n", expectedValue, actualValue)
		}
	}
}

func TestInstall_IsClearDownloadCache_Fail_ConfigMissingVariable(t *testing.T) {
	// default file global.conf missing variable. see GetGlobalConfContents()
	actualValue := IsClearDownloadCache()

	expectedValue := false
	if expectedValue != actualValue {
		t.Errorf("Expected values to match. Expected: %t / Actual: %t\n", expectedValue, actualValue)
	}

}

func TestInstall_IsClearDownloadCache_Success_ConfigWithVariable(t *testing.T) {
	// track dir with default config files for tests
	originalConfigDir := os.Getenv(ENV_VAR_SLT_CONAN_HOME)

	// Create config file with variable
	tempConfigDir := slttestlib.TempDir(t)
	filename := "global.conf"
	configFileContents := `core.net.http:cacert_path={{os.path.join(conan_home_folder, "cacert.pem")}}
core.download:download_cache={{os.path.join(conan_home_folder, "download_cache")}}
core.download:retry=5
core.download:retry_wait=5
core.download:parallel=6
user.silabs.slt:clear_download_cache_on_install=true`
	CreateConanConfigFile(tempConfigDir, filename, configFileContents, t)
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, tempConfigDir)

	// default file global.conf contains variable.
	actualValue := IsClearDownloadCache()

	expectedValue := true
	if expectedValue != actualValue {
		t.Errorf("Expected values to match. Expected: %t / Actual: %t\n", expectedValue, actualValue)
	}

	os.Setenv(ENV_VAR_SLT_CONAN_HOME, originalConfigDir)
}

// Created by GitHub Copilot
func TestCollectInstalledPackageInfoFromJson_DuplicateHandling(t *testing.T) {
	tests := []struct {
		name             string
		inputJson        string
		expectedCount    int
		expectedPackages []string
		description      string
	}{
		{
			name: "No duplicates - unique packages",
			inputJson: `{
				"graph": {
					"nodes": {
						"0": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0",
							"package_folder": "/path/to/package1",
							"options": {"packageType": "sdk"}
						},
						"1": {
							"ref": "package2/2.0.0@silabs/stable#def456",
							"name": "package2", 
							"version": "2.0.0",
							"package_folder": "/path/to/package2",
							"options": {"packageType": "tools"}
						}
					}
				}
			}`,
			expectedCount:    2,
			expectedPackages: []string{"package1/1.0.0@silabs/stable#abc123", "package2/2.0.0@silabs/stable#def456"},
			description:      "Should process all unique packages without duplicates",
		},
		{
			name: "Duplicate refs - should skip duplicates",
			inputJson: `{
				"graph": {
					"nodes": {
						"0": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0", 
							"package_folder": "/path/to/package1",
							"options": {"packageType": "sdk"}
						},
						"1": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0",
							"package_folder": "/path/to/package1",
							"options": {"packageType": "sdk"}
						},
						"2": {
							"ref": "package2/2.0.0@silabs/stable#def456", 
							"name": "package2",
							"version": "2.0.0",
							"package_folder": "/path/to/package2",
							"options": {"packageType": "tools"}
						}
					}
				}
			}`,
			expectedCount:    2,
			expectedPackages: []string{"package1/1.0.0@silabs/stable#abc123", "package2/2.0.0@silabs/stable#def456"},
			description:      "Should skip duplicate packages with same ref and only keep the first occurrence",
		},
		{
			name: "Multiple duplicates - should skip all duplicates",
			inputJson: `{
				"graph": {
					"nodes": {
						"0": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0",
							"package_folder": "/path/to/package1",
							"options": {"packageType": "sdk"}
						},
						"1": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0", 
							"package_folder": "/path/to/package1",
							"options": {"packageType": "sdk"}
						},
						"2": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0",
							"package_folder": "/path/to/package1", 
							"options": {"packageType": "sdk"}
						},
						"3": {
							"ref": "package2/2.0.0@silabs/stable#def456",
							"name": "package2",
							"version": "2.0.0",
							"package_folder": "/path/to/package2",
							"options": {"packageType": "tools"}
						}
					}
				}
			}`,
			expectedCount:    2,
			expectedPackages: []string{"package1/1.0.0@silabs/stable#abc123", "package2/2.0.0@silabs/stable#def456"},
			description:      "Should skip multiple duplicate packages and keep only unique refs",
		},
		{
			name: "Empty ref - should skip packages with empty ref",
			inputJson: `{
				"graph": {
					"nodes": {
						"0": {
							"ref": "",
							"name": "emptyref",
							"version": "1.0.0",
							"package_folder": "/path/to/emptyref",
							"options": {"packageType": "sdk"}
						},
						"1": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0",
							"package_folder": "/path/to/package1",
							"options": {"packageType": "tools"}
						}
					}
				}
			}`,
			expectedCount:    1,
			expectedPackages: []string{"package1/1.0.0@silabs/stable#abc123"},
			description:      "Should skip packages with empty ref values",
		},
		{
			name: "Mixed scenario - duplicates and empty refs",
			inputJson: `{
				"graph": {
					"nodes": {
						"0": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1",
							"version": "1.0.0",
							"package_folder": "/path/to/package1",
							"options": {"packageType": "sdk"}
						},
						"1": {
							"ref": "",
							"name": "emptyref",
							"version": "1.0.0",
							"package_folder": "/path/to/emptyref",
							"options": {"packageType": "sdk"}
						},
						"2": {
							"ref": "package1/1.0.0@silabs/stable#abc123",
							"name": "package1", 
							"version": "1.0.0",
							"package_folder": "/path/to/package1",
							"options": {"packageType": "sdk"}
						},
						"3": {
							"ref": "package2/2.0.0@silabs/stable#def456",
							"name": "package2",
							"version": "2.0.0",
							"package_folder": "/path/to/package2",
							"options": {"packageType": "tools"}
						}
					}
				}
			}`,
			expectedCount:    2,
			expectedPackages: []string{"package1/1.0.0@silabs/stable#abc123", "package2/2.0.0@silabs/stable#def456"},
			description:      "Should handle mixed scenario with duplicates and empty refs correctly",
		},
	}
	remotesStr := `{"remotes":[{"name":"stable","url":"https://silabs.net/gsdk-conan-production","verify_ssl":true}]}`

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := collectInstalledPackageInfoFromJson(tt.inputJson, remotesStr)

			// Verify the result is not nil
			if result == nil {
				t.Fatalf("Expected result to be non-nil, got nil")
			}

			// Verify the count of packages
			if len(*result) != tt.expectedCount {
				t.Errorf("Expected %d packages, got %d packages", tt.expectedCount, len(*result))
			}

			// Verify specific packages are present and no duplicates exist
			refMap := make(map[string]bool)
			for _, pkg := range *result {
				if refMap[pkg.Ref] {
					t.Errorf("Found duplicate ref in result: %s", pkg.Ref)
				}
				refMap[pkg.Ref] = true
			}

			// Verify expected packages are present
			for _, expectedRef := range tt.expectedPackages {
				found := false
				for _, pkg := range *result {
					if pkg.Ref == expectedRef {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected package ref %s not found in result", expectedRef)
				}
			}

			t.Logf("Test passed: %s - Found %d unique packages", tt.description, len(*result))
		})
	}
}

// ================= readPackageIdsFromFile() ===============

/*
Unit Test: validate readPackageIdsFromFile() returns package IDs from a single-line file
*/
func TestInstall_readPackageIdsFromFile_Success_SingleLine(t *testing.T) {
	idFilePath := filepath.Join(slttestlib.TempDir(t), "ids.txt")
	expected := "pkgA/1.0@silabs;pkgB/2.0@silabs"
	if err := os.WriteFile(idFilePath, []byte(expected), 0644); err != nil {
		t.Fatalf("Failed to write test id-file: %v", err)
	}

	actual, err := readPackageIdsFromFile(idFilePath)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if actual != expected {
		t.Errorf("Expected id string to match.\nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}
}

/*
Unit Test: validate readPackageIdsFromFile() joins trimmed non-empty lines with semicolons
*/
func TestInstall_readPackageIdsFromFile_Success_MultilineWithExtraDelimiters(t *testing.T) {
	idFilePath := filepath.Join(slttestlib.TempDir(t), "ids.txt")
	content := `pkgA/1.0@silabs;
	pkgB/2.0@silabs; ;

pkgC/3.0@silabs;	
;
`
	expected := "pkgA/1.0@silabs;pkgB/2.0@silabs; ;pkgC/3.0@silabs;;"
	if err := os.WriteFile(idFilePath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to write test id-file: %v", err)
	}

	actual, err := readPackageIdsFromFile(idFilePath)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if actual != expected {
		t.Errorf("Expected id string to match.\nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}
}

/*
Unit Test: validate readPackageIdsFromFile() returns error when file does not exist
*/
func TestInstall_readPackageIdsFromFile_Error_FileNotFound(t *testing.T) {
	idFilePath := filepath.Join(slttestlib.TempDir(t), "missing_ids.txt")

	_, err := readPackageIdsFromFile(idFilePath)
	if err == nil {
		t.Error("Expected error when id-file does not exist, but got nil")
	}
}

/*
Unit Test: validate readPackageIdsFromFile() returns error when file lacks group/others read permission
*/
func TestInstall_readPackageIdsFromFile_Error_MissingGroupOthersReadPerm(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix group/others read permission bits are not enforced on Windows")
	}

	idFilePath := filepath.Join(slttestlib.TempDir(t), "ids.txt")
	if err := os.WriteFile(idFilePath, []byte("pkgA/1.0@silabs"), 0644); err != nil {
		t.Fatalf("Failed to write test id-file: %v", err)
	}
	if err := os.Chmod(idFilePath, 0600); err != nil {
		t.Fatalf("Failed to chmod test id-file: %v", err)
	}

	_, err := readPackageIdsFromFile(idFilePath)
	if err == nil {
		t.Error("Expected error when id-file lacks group/others read permission, but got nil")
	}
	if !strings.Contains(err.Error(), "read permission for group and others") {
		t.Errorf("Expected permission error message, got: '%s'", err.Error())
	}
}

// ================= writeInstallJsonOutputToFile() ===============

/*
Unit Test: validate writeInstallJsonOutputToFile() writes JSON to a new file
*/
func TestInstall_writeInstallJsonOutputToFile_Success_NewFile(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	outputFilePath := filepath.Join(tempDir, "out.json")
	jsonOutput := Get_ConanEngineInstallResultsJson_Success_ThreePackages()

	err := writeInstallJsonOutputToFile(outputFilePath, jsonOutput)
	if err != nil {
		t.Fatalf("Expected no error writing JSON output to file, got: %v", err)
	}

	fileContents, readErr := os.ReadFile(outputFilePath)
	if readErr != nil {
		t.Fatalf("Expected output file to exist, got error: %v", readErr)
	}
	if string(fileContents) != jsonOutput {
		t.Errorf("Expected file contents to match JSON output.\nExpected: %s\nActual: %s\n",
			jsonOutput, string(fileContents))
	}
}

/*
Unit Test: validate writeInstallJsonOutputToFile() creates missing parent directories
*/
func TestInstall_writeInstallJsonOutputToFile_Success_CreatesParentDirs(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	outputFilePath := filepath.Join(tempDir, "a", "b", "c", "out.json")
	jsonOutput := Get_ConanEngineInstallResultsJson_Success_ThreePackages()

	err := writeInstallJsonOutputToFile(outputFilePath, jsonOutput)
	if err != nil {
		t.Fatalf("Expected no error writing JSON output to nested path, got: %v", err)
	}

	fileContents, readErr := os.ReadFile(outputFilePath)
	if readErr != nil {
		t.Fatalf("Expected output file to exist in nested path, got error: %v", readErr)
	}
	if string(fileContents) != jsonOutput {
		t.Errorf("Expected file contents to match JSON output.\nExpected: %s\nActual: %s\n",
			jsonOutput, string(fileContents))
	}
}

/*
Unit Test: validate writeInstallJsonOutputToFile() overwrites an existing file
*/
func TestInstall_writeInstallJsonOutputToFile_Success_OverwritesExistingFile(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	outputFilePath := filepath.Join(tempDir, "out.json")
	originalContents := "original contents"
	if err := os.WriteFile(outputFilePath, []byte(originalContents), 0644); err != nil {
		t.Fatalf("Failed to write original file contents: %v", err)
	}

	jsonOutput := Get_ConanEngineInstallResultsJson_Success_ThreePackages()
	err := writeInstallJsonOutputToFile(outputFilePath, jsonOutput)
	if err != nil {
		t.Fatalf("Expected no error overwriting JSON output file, got: %v", err)
	}

	fileContents, readErr := os.ReadFile(outputFilePath)
	if readErr != nil {
		t.Fatalf("Expected output file to exist, got error: %v", readErr)
	}
	if string(fileContents) != jsonOutput {
		t.Errorf("Expected file contents to be replaced.\nExpected: %s\nActual: %s\n",
			jsonOutput, string(fileContents))
	}
}

/*
Unit Test: validate writeInstallJsonOutputToFile() returns error when failure to create
non-existent parent directory in path occurs
*/
func TestInstall_writeInstallJsonOutputToFile_Error_CreateDirectoryFailure(t *testing.T) {

	tempDir := slttestlib.TempDir(t)
	nonExistentDir := filepath.Join(tempDir, "nonexistent")
	outputFilePath := filepath.Join(nonExistentDir, "out.json")

	// temporarily replace os.MkdirAll() function pointer with func that returns error
	errMsg := "Failed to create directory"
	originalFunc := writeInstallJsonOutputOsMkdirAllFunc
	defer func() { writeInstallJsonOutputOsMkdirAllFunc = originalFunc }()
	writeInstallJsonOutputOsMkdirAllFunc = func(string, os.FileMode) error { return errors.New(errMsg) }

	err := writeInstallJsonOutputToFile(outputFilePath, `{}`)
	if err == nil {
		t.Error("Expected error when writing to read-only directory, but got nil")
	}

	if err != nil && !strings.Contains(err.Error(), "error occurred creating parent directories for output file") {
		t.Errorf("Expected wrapped write error message, got: '%s'", err.Error())
	}
}

/*
Unit Test: validate writeInstallJsonOutputToFile() returns error when failure to create
output file
*/
func TestInstall_writeInstallJsonOutputToFile_Error_WriteFailure(t *testing.T) {

	tempDir := slttestlib.TempDir(t)
	readOnlyDir := filepath.Join(tempDir, "readonly")
	outputFilePath := filepath.Join(readOnlyDir, "out.json")

	// temporarily replace os.WriteFile() function pointer with func that returns error
	errMsg := "Failed to create output file"
	originalFunc := writeInstallJsonOutputOsWriteFileFunc
	defer func() { writeInstallJsonOutputOsWriteFileFunc = originalFunc }()
	writeInstallJsonOutputOsWriteFileFunc = func(string, []byte, os.FileMode) error { return errors.New(errMsg) }

	err := writeInstallJsonOutputToFile(outputFilePath, `{}`)
	if err == nil {
		t.Error("Expected error when writing to read-only directory, but got nil")
	}

	if err != nil && !strings.Contains(err.Error(), "error occurred writing JSON output to file") {
		t.Errorf("Expected wrapped write error message, got: '%s'", err.Error())
	}
}

// ================= handleSuccessStatus() output-file ===============

/*
Unit Test: validate handleSuccessStatus() writes JSON to --output-file when set
*/
func TestInstall_handleSuccessStatus_Success_OutputFile(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	outputFilePath := filepath.Join(tempDir, "install_output.json")
	cmdStdoutStderr := Get_ConanInstallStatus_Success_ThreePackages() + Get_ConanInstallResultsJson_Success_ThreePackages()
	testValues := CreateDefaultInstallTestValues()
	TestInstall_SuccessOutput = "capture success output"

	handleSuccessStatus(&installParams{
		outputFile: outputFilePath,
	}, cmdStdoutStderr, "", testValues)

	if len(testValues.ErrorOutput) > 0 {
		t.Errorf("Expected no error output when writing to output file, got: '%s'", testValues.ErrorOutput)
	}
	if !strings.EqualFold(testValues.SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected SuccessOutput to match install JSON.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), testValues.SuccessOutput)
	}

	fileContents, readErr := os.ReadFile(outputFilePath)
	if readErr != nil {
		t.Fatalf("Expected output file to exist, got error: %v", readErr)
	}
	if !strings.EqualFold(string(fileContents), testValues.SuccessOutput) {
		t.Errorf("Expected output file contents to match SuccessOutput.\nExpected: %s\nActual: %s\n",
			testValues.SuccessOutput, string(fileContents))
	}
	if !strings.EqualFold(TestInstall_SuccessOutput, testValues.SuccessOutput) {
		t.Errorf("Expected TestInstall_SuccessOutput to match SuccessOutput.\nExpected: %s\nActual: %s\n",
			testValues.SuccessOutput, TestInstall_SuccessOutput)
	}
}

/*
Unit Test: validate handleSuccessStatus() writes JSON to stdout when --output-file is empty
*/
func TestInstall_handleSuccessStatus_Success_StdoutFallback(t *testing.T) {
	cmdStdoutStderr := Get_ConanInstallStatus_Success_ThreePackages() + Get_ConanInstallResultsJson_Success_ThreePackages()
	testValues := CreateDefaultInstallTestValues()

	handleSuccessStatus(&installParams{}, cmdStdoutStderr, "", testValues)

	if len(testValues.ErrorOutput) > 0 {
		t.Errorf("Expected no error output for stdout fallback, got: '%s'", testValues.ErrorOutput)
	}
	if !strings.EqualFold(testValues.SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected SuccessOutput to match install JSON.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), testValues.SuccessOutput)
	}
}

/*
Unit Test: validate handleSuccessStatus() reports error when --output-file cannot be written
*/
func TestInstall_handleSuccessStatus_Error_OutputFileWriteFailure(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	outputFilePath := filepath.Join(tempDir, "out.json")

	// temporarily replace os.WriteFile() function pointer with func that returns error
	errMsg := "Failed to write output file"
	originalFunc := writeInstallJsonOutputOsWriteFileFunc
	defer func() { writeInstallJsonOutputOsWriteFileFunc = originalFunc }()
	writeInstallJsonOutputOsWriteFileFunc = func(string, []byte, os.FileMode) error { return errors.New(errMsg) }

	cmdStdoutStderr := Get_ConanInstallStatus_Success_ThreePackages() + Get_ConanInstallResultsJson_Success_ThreePackages()
	testValues := CreateDefaultInstallTestValues()

	handleSuccessStatus(&installParams{
		outputFile: outputFilePath,
	}, cmdStdoutStderr, "", testValues)

	if len(testValues.ErrorOutput) == 0 {
		t.Error("Expected error output when output file cannot be written, but ErrorOutput was empty")
	}

	if !strings.Contains(testValues.ErrorOutput, "error occurred writing JSON output to file") {
		t.Errorf("Expected wrapped write error message, got: '%s'", testValues.ErrorOutput)
	}

	if !strings.EqualFold(testValues.SuccessOutput, Get_ConanEngineInstallResultsJson_Success_ThreePackages()) {
		t.Errorf("Expected SuccessOutput to still be set on write failure.\nExpected: %s\nActual: %s\n",
			Get_ConanEngineInstallResultsJson_Success_ThreePackages(), testValues.SuccessOutput)
	}
}

// ================= prepareForInstall() id-file ===============

/*
Unit Test: validate prepareForInstall() reads package IDs from --id-file and populates allIdsRefs
*/
func TestInstall_PrepareForInstall_Success_IdFile(t *testing.T) {
	testValues := CreateDefaultInstallTestValues()
	idFilePath := filepath.Join(slttestlib.TempDir(t), "ids.txt")
	expectedIds := "gcc-arm-none-eabi/12.2.rel1@silabs/latest;gecko-sdk/4.5.0-0.dev@silabs"
	if err := os.WriteFile(idFilePath, []byte(expectedIds), 0644); err != nil {
		t.Fatalf("Failed to write test id-file: %v", err)
	}

	params := &installParams{
		idFile: idFilePath,
	}

	allIdsRefs, _, err := prepareForInstall([]string{}, params, testValues)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if testValues.IdFileIds != expectedIds {
		t.Errorf("Expected IdFileIds to match file contents.\nExpected: '%s'\nActual: '%s'\n",
			expectedIds, testValues.IdFileIds)
	}
	if len(allIdsRefs) != 2 {
		t.Fatalf("Expected 2 package refs from id-file, got: %d", len(allIdsRefs))
	}
}

/*
Unit Test: validate prepareForInstall() returns error when id, ref and id-file are all empty
*/
func TestInstall_PrepareForInstall_Error_AllIdInputsEmpty(t *testing.T) {
	testValues := CreateDefaultInstallTestValues()
	params := &installParams{}

	_, _, err := prepareForInstall([]string{}, params, testValues)
	if err == nil {
		t.Fatal("Expected error when id, ref and id-file are all empty")
	}
	if testValues.ErrorOutput != ERR_MSG_INSTALL_ID_REF_MISSING {
		t.Errorf("Expected error output to match.\nExpected: '%s'\nActual: '%s'\n",
			ERR_MSG_INSTALL_ID_REF_MISSING, testValues.ErrorOutput)
	}
}

/*
Unit Test: validate prepareForInstall() propagates errors from readPackageIdsFromFile()
*/
func TestInstall_PrepareForInstall_Error_IdFileReadFailure(t *testing.T) {
	testValues := CreateDefaultInstallTestValues()
	params := &installParams{
		idFile: filepath.Join(slttestlib.TempDir(t), "missing_ids.txt"),
	}

	_, _, err := prepareForInstall([]string{}, params, testValues)
	if err == nil {
		t.Fatal("Expected error when id-file cannot be read")
	}
	if len(testValues.ErrorOutput) == 0 {
		t.Error("Expected testValues.ErrorOutput to be set when id-file read fails")
	}
}

func TestInstall_PrepareForInstall_UpdateNotSet_CheckUpdatesFromRefs(t *testing.T) {
	testValues := CreateDefaultInstallTestValues()

	params := &installParams{
		refs:        "micriumos/6.1.0@silabs#887018bb8c98a4ade98a3af318c59dab",
		isUpdateSet: false,
	}

	allIdsRefs, _, err := prepareForInstall([]string{}, params, testValues)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if len(allIdsRefs) != 1 {
		t.Fatalf("Expected 1 ref, got: %d", len(allIdsRefs))
	}
	if params.isCheckUpdates {
		t.Errorf("Expected isCheckUpdates to be false for a full ref, got true")
	}

	params2 := &installParams{
		ids:         "micriumos",
		isUpdateSet: false,
	}

	_, _, err2 := prepareForInstall([]string{}, params2, testValues)
	if err2 != nil {
		t.Fatalf("Expected no error, got: %v", err2)
	}
	if !params2.isCheckUpdates {
		t.Errorf("Expected isCheckUpdates to be true for a partial ref, got false")
	}
}

func TestInstall_PrepareForInstall_UpdateExplicitlySet(t *testing.T) {
	testValues := CreateDefaultInstallTestValues()

	params := &installParams{
		ids:              "micriumos",
		isUpdateSet:      true,
		isUpdate:         true,
		isCheckUpdates:   false,
		useReleaseStream: "",
	}

	_, _, err := prepareForInstall([]string{}, params, testValues)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if params.isCheckUpdates {
		t.Errorf("Expected isCheckUpdates to remain false when update flag is explicitly set, got true")
	}
}

// applyForce (slt_core/commands/install.go) is covered by TestApplyForce in
// slt_core/commands/install_test.go. That code lives in package commands with
// unexported applyForce and enginesRefMap, which this module does not import, so the
// tests cannot be placed in this file without exporting those symbols and adding a
// slt_core dependency here.

// ===================== convertCompilerSettingsToConanCommandArguments() =====================

/*
Test Case: verify that passing a nil cmdArgs pointer triggers the guard clause and returns
without panicking.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_NilCmdArgs(t *testing.T) {
	// 1. setup input variables; cmdArgs intentionally nil
	var cmdArgs *[]string = nil
	compilerSettings := []string{"build_type=Release"}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior; should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Expected no panic with nil cmdArgs, but got: %v\n", r)
		}
	}()
	convertCompilerSettingsToConanCommandArguments(cmdArgs, compilerSettings, compilerSettingsMapping)
}

/*
Test Case: verify that passing an empty compilerSettings string triggers the guard clause and
leaves cmdArgs unchanged.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_EmptyCompilerSettings(t *testing.T) {
	// 1. setup input variables; compilerSettings empty
	cmdArgs := []string{}
	compilerSettings := []string{}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify cmdArgs remains empty
	assert.Equal(t, []string{}, cmdArgs)
}

/*
Test Case: verify that passing a nil compilerSettingsMapping triggers the guard clause and leaves
cmdArgs unchanged even when compilerSettings is non-empty.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_NilMapping(t *testing.T) {
	// 1. setup input variables; mapping intentionally nil
	cmdArgs := []string{}
	compilerSettings := []string{"build_type=Release"}
	var compilerSettingsMapping map[string]string = nil

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify cmdArgs remains empty (guard clause exits before parsing)
	assert.Equal(t, []string{}, cmdArgs)
}

/*
Test Case: verify that a single compiler setting is appended verbatim when the mapping is empty
(key passes through unchanged).
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_SingleSetting_EmptyMapping(t *testing.T) {
	// 1. setup input variables
	cmdArgs := []string{}
	compilerSettings := []string{"build_type=Release"}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify cmdArgs contains the unchanged setting
	expected := []string{"-s", "build_type=Release"}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that a key found in the mapping is replaced by the corresponding conan command
argument key while the value is preserved.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_SingleSetting_MappedKey(t *testing.T) {
	// 1. setup input variables; mapping translates "compiler" -> "compiler.name"
	cmdArgs := []string{}
	compilerSettings := []string{"compiler=gcc"}
	compilerSettingsMapping := map[string]string{
		"compiler": "compiler.name",
	}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify cmdArgs uses mapped conan key
	expected := []string{"-s", "compiler.name=gcc"}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that multiple settings delimited by '|' are all appended in order, with mapped
keys substituted and unmapped keys passed through unchanged.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_MultipleSettings_MixedMapping(t *testing.T) {
	// 1. setup input variables; only "compiler" is mapped
	cmdArgs := []string{}
	compilerSettings := []string{"compiler=gcc", "build.type=Debug", "arch=x86_64"}
	compilerSettingsMapping := map[string]string{
		"compiler":   "compiler.name",
		"build.type": "build_type",
	}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify cmdArgs contains all settings in original order with key mapping applied
	expected := []string{
		"-s", "compiler.name=gcc",
		"-s", "build_type=Debug",
		"-s", "arch=x86_64",
	}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that leading/trailing whitespace around segments, keys, and values is trimmed
before being appended to cmdArgs.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_WhitespaceTrimmed(t *testing.T) {
	// 1. setup input variables; settings include surrounding whitespace
	cmdArgs := []string{}
	compilerSettings := []string{"  compiler  =  gcc  ", "  build_type = Debug  "}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify whitespace is stripped from key and value
	expected := []string{
		"-s", "compiler=gcc",
		"-s", "build_type=Debug",
	}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that new compiler-setting tokens are appended after any pre-existing tokens in
the cmdArgs slice (existing content is preserved).
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_AppendsToExistingCmdArgs(t *testing.T) {
	// 1. setup input variables; cmdArgs seeded with prior conan tokens
	cmdArgs := []string{"install", "/path/to/conanfile.py", "-f", "json"}
	compilerSettings := []string{"build_type=Release"}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify pre-existing tokens are preserved and new tokens are appended
	expected := []string{
		"install", "/path/to/conanfile.py", "-f", "json",
		"-s", "build_type=Release",
	}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that a malformed segment without an '=' delimiter is skipped while subsequent
valid segments are still appended.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_MalformedSetting_NoEqualsSign(t *testing.T) {
	// 1. setup input variables; first segment lacks '='
	cmdArgs := []string{}
	compilerSettings := []string{"compiler", "build_type=Debug"}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify malformed segment is skipped, valid segment appended
	expected := []string{"-s", "build_type=Debug"}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that a segment with an empty key (e.g. "=value") is skipped while other valid
segments are still appended.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_EmptyKey(t *testing.T) {
	// 1. setup input variables; first segment has empty key
	cmdArgs := []string{}
	compilerSettings := []string{"=Release", "build_type=Debug"}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify empty-key segment is skipped, valid segment appended
	expected := []string{"-s", "build_type=Debug"}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that a segment with an empty value (e.g. "key=") is skipped while other valid
segments are still appended.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_EmptyValue(t *testing.T) {
	// 1. setup input variables; first segment has empty value
	cmdArgs := []string{}
	compilerSettings := []string{"compiler=", "build_type=Debug"}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify empty-value segment is skipped, valid segment appended
	expected := []string{"-s", "build_type=Debug"}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that empty segments produced by leading, trailing, or consecutive '|'
delimiters are silently skipped without affecting valid segments.
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_EmptySegments(t *testing.T) {
	// 1. setup input variables; surrounding and consecutive '|' delimiters
	cmdArgs := []string{}
	compilerSettings := []string{"", "", "compiler=gcc", "", ""}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify only the valid segment is appended
	expected := []string{"-s", "compiler=gcc"}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test Case: verify that a value containing additional '=' characters is preserved intact (only the
first '=' is treated as the key/value delimiter via strings.Cut).
*/
func TestInstall_convertCompilerSettingsToConanCommandArguments_ValueContainsEquals(t *testing.T) {
	// 1. setup input variables; value contains an embedded '='
	cmdArgs := []string{}
	compilerSettings := []string{"flags=-DFOO=1"}
	compilerSettingsMapping := map[string]string{}

	// 2. execute method to confirm behavior
	convertCompilerSettingsToConanCommandArguments(&cmdArgs, compilerSettings, compilerSettingsMapping)

	// 3. verify only the first '=' splits key/value; the rest is part of value
	expected := []string{"-s", "flags=-DFOO=1"}
	assert.Equal(t, expected, cmdArgs)
}

/*
Test TearDown: release resources for tests
*/
func TestInstall_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// ================ HELPER METHODS ================

/*
Helper method for testing InstallProgressStdoutListener()
*/
func InstallProgressStdoutListener_Tester(t *testing.T, statusOutputFromInstall string,
	expectedFinalOutputMsg string, progressOutputFromInstall string) {
	// Sample progress output from successful installation of 3 packages
	//statusOutputFromInstall := Get_ConanInstallStatus_Success_ThreePackages()

	// Scanner to parse progress output line by line
	outputScanner := bufio.NewScanner(strings.NewReader(statusOutputFromInstall))

	// Add one writer to list of writers capture progesss output
	// this writer may be accompanied by
	TestInstall_ProgressStdout_Logger.Reset()
	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, &TestInstall_ProgressStdout_Logger)

	//expectedFinalOutputMsg := "Install finished successfully"

	// variables for looping over progress output
	sleepTime, _ := time.ParseDuration("3ms")
	doneStatus := false
	line := ""

	//loop over output line by line and execute method to test behavior
	for outputScanner.Scan() {
		line = strings.TrimSpace(outputScanner.Text())
		time.Sleep(sleepTime)
		doneStatus = InstallProgressStderrListener(line)
		if doneStatus {
			break
		}
	}

	// Confirm correct output when doneStatus is true
	if doneStatus && !strings.EqualFold(line, expectedFinalOutputMsg) {
		t.Errorf("Expected doneStatus==true when output msg matched.\nExpected Output: %s\nActual Output: %s\n",
			expectedFinalOutputMsg, line)
	}

	//Confirm Progress output
	if TestInstall_ProgressStdout_Logger.Len() == 0 {
		t.Error("Expected Stdout have output, but length was zero.")
	}

	if !strings.EqualFold(progressOutputFromInstall, TestInstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\n=== Expected Progress ==\n'%s'\n=== Actual Progress ===\n'%s'\n",
			progressOutputFromInstall, TestInstall_ProgressStdout_Logger.String())
	}

	// Reset Global vars
	Reset_Install_GlobalVars()
}

/*
Helper method to setup env to tests ExecuteInstallCmd()
and RootSystemLevelTester()
*/

func Setup_Install_Executor(ids string, refs string, isShowProgress bool,
	stdoutSimulatedOutput string, stderrSimulatedOutput string, conanSimulatedErrorMsg string,
	timeBetweenSimulatedStdxxxOutput string) {
	// Progress: trackers to capture cmd progress. Note: when isShowProgress==false,
	// add listeners to confirm no progress is reported
	TestInstall_ProgressStdout_Logger.Reset()
	TestInstall_ProgressStderr_Logger.Reset()

	InstallProgressStdoutWriters = []io.Writer{}
	InstallProgressStderrWriters = []io.Writer{}
	InstallProgressStdoutWriters = append(InstallProgressStdoutWriters, &TestInstall_ProgressStdout_Logger)
	InstallProgressStderrWriters = append(InstallProgressStderrWriters, &TestInstall_ProgressStderr_Logger)

	// Executor: Create text executor for simulating execution of {conan.exe install} command
	testExecutor := TestExecConanCmd{Executor: ExecConanCmd{}}

	// Args: set up input arguments for cmd
	args := []string{"install"}
	if len(ids) > 0 {
		args = append(args, "--id", ids)
	}
	if len(refs) > 0 {
		args = append(args, "--ref", refs)
	}
	if isShowProgress {
		args = append(args, "--show-progress")
	}
	testExecutor.SetArgs(&args)

	// Progress: add listeners that capture cmd progress
	//testExecutor.SetStderrListener(InstallProgressStdoutListener)
	//testExecutor.SetStdoutListener(InstallProgressStdoutListener)

	// Output: configure output processed by executor during
	// simulation of {conan.exe install} execution. NOTE: status/progress
	// output from {conan.exe} is sent to STDERR by go and actual results/output
	// from {conan.exe} is sent to STDOUT by go
	testExecutor.SetStdoutSource(stdoutSimulatedOutput)
	testExecutor.SetStderrSource(stderrSimulatedOutput)

	// Error: configure simulate error while executing {conan.exe}
	testExecutor.SetErrorMessage(conanSimulatedErrorMsg)

	// Output: when simulating output from {conan.exe}, provide time delay
	// between each line of output to simulate real-world processing of
	// stdout/stderr output
	testExecutor.SetStdxxxSleepRate(timeBetweenSimulatedStdxxxOutput)

	// Executor: add executor to array of test executors for createConanExec()
	// and ExecuteConanCmdWithProgress() in root.go to use
	TestConanCmdExecutors = append(TestConanCmdExecutors, &testExecutor)

}

/*
Reset global variables used by tests. Should
be called at the end of test that uses one or more
of these variables
*/
func Reset_Install_GlobalVars() {
	installShowProgress = false
	installUpdate = false
	installId = ""
	installIdFile = ""
	installOutputFile = ""
	installRemotes = ""

	TestInstall_ProgressStdout_Logger.Reset()
	TestInstall_ProgressStderr_Logger.Reset()
	TestInstall_ErrorOutput = ""
	TestInstall_SuccessOutput = ""
	TestInstall_InvalidJsonErr = ""
	TestInstall_ConanCmd = ""
	TestInstall_TempRemoteNamesArr = []string{}

	InstallProgressInstallError = false
	InstallProgressInstallActive = false

	//clear out previous install statuses
	InstallProgressComputingActive = false
	InstallProgressComputingPkgs = []string{}

	InstallProgressStdoutWriters = []io.Writer{}
	InstallProgressStderrWriters = []io.Writer{}

	TestCommon_HandleCmdErr = ""
	TestCommon_CreateRecipe_ErrorOutput = ""
	TestCommon_CreateRecipe_Contents = ""

}

func Get_ConanInstallStatus_Success_ThreePackages() string {
	return `======== Input profiles ========
	======== Computing dependency graph ========
Graph root
sltConanRecipe1110789978.py: C:\Users\username\.silabs\slt\installs\conan\temp\sltConanRecipe1110789978.py
Requirements
gcc-arm-none-eabi/12.2.rel1@silabs/latest#2c8aa217fff59d2ceffe7a64c76f62ef - Download (stable)
gecko-sdk/4.5.0-0.dev@silabs#819bb0eab0d8d6503905b312faebb5a5 - Download (development)
suds-cli/1.12.0@silabs/stable#f7afeafd2d0bb488ae50af298c332bc7 - Download (stable)
Build requirements
gcc-arm-none-eabi/12.2.rel1@silabs/latest#2c8aa217fff59d2ceffe7a64c76f62ef - Downloaded (stable)
Python requires
silabs_package_assistant/1.4.1@silabs#a3dbda401281efc2e4dd9bff0ea7dcd4 - Downloaded (stable)
Resolved version ranges
gecko-sdk/[>=4.5.0 <4.6.0,include_prerelease]@silabs: gecko-sdk/4.5.0-0.dev@silabs
	======== Computing necessary packages ========
	Requirements
gcc-arm-none-eabi/12.2.rel1@silabs/latest#2c8aa217fff59d2ceffe7a64c76f62ef:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715#063b80afe87c0b44e3d39e10fd837c0e - Download (stable)
gecko-sdk/4.5.0-0.dev@silabs#819bb0eab0d8d6503905b312faebb5a5:da39a3ee5e6b4b0d3255bfef95601890afd80709 - Download (development)
suds-cli/1.12.0@silabs/stable#f7afeafd2d0bb488ae50af298c332bc7:d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a#a831af119026dc88ae63c37cf06d16b9 - Download (stable)
	======== Installing packages ========
	-------- Downloading 3 packages --------
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'stable'
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloading 342.3MB conan_package.tgz
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Decompressing 342.3MB conan_package.tgz
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
	gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloaded package revision 063b80afe87c0b44e3d39e10fd837c0e
	gecko-sdk/4.5.0-0.dev@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'development'
	gecko-sdk/4.5.0-0.dev@silabs: Downloading 623.4MB conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Decompressing 623.4MB conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Package installed da39a3ee5e6b4b0d3255bfef95601890afd80709
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded package revision 8d6ea146d04310f94a19ac3ab1d87742
	suds-cli/1.12.0@silabs/stable: Retrieving package d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a from remote 'stable'
	suds-cli/1.12.0@silabs/stable: Downloading 95.5MB conan_package.tgz
	suds-cli/1.12.0@silabs/stable: Decompressing 95.5MB conan_package.tgz
	suds-cli/1.12.0@silabs/stable: Package installed d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a
	suds-cli/1.12.0@silabs/stable: Downloaded package revision 897c5a18d06d194f0488b7274c067db5
	
	======== Finalizing install (deploy, generators) ========
	Install finished successfully`
}

func Get_ConanInstallProgress_Success_ThreePackages(includeProgressDone bool, isInitialize bool) string {
	progressOutput := ""
	if includeProgressDone {
		progressOutput = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(`{PREFIX}{SECURITY_CHECK}
{PREFIX}Validate Package Versions
{PREFIX}Input profiles
{PREFIX}Computing dependency graph
{PREFIX}Computing necessary packages
{PREFIX}Installing 3 package(s)
{PREFIX}Installing packages
{PREFIX}Downloading 3 packages
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'stable'
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloading 342.3MB conan_package.tgz
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Decompressing 342.3MB conan_package.tgz
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
{PREFIX}{STATUS}{SUCCESS}gcc-arm-none-eabi/12.2.rel1
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloaded package revision 063b80afe87c0b44e3d39e10fd837c0e
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'development'
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Downloading 623.4MB conan_package.tgz
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Decompressing 623.4MB conan_package.tgz
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Package installed da39a3ee5e6b4b0d3255bfef95601890afd80709
{PREFIX}{STATUS}{SUCCESS}gecko-sdk/4.5.0-0.dev
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Downloaded package revision 8d6ea146d04310f94a19ac3ab1d87742
{PREFIX}suds-cli/1.12.0@silabs/stable: Retrieving package d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a from remote 'stable'
{PREFIX}suds-cli/1.12.0@silabs/stable: Downloading 95.5MB conan_package.tgz
{PREFIX}suds-cli/1.12.0@silabs/stable: Decompressing 95.5MB conan_package.tgz
{PREFIX}suds-cli/1.12.0@silabs/stable: Package installed d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a
{PREFIX}{STATUS}{SUCCESS}suds-cli/1.12.0
{PREFIX}suds-cli/1.12.0@silabs/stable: Downloaded package revision 897c5a18d06d194f0488b7274c067db5
{PREFIX}Finalizing install (deploy, generators)
{PREFIX}Install finished successfully
{PREFIX}DONE
`, "{PREFIX}", PROGRESS_PREFIX), "{STATUS}", PROGRESS_STATUS), "{SUCCESS}", PROGRESS_SUCCESS), "{SECURITY_CHECK}", PROGRESS_SECURITY_CHECK)
	} else {

		// do not include Progress::DONE at end of output status
		progressOutput = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(`{PREFIX}{SECURITY_CHECK}
{PREFIX}Validate Package Versions
{PREFIX}Input profiles
{PREFIX}Computing dependency graph
{PREFIX}Computing necessary packages
{PREFIX}Installing 3 package(s)
{PREFIX}Installing packages
{PREFIX}Downloading 3 packages
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'stable'
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloading 342.3MB conan_package.tgz
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Decompressing 342.3MB conan_package.tgz
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
{PREFIX}{STATUS}{SUCCESS}gcc-arm-none-eabi/12.2.rel1
{PREFIX}gcc-arm-none-eabi/12.2.rel1@silabs/latest: Downloaded package revision 063b80afe87c0b44e3d39e10fd837c0e
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'development'
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Downloading 623.4MB conan_package.tgz
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Decompressing 623.4MB conan_package.tgz
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Package installed da39a3ee5e6b4b0d3255bfef95601890afd80709
{PREFIX}{STATUS}{SUCCESS}gecko-sdk/4.5.0-0.dev
{PREFIX}gecko-sdk/4.5.0-0.dev@silabs: Downloaded package revision 8d6ea146d04310f94a19ac3ab1d87742
{PREFIX}suds-cli/1.12.0@silabs/stable: Retrieving package d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a from remote 'stable'
{PREFIX}suds-cli/1.12.0@silabs/stable: Downloading 95.5MB conan_package.tgz
{PREFIX}suds-cli/1.12.0@silabs/stable: Decompressing 95.5MB conan_package.tgz
{PREFIX}suds-cli/1.12.0@silabs/stable: Package installed d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a
{PREFIX}{STATUS}{SUCCESS}suds-cli/1.12.0
{PREFIX}suds-cli/1.12.0@silabs/stable: Downloaded package revision 897c5a18d06d194f0488b7274c067db5
{PREFIX}Finalizing install (deploy, generators)
{PREFIX}Install finished successfully
`, "{PREFIX}", PROGRESS_PREFIX), "{STATUS}", PROGRESS_STATUS), "{SUCCESS}", PROGRESS_SUCCESS), "{SECURITY_CHECK}", PROGRESS_SECURITY_CHECK)
	}

	if isInitialize {
		progressOutput = fmt.Sprintf(`%s%s
%s`, PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR, progressOutput)
	}

	return progressOutput

}

func Get_ConanInstallResultsJson_Success_ThreePackages() string {
	return `{
		"graph": {
			"nodes": {
				"0": {
					"ref": "",
					"name": null,
					"version": null,
					"package_folder": null,
					"options": {}
				},
				"1": {
					"ref": "gecko-sdk/4.5.0-0.dev@silabs#09b3ddc1054a2238ee7c2690d805df25",
					"name": "gecko-sdk",
					"version": "4.5.0-0.dev",
					"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\geckof557d1ec3eea1\\p",
					"options": {
						"compatibleVersion": "4.4",
						"subPackage": false,
						"releaseNotes": "https://github.com/SiliconLabs/gecko_sdk/releases",
						"packageType": "sdk"
					},
					"python_requires": {
						"silabs_package_assistant/1.4.1@silabs#a3dbda401281efc2e4dd9bff0ea7dcd4": {
						"remote": null,
						"recipe": "Cache",
						"path": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\silab39c9921f597a6\\e"
						}
					}
				},
				"2": {
					"ref": "suds-cli/1.12.0@silabs/stable#1d325e1f369e1a7182a9d4424f6aba59",
					"name": "suds-cli",
					"version": "1.12.0",
					"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\suds-685f8edd13c62\\p",
					"options": {
						"compatibleVersion": "1.13",
						"subPackage": false,
						"releaseNotes": "",
						"packageType": "tools"
					}
				},
				"3": {
					"ref": "gcc-arm-none-eabi/12.2.rel1@silabs/latest#2c8aa217fff59d2ceffe7a64c76f62ef",
					"name": "gcc-arm-none-eabi",
					"version": "12.2.rel1",
					"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\gccarm61c229d0972eb\\p",
					"options": {
						"compatibleVersion": "1.13",
						"subPackage": false,
						"releaseNotes": "",
						"packageType": "toolchain"
					}
				}
			}
		}
	}`
}

func Get_ConanEngineInstallResultsJson_Success_ThreePackages() string {
	return `[{"id":"gcc-arm-none-eabi","version":"12.2.rel1","path":"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\gccarm61c229d0972eb\\p","ref":"gcc-arm-none-eabi/12.2.rel1@silabs/latest|build_requires#2c8aa217fff59d2ceffe7a64c76f62ef","packageType":"toolchain","remote":""},` +
		`{"id":"gecko-sdk","version":"4.5.0-0.dev","path":"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\geckof557d1ec3eea1\\p","ref":"gecko-sdk/4.5.0-0.dev@silabs#09b3ddc1054a2238ee7c2690d805df25","packageType":"sdk","remote":""},` +
		`{"id":"silabs_package_assistant","version":"1.4.1","path":"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\silab39c9921f597a6\\e","ref":"silabs_package_assistant/1.4.1@silabs|python_requires#a3dbda401281efc2e4dd9bff0ea7dcd4","packageType":"python_requires","remote":""},` +
		`{"id":"suds-cli","version":"1.12.0","path":"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\suds-685f8edd13c62\\p","ref":"suds-cli/1.12.0@silabs/stable#1d325e1f369e1a7182a9d4424f6aba59","packageType":"tools","remote":""}]`
}

func GetInstall_ProgressStatus_RemoteAdd_Success(remoteName string, remoteUrl string) string {
	return strings.ReplaceAll(
		fmt.Sprintf(`{PREFIX}Adding temporary remote to remotes.json. Name='%s' / URL='%s'
{PREFIX}Success. Remote was added. Name=%s / URL=%s`, remoteName, remoteUrl, remoteName, remoteUrl),
		"{PREFIX}", PROGRESS_PREFIX)
}

func GetInstall_ProgressStatus_RemoteAdd_UrlAlreadyExists(remoteAddName string, remoteUrl string, remoteExistingName string) string {
	return strings.ReplaceAll(fmt.Sprintf(`{PREFIX}Adding temporary remote to remotes.json. Name='%s' / URL='%s'
{PREFIX}Warning. Remote URL '%s' already exists for remote '%s' and was not modified. Having different remotes with same URL is not recommended.`,
		remoteAddName, remoteUrl, remoteUrl, remoteExistingName), "{PREFIX}", PROGRESS_PREFIX)
}

func GetInstall_ProgressStatus_RemoteRemove_Success(remoteName string, remoteUrl string) string {
	successMsg := fmt.Sprintf(REMOTE_RM_MSG_SUCCESS_RM_NAME_URL_TMPL, remoteName, remoteUrl)
	return strings.ReplaceAll(fmt.Sprintf(`{PREFIX}Remove temporary remote. Name='%s' / URL='%s'
{PREFIX}%s`,
		remoteName, remoteUrl, successMsg), "{PREFIX}", PROGRESS_PREFIX)
}

/*
Get full output with error messaged from {conan.exe install} for 2 packages:
amazon-corretto/17@silabs/slt-demo
zap/2024.02.29-nightly@silabs/matter-demo
*/
func Get_ConanInstallStatus_Error_TwoPackages() string {
	return `======== Input profiles ========
======== Computing dependency graph ========
======== Computing necessary packages ========
Requirements
	amazon-corretto/17@silabs/slt-demo#a85b6fb5c4db1365af7b9bfd6ff2a19a:522dcea5982a3f8a5b624c16477e47195da2f84f - Missing
	zap/2024.02.29-nightly@silabs/matter-demo#4c9f41097caac83a327bffbc17f6e29e:522dcea5982a3f8a5b624c16477e47195da2f84f - Missing
ERROR: Missing binary: amazon-corretto/17@silabs/slt-demo:522dcea5982a3f8a5b624c16477e47195da2f84f
ERROR: Missing binary: zap/2024.02.29-nightly@silabs/matter-demo:522dcea5982a3f8a5b624c16477e47195da2f84f

amazon-corretto/17@silabs/slt-demo: WARN: Can't find a 'amazon-corretto/17@silabs/slt-demo' package binary '522dcea5982a3f8a5b624c16477e47195da2f84f' for the configuration:
[settings]
arch=x86_64
os=Windows

ERROR: Missing prebuilt package for 'amazon-corretto/17@silabs/slt-demo', 'zap/2024.02.29-nightly@silabs/matter-demo'. You can try:
	- List all available packages using 'conan list amazon-corretto/17@silabs/slt-demo:* -r=remote'
	- Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
	- Try to build locally from sources using the '--build=amazon-corretto/17@silabs/slt-demo --build=zap/2024.02.29-nightly@silabs/matter-demo' argument

More Info at 'https://docs.conan.io/2/knowledge/faq.html#error-missing-prebuilt-package'`
}

/*
Get progress output before error is encountered from {conan.exe install} for 2 packages:
amazon-corretto/17@silabs/slt-demo
zap/2024.02.29-nightly@silabs/matter-demo
*/
func Get_ConanInstallProgress_Error_TwoPackages(includeProgressDone bool, isInitialize bool) string {
	progressOutput := ""
	if includeProgressDone {
		progressOutput = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(`{PREFIX}{SECURITY_CHECK}
{PREFIX}Validate Package Versions
{PREFIX}Input profiles
{PREFIX}Computing dependency graph
{PREFIX}Computing necessary packages
{PREFIX}{STATUS}{FAIL}amazon-corretto/17
{PREFIX}{STATUS}{FAIL}zap/2024.02.29-nightly
{PREFIX}DONE
`, "{PREFIX}", PROGRESS_PREFIX), "{STATUS}", PROGRESS_STATUS), "{FAIL}", PROGRESS_FAIL), "{SECURITY_CHECK}", PROGRESS_SECURITY_CHECK)
	} else {

		// do not include Progress::DONE at end of output status
		return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(`{PREFIX}{SECURITY_CHECK}
{PREFIX}Validate Package Versions
{PREFIX}Input profiles
{PREFIX}Computing dependency graph
{PREFIX}Computing necessary packages
{PREFIX}{STATUS}{FAIL}amazon-corretto/17
{PREFIX}{STATUS}{FAIL}zap/2024.02.29-nightly
`, "{PREFIX}", PROGRESS_PREFIX), "{STATUS}", PROGRESS_STATUS), "{FAIL}", PROGRESS_FAIL), "{SECURITY_CHECK}", PROGRESS_SECURITY_CHECK)
	}

	if isInitialize {
		progressOutput = fmt.Sprintf(`%s%s
%s`, PROGRESS_PREFIX, PROGRESS_INIT_CONAN_HOME_DIR, progressOutput)
	}

	return progressOutput

}

/*
Get Error message from {conan.exe install} for 2 packages:
amazon-corretto/17@silabs/slt-demo
zap/2024.02.29-nightly@silabs/matter-demo
*/
func Get_ConanInstall_ErrorMessage_TwoPackages() string {
	return `ERROR: Missing binary: amazon-corretto/17@silabs/slt-demo:522dcea5982a3f8a5b624c16477e47195da2f84f
ERROR: Missing binary: zap/2024.02.29-nightly@silabs/matter-demo:522dcea5982a3f8a5b624c16477e47195da2f84f

amazon-corretto/17@silabs/slt-demo: WARN: Can't find a 'amazon-corretto/17@silabs/slt-demo' package binary '522dcea5982a3f8a5b624c16477e47195da2f84f' for the configuration:
[settings]
arch=x86_64
os=Windows

ERROR: Missing prebuilt package for 'amazon-corretto/17@silabs/slt-demo', 'zap/2024.02.29-nightly@silabs/matter-demo'. You can try:
	- List all available packages using 'conan list amazon-corretto/17@silabs/slt-demo:* -r=remote'
	- Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
	- Try to build locally from sources using the '--build=amazon-corretto/17@silabs/slt-demo --build=zap/2024.02.29-nightly@silabs/matter-demo' argument

More Info at 'https://docs.conan.io/2/knowledge/faq.html#error-missing-prebuilt-package'`
}

/*
Get Success output from {conan.exe install} for 3 packages:
gecko-sdk/4.5.0-0.dev@silabs
suds-cli/1.12.0@silabs/stable
doxygen/1.9.4@silabs/stable
*/
func GetInstall_ConanStderrOutput_Success_ThreePackages() string {
	return `
	======== Input profiles ========
	Profile host:
	[settings]
	arch=x86_64
	build_type=Release
	compiler=gcc
	compiler.cppstd=gnu14
	compiler.libcxx=libstdc++11
	compiler.version=7
	os=Windows
	[conf]
	
	
	Profile build:
	[settings]
	arch=x86_64
	build_type=Release
	compiler=gcc
	compiler.cppstd=gnu14
	compiler.libcxx=libstdc++11
	compiler.version=7
	os=Windows
	[conf]
	
	
	
	======== Computing dependency graph ========
	gecko-sdk/4.5.0-0.dev@silabs: Not found in local cache, looking in remotes...
	gecko-sdk/4.5.0-0.dev@silabs: Checking remote: stable
	gecko-sdk/4.5.0-0.dev@silabs: Checking remote: testing
	gecko-sdk/4.5.0-0.dev@silabs: Checking remote: development
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded recipe revision 09b3ddc1054a2238ee7c2690d805df25
	suds-cli/1.12.0@silabs/stable: Not found in local cache, looking in remotes...
	suds-cli/1.12.0@silabs/stable: Checking remote: stable
	suds-cli/1.12.0@silabs/stable: Downloaded recipe revision 1d325e1f369e1a7182a9d4424f6aba59
	doxygen/1.9.4@silabs/stable: Not found in local cache, looking in remotes...
	doxygen/1.9.4@silabs/stable: Checking remote: stable
	doxygen/1.9.4@silabs/stable: Downloaded recipe revision 2c8aa217fff59d2ceffe7a64c76f62ef
	Graph root
		sltConanRecipe2137491755.py: C:\Users\username\AppData\Local\Temp\sltConanRecipe2137491755.py
	Requirements
		gecko-sdk/4.5.0-0.dev@silabs#09b3ddc1054a2238ee7c2690d805df25 - Downloaded (development)
	Build requirements
		doxygen/1.9.4@silabs/stable#2c8aa217fff59d2ceffe7a64c76f62ef - Downloaded (stable)
		suds-cli/1.12.0@silabs/stable#1d325e1f369e1a7182a9d4424f6aba59 - Downloaded (stable)
	Resolved version ranges
		gecko-sdk/[~4,include_prerelease]@silabs: gecko-sdk/4.5.0-0.dev@silabs
		suds-cli/[1.12.0,include_prerelease]@silabs/stable: suds-cli/1.12.0@silabs/stable
	
	======== Computing necessary packages ========
	Requirements
		gecko-sdk/4.5.0-0.dev@silabs#09b3ddc1054a2238ee7c2690d805df25:da39a3ee5e6b4b0d3255bfef95601890afd80709#8d6ea146d04310f94a19ac3ab1d87742 - Download (development)
	Build requirements
		doxygen/1.9.4@silabs/stable#2c8aa217fff59d2ceffe7a64c76f62ef:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715#063b80afe87c0b44e3d39e10fd837c0e - Download (stable)
		suds-cli/1.12.0@silabs/stable#1d325e1f369e1a7182a9d4424f6aba59:d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a#897c5a18d06d194f0488b7274c067db5 - Download (stable)
	
	======== Installing packages ========
	
	-------- Downloading 3 packages --------
	doxygen/1.9.4@silabs/stable: Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'stable'
	doxygen/1.9.4@silabs/stable: Downloading 42.3MB conan_package.tgz
	doxygen/1.9.4@silabs/stable: Decompressing 42.3MB conan_package.tgz
	doxygen/1.9.4@silabs/stable: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
	doxygen/1.9.4@silabs/stable: Downloaded package revision 063b80afe87c0b44e3d39e10fd837c0e
	gecko-sdk/4.5.0-0.dev@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'development'
	gecko-sdk/4.5.0-0.dev@silabs: Downloading 623.4MB conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded 66.3MB 10% conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded 126.8MB 20% conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded 197.6MB 31% conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded 328.0MB 52% conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded 484.4MB 77% conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded 587.4MB 94% conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Decompressing 623.4MB conan_package.tgz
	gecko-sdk/4.5.0-0.dev@silabs: Package installed da39a3ee5e6b4b0d3255bfef95601890afd80709
	gecko-sdk/4.5.0-0.dev@silabs: Downloaded package revision 8d6ea146d04310f94a19ac3ab1d87742
	suds-cli/1.12.0@silabs/stable: Retrieving package d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a from remote 'stable'
	suds-cli/1.12.0@silabs/stable: Downloading 95.5MB conan_package.tgz
	suds-cli/1.12.0@silabs/stable: Decompressing 95.5MB conan_package.tgz
	suds-cli/1.12.0@silabs/stable: Package installed d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a
	suds-cli/1.12.0@silabs/stable: Downloaded package revision 897c5a18d06d194f0488b7274c067db5
	
	======== Finalizing install (deploy, generators) ========
	sltConanRecipe2137491755.py: Writing generators to C:\dev\v6\repos\conan_engine_win_amd64_2024June12_2351\slconf_test
	sltConanRecipe2137491755.py: Generator 'SLConf' calling 'generate()'
	sltConanRecipe2137491755.py: Generating aggregated env files
	sltConanRecipe2137491755.py: Generated aggregated env files: ['conanrun.bat']
	Install finished successfully`
}

/*
Get Success output from {conan.exe install} for 3 packages:
gecko-sdk/4.5.0-0.dev@silabs
suds-cli/1.12.0@silabs/stable
doxygen/1.9.4@silabs/stable
*/
func GetInstall_ConanStdoutOutput_Success_ThreePackages() string {
	return `{
		"graph": {
			"nodes": {
				"0": {
					"ref": "",
					"id": "0",
					"recipe": "Consumer",
					"package_id": "1a9c4c408f9755a84befa46e2e1b84b4abba3b00",
					"prev": null,
					"rrev": null,
					"rrev_timestamp": null,
					"prev_timestamp": null,
					"remote": null,
					"binary_remote": null,
					"build_id": null,
					"binary": null,
					"invalid_build": false,
					"info_invalid": null,
					"name": null,
					"user": null,
					"channel": null,
					"url": null,
					"license": null,
					"author": null,
					"description": null,
					"homepage": null,
					"build_policy": null,
					"upload_policy": null,
					"revision_mode": "hash",
					"provides": null,
					"deprecated": null,
					"win_bash": null,
					"win_bash_run": null,
					"default_options": null,
					"options_description": null,
					"version": null,
					"topics": null,
					"package_type": "unknown",
					"settings": {
						"os": "Windows",
						"arch": "x86_64",
						"compiler": "gcc",
						"compiler.cppstd": "gnu14",
						"compiler.libcxx": "libstdc++11",
						"compiler.version": "7",
						"build_type": "Release"
					},
					"options": {},
					"options_definitions": {},
					"generators": [
						"SLConf"
					],
					"python_requires": null,
					"system_requires": {},
					"recipe_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
					"source_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
					"build_folder": "C:\\dev\\v6\\repos\\conan_engine_win_amd64_2024June12_2351\\slconf_test",
					"generators_folder": "C:\\dev\\v6\\repos\\conan_engine_win_amd64_2024June12_2351\\slconf_test",
					"package_folder": null,
					"cpp_info": {
						"root": {
							"includedirs": [
								"include"
							],
							"srcdirs": null,
							"libdirs": [
								"lib"
							],
							"resdirs": null,
							"bindirs": [
								"bin"
							],
							"builddirs": null,
							"frameworkdirs": null,
							"system_libs": null,
							"frameworks": null,
							"libs": null,
							"defines": null,
							"cflags": null,
							"cxxflags": null,
							"sharedlinkflags": null,
							"exelinkflags": null,
							"objects": null,
							"sysroot": null,
							"requires": null,
							"properties": null
						}
					},
					"conf_info": {},
					"label": "sltConanRecipe2137491755.py",
					"info": {
						"settings": {
							"os": "Windows",
							"arch": "x86_64",
							"compiler": "gcc",
							"compiler.cppstd": "gnu14",
							"compiler.libcxx": "libstdc++11",
							"compiler.version": "7",
							"build_type": "Release"
						},
						"requires": [
							"gecko-sdk/4.Y.Z@silabs"
						]
					},
					"dependencies": {
						"1": {
							"ref": "gecko-sdk/4.5.0-0.dev@silabs",
							"run": false,
							"libs": true,
							"skip": false,
							"test": false,
							"force": false,
							"direct": true,
							"build": false,
							"transitive_headers": null,
							"transitive_libs": null,
							"headers": true,
							"package_id_mode": "semver_mode",
							"visible": true
						},
						"2": {
							"ref": "suds-cli/1.12.0@silabs/stable",
							"run": true,
							"libs": false,
							"skip": false,
							"test": false,
							"force": false,
							"direct": true,
							"build": true,
							"transitive_headers": null,
							"transitive_libs": null,
							"headers": false,
							"package_id_mode": null,
							"visible": false
						},
						"3": {
							"ref": "doxygen/1.9.4@silabs/stable",
							"run": true,
							"libs": false,
							"skip": false,
							"test": false,
							"force": false,
							"direct": false,
							"build": true,
							"transitive_headers": null,
							"transitive_libs": null,
							"headers": false,
							"package_id_mode": null,
							"visible": false
						}
					},
					"context": "host",
					"test": false
				},
				"1": {
					"ref": "gecko-sdk/4.5.0-0.dev@silabs#09b3ddc1054a2238ee7c2690d805df25",
					"id": "1",
					"recipe": "Downloaded",
					"package_id": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
					"prev": "8d6ea146d04310f94a19ac3ab1d87742",
					"rrev": "09b3ddc1054a2238ee7c2690d805df25",
					"rrev_timestamp": 1707262154.659,
					"prev_timestamp": 1708606308.46,
					"remote": "development",
					"binary_remote": "development",
					"build_id": null,
					"binary": "Download",
					"invalid_build": false,
					"info_invalid": null,
					"name": "gecko-sdk",
					"user": "silabs",
					"channel": null,
					"url": null,
					"license": null,
					"author": "Silicon Labs",
					"description": null,
					"homepage": null,
					"build_policy": null,
					"upload_policy": null,
					"revision_mode": "hash",
					"provides": null,
					"deprecated": null,
					"win_bash": null,
					"win_bash_run": null,
					"default_options": {
						"compatibleVersion": "4.4",
						"subPackage": false,
						"releaseNotes": "https://github.com/SiliconLabs/gecko_sdk/releases",
						"packageType": "sdk"
					},
					"options_description": null,
					"version": "4.5.0-0.dev",
					"topics": null,
					"package_type": "unknown",
					"settings": {},
					"options": {
						"compatibleVersion": "4.4",
						"subPackage": false,
						"releaseNotes": "https://github.com/SiliconLabs/gecko_sdk/releases",
						"packageType": "sdk"
					},
					"options_definitions": {
						"compatibleVersion": [
						"ANY"
						],
						"subPackage": [
						"True",
						"False"
						],
						"releaseNotes": [
						"ANY"
						],
						"packageType": [
						"ANY"
						]
					},
					"generators": [],
					"python_requires": null,
					"system_requires": {},
					"recipe_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\geckoa954685a7d7eb\\e",
					"source_folder": null,
					"build_folder": null,
					"generators_folder": null,
					"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\geckof557d1ec3eea1\\p",
					"cpp_info": {
						"root": {
							"includedirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\geckof557d1ec3eea1\\p\\include"
							],
							"srcdirs": null,
							"libdirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\geckof557d1ec3eea1\\p\\lib"
							],
							"resdirs": null,
							"bindirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\geckof557d1ec3eea1\\p\\bin"
							],
							"builddirs": null,
							"frameworkdirs": null,
							"system_libs": null,
							"frameworks": null,
							"libs": null,
							"defines": null,
							"cflags": null,
							"cxxflags": null,
							"sharedlinkflags": null,
							"exelinkflags": null,
							"objects": null,
							"sysroot": null,
							"requires": [],
							"properties": null
						}
					},
					"conf_info": {},
					"label": "gecko-sdk/4.5.0-0.dev@silabs",
					"info": {
						"options": {
							"compatibleVersion": "4.4",
							"subPackage": false,
							"releaseNotes": "https://github.com/SiliconLabs/gecko_sdk/releases",
							"packageType": "sdk"
						}
					},
					"dependencies": {},
					"context": "host",
					"test": false
				},
				"2": {
					"ref": "suds-cli/1.12.0@silabs/stable#1d325e1f369e1a7182a9d4424f6aba59",
					"id": "2",
					"recipe": "Downloaded",
					"package_id": "d5ff7ecbe0a315b08d3b8d7b518f28c09dc2ff8a",
					"prev": "897c5a18d06d194f0488b7274c067db5",
					"rrev": "1d325e1f369e1a7182a9d4424f6aba59",
					"rrev_timestamp": 1689884161.581,
					"prev_timestamp": 1689884192.601,
					"remote": "stable",
					"binary_remote": "stable",
					"build_id": null,
					"binary": "Download",
					"invalid_build": false,
					"info_invalid": null,
					"name": "suds-cli",
					"user": "silabs",
					"channel": "stable",
					"url": null,
					"license": null,
					"author": null,
					"description": null,
					"homepage": null,
					"build_policy": null,
					"upload_policy": null,
					"revision_mode": "hash",
					"provides": null,
					"deprecated": null,
					"win_bash": null,
					"win_bash_run": null,
					"default_options": {
						"compatibleVersion": "1.13",
						"subPackage": false,
						"releaseNotes": "",
						"packageType": "tools"
					},
					"options_description": null,
					"version": "1.12.0",
					"topics": null,
					"package_type": "unknown",
					"settings": {
						"os": "Windows"
					},
					"options": {
						"compatibleVersion": "1.13",
						"subPackage": false,
						"releaseNotes": "",
						"packageType": "tools"
					},
					"options_definitions": {
						"compatibleVersion": [
						"ANY"
						],
						"subPackage": [
						"True",
						"False"
						],
						"releaseNotes": [
						"ANY"
						],
						"packageType": [
						"ANY"
						]
					},
					"generators": [],
					"python_requires": null,
					"system_requires": {},
					"recipe_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\suds-0c3761dd2cdf4\\e",
					"source_folder": null,
					"build_folder": null,
					"generators_folder": null,
					"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\suds-685f8edd13c62\\p",
					"cpp_info": {
						"root": {
							"includedirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\suds-685f8edd13c62\\p\\include"
							],
							"srcdirs": null,
							"libdirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\suds-685f8edd13c62\\p\\lib"
							],
							"resdirs": null,
							"bindirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\suds-685f8edd13c62\\p\\bin"
							],
							"builddirs": null,
							"frameworkdirs": null,
							"system_libs": null,
							"frameworks": null,
							"libs": null,
							"defines": null,
							"cflags": null,
							"cxxflags": null,
							"sharedlinkflags": null,
							"exelinkflags": null,
							"objects": null,
							"sysroot": null,
							"requires": [],
							"properties": null
						}
					},
					"conf_info": {},
					"label": "suds-cli/1.12.0@silabs/stable",
					"info": {
						"settings": {
							"os": "Windows"
						},
						"requires": [
							"doxygen/1.Y.Z@silabs/stable"
						],
						"options": {
							"compatibleVersion": "1.13",
							"subPackage": false,
							"releaseNotes": "",
							"packageType": "tools"
						}
					},
					"dependencies": {
						"3": {
							"ref": "doxygen/1.9.4@silabs/stable",
							"run": true,
							"libs": true,
							"skip": false,
							"test": false,
							"force": false,
							"direct": true,
							"build": false,
							"transitive_headers": null,
							"transitive_libs": null,
							"headers": true,
							"package_id_mode": "semver_mode",
							"visible": true
						}
					},
					"context": "build",
					"test": false
				},
				"3": {
					"ref": "doxygen/1.9.4@silabs/stable#2c8aa217fff59d2ceffe7a64c76f62ef",
					"id": "3",
					"recipe": "Downloaded",
					"package_id": "ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715",
					"prev": "063b80afe87c0b44e3d39e10fd837c0e",
					"rrev": "2c8aa217fff59d2ceffe7a64c76f62ef",
					"rrev_timestamp": 1694010802.161,
					"prev_timestamp": 1694010813.054,
					"remote": "stable",
					"binary_remote": "stable",
					"build_id": null,
					"binary": "Download",
					"invalid_build": false,
					"info_invalid": null,
					"name": "doxygen",
					"user": "silabs",
					"channel": "stable",
					"url": null,
					"license": null,
					"author": null,
					"description": null,
					"homepage": null,
					"build_policy": null,
					"upload_policy": null,
					"revision_mode": "hash",
					"provides": null,
					"deprecated": null,
					"win_bash": null,
					"win_bash_run": null,
					"default_options": {
						"compatibleVersion": "1.9",
						"subPackage": false,
						"releaseNotes": "https://www.doxygen.nl/manual/changelog.html#log_1_9_4",
						"packageType": "tools"
					},
					"options_description": null,
					"version": "1.9.4",
					"topics": null,
					"package_type": "unknown",
					"settings": {
						"os": "Windows"
					},
					"options": {
						"compatibleVersion": "1.9",
						"subPackage": false,
						"releaseNotes": "https://www.doxygen.nl/manual/changelog.html#log_1_9_4",
						"packageType": "tools"
					},
					"options_definitions": {
						"compatibleVersion": [
						"ANY"
						],
						"subPackage": [
						"True",
						"False"
						],
						"releaseNotes": [
						"ANY"
						],
						"packageType": [
						"ANY"
						]
					},
					"generators": [],
					"python_requires": null,
					"system_requires": {},
					"recipe_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\doxygc204e11867685\\e",
					"source_folder": null,
					"build_folder": null,
					"generators_folder": null,
					"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\doxyg61c229d0972eb\\p",
					"cpp_info": {
						"root": {
							"includedirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\doxyg61c229d0972eb\\p\\include"
							],
							"srcdirs": null,
							"libdirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\doxyg61c229d0972eb\\p\\lib"
							],
							"resdirs": null,
							"bindirs": [
								"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\doxyg61c229d0972eb\\p\\bin"
							],
							"builddirs": null,
							"frameworkdirs": null,
							"system_libs": null,
							"frameworks": null,
							"libs": null,
							"defines": null,
							"cflags": null,
							"cxxflags": null,
							"sharedlinkflags": null,
							"exelinkflags": null,
							"objects": null,
							"sysroot": null,
							"requires": [],
							"properties": null
						}
					},
					"conf_info": {},
					"label": "doxygen/1.9.4@silabs/stable",
					"info": {
						"settings": {
							"os": "Windows"
						},
						"options": {
							"compatibleVersion": "1.9",
							"subPackage": false,
							"releaseNotes": "https://www.doxygen.nl/manual/changelog.html#log_1_9_4",
							"packageType": "tools"
						}
					},
					"dependencies": {},
					"context": "build",
					"test": false
				}
			},
			"root": {
				"0": ""
			},
			"overrides": {},
			"resolved_ranges": {
				"gecko-sdk/[~4,include_prerelease]@silabs": "gecko-sdk/4.5.0-0.dev@silabs",
				"suds-cli/[1.12.0,include_prerelease]@silabs/stable": "suds-cli/1.12.0@silabs/stable"
			},
			"replaced_requires": {},
			"error": null
		}
	}`
}

/*
Get Error output from {conan.exe install} for 2 packages:
amazon-corretto/17@silabs/slt-demo
zap/2024.02.29-nightly@silabs/matter-demo
*/
func GetInstall_Output_Error_TwoPackages() string {
	return `======== Input profiles ========
	Profile host:
	[settings]
	arch=x86_64
	build_type=Release
	compiler=gcc
	compiler.cppstd=gnu14
	compiler.libcxx=libstdc++11
	compiler.version=7
	os=Windows
	[conf]
	
	
	Profile build:
	[settings]
	arch=x86_64
	build_type=Release
	compiler=gcc
	compiler.cppstd=gnu14
	compiler.libcxx=libstdc++11
	compiler.version=7
	os=Windows
	[conf]
	
	
	
	======== Computing dependency graph ========
	amazon-corretto/17@silabs/slt-demo: Not found in local cache, looking in remotes...
	amazon-corretto/17@silabs/slt-demo: Checking remote: stable
	amazon-corretto/17@silabs/slt-demo: Checking remote: testing
	amazon-corretto/17@silabs/slt-demo: Checking remote: development
	amazon-corretto/17@silabs/slt-demo: Downloaded recipe revision a85b6fb5c4db1365af7b9bfd6ff2a19a
	zap/2024.02.29-nightly@silabs/matter-demo: Not found in local cache, looking in remotes...
	zap/2024.02.29-nightly@silabs/matter-demo: Checking remote: stable
	zap/2024.02.29-nightly@silabs/matter-demo: Checking remote: testing
	zap/2024.02.29-nightly@silabs/matter-demo: Checking remote: development
	zap/2024.02.29-nightly@silabs/matter-demo: Downloaded recipe revision 4c9f41097caac83a327bffbc17f6e29e
	Graph root
		recipe_install_cmdr_java.py: C:\dev\v6\repos\test_recipes\recipe_install_cmdr_java.py
	Requirements
		amazon-corretto/17@silabs/slt-demo#a85b6fb5c4db1365af7b9bfd6ff2a19a - Downloaded (development)
		zap/2024.02.29-nightly@silabs/matter-demo#4c9f41097caac83a327bffbc17f6e29e - Downloaded (development)
	
	======== Computing necessary packages ========
	Requirements
		amazon-corretto/17@silabs/slt-demo#a85b6fb5c4db1365af7b9bfd6ff2a19a:522dcea5982a3f8a5b624c16477e47195da2f84f - Missing
		zap/2024.02.29-nightly@silabs/matter-demo#4c9f41097caac83a327bffbc17f6e29e:522dcea5982a3f8a5b624c16477e47195da2f84f - Missing
	ERROR: Missing binary: amazon-corretto/17@silabs/slt-demo:522dcea5982a3f8a5b624c16477e47195da2f84f
	ERROR: Missing binary: zap/2024.02.29-nightly@silabs/matter-demo:522dcea5982a3f8a5b624c16477e47195da2f84f
	
	amazon-corretto/17@silabs/slt-demo: WARN: Can't find a 'amazon-corretto/17@silabs/slt-demo' package binary '522dcea5982a3f8a5b624c16477e47195da2f84f' for the configuration:
	[settings]
	arch=x86_64
	os=Windows
	
	ERROR: Missing prebuilt package for 'amazon-corretto/17@silabs/slt-demo', 'zap/2024.02.29-nightly@silabs/matter-demo'. You can try:
		- List all available packages using 'conan list amazon-corretto/17@silabs/slt-demo:* -r=remote'
		- Explain missing binaries: replace 'conan install ...' with 'conan graph explain ...'
		- Try to build locally from sources using the '--build=amazon-corretto/17@silabs/slt-demo --build=zap/2024.02.29-nightly@silabs/matter-demo' argument
	
	More Info at 'https://docs.conan.io/2/knowledge/faq.html#error-missing-prebuilt-package'`

}

func GetInstall_ConanOutput_TwoPkgs_OneSuccess_OneFailed() string {
	return ` 
	======== Input profiles ========
	Profile host:
	[settings]
	arch=x86_64
	build_type=Release
	compiler=gcc
	compiler.cppstd=gnu14
	compiler.libcxx=libstdc++11
	compiler.version=7
	os=Windows
	[conf]
	
	
	Profile build:
	[settings]
	arch=x86_64
	build_type=Release
	compiler=gcc
	compiler.cppstd=gnu14
	compiler.libcxx=libstdc++11
	compiler.version=7
	os=Windows
	[conf]
	
	
	
	======== Computing dependency graph ========
	7-zip/22.01@silabs/stable: Not found in local cache, looking in remotes...
	7-zip/22.01@silabs/stable: Checking remote: stable
	7-zip/22.01@silabs/stable: Checking remote: testing
	7-zip/22.01@silabs/stable: Checking remote: development
	7-zip/22.01@silabs/stable: Downloaded recipe revision 9a91407b12ed13df39179d2328539ec7
	simplicity-sdk-full/2024.12.0@silabs: Not found in local cache, looking in remotes...
	simplicity-sdk-full/2024.12.0@silabs: Checking remote: stable
	simplicity-sdk-full/2024.12.0@silabs: Checking remote: testing
	simplicity-sdk-full/2024.12.0@silabs: Checking remote: development
	simplicity-sdk-full/2024.12.0@silabs: Downloaded recipe revision e03983cd1d4b0bedab4927b96e08bc13
	Graph root
	sltConanRecipe961102934.py: C:\Users\daperez\AppData\Local\Temp\sltConanRecipe961102934.py
	Requirements
	7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7 - Downloaded (stable)
	simplicity-sdk-full/2024.12.0@silabs#e03983cd1d4b0bedab4927b96e08bc13 - Downloaded (development)
	
	======== Computing necessary packages ========
	Requirements
	7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715#ec3e2a8a4db1f87ce2221aaf4d738db7 - Download (stable)
	simplicity-sdk-full/2024.12.0@silabs#e03983cd1d4b0bedab4927b96e08bc13:da39a3ee5e6b4b0d3255bfef95601890afd80709#34cdb543ed3239587453eaaf549d4465 - Download (development)
	
	======== Installing packages ========
	
	-------- Downloading 2 packages --------
	Retrieving package ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715 from remote 'stable'
	7-zip/22.01@silabs/stable: Package installed ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715
	7-zip/22.01@silabs/stable: Downloaded package revision ec3e2a8a4db1f87ce2221aaf4d738db7
	simplicity-sdk-full/2024.12.0@silabs: Retrieving package da39a3ee5e6b4b0d3255bfef95601890afd80709 from remote 'development'
	simplicity-sdk-full/2024.12.0@silabs: Downloading 1.78GB conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 341.3MB 19% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 696.8MB 39% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 1.05GB 59% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 1.37GB 76% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Downloaded 1.66GB 93% conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: Decompressing 1.78GB conan_package.tgz
	simplicity-sdk-full/2024.12.0@silabs: ERROR: Exception while getting package: da39a3ee5e6b4b0d3255bfef95601890afd80709
	simplicity-sdk-full/2024.12.0@silabs: ERROR: Exception: <class 'conans.errors.ConanException'> Error while extracting downloaded file 'C:\Users\username\.silabs\slt\installs\conan\p\simpl7487dca3419f5\d\conan_package.tgz' to C:\Users\username\.silabs\slt\installs\conan\p\simpl7487dca3419f5\p`

}

func GetInstall_ConanOutput_Stderr_OnePkg_Success() string {
	return `======== Input profiles ========
	======== Computing dependency graph ========
	Requirements
	7-zip/22.01@silabs/stable:#865c8d53b5989759cd01aa4db4190f23 - Cache (stable)
	
	======== Computing necessary packages ========
	7-zip/22.01@silabs/stable: Current package revision is newer than the remote one
	Requirements
	7-zip/22.01@silabs/stable:#865c8d53b5989759cd01aa4db4190f23:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Cache
	
	======== Installing packages ========
	7-zip/22.01@silabs/stable: Already installed! (1 of 1)
	
	======== Finalizing install (deploy, generators) ========
	sltConanRecipe1391654309.py: Generating aggregated env files
	sltConanRecipe1391654309.py: Generated aggregated env files: ['conanbuild.bat', 'conanrun.sh']
	Install finished successfully`
}

func GetInstall_ConanOutput_Stdout_OnePkg_Success() string {
	return `{
		"graph": {
			"nodes": {
				"0": {
					"ref": "",
					"name": null,
					"version": null,
					"package_folder": null,
					"options": {}
				},
				"1": {
					"ref": "7-zip/22.01@silabs/stable#865c8d53b5989759cd01aa4db4190f23",
					"name": "7-zip",
					"version": "22.01",
					"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\7zip557d1ec3eea1\\p",
					"options": {
						"compatibleVersion": "22",
						"subPackage": false,
						"releaseNotes": "https://github.com/7-zip/",
						"packageType": "tools"
					}
				}
			}
		}
	}`
}

func GetInstall_Conan_StderrOutput_UserCancel_OneCorrupt() string {
	return `detect_api: Found gcc 7.3
detect_api: Found gcc 7.3

======== Input profiles ========
Profile host:
[settings]
arch=x86_64
os=Windows
[conf]


Profile build:
[settings]
arch=x86_64
os=Windows
[conf]



======== Computing dependency graph ========
matter_extension/2.5.0@silabs: Checking remote: stable
matter_extension/2.5.0@silabs: Checking remote: development
matter_extension/2.5.0@silabs: Checking remote: studio-conan-development
matter_extension/2.5.0@silabs: Checking remote: platmtl-conan-development
matter_extension/2.5.0@silabs: Checking remote: sw-arch-conan-staging
simplicity-sdk/2024.12.0@silabs: Checking remote: stable
simplicity-sdk/2024.12.0@silabs: Checking remote: development
simplicity-sdk/2024.12.0@silabs: Checking remote: studio-conan-development
simplicity-sdk/2024.12.0@silabs: Checking remote: platmtl-conan-development
simplicity-sdk/2024.12.0@silabs: Checking remote: sw-arch-conan-staging
wiseconnect/3.4.0@silabs: Checking remote: stable
wiseconnect/3.4.0@silabs: Checking remote: development
wiseconnect/3.4.0@silabs: Checking remote: studio-conan-development
wiseconnect/3.4.0@silabs: Checking remote: platmtl-conan-development
wiseconnect/3.4.0@silabs: Checking remote: sw-arch-conan-staging
Graph root
sltConanRecipe765723136.py: C:\Users\daperez\AppData\Local\Temp\sltConanRecipe765723136.py
Requirements
matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af - Cache (studio-conan-development)
simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23 - Cache (studio-conan-development)
wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6 - Cache (studio-conan-development)

======== Computing necessary packages ========
simplicity-sdk/2024.12.0@silabs: Current package revision is newer than the remote one
wiseconnect/3.4.0@silabs: WARN: Package binary is corrupted, removing: 016bfe07dbae264f0c73d78c695d9091277cf1c1
wiseconnect/3.4.0@silabs: Current package revision is newer than the remote one
Requirements
matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af:97a0a2f752a50eb202cfef7d2da1cf9b1f1373b5#af4946d20e8b04256246090a0c78874b - Download (studio-conan-development)
simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Cache
wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6:016bfe07dbae264f0c73d78c695d9091277cf1c1#b02c0651ed4ae1043d8a00f1c79529fd - Cache

======== Installing packages ========

-------- Downloading 1 package --------
matter_extension/2.5.0@silabs: Retrieving package 97a0a2f752a50eb202cfef7d2da1cf9b1f1373b5 from remote 'studio-conan-development'
matter_extension/2.5.0@silabs: Downloading 82.9MB conan_package.tgz
matter_extension/2.5.0@silabs: Decompressing 82.9MB conan_package.tgz
exit status 1`
}

// Stderr Output with Error: Pkg '<packageID>' folder must exist
func GetInstall_Conan_StderrOutput_Error_FolderMustExist() string {
	return `detect_api: Found cc=gcc-15.2.0
detect_api: Found cc=gcc-15.2.0

======== Input profiles ========
Profile host:
[settings]
arch=x86_64
os=Linux
[conf]
user.silabs.slt:clear_download_cache_on_install=true

Profile build:
[settings]
arch=x86_64
os=Linux
[conf]
user.silabs.slt:clear_download_cache_on_install=true


======== Computing dependency graph ========
Graph root
sltConanRecipe1969967869.py: /home/username/.silabs/slt/installs/conan/temp/sltConanRecipe1969967869.py
Requirements
base_sdk/2026.6.0@silabs#5e925b599c37d3e00d84d4caf1206c4a - Cache
boards/1.1.0@silabs#5a9d53a2033191a208fe6e2c7d97e1a3 - Cache
bootloader/3.3.0@silabs#2aa5d00d88766dfb3dbb666cde951e37 - Cache
cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090 - Cache
cmsis/1.1.0@silabs#ffa80dea438cc109c927f807fda3d505 - Cache
coremark/1.1.0@silabs#18f9ee91c773959888b0ca1fa914139a - Cache
delta_dfu/1.1.0@silabs#1ebba4a316f35b36228125a8942d772c72943ec6 - Cache
freertos/1.1.0@silabs#be38adcbcedd1ae236a70a9d2c66d908 - Cache
gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b - Cache
llvm-arm-toolchain-for-embedded/21.1.1@silabs#877f3e0faf9658c618b4c2fe80bbb9fa - Cache
mbedtls/1.1.0@silabs#d22dbac764038ab686c76178f553306c - Cache
micriumos/6.1.0@silabs#690711e09534755dc2dc85cf7e2dc2a8 - Cache
ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d - Cache
platform/6.1.0-beta.2@silabs#6c7e01ab3c6a5930f97cc495bd03f3e3 - Cache
platform_core/1.1.0@silabs#1e5d3fda487111b8455bad74ced95cf1 - Cache
printf/1.1.0@silabs#fe75a71a35412431d99f4848883c965b - Cache
proprietary_default_radio_confs/1.2.0-alpha.6@silabs#042f2f24b7a206a08bfe99e1a957740e81a16a68 - Cache
radio_config_generator/1.1.1-rc.3@silabs#f67e5030a1a64a6db696d2057773e2f29b3c3138 - Cache
rail_library/3.1.0-rc.4@silabs#a2c7dc8e093182f5f1299d967ded1e62fcb09d3a - Cache
security_libcryptosoc/1.1.0@silabs#a41bcce963865004cdd183d9f003fd37 - Cache
security_sxsymcrypt/1.1.0@silabs#a9053c3f70f2a4f66d827993bac5bb2b - Cache
security_tfm/1.1.0@silabs#b76dd871fe6a57faeeda2f99fcfdbca4 - Cache
segger/1.1.0@silabs#6559985830a5b6662a7a588e9823fb99 - Cache
unity_test_framework/1.1.0@silabs#f418a9460d44f860469de8d9aba3d723 - Cache
usb/1.7.0@silabs#7cbc8f1f2a9d31ac04595a1be7d0ba9f - Cache
wisun/2.14.0-alpha.14@silabs#f4b5a486129b05dcec3388ce5f4a25f73166a471 - Cache
wisun_config_generator/1.1.0-alpha.28@silabs#c39ee7f84195525c0c1904857bd8fd3e - Cache
wisun_sdk/2.14.0-alpha.1@silabs#7b0c0f470f6a5e5c127f8d469fb0dae0 - Cache
Python requires
silabs_package_assistant/1.4.1@silabs#a3dbda401281efc2e4dd9bff0ea7dcd4 - Cache
silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7 - Cache
Resolved version ranges
silabs_package_assistant/[>=1.1.0]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[>=1]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[^1.3.2]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[~1.8]@silabs: silabs_package_assistant/1.8.0@silabs
silabs_package_assistant/[~1]@silabs: silabs_package_assistant/1.8.0@silabs

======== Computing necessary packages ========
Requirements
base_sdk/2026.6.0@silabs#5e925b599c37d3e00d84d4caf1206c4a:3e639762e9c92b2b0d687609e96329eee11608e2#f86a08db3776e6567a0190f4c868c6c6 - Cache
boards/1.1.0@silabs#5a9d53a2033191a208fe6e2c7d97e1a3:3e639762e9c92b2b0d687609e96329eee11608e2#d00a6dd6f2d319156a279830f266961b - Cache
bootloader/3.3.0@silabs#2aa5d00d88766dfb3dbb666cde951e37:3e639762e9c92b2b0d687609e96329eee11608e2#d8682628668b8d014890b486ec02bed7 - Cache
cmake/3.30.2@silabs#8798657aa78b2da38a3ae465f2d10090:63fead0844576fc02943e16909f08fcdddd6f44b#4611dead9ce3d27885c0c63a768fd625 - Cache
cmsis/1.1.0@silabs#ffa80dea438cc109c927f807fda3d505:3e639762e9c92b2b0d687609e96329eee11608e2#2b52cc68c2dd61d65426f7c3e23d9881 - Cache
coremark/1.1.0@silabs#18f9ee91c773959888b0ca1fa914139a:3e639762e9c92b2b0d687609e96329eee11608e2#8704e59fc1ad5477330b970d4b1a50e4 - Cache
delta_dfu/1.1.0@silabs#1ebba4a316f35b36228125a8942d772c72943ec6:da39a3ee5e6b4b0d3255bfef95601890afd80709#f7c5ce2423bcb1dd936594d7c5ec3d3a - Cache
freertos/1.1.0@silabs#be38adcbcedd1ae236a70a9d2c66d908:3e639762e9c92b2b0d687609e96329eee11608e2#38e42046e5746e659dbc0ed3c8b82f7d - Cache
gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b:63fead0844576fc02943e16909f08fcdddd6f44b#8ed8dc1bfca3f906fb994b5d17f914d4 - Cache
llvm-arm-toolchain-for-embedded/21.1.1@silabs#877f3e0faf9658c618b4c2fe80bbb9fa:7606759f2c94c4eb3c3e1c139aa7adc2559f5797#d16ba524956bf0687ec006b685daf501 - Cache
mbedtls/1.1.0@silabs#d22dbac764038ab686c76178f553306c:3e639762e9c92b2b0d687609e96329eee11608e2#f5b61cc67fb26fa42d48c68fd2d45329 - Cache
micriumos/6.1.0@silabs#690711e09534755dc2dc85cf7e2dc2a8:3e639762e9c92b2b0d687609e96329eee11608e2#03e2b23442444e2ea266bb9d93b76b4a - Cache
ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d:63fead0844576fc02943e16909f08fcdddd6f44b#3ac30e4675ed9b3c32ee8f49af796aa5 - Cache
platform/6.1.0-beta.2@silabs#6c7e01ab3c6a5930f97cc495bd03f3e3:3e639762e9c92b2b0d687609e96329eee11608e2#c0de411e98a23d0bc3de1ac1f56ddeea - Cache
platform_core/1.1.0@silabs#1e5d3fda487111b8455bad74ced95cf1:3e639762e9c92b2b0d687609e96329eee11608e2#da93574dd680e0f6f52167b7a56b9c5a - Cache
printf/1.1.0@silabs#fe75a71a35412431d99f4848883c965b:3e639762e9c92b2b0d687609e96329eee11608e2#001b649fb20400566e8ef747d605efce - Cache
proprietary_default_radio_confs/1.2.0-alpha.6@silabs#042f2f24b7a206a08bfe99e1a957740e81a16a68:da39a3ee5e6b4b0d3255bfef95601890afd80709#1366ba9e952cdfb180c9fd88ecd5ce1e - Cache
radio_config_generator/1.1.1-rc.3@silabs#f67e5030a1a64a6db696d2057773e2f29b3c3138:da39a3ee5e6b4b0d3255bfef95601890afd80709#4fcd70345f478fe625f963fea84a96b1 - Cache
rail_library/3.1.0-rc.4@silabs#a2c7dc8e093182f5f1299d967ded1e62fcb09d3a:da39a3ee5e6b4b0d3255bfef95601890afd80709#a34e1b3ab77c0716c241db35eb426594 - Cache
security_libcryptosoc/1.1.0@silabs#a41bcce963865004cdd183d9f003fd37:3e639762e9c92b2b0d687609e96329eee11608e2#ab9108b39d69c70aacace09dec894f33 - Cache
security_sxsymcrypt/1.1.0@silabs#a9053c3f70f2a4f66d827993bac5bb2b:3e639762e9c92b2b0d687609e96329eee11608e2#f31884371d655ce00a653a99c10bbdc6 - Cache
security_tfm/1.1.0@silabs#b76dd871fe6a57faeeda2f99fcfdbca4:3e639762e9c92b2b0d687609e96329eee11608e2#a1751eb544aeb99abf882b0d99730914 - Cache
segger/1.1.0@silabs#6559985830a5b6662a7a588e9823fb99:3e639762e9c92b2b0d687609e96329eee11608e2#45ed519cddd027a0ea965d776348f75e - Cache
unity_test_framework/1.1.0@silabs#f418a9460d44f860469de8d9aba3d723:3e639762e9c92b2b0d687609e96329eee11608e2#a2672e3060082cf559f7ca55adda563d - Cache
usb/1.7.0@silabs#7cbc8f1f2a9d31ac04595a1be7d0ba9f:3e639762e9c92b2b0d687609e96329eee11608e2#b3e984880c1bc6fbfafb831c71c929c2 - Cache
wisun/2.14.0-alpha.14@silabs#f4b5a486129b05dcec3388ce5f4a25f73166a471:da39a3ee5e6b4b0d3255bfef95601890afd80709#cb21cf16258873693646df2043e7d558 - Cache
wisun_config_generator/1.1.0-alpha.28@silabs#c39ee7f84195525c0c1904857bd8fd3e:da39a3ee5e6b4b0d3255bfef95601890afd80709#210377246799a179116b9cf46f9ac969 - Cache
wisun_sdk/2.14.0-alpha.1@silabs#7b0c0f470f6a5e5c127f8d469fb0dae0:da39a3ee5e6b4b0d3255bfef95601890afd80709#96339a54f8bfd24bc9841590bc7f482c - Cache

======== Installing packages ========
boards/1.1.0@silabs: Already installed! (1 of 28)
ERROR: Traceback (most recent call last):
File "conan/cli/cli.py", line 297, in main
File "conan/cli/cli.py", line 193, in run
File "conan/cli/command.py", line 183, in run
File "conan/cli/commands/install.py", line 75, in install
File "conan/api/subapi/install.py", line 30, in install_binaries
File "conan/internal/graph/installer.py", line 259, in install
File "conan/internal/graph/installer.py", line 337, in _handle_package
AssertionError: Pkg 'boards/1.1.0@silabs:3e639762e9c92b2b0d687609e96329eee11608e2' folder must exist: /home/username/.silabs/slt/installs/conan/p/boarddc1fa498c1c12/p

ERROR: Pkg 'boards/1.1.0@silabs:3e639762e9c92b2b0d687609e96329eee11608e2' folder must exist: /home/username/.silabs/slt/installs/conan/p/boarddc1fa498c1c12/p`
}

func GetInstall_Conan_StderrOutput_UserCancel_1stCmd() string {
	return `detect_api: Found gcc 7.3
detect_api: Found gcc 7.3

======== Input profiles ========
Profile host:
[settings]
arch=x86_64
os=Windows
[conf]


Profile build:
[settings]
arch=x86_64
os=Windows
[conf]



======== Computing dependency graph ========
matter_extension/2.5.0@silabs: Not found in local cache, looking in remotes...
matter_extension/2.5.0@silabs: Checking remote: stable
matter_extension/2.5.0@silabs: Checking remote: development
matter_extension/2.5.0@silabs: Checking remote: studio-conan-development
matter_extension/2.5.0@silabs: Checking remote: platmtl-conan-development
matter_extension/2.5.0@silabs: Checking remote: sw-arch-conan-staging
matter_extension/2.5.0@silabs: Downloaded recipe revision bb62a3af7d50e129e8c13f44ae6fc4af
simplicity-sdk/2024.12.0@silabs: Not found in local cache, looking in remotes...
simplicity-sdk/2024.12.0@silabs: Checking remote: stable
simplicity-sdk/2024.12.0@silabs: Checking remote: development
simplicity-sdk/2024.12.0@silabs: Checking remote: studio-conan-development
simplicity-sdk/2024.12.0@silabs: Checking remote: platmtl-conan-development
simplicity-sdk/2024.12.0@silabs: Checking remote: sw-arch-conan-staging
simplicity-sdk/2024.12.0@silabs: Downloaded recipe revision 865c8d53b5989759cd01aa4db4190f23
wiseconnect/3.4.0@silabs: Not found in local cache, looking in remotes...
wiseconnect/3.4.0@silabs: Checking remote: stable
wiseconnect/3.4.0@silabs: Checking remote: development
wiseconnect/3.4.0@silabs: Checking remote: studio-conan-development
wiseconnect/3.4.0@silabs: Checking remote: platmtl-conan-development
wiseconnect/3.4.0@silabs: Checking remote: sw-arch-conan-staging
wiseconnect/3.4.0@silabs: Downloaded recipe revision 72e1426720bf34964e0cd5894cdfc1b6
Graph root
sltConanRecipe2149710194.py: C:\Users\username\AppData\Local\Temp\sltConanRecipe2149710194.py
Requirements
matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af - Downloaded (studio-conan-development)
simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23 - Downloaded (studio-conan-development)
wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6 - Downloaded (studio-conan-development)

======== Computing necessary packages ========
Requirements
matter_extension/2.5.0@silabs#bb62a3af7d50e129e8c13f44ae6fc4af:97a0a2f752a50eb202cfef7d2da1cf9b1f1373b5#af4946d20e8b04256246090a0c78874b - Download (studio-conan-development)
simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Download (studio-conan-development)
wiseconnect/3.4.0@silabs#72e1426720bf34964e0cd5894cdfc1b6:016bfe07dbae264f0c73d78c695d9091277cf1c1#b02c0651ed4ae1043d8a00f1c79529fd - Download (studio-conan-development)

======== Installing packages ========

-------- Downloading 3 packages --------
simplicity-sdk/2024.12.0@silabs: Retrieving package c554e0316a307ed66c639ea0af888a6590e46d1e from remote 'studio-conan-development'
simplicity-sdk/2024.12.0@silabs: Downloading 438.4MB conan_package.tgz
simplicity-sdk/2024.12.0@silabs: Downloaded 246.6MB 56% conan_package.tgz
simplicity-sdk/2024.12.0@silabs: Downloaded 369.9MB 84% conan_package.tgz
simplicity-sdk/2024.12.0@silabs: Decompressing 438.4MB conan_package.tgz
simplicity-sdk/2024.12.0@silabs: Package installed c554e0316a307ed66c639ea0af888a6590e46d1e
simplicity-sdk/2024.12.0@silabs: Downloaded package revision 18e6b088929405dc5e4ea4b185e3699b
wiseconnect/3.4.0@silabs: Retrieving package 016bfe07dbae264f0c73d78c695d9091277cf1c1 from remote 'studio-conan-development'
wiseconnect/3.4.0@silabs: Downloading 200.7MB conan_package.tgz
wiseconnect/3.4.0@silabs: ERROR: Exception while getting package: 016bfe07dbae264f0c73d78c695d9091277cf1c1
wiseconnect/3.4.0@silabs: ERROR: Exception: <class 'SystemExit'> 3
ERROR: Exiting with code: 3
You pressed Ctrl+C!`
}

func GetInstall_Conan_StderrOutput_UserCancel_2ndCmd_FindPkgInstalled() string {
	return `detect_api: Found gcc 7.3
detect_api: Found gcc 7.3

======== Input profiles ========
Profile host:
[settings]
arch=x86_64
os=Windows
[conf]


Profile build:
[settings]
arch=x86_64
os=Windows
[conf]



======== Computing dependency graph ========
simplicity-sdk/2024.12.0@silabs: Checking remote: stable
simplicity-sdk/2024.12.0@silabs: Checking remote: development
simplicity-sdk/2024.12.0@silabs: Checking remote: studio-conan-development
simplicity-sdk/2024.12.0@silabs: Checking remote: platmtl-conan-development
simplicity-sdk/2024.12.0@silabs: Checking remote: sw-arch-conan-staging
Graph root
sltConanRecipe1391654309.py: C:\Users\username\AppData\Local\Temp\sltConanRecipe1391654309.py
Requirements
simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23 - Cache (studio-conan-development)

======== Computing necessary packages ========
simplicity-sdk/2024.12.0@silabs: Current package revision is newer than the remote one
Requirements
simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Cache

======== Installing packages ========
simplicity-sdk/2024.12.0@silabs: Already installed! (1 of 1)

======== Finalizing install (deploy, generators) ========
sltConanRecipe1391654309.py: Generating aggregated env files
sltConanRecipe1391654309.py: Generated aggregated env files: ['conanbuild.bat', 'conanrun.sh']
Install finished successfully`
}

func GetInstall_Conan_StdoutOutput_UserCancel_2ndCmd_FindPkgInstalled() string {
	return `
{
"graph": {
"nodes": {
"0": {
"ref": "",
"id": "0",
"recipe": "Consumer",
"package_id": "9b796fa6a1dc556ec9466f02f4f04b1cb3226233",
"prev": null,
"rrev": null,
"rrev_timestamp": null,
"prev_timestamp": null,
"remote": null,
"binary_remote": null,
"build_id": null,
"binary": null,
"invalid_build": false,
"info_invalid": null,
"name": null,
"user": null,
"channel": null,
"url": null,
"license": null,
"author": null,
"description": null,
"homepage": null,
"build_policy": null,
"upload_policy": null,
"revision_mode": "hash",
"provides": null,
"deprecated": null,
"win_bash": null,
"win_bash_run": null,
"default_options": null,
"options_description": null,
"version": null,
"topics": null,
"package_type": "unknown",
"settings": {},
"options": {},
"options_definitions": {},
"generators": [],
"python_requires": null,
"system_requires": {},
"recipe_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"source_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"build_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"generators_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"package_folder": null,
"cpp_info": {
"root": {
"includedirs": [
"include"
],
"srcdirs": null,
"libdirs": [
"lib"
],
"resdirs": null,
"bindirs": [
"bin"
],
"builddirs": null,
"frameworkdirs": null,
"system_libs": null,
"frameworks": null,
"libs": null,
"defines": null,
"cflags": null,
"cxxflags": null,
"sharedlinkflags": null,
"exelinkflags": null,
"objects": null,
"sysroot": null,
"requires": null,
"properties": null
}
},
"conf_info": {},
"label": "sltConanRecipe1391654309.py",
"info": {
"requires": [
"simplicity-sdk/2024.Y.Z@silabs"
]
},
"dependencies": {
"1": {
"ref": "simplicity-sdk/2024.12.0@silabs",
"run": false,
"libs": true,
"skip": false,
"test": false,
"force": false,
"direct": true,
"build": false,
"transitive_headers": null,
"transitive_libs": null,
"headers": true,
"package_id_mode": "semver_mode",
"visible": true
}
},
"context": "host",
"test": false
},
"1": {
"ref": "simplicity-sdk/2024.12.0@silabs#865c8d53b5989759cd01aa4db4190f23",
"id": "1",
"recipe": "Cache",
"package_id": "c554e0316a307ed66c639ea0af888a6590e46d1e",
"prev": "18e6b088929405dc5e4ea4b185e3699b",
"rrev": "865c8d53b5989759cd01aa4db4190f23",
"rrev_timestamp": 1740778269.815,
"prev_timestamp": 1740778424.763,
"remote": "studio-conan-development",
"binary_remote": null,
"build_id": null,
"binary": "Cache",
"invalid_build": false,
"info_invalid": null,
"name": "simplicity-sdk",
"user": "silabs",
"channel": null,
"url": null,
"license": "www.silabs.com/about-us/legal/master-software-license-agreement",
"author": "Silicon Laboratories Inc.",
"description": null,
"homepage": null,
"build_policy": null,
"upload_policy": null,
"revision_mode": "hash",
"provides": null,
"deprecated": null,
"win_bash": null,
"win_bash_run": null,
"default_options": {
"compatibleVersion": "2024.12",
"subPackage": false
},
"options_description": null,
"version": "2024.12.0",
"topics": null,
"package_type": "unknown",
"settings": {},
"options": {
"compatibleVersion": "2024.12",
"subPackage": "False"
},
"options_definitions": {
"compatibleVersion": [
"ANY"
],
"subPackage": [
"True",
"False"
]
},
"generators": [],
"python_requires": null,
"system_requires": {},
"recipe_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl00cb9e90b8e52\\e",
"source_folder": null,
"build_folder": null,
"generators_folder": null,
"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl6e4cd85d505af\\p",
"cpp_info": {
"root": {
"includedirs": [
"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl6e4cd85d505af\\p\\include"
],
"srcdirs": null,
"libdirs": [
"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl6e4cd85d505af\\p\\lib"
],
"resdirs": null,
"bindirs": [
"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\simpl6e4cd85d505af\\p\\bin"
],
"builddirs": null,
"frameworkdirs": null,
"system_libs": null,
"frameworks": null,
"libs": null,
"defines": null,
"cflags": null,
"cxxflags": null,
"sharedlinkflags": null,
"exelinkflags": null,
"objects": null,
"sysroot": null,
"requires": [],
"properties": null
}
},
"conf_info": {},
"label": "simplicity-sdk/2024.12.0@silabs",
"info": {
"options": {
"compatibleVersion": "2024.12",
"subPackage": "False"
}
},
"dependencies": {},
"context": "host",
"test": false
}
},
"root": {
"0": ""
},
"overrides": {},
"resolved_ranges": {},
"replaced_requires": {},
"error": null
}
}`
}

/*
Keyword: ERROR
Stderr output has: 1) pkg ID containing keyword 'error' and 2) conan ERROR.
Conan ERROR should be cause as failure by conan_engine
*/
func GetInstall_Conan_StderrOutput_Error_PkgWithErrorKeyword() string {
	return `detect_api: Found gcc 7.3
detect_api: Found gcc 7.3

======== Input profiles ========
Profile host:
[settings]
arch=x86_64
os=Windows
[conf]


Profile build:
[settings]
arch=x86_64
os=Windows
[conf]



======== Computing dependency graph ========
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: stable
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: development
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: studio-conan-development
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platmtl-conan-development
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: sw-arch-conan-staging
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision bb62a3af7d50e129e8c13f44ae6fc4af
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: stable
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: development
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: studio-conan-development
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platmtl-conan-development
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: sw-arch-conan-staging
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 865c8d53b5989759cd01aa4db4190f23
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Not found in local cache, looking in remotes...
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: stable
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: development
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: studio-conan-development
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: platmtl-conan-development
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: sw-arch-conan-staging
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded recipe revision 72e1426720bf34964e0cd5894cdfc1b6
Graph root
sltConanRecipe2149710194.py: C:\Users\username\AppData\Local\Temp\sltConanRecipe2149710194.py
Requirements
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#bb62a3af7d50e129e8c13f44ae6fc4af - Downloaded (studio-conan-development)
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#865c8d53b5989759cd01aa4db4190f23 - Downloaded (studio-conan-development)
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#72e1426720bf34964e0cd5894cdfc1b6 - Downloaded (studio-conan-development)

======== Computing necessary packages ========
Requirements
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#bb62a3af7d50e129e8c13f44ae6fc4af:97a0a2f752a50eb202cfef7d2da1cf9b1f1373b5#af4946d20e8b04256246090a0c78874b - Download (studio-conan-development)
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#865c8d53b5989759cd01aa4db4190f23:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Download (studio-conan-development)
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#72e1426720bf34964e0cd5894cdfc1b6:016bfe07dbae264f0c73d78c695d9091277cf1c1#b02c0651ed4ae1043d8a00f1c79529fd - Download (studio-conan-development)

======== Installing packages ========

-------- Downloading 3 packages --------
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Retrieving package c554e0316a307ed66c639ea0af888a6590e46d1e from remote 'studio-conan-development'
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloading 438.4MB conan_package.tgz
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded 246.6MB 56% conan_package.tgz
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded 369.9MB 84% conan_package.tgz
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Decompressing 438.4MB conan_package.tgz
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Package installed c554e0316a307ed66c639ea0af888a6590e46d1e
cmsis_common/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloaded package revision 18e6b088929405dc5e4ea4b185e3699b
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Retrieving package 016bfe07dbae264f0c73d78c695d9091277cf1c1 from remote 'studio-conan-development'
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Downloading 200.7MB conan_package.tgz
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: ERROR: Exception while getting package: 016bfe07dbae264f0c73d78c695d9091277cf1c1
freertos_internal/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: ERROR: Exception: <class 'SystemExit'> 3
ERROR: Exiting with code: 3
You pressed Ctrl+C!`
}

/*
Keyword: error
Stderr output has: 1) pkg ID containing keyword 'error' and 2) Install finished successfully.
Since output has no conan ERROR, output should NOT be flagged as failure by conan_engine
*/
func GetInstall_Conan_StderrOutput_Success_PkgWithErrorKeyword() string {
	return `detect_api: Found gcc 7.3
detect_api: Found gcc 7.3

======== Input profiles ========
Profile host:
[settings]
arch=x86_64
os=Windows
[conf]


Profile build:
[settings]
arch=x86_64
os=Windows
[conf]



======== Computing dependency graph ========
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: stable
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: development
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Checking remote: studio-conan-development
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-error: Checking remote: platmtl-conan-development
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-error: Checking remote: sw-arch-conan-staging
Graph root
sltConanRecipe1391654309.py: C:\Users\username\AppData\Local\Temp\sltConanRecipe1391654309.py
Requirements
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#bc0cd6b036df87a87158c856a34b65bc - Cache (studio-conan-development)

======== Computing necessary packages ========
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Current package revision is newer than the remote one
Requirements
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors#bc0cd6b036df87a87158c856a34b65bc:c554e0316a307ed66c639ea0af888a6590e46d1e#18e6b088929405dc5e4ea4b185e3699b - Cache

======== Installing packages ========
board_drivers/0.0.5@silabs/platform_mtl-11261-fix-common_memcpy-memset-build-errors: Already installed! (1 of 1)

======== Finalizing install (deploy, generators) ========
sltConanRecipe1391654309.py: Generating aggregated env files
sltConanRecipe1391654309.py: Generated aggregated env files: ['conanbuild.bat', 'conanrun.sh']
Install finished successfully`
}

// Generate Install cmd stdout output for reinstall success
func GenerateInstall_Conan_StdoutOutput_Reinstall_Success(reinstalledPkgs []ConanPkgRef) string {
	nodesDeclaredArr := []string{}
	nodesInstalledArr := []string{}
	//Generate Install cmd stdout output
	for index, conanPkg := range reinstalledPkgs {
		nodeIndex := index + 1
		//Generate conan package JSON node declaration
		nodesDeclaredArr = append(nodesDeclaredArr, GenerateInstall_NodeDeclared(nodeIndex, conanPkg.getPkgIdStr(false, false, false)))
		//Generate conan package JSON node installation
		nodesInstalledArr = append(nodesInstalledArr, GenerateInstall_Node(nodeIndex, conanPkg))
	}

	return strings.Replace(strings.Replace(GenerateInstall_ConanStdoutOutput_Template(), "%NODE_DECLARED_LIST%", strings.Join(nodesDeclaredArr, ",\n"), 1),
		"%NODES_INSTALLED_LIST%", strings.Join(nodesInstalledArr, ",\n"), 1)
}

// ============= ProceedFailedInstallation() Inputs =============

func GetInstall_ProceedFailedInstallation_Reinstall_OutputError() error {
	return errors.New(`ERROR: Pkg 'boards/1.1.0@silabs:3e639762e9c92b2b0d687609e96329eee11608e2' folder must exist: /home/username/.silabs/slt/installs/conan/p/boarddc1fa498c1c12/p`)
}

func GetInstall_ProceedFailedInstallation_Reinstall_RemotesJsonStr() string {
	return `{
 "remotes": [
  {
   "name": "silabs-conan-production",
   "url": "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production",
   "verify_ssl": true
  },
  {
   "name": "public-conan-silabs-net",
   "url": "https://conan.silabs.net",
   "verify_ssl": true
  }
 ]
}`
}

/*
Generate conan package JSON node declared; node is included install cmd stdout output JSON

@param nodeIndex index of node in JSON nodes list
@param pkgId ID of conan package
@return string with JSON node declaring conan package
*/
func GenerateInstall_NodeDeclared(nodeIndex int, pkgId string) string {
	// use template to generate JSON node declareation
	return fmt.Sprintf(`"%d": {
"ref": "%s",
"run": false,
"libs": true,
"skip": false,
"test": false,
"force": false,
"direct": true,
"build": false,
"transitive_headers": null,
"transitive_libs": null,
"headers": true,
"package_id_mode": "semver_mode",
"visible": true
}`, nodeIndex, pkgId)
}

/*
Generate conan package JSON node installation; node is included install cmd stdout output JSON

@param nodeIndex index of node in JSON nodes list
@param pkgId conan package
@return string with JSON node declaring conan package installation
*/
func GenerateInstall_Node(nodeIndex int, pkg ConanPkgRef) string {
	// use template to generate JSON node for conan package installation
	return fmt.Sprintf(`"%d": {
"ref": "%s",
"id": "%d",
"recipe": "Cache",
"package_id": "c554e0316a307ed66c639ea0af888a6590e46d1e",
"prev": "18e6b088929405dc5e4ea4b185e3699b",
"rrev": "%s",
"rrev_timestamp": 1740778269.815,
"prev_timestamp": 1740778424.763,
"remote": "studio-conan-development",
"binary_remote": null,
"build_id": null,
"binary": "Cache",
"invalid_build": false,
"info_invalid": null,
"name": "%s",
"user": "%s",
"channel": null,
"url": null,
"license": "www.silabs.com/about-us/legal/master-software-license-agreement",
"author": "Silicon Laboratories Inc.",
"description": null,
"homepage": null,
"build_policy": null,
"upload_policy": null,
"revision_mode": "hash",
"provides": null,
"deprecated": null,
"win_bash": null,
"win_bash_run": null,
"default_options": {
"compatibleVersion": "",
"subPackage": false
},
"options_description": null,
"version": "%s",
"topics": null,
"package_type": "unknown",
"settings": {},
"options": {
"compatibleVersion": "",
"subPackage": "False"
},
"options_definitions": {
"compatibleVersion": [
"ANY"
],
"subPackage": [
"True",
"False"
]
},
"generators": [],
"python_requires": null,
"system_requires": {},
"recipe_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\%s_recipe\\e",
"source_folder": null,
"build_folder": null,
"generators_folder": null,
"package_folder": "C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\%s_package\\p",
"cpp_info": {
"root": {
"includedirs": [
"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\%s_package\\p\\include"
],
"srcdirs": null,
"libdirs": [
"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\%s_package\\p\\lib"
],
"resdirs": null,
"bindirs": [
"C:\\Users\\username\\.silabs\\slt\\installs\\conan\\p\\%s_package\\p\\bin"
],
"builddirs": null,
"frameworkdirs": null,
"system_libs": null,
"frameworks": null,
"libs": null,
"defines": null,
"cflags": null,
"cxxflags": null,
"sharedlinkflags": null,
"exelinkflags": null,
"objects": null,
"sysroot": null,
"requires": [],
"properties": null
}
},
"conf_info": {},
"label": "%s",
"info": {
"options": {
"compatibleVersion": "",
"subPackage": "False"
}
},
"dependencies": {},
"context": "host",
"test": false
}`,
		nodeIndex,
		pkg.getPkgIdStr(false, true, false),
		nodeIndex,
		pkg.RecipeRevision,
		pkg.Name,
		pkg.User,
		pkg.Version,
		pkg.Name,
		pkg.Name,
		pkg.Name,
		pkg.Name,
		pkg.Name,
		pkg.getPkgIdStr(false, false, false))
}

/*
Provide template for Install cmd stdout output JSON. Placeholders, e.g. %NODE_DECLARED_LIST%,
will be replaced with actual values when generating output.
@return string with template for Install cmd stdout output JSON
*/
func GenerateInstall_ConanStdoutOutput_Template() string {
	return `{
"graph": {
"nodes": {
"0": {
"ref": "",
"id": "0",
"recipe": "Consumer",
"package_id": "9b796fa6a1dc556ec9466f02f4f04b1cb3226233",
"prev": null,
"rrev": null,
"rrev_timestamp": null,
"prev_timestamp": null,
"remote": null,
"binary_remote": null,
"build_id": null,
"binary": null,
"invalid_build": false,
"info_invalid": null,
"name": null,
"user": null,
"channel": null,
"url": null,
"license": null,
"author": null,
"description": null,
"homepage": null,
"build_policy": null,
"upload_policy": null,
"revision_mode": "hash",
"provides": null,
"deprecated": null,
"win_bash": null,
"win_bash_run": null,
"default_options": null,
"options_description": null,
"version": null,
"topics": null,
"package_type": "unknown",
"settings": {},
"options": {},
"options_definitions": {},
"generators": [],
"python_requires": null,
"system_requires": {},
"recipe_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"source_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"build_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"generators_folder": "C:\\Users\\username\\AppData\\Local\\Temp",
"package_folder": null,
"cpp_info": {
"root": {
"includedirs": [
"include"
],
"srcdirs": null,
"libdirs": [
"lib"
],
"resdirs": null,
"bindirs": [
"bin"
],
"builddirs": null,
"frameworkdirs": null,
"system_libs": null,
"frameworks": null,
"libs": null,
"defines": null,
"cflags": null,
"cxxflags": null,
"sharedlinkflags": null,
"exelinkflags": null,
"objects": null,
"sysroot": null,
"requires": null,
"properties": null
}
},
"conf_info": {},
"label": "sltConanRecipe1391654309.py",
"info": {
"requires": [
]
},
"dependencies": {
%NODE_DECLARED_LIST%
},
"context": "host",
"test": false
},
%NODES_INSTALLED_LIST%
},
"root": {
"0": ""
},
"overrides": {},
"resolved_ranges": {},
"replaced_requires": {},
"error": null
}
}`
}
