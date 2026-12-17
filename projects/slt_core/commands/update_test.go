/*******************************************************************************
 * @file
 * @brief Tests package and recipe updates with lockfile backup and restoration.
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

//Package commands unit tests
package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	"slt/slt_libs/engine_data"
	mockAssets "slt/slt_libs/mocks/assets"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

var localPkgsForUpdate = []metadata.LocalPackage{
	{
		Package: metadata.Package{
			Id:                "sdm-service",
			Version:           "0.99.10",
			CompatibleVersion: "0.99",
			InstallerType:     "test-engine",
		},
	},
	{
		Package: metadata.Package{
			Id:                "sdm-service",
			Version:           "0.99.13",
			CompatibleVersion: "0.99",
			InstallerType:     "test-engine",
		},
	},
	{
		Package: metadata.Package{
			Id:                "sdm-service",
			Version:           "0.99.09",
			CompatibleVersion: "0.99",
			InstallerType:     "test-engine",
		},
	},
	{
		Package: metadata.Package{
			Id:                "systemPkg",
			Version:           "2.0.10",
			CompatibleVersion: "ANY",
			PackageType:       metadata.PackageTypeSystem,
			InstallerType:     "test-engine",
		},
	},
	{
		Package: metadata.Package{
			Id:            "git-repo",
			Version:       "2.2.0",
			InstallerType: "git",
		},
	},
}

func expectManifestSyncFromURL(t *testing.T, assetsMock *mockAssets.MockAssetsAPI, mockUtilAPI *mockUtil.MockUtilAPI) {
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("https://example.com/manifest.zip", nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
}

func initMocksForUpdate(t *testing.T) *gomock.Controller {
	ctrl := gomock.NewController(t)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	core = Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
		apack:         apack.NewApackAPI(),
	}

	core.lockCoreFn = doLockCoreTest
	expectManifestSyncFromURL(t, assetsMock, mockUtilAPI)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgsForUpdate, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)

	return ctrl
}

func doInstallTest(params *installParams) (string, error) {
	if params.enginesDepsMap == nil {
		fmt.Print("params.enginesDepsMap shall not be nil")
		os.Exit(-1)
	}
	updatedPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "sdm-service",
				Version: "0.99.35",
			},
			Path: "new path",
		},
		{
			Package: metadata.Package{
				Id:      "PkgA",
				Version: "1.2.3",
			},
			Path: "some path",
		},
	}
	data, err := json.MarshalIndent(updatedPkgs, "", " ")
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	return string(data), fmt.Errorf("some test error")
}

func doUninstallTest(params uninstallParams) (string, error) {
	if val, ok := params.pkgsByEngine["test-engine"]; ok {
		if len(val) == 1 && val[0] == "sdm-service/0.99.13" {
			return "", errors.New("doUninstallTest expected error")
		}
	}
	return "", errors.New("doUninstallTest wrong error")
}

func splitIntoDependentRefsTest(params *installParams) (metadata.EnginesDepsMap, error) {
	return metadata.EnginesDepsMap{
		"test": []metadata.Dependency{
			{
				Id:            "sdm-service",
				Version:       "0.99.13",
				InstallerType: "test-engine",
			},
		},
	}, nil
}

func TestUpdateListCmd(t *testing.T) {
	ctrl := initMocksForUpdate(t)
	defer ctrl.Finish()

	argsMap = Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = false
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = true
	argsMap[metadata.ArgSkipRunningCheck] = true

	pkgs, err := core.Update(argsMap)

	assert.Nil(t, pkgs)
	assert.Nil(t, err)

	argsMap["ids"] = []string{"pkgA", "sdm-service", "git-repo", "systemPkg", "pkgA"}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = "some path"
	argsMap["noCleanup"] = true

	_, err = core.Update(argsMap)
	assert.EqualError(t, err, "wrong arguments: both id(s) and path cannot be used together")

	argsMap["ids"] = []string{"pkgA", "sdm-service", "git-repo", "systemPkg", "pkgA"}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = true

	pkgs, err = core.Update(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, 1, len(pkgs))
	assert.Equal(t, "sdm-service", pkgs[0].OriginalPkg.Id)
	assert.Equal(t, "0.99.13", pkgs[0].OriginalPkg.Version)
	assert.Equal(t, "sdm-service", pkgs[0].UpdatedPkg.Id)
	assert.Equal(t, "0.99.20", pkgs[0].UpdatedPkg.Version)

	localPkgsForUpdate[0].Path = manifestDir
	argsMap["ids"] = []string{}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = manifestDir
	argsMap["noCleanup"] = true

	pkgs, err = core.Update(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, 1, len(pkgs))
	assert.Equal(t, "sdm-service", pkgs[0].OriginalPkg.Id)
	assert.Equal(t, "0.99.10", pkgs[0].OriginalPkg.Version)
	assert.Equal(t, "sdm-service", pkgs[0].UpdatedPkg.Id)
	assert.Equal(t, "0.99.20", pkgs[0].UpdatedPkg.Version)
}

func TestUpdateListCmdErrorReadManifest(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Times(1).Return("", errors.New("SyncAssetByType error"))
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgsForUpdate, nil)

	core = Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
		apack:         apack.NewApackAPI(),
	}
	core.lockCoreFn = doLockCoreTest
	argsMap["ids"] = []string{}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = manifestDir
	argsMap["noCleanup"] = true

	pkgs, err := core.Update(argsMap)

	assert.Nil(t, pkgs)
	assert.True(t, strings.Contains(err.Error(), "SyncAssetByType error"), err.Error())
}

func TestUpdateListCmdErrorReadLocals(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	core = Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
		apack:         apack.NewApackAPI(),
	}
	core.lockCoreFn = doLockCoreTest
	expectManifestSyncFromURL(t, assetsMock, mockUtilAPI)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(nil, errors.New("ReadLocals error"))

	argsMap["ids"] = []string{}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = manifestDir
	argsMap["noCleanup"] = true

	pkgs, err := core.Update(argsMap)

	assert.Nil(t, pkgs)
	assert.True(t, strings.Contains(err.Error(), "ReadLocals error"), err.Error())
}

func TestListUpdatableErrorSaveLocals(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
		apack:         apack.NewApackAPI(),
	}
	core.lockCoreFn = doLockCoreTest
	expectManifestSyncFromURL(t, assetsMock, mockUtilAPI)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "com.silabs.ss.ui.new.feature",
				Version: "0.0.1",
			},
		},
	}, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(errors.New("SaveLocals error"))

	ret, err := core.listUpdatable(nil, "")

	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "SaveLocals error"), err.Error())
}

func TestUpdateInstallCmd(t *testing.T) {
	ctrl := initMocksForUpdate(t)
	defer ctrl.Finish()

	argsMap = Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = false
	argsMap["all"] = true
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	core.doInstallFn = doInstallTest
	core.doUninstallFn = doUninstallTest
	core.splitIntoDependentRefsFn = splitIntoDependentRefsTest

	pkgs, err := core.Update(argsMap)

	assert.True(t, strings.Contains(err.Error(), "some test error"), err.Error())
	assert.True(t, strings.Contains(err.Error(), "doUninstallTest wrong error"), err.Error())
	assert.Equal(t, 2, len(pkgs))
	assert.Equal(t, "sdm-service", pkgs[0].OriginalPkg.Id)
	assert.Equal(t, "0.99.13", pkgs[0].OriginalPkg.Version)
	assert.Equal(t, "sdm-service", pkgs[0].UpdatedPkg.Id)
	assert.Equal(t, "0.99.35", pkgs[0].UpdatedPkg.Version)
	assert.Equal(t, "new path", pkgs[0].UpdatedPkg.Path)
	assert.Nil(t, pkgs[1].OriginalPkg)
	assert.Equal(t, "PkgA", pkgs[1].UpdatedPkg.Id)
	assert.Equal(t, "1.2.3", pkgs[1].UpdatedPkg.Version)
	assert.Equal(t, "some path", pkgs[1].UpdatedPkg.Path)

	argsMap["ids"] = []string{"sdm-service"}
	argsMap["list"] = false
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	core.doInstallFn = doInstallTest
	core.doUninstallFn = doUninstallTest

	pkgs, err = core.Update(argsMap)

	assert.True(t, strings.Contains(err.Error(), "some test error"), err.Error())
	assert.True(t, strings.Contains(err.Error(), "doUninstallTest wrong error"), err.Error())
	assert.Equal(t, 2, len(pkgs))
	assert.Equal(t, "sdm-service", pkgs[0].OriginalPkg.Id)
	assert.Equal(t, "0.99.13", pkgs[0].OriginalPkg.Version)
	assert.Equal(t, "sdm-service", pkgs[0].UpdatedPkg.Id)
	assert.Equal(t, "0.99.35", pkgs[0].UpdatedPkg.Version)
	assert.Equal(t, "new path", pkgs[0].UpdatedPkg.Path)
	assert.Nil(t, pkgs[1].OriginalPkg)
	assert.Equal(t, "PkgA", pkgs[1].UpdatedPkg.Id)
	assert.Equal(t, "1.2.3", pkgs[1].UpdatedPkg.Version)
	assert.Equal(t, "some path", pkgs[1].UpdatedPkg.Path)

	core.splitIntoDependentRefsFn = func(params *installParams) (metadata.EnginesDepsMap, error) {
		return nil, errors.New("splitIntoDependentRefsTest error")
	}
	_, err = core.Update(argsMap)
	assert.EqualError(t, err, "could not compute dependencies: splitIntoDependentRefsTest error")
}

func TestPickLatestVersionSemVerError(t *testing.T) {
	ret, err := pickLatestVersion([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "PkgA",
				Version: "wrong",
			},
		},
		{
			Package: metadata.Package{
				Id:      "PkgA",
				Version: "1.2.3",
			},
		},
	})
	assert.Nil(t, ret)
	assert.True(t, strings.HasPrefix(err.Error(), "error getting version for PkgA, version: wrong;"), err.Error())

	ret, err = pickLatestVersion([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "PkgA",
				Version: "2.2.1",
			},
		},
		{
			Package: metadata.Package{
				Id:      "PkgA",
				Version: "blah",
			},
		},
	})
	assert.Nil(t, ret)
	assert.True(t, strings.HasPrefix(err.Error(), "error getting version for PkgA, version: blah;"), err.Error())
}

/*
Test Case: verify prepareUpdateablePkgs() returns ERR_MSG_SYSTEM_PACKAGE_UPDATE_FAILED
when local package PackageType is metadata.PackageTypeSystem.
*/
func TestPrepareUpdateablePkgs_Error_SystemLocalPackage(t *testing.T) {
	pkgId := "conan"
	expectedErrMsg := fmt.Sprintf(ERR_MSG_SYSTEM_PACKAGE_UPDATE_FAILED, pkgId)

	// build local package input
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:                pkgId,
				Version:           "1.0.0",
				CompatibleVersion: metadata.AnyCompatibleVersion,
				PackageType:       metadata.PackageTypeSystem,
				InstallerType:     "archive",
			},
		},
	}

	// build manifest input
	manifest := []metadata.Package{
		{
			Id:                pkgId,
			Version:           "2.0.0",
			CompatibleVersion: metadata.AnyCompatibleVersion,
			PackageType:       "tools",
			InstallerType:     "archive",
		},
	}

	// execute method to test behavior
	updatePkgs, err := prepareUpdateablePkgs(localPkgs, manifest, true)

	// verify expected system-package update error
	assert.Nil(t, updatePkgs)
	assert.EqualError(t, err, expectedErrMsg)
}

