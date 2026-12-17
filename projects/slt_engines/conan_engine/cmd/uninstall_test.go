/*******************************************************************************
 * @file
 * @brief Tests removal of installed Conan packages from the local cache.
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
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestUninstall_Test_Setup(t *testing.T) {
	Setup_Tests(t)
	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}
}

/*
System Level Test: No arguments. Test using rootCmd.
*/
func TestUninstall_NoArgs(t *testing.T) {
	args := []string{"uninstall"}
	expectedOutputStrings := []string{"Error: required flag(s) \"id\" not set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestUninstall_RequiredArgs(t *testing.T) {

	pkgId := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	args := []string{"uninstall", "--id", pkgId, "--show-progress", "--format", "text"}
	expectedOutputStrings := []string{}

	// set up installed packages
	var installedPkg ConanPkgRef
	installedPkg.load(pkgId)
	installedPkg.RecipeRevision = "72e1426720bf34964e0cd5894cdfc1b6"
	installedPkg.ConanPkgId = "0987654ghijklmno"
	installedPkg.InstallPath = "/path/to/gcc/installation/"
	TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg)

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#72e1426720bf34964e0cd5894cdfc1b6: Removed recipe and all binaries`, "{PKG_ID}", pkgId)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// ADD EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args,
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

	// temporarily replace GetAllInstallPackagePaths() function pointer with func that returns test packages
	originalFunc := GetInstalledPackagesFunc
	defer func() { GetInstalledPackagesFunc = originalFunc }()
	var output AllInstalledPkgsPathsOutput
	output.InstalledPackages = make([]ConanPkgRef, 0)
	output.InstalledPackages = append(output.InstalledPackages, installedPkg)
	output.Errors = make([]string, 0)
	GetInstalledPackagesFunc = func(any InstalledPkgsPathsArgs) AllInstalledPkgsPathsOutput { return output }

	// execute system test to confirm correct behavior
	mainArgs := []string{"uninstall", "--id", pkgId, "--show-progress", "--format", "text"}
	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// confirm success output
	expectedSuccessOutput := fmt.Sprintf("Success: Removed %s#72e1426720bf34964e0cd5894cdfc1b6", pkgId)
	if !strings.EqualFold(TestUninstall_SuccessOutput, expectedSuccessOutput) {
		t.Errorf("Expected success output to match.\nExpected: '%s'\nActual: '%s'\n", expectedSuccessOutput, TestUninstall_SuccessOutput)
	}

	// confirm error output
	if !strings.EqualFold(TestUninstall_ErrorOutput, "confirm no error output") {
		t.Errorf("Expected error output to match.\nExpected: '%s'\nActual: '%s'\n", "confirm no error output", TestUninstall_ErrorOutput)
	}

	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::Searching for installed packages
Progress::Found 1 installed packages
Progress::Uninstalling gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Progress::Found 1 pkg/version recipes matching gcc-arm-none-eabi/12.2.rel1@silabs/latest in local cache
Progress::Success: Removed gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Progress::DONE
`
	// confirm progress output
	if !strings.EqualFold(expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\nExpected:\n'%s'\nActual:\n'%s'\n",
			expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String())
	}

	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}
	Reset_Uninstall_Test_Global_Vars()
}

/*
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestUninstall_InvalidFlagArgs(t *testing.T) {
	args := []string{"uninstall", "--id", "gcc-arm-none-eabi/12.2.rel1@silabs/latesty", "--formats", "json"}
	expectedOutputStrings := []string{"Error: unknown flag: --formats", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
System Level Test: provide all valid arguments and flag. Test using rootCmd.
*/
func TestUninstall_AllValidArgs(t *testing.T) {
	args := []string{"uninstall", "--dry-run", "--id",
		"gcc-arm-none-eabi/12.2.rel1@silabs/latest;7-zip/22.01@silabs/stable",
		"--show-progress", "--format", "text"}

	expectedOutputStrings := []string{}
	TestUninstall_ConanCmdArgs_Enable = true

	RootSystemLevelTester(args, expectedOutputStrings, t)

	expectedCmdsArr := []string{
		"remove --dry-run --confirm gcc-arm-none-eabi/12.2.rel1@silabs/latest",
		"remove --dry-run --confirm 7-zip/22.01@silabs/stable"}

	// confirm each command matches
	for expectedCmdIndex, expectedCmd := range expectedCmdsArr {
		if !strings.EqualFold(expectedCmd, TestUninstall_ConanCmdArgs_Arr[expectedCmdIndex]) {
			t.Errorf("Expected command args to match.\nExpected: %s\nActual: %s\n",
				expectedCmd, TestUninstall_ConanCmdArgs_Arr[expectedCmdIndex])
		}
	}

	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate build cmd error from ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_BuildCmdError(t *testing.T) {
	// 2. set empty pkg ID to trigger cmd failure
	//pkgId := ""
	// set up installed packages
	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}

	extraArgs := []string{}

	// set test global var to catpure error output
	TestUninstall_ErrorOutput = "confirm error output"

	// 5. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	pkgIds := ""
	mainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: false, Format: "json",
		PrettyPrint: false, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 6. validate error output
	actualOutput := TestUninstall_ErrorOutput
	expectedOutput := UNINSTALL_ERR_MSG_MISSING_ID_ARG_VALUE
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate execute cmd error from ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_ExeCmdError(t *testing.T) {
	errorMsg := "uninstall cmd failed. unable to find conan executable."

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe slt installedpkgspaths}
	// progress is written to stderr and output is written to stdout
	// Errors found for slt installedpkgspaths command are suppressed and not returned to caller
	stdoutSimulatedOutput0 := ""
	stderrSimulatedOutput0 := ""
	conanSimulatedErrorMsg0 := errorMsg
	timeBetweenSimulatedStdxxxOutput0 := "0ms"
	args0 := []string{"slt", "installedpkgspaths"}

	// EXECUTOR: create executor that simulates executing {conan.exe slt installedpkgspaths}
	Setup_Executor_For_Tests(&args0,
		stdoutSimulatedOutput0,
		stderrSimulatedOutput0,
		conanSimulatedErrorMsg0,
		timeBetweenSimulatedStdxxxOutput0,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 2. set inputs
	pkgId := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"

	var installedPkg ConanPkgRef
	installedPkg.load(pkgId)
	installedPkg.RecipeRevision = "72e1426720bf34964e0cd5894cdfc1b6"
	installedPkg.ConanPkgId = "0987654ghijklmno"
	installedPkg.InstallPath = "/path/to/gcc/installation/"
	TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg)

	// 3. Test - execute command fails
	// initialize test var to trigger collecting output
	TestUninstall_ErrorOutput = "collect error messages"

	// 4. set input - - manually set error via env var
	expectedOutput := "Error: " + errorMsg
	args := []string{"uninstall", "--id", pkgId, "--format", "text"}
	extraArgs := []string{}

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := errorMsg
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 5. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	pkgIds := pkgId
	mainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: false, Format: "text",
		PrettyPrint: false, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 6. validate error output
	actualOutput := TestUninstall_ErrorOutput
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 7. clear up env var
	TestRoot_ExecuteConanCmd_Cmd1_Error = ""
	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate uninstall cmd failed for ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_UninstallFailed(t *testing.T) {
	// Test - simulate remove command fails to remove package

	// Set up local cache packages for test
	basePkgId := "base_sdk/2026.6.0@silabs#a804a13d1e8eac07aa3e2b923dd34b5e"
	basePkgPath := "/path/to/conan_home/base_c70f828aa62c7/p"
	bgapiPkgId := "bgapi_protocol/11.1.0-beta.1@silabs#90c8ea78c2591678a06cda5e6769658f5e6456bb"
	bgapiPkgPath := "/path/to/conan_home/bgapi7f012a7a5dd5b/p"
	localCachePkgs := []ConanPkgRef{}
	var installedPkg1 ConanPkgRef
	installedPkg1.load(basePkgId)
	installedPkg1.InstallPath = basePkgPath
	localCachePkgs = append(localCachePkgs, installedPkg1)
	var installedPkg2 ConanPkgRef
	installedPkg2.load(bgapiPkgId)
	installedPkg2.InstallPath = bgapiPkgPath
	localCachePkgs = append(localCachePkgs, installedPkg2)

	// 1. set inputs
	ids := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"

	var installedPkg ConanPkgRef
	installedPkg.load(ids)
	installedPkg.RecipeRevision = "72e1426720bf34964e0cd5894cdfc1b6"
	installedPkg.ConanPkgId = "0987654ghijklmno"
	installedPkg.InstallPath = "/path/to/gcc/installation/"
	TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg)

	args := []string{"uninstall", "--id", ids, "--format", "text"}

	// 2. initialize test var to trigger collecting output
	TestUninstall_ErrorOutput = "collect error messages"

	// 3. set output - manually set command output via env var
	expectedOutput := FAILURE_KEYWORD + ": Failed to remove '" + ids + "'. " + FAILURE_MSG

	// 4. EXECUTOR OUTPUT: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := `Remove summary:
Local Cache`
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 0 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", ids)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// 5. EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 6. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	testValues.TestInstalledPkgs = append(testValues.TestInstalledPkgs, localCachePkgs...)
	var extraArgs []string
	pkgIds := ids
	mainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: false, Format: "text",
		PrettyPrint: false, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 7. validate failure output
	actualOutput := TestUninstall_ErrorOutput
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 7. clear up env var
	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate execute cmd success for one package ID for ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_RemoveOneSuccess(t *testing.T) {
	// 2. set inputs
	pkgId := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"

	var installedPkg ConanPkgRef
	installedPkg.load(pkgId)
	installedPkg.RecipeRevision = "72e1426720bf34964e0cd5894cdfc1b6"
	installedPkg.ConanPkgId = "0987654ghijklmno"
	installedPkg.InstallPath = "/path/to/gcc/installation/"
	TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg)

	args := []string{"uninstall", "--id", pkgId, "--show-progress", "--format", "text"}

	// initialize test var to trigger collecting output
	TestUninstall_SuccessOutput = "collect success messages"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#72e1426720bf34964e0cd5894cdfc1b6: Removed recipe and all binaries`, "{PKG_ID}", pkgId)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 5. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	testValues.TestInstalledPkgs = append(testValues.TestInstalledPkgs, installedPkg)
	var extraArgs []string
	pkgIds := pkgId
	mainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: false, Format: "text",
		PrettyPrint: false, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 6. validate success output
	actualOutput := TestUninstall_SuccessOutput
	expectedOutput := SUCCESS_KEYWORD + ": Removed " + pkgId + "#" +
		installedPkg.RecipeRevision
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 7. clear up env var
	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate execute cmd success for two package IDs for ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_RemoveTwoSuccess_WithProgress(t *testing.T) {

	// Test - simulate uninstall command to remove 2 packages
	installedPkgIds := []string{
		"7-zip/22.01@silabs/stable#09b3ddc1054a2238ee7c2690d805df25:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715",
		"doxygen/1.9.6@silabs/stable#2c8aa217fff59d2ceffe7a64c76f62ef:82339cc4d6db7990c1830d274cd12e7c91ab18a1",
		"gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6:522dcea5982a3f8a5b624c16477e47195da2f84f",
		"matter_extension/2.5.0@silabs#09b3ddc1054a2238ee7c2690d805df25:63fead0844576fc02943e16909f08fcdddd6f44b",
		"ninja/1.12.1@silabs#9ce59e07a142d4da1c532b49742fe16d:a0cd51c51fe9:010370187244af885b0efcc5b69b",
		"simplicity-sdk/2024.12.0@silabs#535ae693ddd32390e0ef08f50b8333d2:ad933aeee5b64bd0352b5ef9f651098a0df08907",
		"simplicity-sdk/2024.12.1@silabs#a81367765f19cf263d6b217b27c88ac3:da39a3ee5e6b4b0d3255bfef95601890afd80709",
		"wiseconnect/3.4.0@silabs#a81367765f19cf263d6b217b27c88ac3:da39a3ee5e6b4b0d3255bfef95601890afd80709",
	}

	for _, expectedPkgId := range installedPkgIds {
		var installedPkg ConanPkgRef
		installedPkg.load(expectedPkgId)
		TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg)
	}

	// 1. set up input values for 1st uninstall command
	rawPkgId2 := "gcc-arm-none-eabi/12.2.rel1"
	updatedPkgId2 := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	args2 := []string{"uninstall", "--id", rawPkgId2, "--show-progress", "--format", "text"}

	// 2A EXECUTOR OUTPUT #1: set output for simulated execution of 1st {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#72e1426720bf34964e0cd5894cdfc1b6: Removed recipe and all binaries`, "{PKG_ID}", updatedPkgId2)
	stderrSimulatedOutput2 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", updatedPkgId2)
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	// 2B EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 2. set up input values for 2nd uninstall cmd
	rawPkgId3 := "7-zip/22.01"
	updatedPkgId3 := "7-zip/22.01@silabs/stable"
	args3 := []string{"uninstall", "--id", rawPkgId3, "--show-progress", "--format", "text"}

	// 2A. EXECUTOR OUTPUT #2: set output for simulated execution of 2nd {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput3 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#09b3ddc1054a2238ee7c2690d805df25: Removed recipe and all binaries`, "{PKG_ID}", updatedPkgId3)
	stderrSimulatedOutput3 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", updatedPkgId3)
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "0ms"

	// 2B. EXECUTOR #2: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args3,
		stdoutSimulatedOutput3,
		stderrSimulatedOutput3,
		conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 3. set output - - manually set command output
	expectedOutput1 := SUCCESS_KEYWORD + ": Removed " + "gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6"
	expectedOutput2 := SUCCESS_KEYWORD + ": Removed " + "7-zip/22.01@silabs/stable#09b3ddc1054a2238ee7c2690d805df25"

	// 4. initialize test var to trigger collecting output
	TestUninstall_SuccessOutput = "collect success messages"

	// 5. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	testValues.TestInstalledPkgs = append(testValues.TestInstalledPkgs, TestUninstall_InstalledPkgs_Arr...)
	//uninstallShowProgress = true
	var extraArgs []string
	pkgIds := rawPkgId2 + ";" + rawPkgId3
	mainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: true, Format: "text",
		PrettyPrint: false, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 6. validate success output
	actualOutput := TestUninstall_SuccessOutput
	expectedOutput := expectedOutput1 + "\n" + expectedOutput2
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 7. set up expected progress output
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::Searching for installed packages
Progress::Found 8 installed packages
Progress::Uninstalling gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Progress::Found 1 pkg/version recipes matching gcc-arm-none-eabi/12.2.rel1@silabs/latest in local cache
Progress::Success: Removed gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Progress::Uninstalling 7-zip/22.01@silabs/stable#09b3ddc1054a2238ee7c2690d805df25
Progress::Found 1 pkg/version recipes matching 7-zip/22.01@silabs/stable in local cache
Progress::Success: Removed 7-zip/22.01@silabs/stable#09b3ddc1054a2238ee7c2690d805df25
Progress::DONE
`
	// 8. confirm progress output
	if !strings.EqualFold(expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\nExpected:\n'%s'\nActual:\n'%s'\n",
			expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String())
	}

	// 9. clear up env var
	//TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}
	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate execute cmd success for two package IDs for ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_3Pkgs_OneSuccess_OneFail_OneError_WithProgress(t *testing.T) {

	// Test - simulate uninstall command to remove 2 packages

	// 1. SUCCESS set up input values for 1st uninstall command
	pkgId1 := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	args1 := []string{"uninstall", "--id", pkgId1, "--show-progress", "--format", "text"}

	// set up installed packages
	var installedPkg1 ConanPkgRef
	installedPkg1.load("gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6:522dcea5982a3f8a5b624c16477e47195da2f84f")
	TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg1)

	// 1A SUCCESS EXECUTOR OUTPUT #1: set output for simulated execution of 1st {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#72e1426720bf34964e0cd5894cdfc1b6: Removed recipe and all binaries`, "{PKG_ID}", pkgId1)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId1)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// 1B SUCCESS EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 2. FAIL set up input values for 2nd uninstall cmd
	pkgId2 := "7-zip/22.01@silabs/stable"
	args2 := []string{"uninstall", "--id", pkgId2, "--show-progress", "--format", "text"}

	// set up installed packages - note: MISMATCH due to channel == development
	var installedPkg2 ConanPkgRef
	installedPkg2.load("7-zip/22.01@silabs/development#09b3ddc1054a2238ee7c2690d805df25:ebec3dc6d7f6b907b3ada0c3d3cdc83613a2b715")
	TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg2)

	// 2A. FAIL EXECUTOR OUTPUT #2: set output for simulated execution of 2nd {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := `Remove summary:
