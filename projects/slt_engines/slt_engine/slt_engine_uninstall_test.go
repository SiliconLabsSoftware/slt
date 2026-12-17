/*******************************************************************************
 * @file
 * @brief Tests removal of packages and cleanup of archive installation directories.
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

package sltengine

import (
	"errors"
	"path/filepath"
	"reflect"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mock_assets "slt/slt_libs/mocks/assets"
	mock_util "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func initMocksUninstall(t *testing.T) *gomock.Controller {
	mockController = gomock.NewController(t)
	utilAPIMock = mock_util.NewMockUtilAPI(mockController)
	systemAPIMock = mock_util.NewMockSystemAPI(mockController)
	wingAPIMock = mock_util.NewMockWingGoAPI(mockController)
	assetsMock = mock_assets.NewMockAssetsAPI(mockController)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	utilAPIMock.EXPECT().GetConfigVal("archiveCacheFolder").AnyTimes().Return("installs/archive", nil)
	utilAPIMock.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	wingAPIMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	wingAPIMock.EXPECT().SetDownloadCacheDirectory(gomock.Any()).AnyTimes()

	sltEngine = NewSltEngineExt(utilAPIMock, systemAPIMock, wingAPIMock)
	return mockController
}

func TestUninstallUsesActiveArchiveCache(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilMock := mock_util.NewMockUtilAPI(ctrl)
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	engine := NewSltEngineExt(utilMock, systemMock, wingMock)
	activeDir := slttestlib.TempDir(t)
	archiveFolder := filepath.Join(activeDir, "installs", "archive")

	utilMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(1).Return("installs/archive", nil)
	utilMock.EXPECT().SltDir().Times(1).Return(activeDir)
	wingMock.EXPECT().EnsureDirectory(archiveFolder).Times(1).Return(nil)
	wingMock.EXPECT().SetDownloadCacheDirectory(archiveFolder).Times(1)
	wingMock.EXPECT().UninstallPackage("pkg", "1.2.3", false, false).Times(1).
		Return(&w_api.WingLocalPackage{Id: "pkg", Version: "1.2.3"}, nil)

	_, err := engine.UninstallPackages(&enginesapi.EngineParams{
		Refs:      []string{"pkg/1.2.3"},
		LocalPkgs: []metadata.LocalPackage{{Package: metadata.Package{Id: "pkg", Version: "1.2.3"}}},
	})

	assert.NoError(t, err)
}

func TestUnistall(t *testing.T) {
	ctrl := initMocksUninstall(t)
	defer ctrl.Finish()
	uninstallRefs := []string{"pkgA/1.2.3", "pkgB", "pkgC/2.2.2"}
	wPkgA := w_api.WingLocalPackage{
		Id:          "pkgA",
		Version:     "1.2.3",
		Name:        "pkgA label",
		Tags:        []string{"tag1", "tag2"},
		InstallPath: "pkgA/install/path",
		ForceClean:  true,
		Content:     "pkgA content",
	}
	localPkgA := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            wPkgA.Id,
			Version:       wPkgA.Version,
			InstallerType: metadata.ArchiveEngine,
			Label:         wPkgA.Name,
			Tags:          wPkgA.Tags,
			PackageType:   "archive",
		},
		Path:      wPkgA.InstallPath,
		Overwrite: wPkgA.ForceClean,
		Content:   wPkgA.Content,
	}
	wPkgB := w_api.WingLocalPackage{
		Id:          "pkgB",
		Version:     "2.2.2",
		Name:        "pkgB label",
		InstallPath: "pkgB/install/path",
	}
	localPkgB := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            wPkgB.Id,
			Version:       wPkgB.Version,
			InstallerType: metadata.ArchiveEngine,
			Label:         wPkgB.Name,
			Tags:          wPkgB.Tags,
			PackageType:   "archive",
		},
		Path:      wPkgB.InstallPath,
		Overwrite: wPkgB.ForceClean,
		Content:   wPkgB.Content,
	}
	gomock.InOrder(
		wingAPIMock.EXPECT().UninstallPackage("pkgA", "1.2.3", false, true).Times(1).Return(&wPkgA, nil),
		wingAPIMock.EXPECT().UninstallPackage("pkgB", "", false, true).Times(1).Return(&wPkgB, nil),
		wingAPIMock.EXPECT().UninstallPackage("pkgC", "2.2.2", false, true).Times(1).Return(nil, errors.New("pkgC error")),
	)

	res, err := sltEngine.UninstallPackages(&enginesapi.EngineParams{
		Refs:      uninstallRefs,
		Force:     true,
		LocalPkgs: []metadata.LocalPackage{localPkgA, localPkgB},
	})

	assert.True(t, strings.Contains(err.Error(), "pkgC error"), err.Error())
	assert.Equal(t, 2, len(res))
	if len(res) == 2 {
		assert.True(t, reflect.DeepEqual(localPkgA, res[0]))
		assert.True(t, reflect.DeepEqual(localPkgB, res[1]))
	}
	gomock.InOrder(
		wingAPIMock.EXPECT().SetCancel(true).Times(1),
		wingAPIMock.EXPECT().SetCancel(false).Times(1),
	)

	sltEngine.Cancel(false)
	defer sltEngine.ResetCancel()

	ret, err := sltEngine.UninstallPackages(&enginesapi.EngineParams{
		Refs: []string{"pkgA"},
	})

	assert.Nil(t, err)
	assert.Equal(t, 0, len(ret))
}

// TestTryAnotherUninstall_WithVersion tests tryAnotherUninstall with specific version
func TestTryAnotherUninstall(t *testing.T) {
	ctrl := initMocksUninstall(t)
	defer ctrl.Finish()

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "1.0.0",
			},
			Path:         "/path/to/pkg",
			DownloadFile: "/path/to/download.zip",
		},
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "2.0.0",
			},
			Path:         "/path/to/pkg2",
			DownloadFile: "/path/to/download2.zip",
		},
	}

	// Setup mocks for successful removal
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/download.zip").Return(false)
	systemAPIMock.EXPECT().OSRemove("/path/to/download.zip").Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/pkg").Return(false)
	systemAPIMock.EXPECT().OSRemoveAll("/path/to/pkg").Return(nil)

	err := sltEngine.tryAnotherUninstall(&localPkgs[0])

	assert.Nil(t, err)
}

func TestTryAnotherUninstallErrorOSRemove(t *testing.T) {
	ctrl := initMocksUninstall(t)
	defer ctrl.Finish()

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "1.0.0",
			},
			Path:         "/path/to/pkg",
			DownloadFile: "/path/to/download.zip",
		},
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "2.0.0",
			},
			Path:         "/path/to/pkg2",
			DownloadFile: "/path/to/download2.zip",
		},
	}

	// Setup mocks for successful removal
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/download.zip").Return(false)
	systemAPIMock.EXPECT().OSRemove("/path/to/download.zip").Return(errors.New("remove error"))

	err := sltEngine.tryAnotherUninstall(&localPkgs[0])

	assert.True(t, strings.Contains(err.Error(), "error removing file /path/to/download.zip: remove error"))
}

func TestTryAnotherUninstallErrorOSRemoveAll(t *testing.T) {
	ctrl := initMocksUninstall(t)
	defer ctrl.Finish()

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "1.0.0",
			},
			Path:         "/path/to/pkg",
			DownloadFile: "/path/to/download.zip",
		},
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "2.0.0",
			},
			Path:         "/path/to/pkg2",
			DownloadFile: "/path/to/download2.zip",
		},
	}

	// Setup mocks for successful removal
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/download.zip").Return(false)
	systemAPIMock.EXPECT().OSRemove("/path/to/download.zip").Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist("/path/to/pkg").Return(false)
	systemAPIMock.EXPECT().OSRemoveAll("/path/to/pkg").Return(errors.New("remove all error"))

	err := sltEngine.tryAnotherUninstall(&localPkgs[0])

	assert.True(t, strings.Contains(err.Error(), "error removing folder /path/to/pkg: remove all error"))
}