/*
Test Case: verify prepareUpdateablePkgs() returns ERR_MSG_SYSTEM_PACKAGE_UPDATE_FAILED
when manifest package PackageType is metadata.PackageTypeSystem and local package is not.
*/
func TestPrepareUpdateablePkgs_Error_SystemManifestPackage(t *testing.T) {
	pkgId := "conan"
	expectedErrMsg := fmt.Sprintf(ERR_MSG_SYSTEM_PACKAGE_UPDATE_FAILED, pkgId)

	// build local package input
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:                pkgId,
				Version:           "1.0.0",
				CompatibleVersion: metadata.AnyCompatibleVersion,
				PackageType:       "tools",
				InstallerType:     "archive",
			},
		},
	}

	// build manifest input
	manifest := []metadata.Package{
		{
			Id:                pkgId,
			Version:           "2.0.0",
			CompatibleVersion: metadata.AnyCompatibleVersion,
			PackageType:       metadata.PackageTypeSystem,
			InstallerType:     "archive",
		},
	}

	// execute method to test behavior
	updatePkgs, err := prepareUpdateablePkgs(localPkgs, manifest, true)

	// verify expected system-package update error
	assert.Nil(t, updatePkgs)
	assert.EqualError(t, err, expectedErrMsg)
}

/*
Test Case: verify prepareUpdateablePkgs() skips local system packages
when system packages were not explicitly requested by ID.
*/
func TestPrepareUpdateablePkgs_Skip_SystemLocalPackage(t *testing.T) {
	pkgId := "conan"

	// build local package input
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:                pkgId,
				Version:           "1.0.0",
				CompatibleVersion: metadata.AnyCompatibleVersion,
				PackageType:       metadata.PackageTypeSystem,
				InstallerType:     "archive",
			},
		},
	}

	// build manifest input
	manifest := []metadata.Package{
		{
			Id:                pkgId,
			Version:           "2.0.0",
			CompatibleVersion: metadata.AnyCompatibleVersion,
			PackageType:       "tools",
			InstallerType:     "archive",
		},
	}

	// execute method to test behavior
	updatePkgs, err := prepareUpdateablePkgs(localPkgs, manifest, false)

	// verify expected system package is skipped
	assert.NoError(t, err)
	assert.Empty(t, updatePkgs)
}

/*
Test Case: verify prepareUpdateablePkgs() skips system manifest packages
when system packages were not explicitly requested by ID.
*/
func TestPrepareUpdateablePkgs_Skip_SystemManifestPackage(t *testing.T) {
	pkgId := "conan"

	// build local package input
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:                pkgId,
				Version:           "1.0.0",
				CompatibleVersion: metadata.AnyCompatibleVersion,
				PackageType:       "tools",
				InstallerType:     "archive",
			},
		},
	}

	// build manifest input
	manifest := []metadata.Package{
		{
			Id:                pkgId,
			Version:           "2.0.0",
			CompatibleVersion: metadata.AnyCompatibleVersion,
			PackageType:       metadata.PackageTypeSystem,
			InstallerType:     "archive",
		},
	}

	// execute method to test behavior
	updatePkgs, err := prepareUpdateablePkgs(localPkgs, manifest, false)

	// verify expected system package is skipped
	assert.NoError(t, err)
	assert.Empty(t, updatePkgs)
}

