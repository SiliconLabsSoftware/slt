/*******************************************************************************
 * @file
 * @brief Tests package listing, filtering, and formatting by package type.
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

//Package metadata unit tests
package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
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
	mock_assets "slt/slt_libs/mocks/assets"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mock_enginesapi "slt/slt_libs/mocks/engine"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestListPrintIdsJson(t *testing.T) {
	initMocks(t)

	argsMap["ids"] = []string{}
	argsMap["packageIds"] = true
	argsMap[metadata.ArgFileName] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap[metadata.ArgJsonOutput] = true
	res, err := api.List(argsMap)
	assert.Nil(t, err)
	var ids []string
	err = json.Unmarshal([]byte(res), &ids)
	assert.Nil(t, err, "error parsing list json")
	assert.True(t, slices.Contains(ids, "matter"), "'matter' shall be in the resulted ids")
	assert.True(t, slices.Contains(ids, "sdm"), "'sdm' shall be in the resulted ids")
	assert.True(t, slices.Contains(ids, "com.silabs.ss.ui.feature"), "'com.silabs.ss.ui.feature' shall be in the resulted ids")
	assert.True(t, slices.Contains(ids, "zigbee"), "'zigbee' shall be in the resulted ids")
}

func TestListPrintIdsJsonIncludesReleaseStreams(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	assetsAPI := mock_assets.NewMockAssetsAPI(ctrl)
	assetsAPI.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsAPI.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)

	utilAPI := mock_util.NewMockUtilAPI(ctrl)
	utilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	utilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	utilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)

	core := NewCoreExt(assetsAPI, util.NewSystemAPI(), mock_enginesapi.NewMockEngineManagerAPI(ctrl), utilAPI, apack.NewApackAPI())

	res, err := core.List(Args{
		"ids":                  []string{},
		"packageIds":           false,
		metadata.ArgFileName:   "",
		"deps":                 false,
		"listVersions":         false,
		"filterVersion":        "",
		"engine":               "",
		metadata.ArgJsonOutput: true,
		"uncOutput":            false,
		metadata.ArgSettings:   map[string]string{},
	})
	require.NoError(t, err)

	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(res), &payload))
	assert.True(t, slices.Contains(payload.Packages, "matter"))
	assert.Equal(t, []string{"2025-6-1", "2026-12", "2027-6"}, payload.ReleaseStreams)
}

func TestPrintDepsIdsError(t *testing.T) {
	argsMap["ids"] = []string{}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = true
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true

	api := NewCoreAPI()
	_, err := api.List(argsMap)
	assert.EqualError(t, err, "id for dependencies list missed")
}

func TestPrintIdsError(t *testing.T) {
	argsMap["ids"] = []string{"id1", "id2"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = true
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true

	api := NewCoreAPI()
	_, err := api.List(argsMap)
	assert.EqualError(t, err, "it shall be only one id for dependencies list")
}

func TestPrintDepsIds(t *testing.T) {
	initMocks(t)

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
	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(depsArchive, nil)
	enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)

	argsMap["ids"] = []string{"sdm"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = true
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = "0.99.20"
	argsMap["json"] = true

	strJSON, err := api.List(argsMap)

	var depsActual []metadata.Dependency
	assert.Nil(t, err)
	err = json.Unmarshal([]byte(strJSON), &depsActual)
	assert.Nil(t, err, fmt.Sprintf("Unexpected error :%s", err))
	assert.Equal(t, 3, len(depsActual))
	assert.Equal(t, "sdm", depsActual[0].Id)

	argsMap["ids"] = []string{"sdm"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = true
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true

	strJSON, err = api.List(argsMap)

	assert.Nil(t, err)
	err = json.Unmarshal([]byte(strJSON), &depsActual)
	assert.Nil(t, err, fmt.Sprintf("Unexpected error :%s", err))
	assert.Equal(t, 3, len(depsActual))
	assert.Equal(t, "sdm", depsActual[0].Id)

	argsMap["ids"] = []string{"sdm"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = true
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = false

	_, err = api.List(argsMap)
	assert.Nil(t, err)

	argsMap["ids"] = []string{"unknown"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = true
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = false

	_, err = api.List(argsMap)
	assert.Contains(t, err.Error(), "not found in the manifest")
}

func initMocksForList(t *testing.T) {
	ctrl := gomock.NewController(t)
	assetsMock = mock_assets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	enginesManagerAPIMock = mock_enginesapi.NewMockEngineManagerAPI(ctrl)
	enginesAPIMockConan = mock_enginesapi.NewMockEngineAPI(ctrl)
	enginesAPIMockArchive = mock_enginesapi.NewMockEngineAPI(ctrl)
	enginesAPIMockP2 = mock_enginesapi.NewMockEngineAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())

	util := util.NewUtilAPI()
	mockUtilAPI.EXPECT().ConvertToFromUnc(false, gomock.Any()).AnyTimes().DoAndReturn(func(val bool, input string) string {
		return util.ConvertToFromUnc(val, input)
	})
}

func prepareObjectsForList() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mockSltDir = filepath.Join(wd, "../../slt_libs/mocks/data/")

	manifestFileName = filepath.Join(wd, "../../slt_libs/mocks/data/manifest/manifest.json")
	manifestDir = filepath.Dir(manifestFileName)

	filenameRecipe = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/developer.slt")
	filenameRecipeP2 = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/developerP2.slt")
	filenameRecipePkg2 = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/pkg2.slt")
}

// When the passed arguments to List are of the wrong type, we get proper warnings
// Created by GitHub Copilot
func TestBadData(t *testing.T) {
	api := NewCoreAPI()

	testCases := []struct {
		// name for test reporting
		name string
		// actual input to List
		argsMap Args
		// the error message we expect
		expectedErr string
	}{
		{
			name: "wrong type for ids",
			argsMap: Args{
				"ids": "not a slice",
			},
			expectedErr: "ids parameter of wrong type: not a slice (expected []string)",
		},
		{
			name: "wrong type for packageIds",
			argsMap: Args{
				"packageIds": "not a bool",
			},
			expectedErr: "packageIds parameter of wrong type: not a bool (expected bool)",
		},
		{
			name: "wrong type for fileName",
			argsMap: Args{
				metadata.ArgFileName: 123,
			},
			expectedErr: "fileName parameter of wrong type: 123 (expected string)",
		},
		{
			name: "wrong type for deps",
			argsMap: Args{
				"deps": "not a bool",
			},
			expectedErr: "deps parameter of wrong type: not a bool (expected bool)",
		},
		{
			name: "wrong type for listVersions",
			argsMap: Args{
				"listVersions": "not a bool",
			},
			expectedErr: "listVersions parameter of wrong type: not a bool (expected bool)",
		},
		{
			name: "wrong type for filterVersion",
			argsMap: Args{
				"filterVersion": 456,
			},
			expectedErr: "filterVersion parameter of wrong type: 456 (expected string)",
		},
		{
			name: "wrong type for engine",
			argsMap: Args{
				"engine": true,
			},
			expectedErr: "engine parameter of wrong type: true (expected string)",
		},
		{
			name: "wrong type for json",
			argsMap: Args{
				metadata.ArgJsonOutput: "not a bool",
			},
			expectedErr: "json parameter of wrong type: not a bool (expected bool)",
		},
		{
			name: "wrong type for uncOutput",
			argsMap: Args{
				"uncOutput": "not a bool",
			},
			expectedErr: "uncOutput parameter of wrong type: not a bool (expected bool)",
		},
		{
			name: "wrong type for settings",
			argsMap: Args{
				metadata.ArgSettings: "not a map",
			},
			expectedErr: "settings parameter of wrong type: not a map (expected map[string]string)",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := api.List(tc.argsMap)
			assert.NotNil(t, err)
			assert.Equal(t, tc.expectedErr, err.Error())
		})
	}
}

func TestPrintPackages(t *testing.T) {
	initMocksForList(t)
	prepareObjectsForList()

	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	argsMap["ids"] = []string{"sdm", "sdm-shrike"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true

	strJSON, err := api.List(argsMap)

	var pkgsActual []metadata.Package
	assert.Nil(t, err)
	err = json.Unmarshal([]byte(strJSON), &pkgsActual)
	assert.Nil(t, err, fmt.Sprintf("Unexpected error :%s", err))
	assert.Equal(t, 2, len(pkgsActual))
	assert.Equal(t, "sdm-shrike", pkgsActual[1].Id)

	argsMap["ids"] = []string{"sdm", "sdm-shrike"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = false

	_, err = api.List(argsMap)
	assert.Nil(t, err)

	argsMap["ids"] = []string{"sdm", "sdm-shrike"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = true
	argsMap["filterVersion"] = ""
	argsMap["json"] = true

	strJSON, err = api.List(argsMap)

	var versionActual []string
	assert.Nil(t, err)
	err = json.Unmarshal([]byte(strJSON), &versionActual)
	assert.Nil(t, err, fmt.Sprintf("Unexpected error :%v", err))
	assert.Equal(t, 2, len(versionActual))
	assert.Equal(t, "0.99.20", versionActual[0])

	argsMap["ids"] = []string{"sdm", "sdm-shrike"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = true
	argsMap["filterVersion"] = ""
	argsMap["json"] = false

	_, err = api.List(argsMap)
	assert.Nil(t, err)
}

func TestPrintPackagesV2(t *testing.T) {
	initMocksForList(t)
	coreApi := Core{
		util: mockUtilAPI,
	}
	prepareObjectsForList()
	var pkgs = make([]metadata.Package, 0)
	data, err := os.ReadFile(manifestFileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	if err := json.Unmarshal(data, &pkgs); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "sdm-cli",
				Version: "0.99.20",
			},
			Path: "path1",
		},
		{
			Package: metadata.Package{
				Id:      "sdm-meta",
				Version: "0.99.20",
			},
			Path: "path2",
		},
	}, nil)

	listJSON, err := coreApi.printPackages(pkgs, false, true, []string{"sdm/~", "sdm-meta/~"}, false)

	assert.Nil(t, err)
	var listPkgs = make([]listPkg, 0)
	err = json.Unmarshal([]byte(listJSON), &listPkgs)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	idx := slices.IndexFunc(listPkgs, func(p listPkg) bool { return p.Id == "sdm" })
	assert.True(t, idx != -1)
	assert.Equal(t, "0.99.20", listPkgs[idx].Version)

	idx2 := slices.IndexFunc(listPkgs[idx].Dependencies, func(p dependencyList) bool { return p.Id == "sdm-cli" })
	assert.True(t, idx2 != -1)
	assert.Equal(t, "path1", listPkgs[idx].Dependencies[idx2].Installations[0])

	idx = slices.IndexFunc(listPkgs, func(p listPkg) bool { return p.Id == "sdm-meta" })
	assert.True(t, idx != -1)
	assert.Equal(t, "0.99.20", listPkgs[idx].Version)
	assert.Equal(t, "path2", listPkgs[idx].Installations[0])
}

/**
 * Verifies top-level installation paths are converted when UNC output is requested.
 */
