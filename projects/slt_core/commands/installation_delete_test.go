/*******************************************************************************
 * @file
 * @brief Tests validation, deletion, and reconciliation of installation roots.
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
	"path"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/shirou/gopsutil/process"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	"slt/slt_libs/installations"
	mock_shortcuts "slt/slt_libs/mocks/core/shortcuts"
	mock_engine "slt/slt_libs/mocks/engine"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/settings"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestInstallationDeleteRemovesNonActiveTargetWithoutProjection(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	active := filepath.Join(root, "active", "slt")
	prepareInstallationDeleteCatalog(t, global, active, global, target, active)
	require.NoError(t, os.MkdirAll(filepath.Join(target, "engines"), 0o755))

	toolsFile := filepath.Join(filepath.Dir(global), "tools.json")
	originalTools := []byte(`{"foreign":[{"version":"1.0.0","path":"foreign","type":"foreign"}]}`)
	require.NoError(t, os.WriteFile(toolsFile, originalTools, 0o600))
	sdksFile := filepath.Join(filepath.Dir(global), "sdks.json")
	originalSDKs := []byte(`[{"id":"foreign-sdk"}]`)
	require.NoError(t, os.WriteFile(sdksFile, originalSDKs, 0o600))

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(0)
	core.shortcutsManager = mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	stubInstallationDeleteProcesses(t)

	result, err := core.InstallationDelete(target, false)
	require.NoError(t, err)
	assert.Equal(t, active, result.Active)
	assert.Equal(t, []metadata.InstallationInfo{{Path: active, PackageCount: packageCountPointer(0)}, {Path: global, PackageCount: packageCountPointer(0)}}, result.Installations)
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))
	assert.Equal(t, originalTools, readInstallationDeleteFile(t, toolsFile))
	assert.Equal(t, originalSDKs, readInstallationDeleteFile(t, sdksFile))

	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, active, persisted.Active)
	assert.Equal(t, []settings.InstallationEntry{{Path: global}, {Path: active}}, persisted.Entries)
}

func TestInstallationDeleteReconcilesShortcutsAfterActiveChange(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	prepareInstallationDeleteCatalog(t, global, target, global, target)
	previousPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "previous"}}}
	activePkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "active"}}}
	writeInstallationDeleteLocals(t, target, previousPkgs)

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return(activePkgs, nil)
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().ReconcileInstallationShortcuts(previousPkgs, activePkgs).Return(nil)
	core.shortcutsManager = shortcutsMock
	stubInstallationDeleteProcesses(t)

	result, err := core.InstallationDelete(target, false)
	require.NoError(t, err)
	assert.Equal(t, global, result.Active)
}

func TestInstallationDeleteReconcilesShortcutsWhenLastDefaultIsRecreated(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	prepareInstallationDeleteCatalog(t, global, global, global)
	previousPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "previous"}}}
	writeInstallationDeleteLocals(t, global, previousPkgs)

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	activePkgs := []metadata.LocalPackage{}
	utilMock.EXPECT().ReadLocals().AnyTimes().Return(activePkgs, nil)
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().ReconcileInstallationShortcuts(previousPkgs, activePkgs).Return(nil)
	core.shortcutsManager = shortcutsMock
	stubInstallationDeleteProcesses(t)

	result, err := core.InstallationDelete(global, false)
	require.NoError(t, err)
	assert.Equal(t, global, result.Active)
}

func TestInstallationDeleteReturnsCommittedResultWhenShortcutReconciliationFails(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	prepareInstallationDeleteCatalog(t, global, target, global, target)
	previousPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "previous"}}}
	activePkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "active"}}}
	writeInstallationDeleteLocals(t, target, previousPkgs)

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return(activePkgs, nil)
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().ReconcileInstallationShortcuts(previousPkgs, activePkgs).Return(errors.New("shortcut failure"))
	core.shortcutsManager = shortcutsMock
	stubInstallationDeleteProcesses(t)

	result, err := core.InstallationDelete(target, false)
	require.ErrorContains(t, err, "incomplete shortcut reconciliation")
	assert.Equal(t, global, result.Active)
	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, global, persisted.Active)
}

func TestInstallationDeleteActiveTargetSelectsOldestSuccessorAndProjects(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	second := filepath.Join(root, "second", "slt")
	target := filepath.Join(root, "target", "slt")
	prepareInstallationDeleteCatalog(t, global, target, global, second, target)

	toolsFile := filepath.Join(filepath.Dir(global), "tools.json")
	writeInstallationDeleteJSON(t, toolsFile, metadata.ToolsPackagesMap{
		"stale": {{Version: "1.0.0", Path: filepath.Join(target, "bin", "stale"), Type: "archive"}},
	})
	sdksFile := filepath.Join(filepath.Dir(global), "sdks.json")
	require.NoError(t, os.WriteFile(sdksFile, []byte(`[{"id":"old-sdk"}]`), 0o600))

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	stubInstallationDeleteProcesses(t)

	result, err := core.InstallationDelete(target, false)
	require.NoError(t, err)
	assert.Equal(t, global, result.Active)
	assert.Equal(t, []metadata.InstallationInfo{{Path: global, PackageCount: packageCountPointer(0)}, {Path: second, PackageCount: packageCountPointer(0)}}, result.Installations)
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))
	assert.Empty(t, readInstallationDeleteTools(t, toolsFile))
	assert.Empty(t, readInstallationDeleteSDKs(t, sdksFile))
}

func TestInstallationDeleteLastDefaultPreservesGlobalFilesAndRefreshesDiscovery(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	prepareInstallationDeleteCatalog(t, global, global, global)
	require.NoError(t, os.WriteFile(filepath.Join(global, "auth.json"), []byte("auth"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(global, "local.json"), []byte(`[{"id":"old"}]`), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(global, "engines"), 0o755))

	toolsFile := filepath.Join(filepath.Dir(global), "tools.json")
	writeInstallationDeleteJSON(t, toolsFile, metadata.ToolsPackagesMap{
		"stale": {{Version: "1.0.0", Path: filepath.Join(global, "bin", "stale"), Type: "archive"}},
	})
	sdksFile := filepath.Join(filepath.Dir(global), "sdks.json")
	require.NoError(t, os.WriteFile(sdksFile, []byte(`[{"id":"old-sdk"}]`), 0o600))

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	stubInstallationDeleteProcesses(t)

	result, err := core.InstallationDelete(global, false)
	require.NoError(t, err)
	assert.Equal(t, metadata.InstallationList{
		Active:        global,
		Installations: []metadata.InstallationInfo{{Path: global, PackageCount: packageCountPointer(0)}},
	}, result)
	_, err = os.Stat(settings.Path(global))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(global, "auth.json"))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(global, "engines"))
	assert.True(t, os.IsNotExist(err))
	local, err := os.ReadFile(filepath.Join(global, "local.json"))
	require.NoError(t, err)
	assert.Equal(t, "[]\n", string(local))
	assert.Empty(t, readInstallationDeleteTools(t, toolsFile))
	assert.Empty(t, readInstallationDeleteSDKs(t, sdksFile))
}

func TestInstallationDeleteReturnsProcessConflictBeforeMutation(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	active := filepath.Join(root, "active", "slt")
	prepareInstallationDeleteCatalog(t, global, active, global, target, active)
	packageDir := filepath.Join(target, "running-package")
	executable := createInstallationDeleteExecutable(t, packageDir)
	writeInstallationDeleteLocals(t, target, []metadata.LocalPackage{{
		Package: metadata.Package{Id: "running-tool", PackageType: "archive"},
		Path:    packageDir,
	}})

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(0)
	originalProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{path.Join(executable): {{Pid: 42}}}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = originalProcesses })

	_, err := core.InstallationDelete(target, false)
	var conflict *InstallationProcessesRunningError
	require.ErrorAs(t, err, &conflict)
	assert.Equal(t, target, conflict.TargetSltDir)
	assert.Len(t, conflict.Running, 1)
	_, statErr := os.Stat(target)
	assert.NoError(t, statErr)
	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, active, persisted.Active)
}

func TestInstallationDeleteIgnoresStaleLocalPackagePaths(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	active := filepath.Join(root, "active", "slt")
	prepareInstallationDeleteCatalog(t, global, active, global, target, active)
	writeInstallationDeleteLocals(t, target, []metadata.LocalPackage{{
		Package: metadata.Package{Id: "stale-tool", PackageType: "archive"},
		Path:    filepath.Join(target, "missing-package"),
	}})

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(0)
	stubInstallationDeleteProcesses(t)

	_, err := core.InstallationDelete(target, false)
	require.NoError(t, err)
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))
}

func TestInstallationDeleteSaveFailureLeavesDeletedTargetCatalogued(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	active := filepath.Join(root, "active", "slt")
	prepareInstallationDeleteCatalog(t, global, active, global, target, active)

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(0)
	originalProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		require.NoError(t, os.Remove(settings.Path(global)))
		require.NoError(t, os.Mkdir(settings.Path(global), 0o755))
		return map[string][]*process.Process{}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = originalProcesses })

	_, err := core.InstallationDelete(target, false)
	require.ErrorContains(t, err, "save installations catalog")
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))
}

func TestInstallationDeleteReturnsCommittedResultWhenProjectionFails(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	prepareInstallationDeleteCatalog(t, global, target, global, target)
	require.NoError(t, os.Mkdir(filepath.Join(filepath.Dir(global), "tools.json"), 0o755))

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	stubInstallationDeleteProcesses(t)

	result, err := core.InstallationDelete(target, false)
	require.ErrorContains(t, err, "incomplete discovery projection")
	assert.Equal(t, global, result.Active)
	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, global, persisted.Active)
}

func TestInstallationDeleteRequiresCompleteCataloguedPath(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	prepareInstallationDeleteCatalog(t, global, target, global, target)

	core, utilMock, ctrl := newInstallationDeleteCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(0)

	_, err := core.InstallationDelete(filepath.Dir(target), false)
	require.ErrorContains(t, err, "not in the catalog")
	_, statErr := os.Stat(target)
	assert.NoError(t, statErr)
}

func TestCoreImplementsInstallationDeleteAPI(t *testing.T) {
	var _ CoreAPI = (*Core)(nil)
}

func newInstallationDeleteCore(t *testing.T, global string) (*Core, *mock_util.MockUtilAPI, *gomock.Controller) {
	t.Helper()
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	engineManager := mock_engine.NewMockEngineManagerAPI(ctrl)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(global)
	engineManager.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	return &Core{
		system:           util.NewSystemAPI(),
		util:             utilMock,
		engineManager:    engineManager,
		shortcutsManager: stubShortcutsManager{},
		lockCoreFn:       func() (func(), error) { return func() {}, nil },
	}, utilMock, ctrl
}

func prepareInstallationDeleteCatalog(t *testing.T, global string, active string, entries ...string) {
	t.Helper()
	for _, entry := range entries {
		require.NoError(t, os.MkdirAll(entry, 0o755))
	}
	api := installations.NewInstallationsAPI(global)
	_, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	catalogEntries := make([]installations.Entry, len(entries))
	for index, entry := range entries {
		catalogEntries[index] = installations.Entry{Path: entry}
	}
	require.NoError(t, api.Save(installations.Catalog{Active: active, Entries: catalogEntries}))
}

func stubInstallationDeleteProcesses(t *testing.T) {
	t.Helper()
	originalProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = originalProcesses })
}

func writeInstallationDeleteLocals(t *testing.T, target string, pkgs []metadata.LocalPackage) {
	t.Helper()
	writeInstallationDeleteJSON(t, filepath.Join(target, "local.json"), pkgs)
}

func writeInstallationDeleteJSON(t *testing.T, filename string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filename, data, 0o600))
}

func readInstallationDeleteFile(t *testing.T, filename string) []byte {
	t.Helper()
	data, err := os.ReadFile(filename)
	require.NoError(t, err)
	return data
}

func readInstallationDeleteTools(t *testing.T, filename string) metadata.ToolsPackagesMap {
	t.Helper()
	data := readInstallationDeleteFile(t, filename)
	tools := metadata.ToolsPackagesMap{}
	require.NoError(t, json.Unmarshal(data, &tools))
	return tools
}

func readInstallationDeleteSDKs(t *testing.T, filename string) []metadata.SiSDK {
	t.Helper()
	data := readInstallationDeleteFile(t, filename)
	var sdks []metadata.SiSDK
	require.NoError(t, json.Unmarshal(data, &sdks))
	return sdks
}

func createInstallationDeleteExecutable(t *testing.T, dir string) string {
	t.Helper()
	name := "running-tool"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	executable := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(executable, []byte("test executable"), 0o755))
	if runtime.GOOS != "windows" {
		require.NoError(t, os.Chmod(executable, 0o755))
	}
	return executable
}

func TestInstallationDeleteRetainsRowsAndRunsFollowUpsAfterListingFailure(t *testing.T) {
	for _, operation := range []string{"delete active", "delete inactive"} {
		for _, followUp := range []string{"success", "projection failure", "shortcut failure"} {
			// Inactive deletion has no discovery or shortcut work.
			if operation == "delete inactive" && followUp != "success" {
				continue
			}
			t.Run(operation+"/"+followUp, func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				target := filepath.Join(root, "target", "slt")
				unreadable := filepath.Join(root, "unreadable", "slt")
				active := global
				if operation == "delete active" {
					active = target
				}
				entries := []string{global, target, unreadable}
				prepareInstallationDeleteCatalog(t, global, active, entries...)
				core, utilMock, ctrl := newInstallationDeleteCore(t, global)
				defer ctrl.Finish()
				packages := []metadata.LocalPackage{}
				if operation == "delete inactive" {
					utilMock.EXPECT().ReadLocals().Times(0)
				} else {
					utilMock.EXPECT().ReadLocals().AnyTimes().Return(packages, nil)
				}
				shortcuts := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
				core.shortcutsManager = shortcuts
				shortcutErr := errors.New("shortcut failure")
				if operation != "delete inactive" && followUp != "projection failure" {
					var reconcileErr error
					if followUp == "shortcut failure" {
						reconcileErr = shortcutErr
					}
					shortcuts.EXPECT().ReconcileInstallationShortcuts(gomock.Any(), packages).Return(reconcileErr)
				}
				toolsFile := filepath.Join(filepath.Dir(global), "tools.json")
				if followUp == "projection failure" {
					require.NoError(t, os.MkdirAll(toolsFile, 0o755))
				}
				stubInstallationDeleteProcesses(t)
				inspectionErr := errors.New("installation inspection denied")
				stubInstallationStatFailures(t, map[string]error{unreadable: inspectionErr})

				result, err := core.InstallationDelete(target, false)
				_, statErr := os.Stat(target)
				require.True(t, os.IsNotExist(statErr))
				require.ErrorIs(t, err, inspectionErr)
				require.ErrorContains(t, err, "incomplete installation listing")
				if followUp == "projection failure" {
					require.ErrorContains(t, err, "incomplete discovery projection")
				} else if operation != "delete inactive" {
					// SDK projection follows tools projection; empty tools need
					// not create tools.json, but SDK projection writes its file.
					assert.FileExists(t, filepath.Join(filepath.Dir(global), "sdks.json"))
				}
				if followUp == "shortcut failure" {
					require.ErrorIs(t, err, shortcutErr)
					require.ErrorContains(t, err, "incomplete shortcut reconciliation")
				}
				assert.Equal(t, metadata.InstallationList{Active: global, Installations: []metadata.InstallationInfo{
					{Path: global, PackageCount: packageCountPointer(0)},
					{Path: unreadable},
				}}, result)
				persisted, loadErr := settings.LoadInstallations(global)
				require.NoError(t, loadErr)
				assert.Equal(t, global, persisted.Active)
				wantPaths := []string{global, unreadable}
				var gotPaths []string
				for _, entry := range persisted.Entries {
					gotPaths = append(gotPaths, entry.Path)
				}
				assert.Equal(t, wantPaths, gotPaths)
			})
		}
	}
}

func TestInstallationDeleteHelpers_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "readInstallationDeleteTargetLocals missing and invalid local.json",
			run: func(t *testing.T) {
				missingDir := slttestlib.TempDir(t)
				pkgs, err := readInstallationDeleteTargetLocals(missingDir)
				require.NoError(t, err)
				assert.Empty(t, pkgs)

				badDir := slttestlib.TempDir(t)
				require.NoError(t, os.WriteFile(filepath.Join(badDir, "local.json"), []byte("{not-json"), 0o600))
				_, err = readInstallationDeleteTargetLocals(badDir)
				require.ErrorContains(t, err, "parse")
			},
		},
		{
			name: "filterMissingInstallationDeleteTargetPackages keeps content and drops missing subpackages",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				presentPkg := filepath.Join(root, "present")
				require.NoError(t, os.MkdirAll(presentPkg, 0o755))
				require.NoError(t, os.WriteFile(filepath.Join(presentPkg, "payload.bin"), []byte("ok"), 0o644))
				require.NoError(t, os.MkdirAll(filepath.Join(presentPkg, "sub-ok"), 0o755))

				withMissingContent := filepath.Join(root, "missing-content")
				require.NoError(t, os.MkdirAll(withMissingContent, 0o755))

				pkgs, err := filterMissingInstallationDeleteTargetPackages([]metadata.LocalPackage{
					{Package: metadata.Package{Id: "empty-path"}},
					{Package: metadata.Package{Id: "missing"}, Path: filepath.Join(root, "gone")},
					{
						Package: metadata.Package{Id: "with-content"},
						Path:    presentPkg,
						Content: "payload.bin",
						Subpackages: []metadata.LocalSubPackage{
							{Id: "keep", Path: filepath.Join(presentPkg, "sub-ok")},
							{Id: "drop", Path: filepath.Join(presentPkg, "sub-missing")},
						},
					},
					{
						Package: metadata.Package{Id: "content-missing"},
						Path:    withMissingContent,
						Content: "gone.bin",
					},
				})
				require.NoError(t, err)
				require.Len(t, pkgs, 2)
				assert.Equal(t, "empty-path", pkgs[0].Id)
				assert.Equal(t, "with-content", pkgs[1].Id)
				require.Len(t, pkgs[1].Subpackages, 1)
				assert.Equal(t, "keep", pkgs[1].Subpackages[0].Id)
			},
		},
		{
			name: "plan delete and commit reject unresolved or unplanned state",
			run: func(t *testing.T) {
				core := &Core{}
				require.ErrorContains(t, core.planInstallationDelete(&installationDeleteState{}), "has not been resolved")
				require.ErrorContains(t, core.deleteInstallationDeleteTarget(&installationDeleteState{}), "has not been resolved")
				require.ErrorContains(t, core.commitInstallationDelete(&installationDeleteState{target: installations.Target{Path: "x"}}), "has not been planned")
				require.ErrorContains(t, core.commitInstallationDelete(&installationDeleteState{}), "has not been resolved")

				state := &installationDeleteState{
					target:  installations.Target{Path: filepath.Join(slttestlib.TempDir(t), "missing")},
					catalog: installations.Catalog{Active: "active", Entries: []installations.Entry{{Path: "active"}}},
				}
				require.ErrorContains(t, core.planInstallationDelete(state), "is not in the catalog")
			},
		},
		{
			name: "beginInstallationDelete reports normalize and lock failures",
			run: func(t *testing.T) {
				global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
				core, _, ctrl := newInstallationDeleteCore(t, global)
				defer ctrl.Finish()

				_, err := core.beginInstallationDelete("")
				var validation *InstallationValidationError
				require.ErrorAs(t, err, &validation)

				core.lockCoreFn = func() (func(), error) { return nil, errors.New("lock failed") }
				_, err = core.beginInstallationDelete(global)
				require.EqualError(t, err, "lock failed")
			},
		},
		{
			name: "beginInstallationDelete releases lock when catalog load fails",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				require.NoError(t, os.MkdirAll(filepath.Dir(global), 0o755))
				require.NoError(t, os.WriteFile(global, []byte("not-a-dir"), 0o600))

				released := false
				core, _, ctrl := newInstallationDeleteCore(t, global)
				defer ctrl.Finish()
				core.lockCoreFn = func() (func(), error) {
					return func() { released = true }, nil
				}
				_, err := core.beginInstallationDelete(global)
				require.ErrorContains(t, err, "load installations catalog")
				assert.True(t, released)
			},
		},
		{
			name: "inspectInstallationDeleteTarget stops running processes when requested",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				target := filepath.Join(root, "target", "slt")
				prepareInstallationDeleteCatalog(t, global, target, global, target)
				packageDir := filepath.Join(target, "running-package")
				executable := createInstallationDeleteExecutable(t, packageDir)
				writeInstallationDeleteLocals(t, target, []metadata.LocalPackage{{
					Package: metadata.Package{Id: "running-tool", PackageType: "archive"},
					Path:    packageDir,
				}})

				core, utilMock, ctrl := newInstallationDeleteCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
				shortcuts := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
				shortcuts.EXPECT().ReconcileInstallationShortcuts(gomock.Any(), gomock.Any()).Return(nil)
				core.shortcutsManager = shortcuts

				proc, err := process.NewProcess(int32(os.Getpid()))
				require.NoError(t, err)
				originalProcesses := fnGetSystemProcesses
				originalTerminate := processTerminate
				originalKill := processKill
				originalPIDExists := pidExistsFn
				originalDelay := stopRetryDelay
				fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
					return map[string][]*process.Process{path.Join(executable): {proc}}, nil
				}
				processTerminate = func(*process.Process) error { return nil }
				processKill = func(*process.Process) error { return nil }
				pidExistsFn = func(int32) (bool, error) { return false, nil }
				stopRetryDelay = 0
				t.Cleanup(func() {
					fnGetSystemProcesses = originalProcesses
					processTerminate = originalTerminate
					processKill = originalKill
					pidExistsFn = originalPIDExists
					stopRetryDelay = originalDelay
				})

				result, err := core.InstallationDelete(target, true)
				require.NoError(t, err)
				assert.Equal(t, global, result.Active)
			},
		},
		{
			name: "reconcileInstallationDeleteShortcuts surfaces ReadLocals failure",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().ReadLocals().Return(nil, errors.New("read locals failed"))
				core := &Core{util: utilMock}
				err := core.reconcileInstallationDeleteShortcuts(&installationDeleteState{activeChanged: true})
				require.ErrorContains(t, err, "read new active installation local packages")
			},
		},
		{
			name: "syncInstallationDeleteProjections surfaces SDK projection failure",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				require.NoError(t, os.MkdirAll(global, 0o755))
				require.NoError(t, os.MkdirAll(filepath.Join(filepath.Dir(global), "sdks.json"), 0o755))

				core, utilMock, ctrl := newInstallationDeleteCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
				err := core.syncInstallationDeleteProjections(&installationDeleteState{activeChanged: true})
				require.ErrorContains(t, err, "sync installation SDK projection")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