Local Cache`
	stderrSimulatedOutput2 := strings.ReplaceAll("Found 0 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId2)
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	// 2B. FAIL EXECUTOR #2: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 3. ERROR set up input values for 2nd uninstall cmd
	pkgId3 := "aiml"
	args3 := []string{"uninstall", "--id", pkgId3, "--show-progress", "--format", "text"}

	// 3A. ERROR EXECUTOR OUTPUT #3: set output for simulated execution of 2nd {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput3 := ""
	stderrSimulatedOutput3 := "ERROR: Recipe 'aiml' not found"
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "0ms"

	// 3B. ERROR EXECUTOR #3: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args3,
		stdoutSimulatedOutput3,
		stderrSimulatedOutput3,
		conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 3. set output - - manually set command output
	expectedOutput1 := SUCCESS_KEYWORD + ": Removed " + installedPkg1.getPkgId()
	expectedOutput2 := FAILURE_KEYWORD + ": Failed to remove '" + pkgId2 + "'. " + FAILURE_MSG
	expectedOutput3 := stderrSimulatedOutput3 + ". " + FAILURE_MSG

	// 4. initialize test var to trigger collecting output
	TestUninstall_SuccessOutput = "collect success output messages"
	TestUninstall_ErrorOutput = "collect error output messages"

	// 5. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	testValues.TestInstalledPkgs = append(testValues.TestInstalledPkgs, TestUninstall_InstalledPkgs_Arr...)
	//uninstallShowProgress = true
	var extraArgs []string
	pkgIds := pkgId1 + ";" + pkgId2 + ";" + pkgId3
	mainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: true, Format: "text",
		PrettyPrint: false, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 6. validate success output
	actualOutput := TestUninstall_SuccessOutput
	expectedOutput := expectedOutput1
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 6. validate failure output
	actualOutput = TestUninstall_ErrorOutput
	expectedOutput = expectedOutput2 + "\n" + expectedOutput3
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Errror message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 7. set up expected progress output
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::Searching for installed packages
Progress::Found 2 installed packages
Progress::Uninstalling gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Progress::Found 1 pkg/version recipes matching gcc-arm-none-eabi/12.2.rel1@silabs/latest in local cache
Progress::Success: Removed gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Progress::Uninstalling 7-zip/22.01@silabs/stable
Progress::Found 0 pkg/version recipes matching 7-zip/22.01@silabs/stable in local cache
Progress::Failure: Failed to remove '7-zip/22.01@silabs/stable'. Confirm package ID is valid (pkg/version@user/channel) or that package is installed. Then try again.
Progress::Uninstalling aiml
Progress::ERROR: Recipe 'aiml' not found
Progress::DONE
`
	// 8. confirm progress output
	if !strings.EqualFold(expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\nExpected:\n'%s'\nActual:\n'%s'\n",
			expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String())
	}

	// 9. clear up env var
	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}
	Reset_Uninstall_Test_Global_Vars()
}