func TestList_PrintPackages_ConvertsTopLevelInstallationsToUnc(t *testing.T) {
	// Set up local package data and the expected UNC conversion.
	ctrl := gomock.NewController(t)
	utilAPI := mock_util.NewMockUtilAPI(ctrl)
	utilAPI.EXPECT().ReadLocals().Return([]metadata.LocalPackage{{
		Package: metadata.Package{
			Id:      "pkg",
			Version: "1.0.0",
		},
		Path: "C:\\packages\\pkg",
	}}, nil)
	utilAPI.EXPECT().ConvertToFromUnc(true, "C:\\packages\\pkg").Return("\\\\server\\share\\pkg")
	core := Core{util: utilAPI}

	// Render the requested package as JSON with UNC output enabled.
	jsonOutput, err := core.printPackages([]metadata.Package{{
		Id:      "pkg",
		Version: "1.0.0",
	}}, false, true, []string{"pkg"}, true)
	require.NoError(t, err)

	// Decode the output and verify the converted top-level installation path.
	var listPkgs []listPkg
	require.NoError(t, json.Unmarshal([]byte(jsonOutput), &listPkgs))
	require.Len(t, listPkgs, 1)
	assert.Equal(t, []string{"\\\\server\\share\\pkg"}, listPkgs[0].Installations)
}

