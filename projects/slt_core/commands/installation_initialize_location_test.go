/*******************************************************************************
 * @file
 * @brief Tests initialization of the installation location confirmation state.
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

// Package commands unit tests
package commands

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/settings"
	slttestlib "slt/slt_test_lib"
)

func TestInstallationInitializeLocationConfirmation(t *testing.T) {
	tests := []struct {
		name            string
		setupSettings   func(*testing.T, string)
		toolsData       []byte
		toolsErr        error
		expectToolsRead bool
		wantConfirmed   bool
	}{
		{
			name: "explicit true is preserved",
			setupSettings: func(t *testing.T, global string) {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
				require.NoError(t, settings.SetInstallationsLocationConfirmed(global, true))
			},
			wantConfirmed: true,
		},
		{
			name: "explicit false is preserved",
			setupSettings: func(t *testing.T, global string) {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
				require.NoError(t, settings.SetInstallationsLocationConfirmed(global, false))
			},
			wantConfirmed: false,
		},
		{
			name: "missing setting with registered installer becomes true",
			setupSettings: func(t *testing.T, global string) {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
			},
			toolsData:       []byte(`{"simplicity-installer":[{"id":"simplicity-installer"}]}`),
			expectToolsRead: true,
			wantConfirmed:   true,
		},
		{
			name: "missing setting with absent installer becomes false",
			setupSettings: func(t *testing.T, global string) {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
			},
			toolsData:       []byte(`{"other-tool":[{"id":"other-tool"}]}`),
			expectToolsRead: true,
			wantConfirmed:   false,
		},
		{
			name: "missing setting with empty installer entry becomes false",
			setupSettings: func(t *testing.T, global string) {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
			},
			toolsData:       []byte(`{"simplicity-installer":[]}`),
			expectToolsRead: true,
			wantConfirmed:   false,
		},
		{
			name: "missing setting with malformed tools registry becomes false",
			setupSettings: func(t *testing.T, global string) {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
			},
			toolsData:       []byte(`not-json`),
			expectToolsRead: true,
			wantConfirmed:   false,
		},
		{
			name: "missing setting with unreadable tools registry becomes false",
			setupSettings: func(t *testing.T, global string) {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
			},
			toolsErr:        errors.New("read failed"),
			expectToolsRead: true,
			wantConfirmed:   false,
		},
		{
			name:            "missing settings file with registered installer creates confirmed section",
			toolsData:       []byte(`{"simplicity-installer":[{"id":"simplicity-installer"}]}`),
			expectToolsRead: true,
			wantConfirmed:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global := filepath.Join(slttestlib.TempDir(t), "slt")
			if tt.setupSettings != nil {
				tt.setupSettings(t, global)
			}

			ctrl := gomock.NewController(t)
			utilMock := mock_util.NewMockUtilAPI(ctrl)
			systemMock := mock_util.NewMockSystemAPI(ctrl)
			utilMock.EXPECT().GlobalSltDir().Return(global)
			if tt.expectToolsRead {
				systemMock.EXPECT().
					OSReadFile(filepath.Join(filepath.Dir(global), "tools.json")).
					Return(tt.toolsData, tt.toolsErr)
			}

			lockReleased := false
			core := &Core{
				util:   utilMock,
				system: systemMock,
				lockCoreFn: func() (func(), error) {
					return func() { lockReleased = true }, nil
				},
			}

			err := core.InstallationInitializeLocationConfirmation()

			require.NoError(t, err)
			assert.True(t, lockReleased)
			section, defined, inspectErr := settings.InspectInstallations(global)
			require.NoError(t, inspectErr)
			require.True(t, defined)
			assert.True(t, section.LocationConfirmedDefined())
			assert.Equal(t, tt.wantConfirmed, section.LocationConfirmed)
		})
	}
}

func TestInstallationInitializeLocationConfirmationErrors(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*testing.T, string)
		lockError error
		wantError string
	}{
		{
			name:      "core lock failure",
			lockError: errors.New("lock failed"),
			wantError: "lock failed",
		},
		{
			name: "invalid settings",
			setup: func(t *testing.T, global string) {
				slttestlib.CreateTestFile(t, settings.Path(global), "[installations]\nactive = [")
			},
			wantError: "inspect installation location setting",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global := filepath.Join(slttestlib.TempDir(t), "slt")
			if tt.setup != nil {
				tt.setup(t, global)
			}

			ctrl := gomock.NewController(t)
			utilMock := mock_util.NewMockUtilAPI(ctrl)
			systemMock := mock_util.NewMockSystemAPI(ctrl)
			utilMock.EXPECT().GlobalSltDir().Return(global)

			lockReleased := false
			core := &Core{
				util:   utilMock,
				system: systemMock,
				lockCoreFn: func() (func(), error) {
					if tt.lockError != nil {
						return nil, tt.lockError
					}
					return func() { lockReleased = true }, nil
				},
			}

			err := core.InstallationInitializeLocationConfirmation()

			require.ErrorContains(t, err, tt.wantError)
			assert.Equal(t, tt.lockError == nil, lockReleased)
		})
	}
}
