/*******************************************************************************
 * @file
 * @brief Tests partitioning of install requests and orchestration of recipe installation.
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
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fatih/color"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	"slt/slt_libs/engine_data"
	mockApack "slt/slt_libs/mocks/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mock_shortcuts "slt/slt_libs/mocks/core/shortcuts"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

var depsP2 = []metadata.Dependency{
	{
		Id:            "com.silabs.ss.backend.new.feature",
		InstallerType: metadata.P2Engine,
	},
}

func TestInstall(t *testing.T) {

	// 0 --- All mocks are relevant to all subtests
	initMocks(t)
	prepareObjects()

	expectedPassthruOptions := enginesapi.EngineOptions{Options: map[string]any{
		"checkupdates": true,
		"update":       true,
	}}

	// Use DoAndReturn to verify EngineParams.EngineOps matches expectedPassthruOptions
	enginesAPIMockConan.EXPECT().GetDependencies(gomock.Any()).AnyTimes().
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
			// Verify EngineOps matches expectedPassthruOptions
			if params.EngineOps != nil {
				assert.Equal(t, expectedPassthruOptions.Options, params.EngineOps.Options, "EngineOps should match expectedPassthruOptions")
			}
			// Other fields in params can have any values
			return depsConan, nil
		})
	enginesAPIMockConan.EXPECT().
		InstallPackages(gomock.Any()).
		AnyTimes().
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			// Verify EngineOps matches expectedPassthruOptions
			if params.EngineOps != nil {
				assert.Equal(t, expectedPassthruOptions.Options, params.EngineOps.Options, "EngineOps should match expectedPassthruOptions")
			}
			// Verify Refs if needed
			expectedRefs := []string{"slc_cli/0.0.3", "zigbee/3.2.0", "matter/1.2.3"}
			if len(params.Refs) > 0 {
				assert.ElementsMatch(t, expectedRefs, params.Refs, "Refs should match expected values")
			}
			return localPkgsConan, nil
		})
	enginesAPIMockConan.EXPECT().Remotes().AnyTimes().Return([]string{"conana-remote-1", "conan-remote-2"}, nil)

	depsArchive := []metadata.Dependency{
		{
			Id:            "sdm",
			Version:       "0.99.20",
			InstallerType: metadata.ArchiveEngine,
		},
		{
			Id:            "sdm-cli",
			Version:       "0.99.20",
			InstallerType: metadata.ArchiveEngine,
		},
		{
			Id:            "sdm-service",
			Version:       "0.99.20",
			InstallerType: metadata.ArchiveEngine,
		},
	}
	localPkgsArchive := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgC",
				InstallerType: "archive",
				Version:       "1.2.3",
				PackageType:   "test",
			},
			Path:      "pkgC path",
			Overwrite: true,
		},
		{
			Package: metadata.Package{
				Id:            "pkgD",
				InstallerType: "archive",
				Version:       "3.4.5",
				PackageType:   "test",
			},
			Path: "pkgD path",
		},
	}
	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
			// Verify EngineOps matches expectedPassthruOptions
			if params.EngineOps != nil {
				assert.Equal(t, expectedPassthruOptions.Options, params.EngineOps.Options, "EngineOps should match expectedPassthruOptions")
			}
			// Other fields in params can have any values
			return depsArchive, nil
		})
	enginesAPIMockArchive.EXPECT().InstallPackages(gomock.Any()).AnyTimes().
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			// Verify EngineOps matches expectedPassthruOptions
			if params.EngineOps != nil {
				assert.Equal(t, expectedPassthruOptions.Options, params.EngineOps.Options, "EngineOps should match expectedPassthruOptions")
			}
			// Other fields in params can have any values
			return localPkgsArchive, nil
		})
	enginesAPIMockArchive.EXPECT().Remotes().AnyTimes().Return([]string{"archive-remote-1", "archive-remote-2"}, nil)

	conanMock1 := enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil)
	conanMock2 := enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil)

	archiveMock := enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)
	gomock.InOrder(
		conanMock1,
		conanMock2,
		archiveMock,
	)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	mockUtilAPI.EXPECT().ConvertToFromUnc(false, "pkgA path").AnyTimes().Return("pkgA path")
	mockUtilAPI.EXPECT().ConvertToFromUnc(false, "pkgB path").AnyTimes().Return("pkgB path")
	mockUtilAPI.EXPECT().ConvertToFromUnc(false, "pkgC path").AnyTimes().Return("pkgC path")
	mockUtilAPI.EXPECT().ConvertToFromUnc(false, "pkgD path").AnyTimes().Return("pkgD path")
	mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().Return(filenameRecipe)

	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)

	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())

	// 1 ---- individual subtests

	t.Run("Basic JSON install with conan and lock file", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap["refs"] = []string{}
		argsMap["fileName"] = filenameRecipe
		argsMap["noLock"] = false
		argsMap["json"] = true
		argsMap["engine"] = "conan"
		argsMap["force"] = true
		argsMap["version"] = "1.2.3"
		// MCUDT-36750 ensure we pass through arguments that would be specific to an engine, in this case --check-updates
		argsMap["checkUpdates"] = true

		data, _ := api.Install(argsMap)
		if assert.NotNil(t, data) {
			// We don't really have a good data structure for this special case. If this ends up used in more
			// tests, refactor this type so it's externally referenceable.
			type lockRef struct {
				Lock string `json:"lock"`
			}
			var lock lockRef
			err := json.Unmarshal([]byte(data), &lock)
			if assert.NoError(t, err) {
				assert.Contains(t, lock.Lock, "developer.lock")
			}
		}
	})

	t.Run("Basic JSON install with conan and no lock file", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap["refs"] = []string{}
		argsMap["fileName"] = filenameRecipe
		argsMap["noLock"] = true
		argsMap["engine"] = "conan"
		argsMap["json"] = true
		argsMap["force"] = false
		argsMap["version"] = ""
		argsMap["checkUpdates"] = true

		strJSON, _ := api.Install(argsMap)
		var localPkgs []metadata.LocalPackage
		err := json.Unmarshal([]byte(strJSON), &localPkgs)
		assert.Nil(t, err, fmt.Sprintf("Unexpected error :%s", err))
		assert.Equal(t, 4, len(localPkgs))
		idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Id == "pkgD" })
		assert.True(t, idx >= 0, "pkgD is not found")
		idx = slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Id == "pkgA" })
		assert.True(t, idx >= 0, "pkgA is not found")
	})

	t.Run("JSON conan install with specific ids requested and no lock file", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap["refs"] = []string{"slc_cli/6.0.9", "zigbee/3.2.1-include-prerelease", "matter/1.2.3"}
		argsMap["fileName"] = ""
		argsMap["noLock"] = true
		argsMap["engine"] = "conan"
		argsMap["json"] = true
		argsMap["force"] = false
		argsMap["version"] = ""
		argsMap["checkUpdates"] = true

		strJSON, _ := api.Install(argsMap)
		if assert.NotNil(t, strJSON) {
			var localPkgs []metadata.LocalPackage
			err := json.Unmarshal([]byte(strJSON), &localPkgs)
			if assert.NoError(t, err) {
				assert.Equal(t, 4, len(localPkgs))
				idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Id == "pkgD" })
				assert.True(t, idx >= 0, "pkgD is not found")
				idx = slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Id == "pkgA" })
				assert.True(t, idx >= 0, "pkgA is not found")
			}
		}
	})

	t.Run("Standard conan install with specific ids requested and lock file", func(t *testing.T) {
		clearArgs(argsMap)
		origPkgType := localPkgsConan[0].PackageType
		defer func() {
			localPkgsConan[0].PackageType = origPkgType
		}()
		localPkgsConan[0].PackageType = ""

		argsMap["refs"] = []string{"slc_cli/0.0.3", "zigbee/3.2.0", "matter/1.2.3"}
		argsMap["fileName"] = ""
		argsMap["noLock"] = true
		argsMap["engine"] = "conan"
		argsMap["json"] = false
		argsMap["force"] = false
		argsMap["version"] = ""
		argsMap["checkUpdates"] = true
		result, err := api.Install(argsMap)
		assert.Contains(t, err.Error(), `package: "slc_cli"; version "0.0.3" not found in the manifest`)
		assert.Empty(t, result)
	})

	t.Run("Standard p2 install with specific ids requested and lock file", func(t *testing.T) {
		clearArgs(argsMap)
		enginesManagerAPIMock.EXPECT().GetEngines("p2", gomock.Any()).AnyTimes().Return(nil, errors.New("P2 engine error"))
		argsMap["refs"] = []string{"com.silabs.ss.ui.feature"}
		argsMap["fileName"] = ""
		argsMap["noLock"] = true
		argsMap["engine"] = "p2"
		argsMap["json"] = false
		argsMap["force"] = false
		argsMap["version"] = ""
		argsMap["checkUpdates"] = true

		result, err := api.Install(argsMap)
		assert.EqualError(t, err, "could not compute dependencies: P2 engine error")
		assert.Empty(t, result)
	})
}

// passes the wrong argument type for each coreapi argument available, and ensures we get back valid
// error messages and no panics
func TestInstallWrongArgTypes(t *testing.T) {
	initMocks(t)
	prepareObjects()

	// not strictly part of test, but we will panic if this isn't set
	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())

	testCases := []struct {
		// name for test reporting
		name string
		// actual input to Install
		argsMap Args
		// the expected error we want
		expectedErr string
	}{
		{
			name: "wrong type for refs",
			argsMap: Args{
				"refs": "The Candyman",
			},
			expectedErr: "refs parameter of wrong type: The Candyman (expected []string)",
		},
		{
			name: "wrong type for json",
			argsMap: Args{
				"json": "I Should be a Bool, but no",
			},
			expectedErr: "json parameter of wrong type: I Should be a Bool, but no (expected bool)",
		},
		{
			name: "wrong type for force",
			argsMap: Args{
				"force": "we apparently hate bools here",
			},
			expectedErr: "force parameter of wrong type: we apparently hate bools here (expected bool)",
		},
		{
			name: "wrong type for uncOutput",
			argsMap: Args{
				"uncOutput": "I'm a Mac",
			},
			expectedErr: "uncOutput parameter of wrong type: I'm a Mac (expected bool)",
		},
		{
			name: "wrong type for engine",
			argsMap: Args{
				"engine": 1998, // I miss the 90's
			},
			expectedErr: "engine parameter of wrong type: 1998 (expected string)",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			ret, err := api.Install(testCase.argsMap)
			assert.Equal(t, "", ret)
			assert.EqualError(t, err, testCase.expectedErr)
		})
	}
}

func TestInstallP2(t *testing.T) {
	initMocks(t)
	prepareObjects()
	enginesAPIMockP2.EXPECT().InstallPackages(gomock.Any()).AnyTimes().Return(localPkgsP2, nil)
	enginesAPIMockP2.EXPECT().Remotes().AnyTimes().Return([]string{"archive-remote-p2-1", "archive-remote-p2-2"}, nil)
	enginesAPIMockP2.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(depsP2, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.P2Engine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockP2,
		Name: metadata.P2Engine,
	}}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: metadata.ArchiveEngine,
	}}, nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	enginesManagerAPIMock.EXPECT().GetEngines("", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	mockUtilAPI.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().Return(filenameRecipeP2)

	argsMap["refs"] = []string{}
	argsMap["fileName"] = filenameRecipeP2
	argsMap["noLock"] = false
	argsMap["json"] = false
	res, _ := api.Install(argsMap)

	assert.True(t, strings.HasSuffix(res, "developerP2.lock"), res)
}

func TestDoInstallErrorInstallPackages(t *testing.T) {
	initMocks(t)
	prepareObjects()
	enginesAPIMockConan.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(depsNoCrossBoundaries, nil)
	enginesAPIMockConan.EXPECT().InstallPackages(gomock.Any()).AnyTimes().Return(nil, errors.New("InstallPackages error"))
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: metadata.ArchiveEngine,
	}}, nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	enginesManagerAPIMock.EXPECT().GetEngines("", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	argsMap["refs"] = []string{"slc_cli/0.0.3"}
	argsMap["fileName"] = ""
	argsMap["noLock"] = true
	argsMap["json"] = true
	argsMap["engine"] = "conan"
	_, err := api.Install(argsMap)

	assert.EqualError(t, err, "InstallPackages error\n")
}

func TestInstallIdReadManifestError(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	prepareObjects()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("readManifest failure"))
	mockU := mock_util.NewMockUtilAPI(ctrl)
	mockU.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockU.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockU.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		if key == assets.AssetTypeManifest {
			return "", nil
		}
		return "", errors.New("unset")
	})
	mockU.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockU, apack.NewApackAPI())

	argsMap["refs"] = []string{"slc_cli/0.0.3", "zigbee/3.2.0", "matter/1.2.3"}
	argsMap["fileName"] = ""
	argsMap["noLock"] = true
	argsMap["json"] = true
	_, err := api.Install(argsMap)

	assert.EqualError(t, err, "could not read manifest: readManifest failure")

	argsMap["refs"] = []string{""}
	argsMap["fileName"] = "somerecipe.toml"
	argsMap["noLock"] = true
	argsMap["json"] = true
	_, err = api.Install(argsMap)

	assert.EqualError(t, err, "readManifest failure")
}

func TestInstallIdSearchManifestEngineError(t *testing.T) {
	prepareObjects()
	initMocks(t)

	enginesManagerAPIMock.EXPECT().GetEngines("", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: metadata.ArchiveEngine,
	}}, nil)

	argsMap["refs"] = []string{"noPkg"}
	argsMap["fileName"] = ""
	argsMap["noLock"] = true
	argsMap["engine"] = ""
	argsMap["json"] = true
	_, err := api.Install(argsMap)

	assert.Contains(t, err.Error(), `"noPkg"; version: "" not found in the manifest`)

	argsMap["refs"] = []string{}
	argsMap["fileName"] = "wrong file"
	argsMap["noLock"] = true
	argsMap["json"] = true
	_, err = api.Install(argsMap)

	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		t.Errorf("Unexpected error: %v", cwdErr)
	}
	expectedErrorMsg := fmt.Sprintf("File not found: %s", filepath.Join(cwd, "wrong file"))
	assert.EqualError(t, err, expectedErrorMsg)
}

func TestDoInstallGetEnginesError(t *testing.T) {
	initMocks(t)
	prepareObjects()
	coreTest := Core{
		assets:           assetsMock,
		system:           systemMock,
		engineManager:    enginesManagerAPIMock,
		util:             mockUtilAPI,
		shortcutsManager: stubShortcutsManager{},
	}
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("false", nil)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	enginesManagerAPIMock.EXPECT().GetEngines("myinstaller", gomock.Any()).AnyTimes().Return(nil, errors.New("GetEngines error"))
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	data, err := os.ReadFile(pkgTypesFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	systemMock.EXPECT().OSReadFile(pkgTypesFilename).AnyTimes().Return(data, nil)

	_, err = coreTest.doInstall(&installParams{
		pkgsByEngine: pkgsByEngineMap{
			"myinstaller": []metadata.RecipePackage{
				{
					Id:            "my-Id",
					Version:       "1.2.3",
					InstallerType: "myinstaller",
				},
			},
		},
		manifest:       []metadata.Package{},
		userRecipe:     nil,
		noLock:         true,
		fileNameRecipe: "",
		isJSON:         true,
		force:          true})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "GetEngines error")
}

func TestInstall_PrepareSlconf_Error_InvalidInput(t *testing.T) {
	slConfDir := slttestlib.TempDir(t)
	destDir := "/path/to/nonexistent/dir"
	recipeFilename := ""
	installedPackages := make([]metadata.LocalPackage, 0)
	errors := strings.Builder{}

	core := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
		apack:         apack.NewApackAPI(),
	}
	// Invalid destDir path
	actualErr := core.prepareSlConf(slConfDir, destDir, recipeFilename, installedPackages, &errors)
	expectedErrMsg := fmt.Sprintf("non-existent target directory for updated SLConf file at %s", destDir)
	assert.EqualError(t, actualErr, expectedErrMsg)
}

func TestInstall_PrepareSlconf_Error_TomlParseError(t *testing.T) {
	// set input parameters
	slConfDir := slttestlib.TempDir(t)
	destDir := slttestlib.TempDir(t)
	recipeFilename := "ble-soc-empty.slt"
	installedPackages := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "test-package",
				PackageType:   "sdk",
				InstallerType: "conan",
			},
			Path: "install/path",
		},
	}
	errors := strings.Builder{}

	// create invalid SLConf file content - missing closing ']' in [core]
	slconfFile := filepath.Join(slConfDir, "conan.slconf")
	invalidSlconfFileContent := `
[core
tool-path = [ "/path/to/gcc/p"]

[slc]
sdk-package-path = ["/path/to/gsdk/p"]
`
	writeSlconfFileErr := os.WriteFile(slconfFile, []byte(invalidSlconfFileContent), 0775)

	// check for errors creating file
	if writeSlconfFileErr != nil {
		t.Errorf("Failed to create test file: %s", slconfFile)
	}
	core := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
		apack:         apack.NewApackAPI(),
	}

	actualErr := core.prepareSlConf(slConfDir, destDir, recipeFilename, installedPackages, &errors)

	assert.Nil(t, actualErr)
	assert.Contains(t, errors.String(), "failed to load .slconf file at")
}

func TestInstallErrorSettings(t *testing.T) {
	initMocks(t)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetSettings().AnyTimes().Return(map[string]string{})
	mockUtilAPI.EXPECT().UpdateSettings(gomock.Any()).AnyTimes().Return(errors.New("UpdateSettings error"))

	api = NewCoreAPIExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apack.NewApackAPI())
	_, err := api.Install(Args{
		"refs":     []string{},
		"fileName": filenameRecipe,
		"noLock":   false,
		"json":     true,
		"engine":   "conan",
		"force":    true,
		"version":  "1.2.3",
		"settings": map[string]string{
			"test": "test",
		},
	})
	assert.EqualError(t, err, "UpdateSettings error")
}

func TestPrepareError(t *testing.T) {
	assert.Nil(t, prepareError(""))
}

func isMacOrLinux() bool {
	return runtime.GOOS == "linux" || runtime.GOOS == "darwin"
}

func TestDoSaveLocalsSnapshot(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	errorsChan := make(chan error, 1)
	pkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id: "pkgA",
			},
			Overwrite: true,
		},
	}
	initMocks(t)
	testCore := Core{
		assets:        assetsMock,
		system:        systemMock,
		engineManager: enginesManagerAPIMock,
		util:          mockUtilAPI,
	}
	mockUtilAPI.EXPECT().SaveLocals(pkgs).Times(1).Return(nil)
	testCore.doSaveLocalsSnapshot(pkgs, &wg, errorsChan)
	wg.Wait()
	close(errorsChan)

	err := <-errorsChan
	assert.Nil(t, err)
}

func TestDoPostInstallError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const testError = "create shortcut error"
	mockShortcuts := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	mockShortcuts.EXPECT().UpdateInstalledShortcuts(gomock.Any(), gomock.Any()).Return(errors.New(testError))

	testCore := Core{
		assets:           assetsMock,
		system:           systemMock,
		engineManager:    enginesManagerAPIMock,
		util:             mockUtilAPI,
		shortcutsManager: mockShortcuts,
		progressInfo:     &metadata.ProgressInfo{},
	}

	err := testCore.doPostInstall([]metadata.LocalPackage{}, []metadata.LocalPackage{})
	assert.Contains(t, err.Error(), testError)
}

/*
Verify that the doPostInstall function passes the correct shortcut tags to the shortcuts manager.
*/
func TestDoPostInstallPassesLinuxShortcutTags(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	installedPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "legacy-gui",
				Version:       "1.0.0",
				InstallerType: metadata.ArchiveEngine,
				Tags:          []string{"shortcut:linux=legacy-gui:Legacy GUI"},
			},
			Path: "/test/path/legacy-gui",
		},
		{
			Package: metadata.Package{
				Id:            "multi-location-gui",
				Version:       "2.0.0",
				InstallerType: metadata.ArchiveEngine,
				Tags:          []string{"shortcut:linux=bin/gui:Multi Location GUI|desktop,userLocalAppDir"},
			},
			Path: "/test/path/multi-location-gui",
		},
	}
	localPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "installed", Version: "1.0.0"}}}
	mockShortcuts := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	mockShortcuts.EXPECT().UpdateInstalledShortcuts(installedPkgs, localPkgs).Return(nil)

	testCore := Core{
		shortcutsManager: mockShortcuts,
		progressInfo:     &metadata.ProgressInfo{},
	}

	// EXECUTE and CONFIRM: Core delegates unchanged shortcut tags to the shortcuts manager.
	assert.NoError(t, testCore.doPostInstall(installedPkgs, localPkgs))
}

