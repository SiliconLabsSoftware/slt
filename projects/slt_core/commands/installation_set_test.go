/*******************************************************************************
 * @file
 * @brief Tests creation and selection of the active installation.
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
	"fmt"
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

func TestInstallationValidationError(t *testing.T) {
	cause := errors.New("invalid destination")
	for _, tc := range []struct {
		name    string
		err     *InstallationValidationError
		message string
		cause   error
	}{
		{name: "nil receiver", message: "invalid installation"},
		{name: "nil inner error", err: &InstallationValidationError{}, message: "invalid installation"},
		{name: "wrapped error", err: &InstallationValidationError{Err: cause}, message: cause.Error(), cause: cause},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.message, tc.err.Error())
			assert.Equal(t, tc.cause, tc.err.Unwrap())
			assert.Equal(t, tc.cause, errors.Unwrap(tc.err))
			if tc.cause != nil {
				assert.ErrorIs(t, tc.err, tc.cause)
			} else {
				assert.False(t, errors.Is(tc.err, cause))
			}
		})
	}
}

func TestInstallationSetCreatesAndSelectsNewInstallation(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	prepareInstallationSetCatalog(t, global, global, global)

	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	stubInstallationSetProcesses(t)

	target := filepath.Join(root, "new-installation")
	result, err := core.InstallationSet(target, false)
	require.NoError(t, err)

	assert.Equal(t, target, result.Active)
	assert.Equal(t, []metadata.InstallationInfo{{Path: target, PackageCount: packageCountPointer(0)}, {Path: global, PackageCount: packageCountPointer(0)}}, result.Installations)
	contents, err := os.ReadFile(filepath.Join(target, "local.json"))
	require.NoError(t, err)
	assert.Equal(t, "[]\n", string(contents))

	persisted, err := settings.LoadInstallations(global)
	require.NoError(t, err)
	assert.Equal(t, target, persisted.Active)
	assert.Equal(t, []settings.InstallationEntry{{Path: global}, {Path: target}}, persisted.Entries)
}

func TestInstallationCreateAcceptsAbsentOrEmptyDestination(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty=%t", empty), func(t *testing.T) {
			root := slttestlib.TempDir(t)
			global := filepath.Join(root, "global", "slt")
			target := filepath.Join(root, "New Kit")
			prepareInstallationSetCatalog(t, global, global, global)
			if empty {
				require.NoError(t, os.MkdirAll(target, 0o755))
			}
			core, utilMock, ctrl := newInstallationSetCore(t, global)
			defer ctrl.Finish()
			utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
			stubInstallationSetProcesses(t)
			result, err := core.InstallationCreate(target, false)
			require.NoError(t, err)
			assert.Equal(t, target, result.Active)
			data, err := os.ReadFile(filepath.Join(target, "local.json"))
			require.NoError(t, err)
			assert.Equal(t, "[]\n", string(data))
			catalog, err := settings.LoadInstallations(global)
			require.NoError(t, err)
			assert.Equal(t, target, catalog.Active)
			require.Len(t, catalog.Entries, 2)
			assert.Equal(t, target, catalog.Entries[1].Path)
		})
	}
}

func TestInstallationCreateRejectsRegisteredDestinationsBeforeProcessInspection(t *testing.T) {
	for _, state := range []string{"active", "inactive", "missing"} {
		t.Run(state, func(t *testing.T) {
			root := slttestlib.TempDir(t)
			global := filepath.Join(root, "global", "slt")
			target := filepath.Join(root, "registered")
			active := global
			if state == "active" {
				active = target
			}
			prepareInstallationSetCatalog(t, global, active, global, target)
			if state != "missing" {
				require.NoError(t, os.MkdirAll(target, 0o755))
				require.NoError(t, os.WriteFile(filepath.Join(target, "local.json"), []byte("[]\n"), 0o600))
			}
			before, err := os.ReadFile(settings.Path(global))
			require.NoError(t, err)
			core, utilMock, ctrl := newInstallationSetCore(t, global)
			defer ctrl.Finish()
			utilMock.EXPECT().ReadLocals().Times(0)
			result, err := core.InstallationCreate(target, true)
			var validation *InstallationValidationError
			require.ErrorAs(t, err, &validation)
			require.ErrorContains(t, err, "already registered")
			assert.Empty(t, result.Active)
			after, err := os.ReadFile(settings.Path(global))
			require.NoError(t, err)
			assert.Equal(t, before, after)
			if state == "missing" {
				_, err := os.Stat(target)
				assert.True(t, os.IsNotExist(err), "must not repair a registered target")
			} else {
				data, err := os.ReadFile(filepath.Join(target, "local.json"))
				require.NoError(t, err)
				assert.Equal(t, "[]\n", string(data))
			}
		})
	}
}

func TestInstallationCreateRejectsRelativeInputBeforeLocking(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	core, _, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	core.lockCoreFn = func() (func(), error) { t.Fatal("relative creation must fail before locking"); return nil, nil }
	result, err := core.InstallationCreate(filepath.Join("relative", "slt"), false)
	var validation *InstallationValidationError
	require.ErrorAs(t, err, &validation)
	assert.Empty(t, result.Active)
}

func TestInstallationCreationRejectsInvalidDestinationsBeforeProcessInspection(t *testing.T) {
	for _, createOnly := range []bool{false, true} {
		for _, state := range []string{"occupied", "file", "overlap"} {
			t.Run(fmt.Sprintf("createOnly=%t/%s", createOnly, state), func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				target := filepath.Join(root, "target")
				prepareInstallationSetCatalog(t, global, global, global)
				wantErr := "not empty"
				if state == "overlap" {
					target = filepath.Dir(global)
					wantErr = "overlaps"
				} else {
					require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
					if state == "file" {
						require.NoError(t, os.WriteFile(target, []byte("keep"), 0o600))
						wantErr = "not a directory"
					} else {
						require.NoError(t, os.Mkdir(target, 0o755))
						require.NoError(t, os.WriteFile(filepath.Join(target, "keep"), []byte("keep"), 0o600))
					}
				}
				before, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().Times(0)
				mutate := core.InstallationSet
				if createOnly {
					mutate = core.InstallationCreate
				}
				result, err := mutate(target, true)
				var validation *InstallationValidationError
				require.ErrorAs(t, err, &validation)
				require.ErrorContains(t, err, wantErr)
				assert.Empty(t, result.Active)
				after, err := os.ReadFile(settings.Path(global))
				require.NoError(t, err)
				assert.Equal(t, before, after)
				if state != "overlap" {
					_, err = os.Stat(filepath.Join(target, "local.json"))
					assert.Error(t, err)
				}
			})
		}
	}
}

func TestInstallationSetSelectsRegisteredDestination(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "other")
	prepareInstallationSetCatalog(t, global, global, global, target)
	require.NoError(t, os.MkdirAll(target, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(target, "keep"), []byte("packages"), 0o600))
	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	stubInstallationSetProcesses(t)
	result, err := core.InstallationSet(target, false)
	require.NoError(t, err)
	assert.Equal(t, target, result.Active)
	data, err := os.ReadFile(filepath.Join(target, "keep"))
	require.NoError(t, err)
	assert.Equal(t, "packages", string(data))
}

func TestInstallationSetRecreatesMissingActiveInstallationAndRefreshesProjections(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	missing := filepath.Join(root, "missing", "slt")
	prepareInstallationSetCatalog(t, global, missing, global, missing)

	toolsFile := filepath.Join(filepath.Dir(global), "tools.json")
	staleTools, err := json.Marshal(metadata.ToolsPackagesMap{
		"stale": {{Version: "1.0.0", Path: filepath.Join(missing, "bin", "stale"), Type: "archive"}},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(toolsFile, staleTools, 0o600))
	staleSDKsFile := filepath.Join(filepath.Dir(global), "sdks.json")
	require.NoError(t, os.WriteFile(staleSDKsFile, []byte(`[{"id":"old-sdk"}]`), 0o600))

	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	core.shortcutsManager = mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	stubInstallationSetProcesses(t)

	result, err := core.InstallationSet(missing, false)
	require.NoError(t, err)
	assert.Equal(t, missing, result.Active)
	_, err = os.Stat(filepath.Join(missing, "local.json"))
	require.NoError(t, err)

	var tools metadata.ToolsPackagesMap
	toolsData, err := os.ReadFile(toolsFile)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(toolsData, &tools))
	assert.Empty(t, tools)
	var sdks []metadata.SiSDK
	sdksData, err := os.ReadFile(staleSDKsFile)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(sdksData, &sdks))
	assert.Empty(t, sdks)
}

func TestInstallationSetHealthyActiveTargetIsNoOpWithoutProcessInspection(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	prepareInstallationSetCatalog(t, global, global, global)

	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(0)
	core.shortcutsManager = mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	processesInspected := false
	originalProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		processesInspected = true
		return nil, errors.New("process inspection must not run for a no-op")
	}
	t.Cleanup(func() { fnGetSystemProcesses = originalProcesses })

	result, err := core.InstallationSet(global, false)
	require.NoError(t, err)
	assert.Equal(t, metadata.InstallationList{
		Active:            global,
		Installations:     []metadata.InstallationInfo{{Path: global, PackageCount: packageCountPointer(0)}},
		LocationConfirmed: true,
	}, result)
	assert.False(t, processesInspected)
}

func TestInstallationSetReturnsTypedProcessConflictBeforeMutation(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	prepareInstallationSetCatalog(t, global, global, global)
	packageDir := filepath.Join(root, "running-package")
	executable := createInstallationSetExecutable(t, packageDir)
	locals := []metadata.LocalPackage{{
		Package: metadata.Package{Id: "running-tool", PackageType: "archive"},
		Path:    packageDir,
	}}

	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(1).Return(locals, nil)
	originalProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{path.Join(executable): {{Pid: 42}}}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = originalProcesses })

	target := filepath.Join(root, "new-installation")
	_, err := core.InstallationSet(target, false)
	var conflict *InstallationProcessesRunningError
	require.ErrorAs(t, err, &conflict)
	assert.Equal(t, global, conflict.TargetSltDir)
	assert.Len(t, conflict.Running, 1)
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))

	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, global, persisted.Active)
}

func TestInstallationSetRemovesNewTargetWhenCatalogSaveFails(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	prepareInstallationSetCatalog(t, global, global, global)

	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(1).Do(func() {
		require.NoError(t, os.Remove(settings.Path(global)))
		require.NoError(t, os.Mkdir(settings.Path(global), 0o755))
	}).Return([]metadata.LocalPackage{}, nil)
	stubInstallationSetProcesses(t)

	target := filepath.Join(root, "new-installation")
	_, err := core.InstallationSet(target, false)
	require.ErrorContains(t, err, "save installations catalog")
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))
}

func TestInstallationSetReturnsCommittedResultWhenProjectionFails(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	prepareInstallationSetCatalog(t, global, global, global)
	require.NoError(t, os.Mkdir(filepath.Join(filepath.Dir(global), "tools.json"), 0o755))

	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	stubInstallationSetProcesses(t)

	target := filepath.Join(root, "new-installation")
	result, err := core.InstallationSet(target, false)
	require.ErrorContains(t, err, "incomplete discovery projection")
	assert.Equal(t, target, result.Active)

	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, target, persisted.Active)
}

func TestInstallationSetReconcilesShortcutsAfterActiveChange(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	prepareInstallationSetCatalog(t, global, global, global, target)

	previousPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "previous"}}}
	activePkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "active"}}}
	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	reads := 0
	utilMock.EXPECT().ReadLocals().AnyTimes().DoAndReturn(func() ([]metadata.LocalPackage, error) {
		reads++
		if reads == 1 {
			return previousPkgs, nil
		}
		return activePkgs, nil
	})
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().ReconcileInstallationShortcuts(previousPkgs, activePkgs).Return(nil)
	core.shortcutsManager = shortcutsMock
	stubInstallationSetProcesses(t)

	result, err := core.InstallationSet(target, false)
	require.NoError(t, err)
	assert.Equal(t, target, result.Active)
}

func TestInstallationSetReturnsCommittedResultWhenShortcutReconciliationFails(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	target := filepath.Join(root, "target", "slt")
	prepareInstallationSetCatalog(t, global, global, global, target)

	previousPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "previous"}}}
	activePkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "active"}}}
	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	reads := 0
	utilMock.EXPECT().ReadLocals().AnyTimes().DoAndReturn(func() ([]metadata.LocalPackage, error) {
		reads++
		if reads == 1 {
			return previousPkgs, nil
		}
		return activePkgs, nil
	})
	shortcutsMock := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	shortcutsMock.EXPECT().ReconcileInstallationShortcuts(previousPkgs, activePkgs).Return(errors.New("shortcut failure"))
	core.shortcutsManager = shortcutsMock
	stubInstallationSetProcesses(t)

	result, err := core.InstallationSet(target, false)
	require.ErrorContains(t, err, "incomplete shortcut reconciliation")
	assert.Equal(t, target, result.Active)
	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, target, persisted.Active)
}

func TestCoreImplementsInstallationSetAPI(t *testing.T) {
	var _ CoreAPI = (*Core)(nil)
}

func newInstallationSetCore(t *testing.T, global string) (*Core, *mock_util.MockUtilAPI, *gomock.Controller) {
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

func prepareInstallationSetCatalog(t *testing.T, global string, active string, entries ...string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(global, 0o755))
	api := installations.NewInstallationsAPI(global)
	_, err := api.LoadOrMigrate(global)
	require.NoError(t, err)
	catalogEntries := make([]installations.Entry, len(entries))
	for index, entry := range entries {
		catalogEntries[index] = installations.Entry{Path: entry}
	}
	require.NoError(t, api.Save(installations.Catalog{Active: active, Entries: catalogEntries}))
}

func stubInstallationSetProcesses(t *testing.T) {
	t.Helper()
	originalProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = originalProcesses })
}

func createInstallationSetExecutable(t *testing.T, dir string) string {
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

func TestInstallationSetRetainsRowsAndRunsFollowUpsAfterListingFailure(t *testing.T) {
	for _, operation := range []string{"set existing", "set new"} {
		for _, followUp := range []string{"success", "projection failure", "shortcut failure"} {
			t.Run(operation+"/"+followUp, func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				target := filepath.Join(root, "target", "slt")
				unreadable := filepath.Join(root, "unreadable", "slt")
				entries := []string{global, target, unreadable}
				if operation == "set new" {
					entries = []string{global, unreadable}
				}
				for _, entry := range entries {
					require.NoError(t, os.MkdirAll(entry, 0o755))
				}
				prepareInstallationSetCatalog(t, global, global, entries...)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				packages := []metadata.LocalPackage{}
				utilMock.EXPECT().ReadLocals().AnyTimes().Return(packages, nil)
				shortcuts := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
				core.shortcutsManager = shortcuts
				shortcutErr := errors.New("shortcut failure")
				if followUp != "projection failure" {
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
				stubInstallationSetProcesses(t)
				inspectionErr := errors.New("installation inspection denied")
				stubInstallationStatFailures(t, map[string]error{unreadable: inspectionErr})

				result, err := core.InstallationSet(target, false)
				require.ErrorIs(t, err, inspectionErr)
				require.ErrorContains(t, err, "incomplete installation listing")
				if followUp == "projection failure" {
					require.ErrorContains(t, err, "incomplete discovery projection")
				} else {
					// SDK projection follows tools projection; empty tools need
					// not create tools.json, but SDK projection writes its file.
					assert.FileExists(t, filepath.Join(filepath.Dir(global), "sdks.json"))
				}
				if followUp == "shortcut failure" {
					require.ErrorIs(t, err, shortcutErr)
					require.ErrorContains(t, err, "incomplete shortcut reconciliation")
				}
				assert.Equal(t, metadata.InstallationList{Active: target, Installations: []metadata.InstallationInfo{
					{Path: target, PackageCount: packageCountPointer(0)},
					{Path: global, PackageCount: packageCountPointer(0)},
					{Path: unreadable},
				}}, result)
				persisted, loadErr := settings.LoadInstallations(global)
				require.NoError(t, loadErr)
				assert.Equal(t, target, persisted.Active)
				wantPaths := []string{global, target, unreadable}
				if operation == "set new" {
					wantPaths = []string{global, unreadable, target}
				}
				var gotPaths []string
				for _, entry := range persisted.Entries {
					gotPaths = append(gotPaths, entry.Path)
				}
				assert.Equal(t, wantPaths, gotPaths)
			})
		}
	}
}

func TestInstallationSetNoOpListingFailureDoesNotReportCommit(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	unreadable := filepath.Join(root, "unreadable", "slt")
	prepareInstallationSetCatalog(t, global, global, global, unreadable)
	before, err := os.ReadFile(settings.Path(global))
	require.NoError(t, err)
	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(0)
	core.shortcutsManager = mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	inspectionErr := errors.New("installation inspection denied")
	stubInstallationStatFailures(t, map[string]error{unreadable: inspectionErr})

	result, err := core.InstallationSet(global, false)
	require.ErrorIs(t, err, inspectionErr)
	assert.Equal(t, metadata.InstallationList{}, result)
	after, err := os.ReadFile(settings.Path(global))
	require.NoError(t, err)
	assert.Equal(t, before, after)
	assert.NoFileExists(t, filepath.Join(filepath.Dir(global), "tools.json"))
	assert.NoFileExists(t, filepath.Join(filepath.Dir(global), "sdks.json"))
}

func TestInstallationCreateReturnsTypedProcessConflictBeforeMutation(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	prepareInstallationSetCatalog(t, global, global, global)
	packageDir := filepath.Join(root, "running-package")
	executable := createInstallationSetExecutable(t, packageDir)
	locals := []metadata.LocalPackage{{
		Package: metadata.Package{Id: "running-tool", PackageType: "archive"},
		Path:    packageDir,
	}}

	core, utilMock, ctrl := newInstallationSetCore(t, global)
	defer ctrl.Finish()
	utilMock.EXPECT().ReadLocals().Times(1).Return(locals, nil)
	originalProcesses := fnGetSystemProcesses
	fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
		return map[string][]*process.Process{path.Join(executable): {{Pid: 42}}}, nil
	}
	t.Cleanup(func() { fnGetSystemProcesses = originalProcesses })

	input := filepath.Join(root, "new-installation")
	_, err := core.InstallationCreate(input, false)
	var conflict *InstallationProcessesRunningError
	require.ErrorAs(t, err, &conflict)
	assert.Equal(t, global, conflict.TargetSltDir)
	assert.Len(t, conflict.Running, 1)
	_, statErr := os.Stat(input)
	assert.True(t, os.IsNotExist(statErr))

	persisted, loadErr := settings.LoadInstallations(global)
	require.NoError(t, loadErr)
	assert.Equal(t, global, persisted.Active)
}

func TestInstallationCreateSetsLocationConfirmedOnlyOnFullSuccess(t *testing.T) {
	tests := []struct {
		name      string
		confirmed bool
		wantErr   bool
		run       func(t *testing.T) (string, metadata.InstallationList, error)
	}{
		{
			name:      "full success",
			confirmed: true,
			run: func(t *testing.T) (string, metadata.InstallationList, error) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				prepareInstallationSetCatalog(t, global, global, global)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
				stubInstallationSetProcesses(t)
				result, err := core.InstallationCreate(filepath.Join(root, "new-installation"), false)
				return global, result, err
			},
		},
		{
			name:    "registered destination",
			wantErr: true,
			run: func(t *testing.T) (string, metadata.InstallationList, error) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				prepareInstallationSetCatalog(t, global, global, global)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().Times(0)
				result, err := core.InstallationCreate(global, false)
				return global, result, err
			},
		},
		{
			name:    "process conflict",
			wantErr: true,
			run: func(t *testing.T) (string, metadata.InstallationList, error) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				prepareInstallationSetCatalog(t, global, global, global)
				packageDir := filepath.Join(root, "running-package")
				executable := createInstallationSetExecutable(t, packageDir)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{{
					Package: metadata.Package{Id: "running-tool", PackageType: "archive"},
					Path:    packageDir,
				}}, nil)
				original := fnGetSystemProcesses
				fnGetSystemProcesses = func() (map[string][]*process.Process, error) {
					return map[string][]*process.Process{path.Join(executable): {{Pid: 42}}}, nil
				}
				t.Cleanup(func() { fnGetSystemProcesses = original })
				result, err := core.InstallationCreate(filepath.Join(root, "new-installation"), false)
				return global, result, err
			},
		},
		{
			name:    "committed projection failure",
			wantErr: true,
			run: func(t *testing.T) (string, metadata.InstallationList, error) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				prepareInstallationSetCatalog(t, global, global, global)
				require.NoError(t, os.Mkdir(filepath.Join(filepath.Dir(global), "tools.json"), 0o755))
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
				stubInstallationSetProcesses(t)
				result, err := core.InstallationCreate(filepath.Join(root, "new-installation"), false)
				return global, result, err
			},
		},
		{
			name:      "ordinary set confirms the location",
			confirmed: true,
			run: func(t *testing.T) (string, metadata.InstallationList, error) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				prepareInstallationSetCatalog(t, global, global, global)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
				stubInstallationSetProcesses(t)
				result, err := core.InstallationSet(filepath.Join(root, "new-installation"), false)
				return global, result, err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global, result, err := tt.run(t)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.confirmed, result.LocationConfirmed)
			persisted, loadErr := settings.LoadInstallations(global)
			require.NoError(t, loadErr)
			assert.Equal(t, tt.confirmed, persisted.LocationConfirmed)
		})
	}
}

func TestInstallationSetHelpers_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "beginInstallationSet reports normalize lock and catalog load failures",
			run: func(t *testing.T) {
				global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
				core, _, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()

				_, err := core.InstallationSet("", false)
				var validation *InstallationValidationError
				require.ErrorAs(t, err, &validation)

				_, err = core.beginInstallationSet("")
				require.ErrorAs(t, err, &validation)

				core.lockCoreFn = func() (func(), error) { return nil, errors.New("lock failed") }
				_, err = core.beginInstallationSet(global)
				require.EqualError(t, err, "lock failed")

				root := slttestlib.TempDir(t)
				badGlobal := filepath.Join(root, "global", "slt")
				require.NoError(t, os.MkdirAll(filepath.Dir(badGlobal), 0o755))
				require.NoError(t, os.WriteFile(badGlobal, []byte("not-a-dir"), 0o600))
				released := false
				core, _, ctrl2 := newInstallationSetCore(t, badGlobal)
				defer ctrl2.Finish()
				core.lockCoreFn = func() (func(), error) {
					return func() { released = true }, nil
				}
				_, err = core.beginInstallationSet(badGlobal)
				require.ErrorContains(t, err, "load installations catalog")
				assert.True(t, released)
			},
		},
		{
			name: "inspectInstallationSetPreviousActive surfaces ReadLocals and stop failures",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().ReadLocals().Return(nil, errors.New("read locals failed"))
				core := &Core{util: utilMock}
				err := core.inspectInstallationSetPreviousActive(&installationSetState{
					catalog: installations.Catalog{Active: "active"},
				}, false)
				require.ErrorContains(t, err, "read active installation local packages")

				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				target := filepath.Join(root, "target", "slt")
				prepareInstallationSetCatalog(t, global, global, global, target)
				packageDir := filepath.Join(root, "running-package")
				executable := createInstallationSetExecutable(t, packageDir)
				core, utilMock, ctrl = newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{{
					Package: metadata.Package{Id: "running-tool", PackageType: "archive"},
					Path:    packageDir,
				}}, nil)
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

				result, err := core.InstallationSet(target, true)
				require.NoError(t, err)
				assert.Equal(t, target, result.Active)
			},
		},
		{
			name: "resolveInstallationSetTarget surfaces directory stat errors",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				target := filepath.Join(root, "target", "slt")
				prepareInstallationSetCatalog(t, global, global, global, target)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().Times(0)
				stubInstallationStatFailures(t, map[string]error{target: errors.New("stat denied")})

				_, err := core.InstallationSet(target, false)
				require.ErrorContains(t, err, "stat installation")
			},
		},
		{
			name: "commitInstallationSetTarget rejects unresolved target",
			run: func(t *testing.T) {
				err := (&Core{}).commitInstallationSetTarget(&installationSetState{})
				require.ErrorContains(t, err, "has not been resolved")
			},
		},
		{
			name: "syncInstallationSetProjections early exit and SDK failure",
			run: func(t *testing.T) {
				core := &Core{}
				require.NoError(t, core.syncInstallationSetProjections(&installationSetState{}))

				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				require.NoError(t, os.MkdirAll(global, 0o755))
				require.NoError(t, os.MkdirAll(filepath.Join(filepath.Dir(global), "sdks.json"), 0o755))
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
				err := core.syncInstallationSetProjections(&installationSetState{needsProjection: true})
				require.ErrorContains(t, err, "sync installation SDK projection")
			},
		},
		{
			name: "reconcileInstallationSetShortcuts surfaces ReadLocals failure",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				utilMock := mock_util.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().ReadLocals().Return(nil, errors.New("read locals failed"))
				core := &Core{util: utilMock}
				err := core.reconcileInstallationSetShortcuts(&installationSetState{
					previousSltDir: "previous",
					target:         installations.Target{Path: "next"},
				})
				require.ErrorContains(t, err, "read new active installation local packages")
			},
		},
		{
			name: "InstallationCreate surfaces location confirmation failure after commit",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				prepareInstallationSetCatalog(t, global, global, global)
				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				calls := 0
				utilMock.EXPECT().ReadLocals().DoAndReturn(func() ([]metadata.LocalPackage, error) {
					calls++
					if calls >= 2 {
						settingsPath := settings.Path(global)
						_ = os.Remove(settingsPath)
						_ = os.Mkdir(settingsPath, 0o755)
					}
					return []metadata.LocalPackage{}, nil
				}).AnyTimes()
				stubInstallationSetProcesses(t)

				result, err := core.InstallationCreate(filepath.Join(root, "new-installation"), false)
				require.ErrorContains(t, err, "confirm installation location")
				assert.Equal(t, filepath.Join(root, "new-installation"), result.Active)
				assert.False(t, result.LocationConfirmed)
			},
		},
		{
			name: "createInstallationSetTarget surfaces CreateEmptyTracked failure",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				target := filepath.Join(root, "missing-target", "slt")
				prepareInstallationSetCatalog(t, global, global, global, target)

				core, utilMock, ctrl := newInstallationSetCore(t, global)
				defer ctrl.Finish()
				utilMock.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{}, nil)
				stubInstallationSetProcesses(t)

				// Remembered catalog path exists as a file (not a directory). Normalize
				// still succeeds on every OS; CreateEmptyTracked/MkdirAll then fails.
				// (A file parent breaks Unix lstat with ENOTDIR before create runs.)
				require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
				require.NoError(t, os.WriteFile(target, []byte("not-a-dir"), 0o600))
				_, err := core.InstallationSet(target, false)
				require.ErrorContains(t, err, "create installation")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}

func TestInstallationProcessesRunningErrorError(t *testing.T) {
	err := &InstallationProcessesRunningError{TargetSltDir: `/path/to/slt`}
	assert.Equal(t, `installation "/path/to/slt" has running package processes`, err.Error())
}

func TestConfirmSuccessfulInstallationSet(t *testing.T) {
	tests := []struct {
		name          string
		setupSettings bool
		wantConfirmed bool
		wantError     string
	}{
		{
			name:          "persists confirmation and updates result",
			setupSettings: true,
			wantConfirmed: true,
		},
		{
			name:      "persistence failure leaves result unconfirmed",
			wantError: "confirm installation location",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
			if tt.setupSettings {
				_, err := settings.EnsureInstallations(global, global)
				require.NoError(t, err)
				require.NoError(t, settings.SetInstallationsLocationConfirmed(global, false))
			}
			result := metadata.InstallationList{Active: global}

			err := confirmSuccessfulInstallationSet(global, "set", &result)

			if tt.wantError != "" {
				require.ErrorContains(t, err, tt.wantError)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantConfirmed, result.LocationConfirmed)
			if tt.setupSettings {
				persisted, loadErr := settings.LoadInstallations(global)
				require.NoError(t, loadErr)
				assert.True(t, persisted.LocationConfirmed)
				assert.True(t, persisted.LocationConfirmedDefined())
			}
		})
	}
}
