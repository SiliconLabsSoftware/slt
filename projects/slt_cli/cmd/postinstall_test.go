/*******************************************************************************
 * @file
 * @brief Tests command-line invocation of archive postinstall hooks.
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

// TestPostinstallSeesAllArgs verifies that all arguments are properly detected and forwarded to the core API.
func TestPostinstallSeesAllArgs(t *testing.T) {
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

	coreAPIMock.EXPECT().RunPostInstall(expectedArgs).Times(1).Return("OK", nil)

	rootCmd.SetArgs([]string{"postinstall", "pkgA/1.2.3"})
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

// TestPostinstallWithJsonOutput verifies JSON output mode works correctly.
func TestPostinstallWithJsonOutput(t *testing.T) {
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

	coreAPIMock.EXPECT().RunPostInstall(expectedArgs).Times(1).Return(`{"status":"success"}`, nil)

	rootCmd.SetArgs([]string{"postinstall", "my-package/2.0.0", "--json"})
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

// TestPostinstallWithIdOnly verifies that postinstall works with just an ID (no version).
func TestPostinstallWithIdOnly(t *testing.T) {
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

	coreAPIMock.EXPECT().RunPostInstall(expectedArgs).Times(1).Return("Postinstall completed", nil)

	rootCmd.SetArgs([]string{"postinstall", "my-package"})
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
		assert.Equal(t, "Postinstall completed\n", string(data))
	}
}

// TestPostinstallError verifies that errors from RunPostInstall are properly reported.
func TestPostinstallError(t *testing.T) {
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

	coreAPIMock.EXPECT().RunPostInstall(expectedArgs).Times(1).Return("", errors.New("package not found"))

	// Mock exit to prevent actual exit during test
	exitCalled := false
	exitFn = func(code int) {
		assert.Equal(t, 1, code)
		exitCalled = true
	}

	rootCmd.SetArgs([]string{"postinstall", "non-existent-pkg/1.0.0"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.True(t, exitCalled)
	assert.Contains(t, stdout+stderr, "package not found")
}

// TestPostinstallMissingArg verifies that missing the required ref argument produces an error.
func TestPostinstallMissingArg(t *testing.T) {
	clearAllCommandLine()

	// Capture Cobra's error output using SetErr
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"postinstall"})

	err := rootCmd.Execute()
	assert.NotNil(t, err)

	// Cobra should report the error about required arguments
	assert.Contains(t, actual.String(), "accepts 1 arg(s)")
}

// TestPostinstallJsonOutputStealsStdout verifies that JSON mode properly captures stdout.
func TestPostinstallJsonOutputStealsStdout(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	// Mock function that prints to stdout during execution (which should be captured)
	mockFunc := func(_ commands.Args) (string, error) {
		return `{"result": "clean output"}`, nil
	}
	coreAPIMock.EXPECT().RunPostInstall(gomock.Any()).DoAndReturn(mockFunc)

	logCap := captureValveLogs()
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.SetArgs([]string{"postinstall", "test-pkg", "--json"})
		rootCmd.Execute()
	})
	printValveLogs(t, logCap)

	// Only the JSON result should be in stdout
	assert.Equal(t, "{\"result\": \"clean output\"}\n", stdout)
	assert.Empty(t, stderr)
}