func TestUninstall_ExecuteUninstallCmd_3Pkgs_OneSuccess_OneFail_OneError_WithProgress_JsonOutput(t *testing.T) {

	// Test - simulate uninstall command to remove 1 packages successfully, fail to remove 1 pkg and error to remove 1 pkg

	// set to nil to simulate to finding all installed packages in local cache
	TestUninstall_InstalledPkgs_Arr = nil

	// 2 CACHE PATH FOR GCC PKG
	args2 := []string{"slt", "installedpkgspaths"}

	// 2A SUCCESS EXECUTOR OUTPUT #1: set output for simulated execution of 1st {conan.exe cache path <gcc>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := `--------
{
	"gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25": "/path/to/conan/p/gcc-ab83b3403fdca6/p",
	"simplicity-sdk/2025.6.2@silabs#004b8ea597d0fa0948a4ead98a6ef0e9": "/path/to/conan/p/simpl34b44a756bd4a/p"
}`
	stderrSimulatedOutput2 := "Found 2 pkg/version recipes matching */* in local cache"
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	// 2B SUCCESS EXECUTOR: create executor that simulates executing {conan.exe cache path <gcc>}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 4. SUCCESS set up input values for 1st uninstall command
	pkgId1 := "gcc-arm-none-eabi/12.2.rel1@silabs"
	args4 := []string{"uninstall", "--id", pkgId1, "--show-progress", "--format", "json"}

	// 4A SUCCESS EXECUTOR OUTPUT #1: set output for simulated execution of 1st {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput4 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#a2910f647691a3764cd3e48412673f25: Removed recipe and all binaries`, "{PKG_ID}", pkgId1)
	stderrSimulatedOutput4 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId1)
	conanSimulatedErrorMsg4 := ""
	timeBetweenSimulatedStdxxxOutput4 := "0ms"

	// 4B SUCCESS EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args4,
		stdoutSimulatedOutput4,
		stderrSimulatedOutput4,
		conanSimulatedErrorMsg4,
		timeBetweenSimulatedStdxxxOutput4,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 5. FAIL set up input values for 2nd uninstall cmd
	pkgId2 := "7-zip/22.01@silabs/stable"
	args5 := []string{"uninstall", "--id", pkgId2, "--show-progress", "--format", "json"}

	// 5A. FAIL EXECUTOR OUTPUT #2: set output for simulated execution of 2nd {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput5 := `Remove summary:
