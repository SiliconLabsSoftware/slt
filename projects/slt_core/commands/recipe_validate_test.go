/*******************************************************************************
 * @file
 * @brief Tests validation of recipe packages and installer-specific properties.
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

//Package commands implementation
package commands

import (
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	mockUtil "slt/slt_libs/mocks/util"
)

func newRecipeValidateTestCore(t *testing.T) *Core {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	return &Core{util: mockUtilAPI}
}

func TestValidateRecipePackage(t *testing.T) {
	core := newRecipeValidateTestCore(t)

	tests := []struct {
		name    string
		pkg     *metadata.RecipePackage
		wantErr string
	}{
		{
			name:    "nil package",
			pkg:     nil,
			wantErr: "package is required",
		},
		{
			name: "unset installer ok",
			pkg:  &metadata.RecipePackage{Id: "matter", Version: "~"},
		},
		{
			name: "archive ok",
			pkg:  &metadata.RecipePackage{Id: "slc-cli", InstallerType: metadata.ArchiveEngine, Version: "1.0"},
		},
		{
			name: "conan ok",
			pkg:  &metadata.RecipePackage{Id: "matter", InstallerType: metadata.ConanEngine, Version: "~"},
		},
		{
			name:    "p2 rejected",
			pkg:     &metadata.RecipePackage{Id: "old", InstallerType: metadata.P2Engine},
			wantErr: `unsupported installer "p2"`,
		},
		{
			name:    "wrong case Conan rejected",
			pkg:     &metadata.RecipePackage{Id: "matter", InstallerType: "Conan"},
			wantErr: `unsupported installer "Conan"`,
		},
		{
			name:    "arbitrary installer rejected",
			pkg:     &metadata.RecipePackage{Id: "x", InstallerType: "foo"},
			wantErr: `unsupported installer "foo"`,
		},
		{
			name: "archive with escape still ok for now (future property gate)",
			pkg: &metadata.RecipePackage{
				Id:            "slc-cli",
				InstallerType: metadata.ArchiveEngine,
				Escape:        true,
				Channel:       "2026-12",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := core.validateRecipePackage(tt.pkg)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
			if tt.pkg != nil {
				assert.Contains(t, err.Error(), tt.pkg.Id)
			}
		})
	}
}

func TestValidateRecipePackageVersion(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec("1.16.13@silabs").Return(fmt.Errorf("invalid version: contains disallowed character \"@\""))
	core := &Core{util: mockUtilAPI}

	err := core.validateRecipePackage(&metadata.RecipePackage{
		Id:            "commander",
		Version:       "1.16.13@silabs",
		InstallerType: metadata.ArchiveEngine,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `package "commander"`)
	assert.Contains(t, err.Error(), "invalid version")
}

func TestSupportedRecipeEngines(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		core := newRecipeValidateTestCore(t)
		got, err := core.supportedRecipeEngines()
		require.NoError(t, err)
		assert.Equal(t, []string{"archive", "conan"}, got)
	})
	t.Run("config error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
		mockUtilAPI.EXPECT().GetConfigVal("engines").Return("", fmt.Errorf("config boom"))
		core := &Core{util: mockUtilAPI}
		_, err := core.supportedRecipeEngines()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get engines from config")
	})
	t.Run("empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
		mockUtilAPI.EXPECT().GetConfigVal("engines").Return("   ", nil)
		core := &Core{util: mockUtilAPI}
		_, err := core.supportedRecipeEngines()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "engines config is empty")
	})
}

func TestReadRecipeContentRejectsUnsupportedInstaller(t *testing.T) {
	core := newRecipeValidateTestCore(t)

	tests := []struct {
		name    string
		toml    string
		wantErr string
	}{
		{
			name: "p2 installer fails",
			toml: `
version = 1
release-stream = "2026-12"
[dependency]
  old = { version = "1.0", installer = "p2" }
`,
			wantErr: `unsupported installer "p2"`,
		},
		{
			name: "archive and conan ok",
			toml: `
version = 1
release-stream = "2026-12"
[dependency]
  matter = { version = "~", installer = "conan" }
  tools = { version = "1.0", installer = "archive" }
`,
		},
		{
			name: "unset installer ok",
			toml: `
version = 1
release-stream = "2026-12"
[dependency]
  matter = "~"
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recipe, err := core.ReadRecipeContent([]byte(tt.toml))
			if tt.wantErr == "" {
				require.NoError(t, err)
				require.NotNil(t, recipe)
				return
			}
			require.Error(t, err)
			assert.Nil(t, recipe)
			assert.Contains(t, err.Error(), "recipe is not valid")
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}