/**
 * Verifies a local package read error does not prevent package-list output.
 */
func TestList_PrintPackages_SkipsLocalEnrichmentWhenReadLocalsFails(t *testing.T) {
	// Set up a local package read failure.
	ctrl := gomock.NewController(t)
	utilAPI := mock_util.NewMockUtilAPI(ctrl)
	utilAPI.EXPECT().ReadLocals().Return(nil, errors.New("cannot read locals"))
	core := Core{util: utilAPI}

	// Render the requested package as JSON despite the local read failure.
	jsonOutput, err := core.printPackages([]metadata.Package{{
		Id:      "pkg",
		Version: "1.0.0",
	}}, false, true, []string{"pkg"}, false)
	require.NoError(t, err)

	// Decode the output and verify that no local installation was added.
	var listPkgs []listPkg
	require.NoError(t, json.Unmarshal([]byte(jsonOutput), &listPkgs))
	require.Len(t, listPkgs, 1)
	assert.Empty(t, listPkgs[0].Installations)
}

func TestPrintPackagesVersionsOrder(t *testing.T) {
	initMocksForList(t)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	coreApi := Core{util: mockUtilAPI}

	pkgs := listOrderPkgs([]string{"1.10.0", "1.2.0", "1.9.0"})
	gotJSON, err := coreApi.printPackages(pkgs, true, true, []string{"pkg"}, false)
	require.NoError(t, err)
	var got []string
	require.NoError(t, json.Unmarshal([]byte(gotJSON), &got))
	assert.Equal(t, []string{"1.2.0", "1.9.0", "1.10.0"}, got)

	_, err = coreApi.printPackages(pkgs, true, false, []string{"pkg"}, false)
	require.NoError(t, err)
}

// oldPkgSemVerOrder is the pre-change slt list <id> sort: PkgSemVer, then
// string order when a version does not parse. Versions that differed only by
// a p2 qualifier or build metadata compared equal, and sort.Slice is not
// stable, so those cases are not asserted.
func oldPkgSemVerOrder(versions []string) []string {
	out := append([]string(nil), versions...)
	sort.Slice(out, func(i, j int) bool {
		vi, err1 := metadata.PkgSemVer(out[i], "archive")
		vj, err2 := metadata.PkgSemVer(out[j], "archive")
		if err1 != nil || err2 != nil {
			return out[i] < out[j]
		}
		return vi.LessThan(vj)
	})
	return out
}

func listOrderPkgs(versions []string) []metadata.Package {
	pkgs := make([]metadata.Package, len(versions))
	for i, version := range versions {
		pkgs[i] = metadata.Package{
			Id:            "pkg",
			Version:       version,
			InstallerType: "archive",
		}
	}
	return pkgs
}

func TestListVersionOrder(t *testing.T) {
	initMocksForList(t)
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	coreApi := Core{util: mockUtilAPI}

	cases := []struct {
		name        string
		input       []string
		expectedOld []string
		expectedNew []string
	}{
		{
			name:        "numeric prerelease identifiers",
			input:       []string{"1.0.0-rc.10", "1.0.0-rc.2", "1.0.0"},
			expectedOld: []string{"1.0.0-rc.2", "1.0.0-rc.10", "1.0.0"},
			expectedNew: []string{"1.0.0-rc.2", "1.0.0-rc.10", "1.0.0"},
		},
		{
			name:        "gcc rel versions",
			input:       []string{"12.2.rel1", "12.2.33", "12.2.9"},
			expectedOld: []string{"12.2.rel1", "12.2.9", "12.2.33"},
			expectedNew: []string{"12.2.9", "12.2.33", "12.2.rel1"},
		},
		{
			name:        "four segment versions",
			input:       []string{"5.8.0", "5.8.0.1", "5.8.1"},
			expectedOld: []string{"5.8.0.1", "5.8.0", "5.8.1"},
			expectedNew: []string{"5.8.0", "5.8.0.1", "5.8.1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedOld, oldPkgSemVerOrder(tc.input))
			if tc.name == "numeric prerelease identifiers" {
				assert.Equal(t, tc.expectedOld, tc.expectedNew)
			} else {
				assert.NotEqual(t, tc.expectedOld, tc.expectedNew)
			}

			pkgs := listOrderPkgs(tc.input)
			versionsJSON, err := coreApi.printPackages(pkgs, true, true, []string{"pkg"}, false)
			require.NoError(t, err)
			var versions []string
			require.NoError(t, json.Unmarshal([]byte(versionsJSON), &versions))
			assert.Equal(t, tc.expectedNew, versions)

			listJSON, err := coreApi.printPackages(listOrderPkgs(tc.input), false, true, []string{"pkg"}, false)
			require.NoError(t, err)
			var listed []listPkg
			require.NoError(t, json.Unmarshal([]byte(listJSON), &listed))
			got := make([]string, len(listed))
			for i := range listed {
				got[i] = listed[i].Version
			}
			assert.Equal(t, tc.expectedNew, got)
		})
	}
}

/**
 * Verifies empty package-list results (text and JSON).
 */