Local Cache`
	stderrSimulatedOutput5 := strings.ReplaceAll("Found 0 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId2)
	conanSimulatedErrorMsg5 := ""
	timeBetweenSimulatedStdxxxOutput5 := "0ms"

	// 5B. FAIL EXECUTOR #2: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args5,
		stdoutSimulatedOutput5,
		stderrSimulatedOutput5,
		conanSimulatedErrorMsg5,
		timeBetweenSimulatedStdxxxOutput5,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 6. ERROR set up input values for 2nd uninstall cmd
	pkgId3 := "aiml"
	args6 := []string{"uninstall", "--id", pkgId3, "--show-progress", "--format", "json"}

	// 6A. ERROR EXECUTOR OUTPUT #3: set output for simulated execution of 2nd {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput6 := ""
	stderrSimulatedOutput6 := "ERROR: Recipe 'aiml' not found"
	conanSimulatedErrorMsg6 := ""
	timeBetweenSimulatedStdxxxOutput6 := "0ms"

	// 6B. ERROR EXECUTOR #3: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args6,
		stdoutSimulatedOutput6,
		stderrSimulatedOutput6,
		conanSimulatedErrorMsg6,
		timeBetweenSimulatedStdxxxOutput6,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 3. set output - - manually set command output
	var uninstallOutput UninstallCmdOutput
	uninstallOutput.Errors = make([]string, 0)
	uninstallOutput.Uninstalled = make([]UninstalledPkg, 0)
	uninstalledPkg1 := UninstalledPkg{
		Name:          "gcc-arm-none-eabi",
		Version:       "12.2.rel1",
		InstalledPath: "/path/to/conan/p/gcc-ab83b3403fdca6/p",
		PackageId:     "gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25",
		InstallerType: "conan",
	}
	uninstallOutput.Uninstalled = append(uninstallOutput.Uninstalled, uninstalledPkg1)
	uninstallOutput.Errors = append(uninstallOutput.Errors, FAILURE_KEYWORD+": Failed to remove '"+pkgId2+"'. "+FAILURE_MSG)
	uninstallOutput.Errors = append(uninstallOutput.Errors, stderrSimulatedOutput6+". "+FAILURE_MSG)
	jsonOutput, jsonErr := json.MarshalIndent(uninstallOutput.Uninstalled, "", "  ")
	if jsonErr != nil {
		t.Errorf("Unexpected error creating json output. Error: %v\n", jsonErr)
	}

	// 4. initialize test var to trigger collecting output
	TestUninstall_SuccessOutput = "collect success output messages"
	TestUninstall_ErrorOutput = "collect error output messages"

	// 5. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	//uninstallShowProgress = true
	var extraArgs []string
	pkgIds := pkgId1 + ";" + pkgId2 + ";" + pkgId3
	mainArgs := UninstallCmdArgs{Ids: pkgIds, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: true, Format: "json",
		PrettyPrint: true, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 6. validate success output
	actualOutput := TestUninstall_SuccessOutput
	expectedOutput := string(jsonOutput)
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	actualErrors := TestUninstall_ErrorOutput
	expectedErrors := fmt.Sprintf(`%s
