/*******************************************************************************
 * @file
 * @brief Tests removal of Conan editable package registrations.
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
func TestEditableRemove_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableRemove_SystemTest_Success_RemoveMultiplePkgs(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe editable remove --id "bt_mesh/1.0.0@silabs;bt_le_host/4.0.0@silabs;simplicity-sdk/2026.12.0-beta@silabs" --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) detect 1 package not found
	//  3) detect remove 2 packages to remove
	//  4) remove 2 packages to remove
	//  3) report results

	packageId1 := "bt_le_host/4.0.0@silabs"
	packageId2 := "bt_mesh/1.0.0@silabs"
	missingPackageId := "simplicity-sdk/2026.12.0-beta@silabs"
	isIncludeConanfilePy := false
	packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents", isIncludeConanfilePy)
	packagePath2 := createEditablePackagePath(t, "pkg2 conanfile contents", isIncludeConanfilePy)
	packagePath1Json := packagePath1
	packagePath2Json := packagePath2
	if IsWindowsOS() {
		packagePath1Json = strings.ReplaceAll(packagePath1Json, "\\", "\\\\")
		packagePath2Json = strings.ReplaceAll(packagePath2Json, "\\", "\\\\")
	}

	packageIds := fmt.Sprintf("%s;%s;%s", packageId1, packageId2, missingPackageId)

	// SETUP: Setup input arguments
	TestEditableRemoveCmdArgs = &EditableRemoveCmdArgs{
		Ids:                packageIds,
		ReleaseStream:      "",
		ShowProgress:       true,
		PrettyPrint:        true,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := fmt.Sprintf(`{
    "%s": {
        "path": "%s",
        "output_folder": null
    },
    "%s": {
        "path": "%s",
        "output_folder": null
    }
}
	`, packageId1, packagePath1Json, packageId2, packagePath2Json)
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

	// EXECUTOR OUTPUT #2: set output for simulated execution of {conan.exe editable remove <args>}
	stdoutSimulatedOutput2 := ""
	stderrSimulatedOutput2 := fmt.Sprintf(`Removed editable '%s': %s`, packageId1, packagePath1)
	conanSimulatedErrorMsg2 := ""
	timeBetweenSimulatedStdxxxOutput2 := "0ms"

	args2 := []string{"editable", "remove", "--refs", packageId1, packagePath1}

	Setup_Executor_For_Tests(&args2,
		stdoutSimulatedOutput2,
		stderrSimulatedOutput2,
		conanSimulatedErrorMsg2,
		timeBetweenSimulatedStdxxxOutput2,
		nil,
		nil,
		nil,
		nil)

	// EXECUTOR OUTPUT #3: set output for simulated execution of {conan.exe editable remove <args>}
	stdoutSimulatedOutput3 := ""
	stderrSimulatedOutput3 := fmt.Sprintf(`Removed editable '%s': %s`, packageId2, packagePath2)
	conanSimulatedErrorMsg3 := ""
	timeBetweenSimulatedStdxxxOutput3 := "0ms"

	args3 := []string{"editable", "remove", "--refs", packageId2, packagePath2}

	Setup_Executor_For_Tests(&args3,
		stdoutSimulatedOutput3,
		stderrSimulatedOutput3,
		conanSimulatedErrorMsg3,
		timeBetweenSimulatedStdxxxOutput3,
		nil,
		nil,
		nil,
		nil)
	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "remove", "--id", packageIds, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Success Output
	expectedSuccessOutput := fmt.Sprintf(`[
  {
    "id": "bt_le_host",
    "version": "4.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  },
  {
    "id": "bt_mesh",
    "version": "1.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  }
]`, packagePath1Json, packageId1, packagePath2Json, packageId2)
	actualSuccessOutput := (*TestEditableRemoveCmdArgs).TestSuccessOutput
	if actualSuccessOutput != expectedSuccessOutput {
		t.Errorf("Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, actualSuccessOutput)
	}

	// Progress
	expectedProgressOutput := fmt.Sprintf(`Progress::Initialize Conan Home directory
Progress::Packages Not Found: %s
Progress::Remove 2 editable packages
Progress::Remove %s
Progress::Success! Removed %s
Progress::Remove %s
Progress::Success! Removed %s
Progress::DONE
`, missingPackageId, packageId1, packageId1, packageId2, packageId2)

	actualProgressOutput := (*TestEditableRemoveCmdArgs).TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedProgressOutput, actualProgressOutput)
	}

	// Error
	if (*TestEditableRemoveCmdArgs).TestErrorOutput != "collect error output" {
		t.Errorf("Unexpected error content. Error: '%v'\n", (*TestEditableRemoveCmdArgs).TestErrorOutput)
	}
	EditableRemoveProgressStdoutWriters = []io.Writer{}
	EditableRemoveProgressStdoutWriter = nil
	TestEditableRemoveCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableRemove_SystemTest_Success_RemoveAllPkgs(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe editable remove --id "*" --show-progress --pretty-print
	//  1) editable list --format json => get list of
	//  2) remove * (wildcard for all pkgs)
	//  4) remove all packages
	//  3) report results

	packageId1 := "bt_le_host/4.0.0@silabs"
	packageId2 := "bt_mesh/1.0.0@silabs"
	isIncludeConanfilePy := false
	packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents", isIncludeConanfilePy)
	packagePath2 := createEditablePackagePath(t, "pkg2 conanfile contents", isIncludeConanfilePy)
	packagePath1Json := packagePath1
	packagePath2Json := packagePath2
	if IsWindowsOS() {
		packagePath1Json = strings.ReplaceAll(packagePath1Json, "\\", "\\\\")
		packagePath2Json = strings.ReplaceAll(packagePath2Json, "\\", "\\\\")
	}

	packageIds := "*"

	// SETUP: Setup input arguments
	TestEditableRemoveCmdArgs = &EditableRemoveCmdArgs{
		Ids:                packageIds,
		ReleaseStream:      "",
		ShowProgress:       true,
		PrettyPrint:        true,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	editablePkgs := []EditablePkg{}
	editablePkg1 := EditablePkg{Id: packageId1, Path: packagePath1}
	editablePkg2 := EditablePkg{Id: packageId2, Path: packagePath2}
	editablePkgs = append(editablePkgs, editablePkg1)
	editablePkgs = append(editablePkgs, editablePkg2)
	TestEditableRemoveCmdArgs.TestEditablePkgs = editablePkgs

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable remove <args>}
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := fmt.Sprintf(`Removed editable '%s': %s
Removed editable '%s': %s`, packageId1, packagePath1, packageId2, packagePath2)
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "remove", "--refs", packageIds}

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

	mainArgs := []string{"editable", "remove", "--id", packageIds, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Success Output
	expectedSuccessOutput := fmt.Sprintf(`[
  {
    "id": "bt_le_host",
    "version": "4.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  },
  {
    "id": "bt_mesh",
    "version": "1.0.0",
    "path": "%s",
    "ref": "%s",
    "packageType": "conan",
    "remote": ""
  }
]`, packagePath1Json, packageId1, packagePath2Json, packageId2)
	if TestEditableRemoveCmdArgs.TestSuccessOutput != expectedSuccessOutput {
		t.Errorf("Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, TestEditableRemoveCmdArgs.TestSuccessOutput)
	}

	// Progress
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::Remove all editable packages
Progress::Remove *
Progress::Success! Removed 2 package(s)
Progress::DONE
`

	actualProgressOutput := TestEditableRemoveCmdArgs.TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedProgressOutput, actualProgressOutput)
	}

	// Error
	if TestEditableRemoveCmdArgs.TestErrorOutput != "collect error output" {
		t.Errorf("Unexpected error content. Error: '%v'\n", TestEditableRemoveCmdArgs.TestErrorOutput)
	}
	EditableRemoveProgressStdoutWriters = []io.Writer{}
	EditableRemoveProgressStdoutWriter = nil
	TestEditableRemoveCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableRemove_SystemTest_Success_RemoveZeroPkgs(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe editable remove --id "bt_le_host/4.0.0@silabs;bt_mesh/1.0.0@silabs" --show-progress --pretty-print
	//  1) editable list --format json => get list of pkgs
	//  2) zero editable packages found
	//  3) report results

	packageId1 := "bt_le_host/4.0.0@silabs"
	packageId2 := "bt_mesh/1.0.0@silabs"
	//missingPackageId := "simplicity-sdk/2026.12.0-beta@silabs"
	isIncludeConanfilePy := true
	packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents", isIncludeConanfilePy)
	packagePath2 := createEditablePackagePath(t, "pkg2 conanfile contents", isIncludeConanfilePy)
	packagePath1Json := packagePath1
	packagePath2Json := packagePath2
	if IsWindowsOS() {
		packagePath1Json = strings.ReplaceAll(packagePath1Json, "\\", "\\\\")
		packagePath2Json = strings.ReplaceAll(packagePath2Json, "\\", "\\\\")
	}

	packageIds := fmt.Sprintf("%s;%s", packageId1, packageId2)

	// SETUP: Setup input arguments
	TestEditableRemoveCmdArgs = &EditableRemoveCmdArgs{
		Ids:                packageIds,
		ReleaseStream:      "",
		ShowProgress:       true,
		PrettyPrint:        true,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	editablePkgs := []EditablePkg{}
	TestEditableRemoveCmdArgs.TestEditablePkgs = editablePkgs

	// provide empty expected output since no output is collected. test
	// verifications further below in this method will validate correct output
	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "remove", "--id", packageIds, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Success Output
	expectedSuccessOutput := "collect success output"
	if TestEditableRemoveCmdArgs.TestSuccessOutput != expectedSuccessOutput {
		t.Errorf("Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, TestEditableRemoveCmdArgs.TestSuccessOutput)
	}

	// Progress
	expectedProgressOutput := `Progress::Initialize Conan Home directory
Progress::Zero editable packages to remove
Progress::DONE
`

	actualProgressOutput := TestEditableRemoveCmdArgs.TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedProgressOutput, actualProgressOutput)
	}

	// Error
	expectedErrorOutput := ERR_MSG_EDITABLE_REMOVE_ZERO_PKGS_REMOVE
	if TestEditableRemoveCmdArgs.TestErrorOutput != expectedErrorOutput {
		t.Errorf("Expected error output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, TestEditableRemoveCmdArgs.TestErrorOutput)
	}
	EditableRemoveProgressStdoutWriters = []io.Writer{}
	EditableRemoveProgressStdoutWriter = nil
	TestEditableRemoveCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableRemove_SystemTest_Error_ExecuteCmdFails(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe editable remove --id "bt_le_host/4.0.0@silabs;bt_mesh/1.0.0@silabs" --show-progress --pretty-print
	//  1) editable remove * => conan cmd fails
	//  2) report error

	packageId1 := "bt_le_host/4.0.0@silabs"
	packageId2 := "bt_mesh/1.0.0@silabs"
	isIncludeConanfilePy := true
	packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents", isIncludeConanfilePy)
	packagePath2 := createEditablePackagePath(t, "pkg2 conanfile contents", isIncludeConanfilePy)

	packageIds := fmt.Sprintf("%s;%s", packageId1, packageId2) //, missingPackageId)

	// SETUP: Setup input arguments
	TestEditableRemoveCmdArgs = &EditableRemoveCmdArgs{
		Ids:                packageIds,
		ReleaseStream:      "",
		ShowProgress:       true,
		PrettyPrint:        true,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	editablePkgs := []EditablePkg{}
	editablePkg1 := EditablePkg{Id: packageId1, Path: packagePath1}
	editablePkg2 := EditablePkg{Id: packageId2, Path: packagePath2}
	editablePkgs = append(editablePkgs, editablePkg1)
	editablePkgs = append(editablePkgs, editablePkg2)
	TestEditableRemoveCmdArgs.TestEditablePkgs = editablePkgs

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable remove <args>}
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := "exec: cannot find conan.exe"
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "remove", "--refs", packageId1, "--path", packagePath1}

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

	mainArgs := []string{"editable", "remove", "--id", packageIds, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Success Output
	expectedSuccessOutput := "collect success output"
	if TestEditableRemoveCmdArgs.TestSuccessOutput != expectedSuccessOutput {
		t.Errorf("Output did not match.\nExpected: '%s'\nActual: '%s'\n",
			expectedSuccessOutput, TestEditableRemoveCmdArgs.TestSuccessOutput)
	}

	// Progress
	expectedProgressOutput := fmt.Sprintf(`Progress::Initialize Conan Home directory
Progress::Remove 2 editable packages
Progress::Remove %s
Progress::Failure! %s
Progress::DONE
`, packageId1, conanSimulatedErrorMsg1)

	actualProgressOutput := TestEditableRemoveCmdArgs.TestProgressOutput.String()
	if expectedProgressOutput != actualProgressOutput {
		t.Errorf("Expected progress output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedProgressOutput, actualProgressOutput)
	}

	// Error
	expectedErrorOutput := conanSimulatedErrorMsg1
	if TestEditableRemoveCmdArgs.TestErrorOutput != expectedErrorOutput {
		t.Errorf("Expected error output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, TestEditableRemoveCmdArgs.TestErrorOutput)
	}
	EditableRemoveProgressStdoutWriters = []io.Writer{}
	EditableRemoveProgressStdoutWriter = nil
	TestEditableRemoveCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableRemove_SystemTest_Error_BuildCmdFails(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe editable remove --id "bt_le_host/4.0.0@silabs" --show-progress --pretty-print
	//  1) editable remove * => conan cmd fails
	//  2) report error

	packageId1 := "bt_le_host/4.0.0@silabs"
	isIncludeConanfilePy := true
	packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents", isIncludeConanfilePy)

	packageIds := packageId1 //fmt.Sprintf("%s;%s", packageId1, packageId2) //, missingPackageId)

	// SETUP: Setup input arguments
	TestEditableRemoveCmdArgs = &EditableRemoveCmdArgs{
		Ids:                packageIds,
		ReleaseStream:      "",
		ShowProgress:       true,
		PrettyPrint:        true,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	editablePkgs := []EditablePkg{}
	editablePkg1 := EditablePkg{Id: packageId1, Path: packagePath1}
	editablePkgs = append(editablePkgs, editablePkg1)
	TestEditableRemoveCmdArgs.TestEditablePkgs = editablePkgs

	originalFunc := unregisterEditableRemoveCmdFunc
	defer func() { unregisterEditableRemoveCmdFunc = originalFunc }()
	unregisterEditableRemoveCmdFunc = func(*[]string, *EditablePkg) error { return errors.New(ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID) }

	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "remove", "--id", packageIds, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Error
	expectedErrorOutput := ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID
	if TestEditableRemoveCmdArgs.TestErrorOutput != expectedErrorOutput {
		t.Errorf("Expected error output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, TestEditableRemoveCmdArgs.TestErrorOutput)
	}
	EditableRemoveProgressStdoutWriters = []io.Writer{}
	EditableRemoveProgressStdoutWriter = nil
	TestEditableRemoveCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableRemove_SystemTest_Error_RemovePkgFails(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe editable remove --id "bt_le_host/4.0.0@silabs" --show-progress --pretty-print
	//  1) editable remove * => conan cmd fails
	//  2) report error

	packageId1 := "bt_le_host/4.0.0@silabs"
	isIncludeConanfilePy := true
	packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents", isIncludeConanfilePy)

	packageIds := packageId1 //fmt.Sprintf("%s;%s", packageId1, packageId2) //, missingPackageId)

	// SETUP: Setup input arguments
	TestEditableRemoveCmdArgs = &EditableRemoveCmdArgs{
		Ids:                packageIds,
		ReleaseStream:      "",
		ShowProgress:       true,
		PrettyPrint:        true,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	editablePkgs := []EditablePkg{}
	editablePkg1 := EditablePkg{Id: packageId1, Path: packagePath1}
	editablePkgs = append(editablePkgs, editablePkg1)
	TestEditableRemoveCmdArgs.TestEditablePkgs = editablePkgs

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable remove <args>}
	stdoutSimulatedOutput1 := "WARN: No editables were removed"
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := ""
	timeBetweenSimulatedStdxxxOutput1 := "0ms"

	args1 := []string{"editable", "remove", "--refs", packageId1, "--path", packagePath1}

	Setup_Executor_For_Tests(&args1,
		stdoutSimulatedOutput1,
		stderrSimulatedOutput1,
		conanSimulatedErrorMsg1,
		timeBetweenSimulatedStdxxxOutput1,
		nil,
		nil,
		nil,
		nil)

	expectedOutputStrings := []string{}

	mainArgs := []string{"editable", "remove", "--id", packageIds, "--pretty-print", "--show-progress"}

	RootSystemLevelTester(mainArgs, expectedOutputStrings, t)

	// Error
	expectedErrorOutput := fmt.Sprintf(ERR_MSG_EDITABLE_REMOVE_RM_PKG_FAIL, editablePkg1.Id, editablePkg1.Path)
	if TestEditableRemoveCmdArgs.TestErrorOutput != expectedErrorOutput {
		t.Errorf("Expected error output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, TestEditableRemoveCmdArgs.TestErrorOutput)
	}
	EditableRemoveProgressStdoutWriters = []io.Writer{}
	EditableRemoveProgressStdoutWriter = nil
	TestEditableRemoveCmdArgs = nil

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableRemove_ExecuteEditableRemoveCmd_Error_NoPackageID(t *testing.T) {
	// Flow of Cmd Execution:
	// conan_engine.exe editable remove --id "" --show-progress --pretty-print

	// SETUP: Setup input arguments
	unregisterCmdArgs := EditableRemoveCmdArgs{
		Ids:                "", // no package ID
		ReleaseStream:      "",
		ShowProgress:       true,
		PrettyPrint:        true,
		TestSuccessOutput:  "collect success output",
		TestErrorOutput:    "collect error output",
		TestProgressOutput: new(strings.Builder),
	}

	ExecuteEditableRemoveCmd(&unregisterCmdArgs)

	// Error
	expectedErrorOutput := ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID
	if unregisterCmdArgs.TestErrorOutput != expectedErrorOutput {
		t.Errorf("Expected error output to match.\nExpected: '%s'\nActual: '%s'\n",
			expectedErrorOutput, unregisterCmdArgs.TestErrorOutput)
	}
	EditableRemoveProgressStdoutWriters = []io.Writer{}
	EditableRemoveProgressStdoutWriter = nil
	TestEditableRemoveCmdArgs = nil

}

func TestEditableRemove_BuildConanEditableRemoveCmd_Error_MissingInput(t *testing.T) {
	cmdArgs := []string{}

	t.Run("Nil Package", func(t *testing.T) {
		err := BuildConanEditableRemoveCmd(&cmdArgs, nil)
		if err.Error() != ERR_MSG_EDITABLE_REMOVE_NO_PKG_PROVIDED {
			t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
				ERR_MSG_EDITABLE_REMOVE_NO_PKG_PROVIDED, err.Error())
		}
	})

	//packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents")
	editablePkg := EditablePkg{Id: "", Path: ""}

	t.Run("Missing Package ID", func(t *testing.T) {
		err := BuildConanEditableRemoveCmd(&cmdArgs, &editablePkg)
		if err.Error() != ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID_PROVIDED {
			t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n",
				ERR_MSG_EDITABLE_REMOVE_NO_PKG_ID_PROVIDED, err.Error())
		}
	})

	editablePkg.Id = "bt_le_host/4.0.0@silabs"
	pkgPath := slttestlib.TempDir(t)
	editablePkg.Path = filepath.Join(pkgPath, "dirname with spaces")

	t.Run("Package Path With Spaces", func(t *testing.T) {
		BuildConanEditableRemoveCmd(&cmdArgs, &editablePkg)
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
func TestEditableRemove_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}
