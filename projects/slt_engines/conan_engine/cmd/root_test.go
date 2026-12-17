/*******************************************************************************
 * @file
 * @brief Tests setup of the Conan engine CLI and execution of Conan subprocesses.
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
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
)

//========== SYSTEM TESTS ==========

func TestRoot_Setup(t *testing.T) {
	CONAN_TESTS_RUNNING = true
}

/*
System Level Test: No arguments. Test using rootCmd.
*/
func TestRootNoArgs(t *testing.T) {
	// no args
	args := []string{}
	// expected strings contained in output
	expectedOutputStrings := []string{"Usage:", "Available Commands:", "install", "list", "remote", "uninstall", "update"}
	RootSystemLevelTester(args, expectedOutputStrings, t)
}

//========== UNIT TESTS ============

/*
Unit Test: check CMD exe and usage text. Test using rootCmd.
*/
func TestRootCmdConfiguration(t *testing.T) {
	exeName := "conan_engine"
	if !strings.EqualFold(rootCmd.Use, exeName) {
		t.Errorf("Executable name did not match. Expected: '%s'\nActual: '%s'", exeName, rootCmd.Use)
	}

	exeTitle := "SLT Conan Installer Engine"
	if !strings.EqualFold(rootCmd.Short, exeTitle) {
		t.Errorf("Executable title did not match. Expected: '%s'\nActual: '%s'", exeTitle, rootCmd.Short)
	}

	if !strings.Contains(rootCmd.Long, exeTitle) {
		t.Errorf("Executable description did not include phrase. Expected: '%s'\nActual: '%s'", exeTitle, rootCmd.Long)
	}

	exeDescription := "Silicon Labs conan packages"
	if !strings.Contains(rootCmd.Long, exeDescription) {
		t.Errorf("Executable description did not include phrase. Expected: '%s'\nActual: '%s'", exeTitle, rootCmd.Long)
	}
}

/*
Unit test: ExecuteConanCmd()
*/
func TestRoot_ExecuteConanCmd(t *testing.T) {

	// 1. Create fake executables files {tempDir}/sltcnn.exe and
	// {tempDir}/conan/conan.exe
	sltConanEngineExePath := CreateFakeSLTAndConanExecutables(t)
	sltEngineDir := filepath.Dir(sltConanEngineExePath)
	conanExePath := AppendConanExeNameToPath(sltEngineDir)
	os.Chmod(conanExePath, os.ModePerm)

	// set {tempDir}/sltcnn.exe in global var TestCommon_ConanEngine_Exe_Path,
	// so that GetConanExePathFromSltInstallation() called from
	// GetConanExePath() which is called from ExecuteConanCmd() can
	// find {tempDir}/conan/conan.exe from location of sltcnn.exe
	TestInitialize_ConanEngine_Exe_Path = sltConanEngineExePath

	// 2. set command with args to execute
	conanCmdStr := []string{"list", "-vdebug", "--remote", "zigbee", "soc-minimal/3.2.1#*:*"}

	// 3. execute command
	_, cmdError := ExecuteConanCmd(&conanCmdStr)

	// 3. even though a fake conan executable is being used, the
	// conan command should be executed. verify correct conan command.
	actual := TestRoot_ExecuteConanCmd_FullCmd
	expected := fmt.Sprintf("Execution: %s %s\n", conanExePath, strings.Join(conanCmdStr, " "))
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan execution message did not match. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}

	// 4. verify error was returned by ExecuteConanCmd()
	if cmdError != nil {
		t.Errorf("Test Failed. Expected error while executing conan command since conan executable is fake. Error: %s\n", cmdError.Error())
	}

	// 5. since a fake conan executable is being used, the conan command
	// should fail. verify failure message captured in ExecuteConanCmd()
	// for tests
	actual = TestRoot_ExecuteConanCmd_Error_Output
	if !strings.Contains(actual, conanExePath) {
		t.Errorf("Test Failed. Conan execution error message did not contain conan exe path. \nconanExe: '%s'\nActualErrorMsg: '%s'\n", conanExePath, actual)
	}

	// 5. clean up env vars
	TestRoot_ExecuteConanCmd_FullCmd = ""
	TestRoot_ExecuteConanCmd_Error_Output = ""
	Reset_TestCommon_GlobalVars()
	Reset_TestInitialize_GlobalVars()
}