func TestCheckRunningBeforeUpdate(t *testing.T) {
	localPackages := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "commander",
				InstallerType: "archive",
				Label:         "Commander",
				Version:       "8.0.4",
				PackageType:   "archive",
			},
		},
	}

	runningFunc := func(args Args) ([]metadata.RunningPackage, error) {
		out := make([]metadata.RunningPackage, len(localPackages))
		for i := range localPackages {
			out[i] = metadata.RunningPackage{LocalPackage: localPackages[i]}
		}
		return out, nil
	}

	err := checkRunningBeforeUpdate(runningFunc, Args{})
	assert.Contains(t, err.Error(), "cannot update package(s) as they are currently in use:")
	assert.Contains(t, err.Error(), "commander/8.0.4")
	assert.NotContains(t, err.Error(), "slt running")
	runningFunc = func(args Args) ([]metadata.RunningPackage, error) {
		return []metadata.RunningPackage{}, nil
	}
	err = checkRunningBeforeUpdate(runningFunc, Args{})
	assert.Nil(t, err)

	runningFunc = func(args Args) ([]metadata.RunningPackage, error) {
		return nil, errors.New("running broken")
	}
	err = checkRunningBeforeUpdate(runningFunc, Args{})
	assert.Nil(t, err)
}

// Created by GitHub Copilot
func TestFilterUpdateablePkgs(t *testing.T) {
	tests := []struct {
		name        string
		updatePkgs  []metadata.UpdatePkg
		expected    []metadata.UpdatePkg
		description string
	}{
		{
			name:        "EmptyList",
			updatePkgs:  []metadata.UpdatePkg{},
			expected:    []metadata.UpdatePkg{},
			description: "Empty update packages list should return empty list",
		},
		{
			name: "NoSubpackages",
			updatePkgs: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "pkg1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "pkg2", Version: "2.0.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			expected: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "pkg1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "pkg2", Version: "2.0.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			description: "Packages without subpackages should all be retained",
		},
		{
			name: "ParentWithSubpackagesOnly",
			updatePkgs: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
							{Id: "child2", Version: "1.2.0"},
						},
					},
				},
			},
			expected: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
							{Id: "child2", Version: "1.2.0"},
						},
					},
				},
			},
			description: "Parent package with subpackages but no conflicting children should be retained",
		},
		{
			name: "ParentAndChildBothInList",
			updatePkgs: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
							{Id: "child2", Version: "1.2.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "child1", Version: "1.1.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "child2", Version: "1.2.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			expected: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
							{Id: "child2", Version: "1.2.0"},
						},
					},
				},
			},
			description: "Child packages should be filtered out when parent package is also in the list",
		},
		{
			name: "PartialChildOverlap",
			updatePkgs: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
							{Id: "child2", Version: "1.2.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "child1", Version: "1.1.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "standalone", Version: "2.0.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			expected: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
							{Id: "child2", Version: "1.2.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "standalone", Version: "2.0.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			description: "Only child packages that are subpackages of parent packages should be filtered",
		},
		{
			name: "MultipleParentsWithOverlap",
			updatePkgs: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent2", Version: "2.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child2", Version: "2.1.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "child1", Version: "1.1.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "child2", Version: "2.1.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			expected: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent2", Version: "2.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child2", Version: "2.1.0"},
						},
					},
				},
			},
			description: "Multiple parent packages should filter out their respective child packages",
		},
		{
			name: "ChildWithDifferentVersion",
			updatePkgs: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "child1", Version: "1.2.0"}, // Different version
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			expected: []metadata.UpdatePkg{
				{
					OriginalPkg: &metadata.LocalPackage{
						Package: metadata.Package{Id: "parent1", Version: "1.0.0"},
						Subpackages: []metadata.LocalSubPackage{
							{Id: "child1", Version: "1.1.0"},
						},
					},
				},
				{
					OriginalPkg: &metadata.LocalPackage{
						Package:     metadata.Package{Id: "child1", Version: "1.2.0"},
						Subpackages: []metadata.LocalSubPackage{},
					},
				},
			},
			description: "Child package with different version should not be filtered (different version than subpackage reference)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterUpdateablePkgs(tt.updatePkgs)
			assert.Equal(t, len(tt.expected), len(result), "Length mismatch: %s", tt.description)

			// Compare each package individually for better error messages
			for i, expected := range tt.expected {
				if i < len(result) {
					if expected.OriginalPkg != nil && result[i].OriginalPkg != nil {
						assert.Equal(t, expected.OriginalPkg.Id, result[i].OriginalPkg.Id, "Package ID mismatch at index %d: %s", i, tt.description)
						assert.Equal(t, expected.OriginalPkg.Version, result[i].OriginalPkg.Version, "Package Version mismatch at index %d: %s", i, tt.description)
						assert.Equal(t, len(expected.OriginalPkg.Subpackages), len(result[i].OriginalPkg.Subpackages), "Subpackages length mismatch at index %d: %s", i, tt.description)
					} else {
						assert.Equal(t, expected.OriginalPkg, result[i].OriginalPkg, "OriginalPkg mismatch at index %d: %s", i, tt.description)
					}
				}
			}
		})
	}
}

func TestUpdateErrors(t *testing.T) {
	testCore := &Core{
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		progressInfo:  &metadata.ProgressInfo{},
		lockCoreFn:    func() (func(), error) { return nil, errors.New("lock error") },
	}

	argsMap["ids"] = []string{"pkgA"}
	argsMap["checkUpdates"] = "blah"
	pkgs, err := testCore.Update(argsMap)
	assert.Nil(t, pkgs)
	assert.EqualError(t, err, "lock error")

	ctrl := initMocksForUpdate(t)
	defer ctrl.Finish()
	pkgs, err = core.Update(argsMap)
	assert.Nil(t, pkgs)
	assert.EqualError(t, err, "checkUpdates parameter of wrong type: blah (expected bool)")

	argsMap["checkUpdates"] = false
	argsMap[metadata.ArgSkipRunningCheck] = "blah"
	pkgs, err = core.Update(argsMap)
	assert.Nil(t, pkgs)
	assert.EqualError(t, err, "skipRunningCheck parameter of wrong type: blah (expected bool)")

}

/*
Test Case: List Updatable - A registered package whose version matches (or exceeds)
the latest manifest entry is NOT included in the updatable list.
*/
func TestUpdate_ListUpdatable_RegisteredPackageAtLatestVersion_Skipped(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
		apack:         apack.NewApackAPI(),
	}
	core.lockCoreFn = doLockCoreTest
	expectManifestSyncFromURL(t, assetsMock, mockUtilAPI)

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:                "sdm-service",
				Version:           "0.99.20",
				CompatibleVersion: "0.99",
				InstallerType:     "archive",
				PackageType:       "tools",
			},
			Editable: true,
		},
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgs, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)

	argsMap := Args{}
	argsMap["ids"] = []string{"sdm-service"}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = true
	argsMap[metadata.ArgSkipRunningCheck] = true

	pkgs, err := core.Update(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, 0, len(pkgs), "Registered package at latest version should not appear as updatable")
}