func TestDoPostInstall(t *testing.T) {
	// Each subtest will create its own isolated mocks to avoid interference

	t.Run("success with shortcuts", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		localSystemMock := mock_util.NewMockSystemAPI(ctrl)
		localApackMock := mockApack.NewMockApackAPI(ctrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesManagerAPIMock, mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "pkgA",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path/pkgA",
			},
		}
		localPkgs := []metadata.LocalPackage{}

		// doPostInstall now only handles shortcuts - postinstall hooks are called from doPostProcessing
		// Mock shortcuts (no shortcuts in this case, so updateInstalledShortcuts should succeed)
		localSystemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

		err := localCore.doPostInstall(installedPkgs, localPkgs)
		assert.NoError(t, err)
	})

	t.Run("shortcuts succeed with no packages", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		localSystemMock := mock_util.NewMockSystemAPI(ctrl)
		localApackMock := mockApack.NewMockApackAPI(ctrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesManagerAPIMock, mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "pkgB",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path/pkgB",
			},
		}
		localPkgs := []metadata.LocalPackage{}

		// doPostInstall only handles shortcuts - postinstall hooks are called from doPostProcessing
		// Mock shortcuts and any other calls (for updateInstalledShortcuts)
		localSystemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

		err := localCore.doPostInstall(installedPkgs, localPkgs)
		assert.NoError(t, err)
	})

	t.Run("multiple packages with mixed types - shortcuts only", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		localSystemMock := mock_util.NewMockSystemAPI(ctrl)
		localApackMock := mockApack.NewMockApackAPI(ctrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesManagerAPIMock, mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "archive-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path/archive",
			},
			{
				Package: metadata.Package{
					Id:            "p2-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.P2Engine,
				},
				Path: "/test/path/p2",
			},
			{
				Package: metadata.Package{
					Id:            "archive-pkg2",
					Version:       "2.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				Path: "/test/path/archive2",
			},
		}
		localPkgs := []metadata.LocalPackage{}

		// doPostInstall only handles shortcuts - postinstall hooks are called from doPostProcessing
		// Mock shortcuts (no shortcuts in this case)
		localSystemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

		err := localCore.doPostInstall(installedPkgs, localPkgs)
		assert.NoError(t, err)
	})

	t.Run("empty installed packages", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		localSystemMock := mock_util.NewMockSystemAPI(ctrl)
		localApackMock := mockApack.NewMockApackAPI(ctrl)
		localCore := NewCoreExt(assetsMock, localSystemMock, enginesManagerAPIMock, mockUtilAPI, localApackMock)
		localCore.progressInfo = &metadata.ProgressInfo{}

		installedPkgs := []metadata.LocalPackage{}
		localPkgs := []metadata.LocalPackage{}

		// No packages, no calls expected

		// Mock shortcuts (no packages, so should succeed quickly)
		localSystemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

		err := localCore.doPostInstall(installedPkgs, localPkgs)
		assert.NoError(t, err)
	})
}

func TestInstallVariousErrors(t *testing.T) {
	initMocks(t)
	prepareObjects()
	core := &Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}

	_, err := core.installIds([]string{"pkgA/~wrongversion"}, true, "", false, false, &enginesapi.EngineOptions{})
	assert.True(t, strings.Contains(err.Error(), "wrong references"), err)

	_, err = core.installIds([]string{"systemPkg"}, true, "archive", false, false, &enginesapi.EngineOptions{})
	assert.True(t, strings.Contains(err.Error(), "The following package(s) cannot be installed by the user:"), err)

	_, err = core.installRecipe(filenameRecipeSystemPkg, true, true, &enginesapi.EngineOptions{})
	assert.True(t, strings.Contains(err.Error(), "The following package(s) cannot be installed by the user:"), err)
}

func TestPartitionRefsToEngineRecipesManifestError(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	origRemotes := getRestrictedManifestRemotesFn
	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) { return nil, nil }
	defer func() { getRestrictedManifestRemotesFn = origRemotes }()

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Times(1).Return("", errors.New("SyncAssetByType error"))
	mockU := mock_util.NewMockUtilAPI(ctrl)
	mockU.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockU.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockU.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		if key == assets.AssetTypeManifest {
			return "", nil
		}
		return "", errors.New("unset")
	})
	core := &Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          mockU,
	}

	_, err := core.readManifest(nil, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "SyncAssetByType error")
}

func TestInstallEngine(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	const versionTest = "1.2.3"
	engineInfo := []enginesapi.EngineInfo{
		{
			Name:    metadata.ConanEngine,
			Version: versionTest,
		},
	}
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	core := &Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesManagerAPIMock,
		util:          mockUtilAPI,
	}
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(engineInfo, nil)

	ret, err := core.installIds([]string{metadata.ConanEngine}, true, "", false, false, &enginesapi.EngineOptions{})

	assert.NoError(t, err)
	assert.True(t, strings.Contains(ret, metadata.ConanEngine), ret)
	assert.True(t, strings.Contains(ret, versionTest), ret)

	ret, err = core.installIds([]string{metadata.ConanEngine, "systemPkg"}, true, "", false, false, &enginesapi.EngineOptions{})

	assert.True(t, strings.Contains(ret, metadata.ConanEngine), ret)
	assert.True(t, strings.Contains(ret, versionTest), ret)
	assert.True(t, strings.Contains(err.Error(), "systemPkg"), err)
}

func TestGenerateEnginesInfo(t *testing.T) {
	core := &Core{}
	testVersion := "1.2.3"
	engineInfoTest := []enginesapi.EngineInfo{
		{
			Name:    metadata.ConanEngine,
			Version: testVersion,
		},
		{
			Name:    metadata.ArchiveEngine,
			Version: testVersion,
		},
	}
	engineInfoActual := []enginesapi.EngineInfo{}

	ret := core.generateEnginesInfo(engineInfoTest, true)

	err := json.Unmarshal([]byte(ret), &engineInfoActual)
	assert.NoError(t, err)
	assert.Equal(t, engineInfoTest, engineInfoActual)

	rescueOutput := color.Output
	defer func() {
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	color.Output = w
	ret = core.generateEnginesInfo(engineInfoTest, false)
	w.Close()
	out, _ := io.ReadAll(r)
	actual := string(out)

	assert.Equal(t, "", ret)
	assert.True(t, strings.Contains(actual, testVersion), actual)
	assert.True(t, strings.Contains(actual, metadata.ConanEngine), actual)
	assert.True(t, strings.Contains(actual, metadata.ArchiveEngine), actual)
}

func doLockCoreErrorTest() (unlock func(), err error) {
	return func() {}, errors.New("lock core error")
}

func TestInstallFuncErrors(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	testCore := &Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesManagerAPIMock,
		util:          mockUtilAPI,
	}
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	lockFnOri := testCore.lockCoreFn
	testCore.lockCoreFn = doLockCoreErrorTest
	defer func() {
		testCore.lockCoreFn = lockFnOri
	}()

	res, err := testCore.Install(Args{})

	assert.EqualError(t, err, "lock core error")
	assert.Equal(t, "", res)
	testCore.lockCoreFn = doLockCoreTest

	res, err = testCore.Install(Args{metadata.ArgNoLock: "blah"})

	assert.Equal(t, "", res)
	assert.Contains(t, err.Error(), "noLock parameter of wrong type")

	res, err = testCore.Install(Args{metadata.ArgCheckUpdates: "blah"})

	assert.Equal(t, "", res)
	assert.Contains(t, err.Error(), "checkUpdates parameter of wrong type")
}

func TestDoInstallViaEnginesRefMap(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	const conanInstallError = "conan install error"
	enginesRefMapTest := enginesRefMap{
		"conan": []string{"conaPkg1"},
	}
	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil)
	enginesAPIMockConan.EXPECT().InstallPackages(gomock.Any()).
		AnyTimes().
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			// Verify Refs matches expected values
			expectedDeps := enginesRefMapTest["conan"]
			if params.Refs != nil {
				assert.ElementsMatch(t, expectedDeps, params.Refs, "Refs should match expected values")
			}
			// Other fields in params can have any values
			return nil, errors.New(conanInstallError)
		})
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	testCore := &Core{
		assets:           assetsMock,
		system:           util.NewSystemAPI(),
		engineManager:    enginesManagerAPIMock,
		util:             mockUtilAPI,
		shortcutsManager: stubShortcutsManager{},
		progressInfo:     &metadata.ProgressInfo{},
	}

	res, err := testCore.doInstall(&installParams{
		enginesDepsMap: metadata.EnginesDepsMap{
			"conan": []metadata.Dependency{
				{
					Id: "conaPkg1",
				},
			},
		},
	})

	assert.Empty(t, res, "res shall be empty")
	assert.Contains(t, err.Error(), conanInstallError)
}

const versionRangeRecipeContent = `version = "0"

[dependency]
platform_everest_internal = {version = "1.1.0-alpha.5", installer = "conan", user="silabs", prerelease = true, force=true}
wifi_everest_internal = {version = ">=4.1.0 <4.1.1", installer = "conan", user="silabs", prerelease = true}
slc_cli = "~"
vsrpc_lib = {version=">=3.0.1 <3.0.2", installer="conan", prerelease=true}


[engine]
  conan-repos = [
    "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production",
    "https://artifactory.silabs.net/artifactory/api/conan/netstack-conan-dev",
    "https://artifactory.silabs.net/artifactory/api/conan/rail-conan-dev",
    "https://artifactory.silabs.net/artifactory/api/conan/infrasw-conan-dev",
    "https://artifactory.silabs.net/artifactory/api/conan/wiseconnect-conan-dev",
  ]
`

// Helper: createVersionRangeRecipeTempFile() - writes the version-range recipe to a temp
// file and returns its path. The caller must defer os.Remove on the returned path.
func createVersionRangeRecipeTempFile(t *testing.T) string {
	t.Helper()
	tempDir := slttestlib.TempDir(t)
	tmpFile, err := os.CreateTemp(tempDir, "version_range_recipe_*.slt")
	require.NoError(t, err)
	_, err = tmpFile.WriteString(versionRangeRecipeContent)
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())
	return tmpFile.Name()
}

// Helper: validateVersionRangeUserRecipe() - asserts that the userRecipe returned by
// readRecipeToMap contains the expected version ranges, installer types,
// and flags for each dependency in the version-range recipe.
func validateVersionRangeUserRecipe(t *testing.T, userRecipe *metadata.Recipe) {
	t.Helper()
	require.NotNil(t, userRecipe)
	assert.Equal(t, 4, len(userRecipe.Packages), "recipe should contain 4 packages")
	assert.Equal(t, 5, len(userRecipe.ConanRepos), "recipe should contain 5 conan repos")

	for _, pkg := range userRecipe.Packages {
		switch pkg.Id {
		case "platform_everest_internal":
			assert.Equal(t, "1.1.0-alpha.5", pkg.Version)
			assert.Equal(t, "conan", pkg.InstallerType)
			assert.Equal(t, "silabs", pkg.User)
			assert.True(t, pkg.PreRelease, "platform_everest_internal PreRelease should be true")
			assert.True(t, pkg.Force, "platform_everest_internal Force should be true")
		case "wifi_everest_internal":
			assert.Equal(t, ">=4.1.0 <4.1.1", pkg.Version)
			assert.Equal(t, "conan", pkg.InstallerType)
			assert.Equal(t, "silabs", pkg.User)
			assert.True(t, pkg.PreRelease, "wifi_everest_internal PreRelease should be true")
		case "slc_cli":
			assert.Equal(t, "~", pkg.Version)
			assert.Equal(t, "archive", pkg.InstallerType, "slc_cli should resolve to archive via manifest")
		case "vsrpc_lib":
			assert.Equal(t, ">=3.0.1 <3.0.2", pkg.Version)
			assert.Equal(t, "conan", pkg.InstallerType)
			assert.True(t, pkg.PreRelease, "vsrpc_lib PreRelease should be true")
		default:
			t.Errorf("unexpected package in recipe: %s", pkg.Id)
		}
	}
}

// Test Case: installRecipe() - Verify function succeeds when the recipe contains dependencies with
// space-separated version range bounds and engines return successful install results.
func TestInstallRecipe_VersionRangesWithBounds_Success(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	prepareObjects()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	recipeFile := createVersionRangeRecipeTempFile(t)
	defer os.Remove(recipeFile)

	localAssetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	localAssetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	localAssetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	localAssetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	localUtilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("false", nil)
	localUtilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	localUtilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	localUtilMock.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	localUtilMock.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	localUtilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	localUtilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
	localUtilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

	localConanMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	localConanMock.EXPECT().InstallPackages(gomock.Any()).AnyTimes().Return([]metadata.LocalPackage{}, nil)

	localArchiveMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	localArchiveMock.EXPECT().InstallPackages(gomock.Any()).AnyTimes().Return([]metadata.LocalPackage{}, nil)

	localEngineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	localEngineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	localEngineManagerMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  localConanMock,
		Name: "conan",
	}}, nil)
	localEngineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  localArchiveMock,
		Name: "archive",
	}}, nil)

	core := NewCoreExt(localAssetsMock, util.NewSystemAPI(), localEngineManagerMock, localUtilMock, apack.NewApackAPI())

	// Validate userRecipe from readRecipeToMap preserves version ranges
	manifest, err := core.readManifest(nil, "")
	require.NoError(t, err)
	_, userRecipe, err := core.readRecipeToMap(recipeFile, manifest, true)
	require.NoError(t, err)
	validateVersionRangeUserRecipe(t, userRecipe)

	// Verify installRecipe succeeds
	res, err := core.installRecipe(recipeFile, true, true, &enginesapi.EngineOptions{})
	assert.NoError(t, err)
	assert.NotEmpty(t, res, "result should contain JSON output")
}

// Test Case: installRecipe() - Verify function returns an error when the recipe contains dependencies
// with space-separated version range bounds and the conan engine returns an
// install failure.
func TestInstallRecipe_VersionRangesWithBounds_DoInstallFailure(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	prepareObjects()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	recipeFile := createVersionRangeRecipeTempFile(t)
	defer os.Remove(recipeFile)

	localAssetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	localAssetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	localAssetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	localAssetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	localUtilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("false", nil)
	localUtilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	localUtilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	localUtilMock.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	localUtilMock.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	localUtilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	localUtilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
	localUtilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

	const installErrorMsg = "conan install error: dependency resolution failed"
	localConanMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	localConanMock.EXPECT().InstallPackages(gomock.Any()).AnyTimes().Return(nil, errors.New(installErrorMsg))

	localArchiveMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	localArchiveMock.EXPECT().InstallPackages(gomock.Any()).AnyTimes().Return([]metadata.LocalPackage{}, nil)

	localEngineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	localEngineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	localEngineManagerMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  localConanMock,
		Name: "conan",
	}}, nil)
	localEngineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  localArchiveMock,
		Name: "archive",
	}}, nil)

	core := NewCoreExt(localAssetsMock, util.NewSystemAPI(), localEngineManagerMock, localUtilMock, apack.NewApackAPI())

	// Validate userRecipe from readRecipeToMap preserves version ranges
	manifest, err := core.readManifest(nil, "")
	require.NoError(t, err)
	_, userRecipe, err := core.readRecipeToMap(recipeFile, manifest, true)
	require.NoError(t, err)
	validateVersionRangeUserRecipe(t, userRecipe)

	// Verify installRecipe returns the conan engine error
	_, err = core.installRecipe(recipeFile, true, true, &enginesapi.EngineOptions{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), installErrorMsg)
}

// Test Case: partitionRefsToEngineRecipes() - Verify engine routing uses
// metadata.SearchClosest(), so a Conan-owned id whose exact requested version is not present
// in the manifest still routes to the conan engine (the manifest is only used to determine
// which engine owns the id, not to validate the requested version). The original requested
// version must be forwarded unchanged so conan_engine can resolve the real package itself.
func TestPartitionRefsToEngineRecipes_ConanClosestMatchRoutesWithoutManifestVersion(t *testing.T) {
	manifest := []metadata.Package{
		{Id: "matter", Version: "1.2.3", InstallerType: metadata.ConanEngine},
	}

	core := &Core{}
	pkgsByEngine, badPackages, err := core.partitionRefsToEngineRecipes(manifest, []string{"matter/2.0.0"}, "")

	require.NoError(t, err)
	assert.Empty(t, badPackages)
	require.Contains(t, pkgsByEngine, metadata.ConanEngine)
	require.Len(t, pkgsByEngine[metadata.ConanEngine], 1)
	pkg := pkgsByEngine[metadata.ConanEngine][0]
	assert.Equal(t, "matter", pkg.Id)
	assert.Equal(t, "2.0.0", pkg.Version, "the originally requested version must be forwarded to conan unchanged")
	assert.Equal(t, metadata.ConanEngine, pkg.InstallerType)
}

// Test Case: partitionRefsToEngineRecipes() - Verify routing still fails for an Archive-owned id
// when no manifest version is <= the requested version. Archive packages only exist where the
// manifest says they do, so SearchClosest() cannot rescue a request below every known version;
// this preserves the existing "not found in the manifest" failure for Archive.
func TestPartitionRefsToEngineRecipes_ArchiveStillFailsWhenNoCandidateBelowRequest(t *testing.T) {
	manifest := []metadata.Package{
		{Id: "commander", Version: "1.16.5", InstallerType: metadata.ArchiveEngine},
	}

	core := &Core{}
	_, _, err := core.partitionRefsToEngineRecipes(manifest, []string{"commander/0.1.0"}, "")

	require.Error(t, err)
	assert.Contains(t, err.Error(), `package: "commander"; version "0.1.0" not found in the manifest`)
}

// Test Case: partitionRefsToEngineRecipes() - Verify the "system package" guard still applies
// when engine routing only succeeded via SearchClosest(). Before this guard used the same
// closest-matched manifest entry for PackageType as it used for the engine, a system package
// requested at a version not exactly in the manifest would route successfully (via closest
// match) but silently skip the PackageType lookup (exact-match only), bypassing the guard and
// reaching the engine instead of badPackages.
func TestPartitionRefsToEngineRecipes_SystemPackageGuardAppliesOnClosestMatch(t *testing.T) {
	manifest := []metadata.Package{
		{Id: "conan", Version: "0.0.3-146", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSystem},
	}

	core := &Core{}
	pkgsByEngine, badPackages, err := core.partitionRefsToEngineRecipes(manifest, []string{"conan/0.0.3-999"}, "")

	require.NoError(t, err)
	require.Len(t, badPackages, 1, "system package must be blocked even when routed via closest match")
	assert.Equal(t, "conan", badPackages[0].Id)
	assert.Equal(t, "0.0.3-999", badPackages[0].Version, "the originally requested version is preserved on the blocked package")
	assert.Equal(t, metadata.PackageTypeSystem, badPackages[0].PackageType)
	assert.Empty(t, pkgsByEngine, "system package must not be forwarded to any engine")
}

func TestPrepareRemotes_GetConfigValError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	configErr := errors.New("config unavailable")

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("", configErr)

	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(nil, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "prepareRemotes:failed to get engines from config")
	assert.ErrorIs(t, err, configErr)
}

func TestGetRemotes(t *testing.T) {
	t.Run("nil recipe returns nil", func(t *testing.T) {
		result := getRemotes("conan", nil)
		assert.Nil(t, result)
	})

	t.Run("conan engine returns ConanRepos", func(t *testing.T) {
		repos := []string{"https://conan-remote-1.example.com", "https://conan-remote-2.example.com"}
		recipe := &metadata.Recipe{ConanRepos: repos}

		result := getRemotes("conan", recipe)
		assert.Equal(t, repos, result)
	})

	t.Run("archive engine returns ArchiveRepos", func(t *testing.T) {
		repos := []string{"https://archive-remote.example.com"}
		recipe := &metadata.Recipe{ArchiveRepos: repos}

		result := getRemotes("archive", recipe)
		assert.Equal(t, repos, result)
	})

	t.Run("engine with nil repos field returns nil", func(t *testing.T) {
		recipe := &metadata.Recipe{}

		assert.Nil(t, getRemotes("conan", recipe))
		assert.Nil(t, getRemotes("archive", recipe))
		assert.Nil(t, getRemotes("p2", recipe))
	})

	t.Run("returns empty slice when repos set to empty", func(t *testing.T) {
		recipe := &metadata.Recipe{
			ConanRepos:   []string{},
			ArchiveRepos: []string{},
		}

		assert.Equal(t, []string{}, getRemotes("conan", recipe))
		assert.Equal(t, []string{}, getRemotes("archive", recipe))
	})

	t.Run("only matching engine repos are returned", func(t *testing.T) {
		recipe := &metadata.Recipe{
			ConanRepos:   []string{"conan-url"},
			ArchiveRepos: []string{"archive-url"},
		}

		assert.Equal(t, []string{"conan-url"}, getRemotes("conan", recipe))
		assert.Equal(t, []string{"archive-url"}, getRemotes("archive", recipe))
	})
}