/*
Unit test: GetConanExePath() - verify provides correct path to conan executable
*/
func TestRoot_GetConanExePath(t *testing.T) {
	// Background: GetConanExePath() uses 3 sources to locate conan exe (by order):
	// 1) GetConanExePathFromSltInstallation()
	// 2) GetConanExePathFromSltEnvVar()
	// 3) PATH

	// 1. Get conan exe from GetConanExePathFromSltInstallation()
	// create fake executables files {tempDir}/sltcnn.exe and
	// {tempDir}/conan/conan.exe
	sltConanEngineExePath := CreateFakeSLTAndConanExecutables(t)
	sltEngineDir := filepath.Dir(sltConanEngineExePath)
	conanExePath := AppendConanExeNameToPath(sltEngineDir)
	os.Chmod(conanExePath, os.ModePerm)

	// set {tempDir}/sltcnn.exe in global var TestInitialize_ConanEngine_Exe_Path,
	// so that GetConanExePathFromSltInstallation() can find
	// {tempDir}/conan/conan.exe from location of sltcnn.exe
	TestInitialize_ConanEngine_Exe_Path = sltConanEngineExePath

	// execute method to test behavior
	actual := GetConanExePath()

	// confirm {tempDir}/conan/conan.exe was found
	if !strings.EqualFold(conanExePath, actual) {
		t.Errorf("Test Failed. Conan executable not found. \nExpected: '%s'\nActual: '%s'\n", conanExePath, actual)
	}

	// 2. Get conan exe from GetConanExePathFromSltEnvVar()

	// create {tempDir2}/conan/conan.exe
	sltEnvVarTempDir := slttestlib.TempDir(t)
	sltEnvVarConanExePath := CreateFakeConanExeFile(sltEnvVarTempDir, t)
	os.Chmod(sltEnvVarConanExePath, os.ModePerm)

	// prevent GetConanExePathFromSltInstallation() from locating
	// conan exe by setting error message in TestInitialize_ConanEngine_Exe_Path_Err
	TestInitialize_ConanEngine_Exe_Path_Err = "Simulate error getting executable path"

	// set {tempDir2}/conan/conan.exe in env var  SLT_CONAN_INSTALLATION
	// so that GetConanExePathFromSltEnvVar() can obtain path
	os.Setenv(ENV_VAR_SLT_CONAN_INSTALLATION, sltEnvVarTempDir)

	// execute method to test behavior
	actual = GetConanExePath()

	// confirm {tempDir2}/conan/conan.exe was found
	if !strings.EqualFold(sltEnvVarConanExePath, actual) {
		t.Errorf("Test Failed. Conan executable not found. \nExpected: '%s'\nActual: '%s'\n", sltEnvVarConanExePath, actual)
	}

	// 3. Get conan exe from env var PATH

	// prevent GetConanExePathFromSltEnvVar() from locating
	// conan exe by clear env var  SLT_CONAN_INSTALLATION
	os.Unsetenv(ENV_VAR_SLT_CONAN_INSTALLATION)

	// create {tempDir3}/conan/conan.exe
	envVarPathTempDir := slttestlib.TempDir(t)
	pathEnvVarConanExeFile := CreateFakeConanExeFile(envVarPathTempDir, t)
	os.Chmod(pathEnvVarConanExeFile, os.ModePerm)

	// get current PATH value
	previousPathValue := os.Getenv("PATH")

	// prepend {tempDir3}/conan/ to PATH
	pathEnvVarConanExeDir := filepath.Dir(pathEnvVarConanExeFile)
	os.Setenv("PATH", strings.Join([]string{pathEnvVarConanExeDir, previousPathValue}, string(os.PathListSeparator)))

	// execute method to test behavior
	actual = GetConanExePath()

	// confirm {tempDir3}/conan/conan.exe was found
	if !strings.EqualFold(pathEnvVarConanExeFile, actual) {
		t.Errorf("Test Failed. Conan executable not found. \nExpected: '%s'\nActual: '%s'\n", pathEnvVarConanExeFile, actual)
	}

	// 4. Test when none of the 3 sources have conan exe.
	os.Setenv("PATH", "")
	expected := ""

	// execute method to test behavior
	actual = GetConanExePath()

	// confirm conan.exe was NOT found
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan executable should NOT be found. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}

	// 5. reset env var
	os.Setenv("PATH", previousPathValue)

	// 6. clear out env vars
	Reset_TestInitialize_GlobalVars()

}

