/*******************************************************************************
 * @file
 * @brief Tests command-line linting of release-stream recipe rules.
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
	"os"
	"path/filepath"
	"testing"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	slttestlib "slt/slt_test_lib"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPkgLintCmd(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	explicitFile := filepath.Join(tmpDir, "my_pkg.slt")
	require.NoError(t, os.WriteFile(explicitFile, []byte("version=0\n"), 0o644))

	defaultDir := slttestlib.TempDir(t)
	defaultRecipe := filepath.Join(defaultDir, "pkg.slt")
	require.NoError(t, os.WriteFile(defaultRecipe, []byte("version=0\n"), 0o644))

	tests := []struct {
		name         string
		chdir        string
		cliArgs      []string
		expectedArgs commands.Args
		coreResult   string
	}{
		{
			name:    "uses local pkg.slt by default",
			chdir:   defaultDir,
			cliArgs: []string{"pkg", "lint"},
			expectedArgs: commands.Args{
				metadata.ArgFileName:   defaultRecipe,
				metadata.ArgForce:      false,
				metadata.ArgJsonOutput: false,
			},
			coreResult: "lint - OK",
		},
		{
			name: "forwards explicit file force and json",
			cliArgs: []string{
				"pkg", "lint",
				"-f", explicitFile,
				"--force",
				"--json",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:   explicitFile,
				metadata.ArgForce:      true,
				metadata.ArgJsonOutput: true,
			},
			coreResult: `{"status":"ok","recipe":"","errors":[],"warnings":[]}`,
		},
		{
			name: "forwards --checks as slice",
			cliArgs: []string{
				"pkg", "lint",
				"-f", explicitFile,
				"--checks", "version,channel",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:      explicitFile,
				metadata.ArgForce:         false,
				metadata.ArgJsonOutput:    false,
				metadata.ArgPkgLintChecks: []string{"version", "channel"},
			},
			coreResult: "lint - OK",
		},
		{
			name: "forwards --checks all",
			cliArgs: []string{
				"pkg", "lint",
				"-f", explicitFile,
				"--checks", "all",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:      explicitFile,
				metadata.ArgForce:         false,
				metadata.ArgJsonOutput:    false,
				metadata.ArgPkgLintChecks: []string{"all"},
			},
			coreResult: "lint - OK",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearAllCommandLine()
			if tt.chdir != "" {
				t.Chdir(tt.chdir)
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
			coreAPIMock.EXPECT().PkgLint(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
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

func TestPkgLintCmdMissingRecipe(t *testing.T) {
	clearAllCommandLine()

	missing := filepath.Join(slttestlib.TempDir(t), "missing.slt")
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	rootCmd.SetArgs([]string{"pkg", "lint", "-f", missing})
	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		_ = rootCmd.Execute()
	})
	assert.Contains(t, stderr, "recipe file not found")
}
