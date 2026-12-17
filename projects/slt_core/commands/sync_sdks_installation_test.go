/*******************************************************************************
 * @file
 * @brief Tests synchronization of SDK registry entries when the active installation changes.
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

//Package commands unit tests
package commands

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestSyncSDKsInstallationReplacesPreviousSDKsAndKeepsActiveUserAddedExtensions(t *testing.T) {
	sharedDir := slttestlib.TempDir(t)
	globalSltDir := filepath.Join(sharedDir, "slt")
	require.NoError(t, os.MkdirAll(globalSltDir, 0o755))
	sdksFile := filepath.Join(sharedDir, "sdks.json")
	writeSDKInstallationFile(t, sdksFile, []metadata.SiSDK{
		{
			Id: "2024.12.1",
			Extensions: []metadata.SDKPackage{
				{Id: "old-user-added", Version: "1.0.0", UserAdded: true},
			},
		},
		{
			Id: "2025.6.1",
			Extensions: []metadata.SDKPackage{
				{Id: "active-user-added", Version: "2.0.0", UserAdded: true},
			},
		},
	})

	activePkgs := []metadata.LocalPackage{
		installationSDKRoot("2025.6.1"),
		installationSDKExtension("active-extension", "2.0.0", "2025.6.1"),
	}
	core, ctrl := newSDKInstallationProjectionCore(t, globalSltDir, activePkgs, util.NewSystemAPI())
	defer ctrl.Finish()

	siSDKs, err := core.syncSDKsInstallation()
	require.NoError(t, err)
	require.Len(t, siSDKs, 1)
	assert.Equal(t, "2025.6.1", siSDKs[0].Id)
	assert.ElementsMatch(t, []string{"simplicity-sdk", "active-extension", "active-user-added"}, sdkPackageIDs(siSDKs[0].Extensions))
	assert.Equal(t, siSDKs, readSDKInstallationFile(t, sdksFile))
}

func TestSyncSDKsInstallationSwitchesToEmptyInstallation(t *testing.T) {
	sharedDir := slttestlib.TempDir(t)
	globalSltDir := filepath.Join(sharedDir, "slt")
	require.NoError(t, os.MkdirAll(globalSltDir, 0o755))
	sdksFile := filepath.Join(sharedDir, "sdks.json")
	writeSDKInstallationFile(t, sdksFile, []metadata.SiSDK{{
		Id:         "2024.12.1",
		Extensions: []metadata.SDKPackage{{Id: "simplicity-sdk", Version: "2024.12.1"}},
	}})

	core, ctrl := newSDKInstallationProjectionCore(t, globalSltDir, []metadata.LocalPackage{}, util.NewSystemAPI())
	defer ctrl.Finish()

	siSDKs, err := core.syncSDKsInstallation()
	require.NoError(t, err)
	assert.Empty(t, siSDKs)
	assert.Empty(t, readSDKInstallationFile(t, sdksFile))
}

func TestSyncSDKsInstallationReportsMalformedSharedFile(t *testing.T) {
	sharedDir := slttestlib.TempDir(t)
	globalSltDir := filepath.Join(sharedDir, "slt")
	require.NoError(t, os.MkdirAll(globalSltDir, 0o755))
	sdksFile := filepath.Join(sharedDir, "sdks.json")
	require.NoError(t, os.WriteFile(sdksFile, []byte("not json"), 0o600))

	core, ctrl := newSDKInstallationProjectionCore(t, globalSltDir, []metadata.LocalPackage{installationSDKRoot("2025.6.1")}, util.NewSystemAPI())
	defer ctrl.Finish()

	_, err := core.syncSDKsInstallation()
	require.ErrorContains(t, err, "unable to read and parse sdks.json")
	contents, readErr := os.ReadFile(sdksFile)
	require.NoError(t, readErr)
	assert.Equal(t, "not json", string(contents))
}

func TestSyncSDKsInstallationReportsSharedFileWriteFailure(t *testing.T) {
	sharedDir := slttestlib.TempDir(t)
	globalSltDir := filepath.Join(sharedDir, "slt")
	require.NoError(t, os.MkdirAll(globalSltDir, 0o755))
	sdksFile := filepath.Join(sharedDir, "sdks.json")
	sdksCopyFile := filepath.Join(sharedDir, "sdks.json.copy")

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(globalSltDir)
	utilMock.EXPECT().SltDir().Times(0)
	utilMock.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{}, nil)
	systemMock.EXPECT().OSIsNotExist(sdksFile).Times(1).Return(true)
	systemMock.EXPECT().OSCreate(sdksCopyFile).Times(1).Return(nil, errors.New("write blocked"))

	core := &Core{system: systemMock, util: utilMock}
	_, err := core.syncSDKsInstallation()

	require.ErrorContains(t, err, "could not create sdks.json copy file with error: write blocked")
}

func TestSyncSDKsInstallationReportsReadLocalsFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	readErr := errors.New("read locals denied")
	utilMock.EXPECT().ReadLocals().Times(1).Return(nil, readErr)

	siSDKs, err := (&Core{util: utilMock}).syncSDKsInstallation()

	assert.Nil(t, siSDKs)
	require.ErrorIs(t, err, readErr)
	require.ErrorContains(t, err, "SyncSDKsInstallation: read active local packages")
}

func newSDKInstallationProjectionCore(t *testing.T, globalSltDir string, activePkgs []metadata.LocalPackage, system util.SystemAPI) (*Core, *gomock.Controller) {
	t.Helper()
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(globalSltDir)
	utilMock.EXPECT().SltDir().Times(0)
	utilMock.EXPECT().ReadLocals().Times(1).Return(activePkgs, nil)
	return &Core{system: system, util: utilMock}, ctrl
}

func installationSDKRoot(version string) metadata.LocalPackage {
	return metadata.LocalPackage{Package: metadata.Package{
		Id:             SimplicitySDKRootID,
		Version:        version,
		PackageType:    metadata.PackageTypeSdk,
		SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: version},
	}}
}

func installationSDKExtension(id string, version string, sdkID string) metadata.LocalPackage {
	return metadata.LocalPackage{Package: metadata.Package{
		Id:             id,
		Version:        version,
		SltPropertyMap: map[string]string{metadata.SDKLtsTagsKey: "['" + sdkID + "']"},
	}}
}

func writeSDKInstallationFile(t *testing.T, path string, siSDKs []metadata.SiSDK) {
	t.Helper()
	data, err := json.Marshal(siSDKs)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o600))
}

func readSDKInstallationFile(t *testing.T, path string) []metadata.SiSDK {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var siSDKs []metadata.SiSDK
	require.NoError(t, json.Unmarshal(data, &siSDKs))
	return siSDKs
}