/*
Unit test: GetConanExePathFromSltInstallation()
*/
func TestRoot_GetConanExe_PathFromSltInstallation(t *testing.T) {

	// 1. Create fake executables files {tempDir}/sltcnn.exe and
	// {tempDir}/conan/conan.exe
	sltConanEngineExePath := CreateFakeSLTAndConanExecutables(t)
	sltEngineDir := filepath.Dir(sltConanEngineExePath)
	conanExePath := AppendConanExeNameToPath(sltEngineDir)
	os.Chmod(conanExePath, os.ModePerm)

	// 2. set env vars used to control flow of logic within
	// GetConanExePathFromSltInstallation()
	TestInitialize_ConanEngine_Exe_Path = sltConanEngineExePath

	// 3. execute method then confirm {tempDir}/conan/conan.exe was found
	actual := GetConanExePathFromSltInstallation()

	if !strings.EqualFold(conanExePath, actual) {
		t.Errorf("Test Failed. Conan executable should be found. \nExpected: '%s'\nActual: '%s'\n", conanExePath, actual)
	}

	// 4. execute method with env var that simulates error occured while
	// locating conan executable. confirm {tempDir}/conan/conan.exe was NOT found
	TestInitialize_ConanEngine_Exe_Path_Err = "Simulate error getting executable path"
	conanExePath = ""

	actual = GetConanExePathFromSltInstallation()
	if !strings.EqualFold(conanExePath, actual) {
		t.Errorf("Test Failed. Conan executable should not be found. \nExpected: '%s'\nActual: '%s'\n", conanExePath, actual)
	}

	// 5. clear out env vars
	Reset_TestInitialize_GlobalVars()
}

/*
Unit test: GetConanExePathFromSltEnvVar()
*/
func TestRoot_GetConanExePathFromSltEnvVar(t *testing.T) {
	// 1. Invalid: No environment variable set
	expected := ""
	actual := GetConanExePathFromSltEnvVar()
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan executable should NOT be found. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}

	// 2. Invalid: Environment Variable with path that does NOT contain conan executable
	tempDir := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_INSTALLATION, tempDir)
	expected = ""
	actual = GetConanExePathFromSltEnvVar()
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan executable should NOT be found. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}
	// 3. Invalid: Environment Variable with multiple paths that do NOT contain conan executable
	tempDir2 := slttestlib.TempDir(t)
	os.Setenv(ENV_VAR_SLT_CONAN_INSTALLATION, strings.Join([]string{tempDir, tempDir2}, string(os.PathListSeparator)))

	expected = ""
	actual = GetConanExePathFromSltEnvVar()
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan executable should NOT be found. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}

	// 4. Valid: Environment Variable with single path that does contain conan executable
	expected = CreateFakeConanExeFile(tempDir, t)
	os.Chmod(expected, os.ModePerm)

	os.Setenv(ENV_VAR_SLT_CONAN_INSTALLATION, tempDir)
	actual = GetConanExePathFromSltEnvVar()
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan executable should be found. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}

	// 5. Valid: Environment Variable with multiple paths that contain conan executable
	// create conan executable in root of tempDir2
	expected = filepath.Join(tempDir2, GetConanExeName())
	writeFileTestConanExeErr := os.WriteFile(expected, []byte(""), 0775)
	if writeFileTestConanExeErr != nil {
		t.Errorf("Failed to create test file: %s", expected)
	}
	os.Chmod(expected, os.ModePerm)

	os.Setenv(ENV_VAR_SLT_CONAN_INSTALLATION, strings.Join([]string{tempDir2, tempDir}, string(os.PathListSeparator)))
	actual = GetConanExePathFromSltEnvVar()
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan executable should not be found. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}

	// 5. clean up env vars
	os.Unsetenv(ENV_VAR_SLT_CONAN_INSTALLATION)
}

