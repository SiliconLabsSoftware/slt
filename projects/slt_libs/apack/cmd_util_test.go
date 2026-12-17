/*******************************************************************************
 * @file
 * @brief Tests construction and execution of subprocess commands for apacks.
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

// Created by GitHub Copilot
package apack

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

const cmdHelperEnv = "SLT_CMD_HELPER_SLEEP"

func prepareTestCmd(sleep time.Duration) CmdAPI {
	cmd := NewCmdUtilAPI().PrepareCmd(os.Args[0], "-test.run=TestCmdHelperProcess").(CmdAPI)
	cmd.SetEnv(append(os.Environ(), cmdHelperEnv+"="+sleep.String()))
	return cmd
}

func TestCmdHelperProcess(t *testing.T) {
	sleepValue := os.Getenv(cmdHelperEnv)
	if sleepValue == "" {
		return
	}
	sleep, err := time.ParseDuration(sleepValue)
	if err != nil {
		os.Exit(2)
	}
	time.Sleep(sleep)
	os.Exit(0)
}

// TestGetPath tests the GetPath function
func TestGetPath(t *testing.T) {
	execCmd := exec.Command("test-executable", "arg1", "arg2")
	cmd := NewCmdAPI(execCmd)

	path := cmd.GetPath()

	assert.NotEmpty(t, path)
}

// TestGetArgs tests the GetArgs function with multiple arguments
func TestGetArgs(t *testing.T) {
	execCmd := exec.Command("test-executable", "arg1", "arg2", "arg3")
	cmd := NewCmdAPI(execCmd)

	args := cmd.GetArgs()

	assert.Equal(t, "arg1 arg2 arg3", args)
}

// TestGetArgs_NoArgs tests the GetArgs function with no arguments
func TestGetArgs_NoArgs(t *testing.T) {
	execCmd := exec.Command("test-executable")
	cmd := NewCmdAPI(execCmd)

	args := cmd.GetArgs()

	assert.Equal(t, "", args)
}

// TestGetArgs_SingleArg tests the GetArgs function with a single argument
func TestGetArgs_SingleArg(t *testing.T) {
	execCmd := exec.Command("test-executable", "single-arg")
	cmd := NewCmdAPI(execCmd)

	args := cmd.GetArgs()

	assert.Equal(t, "single-arg", args)
}

// TestCleanup_NoCancelFile tests Cleanup when no cancel file was created
func TestCleanup_NoCancelFile(t *testing.T) {
	execCmd := exec.Command("test-executable")
	cmd := NewCmdAPI(execCmd)

	err := cmd.Cleanup()

	assert.NoError(t, err)
}

// TestCleanup_WithCancelFile tests Cleanup when a cancel file exists
func TestCleanup_WithCancelFile(t *testing.T) {
	execCmd := exec.Command("test-executable")
	myCmd := &MyCmd{sysCmd: execCmd}

	// Create a temporary cancel file
	tempDir := slttestlib.TempDir(t)
	cancelFile := filepath.Join(tempDir, "12345.cancel")
	f, err := os.Create(cancelFile)
	assert.NoError(t, err)
	f.Close()

	// Set the cancel file path
	myCmd.cancelFile = cancelFile

	// Cleanup should remove the file
	err = myCmd.Cleanup()

	assert.NoError(t, err)
	_, err = os.Stat(cancelFile)
	assert.True(t, os.IsNotExist(err), "cancel file should be removed")
}

// TestCleanup_CancelFileAlreadyDeleted tests Cleanup when cancel file was already removed
func TestCleanup_CancelFileAlreadyDeleted(t *testing.T) {
	execCmd := exec.Command("test-executable")
	myCmd := &MyCmd{sysCmd: execCmd}

	// Set a cancel file path that doesn't exist
	tempDir := slttestlib.TempDir(t)
	myCmd.cancelFile = filepath.Join(tempDir, "nonexistent.cancel")

	// Cleanup should not return error even if file doesn't exist
	err := myCmd.Cleanup()

	assert.NoError(t, err)
}

// TestCleanup_RemoveError tests Cleanup when os.Remove returns an error (line 142)
func TestCleanup_RemoveError(t *testing.T) {
	execCmd := exec.Command("test-executable")
	myCmd := &MyCmd{sysCmd: execCmd}

	// Create a directory with the same name as cancel file to force remove error
	tempDir := slttestlib.TempDir(t)
	cancelFile := filepath.Join(tempDir, "test.cancel")

	// Create a subdirectory inside to make it non-empty, which will cause Remove to fail
	err := os.Mkdir(cancelFile, 0755)
	assert.NoError(t, err)
	subFile := filepath.Join(cancelFile, "subfile.txt")
	f, err := os.Create(subFile)
	assert.NoError(t, err)
	f.Close()

	myCmd.cancelFile = cancelFile

	// Cleanup should return error when trying to remove non-empty directory
	err = myCmd.Cleanup()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "error removing cancel file")
}

func TestMyCmdCancel(t *testing.T) {
	os.Setenv("SLT_TEST_CANCEL", "1")
	defer func() {
		os.Unsetenv("SLT_TEST_CANCEL")
	}()
	cmdApi := prepareTestCmd(time.Second)
	err := cmdApi.Start()
	assert.NoError(t, err)
	if err != nil {
		return
	}
	defer cmdApi.Wait()
	defer cmdApi.Cleanup()

	err = cmdApi.Cancel()
	assert.Nil(t, err)
	if runtime.GOOS == "windows" {
		pid := cmdApi.GetPID()
		filename := strconv.Itoa(pid) + ".cancel"
		_, err = os.Stat(filename)
		assert.False(t, os.IsNotExist(err), fmt.Sprintf("expected %s to exist", filename))
	}
}