/*
Test Case: test List Updatable - A registered package whose version is older than
the latest manifest entry is included in the updatable list.
*/
func TestUpdate_ListUpdatable_RegisteredPackageOlderVersion_Included(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
		apack:         apack.NewApackAPI(),
	}
	core.lockCoreFn = doLockCoreTest
	expectManifestSyncFromURL(t, assetsMock, mockUtilAPI)

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:                "sdm-service",
				Version:           "0.99.05",
				CompatibleVersion: "0.99",
				InstallerType:     "archive",
				PackageType:       "tools",
			},
			Editable: true,
		},
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgs, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)

	argsMap := Args{}
	argsMap["ids"] = []string{"sdm-service"}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = true
	argsMap[metadata.ArgSkipRunningCheck] = true

	pkgs, err := core.Update(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, 1, len(pkgs), "Registered package at older version should appear as updatable")
	assert.Equal(t, "sdm-service", pkgs[0].OriginalPkg.Id)
	assert.Equal(t, "0.99.05", pkgs[0].OriginalPkg.Version)
	assert.Equal(t, "sdm-service", pkgs[0].UpdatedPkg.Id)
	assert.Equal(t, "0.99.20", pkgs[0].UpdatedPkg.Version)
}

/*
Test Case: test doUpdate() - the registered entry is NOT uninstalled, the new version is
installed, and both entries coexist in locals.
*/
func TestUpdate_RegisteredPackage_SkipsUninstallAndInstallsNewVersion(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
		apack:         apack.NewApackAPI(),
	}
	core.lockCoreFn = doLockCoreTest
	expectManifestSyncFromURL(t, assetsMock, mockUtilAPI)

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:                "sdm-service",
				Version:           "0.99.05",
				CompatibleVersion: "0.99",
				InstallerType:     "archive",
				PackageType:       "tools",
			},
			Editable: true,
		},
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgs, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)

	uninstallCalled := false
	core.doUninstallFn = func(params uninstallParams) (string, error) {
		uninstallCalled = true
		for _, ref := range params.refs {
			assert.NotContains(t, ref, "sdm-service/0.99.05",
				"Registered package should not appear in uninstall refs")
		}
		return "", nil
	}
	core.doInstallFn = func(params *installParams) (string, error) {
		if params.enginesDepsMap == nil {
			t.Fatal("params.enginesRefMap shall not be nil")
		}
		updatedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "sdm-service",
					Version: "0.99.20",
				},
				Path: "new/installed/path",
			},
		}
		data, err := json.MarshalIndent(updatedPkgs, "", " ")
		if err != nil {
			t.Fatalf("json marshal error: %v", err)
		}
		return string(data), nil
	}
	core.splitIntoDependentRefsFn = func(params *installParams) (metadata.EnginesDepsMap, error) {
		return metadata.EnginesDepsMap{
			"test": []metadata.Dependency{{Id: "sdm-service", Version: "0.99.20"}},
		}, nil
	}

	argsMap := Args{}
	argsMap["ids"] = []string{"sdm-service"}
	argsMap["list"] = false
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true

	pkgs, err := core.Update(argsMap)

	assert.Nil(t, err)
	assert.True(t, uninstallCalled, "doUninstallFn should be called when non-registered packages are being updated")
	assert.Equal(t, 1, len(pkgs))
	assert.Equal(t, "sdm-service", pkgs[0].OriginalPkg.Id)
	assert.Equal(t, "0.99.05", pkgs[0].OriginalPkg.Version)
	assert.Equal(t, "sdm-service", pkgs[0].UpdatedPkg.Id)
	assert.Equal(t, "0.99.20", pkgs[0].UpdatedPkg.Version)
	assert.Equal(t, "new/installed/path", pkgs[0].UpdatedPkg.Path)
}

/*
Test Cases: separateRegisteredPackagesForUpdate() - test these scenarios:
- Empty input
- Mixed registered and non-registered packages
- SDK and empty package type skipped
- All registered
- All non-registered
*/
func TestUpdate_SeparateEditablePackagesForUpdate(t *testing.T) {
	t.Run("EmptyInput", func(t *testing.T) {
		skipped, refs := separateEditablePackagesForUpdate([]metadata.UpdatePkg{})
		assert.Nil(t, skipped)
		assert.Nil(t, refs)
	})

	t.Run("MixedRegisteredAndNonRegistered", func(t *testing.T) {
		pkgsToUpdate := []metadata.UpdatePkg{
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "registered-pkg",
						Version:     "1.0.0",
						PackageType: "tools",
					},
					Editable: true,
				},
			},
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "normal-pkg",
						Version:     "2.0.0",
						PackageType: "tools",
					},
					Editable: false,
				},
			},
		}

		skipped, refs := separateEditablePackagesForUpdate(pkgsToUpdate)

		assert.Equal(t, 1, len(skipped))
		assert.Equal(t, "registered-pkg/1.0.0", skipped[0])
		assert.Equal(t, 1, len(refs))
		assert.Equal(t, "normal-pkg/2.0.0", refs[0])
	})

	t.Run("SdkAndEmptyPackageTypeSkipped", func(t *testing.T) {
		pkgsToUpdate := []metadata.UpdatePkg{
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "sdk-pkg",
						Version:     "1.0.0",
						PackageType: metadata.PackageTypeSdk,
					},
				},
			},
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "unknown-type-pkg",
						Version:     "1.0.0",
						PackageType: "",
					},
				},
			},
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "tools-pkg",
						Version:     "3.0.0",
						PackageType: "tools",
					},
					Editable: true,
				},
			},
		}

		skipped, refs := separateEditablePackagesForUpdate(pkgsToUpdate)

		assert.Equal(t, 1, len(skipped))
		assert.Equal(t, "tools-pkg/3.0.0", skipped[0])
		assert.Nil(t, refs, "No non-registered tools packages, so refs should be nil")
	})

	t.Run("AllRegistered", func(t *testing.T) {
		pkgsToUpdate := []metadata.UpdatePkg{
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "reg-a",
						Version:     "1.0.0",
						PackageType: "tools",
					},
					Editable: true,
				},
			},
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "reg-b",
						Version:     "2.0.0",
						PackageType: "tools",
					},
					Editable: true,
				},
			},
		}

		skipped, refs := separateEditablePackagesForUpdate(pkgsToUpdate)

		assert.Equal(t, 2, len(skipped))
		assert.Contains(t, skipped, "reg-a/1.0.0")
		assert.Contains(t, skipped, "reg-b/2.0.0")
		assert.Nil(t, refs)
	})

	t.Run("AllNonRegistered", func(t *testing.T) {
		pkgsToUpdate := []metadata.UpdatePkg{
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "normal-a",
						Version:     "1.0.0",
						PackageType: "tools",
					},
				},
			},
			{
				OriginalPkg: &metadata.LocalPackage{
					Package: metadata.Package{
						Id:          "normal-b",
						Version:     "2.0.0",
						PackageType: "archive",
					},
				},
			},
		}

		skipped, refs := separateEditablePackagesForUpdate(pkgsToUpdate)

		assert.Nil(t, skipped)
		assert.Equal(t, 2, len(refs))
		assert.Contains(t, refs, "normal-a/1.0.0")
		assert.Contains(t, refs, "normal-b/2.0.0")
	})
}