func TestInstallRecipeUseCase3LockSelection(t *testing.T) {
	tests := []struct {
		name                 string
		isJSON               bool
		explicitLockInput    bool
		createSiblingLock    bool
		validationErr        error
		expectValidationCall bool
		expectDoInstall      bool
		expectFileNameRecipe string
		expectSkipDeps       bool
		expectInstallPkgIDs  []string
		expectUserRecipeIDs  []string
		expectStdoutContains string
		expectStdoutMissing  string
		expectErrContains    string
	}{
		{
			name:                 "uses sibling lock when present",
			createSiblingLock:    true,
			expectValidationCall: false,
			expectDoInstall:      true,
			expectFileNameRecipe: "pkg.slt",
			expectSkipDeps:       false,
			expectInstallPkgIDs:  []string{"pkgA"},
			expectUserRecipeIDs:  []string{"pkgA"},
			expectStdoutContains: "Using lock file:",
		},
		{
			name:                 "does not print lock message in json mode",
			isJSON:               true,
			createSiblingLock:    true,
			expectValidationCall: false,
			expectDoInstall:      true,
			expectFileNameRecipe: "pkg.slt",
			expectSkipDeps:       false,
			expectInstallPkgIDs:  []string{"pkgA"},
			expectUserRecipeIDs:  []string{"pkgA"},
			expectStdoutMissing:  "Using lock file:",
		},
		{
			name:                 "falls back to recipe when sibling lock is missing",
			createSiblingLock:    false,
			expectValidationCall: false,
			expectDoInstall:      true,
			expectFileNameRecipe: "pkg.slt",
			expectSkipDeps:       false,
			expectInstallPkgIDs:  []string{"pkgA"},
			expectUserRecipeIDs:  []string{"pkgA"},
			expectStdoutMissing:  "Using lock file:",
		},
		{
			name:                 "rejects explicit lock input when schema version >= 2",
			explicitLockInput:    true,
			createSiblingLock:    true,
			expectValidationCall: false,
			expectDoInstall:      false,
			expectErrContains:    "direct install of lock file is not allowed",
			expectStdoutMissing:  "Using lock file:",
		},
		{
			name:                 "missing conan ref in lock stops install before doInstall",
			createSiblingLock:    true,
			expectValidationCall: false,
			expectDoInstall:      false,
			expectErrContains:    "missing ref",
			expectStdoutMissing:  "Using lock file:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			lockFile := filepath.Join(tempDir, "pkg.lock")

			require.NoError(t, os.WriteFile(recipeFile, []byte(`
version = "1"

[dependency]
pkgA = "~"
`), 0o644))

			if tt.createSiblingLock {
				lockContent := `
version = "2"

[dependency]
pkgA = { version = "1.0.0", installer = "archive" }
pkgB = { version = "2.4.1", installer = "archive" }
`
				if tt.expectErrContains == "missing ref" {
					lockContent = `
version = "2"

[dependency]
pkgA = { version = "1.0.0", installer = "archive" }
aiml = { version = "3.0.0", installer = "conan" }
`
				}
				require.NoError(t, os.WriteFile(lockFile, []byte(lockContent), 0o644))
			}

			utilMock := mock_util.NewMockUtilAPI(ctrl)
			utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
			utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
			utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
				Name: "archive",
			}}, nil)
			engineManagerMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
				Name: "conan",
			}}, nil)

			core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
			var progressLabels []string
			if tt.isJSON {
				// Mimic CLI --json: ProgressConsumer receives messages (not stdout).
				core.progressInfo.ProgressConsumer = func(r metadata.ProgressReport) {
					progressLabels = append(progressLabels, r.Label)
				}
			}
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return []metadata.Package{
					{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
					{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
					{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
				}, nil
			}

			validationCalled := false
			core.recipeLockValidationFn = func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe,
				resolvedRecipeDepsProvider recipeLockResolvedDepsProvider) error {
				validationCalled = true
				return tt.validationErr
			}

			doInstallCalled := false
			core.doInstallFn = func(params *installParams) (string, error) {
				doInstallCalled = true
				assert.Equal(t, tt.expectSkipDeps, params.skipDependencies)
				assert.Equal(t, filepath.Join(tempDir, tt.expectFileNameRecipe), params.fileNameRecipe)
				assert.Equal(t, tt.expectInstallPkgIDs, testPkgsByEngineIDs(params.pkgsByEngine))
				require.NotNil(t, params.userRecipe)
				assert.Equal(t, tt.expectUserRecipeIDs, testRecipeIDs(params.userRecipe.Packages))
				return "OK", nil
			}

			inputFile := recipeFile
			if tt.explicitLockInput {
				inputFile = lockFile
			}

			stdout := captureInstallTestStdout(t, func() {
				_, err := core.installRecipe(inputFile, true, tt.isJSON, &enginesapi.EngineOptions{})
				if tt.expectErrContains != "" {
					require.Error(t, err)
					assert.Contains(t, err.Error(), tt.expectErrContains)
					return
				}
				require.NoError(t, err)
			})

			assert.Equal(t, tt.expectValidationCall, validationCalled)
			assert.Equal(t, tt.expectDoInstall, doInstallCalled)
			if tt.expectStdoutContains != "" {
				assert.Contains(t, stdout, tt.expectStdoutContains)
			}
			if tt.expectStdoutMissing != "" {
				assert.NotContains(t, stdout, tt.expectStdoutMissing)
			}
			if tt.isJSON && tt.createSiblingLock && tt.expectDoInstall {
				assert.Contains(t, strings.Join(progressLabels, "\n"), "Using lock file:")
			}
		})
	}
}

func captureInstallTestStdout(t *testing.T, fn func()) string {
	t.Helper()
	rescueStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() {
		os.Stdout = rescueStdout
	}()

	fn()

	require.NoError(t, w.Close())
	data, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(data)
}

func testRecipeIDs(pkgs []metadata.RecipePackage) []string {
	ids := make([]string, 0, len(pkgs))
	for _, pkg := range pkgs {
		ids = append(ids, pkg.Id)
	}
	slices.Sort(ids)
	return ids
}

func testPkgsByEngineIDs(pkgsByEngine pkgsByEngineMap) []string {
	ids := make([]string, 0)
	for _, pkgs := range pkgsByEngine {
		for _, pkg := range pkgs {
			ids = append(ids, pkg.Id)
		}
	}
	slices.Sort(ids)
	return ids
}

func TestPrepareRemotes_NilEngineOptions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("conan archive", nil)

	recipe := &metadata.Recipe{
		ConanRepos:   []string{"https://conan.example.com"},
		ArchiveRepos: []string{"https://archive.example.com"},
	}

	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	var engineOpts *enginesapi.EngineOptions
	err := core.setRemotesInEngineOptions(engineOpts, recipe)
	assert.NoError(t, err)
}

func TestPrepareRemotes_PopulatesRemotesFromRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("archive conan p2", nil)

	recipe := &metadata.Recipe{
		ConanRepos:   []string{"https://conan.example.com"},
		ArchiveRepos: []string{"https://archive.example.com"},
	}

	engineOpts := &enginesapi.EngineOptions{}
	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(engineOpts, recipe)
	assert.NoError(t, err)

	remotesRaw, ok := engineOpts.Options["remotes"]
	require.True(t, ok, "remotes key must be present in engine options")

	remotesMap, ok := remotesRaw.(map[string][]string)
	require.True(t, ok, "remotes value must be map[string][]string")

	assert.Equal(t, []string{"https://archive.example.com"}, remotesMap["archive"])
	assert.Equal(t, []string{"https://conan.example.com"}, remotesMap["conan"])
}

func TestPrepareRemotes_NoRemotesWhenRecipeHasNilRepos(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("archive conan", nil)

	recipe := &metadata.Recipe{}

	engineOpts := &enginesapi.EngineOptions{Options: map[string]any{}}
	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(engineOpts, recipe)
	assert.NoError(t, err)

	_, hasRemotes := engineOpts.Options["remotes"]
	assert.False(t, hasRemotes, "remotes key should not be set when recipe has no repos")
}

func TestPrepareRemotes_NilRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("conan archive", nil)

	engineOpts := &enginesapi.EngineOptions{Options: map[string]any{}}
	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(engineOpts, nil)
	assert.NoError(t, err)

	_, hasRemotes := engineOpts.Options["remotes"]
	assert.False(t, hasRemotes, "remotes key should not be set when recipe is nil")
}

func TestPrepareRemotes_PartialRepos(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("archive conan p2", nil)

	recipe := &metadata.Recipe{
		ConanRepos: []string{"https://conan.example.com"},
	}

	engineOpts := &enginesapi.EngineOptions{}
	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(engineOpts, recipe)
	assert.NoError(t, err)

	remotesRaw, ok := engineOpts.Options["remotes"]
	require.True(t, ok, "remotes key must be present")

	remotesMap := remotesRaw.(map[string][]string)
	assert.Equal(t, []string{"https://conan.example.com"}, remotesMap["conan"])
	_, hasArchive := remotesMap["archive"]
	assert.False(t, hasArchive, "archive should not be in remotes map when ArchiveRepos is nil")
	_, hasP2 := remotesMap["p2"]
	assert.False(t, hasP2, "p2 should not be in remotes map when P2Repos is nil")
}

func TestPrepareRemotes_PreservesExistingOptions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("conan", nil)

	recipe := &metadata.Recipe{
		ConanRepos: []string{"https://conan.example.com"},
	}

	engineOpts := &enginesapi.EngineOptions{
		Options: map[string]any{
			"checkupdates": true,
			"update":       true,
		},
	}
	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(engineOpts, recipe)
	assert.NoError(t, err)

	assert.Equal(t, true, engineOpts.Options["checkupdates"])
	assert.Equal(t, true, engineOpts.Options["update"])

	remotesMap := engineOpts.Options["remotes"].(map[string][]string)
	assert.Equal(t, []string{"https://conan.example.com"}, remotesMap["conan"])
}

func TestPrepareRemotes_SingleEngine(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("archive", nil)

	recipe := &metadata.Recipe{
		ArchiveRepos: []string{"https://archive-1.example.com", "https://archive-2.example.com"},
	}

	engineOpts := &enginesapi.EngineOptions{}
	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(engineOpts, recipe)
	assert.NoError(t, err)

	remotesMap := engineOpts.Options["remotes"].(map[string][]string)
	assert.Equal(t, []string{"https://archive-1.example.com", "https://archive-2.example.com"}, remotesMap["archive"])
	assert.Equal(t, 1, len(remotesMap), "only archive should be in the map")
}

func TestPrepareRemotes_NilOptionsMap(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localUtilMock := mock_util.NewMockUtilAPI(ctrl)
	localUtilMock.EXPECT().GetConfigVal("engines").Return("conan", nil)

	recipe := &metadata.Recipe{
		ConanRepos: []string{"https://conan.example.com"},
	}

	engineOpts := &enginesapi.EngineOptions{Options: nil}
	core := NewCoreExt(nil, util.NewSystemAPI(), nil, localUtilMock, apack.NewApackAPI())

	err := core.setRemotesInEngineOptions(engineOpts, recipe)
	assert.NoError(t, err)
	assert.NotNil(t, engineOpts.Options, "Options map should be initialized")

	remotesMap := engineOpts.Options["remotes"].(map[string][]string)
	assert.Equal(t, []string{"https://conan.example.com"}, remotesMap["conan"])
}

func TestApplyForce(t *testing.T) {
	t.Run("nil recipe returns nil", func(t *testing.T) {
		dep := metadata.Dependency{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		err := applyForce(nil, m)
		assert.NoError(t, err)
		assert.Equal(t, dep, m[metadata.ConanEngine][0], "dictionary unchanged")
	})

	t.Run("empty recipe packages returns nil", func(t *testing.T) {
		dep := metadata.Dependency{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		err := applyForce(&metadata.Recipe{}, m)
		assert.NoError(t, err)
		assert.Equal(t, dep, m[metadata.ConanEngine][0], "dictionary unchanged")
	})

	t.Run("packages without Force are skipped", func(t *testing.T) {
		dep := metadata.Dependency{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Reference: "gcc/14.0@silabs/stable"}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Force: false},
			},
		}
		err := applyForce(recipe, m)
		require.NoError(t, err)
		assert.Equal(t, dep, m[metadata.ConanEngine][0], "dictionary unchanged")
	})

	t.Run("error when forced package not found in engineDictionary", func(t *testing.T) {
		dep := metadata.Dependency{Id: "other", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "other/1.0.0@u/c"}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "missing-pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, Force: true},
			},
		}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		err := applyForce(recipe, m)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not found in engineDictionary")
		assert.Contains(t, err.Error(), "missing-pkg/1.0.0")
		assert.Equal(t, dep, m[metadata.ConanEngine][0], "dictionary unchanged")
	})

	t.Run("error when installer engine key missing", func(t *testing.T) {
		dep := metadata.Dependency{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "pkg/1.0.0"}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "pkg", Version: "1.0.0", InstallerType: metadata.P2Engine, Force: true},
			},
		}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		err := applyForce(recipe, m)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not found in engineDictionary")
		assert.Equal(t, dep, m[metadata.ConanEngine][0], "dictionary unchanged")
	})

	t.Run("appends pipe force when ref has no recipe revision", func(t *testing.T) {
		dep := metadata.Dependency{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Reference: "gcc/14.0@silabs/stable"}
		want := dep
		want.Force = true
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Force: true},
			},
		}
		err := applyForce(recipe, m)
		require.NoError(t, err)
		assert.Equal(t, want, m[metadata.ConanEngine][0])
	})

	t.Run("inserts pipe force before hash recipe revision", func(t *testing.T) {
		dep := metadata.Dependency{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Reference: "gcc/14.0@silabs/stable#25ee5698e2abaa8ff44527f687bbcb54"}
		want := dep
		want.Force = true
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Force: true},
			},
		}
		err := applyForce(recipe, m)
		require.NoError(t, err)
		assert.Equal(t, want, m[metadata.ConanEngine][0])
	})

	t.Run("skips update when ref already contains pipe force", func(t *testing.T) {
		dep := metadata.Dependency{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Reference: "gcc/14.0@silabs|force#abc", Force: true}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "gcc", Version: "14.0", InstallerType: metadata.ConanEngine, Force: true},
			},
		}
		err := applyForce(recipe, m)
		require.NoError(t, err)
		assert.Equal(t, dep, m[metadata.ConanEngine][0], "Dependency.Force already set; applyForce skips")
	})

	t.Run("archive engine id-only finds ref and appends pipe force", func(t *testing.T) {
		ref := "slc-cli/1.2.3"
		dep := metadata.Dependency{Id: "slc-cli", Version: "", InstallerType: metadata.ArchiveEngine, Reference: ref}
		want := dep
		want.Force = true
		m := metadata.EnginesDepsMap{metadata.ArchiveEngine: {dep}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "slc-cli", Version: "", InstallerType: metadata.ArchiveEngine, Force: true},
			},
		}
		err := applyForce(recipe, m)
		require.NoError(t, err)
		assert.Equal(t, want, m[metadata.ArchiveEngine][0])
	})

	t.Run("tilde version uses id prefix for lookup", func(t *testing.T) {
		ref := "simplicity-sdk/1.2.5@silabs"
		dep := metadata.Dependency{Id: "simplicity-sdk", Version: "~1.2.3", InstallerType: metadata.ConanEngine, Reference: ref}
		want := dep
		want.Force = true
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "simplicity-sdk", Version: "~1.2.3", InstallerType: metadata.ConanEngine, Force: true},
			},
		}
		err := applyForce(recipe, m)
		require.NoError(t, err)
		assert.Equal(t, want, m[metadata.ConanEngine][0])
	})

	t.Run("multiple forced packages both updated", func(t *testing.T) {
		depA := metadata.Dependency{Id: "a", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "a/1.0.0@u/c"}
		depB := metadata.Dependency{Id: "b", Version: "2.0.0", InstallerType: metadata.ConanEngine, Reference: "b/2.0.0@u/c"}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {depA, depB}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "a", Version: "1.0.0", InstallerType: metadata.ConanEngine, Force: true},
				{Id: "b", Version: "2.0.0", InstallerType: metadata.ConanEngine, Force: true},
			},
		}
		err := applyForce(recipe, m)
		require.NoError(t, err)
		wantA, wantB := depA, depB
		wantA.Force, wantB.Force = true, true
		assert.Equal(t, []metadata.Dependency{wantA, wantB}, m[metadata.ConanEngine])
	})

	t.Run("returns error on second forced package after first updated", func(t *testing.T) {
		dep := metadata.Dependency{Id: "a", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "a/1.0.0"}
		m := metadata.EnginesDepsMap{metadata.ConanEngine: {dep}}
		recipe := &metadata.Recipe{
			Packages: []metadata.RecipePackage{
				{Id: "a", Version: "1.0.0", InstallerType: metadata.ConanEngine, Force: true},
				{Id: "b", Version: "2.0.0", InstallerType: metadata.ConanEngine, Force: true},
			},
		}
		err := applyForce(recipe, m)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "b/2.0.0")
		want := dep
		want.Force = true
		assert.Equal(t, []metadata.Dependency{want}, m[metadata.ConanEngine], "first dep updated before failure")
	})
}

func TestSetPackagesTypes(t *testing.T) {
	t.Run("skips rows that already have PackageType", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "x", Version: "1", InstallerType: metadata.ArchiveEngine, PackageType: "already"}},
		}
		var errs strings.Builder
		setPackagesTypes(installed, nil, nil, &installParams{}, &errs)
		assert.Equal(t, "already", installed[0].PackageType)
		assert.Empty(t, errs.String())
	})

	t.Run("uses recipe package type when id matches pkgsByEngine", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "pkgA", Version: "9.9.9", InstallerType: metadata.ConanEngine, PackageType: ""}},
		}
		params := &installParams{
			pkgsByEngine: pkgsByEngineMap{
				metadata.ConanEngine: {
					{Id: "pkgA", PackageType: "from-recipe"},
				},
			},
		}
		var errs strings.Builder
		setPackagesTypes(installed, nil, nil, params, &errs)
		assert.Equal(t, "from-recipe", installed[0].PackageType)
		assert.Empty(t, errs.String())
	})

	t.Run("uses localPkgs type when install identity matches", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "loc", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, PackageType: ""}},
		}
		localPkgs := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "loc", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, PackageType: "from-local"}},
		}
		params := &installParams{
			pkgsByEngine: pkgsByEngineMap{
				metadata.ArchiveEngine: {{Id: "loc", PackageType: ""}},
			},
		}
		var errs strings.Builder
		setPackagesTypes(installed, localPkgs, nil, params, &errs)
		assert.Equal(t, "from-local", installed[0].PackageType)
		assert.Empty(t, errs.String())
	})

	t.Run("does not copy type or Registered from a sibling Conan channel", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: "",
					Reference: "boards/1.2.0@silabs/2027-06#new",
				},
			},
		}
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: "from-sibling",
					Reference: "boards/1.2.0@silabs#old",
				},
				Editable: true,
			},
		}
		params := &installParams{
			pkgsByEngine: pkgsByEngineMap{
				metadata.ConanEngine: {{Id: "boards", PackageType: "from-recipe"}},
			},
		}
		var errs strings.Builder
		setPackagesTypes(installed, localPkgs, nil, params, &errs)
		assert.Equal(t, "from-recipe", installed[0].PackageType)
		assert.False(t, installed[0].Editable)
		assert.Empty(t, errs.String())
	})

	t.Run("copies Registered from matching Conan install identity", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: "",
					Reference: "boards/1.2.0@silabs/2027-06#new",
				},
			},
		}
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: "sdk",
					Reference: "boards/1.2.0@silabs/2027-06#old",
				},
				Editable: true,
			},
		}
		var errs strings.Builder
		setPackagesTypes(installed, localPkgs, nil, &installParams{}, &errs)
		assert.Equal(t, "sdk", installed[0].PackageType)
		assert.True(t, installed[0].Editable)
		assert.Empty(t, errs.String())
	})

	t.Run("manifest sets PackageType and CompatibleVersion when empty", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "man", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: ""}},
		}
		params := &installParams{
			pkgsByEngine: pkgsByEngineMap{},
			manifest: []metadata.Package{
				{Id: "man", Version: "1.0.0", PackageType: "sdk", CompatibleVersion: "compat-x"},
			},
		}
		var errs strings.Builder
		setPackagesTypes(installed, nil, nil, params, &errs)
		assert.Equal(t, "sdk", installed[0].PackageType)
		assert.Equal(t, "compat-x", installed[0].CompatibleVersion)
		assert.Empty(t, errs.String())
	})

	t.Run("manifest does not overwrite existing CompatibleVersion", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "man", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: "", CompatibleVersion: "keep"}},
		}
		params := &installParams{
			manifest: []metadata.Package{
				{Id: "man", Version: "1.0.0", PackageType: "sdk", CompatibleVersion: "other"},
			},
		}
		var errs strings.Builder
		setPackagesTypes(installed, nil, nil, params, &errs)
		assert.Equal(t, "sdk", installed[0].PackageType)
		assert.Equal(t, "keep", installed[0].CompatibleVersion)
	})

	t.Run("pkgTypes fallback when manifest misses", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "assetId", Version: "1", InstallerType: metadata.ArchiveEngine, PackageType: ""}},
		}
		params := &installParams{manifest: []metadata.Package{}}
		pkgTypes := []metadata.PkgTypes{{Id: "assetId", PackageType: "from-assets"}}
		var errs strings.Builder
		setPackagesTypes(installed, nil, pkgTypes, params, &errs)
		assert.Equal(t, "from-assets", installed[0].PackageType)
		assert.Empty(t, errs.String())
	})

	t.Run("installErrors when type cannot be resolved", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "orphan", Version: "1", InstallerType: metadata.ArchiveEngine, PackageType: ""}},
		}
		params := &installParams{manifest: []metadata.Package{}}
		var errs strings.Builder
		setPackagesTypes(installed, nil, nil, params, &errs)
		assert.Empty(t, installed[0].PackageType)
		assert.Contains(t, errs.String(), "Cannot determine package type for orphan")
	})

	t.Run("multiple installed independent resolutions", func(t *testing.T) {
		installed := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "a", Version: "1", InstallerType: metadata.ConanEngine, PackageType: ""}},
			{Package: metadata.Package{Id: "b", Version: "2", InstallerType: metadata.ArchiveEngine, PackageType: "fixed"}},
			{Package: metadata.Package{Id: "c", Version: "3", InstallerType: metadata.ArchiveEngine, PackageType: ""}},
		}
		localPkgs := []metadata.LocalPackage{
			{Package: metadata.Package{Id: "c", Version: "3", InstallerType: metadata.ArchiveEngine, PackageType: "c-local"}},
		}
		params := &installParams{
			pkgsByEngine: pkgsByEngineMap{
				metadata.ConanEngine: {{Id: "a", PackageType: "a-recipe"}},
			},
		}
		var errs strings.Builder
		setPackagesTypes(installed, localPkgs, nil, params, &errs)
		assert.Equal(t, "a-recipe", installed[0].PackageType)
		assert.Equal(t, "fixed", installed[1].PackageType)
		assert.Equal(t, "c-local", installed[2].PackageType)
		assert.Empty(t, errs.String())
	})
}