func TestList_PrintPackages_EmptyResults(t *testing.T) {
	// Set up a package request that has no matching version.
	ctrl := gomock.NewController(t)
	utilAPI := mock_util.NewMockUtilAPI(ctrl)
	utilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	core := Core{util: utilAPI}
	pkgs := []metadata.Package{{
		Id:            "commander",
		Version:       "1.0.0",
		InstallerType: metadata.ArchiveEngine,
	}}
	ids := []string{"commander/9.0.0"}

	// Redirect colored stdout and restore global output state after the test.
	prevNoColor := color.NoColor
	prevOutput := color.Output
	rescueStdout := os.Stdout
	color.NoColor = false
	t.Cleanup(func() {
		color.NoColor = prevNoColor
		color.Output = prevOutput
		os.Stdout = rescueStdout
	})

	// Capture the human-readable empty-result output.
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	color.Output = w

	_, err = core.printPackages(pkgs, false, false, ids, false)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	os.Stdout = rescueStdout

	// Verify the empty-result message, version hint, and absence of list output.
	out, readErr := io.ReadAll(r)
	require.NoError(t, readErr)
	output := string(out)
	assert.Contains(t, output, "No packages found.")
	assert.Contains(t, output, "Try `slt list commander --versions` to see all known versions.")
	assert.NotContains(t, output, "Packages content:")
	assert.NotContains(t, output, "\x1b[")

	// Verify JSON output represents the empty package list.
	jsonOutput, err := core.printPackages(pkgs, false, true, ids, false)
	require.NoError(t, err)
	assert.Equal(t, "[]", jsonOutput)
}

func TestListPrintIdsAll(t *testing.T) {
	initMocks(t)

	argsMap["ids"] = []string{}
	argsMap["packageIds"] = true
	argsMap["fileName"] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = false

	prevNoColor := color.NoColor
	prevOutput := color.Output
	color.NoColor = true
	defer func() {
		color.NoColor = prevNoColor
		color.Output = prevOutput
	}()

	rescueStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	color.Output = w

	_, err = api.List(argsMap)
	w.Close()
	os.Stdout = rescueStdout
	out, readErr := io.ReadAll(r)
	require.NoError(t, readErr)
	output := string(out)

	assert.Nil(t, err)
	assert.Contains(t, output, "Tool Packages:")
	assert.Contains(t, output, "SDK Packages:")
	assert.False(t, strings.Contains(output, "\nPackages:") || strings.HasPrefix(output, "Packages:"),
		"legacy flat Packages: header should not appear")
	assert.Contains(t, output, "commander")
	assert.Contains(t, output, "matter")
	assert.Contains(t, output, "git-repo")
}

func TestListPrintIdsAllJson(t *testing.T) {
	initMocks(t)
	argsMap["ids"] = []string{}
	argsMap["packageIds"] = true
	argsMap["fileName"] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true
	expected := "[\n \"sdm\",\n \"commander\",\n \"sdm-shrike\",\n \"slt-cli\",\n \"zigbee\",\n \"slc_cli\",\n \"matter\",\n \"com.silabs.ss.tool.launcher\",\n \"com.silabs.ss.ui.feature\",\n \"com.silabs.ss.backend.new.feature\",\n \"com.silabs.ss.ui.new.feature\",\n \"git-repo\"\n]"

	actual, err := api.List(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}

func TestListSectionForPackageType(t *testing.T) {
	tests := []struct {
		pkgType string
		section string
		visible bool
	}{
		{metadata.PackageTypeTools, listSectionToolPackages, true},
		{metadata.PackageTypeApack, listSectionToolPackages, true},
		{metadata.PackageTypeSoftware, listSectionSoftwarePackages, true},
		{metadata.PackageTypeAdapterFirmware, listSectionToolPackages, true},
		{metadata.PackageTypeV5tool, listSectionToolPackages, true},
		{"studio", listSectionToolPackages, true},
		{metadata.PackageTypeSdk, listSectionSDKPackages, true},
		{metadata.PackageTypeToolchain, listSectionToolchainPackages, true},
		{metadata.PackageTypeOther, "", false},
		{"", "", false},
		{"unknown-type", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.pkgType, func(t *testing.T) {
			section, visible := listSectionForPackageType(tt.pkgType)
			assert.Equal(t, tt.visible, visible)
			assert.Equal(t, tt.section, section)
		})
	}
}

func TestPrintIdsGroupsByPackageType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	core := NewCoreExt(
		mock_assets.NewMockAssetsAPI(ctrl),
		util.NewSystemAPI(),
		mock_enginesapi.NewMockEngineManagerAPI(ctrl),
		mock_util.NewMockUtilAPI(ctrl),
		apack.NewApackAPI(),
	)
	core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
		return manifestReleaseStreamData{
			streams:        []string{"2026-12"},
			installableIds: []string{"commander", "matter", "llvm", "hidden-other", "hidden-empty", "apack-tool", "studio-pkg"},
			installableByType: map[string]string{
				"commander":    metadata.PackageTypeTools,
				"matter":       metadata.PackageTypeSdk,
				"llvm":         metadata.PackageTypeToolchain,
				"hidden-other": metadata.PackageTypeOther,
				"hidden-empty": "",
				"apack-tool":   metadata.PackageTypeApack,
				"studio-pkg":   "studio",
			},
		}, nil
	}

	prevNoColor := color.NoColor
	prevOutput := color.Output
	color.NoColor = true
	defer func() {
		color.NoColor = prevNoColor
		color.Output = prevOutput
	}()

	rescueStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	color.Output = w

	_, err = core.printIds(false, false)
	w.Close()
	os.Stdout = rescueStdout
	out, readErr := io.ReadAll(r)
	require.NoError(t, readErr)
	require.NoError(t, err)
	output := string(out)

	assert.Contains(t, output, "Release Streams:")
	assert.Contains(t, output, "Tool Packages:")
	assert.Contains(t, output, "SDK Packages:")
	assert.Contains(t, output, "Toolchain Packages:")
	assert.False(t, strings.Contains(output, "\nPackages:") || strings.HasPrefix(output, "Packages:"),
		"legacy flat Packages: header should not appear")
	assert.Contains(t, output, "commander")
	assert.Contains(t, output, "apack-tool")
	assert.Contains(t, output, "studio-pkg")
	assert.Contains(t, output, "matter")
	assert.Contains(t, output, "llvm")
	assert.NotContains(t, output, "hidden-other")
	assert.NotContains(t, output, "hidden-empty")

	// Flat JSON still includes hidden types.
	jsonOut, err := core.printIds(true, false)
	require.NoError(t, err)
	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(jsonOut), &payload))
	assert.True(t, slices.Contains(payload.Packages, "hidden-other"))
	assert.True(t, slices.Contains(payload.Packages, "hidden-empty"))
	assert.True(t, slices.Contains(payload.Packages, "commander"))
}