func TestUpdateRecipeBacksUpSiblingLockThenRestoresOnInstallFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "pkg.slt")
	lockPath := filepath.Join(tempDir, "pkg.lock")
	lockBakPath := lockPath + ".bak"
	require.NoError(t, os.WriteFile(recipePath, []byte("version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n"), 0o644))
	require.NoError(t, os.WriteFile(lockPath, []byte("old lock"), 0o644))
	require.NoError(t, os.WriteFile(lockBakPath, []byte("stale bak"), 0o644))

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	core := Core{
		system:        systemMock,
		util:          mockUtilAPI,
		engineManager: enginesManagerAPIMock,
		progressInfo:  &metadata.ProgressInfo{},
	}
	lockCalls := 0
	core.lockCoreFn = func() (func(), error) {
		lockCalls++
		return func() {}, nil
	}
	core.isCancelled = atomic.Bool{}
	core.cancelMutex = sync.Mutex{}
	installCalled := false
	core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
		installCalled = true
		assert.FileExists(t, recipePath)
		assert.NoFileExists(t, lockPath)
		assert.FileExists(t, lockBakPath)
		bak, readErr := os.ReadFile(lockBakPath)
		require.NoError(t, readErr)
		assert.Equal(t, "old lock", string(bak))
		return nil, errors.New("stop after lock backup")
	}

	mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
	mockUtilAPI.EXPECT().FileExists(gomock.Any()).DoAndReturn(func(path string) bool {
		_, statErr := os.Stat(path)
		return statErr == nil
	}).AnyTimes()
	mockUtilAPI.EXPECT().DeriveLockFilePath(recipePath).Return(lockPath).AnyTimes()
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
		_, statErr := os.Stat(path)
		return os.IsNotExist(statErr)
	}).AnyTimes()
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()
	systemMock.EXPECT().OSRemove(lockBakPath).DoAndReturn(os.Remove) // stale .bak
	systemMock.EXPECT().OSRename(lockPath, lockBakPath).DoAndReturn(os.Rename)
	systemMock.EXPECT().OSRename(lockBakPath, lockPath).DoAndReturn(os.Rename) // restore

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	res, err := core.UpdateRecipe(Args{
		metadata.ArgFileName:   recipePath,
		metadata.ArgJsonOutput: false,
	})
	w.Close()
	out, _ := io.ReadAll(r)

	assert.Equal(t, "", res)
	assert.EqualError(t, err, "stop after lock backup")
	assert.Contains(t, string(out), "Backing up lock file: "+lockPath+" -> "+lockBakPath)
	assert.Contains(t, string(out), "Restoring lock file: "+lockPath+" <- "+lockBakPath)
	assert.True(t, installCalled)
	assert.Equal(t, 1, lockCalls)
	assert.FileExists(t, lockPath)
	assert.NoFileExists(t, lockBakPath)
	restored, readErr := os.ReadFile(lockPath)
	require.NoError(t, readErr)
	assert.Equal(t, "old lock", string(restored))
}

func TestUpdateRecipeMissingLockProceeds(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "my_pkg.toml")
	lockPath := filepath.Join(tempDir, "my_pkg.lock")
	require.NoError(t, os.WriteFile(recipePath, []byte("version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n"), 0o644))

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	core := Core{
		system:        systemMock,
		util:          mockUtilAPI,
		engineManager: enginesManagerAPIMock,
	}
	core.lockCoreFn = doLockCoreTest
	core.isCancelled = atomic.Bool{}
	core.cancelMutex = sync.Mutex{}
	core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
		return nil, errors.New("install reached")
	}

	mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
	mockUtilAPI.EXPECT().FileExists(recipePath).Return(true)
	mockUtilAPI.EXPECT().DeriveLockFilePath(recipePath).Return(lockPath)
	mockUtilAPI.EXPECT().FileExists(lockPath).Return(false)
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
		_, statErr := os.Stat(path)
		return os.IsNotExist(statErr)
	}).AnyTimes()
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	_, err = core.UpdateRecipe(Args{metadata.ArgFileName: recipePath})
	w.Close()
	out, _ := io.ReadAll(r)

	assert.EqualError(t, err, "install reached")
	assert.NotContains(t, string(out), "Backing up lock file:")
	assert.NotContains(t, string(out), "Deleting lock file:")
}

func TestUpdateRecipeRejectsLockFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	lockPath := filepath.Join(slttestlib.TempDir(t), "pkg.lock")
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	core := Core{util: mockUtilAPI}
	core.lockCoreFn = doLockCoreTest

	mockUtilAPI.EXPECT().NormalizeLockRecipePath(lockPath).Return(lockPath, nil)

	_, err := core.UpdateRecipe(Args{metadata.ArgFileName: lockPath})
	assert.ErrorContains(t, err, "recipe update does not accept a .lock file")
}

func TestUpdateRecipeMissingRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	recipePath := filepath.Join(slttestlib.TempDir(t), "missing.slt")
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	core := Core{util: mockUtilAPI}
	core.lockCoreFn = doLockCoreTest

	mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
	mockUtilAPI.EXPECT().FileExists(recipePath).Return(false)

	_, err := core.UpdateRecipe(Args{metadata.ArgFileName: recipePath})
	assert.ErrorContains(t, err, "recipe file does not exist")
}

