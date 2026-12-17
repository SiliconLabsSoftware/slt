/*******************************************************************************
 * @file
 * @brief Tests package lookup with project context and version filters.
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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"encoding/json"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	mockAssets "slt/slt_libs/mocks/assets"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

// This is NOT the totality of packages. Mock setup also includes, if requested, a tools.json
// file setup, which will use slt_libs/mocks/data/tools.json, so refer to that for a total list of
// packages that locate might be able to find. Unless a test has an unmocked OSCreation, it canot sync tools.json
// so when it is used, every package listed here should have an analog in `tools.json` (the local definition is primarily
// for any additional content that isn't specified in `tools.json`)
var localPkgsTest = []metadata.LocalPackage{
	{
		Package: metadata.Package{
			Id:            "pkgA",
			Version:       "0.0.1",
			PackageType:   "pkgtypeA",
			InstallerType: "installertypeA",
			Reference:     "referenceA",
		},
		Path: "test/pkgA/path",
	},
	{
		Package: metadata.Package{
			Id:      "pkgB",
			Version: "0.0.2",
		},
		Path: "test/pkgB/path",
	},
	{
		Package: metadata.Package{
			Id:      "pkgC",
			Version: "0.0.3",
			Hidden:  true,
		},
		Path: "test/pkgC/path",
	},
	{
		Package: metadata.Package{
			Id:      "javelin",
			Version: "0.7.0",
		},
		Subpackages: []metadata.LocalSubPackage{
			{
				Id:      "lightning",
				Version: "0.2.0",
				Path:    "test/lightning/sub/path",
			},
		},
		Path: "test/javelin/path",
	},
}

func initMocksForLocate(t *testing.T) *gomock.Controller {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apack.NewApackAPI())
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(filepath.Join(mockSltDir, "slt"))
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	util := util.NewUtilAPI()
	mockUtilAPI.EXPECT().ConvertToFromUnc(false, gomock.Any()).AnyTimes().DoAndReturn(func(val bool, input string) string {
		return util.ConvertToFromUnc(val, input)
	})
	mockUtilAPI.EXPECT().GetConfigVal(metadata.SkipV5ToolSetting).AnyTimes().Return("true", nil)
	return ctrl
}

// Created by GitHub Copilot
func SyncToolsTest(_ *Core, _ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
	toolsPackages := metadata.ToolsPackagesMap{}
	toolsFilename := filepath.Join(mockSltDir, "tools.json")
	data, err := os.ReadFile(toolsFilename)
	if err != nil {
		return nil, err
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &toolsPackages); err != nil {
			return nil, fmt.Errorf("tools.json file %s parsing error: %w", toolsFilename, err)
		}
	}
	return toolsPackages, nil
}

// ---- 'where' tests
// This requires multiple versions of the same package id. To avoid giving that complexity to other tests, this uses a different set of mocks.
func TestWhereCmd(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	setupBoilerplateToolSyncMocks(t, true)

	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()
	syncToolsFunc = SyncToolsTest

	latestNeverGonnaPackagePath := "test/never_gonna_give_you_up/1.2.3/path"
	wherePackages := []metadata.LocalPackage{
		// Package never_gonna_give_you_up has multiple versions. Good for them.
		{
			Package: metadata.Package{
				Id:      "never_gonna_give_you_up",
				Version: "1.2.3",
			},
			Path: latestNeverGonnaPackagePath,
		},
		{
			Package: metadata.Package{
				Id:      "never_gonna_give_you_up",
				Version: "1.0.0",
			},
			Path: "test/never_gonna_give_you_up/1.0.0/path",
		},
		// a package with a different id than what will be requested.
		{
			Package: metadata.Package{
				Id:      "ill_rust_with_you",
				Version: "3.2.1",
			},
			Path: "test/ill_rust_with_you/3.2.1/path",
		},
	}
	expectedPath := filepath.FromSlash(latestNeverGonnaPackagePath)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(wherePackages, nil)

	// Machine Readable, standard output, latest version only
	doMachineReadableTest(t, expectedPath)

	// Machine Readable, json output, latest version only
	clearArgs(argsMap)
	argsMap["ids"] = []string{"never_gonna_give_you_up"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap["machineReadable"] = true
	argsMap[metadata.ArgLimitLatestVersion] = true
	res, err := api.Locate(argsMap)
	if assert.Nil(t, err) {
		var lines []string
		err = json.Unmarshal([]byte(res), &lines)
		if assert.Nil(t, err) && assert.Equal(t, 1, len(lines)) {
			assert.Equal(t, expectedPath, lines[0])
		}
	}

	// Too many id requests
	clearArgs(argsMap)
	argsMap["ids"] = []string{"never_gonna_give", "never_gonna_give"}
	argsMap[metadata.ArgJsonOutput] = false
	argsMap["machineReadable"] = true
	argsMap[metadata.ArgLimitLatestVersion] = true
	_, err = api.Locate(argsMap)
	if assert.NotNil(t, err) {
		assert.Equal(t, "this command usage is designed for one package id at a time. Got [never_gonna_give never_gonna_give]", err.Error())
	}
}

// Precondition: called from another test that already set up mocks. See usage for details.
func doMachineReadableTest(t *testing.T, expectedPath string) {
	clearArgs(argsMap)
	argsMap["ids"] = []string{"never_gonna_give_you_up"}
	argsMap[metadata.ArgJsonOutput] = false
	argsMap["machineReadable"] = true
	argsMap[metadata.ArgLimitLatestVersion] = true

	mockStdoutR, mockStdoutW, err := os.Pipe()
	if assert.Nil(t, err) {
		oldStdout := os.Stdout
		defer func() {
			os.Stdout = oldStdout
		}()

		os.Stdout = mockStdoutW

		_, err := api.Locate(argsMap)
		mockStdoutW.Close()
		if assert.Nil(t, err) {
			out, _ := io.ReadAll(mockStdoutR)
			assert.Equal(t, expectedPath+"\n", string(out))
		}
	}
}

// Calls to 'Locate' run through sync_tools, which as far as several tests in this unit go, is
// not relevant. This effectively sets up mocks to make those calls no-ops and not interfere with
// the operation of the test.
// 'toolsExists' flag determines if the tools.json file is expected to exist prior to the test run.
func setupBoilerplateToolSyncMocks(t *testing.T, toolsExists bool) {
	// current directory should just be unmocked, or the locate command will fail trying to read
	// a directory that doesn't exist
	systemMock.EXPECT().OSCwd().AnyTimes().DoAndReturn(func() (string, error) {
		return util.NewSystemAPI().OSCwd()
	})
	toolsFilename := filepath.Join(mockSltDir, "tools.json")

	if toolsExists {
		systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
		data := readOrDie(t, toolsFilename)
		systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(data, nil)
	} else {
		systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
		mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	}

	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, fmt.Errorf("OSCreate error"))
}

// Reads the given file as a byte slice, hard failing the test if there is any error reading.
func readOrDie(t *testing.T, path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Ensures that the specific package by id, path, and verison is present. Any empty strings will be
// ignored and no filtering will be done (for instance, an empty path and version means any package with the
// given id is okay to find for a given test)
func assertPackageListingContains(t *testing.T, pkgs []metadata.LocalPackage, id string, path string, version string) {
	assertPackageListingContainsSwitch(t, pkgs, id, path, version, true)
}

func assertPackageListingNotContains(t *testing.T, pkgs []metadata.LocalPackage, id string, path string, version string) {
	assertPackageListingContainsSwitch(t, pkgs, id, path, version, false)
}

// checks if pkgs listing contains a package with id, path, version. Empty strings are basically 'ANY'. The final boolean
// indicates if the package listing should (true) or should NOT (false) contain a pkg matching the given criteria
func assertPackageListingContainsSwitch(t *testing.T, pkgs []metadata.LocalPackage, id string, path string, version string, contains bool) {
	idx := slices.IndexFunc(pkgs, func(p metadata.LocalPackage) bool {
		// Early return if the package doesn't match a non-empty criteria.
		if id != "" && p.Id != id {
			return false
		}
		if path != "" {
			packageUnixPath := slttestlib.MakeWindowsPathUnixSeparators(p.Path)
			if packageUnixPath != path {
				return false
			}
		}
		if version != "" && p.Version != version {
			return false
		}
		// All non-empty criteria matched. It's a HIT!
		return true
	})
	assert.Equalf(t, contains, idx != -1,
		"Filter criteria id: %s, path: %s, version: %s expected %t containment in: %v",
		id, path, version, contains, pkgs)
}

// slt locate with the --all specifier. We should be finding everything
func TestLocateCmd(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgsTest, nil)
	setupBoilerplateToolSyncMocks(t, true)

	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()
	syncToolsFunc = SyncToolsTest

	t.Run("general locate test with all packages, json, and ensures hidden packages are not shown", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap["ids"] = []string{}
		argsMap[metadata.ArgJsonOutput] = true
		res, err := api.Locate(argsMap)

		require.NoError(t, err)
		assert.False(t, res == "")
		var pkgs []metadata.LocalPackage
		err = json.Unmarshal([]byte(res), &pkgs)
		require.NoError(t, err)
		assert.Equal(t, 23, len(pkgs))
		assertPackageListingContains(t, pkgs, "gecko-sdk", "path-gecko-sdk-1", "2024.6.0-1")
		assertPackageListingContains(t, pkgs, "slt-cli", "preferred-slt-location", "0.0.1")
		assertPackageListingNotContains(t, pkgs, "pkgC", "", "")
	})

	t.Run("locate limiting version, so we only get the latest version of packages", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap["ids"] = []string{}
		argsMap[metadata.ArgJsonOutput] = true
		argsMap[metadata.ArgLimitLatestVersion] = true
		res, err := api.Locate(argsMap)

		require.NoError(t, err)
		assert.False(t, res == "")
		var pkgs []metadata.LocalPackage
		err = json.Unmarshal([]byte(res), &pkgs)
		require.NoError(t, err)
		assert.Equal(t, 9, len(pkgs))

		// The 8 above tests in general we found everything, we now pick one specific one we expect
		// and test that it appears. This should be the latest version.
		assertPackageListingContains(t, pkgs, "gecko-sdk", "", "2024.6.0-2")
		assertPackageListingNotContains(t, pkgs, "gecko-sdk", "", "2024.6.0-1")
	})

	t.Run("same general locate test but standard output, not --json", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap["ids"] = []string{}
		argsMap[metadata.ArgJsonOutput] = false
		stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
			res, err := api.Locate(argsMap)
			assert.Nil(t, err)
			assert.Equal(t, "", res)
		})

		// Bit more difficult with standard out, but we can still verify some key packages are there/not there
		assert.Contains(t, stdout, "gecko-sdk")
		assert.Contains(t, stdout, "slt-cli")
		assert.NotContains(t, stdout, "pkgC")
	})

	t.Run("when searching for a specific package we find just that package", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap["ids"] = []string{"pkgA"}
		argsMap[metadata.ArgJsonOutput] = true
		res, err := api.Locate(argsMap)

		require.NoError(t, err)
		var pkgs []metadata.LocalPackage
		err = json.Unmarshal([]byte(res), &pkgs)
		require.NoError(t, err)

		// Unmarshalling should give us basically the same object we sent in for locating anyway.
		// For purposes of multi-OS tests, we first modify the returned package's path to normalise \\ into /
		for i := range pkgs {
			pkgs[i].Path = slttestlib.MakeWindowsPathUnixSeparators(pkgs[i].Path)
		}
		expected := []metadata.LocalPackage{localPkgsTest[0]}
		assert.Equal(t, expected, pkgs)
	})
}

// Tests presence of .slconf files. Slconfs will have paths for only some packages scattered around the
// metadata, and whenever they are in use we must not find any packages beyond those that live at those
// coordinates.
func TestLocateLocalSlconf(t *testing.T) {
	workArea := filepath.Join(os.TempDir(), t.Name())
	defer os.RemoveAll(workArea)
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgsTest, nil)
	// make current directory our workarea for implicit load tests
	systemMock.EXPECT().OSCwd().AnyTimes().Return(workArea, nil)

	// Mocks here are a bit involved -- first, we mock the tools.json ONLY (existence and reading) because the
	// test requires that. However, .slconf processing needs to use the standard OS calls to work with the working
	// directory we create to properly test that. As a result, we basically gate on `tools.json` as a name. If it
	// appears, the mocks do mocky things. Otherwise, we delegate to real implementations.
	unmockedSystem := util.NewSystemAPI()
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().DoAndReturn(func(path string) ([]byte, error) {
		// we need the packages from tools.json for this test, so we mock that return but otherwise we forward
		// to standard system read for other files
		if strings.HasSuffix(path, "tools.json") {
			toolsFilename := filepath.Join(mockSltDir, "tools.json")
			return readOrDie(t, toolsFilename), nil
		} else {
			return unmockedSystem.OSReadFile(path)
		}
	})
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().DoAndReturn(func(path string) bool {
		// tools.json and any package paths MUST exist or the algorithm will filter them out. For testing
		// we need them present.
		// If the passed path is within the workArea, we delegate to the unmockedSystem. Otherwise, return false.
		if strings.HasPrefix(path, workArea) {
			return unmockedSystem.OSIsNotExist(path)
		} else {
			return false
		}
	})
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, fmt.Errorf("OSCreate error"))

	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()
	syncToolsFunc = SyncToolsTest

	// All locate test configurations, if they use an .slconf, will use the same one (it is just up to the
	// test how it is used, if at all)
	// These intentionally refer to older packages in the tools.json/local packages combo to ensure any 'latest version' algorithms
	// don't supercede the context.
	// the test/lightning path is incredibly important as it ensures a reference to a subpackage will properly locate the parent package.
	slconfContents := `[core]
sdk-package-paths=["path-gecko-sdk-1", "extension/not/appearing/in/this/test/p"]
tools=["C:/ts_rel_5/SimplicityStudio-6/sts_back_end/developer/adapter_packs/commander/commander.exe"]
automatonic-electronic-harmonics=["test/lightning/sub/path"]
`
	type searchArgs struct {
		id      string
		path    string
		version string
	}

	testCases := []struct {
		name string
		// INPUTS
		// location slconf should be copied to, relative to work area (and thus the mocked current directory)
		slconfLocation string
		// argument mapping is cleared and only the args present are added to it.
		argMods Args
		// EXPECTATIONS
		// Every search on 'assertPackageListingContains' must succeed when using each search arg
		expectedPkgs []searchArgs
		// if true, then more packages may be found than what is in 'expectedPkgs'. (i.e. the slconf is ignored)
		// and we don't want to test the entire test data suite.
		expectMore bool
	}{
		{
			name:           "locate implicitly loads slconf in current directory",
			slconfLocation: "hello.slconf",
			argMods:        Args{metadata.ArgUseSlconf: true},
			expectedPkgs: []searchArgs{
				{id: "gecko-sdk", path: "", version: "2024.6.0-1"},
				{id: "commander", path: "C:/ts_rel_5/SimplicityStudio-6/sts_back_end/developer/adapter_packs/commander/commander.exe", version: ""},
				// parent package to 'lightning'
				{id: "javelin", path: "test/javelin/path", version: "0.7.0"},
			},
			expectMore: false,
		},
		{
			name:           "locate is not told to use slconf. So it doesn't.",
			slconfLocation: "hello.slconf",
			argMods:        Args{},
			expectedPkgs: []searchArgs{
				{id: "ninja", path: "", version: "1.1.1"},
			},
			expectMore: true,
		},
		{
			name:           "the slconf file is not implicitly referenced nor visible, so has no effect on locate",
			slconfLocation: "elsewhere/hello.slconf",
			argMods:        Args{metadata.ArgUseSlconf: true},
			expectedPkgs: []searchArgs{
				{id: "ninja", path: "", version: "1.1.1"},
			},
			expectMore: true,
		},
		{
			name:           "locate explicitly loads slconf in some other directory",
			slconfLocation: "elsewhere/hello.slconf",
			argMods:        Args{metadata.ArgSlconfFile: filepath.Join(workArea, "elsewhere/hello.slconf")},
			expectedPkgs: []searchArgs{
				{id: "gecko-sdk", path: "", version: "2024.6.0-1"},
				{id: "commander", path: "C:/ts_rel_5/SimplicityStudio-6/sts_back_end/developer/adapter_packs/commander/commander.exe", version: ""},
				{id: "javelin", path: "test/javelin/path", version: "0.7.0"},
			},
			expectMore: false,
		},
		// MCUDT-37719 when locate is provided a package reference appearing in the .slconf, it should prefer that over
		// the globally defined one, even if it is of a lesser version
		{
			name:           "locate prefers slconf references over global",
			slconfLocation: "hello.slconf",
			// asking for gecko-sdk should just return the single older version in the .slconf
			argMods: Args{metadata.ArgUseSlconf: true, "ids": []string{"gecko-sdk"}},
			expectedPkgs: []searchArgs{
				{id: "gecko-sdk", path: "", version: "2024.6.0-1"},
			},
			expectMore: false,
		},
		// MCUDT-37719 when locate is provided a package reference not appearing in the .slconf but that is in the global
		// space, the globals are searched.
		{
			name:           "locating a specific ref that cannot be found in the slconf will check globals",
			slconfLocation: "hello.slconf",
			// Because of the test tools.json
			// being used there's actually three ninja's with different paths but the same version so we need three entries
			// to deal with it, but the general concept of the find is still tested correctly.
			argMods: Args{metadata.ArgUseSlconf: true, "ids": []string{"ninja"}},
			expectedPkgs: []searchArgs{
				{id: "ninja", path: "", version: "1.1.1"},
				{id: "ninja", path: "", version: "1.1.1"},
				{id: "ninja", path: "", version: "1.1.1"},
			},
			expectMore: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			slconfTestFile := filepath.Join(workArea, tc.slconfLocation)
			slttestlib.CreateTestFile(t, slconfTestFile, slconfContents)
			defer os.Remove(slconfTestFile)
			clearArgs(argsMap)
			// only for ease of testing use since we can unmarshall json to check packages.
			argsMap[metadata.ArgJsonOutput] = true
			// replace arguments as test requires
			for k, v := range tc.argMods {
				argsMap[k] = v
			}

			res, err := api.Locate(argsMap)

			if assert.NoError(t, err) {
				var pkgs []metadata.LocalPackage
				err = json.Unmarshal([]byte(res), &pkgs)
				if assert.NoError(t, err) {
					for _, assertion := range tc.expectedPkgs {
						assertPackageListingContains(t, pkgs, assertion.id, assertion.path, assertion.version)
					}
					if !tc.expectMore {
						assert.Equal(t, len(tc.expectedPkgs), len(pkgs),
							"Expected %d packages to be found, got %d: %v", len(tc.expectedPkgs), len(pkgs), pkgs)
					}
				}
			}
		})
	}

	// One final unusual case: if using a slconf file, does it actually tell you it is? because it totally
	// should lol. This doesn't get output in json form, but it should without additional arguments.
	t.Run("slconf preamble lets you know it's in use", func(t *testing.T) {
		clearArgs(argsMap)
		slconfTestFile := filepath.Join(workArea, "hello.slconf")
		slttestlib.CreateTestFile(t, slconfTestFile, slconfContents)
		defer os.Remove(slconfTestFile)
		argsMap[metadata.ArgSlconfFile] = slconfTestFile
		res, err := api.Locate(argsMap)
		if assert.NoError(t, err) {
			assert.Contains(t, res, "Using .slconf file")
		}
	})
}

// When UNC paths are used in package pathes, we expect that locate does not incorrectly avoid normalising
// UNC. This test is written generically so it runs on any OS. The general concept
// that the UNC-style of package paths must never interfere with the standard style
// that `.slconf` files are written out as must never be broken.
func TestLocateSlconfUNCPaths(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()

	core := Core{
		util: mockUtilAPI,
	}

	pkgsWithUNC := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "commander",
				Version: "0.0.2",
			},
			Path: "\\\\?\\C:\\Users\\name\\.silabs\\slt\\installs\\archive\\Simplicity Commander",
		},
	}

	nonUNCSlConfData := slConfData{
		"sdk-package-path": []any{
			"C:\\Users\\name\\.silabs\\slt\\installs\\archive\\Simplicity Commander",
		},
	}

	found, err := core.filterLocateResults(pkgsWithUNC, nil, true, &nonUNCSlConfData, false)
	if assert.NoError(t, err) {
		assert.Equal(t, pkgsWithUNC, found)
	}
}

// Tests the different error returns that can occur from locate when an i/o error occurs
// when reading or searching for `.slconf` files when that feature is not opted out of.
func TestLocateSlconfFailures(t *testing.T) {
	t.Run("errors finding slconf file", func(t *testing.T) {
		clearArgs(argsMap)
		ctrl := initMocksForLocate(t)
		defer ctrl.Finish()
		systemMock.EXPECT().OSCwd().AnyTimes().Return("", errors.New("Not enough penguins for current directory"))

		argsMap[metadata.ArgUseSlconf] = true
		_, err := api.Locate(argsMap)
		assert.Contains(t, err.Error(), "Not enough penguins for current directory")
		assert.Contains(t, err.Error(), "issues searching current directory for .slconf. Re-run with `--ignore-slconf`")
	})

	t.Run("errors reading slconf file", func(t *testing.T) {
		clearArgs(argsMap)
		argsMap[metadata.ArgSlconfFile] = "penguin.slconf"
		ctrl := initMocksForLocate(t)
		defer ctrl.Finish()
		systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
		systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(func(string) ([]byte, error) {
			return nil, errors.New("slconf did not contain enough penguins to be valid")
		})
		argsMap[metadata.ArgUseSlconf] = true
		_, err := api.Locate(argsMap)
		assert.Contains(t, err.Error(), "slconf did not contain enough penguins to be valid")
		assert.Contains(t, err.Error(), "issues reading .slconf file")
	})
}

func TestLocateCmdReadLocalsError(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	clearArgs(argsMap)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(nil, errors.New("ReadLocals error"))
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("{}"), nil)
	systemMock.EXPECT().OSCwd().AnyTimes().DoAndReturn(func() (string, error) {
		return util.NewSystemAPI().OSCwd()
	})

	argsMap["ids"] = []string{"id"}
	argsMap[metadata.ArgJsonOutput] = true
	_, err := api.Locate(argsMap)

	assert.EqualError(t, err, "ReadLocals error")
}

func TestLocateWrongArgTypes(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	setupBoilerplateToolSyncMocks(t, true)

	testCases := []struct {
		// name for test reporting
		name string
		// actual input to Locate
		argsMap Args
		// the expected type error we are looking for
		expectedErr string
	}{
		{
			name:        "wrong type for ids",
			argsMap:     Args{"ids": 9000},
			expectedErr: "ids parameter of wrong type: 9000 (expected []string)",
		},
		{
			name:        "wrong type for json",
			argsMap:     Args{metadata.ArgJsonOutput: "well maybe sort of I don't know"},
			expectedErr: "json parameter of wrong type: well maybe sort of I don't know (expected bool)",
		},
		{
			name:        "wrong type for limiting versions",
			argsMap:     Args{metadata.ArgLimitLatestVersion: "dig a pony"},
			expectedErr: "limitLatestVersion parameter of wrong type: dig a pony (expected bool)",
		},
		{
			name:        "wrong type for useSlconf",
			argsMap:     Args{metadata.ArgUseSlconf: "twilight sparkle"},
			expectedErr: "useSlconf parameter of wrong type: twilight sparkle (expected bool)",
		},
		{
			name:        "wrong type for slconfFile",
			argsMap:     Args{metadata.ArgSlconfFile: false},
			expectedErr: "slconfFile parameter of wrong type: false (expected string)",
		},
		{
			name:        "wrong type for uncOutput",
			argsMap:     Args{"uncOutput": "ohnowinders"},
			expectedErr: "uncOutput parameter of wrong type: ohnowinders (expected bool)",
		},
		{
			name:        "wrong type for machineReadable",
			argsMap:     Args{"machineReadable": 9001},
			expectedErr: "machineReadable parameter of wrong type: 9001 (expected bool)",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clearArgs(argsMap)
			_, err := api.Locate(tc.argsMap)
			assert.EqualError(t, err, tc.expectedErr)
		})
	}
}

func TestLocateCmdUpdateRequired(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	clearArgs(argsMap)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgsTest, nil)
	systemMock.EXPECT().OSIsNotExist("test/pkgA/path").AnyTimes().Return(true)
	systemMock.EXPECT().OSIsNotExist("test/pkgB/path").AnyTimes().Return(false)
	systemMock.EXPECT().OSIsNotExist("test/pkgC/path").AnyTimes().Return(false)
	setupBoilerplateToolSyncMocks(t, false)

	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()
	syncToolsFunc = SyncToolsTest

	argsMap["ids"] = []string{"pkgB"}
	argsMap[metadata.ArgJsonOutput] = true
	res, err := api.Locate(argsMap)

	assert.Nil(t, err)
	assert.False(t, res == "", res)
	var pkgs []metadata.LocalPackage
	err = json.Unmarshal([]byte(res), &pkgs)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(pkgs))
	assert.Equal(t, 1, len(pkgs))
	assert.Equal(t, "pkgB", pkgs[0].Id)
	expectedPath := filepath.FromSlash("test/pkgB/path")
	assert.Equal(t, expectedPath, pkgs[0].Path)
	assert.Equal(t, "0.0.2", pkgs[0].Version)
}

func TestLocateReadTools(t *testing.T) {
	clearArgs(argsMap)
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	// GlobalSltDir is mockSltDir/slt, so SyncTools looks next to that for tools.json.
	toolsFile := filepath.Join(mockSltDir, "tools.json")
	data, err := os.ReadFile(toolsFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	toolsFileCopy := filepath.Join(mockSltDir, "toolsCopy.json")
	f, err := os.Create(toolsFileCopy)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	defer func() {
		f.Close()
		os.Remove(toolsFileCopy)
	}()
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(toolsFile).AnyTimes().Return(data, nil)
	systemMock.EXPECT().OSCreate(toolsFileCopy).AnyTimes().Return(f, nil)
	systemMock.EXPECT().OSRename(toolsFileCopy, toolsFile).AnyTimes().Return(nil)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	systemMock.EXPECT().OSCwd().AnyTimes().DoAndReturn(func() (string, error) {
		return util.NewSystemAPI().OSCwd()
	})

	argsMap["ids"] = []string{"toolchain"}
	argsMap[metadata.ArgJsonOutput] = true
	res, err := api.Locate(argsMap)

	assert.Nil(t, err)
	assert.False(t, res == "", res)
}

func TestLocateOSReadFileError(t *testing.T) {
	clearArgs(argsMap)
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(nil, errors.New("ReadLocals error"))
	systemMock.EXPECT().OSCwd().AnyTimes().DoAndReturn(func() (string, error) {
		return util.NewSystemAPI().OSCwd()
	})

	argsMap["ids"] = []string{"toolchain"}
	argsMap[metadata.ArgJsonOutput] = true
	_, err := api.Locate(argsMap)

	assert.EqualError(t, err, "ReadLocals error")
}

func TestDoSearch(t *testing.T) {
	clearArgs(argsMap)
	ret := doSearch(
		[]metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:      "pkgA",
					Version: "1.2.3",
				},
			},
		},
		[]string{"pkgA/1.2.3"},
	)
	assert.True(t, len(ret) > 0)
	if len(ret) > 0 {
		assert.Equal(t, "1.2.3", ret[0].Version)
	}
}

// func TestReadToolsError(t *testing.T) {
// 	clearArgs(argsMap)
// 	ctrl := gomock.NewController(t)
// 	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
// 	systemMock = mockUtil.NewMockSystemAPI(ctrl)
// 	mockUtilAPI.EXPECT().SltDir().Times(1).Return("sltDir")
// 	systemMock.EXPECT().OSIsNotExist(gomock.Any()).Times(1).Return(false)
// 	systemMock.EXPECT().OSReadFile(gomock.Any()).Times(1).Return(nil, errors.New("OSReadFile error"))
// 	systemMock.EXPECT().OSCwd().AnyTimes().DoAndReturn(func() (string, error) {
// 		return util.NewSystemAPI().OSCwd()
// 	})

// 	core := Core{system: systemMock, util: mockUtilAPI}
// 	ret, err := core.readTools()

// 	assert.Nil(t, ret)
// 	assert.EqualError(t, err, "OSReadFile error")
// }

// Created by GitHub Copilot
// Test filterLocateResults to ensure v5-tool packages are filtered out when SkipV5ToolSetting is "true"
func TestFilterLocateResults_SkipV5Tool(t *testing.T) {
	type testCase struct {
		name           string
		pkgs           []metadata.LocalPackage
		expectedCount  int
		expectedPkgIds []string
	}

	cases := []testCase{
		{
			name: "v5-tool package in middle of list is filtered out",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:          "pkgA",
						Version:     "1.0.0",
						PackageType: "regular-package",
					},
					Path: "test/pkgA/path",
				},
				{
					Package: metadata.Package{
						Id:          "pkgB",
						Version:     "2.0.0",
						PackageType: metadata.PackageTypeV5tool,
					},
					Path: "test/pkgB/path",
				},
				{
					Package: metadata.Package{
						Id:          "pkgC",
						Version:     "3.0.0",
						PackageType: "another-package",
					},
					Path: "test/pkgC/path",
				},
			},
			expectedCount:  2,
			expectedPkgIds: []string{"pkgA", "pkgC"},
		},
		{
			name: "single v5-tool package results in empty output",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:          "pkgV5",
						Version:     "1.0.0",
						PackageType: metadata.PackageTypeV5tool,
					},
					Path: "test/pkgV5/path",
				},
			},
			expectedCount:  0,
			expectedPkgIds: []string{},
		},
		{
			name: "last item is v5-tool package and is correctly filtered out",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:          "pkgA",
						Version:     "1.0.0",
						PackageType: "regular-package",
					},
					Path: "test/pkgA/path",
				},
				{
					Package: metadata.Package{
						Id:          "pkgV5Last",
						Version:     "2.0.0",
						PackageType: metadata.PackageTypeV5tool,
					},
					Path: "test/pkgV5Last/path",
				},
			},
			expectedCount:  1,
			expectedPkgIds: []string{"pkgA"},
		},
		{
			name: "first item is v5-tool package and is correctly filtered out",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:          "pkgV5Last",
						Version:     "2.0.0",
						PackageType: metadata.PackageTypeV5tool,
					},
					Path: "test/pkgV5Last/path",
				},
				{
					Package: metadata.Package{
						Id:          "pkgA",
						Version:     "1.0.0",
						PackageType: "regular-package",
					},
					Path: "test/pkgA/path",
				},
			},
			expectedCount:  1,
			expectedPkgIds: []string{"pkgA"},
		},
	}

	for _, theCase := range cases {
		t.Run(theCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
			core := Core{util: mockUtilAPI}

			// Mock GetConfigVal to return "true" for SkipV5ToolSetting
			mockUtilAPI.EXPECT().GetConfigVal(metadata.SkipV5ToolSetting).Return("true", nil)

			// Call filterLocateResults directly
			result, err := core.filterLocateResults(theCase.pkgs, nil, false, nil, false)

			// Assert no error
			assert.Nil(t, err)

			// Assert expected count
			assert.Equal(t, theCase.expectedCount, len(result))

			// Verify no v5-tool packages remain
			for _, pkg := range result {
				assert.NotEqual(t, metadata.PackageTypeV5tool, pkg.PackageType)
			}

			// Verify expected package IDs
			for i, expectedId := range theCase.expectedPkgIds {
				if i < len(result) {
					assert.Equal(t, expectedId, result[i].Id)
				}
			}
		})
	}
}

func TestFilterPkgsBySlContext(t *testing.T) {
	t.Run("nil slData returns all packages", func(t *testing.T) {
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    "test/pkg1/path",
			},
			{
				Package: metadata.Package{Id: "pkg2", Version: "2.0.0"},
				Path:    "test/pkg2/path",
			},
		}

		result := filterPkgsBySlContext(pkgs, nil)
		assert.Equal(t, pkgs, result, "nil slData should return all packages unchanged")
	})

	t.Run("empty allNormalisedPathsSet returns empty result", func(t *testing.T) {
		slData := slConfData{}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    "test/pkg1/path",
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Empty(t, result, "empty paths set should return no packages")
	})

	t.Run("package path matches directly - line 245", func(t *testing.T) {
		// Test case for line 245: when pkgPathN matches in allNormalisedPathsSet
		pkgPath := "test/pkg1/path"
		slData := slConfData{
			"sdk-package-paths": []any{pkgPath},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    pkgPath,
			},
			{
				Package: metadata.Package{Id: "pkg2", Version: "2.0.0"},
				Path:    "test/pkg2/path",
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Equal(t, 1, len(result), "Should return only matching package")
		assert.Equal(t, "pkg1", result[0].Id, "Should return pkg1")
		assert.Equal(t, pkgPath, result[0].Path, "Should have correct path")
	})

	t.Run("subpackage path matches - line 250", func(t *testing.T) {
		// Test case for line 250: when subpackage path matches in allNormalisedPathsSet
		subPkgPath := "test/subpkg/path"
		slData := slConfData{
			"tools": []any{subPkgPath},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "parentPkg", Version: "1.0.0"},
				Path:    "test/parent/path", // Parent path doesn't match
				Subpackages: []metadata.LocalSubPackage{
					{
						Id:      "subpkg",
						Version: "1.0.0",
						Path:    subPkgPath, // Subpackage path matches
					},
				},
			},
			{
				Package: metadata.Package{Id: "otherPkg", Version: "2.0.0"},
				Path:    "test/other/path",
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Equal(t, 1, len(result), "Should return parent package when subpackage matches")
		assert.Equal(t, "parentPkg", result[0].Id, "Should return parent package")
		assert.Equal(t, 1, len(result[0].Subpackages), "Should preserve subpackages")
	})

	t.Run("both package and subpackage paths match", func(t *testing.T) {
		pkgPath := "test/pkg1/path"
		subPkgPath := "test/subpkg/path"
		slData := slConfData{
			"sdk-package-paths": []any{pkgPath, subPkgPath},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    pkgPath, // Direct match
				Subpackages: []metadata.LocalSubPackage{
					{
						Id:      "subpkg",
						Version: "1.0.0",
						Path:    subPkgPath, // Also matches
					},
				},
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Equal(t, 1, len(result), "Should return package when both paths match")
		assert.Equal(t, "pkg1", result[0].Id, "Should return correct package")
	})

	t.Run("subpackage path matches but package already in filteredPackages", func(t *testing.T) {
		// Test that containsPkg prevents duplicate addition
		pkgPath := "test/pkg1/path"
		subPkgPath := "test/subpkg/path"
		slData := slConfData{
			"sdk-package-paths": []any{pkgPath, subPkgPath},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    pkgPath, // Direct match - added first
				Subpackages: []metadata.LocalSubPackage{
					{
						Id:      "subpkg",
						Version: "1.0.0",
						Path:    subPkgPath, // Also matches, but package already added
					},
				},
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Equal(t, 1, len(result), "Should not add duplicate package")
		assert.Equal(t, "pkg1", result[0].Id, "Should return package only once")
	})

	t.Run("multiple packages with mixed matches", func(t *testing.T) {
		pkg1Path := "test/pkg1/path"
		subPkg2Path := "test/subpkg2/path"
		slData := slConfData{
			"sdk-package-paths": []any{pkg1Path},
			"tools":             []any{subPkg2Path},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    pkg1Path, // Direct match
			},
			{
				Package: metadata.Package{Id: "pkg2", Version: "2.0.0"},
				Path:    "test/pkg2/path", // No match
				Subpackages: []metadata.LocalSubPackage{
					{
						Id:      "subpkg2",
						Version: "1.0.0",
						Path:    subPkg2Path, // Subpackage matches
					},
				},
			},
			{
				Package: metadata.Package{Id: "pkg3", Version: "3.0.0"},
				Path:    "test/pkg3/path", // No match
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Equal(t, 2, len(result), "Should return both matching packages")
		resultIds := []string{result[0].Id, result[1].Id}
		assert.Contains(t, resultIds, "pkg1", "Should contain pkg1")
		assert.Contains(t, resultIds, "pkg2", "Should contain pkg2 (via subpackage match)")
		assert.NotContains(t, resultIds, "pkg3", "Should not contain pkg3")
	})

	t.Run("path normalization with filepath.Clean", func(t *testing.T) {
		// Test that paths are normalized correctly
		pkgPath := "test/../test/pkg1/path" // Will be cleaned to "test/pkg1/path"
		normalizedPath := filepath.Clean(pkgPath)
		slData := slConfData{
			"sdk-package-paths": []any{normalizedPath},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    pkgPath, // Path with redundant elements
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Equal(t, 1, len(result), "Should match after path normalization")
		assert.Equal(t, "pkg1", result[0].Id, "Should return correct package")
	})

	t.Run("UNC prefix removal", func(t *testing.T) {
		// Test that UNC prefixes are removed before comparison
		uncPath := "\\\\?\\C:\\test\\pkg1\\path"
		normalPath := "C:\\test\\pkg1\\path"
		slData := slConfData{
			"sdk-package-paths": []any{normalPath},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    uncPath, // Path with UNC prefix
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Equal(t, 1, len(result), "Should match after UNC prefix removal")
		assert.Equal(t, "pkg1", result[0].Id, "Should return correct package")
	})

	t.Run("no matches returns empty result", func(t *testing.T) {
		slData := slConfData{
			"sdk-package-paths": []any{"test/other/path"},
		}
		pkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{Id: "pkg1", Version: "1.0.0"},
				Path:    "test/pkg1/path", // No match
			},
			{
				Package: metadata.Package{Id: "pkg2", Version: "2.0.0"},
				Path:    "test/pkg2/path", // No match
				Subpackages: []metadata.LocalSubPackage{
					{
						Id:      "subpkg",
						Version: "1.0.0",
						Path:    "test/subpkg/path", // No match
					},
				},
			},
		}

		result := filterPkgsBySlContext(pkgs, &slData)
		assert.Empty(t, result, "Should return empty when no paths match")
	})
}

func TestDoLocate_RejectTilde(t *testing.T) {
	core := Core{}
	got, err := core.doLocate([]string{"~1.2.3"})
	assert.Nil(t, got)
	require.Error(t, err)
	assert.EqualError(t, err, `"~1.2.3" locate command does not support ~`)
}

func TestDoLocate_MultipleExplicitVersionsAcrossSources(t *testing.T) {
	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()

	syncToolsFunc = func(_ *Core, _ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
		return metadata.ToolsPackagesMap{
			"simplicity-sdk": {
				{
					Version: "2026.6.1",
					Path:    "test/simplicity-sdk/2026.6.1/path",
				},
			},
		}, nil
	}

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "simplicity-sdk",
				Version: "2025.12.1",
			},
			Path: "test/simplicity-sdk/2025.12.1/path",
		},
	}

	core := Core{}
	got, err := core.doLocate([]string{
		"simplicity-sdk/2026.6.1",
		"simplicity-sdk/2025.12.1",
	}, localPkgs)
	require.NoError(t, err)
	assert.Len(t, got, 2)
	assertPackageListingContains(t, got, "simplicity-sdk", "test/simplicity-sdk/2026.6.1/path", "2026.6.1")
	assertPackageListingContains(t, got, "simplicity-sdk", "test/simplicity-sdk/2025.12.1/path", "2025.12.1")
}

func TestDoLocate_OverlappingRefsDoNotDuplicatePackages(t *testing.T) {
	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()

	syncToolsFunc = func(_ *Core, _ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
		return metadata.ToolsPackagesMap{}, nil
	}

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "simplicity-sdk",
				Version: "2025.12.1",
			},
			Path: "test/simplicity-sdk/2025.12.1/path",
		},
		{
			Package: metadata.Package{
				Id:      "simplicity-sdk",
				Version: "2026.6.1",
			},
			Path: "test/simplicity-sdk/2026.6.1/path",
		},
	}

	core := Core{}
	got, err := core.doLocate([]string{
		"simplicity-sdk",
		"simplicity-sdk/2026.6.1",
	}, localPkgs)
	require.NoError(t, err)
	assert.Len(t, got, 2)
	assertPackageListingContains(t, got, "simplicity-sdk", "test/simplicity-sdk/2025.12.1/path", "2025.12.1")
	assertPackageListingContains(t, got, "simplicity-sdk", "test/simplicity-sdk/2026.6.1/path", "2026.6.1")
}

func TestDoLocate_DoesNotMutateRequestedRefs(t *testing.T) {
	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()

	syncToolsFunc = func(_ *Core, _ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
		return metadata.ToolsPackagesMap{
			"pkgA": {
				{
					Version: "2.0.0",
					Path:    "test/pkgA/2.0.0/path",
				},
			},
		}, nil
	}

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "pkgB",
				Version: "1.0.0",
			},
			Path: "test/pkgB/1.0.0/path",
		},
	}

	refs := []string{"pkgA", "pkgB/1.0.0"}
	core := Core{}
	got, err := core.doLocate(refs, localPkgs)
	require.NoError(t, err)
	assert.Len(t, got, 2)
	assert.Equal(t, []string{"pkgA", "pkgB/1.0.0"}, refs)
	assertPackageListingContains(t, got, "pkgA", "test/pkgA/2.0.0/path", "2.0.0")
	assertPackageListingContains(t, got, "pkgB", "test/pkgB/1.0.0/path", "1.0.0")
}

func TestFilterLocateResults_PreservesExplicitVersionsWhenLimitingLatest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	core := Core{util: mockUtilAPI}
	mockUtilAPI.EXPECT().GetConfigVal(metadata.SkipV5ToolSetting).Return("false", nil)

	pkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "simplicity-sdk",
				Version:       "2025.12.1",
				InstallerType: metadata.ConanEngine,
			},
			Path: "test/simplicity-sdk/2025.12.1/path",
		},
		{
			Package: metadata.Package{
				Id:            "simplicity-sdk",
				Version:       "2026.6.1",
				InstallerType: metadata.ConanEngine,
			},
			Path: "test/simplicity-sdk/2026.6.1/path",
		},
	}

	got, err := core.filterLocateResults(pkgs, []string{
		"simplicity-sdk/2025.12.1",
		"simplicity-sdk/2026.6.1",
	}, true, nil, false)
	require.NoError(t, err)
	assert.Len(t, got, 2)
	assertPackageListingContains(t, got, "simplicity-sdk", "test/simplicity-sdk/2025.12.1/path", "2025.12.1")
	assertPackageListingContains(t, got, "simplicity-sdk", "test/simplicity-sdk/2026.6.1/path", "2026.6.1")
}

func TestFilterLocateResults_MixedBareAndExactRefs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	core := Core{util: mockUtilAPI}
	mockUtilAPI.EXPECT().GetConfigVal(metadata.SkipV5ToolSetting).Return("false", nil)

	pkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "1.0.0",
				InstallerType: metadata.ConanEngine,
			},
			Path: "test/pkgA/1.0.0/path",
		},
		{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "2.0.0",
				InstallerType: metadata.ConanEngine,
			},
			Path: "test/pkgA/2.0.0/path",
		},
		{
			Package: metadata.Package{
				Id:            "pkgB",
				Version:       "1.0.0",
				InstallerType: metadata.ConanEngine,
			},
			Path: "test/pkgB/1.0.0/path",
		},
	}

	got, err := core.filterLocateResults(pkgs, []string{
		"pkgA/1.0.0",
		"pkgA",
		"pkgB",
	}, true, nil, false)
	require.NoError(t, err)
	assert.Len(t, got, 3)
	assertPackageListingContains(t, got, "pkgA", "test/pkgA/1.0.0/path", "1.0.0")
	assertPackageListingContains(t, got, "pkgA", "test/pkgA/2.0.0/path", "2.0.0")
	assertPackageListingContains(t, got, "pkgB", "test/pkgB/1.0.0/path", "1.0.0")
}

func TestGetLocateResult_NoResultsFound(t *testing.T) {
	core := Core{}
	out, err := core.getLocateResult([]metadata.LocalPackage{}, locateParams{})
	assert.Empty(t, out)
	require.Error(t, err)
	assert.EqualError(t, err, "no results found")
}

func TestGetLocateResult_SortsDeterministically(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	core := Core{util: mockUtilAPI}

	retPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgB",
				Version:       "1.0.0",
				InstallerType: metadata.ConanEngine,
				PackageType:   "sdk",
			},
			Path: "test/pkgB/1.0.0/path",
		},
		{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "2.0.0",
				InstallerType: metadata.ConanEngine,
				PackageType:   "sdk",
			},
			Path: "test/pkgA/2.0.0/path",
		},
		{
			Package: metadata.Package{
				Id:            "pkgA",
				Version:       "1.0.0",
				InstallerType: metadata.ConanEngine,
				PackageType:   "sdk",
			},
			Path: "test/pkgA/1.0.0/path",
		},
	}

	out, err := core.getLocateResult(retPkgs, locateParams{isJson: true})
	require.NoError(t, err)
	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 3)
	assert.Equal(t, "pkgA", got[0].Id)
	assert.Equal(t, "1.0.0", got[0].Version)
	assert.Equal(t, "pkgA", got[1].Id)
	assert.Equal(t, "2.0.0", got[1].Version)
	assert.Equal(t, "pkgB", got[2].Id)
	assert.Equal(t, "1.0.0", got[2].Version)
}

func TestLocate_NoResultsFound(t *testing.T) {
	ctrl := initMocksForLocate(t)
	defer ctrl.Finish()
	setupBoilerplateToolSyncMocks(t, true)

	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()
	syncToolsFunc = SyncToolsTest

	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(localPkgsTest, nil)

	clearArgs(argsMap)
	argsMap["ids"] = []string{"nonexistent_package_id"}
	argsMap["machineReadable"] = true
	argsMap[metadata.ArgLimitLatestVersion] = true

	_, err := api.Locate(argsMap)
	require.Error(t, err)
	assert.EqualError(t, err, "no results found")
}

// --- Identity-aware locate tests ---

func TestLocatePkgSatisfiesRef_Identity(t *testing.T) {
	conanPkg := func(id, version, ref string) metadata.LocalPackage {
		return metadata.LocalPackage{
			Package: metadata.Package{
				Id:            id,
				Version:       version,
				InstallerType: metadata.ConanEngine,
				Reference:     ref,
			},
		}
	}
	archivePkg := func(id, version string) metadata.LocalPackage {
		return metadata.LocalPackage{
			Package: metadata.Package{
				Id:            id,
				Version:       version,
				InstallerType: "archive",
			},
		}
	}

	tests := []struct {
		name string
		pkg  metadata.LocalPackage
		ref  string
		want bool
	}{
		{"bare id matches archive", archivePkg("boards", "1.0.0"), "boards", true},
		{"bare id matches conan", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs"), "boards", true},
		{"bare id no match", archivePkg("boards", "1.0.0"), "cmsis", false},
		{"id/version matches archive", archivePkg("boards", "1.0.0"), "boards/1.0.0", true},
		{"id/version matches conan", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs"), "boards/1.2.0", true},
		{"id/version wrong version", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs"), "boards/1.0.0", false},
		{"id/version@user exact match", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs"), "boards/1.2.0@silabs", true},
		{"id/version@user wrong user", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs"), "boards/1.2.0@other", false},
		{"id/version@user/channel exact", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs/2027-06"), "boards/1.2.0@silabs/2027-06", true},
		{"id/version@user/channel wrong chan", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs/2027-06"), "boards/1.2.0@silabs/other", false},
		{"bare id/version matches both streams", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs/2027-06"), "boards/1.2.0", true},
		{"ref with flags/rrev stripped", conanPkg("boards", "1.2.0", "boards/1.2.0@silabs#abc123"), "boards/1.2.0@silabs", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := locatePkgSatisfiesRef(tt.pkg, tt.ref)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLocateRefHasExplicitVersion_Identity(t *testing.T) {
	tests := []struct {
		ref  string
		want bool
	}{
		{"boards", false},
		{"boards/1.2.0", true},
		{"boards/1.2.0@silabs", true},
		{"boards/1.2.0@silabs/2027-06", true},
		{"boards@silabs", false},
	}
	for _, tt := range tests {
		t.Run(tt.ref, func(t *testing.T) {
			assert.Equal(t, tt.want, locateRefHasExplicitVersion(tt.ref))
		})
	}
}

func TestLocatePkgRef_Identity(t *testing.T) {
	tests := []struct {
		name string
		pkg  metadata.LocalPackage
		want string
	}{
		{
			"archive returns id/version",
			metadata.LocalPackage{
				Package: metadata.Package{Id: "gcc", Version: "12.0", InstallerType: "archive"},
			},
			"gcc/12.0",
		},
		{
			"conan returns normalized ref",
			metadata.LocalPackage{
				Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.2.0@silabs#abc123"},
			},
			"boards/1.2.0@silabs",
		},
		{
			"conan with channel",
			metadata.LocalPackage{
				Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.2.0@silabs/2027-06#rev"},
			},
			"boards/1.2.0@silabs/2027-06",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, locatePkgRef(tt.pkg))
		})
	}
}

func TestDoSearch_Identity(t *testing.T) {
	silabsPkg := metadata.LocalPackage{
		Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.2.0@silabs"},
		Path:    "path/silabs",
	}
	channelPkg := metadata.LocalPackage{
		Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.2.0@silabs/2027-06"},
		Path:    "path/2027-06",
	}
	pkgs := []metadata.LocalPackage{silabsPkg, channelPkg}

	tests := []struct {
		name    string
		ids     []string
		wantLen int
	}{
		{"bare id returns both streams", []string{"boards"}, 2},
		{"id/version returns both streams", []string{"boards/1.2.0"}, 2},
		{"id/version@user returns one stream", []string{"boards/1.2.0@silabs"}, 1},
		{"id/version@user/channel returns one stream", []string{"boards/1.2.0@silabs/2027-06"}, 1},
		{"empty ids returns all", []string{}, 2},
		{"wrong id returns none", []string{"cmsis"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := doSearch(pkgs, tt.ids)
			assert.Len(t, got, tt.wantLen)
		})
	}
}

// TestFilterLocateResultsLatestByID_GroupsByBareID verifies the latest-filter groups by
// bare Id, so sibling Conan release streams compete on version and a single package wins.
// `locate` (without --all) and `where` are contractually single-result; --all bypasses this filter.
func TestFilterLocateResultsLatestByID_GroupsByBareID(t *testing.T) {
	tests := []struct {
		name        string
		pkgs        []metadata.LocalPackage
		wantVersion string
		wantPath    string
	}{
		{
			// The reported aiml case: the channel-less stream holds the higher version.
			name: "higher version in channel-less stream wins",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "aiml", Version: "3.1.0-alpha.3", InstallerType: metadata.ConanEngine, Reference: "aiml/3.1.0-alpha.3@silabs/2027-06#847e1ded"},
					Path:    "path/aiml/alpha3/2027-06",
				},
				{
					Package: metadata.Package{Id: "aiml", Version: "3.1.0-alpha.7", InstallerType: metadata.ConanEngine, Reference: "aiml/3.1.0-alpha.7@silabs#5891ebe2"},
					Path:    "path/aiml/alpha7/silabs",
				},
			},
			wantVersion: "3.1.0-alpha.7",
			wantPath:    "path/aiml/alpha7/silabs",
		},
		{
			// A channel stream can also win - the channel is a stream id, not a version.
			name: "higher version in channel stream wins",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "boards", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.0.0@silabs"},
					Path:    "path/boards/1.0.0/silabs",
				},
				{
					Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.2.0@silabs/2027-06"},
					Path:    "path/boards/1.2.0/2027-06",
				},
			},
			wantVersion: "1.2.0",
			wantPath:    "path/boards/1.2.0/2027-06",
		},
		{
			// Equal versions across streams: first encountered wins (no stream preference).
			name: "equal versions across streams keep the first encountered",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.2.0@silabs"},
					Path:    "path/boards/1.2.0/silabs",
				},
				{
					Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.2.0@silabs/2027-06"},
					Path:    "path/boards/1.2.0/2027-06",
				},
			},
			wantVersion: "1.2.0",
			wantPath:    "path/boards/1.2.0/silabs",
		},
		{
			// Two recipe revisions of the same id/version also collapse to one row.
			name: "two recipe revisions of the same version collapse",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "board_drivers", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "board_drivers/1.0.0@silabs#c71c5dd2"},
					Path:    "path/board095a7fab73021",
				},
				{
					Package: metadata.Package{Id: "board_drivers", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "board_drivers/1.0.0@silabs#049d5c5e"},
					Path:    "path/boarde5f6e0a94b744",
				},
			},
			wantVersion: "1.0.0",
			wantPath:    "path/board095a7fab73021",
		},
		{
			// Archive packages were already grouped by bare Id - no behaviour change.
			name: "archive id/version still picks the highest version",
			pkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine},
					Path:    "path/zap/old",
				},
				{
					Package: metadata.Package{Id: "zap", Version: "2026.09.01", InstallerType: metadata.ArchiveEngine},
					Path:    "path/zap/new",
				},
			},
			wantVersion: "2026.09.01",
			wantPath:    "path/zap/new",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			latestMap, err := filterLocateResultsLatestByID(tt.pkgs)
			require.NoError(t, err)
			require.Len(t, latestMap, 1, "sibling streams must collapse into a single id bucket")

			entry, ok := latestMap[tt.pkgs[0].Id]
			require.True(t, ok, "expected bucket keyed by bare id %q", tt.pkgs[0].Id)
			assert.Equal(t, tt.wantVersion, entry.localPkg.Version)
			assert.Equal(t, tt.wantPath, entry.localPkg.Path)
		})
	}
}

func TestDoLocate_EnrichByPath(t *testing.T) {
	syncToolsFuncBackup := syncToolsFunc
	defer func() { syncToolsFunc = syncToolsFuncBackup }()

	// Two tools rows for same id/version but different paths (dual-stream scenario)
	syncToolsFunc = func(_ *Core, _ []metadata.LocalPackage, _ []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
		return metadata.ToolsPackagesMap{
			"boards": {
				{Version: "1.2.0", Path: "path/silabs", Type: "sdk"},
				{Version: "1.2.0", Path: "path/2027-06", Type: "sdk"},
			},
		}, nil
	}

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: "sdk", Reference: "boards/1.2.0@silabs#rrev1"},
			Path:    "path/silabs",
		},
		{
			Package: metadata.Package{Id: "boards", Version: "1.2.0", InstallerType: metadata.ConanEngine, PackageType: "sdk", Reference: "boards/1.2.0@silabs/2027-06#rrev2"},
			Path:    "path/2027-06",
		},
	}

	core := Core{}
	got, err := core.doLocate([]string{"boards"}, localPkgs)
	require.NoError(t, err)
	assert.Len(t, got, 2)

	// Both should be enriched with local data (have InstallerType and Reference)
	for _, pkg := range got {
		assert.Equal(t, metadata.ConanEngine, pkg.InstallerType, "should be enriched from local")
		assert.NotEmpty(t, pkg.Reference, "should have Reference from local enrichment")
	}
	assertPackageListingContains(t, got, "boards", "path/silabs", "1.2.0")
	assertPackageListingContains(t, got, "boards", "path/2027-06", "1.2.0")
}