func TestListColumnFormat_StreamsAndPackagesCountedSeparately(t *testing.T) {
	streams := []string{"2026-12"}
	grouped := map[string][]string{
		listSectionToolPackages: {"commander", "a-very-long-tool-package-id"},
		listSectionSDKPackages:  {"matter"},
	}
	usable := 80 - len(listItemIndent)

	streamFormat := listStreamColumnFormat(80, streams)
	assert.Equal(t, len("2026-12"), streamFormat.MaxItemLen)
	assert.Equal(t, listColumnSpaceBuffer, streamFormat.SpaceBuffer)
	assert.Equal(t, usable, streamFormat.TerminalWidth)
	assert.Equal(t, usable/(len("2026-12")+listColumnSpaceBuffer), streamFormat.Columns)

	pkgFormat := listPackageColumnFormat(80, grouped)
	assert.Equal(t, len("a-very-long-tool-package-id"), pkgFormat.MaxItemLen)
	assert.Equal(t, usable/(len("a-very-long-tool-package-id")+listColumnSpaceBuffer), pkgFormat.Columns)
	assert.NotEqual(t, streamFormat.Columns, pkgFormat.Columns)

	// A long release stream does not widen package columns.
	streamFormat = listStreamColumnFormat(80, []string{"release-stream-that-is-longest"})
	assert.Equal(t, len("release-stream-that-is-longest"), streamFormat.MaxItemLen)
	assert.Equal(t, len("a-very-long-tool-package-id"), listPackageColumnFormat(80, grouped).MaxItemLen)
}

func TestGroupPackageIdsBySection(t *testing.T) {
	grouped := groupPackageIdsBySection(map[string]string{
		"zeta":         metadata.PackageTypeTools,
		"alpha":        metadata.PackageTypeTools,
		"matter":       metadata.PackageTypeSdk,
		"hidden-other": metadata.PackageTypeOther,
		"hidden-empty": "",
	})
	assert.Equal(t, []string{"alpha", "zeta"}, grouped[listSectionToolPackages])
	assert.Equal(t, []string{"matter"}, grouped[listSectionSDKPackages])
	assert.Len(t, grouped, 2)
}

func TestPrintDepsFile(t *testing.T) {
	initMocks(t)
	argsMap["ids"] = []string{}
	argsMap["packageIds"] = false
	argsMap["fileName"] = filenameRecipe
	argsMap["deps"] = false
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true
	depsConan := []metadata.Dependency{
		{
			Id:            "slc_cli",
			Version:       "0.0.3",
			InstallerType: metadata.ConanEngine,
			CrossBoundary: []metadata.Dependency{
				{
					Id:      "sdm",
					Version: "0.99.20",
				},
				{
					Id:      "zigbee",
					Version: "3.2.1-include-prerelease",
				},
			},
		},
		{
			Id:            "matter",
			Version:       "1.2.3",
			InstallerType: metadata.ConanEngine,
		},
	}
	enginesAPIMockConan.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(depsConan, nil)

	depsArchive := []metadata.Dependency{
		{
			Id:            "sdm",
			Version:       "0.99.20",
			InstallerType: metadata.ArchiveEngine,
			CrossBoundary: []metadata.Dependency{
				{
					Id:      "sdm-cli",
					Version: "0.99.20",
				},
				{
					Id:      "sdm-service",
					Version: "0.99.20",
				},
			},
		},
	}
	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(depsArchive, nil)

	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil)

	enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)

	strJSON, err := api.List(argsMap)

	var depsActual []metadata.Dependency
	assert.Nil(t, err)
	err = json.Unmarshal([]byte(strJSON), &depsActual)
	assert.Nil(t, err, fmt.Sprintf("Unexpected error :%s", err))
	assert.Equal(t, 3, len(depsActual))
}

func TestPrintIdsErrorsAsset(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	initMocksForFailures(t)

	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("Asset 2 failure"))
	_, err := api.List(argsMap)
	assert.EqualError(t, err, "Asset 2 failure")
}

func TestPrintIdsErrorsAssetCase2(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	initMocksForFailures(t)

	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("Asset case 2 failure"))
	argsMap["packageIds"] = true
	_, err := api.List(argsMap)
	assert.EqualError(t, err, "Asset case 2 failure")
}

func TestPrintContentsErrorsWrongArgs(t *testing.T) {
	initMocks(t)
	argsMap["packageIds"] = false
	argsMap["ids"] = []string{"some id 1", "some id 2"}
	argsMap["filterVersion"] = "filter"
	_, err := api.List(argsMap)
	assert.EqualError(t, err, "No packages are found")
}

func TestPrintContentsPkgErrorsDir(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	initMocksForFailures(t)
	argsMap["ids"] = []string{"some id"}
	argsMap["contentPkg"] = true

	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("I'm worng dir", nil)

	_, err := api.List(argsMap)
	assert.NotNil(t, err)
}