func TestUpdateRecipeLintGate(t *testing.T) {
	tests := []struct {
		name               string
		recipe             string
		force              bool
		json               bool
		wantInstall        bool
		wantErrSubstr      string
		wantResSubstr      string
		wantStdoutContains string
		lockPresent        bool
		expectLockKept     bool
	}{
		{
			name:           "lint failure without force stops before install",
			recipe:         "version = 1\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n",
			wantInstall:    false,
			wantErrSubstr:  "lint failed",
			wantResSubstr:  "release-stream is not set",
			lockPresent:    true,
			expectLockKept: true,
		},
		{
			name:               "force turns missing release-stream into warnings and reaches install",
			recipe:             "version = 1\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n",
			force:              true,
			wantInstall:        true,
			lockPresent:        true,
			expectLockKept:     true, // install fails → restore from .bak
			wantStdoutContains: "Lint warnings:",
		},
		{
			name:           "version 0 fails update before install",
			recipe:         "version = 0\n\n[dependency]\nmatter = \"~\"\n",
			wantInstall:    false,
			wantErrSubstr:  "version >= 1",
			lockPresent:    true,
			expectLockKept: true,
		},
		{
			name:        "valid release-stream reaches install",
			recipe:      "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n",
			wantInstall: true,
			lockPresent: false,
		},
		{
			name:           "lint failure returns json report when json set",
			recipe:         "version = 1\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n",
			json:           true,
			wantInstall:    false,
			wantErrSubstr:  "lint failed",
			wantResSubstr:  `"status": "error"`,
			lockPresent:    true,
			expectLockKept: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipePath := filepath.Join(tempDir, "pkg.slt")
			lockPath := filepath.Join(tempDir, "pkg.lock")
			lockBakPath := lockPath + ".bak"
			require.NoError(t, os.WriteFile(recipePath, []byte(tt.recipe), 0o644))
			if tt.lockPresent {
				require.NoError(t, os.WriteFile(lockPath, []byte("old lock"), 0o644))
			}

			mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
			systemMock := mockUtil.NewMockSystemAPI(ctrl)
			enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

			core := Core{
				system:        systemMock,
				util:          mockUtilAPI,
				engineManager: enginesManagerAPIMock,
				progressInfo:  &metadata.ProgressInfo{},
			}
			core.lockCoreFn = doLockCoreTest
			core.isCancelled = atomic.Bool{}
			core.cancelMutex = sync.Mutex{}

			installCalled := false
			core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
				installCalled = true
				return nil, errors.New("install reached")
			}

			mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
			mockUtilAPI.EXPECT().FileExists(gomock.Any()).DoAndReturn(func(path string) bool {
				_, statErr := os.Stat(path)
				return statErr == nil
			}).AnyTimes()
			mockUtilAPI.EXPECT().DeriveLockFilePath(recipePath).Return(lockPath).AnyTimes()
			mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
			systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
				_, statErr := os.Stat(path)
				return os.IsNotExist(statErr)
			}).AnyTimes()
			systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()
			if tt.lockPresent && tt.wantInstall {
				systemMock.EXPECT().OSRename(lockPath, lockBakPath).DoAndReturn(os.Rename)
				systemMock.EXPECT().OSRename(lockBakPath, lockPath).DoAndReturn(os.Rename)
			}

			rescueStdout := os.Stdout
			defer func() { os.Stdout = rescueStdout }()
			r, w, err := os.Pipe()
			require.NoError(t, err)
			os.Stdout = w

			res, err := core.UpdateRecipe(Args{
				metadata.ArgFileName:   recipePath,
				metadata.ArgForce:      tt.force,
				metadata.ArgJsonOutput: tt.json,
			})
			w.Close()
			out, _ := io.ReadAll(r)

			if tt.wantInstall {
				assert.True(t, installCalled)
				assert.EqualError(t, err, "install reached")
			} else {
				assert.False(t, installCalled)
				require.Error(t, err)
				if tt.wantErrSubstr != "" {
					assert.ErrorContains(t, err, tt.wantErrSubstr)
				}
				if tt.wantResSubstr != "" {
					assert.Contains(t, res, tt.wantResSubstr)
				}
			}
			if tt.wantStdoutContains != "" {
				assert.Contains(t, string(out), tt.wantStdoutContains)
				assert.Contains(t, string(out), "release-stream is not set")
			}
			if tt.expectLockKept {
				assert.FileExists(t, lockPath)
				assert.NoFileExists(t, lockBakPath)
			} else if tt.lockPresent {
				assert.NoFileExists(t, lockPath)
			}
		})
	}
}

func TestValidateRecipeEarlyGates(t *testing.T) {
	t.Run("nil recipe", func(t *testing.T) {
		assert.ErrorContains(t, validateRecipeEarlyGates(nil, RecipeGateUpdate), "recipe is required")
		assert.ErrorContains(t, validateRecipeEarlyGates(nil, RecipeGateContent), "recipe is required")
	})
	t.Run("content: stream requires version >= 1", func(t *testing.T) {
		err := validateRecipeEarlyGates(&metadata.Recipe{
			Version:              0,
			ReleaseStreamPresent: true,
			ReleaseStream:        "2026-12",
		}, RecipeGateContent)
		assert.ErrorContains(t, err, "to support release-stream the recipe version shall be >= 1")
	})
	t.Run("content: empty stream with version >= 1", func(t *testing.T) {
		err := validateRecipeEarlyGates(&metadata.Recipe{
			Version:              1,
			ReleaseStreamPresent: true,
			ReleaseStream:        "  ",
		}, RecipeGateContent)
		assert.ErrorContains(t, err, "release-stream is empty")
	})
	t.Run("content: version 0 without stream ok", func(t *testing.T) {
		assert.NoError(t, validateRecipeEarlyGates(&metadata.Recipe{Version: 0}, RecipeGateContent))
	})
	t.Run("update: version < 1 fails", func(t *testing.T) {
		assert.ErrorContains(t, validateRecipeEarlyGates(&metadata.Recipe{Version: 0}, RecipeGateUpdate), "version >= 1")
	})
	t.Run("update: version >= 1 ok", func(t *testing.T) {
		assert.NoError(t, validateRecipeEarlyGates(&metadata.Recipe{Version: 1}, RecipeGateUpdate))
	})
	t.Run("direct lock: version >= 2 fails", func(t *testing.T) {
		err := validateRecipeEarlyGates(&metadata.Recipe{Version: 2}, RecipeGateDirectLockInstall)
		assert.ErrorContains(t, err, "direct install of lock file is not allowed")
	})
	t.Run("direct lock: version < 2 ok", func(t *testing.T) {
		assert.NoError(t, validateRecipeEarlyGates(&metadata.Recipe{Version: 0}, RecipeGateDirectLockInstall))
		assert.NoError(t, validateRecipeEarlyGates(&metadata.Recipe{Version: 1}, RecipeGateDirectLockInstall))
	})
	t.Run("unknown mode", func(t *testing.T) {
		assert.ErrorContains(t, validateRecipeEarlyGates(&metadata.Recipe{}, RecipeEarlyGateMode(99)), "unknown recipe early gate mode")
	})
}

func TestSetReleaseStreamInEngineOptions(t *testing.T) {
	t.Run("sets trimmed stream", func(t *testing.T) {
		opts := &enginesapi.EngineOptions{}
		setReleaseStreamInEngineOptions(opts, &metadata.Recipe{ReleaseStream: " 2026-12 "})
		assert.Equal(t, "2026-12", opts.Options[enginesapi.EngineOptionsReleaseStream])
	})
	t.Run("skips empty", func(t *testing.T) {
		opts := &enginesapi.EngineOptions{Options: map[string]any{"remotes": "x"}}
		setReleaseStreamInEngineOptions(opts, &metadata.Recipe{ReleaseStream: "  "})
		_, ok := opts.Options[enginesapi.EngineOptionsReleaseStream]
		assert.False(t, ok)
	})
	t.Run("nil safe", func(t *testing.T) {
		setReleaseStreamInEngineOptions(nil, &metadata.Recipe{ReleaseStream: "2026-12"})
		setReleaseStreamInEngineOptions(&enginesapi.EngineOptions{}, nil)
	})
}

