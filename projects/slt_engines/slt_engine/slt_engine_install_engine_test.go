/*******************************************************************************
 * @file
 * @brief Tests retrieval and installation of installer engines from manifest sources.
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

//Package sltengine implementation - install engine API
package sltengine

import (
	"errors"
	"os"
	"path/filepath"
	"slt/slt_libs/assets"
	"slt/slt_libs/util"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestInstallEngineManifest(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	manifestDir := prepareManifest()
	const hash = "my-test-hash"

	installDir := filepath.Join("active", "slt")
	unzipDir := filepath.Join(installDir, "engines", "conan")
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	wingAPIMock.EXPECT().DownloadFileFromURL("https://update-site.com//conan_engine-url", gomock.Any(), "").AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), unzipDir).AnyTimes().Return(nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return("https://update-site.com/data", nil)

	ret, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		InstallDir: installDir,
		Wing:       wingAPIMock,
		Assets:     assetsMock,
		System:     util.NewSystemAPI(),
		Util:       utilAPIMock,
	})

	assert.Nil(t, err)
	assert.Equal(t, "conan", ret.Id)
	assert.Equal(t, "0.0.3-146", ret.Version)
	assert.Equal(t, unzipDir, ret.Path)

	ret, err = InstallEngine(&InstallEngineParams{
		EngineName: "unknown",
		Wing:       wingAPIMock,
		Assets:     assetsMock,
		System:     util.NewSystemAPI(),
		Util:       utilAPIMock,
	})

	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "distroURI is not set, cannot find unknown engine"), err)
}

func TestInstallEngineManifestErrorAsset(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Times(1).Return("", errors.New("SyncAssetByType error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	ret, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		Wing:       wingAPIMock,
		Assets:     assetsMock,
		System:     nil,
		Util:       utilAPIMock,
	})

	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "SyncAssetByType error"), err)
}

func TestInstallEngineManifestErrorDir(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	manifestDir := prepareManifest()
	const hash = "my-test-hash"
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Times(1).Return(manifestDir, nil)
	systemAPIMock.EXPECT().OSOpen(manifestDir).Times(1).Return(nil, errors.New("OSOpen error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	ret, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		Wing:       wingAPIMock,
		Assets:     assetsMock,
		System:     systemAPIMock,
		Util:       utilAPIMock,
	})

	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "OSOpen error"), err)
}

func TestInstallEngineManifestErrorReadFile(t *testing.T) {
	// simulate scenario where the manifest directory is successfully read,
	// but reading the manifest .json file content fails (covers line 171
	// of slt_engine_install_engine.go: OSReadFile returning error).
	ctrl := initMocks(t)
	defer ctrl.Finish()

	manifestDir := prepareManifest()
	dirHandle, openErr := os.Open(manifestDir)
	assert.Nil(t, openErr)
	defer dirHandle.Close()

	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Times(1).Return(manifestDir, nil)
	systemAPIMock.EXPECT().OSOpen(manifestDir).Times(1).Return(dirHandle, nil)
	systemAPIMock.EXPECT().OSReadFile(gomock.Any()).Times(1).Return(nil, errors.New("OSReadFile error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	ret, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		Wing:       wingAPIMock,
		Assets:     assetsMock,
		System:     systemAPIMock,
		Util:       utilAPIMock,
	})

	assert.Nil(t, ret)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "OSReadFile error")
}

func TestInstallEngineManifestErrorInvalidJSON(t *testing.T) {
	// simulate scenario where the manifest directory is successfully read
	// and OSReadFile returns content that is not valid JSON (covers line
	// 174 of slt_engine_install_engine.go: json.Unmarshal returning error).
	ctrl := initMocks(t)
	defer ctrl.Finish()

	manifestDir := prepareManifest()
	dirHandle, openErr := os.Open(manifestDir)
	assert.Nil(t, openErr)
	defer dirHandle.Close()

	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Times(1).Return(manifestDir, nil)
	systemAPIMock.EXPECT().OSOpen(manifestDir).Times(1).Return(dirHandle, nil)
	systemAPIMock.EXPECT().OSReadFile(gomock.Any()).Times(1).Return([]byte("not a json content"), nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	ret, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		Wing:       wingAPIMock,
		Assets:     assetsMock,
		System:     systemAPIMock,
		Util:       utilAPIMock,
	})

	assert.Nil(t, ret)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "parsing error")
}