func TestDepsByEngineV2Error(t *testing.T) {
	initMocks(t)

	api := Core{
		assets:        assetsMock,
		system:        systemMock,
		engineManager: enginesManagerAPIMock,
		util:          mockUtilAPI,
	}
	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return(nil, errors.New("GetDependencies error"))
	engineInfo := enginesapi.EngineInfo{
		API: enginesAPIMockArchive,
	}

	err := api.getDepsByEngine(&engineInfo, enginesDataMap{}, &installParams{manifest: []metadata.Package{}})
	assert.EqualError(t, err, "GetDependencies error")
}

func TestWalkDependencyError(t *testing.T) {
	initMocks(t)

	api := Core{
		assets:        assetsMock,
		system:        systemMock,
		engineManager: enginesManagerAPIMock,
		util:          mockUtilAPI,
	}

	dep := metadata.Dependency{
		CrossBoundary: []metadata.Dependency{
			{
				Id:      "id",
				Version: "version",
			},
		},
	}
	err := api.walkDependency(&dep, &installParams{manifest: []metadata.Package{}}, enginesDataMap{})
	assert.EqualError(t, err, "Cannot find the installer type for cross-boundary id: id, version: version")
}

func TestListErrorSettings(t *testing.T) {
	initMocks(t)
	ctrl := gomock.NewController(t)
	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().UpdateSettings(gomock.Any()).AnyTimes().Return(errors.New("List UpdateSettings error"))
	mockUtilAPI.EXPECT().GetSettings().AnyTimes().Return(map[string]string{})

	api = NewCoreAPIExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apack.NewApackAPI())

	_, err := api.List(Args{
		"ids":           []string{},
		"packageIds":    true,
		"fileName":      "",
		"deps":          false,
		"listVersions":  false,
		"filterVersion": "",
		"json":          true,
		"settings": map[string]string{
			"test": "test",
		},
	})
	assert.EqualError(t, err, "List UpdateSettings error")
}

func TestPrintDepsIdsCornerCases(t *testing.T) {
	initMocks(t)

	enginesAPIMockArchive.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return([]metadata.Dependency{}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "archive",
	}}, nil)

	argsMap["ids"] = []string{"*"}
	argsMap["packageIds"] = false
	argsMap["fileName"] = ""
	argsMap["deps"] = true
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true

	var depsActual []metadata.Dependency
	strJSON, err := api.List(argsMap)
	assert.Nil(t, err)
	err = json.Unmarshal([]byte(strJSON), &depsActual)
	assert.Nil(t, err, fmt.Sprintf("Unexpected error :%s", err))
	assert.Equal(t, 0, len(depsActual))
}

func TestPrintDepsIdsErrorSyncAsset(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	ctrl := gomock.NewController(t)
	assetsMock = mock_assets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("SyncAssetByType error"))
	enginesManagerAPIMock = mock_enginesapi.NewMockEngineManagerAPI(ctrl)
	enginesAPIMockConan = mock_enginesapi.NewMockEngineAPI(ctrl)
	enginesAPIMockArchive = mock_enginesapi.NewMockEngineAPI(ctrl)
	enginesAPIMockP2 = mock_enginesapi.NewMockEngineAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	mockUtilAPI = mock_util.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockUtilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)

	testCore := Core{
		assets:        assetsMock,
		system:        systemMock,
		engineManager: enginesManagerAPIMock,
		util:          mockUtilAPI,
	}

	_, err := testCore.printDepsIds("", true, "", "", &enginesapi.EngineOptions{})
	assert.EqualError(t, err, "SyncAssetByType error")

	_, err = testCore.printDepsFile("", true, &enginesapi.EngineOptions{})
	assert.EqualError(t, err, "SyncAssetByType error")

	_, err = testCore.printContent(nil, false, "", false, false)
	assert.EqualError(t, err, "SyncAssetByType error")
}

func TestMakeString(t *testing.T) {
	pkg := listPkg{
		Package: metadata.Package{
			Id:            "pkgA",
			InstallerType: "type",
			Label:         "lbl",
			Description:   "desr",
			Version:       "1.2.3",
			TargetLayout:  "layout",
			GitRepo:       "git",
			Archives: []metadata.Archive{
				{
					OS:   "test-os",
					Arch: "test-arch",
					URL:  "test-url",
				},
			},
			Hidden: false,
		},
		Dependencies: []dependencyList{
			{
				Id:            "dep-2",
				Version:       "2.2.2",
				Installations: []string{"one", "two"},
			},
		},
		Installations: []string{"install-1", "install-2"},
	}
	res := pkg.MakeString()
	assert.True(t, strings.Contains(res, "pkgA"), res)
	assert.True(t, strings.Contains(res, "install-2"), res)
}

func TestPrepareDepenciesForRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	enginesManagerAPIMock = mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).AnyTimes().Return(nil, errors.New("GetEngines error"))
	enginesManagerAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Times(1).Return(nil)
	coreApi := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesManagerAPIMock,
		util:          util.NewUtilAPI(),
	}
	pi := metadata.ProgressInfo{ProgressConsumer: progressInfoTest}
	coreApi.SetProgressInfo(&pi)
	pkgsByEngine := pkgsByEngineMap{
		"conan": {
			{
				Id:       "commander",
				Version:  "1.16.13",
				Optional: true,
			},
			{
				Id:            "slc_cli",
				Version:       "5.8",
				InstallerType: "conan",
			},
		},
	}

	_, _, err := coreApi.prepareDependenciesForRecipe(pkgsByEngine, []metadata.Package{}, &enginesapi.EngineOptions{})

	assert.True(t, strings.Contains(err.Error(), "error preparing dependencies for package"), err)
	assert.True(t, strings.Contains(progressLabelTest, "Warning: dependency preparation error for the optional package"), progressLabelTest)
}