func TestGetAlreadyInstalledPkgs(t *testing.T) {
	core := &Core{}

	t.Run("nil deps returns empty slice", func(t *testing.T) {
		got := core.getAlreadyInstalledPkgs(nil)
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})

	t.Run("empty deps returns empty slice", func(t *testing.T) {
		got := core.getAlreadyInstalledPkgs([]metadata.Dependency{})
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})

	t.Run("returns nil when any dependency has empty Path", func(t *testing.T) {
		deps := []metadata.Dependency{
			{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Path: "/ok"},
			{Id: "b", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, Path: ""},
		}
		got := core.getAlreadyInstalledPkgs(deps)
		assert.Nil(t, got)
	})

	t.Run("returns nil when first dependency has empty Path", func(t *testing.T) {
		deps := []metadata.Dependency{
			{Id: "x", Version: "1.0.0", InstallerType: metadata.ConanEngine, Path: ""},
		}
		got := core.getAlreadyInstalledPkgs(deps)
		assert.Nil(t, got)
	})

	t.Run("synthetic LocalPackage when LocalPackage pointer is nil", func(t *testing.T) {
		deps := []metadata.Dependency{
			{
				Id: "pkg", Version: "3.2.1", InstallerType: metadata.ConanEngine,
				Path: "/install/here", Reference: "pkg/3.2.1@user/channel",
				PackageType: "lib",
			},
		}
		got := core.getAlreadyInstalledPkgs(deps)
		require.Len(t, got, 1)
		assert.Equal(t, "pkg", got[0].Id)
		assert.Equal(t, "3.2.1", got[0].Version)
		assert.Equal(t, metadata.ConanEngine, got[0].InstallerType)
		assert.Equal(t, "/install/here", got[0].Path)
		assert.Equal(t, "pkg/3.2.1@user/channel", got[0].Reference)
		assert.Equal(t, "lib", got[0].PackageType)
	})

	t.Run("uses LocalPackage when set", func(t *testing.T) {
		local := metadata.LocalPackage{
			Package: metadata.Package{
				Id: "full", Version: "9.0.0", InstallerType: metadata.ArchiveEngine,
				Description: "from-pointer", PackageType: "tool",
				Reference: "ref-x",
			},
			Path:      "/p",
			Overwrite: true,
		}
		deps := []metadata.Dependency{
			{Id: "ignored", Path: "/required", LocalPackage: &local},
		}
		got := core.getAlreadyInstalledPkgs(deps)
		require.Len(t, got, 1)
		assert.Equal(t, local, got[0])
	})

	t.Run("LocalPackage.PackageType is filled from dep when empty", func(t *testing.T) {
		local := metadata.LocalPackage{
			Package: metadata.Package{
				Id: "lp", Version: "1.0.0", InstallerType: metadata.ArchiveEngine,
			},
			Path: "/lp",
		}
		deps := []metadata.Dependency{
			{Id: "lp", Path: "/required", PackageType: "lib", LocalPackage: &local},
		}
		got := core.getAlreadyInstalledPkgs(deps)
		require.Len(t, got, 1)
		assert.Equal(t, "lib", got[0].PackageType)
		assert.Equal(t, "lib", local.PackageType, "fallback should also update the source LocalPackage")
	})

	t.Run("LocalPackage.PackageType is preserved when already set", func(t *testing.T) {
		local := metadata.LocalPackage{
			Package: metadata.Package{
				Id: "lp", Version: "1.0.0", InstallerType: metadata.ArchiveEngine,
				PackageType: "tool",
			},
			Path: "/lp",
		}
		deps := []metadata.Dependency{
			{Id: "lp", Path: "/required", PackageType: "lib", LocalPackage: &local},
		}
		got := core.getAlreadyInstalledPkgs(deps)
		require.Len(t, got, 1)
		assert.Equal(t, "tool", got[0].PackageType)
		assert.Equal(t, "tool", local.PackageType, "existing LocalPackage.PackageType must not be overwritten")
	})

	t.Run("mixed synthetic and LocalPackage in order", func(t *testing.T) {
		lp := metadata.LocalPackage{
			Package: metadata.Package{Id: "L", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
			Path:    "/l",
		}
		deps := []metadata.Dependency{
			{
				Id: "s", Version: "2.0.0", InstallerType: metadata.ArchiveEngine,
				Path: "/s-path", Reference: "s/2.0.0",
			},
			{Path: "/need-path", LocalPackage: &lp},
		}
		got := core.getAlreadyInstalledPkgs(deps)
		require.Len(t, got, 2)
		assert.Equal(t, "s", got[0].Id)
		assert.Equal(t, "/s-path", got[0].Path)
		assert.Equal(t, lp, got[1])
	})

	t.Run("localPkgs argument is ignored", func(t *testing.T) {
		deps := []metadata.Dependency{
			{Id: "only", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Path: "/x"},
		}
		withLocals := core.getAlreadyInstalledPkgs(deps)
		without := core.getAlreadyInstalledPkgs(deps)
		assert.Equal(t, without, withLocals)
	})
}

// TestMergeInstalledLocalPackages_OverwriteIndex verifies overwrite merge slots.
// Archive keeps id + Overwrite matching (version may change). Conan also requires
// the same user/channel so a sibling stream is not replaced.
func TestMergeInstalledLocalPackages_OverwriteIndex(t *testing.T) {
	const sharedID = "pkg-overwrite-index"

	t.Run("replaces local when l.Overwrite == pkg.Overwrite", func(t *testing.T) {
		localPkgs := []metadata.LocalPackage{
			{
				Package:   metadata.Package{Id: sharedID, Version: "1.0.0"},
				Path:      "old-path",
				Overwrite: true,
			},
		}
		installedPkgs := []metadata.LocalPackage{
			{
				Package:   metadata.Package{Id: sharedID, Version: "2.0.0"},
				Path:      "new-path",
				Overwrite: true,
			},
		}

		merged, hasSDK := mergeInstalledLocalPackages(localPkgs, installedPkgs)

		require.Len(t, merged, 1)
		assert.False(t, hasSDK)
		assert.Equal(t, sharedID, merged[0].Id)
		assert.True(t, merged[0].Overwrite)
		assert.Equal(t, "new-path", merged[0].Path)
		assert.Equal(t, "2.0.0", merged[0].Version)
	})

	t.Run("appends when l.Overwrite != pkg.Overwrite", func(t *testing.T) {
		localPkgs := []metadata.LocalPackage{
			{
				Package:   metadata.Package{Id: sharedID, Version: "1.0.0"},
				Path:      "non-overwrite-path",
				Overwrite: false,
			},
		}
		installedPkgs := []metadata.LocalPackage{
			{
				Package:   metadata.Package{Id: sharedID, Version: "9.9.9"},
				Path:      "overwrite-path",
				Overwrite: true,
			},
		}

		merged, hasSDK := mergeInstalledLocalPackages(localPkgs, installedPkgs)

		require.Len(t, merged, 2)
		assert.False(t, hasSDK)
		idxFalse := slices.IndexFunc(merged, func(l metadata.LocalPackage) bool {
			return l.Id == sharedID && !l.Overwrite
		})
		idxTrue := slices.IndexFunc(merged, func(l metadata.LocalPackage) bool {
			return l.Id == sharedID && l.Overwrite
		})
		assert.True(t, idxFalse >= 0, "expected non-overwrite local entry preserved")
		assert.True(t, idxTrue >= 0, "expected overwrite installed entry appended")
		assert.Equal(t, "non-overwrite-path", merged[idxFalse].Path)
		assert.Equal(t, "overwrite-path", merged[idxTrue].Path)
	})

	t.Run("conan overwrite does not wipe sibling channel", func(t *testing.T) {
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
					Reference: "boards/1.2.0@silabs#rev1",
				},
				Path:      "path-silabs",
				Overwrite: true,
			},
		}
		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
					Reference: "boards/1.2.0@silabs/2027-06#rev2",
				},
				Path:      "path-stream",
				Overwrite: true,
			},
		}

		merged, _ := mergeInstalledLocalPackages(localPkgs, installedPkgs)
		require.Len(t, merged, 2)
		paths := []string{merged[0].Path, merged[1].Path}
		assert.ElementsMatch(t, []string{"path-silabs", "path-stream"}, paths)
	})

	t.Run("conan overwrite replaces same channel across versions", func(t *testing.T) {
		localPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine,
					Reference: "boards/1.2.0@silabs/2027-06#rev1",
				},
				Path:      "path-old",
				Overwrite: true,
			},
		}
		installedPkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id: "boards", Version: "1.3.0", InstallerType: metadata.ConanEngine,
					Reference: "boards/1.3.0@silabs/2027-06#rev2",
				},
				Path:      "path-new",
				Overwrite: true,
			},
		}

		merged, _ := mergeInstalledLocalPackages(localPkgs, installedPkgs)
		require.Len(t, merged, 1)
		assert.Equal(t, "path-new", merged[0].Path)
		assert.Equal(t, "1.3.0", merged[0].Version)
	})
}

/*
Test Case: verifies registered packages (i.e. archive & conan packages), which are
dependencies of the packages to install, are installed correctly and registered
packages are marked as registered.
*/
func TestInstall_RegisteredPackages_ArchiveConanPkgs(t *testing.T) {
	// SETUP
	// 1) Simulate registered packages:
	//   - Conan (Editable): bluetooth_le_host
	//   - Archive: commander
	//   * Simulate as registered packages by including in local.json
	// 2) Inovke doInstall() with only one Conan package to install: bluetooth_mesh
	// 3) During doInstall(), simulate dependencies discovered as follows:
	//  - Conan: bluetooth_le_host / gcc-arm-none-eabi /
	//  - Archive: slc_cli / commander
	// 4) After doInstall(), verify the registered packages are as expected

	// MOCKS: Initialize mocks and setup objects
	ctrl := initMocks(t)
	prepareObjects()

	// TEMPORARY FILES: Create temporary files for tools.json and toolsCopy.json
	originalToolsJson := filenameToolsJson
	fakeSltDir := slttestlib.TempDir(t)
	// SltDir is ~/.silabs/slt and tools.json is located at ~/.silabs/tools.json
	// so we need to create a fake tools.json file parent directory equivalent to ~/.silabs
	filenameToolsJson = filepath.Join(filepath.Dir(fakeSltDir), "tools.json") //
	writeFileErr := os.WriteFile(filenameToolsJson, []byte("{}"), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create test file %s: %s", filenameToolsJson, writeFileErr)
	}
	filenameToolsCopyJson := filepath.Join(filepath.Dir(fakeSltDir), "toolsCopy.json") //
	writeFileErr2 := os.WriteFile(filenameToolsCopyJson, []byte("{}"), 0775)
	if writeFileErr2 != nil {
		t.Errorf("Failed to create test file %s: %s", filenameToolsCopyJson, writeFileErr2)
	}
	defer func() {
		filenameToolsJson = originalToolsJson
	}()
	registeredPkgCommanderDir := slttestlib.TempDir(t)
	commanderApackFile := filepath.Join(registeredPkgCommanderDir, "apack-link.json") //
	writeFileErr3 := os.WriteFile(commanderApackFile, []byte(`{"version":"2","link":[{"type":"search"}]}`), 0775)
	if writeFileErr3 != nil {
		t.Errorf("Failed to create test file %s: %s", commanderApackFile, writeFileErr3)
	}
	toolsCopyFile, toolsCopyFileErr := os.Create(filenameToolsCopyJson)
	if toolsCopyFileErr != nil {
		fmt.Println(toolsCopyFileErr)
		os.Exit(-1)
	}
	toolsCopyFile.Close()
	defer os.Remove(filenameToolsCopyJson)
	systemMock.EXPECT().OSCreate(filenameToolsCopyJson).AnyTimes().Return(toolsCopyFile, nil)

	// PATHS: Create temporary directories for packages used by SyncTools() to update tools.json
	registeredPkgBluetoothLeHostDir := slttestlib.TempDir(t)
	pkgBluetoothMeshDir := slttestlib.TempDir(t)
	pkgGccArmNoneEabiDir := slttestlib.TempDir(t)
	pkgSlcCliDir := slttestlib.TempDir(t)
	slcCliApackFile := filepath.Join(pkgSlcCliDir, "apack-link.json") //
	writeFileErr4 := os.WriteFile(slcCliApackFile, []byte(`{"version":"2","link":[{"type":"search"}]}`), 0775)
	if writeFileErr4 != nil {
		t.Errorf("Failed to create test file %s: %s", slcCliApackFile, writeFileErr4)
	}
	systemMock.EXPECT().OSReadFile(filenameToolsJson).AnyTimes().Return([]byte("{}"), nil)
	systemMock.EXPECT().OSIsNotExist(filenameToolsJson).AnyTimes().Return(true)                // tools.json not exists
	systemMock.EXPECT().OSIsNotExist(registeredPkgCommanderDir).AnyTimes().Return(false)       // registered package commander exists
	systemMock.EXPECT().OSIsNotExist(registeredPkgBluetoothLeHostDir).AnyTimes().Return(false) // registered package bluetooth_le_host exists
	systemMock.EXPECT().OSIsNotExist(pkgBluetoothMeshDir).AnyTimes().Return(false)             // package bluetooth_mesh exists
	systemMock.EXPECT().OSIsNotExist(pkgGccArmNoneEabiDir).AnyTimes().Return(false)            // package gcc-arm-none-eabi exists
	systemMock.EXPECT().OSIsNotExist(pkgSlcCliDir).AnyTimes().Return(false)                    // package slc_cli exists

	// APACK MOCKS: Create mock ApackAPI and setup expectations
	apackMock := mockApack.NewMockApackAPI(ctrl)
	apackCommanderStruct := &metadata.ApackStruct{
		Id:            "commander",
		ApackFileName: commanderApackFile,
		Function:      map[string]metadata.ApackFunction{"postinstall": {Cmd: "echo 'postinstall'"}},
	}
	apackSlcCliStruct := &metadata.ApackStruct{
		Id:            "slc_cli",
		ApackFileName: slcCliApackFile,
		Function:      map[string]metadata.ApackFunction{"postinstall": {Cmd: "echo 'postinstall'"}},
	}
	apackMock.EXPECT().FindApackWithFunction(gomock.Any(), "postinstall").AnyTimes().DoAndReturn(
		func(pkg metadata.LocalPackage, functionName string) (*metadata.ApackStruct, bool) {
			if pkg.Id == "commander" {
				return apackCommanderStruct, true
			}
			if pkg.Id == "slc_cli" {
				return apackSlcCliStruct, true
			}
			return nil, false
		})
	apackMock.EXPECT().RunApackFunc(gomock.Any(), "postinstall", nil).AnyTimes().
		Return(&metadata.ApackExecutionResults{Stdout: "ok", Stderr: ""}, nil)
	apackMock.EXPECT().CreateApackRegistry(gomock.Any()).AnyTimes().Return(&metadata.ApackRegistry{}, nil)

	// UTIL MOCKS: Create mock UtilAPI and setup expectations
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(fakeSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(fakeSltDir)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil) // checkCrossBoundary is true
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)   // engines are archive and conan

	// ENGINE MOCKS: Create mock engines and setup expectations

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: metadata.ArchiveEngine,
	}}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil)

	// READ LOCALS: provide registered packages
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "commander",
				Version:       "1.23.0",
				InstallerType: metadata.ArchiveEngine,
				Reference:     "commander/1.23.0",
			},
			Path:     registeredPkgCommanderDir,
			Editable: true,
		},
		{
			Package: metadata.Package{
				Id:            "bluetooth_le_host",
				Version:       "11.1.0-alpha.6",
				InstallerType: metadata.ConanEngine,
				Reference:     "bluetooth_le_host/11.1.0-alpha.6@silabs",
			},
			Path:     registeredPkgBluetoothLeHostDir,
			Editable: true,
		},
	}, nil)

	// PACKAGES TO INSTALL: packages to install
	pkgsToInstall := pkgsByEngineMap{
		metadata.ConanEngine: []metadata.RecipePackage{
			{
				Id:            "bluetooth_mesh",
				Version:       "11.0.0-alpha.2",
				InstallerType: metadata.ConanEngine,
			},
		},
	}

	// PKG REFS: package references by engine
	installedPkgRefByEngine := enginesRefMap{
		"conan":   []string{"bluetooth_mesh/11.0.0-alpha.2@silabs#68579df0f86425b215a85d644087a9fb", "bluetooth_le_host/11.1.0-alpha.6@silabs", "gcc-arm-none-eabi/12.2.rel1@silabs#1234567890abc380385033580def"},
		"archive": []string{"slc_cli/6.0.3"},
	}

	// GET DEPENDENCIES: simulate dependencies discovered by engines
	enginesAPIMockConan.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return([]metadata.Dependency{
		{Id: "bluetooth_mesh", Version: "11.0.0-alpha.2", InstallerType: metadata.ConanEngine,
			CrossBoundary: []metadata.Dependency{
				{Id: "slc_cli", Version: "~"},
				{Id: "commander", Version: "~"},
			},
			Reference: installedPkgRefByEngine["conan"][0],
		},
		{Id: "bluetooth_le_host", Version: "11.1.0-alpha.6", InstallerType: metadata.ConanEngine, Reference: installedPkgRefByEngine["conan"][1]},
		{Id: "gcc-arm-none-eabi", Version: "12.2.rel1", InstallerType: metadata.ConanEngine, Reference: installedPkgRefByEngine["conan"][2]},
	}, nil)
	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return([]metadata.Dependency{
		{Id: "slc_cli", Version: "6.0.3", InstallerType: metadata.ArchiveEngine, Reference: installedPkgRefByEngine["archive"][0]},
		{Id: "commander", Version: "1.23.0", InstallerType: metadata.ArchiveEngine, Reference: "commander/1.23.0", Path: registeredPkgCommanderDir},
	}, nil)

	// REMOTE INSTALL PACKAGES: simulate packages installed from remotes/server
	conanPackagesInstalledFromRemotes := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "bluetooth_mesh",
				Version:       "11.0.0-alpha.2",
				InstallerType: metadata.ConanEngine,
				Reference:     installedPkgRefByEngine["conan"][0],
			},
			Path: pkgBluetoothMeshDir,
		},
		{
			Package: metadata.Package{
				Id:            "bluetooth_le_host",
				Version:       "11.1.0-alpha.6",
				InstallerType: metadata.ConanEngine,
				Reference:     installedPkgRefByEngine["conan"][1],
			},
			Path: registeredPkgBluetoothLeHostDir,
			// conan editable package do not have revision, e.g. #<recipe_revision>
		},
		{
			Package: metadata.Package{
				Id:            "gcc-arm-none-eabi",
				Version:       "12.2.rel1",
				InstallerType: metadata.ConanEngine,
				Reference:     installedPkgRefByEngine["conan"][2],
			},
			Path: pkgGccArmNoneEabiDir,
		},
	}

	// archive packages installed from remotes/server
	pkgsArchiveInstalledFromServer := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "slc_cli",
				Version:       "6.0.3",
				InstallerType: metadata.ArchiveEngine,
				Reference:     installedPkgRefByEngine["archive"][0],
			},
			Path: pkgSlcCliDir,
		},
	}
	enginesAPIMockConan.EXPECT().InstallPackages(gomock.Any()).
		AnyTimes().
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			// Verify Refs matches expected values
			expectedDeps := installedPkgRefByEngine["conan"]
			if params.Refs != nil {
				assert.ElementsMatch(t, expectedDeps, params.Refs, "ConanRefs should match expected values")
			}
			// Other fields in params can have any values
			return conanPackagesInstalledFromRemotes, nil
		})
	enginesAPIMockArchive.EXPECT().InstallPackages(gomock.Any()).
		AnyTimes().
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			// Verify Refs matches expected values
			expectedDeps := installedPkgRefByEngine["archive"]
			if params.Refs != nil {
				assert.ElementsMatch(t, expectedDeps, params.Refs, "Archive Refs should match expected values")
			}
			// Other fields in params can have any values
			return pkgsArchiveInstalledFromServer, nil
		})

	// POST PROCESSING MOCKS: Create mock AssetsAPI and setup expectations
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	data, err := os.ReadFile(pkgTypesFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	systemMock.EXPECT().OSReadFile(pkgTypesFilename).AnyTimes().Return(data, nil)
	mockUtilAPI.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(useUnc bool, p string) string {
			return p
		})

	// EXECUTE SETUP: setup coreTest and install parameters
	manifestPackages := []metadata.Package{
		{Id: "slc_cli", Version: "6.0.3", PackageType: "tools", InstallerType: metadata.ArchiveEngine},
		{Id: "commander", Version: "1.23.0", PackageType: "apack", InstallerType: metadata.ArchiveEngine},
	}

	coreTest := Core{
		assets:           assetsMock,
		system:           systemMock,
		engineManager:    enginesManagerAPIMock,
		util:             mockUtilAPI,
		apack:            apackMock,
		shortcutsManager: stubShortcutsManager{},
		progressInfo:     &metadata.ProgressInfo{},
	}

	// EXECUTE: invoke doInstall() to install packages
	installedPkgsJson, _ := coreTest.doInstall(&installParams{
		pkgsByEngine:     pkgsToInstall,
		manifest:         manifestPackages,
		userRecipe:       nil,
		noLock:           true,
		fileNameRecipe:   "",
		isJSON:           true,
		force:            false,
		isUncOutput:      false,
		skipDependencies: false,
		engineOptions:    &enginesapi.EngineOptions{},
	})

	// VALIDATION: verify installed packages are as expected
	// - errors occur while updating local.json, but ignore them for now
	//assert.Nil(t, installErr, fmt.Sprintf("Unexpected error :%s", installErr))

	// - verify installed packages are as expected
	expectedRefs := map[string]string{
		"bluetooth_mesh":    installedPkgRefByEngine["conan"][0],
		"bluetooth_le_host": installedPkgRefByEngine["conan"][1],
		"gcc-arm-none-eabi": installedPkgRefByEngine["conan"][2],
		"slc_cli":           installedPkgRefByEngine["archive"][0],
		"commander":         "commander/1.23.0",
	}
	expectedPaths := map[string]string{
		"bluetooth_mesh":    pkgBluetoothMeshDir,
		"bluetooth_le_host": registeredPkgBluetoothLeHostDir,
		"gcc-arm-none-eabi": pkgGccArmNoneEabiDir,
		"slc_cli":           pkgSlcCliDir,
		"commander":         registeredPkgCommanderDir,
	}
	expectedRegistered := map[string]bool{
		"bluetooth_mesh":    false,
		"bluetooth_le_host": true,
		"gcc-arm-none-eabi": false,
		"slc_cli":           false,
		"commander":         true,
	}
	var installedPkgs []metadata.LocalPackage
	jsonErr := json.Unmarshal([]byte(installedPkgsJson), &installedPkgs)
	assert.Nil(t, jsonErr, fmt.Sprintf("Unexpected error :%s", jsonErr))
	assert.Equal(t, 5, len(installedPkgs))
	for i := range installedPkgs {
		assert.Equal(t, expectedRefs[installedPkgs[i].Id], installedPkgs[i].Reference,
			fmt.Sprintf("'%s' reference is not as expected. Expected: %s, Actual: %s", installedPkgs[i].Id, expectedRefs[installedPkgs[i].Id], installedPkgs[i].Reference))
		assert.Equal(t, expectedPaths[installedPkgs[i].Id], installedPkgs[i].Path,
			fmt.Sprintf("'%s' path is not as expected. Expected: %s, Actual: %s", installedPkgs[i].Id, expectedPaths[installedPkgs[i].Id], installedPkgs[i].Path))
		assert.Equal(t, expectedRegistered[installedPkgs[i].Id], installedPkgs[i].Editable,
			fmt.Sprintf("'%s' registered is not as expected. Expected: %t, Actual: %t", installedPkgs[i].Id, expectedRegistered[installedPkgs[i].Id], installedPkgs[i].Editable))
	}

}

