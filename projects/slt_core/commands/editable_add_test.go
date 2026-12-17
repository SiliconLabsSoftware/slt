/*******************************************************************************
 * @file
 * @brief Tests registration of editable package references and their local paths.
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
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	mockAssets "slt/slt_libs/mocks/assets"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

// editableAddOutDTO maps JSON lines in conan editable add stdout fixtures (packageType vs installerType).
type editableAddOutDTO struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	Path        string `json:"path"`
	Ref         string `json:"ref"`
	PackageType string `json:"packageType"`
	Remote      string `json:"remote"`
}

// jsonPayloadAfterLastProgressDone returns the trimmed text after the last line containing Progress::DONE.
func jsonPayloadAfterLastProgressDone(stdout string) (string, error) {
	lines := strings.Split(stdout, "\n")
	lastIdx := -1
	for i, line := range lines {
		if strings.Contains(line, "Progress::DONE") {
			lastIdx = i
		}
	}
	if lastIdx == -1 {
		return "", errors.New("no Progress::DONE in fixture")
	}
	rest := strings.Join(lines[lastIdx+1:], "\n")
	return strings.TrimSpace(rest), nil
}

// localPackagesFromEditableAddFixture parses the JSON array tail of a conan register stdout fixture into LocalPackages.
func localPackagesFromEditableAddFixture(stdout string, overridePath string) ([]metadata.LocalPackage, error) {
	jsonStr, err := jsonPayloadAfterLastProgressDone(stdout)
	if err != nil {
		return nil, err
	}
	var dtos []editableAddOutDTO
	if err := json.Unmarshal([]byte(jsonStr), &dtos); err != nil {
		return nil, err
	}
	out := make([]metadata.LocalPackage, len(dtos))
	for i, d := range dtos {
		p := d.Path
		if overridePath != "" {
			p = overridePath
		}
		out[i] = metadata.LocalPackage{
			Package: metadata.Package{
				Id:            d.ID,
				Version:       d.Version,
				InstallerType: d.PackageType,
				PackageType:   d.PackageType,
				Reference:     d.Ref,
			},
			Path:     p,
			Editable: true,
		}
	}
	return out, nil
}

// createIsolatedSltDir returns a temp SltDir with an isolated tools.json parent directory.
// Use for register tests that invoke SyncTools to avoid flaky shared-file access on Windows.
func createIsolatedSltDir(t *testing.T) string {
	t.Helper()
	silabsDir := slttestlib.TempDir(t)
	sltDir := filepath.Join(silabsDir, "slt")
	require.NoError(t, os.MkdirAll(sltDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(silabsDir, "tools.json"), []byte("{}"), 0o644))
	return sltDir
}

// setupEditableAddCoreMocksCommon configures util and assets for EditableAdd() paths that may reach save/sync.
func setupEditableAddCoreMocksCommon(t *testing.T, sltDir ...string) {
	t.Helper()
	dir := mockSltDir
	if len(sltDir) > 0 {
		dir = sltDir[0]
	}
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(dir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(dir)
	mockUtilAPI.EXPECT().GetConfigVal("checkCrossBoundary").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().GetConfigVal("useUnc").AnyTimes().Return("true", nil)
	mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
}

// setupEditableAddCoreMocks configures util and assets for EditableAdd() paths that may reach save/sync (after initMocks).
// Callers add ReadLocals and SaveLocals via registerDefaultReadLocalsAndSave or custom expectations.
func setupEditableAddCoreMocks(t *testing.T, sltDir ...string) {
	t.Helper()
	setupEditableAddCoreMocksCommon(t, sltDir...)
	mockUtilAPI.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(useUnc bool, p string) string {
			return util.NewUtilAPI().ConvertToFromUnc(useUnc, p)
		})
}

func createTestConanPackageDir(t *testing.T) string {
	dir := slttestlib.TempDir(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "conanfile.py"), []byte("# test\n"), 0o644))
	return dir
}

// setupEditableAddReadLocalsMockTest wires ReadLocals for successful register tests.
func setupEditableAddReadLocalsMockTest() {
	// EditableAdd() makes 2 calls to ReadLocals:
	// 1) startAsyncReadOfLocalPackages()
	// 2) indirectly via doLocate() in checkIfPackageAlreadyRegistered()
	mockUtilAPI.EXPECT().ReadLocals().MinTimes(1).Return([]metadata.LocalPackage{}, nil)
}

func rebuildEditableAddAPI() {
	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, mockUtilAPI, apack.NewApackAPI())
}

// Test Case: verifies EditableAdd fails when no package id is provided.
func TestCore_EditableAdd_ErrNoRef(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{}
	argsMap[metadata.ArgFileName] = slttestlib.TempDir(t)
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no 'id' package reference supplied")
}

// Test Case: verifies EditableAdd rejects more than one id.
func TestCore_EditableAdd_ErrMultipleRefs(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2", "bluetooth_mesh/11.0.0-alpha.3"}
	argsMap[metadata.ArgFileName] = slttestlib.TempDir(t)
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "multiple 'id' package references")
}

// Test Case: verifies type checking for ref argument.
func TestCore_EditableAdd_ErrWrongTypeRef(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = "not-a-slice" // should be []string
	argsMap[metadata.ArgFileName] = slttestlib.TempDir(t)
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ref parameter of wrong type")
}

// Test Case: verifies type checking for path argument.
func TestCore_EditableAdd_ErrWrongTypeFileName(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/1.0.0"}
	argsMap[metadata.ArgFileName] = 123 // should be string with path
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "fileName parameter of wrong type")
}

// Test Case: verifies type checking for json flag.
func TestCore_EditableAdd_ErrWrongTypeJson(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/1.0.0"}
	argsMap[metadata.ArgFileName] = slttestlib.TempDir(t)
	argsMap[metadata.ArgJsonOutput] = "true" // should be bool
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "json parameter of wrong type")
}

// Test Case: verifies type checking for useUnc flag.
func TestCore_EditableAdd_ErrWrongTypeUseUnc(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/1.0.0"}
	argsMap[metadata.ArgFileName] = slttestlib.TempDir(t)
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = "no" // should be bool
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "useUnc parameter of wrong type")
}

// Test Case: verifies type checking for engine argument.
func TestCore_EditableAdd_ErrWrongTypeEngine(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/1.0.0"}
	argsMap[metadata.ArgFileName] = slttestlib.TempDir(t)
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = []string{"conan"}

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "engine parameter of wrong type")
}

// Test Case: verifies EditableAdd fails when package path is empty.
func TestCore_EditableAdd_ErrEmptyPackagePath(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Build args map for EditableAdd.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/1.0.0"}
	argsMap[metadata.ArgFileName] = "" // should be string with path
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "package path is empty")
}

// Test Case: verifies failure when local store cannot be read for duplicate check.
func TestCore_EditableAdd_ErrReadLocals(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	// Duplicate check calls ReadLocals; fail before any manifest or engine work.
	mockUtilAPI.EXPECT().ReadLocals().AnyTimes().Return(nil, errors.New("read locals failed"))
	rebuildEditableAddAPI()

	tmpDir := slttestlib.TempDir(t)
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = tmpDir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read locals failed")
}

// Test Case: verifies EditableAdd propagates manifest sync errors.
func TestCore_EditableAdd_ErrReadManifest(t *testing.T) {
	// Minimal assets/util/manager mocks; manifest sync fails immediately.
	restore := withNoBootstrap()
	defer restore()

	prepareObjects()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pkgPath := slttestlib.TempDir(t)
	errMsg := "readManifest failure"

	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("", errors.New(errMsg))
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return("", errors.New(errMsg))

	mockU := mockUtil.NewMockUtilAPI(ctrl)
	mockU.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	mockU.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockU.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	mockU.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	mockU.EXPECT().ConvertToFromUnc(false, pkgPath).AnyTimes().Return(pkgPath)

	engMgr := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engMgr.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engMgr, mockU, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return nil, errors.New(errMsg)
	}

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = pkgPath
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := core.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), errMsg, err.Error())
}

// Test Case: verifies error when engine manager cannot resolve conan engine.
func TestCore_EditableAdd_ErrGetEngines(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()
	errMsg := "get engines failed"
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return(nil, errors.New(errMsg)).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), errMsg)
}

// Test Case: verifies error when no engines info found for engine.
func TestCore_EditableAdd_ErrNoEngineInfo(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{}, nil).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no engines info found for engine: conan")
}

// Test Case: verifies EditableAdd fails when more than one engine matches.
func TestCore_EditableAdd_ErrMultipleEngineInfos(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	multipleEngines := []enginesapi.EngineInfo{
		{API: enginesAPIMockConan, Name: "conan"},
		{API: enginesAPIMockConan, Name: "conan"},
	}
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return(multipleEngines, nil).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "found multiple 'conan' engines")
}

// Test Case: verifies EditableAdd propagates errors from the conan engine EditableAdd API.
func TestCore_EditableAdd_Conan_ErrEngineEditableAdd(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	errMsg := "conan register failed"
	regErr := errors.New(errMsg)
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(nil, regErr).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), errMsg)
}

// TestCore_EditableAdd_ErrSaveLocals verifies EditableAdd fails when persisting locals fails after a successful engine register.
func TestCore_EditableAdd_ErrSaveLocals(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	// trigger save locals failure
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Return(errors.New("save locals failed")).Times(1)

	// set up conan engine mock
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)

	// set up return output from conan EditableAdd() function mock
	dir := createTestConanPackageDir(t)
	pkgs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "bluetooth_mesh",
			Version:       "11.0.0-alpha.2",
			InstallerType: metadata.ConanEngine,
			Reference:     "bluetooth_mesh/11.0.0-alpha.2@silabs",
		},
		Path:     dir,
		Editable: true,
	}}
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(pkgs, nil).Times(1)

	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "save locals failed")
}

// Test Case: verifies archive registration fails when ref cannot be parsed.
func TestCore_EditableAdd_ErrInvalidArchiveRef(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()
	rebuildEditableAddAPI()

	tmpDir := slttestlib.TempDir(t)
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2/invalid"}
	argsMap[metadata.ArgFileName] = tmpDir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "EditableAdd cmd failed to parse package ID")
}

// Test Case: verifies early return when the package is already in local.json.
func TestCore_EditableAdd_AlreadyRegistered(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()

	// configure mock to return existing package from local.json
	mockUtilAPI.EXPECT().SltDir().AnyTimes().Return(mockSltDir)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	existingPackage := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "iar-ewp-arm",
			Version:       "9.32",
			InstallerType: metadata.ArchiveEngine,
		},
		Path: slttestlib.TempDir(t),
	}
	mockUtilAPI.EXPECT().ConvertToFromUnc(false, existingPackage.Path).AnyTimes().Return(existingPackage.Path)
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{existingPackage}, nil)
	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgFileName] = existingPackage.Path
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and capture output.
	out, err := api.EditableAdd(argsMap)
	require.NoError(t, err)
	assert.Empty(t, out, "output should be empty")
}

// Test Case: verifies successful archive registration for IAR toolchain.
func TestCore_EditableAdd_Archive_Success_IarEwpArm(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)

	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))
	setupEditableAddReadLocalsMockTest()
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableAddAPI()

	tmpDir := slttestlib.TempDir(t)
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgFileName] = tmpDir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap["type"] = metadata.PackageTypeToolchain
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and capture output.
	out, err := api.EditableAdd(argsMap)
	require.NoError(t, err)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "iar-ewp-arm", got[0].Id)
	assert.Equal(t, "9.32", got[0].Version)
	assert.Equal(t, tmpDir, got[0].Path)
	assert.True(t, got[0].Editable)
}

// Test Case: verifies successful archive registration for simplicity-commander.
func TestCore_EditableAdd_Archive_Success_SimplicityCommander(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))
	setupEditableAddReadLocalsMockTest()
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableAddAPI()

	tmpDir := slttestlib.TempDir(t)
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"simplicity-commander/1.23.0"}
	argsMap[metadata.ArgFileName] = tmpDir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// no package type argument provided, so infer type from manifest
	// add a manifest.json with the package the test needs to the test manifest directory
	manifestContent := `[    
		{
			"id": "simplicity-commander",
        	"installerType": "archive",
			"packageType": "apack",
			"label": "Simplicity Commander",
			"version": "1.23.0",
			"archives": []
		}
	]`
	require.NoError(t, os.WriteFile(filepath.Join(manifestDir, "manifest2.json"), []byte(manifestContent), 0o644))

	// Invoke EditableAdd and capture output.
	out, err := api.EditableAdd(argsMap)
	require.NoError(t, err)

	// verify the output
	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "simplicity-commander", got[0].Id)
	assert.Equal(t, "1.23.0", got[0].Version)
	assert.Equal(t, tmpDir, got[0].Path)
	assert.Equal(t, metadata.PackageTypeApack, got[0].PackageType)

	// clean up - remove the manifest.json we added
	require.NoError(t, os.Remove(filepath.Join(manifestDir, "manifest2.json")))
}

// Test Case: verifies conan registers one package successfully.
func TestCore_EditableAdd_Conan_Success_SinglePackage(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))
	setupEditableAddReadLocalsMockTest()
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)

	// set up return output from conan EditableAdd() function mock
	dir := createTestConanPackageDir(t)

	pkgs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "bluetooth_mesh",
			Version:       "11.0.0-alpha.2",
			InstallerType: metadata.ConanEngine,
			Reference:     "bluetooth_mesh/11.0.0-alpha.2@silabs",
		},
		Path:     dir,
		Editable: true,
	}}
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(pkgs, nil).Times(1)

	// set up conan engine mock
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)

	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and capture output.
	out, err := api.EditableAdd(argsMap)
	require.NoError(t, err)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "bluetooth_mesh", got[0].Id)
	assert.Equal(t, dir, got[0].Path)
}

// Test Case: verifies EditableAdd fails when the Conan engine returns an error along with an empty package list.
func TestCore_EditableAdd_Conan_Error_EmptyArray(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	dir := createTestConanPackageDir(t)

	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)
	errMsg := "zero packages registered. check log file for errors"
	enginesAPIMockConan.EXPECT().EditableAdd("blah/11.0.0-alpha.2", dir).Return([]metadata.LocalPackage{}, errors.New(errMsg)).Times(1)
	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and capture output.
	out, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), errMsg)

	assert.Empty(t, out, "output should be empty")

}

// Test Case: verifies error when engine returns malformed JSON
func TestCore_EditableAdd_Conan_Error_OutputMalformedJson(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	parseErr := "malformed json output"
	apackParseErr := fmt.Errorf("failed to parse apack response for command 'EditableAdd'. error: %v", parseErr)

	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(nil, apackParseErr).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse apack response for command 'EditableAdd'")
}

// Test Case: verifies error when engine output is missing JSON array
func TestCore_EditableAdd_Conan_Error_OutputMissingJsonArray(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	errMsg := "failed to find start of JSON in 'EditableAdd' command output. Reason: no '[' found"
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(nil, errors.New(errMsg)).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no '[' found")
}

// Test Case: verifies error when editable package not added by engine
func TestCore_EditableAdd_Conan_Failure_EditablePackageNotAdded(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	//stderrFixture := slttestlib.GetEditableAdd_Conan_Error_Stderr_Failure_EditablePackageNotAdded()
	cause := `Progress::Initialize Conan Home directory
Progress::Failure! Editable package not added
Progress::DONE
Error: failed to load package conanfile. Reason: Cannot resolve dependencies.`
	engineErr := fmt.Errorf("EditableAdd command failed to add package. %s", cause)

	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(nil, engineErr).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and inspect the outcome.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "EditableAdd command failed to add package")
	assert.Contains(t, err.Error(), "Failure! Editable package not added")
}

// Test Case: verifies error when empty stdout/stderr responses.
func TestCore_EditableAdd_Conan_Error_EmptyStdoutAndStderr(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	emptyOutErr := errors.New("EditableAdd command result is unknown. Reason: empty stdout & stderr responses")
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(nil, emptyOutErr).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	// Build args: conan path with conanfile.py.
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/1.0.0"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and expect the apack-shaped error.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty stdout & stderr responses")
}

// Test Case: verifies error when nil RunEngine response.
func TestCore_EditableAdd_Conan_Error_ResponseNil(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	nilRespErr := errors.New("no results returned for package")
	enginesManagerAPIMock.EXPECT().GetEngines("conan", gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: "conan",
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(nil, nilRespErr).Times(1)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and expect nil-response error text from apack EditableAdd.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no results returned for package")
}

// Test Case: verifies EditableAdd returns immediately when the core lock cannot be acquired.
func TestCore_EditableAdd_ErrLockCore(t *testing.T) {
	// Baseline mocks and API wired to test doubles.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Force lock acquisition to fail without invoking the rest of EditableAdd().
	core := api.(*Core)
	origLock := core.lockCoreFn
	core.lockCoreFn = doLockCoreErrorTest
	t.Cleanup(func() { core.lockCoreFn = origLock })

	// Minimal arguments; lock runs before argument validation.
	clearArgs(argsMap)
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.EqualError(t, err, "lock core error")
}

// Test Case: verifies EditableAdd fails when a relative package path resolves but does not exist on disk.
func TestCore_EditableAdd_ErrRelativePathNotExist(t *testing.T) {
	// Baseline mocks.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	rebuildEditableAddAPI()

	// Relative path that filepath.Abs can resolve but nothing creates at that location.
	relMissing := filepath.Join(".", "register_rel_missing_"+strings.ReplaceAll(t.Name(), "/", "_"))
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/1.0.0"}
	argsMap[metadata.ArgFileName] = relMissing
	argsMap[metadata.ArgJsonOutput] = false
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Expect path resolution error from extractPackagePathFromArgs.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path does not exist")
}

// Test Case: verifies EditableAdd fails after the engine returns success with zero packages, triggering saveRegisteredPackagesAndSyncTools guard.
func TestCore_EditableAdd_ErrZeroPackagesAfterEngineSuccess(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	dir := createTestConanPackageDir(t)

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd("pkg/11.0.0-alpha.2", dir).Return([]metadata.LocalPackage{}, nil).Times(1)
	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"pkg/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and expect the zero-results guard in saveRegisteredPackagesAndSyncTools.
	out, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "zero packages registered")
	assert.Empty(t, out)
}

// Test Case: verifies EditableAdd fails when the engine returns neither packages nor a concrete error (nil, nil).
func TestCore_EditableAdd_ErrNilResultsFromEngine(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	dir := createTestConanPackageDir(t)

	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd("blah/11.0.0-alpha.2", dir).Return(nil, nil).Times(1)
	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Invoke EditableAdd and expect executeEditableAddCommandByEngine unexpected-state error.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no results returned")
}

// Test Case: verifies EditableAdd fails when the async ReadLocals used during save returns an error after duplicate-check ReadLocals succeeds.
func TestCore_EditableAdd_ErrAsyncReadLocals(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))

	// First ReadLocals: synchronous path for checkIfPackageAlreadyRegistered; second: async goroutine.
	const asyncReadErr = "async read locals failed"
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{}, nil)
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(nil, errors.New(asyncReadErr))

	dir := createTestConanPackageDir(t)
	pkgs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "bluetooth_mesh",
			Version:       "11.0.0-alpha.2",
			InstallerType: metadata.ConanEngine,
			Reference:     "bluetooth_mesh/11.0.0-alpha.2@silabs",
		},
		Path:     dir,
		Editable: true,
	}}
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(pkgs, nil).Times(1)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)

	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = ""

	// Engine succeeds but save path merges async ReadLocals failure.
	_, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to save local and sync tools")
	assert.Contains(t, err.Error(), asyncReadErr)
}

// Test Case: verifies successful Conan registration JSON output applies UNC conversion when UseUnc is true.
func TestCore_EditableAdd_Conan_Success_UseUncJson(t *testing.T) {
	// only run on Windows
	if runtime.GOOS != "windows" {
		t.Skip("TestCore_EditableAdd_Conan_Success_UseUncJson only runs on Windows")
	}

	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()

	dir := createTestConanPackageDir(t)
	uncPath := "\\\\?\\" + dir
	setupEditableAddCoreMocksCommon(t, createIsolatedSltDir(t))
	setupEditableAddReadLocalsMockTest()
	mockUtilAPI.EXPECT().ConvertToFromUnc(true, gomock.Any()).Times(1).Return(uncPath)
	mockUtilAPI.EXPECT().ConvertToFromUnc(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(useUnc bool, p string) string {
			return util.NewUtilAPI().ConvertToFromUnc(useUnc, p)
		})
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)

	pkgs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "bluetooth_mesh",
			Version:       "11.0.0-alpha.2",
			InstallerType: metadata.ConanEngine,
			Reference:     "bluetooth_mesh/11.0.0-alpha.2@silabs",
		},
		Path:     dir,
		Editable: true,
	}}
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	enginesAPIMockConan.EXPECT().EditableAdd(gomock.Any(), gomock.Any()).Return(pkgs, nil).Times(1)

	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"bluetooth_mesh/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = true
	argsMap[metadata.ArgEngine] = ""

	// Success path: JSON should reflect UNC path from ConvertToFromUnc(true, ...).
	out, err := api.EditableAdd(argsMap)
	require.NoError(t, err)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	assert.Equal(t, uncPath, got[0].Path)
}

// Test Case: verifies user-specified archive engine registers via the archive path even when the directory looks like an editable Conan package.
func TestCore_EditableAdd_OverrideEngineArchive_OnConanDir(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t, createIsolatedSltDir(t))
	setupEditableAddReadLocalsMockTest()
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	rebuildEditableAddAPI()

	dir := createTestConanPackageDir(t)
	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"iar-ewp-arm/9.32"}
	argsMap[metadata.ArgFileName] = dir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = metadata.ArchiveEngine

	// No GetEngines: archive branch builds LocalPackage from ref and path.
	out, err := api.EditableAdd(argsMap)
	require.NoError(t, err)

	var got []metadata.LocalPackage
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)
	assert.Equal(t, "iar-ewp-arm", got[0].Id)
	assert.Equal(t, "9.32", got[0].Version)
	assert.Equal(t, dir, got[0].Path)
	assert.Equal(t, metadata.ArchiveEngine, got[0].InstallerType)
}

// Test Case: verifies user-specified conan engine forces the Conan register path even when the directory is not a Conan layout.
func TestCore_EditableAdd_OverrideEngineConan_OnArchiveDir(t *testing.T) {
	// Load paths and mock controller baseline.
	prepareObjects()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	setupEditableAddCoreMocks(t)
	setupEditableAddReadLocalsMockTest()

	plainDir := slttestlib.TempDir(t)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockConan,
		Name: metadata.ConanEngine,
	}}, nil).Times(1)
	errMsg := "ERROR: Conanfile not found at path: " + plainDir
	enginesAPIMockConan.EXPECT().EditableAdd("blah/11.0.0-alpha.2", plainDir).Return(nil, errors.New(errMsg)).Times(1)

	rebuildEditableAddAPI()

	clearArgs(argsMap)
	argsMap[metadata.ArgRef] = []string{"blah/11.0.0-alpha.2"}
	argsMap[metadata.ArgFileName] = plainDir
	argsMap[metadata.ArgJsonOutput] = true
	argsMap[metadata.UseUnc] = false
	argsMap[metadata.ArgEngine] = metadata.ConanEngine

	// Conan engine must be selected despite archive-style directory detection.
	out, err := api.EditableAdd(argsMap)
	require.Error(t, err)
	assert.Contains(t, err.Error(), errMsg)
	assert.Empty(t, out, "output should be empty when error occurs")

}

// Test Case: verifies error is returned when parsing ref fails
func TestCore_EditableAdd_ResolveEngineFromManifestIfUnknown_Error_MakeRefErr(t *testing.T) {

	selectedEngine := ""
	ref := "bluetooth_mesh/11.0.0-alpha.2/invalid"
	manifest := []metadata.Package{}

	engine, err := resolveEngineFromManifestIfUnknown(selectedEngine, ref, manifest)
	require.Empty(t, engine)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "wrong string to make ref")
}

// Test Case: verifies error is returned when parsing version fails in SearchManifestClosestPackage()
func TestCore_EditableAdd_ResolveEngineFromManifestIfUnknown_Error_ClosestPackageErr(t *testing.T) {

	selectedEngine := ""
	refWithInvalidVersion := "bluetooth_mesh/~11.0.a"
	manifest := []metadata.Package{}

	engine, err := resolveEngineFromManifestIfUnknown(selectedEngine, refWithInvalidVersion, manifest)
	require.Empty(t, engine)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found in the manifest")
}

// Test Case: verifies error is returned when parsing version fails in SearchManifestClosestPackage()
func TestCore_EditableAdd_ResolveEngineFromManifestIfUnknown_Success_EngineFound(t *testing.T) {

	selectedEngine := ""
	ref := "bluetooth_mesh/11.0.0"
	manifest := []metadata.Package{{
		Id:            "bluetooth_mesh",
		Version:       "8.0.0",
		InstallerType: metadata.ArchiveEngine, // older version released as archive
	},
		{
			Id:            "bluetooth_mesh",
			Version:       "10.0.0",
			InstallerType: metadata.ConanEngine, // latest version released as conan
		}}

	engine, err := resolveEngineFromManifestIfUnknown(selectedEngine, ref, manifest)
	assert.Equal(t, engine, "", engine)
	assert.Contains(t, err.Error(), "not found in the manifest", err.Error())
}

// Test Case: verifies error is returned when no engine is selected
func TestCore_EditableAdd_ExecuteEditableAddCommandByEngine_Error_NoEngine(t *testing.T) {

	selectedEngine := ""
	ref := "bluetooth_mesh/11.0.0-alpha.2"
	packagePath := os.TempDir() + "conanfile.py"
	packageType := "sdk"
	manifest := []metadata.Package{}

	results, err := core.executeEditableAddCommandByEngine(selectedEngine, ref, packagePath, packageType, manifest)
	require.Nil(t, results)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no engine selected for package")
}

// Test Case: verifies true is returned when path exists and is a Conan file
func TestCore_EditableAdd_IsEditableConanPackage_Success_ConanFile(t *testing.T) {
	conanDir := createTestConanPackageDir(t)

	conanFile := filepath.Join(conanDir, "conanfile.py")
	isEditable, err := isEditableConanPackage(conanFile)
	require.True(t, isEditable)
	require.NoError(t, err)
}

// Test Case: verifies false is returned when path exists and is a not Conan file
func TestCore_EditableAdd_IsEditableConanPackage_Success_NotConanFile(t *testing.T) {
	simplicityCommanderDir := slttestlib.TempDir(t)
	require.NoError(t, os.WriteFile(filepath.Join(simplicityCommanderDir, "commander.exe"), []byte("# test\n"), 0o644))

	commanderExe := filepath.Join(simplicityCommanderDir, "commander.exe")
	isEditable, err := isEditableConanPackage(commanderExe)
	require.False(t, isEditable)
	require.NoError(t, err)
}

// Test Case: verifies false and error are returned when path does not exists
func TestCore_EditableAdd_IsEditableConanPackage_Error_NotExist(t *testing.T) {
	// create path to non-existent file
	simplicitySdkDir := os.TempDir()
	sisdkConaFile := filepath.Join(simplicitySdkDir, "conanfile.txt")

	isEditable, err := isEditableConanPackage(sisdkConaFile)
	require.False(t, isEditable)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path does not exist.")
}

// Test Case: verifies false and error are returned when getting file info
func TestCore_EditableAdd_IsEditableConanPackage_Error_PermissionError(t *testing.T) {
	conanDir := filepath.Join(os.TempDir(), "conanfile.py")

	// override os.Stat function to return error
	originalFunc1 := coreEditableAddOsStatFunc
	defer func() { coreEditableAddOsStatFunc = originalFunc1 }()
	coreEditableAddOsStatFunc = func(string) (os.FileInfo, error) { return nil, os.ErrPermission }

	isEditable, err := isEditableConanPackage(conanDir)
	require.False(t, isEditable)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get path info")
}

// Test Case: verifies error is returned when path exists, but error getting file info
func TestCore_EditableAdd_PathInfo_ExistsPermissionError(t *testing.T) {
	conanDir := createTestConanPackageDir(t)

	// override os.Stat function to return error
	originalFunc1 := coreEditableAddOsStatFunc
	defer func() { coreEditableAddOsStatFunc = originalFunc1 }()
	coreEditableAddOsStatFunc = func(string) (os.FileInfo, error) { return nil, os.ErrPermission }

	exists, isDir, err := PathInfo(conanDir)
	require.False(t, exists)
	require.False(t, isDir)
	require.ErrorIs(t, err, os.ErrPermission)
}

/*
Test Case: verifies every execution path of resolvePackageType()
 1. user-supplied packageType is returned verbatim (no validation).
 2. invalid input: empty or malformed ref defaults to PackageTypeTools.
 3. manifest miss defaults to PackageTypeTools.
 4. manifest hit returns the matched package's PackageType
    (covered by commander/1.23.1 = apack and bluetooth_mesh/11.1.0.alpha.6 = sdk).
 5. when the manifest hit has an empty PackageType, the function falls back to
    checking <packagePath>/apack-link.json:
    - file present  -> PackageTypeApack
    - file absent   -> PackageTypeTools
    - PathInfo err  -> PackageTypeTools
    - empty path    -> PackageTypeTools
*/
func TestCore_EditableAdd_ResolvePackageType(t *testing.T) {
	manifest := []metadata.Package{
		{Id: "commander", Version: "1.23.1", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeApack},
		{Id: "bluetooth_mesh", Version: "11.1.0.alpha.6", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
		{Id: "no-type-pkg", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
	}

	tempDirWithApackLink := func(t *testing.T) string {
		t.Helper()
		d := slttestlib.TempDir(t)
		require.NoError(t, os.WriteFile(filepath.Join(d, "apack-link.json"), []byte("{}"), 0o644))
		return d
	}

	cases := []struct {
		name        string
		packageType string
		ref         string
		packagePath func(t *testing.T) string
		before      func(t *testing.T)
		expected    string
	}{
		{
			name:        "user_provided_override",
			packageType: "custom-type",
			ref:         "anything",
			expected:    "custom-type",
		},
		{
			name:     "invalid_input_empty_ref",
			ref:      "",
			expected: metadata.PackageTypeTools,
		},
		{
			name:     "invalid_input_malformed_ref",
			ref:      "a/b/c",
			expected: metadata.PackageTypeTools,
		},
		{
			name:     "manifest_miss_defaults_to_tools",
			ref:      "missing-pkg/9.9.9",
			expected: metadata.PackageTypeTools,
		},
		{
			name:     "manifest_hit_apack_commander",
			ref:      "commander/1.23.1",
			expected: metadata.PackageTypeApack,
		},
		{
			name:     "manifest_hit_sdk_bluetooth_mesh",
			ref:      "bluetooth_mesh/11.1.0.alpha.6",
			expected: metadata.PackageTypeSdk,
		},
		{
			name:        "apack_link_present_returns_apack",
			ref:         "no-type-pkg/1.0.0",
			packagePath: tempDirWithApackLink,
			expected:    metadata.PackageTypeApack,
		},
		{
			name:        "apack_link_absent_defaults_to_tools",
			ref:         "no-type-pkg/1.0.0",
			packagePath: func(t *testing.T) string { return slttestlib.TempDir(t) },
			expected:    metadata.PackageTypeTools,
		},
		{
			name:        "path_info_error_defaults_to_tools",
			ref:         "no-type-pkg/1.0.0",
			packagePath: func(t *testing.T) string { return "anything" },
			before: func(t *testing.T) {
				orig := coreEditableAddOsStatFunc
				t.Cleanup(func() { coreEditableAddOsStatFunc = orig })
				coreEditableAddOsStatFunc = func(string) (os.FileInfo, error) { return nil, os.ErrPermission }
			},
			expected: metadata.PackageTypeTools,
		},
		{
			name:     "empty_package_path_defaults_to_tools",
			ref:      "no-type-pkg/1.0.0",
			expected: metadata.PackageTypeTools,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.before != nil {
				tc.before(t)
			}
			pp := ""
			if tc.packagePath != nil {
				pp = tc.packagePath(t)
			}
			got := resolvePackageType(tc.packageType, tc.ref, manifest, pp)
			assert.Equal(t, tc.expected, got)
		})
	}
}