%s`, uninstallOutput.Errors[0], uninstallOutput.Errors[1])
	if !strings.EqualFold(expectedErrors, actualErrors) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrors, actualErrors)
	}

	// 7. set up expected progress output
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::Searching for installed packages
Progress::Found 2 installed packages
Progress::Uninstalling gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25
Progress::Found 1 pkg/version recipes matching gcc-arm-none-eabi/12.2.rel1@silabs in local cache
Progress::Success: Removed gcc-arm-none-eabi/12.2.rel1@silabs#a2910f647691a3764cd3e48412673f25
Progress::Uninstalling 7-zip/22.01@silabs/stable
Progress::Found 0 pkg/version recipes matching 7-zip/22.01@silabs/stable in local cache
Progress::Failure: Failed to remove '7-zip/22.01@silabs/stable'. Confirm package ID is valid (pkg/version@user/channel) or that package is installed. Then try again.
Progress::Uninstalling aiml
Progress::ERROR: Recipe 'aiml' not found
Progress::DONE
`
	// 8. confirm progress output
	if !strings.EqualFold(expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\nExpected:\n'%s'\nActual:\n'%s'\n",
			expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String())
	}

	// 9. clear up env var
	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}
	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate execute cmd success for wildcard all package IDs for ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_WildcardAllPkgs_WithProgress(t *testing.T) {

	// 1. simulated execution of 1st cmd
	// {conan.exe list --id * --local-cache}, which simulates list command to provide
	// all packages in local cache. progress is written to stderr and output is written to stdout
	pkgIdsInLocalCache := []string{
		"gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6:522dcea5982a3f8a5b624c16477e47195da2f84f",
		"matter_extension/2.7.0@silabs#09b3ddc1054a2238ee7c2690d805df25:63fead0844576fc02943e16909f08fcdddd6f44b",
		"pintool_com.silabs.sdk.stack.sisdk_2025.6.2/2025.6.2@silabs#4e97e1423235bb5fdbc4088f23ef166aa0cd51c51fe9:010370187244af885b0efcc5b69b",
		"simplicity-sdk/2025.6.2@silabs#004b8ea597d0fa0948a4ead98a6ef0e9:ad933aeee5b64bd0352b5ef9f651098a0df08907",
		"wiseconnect/3.5.2@silabs#a5f242b9ca1a76accd2e99febd635a19:da39a3ee5e6b4b0d3255bfef95601890afd80709",
	}
	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}

	for _, pkgInLocalCache := range pkgIdsInLocalCache {
		var installedPkg ConanPkgRef
		installedPkg.load(pkgInLocalCache)
		TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg)
	}

	// 2. EXECUTOR OUTPUT #2: set output for simulated execution of 2nd cmd:
	// {conan.exe uninstall --id "*" --show-progress}, which simulates uninstalling
	// all packages from local cache
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput2 := `Remove summary:
Local Cache
gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6: Removed recipe and all binaries
matter_extension/2.7.0@silabs#09b3ddc1054a2238ee7c2690d805df25: Removed recipe and all binaries
pintool_com.silabs.sdk.stack.sisdk_2025.6.2/2025.6.2@silabs#4e97e1423235bb5fdbc4088f23ef166aa0cd51c51fe9: Removed recipe and all binaries
simplicity-sdk/2025.6.2@silabs#004b8ea597d0fa0948a4ead98a6ef0e9: Removed recipe and all binaries
wiseconnect/3.5.2@silabs#a5f242b9ca1a76accd2e99febd635a19: Removed recipe and all binaries`
	stderrSimulatedOutput2 := `Found 5 pkg/version recipes matching * in local cache`
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"uninstall", "--id", "*", "--show-progress", "--format", "text"}
	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 4. initialize test var to trigger collecting output
	TestUninstall_SuccessOutput = "collect success output messages"

	// 3. execute method to test behavior
	testValues := CreateDefaultUninstallTestValues()
	testValues.TestInstalledPkgs = append(testValues.TestInstalledPkgs, TestUninstall_InstalledPkgs_Arr...)
	//uninstallShowProgress = true
	var extraArgs []string
	pkgId := "*"
	mainArgs := UninstallCmdArgs{Ids: pkgId, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: true, Format: "text",
		PrettyPrint: false, isInitialize: true, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	expectedOutput := `Success: Removed gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Success: Removed matter_extension/2.7.0@silabs#09b3ddc1054a2238ee7c2690d805df25
Success: Removed pintool_com.silabs.sdk.stack.sisdk_2025.6.2/2025.6.2@silabs#4e97e1423235bb5fdbc4088f23ef166aa0cd51c51fe9
Success: Removed simplicity-sdk/2025.6.2@silabs#004b8ea597d0fa0948a4ead98a6ef0e9
Success: Removed wiseconnect/3.5.2@silabs#a5f242b9ca1a76accd2e99febd635a19`
	// 4. validate success output
	actualOutput := TestUninstall_SuccessOutput
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 5. verify progress output
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::Searching for installed packages
Progress::Found 5 installed packages
Progress::Uninstalling *
Progress::Found 5 pkg/version recipes matching * in local cache
Progress::Success: Removed gcc-arm-none-eabi/12.2.rel1@silabs/latest#72e1426720bf34964e0cd5894cdfc1b6
Progress::Success: Removed matter_extension/2.7.0@silabs#09b3ddc1054a2238ee7c2690d805df25
Progress::Success: Removed pintool_com.silabs.sdk.stack.sisdk_2025.6.2/2025.6.2@silabs#4e97e1423235bb5fdbc4088f23ef166aa0cd51c51fe9
Progress::Success: Removed simplicity-sdk/2025.6.2@silabs#004b8ea597d0fa0948a4ead98a6ef0e9
Progress::Success: Removed wiseconnect/3.5.2@silabs#a5f242b9ca1a76accd2e99febd635a19
Progress::DONE
`

	if !strings.EqualFold(expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String()) {
		t.Errorf("Expected progress output to match.\nExpected:\n'%s'\nActual:\n'%s'\n",
			expectedProgressOutput, TestUninstall_ProgressStdout_Logger.String())
	}

	// 6. clear up env var
	TestUninstall_InstalledPkgs_Arr = nil
	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: validate execute cmd success for one package ID for ExecuteUninstallCmd()
*/
func TestUninstall_ExecuteUninstallCmd_UserCancellation_BeforeCmdExecute(t *testing.T) {
	t.Cleanup(func() {
		TestConanCmdExecutors = []IExecConanCmd{}
		Reset_Uninstall_Test_Global_Vars()
	})

	// 1. set up results to find installed pkgs
	SetUp_InstalledPkgs_ForTests()

	// 2. set inputs
	pkgId := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	args := []string{"uninstall", "--id", pkgId, "--format", "text"}
	mainArgs := UninstallCmdArgs{Ids: pkgId, ReleaseStream: "", DryRun: false,
		Confirm: true, ShowProgress: false, Format: "text",
		PrettyPrint: false, isInitialize: false, isSuppressOutput: false,
		outputForOtherCmd: nil, errorForOtherCmd: nil}

	// initialize test var to trigger collecting output
	TestUninstall_SuccessOutput = "collect success messages"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#72e1426720bf34964e0cd5894cdfc1b6: Removed recipe and all binaries`, "{PKG_ID}", pkgId)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "5ms"

	// EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 4. simulate user cancellation before conan cmd executed
	testValues := CreateDefaultUninstallTestValues()
	(*testValues).IsCancelBeforeCmdExecution = true

	// 5. execute method to test behavior
	var extraArgs []string
	ExecuteUninstallCmd(mainArgs, extraArgs, testValues)

	// 6. confirm test flag was set to true in cancel logic
	if !(*testValues).ConfirmCancellation {
		t.Error("Expected test cancellation flag == true, but was false")
	}
}

