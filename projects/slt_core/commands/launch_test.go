/*******************************************************************************
 * @file
 * @brief Tests discovery, formatting, and execution of launchable package applications.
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

//Package commands implementation
package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/assets"
	mockApack "slt/slt_libs/mocks/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockUtil "slt/slt_libs/mocks/util"
)

func initMocksForLaunch(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(filepath.Join(mockSltDir, "slt"))
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
}

func TestLaunchCmd(t *testing.T) {
	initMocksForLaunch(t)
	toolsFilename := filepath.Join(mockSltDir, "tools.json")
	data, err := os.ReadFile(toolsFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(data, nil)
	apackMock.EXPECT().LaunchUI("cmd-path", "commander", gomock.Any()).Times(3).Return("1234", nil)

	argsMap["launchId"] = "commander"
	argsMap["json"] = false
	argsMap["args"] = []string{}
	res, err := api.Launch(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, "1234", res)

	argsMap["launchId"] = "commander"
	argsMap["packageId"] = "commander"
	argsMap["json"] = false
	res, err = api.Launch(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, "1234", res)

	argsMap["launchId"] = "commander"
	argsMap["json"] = true
	res, err = api.Launch(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, `{"pid": "1234"}`, res)
}

func TestLaunchCmdSpecificPackageVersion(t *testing.T) {
	initMocksForLaunch(t)
	toolsFilename := filepath.Join(mockSltDir, "tools.json")
	data, err := os.ReadFile(toolsFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(data, nil)
	expectedPath := filepath.Clean("C:/ts_788/SimplicityStudio-6/sts_back_end/developer/adapter_packs/commander/commander.exe")
	apackMock.EXPECT().LaunchUI(expectedPath, "commander", gomock.Any()).Times(1).Return("5678", nil)

	res, err := api.Launch(Args{
		"launchId":  "commander",
		"packageId": "commander/4.0.6",
		"json":      false,
		"args":      []string{},
	})

	assert.Nil(t, err)
	assert.Equal(t, "5678", res)
}

func TestLaunchCmdError(t *testing.T) {
	initMocksForLaunch(t)
	toolsFilename := filepath.Join(mockSltDir, "tools.json")
	data, err := os.ReadFile(toolsFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(data, nil)
	apackMock.EXPECT().LaunchUI("cmd-path", "commander", gomock.Any()).Times(1).Return("test error", errors.New("LaunchUI error"))

	argsMap["launchId"] = ""
	argsMap["packageId"] = "commander"
	argsMap["json"] = false
	_, err = api.Launch(argsMap)

	assert.EqualError(t, err, "Launch Id is not provided")

	argsMap["launchId"] = "commander"
	argsMap["json"] = false
	res, err := api.Launch(argsMap)

	assert.EqualError(t, err, "LaunchUI error")
	assert.Equal(t, "test error", res)
}

func TestLaunchCmdCase2(t *testing.T) {
	initMocksForLaunch(t)
	toolsFilename := filepath.Join(mockSltDir, "tools.json")
	data, err := os.ReadFile(toolsFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(data, nil)
	apackMock.EXPECT().LaunchUI("preferred-slt-location", "slt-cli", gomock.Any()).Times(1).Return("7654", nil)

	argsMap["launchId"] = "slt-cli"
	argsMap["packageId"] = ""
	argsMap["json"] = false
	argsMap["args"] = []string{}
	res, err := api.Launch(argsMap)

	assert.Nil(t, err)
	assert.Equal(t, "7654", res)
}

func TestLaunchListJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "lid", PackageId: "pid", PackageVersion: "1.0", PackagePath: "/p", Label: "L"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true, metadata.ArgJsonOutput: true})
	assert.NoError(t, err)
	assert.Contains(t, res, `"launchId": "lid"`)
	assert.Contains(t, res, `"packageId": "pid"`)
}

func TestLaunchListText(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "lid", PackageId: "pid", PackageVersion: "1.0", PackagePath: "/p", Label: "L"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true})
	assert.NoError(t, err)
	assert.NotContains(t, res, "\t")
	assert.Equal(t, ""+
		"Launch ID   Package ID   Package Version   Label   Package Path\n"+
		"lid         pid          1.0               L       /p\n", res)
}

func TestLaunchListTextAlignsColumns(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "lid", PackageId: "pid", PackageVersion: "1.0", PackagePath: "/p", Label: "My Tool"},
		{LaunchId: "longer", PackageId: "p", PackageVersion: "10.0", PackagePath: "/longer/path"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true})
	assert.NoError(t, err)
	assert.NotContains(t, res, "\t")
	lines := strings.Split(strings.TrimSuffix(res, "\n"), "\n")
	assert.Equal(t, []string{
		"Launch ID   Package ID   Package Version   Label     Package Path",
		"lid         pid          1.0               My Tool   /p",
		"longer      p            10.0                        /longer/path",
	}, lines)
	pathAt := strings.Index(lines[0], "Package Path")
	assert.Equal(t, pathAt, strings.Index(lines[1], "/p"))
	assert.Equal(t, pathAt, strings.Index(lines[2], "/longer/path"))
}

func TestLaunchListJSONEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{}, nil)

	res, err := testAPI.Launch(Args{"list": true, metadata.ArgJsonOutput: true})
	assert.NoError(t, err)
	assert.Equal(t, "[]", res)
}

func TestLaunchListMin(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "b", PackageId: "p2", PackageVersion: "1.0", PackagePath: "/p2"},
		{LaunchId: "a", PackageId: "p1", PackageVersion: "1.0", PackagePath: "/p1"},
		{LaunchId: "a", PackageId: "p1", PackageVersion: "2.0", PackagePath: "/p1b"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true, "listMin": true})
	assert.NoError(t, err)
	assert.Equal(t, "b,a", res)
}

func TestLaunchListMinJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "x", PackageId: "p", PackagePath: "/p"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true, "listMin": true, metadata.ArgJsonOutput: true})
	assert.NoError(t, err)
	var got []string
	assert.NoError(t, json.Unmarshal([]byte(res), &got))
	assert.Equal(t, []string{"x"}, got)
}

func TestLaunchListMinJSONEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "", PackageId: "p0"},
		{LaunchId: "", PackageId: "p1"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true, "listMin": true, metadata.ArgJsonOutput: true})
	assert.NoError(t, err)
	assert.Equal(t, "[]", res)
}

func TestLaunchListListLaunchItemsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return(nil, errors.New("apack list failed"))

	_, err := testAPI.Launch(Args{"list": true})
	assert.EqualError(t, err, "apack list failed")
}

func TestLaunchListTextWhenEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{}, nil)

	res, err := testAPI.Launch(Args{"list": true})
	assert.NoError(t, err)
	assert.Equal(t, "No launch items found in installed packages.", res)
}

func TestLaunchListMinSkipsBlankLaunchIds(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "", PackageId: "p0", PackagePath: "/0"},
		{LaunchId: "keep", PackageId: "p1", PackagePath: "/1"},
		{LaunchId: "", PackageId: "p2", PackagePath: "/2"},
		{LaunchId: "keep", PackageId: "p3", PackagePath: "/3"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true, "listMin": true})
	assert.NoError(t, err)
	assert.Equal(t, "keep", res)
}

func TestLaunchListMinOnlyBlankLaunchIds(t *testing.T) {
	ctrl := gomock.NewController(t)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	apackMock = mockApack.NewMockApackAPI(ctrl)
	testAPI := NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), mockUtilAPI, apackMock)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("test error"))
	apackMock.EXPECT().ListLaunchItems().Return([]metadata.LaunchListItem{
		{LaunchId: "", PackageId: "p0"},
		{LaunchId: "", PackageId: "p1"},
	}, nil)

	res, err := testAPI.Launch(Args{"list": true, "listMin": true})
	assert.NoError(t, err)
	assert.Equal(t, "", res)
}