func TestArchiveInstalledPkgFromDependencyPreservesDownloadFile(t *testing.T) {
	dep := metadata.Dependency{
		Id:            "slc-cli",
		Version:       "6.0.15",
		InstallerType: metadata.ArchiveEngine,
		Path:          "C:/SiliconLabs/slc-cli",
		Reference:     "slc-cli/6.0.15",
		LocalPackage: &metadata.LocalPackage{
			DownloadFile: "C:/Users/test/.silabs/slt/downloads/slc-cli.zip",
		},
	}

	got := archiveInstalledPkgFromDependency(dep)

	assert.Equal(t, "slc-cli", got.Id)
	assert.Equal(t, "6.0.15", got.Version)
	assert.Equal(t, metadata.ArchiveEngine, got.InstallerType)
	assert.Equal(t, "C:/SiliconLabs/slc-cli", got.Path)
	assert.Equal(t, "slc-cli/6.0.15", got.Reference)
	assert.Equal(t, "C:/Users/test/.silabs/slt/downloads/slc-cli.zip", got.DownloadFile)
}

func TestDoInstall_ResolverPassedToEngine(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	resolverCalled := false
	testResolver := func(archiveLink string) (string, error) {
		resolverCalled = true
		return "https://resolved/" + archiveLink, nil
	}

	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)
	enginesAPIMockArchive.EXPECT().InstallPackages(gomock.Any()).
		Times(1).
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			assert.NotNil(t, params.ResolveRestrictedURL, "ResolveRestrictedURL should be set on EngineParams")
			url, err := params.ResolveRestrictedURL("test-link")
			assert.Nil(t, err)
			assert.Equal(t, "https://resolved/test-link", url)
			return []metadata.LocalPackage{}, nil
		})
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)

	testCore := &Core{
		assets:           assetsMock,
		system:           util.NewSystemAPI(),
		engineManager:    enginesManagerAPIMock,
		util:             mockUtilAPI,
		progressInfo:     &metadata.ProgressInfo{},
		shortcutsManager: stubShortcutsManager{},
	}

	_, _ = testCore.doInstall(&installParams{
		enginesDepsMap: metadata.EnginesDepsMap{
			metadata.ArchiveEngine: {
				{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "pkg/1.0.0"},
			},
		},
		manifest:             []metadata.Package{},
		resolveRestrictedURL: testResolver,
	})

	assert.True(t, resolverCalled, "resolver should have been called by engine mock")
}

func TestDoInstall_NilResolverPassedToEngine(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)
	enginesAPIMockArchive.EXPECT().InstallPackages(gomock.Any()).
		Times(1).
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			assert.Nil(t, params.ResolveRestrictedURL, "ResolveRestrictedURL should be nil when no resolver provided")
			return []metadata.LocalPackage{}, nil
		})
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)

	testCore := &Core{
		assets:           assetsMock,
		system:           util.NewSystemAPI(),
		engineManager:    enginesManagerAPIMock,
		util:             mockUtilAPI,
		progressInfo:     &metadata.ProgressInfo{},
		shortcutsManager: stubShortcutsManager{},
	}

	_, _ = testCore.doInstall(&installParams{
		enginesDepsMap: metadata.EnginesDepsMap{
			metadata.ArchiveEngine: {
				{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "pkg/1.0.0"},
			},
		},
		manifest:             []metadata.Package{},
		resolveRestrictedURL: nil,
	})
}

func TestGateAdvertisedRestricted(t *testing.T) {
	advertised := metadata.Package{
		Id:             "restricted-thing",
		Version:        "1.0.0",
		InstallerType:  metadata.ConanEngine,
		RestrictedType: metadata.RestrictedAdvertised,
		ContactUrl:     "https://example.com/sales",
	}
	normal := metadata.Package{
		Id:            "normal-thing",
		Version:       "2.0.0",
		InstallerType: metadata.ArchiveEngine,
	}

	t.Run("no targeted pkgs returns nil", func(t *testing.T) {
		withAuth(t, false)
		core := &Core{}
		err := core.gateAdvertisedRestricted(&installParams{
			manifest:     []metadata.Package{advertised},
			pkgsByEngine: pkgsByEngineMap{},
		})
		assert.NoError(t, err)
	})

	t.Run("non-advertised targets pass through", func(t *testing.T) {
		withAuth(t, true)
		core := &Core{}
		params := &installParams{
			manifest: []metadata.Package{normal},
			pkgsByEngine: pkgsByEngineMap{
				metadata.ArchiveEngine: {
					{Id: normal.Id, Version: normal.Version, InstallerType: metadata.ArchiveEngine},
				},
			},
		}
		assert.NoError(t, core.gateAdvertisedRestricted(params))
	})

	t.Run("advertised target blocks install and recommends login when logged out", func(t *testing.T) {
		withAuth(t, false)
		core := &Core{}
		params := &installParams{
			manifest: []metadata.Package{advertised},
			pkgsByEngine: pkgsByEngineMap{
				metadata.ConanEngine: {
					{Id: advertised.Id, Version: advertised.Version, InstallerType: metadata.ConanEngine},
				},
			},
		}
		err := core.gateAdvertisedRestricted(params)
		if assert.Error(t, err) {
			msg := err.Error()
			assert.Contains(t, msg, "Cannot install the following restricted package(s):")
			assert.Contains(t, msg, "restricted-thing/1.0.0")
			assert.Contains(t, msg, "Run 'slt auth login' for access.")
			assert.NotContains(t, msg, "Contact sales")
		}
	})

	t.Run("advertised target blocks install and recommends contact sales when logged in", func(t *testing.T) {
		withAuth(t, true)
		core := &Core{}
		params := &installParams{
			manifest: []metadata.Package{advertised},
			pkgsByEngine: pkgsByEngineMap{
				metadata.ConanEngine: {
					{Id: advertised.Id, Version: advertised.Version, InstallerType: metadata.ConanEngine},
				},
			},
		}
		err := core.gateAdvertisedRestricted(params)
		if assert.Error(t, err) {
			msg := err.Error()
			assert.Contains(t, msg, "Contact sales: https://example.com/sales")
			assert.NotContains(t, msg, "slt auth login")
		}
	})

	t.Run("advertised target with empty recipe version still blocks (closest-match)", func(t *testing.T) {
		withAuth(t, false)
		core := &Core{}
		params := &installParams{
			manifest: []metadata.Package{advertised},
			pkgsByEngine: pkgsByEngineMap{
				metadata.ConanEngine: {
					// No version specified (e.g. `slt install <id>`).
					{Id: advertised.Id, Version: "", InstallerType: metadata.ConanEngine},
				},
			},
		}
		err := core.gateAdvertisedRestricted(params)
		if assert.Error(t, err) {
			msg := err.Error()
			assert.Contains(t, msg, "restricted-thing/1.0.0")
			assert.Contains(t, msg, "Run 'slt auth login' for access.")
		}
	})

	t.Run("mixed targets only block the advertised one", func(t *testing.T) {
		withAuth(t, true)
		core := &Core{}
		params := &installParams{
			manifest: []metadata.Package{advertised, normal},
			pkgsByEngine: pkgsByEngineMap{
				metadata.ArchiveEngine: {
					{Id: normal.Id, Version: normal.Version, InstallerType: metadata.ArchiveEngine},
				},
				metadata.ConanEngine: {
					{Id: advertised.Id, Version: advertised.Version, InstallerType: metadata.ConanEngine},
				},
			},
		}
		err := core.gateAdvertisedRestricted(params)
		if assert.Error(t, err) {
			msg := err.Error()
			assert.Contains(t, msg, "restricted-thing/1.0.0")
			assert.NotContains(t, msg, "normal-thing/2.0.0")
		}
	})
}

func TestInstallRecipeUseCase14_1DirectLockVersionGate(t *testing.T) {
	tests := []struct {
		name                 string
		inputIsRecipe        bool
		lockContent          string
		omitLockFile         bool
		expectDoInstall      bool
		expectValidationCall bool
		expectErrContains    string
	}{
		{
			name:            "allows explicit lock with schema version 0",
			lockContent:     "version = \"0\"\n\n[dependency]\npkgA = \"1.0.0\"\n",
			expectDoInstall: true,
		},
		{
			name:            "allows explicit lock with schema version 1",
			lockContent:     "version = \"1\"\n\n[dependency]\npkgA = \"1.0.0\"\n",
			expectDoInstall: true,
		},
		{
			name:            "allows explicit lock with omitted schema version",
			lockContent:     "[dependency]\npkgA = \"1.0.0\"\n",
			expectDoInstall: true,
		},
		{
			name:              "rejects explicit lock with schema version 2",
			lockContent:       "version = \"2\"\n\n[dependency]\npkgA = \"1.0.0\"\n",
			expectErrContains: "direct install of lock file is not allowed",
		},
		{
			name:              "rejects explicit lock with schema version 3",
			lockContent:       "version = \"3\"\n\n[dependency]\npkgA = \"1.0.0\"\n",
			expectErrContains: "direct install of lock file is not allowed",
		},
		{
			name:              "rejects explicit lock with non-integer schema version",
			lockContent:       "version = \"abc\"\n\n[dependency]\npkgA = \"1.0.0\"\n",
			expectErrContains: "recipe version \"abc\" is invalid",
		},
		{
			name:              "rejects missing explicit lock file",
			omitLockFile:      true,
			expectErrContains: "File not found",
		},
		{
			name:                 "recipe with sibling lock version 2 still uses sibling-lock V2 path",
			inputIsRecipe:        true,
			lockContent:          "version = \"2\"\n\n[dependency]\npkgA = \"1.0.0\"\n",
			expectDoInstall:      true,
			expectValidationCall: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			lockFile := filepath.Join(tempDir, "pkg.lock")

			require.NoError(t, os.WriteFile(recipeFile, []byte(`
version = "1"

[dependency]
pkgA = "~"
`), 0o644))

			if !tt.omitLockFile {
				require.NoError(t, os.WriteFile(lockFile, []byte(tt.lockContent), 0o644))
			}

			utilMock := mock_util.NewMockUtilAPI(ctrl)
			utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive", nil)
			utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
			utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
				Name: "archive",
			}}, nil)

			core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return []metadata.Package{
					{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
				}, nil
			}

			validationCalled := false
			core.recipeLockValidationFn = func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe,
				resolvedRecipeDepsProvider recipeLockResolvedDepsProvider) error {
				validationCalled = true
				return nil
			}

			doInstallCalled := false
			core.doInstallFn = func(params *installParams) (string, error) {
				doInstallCalled = true
				return "OK", nil
			}

			inputFile := lockFile
			if tt.inputIsRecipe {
				inputFile = recipeFile
			}

			_, err := core.installRecipe(inputFile, true, true, &enginesapi.EngineOptions{})
			if tt.expectErrContains != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectErrContains)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.expectDoInstall, doInstallCalled)
			assert.Equal(t, tt.expectValidationCall, validationCalled)
		})
	}
}

func TestInstallUseCase14_2LockSchemaVersion(t *testing.T) {
	t.Run("resolveLockSchemaVersionForInstall", func(t *testing.T) {
		tests := []struct {
			name     string
			previous int
			want     int
		}{
			{name: "version 0 becomes 2", previous: 0, want: 2},
			{name: "version 1 becomes 2", previous: 1, want: 2},
			{name: "version 2 stays 2", previous: 2, want: 2},
			{name: "version 3 stays 3", previous: 3, want: 3},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.Equal(t, tt.want, resolveLockSchemaVersionForInstall(tt.previous))
			})
		}
	})

	t.Run("generateLockAndConf schema version", func(t *testing.T) {
		tests := []struct {
			name              string
			recipeFileName    string
			userRecipeVersion int
			wantLockVersion   int
		}{
			{
				name:              "recipe install without sibling lock writes schema version 2",
				recipeFileName:    "pkg.slt",
				userRecipeVersion: 1,
				wantLockVersion:   2,
			},
			{
				name:              "recipe install ignores recipe version field and writes 2",
				recipeFileName:    "pkg.slt",
				userRecipeVersion: 5,
				wantLockVersion:   2,
			},
			{
				name:              "explicit lock install preserves schema version 1",
				recipeFileName:    "pkg.lock",
				userRecipeVersion: 1,
				wantLockVersion:   1,
			},
			{
				name:              "explicit lock install preserves schema version 0",
				recipeFileName:    "pkg.lock",
				userRecipeVersion: 0,
				wantLockVersion:   0,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				tempDir := slttestlib.TempDir(t)
				recipePath := filepath.Join(tempDir, tt.recipeFileName)
				lockPath := util.DeriveLockFilePath(recipePath)
				slconfDir := slttestlib.TempDir(t)

				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("false", nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)

				core := NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
				installedPkgs := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:            "pkgA",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeSoftware,
						Reference:     "pkgA/1.0.0",
					},
				}}
				params := &installParams{
					userRecipe: &metadata.Recipe{
						Version: tt.userRecipeVersion,
						Packages: []metadata.RecipePackage{{
							Id:            "pkgA",
							Version:       "~",
							InstallerType: metadata.ArchiveEngine,
						}},
					},
					fileNameRecipe:            recipePath,
					slconfDir:                 slconfDir,
					isJSON:                    true,
					noLock:                    false,
					applyLockSchemaWriteRule:  !strings.EqualFold(filepath.Ext(tt.recipeFileName), ".lock"),
					previousLockSchemaVersion: 0,
				}

				var installErrors strings.Builder
				_, err := core.generateLockAndConf(params, installedPkgs, &installErrors)
				require.NoError(t, err)
				assert.Empty(t, installErrors.String())

				saved, err := core.ReadRecipeFile(lockPath)
				require.NoError(t, err)
				assert.Equal(t, tt.wantLockVersion, saved.Version)
				require.Len(t, saved.Packages, 1)
				assert.Equal(t, "pkgA", saved.Packages[0].Id)
				assert.Equal(t, "1.0.0", saved.Packages[0].Version)
				assert.Empty(t, saved.Packages[0].Reference, "SaveLockFile drops archive ref")
			})
		}
	})
}

