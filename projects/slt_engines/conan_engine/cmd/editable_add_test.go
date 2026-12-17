/*******************************************************************************
 * @file
 * @brief Tests registration of a Conan package from a local working directory.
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

package cmd

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestEditableAdd_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableAdd_SystemTest_Success_AddEditablePkg(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe register --id bt_mesh/1.0.0@silabs --path /path/to/conan/pkg/bt_mesh/conanfile.py --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) editable add --name bt_mesh --version 1.0.0 --user silabs /path/to/bt_mesh/conanfile.py
	//  3) report results
	packageId := "bt_mesh/1.0.0@silabs"
	packagePath := slttestlib.TempDir(t)

	// SETUP: Setup input arguments
	TestEditableAddCmdArgs = &EditableAddCmdArgs{
		Id:                 packageId,
		ReleaseStream:      "",
		Path:               packagePath,
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := "{}"
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "list", "--format", "json"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	// EXECUTOR OUTPUT #2: set output for simulated execution of {conan.exe editable add <args>}
	stdoutSimulatedOutput2 := ""
	stderrSimulatedOutput2 := fmt.Sprintf(`Connecting to remote 'public-conan-silabs-net' anonymously
Connecting to remote 'studio-conan-development' anonymously
Connecting to remote 'gsdk-conan-development' anonymously
silabs_package_assistant/1.7.0@silabs: Not found in local cache, looking in remotes...
silabs_package_assistant/1.7.0@silabs: Checking remote: public-conan-silabs-net
silabs_package_assistant/1.7.0@silabs: Checking remote: studio-conan-development
silabs_package_assistant/1.7.0@silabs: Checking remote: gsdk-conan-development
silabs_package_assistant/1.7.0@silabs: Downloaded recipe revision 0de4f308536006273c1fce18892ce549bd1cf316
Reference '%s' in editable mode`, packageId)
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"editable", "add", "--name", "bt_mesh", "--version", "1.0.0", "--user", "silabs", packagePath}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		nil,
		nil,
		nil,
		nil)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "add", "--id", packageId, "--path",
		packagePath, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Success Output
	packagePath = normalizeEditablePkgPath(packagePath)
	if IsWindowsOS() {
		packagePath = strings.ReplaceAll(packagePath, "\\", "\\\\")
	}
	expectedSuccessOutput := fmt.Sprintf(`[
  {
    "id": "bt_mesh",
    "version": "1.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  }
]`, packagePath, packageId)
	if TestEditableAddCmdArgs.TestSuccessOutput != expectedSuccessOutput {
		t.Errorf("Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, TestEditableAddCmdArgs.TestSuccessOutput)
	}

	// Progress
	expectedProgressOutput := fmt.Sprintf(`Progress::Initialize Conan Home directory
Progress::silabs_package_assistant/1.7.0@silabs: Downloaded recipe revision 0de4f308536006273c1fce18892ce549bd1cf316
Progress::Success! Reference '%s' in editable mode
Progress::DONE
`, packageId)
	actualProgressOutput := TestEditableAddCmdArgs.TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n", expectedProgressOutput, actualProgressOutput)
	}

	// Error
	if TestEditableAddCmdArgs.TestErrorOutput != "collect error output" {
		t.Errorf("Unexpected error content. Error: '%v'\n", TestEditableAddCmdArgs.TestErrorOutput)
	}
	EditableAddProgressStdoutWriters = []io.Writer{}
	EditableAddProgressStdoutWriter = nil
	TestEditableAddCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableAdd_SystemTest_Warn_DuplicatePkg_SameIdPath(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe register --id bt_mesh/1.0.0@silabs --path /path/to/conan/pkg/bt_mesh/conanfile.py --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) detect duplicate existing editable package with same ID and path
	//  3) report results
	packageId := "bt_mesh/1.0.0@silabs"
	packagePath := slttestlib.TempDir(t)
	expectedPackagePath := normalizeEditablePkgPath(packagePath)
	if IsWindowsOS() {
		expectedPackagePath = strings.ReplaceAll(packagePath, "\\", "\\\\")
	}

	// SETUP: Setup input arguments
	TestEditableAddCmdArgs = &EditableAddCmdArgs{
		Id:                 packageId,
		ReleaseStream:      "",
		Path:               packagePath,
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := fmt.Sprintf(`{
"%s": {
"path": "%s",
"output_folder": null
}
}`, packageId, expectedPackagePath)

	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "list", "--format", "json"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "add", "--id", packageId, "--path",
		packagePath, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Output
	expectedSuccessOutput := "collect success output"
	if TestEditableAddCmdArgs.TestSuccessOutput != expectedSuccessOutput {
		t.Errorf("Success Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, TestEditableAddCmdArgs.TestSuccessOutput)
	}

	// Progress
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::DONE
`
	actualProgressOutput := TestEditableAddCmdArgs.TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n", expectedProgressOutput, actualProgressOutput)
	}

	// Error
	expectedErrorOutput := fmt.Sprintf(`Warning! Editable package with same 'ID & Path' already exists. 
[
  {
    "id": "bt_mesh",
    "version": "1.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  }
]
`, expectedPackagePath, packageId)

	if expectedErrorOutput != TestEditableAddCmdArgs.TestErrorOutput {
		t.Errorf("Unexpected error content.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, TestEditableAddCmdArgs.TestErrorOutput)
	}

	EditableAddProgressStdoutWriters = []io.Writer{}
	EditableAddProgressStdoutWriter = nil
	TestEditableAddCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableAdd_SystemTest_Warn_DuplicatePkg_SameId(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe register --id bt_mesh/1.0.0@silabs --path /path/to/conan/pkg/bt_mesh/conanfile.py --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) detect duplicate existing editable package with same ID, but different path
	//  3) report results
	packageId := "bt_mesh/1.0.0@silabs"
	newPackagePath := slttestlib.TempDir(t)
	CreateConanConfigFile(newPackagePath, "conanfile.py", "new path file contents", t)
	newPackagePath = filepath.Join(newPackagePath, "conanfile.py")

	existingPackagePath := slttestlib.TempDir(t)
	CreateConanConfigFile(existingPackagePath, "conanfile.py", "existing path file contents", t)
	existingPackagePath = filepath.Join(existingPackagePath, "conanfile.py")

	expectedExistingPackagePath := normalizeEditablePkgPath(existingPackagePath)
	if IsWindowsOS() {
		expectedExistingPackagePath = strings.ReplaceAll(expectedExistingPackagePath, "\\", "\\\\")
	}

	// SETUP: Setup input arguments
	TestEditableAddCmdArgs = &EditableAddCmdArgs{
		Id:                 packageId,
		ReleaseStream:      "",
		Path:               newPackagePath,
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := fmt.Sprintf(`{
"%s": {
"path": "%s",
"output_folder": null
}
}`, packageId, expectedExistingPackagePath)

	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "list", "--format", "json"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "add", "--id", packageId, "--path",
		newPackagePath, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Success Output
	expectedSuccessOutput := "collect success output"
	if TestEditableAddCmdArgs.TestSuccessOutput != expectedSuccessOutput {
		t.Errorf("Success Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, TestEditableAddCmdArgs.TestSuccessOutput)
	}

	// Progress
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::DONE
`
	actualProgressOutput := TestEditableAddCmdArgs.TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n", expectedProgressOutput, actualProgressOutput)
	}

	// Error
	expectedErrorOutputPath := filepath.Dir(existingPackagePath)
	if IsWindowsOS() {
		expectedErrorOutputPath = strings.ReplaceAll(expectedErrorOutputPath, "\\", "\\\\")
	}
	expectedErrorOutput := fmt.Sprintf(`Warning! Editable package with same 'ID' already exists. Use '--update' argument to update package path.
[
  {
    "id": "bt_mesh",
    "version": "1.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  }
]
`, expectedErrorOutputPath, packageId)

	if expectedErrorOutput != TestEditableAddCmdArgs.TestErrorOutput {
		t.Errorf("Unexpected error content.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, TestEditableAddCmdArgs.TestErrorOutput)
	}

	EditableAddProgressStdoutWriters = []io.Writer{}
	EditableAddProgressStdoutWriter = nil
	TestEditableAddCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableAdd_SystemTest_Warn_DuplicatePkg_SamePath(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe register --id bt_mesh/1.0.0@silabs --path /path/to/conan/pkg/bt_mesh/conanfile.py --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) detect duplicate existing editable package with same Path, but different ID
	//  3) report results

	// Different ID
	newPackageId := "bluetooth_mesh/1.0.0@silabs"

	// Existing ID & path
	existingPackageId := "bt_mesh/1.0.0@silabs"
	existingPackagePath := slttestlib.TempDir(t)
	CreateConanConfigFile(existingPackagePath, "conanfile.py", "existing path file contents", t)
	existingPackagePath = filepath.Join(existingPackagePath, "conanfile.py")

	// normalize path for comparisons
	expectedExistingPackagePath := normalizeEditablePkgPath(existingPackagePath)
	if IsWindowsOS() {
		expectedExistingPackagePath = strings.ReplaceAll(expectedExistingPackagePath, "\\", "\\\\")
	}

	// SETUP: Setup input arguments
	TestEditableAddCmdArgs = &EditableAddCmdArgs{
		Id:                 newPackageId,
		ReleaseStream:      "",
		Path:               existingPackagePath,
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := fmt.Sprintf(`{
"%s": {
"path": "%s",
"output_folder": null
}
}`, existingPackageId, expectedExistingPackagePath)

	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "list", "--format", "json"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "add", "--id", newPackageId, "--path",
		existingPackagePath, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Success Output
	expectedSuccessOutput := "collect success output"
	if TestEditableAddCmdArgs.TestSuccessOutput != expectedSuccessOutput {
		t.Errorf("Success Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, TestEditableAddCmdArgs.TestSuccessOutput)
	}

	// Progress
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::DONE
`
	actualProgressOutput := TestEditableAddCmdArgs.TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n", expectedProgressOutput, actualProgressOutput)
	}

	// Error
	expectedErrorOutputPath := filepath.Dir(existingPackagePath)
	if IsWindowsOS() {
		expectedErrorOutputPath = strings.ReplaceAll(expectedErrorOutputPath, "\\", "\\\\")
	}
	expectedErrorOutput := fmt.Sprintf(`Warning! Editable package with same 'Path' already exists. 
[
  {
    "id": "bt_mesh",
    "version": "1.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  }
]
`, expectedErrorOutputPath, existingPackageId)

	if expectedErrorOutput != TestEditableAddCmdArgs.TestErrorOutput {
		t.Errorf("Unexpected error content.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, TestEditableAddCmdArgs.TestErrorOutput)
	}

	EditableAddProgressStdoutWriters = []io.Writer{}
	EditableAddProgressStdoutWriter = nil
	TestEditableAddCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableAdd_ExecuteEditableAddCmd_Error_BuildCmdFail(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe register --id bt_mesh/1.0.0@silabs --path /path/to/conan/pkg/bt_mesh/conanfile.py --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) build cmd fails
	//  3) report error
	packageId := "bt_mesh/1.0.0@silabs"
	packagePath := slttestlib.TempDir(t)
	CreateConanConfigFile(packagePath, "conanfile.py", "new path file contents", t)
	packagePath = filepath.Join(packagePath, "conanfile.py")

	// normalize path for comparisons
	expectedPackagePath := normalizeEditablePkgPath(packagePath)
	if IsWindowsOS() {
		expectedPackagePath = strings.ReplaceAll(expectedPackagePath, "\\", "\\\\")
	}

	// SETUP: Setup input arguments
	editableAddCmdArgs := EditableAddCmdArgs{
		Id:                 packageId,
		ReleaseStream:      "",
		Path:               packagePath,
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
		TestEditablePkgs:   []EditablePkg{},
	}

	// temporarily replace BuildConanEditableAddCmd() function pointer with func that returns temp path
	originalFunc := registerEditableAddCmdFunc
	defer func() { registerEditableAddCmdFunc = originalFunc }()
	registerEditableAddCmdFunc = func(*[]string, ConanPkgRef, string) error { return errors.New(ERR_MSG_EDITABLE_ADD_NO_PKG_ID) }

	ExecuteEditableAddCmd(&editableAddCmdArgs)

	// Error
	expectedErrorOutput := ERR_MSG_EDITABLE_ADD_NO_PKG_ID
	if expectedErrorOutput != editableAddCmdArgs.TestErrorOutput {
		t.Errorf("Unexpected error content.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, editableAddCmdArgs.TestErrorOutput)
	}

	EditableAddProgressStdoutWriters = []io.Writer{}
	EditableAddProgressStdoutWriter = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableAdd_ExecuteEditableAddCmd_Error_ExecuteCmdFail(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe register --id bt_mesh/1.0.0@silabs --path /path/to/conan/pkg/bt_mesh/conanfile.py --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) execute conan cmd fails (i.e. cannot find conan executable)
	//  3) report error
	packageId := "bt_mesh/1.0.0@silabs"
	packagePath := slttestlib.TempDir(t)
	CreateConanConfigFile(packagePath, "conanfile.py", "new path file contents", t)
	packagePath = filepath.Join(packagePath, "conanfile.py")

	// SETUP: Setup input arguments
	editableAddCmdArgs := EditableAddCmdArgs{
		Id:                 packageId,
		ReleaseStream:      "",
		Path:               packagePath,
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
		TestEditablePkgs:   []EditablePkg{},
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := "exec: cannot find conan.exe"
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "add", "--name", "bt_mesh", "--version", "1.0.0", "--user", "silabs", "/path/pkgs/bt_mesh/conanfile.py"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	ExecuteEditableAddCmd(&editableAddCmdArgs)

	// Error
	expectedErrorOutput := conanSimulatedErrorMsg1
	if expectedErrorOutput != editableAddCmdArgs.TestErrorOutput {
		t.Errorf("Unexpected error content.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, editableAddCmdArgs.TestErrorOutput)
	}

	EditableAddProgressStdoutWriters = []io.Writer{}
	EditableAddProgressStdoutWriter = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableAdd_ExecuteEditableAddCmd_Error_ConanCmdFail(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe register --id bt_mesh/1.0.0@silabs --path /path/to/conan/pkg/bt_mesh/conanfile.py --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) execute conan cmd with failed results (i.e. cannot resolve dependency package)
	//  3) report error
	packageId := "bt_mesh/1.0.0@silabs"
	packagePath := slttestlib.TempDir(t)
	CreateConanConfigFile(packagePath, "conanfile.py", "new path file contents", t)
	packagePath = filepath.Join(packagePath, "conanfile.py")
	conanCmdErrorMsg := "ERROR: Error loading conanfile at '/path/to/conanfile.py': Version range '>=1.0.7' from requirement 'silabs_package_assistant/]>=1.0.7]@silabs' required by 'python_requires' could not be resolved"

	// SETUP: Setup input arguments
	editableAddCmdArgs := EditableAddCmdArgs{
		Id:                 packageId,
		ReleaseStream:      "",
		Path:               packagePath,
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
		TestEditablePkgs:   []EditablePkg{},
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := fmt.Sprintf(`Connecting to remote 'public-conan-silabs-net' anonymously
Connecting to remote 'studio-conan-development' anonymously
%s`, conanCmdErrorMsg)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "add", "--name", "bt_mesh", "--version", "1.0.0", "--user", "silabs", "/path/pkgs/bt_mesh/conanfile.py"}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	ExecuteEditableAddCmd(&editableAddCmdArgs)

	// Error
	expectedErrorOutput := TranslateErrorMessage(conanCmdErrorMsg)
	if expectedErrorOutput != editableAddCmdArgs.TestErrorOutput {
		t.Errorf("Unexpected error content.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, editableAddCmdArgs.TestErrorOutput)
	}

	EditableAddProgressStdoutWriters = []io.Writer{}
	EditableAddProgressStdoutWriter = nil

}

func TestEditableAdd_ExecuteEditableAddCmd_Error_MissingInput(t *testing.T) {
	editableAddCmdArgs := EditableAddCmdArgs{
		Id:                 "",
		ReleaseStream:      "",
		Path:               "/path/to/package/conanfile.py",
		ShowProgress:       true,
		PrettyPrint:        true,
		Update:             false,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	t.Run("missing package ID", func(t *testing.T) {
		ExecuteEditableAddCmd(&editableAddCmdArgs)
		if editableAddCmdArgs.TestErrorOutput != ERR_MSG_EDITABLE_ADD_NO_PKG_ID {
			t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
				ERR_MSG_EDITABLE_ADD_NO_PKG_ID, editableAddCmdArgs.TestErrorOutput)
		}
	})

	editableAddCmdArgs.Id = "bluetooth_mesh/4.0.0@silabs"
	editableAddCmdArgs.Path = ""
	t.Run("missing package path", func(t *testing.T) {
		ExecuteEditableAddCmd(&editableAddCmdArgs)
		if editableAddCmdArgs.TestErrorOutput != ERR_MSG_EDITABLE_ADD_NO_PKG_PATH {
			t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
				ERR_MSG_EDITABLE_ADD_NO_PKG_PATH, editableAddCmdArgs.TestErrorOutput)
		}
	})
}

func TestEditableAdd_BuildConanEditableAddCmd_Error_MissingInput(t *testing.T) {
	cmdArgs := []string{}

	t.Run("Missing Package ID", func(t *testing.T) {
		err := BuildConanEditableAddCmd(&cmdArgs, ConanPkgRef{}, "")
		if err.Error() != ERR_MSG_EDITABLE_ADD_NO_PKG_ID {
			t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
				ERR_MSG_EDITABLE_ADD_NO_PKG_ID, err.Error())
		}
	})

	var pkg ConanPkgRef
	pkg.load("bt_mesh/1.0.0@silabs")
	t.Run("Missing Package Path", func(t *testing.T) {
		err := BuildConanEditableAddCmd(&cmdArgs, pkg, "")
		if err.Error() != ERR_MSG_EDITABLE_ADD_NO_PKG_PATH {
			t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
				ERR_MSG_EDITABLE_ADD_NO_PKG_PATH, err.Error())
		}
	})

	pkgPath := slttestlib.TempDir(t)
	pkgPath = filepath.Join(pkgPath, "dirname with spaces")
	t.Run("Package Path With Spaces", func(t *testing.T) {
		BuildConanEditableAddCmd(&cmdArgs, pkg, pkgPath)
		actualPath := cmdArgs[len(cmdArgs)-1]

		if IsWindowsOS() && (actualPath[0] != '"' || actualPath[len(actualPath)-1] != '"') {
			t.Errorf("Windows Path not surrounded in double quotes.\nExpected: '%s'\n", actualPath)
		}

		if !IsWindowsOS() {
			for index, char := range actualPath {
				if char == ' ' && actualPath[index-1] != '\\' {
					t.Errorf("Spaces in path not procceed by backslach escape. See space index %d in '%s'", index, actualPath)
				}
			}
		}
	})
}

/*
Test TearDown: release resources for tests
*/
func TestEditableAdd_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}