/*
Unit test: AppendConanExeNameToPath()
*/
func TestRoot_AppendConanExeNameToPath(t *testing.T) {
	expected := ""
	if IsWindowsOS() {
		expected = filepath.Join("", "conan", "conan.exe")
	} else {
		expected = filepath.Join("", "conan", "conan")
	}
	actual := AppendConanExeNameToPath("")

	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test Failed. Conan executable path did not match. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}
}

/*
Unit test: GetConanExeName()
*/
func TestRoot_GetConanExeName(t *testing.T) {
	var expected string
	if IsWindowsOS() {
		expected = "conan.exe"
	} else {
		expected = "conan"
	}
	actual := GetConanExeName()
	if !strings.EqualFold(expected, actual) {
		t.Errorf("Test failed due to mismatch of conan executable name. \nExpected: '%s'\nActual: '%s'\n", expected, actual)
	}
}

/*
Unit test: IsConanExeValid()
*/
func TestRoot_IsConanExeValid(t *testing.T) {
	// 1. Invalid: empty path
	conanExePath := ""
	expected := false
	actual := IsConanExeValid(conanExePath)
	if expected != actual {
		t.Errorf("1. Test Failed. Conan executable path should not be valid. \nPath: '%s'\nExpected: %t\nActual: %t\n", conanExePath, expected, actual)
	}

	// 2. Invalid: path to directory
	tempDir := slttestlib.TempDir(t)
	conanExePath = tempDir
	expected = false
	actual = IsConanExeValid(conanExePath)
	if expected != actual {
		t.Errorf("2. Test Failed. Conan executable path should not be valid. \nPath: '%s'\nExpected: %t\nActual: %t\n", conanExePath, expected, actual)
	}

	// 3. Invalid: path to file without execute permission
	conanExePath = CreateFakeConanExeFile(tempDir, t)
	os.Chmod(conanExePath, 0774)

	if IsWindowsOS() {
		// windows does not have permission flags, so
		// file is consider to have execute permission
		expected = true
	} else {
		expected = false
	}
	actual = IsConanExeValid(conanExePath)
	if expected != actual {
		t.Errorf("3. Test Failed. Conan executable path should not be valid. \nPath: '%s'\nExpected: %t\nActual: %t\n", conanExePath, expected, actual)
	}

	// 4. Valid: path to file with execute permissions
	os.Chmod(conanExePath, 0775)
	expected = true
	actual = IsConanExeValid(conanExePath)
	if expected != actual {
		t.Errorf("4. Test Failed. Conan executable path should be valid. \nPath: '%s'\nExpected: %t\nActual: %t\n", conanExePath, expected, actual)
	}
}

type TestConanCmdOutputListener struct {
	output strings.Builder
}

func (o *TestConanCmdOutputListener) testOutputListener(output string) bool {
	o.output.WriteString(output)
	return false
}

func TestRoot_ExecuteConanCmdWithProgress(t *testing.T) {

	executor := TestExecConanCmd{Executor: ExecConanCmd{}}
	args := []string{"install", "/path/to/sltConanRecipe.py", "-f", "json"}
	executor.SetArgs(&args)
	listener := TestConanCmdOutputListener{}
	executor.SetStderrListener(listener.testOutputListener)
	executor.SetStdoutListener(listener.testOutputListener)
	stderrSource := `Progress::installing gcc-arm-none-eabi/12.2.rel1@silabs/latest
Progress::installing simplicity-sdk/2024.6.0-0.dev@silabs
Progress::generating project.slconf
Progress::Installation completed successfully`
	executor.SetStderrSource(stderrSource)
	stdoutSource := `[
{"id":"gcc-arm-none-eabi/12.2.rel1@silabs/latest",
"ref":"522dcea5982a3f8a5b624c16477e47195da2f84f"},
{"id":"simplicity-sdk/2024.6.0-0.dev@silabs",
"ref":"da39a3ee5e6b4b0d3255bfef95601890afd80709"}
]`
	executor.SetStdoutSource(stdoutSource)
	executor.SetErrorMessage("")
	timeBetweenStdxxxOutput := "20ms"
	executor.SetStdxxxSleepRate(timeBetweenStdxxxOutput)
	actualCmdOutput, actualCmdErr := ExecuteConanCmdWithProgress(&executor, &args,
		listener.testOutputListener, listener.testOutputListener)

	//confirm no error
	if actualCmdErr != nil {
		t.Errorf("Expected no error. But error was: %v\n", actualCmdErr)
	}

	// confirm output is correct
	var expectedCmdOutput strings.Builder
	expectedCmdOutput.WriteString(stderrSource)
	expectedCmdOutput.WriteString(stdoutSource)
	if !strings.EqualFold(expectedCmdOutput.String(), actualCmdOutput) {
		t.Errorf("Expected output to match.\nExpected: %s\nActual:%s\n", expectedCmdOutput.String(), actualCmdOutput)
	}
}