func TestReadRecipeContentEmptyReleaseStream(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	core := NewCoreExt(nil, nil, nil, utilMock, nil)

	t.Run("present empty fails when version >= 1", func(t *testing.T) {
		_, err := core.ReadRecipeContent([]byte(`
version = 1
release-stream = ""

[dependency]
matter = "~"
`))
		require.Error(t, err)
		assert.ErrorContains(t, err, "release-stream is empty")
	})
	t.Run("whitespace-only fails when version >= 1", func(t *testing.T) {
		_, err := core.ReadRecipeContent([]byte(`
version = 1
release-stream = "   "

[dependency]
matter = "~"
`))
		require.Error(t, err)
		assert.ErrorContains(t, err, "release-stream is empty")
	})
	t.Run("omitted is ok", func(t *testing.T) {
		recipe, err := core.ReadRecipeContent([]byte(`
version = 1

[dependency]
matter = "~"
`))
		require.NoError(t, err)
		assert.False(t, recipe.ReleaseStreamPresent)
		assert.Empty(t, recipe.ReleaseStream)
	})
	t.Run("non-empty sets present", func(t *testing.T) {
		recipe, err := core.ReadRecipeContent([]byte(`
version = 1
release-stream = "2026-12"

[dependency]
matter = "~"
`))
		require.NoError(t, err)
		assert.True(t, recipe.ReleaseStreamPresent)
		assert.Equal(t, "2026-12", recipe.ReleaseStream)
	})
	t.Run("release-stream with version 0 fails", func(t *testing.T) {
		_, err := core.ReadRecipeContent([]byte(`
version = 0
release-stream = "2026-12"

[dependency]
matter = "~"
`))
		require.Error(t, err)
		assert.ErrorContains(t, err, "to support release-stream the recipe version shall be >= 1")
	})
	t.Run("empty release-stream with version 0 fails", func(t *testing.T) {
		_, err := core.ReadRecipeContent([]byte(`
version = 0
release-stream = ""

[dependency]
matter = "~"
`))
		require.Error(t, err)
		assert.ErrorContains(t, err, "to support release-stream the recipe version shall be >= 1")
	})
	t.Run("version 0 without release-stream is ok", func(t *testing.T) {
		recipe, err := core.ReadRecipeContent([]byte(`
version = 0

[dependency]
matter = "~"
`))
		require.NoError(t, err)
		assert.False(t, recipe.ReleaseStreamPresent)
		assert.Empty(t, recipe.ReleaseStream)
	})
}

func TestUpdateRecipeEarlyGatesAndRelstream(t *testing.T) {
	tests := []struct {
		name              string
		recipe            string
		force             bool
		wantInstall       bool
		wantErrSubstr     string
		lockPresent       bool
		expectLockKept    bool
		expectRelstream   string
		expectNoRelstream bool
	}{
		{
			name:           "version 0 fails before lock backup",
			recipe:         "version = 0\n\n[dependency]\nmatter = \"~\"\n",
			wantInstall:    false,
			wantErrSubstr:  "version >= 1",
			lockPresent:    true,
			expectLockKept: true,
		},
		{
			name:           "empty release-stream fails before lock backup",
			recipe:         "version = 1\nrelease-stream = \"\"\n\n[dependency]\nmatter = \"~\"\n",
			wantInstall:    false,
			wantErrSubstr:  "release-stream is empty",
			lockPresent:    true,
			expectLockKept: true,
		},
		{
			name:              "non-empty release-stream sets relstream on install",
			recipe:            "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n",
			wantInstall:       true,
			expectRelstream:   "2026-12",
			expectNoRelstream: false,
		},
		{
			name:              "omitted stream with force installs without relstream",
			recipe:            "version = 1\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n",
			force:             true,
			wantInstall:       true,
			expectNoRelstream: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipePath := filepath.Join(tempDir, "pkg.slt")
			lockPath := filepath.Join(tempDir, "pkg.lock")
			require.NoError(t, os.WriteFile(recipePath, []byte(tt.recipe), 0o644))
			if tt.lockPresent {
				require.NoError(t, os.WriteFile(lockPath, []byte("old lock"), 0o644))
			}

			mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
			systemMock := mockUtil.NewMockSystemAPI(ctrl)
			enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
			enginesManagerAPIMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
				Name: "conan",
			}}, nil)

			core := Core{
				system:        systemMock,
				util:          mockUtilAPI,
				engineManager: enginesManagerAPIMock,
			}
			core.lockCoreFn = doLockCoreTest
			core.isCancelled = atomic.Bool{}
			core.cancelMutex = sync.Mutex{}

			installCalled := false
			core.doInstallFn = func(params *installParams) (string, error) {
				installCalled = true
				require.NotNil(t, params.engineOptions)
				if tt.expectNoRelstream {
					_, ok := params.engineOptions.Options[enginesapi.EngineOptionsReleaseStream]
					assert.False(t, ok)
				}
				if tt.expectRelstream != "" {
					assert.Equal(t, tt.expectRelstream, params.engineOptions.Options[enginesapi.EngineOptionsReleaseStream])
				}
				return "", errors.New("stop after install handoff")
			}
			core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
				return []metadata.Package{
					{Id: "matter", Version: "1.0.0", InstallerType: metadata.ConanEngine, ConanChannel: "2026-12"},
				}, nil
			}

			mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
			mockUtilAPI.EXPECT().FileExists(gomock.Any()).DoAndReturn(func(path string) bool {
				_, statErr := os.Stat(path)
				return statErr == nil
			}).AnyTimes()
			mockUtilAPI.EXPECT().DeriveLockFilePath(recipePath).Return(lockPath).AnyTimes()
			mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("conan", nil)
			mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
			systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
				_, statErr := os.Stat(path)
				return os.IsNotExist(statErr)
			}).AnyTimes()
			systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()

			rescueStdout := os.Stdout
			defer func() { os.Stdout = rescueStdout }()
			r, w, err := os.Pipe()
			require.NoError(t, err)
			os.Stdout = w

			_, err = core.UpdateRecipe(Args{
				metadata.ArgFileName: recipePath,
				metadata.ArgForce:    tt.force,
			})
			_ = w.Close()
			_, _ = io.ReadAll(r)

			if tt.wantInstall {
				assert.True(t, installCalled)
				assert.ErrorContains(t, err, "stop after install handoff")
			} else {
				assert.False(t, installCalled)
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErrSubstr)
			}
			if tt.expectLockKept {
				assert.FileExists(t, lockPath)
			}
		})
	}
}

func TestInstallRecipeDoesNotSetRelstream(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipePath, []byte(`
version = 0

[dependency]
matter = "~"
`), 0o644))

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		Name: "conan",
	}}, nil)

	core := NewCoreExt(nil, systemMock, enginesManagerAPIMock, mockUtilAPI, nil)
	core.doInstallFn = func(params *installParams) (string, error) {
		if params.engineOptions != nil && params.engineOptions.Options != nil {
			_, ok := params.engineOptions.Options[enginesapi.EngineOptionsReleaseStream]
			assert.False(t, ok, "legacy install without release-stream must not set relstream")
		}
		return "OK", nil
	}
	core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
		return []metadata.Package{
			{Id: "matter", Version: "1.0.0", InstallerType: metadata.ConanEngine},
		}, nil
	}

	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("conan", nil)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	mockUtilAPI.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(func(p string) string {
		return filepath.Join(filepath.Dir(p), "pkg.lock")
	})
	mockUtilAPI.EXPECT().FileExists(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()

	_, err := core.installRecipe(recipePath, true, true, &enginesapi.EngineOptions{})
	require.NoError(t, err)
}

func TestInstallRecipeSetsRelstreamWhenStreamPresent(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipePath, []byte(`
version = 1
release-stream = "2026-12"

[dependency]
matter = "~"
`), 0o644))

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		Name: "conan",
	}}, nil)

	core := NewCoreExt(nil, systemMock, enginesManagerAPIMock, mockUtilAPI, nil)
	core.doInstallFn = func(params *installParams) (string, error) {
		require.NotNil(t, params.engineOptions)
		require.NotNil(t, params.engineOptions.Options)
		assert.Equal(t, "2026-12", params.engineOptions.Options[enginesapi.EngineOptionsReleaseStream])
		return "OK", nil
	}
	core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
		return []metadata.Package{
			{Id: "matter", Version: "1.0.0", InstallerType: metadata.ConanEngine},
		}, nil
	}

	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("conan", nil)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	mockUtilAPI.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(func(p string) string {
		return filepath.Join(filepath.Dir(p), "pkg.lock")
	})
	mockUtilAPI.EXPECT().FileExists(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()

	stdout := captureInstallTestStdout(t, func() {
		_, err := core.installRecipe(recipePath, true, false, &enginesapi.EngineOptions{})
		require.NoError(t, err)
	})
	assert.Contains(t, stdout, "Using release-stream: 2026-12")
}

