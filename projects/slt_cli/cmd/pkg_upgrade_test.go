/*******************************************************************************
 * @file
 * @brief Tests command-line upgrades of recipe release streams and dependencies.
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

func TestPkgUpgradeCmd(t *testing.T) {
	tmpDir := slttestlib.TempDir(t)
	explicitFile := filepath.Join(tmpDir, "my_pkg.slt")
	require.NoError(t, os.WriteFile(explicitFile, []byte("version=1\nrelease-stream=\"2026-12\"\n"), 0o644))

	defaultDir := slttestlib.TempDir(t)
	defaultRecipe := filepath.Join(defaultDir, "pkg.slt")
	require.NoError(t, os.WriteFile(defaultRecipe, []byte("version=1\nrelease-stream=\"2026-12\"\n"), 0o644))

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
			cliArgs: []string{"pkg", "upgrade"},
			expectedArgs: commands.Args{
				metadata.ArgFileName:     defaultRecipe,
				metadata.ArgForce:        false,
				metadata.ArgJsonOutput:   false,
				metadata.ArgCheckUpdates: true,
			},
			coreResult: "2026-12 is already set in recipe",
		},
		{
			name: "forwards file force release-stream json",
			cliArgs: []string{
				"pkg", "upgrade",
				"-f", explicitFile,
				"--force",
				"--release-stream", "2027-6",
				"--json",
			},
			expectedArgs: commands.Args{
				metadata.ArgFileName:      explicitFile,
				metadata.ArgForce:         true,
				metadata.ArgReleaseStream: "2027-6",
				metadata.ArgJsonOutput:    true,
				metadata.ArgCheckUpdates:  true,
			},
			coreResult: `{"status":"ok"}`,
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

			coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
			coreAPIMock.EXPECT().PkgUpgrade(gomock.Any()).DoAndReturn(func(args commands.Args) (string, error) {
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

func TestPkgUpgradeCmdMissingRecipe(t *testing.T) {
	clearAllCommandLine()

	missing := filepath.Join(slttestlib.TempDir(t), "missing.slt")
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock

	rootCmd.SetArgs([]string{"pkg", "upgrade", "-f", missing})
	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		_ = rootCmd.Execute()
	})
	assert.Contains(t, stderr, "recipe file not found")
}