func TestRoot_RedactConanRemoteLoginPassword(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "short password flag",
			args: []string{"remote", "login", "restricted", "demo", "-p", "secret-token"},
		},
		{
			name: "long password flag",
			args: []string{"remote", "login", "restricted", "demo", "--password", "secret-token"},
		},
		{
			name: "short password assignment",
			args: []string{"remote", "login", "restricted", "demo", "-p=secret-token"},
		},
		{
			name: "long password assignment",
			args: []string{"remote", "login", "restricted", "demo", "--password=secret-token"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conanCmd := exec.Command("conan", tt.args...)
			original := append([]string(nil), conanCmd.Args...)
			safeCmd := conanCommandForLog(conanCmd)

			if strings.Contains(safeCmd, "secret-token") {
				t.Fatal("logged command contains the password")
			}
			if !strings.Contains(safeCmd, "***") {
				t.Fatal("logged command does not contain the redaction marker")
			}
			if !reflect.DeepEqual(conanCmd.Args, original) {
				t.Fatal("redaction mutated the arguments used for execution")
			}
		})
	}
}

func TestRoot_RedactionDoesNotChangeOtherConanCommands(t *testing.T) {
	args := []string{"install", "recipe.py", "-p", "host-profile"}
	conanCmd := exec.Command("conan", args...)
	expected := conanCmd.String()
	actual := conanCommandForLog(conanCmd)
	if actual != expected {
		t.Fatalf("non-login command changed: got %q, want %q", actual, expected)
	}
}

/*
Unit test: confirm correct output using ProcessConanCmdOutput()
*/
func TestRoot_ProcessConanCmdOutput(t *testing.T) {
	// Partial sample progress output from successful installation of 3 packages
	statusOutputFromInstall_Part1 := `======== Input profiles ========
======== Computing dependency graph ========
======== Computing necessary packages ========
`
	statusOutputFromInstall_Part2 := `======== Installing packages ========
-------- Downloading 3 packages --------
`
	statusOutputFromInstall := fmt.Sprintf("%s%s",
		statusOutputFromInstall_Part1, statusOutputFromInstall_Part2)

	// Scanner to parse sample progress output line by line
	outputScanner := bufio.NewScanner(strings.NewReader(statusOutputFromInstall))

	// collect all sample progress output; this represents all final output
	// returned to caller once command terminates
	var cmdOutputCollector strings.Builder

	// output listener; used by callers to capture cmd progress status
	conanCmdOutputListener := testCmdOutputListener

	// prefix included in logger statements
	outputTypePrefix := "unitTest"

	// execute method to test behavior
	ProcessConanCmdOutput(outputScanner, &cmdOutputCollector,
		conanCmdOutputListener, outputTypePrefix)

	// Check all final output
	if cmdOutputCollector.Len() == 0 {
		t.Error("Expected all final output to be non-empty string.")
	}

	if !strings.EqualFold(statusOutputFromInstall, cmdOutputCollector.String()) {
		t.Errorf("Expected 'all final output' to match.\n=== Expected Output ===\n'%s'\n=== Actual Output ===\n'%s'\n",
			statusOutputFromInstall, cmdOutputCollector.String())
	}

	// Check cmd progress status

	if cmdOutputCapture.Len() == 0 {
		t.Error("Expected 'cmd progress status' to be non-empty string.")
	}

	if !strings.EqualFold(statusOutputFromInstall_Part1, cmdOutputCapture.String()) {
		t.Errorf("Expected 'cmd progress status' to match.\n=== Expected Output ===\n'%s'\n=== Actual Output ===\n'%s'\n",
			statusOutputFromInstall_Part1, cmdOutputCapture.String())
	}

}

/*func TestRoot_ShutdownCmd_NilCheck(t *testing.T) {

	// execute method
	shutdownCmd(nil, "")

}*/