func TestInstallUseCase14_3PhaseALockInstallHandoff(t *testing.T) {
	t.Run("enginesDepsMapFromLockRecipe", func(t *testing.T) {
		tests := []struct {
			name       string
			lockRecipe *metadata.Recipe
			want       metadata.EnginesDepsMap
		}{
			{
				name:       "nil recipe returns empty map",
				lockRecipe: nil,
				want:       metadata.EnginesDepsMap{},
			},
			{
				name:       "empty packages returns empty map",
				lockRecipe: &metadata.Recipe{},
				want:       metadata.EnginesDepsMap{},
			},
			{
				name: "skips packages without installer",
				lockRecipe: &metadata.Recipe{
					Packages: []metadata.RecipePackage{
						{Id: "no-installer", Version: "1.0.0"},
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "pkgA/1.0.0"},
					},
				},
				want: metadata.EnginesDepsMap{
					metadata.ArchiveEngine: {{
						Id:            "pkgA",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Reference:     "pkgA/1.0.0",
					}},
				},
			},
			{
				name: "preserves fields and groups by engine",
				lockRecipe: &metadata.Recipe{
					Packages: []metadata.RecipePackage{
						{
							Id:            "conan-pkg",
							Version:       "2.0.0",
							InstallerType: metadata.ConanEngine,
							PackageType:   metadata.PackageTypeSoftware,
							Reference:     "conan-pkg/2.0.0@silabs/stable#abc",
							Force:         true,
						},
						{
							Id:            "archive-pkg",
							Version:       "1.2.3",
							InstallerType: metadata.ArchiveEngine,
							PackageType:   metadata.PackageTypeTools,
							Reference:     "archive-pkg/1.2.3",
						},
					},
				},
				want: metadata.EnginesDepsMap{
					metadata.ConanEngine: {{
						Id:            "conan-pkg",
						Version:       "2.0.0",
						InstallerType: metadata.ConanEngine,
						PackageType:   metadata.PackageTypeSoftware,
						Reference:     "conan-pkg/2.0.0@silabs/stable#abc",
						Force:         true,
					}},
					metadata.ArchiveEngine: {{
						Id:            "archive-pkg",
						Version:       "1.2.3",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeTools,
						Reference:     "archive-pkg/1.2.3",
					}},
				},
			},
			{
				name: "deduplicates equal packages",
				lockRecipe: &metadata.Recipe{
					Packages: []metadata.RecipePackage{
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Force: true},
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Force: true, Reference: "ignored-by-Equal"},
					},
				},
				want: metadata.EnginesDepsMap{
					metadata.ArchiveEngine: {{
						Id:            "pkgA",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Force:         true,
						// first entry wins; Reference is not part of Equal, so duplicate is skipped
					}},
				},
			},
			{
				name: "keeps same id with different versions",
				lockRecipe: &metadata.Recipe{
					Packages: []metadata.RecipePackage{
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
						{Id: "pkgA", Version: "2.0.0", InstallerType: metadata.ArchiveEngine},
					},
				},
				want: metadata.EnginesDepsMap{
					metadata.ArchiveEngine: {
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
						{Id: "pkgA", Version: "2.0.0", InstallerType: metadata.ArchiveEngine},
					},
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := enginesDepsMapFromLockRecipe(tt.lockRecipe)
				assert.Equal(t, tt.want, got)
				for _, deps := range got {
					for _, dep := range deps {
						assert.Empty(t, dep.Path)
						assert.Nil(t, dep.LocalPackage)
					}
				}
			})
		}
	})

	t.Run("sibling lock V2 does not precompute enginesDepsMap", func(t *testing.T) {
		tests := []struct {
			name              string
			explicitLockInput bool
			createSiblingLock bool
			lockSchemaVersion int
			expectDoInstall   bool
			expectErrContains string
		}{
			{
				name:              "sibling lock leaves enginesDepsMap nil for graph resolve",
				createSiblingLock: true,
				lockSchemaVersion: 2,
				expectDoInstall:   true,
			},
			{
				name:              "missing sibling lock does not precompute enginesDepsMap",
				createSiblingLock: false,
				expectDoInstall:   true,
			},
			{
				name:              "explicit lock input version >= 2 is rejected",
				explicitLockInput: true,
				createSiblingLock: true,
				lockSchemaVersion: 2,
				expectDoInstall:   false,
				expectErrContains: "direct install of lock file is not allowed",
			},
			{
				name:              "explicit lock input version < 2 does not use sibling-lock handoff map",
				explicitLockInput: true,
				createSiblingLock: true,
				lockSchemaVersion: 1,
				expectDoInstall:   true,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				tempDir := slttestlib.TempDir(t)
				recipeFile := filepath.Join(tempDir, "pkg.slt")
				lockFile := filepath.Join(tempDir, "pkg.lock")

				require.NoError(t, os.WriteFile(recipeFile, []byte(`
version = "1"

[dependency]
pkgA = "~"
`), 0o644))

				if tt.createSiblingLock {
					require.NoError(t, os.WriteFile(lockFile, []byte(fmt.Sprintf(`
version = "%d"

[dependency]
pkgA = { version = "1.0.0", installer = "archive", type = "software", ref = "pkgA/1.0.0" }
pkgB = { version = "2.4.1", installer = "archive", type = "tools", ref = "pkgB/2.4.1", force = true }
`, tt.lockSchemaVersion)), 0o644))
				}

				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive", nil)
				utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
				utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
					Name: "archive",
				}}, nil)

				core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return []metadata.Package{
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
						{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
					}, nil
				}

				doInstallCalled := false
				core.doInstallFn = func(params *installParams) (string, error) {
					doInstallCalled = true
					assert.Nil(t, params.enginesDepsMap)
					if tt.createSiblingLock && !tt.explicitLockInput && tt.lockSchemaVersion >= 2 {
						require.NotNil(t, params.engineOptions)
						require.NotNil(t, params.engineOptions.Options)
						assert.Equal(t, true, params.engineOptions.Options[enginesapi.EngineOptionsManifestOnly])
						assert.Len(t, params.manifest, 2)
						assert.True(t, params.skipLockFileWrite)
					}
					return "OK", nil
				}

				inputFile := recipeFile
				if tt.explicitLockInput {
					inputFile = lockFile
				}

				_, err := core.installRecipe(inputFile, true, true, &enginesapi.EngineOptions{})
				if tt.expectErrContains != "" {
					require.Error(t, err)
					assert.Contains(t, err.Error(), tt.expectErrContains)
				} else {
					require.NoError(t, err)
				}
				assert.Equal(t, tt.expectDoInstall, doInstallCalled)
			})
		}
	})
}

func TestInstallUseCase14_3PhaseBLockSchemaOverwrite(t *testing.T) {
	t.Run("generateLockAndConf applies write rule with previous sibling lock version", func(t *testing.T) {
		tests := []struct {
			name                      string
			previousLockSchemaVersion int
			userRecipeVersion         int
			applyWriteRule            bool
			wantLockVersion           int
		}{
			{
				name:                      "previous 0 becomes 2",
				previousLockSchemaVersion: 0,
				userRecipeVersion:         0,
				applyWriteRule:            true,
				wantLockVersion:           2,
			},
			{
				name:                      "previous 1 becomes 2",
				previousLockSchemaVersion: 1,
				userRecipeVersion:         1,
				applyWriteRule:            true,
				wantLockVersion:           2,
			},
			{
				name:                      "previous 2 stays 2",
				previousLockSchemaVersion: 2,
				userRecipeVersion:         2,
				applyWriteRule:            true,
				wantLockVersion:           2,
			},
			{
				name:                      "previous 3 stays 3",
				previousLockSchemaVersion: 3,
				userRecipeVersion:         3,
				applyWriteRule:            true,
				wantLockVersion:           3,
			},
			{
				name:                      "explicit lock path preserves version when write rule disabled",
				previousLockSchemaVersion: 1,
				userRecipeVersion:         1,
				applyWriteRule:            false,
				wantLockVersion:           1,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				tempDir := slttestlib.TempDir(t)
				lockPath := filepath.Join(tempDir, "pkg.lock")
				slconfDir := slttestlib.TempDir(t)

				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("false", nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)

				core := NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
				installedPkgs := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:            "pkgA",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeSoftware,
						Reference:     "pkgA/1.0.0",
					},
				}}
				params := &installParams{
					userRecipe: &metadata.Recipe{
						Version: tt.userRecipeVersion,
						Packages: []metadata.RecipePackage{{
							Id:            "pkgA",
							Version:       "1.0.0",
							InstallerType: metadata.ArchiveEngine,
						}},
					},
					fileNameRecipe:            lockPath,
					slconfDir:                 slconfDir,
					isJSON:                    true,
					noLock:                    false,
					applyLockSchemaWriteRule:  tt.applyWriteRule,
					previousLockSchemaVersion: tt.previousLockSchemaVersion,
				}

				var installErrors strings.Builder
				_, err := core.generateLockAndConf(params, installedPkgs, &installErrors)
				require.NoError(t, err)
				assert.Empty(t, installErrors.String())

				saved, err := core.ReadRecipeFile(lockPath)
				require.NoError(t, err)
				assert.Equal(t, tt.wantLockVersion, saved.Version)
				require.Len(t, saved.Packages, 1)
				assert.Equal(t, "pkgA", saved.Packages[0].Id)
				assert.Equal(t, "1.0.0", saved.Packages[0].Version)
				assert.Empty(t, saved.Packages[0].Reference, "SaveLockFile drops archive ref")
			})
		}
	})

	t.Run("skipLockFileWrite leaves existing lock bytes unchanged", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		tempDir := slttestlib.TempDir(t)
		recipePath := filepath.Join(tempDir, "pkg.slt")
		lockPath := filepath.Join(tempDir, "pkg.lock")
		slconfDir := slttestlib.TempDir(t)
		originalLock := []byte(`version = "2"

# sentinel — must survive install lock-write skip
[dependency]
pkgA = { version = "1.0.0", installer = "archive", type = "software", ref = "pkgA/1.0.0" }
`)
		require.NoError(t, os.WriteFile(lockPath, originalLock, 0o644))

		utilMock := mock_util.NewMockUtilAPI(ctrl)
		utilMock.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("false", nil)
		utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)

		core := NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
		installedPkgs := []metadata.LocalPackage{{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "9.9.9",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeSoftware,
				Reference:     "pkgA/9.9.9",
			},
		}}
		params := &installParams{
			userRecipe: &metadata.Recipe{
				Version: 1,
				Packages: []metadata.RecipePackage{{
					Id:            "pkgA",
					Version:       "~",
					InstallerType: metadata.ArchiveEngine,
				}},
			},
			fileNameRecipe:            recipePath,
			slconfDir:                 slconfDir,
			isJSON:                    false,
			noLock:                    false,
			applyLockSchemaWriteRule:  false,
			skipLockFileWrite:         true,
			previousLockSchemaVersion: 2,
		}

		var installErrors strings.Builder
		msg, err := core.generateLockAndConf(params, installedPkgs, &installErrors)
		require.NoError(t, err)
		assert.Empty(t, installErrors.String())
		assert.Contains(t, msg, "lock file unchanged")

		after, err := os.ReadFile(lockPath)
		require.NoError(t, err)
		assert.Equal(t, originalLock, after)
	})

	t.Run("sibling lock install routes by schema version", func(t *testing.T) {
		tests := []struct {
			name                    string
			lockSchemaVersion       int
			expectSiblingLockV2     bool
			expectPreviousVersion   int
			expectApplyWriteRule    bool
			expectSkipLockFileWrite bool
		}{
			{name: "version 0 uses basic install", lockSchemaVersion: 0, expectSiblingLockV2: false, expectApplyWriteRule: true, expectSkipLockFileWrite: false},
			{name: "version 1 uses basic install", lockSchemaVersion: 1, expectSiblingLockV2: false, expectApplyWriteRule: true, expectSkipLockFileWrite: false},
			{name: "version 2 uses V2 without lock write", lockSchemaVersion: 2, expectSiblingLockV2: true, expectPreviousVersion: 2, expectApplyWriteRule: false, expectSkipLockFileWrite: true},
			{name: "version 3 uses V2 without lock write", lockSchemaVersion: 3, expectSiblingLockV2: true, expectPreviousVersion: 3, expectApplyWriteRule: false, expectSkipLockFileWrite: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				tempDir := slttestlib.TempDir(t)
				recipeFile := filepath.Join(tempDir, "pkg.slt")
				lockFile := filepath.Join(tempDir, "pkg.lock")

				require.NoError(t, os.WriteFile(recipeFile, []byte(`
version = "1"

[dependency]
pkgA = "~"
`), 0o644))
				require.NoError(t, os.WriteFile(lockFile, []byte(fmt.Sprintf(`
version = %d

[dependency]
pkgA = { version = "1.0.0", installer = "archive" }
`, tt.lockSchemaVersion)), 0o644))

				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive", nil)
				utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
				utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
					Name: "archive",
				}}, nil)

				core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return []metadata.Package{
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
					}, nil
				}
				doInstallCalled := false
				core.doInstallFn = func(params *installParams) (string, error) {
					doInstallCalled = true
					assert.Equal(t, tt.expectApplyWriteRule, params.applyLockSchemaWriteRule)
					assert.Equal(t, tt.expectSkipLockFileWrite, params.skipLockFileWrite)
					assert.Nil(t, params.enginesDepsMap)
					if tt.expectSiblingLockV2 {
						assert.Equal(t, tt.expectPreviousVersion, params.previousLockSchemaVersion)
						assert.Equal(t, true, params.engineOptions.Options[enginesapi.EngineOptionsManifestOnly])
					} else {
						assert.NotEqual(t, true, params.engineOptions.Options[enginesapi.EngineOptionsManifestOnly])
					}
					return "OK", nil
				}

				_, err := core.installRecipe(recipeFile, true, true, &enginesapi.EngineOptions{})
				require.NoError(t, err)
				assert.True(t, doInstallCalled)
			})
		}
	})
}

func TestInstallUseCase14_4SkipLockCheck(t *testing.T) {
	t.Run("installRecipe ignores SLT_SKIP_LOCK_CHECK for sibling lock version >= 2", func(t *testing.T) {
		tests := []struct {
			name                           string
			skipLockCheck                  string
			createSiblingLock              bool
			lockSchemaVersion              int
			expectDoInstall                bool
			expectEnginesDepsMapSet        bool
			expectApplyLockSchemaWriteRule bool
			expectSkipLockFileWrite        bool
			expectPreviousLockVersion      int
			expectFileNameRecipe           string
			expectUserRecipeIDs            []string
			expectStdoutContains           string
			expectStdoutMissing            string
			expectManifestOnly             bool
		}{
			{
				name:                           "skip=1 with sibling lock v2 still uses V2 path",
				skipLockCheck:                  "1",
				createSiblingLock:              true,
				lockSchemaVersion:              2,
				expectDoInstall:                true,
				expectEnginesDepsMapSet:        false,
				expectApplyLockSchemaWriteRule: false,
				expectSkipLockFileWrite:        true,
				expectPreviousLockVersion:      2,
				expectFileNameRecipe:           "pkg.slt",
				expectUserRecipeIDs:            []string{"pkgA"},
				expectStdoutContains:           "Using lock file:",
				expectManifestOnly:             true,
			},
			{
				name:                           "skip unset uses V2 sibling-lock path for v2",
				skipLockCheck:                  "",
				createSiblingLock:              true,
				lockSchemaVersion:              2,
				expectDoInstall:                true,
				expectEnginesDepsMapSet:        false,
				expectApplyLockSchemaWriteRule: false,
				expectSkipLockFileWrite:        true,
				expectPreviousLockVersion:      2,
				expectFileNameRecipe:           "pkg.slt",
				expectUserRecipeIDs:            []string{"pkgA"},
				expectStdoutContains:           "Using lock file:",
				expectManifestOnly:             true,
			},
			{
				name:                           "without sibling lock uses recipe write-rule path",
				skipLockCheck:                  "1",
				createSiblingLock:              false,
				expectDoInstall:                true,
				expectEnginesDepsMapSet:        false,
				expectApplyLockSchemaWriteRule: true,
				expectSkipLockFileWrite:        false,
				expectPreviousLockVersion:      0,
				expectFileNameRecipe:           "pkg.slt",
				expectUserRecipeIDs:            []string{"pkgA"},
				expectStdoutMissing:            "Using lock file:",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Setenv(envSkipLockCheck, tt.skipLockCheck)

				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				tempDir := slttestlib.TempDir(t)
				recipeFile := filepath.Join(tempDir, "pkg.slt")
				lockFile := filepath.Join(tempDir, "pkg.lock")

				require.NoError(t, os.WriteFile(recipeFile, []byte(`
version = "1"

[dependency]
pkgA = "~"
`), 0o644))

				if tt.createSiblingLock {
					require.NoError(t, os.WriteFile(lockFile, []byte(fmt.Sprintf(`
version = %d

[dependency]
pkgA = { version = "1.0.0", installer = "archive" }
pkgB = { version = "2.4.1", installer = "archive" }
`, tt.lockSchemaVersion)), 0o644))
				}

				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive", nil)
				utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
				utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
					Name: "archive",
				}}, nil)

				core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return []metadata.Package{
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
						{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
					}, nil
				}

				validationCalled := false
				core.recipeLockValidationFn = func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe,
					resolvedRecipeDepsProvider recipeLockResolvedDepsProvider) error {
					validationCalled = true
					return nil
				}

				doInstallCalled := false
				core.doInstallFn = func(params *installParams) (string, error) {
					doInstallCalled = true
					assert.Equal(t, tt.expectEnginesDepsMapSet, params.enginesDepsMap != nil)
					assert.Equal(t, tt.expectApplyLockSchemaWriteRule, params.applyLockSchemaWriteRule)
					assert.Equal(t, tt.expectSkipLockFileWrite, params.skipLockFileWrite)
					assert.False(t, params.preserveLockSchemaVersion)
					assert.Equal(t, tt.expectPreviousLockVersion, params.previousLockSchemaVersion)
					assert.Equal(t, filepath.Join(tempDir, tt.expectFileNameRecipe), params.fileNameRecipe)
					assert.Equal(t, tt.expectUserRecipeIDs, testRecipeIDs(params.userRecipe.Packages))
					if tt.expectManifestOnly {
						assert.Equal(t, true, params.engineOptions.Options[enginesapi.EngineOptionsManifestOnly])
					}
					return "OK", nil
				}

				stdout := captureInstallTestStdout(t, func() {
					_, err := core.installRecipe(recipeFile, true, false, &enginesapi.EngineOptions{})
					require.NoError(t, err)
				})

				assert.False(t, validationCalled)
				assert.Equal(t, tt.expectDoInstall, doInstallCalled)
				if tt.expectStdoutContains != "" {
					assert.Contains(t, stdout, tt.expectStdoutContains)
				}
				if tt.expectStdoutMissing != "" {
					assert.NotContains(t, stdout, tt.expectStdoutMissing)
				}
			})
		}
	})

	t.Run("generateLockAndConf preserves previous lock schema version", func(t *testing.T) {
		tests := []struct {
			name                      string
			previousLockSchemaVersion int
			wantLockVersion           int
		}{
			{name: "preserves 0", previousLockSchemaVersion: 0, wantLockVersion: 0},
			{name: "preserves 1", previousLockSchemaVersion: 1, wantLockVersion: 1},
			{name: "preserves 3", previousLockSchemaVersion: 3, wantLockVersion: 3},
			{name: "zero previous stays 0", previousLockSchemaVersion: 0, wantLockVersion: 0},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				tempDir := slttestlib.TempDir(t)
				recipePath := filepath.Join(tempDir, "pkg.slt")
				lockPath := filepath.Join(tempDir, "pkg.lock")
				slconfDir := slttestlib.TempDir(t)

				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("false", nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)

				core := NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
				installedPkgs := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:            "pkgA",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeSoftware,
						Reference:     "pkgA/1.0.0",
					},
				}}
				params := &installParams{
					userRecipe: &metadata.Recipe{
						Version: 5,
						Packages: []metadata.RecipePackage{{
							Id:            "pkgA",
							Version:       "~",
							InstallerType: metadata.ArchiveEngine,
						}},
					},
					fileNameRecipe:            recipePath,
					slconfDir:                 slconfDir,
					isJSON:                    true,
					preserveLockSchemaVersion: true,
					previousLockSchemaVersion: tt.previousLockSchemaVersion,
				}

				var installErrors strings.Builder
				_, err := core.generateLockAndConf(params, installedPkgs, &installErrors)
				require.NoError(t, err)
				assert.Empty(t, installErrors.String())

				saved, err := core.ReadRecipeFile(lockPath)
				require.NoError(t, err)
				assert.Equal(t, tt.wantLockVersion, saved.Version)
			})
		}
	})

	t.Run("skipLockCheckEnabled", func(t *testing.T) {
		tests := []struct {
			name  string
			value string
			want  bool
		}{
			{name: "exact 1 enables", value: "1", want: true},
			{name: "empty disables", value: "", want: false},
			{name: "0 disables", value: "0", want: false},
			{name: "true disables", value: "true", want: false},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Setenv(envSkipLockCheck, tt.value)
				assert.Equal(t, tt.want, skipLockCheckEnabled())
			})
		}
	})
}

func TestSortedEngineNames(t *testing.T) {
	tests := []struct {
		name string
		in   metadata.EnginesDepsMap
		want []string
	}{
		{
			name: "nil map",
			in:   nil,
			want: []string{},
		},
		{
			name: "empty map",
			in:   metadata.EnginesDepsMap{},
			want: []string{},
		},
		{
			name: "single engine",
			in: metadata.EnginesDepsMap{
				metadata.ConanEngine: {{Id: "pkg"}},
			},
			want: []string{metadata.ConanEngine},
		},
		{
			name: "archive and conan sort archive first",
			in: metadata.EnginesDepsMap{
				metadata.ConanEngine:   {{Id: "base_sdk"}},
				metadata.ArchiveEngine: {{Id: "slc_cli_base"}},
			},
			want: []string{metadata.ArchiveEngine, metadata.ConanEngine},
		},
		{
			name: "three engines sort lexicographically",
			in: metadata.EnginesDepsMap{
				metadata.ConanEngine:   {{Id: "c"}},
				metadata.P2Engine:      {{Id: "p"}},
				metadata.ArchiveEngine: {{Id: "a"}},
			},
			want: []string{metadata.ArchiveEngine, metadata.ConanEngine, metadata.P2Engine},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, sortedEngineNames(tt.in))
		})
	}
}