// Created by GitHub Copilot
func TestFindLatestLocalPackage(t *testing.T) {
	tests := []struct {
		name     string
		packages []metadata.LocalPackage
		expected *metadata.LocalPackage
	}{
		{
			name:     "EmptyPackages",
			packages: []metadata.LocalPackage{},
			expected: nil,
		},
		{
			name: "SinglePackage",
			packages: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.0.0",
						InstallerType: "archive",
					},
					Path: "/path/to/pkg/1.0.0",
				},
			},
			expected: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
				Path: "/path/to/pkg/1.0.0",
			},
		},
		{
			name: "MultiplePackagesWithSemVer",
			packages: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.0.0",
						InstallerType: "archive",
					},
					Path: "/path/to/pkg/1.0.0",
				},
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "2.1.0",
						InstallerType: "archive",
					},
					Path: "/path/to/pkg/2.1.0",
				},
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.5.0",
						InstallerType: "archive",
					},
					Path: "/path/to/pkg/1.5.0",
				},
			},
			expected: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "2.1.0",
					InstallerType: "archive",
				},
				Path: "/path/to/pkg/2.1.0",
			},
		},
		{
			name: "MultiplePackagesWithStringComparison",
			packages: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "invalid-version-1",
						InstallerType: "archive",
					},
					Path: "/path/to/pkg/invalid1",
				},
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "invalid-version-2",
						InstallerType: "archive",
					},
					Path: "/path/to/pkg/invalid2",
				},
			},
			expected: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					Version:       "invalid-version-2",
					InstallerType: "archive",
				},
				Path: "/path/to/pkg/invalid2",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findLatestLocalPackage(tt.packages)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
				assert.Equal(t, tt.expected.Id, result.Id)
				assert.Equal(t, tt.expected.Version, result.Version)
				assert.Equal(t, tt.expected.Path, result.Path)
				assert.Equal(t, tt.expected.InstallerType, result.InstallerType)
			}
		})
	}
}

// Created by GitHub Copilot
func TestSetDependencyInstallations(t *testing.T) {
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkg-a",
				Version:       "1.0.0",
				InstallerType: "archive",
			},
			Path: "/path/to/pkg-a/1.0.0",
		},
		{
			Package: metadata.Package{
				Id:            "pkg-a",
				Version:       "2.0.0",
				InstallerType: "archive",
			},
			Path: "/path/to/pkg-a/2.0.0",
		},
		{
			Package: metadata.Package{
				Id:            "pkg-a",
				Version:       "1.5.0",
				InstallerType: "archive",
			},
			Path: "/path/to/pkg-a/1.5.0",
		},
		{
			Package: metadata.Package{
				Id:            "pkg-b",
				Version:       "3.0.0",
				InstallerType: "archive",
			},
			Path: "/path/to/pkg-b/3.0.0",
		},
		{
			Package: metadata.Package{
				Id:            "pkg-c",
				Version:       "1.0.0",
				InstallerType: "archive",
			},
			Path: "/path/to/pkg-c/1.0.0-1",
		},
		{
			Package: metadata.Package{
				Id:            "pkg-c",
				Version:       "1.0.0",
				InstallerType: "archive",
			},
			Path: "/path/to/pkg-c/1.0.0-2",
		},
	}

	tests := []struct {
		name               string
		dependency         dependencyList
		expectedPaths      []string
		expectedPathsCount int
	}{
		{
			name: "EmptyVersionSelectsLatest",
			dependency: dependencyList{
				Id:      "pkg-a",
				Version: "",
			},
			expectedPaths:      []string{"/path/to/pkg-a/2.0.0"},
			expectedPathsCount: 1,
		},
		{
			name: "SpecificVersionSelectsAllMatches",
			dependency: dependencyList{
				Id:      "pkg-c",
				Version: "1.0.0",
			},
			expectedPaths:      []string{"/path/to/pkg-c/1.0.0-1", "/path/to/pkg-c/1.0.0-2"},
			expectedPathsCount: 2,
		},
		{
			name: "SpecificVersionSingleMatch",
			dependency: dependencyList{
				Id:      "pkg-b",
				Version: "3.0.0",
			},
			expectedPaths:      []string{"/path/to/pkg-b/3.0.0"},
			expectedPathsCount: 1,
		},
		{
			name: "NonExistentPackage",
			dependency: dependencyList{
				Id:      "non-existent",
				Version: "1.0.0",
			},
			expectedPaths:      []string{},
			expectedPathsCount: 0,
		},
		{
			name: "NonExistentVersionOfExistingPackage",
			dependency: dependencyList{
				Id:      "pkg-a",
				Version: "999.0.0",
			},
			expectedPaths:      []string{},
			expectedPathsCount: 0,
		},
		{
			name: "EmptyVersionForSinglePackage",
			dependency: dependencyList{
				Id:      "pkg-b",
				Version: "",
			},
			expectedPaths:      []string{"/path/to/pkg-b/3.0.0"},
			expectedPathsCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset installations before each test
			tt.dependency.Installations = nil

			setDependencyInstallations(&tt.dependency, localPkgs)

			assert.Equal(t, tt.expectedPathsCount, len(tt.dependency.Installations), "Number of installations should match expected count")

			if tt.expectedPathsCount > 0 {
				// For cases where order might matter (like multiple matches), check all expected paths are present
				for _, expectedPath := range tt.expectedPaths {
					assert.Contains(t, tt.dependency.Installations, expectedPath, "Expected path should be in installations")
				}
			}
		})
	}
}