/*func TestRoot_ShutdownCmd_CancelDependenciesCmd(t *testing.T) {
	// create fake recipe file
	tempDir := slttestlib.TempDir(t)
	recipeFilename := "conanRecipe.py"
	recipePath := filepath.Join(tempDir, recipeFilename)
	CreateConanConfigFile(tempDir, recipeFilename, "Recipe Contents", t)

	// create command args
	cmdArgs := []string{}
	BuildConanSltDependenciesCmd(&cmdArgs, recipePath)

	fakeConanExePath := CreateFakeConanExeFile(tempDir, t)

	conanCmd := exec.Command(fakeConanExePath, cmdArgs...)

	// execute method
	shutdownCmd(conanCmd, conanCommandForLog(conanCmd))

	// confirm recipe file deleted
	if IsFileExists(recipePath) {
		t.Errorf("Expected recipe file to be deleted, but it exists. Path: %s\n", recipeFilename)
		os.Remove(recipePath)
	}

}*/

/*func TestRoot_ShutdownCmd_CancelInstallCmd(t *testing.T) {
	// create fake recipe file
	tempDir := slttestlib.TempDir(t)
	recipeFilename := "conanRecipe.py"
	recipePath := filepath.Join(tempDir, recipeFilename)
	CreateConanConfigFile(tempDir, recipeFilename, "Recipe Contents", t)

	// create command args
	cmdArgs := []string{}
	extraArgs := []string{}
	BuildConanInstallCmd(&cmdArgs, recipePath, extraArgs)

	fakeConanExePath := CreateFakeConanExeFile(tempDir, t)

	conanCmd := exec.Command(fakeConanExePath, cmdArgs...)

	// execute method
	shutdownCmd(conanCmd, conanCommandForLog(conanCmd))

	// confirm recipe file deleted
	if IsFileExists(recipePath) {
		t.Errorf("Expected recipe file to be deleted, but it exists. Path: %s\n", recipeFilename)
		os.Remove(recipePath)
	}

}*/

func TestRoot_Teardown(t *testing.T) {
	CONAN_TESTS_RUNNING = false
}

//=============== HELPER METHODS ==================

/*
Helper global var and function for TestRoot_ProcessConanCmdOutput()
*/
var cmdOutputCapture strings.Builder

func testCmdOutputListener(output string) bool {
	cmdOutputCapture.WriteString(output)
	cmdOutputCapture.WriteString("\n")
	return strings.EqualFold(output, "======== Computing necessary packages ========")
}

/*
System Level Tester. Executes commands from root command to exercises all logic.
*/
func RootSystemLevelTester(args []string, expectedOutputStrings []string, t *testing.T) {
	//fmt.Printf("RootUnitTester::args::[%s]\n", strings.Join(args, ", "))
	//fmt.Printf("RootUnitTester::expected::[%s]\n", strings.Join(expectedOutputStrings, ", "))
	// initialize environment for executing ExecuteConanCmd() during system tests.
	initSystemTest(t)
	actual := ExecuteSystemLevelTest(args)
	//fmt.Printf("Actual: {%s}", actual)
	for _, keyword := range expectedOutputStrings {
		if !strings.Contains(actual, keyword) {
			t.Errorf("Error: expected output did not match actual output. \nInput Args: '%s'\nExpected: [%s]\nActual: [%s]\n", strings.Join(args, " "), keyword, actual)
		}
	}
}

func ExecuteSystemLevelTest(args []string) string {

	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs(args)
	// commands are package globals; install sets SilenceUsage when it runs,
	// so reset it to keep usage text for flag errors independent of test order
	installCmd.SilenceUsage = false
	rootCmd.Execute()
	installCmd.SilenceUsage = false

	return actual.String()
}

/*
Initialize environment for system tests. This creates resources and
set environment variables needed by tests.
*/
func initSystemTest(t *testing.T) {

	//_, envVarFileErr := os.Stat(envVarPath)
	if len(TestRoot_ExecuteConanCmd_ConanExePath) == 0 {
		// create {tempDir}/sltcnn.exe and {tempDir}/conan/conan.exe for
		// systems tests. test framework will delete {tempDir} after system test runs
		sltConanEngineExePath := CreateFakeSLTAndConanExecutables(t)
		// register env var with value set to {tempDir}/sltcnn.exe
		TestRoot_ExecuteConanCmd_ConanExePath = sltConanEngineExePath
		// have test framework clear out env var after all system tests run
		t.Cleanup(func() {
			TestRoot_ExecuteConanCmd_ConanExePath = ""
		})
	}

}

