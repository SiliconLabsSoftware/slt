/*******************************************************************************
 * @file
 * @brief Tests resolution of GUI assets and initialization of the core API for the server.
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

package webutil

import (
	"errors"
	"testing"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/assets"
	mock_assets "slt/slt_libs/mocks/assets"
	mockCore "slt/slt_libs/mocks/core"
	"slt/slt_web_server/api/presenter"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var assetsAPIMock *mock_assets.MockAssetsAPI

func TestGetGuiDir(t *testing.T) {
	ctrl := gomock.NewController(t)
	webUtilAPI := NewWebUtilAPI()
	assetsAPIMock = mock_assets.NewMockAssetsAPI(ctrl)
	path := "some/path/gui"

	assetsAPIMock.EXPECT().SyncAssetByType(assets.AssetTypeGui).Times(1).Return(path, nil)
	assetsAPI = assetsAPIMock
	res, err := webUtilAPI.GetGuiDir()
	assert.Nil(t, err)
	assert.Equal(t, path, res)
}

func TestGetGuiDirSyncAssetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	webUtilAPI := NewWebUtilAPI()

	assetsAPIMock = mock_assets.NewMockAssetsAPI(ctrl)

	expected := ""
	inputerr := errors.New("some sync asset error")
	assetsAPIMock.EXPECT().SyncAssetByType(assets.AssetTypeGui).Times(1).Return(expected, inputerr)

	assetsAPI = assetsAPIMock

	res, err := webUtilAPI.GetGuiDir()

	assert.Equal(t, "could not sync AssetTypeGui with error: some sync asset error", err.Error())
	assert.Equal(t, expected, res)
}

func TestSetAndGetSltVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
	}{
		{name: "release version", version: "1.2.1-101"},
		{name: "local build version", version: "0.0.1"},
		{name: "empty version", version: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetSltVersion(tt.version)
			assert.Equal(t, tt.version, GetSltVersion())
		})
	}
	SetSltVersion("")
}

func TestGetCoreInstanceSetsSltVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
	}{
		{name: "propagates release version", version: "1.2.1-101"},
		{name: "propagates local build version", version: "0.0.1"},
		{name: "propagates empty version", version: ""},
	}

	origNewCoreAPI := newCoreAPI
	defer func() {
		newCoreAPI = origNewCoreAPI
		SetSltVersion("")
	}()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

			SetSltVersion(tt.version)
			mockCoreAPI.EXPECT().SetSltVersion(tt.version).Times(1)
			mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)

			newCoreAPI = func() commands.CoreAPI { return mockCoreAPI }

			api := &webUtilAPI{}
			got, err := api.GetCoreInstance("clientId", presenter.Progress{})
			assert.NoError(t, err)
			assert.Equal(t, mockCoreAPI, got)
		})
	}
}

func TestGetCoreInstance_CoverageGaps(t *testing.T) {
	origNewCoreAPI := newCoreAPI
	origVersion := GetSltVersion()
	defer func() {
		newCoreAPI = origNewCoreAPI
		SetSltVersion(origVersion)
	}()

	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "progress consumer updates progress and sends websocket message",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
				SetSltVersion("9.9.9")
				mockCoreAPI.EXPECT().SetSltVersion("9.9.9").Times(1)

				var captured *metadata.ProgressInfo
				mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).DoAndReturn(
					func(info *metadata.ProgressInfo) error {
						captured = info
						return nil
					},
				)
				newCoreAPI = func() commands.CoreAPI { return mockCoreAPI }

				progress := presenter.Progress{OperationId: "op-1", Status: "running"}
				got, err := (&webUtilAPI{}).GetCoreInstance("client-xyz", progress)
				require.NoError(t, err)
				assert.Equal(t, mockCoreAPI, got)
				require.NotNil(t, captured)
				require.NotNil(t, captured.ProgressConsumer)

				// No connected clients: SendMessageToClient still exercises the marshal/lookup path.
				require.NotPanics(t, func() {
					captured.ProgressConsumer(metadata.ProgressReport{Label: "Installing…", Progress: 42})
				})
			},
		},
		{
			name: "SetProgressInfo failure is returned",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
				SetSltVersion("1.0.0")
				mockCoreAPI.EXPECT().SetSltVersion("1.0.0").Times(1)
				mockCoreAPI.EXPECT().SetProgressInfo(gomock.Any()).Return(errors.New("progress setup failed"))
				newCoreAPI = func() commands.CoreAPI { return mockCoreAPI }

				got, err := (&webUtilAPI{}).GetCoreInstance("clientId", presenter.Progress{})
				require.ErrorContains(t, err, "progress setup failed")
				assert.Equal(t, mockCoreAPI, got)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
