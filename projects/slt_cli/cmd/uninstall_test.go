/*******************************************************************************
 * @file
 * @brief Tests CLI validation and forwarding of package removal requests.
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
	"errors"
	"io"
	"os"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// All possible arguments for uninstall are indeed detected and forwarded into the argument map.
func TestUninstallSeesAllArgs(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ValidateRefs(gomock.Any()).Return(nil).Times(1)
	utilAPI = mockUtilAPI

	argsMap := commands.Args{}
	argsMap["refs"] = []string{"pkgA/1.2.3"}
	argsMap[metadata.ArgForce] = true
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.ArgSkipRunningCheck] = true
	argsMap[metadata.ArgAll] = false

	// Uninstall calls ensureRunningProcessesStopped first, which calls Running
	coreAPIMock.EXPECT().Running(commands.Args{"refs": []string{"pkgA/1.2.3"}, "json": true}).Return([]metadata.RunningPackage{}, nil).Times(1)
	coreAPIMock.EXPECT().Uninstall(argsMap).Times(1).Return("OK", nil)

	rootCmd.SetArgs([]string{"uninstall", "pkgA/1.2.3", "--force", "--json"})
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

func TestUninstallCmdMissingPath(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	rootCmd.SetArgs([]string{"uninstall", "-f"})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		_ = rootCmd.Execute()
	})

	assert.Contains(t, stderr, "id missed", stderr)
}

func TestUninstallCmd_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "rejects tilde in package ref",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
				coreAPI = coreAPIMock
				mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
				mockUtilAPI.EXPECT().ValidateRefs([]string{"pkg/~1.0"}).Return(nil)
				utilAPI = mockUtilAPI
				origEnsure := ensureRunningProcessesStoppedFunc
				t.Cleanup(func() {
					ensureRunningProcessesStoppedFunc = origEnsure
					uninstallAll = false
					clearAllCommandLine()
				})

				rootCmd.SetArgs([]string{"uninstall", "pkg/~1.0"})
				_, stderr := slttestlib.StealOutErrAndReport(t, func() {
					_ = rootCmd.Execute()
				})
				assert.Contains(t, stderr, "does not support ~")
			},
		},
		{
			name: "uninstall --all clears running refs and forwards ArgAll",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
				coreAPI = coreAPIMock
				mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
				mockUtilAPI.EXPECT().ValidateRefs([]string{}).Return(nil)
				utilAPI = mockUtilAPI

				origEnsure := ensureRunningProcessesStoppedFunc
				t.Cleanup(func() {
					ensureRunningProcessesStoppedFunc = origEnsure
					uninstallAll = false
					clearAllCommandLine()
				})

				var gotRunning commands.Args
				var gotFilterAll bool
				var gotOperation string
				ensureRunningProcessesStoppedFunc = func(runningArgs commands.Args, filterAll bool, operation string) error {
					gotRunning = runningArgs
					gotFilterAll = filterAll
					gotOperation = operation
					return nil
				}

				coreAPIMock.EXPECT().Uninstall(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
					assert.Equal(t, true, args[metadata.ArgAll])
					assert.Equal(t, []string{}, args["refs"])
					assert.Equal(t, true, args[metadata.ArgSkipRunningCheck])
					return "OK", nil
				})

				rootCmd.SetArgs([]string{"uninstall", "--all", "--json"})
				stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
					err := rootCmd.Execute()
					require.NoError(t, err)
				})
				assert.Equal(t, "OK\n", stdout)
				assert.Equal(t, "", stderr)
				assert.Equal(t, []string{}, gotRunning["refs"])
				assert.Equal(t, true, gotRunning["json"])
				assert.True(t, gotFilterAll)
				assert.Equal(t, "uninstall", gotOperation)
			},
		},
		{
			name: "ensureRunningProcessesStoppedFunc error stops uninstall",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
				coreAPI = coreAPIMock
				mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
				mockUtilAPI.EXPECT().ValidateRefs([]string{"pkgA"}).Return(nil)
				utilAPI = mockUtilAPI

				origEnsure := ensureRunningProcessesStoppedFunc
				t.Cleanup(func() {
					ensureRunningProcessesStoppedFunc = origEnsure
					uninstallAll = false
					clearAllCommandLine()
				})
				ensureRunningProcessesStoppedFunc = func(commands.Args, bool, string) error {
					return errors.New("processes still running")
				}

				rootCmd.SetArgs([]string{"uninstall", "pkgA"})
				_, stderr := slttestlib.StealOutErrAndReport(t, func() {
					_ = rootCmd.Execute()
				})
				assert.Contains(t, stderr, "processes still running")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