/*
Unit Test: validate execute cmd success for one package ID for ExecuteUninstallCmd()

func TestUninstall_ExecuteUninstallCmd_UserCancellation_AfterCmdExecute(t *testing.T) {
	// 1. simulate installed pkgs
	SetUp_InstalledPkgs_ForTests()

	// 2. set inputs
	pkgId := "gcc-arm-none-eabi/12.2.rel1@silabs/latest"
	args := []string{"uninstall", "--id", pkgId}

	// initialize test var to trigger collecting output
	TestUninstall_SuccessOutput = "collect success messages"

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe uninstall --id <ids>}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := strings.ReplaceAll(`Remove summary:
Local Cache
{PKG_ID}#72e1426720bf34964e0cd5894cdfc1b6: Removed recipe and all binaries`, "{PKG_ID}", pkgId)
	stderrSimulatedOutput1 := strings.ReplaceAll("Found 1 pkg/version recipes matching {PKG_ID} in local cache", "{PKG_ID}", pkgId)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "10ms"

	// EXECUTOR: create executor that simulates executing {conan.exe uninstall --id <ids>}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// 4. simulate user cancellation after conan cmd executed
	testValues := CreateDefaultUninstallTestValues()
	(*testValues).IsCancelAfterCmdExecution = true

	// 5. execute method to test behavior
	var extraArgs []string
	ExecuteUninstallCmd(pkgId, extraArgs, testValues)

	// 6. verify success output since cancellation occurred after cmd execution
	actualOutput := TestUninstall_SuccessOutput
	expectedOutput := SUCCESS_KEYWORD + ": Removed " + pkgId + "#72e1426720bf34964e0cd5894cdfc1b6\n"
	if !strings.EqualFold(actualOutput, expectedOutput) {
		t.Errorf("Success message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedOutput, actualOutput)
	}

	// 7. confirm test flag was set to true in cancel logic
	if !testValues.ConfirmCancellation {
		t.Error("Expected test cancellation flag == true, but was false")
	}

	// 8. clear up env var
	Reset_Uninstall_Test_Global_Vars()
}*/