func TestCreateListPkgLocalVirtual(t *testing.T) {
	tests := []struct {
		name              string
		pkg               metadata.Package
		expectedVirtual   bool
		expectedJSONField bool
	}{
		{
			name: "sentinel only package is virtual group",
			pkg: metadata.Package{
				Id:           "group",
				Version:      "1.0.0",
				Dependencies: []metadata.DependencyManifest{{Id: "dep"}},
				Archives: []metadata.Archive{
					{OS: "*", Arch: "*", URL: "*"},
				},
			},
			expectedVirtual:   true,
			expectedJSONField: true,
		},
		{
			name: "real archive package is not virtual group",
			pkg: metadata.Package{
				Id:           "real",
				Version:      "1.0.0",
				Dependencies: []metadata.DependencyManifest{{Id: "dep"}},
				Archives: []metadata.Archive{
					{OS: "linux", Arch: "amd64", URL: "https://example.com/real.zip"},
				},
			},
			expectedVirtual:   false,
			expectedJSONField: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listPkg := createListPkgLocal(tt.pkg)
			assert.Equal(t, tt.expectedVirtual, listPkg.Virtual)

			payload, err := json.Marshal(listPkg)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedJSONField, strings.Contains(string(payload), `"virtual":true`))
		})
	}
}

// TestPrepareDependenciesForRecipeMergesEngineRefs covers merging enginesRefMap when the same engine
// appears in enginesRefMapCur again (list.go append path when Contains is false).
func TestPrepareDependenciesForRecipeMergesEngineRefs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	em := mock_enginesapi.NewMockEngineManagerAPI(ctrl)
	conanAPI := mock_enginesapi.NewMockEngineAPI(ctrl)

	em.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		Name: metadata.ConanEngine,
		API:  conanAPI,
	}}, nil)

	conanAPI.EXPECT().GetDependencies(gomock.Any()).AnyTimes().DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
		require.NotEmpty(t, params.RecipePkgs)
		switch params.RecipePkgs[0].Id {
		case "pkg-one":
			return []metadata.Dependency{{Id: "dep-a", Version: "1.0.0", InstallerType: metadata.ConanEngine}}, nil
		case "pkg-two":
			return []metadata.Dependency{{Id: "dep-b", Version: "2.0.0", InstallerType: metadata.ConanEngine}}, nil
		default:
			t.Fatalf("unexpected recipe pkg id %q", params.RecipePkgs[0].Id)
			return nil, errors.New("unexpected") // unreachable
		}
	})

	core := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: em,
		util:          util.NewUtilAPI(),
	}

	pkgsByEngine := pkgsByEngineMap{
		metadata.ConanEngine: {
			{Id: "pkg-one", Version: "1", InstallerType: metadata.ConanEngine},
			{Id: "pkg-two", Version: "2", InstallerType: metadata.ConanEngine},
		},
	}

	pkgs, enginesMap, err := core.prepareDependenciesForRecipe(pkgsByEngine, []metadata.Package{}, &enginesapi.EngineOptions{})
	require.NoError(t, err)

	conanDeps := enginesMap[metadata.ConanEngine]
	require.Len(t, conanDeps, 2, "second recipe package should append new refs for same engine")
	assert.True(t, enginesMap.Contains(metadata.ConanEngine, metadata.Dependency{Id: "dep-a", Version: "1.0.0", InstallerType: metadata.ConanEngine}))
	assert.True(t, enginesMap.Contains(metadata.ConanEngine, metadata.Dependency{Id: "dep-b", Version: "2.0.0", InstallerType: metadata.ConanEngine}))
	assert.GreaterOrEqual(t, len(pkgs), 2)
}

// TestGetPackageIdsAndReleaseStreams verifies release-stream collection from the
// mock manifest: unique non-empty values, trimmed, alphabetically sorted.
func TestGetPackageIdsAndReleaseStreams(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	assetsAPI := mock_assets.NewMockAssetsAPI(ctrl)
	assetsAPI.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsAPI.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)

	utilAPI := mock_util.NewMockUtilAPI(ctrl)
	// Empty temp SltDir so getManifestSources does not pick up a local settings.toml.
	utilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	utilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	utilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)

	core := NewCoreExt(assetsAPI, util.NewSystemAPI(), mock_enginesapi.NewMockEngineManagerAPI(ctrl), utilAPI, apack.NewApackAPI())

	ids, streams, err := core.getPackageIdsAndReleaseStreams()
	require.NoError(t, err)

	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{
			name: "unique release streams sorted alphabetically",
			check: func(t *testing.T) {
				assert.Equal(t, []string{"2025-6-1", "2026-12", "2027-6"}, streams)
			},
		},
		{
			name: "empty and whitespace-only releaseStream values are omitted",
			check: func(t *testing.T) {
				assert.NotContains(t, streams, "")
				assert.NotContains(t, streams, "   ")
			},
		},
		{
			name: "duplicate releaseStream values appear once",
			check: func(t *testing.T) {
				count := 0
				for _, s := range streams {
					if s == "2026-12" {
						count++
					}
				}
				assert.Equal(t, 1, count)
			},
		},
		{
			name: "package ids still collected from installable packages",
			check: func(t *testing.T) {
				assert.True(t, slices.Contains(ids, "matter"))
				assert.True(t, slices.Contains(ids, "sdm"))
				assert.True(t, slices.Contains(ids, "zigbee"))
				assert.True(t, slices.Contains(ids, "git-repo"))
			},
		},
		{
			name: "installable package types recorded for list grouping",
			check: func(t *testing.T) {
				data, err := core.collectManifestReleaseStreamData()
				require.NoError(t, err)
				assert.Equal(t, metadata.PackageTypeTools, data.installableByType["sdm"])
				assert.Equal(t, metadata.PackageTypeSdk, data.installableByType["matter"])
				assert.Equal(t, metadata.PackageTypeSdk, data.installableByType["git-repo"])
				_, hasSystem := data.installableByType["systemPkg"]
				assert.False(t, hasSystem)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t)
		})
	}
}
