/*******************************************************************************
 * @file
 * @brief Tests replacement of SLT-owned tool registrations for an active installation.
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
	"slt/slt_libs/installations"
	"slt/slt_libs/settings"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestSyncToolsInstallationReplacesSLTRowsAndPreservesForeignRows(t *testing.T) {
	global, first, second := createToolsProjectionCatalog(t)
	oldPath := createToolsProjectionFile(t, first, "old-tool")
	activePath := createToolsProjectionFile(t, second, "active-tool")
	foreignPath := createToolsProjectionFile(t, slttestlib.TempDir(t), "foreign-tool")
	toolsFilename := filepath.Join(filepath.Dir(global), "tools.json")
	writeToolsProjectionFile(t, toolsFilename, metadata.ToolsPackagesMap{
		"tool": {
			{Version: "1.0.0", Path: oldPath, Type: "archive"},
		},
		"foreign": {
			{Version: "5.0.0", Path: foreignPath, Type: "foreign"},
		},
	})

	core, ctrl := newToolsProjectionCore(t, global, []metadata.LocalPackage{{
		Package: metadata.Package{Id: "tool", Version: "2.0.0", PackageType: "archive"},
		Path:    activePath,
	}})
	defer ctrl.Finish()

	tools, err := core.syncToolsInstallation()
	require.NoError(t, err)
	assert.Equal(t, []metadata.ToolsPackage{{Version: "2.0.0", Path: activePath, Type: "archive"}}, tools["tool"])
	assert.Equal(t, []metadata.ToolsPackage{{Version: "5.0.0", Path: foreignPath, Type: "foreign"}}, tools["foreign"])

	persisted := readToolsProjectionFile(t, toolsFilename)
	assert.Equal(t, tools, persisted)
}

func TestSyncToolsInstallationSwitchesToEmptyInstallation(t *testing.T) {
	global, first, _ := createToolsProjectionCatalog(t)
	oldPath := createToolsProjectionFile(t, first, "old-tool")
	foreignPath := createToolsProjectionFile(t, slttestlib.TempDir(t), "foreign-tool")
	toolsFilename := filepath.Join(filepath.Dir(global), "tools.json")
	writeToolsProjectionFile(t, toolsFilename, metadata.ToolsPackagesMap{
		"tool":    {{Version: "1.0.0", Path: oldPath, Type: "archive"}},
		"foreign": {{Version: "5.0.0", Path: foreignPath, Type: "foreign"}},
	})

	core, ctrl := newToolsProjectionCore(t, global, []metadata.LocalPackage{})
	defer ctrl.Finish()

	tools, err := core.syncToolsInstallation()
	require.NoError(t, err)
	assert.NotContains(t, tools, "tool")
	assert.Equal(t, []metadata.ToolsPackage{{Version: "5.0.0", Path: foreignPath, Type: "foreign"}}, tools["foreign"])
}

func TestSyncToolsInstallationRemovesRowsForDeletedInstallation(t *testing.T) {
	global, first, second := createToolsProjectionCatalog(t)
	oldPath := createToolsProjectionFile(t, first, "old-tool")
	activePath := createToolsProjectionFile(t, second, "active-tool")
	catalogAPI := installations.NewInstallationsAPI(global)
	require.NoError(t, catalogAPI.Save(installations.Catalog{
		Active:  second,
		Entries: []installations.Entry{{Path: global}, {Path: second}},
	}))
	toolsFilename := filepath.Join(filepath.Dir(global), "tools.json")
	writeToolsProjectionFile(t, toolsFilename, metadata.ToolsPackagesMap{
		"tool": {{Version: "1.0.0", Path: oldPath, Type: "archive"}},
	})

	core, ctrl := newToolsProjectionCore(t, global, []metadata.LocalPackage{{
		Package: metadata.Package{Id: "tool", Version: "2.0.0", PackageType: "archive"},
		Path:    activePath,
	}})
	defer ctrl.Finish()

	tools, err := core.syncToolsInstallation(first)
	require.NoError(t, err)
	assert.Equal(t, []metadata.ToolsPackage{{Version: "2.0.0", Path: activePath, Type: "archive"}}, tools["tool"])
}

func TestSyncToolsInstallationRepairsMalformedSharedFile(t *testing.T) {
	global, _, second := createToolsProjectionCatalog(t)
	activePath := createToolsProjectionFile(t, second, "active-tool")
	toolsFilename := filepath.Join(filepath.Dir(global), "tools.json")
	require.NoError(t, os.WriteFile(toolsFilename, []byte("not json"), 0o600))

	core, ctrl := newToolsProjectionCore(t, global, []metadata.LocalPackage{{
		Package: metadata.Package{Id: "tool", Version: "2.0.0", PackageType: "archive"},
		Path:    activePath,
	}})
	defer ctrl.Finish()

	tools, err := core.syncToolsInstallation()
	require.NoError(t, err)
	assert.Equal(t, []metadata.ToolsPackage{{Version: "2.0.0", Path: activePath, Type: "archive"}}, tools["tool"])
	assert.Equal(t, tools, readToolsProjectionFile(t, toolsFilename))
}

func TestSyncToolsInstallationReportsSharedFileWriteFailure(t *testing.T) {
	global, _, second := createToolsProjectionCatalog(t)
	activePath := createToolsProjectionFile(t, second, "active-tool")
	toolsFilename := filepath.Join(filepath.Dir(global), "tools.json")
	toolsFilenameCopy := filepath.Join(filepath.Dir(global), "toolsCopy.json")

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(global)
	utilMock.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{{
		Package: metadata.Package{Id: "tool", Version: "2.0.0", PackageType: "archive"},
		Path:    activePath,
	}}, nil)
	systemMock.EXPECT().OSIsNotExist(toolsFilename).Times(1).Return(true)
	systemMock.EXPECT().OSIsNotExist(activePath).Times(1).Return(false)
	systemMock.EXPECT().OSCreate(toolsFilenameCopy).Times(1).Return(nil, errors.New("write blocked"))

	core := &Core{system: systemMock, util: utilMock}
	_, err := core.syncToolsInstallation()

	require.ErrorContains(t, err, "toolsCopy.json creation error: write blocked")
}

func TestSyncToolsInstallationReportsCatalogLoadFailure(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	require.NoError(t, os.MkdirAll(global, 0o755))
	require.NoError(t, os.WriteFile(settings.Path(global), []byte("[installations]\nactive = \"\"\n"), 0o600))

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(global)
	core := &Core{util: utilMock}

	_, err := core.syncToolsInstallation()
	require.ErrorContains(t, err, "SyncToolsInstallation: load installations catalog")
	require.ErrorContains(t, err, "active must be non-empty")
}

func TestSyncToolsInstallationReportsReadLocalsFailure(t *testing.T) {
	global, _, _ := createToolsProjectionCatalog(t)
	readErr := errors.New("read locals failed")
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(global)
	utilMock.EXPECT().ReadLocals().Times(1).Return(nil, readErr)
	core := &Core{util: utilMock}

	_, err := core.syncToolsInstallation()
	require.ErrorIs(t, err, readErr)
	require.ErrorContains(t, err, "SyncToolsInstallation: read active local packages")
}

func TestAddCurrentSltCliToolPreservesForeignRows(t *testing.T) {
	originalIsTestEnvironmentFunc := isTestEnvironmentFunc
	defer func() { isTestEnvironmentFunc = originalIsTestEnvironmentFunc }()
	isTestEnvironmentFunc = func(string) bool { return false }

	foreign := metadata.ToolsPackage{Version: "5.0.0", Path: "foreign-slt", Type: "foreign"}
	tools := metadata.ToolsPackagesMap{metadata.SltСliId: {foreign}}
	core := &Core{sltVersion: "1.0.0"}
	core.addCurrentSltCliTool(tools)

	assert.Contains(t, tools[metadata.SltСliId], foreign)
	assert.Contains(t, tools[metadata.SltСliId], metadata.ToolsPackage{
		Version: "1.0.0",
		Path:    mustToolsProjectionExecutable(t),
		Type:    metadata.PackageTypeSystem,
	})
}

func TestCleanupToolsPackagesPreservesExistingForeignVersions(t *testing.T) {
	foreignPath := createToolsProjectionFile(t, slttestlib.TempDir(t), "foreign-tool")
	tools := metadata.ToolsPackagesMap{"foreign": {
		{Version: "1.0.0", Path: foreignPath, Type: "foreign"},
		{Version: "2.0.0", Path: foreignPath, Type: "foreign"},
	}}

	(&Core{system: util.NewSystemAPI()}).cleanupToolsPackages(tools)

	assert.Len(t, tools["foreign"], 2)
}

func newToolsProjectionCore(t *testing.T, global string, activePkgs []metadata.LocalPackage) (*Core, *gomock.Controller) {
	t.Helper()
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(global)
	utilMock.EXPECT().ReadLocals().Times(1).Return(activePkgs, nil)
	return &Core{system: util.NewSystemAPI(), util: utilMock}, ctrl
}

func createToolsProjectionCatalog(t *testing.T) (string, string, string) {
	t.Helper()
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	first := filepath.Join(root, "first", "slt")
	second := filepath.Join(root, "second", "slt")
	for _, path := range []string{global, first, second} {
		require.NoError(t, os.MkdirAll(path, 0o755))
	}
	catalogAPI := installations.NewInstallationsAPI(global)
	_, err := catalogAPI.LoadOrMigrate(global)
	require.NoError(t, err)
	require.NoError(t, catalogAPI.Save(installations.Catalog{
		Active: second,
		Entries: []installations.Entry{
			{Path: global},
			{Path: first},
			{Path: second},
		},
	}))
	return global, first, second
}

func createToolsProjectionFile(t *testing.T, dir string, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(name), 0o600))
	return path
}

func writeToolsProjectionFile(t *testing.T, path string, tools metadata.ToolsPackagesMap) {
	t.Helper()
	data, err := json.Marshal(tools)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o600))
}

func readToolsProjectionFile(t *testing.T, path string) metadata.ToolsPackagesMap {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	tools := metadata.ToolsPackagesMap{}
	require.NoError(t, json.Unmarshal(data, &tools))
	return tools
}

func mustToolsProjectionExecutable(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	return exe
}