/*
Unit Test: validate update missing package values during ExecuteUninstallCmd()
*/
func TestUninstall_GetInstalledPackages_8PkgsFound(t *testing.T) {
	// disable test global var
	TestUninstall_InstalledPkgs_Arr = nil

	// 2. set inputs
	pkgId := "*"
	args := []string{"list", "--id", pkgId, "--format", "text"}

	// EXECUTOR OUTPUT: set output for simulated execution of {conan.exe list --id "*""}
	// progress is written to stderr and output is written to stdout
	stdoutSimulatedOutput1 := `{
"Local Cache": {
"7-zip/22.01@silabs/stable": {},
"doxygen/1.9.6@silabs/stable": {},
"gcc-arm-none-eabi/12.2.rel1@silabs/latest": {},
"matter_extension/2.5.0@silabs": {},
"ninja/1.12.1@silabs": {},
"simplicity-sdk/2024.12.0@silabs": {},
"simplicity-sdk/2024.12.1@silabs": {},
"wiseconnect/3.4.0@silabs": {}
}
}`
	stderrSimulatedOutput1 := "Found 8 pkg/version recipes matching * in local cache"
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	// EXECUTOR: create executor that simulates executing {conan.exe list --id "*""}
	Setup_Executor_For_Tests(&args,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		&TestUninstall_ProgressStdout_Logger,
		&TestUninstall_ProgressStderr_Logger,
		&UninstallProgressStdoutWriters,
		&UninstallProgressStderrWriters)

	// execute method to test behavior
	installedPkgs := GetInstalledPackages()

	expectedPkgIds := []string{
		"7-zip/22.01@silabs/stable",
		"doxygen/1.9.6@silabs/stable",
		"gcc-arm-none-eabi/12.2.rel1@silabs/latest",
		"matter_extension/2.5.0@silabs",
		"ninja/1.12.1@silabs",
		"simplicity-sdk/2024.12.0@silabs",
		"simplicity-sdk/2024.12.1@silabs",
		"wiseconnect/3.4.0@silabs",
	}

	for expectedPkgIndex, expectedPkgId := range expectedPkgIds {
		if !strings.EqualFold(expectedPkgId, (*installedPkgs)[expectedPkgIndex].getPkgId()) {
			t.Errorf("Expected package ID to match.\nExpected PkgID: %s\nActual PkgID: %s\n",
				expectedPkgId, (*installedPkgs)[expectedPkgIndex].getPkgId())
		}
	}

	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}
	Reset_Uninstall_Test_Global_Vars()
}

/*
Unit Test: update package IDs that are missing values from installed packages.
*/
func TestUninstall_UpdatePkgId(t *testing.T) {
	// 1. Define expected installed package IDs.
	expectedPkgIds := []string{
		"7-zip/22.01@silabs/stable",
		"doxygen/1.9.6@silabs/stable",
		"gcc-arm-none-eabi/12.2.rel1@silabs",
		"matter_extension/2.5.0@silabs",
		"ninja/1.12.1@silabs",
		"simplicity-sdk/2024.12.0@silabs",
		"simplicity-sdk/2024.12.1@silabs",
		"wiseconnect/3.4.0@silabs",
	}
	// 2. Build installed package references.
	var installedPkgsOutput AllInstalledPkgsPathsOutput
	installedPkgsOutput.InstalledPackages = make([]ConanPkgRef, 0)
	installedPkgsOutput.Errors = make([]string, 0)
	for _, expectedPkgId := range expectedPkgIds {
		var installedPkg ConanPkgRef
		installedPkg.load(expectedPkgId)
		installedPkgsOutput.InstalledPackages = append(installedPkgsOutput.InstalledPackages, installedPkg)
	}

	// 3. Define raw IDs and expected updated IDs.
	rawPkgIds := []string{"", "7-zip/22.01", "gcc-arm-none-eabi", "ninja", "simplicity-sdk/2024.12.0", "wiseconnect/3.4.0@silabs"}
	updatedIds := []string{"", expectedPkgIds[0], "gcc-arm-none-eabi", "ninja", expectedPkgIds[5], expectedPkgIds[7]}

	// 4. Update each raw package ID and verify the result.
	for index, rawPkgId := range rawPkgIds {
		updatedId := updatePkgId(rawPkgId, installedPkgsOutput.InstalledPackages)
		if !strings.EqualFold(updatedIds[index], updatedId) {
			t.Errorf("Expected updated package ID to match. Expected: '%s'\nActual: '%s'\n", updatedIds[index], updatedId)
		}
	}

}

/*
Unit Test: update channel-qualified package IDs using exact installed channel matches.
*/
func TestUninstall_UpdatePkgId_ChannelQualifiedReference(t *testing.T) {
	// 1. Create installed references with the same name, version, and user.
	installedPkgIds := []string{
		"sdk/1.2.3@silabs/stable#stable-revision",
		"sdk/1.2.3@silabs/development#development-revision",
	}
	installedPkgs := make([]ConanPkgRef, 0, len(installedPkgIds))
	for _, installedPkgId := range installedPkgIds {
		var installedPkg ConanPkgRef
		installedPkg.load(installedPkgId)
		installedPkgs = append(installedPkgs, installedPkg)
	}

	// 2. Update a raw ID with an explicitly matching channel.
	updatedPkgId := updatePkgId("sdk/1.2.3@silabs/stable", installedPkgs)

	// 3. Verify the matching channel returns its installed recipe revision.
	if updatedPkgId != installedPkgIds[0] {
		t.Errorf("Expected channel-matched package ID %q. Actual: %q", installedPkgIds[0], updatedPkgId)
	}

	// 4. Update a raw ID with no installed channel match.
	unmatchedPkgId := "sdk/1.2.3@silabs/preview"
	updatedUnmatchedPkgId := updatePkgId(unmatchedPkgId, installedPkgs)

	// 5. Verify an unmatched channel remains unchanged.
	if updatedUnmatchedPkgId != unmatchedPkgId {
		t.Errorf("Expected unmatched package ID %q. Actual: %q", unmatchedPkgId, updatedUnmatchedPkgId)
	}
}