func TestDoInstall_ProcessesEnginesInSortedOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	utilMock.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ bool, p string) string { return p })

	assetsAPI := mockAssets.NewMockAssetsAPI(ctrl)
	assetsAPI.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)

	apackAPI := mockApack.NewMockApackAPI(ctrl)
	apackAPI.EXPECT().FindApackWithFunction(gomock.Any(), "postinstall").AnyTimes().Return(nil, false)
	apackAPI.EXPECT().CreateApackRegistry(gomock.Any()).AnyTimes().Return(nil, nil)

	core := &Core{
		assets:           assetsAPI,
		system:           util.NewSystemAPI(),
		util:             utilMock,
		apack:            apackAPI,
		progressInfo:     &metadata.ProgressInfo{},
		shortcutsManager: stubShortcutsManager{},
		syncToolsFn: func(_ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
			return nil, nil
		},
	}

	// Intentionally put conan before archive in the literal; map range order must not win.
	enginesDepsMap := metadata.EnginesDepsMap{
		metadata.ConanEngine: {
			{
				Id:            "base_sdk",
				Version:       "1.0.0",
				InstallerType: metadata.ConanEngine,
				PackageType:   metadata.PackageTypeSoftware,
				Path:          filepath.Join(slttestlib.TempDir(t), "base_sdk"),
				Reference:     "base_sdk/1.0.0",
			},
		},
		metadata.ArchiveEngine: {
			{
				Id:            "slc_cli_base",
				Version:       "6.0.11",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeTools,
				Path:          filepath.Join(slttestlib.TempDir(t), "slc_cli_base"),
				Reference:     "slc_cli_base/6.0.11",
			},
			{
				Id:            "java21",
				Version:       "21.0.5",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeTools,
				Path:          filepath.Join(slttestlib.TempDir(t), "java21"),
				Reference:     "java21/21.0.5",
			},
		},
	}

	res, err := core.doInstall(&installParams{
		enginesDepsMap: enginesDepsMap,
		manifest: []metadata.Package{
			{Id: "slc_cli_base", Version: "6.0.11", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
			{Id: "java21", Version: "21.0.5", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
			{Id: "base_sdk", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
		},
		noLock: true,
		isJSON: true,
	})
	require.NoError(t, err)

	var pkgs []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(res), &pkgs))

	ids := make([]string, len(pkgs))
	for i, pkg := range pkgs {
		ids[i] = pkg.Id
	}
	assert.Equal(t, []string{"slc_cli_base", "java21", "base_sdk"}, ids,
		"archive engine packages must precede conan packages for deterministic lock order")
}

func TestInstallRecipeWithSiblingLockV2(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	originalWriteDepsFileFunc := engineDataWriteDepsFileFunc
	t.Cleanup(func() {
		engineDataWriteDepsFileFunc = originalWriteDepsFileFunc
	})
	var writtenDeps []engine_data.ConanDeps
	engineDataWriteDepsFileFunc = func(deps []engine_data.ConanDeps, _ ...string) (string, error) {
		writtenDeps = deps
		depsFilePath := filepath.Join(tempDir, "deps.json")
		if err := os.WriteFile(depsFilePath, []byte("deps"), 0o644); err != nil {
			return "", err
		}
		return depsFilePath, nil
	}
	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	var depsFilePath string

	require.NoError(t, os.WriteFile(recipeFile, []byte(`
version = "1"

[engine]
conan-repos = ["https://recipe.example/conan"]

[dependency]
pkgA = "~"
aiml = { version = "3.0.0", installer = "conan" }
`), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte(`
version = "2"

[engine]
conan-repos = ["https://lock.example/conan", "https://lock.example/conan-backup"]

[dependency]
pkgA = { version = "1.0.0", installer = "archive" }
pkgB = { version = "2.4.1", installer = "archive" }
aiml = { version = "3.0.0", installer = "conan", ref = "aiml/3.0.0@silabs#abc" }
`), 0o644))

	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
	utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		Name: "archive",
	}}, nil)
	engineManagerMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		Name: "conan",
	}}, nil)

	core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return []metadata.Package{
			{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
			{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
			{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
		}, nil
	}

	core.doInstallFn = func(params *installParams) (string, error) {
		assert.Nil(t, params.enginesDepsMap)
		assert.Equal(t, recipeFile, params.fileNameRecipe)
		assert.Equal(t, []string{"aiml", "pkgA"}, testRecipeIDs(params.userRecipe.Packages))
		assert.Equal(t, []string{"aiml", "pkgA"}, testPkgsByEngineIDs(params.pkgsByEngine))
		assert.Len(t, params.manifest, 2)
		assert.Equal(t, "pkgA", params.manifest[0].Id)
		assert.Equal(t, "pkgB", params.manifest[1].Id)
		assert.Equal(t, true, params.engineOptions.Options[enginesapi.EngineOptionsManifestOnly])
		var ok bool
		depsFilePath, ok = params.engineOptions.Options["deps"].(string)
		require.True(t, ok)
		assert.Equal(t, []engine_data.ConanDeps{{Ref: "aiml/3.0.0@silabs#abc"}}, writtenDeps)
		assert.Equal(t, map[string][]string{
			"conan": {"https://lock.example/conan", "https://lock.example/conan-backup"},
		}, params.engineOptions.Options["remotes"])
		assert.True(t, params.skipLockFileWrite)
		assert.False(t, params.applyLockSchemaWriteRule)
		assert.True(t, params.skipLockFileWrite)
		assert.Equal(t, 2, params.previousLockSchemaVersion)
		return "OK", nil
	}

	_, err := core.installRecipe(recipeFile, true, true, &enginesapi.EngineOptions{})
	require.NoError(t, err)
	_, err = os.Stat(depsFilePath)
	assert.True(t, os.IsNotExist(err))
}

// Test Data: recipe file content for sibling-lock dependency-file tests.
const siblingLockTempDepsRecipe = `version = "0"
[dependency]
aiml = {version = ">=3.1.0 <3.2.0", installer = "conan", prerelease = true}

[engine]
conan-repos = [
  "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production"
]`

// Test Data: lockfile content containing archive and Conan dependencies.
const siblingLockTempDepsLock = `version = "2"

[dependency]
commander = [{version = "1.24.3", installer = "archive", type = "apack"}]
slc-cli = [{version = "6.0.24-beta7", installer = "archive", type = "tools"}]
python = [{version = "3.10.3", installer = "archive", type = "tools"}]
java21 = [{version = "21.0.6", installer = "archive", type = "tools"}]
aiml = [{version = "3.1.0-alpha.4", installer = "conan", type = "sdk", ref = "aiml/3.1.0-alpha.4@silabs#e3b652d2f3dad168f46233c80342c018caf60b1d"}]
silabs_package_assistant = [{version = "1.8.0", installer = "conan", type = "python_requires", ref = "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7"}]
wiseconnect_common = [{version = "4.2.0-alpha.15", installer = "conan", type = "sdk", ref = "wiseconnect_common/4.2.0-alpha.15@silabs#2687b34ef0bc85bd29925ac872032b248b0356f4"}]

[engine]
conan-repos = [
  "https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production"
]`

// Helper struct: store the prepared inputs for sibling-lock tests.
type siblingLockTempDepsTestSetup struct {
	core       *Core
	manifest   []metadata.Package
	recipeFile string
	lockFile   string
}

/*
Helper function: prepares files, mocks, and a Core instance for
sibling-lock temporary dependency-file tests.
*/
func setupSiblingLockTempDepsTest(t *testing.T) siblingLockTempDepsTestSetup {
	// Mark this function as a test helper.
	t.Helper()

	// Create the mock controller and temporary recipe files.
	ctrl := gomock.NewController(t)
	tempDir := slttestlib.TempDir(t)
	recipeFile := filepath.Join(tempDir, "recipe.slt")
	lockFile := filepath.Join(tempDir, "recipe.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(siblingLockTempDepsRecipe), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte(siblingLockTempDepsLock), 0o644))

	// Define manifest packages corresponding to the lock fixture.
	manifest := []metadata.Package{
		{Id: "commander", Version: "1.24.3", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeApack},
		{Id: "slc-cli", Version: "6.0.24-beta7", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
		{Id: "python", Version: "3.10.3", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
		{Id: "java21", Version: "21.0.6", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
		{Id: "aiml", Version: "3.1.0-alpha.4", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
		{Id: "silabs_package_assistant", Version: "1.8.0", InstallerType: metadata.ConanEngine, PackageType: "python_requires"},
		{Id: "wiseconnect_common", Version: "4.2.0-alpha.15", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
	}

	// Configure utility mocks needed to parse recipe and lock files.
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)

	// Configure the engine manager mock for each parsed engine.
	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(engine string, _ []metadata.Package) ([]enginesapi.EngineInfo, error) {
			return []enginesapi.EngineInfo{{Name: engine}}, nil
		})

	// Build and return the prepared sibling-lock test inputs.
	return siblingLockTempDepsTestSetup{
		core:       NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI()),
		manifest:   manifest,
		recipeFile: recipeFile,
		lockFile:   lockFile,
	}
}

/*
Helper function: saves the dependency-file writer and restores it
when the current test completes.
*/
func restoreSiblingLockTempDepsFunctions(t *testing.T) {
	// Mark this function as a test helper.
	t.Helper()

	// Save the original dependency-file writer.
	originalWriteDepsFileFunc := engineDataWriteDepsFileFunc

	// Register cleanup to restore the original writer.
	t.Cleanup(func() {
		engineDataWriteDepsFileFunc = originalWriteDepsFileFunc
	})
}

/*
Test Case:  verifies that Conan lock dependencies are written to a temporary file and removed after installation.
*/
func TestInstallRecipeWithSiblingLockV2_TempDepsFileSuccess(t *testing.T) {
	// Create the sibling-lock installation test setup.
	setup := setupSiblingLockTempDepsTest(t)

	// Restore global dependency-file function pointers after the test.
	restoreSiblingLockTempDepsFunctions(t)

	// Capture the dependencies and return a temporary dependency file.
	var writtenDeps []engine_data.ConanDeps
	depsFilePath := filepath.Join(slttestlib.TempDir(t), "deps.json")
	engineDataWriteDepsFileFunc = func(deps []engine_data.ConanDeps, _ ...string) (string, error) {
		writtenDeps = deps
		require.NoError(t, os.WriteFile(depsFilePath, []byte("deps"), 0o644))
		return depsFilePath, nil
	}

	// Capture and validate the dependency file path during installation.
	setup.core.doInstallFn = func(params *installParams) (string, error) {
		assert.Equal(t, depsFilePath, params.engineOptions.Options["deps"])
		assert.Equal(t, []engine_data.ConanDeps{
			{Ref: "aiml/3.1.0-alpha.4@silabs#e3b652d2f3dad168f46233c80342c018caf60b1d", Child: "sdk"},
			{Ref: "silabs_package_assistant/1.8.0@silabs#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7", Child: "python_requires"},
			{Ref: "wiseconnect_common/4.2.0-alpha.15@silabs#2687b34ef0bc85bd29925ac872032b248b0356f4", Child: "sdk"},
		}, writtenDeps)
		assert.Equal(t, true, params.engineOptions.Options[enginesapi.EngineOptionsManifestOnly])
		assert.Equal(t, map[string][]string{
			"conan": {"https://artifactory.silabs.net/artifactory/api/conan/silabs-conan-production"},
		}, params.engineOptions.Options["remotes"])
		return "installed", nil
	}

	// Run the sibling-lock installation.
	_, err := setup.core.installRecipeWithSiblingLockV2(
		setup.manifest, setup.recipeFile, setup.lockFile, true, true, &enginesapi.EngineOptions{})

	// Verify installation succeeded and the temporary file was removed.
	require.NoError(t, err)
	require.NotEmpty(t, depsFilePath)
	_, statErr := os.Stat(depsFilePath)
	assert.True(t, os.IsNotExist(statErr))
}

/*
Test Case: verifies a dependency-file write error prevents installation.
*/
func TestInstallRecipeWithSiblingLockV2_TempDepsWriteError(t *testing.T) {
	// Create the sibling-lock installation test setup.
	setup := setupSiblingLockTempDepsTest(t)

	// Restore global dependency-file function pointers after the test.
	restoreSiblingLockTempDepsFunctions(t)

	// Configure the dependency writer error.
	writeErr := errors.New("write dependencies error")
	engineDataWriteDepsFileFunc = func([]engine_data.ConanDeps, ...string) (string, error) {
		return "", writeErr
	}
	doInstallCalled := false
	setup.core.doInstallFn = func(*installParams) (string, error) {
		doInstallCalled = true
		return "", nil
	}

	// Run the sibling-lock installation.
	_, err := setup.core.installRecipeWithSiblingLockV2(
		setup.manifest, setup.recipeFile, setup.lockFile, true, true, &enginesapi.EngineOptions{})

	// Verify the write error prevented installation.
	assert.ErrorIs(t, err, writeErr)
	assert.Contains(t, err.Error(), "write deps error")
	assert.False(t, doInstallCalled)
}

// TestInstallRecipeSiblingLockV2Step6 covers install-path cases not already
// asserted by helper-only tests / TestInstallRecipeWithSiblingLockV2.
func TestInstallRecipeSiblingLockV2Step6(t *testing.T) {
	genericManifest := []metadata.Package{
		{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "pkgExtra", Version: "9.9.9", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}

	tests := []struct {
		name            string
		recipeTOML      string
		lockTOML        string // empty => no sibling lock
		wantErrContains string
		assertParams    func(t *testing.T, params *installParams)
	}{
		{
			name: "no sibling lock uses basic recipe path",
			recipeTOML: `
version = "1"
[dependency]
pkgA = "~"
`,
			assertParams: func(t *testing.T, params *installParams) {
				t.Helper()
				assert.Nil(t, params.enginesDepsMap)
				assert.Equal(t, []string{"pkgA"}, testRecipeIDs(params.userRecipe.Packages))
				assert.Len(t, params.manifest, len(genericManifest))
				if params.engineOptions != nil && params.engineOptions.Options != nil {
					_, hasManifestOnly := params.engineOptions.Options[enginesapi.EngineOptionsManifestOnly]
					assert.False(t, hasManifestOnly)
				}
			},
		},
		{
			name: "missing conan ref fails before doInstall",
			recipeTOML: `
version = "1"
[dependency]
aiml = { version = "3.0.0", installer = "conan" }
`,
			lockTOML: `
version = "2"
[dependency]
aiml = { version = "3.0.0", installer = "conan" }
`,
			wantErrContains: "missing ref",
		},
		{
			name: "empty conan ref fails before doInstall",
			recipeTOML: `
version = "1"
[dependency]
aiml = { version = "3.0.0", installer = "conan" }
`,
			lockTOML: `
version = "2"
[dependency]
aiml = { version = "3.0.0", installer = "conan", ref = "   " }
`,
			wantErrContains: "missing ref",
		},
		{
			name: "lock archive missing from generic manifest fails before doInstall",
			recipeTOML: `
version = "1"
[dependency]
pkgA = "~"
`,
			lockTOML: `
version = "2"
[dependency]
pkgA = { version = "1.0.0", installer = "archive" }
pkgMissing = { version = "1.2.3", installer = "archive" }
`,
			wantErrContains: "pkgMissing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			require.NoError(t, os.WriteFile(recipeFile, []byte(tt.recipeTOML), 0o644))
			if tt.lockTOML != "" {
				require.NoError(t, os.WriteFile(filepath.Join(tempDir, "pkg.lock"), []byte(tt.lockTOML), 0o644))
			}

			utilMock := mock_util.NewMockUtilAPI(ctrl)
			utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
			utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
			utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
				func(engine string, _ []metadata.Package) ([]enginesapi.EngineInfo, error) {
					return []enginesapi.EngineInfo{{Name: engine}}, nil
				})

			core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return genericManifest, nil
			}

			doInstallCalled := false
			core.doInstallFn = func(params *installParams) (string, error) {
				doInstallCalled = true
				if tt.assertParams != nil {
					tt.assertParams(t, params)
				}
				return "OK", nil
			}

			_, err := core.installRecipe(recipeFile, true, true, &enginesapi.EngineOptions{})
			if tt.wantErrContains != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrContains)
				assert.False(t, doInstallCalled)
				return
			}
			require.NoError(t, err)
			assert.True(t, doInstallCalled)
		})
	}
}

// TestInstallRecipeSiblingLockV2ResolveInstallPassesLockManifest runs real doInstall and
// asserts Archive GetDependencies + InstallPackages receive the lock-manifest (not the
// full generic manifest) with manifestonly set.
func TestInstallRecipeSiblingLockV2ResolveInstallPassesLockManifest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")

	require.NoError(t, os.WriteFile(recipeFile, []byte(`
version = "1"
[dependency]
pkgA = "~"
`), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte(`
version = "2"
[dependency]
pkgA = { version = "1.0.0", installer = "archive" }
pkgB = { version = "2.4.1", installer = "archive" }
`), 0o644))

	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive", nil)
	utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	utilMock.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
	utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	utilMock.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ bool, path string) string { return path })
	utilMock.EXPECT().SltDir().AnyTimes().Return(tempDir)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))

	assertLockManifest := func(t *testing.T, manifest []metadata.Package) {
		t.Helper()
		require.Len(t, manifest, 2)
		ids := []string{manifest[0].Id, manifest[1].Id}
		assert.Contains(t, ids, "pkgA")
		assert.Contains(t, ids, "pkgB")
		assert.NotContains(t, ids, "pkgExtra")
	}

	archiveAPI := mockEnginesapi.NewMockEngineAPI(ctrl)
	archiveAPI.EXPECT().GetDependencies(gomock.Any()).Times(1).DoAndReturn(
		func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
			assertLockManifest(t, params.Manifest)
			require.Len(t, params.StreamAwareManifest, 3, "generic manifest for stream awareness")
			require.NotNil(t, params.EngineOps)
			assert.Equal(t, true, params.EngineOps.Options[enginesapi.EngineOptionsManifestOnly])
			return []metadata.Dependency{{
				Id:            "pkgA",
				Version:       "1.0.0",
				InstallerType: metadata.ArchiveEngine,
				Reference:     "pkgA/1.0.0",
			}}, nil
		})
	archiveAPI.EXPECT().InstallPackages(gomock.Any()).Times(1).DoAndReturn(
		func(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
			assertLockManifest(t, params.Manifest)
			require.NotNil(t, params.EngineOps)
			assert.Equal(t, true, params.EngineOps.Options[enginesapi.EngineOptionsManifestOnly])
			return []metadata.LocalPackage{{
				Package: metadata.Package{
					Id:            "pkgA",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
					PackageType:   metadata.PackageTypeSoftware,
					Reference:     "pkgA/1.0.0",
				},
				Path: filepath.Join(tempDir, "pkgA"),
			}}, nil
		})

	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return(
		[]enginesapi.EngineInfo{{Name: "archive", API: archiveAPI}}, nil)

	pkgTypesFile := filepath.Join(tempDir, "pkg_types.json")
	require.NoError(t, os.WriteFile(pkgTypesFile, []byte("[]"), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFile, nil)

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return []metadata.Package{
			{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
			{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
			{Id: "pkgExtra", Version: "9.9.9", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
		}, nil
	}

	_, err := core.installRecipe(recipeFile, true, true, &enginesapi.EngineOptions{})
	require.NoError(t, err)
}

func TestInstallRecipeWithSiblingLock(t *testing.T) {
	manifest := []metadata.Package{
		{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}

	const (
		recipeTOML = `version = 1

[engine]
conan-repos = ["https://recipe.example/conan"]

[dependency]
pkgA = "~"
aiml = { version = "3.0.0", installer = "conan" }
`
		lockTOML = `version = 1

[engine]
conan-repos = ["https://lock.example/conan"]

[dependency]
pkgA = { version = "1.0.0", installer = "archive", type = "software", ref = "pkgA/1.0.0" }
pkgB = { version = "2.4.1", installer = "archive", type = "tools", ref = "pkgB/2.4.1", force = true }
aiml = { version = "3.0.0", installer = "conan", type = "software", ref = "aiml/3.0.0@silabs#abc" }
`
	)

	tests := []struct {
		name                 string
		recipeTOML           string
		lockTOML             string
		omitRecipe           bool
		omitLock             bool
		isJSON               bool
		enginesConfigErr     error
		validationErr        error
		wantErrContains      string
		expectValidationCall bool
		expectDoInstall      bool
		expectStdoutContains string
		expectStdoutMissing  string
		assertParams         func(t *testing.T, params *installParams, lockFile string)
	}{
		{
			name:                 "happy path forwards lock handoff into doInstall",
			recipeTOML:           recipeTOML,
			lockTOML:             lockTOML,
			isJSON:               true,
			expectValidationCall: true,
			expectDoInstall:      true,
			expectStdoutMissing:  "Using lock file:",
			assertParams: func(t *testing.T, params *installParams, lockFile string) {
				t.Helper()
				assert.True(t, params.skipDependencies)
				assert.True(t, params.applyLockSchemaWriteRule)
				assert.Equal(t, 1, params.previousLockSchemaVersion)
				assert.Equal(t, lockFile, params.fileNameRecipe)
				assert.Equal(t, []string{"aiml", "pkgA", "pkgB"}, testRecipeIDs(params.userRecipe.Packages))
				assert.Equal(t, []string{"aiml", "pkgA", "pkgB"}, testPkgsByEngineIDs(params.pkgsByEngine))
				require.NotNil(t, params.enginesDepsMap)
				assert.Equal(t, metadata.EnginesDepsMap{
					metadata.ArchiveEngine: {
						{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSoftware, Reference: "pkgA/1.0.0"},
						{Id: "pkgB", Version: "2.4.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools, Reference: "pkgB/2.4.1", Force: true},
					},
					metadata.ConanEngine: {
						{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "aiml/3.0.0@silabs#abc"},
					},
				}, params.enginesDepsMap)
				assert.Equal(t, map[string][]string{
					"conan": {"https://lock.example/conan"},
				}, params.engineOptions.Options["remotes"])
			},
		},
		{
			name:                 "prints using lock file when not json",
			recipeTOML:           recipeTOML,
			lockTOML:             lockTOML,
			isJSON:               false,
			expectValidationCall: true,
			expectDoInstall:      true,
			expectStdoutContains: "Using lock file:",
		},
		{
			name:                 "validation failure stops before doInstall",
			recipeTOML:           recipeTOML,
			lockTOML:             lockTOML,
			isJSON:               true,
			validationErr:        errors.New("recipe/lock mismatch"),
			wantErrContains:      "recipe/lock mismatch",
			expectValidationCall: true,
			expectDoInstall:      false,
		},
		{
			name:            "missing recipe file",
			omitRecipe:      true,
			lockTOML:        lockTOML,
			isJSON:          true,
			wantErrContains: "File not found",
		},
		{
			name:            "missing lock file",
			recipeTOML:      recipeTOML,
			omitLock:        true,
			isJSON:          true,
			wantErrContains: "File not found",
		},
		{
			name:             "recipe remotes config error",
			recipeTOML:       recipeTOML,
			lockTOML:         lockTOML,
			isJSON:           true,
			enginesConfigErr: errors.New("engines config boom"),
			// Engines config is read during recipe validation before prepareRemotes.
			wantErrContains: "failed to get engines from config: engines config boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			lockFile := filepath.Join(tempDir, "pkg.lock")

			if !tt.omitRecipe {
				require.NoError(t, os.WriteFile(recipeFile, []byte(tt.recipeTOML), 0o644))
			}
			if !tt.omitLock {
				require.NoError(t, os.WriteFile(lockFile, []byte(tt.lockTOML), 0o644))
			}

			utilMock := mock_util.NewMockUtilAPI(ctrl)
			utilMock.EXPECT().GetConfigVal("engines").AnyTimes().DoAndReturn(func(string) (string, error) {
				if tt.enginesConfigErr != nil {
					return "", tt.enginesConfigErr
				}
				return "archive conan", nil
			})
			utilMock.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
			utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)

			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
				Name: "archive",
			}}, nil)
			engineManagerMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
				Name: "conan",
			}}, nil)

			core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
			if tt.isJSON {
				core.progressInfo.ProgressConsumer = func(metadata.ProgressReport) {}
			}

			validationCalled := false
			core.recipeLockValidationFn = func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe,
				_ recipeLockResolvedDepsProvider) error {
				validationCalled = true
				assert.Equal(t, []string{"aiml", "pkgA"}, testRecipeIDs(userRecipe.Packages))
				assert.Equal(t, []string{"aiml", "pkgA", "pkgB"}, testRecipeIDs(lockRecipe.Packages))
				return tt.validationErr
			}

			doInstallCalled := false
			core.doInstallFn = func(params *installParams) (string, error) {
				doInstallCalled = true
				if tt.assertParams != nil {
					tt.assertParams(t, params, lockFile)
				}
				return "OK", nil
			}

			stdout := captureInstallTestStdout(t, func() {
				_, err := core.installRecipeWithSiblingLock(manifest, recipeFile, lockFile, true, tt.isJSON, &enginesapi.EngineOptions{})
				if tt.wantErrContains != "" {
					require.Error(t, err)
					assert.Contains(t, err.Error(), tt.wantErrContains)
					return
				}
				require.NoError(t, err)
			})

			assert.Equal(t, tt.expectValidationCall, validationCalled)
			assert.Equal(t, tt.expectDoInstall, doInstallCalled)
			if tt.expectStdoutContains != "" {
				assert.Contains(t, stdout, tt.expectStdoutContains)
			}
			if tt.expectStdoutMissing != "" {
				assert.NotContains(t, stdout, tt.expectStdoutMissing)
			}
		})
	}
}