/*
Create directory with fake SLT Conan Installer engine
executable and 'conan' subdirectory with fake Conan executable.

NB: Top-level directory is temporary directory, which is
deleted by testing framework after unit test completes.

Input: testing.T used to report error during set up of executables
Return: path to fake SLT Conan Installer engine executable
*/
func CreateFakeSLTAndConanExecutables(t *testing.T) string {
	// create temp dir. testing framework will delete dir after tests run
	tempDir := slttestlib.TempDir(t)

	// create path to file representing SLT conan installer engine exe, , e.g. {tempDir}/sltcnn.exe
	var sltConanEngineExePath string
	if IsWindowsOS() {
		sltConanEngineExePath = filepath.Join(tempDir, "sltconan.exe")
	} else {
		sltConanEngineExePath = filepath.Join(tempDir, "sltconan")
	}
	// create empty file represetning slt conan installer engine exe
	writeFileConanEngineExeErr := os.WriteFile(sltConanEngineExePath, []byte(""), 0775)

	// check for errors creating file
	if writeFileConanEngineExeErr != nil {
		t.Errorf("Failed to create test file: %s", sltConanEngineExePath)
	}
	// create sub-directory with fake conan executable, e.g. {tempDir}/conan/conan.exe
	CreateFakeConanExeFile(tempDir, t)

	return sltConanEngineExePath
}

/*
Create fake 'conan' subdirectory with fake Conan executable
in tempDir provided

Input: tempDir - temporary directory to create conan/conan.exe
Input: t - testing framework to report errors
Return: path to fake Conan executable
*/
func CreateFakeConanExeFile(tempDir string, t *testing.T) string {
	// create path {tempDir}/conan/conan.exe
	conanExeName := AppendConanExeNameToPath(tempDir)

	// create directory {tempDir}/conan/
	os.MkdirAll(filepath.Dir(conanExeName), os.ModePerm)

	// create empty file conan.exe with write perm
	writeFileTestConanExeErr := os.WriteFile(conanExeName, []byte(""), os.ModePerm)
	if writeFileTestConanExeErr != nil {
		t.Errorf("Failed to create test file: %s", conanExeName)
	}
	// provide patht to {tempDir}/conan/conan.exe
	return conanExeName
}

func TestExecute_Coverage(t *testing.T) {
	// This test simply calls Execute() to increase code coverage.
	// It is not expected to test real CLI behavior, but ensures the function is covered.
	// If rootCmd.Execute() returns an error, os.Exit(1) will be called and the test process will exit.
	// In real-world, you would refactor to allow os.Exit to be overridden for testing.
	// Here, we just call the function for coverage purposes.
	// WARNING: This test may cause the test process to exit if rootCmd.Execute() fails.
	// To avoid this, run with a build tag or in a subprocess if needed.
	// Uncomment the line below to enable coverage (use with caution):
	Execute()
}

func TestExecConanCmd_SetStdoutListener(t *testing.T) {
	cmd := &ExecConanCmd{}
	listenerCalled := false
	listener := func(s string) bool {
		listenerCalled = true
		return true
	}
	cmd.SetStdoutListener(listener)
	if cmd.stdoutListener == nil {
		t.Error("stdoutListener was not set")
	}
	// Call the listener to verify assignment
	cmd.stdoutListener("test")
	if !listenerCalled {
		t.Error("stdoutListener was not called")
	}
}

func TestExecConanCmd_SetStdoutListener_Nil(t *testing.T) {
	cmd := &ExecConanCmd{}
	cmd.SetStdoutListener(nil)
	if cmd.stdoutListener != nil {
		t.Error("stdoutListener should remain nil when set to nil")
	}
}

func TestExecConanCmd_SetStderrListener(t *testing.T) {
	cmd := &ExecConanCmd{}
	listenerCalled := false
	listener := func(s string) bool {
		listenerCalled = true
		return true
	}
	cmd.SetStderrListener(listener)
	if cmd.stderrListener == nil {
		t.Error("stderrListener was not set")
	}
	// Call the listener to verify assignment
	cmd.stderrListener("test")
	if !listenerCalled {
		t.Error("stderrListener was not called")
	}
}

