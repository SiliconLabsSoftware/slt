/*******************************************************************************
 * @file
 * @brief Tests archive package installation, cache selection, and composite package handling.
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

package sltengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
	"sort"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestInstallPackages(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	expectedPkgsJson := `
[
  {
    "id": "pkg",
    "installerType": "archive",
    "label": "name",
    "version": "1.2.3",
    "compatibleVersion": "1.2.3",
    "path": "install/path/1",
    "subpackages": [
      {
        "id": "subPkg",
        "version": "2.2.3",
        "path": "install/path/2"
      }
    ]
  },
  {
    "id": "subPkg",
    "installerType": "archive",
    "label": "name",
    "version": "2.2.3",
    "compatibleVersion": "1.2.3",
    "subPackage": true,
    "path": "install/path/2"
  }
]	
	`
	var expectedPkgs []metadata.LocalPackage
	err := json.Unmarshal([]byte(expectedPkgsJson), &expectedPkgs)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	sort.Slice(expectedPkgs, func(i, j int) bool {
		return expectedPkgs[i].Id < expectedPkgs[j].Id
	})
	wLocal1 := w_api.WingLocalPackage{
		Id:                 "pkg",
		Name:               "name",
		Version:            "1.2.3",
		InstallPath:        "install/path/1",
		IndependentPackage: true,
		CompatibleVersion:  "1.2.3",
	}
	wLocal2 := w_api.WingLocalPackage{
		Id:                 "subPkg",
		Name:               "name",
		Version:            "2.2.3",
		InstallPath:        "install/path/2",
		IndependentPackage: false,
		CompatibleVersion:  "1.2.3",
	}
	manifestLocal := []metadata.Package{
		installPkg,
		{
			Id:            "subPkg",
			InstallerType: metadata.ArchiveEngine,
			Version:       "2.2.3",
			Archives:      installPkg.Archives,
		},
	}
	wingAPIMock.EXPECT().ReadLocalInfo().Times(1).Return(nil, nil)
	installPkgWing.ForceClean = true
	wingAPIMock.EXPECT().InstallPackage("pkg", "1.2.3", false, nil, nil, nil, installPkgWing).Times(1).Return(&wLocal1, nil)
	wingAPIMock.EXPECT().InstallPackage("subPkg", "2.2.3", false, nil, nil, nil, gomock.Any()).Times(1).Return(&wLocal2, nil)
	utilAPIMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(1).Return("cacheFolder", nil)
	utilAPIMock.EXPECT().SltDir().Times(1).Return("user")
	cacheFolder := filepath.Join("user", "cacheFolder")
	wingAPIMock.EXPECT().EnsureDirectory(cacheFolder).Times(1).Return(nil)
	wingAPIMock.EXPECT().SetDownloadCacheDirectory(cacheFolder).Times(1)
	wingAPIMock.EXPECT().GetFolderFromZip(gomock.Any()).AnyTimes().Return("zip-folder", nil)
	systemAPIMock.EXPECT().VerifyUrl(gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)

	res, err := sltEngine.InstallPackages(&enginesapi.EngineParams{
		Refs:     []string{"pkg/1.2.3|force", "subPkg/2.2.3"},
		Manifest: manifestLocal,
	})

	assert.Nil(t, err)
	assert.NotNil(t, res)
	sort.Slice(res, func(i, j int) bool {
		return res[i].Id < res[j].Id
	})
	assert.True(t, reflect.DeepEqual(expectedPkgs, res), "resulted packages do not match to expected")
}

func TestConfigureArchiveCacheFollowsSuccessiveActiveInstallations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	activeDirA := filepath.Join(slttestlib.TempDir(t), "a", "slt")
	activeDirB := filepath.Join(slttestlib.TempDir(t), "b", "slt")
	cacheFolderA := filepath.Join(activeDirA, "installs", "archive")
	cacheFolderB := filepath.Join(activeDirB, "installs", "archive")
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	wingMock := mockUtil.NewMockWingGoAPI(ctrl)
	utilMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(2).Return(filepath.Join("installs", "archive"), nil)
	sltDirCall := 0
	utilMock.EXPECT().SltDir().Times(2).DoAndReturn(func() string {
		sltDirCall++
		if sltDirCall == 1 {
			return activeDirA
		}
		return activeDirB
	})
	wingMock.EXPECT().EnsureDirectory(cacheFolderA).Times(1).Return(nil)
	wingMock.EXPECT().EnsureDirectory(cacheFolderB).Times(1).Return(nil)
	wingMock.EXPECT().SetDownloadCacheDirectory(cacheFolderA).Times(1)
	wingMock.EXPECT().SetDownloadCacheDirectory(cacheFolderB).Times(1)
	engine := NewSltEngineExt(utilMock, nil, wingMock)

	first, err := engine.configureArchiveCache()
	assert.NoError(t, err)
	assert.Equal(t, cacheFolderA, first)

	second, err := engine.configureArchiveCache()
	assert.NoError(t, err)
	assert.Equal(t, cacheFolderB, second)
}

func TestInstallPackagesErrorRemote(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().ReadLocalInfo().Times(1).Return(nil, nil)
	utilAPIMock.EXPECT().SltDir().Times(1).Return("user")
	utilAPIMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(1).Return("cacheFolder", nil)
	cacheFolder := filepath.Join("user", "cacheFolder")
	wingAPIMock.EXPECT().EnsureDirectory(cacheFolder).Times(1).Return(nil)
	wingAPIMock.EXPECT().SetDownloadCacheDirectory(cacheFolder).Times(1)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").Times(1).Return("distro-uri", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("distro-uri").Times(1)
	systemAPIMock.EXPECT().VerifyUrl(gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	wingAPIMock.EXPECT().ReadRemoteInfo().Times(1).Return(nil, nil, errors.New("ReadRemoteInfo error"))

	_, err := sltEngine.InstallPackages(&enginesapi.EngineParams{
		Refs: []string{"pkg/1.2.3"},
	})

	assert.Contains(t, err.Error(), "ReadRemoteInfo error")
}

func TestInstallPackagesErrorGetConfigVal(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	utilAPIMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(1).Return("", errors.New("GetConfigVal error"))

	_, err := sltEngine.InstallPackages(&enginesapi.EngineParams{
		Refs: []string{"pkg/1.2.3"},
	})

	assert.EqualError(t, err, "sltEngine error: cannot detect cache folder: GetConfigVal error")
}

func TestInstallPackagesErrorEnsureDirectory(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(1).Return("cacheFolder", nil)
	utilAPIMock.EXPECT().SltDir().Times(1).Return("user")
	cacheFolder := filepath.Join("user", "cacheFolder")
	wingAPIMock.EXPECT().EnsureDirectory(cacheFolder).Times(1).Return(errors.New("EnsureDirectory error"))

	_, err := sltEngine.InstallPackages(&enginesapi.EngineParams{
		Refs: []string{"pkg/1.2.3"},
	})

	assert.True(t, strings.HasSuffix(err.Error(), "error: EnsureDirectory error"), err)
}

func TestInstallPackagesErrorLocalInfo(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().SltDir().Times(1).Return("user")
	utilAPIMock.EXPECT().GetConfigVal("archiveCacheFolder").Times(1).Return("cacheFolder", nil)
	cacheFolder := filepath.Join("user", "cacheFolder")
	wingAPIMock.EXPECT().EnsureDirectory(cacheFolder).Times(1).Return(nil)
	wingAPIMock.EXPECT().SetDownloadCacheDirectory(cacheFolder).Times(1)
	wingAPIMock.EXPECT().ReadLocalInfo().Times(1).Return(nil, errors.New("ReadLocalInfo error"))
	systemAPIMock.EXPECT().VerifyUrl(gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)

	_, err := sltEngine.InstallPackages(&enginesapi.EngineParams{
		Refs: []string{"pkg/1.2.3"},
	})

	assert.EqualError(t, err, "Archive engine error reading local info: ReadLocalInfo error")
}

func TestInstallPackagesErrorRef(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().ReadLocalInfo().Times(1).Return(nil, nil)
	utilAPIMock.EXPECT().GetConfigVal(gomock.Any()).Times(1).Return("cacheFolder", nil)
	utilAPIMock.EXPECT().SltDir().Times(1).Return("user")
	wingAPIMock.EXPECT().EnsureDirectory(gomock.Any()).Times(1).Return(nil)
	wingAPIMock.EXPECT().SetDownloadCacheDirectory(gomock.Any()).Times(1)
	systemAPIMock.EXPECT().VerifyUrl(gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)

	_, err := sltEngine.InstallPackages(&enginesapi.EngineParams{
		Refs: []string{"/file/sdsda/adadasd/212121"},
	})

	assert.Contains(t, err.Error(), "not a package reference", err.Error())
}

func TestInstallPackagesErrorDownload(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().ReadLocalInfo().Times(1).Return(nil, nil)
	utilAPIMock.EXPECT().GetConfigVal(gomock.Any()).Times(1).Return("cacheFolder", nil)
	utilAPIMock.EXPECT().SltDir().Times(1).Return("user")
	wingAPIMock.EXPECT().EnsureDirectory(gomock.Any()).Times(1).Return(nil)
	wingAPIMock.EXPECT().InstallPackage("pkg-single", "1.2.3", false, nil, nil, nil, installSinglePkgWing).
		Return(nil, errors.New("DownloadAndInstallPackage error"))
	wingAPIMock.EXPECT().SetDownloadCacheDirectory(gomock.Any()).Times(1)
	systemAPIMock.EXPECT().VerifyUrl(gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)

	_, err := sltEngine.InstallPackages(&enginesapi.EngineParams{
		Refs:     []string{"pkg-single/1.2.3"},
		Manifest: []metadata.Package{singleInstallPkg},
	})

	assert.EqualError(t, err, "sltEngine error install pkg pkg-single/1.2.3: DownloadAndInstallPackage error\n")
}

func TestInstallEngineRemotes(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	const hash = "my-test-hash"
	wingSites := make([]*w_api.WingSite, 0)
	URL := "https:\\some.url"
	wingURL, _ := url.Parse(URL)
	wPkg := w_api.WingPackage{
		Url:     URL,
		Version: "1.2.3",
		Hash:    hash,
	}
	installDir := filepath.Join("active", "slt")
	unzipDir := filepath.Join(installDir, "engines", "conan")
	wingAPIMock.EXPECT().ReadRemoteInfo().AnyTimes().Return(wingSites, wingURL, nil)
	wingAPIMock.EXPECT().SearchClosestPackage(gomock.Any(), gomock.Any(), gomock.Any(), false).AnyTimes().Return(&wPkg, nil)
	wingAPIMock.EXPECT().DownloadFileFromURL(URL, gomock.Any(), hash).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(unzipDir).MinTimes(1).Return(false)
	utilAPIMock.EXPECT().CleanupDir(unzipDir).AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), unzipDir).AnyTimes().Return(nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("blah").AnyTimes()

	ret, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		InstallDir: installDir,
		Wing:       wingAPIMock,
		Assets:     nil,
		System:     systemAPIMock,
		Util:       utilAPIMock,
		Manifest:   []metadata.Package{},
	})

	assert.Nil(t, err)
	assert.Equal(t, "conan", ret.Id)
	assert.Equal(t, "1.2.3", ret.Version)
}

func TestInstallEngineErrorRemoteInfo(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().ReadRemoteInfo().AnyTimes().Return(nil, nil, errors.New("ReadRemoteInfo error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("blah").AnyTimes()

	_, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		Wing:       wingAPIMock,
		Assets:     nil,
		System:     nil,
		Util:       utilAPIMock,
		Manifest:   []metadata.Package{},
	})

	assert.True(t, strings.HasPrefix(err.Error(), "installEngine error while reading remote url"), err)
}

func TestInstallEngineErrorSearch(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingSites := make([]*w_api.WingSite, 0)
	URL := "https:\\some.url"
	wingURL, _ := url.Parse(URL)
	wingAPIMock.EXPECT().ReadRemoteInfo().AnyTimes().Return(wingSites, wingURL, nil)
	wingAPIMock.EXPECT().SearchClosestPackage(gomock.Any(), gomock.Any(), gomock.Any(), false).AnyTimes().Return(nil, errors.New("SearchClosestPackage error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("blah").AnyTimes()

	_, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		Wing:       wingAPIMock,
		Assets:     nil,
		System:     nil,
		Util:       utilAPIMock,
		Manifest:   []metadata.Package{},
	})

	assert.Contains(t, err.Error(), "InstallEngine: engine conan not found on remotes", err.Error())
}

func TestInstallEngineErrorDownload(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingSites := make([]*w_api.WingSite, 0)
	URL := "https:\\some.url"
	wingURL, _ := url.Parse(URL)
	wPkg := w_api.WingPackage{
		Url:     URL,
		Version: "1.2.3",
	}
	wingAPIMock.EXPECT().ReadRemoteInfo().AnyTimes().Return(wingSites, wingURL, nil)
	wingAPIMock.EXPECT().SearchClosestPackage(gomock.Any(), gomock.Any(), gomock.Any(), false).AnyTimes().Return(&wPkg, nil)
	wingAPIMock.EXPECT().DownloadFileFromURL(URL, gomock.Any(), "").AnyTimes().Return(errors.New("DownloadFileFromURL error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("blah").AnyTimes()

	_, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		Wing:       wingAPIMock,
		Assets:     nil,
		System:     nil,
		Util:       utilAPIMock,
		Manifest:   []metadata.Package{},
	})

	assert.EqualError(t, err, "DownloadFileFromURL error")
}

func TestInstallEngine_ErrorCleanupDir(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingSites := make([]*w_api.WingSite, 0)
	URL := "https:\\some.url"
	wingURL, _ := url.Parse(URL)
	installDir := filepath.Join("active", "slt")
	unzipDir := filepath.Join(installDir, "engines", "conan")
	wPkg := w_api.WingPackage{
		Url:     URL,
		Version: "1.2.3",
	}
	wingAPIMock.EXPECT().ReadRemoteInfo().AnyTimes().Return(wingSites, wingURL, nil)
	wingAPIMock.EXPECT().SearchClosestPackage(gomock.Any(), gomock.Any(), gomock.Any(), false).AnyTimes().Return(&wPkg, nil)
	wingAPIMock.EXPECT().DownloadFileFromURL(URL, gomock.Any(), "").AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(unzipDir).MinTimes(1).Return(false)
	cleanupDirErrMsg := "cleanup error"
	utilAPIMock.EXPECT().CleanupDir(unzipDir).AnyTimes().Return(errors.New(cleanupDirErrMsg))
	wingAPIMock.EXPECT().Unzip(gomock.Any(), unzipDir).AnyTimes().Return(nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("blah").AnyTimes()

	_, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		InstallDir: installDir,
		Wing:       wingAPIMock,
		Assets:     nil,
		System:     systemAPIMock,
		Util:       utilAPIMock,
		Manifest:   []metadata.Package{},
	})

	assert.EqualError(t, err, cleanupDirErrMsg)
}

func TestInstallEngineErrorUnzip(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingSites := make([]*w_api.WingSite, 0)
	URL := "https:\\some.url"
	wingURL, _ := url.Parse(URL)
	installDir := filepath.Join("active", "slt")
	unzipDir := filepath.Join(installDir, "engines", "conan")
	wPkg := w_api.WingPackage{
		Url:     URL,
		Version: "1.2.3",
	}
	wingAPIMock.EXPECT().ReadRemoteInfo().AnyTimes().Return(wingSites, wingURL, nil)
	wingAPIMock.EXPECT().SearchClosestPackage(gomock.Any(), gomock.Any(), gomock.Any(), false).AnyTimes().Return(&wPkg, nil)
	wingAPIMock.EXPECT().DownloadFileFromURL(URL, gomock.Any(), "").AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(unzipDir).MinTimes(1).Return(false)
	utilAPIMock.EXPECT().CleanupDir(unzipDir).AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), unzipDir).AnyTimes().Return(errors.New("unzipDir error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("blah").AnyTimes()

	_, err := InstallEngine(&InstallEngineParams{
		EngineName: "conan",
		InstallDir: installDir,
		Wing:       wingAPIMock,
		Assets:     nil,
		System:     systemAPIMock,
		Util:       utilAPIMock,
		Manifest:   []metadata.Package{},
	})

	assert.EqualError(t, err, "unzipDir error")
}

func TestGetInstallPath(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	sltEngine := SltEngine{
		util:   utilAPIMock,
		system: systemAPIMock,
		wing:   wingAPIMock,
	}
	wingAPIMock.EXPECT().GetFolderFromZip(gomock.Any()).AnyTimes().Return("zip-folder", nil)

	installPath, err := sltEngine.getInstallPath(&w_api.WingLocalPackage{
		InstallPath:  "",
		DownloadFile: "download-file",
	}, "archive-folder")

	assert.Nil(t, err)
	assert.Equal(t, filepath.Join("archive-folder", "zip-folder"), installPath)

	installPath, err = sltEngine.getInstallPath(&w_api.WingLocalPackage{
		InstallPath:  filepath.Join("archive-folder", "install-subfolder"),
		DownloadFile: "",
	}, "archive-folder")

	assert.Nil(t, err)
	assert.Equal(t, filepath.Join("archive-folder", "install-subfolder"), installPath)

	_, err = sltEngine.getInstallPath(&w_api.WingLocalPackage{
		Id:           "id",
		InstallPath:  "",
		DownloadFile: "",
	}, "archive-folder")

	assert.EqualError(t, err, "cannot determine the install path for id")
}

func TestGetInstallPathErrorGetFolderFromZip(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().GetFolderFromZip("test DownloadFile").Times(1).Return("", errors.New("GetFolderFromZip error"))

	ret, err := sltEngine.getInstallPath(&w_api.WingLocalPackage{DownloadFile: "test DownloadFile"}, "")

	assert.Equal(t, "", ret)
	assert.EqualError(t, err, "GetFolderFromZip error")
}

func TestGetInstallPathErrorGetFolderFromZipCase2(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	wingAPIMock.EXPECT().GetFolderFromZip("test DownloadFile").Times(1).Return("", errors.New("GetFolderFromZip error 2"))

	ret, err := sltEngine.getInstallPath(&w_api.WingLocalPackage{
		InstallPath:  "test/Install/Path",
		DownloadFile: "test DownloadFile"},
		"archiveFolder")

	assert.Equal(t, "", ret)
	assert.EqualError(t, err, "GetFolderFromZip error 2")
}

func TestDoInstallGroupPkgs(t *testing.T) {
	sltEngine := SltEngine{}
	localPkgs := []metadata.LocalPackage{}
	localInfo := &w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{}}
	sb := strings.Builder{}
	sltEngine.doInstallCompositePkgs([]pkgCombo{
		{
			&metadata.Package{
				Id:            "metaPkg-1",
				Version:       "1.2.3",
				InstallerType: metadata.ArchiveEngine,
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg-1",
						Version: "2.2.3",
					},
					{
						Id:      "subPkg-2",
						Version: "3.2.3",
					},
				},
			},
			&w_api.WingPackage{},
		},
	},
		&localPkgs,
		false,
		localInfo,
		[]metadata.Package{
			{
				Id:            "subPkg-1",
				Version:       "2.2.3",
				InstallerType: metadata.ArchiveEngine,
			},
			{
				Id:            "subPkg-2",
				Version:       "3.2.3",
				InstallerType: metadata.ArchiveEngine,
			},
		},
		&sb,
	)
	assert.Equal(t, 0, len(localPkgs))
	assert.Contains(t, sb.String(), "sltEngine error composite package metaPkg-1/1.2.3 was not installed")
}

func TestDoInstallGroupPkgsInstallError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	localInfo := &w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{}}
	wingAPIMock.EXPECT().InstallPackage("metaPkg-1", "1.2.3", false, nil, nil, localInfo, nil).Times(1).Return(nil, errors.New("InstallPackage - wing error"))
	var sb strings.Builder
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "subPkg-1",
				Version: "2.2.3",
			},
		},
		{
			Package: metadata.Package{
				Id:      "subPkg-2",
				Version: "3.2.3",
			},
		},
	}

	sltEngine.doInstallCompositePkgs([]pkgCombo{
		{
			&metadata.Package{
				Id:      "metaPkg-1",
				Version: "1.2.3",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg-1",
						Version: "2.2.3",
					},
					{
						Id:      "subPkg-2",
						Version: "3.2.3",
					},
				},
			},
			nil,
		},
	},
		&localPkgs,
		false,
		localInfo,
		nil,
		&sb,
	)

	ret := sb.String()
	assert.True(t, strings.Contains(ret, "InstallPackage - wing error"), ret)
}

func prepareManifest() string {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	return filepath.Join(wd, "../../slt_libs/mocks/data/manifest")

}

func TestDoInstallCompositePkgs_SubpackageNewerVersionCheck(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	emptyLocalInfo := &w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{}}

	t.Run("outer if true and inner if true - newer version found", func(t *testing.T) {
		// Test lines 176-180: when manifestPkg has no dependencies, same installer type,
		// and checkForTheNewerVersion returns a newer version
		compositePkg := pkgCombo{
			sltPkg: &metadata.Package{
				Id:            "compositePkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg",
						Version: "1.0.0",
					},
				},
			},
		}

		// Create manifest package with no dependencies, same installer type, and archive with ForceClean
		manifestPkg := metadata.Package{
			Id:            "subPkg",
			Version:       "1.0.0",
			InstallerType: "archive",
			Archives: []metadata.Archive{
				{
					OS:         "*",
					Arch:       "*",
					ForceClean: true,
				},
			},
		}

		// Create ret with a newer version already installed
		ret := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "subPkg",
					Version:       "2.0.0", // Newer version
					InstallerType: "archive",
				},
			},
		}

		manifest := []metadata.Package{manifestPkg}
		var sb strings.Builder

		sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, emptyLocalInfo, manifest, &sb)

		// Verify that both error messages were written (lines 178-179)
		output := sb.String()
		assert.Contains(t, output, "sltEngine doInstallCompositePkgs compositePkg/1.0.0 missing dependency: subPkg/1.0.0")
		assert.Contains(t, output, "Only single installation of subPkg is allowed and newer version: 2.0.0 is already installed")
	})

	t.Run("outer if true and inner else - no newer version", func(t *testing.T) {
		// Test lines 176, 181-186: when manifestPkg has no dependencies, same installer type,
		// but checkForTheNewerVersion returns empty (no newer version)
		compositePkg := pkgCombo{
			sltPkg: &metadata.Package{
				Id:            "compositePkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg",
						Version: "1.0.0",
					},
				},
			},
		}

		// Create manifest package with no dependencies, same installer type, and archive with ForceClean
		manifestPkg := metadata.Package{
			Id:            "subPkg",
			Version:       "1.0.0",
			InstallerType: "archive",
			Archives: []metadata.Archive{
				{
					OS:         "*",
					Arch:       "*",
					ForceClean: true,
				},
			},
		}

		// Create ret with an older version or no matching package
		ret := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "subPkg",
					Version:       "0.5.0", // Older version, so no newer version found
					InstallerType: "archive",
				},
			},
		}

		manifest := []metadata.Package{manifestPkg}
		var sb strings.Builder

		sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, emptyLocalInfo, manifest, &sb)

		// Verify that the error message was written (line 183) and break occurred
		output := sb.String()
		assert.Contains(t, output, "sltEngine doInstallCompositePkgs compositePkg/1.0.0 missing dependency: subPkg/1.0.0")
		// Should NOT contain the "newer version" message
		assert.NotContains(t, output, "Only single installation of subPkg is allowed and newer version")
	})

	t.Run("outer if false - has dependencies", func(t *testing.T) {
		// Test that when manifestPkg has dependencies, the outer if condition is false
		// and we don't enter the block at lines 176-186
		compositePkg := pkgCombo{
			sltPkg: &metadata.Package{
				Id:            "compositePkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg",
						Version: "1.0.0",
					},
				},
			},
		}

		// Create manifest package WITH dependencies (so outer if is false)
		manifestPkg := metadata.Package{
			Id:            "subPkg",
			Version:       "1.0.0",
			InstallerType: "archive",
		}

		ret := []metadata.LocalPackage{}
		manifest := []metadata.Package{manifestPkg}
		var sb strings.Builder

		sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, emptyLocalInfo, manifest, &sb)

		// Verify that we don't enter the block - should only have the "missing dependency" message from line 172
		// but NOT the messages from lines 178-179 or 183
		output := sb.String()
		assert.Contains(t, output, "sltEngine doInstallCompositePkgs compositePkg/1.0.0 missing dependency: subPkg/1.0.0")
		assert.NotContains(t, output, "Only single installation of subPkg is allowed and newer version")
	})
}

func TestCheckForTheNewerVersion(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	emptyLocalInfo := &w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{}}

	t.Run("line 133 - ForceClean is false", func(t *testing.T) {
		// Test line 133: when archive.ForceClean is false, function should return ""
		compositePkg := pkgCombo{
			sltPkg: &metadata.Package{
				Id:            "compositePkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg",
						Version: "1.0.0",
					},
				},
			},
		}

		// Create manifest package with ForceClean = false
		manifestPkg := metadata.Package{
			Id:            "subPkg",
			Version:       "1.0.0",
			InstallerType: "archive",
			Archives: []metadata.Archive{
				{
					OS:         "*",
					Arch:       "*",
					ForceClean: false, // This should trigger line 133
				},
			},
		}

		// Create ret with a newer version
		ret := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "subPkg",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
		}

		manifest := []metadata.Package{manifestPkg}
		var sb strings.Builder

		sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, emptyLocalInfo, manifest, &sb)

		// When ForceClean is false, checkForTheNewerVersion returns "", so we go to else branch (line 181)
		// Should have the error message from line 183, but NOT the "newer version" message
		output := sb.String()
		assert.Contains(t, output, "sltEngine doInstallCompositePkgs compositePkg/1.0.0 missing dependency: subPkg/1.0.0")
		assert.NotContains(t, output, "Only single installation of subPkg is allowed and newer version")
	})

	t.Run("line 139 - package not found in ret", func(t *testing.T) {
		// Test line 139: when idx == -1 (package not found in ret), function should return ""
		compositePkg := pkgCombo{
			sltPkg: &metadata.Package{
				Id:            "compositePkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg",
						Version: "1.0.0",
					},
				},
			},
		}

		// Create manifest package with ForceClean = true
		manifestPkg := metadata.Package{
			Id:            "subPkg",
			Version:       "1.0.0",
			InstallerType: "archive",
			Archives: []metadata.Archive{
				{
					OS:         "*",
					Arch:       "*",
					ForceClean: true,
				},
			},
		}

		// Create ret with a different package ID (so subPkg is not found - idx == -1)
		ret := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "otherPkg", // Different ID, so subPkg won't be found
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
		}

		manifest := []metadata.Package{manifestPkg}
		var sb strings.Builder

		sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, emptyLocalInfo, manifest, &sb)

		// When package not found in ret, checkForTheNewerVersion returns "", so we go to else branch (line 181)
		// Should have the error message from line 183, but NOT the "newer version" message
		output := sb.String()
		assert.Contains(t, output, "sltEngine doInstallCompositePkgs compositePkg/1.0.0 missing dependency: subPkg/1.0.0")
		assert.NotContains(t, output, "Only single installation of subPkg is allowed and newer version")
	})

	t.Run("line 144 - invalid version in subPkg", func(t *testing.T) {
		// Test line 144: when subPkg.Version cannot be parsed, function should return ""
		compositePkg := pkgCombo{
			sltPkg: &metadata.Package{
				Id:            "compositePkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg",
						Version: "invalid-version", // Invalid version to trigger line 144
					},
				},
			},
		}

		// Create manifest package with invalid version and ForceClean = true
		manifestPkg := metadata.Package{
			Id:            "subPkg",
			Version:       "invalid-version", // Invalid version
			InstallerType: "archive",
			Archives: []metadata.Archive{
				{
					OS:         "*",
					Arch:       "*",
					ForceClean: true,
				},
			},
		}

		// Create ret with a valid version
		ret := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "subPkg",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
		}

		manifest := []metadata.Package{manifestPkg}
		var sb strings.Builder

		sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, emptyLocalInfo, manifest, &sb)

		// When version parsing fails, checkForTheNewerVersion returns "", so we go to else branch (line 181)
		// Should have the error message from line 183, but NOT the "newer version" message
		output := sb.String()
		assert.Contains(t, output, "sltEngine doInstallCompositePkgs compositePkg/1.0.0 missing dependency: subPkg/invalid-version")
		assert.NotContains(t, output, "Only single installation of subPkg is allowed and newer version")
	})

	t.Run("line 149 - invalid version in installed package", func(t *testing.T) {
		// Test line 149: when installed package version cannot be parsed, function should return ""
		compositePkg := pkgCombo{
			sltPkg: &metadata.Package{
				Id:            "compositePkg",
				Version:       "1.0.0",
				InstallerType: "archive",
				Dependencies: []metadata.DependencyManifest{
					{
						Id:      "subPkg",
						Version: "1.0.0",
					},
				},
			},
		}

		// Create manifest package with valid version and ForceClean = true
		manifestPkg := metadata.Package{
			Id:            "subPkg",
			Version:       "1.0.0",
			InstallerType: "archive",
			Archives: []metadata.Archive{
				{
					OS:         "*",
					Arch:       "*",
					ForceClean: true,
				},
			},
		}

		// Create ret with invalid version in installed package (triggers line 149)
		ret := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "subPkg",
					Version:       "invalid-version", // Invalid version to trigger line 149
					InstallerType: "archive",
				},
			},
		}

		manifest := []metadata.Package{manifestPkg}
		var sb strings.Builder

		sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, emptyLocalInfo, manifest, &sb)

		// When installed package version parsing fails, checkForTheNewerVersion returns "", so we go to else branch (line 181)
		// Should have the error message from line 183, but NOT the "newer version" message
		output := sb.String()
		assert.Contains(t, output, "sltEngine doInstallCompositePkgs compositePkg/1.0.0 missing dependency: subPkg/1.0.0")
		assert.NotContains(t, output, "Only single installation of subPkg is allowed and newer version")
	})
}

func TestToWingPkg(t *testing.T) {
	pkg := metadata.Package{
		Id:                "pkg-id",
		Label:             "pkg-label",
		Version:           "3.1.0",
		CompatibleVersion: "3.0.0",
		Tags:              []string{"t1", "t2"},
		SaveContent:       true,
		Archives: []metadata.Archive{
			{
				OS:         runtime.GOOS,
				Arch:       runtime.GOARCH,
				URL:        "https://example/dist.tgz",
				Dir:        "out",
				Content:    "root",
				Build:      "1",
				ReadmeUrl:  "https://example/readme",
				Signature:  "sig",
				ForceClean: false,
			},
		},
	}
	independent := []metadata.Package{{Id: "pkg-id", Version: "3.1.0"}}

	wPkg, err := toWingPkg(pkg, independent, true)

	assert.NoError(t, err)
	assert.NotNil(t, wPkg)
	assert.Equal(t, "pkg-id", wPkg.Id)
	assert.Equal(t, "pkg-label", wPkg.Name)
	assert.Equal(t, "3.1.0", wPkg.Version)
	assert.Equal(t, "3.0.0", wPkg.CompatibleVersion)
	assert.Equal(t, runtime.GOOS, wPkg.Os)
	assert.Equal(t, runtime.GOARCH, wPkg.Arch)
	assert.Equal(t, []string{"t1", "t2"}, wPkg.Tags)
	assert.Equal(t, "https://example/dist.tgz", wPkg.Url)
	assert.Equal(t, "out", wPkg.Dir)
	assert.Equal(t, "root", wPkg.Content)
	assert.True(t, wPkg.SaveContent)
	assert.Equal(t, "1", wPkg.Build)
	assert.Equal(t, "https://example/readme", wPkg.ReadmeUrl)
	assert.Equal(t, "sig", wPkg.Hash)
	assert.False(t, wPkg.ForceClean)
	assert.True(t, wPkg.IndependentPackage)
}

// TestDoInstall_MapsWingLocalToMetadataLocalPackage verifies doInstall lines 231–248: fields from
// w_api.WingLocalPackage and metadata.Package are copied onto the appended metadata.LocalPackage.
func TestDoInstall_MapsWingLocalToMetadataLocalPackage(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	ref := &metadata.Ref{Id: "my-pkg", Version: "2.0.0"}
	force := true
	wPkg := &w_api.WingPackage{Id: "my-pkg", Version: "2.0.0"}
	localInfo := &w_api.WingLocalInfo{}

	wReturn := &w_api.WingLocalPackage{
		Id:                "my-pkg",
		Name:              "My Label",
		Version:           "2.0.0",
		Tags:              []string{"tag-a", "tag-b"},
		CompatibleVersion: "1.9.0",
		InstallPath:       "/install/root",
		DownloadFile:      "bundle.zip",
		ForceClean:        true,
		Content:           "payload",
	}

	wingAPIMock.EXPECT().
		InstallPackage(ref.Id, ref.Version, force, nil, nil, localInfo, wPkg).
		Times(1).
		Return(wReturn, nil)

	manifestPkg := metadata.Package{
		Description:    "manifest description",
		SubPackage:     true,
		SltPropertyMap: map[string]string{"k": "v"},
		Hidden:         true,
		SaveContent:    true,
	}

	ret := []metadata.LocalPackage{}
	err := sltEngine.doInstall(&ret, wPkg, ref, force, localInfo, manifestPkg)

	assert.NoError(t, err)
	assert.Len(t, ret, 1)
	got := ret[0]
	assert.Equal(t, wReturn.Id, got.Id)
	assert.Equal(t, metadata.ArchiveEngine, got.InstallerType)
	assert.Equal(t, wReturn.Name, got.Label)
	assert.Equal(t, wReturn.Version, got.Version)
	assert.Equal(t, wReturn.Tags, got.Tags)
	assert.Equal(t, wReturn.CompatibleVersion, got.CompatibleVersion)
	assert.Equal(t, manifestPkg.Description, got.Description)
	assert.Equal(t, manifestPkg.SubPackage, got.SubPackage)
	assert.Equal(t, manifestPkg.SltPropertyMap, got.SltPropertyMap)
	assert.Equal(t, manifestPkg.Hidden, got.Hidden)
	assert.Equal(t, manifestPkg.SaveContent, got.SaveContent)
	assert.Equal(t, wReturn.InstallPath, got.Path)
	assert.Equal(t, wReturn.DownloadFile, got.DownloadFile)
	assert.Equal(t, wReturn.ForceClean, got.Overwrite)
	assert.Equal(t, wReturn.Content, got.Content)
}

// TestDoInstallCompositePkgs_DependencyAlreadyInstalledInLocalInfo verifies that when a dependency
// is missing from ret but already present in localInfo.Packages, doInstallCompositePkgs skips the
// missing-dependency error path and proceeds with the composite package install.
func TestDoInstallCompositePkgs_DependencyAlreadyInstalledInLocalInfo(t *testing.T) {
	tests := []struct {
		name           string
		dependency     metadata.DependencyManifest
		localInstalled *w_api.WingLocalPackage
	}{
		{
			name: "exact version match in local info",
			dependency: metadata.DependencyManifest{
				Id:      "subPkg",
				Version: "2.0.0",
			},
			localInstalled: &w_api.WingLocalPackage{
				Id:      "subPkg",
				Version: "2.0.0",
			},
		},
		{
			name: "empty dependency version matches installed local info",
			dependency: metadata.DependencyManifest{
				Id:      "subPkg",
				Version: "",
			},
			localInstalled: &w_api.WingLocalPackage{
				Id:      "subPkg",
				Version: "9.9.9",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initMocks(t)
			defer ctrl.Finish()

			compositeWingPkg := &w_api.WingPackage{
				Id:      "compositePkg",
				Version: "1.0.0",
			}
			localInfo := &w_api.WingLocalInfo{
				Packages: []*w_api.WingLocalPackage{tt.localInstalled},
			}
			installedComposite := &w_api.WingLocalPackage{
				Id:          "compositePkg",
				Name:        "Composite Package",
				Version:     "1.0.0",
				InstallPath: "/install/composite",
			}
			wingAPIMock.EXPECT().
				InstallPackage("compositePkg", "1.0.0", false, nil, nil, localInfo, compositeWingPkg).
				Times(1).
				Return(installedComposite, nil)

			compositePkg := pkgCombo{
				sltPkg: &metadata.Package{
					Id:            "compositePkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
					Dependencies:  []metadata.DependencyManifest{tt.dependency},
				},
				wPkg: compositeWingPkg,
			}
			ret := []metadata.LocalPackage{}
			var sb strings.Builder

			sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, localInfo, nil, &sb)

			assert.Empty(t, sb.String())
			assert.Len(t, ret, 1)
			assert.Equal(t, "compositePkg", ret[0].Id)
			assert.Equal(t, "1.0.0", ret[0].Version)
		})
	}
}

// TestDoInstallCompositePkgs_InstalledSubpackageKeepsCompositeVersioned verifies that a dependency which is
// already in localInfo follows the same rule as a dependency installed in this run: a versioned subpackage
// keeps the composite package out of the non-versioned (ForceClean) install path.
func TestDoInstallCompositePkgs_InstalledSubpackageKeepsCompositeVersioned(t *testing.T) {
	tests := []struct {
		name               string
		manifestSubPackage bool
		localForceClean    bool
		emptyManifest      bool
		wantForceClean     bool
	}{
		{name: "versioned subpackage keeps composite versioned", manifestSubPackage: true, localForceClean: false, wantForceClean: false},
		{name: "subpackage installed with ForceClean makes composite non-versioned", manifestSubPackage: true, localForceClean: true, wantForceClean: true},
		{name: "dependency that is not a subpackage makes composite non-versioned", manifestSubPackage: false, localForceClean: false, wantForceClean: true},
		{name: "dependency missing from manifest makes composite non-versioned", emptyManifest: true, wantForceClean: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initMocks(t)
			defer ctrl.Finish()

			compositeWingPkg := &w_api.WingPackage{Id: "compositePkg", Version: "1.0.0"}
			localInfo := &w_api.WingLocalInfo{
				Packages: []*w_api.WingLocalPackage{
					{Id: "subPkg", Version: "2.0.0", ForceClean: tt.localForceClean},
				},
			}
			wingAPIMock.EXPECT().
				InstallPackage("compositePkg", "1.0.0", false, nil, nil, localInfo, compositeWingPkg).
				Times(1).
				Return(&w_api.WingLocalPackage{Id: "compositePkg", Version: "1.0.0"}, nil)

			manifest := []metadata.Package{}
			if !tt.emptyManifest {
				manifest = append(manifest, metadata.Package{
					Id:            "subPkg",
					Version:       "2.0.0",
					InstallerType: metadata.ArchiveEngine,
					SubPackage:    tt.manifestSubPackage,
				})
			}
			compositePkg := pkgCombo{
				sltPkg: &metadata.Package{
					Id:            "compositePkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
					Dependencies:  []metadata.DependencyManifest{{Id: "subPkg", Version: "2.0.0"}},
				},
				wPkg: compositeWingPkg,
			}
			ret := []metadata.LocalPackage{}
			var sb strings.Builder

			sltEngine.doInstallCompositePkgs([]pkgCombo{compositePkg}, &ret, false, localInfo, manifest, &sb)

			assert.Empty(t, sb.String())
			assert.Len(t, ret, 1)
			assert.Equal(t, tt.wantForceClean, compositeWingPkg.ForceClean)
		})
	}
}
