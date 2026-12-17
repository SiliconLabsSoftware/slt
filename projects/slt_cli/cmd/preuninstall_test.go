/*******************************************************************************
 * @file
 * @brief Tests command-line invocation of archive preuninstall hooks.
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
	"bytes"
	"errors"
	"io"
	"os"
	"runtime"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	slttestlib "slt/slt_test_lib"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// TestPreuninstallSeesAllArgs verifies that all arguments are properly detected and forwarded to the core API.
func TestPreuninstallSeesAllArgs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	expectedArgs := commands.Args{
		"ref":                  "pkgA/1.2.3",
		metadata.ArgJsonOutput: false,
		"uncOutput":            runtime.GOOS == "windows" && argUncOutput,
	}

	coreAPIMock.EXPECT().RunPreUninstall(expectedArgs).Times(1).Return("OK", nil)

	rootCmd.SetArgs([]string{"preuninstall", "pkgA/1.2.3"})
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := rootCmd.Execute()
	w.Close()

	if assert.Nil(t, err) {
		data, _ := io.ReadAll(r)
		assert.Equal(t, "OK\n", string(data))
	}
}

// TestPreuninstallWithJsonOutput verifies JSON output mode works correctly.
func TestPreuninstallWithJsonOutput(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	expectedArgs := commands.Args{
		"ref":                  "my-package/2.0.0",
		metadata.ArgJsonOutput: true,
		"uncOutput":            runtime.GOOS == "windows" && argUncOutput,
	}

	coreAPIMock.EXPECT().RunPreUninstall(expectedArgs).Times(1).Return(`{"status":"success"}`, nil)

	rootCmd.SetArgs([]string{"preuninstall", "my-package/2.0.0", "--json"})
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := rootCmd.Execute()
	w.Close()

	if assert.Nil(t, err) {
		data, _ := io.ReadAll(r)
		assert.Equal(t, "{\"status\":\"success\"}\n", string(data))
	}
}

// TestPreuninstallWithIdOnly verifies that preuninstall works with just an ID (no version).
func TestPreuninstallWithIdOnly(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	expectedArgs := commands.Args{
		"ref":                  "my-package",
		metadata.ArgJsonOutput: false,
		"uncOutput":            runtime.GOOS == "windows" && argUncOutput,
	}

	coreAPIMock.EXPECT().RunPreUninstall(expectedArgs).Times(1).Return("Preuninstall completed", nil)

	rootCmd.SetArgs([]string{"preuninstall", "my-package"})
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := rootCmd.Execute()
	w.Close()

	if assert.Nil(t, err) {
		data, _ := io.ReadAll(r)
		assert.Equal(t, "Preuninstall completed\n", string(data))
	}
}

// TestPreuninstallError verifies that errors from RunPreUninstall are properly reported.
func TestPreuninstallError(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	expectedArgs := commands.Args{
		"ref":                  "non-existent-pkg/1.0.0",
		metadata.ArgJsonOutput: false,
		"uncOutput":            runtime.GOOS == "windows" && argUncOutput,
	}

	coreAPIMock.EXPECT().RunPreUninstall(expectedArgs).Times(1).Return("", errors.New("package not found"))

	exitCalled := false
	exitFn = func(code int) {
		assert.Equal(t, 1, code)
		exitCalled = true
	}

	rootCmd.SetArgs([]string{"preuninstall", "non-existent-pkg/1.0.0"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, exitCalled)
	assert.Contains(t, stdout+stderr, "package not found")
}

// TestPreuninstallMissingArg verifies that missing the required ref argument produces an error.
func TestPreuninstallMissingArg(t *testing.T) {
	clearAllCommandLine()

	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"preuninstall"})

	err := rootCmd.Execute()
	assert.NotNil(t, err)
	assert.Contains(t, actual.String(), "accepts 1 arg(s)")
}

// TestPreuninstallJsonOutputStealsStdout verifies that JSON mode properly captures stdout.
func TestPreuninstallJsonOutputStealsStdout(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	mockFunc := func(_ commands.Args) (string, error) {
		return `{"result": "clean output"}`, nil
	}
	coreAPIMock.EXPECT().RunPreUninstall(gomock.Any()).DoAndReturn(mockFunc)

	logCap := captureValveLogs()
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.SetArgs([]string{"preuninstall", "test-pkg", "--json"})
		rootCmd.Execute()
	})
	printValveLogs(t, logCap)

	assert.Equal(t, "{\"result\": \"clean output\"}\n", stdout)
	assert.Empty(t, stderr)
}