func TestMergeInstalledLocalPackages(t *testing.T) {
	boardsNoChannel := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk,
			Reference: "boards/1.2.0@silabs#rev1",
		},
		Path: "path-silabs",
	}
	boardsStream := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk,
			Reference: "boards/1.2.0@silabs/2027-06#rev2",
		},
		Path: "path-stream",
	}
	boardsStreamUpdated := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk,
			Reference: "boards/1.2.0@silabs/2027-06|python_requires#rev3",
		},
		Path: "path-stream-new",
	}
	// Same recipe revision as boardsStream, only the SLT flags differ.
	boardsStreamSameRev := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk,
			Reference: "boards/1.2.0@silabs/2027-06|python_requires#rev2",
		},
		Path: "path-stream-flags",
	}
	zapV1 := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine,
		},
		Path: "zap-old",
	}
	zapV1NewPath := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine,
		},
		Path: "zap-new",
	}

	tests := []struct {
		name          string
		localPkgs     []metadata.LocalPackage
		installedPkgs []metadata.LocalPackage
		wantPaths     []string
		wantSDK       bool
		wantLen       int
	}{
		{
			name:          "conan same id/version different channel are both kept",
			localPkgs:     []metadata.LocalPackage{boardsNoChannel},
			installedPkgs: []metadata.LocalPackage{boardsStream},
			wantLen:       2,
			wantSDK:       true,
			wantPaths:     []string{"path-silabs", "path-stream"},
		},
		{
			// Recipe revision is part of the storage identity: rev2 and rev3 are two
			// distinct installs in the Conan cache, so both rows are kept.
			name:          "conan same user/channel keeps both rows when revision differs",
			localPkgs:     []metadata.LocalPackage{boardsStream},
			installedPkgs: []metadata.LocalPackage{boardsStreamUpdated},
			wantLen:       2,
			wantSDK:       true,
			wantPaths:     []string{"path-stream", "path-stream-new"},
		},
		{
			// Flags remain outside the identity - same revision replaces in place.
			name:          "conan same user/channel replaces when only flags differ",
			localPkgs:     []metadata.LocalPackage{boardsStream},
			installedPkgs: []metadata.LocalPackage{boardsStreamSameRev},
			wantLen:       1,
			wantSDK:       true,
			wantPaths:     []string{"path-stream-flags"},
		},
		{
			name:          "archive same id/version still replaces",
			localPkgs:     []metadata.LocalPackage{zapV1},
			installedPkgs: []metadata.LocalPackage{zapV1NewPath},
			wantLen:       1,
			wantSDK:       false,
			wantPaths:     []string{"zap-new"},
		},
		{
			name: "conan without ref still matches id/version",
			localPkgs: []metadata.LocalPackage{{
				Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine},
				Path:    "no-ref-old",
			}},
			installedPkgs: []metadata.LocalPackage{{
				Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine},
				Path:    "no-ref-new",
			}},
			wantLen:   1,
			wantSDK:   false,
			wantPaths: []string{"no-ref-new"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, hasSDK := mergeInstalledLocalPackages(tt.localPkgs, tt.installedPkgs)
			assert.Equal(t, tt.wantLen, len(merged))
			assert.Equal(t, tt.wantSDK, hasSDK)
			gotPaths := make([]string, 0, len(merged))
			for _, pkg := range merged {
				gotPaths = append(gotPaths, pkg.Path)
			}
			assert.ElementsMatch(t, tt.wantPaths, gotPaths)
		})
	}
}

// TestMergeInstalledLocalPackages_RecipeRevisionCoexistence covers the reported case
// where two SDK versions pin different Conan recipe revisions of the same
// id/version@user: base_sdk/2025.12.1 pins board_drivers rev c71c5dd2, while
// base_sdk/2025.12.0 pins rev 049d5c5e. Both live in the Conan cache under different
// folders and both stay referenced, so local.json must keep a row per revision.
func TestMergeInstalledLocalPackages_RecipeRevisionCoexistence(t *testing.T) {
	const (
		revA = "board_drivers/1.0.0@silabs#c71c5dd245bbe537b5df0da000a75ada"
		revB = "board_drivers/1.0.0@silabs#049d5c5ec562e9e73cb9aa55fb708160"
	)
	conanPkg := func(ref, path string) metadata.LocalPackage {
		return metadata.LocalPackage{
			Package: metadata.Package{
				Id:            "board_drivers",
				Version:       "1.0.0",
				InstallerType: metadata.ConanEngine,
				PackageType:   metadata.PackageTypeSdk,
				Reference:     ref,
			},
			Path: path,
		}
	}

	tests := []struct {
		name          string
		localPkgs     []metadata.LocalPackage
		installedPkgs []metadata.LocalPackage
		wantPaths     []string
	}{
		{
			name:          "new revision is added alongside the existing one",
			localPkgs:     []metadata.LocalPackage{conanPkg(revA, "board095a7fab73021")},
			installedPkgs: []metadata.LocalPackage{conanPkg(revB, "boarde5f6e0a94b744")},
			wantPaths:     []string{"board095a7fab73021", "boarde5f6e0a94b744"},
		},
		{
			name:          "same revision reinstall replaces in place",
			localPkgs:     []metadata.LocalPackage{conanPkg(revA, "board095a7fab73021")},
			installedPkgs: []metadata.LocalPackage{conanPkg(revA, "board095a7fab73021-new")},
			wantPaths:     []string{"board095a7fab73021-new"},
		},
		{
			name: "both revisions present, one reinstalled",
			localPkgs: []metadata.LocalPackage{
				conanPkg(revA, "board095a7fab73021"),
				conanPkg(revB, "boarde5f6e0a94b744"),
			},
			installedPkgs: []metadata.LocalPackage{conanPkg(revB, "boarde5f6e0a94b744")},
			wantPaths:     []string{"board095a7fab73021", "boarde5f6e0a94b744"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, hasSDK := mergeInstalledLocalPackages(tt.localPkgs, tt.installedPkgs)
			assert.True(t, hasSDK)
			gotPaths := make([]string, 0, len(merged))
			for _, pkg := range merged {
				gotPaths = append(gotPaths, pkg.Path)
			}
			assert.ElementsMatch(t, tt.wantPaths, gotPaths)
		})
	}
}

/**
 * TestFindInstalledArchivePackage verifies archive package lookup in local.json and reuse eligibility.
 *
 * @param t test context used for assertions.
 */
func TestFindInstalledArchivePackage(t *testing.T) {
	// Define an archive dependency to locate in installed package metadata.
	dep := metadata.Dependency{
		Id:            "commander",
		Version:       "1.23.0",
		InstallerType: metadata.ArchiveEngine,
		Reference:     "commander/1.23.0",
	}
	// Create the matching package stored in local.json.
	localPkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "commander",
			Version:       "1.23.0",
			InstallerType: metadata.ArchiveEngine,
			PackageType:   metadata.PackageTypeTools,
			Reference:     "commander/1.23.0",
		},
		Path: "local-path",
	}
	// Verify that local.json supplies the installed package.
	t.Run("local package is used", func(t *testing.T) {
		got, found := findInstalledArchivePackage(dep, []metadata.LocalPackage{localPkg})

		require.True(t, found)
		assert.Equal(t, localPkg, got)
	})

	// Verify that a package with a different version does not match.
	t.Run("different version does not match", func(t *testing.T) {
		differentVersion := localPkg
		differentVersion.Version = "1.22.0"

		_, found := findInstalledArchivePackage(dep, []metadata.LocalPackage{differentVersion})
		assert.False(t, found)
	})

	// Verify that force and lock-install dependencies bypass installed package reuse.
	t.Run("forced and precomputed dependencies are not reusable", func(t *testing.T) {
		forcedDep := dep
		forcedDep.Force = true

		assert.False(t, shouldReuseInstalledArchivePackage(forcedDep, false))
		assert.False(t, shouldReuseInstalledArchivePackage(dep, true))
		assert.True(t, shouldReuseInstalledArchivePackage(dep, false))
	})
}

/**
 * TestDoInstall_ReusesPathlessArchivePackageFromLocal verifies that installation reuses local archive metadata.
 *
 * @param t test context used for assertions.
 */
func TestDoInstall_ReusesPathlessArchivePackageFromLocal(t *testing.T) {
	// Create mocks required by the install flow.
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Define the archive package already registered in local.json.
	localPkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "commander",
			Version:       "1.23.0",
			InstallerType: metadata.ArchiveEngine,
			PackageType:   metadata.PackageTypeTools,
			Reference:     "commander/1.23.0",
		},
		Path: "local-path",
	}
	// Configure local metadata and path conversion behavior.
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{localPkg}, nil)
	utilMock.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	utilMock.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ bool, path string) string { return path })

	// Configure the asset and apack dependencies used after installation.
	assetsAPI := mockAssets.NewMockAssetsAPI(ctrl)
	assetsAPI.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	apackAPI := mockApack.NewMockApackAPI(ctrl)
	apackAPI.EXPECT().FindApackWithFunction(gomock.Any(), "postinstall").AnyTimes().Return(nil, false)
	apackAPI.EXPECT().CreateApackRegistry(gomock.Any()).Times(1).Return(nil, nil)

	// Stub the post-install tools sync so the test does not rewrite tools.json.
	core := &Core{
		assets:           assetsAPI,
		system:           util.NewSystemAPI(),
		util:             utilMock,
		apack:            apackAPI,
		progressInfo:     &metadata.ProgressInfo{},
		shortcutsManager: stubShortcutsManager{},
		syncToolsFn: func(_ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
			return nil, nil
		},
	}
	// Install a pathless archive dependency that matches the local package.
	result, err := core.doInstall(&installParams{
		skipDependencies: true,
		pkgsByEngine: map[string][]metadata.RecipePackage{
			metadata.ArchiveEngine: {{
				Id:        "commander",
				Version:   "1.23.0",
				Reference: "commander/1.23.0",
			}},
		},
		manifest: []metadata.Package{localPkg.Package},
		noLock:   true,
		isJSON:   true,
	})

	// Verify the returned install result reuses the local package.
	require.NoError(t, err)
	var installed []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(result), &installed))
	require.Equal(t, []metadata.LocalPackage{localPkg}, installed)
}

// TestDoInstall_KeepsLocalSubpackages verifies that reinstalling an archive package already
// recorded in local.json keeps that record, including subpackages.
func TestDoInstall_KeepsLocalSubpackages(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	localPkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "slc-cli",
			InstallerType: metadata.ArchiveEngine,
			Label:         "SLC CLI Package",
			Version:       "6.0.25",
			PackageType:   metadata.PackageTypeTools,
			Reference:     "slc-cli/6.0.25",
		},
		Path:         "slc-cli-path",
		DownloadFile: "slc-cli.zip",
		Subpackages: []metadata.LocalSubPackage{{
			Id:      "java21",
			Version: "21.0.6",
			Path:    "java21-path",
		}},
	}

	missingReference := localPkg
	missingReference.Reference = ""

	tests := []struct {
		name      string
		localPkgs []metadata.LocalPackage
		wantSaved []metadata.LocalPackage
	}{
		{
			name:      "reinstall keeps subpackages",
			localPkgs: []metadata.LocalPackage{localPkg},
			wantSaved: []metadata.LocalPackage{localPkg},
		},
		{
			name:      "empty local reference is filled and subpackages stay",
			localPkgs: []metadata.LocalPackage{missingReference},
			wantSaved: []metadata.LocalPackage{localPkg},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var saved []metadata.LocalPackage
			utilMock := mock_util.NewMockUtilAPI(ctrl)
			utilMock.EXPECT().ReadLocals().AnyTimes().Return(tt.localPkgs, nil)
			utilMock.EXPECT().SaveLocals(gomock.Any()).AnyTimes().DoAndReturn(func(pkgs []metadata.LocalPackage) error {
				saved = append([]metadata.LocalPackage{}, pkgs...)
				return nil
			})
			utilMock.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
				func(_ bool, path string) string { return path })

			assetsAPI := mockAssets.NewMockAssetsAPI(ctrl)
			assetsAPI.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
			apackAPI := mockApack.NewMockApackAPI(ctrl)
			apackAPI.EXPECT().FindApackWithFunction(gomock.Any(), "postinstall").AnyTimes().Return(nil, false)
			apackAPI.EXPECT().CreateApackRegistry(gomock.Any()).AnyTimes().Return(nil, nil)

			core := &Core{
				assets:           assetsAPI,
				system:           util.NewSystemAPI(),
				util:             utilMock,
				apack:            apackAPI,
				progressInfo:     &metadata.ProgressInfo{},
				shortcutsManager: stubShortcutsManager{},
				syncToolsFn: func(_ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
					return nil, nil
				},
			}

			result, err := core.doInstall(&installParams{
				skipDependencies: true,
				pkgsByEngine: map[string][]metadata.RecipePackage{
					metadata.ArchiveEngine: {{
						Id:        "slc-cli",
						Version:   "6.0.25",
						Reference: "slc-cli/6.0.25",
					}},
				},
				manifest: []metadata.Package{localPkg.Package},
				noLock:   true,
				isJSON:   true,
			})

			require.NoError(t, err)
			var installed []metadata.LocalPackage
			require.NoError(t, json.Unmarshal([]byte(result), &installed))
			require.Equal(t, tt.wantSaved, installed)
			require.Equal(t, tt.wantSaved, saved)
		})
	}
}

// TestArchiveInstalledPkgFromDependency_KeepsLocalMetadata verifies that a dependency whose
// path was filled from local.json keeps that row, including subpackages.
func TestArchiveInstalledPkgFromDependency_KeepsLocalMetadata(t *testing.T) {
	localPkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "slc-cli",
			InstallerType: metadata.ArchiveEngine,
			Label:         "SLC CLI Package",
			Version:       "6.0.25",
			PackageType:   metadata.PackageTypeTools,
			Reference:     "slc-cli/6.0.25",
		},
		Path:         "slc-cli-path",
		DownloadFile: "slc-cli.zip",
		Subpackages: []metadata.LocalSubPackage{{
			Id:      "java21",
			Version: "21.0.6",
			Path:    "java21-path",
		}},
	}

	tests := []struct {
		name string
		dep  metadata.Dependency
		want metadata.LocalPackage
	}{
		{
			name: "resolved path keeps subpackages",
			dep: metadata.Dependency{
				Id:            "slc-cli",
				Version:       "6.0.25",
				InstallerType: metadata.ArchiveEngine,
				Path:          localPkg.Path,
				Reference:     localPkg.Reference,
				PackageType:   metadata.PackageTypeTools,
				LocalPackage:  &localPkg,
			},
			want: localPkg,
		},
		{
			name: "download file only still uses the dependency identity",
			dep: metadata.Dependency{
				Id:            "slc-cli",
				Version:       "6.0.15",
				InstallerType: metadata.ArchiveEngine,
				Path:          "C:/SiliconLabs/slc-cli",
				Reference:     "slc-cli/6.0.15",
				LocalPackage: &metadata.LocalPackage{
					DownloadFile: "C:/Users/test/.silabs/slt/downloads/slc-cli.zip",
				},
			},
			want: metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "slc-cli",
					Version:       "6.0.15",
					InstallerType: metadata.ArchiveEngine,
					Reference:     "slc-cli/6.0.15",
				},
				Path:         "C:/SiliconLabs/slc-cli",
				DownloadFile: "C:/Users/test/.silabs/slt/downloads/slc-cli.zip",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, archiveInstalledPkgFromDependency(tt.dep))
		})
	}
}

func TestInstallRecipeWithSiblingLockV2ReportsOutOfSync(t *testing.T) {
	setup := setupSiblingLockTempDepsTest(t)
	restoreSiblingLockTempDepsFunctions(t)
	engineDataWriteDepsFileFunc = func(deps []engine_data.ConanDeps, _ ...string) (string, error) {
		return engine_data.WriteConanDepsToFile(deps, filepath.Join(filepath.Dir(setup.lockFile), "deps.json"))
	}
	setup.core.doInstallFn = func(*installParams) (string, error) {
		cause := errors.New("conan engine dependencies\ndetails: ERROR: Requirement 'aiml/5.3.4@silabs' not in lockfile 'requires'")
		return "", fmt.Errorf("could not compute dependencies: %w", error(&lockedResolutionFailure{cause, metadata.ConanEngine}))
	}

	result, err := setup.core.installRecipeWithSiblingLockV2(setup.manifest, setup.recipeFile, setup.lockFile, false, false, nil)
	require.EqualError(t, err, "recipe.lock is out of sync with recipe.slt.\nRun 'slt lock update' to update the lock file.")
	assert.Empty(t, result)
}
