/*******************************************************************************
 * @file
 * @brief Tests querying and decoding Conan's list of editable packages.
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
	"fmt"
	"path/filepath"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestEditableList_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableList_ExecuteEditableListCmd_Success_ZeroPkgs(t *testing.T) {
	// Flow of Cmd Execution:
	//  1) editable list --format json => get list of pkgs
	//  2) return list of editable packages to client

	// SETUP: Setup input arguments
	editableListCmdArgs := EditableListArgs{
		IsInitialize:     true,
		IsSuppressOutput: false,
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

	editablePkgsOutput := ExecuteEditableListCmd(editableListCmdArgs)

	// Errors
	if len((*editablePkgsOutput).Errors) != 0 {
		t.Errorf("Expected zero errors. Errors:%+v\n", (*editablePkgsOutput).Errors)
	}

	// Editable Pkgs
	if len((*editablePkgsOutput).Pkgs) != 0 {
		t.Errorf("Expected zero editable packages. Pkgs:%+v\n", (*editablePkgsOutput).Pkgs)
	}

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableList_ExecuteEditableListCmd_Success_MultiplePkgs(t *testing.T) {
	// Flow of Cmd Execution:
	//  1) editable list --format json => get list of pkgs
	//  2) return list of editable packages to client
	packageId1 := "bt_le_host/4.0.0@silabs"
	packageId2 := "bt_mesh/1.0.0@silabs"
	isIncludeConanfilePy := true
	packagePath1 := createEditablePackagePath(t, "pkg1 conanfile contents", isIncludeConanfilePy)
	packagePath2 := createEditablePackagePath(t, "pkg2 conanfile contents", isIncludeConanfilePy)
	packagePath1Json := packagePath1
	packagePath2Json := packagePath2
	if IsWindowsOS() {
		packagePath1Json = strings.ReplaceAll(packagePath1Json, "\\", "\\\\")
		packagePath2Json = strings.ReplaceAll(packagePath2Json, "\\", "\\\\")
	}

	// SETUP: Setup input arguments
	editableListCmdArgs := EditableListArgs{
		IsInitialize:     true,
		IsSuppressOutput: false,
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

	editablePkgsOutput := ExecuteEditableListCmd(editableListCmdArgs)

	// Errors
	if len((*editablePkgsOutput).Errors) != 0 {
		t.Errorf("Expected zero errors. Errors:%+v\n", (*editablePkgsOutput).Errors)
	}

	// Editable Pkgs
	if len((*editablePkgsOutput).Pkgs) != 2 {
		t.Errorf("Expected zero editable packages. Pkgs:%+v\n", (*editablePkgsOutput).Pkgs)
	}
	// Package 1
	if (*editablePkgsOutput).Pkgs[0].Id != packageId1 ||
		(*editablePkgsOutput).Pkgs[0].Path != packagePath1 {
		t.Errorf("Expected editable package values to match.\nExpected:{ID: %s, / Path: %s}\nActual: %+v\n",
			packageId1, packagePath1, (*editablePkgsOutput).Pkgs[0])
	}
	// Package 2
	if (*editablePkgsOutput).Pkgs[1].Id != packageId2 ||
		(*editablePkgsOutput).Pkgs[1].Path != packagePath2 {
		t.Errorf("Expected editable package values to match.\nExpected:{ID: %s, / Path: %s}\nActual: %+v\n",
			packageId2, packagePath2, (*editablePkgsOutput).Pkgs[1])
	}

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableList_ExecuteEditableListCmd_Error_ExecuteCmdFail(t *testing.T) {
	// Flow of Cmd Execution:
	//  1) editable list --format json => conan cmd error
	//  2) return error

	// SETUP: Setup input arguments
	editableListCmdArgs := EditableListArgs{
		IsInitialize:     true,
		IsSuppressOutput: false,
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ""
	conanSimulatedErrorMsg1 := "exec: cannot find conan.exe"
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

	editablePkgsOutput := ExecuteEditableListCmd(editableListCmdArgs)

	// Errors
	if len((*editablePkgsOutput).Errors) != 1 {
		t.Errorf("Expected zero errors. Errors:%+v\n", (*editablePkgsOutput).Errors)
	}
	if (*editablePkgsOutput).Errors[0] != conanSimulatedErrorMsg1 {
		t.Errorf("Expected error to match. Expected: %s\nActual: %s\n",
			conanSimulatedErrorMsg1, (*editablePkgsOutput).Errors[0])
	}

	// Editable Pkgs
	if len((*editablePkgsOutput).Pkgs) != 0 {
		t.Errorf("Expected zero editable packages. Pkgs:%+v\n", (*editablePkgsOutput).Pkgs)
	}

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestEditableList_ExecuteEditableListCmd_Error_ConanCmdFail(t *testing.T) {
	// Flow of Cmd Execution:
	//  1) editable list --format json => conan cmd error
	//  2) return error

	// SETUP: Setup input arguments
	editableListCmdArgs := EditableListArgs{
		IsInitialize:     true,
		IsSuppressOutput: false,
	}

	// EXECUTOR OUTPUT #1: set output for simulated execution of {conan.exe editable list <args>}
	stdoutSimulatedOutput1 := ""
	stderrSimulatedOutput1 := ERROR_KEYWORD + " failed to reach conan remotes for dependencies"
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

	editablePkgsOutput := ExecuteEditableListCmd(editableListCmdArgs)

	// Errors
	if len((*editablePkgsOutput).Errors) != 1 {
		t.Errorf("Expected zero errors. Errors:%+v\n", (*editablePkgsOutput).Errors)
	}

	expectedErrMsg := fmt.Sprintf(ERR_MSG_EDITABLE_LIST_CMD_FAIL, stderrSimulatedOutput1)
	if (*editablePkgsOutput).Errors[0] != expectedErrMsg {
		t.Errorf("Expected error to match.\nExpected: %s\nActual: %s\n",
			expectedErrMsg, (*editablePkgsOutput).Errors[0])
	}

	// Editable Pkgs
	if len((*editablePkgsOutput).Pkgs) != 0 {
		t.Errorf("Expected zero editable packages. Pkgs:%+v\n", (*editablePkgsOutput).Pkgs)
	}

}

/*
Test TearDown: release resources for tests
*/
func TestEditableList_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}

// =============== HELPER METHODS ==============

/*
Create {TEMP_DIR}/conanfile.py and return path
*/
func createEditablePackagePath(t *testing.T, conanFileContents string, isIncludeConanfilePy bool) string {
	newPackagePath := slttestlib.TempDir(t)
	CreateConanConfigFile(newPackagePath, "conanfile.py", conanFileContents, t)
	if isIncludeConanfilePy {
		newPackagePath = filepath.Join(newPackagePath, "conanfile.py")
	}

	return newPackagePath
}