func TestInstallRecipeSiblingLockAppliesReleaseStream(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "pkg.slt")
	lockPath := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipePath, []byte(`
version = 1
release-stream = "2026-12"

[dependency]
matter = { version = "~", installer = "conan" }
`), 0o644))
	require.NoError(t, os.WriteFile(lockPath, []byte(`
version = 2

[dependency]
matter = [{ version = "1.0.0", installer = "conan", ref = "matter/1.0.0@silabs/2026-12#abc" }]

[engine]
conan-repos = ["https://example.silabs.net/conan"]
`), 0o644))

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(engine string, _ []metadata.Package) ([]enginesapi.EngineInfo, error) {
			return []enginesapi.EngineInfo{{Name: engine}}, nil
		})

	core := NewCoreExt(nil, systemMock, enginesManagerAPIMock, mockUtilAPI, nil)
	core.doInstallFn = func(params *installParams) (string, error) {
		require.NotNil(t, params.engineOptions)
		require.NotNil(t, params.engineOptions.Options)
		assert.Equal(t, "2026-12", params.engineOptions.Options[enginesapi.EngineOptionsReleaseStream],
			"sibling lock install must set relstream when recipe stream is set")
		require.NotEmpty(t, params.streamAwareManifest,
			"sibling lock install must pass generic manifest for stream-aware channel overwrite")
		assert.Empty(t, params.manifest,
			"archive lock-manifest should be empty when lock has only Conan packages")
		foundMatter := false
		for _, pkg := range params.streamAwareManifest {
			if pkg.Id == "matter" {
				foundMatter = true
				assert.Equal(t, "2026-12", pkg.SltPropertyMap[metadata.ReleaseStreamKey])
			}
		}
		assert.True(t, foundMatter, "generic manifest must include stream-aware matter")
		return "OK", nil
	}
	core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
		return []metadata.Package{
			{
				Id:            "matter",
				Version:       "1.0.0",
				InstallerType: metadata.ConanEngine,
				SltPropertyMap: map[string]string{
					metadata.ReleaseStreamKey: "2026-12",
				},
			},
		}, nil
	}

	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().Return(lockPath)
	mockUtilAPI.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(func(p string) bool {
		_, err := os.Stat(p)
		return err == nil
	})
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()

	restoreSiblingLockTempDepsFunctions(t)
	depsFilePath := filepath.Join(slttestlib.TempDir(t), "deps.json")
	engineDataWriteDepsFileFunc = func(deps []engine_data.ConanDeps, _ ...string) (string, error) {
		require.NoError(t, os.WriteFile(depsFilePath, []byte("[]"), 0o644))
		return depsFilePath, nil
	}

	stdout := captureInstallTestStdout(t, func() {
		_, err := core.installRecipe(recipePath, true, false, &enginesapi.EngineOptions{})
		require.NoError(t, err)
	})
	assert.Contains(t, stdout, "Using release-stream: 2026-12")
	assert.Contains(t, stdout, "Using lock file:")
	assert.NotContains(t, stdout, "Ignoring release-stream")
}

func TestEmitReleaseStreamInstallInfo(t *testing.T) {
	recipe := &metadata.Recipe{ReleaseStream: "2026-12"}
	t.Run("using", func(t *testing.T) {
		core := &Core{progressInfo: &metadata.ProgressInfo{}}
		out := captureInstallTestStdout(t, func() {
			core.emitReleaseStreamInstallInfo(true, recipe)
		})
		assert.Equal(t, "Using release-stream: 2026-12\n", out)
	})
	t.Run("ignoring", func(t *testing.T) {
		core := &Core{progressInfo: &metadata.ProgressInfo{}}
		out := captureInstallTestStdout(t, func() {
			core.emitReleaseStreamInstallInfo(false, recipe)
		})
		assert.Contains(t, out, `Ignoring release-stream "2026-12"`)
	})
	t.Run("progress consumer receives message", func(t *testing.T) {
		var labels []string
		core := &Core{progressInfo: &metadata.ProgressInfo{
			ProgressConsumer: func(r metadata.ProgressReport) {
				labels = append(labels, r.Label)
			},
		}}
		out := captureInstallTestStdout(t, func() {
			core.emitReleaseStreamInstallInfo(true, recipe)
		})
		assert.Empty(t, out)
		assert.Equal(t, []string{"Using release-stream: 2026-12"}, labels)
	})
	t.Run("no stream silent", func(t *testing.T) {
		core := &Core{progressInfo: &metadata.ProgressInfo{}}
		out := captureInstallTestStdout(t, func() {
			core.emitReleaseStreamInstallInfo(true, &metadata.Recipe{})
		})
		assert.Empty(t, out)
	})
}

func TestUpdateRecipeRemovesLockBackupOnInstallSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	recipePath := filepath.Join(tempDir, "pkg.slt")
	lockPath := filepath.Join(tempDir, "pkg.lock")
	lockBakPath := lockPath + ".bak"
	require.NoError(t, os.WriteFile(recipePath, []byte("version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nmatter = { version = \"~\", installer = \"conan\" }\n"), 0o644))
	require.NoError(t, os.WriteFile(lockPath, []byte("old lock"), 0o644))

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		Name: "conan",
	}}, nil)

	core := Core{
		system:        systemMock,
		util:          mockUtilAPI,
		engineManager: enginesManagerAPIMock,
		progressInfo:  &metadata.ProgressInfo{},
	}
	core.lockCoreFn = doLockCoreTest
	core.isCancelled = atomic.Bool{}
	core.cancelMutex = sync.Mutex{}
	core.doInstallFn = func(params *installParams) (string, error) {
		assert.NoFileExists(t, lockPath)
		assert.FileExists(t, lockBakPath)
		return "installed", nil
	}
	core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
		return []metadata.Package{
			{Id: "matter", Version: "1.0.0", InstallerType: metadata.ConanEngine, ConanChannel: "2026-12"},
		}, nil
	}

	mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
	mockUtilAPI.EXPECT().FileExists(gomock.Any()).DoAndReturn(func(path string) bool {
		_, statErr := os.Stat(path)
		return statErr == nil
	}).AnyTimes()
	mockUtilAPI.EXPECT().DeriveLockFilePath(recipePath).Return(lockPath).AnyTimes()
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("conan", nil)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
		_, statErr := os.Stat(path)
		return os.IsNotExist(statErr)
	}).AnyTimes()
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()
	systemMock.EXPECT().OSRename(lockPath, lockBakPath).DoAndReturn(os.Rename)
	systemMock.EXPECT().OSRemove(lockBakPath).DoAndReturn(os.Remove)

	res, err := core.UpdateRecipe(Args{metadata.ArgFileName: recipePath})
	assert.Equal(t, "installed", res)
	assert.NoError(t, err)
	assert.NoFileExists(t, lockBakPath)
	assert.NoFileExists(t, lockPath) // install stub did not write a new lock
}
