/*******************************************************************************
 * @file
 * @brief Tests synchronization of registered tools with installed packages.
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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/assets"
	"slt/slt_libs/util"

	mock_assets "slt/slt_libs/mocks/assets"
	mock_util "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
)

func TestSyncTools(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	assetsMock = mock_assets.NewMockAssetsAPI(ctrl)

	core := Core{
		assets:        assetsMock,
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
	}
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	sltDir := filepath.Join(wd, "../../slt_libs/mocks/data/manifest")
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(sltDir)

	toolsFile := filepath.Join(filepath.Dir(sltDir), "tools.json")
	toolsFileRestore := filepath.Join(filepath.Dir(sltDir), "tools.json.restore")
	toolsFileCopy := filepath.Join(filepath.Dir(sltDir), "toolsCopy.json")

	data, err := os.ReadFile(toolsFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	f, err := os.Create(toolsFileCopy)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	defer f.Close()
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(toolsFile).AnyTimes().Return(data, nil)
	systemMock.EXPECT().OSCreate(toolsFileCopy).AnyTimes().Return(f, nil)

	os.Remove(toolsFileRestore)
	restoreToolsFile(toolsFile, toolsFileRestore)
	defer os.Remove(toolsFileRestore)
	defer restoreToolsFile(toolsFileRestore, toolsFile)

	_, err = core.SyncTools([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "gecko-sdk",
				Version: "2024.12.0",
			},
			Path: "path-gecko-sdk-new",
		},
		{
			Package: metadata.Package{
				Id:      "test-commander",
				Version: "1.16.10",
			},
			Path: "path-commander",
		},
		{
			Package: metadata.Package{
				Id:      "toolchain",
				Version: "2.16.10",
			},
			Path:      "path-toolchain",
			Overwrite: true,
		},
	}, []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-commander",
				Version: "1.16.10",
			},
			Path: "path-commander",
		},
	})
	assert.Nil(t, err)
	_, err = os.Stat(toolsFileCopy)
	assert.True(t, os.IsNotExist(err), "toolsCopy.json shall not be present")
	_, err = os.Stat(toolsFile)
	assert.False(t, os.IsNotExist(err), "tools.json shall be present")

	data, err = os.ReadFile(toolsFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	toolsPackages := make(map[string][]metadata.ToolsPackage)
	if err := json.Unmarshal(data, &toolsPackages); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	toolsPkg, exists := toolsPackages["gecko-sdk"]
	assert.True(t, exists, "gecko-sdk shall exist in tools.json")
	assert.True(t, len(toolsPkg) == 3)
	assert.Equal(t, "2024.6.0-2", toolsPkg[1].Version)
	assert.Equal(t, "2024.12.0", toolsPkg[2].Version)
	assert.Equal(t, "path-gecko-sdk-2", toolsPkg[1].Path)
	assert.Equal(t, "path-gecko-sdk-new", toolsPkg[2].Path)

	toolsPkg, exists = toolsPackages["test-commander"]
	assert.False(t, exists, "test-commander shall not exist in tools.json")
}

func restoreToolsFile(source string, dest string) {
	data, err := os.ReadFile(source)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	if err = os.WriteFile(dest, data, 0775); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
}

func TestSyncToolsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)

	core := Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
	}

	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return("I'm wrong dir")
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(nil, errors.New("OSReadFile failure"))

	_, err := core.SyncTools(nil, nil)
	assert.EqualError(t, err, "OSReadFile failure")
}

func TestSyncToolsErrorOSCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)

	core := Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
	}

	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return("path-gecko-sdk")
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, errors.New("OS Create error"))
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	_, err := core.SyncTools([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "gecko-sdk",
				Version: "2024.6.0-0.dev-2",
			},
			Path: "path-gecko-sdk",
		},
		{
			Package: metadata.Package{
				Id:      "test-commander",
				Version: "1.16.10",
			},
			Path:      "path-commander",
			Overwrite: true,
		},
	}, []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-commander",
				Version: "1.16.10",
			},
			Path: "path-commander",
		},
	})
	assert.True(t, strings.HasSuffix(err.Error(), "OS Create error"))
}

func TestSyncToolsErrorFileWrite(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)

	core := Core{
		assets:        assets.NewAssetsAPI(),
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockUtilAPI,
	}

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	sltDir := filepath.Join(wd, "../../slt_libs/mocks/data/manifest")
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(sltDir)

	tmpPath := filepath.Join(slttestlib.TempDir(t), "temp.txt")
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		panic(err)
	}
	tmpFile.Close()
	os.Remove(tmpPath)

	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(tmpFile, nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	_, err = core.SyncTools([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "gecko-sdk",
				Version: "2024.6.0-0.dev-2",
			},
			Path: "path-gecko-sdk",
		},
		{
			Package: metadata.Package{
				Id:      "test-commander",
				Version: "1.16.10",
			},
			Path:      "path-commander",
			Overwrite: true,
		},
	}, []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-commander",
				Version: "1.16.10",
			},
			Path: "path-commander",
		},
	})
	assert.True(t, strings.Contains(err.Error(), "FileWrite error"), err)
}

func TestSyncVariousErrors(t *testing.T) {
	assert.True(t, toBeDeleted(0, []metadata.ToolsPackage{{Version: "wrong version"}}, map[string]*semver.Version{}))

	ver, err := getSemVer("wrong version", map[string]*semver.Version{})
	assert.Nil(t, ver)
	assert.NotNil(t, err)
}

func TestIsOverwriteRequired(t *testing.T) {
	core := Core{
		util: util.NewUtilAPI(),
	}
	assert.True(t, core.isOverwriteRequired([]metadata.ToolsPackage{}, metadata.LocalPackage{}))
}

func TestToBeDeleted(t *testing.T) {
	assert.True(t, toBeDeleted(0, []metadata.ToolsPackage{
		{Version: "1.2.3", Path: "test/path/one"},
		{Version: "2.2.3", Path: "test/path/one"},
	},
		map[string]*semver.Version{}))
}

func TestPathEqualFold(t *testing.T) {
	core := NewCoreExt(nil, nil, nil, util.NewUtilAPI(), nil)
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	wdUnc := "\\\\?\\" + wd

	assert.True(t, core.pathEqualFold(wd, wdUnc))
}

func TestSyncToolsErrorUnmarshal(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	globalSltDir := filepath.Join("some", "path")
	activeSltDir := filepath.Join("other", "installation", "slt")
	expectedToolsFilename := filepath.Join(filepath.Dir(globalSltDir), "tools.json")
	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	assetsMock = mock_assets.NewMockAssetsAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(globalSltDir)
	mockUtilAPI.EXPECT().SltDir().Times(0).Return(activeSltDir)
	systemMock.EXPECT().OSIsNotExist(expectedToolsFilename).Times(1).Return(false)
	systemMock.EXPECT().OSReadFile(expectedToolsFilename).Times(1).Return([]byte("wrong json"), nil)
	systemMock.EXPECT().OSRemove(expectedToolsFilename).Times(1).Return(errors.New("OSRemove error"))

	core := Core{
		system: systemMock,
		util:   mockUtilAPI,
	}
	_, err := core.SyncTools([]metadata.LocalPackage{}, []metadata.LocalPackage{})
	assert.NotNil(t, err)
	assert.True(t, strings.Contains(err.Error(), "OSRemove error"))
}

func TestSyncTools_SltCliPackageHandling(t *testing.T) {
	// Save original function and restore after test
	originalIsTestEnvironmentFunc := isTestEnvironmentFunc
	defer func() {
		isTestEnvironmentFunc = originalIsTestEnvironmentFunc
	}()

	// Override to return false so we enter the slt-cli handling code block
	isTestEnvironmentFunc = func(exe string) bool {
		return false
	}

	t.Run("No existing slt-cli package - adds new entry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
		systemMock = mock_util.NewMockSystemAPI(ctrl)

		// Create temp directory for test
		tempDir := slttestlib.TempDir(t)
		sltDir := filepath.Join(tempDir, "slt")
		os.MkdirAll(sltDir, os.ModePerm)

		toolsFile := filepath.Join(tempDir, "tools.json")
		toolsFileCopy := filepath.Join(tempDir, "toolsCopy.json")

		// Empty tools.json (no slt-cli entry)
		emptyTools := metadata.ToolsPackagesMap{}
		emptyToolsData, _ := json.Marshal(emptyTools)
		os.WriteFile(toolsFile, emptyToolsData, 0644)

		mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(sltDir)
		mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
		// Use gomock.Any() to handle all OSIsNotExist calls (tools.json, lock file, and package paths during cleanup)
		systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
		systemMock.EXPECT().OSReadFile(toolsFile).AnyTimes().Return(emptyToolsData, nil)

		// Create file at the actual toolsFileCopy path so os.Rename works (sync_tools.go uses os.Rename directly)
		copyFile, _ := os.Create(toolsFileCopy)
		defer copyFile.Close()
		systemMock.EXPECT().OSCreate(toolsFileCopy).AnyTimes().Return(copyFile, nil)

		core := Core{
			system:     systemMock,
			util:       mockUtilAPI,
			sltVersion: "1.0.0",
		}

		result, err := core.SyncTools(nil, nil)

		assert.Nil(t, err)
		// Verify slt-cli was added
		sltCliPkgs, ok := result[metadata.SltСliId]
		assert.True(t, ok, "slt-cli package should be added")
		assert.Equal(t, 1, len(sltCliPkgs), "should have exactly one slt-cli entry")
		assert.Equal(t, "1.0.0", sltCliPkgs[0].Version)
		assert.Equal(t, metadata.PackageTypeSystem, sltCliPkgs[0].Type)
	})

	t.Run("Existing slt-cli with multiple entries - replaces with single entry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
		systemMock = mock_util.NewMockSystemAPI(ctrl)

		// Create temp directory for test
		tempDir := slttestlib.TempDir(t)
		sltDir := filepath.Join(tempDir, "slt")
		os.MkdirAll(sltDir, os.ModePerm)

		toolsFile := filepath.Join(tempDir, "tools.json")
		toolsFileCopy := filepath.Join(tempDir, "toolsCopy.json")

		// tools.json with multiple slt-cli entries
		toolsWithMultiple := metadata.ToolsPackagesMap{
			metadata.SltСliId: []metadata.ToolsPackage{
				{Version: "0.9.0", Path: "/old/path1", Type: metadata.PackageTypeSystem},
				{Version: "0.8.0", Path: "/old/path2", Type: metadata.PackageTypeSystem},
			},
		}
		toolsData, _ := json.Marshal(toolsWithMultiple)
		os.WriteFile(toolsFile, toolsData, 0644)

		mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(sltDir)
		mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
		// Use gomock.Any() to handle all OSIsNotExist calls (tools.json, lock file, and package paths during cleanup)
		systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
		systemMock.EXPECT().OSReadFile(toolsFile).AnyTimes().Return(toolsData, nil)

		// Create file at the actual toolsFileCopy path so os.Rename works (sync_tools.go uses os.Rename directly)
		copyFile, _ := os.Create(toolsFileCopy)
		defer copyFile.Close()
		systemMock.EXPECT().OSCreate(toolsFileCopy).AnyTimes().Return(copyFile, nil)

		core := Core{
			system:     systemMock,
			util:       mockUtilAPI,
			sltVersion: "1.0.0",
		}

		result, err := core.SyncTools(nil, nil)

		assert.Nil(t, err)
		// Verify slt-cli was replaced with single entry
		sltCliPkgs, ok := result[metadata.SltСliId]
		assert.True(t, ok, "slt-cli package should exist")
		assert.Equal(t, 1, len(sltCliPkgs), "should have exactly one slt-cli entry after cleanup")
		assert.Equal(t, "1.0.0", sltCliPkgs[0].Version)
		assert.Equal(t, metadata.PackageTypeSystem, sltCliPkgs[0].Type)
	})

	t.Run("Existing slt-cli with different single entry - updates entry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
		systemMock = mock_util.NewMockSystemAPI(ctrl)

		// Create temp directory for test
		tempDir := slttestlib.TempDir(t)
		sltDir := filepath.Join(tempDir, "slt")
		os.MkdirAll(sltDir, os.ModePerm)

		toolsFile := filepath.Join(tempDir, "tools.json")
		toolsFileCopy := filepath.Join(tempDir, "toolsCopy.json")

		// tools.json with single different slt-cli entry
		toolsWithSingle := metadata.ToolsPackagesMap{
			metadata.SltСliId: []metadata.ToolsPackage{
				{Version: "0.9.0", Path: "/old/path", Type: metadata.PackageTypeSystem},
			},
		}
		toolsData, _ := json.Marshal(toolsWithSingle)
		os.WriteFile(toolsFile, toolsData, 0644)

		mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(sltDir)
		mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
		// Use gomock.Any() to handle all OSIsNotExist calls (tools.json, lock file, and package paths during cleanup)
		systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
		systemMock.EXPECT().OSReadFile(toolsFile).AnyTimes().Return(toolsData, nil)

		// Create file at the actual toolsFileCopy path so os.Rename works (sync_tools.go uses os.Rename directly)
		copyFile, _ := os.Create(toolsFileCopy)
		defer copyFile.Close()
		systemMock.EXPECT().OSCreate(toolsFileCopy).AnyTimes().Return(copyFile, nil)

		core := Core{
			system:     systemMock,
			util:       mockUtilAPI,
			sltVersion: "1.0.0",
		}

		result, err := core.SyncTools(nil, nil)

		assert.Nil(t, err)
		// Verify slt-cli was updated
		sltCliPkgs, ok := result[metadata.SltСliId]
		assert.True(t, ok, "slt-cli package should exist")
		assert.Equal(t, 1, len(sltCliPkgs), "should have exactly one slt-cli entry")
		assert.Equal(t, "1.0.0", sltCliPkgs[0].Version)
		assert.Equal(t, metadata.PackageTypeSystem, sltCliPkgs[0].Type)
	})
}
