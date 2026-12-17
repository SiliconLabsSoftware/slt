/*******************************************************************************
 * @file
 * @brief Tests updates to resources managed by the Conan engine.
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
	"strings"
	"testing"
)

/*
Test Setup: create and setup resources for tests
*/
func TestUpdate_Test_Setup(t *testing.T) {
	Setup_Tests(t)
}

/*
System Level Test: No arguments. Test using rootCmd.
*/
func TestUpdate_NoArgs(t *testing.T) {
	args := []string{"update"}
	expectedOutputStrings := []string{"Error: required flag(s) \"id\" not set", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
System Level Test: provide required arguments. Test using rootCmd.
*/
func TestUpdate_RequiredArgs(t *testing.T) {
	args := []string{"update", "--id", "/path/to/conanfile.py"}
	expectedOutputStrings := []string{"Executing: conan install --update /path/to/conanfile.py"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
System Level Test: provide required arguments with invalid flag. Test using rootCmd.
*/
func TestUpdate_InvalidFlagArgs(t *testing.T) {
	args := []string{"update", "--id", "/path/to/conanfile.py", "--format", "json"}
	expectedOutputStrings := []string{"Error: unknown flag: --format", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
System Level Test: provide all valid arguments and flag. Test using rootCmd.
*/
func TestUpdate_AllValidArgs(t *testing.T) {
	args := []string{"update", "--channel", "softwareExamples", "--check", "--f", "json", "--g", "slccli", "--id", "zigbee/1.2.3", "--name", "zigbee", "--user", "silabs", "--v", "debug", "--version", "1.2.3"}
	expectedOutputStrings := []string{"Executing: conan install --update -vdebug -f json --name zigbee --version 1.2.3 --user silabs --channel softwareExamples --generator slccli zigbee/1.2.3"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}

/*
Unit Test: validate BuildConanUpdateCmd()
*/
func TestUpdate_BuildConanUpdateCmd(t *testing.T) {

	//check error when required argument has no value
	updateId = ""
	var testCmdBldr []string
	var testArgs []string
	err := BuildConanUpdateCmd(&testCmdBldr, testArgs)
	if err == nil {
		t.Errorf("Expected error when 'id' is empty string, but error was nil.")
	}

	expectedErrMsg := "update command is missing required argument: -path </path/to/conan_recipe>"
	if err != nil && !strings.EqualFold(err.Error(), expectedErrMsg) {
		t.Errorf("Error message did not match.\nExpected: '%s'\nActual: '%s'\n", expectedErrMsg, err.Error())
	}

}

/*
Test TearDown: create and setup resources for tests
*/
func TestUpdate_Test_Teardown(t *testing.T) {
	Teardown_Tests(t)
}
