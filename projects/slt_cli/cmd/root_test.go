/*******************************************************************************
 * @file
 * @brief Tests root command setup, shared flags, and installation preflight.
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
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

var sltCliPkgs []metadata.Package

func initRootMocks(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilAPIMock = mock_util.NewMockUtilAPI(ctrl)
	systemAPIMock = mock_util.NewMockSystemAPI(ctrl)
	utilAPI = utilAPIMock
	utilSystemAPI = systemAPIMock

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
}

func rootTestCleanUp() {
	utilAPI = util.NewUtilAPI()
	utilSystemAPI = util.NewSystemAPI()
	coreAPI = commands.NewCoreAPI()
	os.Setenv("UNIT_TESTING_ACTIVE", "1")
}

func TestRootcmds(t *testing.T) {
	// Test the root command with no args that should show help
	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{""})
	err := rootCmd.Execute()
	assert.Nil(t, err)
	assert.True(t, strings.HasPrefix(actual.String(), "CLI interface to Silicon Labs Package Manager"), actual.String())

	// Pass in "help" directly
	actual = new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"help"})
	err = rootCmd.Execute()
	assert.True(t, strings.HasPrefix(actual.String(), "CLI interface to Silicon Labs Package Manager"), actual.String())

	// If we pass in an invalid command, then it should error and show Usage
	actual = new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"boomslang"})
	err = rootCmd.Execute()
	assert.True(t, strings.Contains(actual.String(), "Unknown command 'boomslang'"), actual.String())
	assert.True(t, strings.HasPrefix(actual.String(), "Usage"), actual.String())

	// Test the --version command
	sltVersion = "2.3.2"
	actual = new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"--version"})
	err = rootCmd.Execute()
	assert.Nil(t, err)
	assert.Equal(t, "SLT version: 2.3.2\n", actual.String())
	showVersion = false
}

func TestRequiresActiveInstallation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "package command", args: []string{"locate"}, want: true},
		{name: "extension command", args: []string{"vendor-tool"}, want: true},
		{name: "help", args: []string{"install", "--help"}, want: false},
		{name: "version", args: []string{"--version"}, want: false},
		{name: "settings", args: []string{"settings"}, want: false},
		{name: "log export", args: []string{"log", "export"}, want: false},
		{name: "daemon start", args: []string{"daemon", "--start"}, want: false},
		{name: "daemon run", args: []string{"daemon", "--run"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, requiresActiveInstallation(tt.args))
		})
	}
}

func TestExecutePreflightStopsBackgroundPackageWork(t *testing.T) {
	originalArgs := os.Args
	originalResolve := resolveActiveSltDirFn
	originalUpdate := updateToolsAsyncFn
	originalPrepare := prepareApackCommandsFunc
	originalExit := exitFn
	defer func() {
		os.Args = originalArgs
		resolveActiveSltDirFn = originalResolve
		updateToolsAsyncFn = originalUpdate
		prepareApackCommandsFunc = originalPrepare
		exitFn = originalExit
	}()

	os.Args = []string{"slt", "locate"}
	resolveActiveSltDirFn = func() (string, error) { return "", errors.New("catalog is malformed") }
	updateToolsAsyncFn = func(done chan struct{}) { t.Fatal("SyncTools must not start after failed preflight") }
	prepareApackCommandsFunc = func() error {
		t.Fatal("apack preparation must not start after failed preflight")
		return nil
	}
	exitFn = func(int) {}

	Execute()
}

func TestIsNonInteractiveMode(t *testing.T) {
	t.Run("When SLT_CI is set, we are always in non-interactive mode (CI systems)", func(t *testing.T) {
		defer rootTestCleanUp()
		initRootMocks(t)
		utilAPIMock.EXPECT().GetConfigVal("silentCommands").AnyTimes().Return("", errors.New("error"))
		os.Setenv("SLT_CI", "true")
		defer func() {
			os.Setenv("SLT_CI", "false")
		}()

		assert.True(t, isNonInteractiveMode([]string{}))
		assert.True(t, isNonInteractiveMode([]string{"slt", "install", "aox_analyzer"}))
		assert.True(t, isNonInteractiveMode([]string{"slt", "locate"}))
		assert.True(t, isNonInteractiveMode([]string{"slt"}))
	})

	t.Run("In a non-CI system, we delegate to contents of the argument list", func(t *testing.T) {
		defer rootTestCleanUp()
		initRootMocks(t)
		os.Setenv("SLT_CI", "false")
		utilAPIMock.EXPECT().GetConfigVal("silentCommands").AnyTimes().Return("test", nil)
		// The program argument alone should never ask
		assert.False(t, isNonInteractiveMode([]string{"slt"}))
		// Normal situation
		assert.True(t, isNonInteractiveMode([]string{"slt", "test"}))
		// Explicit opt-out
		assert.True(t, isNonInteractiveMode([]string{"slt", "test", "--non-interactive"}))
		// MCUDT-37188 --json acts as an implicit opt-out (since asking for feedback is obviously not JSON)
		assert.True(t, isNonInteractiveMode([]string{"slt", "test", "--json"}))
	})
}

func TestCheckErr(t *testing.T) {
	if os.Getenv("TEST_CHECK_ERROR") == "1" {
		exitFn = os.Exit
		defer func() {
			exitFn = exitFnTest
		}()
		checkErr(fmt.Errorf("test error"))
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestCheckErr")
	cmd.Env = append(os.Environ(), "TEST_CHECK_ERROR=1")
	err := cmd.Run()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		return
	}
	t.Fatalf("process ran with err %v, want exit status 1", err)
}

func TestCheckErrCase2(t *testing.T) {
	if os.Getenv("TEST_CHECK_ERROR") == "1" {
		exitFn = os.Exit
		defer func() {
			exitFn = exitFnTest
		}()
		argJsonOutput = true
		checkErr(fmt.Errorf("test error"))
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestCheckErrCase2")
	cmd.Env = append(os.Environ(), "TEST_CHECK_ERROR=1")
	err := cmd.Run()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		return
	}
	t.Fatalf("process ran with err %v, want exit status 1", err)
}

func TestPrintResultJSONWithPayloadSkipsSecondaryError(t *testing.T) {
	origExit := exitFn
	origJSON := argJsonOutput
	defer func() {
		exitFn = origExit
		argJsonOutput = origJSON
	}()

	exitCode := 0
	exitFn = func(code int) { exitCode = code }
	argJsonOutput = true

	payload := "{\n  \"status\": \"error\",\n  \"errors\": [],\n  \"warnings\": []\n}"
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		printResult(payload, fmt.Errorf("lint failed with 1 error(s)"))
	})

	assert.Equal(t, 1, exitCode)
	assert.Equal(t, payload+"\n", stdout)
	assert.NotContains(t, stderr, `"error"`)
	assert.NotContains(t, stdout, "lint failed with 1 error(s)")
}

func TestPrintResultJSONWithoutPayloadEmitsErrorObject(t *testing.T) {
	origExit := exitFn
	origJSON := argJsonOutput
	defer func() {
		exitFn = origExit
		argJsonOutput = origJSON
	}()

	exitCode := 0
	exitFn = func(code int) { exitCode = code }
	argJsonOutput = true

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		printResult("", fmt.Errorf("something broke"))
	})

	assert.Equal(t, 1, exitCode)
	assert.Equal(t, "", stdout)
	assert.Contains(t, stderr, `{"error": "something broke"}`)
}

func TestPrintResultJSONPreservesMultilineError(t *testing.T) {
	origExit, origJSON := exitFn, argJsonOutput
	t.Cleanup(func() {
		exitFn, argJsonOutput = origExit, origJSON
	})
	exitCode := 0
	exitFn = func(code int) { exitCode = code }
	argJsonOutput = true

	const message = "install failed\r\n\n\tcheck \"C:\\packages\" <name> & retry"
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		printResult("", errors.New(message))
	})

	assert.Equal(t, 1, exitCode)
	assert.Empty(t, stdout)
	assert.Equal(t, 1, strings.Count(stderr, "\n"))
	assert.True(t, strings.HasSuffix(stderr, "\n"))
	assert.Contains(t, stderr, "<name> & retry")
	var payload map[string]string
	require.NoError(t, json.Unmarshal([]byte(stderr), &payload))
	assert.Equal(t, map[string]string{"error": message}, payload)
}

func TestIsNonInteractiveMode_GetConfigValError(t *testing.T) {
	defer rootTestCleanUp()
	initRootMocks(t)

	// Ensure SLT_CI is not set to "true"
	os.Setenv("SLT_CI", "false")
	defer os.Unsetenv("SLT_CI")

	// Mock GetConfigVal to return an error - this triggers the final "return true" on line 101
	utilAPIMock.EXPECT().GetConfigVal("silentCommands").Times(1).Return("", errors.New("config error"))

	// Call with args that have more than 1 element (to pass len(args) == 1 check)
	// and without --non-interactive or --json flags
	result := isNonInteractiveMode([]string{"slt", "somecommand"})

	// When GetConfigVal returns error, function returns true (line 101)
	assert.True(t, result)
}

func TestRootCmdChangelog(t *testing.T) {
	defer rootTestCleanUp()
	initRootMocks(t)
	defer func() {
		showChangelog = false
		argJsonOutput = false
	}()

	coreAPIMock.EXPECT().ChangeLog(false).Return("1.3\n\tchange\nC:\\temp\\changelog")

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		argJsonOutput = false
		rootCmd.SetArgs([]string{"--changelog"})
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})

	assert.Equal(t, "1.3\n\tchange\nC:\\temp\\changelog\n", stdout)
	assert.Equal(t, "", stderr)
}

func TestRootCmdChangelogJSON(t *testing.T) {
	defer rootTestCleanUp()
	initRootMocks(t)
	defer func() {
		showChangelog = false
		argJsonOutput = false
	}()

	coreAPIMock.EXPECT().ChangeLog(true).Return("[\n  {\n    \"version\": \"1.3\",\n    \"changes\": [\n      \"change\"\n    ]\n  }\n]")

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		argJsonOutput = false
		rootCmd.SetArgs([]string{"--changelog", "--json"})
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})

	assert.Equal(t, "[\n  {\n    \"version\": \"1.3\",\n    \"changes\": [\n      \"change\"\n    ]\n  }\n]\n", stdout)
	assert.Equal(t, "", stderr)
}
