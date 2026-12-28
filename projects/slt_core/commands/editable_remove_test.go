/*******************************************************************************
 * @file
 * @brief Tests selection and removal of locally registered editable packages.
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
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockApack "slt/slt_libs/mocks/apack"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

// rebuildEditableRemoveAPI wires the test CoreAPI used by EditableRemove (same as register tests).
func rebuildEditableRemoveAPI() {
	rebuildEditableAddAPI()
}

// localArchiveEditable returns a editable archive local package for editable remove fixtures.
func localArchiveEditable(id, version, path string) metadata.LocalPackage {
	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            id,
			Version:       version,
			InstallerType: metadata.ArchiveEngine,
		},
		Path:     path,
		Editable: true,
	}
}

// localConanEditable returns a editable conan local package for editable remove fixtures.
func localConanEditable(id, version, path string) metadata.LocalPackage {
	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            id,
			Version:       version,
			InstallerType: metadata.ConanEngine,
			Reference:     id + "/" + version + "@silabs",
		},
		Path:     path,
		Editable: true,
	}
}

// expectEditableRemoveReadLocals configures ReadLocals for paths that call readLocalPackagesFromStore and doLocate (two reads).
func expectEditableRemoveReadLocals(t *testing.T, locals []metadata.LocalPackage) {
	t.Helper()
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(locals, nil)
}

// expectEditableRemoveReadLocalsSequence configures distinct first/second ReadLocals results (e.g. second fails in doLocate).
func expectEditableRemoveReadLocalsSequence(t *testing.T, first []metadata.LocalPackage, firstErr error, second []metadata.LocalPackage, secondErr error) {
	t.Helper()
	if firstErr != nil {
		mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(first, firstErr)
		return
	}
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(first, nil)
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(second, secondErr)
}

// sortLocalPkgsByID sorts a slice copy by Id for stable assertions.
func sortLocalPkgsByID(pkgs []metadata.LocalPackage) {
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Id < pkgs[j].Id })
}

// --- Initialization for arguments ---

// Test Case: verifies EditableRemove fails when no package IDs are supplied.
func TestCore_EditableRemove_InitializeArgsMap(t *testing.T) {
	// Initialize argsMap to empty
	argsMap = Args{}
}

// --- Invalid arguments ---

// Test Case: verifies EditableRemove fails when no package IDs are supplied.
func TestCore_EditableRemove_ErrNoRef(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no package ID supplied")
}

// Test Case: verifies EditableRemove rejects a non-slice ref argument type.
func TestCore_EditableRemove_ErrWrongTypeRef(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = "not-a-slice" // should be []string
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ref parameter of wrong type")
}

// Test Case: verifies EditableRemove rejects wrong json flag type.
func TestCore_EditableRemove_ErrWrongTypeJson(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = "true" // should be bool
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "json parameter of wrong type")
}

// Test Case: verifies EditableRemove rejects wrong useUnc type.
func TestCore_EditableRemove_ErrWrongTypeUseUnc(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = "no" // should be bool
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "useUnc parameter of wrong type")
}

// Test Case: verifies EditableRemove rejects wrong engine argument type.
func TestCore_EditableRemove_ErrWrongTypeEngine(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = []string{"conan"} // should be string

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "engine parameter of wrong type")
}

// --- Early errors ---

// Test Case: verifies EditableRemove returns immediately when the core lock cannot be acquired.
func TestCore_EditableRemove_ErrLockCore(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableRemoveAPI()

	core := api.(*Core)
	orig := core.lockCoreFn
	core.lockCoreFn = doLockCoreErrorTest
	t.Cleanup(func() { core.lockCoreFn = orig })

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.EqualError(t, err, "lock core error")
}

// Test Case: verifies EditableRemove fails when the first ReadLocals (local store read) fails.
func TestCore_EditableRemove_ErrReadLocals(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(nil, errors.New("read locals failed"))
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read locals failed")
}

// Test Case: verifies EditableRemove fails when doLocate's ReadLocals fails during package identification.
func TestCore_EditableRemove_ErrDoLocateReadLocals(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	loc := []metadata.LocalPackage{localArchiveEditable("iar-ewp-arm", "9.32", "/iar")}
	expectEditableRemoveReadLocalsSequence(t, loc, nil, nil, errors.New("second read failed"))
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "second read failed")
}

// Test Case: verifies EditableRemove fails when no editable packages match the supplied IDs.
func TestCore_EditableRemove_ErrNoEditablePackages_FalseEditableFlag(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	loc := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "iar-ewp-arm",
			Version:       "9.32",
			InstallerType: metadata.ArchiveEngine,
		},
		Path:     "/iar",
		Editable: false, // not editable since Editable must be true
	}}
	expectEditableRemoveReadLocals(t, loc)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), ERR_MSG_EDITABLE_REMOVE_NO_REMOVED_PACKAGES)
}

// Test Case: verifies EditableRemove fails when all requested refs are unknown in local.json.
func TestCore_EditableRemove_ErrNoEditablePackages_UnknownRefs(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{}) // no editable packages
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"unknown-pkg/0.0.1"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), ERR_MSG_EDITABLE_REMOVE_NO_REMOVED_PACKAGES)
}

// Test Case: verifies wildcard star fails when nothing is editable.
func TestCore_EditableRemove_ErrWildcardNoEditablePkgs(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	// Single ReadLocals: wildcard path does not call doLocate.
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "iar-ewp-arm",
			Version:       "9.32",
			InstallerType: metadata.ArchiveEngine,
		},
		Path:     "/iar",
		Editable: false, // not editable since Editable must be true
	}}, nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"*"} // wildcard star to remove all editable packages
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), ERR_MSG_EDITABLE_REMOVE_NO_REMOVED_PACKAGES)
}

// --- Archive success ---

// Test Case: verifies successful unregister for a single archive package (iar-ewp-arm).
func TestCore_EditableRemove_Archive_Success_IarEwpArm(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localArchiveEditable("iar-ewp-arm", "9.32", "/path/iar")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	out, err := api.EditableRemove(argsMap)
	require.NoError(t, err)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "iar-ewp-arm", got[0].Id)
}

// Test Case: verifies successful unregister for a single archive package (simplicity-commander).
func TestCore_EditableRemove_Archive_Success_SimplicityCommander(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localArchiveEditable("simplicity-commander", "1.23.0", "/path/sc")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"simplicity-commander/1.23.0"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: verifies successful unregister for two archive refs in one call.
func TestCore_EditableRemove_Archive_Success_MultiRef(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	a := localArchiveEditable("iar-ewp-arm", "9.32", slttestlib.TempDir(t))
	b := localArchiveEditable("simplicity-commander", "1.23.0", slttestlib.TempDir(t))
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{a, b})
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32", "simplicity-commander/1.23.0"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	out, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 2)
	sortLocalPkgsByID(got)
	assert.Equal(t, []string{"iar-ewp-arm", "simplicity-commander"}, []string{got[0].Id, got[1].Id})
}

// --- Conan success ---

// Test Case: verifies successful conan unregister for bluetooth_mesh with engine API returning packages (apack valid JSON outcome).
func TestCore_EditableRemove_Conan_Success_BluetoothMesh(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	path := "/path/bluetooth_mesh"
	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", path)
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	ret := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "bluetooth_mesh",
			Version:       "11.0.0-alpha.2",
			InstallerType: metadata.ConanEngine,
		},
		Path:     path,
		Editable: true,
	}}
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs").Return(ret, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: verifies successful conan unregister for bluetooth_le_host.
func TestCore_EditableRemove_Conan_Success_BluetoothLeHost(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	path := "/path/ble_host"
	pkg := localConanEditable("bluetooth_le_host", "4.0.0", path)
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	ret := []metadata.LocalPackage{{Package: pkg.Package, Path: path, Editable: true}}
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_le_host/4.0.0@silabs").Return(ret, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_le_host/4.0.0"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: verifies two conan refs produce quoted semicolon ref string for EditableRemove API.
func TestCore_EditableRemove_Conan_Success_MultiRefQuotedRefs(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	p1 := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/m")
	p2 := localConanEditable("bluetooth_le_host", "4.0.0", "/h")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{p1, p2})

	wantRefs := `"bluetooth_mesh/11.0.0-alpha.2@silabs;bluetooth_le_host/4.0.0@silabs"`
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove(wantRefs).Return([]metadata.LocalPackage{p1, p2}, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2", "bluetooth_le_host/4.0.0"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: verifies star removes all editable packages when multiple engines are present.
func TestCore_EditableRemove_Wildcard_AllEditablePkgs(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	a := localArchiveEditable("iar-ewp-arm", "9.32", "/a")
	c := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/c")
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{a, c}, nil)

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs").Return([]metadata.LocalPackage{c}, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"*"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: verifies star with engine filter only unregisters conan packages.
func TestCore_EditableRemove_Wildcard_EngineFilterConan(t *testing.T) {
	home := slttestlib.FakeHome(t)
	slttestlib.SeedSilabsLayout(t, home)
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	a := localArchiveEditable("iar-ewp-arm", "9.32", "/a")
	c := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/c")
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{a, c}, nil)

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs").Return([]metadata.LocalPackage{c}, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"*"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = metadata.ConanEngine

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// --- Conan engine errors (aligned with apack unregister tests) ---

// Test Case: verifies aggregated error when conan EditableRemove returns conan.exe cmd execution failure.
func TestCore_EditableRemove_Conan_ErrEngineEditableRemoveExecFailed(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove(gomock.Any()).Return(nil, errors.New("exec failed")).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "'editable remove' command failed with errors")
	assert.Contains(t, err.Error(), "exec failed")
}

// Test Case: verifies aggregated error when conan EditableRemove returns parse error (stdout invalid JSON).
func TestCore_EditableRemove_Conan_ErrParseApackResponse(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	apackErr := errors.New("failed to parse apack response for command 'EditableRemove'. error: trailing comma")
	enginesAPIMockConan.EXPECT().EditableRemove(gomock.Any()).Return(nil, apackErr).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse apack response")
}

// Test Case: verifies aggregated error when stderr indicates remove failure (apack-shaped message).
func TestCore_EditableRemove_Conan_ErrRemovePackageStderr(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	engErr := errors.New("Progress::Failure! failed to remove package: Unable to remove")
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove(gomock.Any()).Return(nil, engErr).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to remove package")
}

// Test Case: verifies aggregated error for empty stdout and stderr responses.
func TestCore_EditableRemove_Conan_ErrEmptyStdoutStderr(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	engErr := errors.New("EditableRemove command result is unknown. Reason: empty stdout & stderr responses")
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove(gomock.Any()).Return(nil, engErr).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty stdout & stderr responses")
}

// Test Case: verifies aggregated error when apack returns nil response.
func TestCore_EditableRemove_Conan_ErrResponseNil(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	engErr := errors.New("EditableRemove command response was nil")
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove(gomock.Any()).Return(nil, engErr).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "response was nil")
}

// Test Case: verifies aggregated error when unregister output has no JSON array.
func TestCore_EditableRemove_Conan_ErrStdoutNoJsonArray(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	engErr := errors.New("failed to find start of JSON in 'EditableRemove' command output. Reason: no '[' found")
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove(gomock.Any()).Return(nil, engErr).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no '[' found")
}

// Test Case: verifies fatal error when GetEngines fails for conan unregister.
func TestCore_EditableRemove_Conan_ErrGetEngines(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return(nil, errors.New("get engines failed")).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "get engines failed")
}

// Test Case: verifies fatal error when no engine info is returned.
func TestCore_EditableRemove_Conan_ErrNoEngineInfo(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{}, nil).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no engines info found for engine: conan")
}

// Test Case: verifies fatal error when multiple conan engines are returned.
func TestCore_EditableRemove_Conan_ErrMultipleEngineInfos(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	dup := []enginesapi.EngineInfo{
		{API: enginesAPIMockConan, Name: metadata.ConanEngine},
		{API: enginesAPIMockConan, Name: metadata.ConanEngine},
	}
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return(dup, nil).Times(1)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "found multiple 'conan' engines")
}

// Test Case: verifies EditableRemove fails when SaveLocals fails after successful engine steps.
func TestCore_EditableRemove_ErrSaveLocals(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	pkg := localArchiveEditable("iar-ewp-arm", "9.32", slttestlib.TempDir(t))
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(errors.New("save locals failed"))
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "save locals failed")
}

// Test Case: verifies conan EditableRemove returning empty slice and nil error leaves locals unchanged (no packages removed).
func TestCore_EditableRemove_Conan_Success_EmptyResultDoesNotRemove(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/p")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs").Return([]metadata.LocalPackage{}, nil).Times(1)

	var saved []metadata.LocalPackage
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Do(func(pkgs []metadata.LocalPackage) { saved = pkgs }).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
	require.Len(t, saved, 1)
	assert.Equal(t, "bluetooth_mesh", saved[0].Id)
}

// Test Case: verifies unknown ref is skipped while a editable conan ref still unregisters.
func TestCore_EditableRemove_MixedUnknownRefAndEditableConan(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	mesh := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/m")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{mesh})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs").Return([]metadata.LocalPackage{mesh}, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"nonexistent-pkg/1.0.0", "bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: a qualified Conan ref is recognized when another requested ref is missing.
func TestCore_EditableRemove_QualifiedRefWithUnknownRef(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)

	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/m")
	pkg.Reference = "bluetooth_mesh/11.0.0-alpha.2@silabs/2026-12"
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs/2026-12").Return([]metadata.LocalPackage{pkg}, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"missing/1.0.0", "bluetooth_mesh/11.0.0-alpha.2@silabs/2026-12"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: removing one editable channel variant preserves another variant and installed row.
func TestCore_EditableRemove_QualifiedRefRemovesOnlySelectedEditableVariant(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	selected := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/editable/2026-12")
	selected.Reference = "bluetooth_mesh/11.0.0-alpha.2@silabs/2026-12"
	otherVariant := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/editable/lts")
	otherVariant.Reference = "bluetooth_mesh/11.0.0-alpha.2@silabs/sisdk_2025.12"
	installed := metadata.LocalPackage{
		Package: metadata.Package{
			Id: "bluetooth_mesh", Version: "11.0.0-alpha.2", InstallerType: metadata.ConanEngine,
			Reference: "bluetooth_mesh/11.0.0-alpha.2@silabs/2026-12",
		},
		Path: "/conan/cache/2026-12",
	}
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{selected, otherVariant, installed})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs/2026-12").Return([]metadata.LocalPackage{selected}, nil).Times(1)

	var saved []metadata.LocalPackage
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Do(func(pkgs []metadata.LocalPackage) {
		saved = append([]metadata.LocalPackage(nil), pkgs...)
	}).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2@silabs/2026-12"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
	require.Len(t, saved, 2)
	assert.Equal(t, "/editable/lts", saved[0].Path)
	assert.Equal(t, "/conan/cache/2026-12", saved[1].Path)
}

// Test Case: verifies explicit archive ref still unregisters when ArgEngine is conan (engine filter applies only to wildcard).
func TestCore_EditableRemove_NonWildcard_ArgEngineConanStillEditableRemovesArchive(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	pkg := localArchiveEditable("iar-ewp-arm", "9.32", slttestlib.TempDir(t))
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = metadata.ConanEngine

	_, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
}

// Test Case: verifies JSON success output applies UNC conversion when UseUnc is true (conan path) on Windows.
func TestCore_EditableRemove_Conan_Success_UseUncJson(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("TestCore_EditableRemove_Conan_Success_UseUncJson only runs on Windows")
	}

	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()

	pkgPath := os.TempDir()
	uncPrefix := "\\\\?\\"
	uncPath := uncPrefix + pkgPath
	pkg := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", pkgPath)
	// pkgPath exists, so SyncTools keeps this row instead of pruning it. Isolate SltDir so the
	// resulting tools.json stays in this test's temp dir and cannot be read back by later tests.
	isolatedSltDir := createIsolatedSltDir(t)
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(createIsolatedSltDir(t))
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(isolatedSltDir)
	mockUtilAPI.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(useUnc bool, p string) string {
			if useUnc && strings.HasPrefix(p, uncPrefix) {
				return uncPath
			}
			return util.NewUtilAPI().ConvertToFromUnc(useUnc, p)
		})
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})

	ret := []metadata.LocalPackage{{
		Package:  pkg.Package,
		Path:     uncPath,
		Editable: true,
	}}
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs").Return(ret, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = true
	argsMap[metadata.ArgEngine] = ""

	out, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	assert.Equal(t, uncPath, got[0].Path)
}

// Test Case: verifies explicit archive and conan refs together produce both engine paths.
func TestCore_EditableRemove_MixedArchiveAndConanRefs_Success(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	// EditableRemove resolves refs through doLocate, which merges tools.json over local.json.
	// Isolate SltDir so a tools.json left by another test cannot shadow these locals.
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	a := localArchiveEditable("iar-ewp-arm", "9.32", "/a")
	c := localConanEditable("bluetooth_mesh", "11.0.0-alpha.2", "/c")
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{a, c})

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableRemove("bluetooth_mesh/11.0.0-alpha.2@silabs").Return([]metadata.LocalPackage{c}, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableRemoveAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32", "bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	out, err := api.EditableRemove(argsMap)
	require.NoError(t, err)
	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 2)
	ids := []string{got[0].Id, got[1].Id}
	sort.Strings(ids)
	assert.Equal(t, []string{"bluetooth_mesh", "iar-ewp-arm"}, ids)
}

// Test Case: verifies CreateApackRegistry failure after sync is reported when using mock apack API.
func TestCore_EditableRemove_ErrCreateApackRegistry(t *testing.T) {
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	pkg := localArchiveEditable("iar-ewp-arm", "9.32", slttestlib.TempDir(t))
	expectEditableRemoveReadLocals(t, []metadata.LocalPackage{pkg})
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)

	apackMock := mockApack.NewMockApackAPI(ctrl)
	apackMock.EXPECT().CreateApackRegistry(gomock.Any()).Return(nil, errors.New("registry update failed")).Times(1)
	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apackMock)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	_, err := api.EditableRemove(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "registry update failed")
}
