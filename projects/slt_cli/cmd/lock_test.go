/*******************************************************************************
 * @file
 * @brief Tests the CLI command group for recipe lockfiles.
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
	"io"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"

	"github.com/fatih/color"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubLockCheckUpdatesSettings mocks GetSettings while keeping real path normalization.
func stubLockCheckUpdatesSettings(t *testing.T, ctrl *gomock.Controller, settings map[string]string) {
	t.Helper()
	if settings == nil {
		settings = map[string]string{}
	}
	realUtil := utilAPI
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	utilAPI = mockUtilAPI
	t.Cleanup(func() { utilAPI = realUtil })

	mockUtilAPI.EXPECT().GetSettings().Return(settings).AnyTimes()
	mockUtilAPI.EXPECT().NormalizeLockCreatePaths(gomock.Any(), gomock.Any()).DoAndReturn(
		func(recipePath, outputPath string) (string, string, error) {
			return realUtil.NormalizeLockCreatePaths(recipePath, outputPath)
		},
	).AnyTimes()
	mockUtilAPI.EXPECT().NormalizeLockUpdatePaths(gomock.Any(), gomock.Any()).DoAndReturn(
		func(recipePath, lockfilePath string) (string, string, error) {
			return realUtil.NormalizeLockUpdatePaths(recipePath, lockfilePath)
		},
	).AnyTimes()
}

func TestLockCreateCmd(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	explicitFile := filepath.Join(slttestlib.TempDir(t), "input", "pkg.slt")
	explicitOutput := filepath.Join(slttestlib.TempDir(t), "output", "pkg.lock")

	tests := []struct {
		name         string
		cliArgs      []string
		expectedArgs commands.Args
		coreResult   string
	}{
		{
			name:    "uses local pkg.slt by default",
			cliArgs: []string{"lock", "create"},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     filepath.Join(cwd, "pkg.slt"),
				metadata.ArgOutput:       filepath.Join(cwd, "pkg.lock"),
				metadata.ArgJsonOutput:   false,
				metadata.ArgOffline:      false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "OK",
		},
		{
			name: "derives default output from explicit file",
			cliArgs: []string{
				"lock", "create",
				"-f", explicitFile,
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     explicitFile,
				metadata.ArgOutput:       filepath.Join(filepath.Dir(explicitFile), "pkg.lock"),
				metadata.ArgJsonOutput:   false,
				metadata.ArgOffline:      false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "OK",
		},
		{
			name: "forwards explicit file output and json",
			cliArgs: []string{
				"lock", "create",
				"-f", explicitFile,
				"--output", explicitOutput,
				"--json",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     explicitFile,
				metadata.ArgOutput:       explicitOutput,
				metadata.ArgJsonOutput:   true,
				metadata.ArgOffline:      false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: `{"lock":"` + explicitOutput + `"}`,
		},
		{
			name: "forwards offline flag",
			cliArgs: []string{
				"lock", "create",
				"-f", explicitFile,
				"--offline",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     explicitFile,
				metadata.ArgOutput:       filepath.Join(filepath.Dir(explicitFile), "pkg.lock"),
				metadata.ArgJsonOutput:   false,
				metadata.ArgOffline:      true,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "OK",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearAllCommandLine()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			stubLockCheckUpdatesSettings(t, ctrl, nil)

			coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
			coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
			coreAPIMock.EXPECT().LockCreate(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
				assert.Equal(t, tt.expectedArgs, args)
				return tt.coreResult, nil
			})
			coreAPI = coreAPIMock

			rootCmd.SetArgs(tt.cliArgs)
			stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
				err := rootCmd.Execute()
				assert.Nil(t, err)
			})

			assert.Equal(t, tt.coreResult+"\n", stdout)
			assert.Equal(t, "", stderr)
		})
	}
}

func TestLockUpdateCmd(t *testing.T) {
	cwd, err := os.Getwd()
	assert.NoError(t, err)

	explicitFile := filepath.Join(slttestlib.TempDir(t), "input", "recipe.slt")
	recipeLock := filepath.Join(filepath.Dir(explicitFile), "recipe.lock")
	customLock := filepath.Join(slttestlib.TempDir(t), "locks", "custom.lock")

	tests := []struct {
		name         string
		cliArgs      []string
		expectedArgs commands.Args
		coreResult   string
	}{
		{
			name:    "uses local pkg.slt by default",
			cliArgs: []string{"lock", "update"},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     filepath.Join(cwd, "pkg.slt"),
				metadata.ArgLockfile:     filepath.Join(cwd, "pkg.lock"),
				metadata.ArgDryRun:       false,
				metadata.ArgJsonOutput:   false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "OK",
		},
		{
			name: "derives lock from explicit recipe file",
			cliArgs: []string{
				"lock", "update",
				"-f", explicitFile,
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     explicitFile,
				metadata.ArgLockfile:     recipeLock,
				metadata.ArgDryRun:       false,
				metadata.ArgJsonOutput:   false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "OK",
		},
		{
			name: "forwards explicit file and json",
			cliArgs: []string{
				"lock", "update",
				"-f", explicitFile,
				"--json",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     explicitFile,
				metadata.ArgLockfile:     recipeLock,
				metadata.ArgDryRun:       false,
				metadata.ArgJsonOutput:   true,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: `{"lock":"` + recipeLock + `"}`,
		},
		{
			name: "forwards explicit lockfile path",
			cliArgs: []string{
				"lock", "update",
				"-f", explicitFile,
				"--lockfile", customLock,
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     explicitFile,
				metadata.ArgLockfile:     customLock,
				metadata.ArgDryRun:       false,
				metadata.ArgJsonOutput:   false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "OK",
		},
		{
			name: "forwards dry run flag",
			cliArgs: []string{
				"lock", "update",
				"-f", explicitFile,
				"--dry-run",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     explicitFile,
				metadata.ArgLockfile:     recipeLock,
				metadata.ArgDryRun:       true,
				metadata.ArgJsonOutput:   false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "OK",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearAllCommandLine()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			stubLockCheckUpdatesSettings(t, ctrl, nil)

			coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
			coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
			coreAPIMock.EXPECT().LockUpdate(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
				assert.Equal(t, tt.expectedArgs, args)
				return tt.coreResult, nil
			})
			coreAPI = coreAPIMock

			rootCmd.SetArgs(tt.cliArgs)
			stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
				err := rootCmd.Execute()
				assert.Nil(t, err)
			})

			assert.Equal(t, tt.coreResult+"\n", stdout)
			assert.Equal(t, "", stderr)
		})
	}
}

func TestLockCreateCmdHasOfflineFlag(t *testing.T) {
	flag := lockCreateCmd.Flags().Lookup("offline")
	require.NotNil(t, flag)
	assert.Equal(t, "resolve dependencies from local cache only", flag.Usage)
}

func TestLockUpdateCmdHasNoOutputFlag(t *testing.T) {
	assert.Nil(t, lockUpdateCmd.Flags().Lookup("output"))
}

func TestLockUpdateCmdHasLockfileFlag(t *testing.T) {
	flag := lockUpdateCmd.Flags().Lookup("lockfile")
	require.NotNil(t, flag)
	assert.Equal(t, "output lock file", flag.Usage)
}

func TestLockUpdateCmdHasDryRunFlag(t *testing.T) {
	flag := lockUpdateCmd.Flags().Lookup("dry-run")
	require.NotNil(t, flag)
	assert.Equal(t, "preview lockfile changes without writing", flag.Usage)
}

func TestLockUpdateCmdFormatsDryRunWithColors(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	stubLockCheckUpdatesSettings(t, ctrl, nil)

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
	coreAPIMock.EXPECT().LockUpdate(gomock.Any()).Return("Package Changes:\n\na 1.0.0 → 2.0.0\n\nUnchanged Packages:\n\nb 3.0.0", nil)
	coreAPI = coreAPIMock

	rootCmd.SetArgs([]string{"lock", "update", "--dry-run"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})

	assert.Equal(t, "", stderr)
	stdout = stripANSIEscapes(stdout)
	assert.Equal(t, "Package Changes:\n"+
		"a  1.0.0  →  2.0.0\n"+
		"Unchanged Packages:\n"+
		"b  3.0.0\n", stdout)
}

func stripANSIEscapes(s string) string {
	ansiPattern := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	return ansiPattern.ReplaceAllString(s, "")
}

func TestPrintLockUpdateDryRunResult(t *testing.T) {
	origJSON := argJsonOutput
	origDryRun := lockUpdateDryRun
	origColorOutput := color.Output
	defer func() {
		argJsonOutput = origJSON
		lockUpdateDryRun = origDryRun
		color.Output = origColorOutput
	}()

	tests := []struct {
		name           string
		jsonOutput     bool
		dryRun         bool
		msg            string
		expectedResult bool
		expectedOutput string
	}{
		{
			name:           "json output bypasses formatter",
			jsonOutput:     true,
			dryRun:         true,
			msg:            "Package Changes:\n\nnone\n\nUnchanged Packages:\n\nnone",
			expectedResult: false,
			expectedOutput: "",
		},
		{
			name:           "non dry run bypasses formatter",
			jsonOutput:     false,
			dryRun:         false,
			msg:            "Package Changes:\n\nnone\n\nUnchanged Packages:\n\nnone",
			expectedResult: false,
			expectedOutput: "",
		},
		{
			name:           "malformed message bypasses formatter",
			jsonOutput:     false,
			dryRun:         true,
			msg:            "unexpected",
			expectedResult: false,
			expectedOutput: "",
		},
		{
			name:           "formats none sections",
			jsonOutput:     false,
			dryRun:         true,
			msg:            "Package Changes:\n\nnone\n\nUnchanged Packages:\n\nnone",
			expectedResult: true,
			expectedOutput: "Package Changes:\nnone\nUnchanged Packages:\nnone\n",
		},
		{
			name:           "formats tabulated sections",
			jsonOutput:     false,
			dryRun:         true,
			msg:            "Package Changes:\n\na 1.0.0 → 2.0.0\nonlytext\n→ 9.9.9\n\nUnchanged Packages:\n\nb 3.0.0\nsolo",
			expectedResult: true,
			expectedOutput: "Package Changes:\n" +
				"a  1.0.0  →  2.0.0\n" +
				"onlytext\n" +
				"    →  9.9.9\n" +
				"Unchanged Packages:\n" +
				"b  3.0.0\n" +
				"solo\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			argJsonOutput = tt.jsonOutput
			lockUpdateDryRun = tt.dryRun

			r, w, err := os.Pipe()
			require.NoError(t, err)
			color.Output = w

			actualResult := printLockUpdateDryRunResult(tt.msg)

			_ = w.Close()
			out, readErr := io.ReadAll(r)
			require.NoError(t, readErr)
			_ = r.Close()

			assert.Equal(t, tt.expectedResult, actualResult)
			assert.Equal(t, tt.expectedOutput, stripANSIEscapes(string(out)))
		})
	}
}

func TestLockCmdShowsHelp(t *testing.T) {
	clearAllCommandLine()

	rootCmd.SetArgs([]string{"lock"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})

	assert.Equal(t, "", stderr)
	assert.NotEmpty(t, stdout)
}

func TestLockTestCmd(t *testing.T) {
	clearAllCommandLine()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	lockPath := filepath.Join(slttestlib.TempDir(t), "pkg.lock")

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().LockValidate(lockPath).Return(nil)
	coreAPI = coreAPIMock

	rootCmd.SetArgs([]string{"lock", "test", "-f", lockPath})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.Nil(t, err)
	})

	assert.Equal(t, "", stdout)
	assert.Equal(t, "", stderr)
}

func TestLockTestCmdIsHidden(t *testing.T) {
	assert.True(t, lockTestCmd.Hidden)
}

func TestLockCreateAndUpdateCmdHaveCheckUpdatesFlag(t *testing.T) {
	createFlag := lockCreateCmd.Flags().Lookup("check-updates")
	require.NotNil(t, createFlag)
	assert.Equal(t, "during dependency resolution, any package updates will be applied", createFlag.Usage)
	assert.Equal(t, "true", createFlag.DefValue)

	updateFlag := lockUpdateCmd.Flags().Lookup("check-updates")
	require.NotNil(t, updateFlag)
	assert.Equal(t, "during dependency resolution, any package updates will be applied", updateFlag.Usage)
	assert.Equal(t, "true", updateFlag.DefValue)
}

func TestLockCreateAndUpdateCheckUpdates(t *testing.T) {
	explicitFile := filepath.Join(slttestlib.TempDir(t), "input", "pkg.slt")
	derivedLock := filepath.Join(filepath.Dir(explicitFile), "pkg.lock")

	tests := []struct {
		name             string
		cliArgs          []string
		settings         map[string]string
		wantCheckUpdates bool
		callCreate       bool
	}{
		{
			name:             "create defaults to true",
			cliArgs:          []string{"lock", "create", "-f", explicitFile},
			settings:         nil,
			wantCheckUpdates: true,
			callCreate:       true,
		},
		{
			name:             "create explicit false wins over settings true",
			cliArgs:          []string{"lock", "create", "-f", explicitFile, "--check-updates=0"},
			settings:         map[string]string{metadata.ArgCheckUpdates: "true"},
			wantCheckUpdates: false,
			callCreate:       true,
		},
		{
			name:             "create uses settings false when flag unset",
			cliArgs:          []string{"lock", "create", "-f", explicitFile},
			settings:         map[string]string{metadata.ArgCheckUpdates: "false"},
			wantCheckUpdates: false,
			callCreate:       true,
		},
		{
			name:             "create uses settings true when flag unset",
			cliArgs:          []string{"lock", "create", "-f", explicitFile},
			settings:         map[string]string{metadata.ArgCheckUpdates: "true"},
			wantCheckUpdates: true,
			callCreate:       true,
		},
		{
			name:             "update defaults to true",
			cliArgs:          []string{"lock", "update", "-f", explicitFile},
			settings:         nil,
			wantCheckUpdates: true,
			callCreate:       false,
		},
		{
			name:             "update explicit false wins over settings true",
			cliArgs:          []string{"lock", "update", "-f", explicitFile, "--check-updates=0"},
			settings:         map[string]string{metadata.ArgCheckUpdates: "true"},
			wantCheckUpdates: false,
			callCreate:       false,
		},
		{
			name:             "update uses settings false when flag unset",
			cliArgs:          []string{"lock", "update", "-f", explicitFile},
			settings:         map[string]string{metadata.ArgCheckUpdates: "false"},
			wantCheckUpdates: false,
			callCreate:       false,
		},
		{
			name:             "update uses settings true when flag unset",
			cliArgs:          []string{"lock", "update", "-f", explicitFile},
			settings:         map[string]string{metadata.ArgCheckUpdates: "true"},
			wantCheckUpdates: true,
			callCreate:       false,
		},
		{
			name:             "update dry-run still resolves check-updates",
			cliArgs:          []string{"lock", "update", "-f", explicitFile, "--dry-run", "--check-updates=0"},
			settings:         map[string]string{metadata.ArgCheckUpdates: "true"},
			wantCheckUpdates: false,
			callCreate:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearAllCommandLine()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			stubLockCheckUpdatesSettings(t, ctrl, tt.settings)

			coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
			coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).AnyTimes().Return(nil)
			if tt.callCreate {
				coreAPIMock.EXPECT().LockCreate(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
					checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
					assert.True(t, ok, "ArgCheckUpdates should be a bool")
					assert.Equal(t, tt.wantCheckUpdates, checkUpdates)
					assert.Equal(t, explicitFile, args[metadata.ArgFileName])
					assert.Equal(t, derivedLock, args[metadata.ArgOutput])
					return "OK", nil
				})
			} else {
				coreAPIMock.EXPECT().LockUpdate(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
					checkUpdates, ok := args[metadata.ArgCheckUpdates].(bool)
					assert.True(t, ok, "ArgCheckUpdates should be a bool")
					assert.Equal(t, tt.wantCheckUpdates, checkUpdates)
					assert.Equal(t, explicitFile, args[metadata.ArgFileName])
					assert.Equal(t, derivedLock, args[metadata.ArgLockfile])
					return "OK", nil
				})
			}
			coreAPI = coreAPIMock

			rootCmd.SetArgs(tt.cliArgs)
			slttestlib.StealOutErrAndReport(t, func() {
				err := rootCmd.Execute()
				assert.Nil(t, err)
			})
		})
	}
}