/*
Unit Test: validate BuildConanUninstallCmd() when no package ID is provided
*/
func TestUninstallBuildConanUninstallCmd_NoId(t *testing.T) {

	//check error when required argument has no value
	uninstallId = ""
	var testCmdBldr []string
	packageId := ""
	var testArgs []string
	isDryRun := false
	err := BuildConanUninstallCmd(&testCmdBldr, packageId, isDryRun, testArgs)
	if err == nil {
		t.Error("Expected error when 'id' is empty string, but error was nil.")
	}

	expectedErrMsg := UNINSTALL_ERR_MSG_BUILD_CMD_MISSING_PKG_ID
	if err != nil && !strings.EqualFold(err.Error(), expectedErrMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}

}

/*
Unit Test: validate success for getUninstallStatusFromOutput()
*/
func TestUninstall_getUninstallStatusFromOutput_Success(t *testing.T) {
	// 1. create sample of output from successfully uninstall command
	cmdStdoutStderr := `Remove summary:
	Local Cache
	  7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7: Removed recipe and all binaries`

	// 2. create pkg corresponding to output
	expectedPkgId := "7-zip/22.01@silabs/stable#9a91407b12ed13df39179d2328539ec7"
	var pkg ConanPkgRef
	pkg.load(expectedPkgId)

	installedPkgs := []ConanPkgRef{pkg}
	var output UninstallCmdOutput
	output.Errors = make([]string, 0)
	output.Uninstalled = make([]UninstalledPkg, 0)

	// 3. execute method to test behavior
	acutalStatus := getUninstallStatusFromOutput(cmdStdoutStderr, expectedPkgId, installedPkgs, &output)

	// 4. confirm success message is correct
	expectedStatus := "Success: Removed " + expectedPkgId
	if !strings.EqualFold(acutalStatus, expectedStatus) {
		t.Errorf("Status message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedStatus, acutalStatus)
	}
}

/*
Test TearDown: create and setup resources for tests
*/
func TestUninstall_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// =============== HELPER METHODS ==============

func Reset_Uninstall_Test_Global_Vars() {
	uninstallDryRun = false
	uninstallShowProgress = false
	uninstallId = ""

	TestUninstall_ProgressStdout_Logger.Reset()
	TestUninstall_ProgressStderr_Logger.Reset()

	TestUninstall_ErrorOutput = ""
	TestUninstall_SuccessOutput = ""
	TestUninstall_InstallPkgIds = ""
	TestUninstall_ConanCmdArgs_Enable = false
	TestUninstall_ConanCmdArgs_Arr = []string{}

	UninstallProgressStdoutWriters = []io.Writer{}
	UninstallProgressStderrWriters = []io.Writer{}

	TestUninstall_InstalledPkgs_Arr = []ConanPkgRef{}

	TestCommon_ReportExecuteCmdError_StdOutput = ""

}

func GetList_StdoutOutput_LocalCache_FourPkgs_NoOsArch() string {
	return `Found 3 pkg/version recipes matching * in local cache
{
"Local Cache": {
"doxygen/1.9.6@silabs/stable": {},
"ninja/1.12.1@silabs": {},
"simplicity-sdk/2024.12.0@silabs": {}
"simplicity-sdk/2024.12.1@silabs": {}
}
}`

}

func GetList_StdoutOutput_LocalCache_TwoPkgs_WithPropsOsArch() string {
	return `Found 2 pkg/version recipes matching */*@* in local cache
{
"Local Cache": {
 "gcc-arm-none-eabi/12.2.rel1@silabs": {
  "revisions": {
   "a2910f647691a3764cd3e48412673f25": {
    "timestamp": 1747431062.176555,
     "packages": {
      "522dcea5982a3f8a5b624c16477e47195da2f84f": {
       "info": {
        "settings": {
         "arch": "x86_64",
         "os": "Windows"
        }
       }
     }
    }
   }
  }
},
"simplicity-sdk/2025.6.2@silabs": {
 "revisions": {
  "004b8ea597d0fa0948a4ead98a6ef0e9": {
   "timestamp": 1760128190.799934,
    "packages": {
     "9dac02514ee82df6dd58151c0c1905d99b7fbc42": {
      "info": {
       "options": {
        "commit": "9932cb11b84037b7dea086bb375cb1a039134507",
        "compatibleVersion": "ANY",
        "packageType": "sdk",
        "releaseNotesUrl": "https://github.com/SiliconLabs/simplicity_sdk/releases/tag/v2025.6.2",
        "sdkLtsTag": "2025.6.2",
        "sdkLtsTags": "['2025.6.2']",
        "subPackage": "False"
       }
      }
     }
    }
   }
  }
}
}
}`

}

func SetUp_InstalledPkgs_ForTests() {
	installedPkgIds := []string{
		"7-zip/22.01@silabs/stable",
		"doxygen/1.9.6@silabs/stable",
		"gcc-arm-none-eabi/12.2.rel1@silabs/latest",
		"matter_extension/2.5.0@silabs",
		"ninja/1.12.1@silabs",
		"simplicity-sdk/2024.12.0@silabs",
		"simplicity-sdk/2024.12.1@silabs",
		"wiseconnect/3.4.0@silabs",
	}

	for _, expectedPkgId := range installedPkgIds {
		var installedPkg ConanPkgRef
		installedPkg.load(expectedPkgId)
		TestUninstall_InstalledPkgs_Arr = append(TestUninstall_InstalledPkgs_Arr, installedPkg)
	}
}