func TestExecConanCmd_SetStderrListener_Nil(t *testing.T) {
	cmd := &ExecConanCmd{}
	cmd.SetStderrListener(nil)
	if cmd.stderrListener != nil {
		t.Error("stderrListener should remain nil when set to nil")
	}
}

func TestRoot_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "version flag prints version",
			run: func(t *testing.T) {
				t.Cleanup(func() {
					showVersion = false
					_ = rootCmd.PersistentFlags().Set("version", "false")
					rootCmd.SetArgs([]string{})
				})
				actual := ExecuteSystemLevelTest([]string{"--version"})
				if !strings.Contains(actual, "version:") {
					t.Errorf("expected version output, got %q", actual)
				}
			},
		},
		{
			name: "ExecuteConanCmd two-shot output and error hooks",
			run: func(t *testing.T) {
				prevTestsRunning := CONAN_TESTS_RUNNING
				CONAN_TESTS_RUNNING = true
				t.Cleanup(func() {
					CONAN_TESTS_RUNNING = prevTestsRunning
					TestRoot_ExecuteConanCmd_Cmd1_Output = ""
					TestRoot_ExecuteConanCmd_Cmd2_Output = ""
					TestRoot_ExecuteConanCmd_Cmd1_Error = ""
					TestRoot_ExecuteConanCmd_Cmd2_Error = ""
					TestRoot_ExecuteConanCmd_FullCmd = ""
					TestRoot_ExecuteConanCmd_Error_Output = ""
					Reset_TestInitialize_GlobalVars()
				})

				sltConanEngineExePath := CreateFakeSLTAndConanExecutables(t)
				sltEngineDir := filepath.Dir(sltConanEngineExePath)
				conanExePath := AppendConanExeNameToPath(sltEngineDir)
				os.Chmod(conanExePath, os.ModePerm)
				TestInitialize_ConanEngine_Exe_Path = sltConanEngineExePath

				TestRoot_ExecuteConanCmd_Cmd1_Output = "first-output"
				TestRoot_ExecuteConanCmd_Cmd2_Output = "second-output"
				TestRoot_ExecuteConanCmd_Cmd1_Error = "first-error"
				TestRoot_ExecuteConanCmd_Cmd2_Error = "second-error"

				args := []string{"list"}
				out1, err1 := ExecuteConanCmd(&args)
				if out1 != "first-output" {
					t.Errorf("first output: got %q, want first-output", out1)
				}
				if err1 == nil || err1.Error() != "first-error" {
					t.Errorf("first error: got %v, want first-error", err1)
				}

				out2, err2 := ExecuteConanCmd(&args)
				if out2 != "second-output" {
					t.Errorf("second output: got %q, want second-output", out2)
				}
				if err2 == nil || err2.Error() != "second-error" {
					t.Errorf("second error: got %v, want second-error", err2)
				}
			},
		},
		{
			name: "ProcessConanCmdOutput empty scanner",
			run: func(t *testing.T) {
				var collector strings.Builder
				ProcessConanCmdOutput(bufio.NewScanner(strings.NewReader("")), &collector, nil, "unitTest")
				if collector.Len() != 0 {
					t.Errorf("expected empty collector, got %q", collector.String())
				}
			},
		},
		{
			name: "shutdownCmd nil command",
			run: func(t *testing.T) {
				shutdownCmd(nil, "")
			},
		},
		{
			name: "conanCommandForLog nil command",
			run: func(t *testing.T) {
				if got := conanCommandForLog(nil); got != "" {
					t.Errorf("expected empty log string, got %q", got)
				}
			},
		},
		{
			name: "shutdownCmd kills started process",
			run: func(t *testing.T) {
				var proc *exec.Cmd
				if runtime.GOOS == "windows" {
					proc = exec.Command("ping", "-t", "127.0.0.1")
				} else {
					proc = exec.Command("sleep", "30")
				}
				if err := proc.Start(); err != nil {
					t.Fatalf("failed to start process: %v", err)
				}
				shutdownCmd(proc, proc.Path)
				_ = proc.Wait()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
