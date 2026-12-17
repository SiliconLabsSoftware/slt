/*******************************************************************************
 * @file
 * @brief Tests shared recipe validation, manifest search, and remote selection.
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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/auth"
	"slt/slt_core/metadata"
	"slt/slt_core/shortcuts"
	enginesapi "slt/slt_engines/engines_api"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	mockApack "slt/slt_libs/mocks/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	settingspkg "slt/slt_libs/settings"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

// mockArchiveURLResponse builds a mock *metadata.SFResponse[metadata.ArchiveURLData] for getArchiveURLFn.
func mockArchiveURLResponse(url string) *metadata.SFResponse[metadata.ArchiveURLData] {
	return &metadata.SFResponse[metadata.ArchiveURLData]{
		Success: true,
		Message: "OK",
		Data:    metadata.ArchiveURLData{URL: url},
	}
}

type configuredMockUtil struct {
	*mockUtil.MockUtilAPI
	configuredValue string
	configuredOK    bool
	configuredErr   error
}

func (m *configuredMockUtil) GetConfiguredVal(param string) (string, bool, error) {
	return m.configuredValue, m.configuredOK, m.configuredErr
}

const pkgsExpectedStr = `
[
 {
  "id": "slc_cli",
  "installerType": "conan",
  "label": "SLC CLI",
  "version": "5.8.0-0",
  "conanRef": "slc_cli/5.8.0.0@silabs/slt-demo",
  "conanUser": "silabs",
  "conanChannel": "slt-demo"
 },
 {
  "id": "slc_cli",
  "installerType": "conan",
  "label": "SLC CLI",
  "version": "5.7.3-0",
  "conanRef": "slc_cli/5.7.3-0@silabs/slt-demo",
  "conanUser": "silabs",
  "conanChannel": "slt-demo"
 }
]
`

const versionsStr = `
[
 "5.8.0-0",
 "5.7.3-0"
]
`

const wrongJSON = `
[
	{
		"id": "slc_cli",
		"installerType": "conan",
		"label": "SLC CLI",
		"version": "5.8.0.0",
		"conanRef": "slc_cli/5.8.0.0@silabs/slt-demo",
		"conanUser": "silabs",
		"conanChannel": "slt-demo"
	}
]
`

var (
	localPkgsP2 = []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgC",
				InstallerType: "p2",
				Version:       "1.2.3",
			},
			Path: "pkgC path",
		},
		{
			Package: metadata.Package{
				Id:            "pkgD",
				InstallerType: "p2",
				Version:       "3.4.5",
			},
			Path: "pkgD path",
		},
	}

	depsConan = []metadata.Dependency{
		{
			Id:            "slc_cli",
			Version:       "0.0.3",
			InstallerType: metadata.ConanEngine,
			CrossBoundary: []metadata.Dependency{
				{
					Id:      "sdm",
					Version: "0.99.20",
				},
			},
		},
		{
			Id:            "zigbee",
			Version:       "3.2.0",
			InstallerType: metadata.ConanEngine,
		},
		{
			Id:            "matter",
			Version:       "1.2.3",
			InstallerType: metadata.ConanEngine,
		},
	}
	depsNoCrossBoundaries = []metadata.Dependency{
		{
			Id:            "slc_cli",
			Version:       "0.0.3",
			InstallerType: metadata.ConanEngine,
		},
		{
			Id:            "matter",
			Version:       "1.2.3",
			InstallerType: metadata.ConanEngine,
		},
		{
			Id:            "zigbee",
			Version:       "3.2.0",
			InstallerType: metadata.ConanEngine,
		},
	}
	localPkgsConan = []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "pkgA",
				InstallerType: "conan",
				Version:       "1.2.3",
				PackageType:   "test",
			},
			Path: "pkgA path",
		},
		{
			Package: metadata.Package{
				Id:            "pkgB",
				InstallerType: "conan",
				Version:       "3.4.5",
				PackageType:   "test",
			},
			Path: "pkgB path",
		},
	}

	api                     CoreAPI
	core                    Core
	systemMock              *mockUtil.MockSystemAPI
	assetsMock              *mockAssets.MockAssetsAPI
	manifestDir             string
	manifestRemotesFileName string
	manifestRemotesDir      string
	manifestFileName        string
	argsMap                 = Args{}
	filenameRecipe          string
	filenameRecipeP2        string
	filenameRecipePkg2      string
	filenameRecipeSystemPkg string
	filenameLockFile        string
	filenameToolsJson       string
	enginesAPIMockConan     *mockEnginesapi.MockEngineAPI
	enginesAPIMockArchive   *mockEnginesapi.MockEngineAPI
	enginesAPIMockP2        *mockEnginesapi.MockEngineAPI
	enginesManagerAPIMock   *mockEnginesapi.MockEngineManagerAPI
	mockUtilAPI             *mockUtil.MockUtilAPI
	mockSltDir              string
	workDir                 string
	pkgTypesFilename        string
	apackMock               *mockApack.MockApackAPI
)

// -------- Utility functions for testing

// Clears the entire args map just to be safe between different test cases, so we don't
// accidentally bleed test data from one to another.
func clearArgs(args Args) {
	for k := range args {
		delete(args, k)
	}
}

// NewCoreAPIExt constructor for testing
func NewCoreAPIExt(a assets.AssetsAPI, s util.SystemAPI, e enginesapi.EngineManagerAPI, u util.UtilAPI, apackAPI apack.ApackAPI) CoreAPI {
	return NewCoreExt(a, s, e, u, apackAPI)
}

// NewCoreExt func: similiar to NewCoreAPIExt, except this returns the actual object and not an API frontend. Intended for tests that may wish to test
// certain non-public API specific to functions defined on 'Core' in isolation.
func NewCoreExt(a assets.AssetsAPI, s util.SystemAPI, e enginesapi.EngineManagerAPI, u util.UtilAPI, apackAPI apack.ApackAPI) *Core {
	ret := Core{
		assets:        a,
		system:        s,
		engineManager: e,
		util:          u,
		apack:         apackAPI,
		progressInfo:  &metadata.ProgressInfo{},
	}
	ret.doInstallFn = ret.doInstall
	ret.doUninstallFn = ret.doUninstall
	ret.lockCoreFn = doLockCoreTest
	ret.syncSDKsFn = ret.syncSDKsUnlocked
	ret.recipeLockValidationFn = recipeLockValidation
	ret.isCancelled = atomic.Bool{}
	ret.cancelMutex = sync.Mutex{}
	ret.shortcutsManager = shortcuts.NewShortcutsManagerAPI(ret.system, ret.util)
	return &ret
}

// stubShortcutsManager is a no-op ShortcutsManagerAPI for tests that build Core
// without going through NewCoreExt and do not exercise shortcut behavior.
type stubShortcutsManager struct{}

func (stubShortcutsManager) UpdateInstalledShortcuts([]metadata.LocalPackage, []metadata.LocalPackage) error {
	return nil
}

func (stubShortcutsManager) RemoveAndUpdateShortcuts([]string, []metadata.LocalPackage) error {
	return nil
}

func (stubShortcutsManager) GetPackageShortcuts(*metadata.LocalPackage, string) []metadata.PackageShortcutConfig {
	return nil
}
func (stubShortcutsManager) PostCreateShortcuts([]metadata.LocalPackage) error {
	return nil
}
func (stubShortcutsManager) PostRemoveShortcuts([]metadata.LocalPackage) error {
	return nil
}
func (stubShortcutsManager) ReconcileInstallationShortcuts([]metadata.LocalPackage, []metadata.LocalPackage) error {
	return nil
}

func TestMain(m *testing.M) {

	slttestlib.BeginPackageTests()
	prepareObjects()
	// Unit tests must not load manifest sources from the developer's auth.json (restricted URLs).
	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) { return nil, nil }
	exitVal := m.Run()

	os.Remove("temp.txt")

	var err error
	workDir, err = os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	targetDir := filepath.Join(workDir, "../../slt_libs/mocks/data/recipe")
	lockFiles, err := filepath.Glob(targetDir + "/*.lock")
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	for _, f := range lockFiles {
		if filepath.Base(f) == "lock.lock" {
			continue
		}
		if err := os.Remove(f); err != nil {
			fmt.Println(err)
			os.Exit(-1)
		}
	}

	os.Remove(filepath.Join(workDir, "../../slt_libs/mocks/data/local.json"))
	os.Remove(filepath.Join(workDir, "../../slt_libs/mocks/tools.json"))
	err = os.Remove(filepath.Join(workDir, "../../slt_libs/mocks/tools.json.copy"))
	os.RemoveAll(filepath.Join(workDir, "../../slt_libs/mocks/data/recipe/autogen"))
	os.Remove(filepath.Join(targetDir, "user.slconf"))
	os.Remove(filepath.Join(workDir, "core.lock"))

	usr, err := user.Current()
	if err == nil {
		os.Remove(filepath.Join(usr.HomeDir, "Desktop", "pkgA-.lnk"))
	}

	os.Exit(exitVal)
}

func prepareObjects() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	mockSltDir = filepath.Join(wd, "../../slt_libs/mocks/data/")

	manifestFileName = filepath.Join(wd, "../../slt_libs/mocks/data/manifest/manifest.json")
	manifestDir = filepath.Dir(manifestFileName)
	manifestRemotesFileName = filepath.Join(wd, "../../slt_libs/mocks/data/remotes/conan-remotes.json")
	manifestRemotesDir = filepath.Join(wd, "../../slt_libs/mocks/data/remotes/conan-remotes.json")

	filenameRecipe = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/developer.slt")
	filenameRecipeP2 = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/developerP2.slt")
	filenameRecipePkg2 = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/pkg2.slt")
	filenameRecipeSystemPkg = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/system.slt")
	filenameLockFile = filepath.Join(wd, "../../slt_libs/mocks/data/recipe/lock.lock")
	pkgTypesFilename = filepath.Join(wd, "../../slt_libs/mocks/data/packages_types.json")
	filenameToolsJson = filepath.Join(wd, "../../slt_libs/mocks/data/tools.json")
}

// Initialises global variable mocks to reasonable defaults. This should be called at the beginning of every
// test, as it will reset any changes made by any previous tests that use said mocks.
// the mock controller is returned. When done so, clients should defer the 'Finish()' method to ensure mocks are
// always exercised. If a test has multiple test cases that all set different mock values, this should be called
// per test case to avoid mock expectations leaking between test to test.
func initMocks(t *testing.T) *gomock.Controller {
	ctrl := gomock.NewController(t)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)

	enginesManagerAPIMock = mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	enginesAPIMockConan = mockEnginesapi.NewMockEngineAPI(ctrl)
	enginesAPIMockArchive = mockEnginesapi.NewMockEngineAPI(ctrl)
	enginesAPIMockP2 = mockEnginesapi.NewMockEngineAPI(ctrl)

	systemMock = mockUtil.NewMockSystemAPI(ctrl)

	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesManagerAPIMock, util.NewUtilAPI(), apack.NewApackAPI())

	mockUtilAPI = mockUtil.NewMockUtilAPI(ctrl)

	return ctrl
}

func initMocksForFailures(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	// Use a mock UtilAPI pointing SltDir at an empty temp dir so
	// getManifestSources does not pick up the developer's real ~/.silabs/slt/settings.toml
	// while exercising the SyncAssetByType fallback path.
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	dir := slttestlib.TempDir(t)
	utilMock.EXPECT().GlobalSltDir().AnyTimes().Return(dir)
	utilMock.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), utilMock, apack.NewApackAPI())

	argsMap["ids"] = []string{}
	argsMap["packageIds"] = true
	argsMap["fileName"] = ""
	argsMap["deps"] = false
	argsMap["listVersions"] = false
	argsMap["filterVersion"] = ""
	argsMap["json"] = true
}

func TestAddNewRecipePkg(t *testing.T) {
	edata := engineData{
		engine: "conan",
		sync:   true,
		recipePkgs: []metadata.RecipePackage{
			{
				Id:            "pkgA",
				Version:       "~1.2",
				InstallerType: "conan",
			},
		},
	}
	err := edata.addNewRecipePkg(metadata.RecipePackage{
		Id:            "pkgA",
		Version:       "1.2.3",
		InstallerType: "conan",
	})
	assert.Nil(t, err)
	assert.True(t, edata.sync, "engine data shall rename synced for 1.2.3", edata.sync)
	assert.Equal(t, 1, len(edata.recipePkgs), "no recipe shall be added for 1.2.3")

	err = edata.addNewRecipePkg(metadata.RecipePackage{
		Id:            "pkgA",
		Version:       "0.2.3",
		InstallerType: "conan",
	})
	assert.Nil(t, err)
	assert.False(t, edata.sync, "engine data shall be unsynced for 0.2.3")
	assert.Equal(t, 2, len(edata.recipePkgs), "new recipe shall be added 0.2.3")

	err = edata.addNewRecipePkg(metadata.RecipePackage{
		Id:            "pkgB",
		Version:       "0.2.3",
		InstallerType: "archive",
	})
	assert.EqualError(t, err,
		"Engines mismatch during dependencies preparation pkg: pkgB engine: archive but data is for conan engine")

	edata.sync = true
	err = edata.addNewRecipePkg(metadata.RecipePackage{
		Id:            "pkgA",
		Version:       "~1.2",
		InstallerType: "conan",
	})
	assert.Nil(t, err)
	assert.True(t, edata.sync, "engine data shall rename synced for ~1.2", edata.sync)
	assert.Equal(t, 2, len(edata.recipePkgs), "no recipe shall be added for ~1.2")

	edata.recipePkgs[0].Version = "~2-minor-major-patch"
	err = edata.addNewRecipePkg(metadata.RecipePackage{
		Id:            "pkgA",
		Version:       "~1.2",
		InstallerType: "conan",
	})
	assert.EqualError(t, err, "Package pkgA; version: ~2-minor-major-patch - version compatibility format error")

	edata.recipePkgs[0].Version = "~1.2"
	err = edata.addNewRecipePkg(metadata.RecipePackage{
		Id:            "pkgA",
		Version:       "minor_major-patch",
		InstallerType: "conan",
	})
	assert.NotNil(t, err)
	assert.True(t,
		strings.Contains(err.Error(), "pkgA engine conan version minor_major-patch - semver parsing error"), err.Error())
}

func TestGetIndex(t *testing.T) {
	assert.Equal(t, -2, getIndex(nil, "something"))
}

func TestNewCoreAPI(t *testing.T) {
	assert.NotNil(t, NewCoreAPI())
}

func TestSearchPackages(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	pkgs, err := api.SearchManifestPackages("slc_cli", "")
	assert.Nil(t, err)
	assert.NotNil(t, pkgs)
	assert.Equal(t, 1, len(pkgs), "it must be only one pkg for latest")
	assert.Equal(t, "slc_cli", pkgs[0].Id)
	assert.Equal(t, "6.0.9", pkgs[0].Version)

	pkgs, err = api.SearchManifestPackages("slc_cli", "*")
	assert.Nil(t, err)
	assert.NotNil(t, pkgs)
	assert.Equal(t, 3, len(pkgs), "it must be three slc_cli pkgs found")
	wantVers := map[string]struct{}{"5.7.3-1": {}, "5.8.1-1": {}, "6.0.9": {}}
	for _, p := range pkgs {
		assert.Equal(t, "slc_cli", p.Id)
		_, ok := wantVers[p.Version]
		assert.True(t, ok, "unexpected version %q", p.Version)
		delete(wantVers, p.Version)
	}
	assert.Empty(t, wantVers)

	pkgs, err = api.SearchManifestPackages("slc_cli", "5.7.3-1")
	assert.Nil(t, err)
	assert.NotNil(t, pkgs)
	assert.Equal(t, 3, len(pkgs), "it must be two 5.7.3-1 pkgs")
}

func TestSearchPackagesError(t *testing.T) {
	restore := withNoBootstrap()
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	mockU := mockUtil.NewMockUtilAPI(ctrl)
	dir := slttestlib.TempDir(t)
	mockU.EXPECT().GlobalSltDir().AnyTimes().Return(dir)
	mockU.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		if key == assets.AssetTypeManifest {
			return "", nil
		}
		return "", errors.New("unset")
	})
	api = NewCoreAPIExt(assetsMock, util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockU, apack.NewApackAPI())
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return("", errors.New("SyncAssetByType failure"))

	_, err := api.SearchManifestPackages("slc_cli", "5.7.3-0")
	assert.EqualError(t, err, "SyncAssetByType failure")

	_, err = api.SearchManifestPackages("slc_cli", "~1.2")
	assert.True(t, strings.HasSuffix(err.Error(), "search by ~ is not supported by this function"), err)
}

func TestReadManifestError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return("I'm wrong dir", nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return("I'm wrong dir", nil)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	_, err := core.readManifest(nil, "")
	assert.NotNil(t, err)
}

func TestReadManifestAll(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	pkgs, err := core.readManifest([]string{"*"}, "")
	assert.Nil(t, err)
	assert.NotNil(t, pkgs)
	assert.Equal(t, 23, len(pkgs))
}

func TestSearchOSReadFileError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	d, err := os.Open(manifestDir)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	defer d.Close()
	systemMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(d, nil)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(nil, errors.New("OSReadFile failure"))

	_, err = api.SearchManifestPackages("slc_cli", "5.7.3-0")

	assert.EqualError(t, err, "OSReadFile failure")
}

func TestSearchUnmarshalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	d, err := os.Open(manifestDir)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	defer d.Close()
	systemMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(d, nil)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("I'm not a JSON"), nil)

	_, err = api.SearchManifestPackages("slc_cli", "5.7.3-0")

	assert.True(t, strings.Contains(err.Error(), "invalid character 'I' looking for beginning of value"), err.Error())
}

func TestGetLockFileName(t *testing.T) {
	actual := getLockFileName("/path1/path2/somefile")
	assert.Equal(t, "somefile.lock", actual)
}

// TestGetManifestSourcesUsesGlobalSettingsDir verifies remotes are read from
// the global settings directory rather than the active installation.
func TestGetManifestSourcesUsesGlobalSettingsDir(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	globalSltDir := slttestlib.TempDir(t)
	activeSltDir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(globalSltDir, "settings.toml")
	content := []byte("[[remotes.sources]]\nname = \"prod\"\nurl = \"https://example.com/manifest.zip\"\n")
	if err := os.WriteFile(settingsPath, content, 0600); err != nil {
		t.Fatal(err)
	}
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(globalSltDir).AnyTimes()
	mockUtil.EXPECT().SltDir().Times(0).Return(activeSltDir)
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))
	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "https://example.com/manifest.zip", sources[0].URL)
	assert.Equal(t, "prod", sources[0].Name)
}

// TestGetManifestSources_FromSettingsToml_BaseURL tests that base URLs get manifest.zip appended.
func TestGetManifestSources_FromSettingsToml_BaseURL(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := []byte("[[remotes.sources]]\nname = \"prod\"\nurl = \"https://example.com/assets/slt\"\n")
	if err := os.WriteFile(settingsPath, content, 0600); err != nil {
		t.Fatal(err)
	}
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))
	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "https://example.com/assets/slt/manifest.zip", sources[0].URL)
}

// TestGetManifestSources_FromSettingsToml_BaseURLWithTrailingSlash tests base URL with trailing slash.
func TestGetManifestSources_FromSettingsToml_BaseURLWithTrailingSlash(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := []byte("[[remotes.sources]]\nname = \"prod\"\nurl = \"https://example.com/path/\"\n")
	if err := os.WriteFile(settingsPath, content, 0600); err != nil {
		t.Fatal(err)
	}
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))
	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "https://example.com/path/manifest.zip", sources[0].URL)
}

// TestGetManifestSources_FromSettingsToml_ZipUnchanged tests that URLs already ending in .zip are left unchanged.
func TestGetManifestSources_FromSettingsToml_ZipUnchanged(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := []byte("[[remotes.sources]]\nname = \"prod\"\nurl = \"https://example.com/m.zip\"\n")
	if err := os.WriteFile(settingsPath, content, 0600); err != nil {
		t.Fatal(err)
	}
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))
	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "https://example.com/m.zip", sources[0].URL)
}

// TestGetManifestSources_NormalizeURLsTable tests manifest URL normalization via settings.toml (base vs full URL).
func TestGetManifestSources_NormalizeURLsTable(t *testing.T) {
	tests := []struct {
		name    string
		urlIn   string
		urlWant string
	}{
		{"base no slash", "https://a.com/path", "https://a.com/path/manifest.zip"},
		{"base with slash", "https://a.com/path/", "https://a.com/path/manifest.zip"},
		{"root base", "https://a.com/", "https://a.com/manifest.zip"},
		{"full manifest.zip unchanged", "https://a.com/manifest.zip", "https://a.com/manifest.zip"},
		{"other .zip unchanged", "https://a.com/custom.zip", "https://a.com/custom.zip"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			dir := slttestlib.TempDir(t)
			settingsPath := filepath.Join(dir, "settings.toml")
			content := []byte(fmt.Sprintf("[[remotes.sources]]\nname = \"test\"\nurl = %q\n", tt.urlIn))
			if err := os.WriteFile(settingsPath, content, 0600); err != nil {
				t.Fatal(err)
			}
			mockUtil := mockUtil.NewMockUtilAPI(ctrl)
			mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
			mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))
			sources, err := getManifestSources(mockUtil)
			assert.NoError(t, err)
			assert.Len(t, sources, 1, "expected one source")
			assert.Equal(t, tt.urlWant, sources[0].URL)
		})
	}
}

func TestManifestZipFilenameConstant(t *testing.T) {
	assert.Equal(t, "manifest.zip", ManifestZipFilename)
}

// TestGetManifestSources_FromIni_FallbackOnlyWhenBootstrapDisabled tests that the
// legacy .ini assetsManifest URL is used as a defensive fallback only when
// settings.toml has no entries (here, by stubbing bootstrap to a no-op).
func TestGetManifestSources_FromIni_FallbackOnlyWhenBootstrapDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("https://ini.example.com/manifest.zip", nil).AnyTimes()
	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "https://ini.example.com/manifest.zip", sources[0].URL)
}

// TestGetManifestSources_FromIni_BaseURL_FallbackOnlyWhenBootstrapDisabled tests
// the .ini base URL fallback gets manifest.zip appended when bootstrap is disabled.
func TestGetManifestSources_FromIni_BaseURL_FallbackOnlyWhenBootstrapDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("https://ini.example.com/updates/", nil).AnyTimes()
	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "https://ini.example.com/updates/manifest.zip", sources[0].URL)
}

// TestGetManifestSources_Empty tests getManifestSources when bootstrap is
// disabled, no settings.toml, no .ini value, and no restricted remotes —
// the resulting source list is empty.
func TestGetManifestSources_Empty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no key")).AnyTimes()
	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.NotNil(t, sources)
	assert.Len(t, sources, 0)
}

// TestGetManifestSources_BootstrapPopulatesARAndGA verifies that when settings.toml is
// missing, EnsureDefaultRemotes runs and seeds AR (top, higher priority) and GA.
func TestGetManifestSources_BootstrapPopulatesARAndGA(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 2, "bootstrap should write AR + GA")
	assert.Equal(t, settingspkg.DefaultRemoteNameAR, sources[0].Name, "AR is on top (highest priority)")
	assert.Equal(t, settingspkg.DefaultRemoteNameGA, sources[1].Name, "GA follows AR")
	assert.FileExists(t, filepath.Join(dir, "settings.toml"))
}

func TestGetManifestSources_ConfiguredAssetsManifestReplacesGA(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := "" +
		"[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"mirror\"\nurl = \"https://mirror.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/\"\n"
	assert.NoError(t, os.WriteFile(settingsPath, []byte(content), 0o600))

	baseMock := mockUtil.NewMockUtilAPI(ctrl)
	baseMock.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil := &configuredMockUtil{
		MockUtilAPI:     baseMock,
		configuredValue: "https://override.example.com/custom/update_site/",
		configuredOK:    true,
	}
	defer withFakeHRRemotes(t, nil)()

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	require.Len(t, sources, 3)
	assert.Equal(t, settingspkg.DefaultRemoteNameAR, sources[0].Name)
	assert.Equal(t, "https://ar.example.com/manifest.zip", sources[0].URL)
	assert.Equal(t, "mirror", sources[1].Name)
	assert.Equal(t, "https://mirror.example.com/manifest.zip", sources[1].URL)
	assert.Equal(t, settingspkg.DefaultRemoteNameGA, sources[2].Name)
	assert.Equal(t, "https://override.example.com/custom/update_site/manifest.zip", sources[2].URL)
}

func TestGetManifestSources_ConfiguredAssetsManifestAddsGAWhenMissing(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := "" +
		"[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"mirror\"\nurl = \"https://mirror.example.com/\"\n"
	assert.NoError(t, os.WriteFile(settingsPath, []byte(content), 0o600))

	baseMock := mockUtil.NewMockUtilAPI(ctrl)
	baseMock.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil := &configuredMockUtil{
		MockUtilAPI:     baseMock,
		configuredValue: "https://override.example.com/custom/manifest.zip",
		configuredOK:    true,
	}
	defer withFakeHRRemotes(t, nil)()

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	require.Len(t, sources, 3)
	assert.Equal(t, settingspkg.DefaultRemoteNameAR, sources[0].Name)
	assert.Equal(t, "mirror", sources[1].Name)
	assert.Equal(t, settingspkg.DefaultRemoteNameGA, sources[2].Name)
	assert.Equal(t, "https://override.example.com/custom/manifest.zip", sources[2].URL)
}

// TestGetManifestSources_ExplicitEmptyRemotesDoesNotUseIniFallback verifies
// that the new settings semantics honor a user-declared empty remotes list.
func TestGetManifestSources_ExplicitEmptyRemotesDoesNotUseIniFallback(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	assert.NoError(t, os.WriteFile(settingsPath, []byte("[remotes]\nsources = []\n"), 0o600))

	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	defer withFakeHRRemotes(t, nil)()

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Empty(t, sources)
}

// TestGetManifestSources_BootstrapSkippedWhenUserEntries verifies that an
// already-populated settings.toml is not touched, even when the user's entries
// don't include AR or GA.
func TestGetManifestSources_BootstrapSkippedWhenUserEntries(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[[remotes.sources]]\nname = \"my-mirror\"\nurl = \"https://mirror.example.com/m.zip\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "my-mirror", sources[0].Name)
	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got, "settings.toml must not be rewritten when entries exist")
}

// TestGetManifestSources_FromRestricted_Resolved tests restricted manifest remotes are listed with deferred presign (resolved in readManifest).
func TestGetManifestSources_FromRestricted_Resolved(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no ini")).AnyTimes()

	origRestricted := getRestrictedManifestRemotesFn
	origAuth := getAuthFn
	origArchive := getArchiveURLFn
	defer func() {
		getRestrictedManifestRemotesFn = origRestricted
		getAuthFn = origAuth
		getArchiveURLFn = origArchive
	}()

	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) {
		return []metadata.ManifestRemote{{Name: "restricted-prod", URL: "https://restricted.example.com/base"}}, nil
	}
	getAuthFn = func() (*auth.Auth, error) {
		return &auth.Auth{Token: &auth.Token{AccessToken: "token"}}, nil
	}
	getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
		return mockArchiveURLResponse("https://resolved.example.com/presigned?src=" + archiveLink), nil
	}

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.Equal(t, "https://restricted.example.com/base/manifest.zip", sources[0].URL)
	assert.Equal(t, "restricted-prod", sources[0].Name)
	assert.NotNil(t, sources[0].Resolver)
	assert.Empty(t, sources[0].DownloadURL)
	assert.Empty(t, sources[0].TimestampDownloadURL)
}

// TestGetManifestSources_FromRestricted_MnfstURLDeferred tests restricted remotes whose stored URL is an mnfst link (presign deferred until sync).
func TestGetManifestSources_FromRestricted_MnfstURLDeferred(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no ini")).AnyTimes()

	origRestricted := getRestrictedManifestRemotesFn
	origAuth := getAuthFn
	origArchive := getArchiveURLFn
	defer func() {
		getRestrictedManifestRemotesFn = origRestricted
		getAuthFn = origAuth
		getArchiveURLFn = origArchive
	}()

	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) {
		return []metadata.ManifestRemote{{Name: "nda", URL: "mnfst:[secure-private-ga]/v6/control/archive/nda_restricted"}}, nil
	}
	getAuthFn = func() (*auth.Auth, error) {
		return &auth.Auth{Token: &auth.Token{AccessToken: "token"}}, nil
	}
	getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
		return mockArchiveURLResponse("https://resolved.example.com/presigned?src=" + archiveLink), nil
	}

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.True(t, strings.HasPrefix(sources[0].URL, "mnfst:"), sources[0].URL)
	assert.NotNil(t, sources[0].Resolver)
	assert.Empty(t, sources[0].DownloadURL)
}

// TestGetManifestSources_FromRestricted_NoResolver tests that when resolver is nil, restricted URLs are skipped.
func TestGetManifestSources_FromRestricted_NoResolver(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no ini")).AnyTimes()

	origRestricted := getRestrictedManifestRemotesFn
	origAuth := getAuthFn
	defer func() {
		getRestrictedManifestRemotesFn = origRestricted
		getAuthFn = origAuth
	}()

	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) {
		return []metadata.ManifestRemote{{Name: "restricted", URL: "https://restricted.example.com/base"}}, nil
	}
	getAuthFn = func() (*auth.Auth, error) { return nil, nil }

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 0)
}

// TestGetManifestSources_FromRestricted_ResolverError tests that a deferred restricted source is still listed when auth is present (resolve errors happen in readManifest).
func TestGetManifestSources_FromRestricted_ResolverError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no ini")).AnyTimes()

	origRestricted := getRestrictedManifestRemotesFn
	origAuth := getAuthFn
	origArchive := getArchiveURLFn
	defer func() {
		getRestrictedManifestRemotesFn = origRestricted
		getAuthFn = origAuth
		getArchiveURLFn = origArchive
	}()

	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) {
		return []metadata.ManifestRemote{{Name: "restricted", URL: "https://restricted.example.com/base"}}, nil
	}
	getAuthFn = func() (*auth.Auth, error) {
		return &auth.Auth{Token: &auth.Token{AccessToken: "token"}}, nil
	}
	getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
		return nil, fmt.Errorf("API error")
	}

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1)
	assert.NotNil(t, sources[0].Resolver)
	assert.Empty(t, sources[0].DownloadURL)
}

// TestGetManifestSources_FromRestricted_TimestampResolverError tests deferred listing when timestamp resolve will fail later in readManifest.
func TestGetManifestSources_FromRestricted_TimestampResolverError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no ini")).AnyTimes()

	origRestricted := getRestrictedManifestRemotesFn
	origAuth := getAuthFn
	origArchive := getArchiveURLFn
	defer func() {
		getRestrictedManifestRemotesFn = origRestricted
		getAuthFn = origAuth
		getArchiveURLFn = origArchive
	}()

	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) {
		return []metadata.ManifestRemote{{Name: "restricted", URL: "https://restricted.example.com/base"}}, nil
	}
	getAuthFn = func() (*auth.Auth, error) {
		return &auth.Auth{Token: &auth.Token{AccessToken: "token"}}, nil
	}
	getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
		if strings.HasSuffix(archiveLink, ".timestamp") {
			return nil, fmt.Errorf("timestamp API error")
		}
		return mockArchiveURLResponse("https://resolved.example.com/presigned"), nil
	}

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1, "deferred source is listed; readManifest skips when timestamp presign fails")
	assert.NotNil(t, sources[0].Resolver)
}

// TestGetManifestSources_FromRestricted_SkipsEmptyURL tests that empty-URL entries in restricted list are skipped.
func TestGetManifestSources_FromRestricted_SkipsEmptyURL(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no ini")).AnyTimes()

	origRestricted := getRestrictedManifestRemotesFn
	origAuth := getAuthFn
	origArchive := getArchiveURLFn
	defer func() {
		getRestrictedManifestRemotesFn = origRestricted
		getAuthFn = origAuth
		getArchiveURLFn = origArchive
	}()

	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) {
		return []metadata.ManifestRemote{
			{Name: "empty1", URL: ""},
			{Name: "restricted", URL: "https://restricted.example.com/base"},
			{Name: "empty2", URL: ""},
		}, nil
	}
	getAuthFn = func() (*auth.Auth, error) {
		return &auth.Auth{Token: &auth.Token{AccessToken: "token"}}, nil
	}
	getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
		return mockArchiveURLResponse("https://resolved.example.com/presigned?src=" + archiveLink), nil
	}

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 1, "only non-empty restricted URL should be listed")
	assert.Equal(t, "https://restricted.example.com/base/manifest.zip", sources[0].URL)
	assert.NotNil(t, sources[0].Resolver)
}

// TestGetManifestSources_FromRestricted_GetRemotesError tests that when GetRestrictedManifestRemotes returns error, no restricted sources added.
func TestGetManifestSources_FromRestricted_GetRemotesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no ini")).AnyTimes()

	origRestricted := getRestrictedManifestRemotesFn
	defer func() { getRestrictedManifestRemotesFn = origRestricted }()

	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) {
		return nil, fmt.Errorf("auth read failed")
	}

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	assert.Len(t, sources, 0)
}

// TestReadManifest_Fallback tests readManifest when getManifestSources returns empty (fallback to SyncAssetByType).
func TestReadManifest_Fallback(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	defer withNoBootstrap()()
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no manifest url")).AnyTimes()
	core := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockUtil, apack.NewApackAPI())
	pkgs, err := core.readManifest([]string{"*"}, "")
	assert.NoError(t, err)
	assert.NotNil(t, pkgs)
	assert.GreaterOrEqual(t, len(pkgs), 1)
}

// TestReadManifest_MultiSource tests readManifest when getManifestSources returns URLs (SyncAssetByURL path).
func TestReadManifest_MultiSource(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	if err := os.WriteFile(settingsPath, []byte("[[remotes.sources]]\nname = \"prod\"\nurl = \"https://example.com/m.zip\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByURL("https://example.com/m.zip", "", "").Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no")).AnyTimes()
	core := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockUtil, apack.NewApackAPI())
	pkgs, err := core.readManifest([]string{"*"}, "")
	assert.NoError(t, err)
	assert.NotNil(t, pkgs)
	assert.GreaterOrEqual(t, len(pkgs), 1)
}

// TestReadManifest_MultiSource_BaseURL tests that base URL in settings.toml is normalized and passed to SyncAssetByURL.
func TestReadManifest_MultiSource_BaseURL(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	if err := os.WriteFile(settingsPath, []byte("[[remotes.sources]]\nname = \"prod\"\nurl = \"https://example.com/assets/slt\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByURL("https://example.com/assets/slt/manifest.zip", "", "").Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no")).AnyTimes()
	core := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockUtil, apack.NewApackAPI())
	pkgs, err := core.readManifest([]string{"*"}, "")
	assert.NoError(t, err)
	assert.NotNil(t, pkgs)
	assert.GreaterOrEqual(t, len(pkgs), 1)
}

// TestReadManifest_MultiSourceOneFailsContinues tests that when one manifest source fails to sync (e.g. restricted 401),
// we log and continue; merge succeeds with the other source(s).
func TestReadManifest_MultiSourceOneFailsContinues(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	// Two sources: first will fail, second will succeed
	if err := os.WriteFile(settingsPath, []byte("[[remotes.sources]]\nname = \"fail\"\nurl = \"https://restricted-fail.example.com/m.zip\"\n\n[[remotes.sources]]\nname = \"prod\"\nurl = \"https://example.com/m.zip\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByURL("https://restricted-fail.example.com/m.zip", "", "").Return("", errors.New("401 Props Authentication Token not found"))
	assetsMock.EXPECT().SyncAssetByURL("https://example.com/m.zip", "", "").Return(manifestDir, nil)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no")).AnyTimes()
	core := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockUtil, apack.NewApackAPI())
	pkgs, err := core.readManifest([]string{"*"}, "")
	assert.NoError(t, err)
	assert.NotNil(t, pkgs)
	assert.GreaterOrEqual(t, len(pkgs), 1, "merge should succeed with packages from the successful source")
}

// TestReadManifest_MultiSourceAllFail returns error when every source fails to sync.
func TestReadManifest_MultiSourceAllFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	if err := os.WriteFile(settingsPath, []byte("[[remotes.sources]]\nname = \"fail1\"\nurl = \"https://fail1.example.com/m.zip\"\n\n[[remotes.sources]]\nname = \"fail2\"\nurl = \"https://fail2.example.com/m.zip\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).Return("", errors.New("sync failed")).AnyTimes()
	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", errors.New("no")).AnyTimes()
	core := NewCoreExt(assetsMock, util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), mockUtil, apack.NewApackAPI())
	pkgs, err := core.readManifest([]string{"*"}, "")
	assert.Error(t, err)
	assert.Nil(t, pkgs)
	assert.Contains(t, err.Error(), "could not sync any manifest source")
	assert.Contains(t, err.Error(), "all 2 source(s) failed")
}

// TestReadManifestFromDirs_Merge_FirstWins verifies that Conan and archive
// rows with the same id/version remain separate identities, while duplicate
// Conan rows keep the copy from the highest-priority directory.
func TestReadManifestFromDirs_Merge_FirstWins(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir1 := slttestlib.TempDir(t)
	dir2 := slttestlib.TempDir(t)
	pkg1 := []metadata.Package{
		{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, Label: "high-priority Conan"},
		{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Label: "archive"},
	}
	pkg2 := []metadata.Package{{
		Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
		Reference: "pkg/1.0.0@silabs", Label: "low-priority Conan",
	}}
	data1, _ := json.Marshal(pkg1)
	data2, _ := json.Marshal(pkg2)
	assert.NoError(t, os.WriteFile(filepath.Join(dir1, "a.json"), data1, 0600))
	assert.NoError(t, os.WriteFile(filepath.Join(dir2, "b.json"), data2, 0600))
	f1, err := os.Open(dir1)
	assert.NoError(t, err)
	f2, err := os.Open(dir2)
	assert.NoError(t, err)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	systemMock.EXPECT().OSOpen(dir1).Return(f1, nil)
	systemMock.EXPECT().OSOpen(dir2).Return(f2, nil)
	systemMock.EXPECT().OSReadFile(filepath.Join(dir1, "a.json")).Return(data1, nil)
	systemMock.EXPECT().OSReadFile(filepath.Join(dir2, "b.json")).Return(data2, nil)
	pkgs, err := core.readManifestFromDirs([]string{dir1, dir2}, true, nil, "")
	assert.NoError(t, err)
	require.Len(t, pkgs, 2)
	assert.Equal(t, "archive", pkgs[0].Label, "empty user sorts before the Conan user")
	assert.Equal(t, metadata.ArchiveEngine, pkgs[0].InstallerType)
	assert.Equal(t, "high-priority Conan", pkgs[1].Label, "first dir (higher priority) wins for the Conan identity")
	assert.Equal(t, "pkg/1.0.0@silabs", pkgs[1].Reference)
}

func TestReadManifestFromDirs_MergeByConanInstallIdentity(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	manifest := []metadata.Package{
		{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
			Reference: "pkg/1.0.0@silabs/2026-12#revision-first", Label: "stream first"},
		{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
			Reference: "pkg/1.0.0@silabs/2026-12#revision-second", Label: "stream duplicate"},
		{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
			SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"}, Label: "legacy stream duplicate"},
		{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
			SltPropertyMap: map[string]string{metadata.UserKey: "silabs"}, Label: "channel-less"},
		{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
			Reference: "pkg/1.0.0@silabs/sisdk_2025.12", Label: "other stream"},
		{Id: "other", Version: "2.0.0", InstallerType: metadata.ConanEngine,
			Reference: "other/2.0.0@silabs", Label: "other package"},
	}
	data, err := json.Marshal(manifest)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600))
	f, err := os.Open(dir)
	require.NoError(t, err)

	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	systemMock.EXPECT().OSOpen(dir).Return(f, nil)
	systemMock.EXPECT().OSReadFile(filepath.Join(dir, "manifest.json")).Return(data, nil)

	pkgs, err := core.readManifestFromDirs([]string{dir}, true, nil, "")
	require.NoError(t, err)
	require.Len(t, pkgs, 4)
	packagesByRef := make(map[string]metadata.Package, len(pkgs))
	for _, pkg := range pkgs {
		identity := metadata.InstallIdentity(pkg.InstallerType, pkg.Id, pkg.Version, pkg.Reference)
		packagesByRef[identity] = pkg
	}
	assert.Equal(t, map[string]string{
		"other/2.0.0@silabs":             "other package",
		"pkg/1.0.0@silabs":               "channel-less",
		"pkg/1.0.0@silabs/2026-12":       "stream first",
		"pkg/1.0.0@silabs/sisdk_2025.12": "other stream",
	}, map[string]string{
		"other/2.0.0@silabs":             packagesByRef["other/2.0.0@silabs"].Label,
		"pkg/1.0.0@silabs":               packagesByRef["pkg/1.0.0@silabs"].Label,
		"pkg/1.0.0@silabs/2026-12":       packagesByRef["pkg/1.0.0@silabs/2026-12"].Label,
		"pkg/1.0.0@silabs/sisdk_2025.12": packagesByRef["pkg/1.0.0@silabs/sisdk_2025.12"].Label,
	}, "install identities deduplicate channel variants, with the first stream row winning despite revisions or legacy refs")
}

func TestReadManifestFromSyncedSources_SetsSourceURL(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	pkgsRaw := []metadata.Package{{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ArchiveEngine}}
	data, _ := json.Marshal(pkgsRaw)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "a.json"), data, 0600))
	f, err := os.Open(dir)
	assert.NoError(t, err)

	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	systemMock.EXPECT().OSOpen(dir).Return(f, nil)
	systemMock.EXPECT().OSReadFile(filepath.Join(dir, "a.json")).Return(data, nil)

	pkgs, err := core.readManifestFromSyncedSources([]syncedSource{{
		Dir:    dir,
		Source: metadata.ManifestSource{URL: "https://source.example.com/update_site/manifest.zip"},
	}}, true, nil, "")
	assert.NoError(t, err)
	require.Len(t, pkgs, 1)
	assert.Equal(t, "https://source.example.com/update_site/manifest.zip", pkgs[0].SourceUrl)
}

// withNoBootstrap swaps ensureDefaultRemotesFn to a no-op for tests that need
// to assert behavior without the AR/GA seeding side effect. The returned
// function restores the original; defer it.
func withNoBootstrap() func() {
	orig := ensureDefaultRemotesFn
	ensureDefaultRemotesFn = func(string) error { return nil }
	return func() { ensureDefaultRemotesFn = orig }
}

// withFakeHRRemotes installs deterministic stubs for the auth/RPC seam used
// by buildHRSources, returning the cleanup func to defer. hr is the list of
// HR remote URLs to surface from "Salesforce".
func withFakeHRRemotes(t *testing.T, hr []metadata.ManifestRemote) func() {
	t.Helper()
	origRestricted := getRestrictedManifestRemotesFn
	origAuth := getAuthFn
	origArchive := getArchiveURLFn
	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) { return hr, nil }
	getAuthFn = func() (*auth.Auth, error) {
		return &auth.Auth{Token: &auth.Token{AccessToken: "token"}}, nil
	}
	getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
		return mockArchiveURLResponse("https://resolved.example.com/presigned"), nil
	}
	return func() {
		getRestrictedManifestRemotesFn = origRestricted
		getAuthFn = origAuth
		getArchiveURLFn = origArchive
	}
}

// TestGetManifestSources_HRInjectedDirectlyAboveAR verifies the precedence
// invariant: HR (Salesforce-sourced hidden-restricted) sources are injected
// directly above the AR entry — even when user-added remotes appear above
// and below AR — and the AR match is case-insensitive.
func TestGetManifestSources_HRInjectedDirectlyAboveAR(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := []byte("" +
		"[[remotes.sources]]\nname = \"my-top\"\nurl = \"https://top.example.com/m.zip\"\n\n" +
		"[[remotes.sources]]\nname = \"ar\"\nurl = \"https://ar.example.com/m.zip\"\n\n" +
		"[[remotes.sources]]\nname = \"my-bottom\"\nurl = \"https://bottom.example.com/m.zip\"\n\n" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/m.zip\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, content, 0o600))

	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))

	defer withFakeHRRemotes(t, []metadata.ManifestRemote{
		{Name: "hr-1", URL: "https://hr1.example.com/base"},
		{Name: "hr-2", URL: "https://hr2.example.com/base"},
	})()

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	names := make([]string, len(sources))
	for i, s := range sources {
		names[i] = s.Name
	}
	assert.Equal(t, []string{"my-top", "hr-1", "hr-2", "ar", "my-bottom", "GA"}, names)
}

// TestGetManifestSources_HRAboveGAWhenNoAR verifies the secondary fallback:
// when AR is absent, HR is inserted directly above the GA entry
// (case-insensitive match).
func TestGetManifestSources_HRAboveGAWhenNoAR(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := []byte("" +
		"[[remotes.sources]]\nname = \"my-top\"\nurl = \"https://top.example.com/m.zip\"\n\n" +
		"[[remotes.sources]]\nname = \"ga\"\nurl = \"https://ga.example.com/m.zip\"\n\n" +
		"[[remotes.sources]]\nname = \"my-bottom\"\nurl = \"https://bottom.example.com/m.zip\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, content, 0o600))

	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))

	defer withFakeHRRemotes(t, []metadata.ManifestRemote{
		{Name: "hr-1", URL: "https://hr1.example.com/base"},
	})()

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	names := make([]string, len(sources))
	for i, s := range sources {
		names[i] = s.Name
	}
	assert.Equal(t, []string{"my-top", "hr-1", "ga", "my-bottom"}, names)
}

// TestGetManifestSources_HRAppendedWhenNoARNoGA verifies the final fallback:
// when neither AR nor GA exist, HR is appended at the bottom (lowest priority).
func TestGetManifestSources_HRAppendedWhenNoARNoGA(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	content := []byte("" +
		"[[remotes.sources]]\nname = \"my-top\"\nurl = \"https://top.example.com/m.zip\"\n\n" +
		"[[remotes.sources]]\nname = \"my-bottom\"\nurl = \"https://bottom.example.com/m.zip\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, content, 0o600))

	mockUtil := mockUtil.NewMockUtilAPI(ctrl)
	mockUtil.EXPECT().GlobalSltDir().Return(dir).AnyTimes()
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", errors.New("no ini"))

	defer withFakeHRRemotes(t, []metadata.ManifestRemote{
		{Name: "hr-1", URL: "https://hr1.example.com/base"},
	})()

	sources, err := getManifestSources(mockUtil)
	assert.NoError(t, err)
	names := make([]string, len(sources))
	for i, s := range sources {
		names[i] = s.Name
	}
	assert.Equal(t, []string{"my-top", "my-bottom", "hr-1"}, names)
}

// TestSortHRRegion_NewestFirst verifies that the contiguous block of HR
// entries is sorted by Timestamp descending (newest wins) while non-HR
// entries keep their position.
func TestSortHRRegion_NewestFirst(t *testing.T) {
	synced := []syncedSource{
		{Source: metadata.ManifestSource{Name: "user-top"}},
		{Source: metadata.ManifestSource{Name: "hr-old"}, Timestamp: 100, IsHR: true},
		{Source: metadata.ManifestSource{Name: "hr-new"}, Timestamp: 300, IsHR: true},
		{Source: metadata.ManifestSource{Name: "hr-mid"}, Timestamp: 200, IsHR: true},
		{Source: metadata.ManifestSource{Name: "AR"}},
		{Source: metadata.ManifestSource{Name: "GA"}},
	}
	sortHRRegion(synced)

	gotNames := make([]string, len(synced))
	for i, s := range synced {
		gotNames[i] = s.Source.Name
	}
	assert.Equal(t, []string{"user-top", "hr-new", "hr-mid", "hr-old", "AR", "GA"}, gotNames)
}

// TestSortHRRegion_NoHR is a no-op when there are no HR entries.
func TestSortHRRegion_NoHR(t *testing.T) {
	synced := []syncedSource{
		{Source: metadata.ManifestSource{Name: "AR"}},
		{Source: metadata.ManifestSource{Name: "GA"}},
	}
	sortHRRegion(synced)
	assert.Equal(t, "AR", synced[0].Source.Name)
	assert.Equal(t, "GA", synced[1].Source.Name)
}

func TestSearchPackagesOnRemotes(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()

	_, err := api.SearchPackagesOnRemotes("id", "~version", "engine")
	assert.EqualError(t, err, "~version: search by ~ is not supported by this function")

	pkgs, _ := api.SearchPackagesOnRemotes("zigbee", "", "")
	assert.Equal(t, 1, len(pkgs))
	assert.Equal(t, "zigbee", pkgs[0].Id)

	enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "p2",
	}}, nil)
	expectedPkgs := []metadata.Package{}
	json.Unmarshal([]byte(pkgsExpectedStr), &expectedPkgs)
	enginesAPIMockArchive.EXPECT().List([]string{"slc_cli"}).AnyTimes().Return(expectedPkgs, nil)

	pkgs, _ = api.SearchPackagesOnRemotes("slc_cli", "", "archive")
	assert.Equal(t, 1, len(pkgs))
	assert.Equal(t, "slc_cli", pkgs[0].Id)
	assert.Equal(t, "5.8.0-0", pkgs[0].Version)
}

func TestFilterPackagesError(t *testing.T) {
	_, err := filterPackages([]metadata.Package{}, "test", "wrong version")
	assert.True(t, strings.HasPrefix(err.Error(), "Error converting wrong version to semver"), err)

	_, err = filterPackages([]metadata.Package{
		{
			Id:      "test",
			Version: "wrong",
		},
	}, "test", "")
	assert.NotNil(t, err)
}

func TestReadWriteRecipeFile(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	r, err := core.ReadRecipeFile(filenameRecipePkg2)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(r.ConanRepos))

	base := filepath.Dir(filenameRecipePkg2)
	lockFileName := filepath.Join(base, getLockFileName(filenameRecipePkg2))
	err = core.SaveLockFile(lockFileName, r)
	assert.Nil(t, err)

	r1, err := core.ReadRecipeFile(lockFileName)
	assert.Nil(t, err)

	// .lock saves omit settings and may reorder packages; compare lock-relevant fields.
	assert.Equal(t, r.Version, r1.Version)
	assert.ElementsMatch(t, r.Packages, r1.Packages)
	assert.Equal(t, r.ConanRepos, r1.ConanRepos)
	assert.Equal(t, r.ArchiveRepos, r1.ArchiveRepos)
	assert.Empty(t, r1.Settings)
	assert.Empty(t, r1.EngineSettings)
}

func TestReadRecipeFileError(t *testing.T) {
	api = NewCoreAPI()
	_, err := api.ReadRecipeFile(manifestFileName)
	assert.NotNil(t, err)
}

func TestMakeRecipePkg(t *testing.T) {
	const depID = "myPkg"
	const myRef = "myRef"
	cases := []struct {
		name       string
		props      map[string]interface{}
		wantErr    bool
		errContain []string
		want       *metadata.RecipePackage
	}{
		{
			name:       "unknown property",
			props:      map[string]interface{}{"unknown": []interface{}{}},
			wantErr:    true,
			errContain: []string{`dependency "myPkg"`, "unknown property", `"unknown"`},
		},
		{
			name:       "version must be string",
			props:      map[string]interface{}{"version": 1},
			wantErr:    true,
			errContain: []string{`property "version"`, "must be a string", "int"},
		},
		{
			name:       "prerelease must be boolean",
			props:      map[string]interface{}{"prerelease": "true"},
			wantErr:    true,
			errContain: []string{`property "prerelease"`, "must be a boolean", "string"},
		},
		{
			name:       "force must be boolean",
			props:      map[string]interface{}{"force": 1},
			wantErr:    true,
			errContain: []string{`property "force"`, "must be a boolean", "int"},
		},
		{
			name:       "installer must be string",
			props:      map[string]interface{}{"installer": true},
			wantErr:    true,
			errContain: []string{`property "installer"`, "must be a string", "bool"},
		},
		{
			name:       "type must be string",
			props:      map[string]interface{}{"type": 3.14},
			wantErr:    true,
			errContain: []string{`property "type"`, "must be a string", "float64"},
		},
		{
			name:       "user must be string",
			props:      map[string]interface{}{"user": struct{}{}},
			wantErr:    true,
			errContain: []string{`property "user"`, "must be a string", "struct"},
		},
		{
			name:       "channel must be string",
			props:      map[string]interface{}{"channel": []byte("x")},
			wantErr:    true,
			errContain: []string{`property "channel"`, "must be a string", "uint8"}, // []byte -> []uint8 in %T
		},
		{
			name:       "ref must be string",
			props:      map[string]interface{}{"ref": 99},
			wantErr:    true,
			errContain: []string{`property "ref"`, "must be a string", "int"},
		},
		{
			name:       "optional must be boolean",
			props:      map[string]interface{}{"optional": "no"},
			wantErr:    true,
			errContain: []string{`property "optional"`, "must be a boolean", "string"},
		},
		{
			name:  "valid ref",
			props: map[string]interface{}{"ref": myRef},
			want:  &metadata.RecipePackage{Id: depID, Reference: myRef},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := makeRecipePkg(depID, tc.props)
			if tc.wantErr {
				assert.Nil(t, got)
				assert.Error(t, err)
				for _, sub := range tc.errContain {
					assert.Contains(t, err.Error(), sub, "error: %s", err.Error())
				}
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSaveRecipeOSCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	systemMock.EXPECT().OSCreate("temp.txt").Times(1).Return(nil, errors.New("OSCreate error"))

	err := api.SaveRecipeFile("temp.txt", &metadata.Recipe{})
	assert.True(t, strings.HasSuffix(err.Error(), "OSCreate error"), err.Error())
}

func TestSaveRecipeOSWriteError(t *testing.T) {
	tmpPath := filepath.Join(slttestlib.TempDir(t), "temp.txt")
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		panic(err)
	}
	tmpFile.Close()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	api = NewCoreAPIExt(assetsMock, systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	systemMock.EXPECT().OSCreate(tmpPath).Times(1).Return(tmpFile, nil)
	systemMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).Return(0, errors.New("FileWrite error"))

	err = api.SaveRecipeFile(tmpPath, &metadata.Recipe{})
	assert.True(t, strings.HasSuffix(err.Error(), "FileWrite error"), err.Error())
}

var (
	progressLabelTest string
	progressTest      int
)

func progressInfoTest(p metadata.ProgressReport) {
	progressLabelTest = p.Label
	progressTest = p.Progress
}

func TestLineConsumer(t *testing.T) {
	const testString = "report progress test"
	ctrl := gomock.NewController(t)
	enginesManagerAPIMock = mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	coreApi := Core{
		engineManager: enginesManagerAPIMock,
	}
	enginesManagerAPIMock.EXPECT().SetProgressInfo(gomock.All()).AnyTimes().Return(nil)

	pi := metadata.ProgressInfo{ProgressConsumer: progressInfoTest}

	coreApi.SetProgressInfo(&pi)
	coreApi.progressInfo.ReportProgess(testString)

	assert.Equal(t, testString, progressLabelTest)
}

func TestFilterPackagesErrorSemVer(t *testing.T) {
	_, err := filterPackages([]metadata.Package{
		{
			Id:      "PkgA",
			Version: "wrong version",
		},
	}, "PkgA", "1.2.3")
	assert.True(t, strings.Contains(err.Error(), "wrong version"), err.Error())
}

func TestFilterPackages(t *testing.T) {
	res, err := filterPackages([]metadata.Package{
		{
			Id: "PkgA",
		},
	}, "PkgA", "1.2.3")
	assert.Nil(t, err)
	assert.Equal(t, "PkgA", res[0].Id)
}

func TestSearchPackagesOnRemotesError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()

	enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return(nil, errors.New("GetEngines error"))

	_, err := api.SearchPackagesOnRemotes("slc_cli", "", "archive")
	assert.EqualError(t, err, "GetEngines error")
}

func TestSearchPackagesOnRemotesErrorApi(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	prepareObjects()

	enginesManagerAPIMock.EXPECT().GetEngines("archive", gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		API:  enginesAPIMockArchive,
		Name: "p2",
	}}, nil)
	enginesAPIMockArchive.EXPECT().List([]string{"slc_cli"}).AnyTimes().Return(nil, errors.New("Engine List Error"))

	_, err := api.SearchPackagesOnRemotes("slc_cli", "", "archive")
	assert.EqualError(t, err, "Engine List Error")
}

func TestReadRecipeToMap(t *testing.T) {
	coreApi := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}

	_, _, err := coreApi.readRecipeToMap(filepath.Join(workDir, "../../slt_libs/mocks/data/recipe", "lock.slt"), []metadata.Package{}, false)
	assert.True(t, strings.Contains(err.Error(), "unknown installer for"), err.Error())
}

func TestReadRecipeToMapOptional(t *testing.T) {
	coreApi := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	pi := metadata.ProgressInfo{ProgressConsumer: progressInfoTest}
	coreApi.SetProgressInfo(&pi)

	_, _, err := coreApi.readRecipeToMap(filepath.Join(workDir, "../../slt_libs/mocks/data/recipe", "lock.slt"), []metadata.Package{
		{
			Id:      "commander",
			Version: "1.16.13",
		},
		{
			Id:            "slc_cli",
			Version:       "5.8",
			InstallerType: "conan",
		},
	}, true)
	assert.Nil(t, err)
	assert.True(t, strings.Contains(progressLabelTest, "optional package unknown/~ not found in manifest"), progressLabelTest)
}

// writeRecipeTempFile writes recipe content to a temp .slt file and returns its path.
func writeRecipeTempFile(t *testing.T, content string) string {
	t.Helper()
	tmpFile, err := os.CreateTemp(t.TempDir(), "recipe_*.slt")
	require.NoError(t, err)
	_, err = tmpFile.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())
	return tmpFile.Name()
}

// Test Case: readRecipeToMap() - Verify engine routing uses metadata.SearchClosest(), so a
// Conan-owned id whose exact requested version is not present in the manifest still routes
// recipe-file (.slt/.lock) installs to the conan engine. The original requested version must
// be forwarded unchanged so conan_engine can resolve the real package itself.
func TestReadRecipeToMap_ConanClosestMatchRoutesWithoutManifestVersion(t *testing.T) {
	coreApi := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}

	recipeFile := writeRecipeTempFile(t, `version = "0"

[dependency]
matter = { version = "2.0.0" }
`)

	manifest := []metadata.Package{
		{Id: "matter", Version: "1.2.3", InstallerType: metadata.ConanEngine},
	}

	pkgsByEngine, _, err := coreApi.readRecipeToMap(recipeFile, manifest, false)
	require.NoError(t, err)
	require.Contains(t, pkgsByEngine, metadata.ConanEngine)
	require.Len(t, pkgsByEngine[metadata.ConanEngine], 1)
	pkg := pkgsByEngine[metadata.ConanEngine][0]
	assert.Equal(t, "matter", pkg.Id)
	assert.Equal(t, "2.0.0", pkg.Version, "the originally requested version must be forwarded to conan unchanged")
	assert.Equal(t, metadata.ConanEngine, pkg.InstallerType)
}

// Test Case: readRecipeToMap() - Verify routing still fails for an Archive-owned id in a recipe
// file when no manifest version is <= the requested version. Archive packages only exist where
// the manifest says they do, so SearchClosest() cannot rescue a request below every known
// version; this preserves the existing "unknown installer" failure for Archive.
func TestReadRecipeToMap_ArchiveStillFailsWhenNoCandidateBelowRequest(t *testing.T) {
	coreApi := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}

	recipeFile := writeRecipeTempFile(t, `version = "0"

[dependency]
commander = { version = "0.1.0" }
`)

	manifest := []metadata.Package{
		{Id: "commander", Version: "1.16.5", InstallerType: metadata.ArchiveEngine},
	}

	_, _, err := coreApi.readRecipeToMap(recipeFile, manifest, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown installer for")
	assert.Contains(t, err.Error(), `package: "commander"; version "0.1.0" not found in the manifest`)
}

func TestReadPkgTypesFromAssets(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	pkgTypesFilename = filepath.Join(wd, "../../slt_libs/mocks/data/packages_types.json")
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return(pkgTypesFilename, nil)

	pkgs, err := core.readPkgTypesFromAssets()

	assert.Nil(t, err)
	assert.True(t, len(pkgs) > 0)
}

func TestReadPkgTypesFromAssetsErrorAsset(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return("", errors.New("SyncAssetByType failure"))

	_, err := core.readPkgTypesFromAssets()

	assert.Contains(t, err.Error(), "SyncAssetByType failure", err.Error())
}

func TestReadPkgTypesFromAssetsErrorOSReadFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return("test", nil)
	systemMock.EXPECT().OSReadFile("test").Times(1).Return(nil, errors.New("OSReadFile failure"))

	_, err := core.readPkgTypesFromAssets()

	assert.Contains(t, err.Error(), "OSReadFile failure", err.Error())
}

func TestReadPkgTypesFromAssetsErrorJson(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	assetsMock = mockAssets.NewMockAssetsAPI(ctrl)
	systemMock = mockUtil.NewMockSystemAPI(ctrl)
	core := Core{
		assets:        assetsMock,
		system:        systemMock,
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
	}
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return("test", nil)
	systemMock.EXPECT().OSReadFile("test").Times(1).Return([]byte("I'm wrong json"), nil)

	_, err := core.readPkgTypesFromAssets()

	assert.NotNil(t, err)
}

func doLockCoreTest() (unlock func(), err error) {
	return func() {}, nil
}

func TestReadRecipeContentError(t *testing.T) {
	core := Core{}
	content := "[data]\n  doxygen = [{ version = \"1.9.4\" }]\n  suds-cli = [{ version = \"1.7.0\" }]\n"
	res, err := core.ReadRecipeContent([]byte(content))

	assert.Nil(t, res)
	assert.EqualError(t, err, "Recipe: no dependencies are defined")
}

// dumb file copy function for test. Replace with os.CopyFS in go 1.23+
// does not perform a lot of safety checks because its only intended to be used with
// tests where we expect, as part of the test, the source/dest are not stupid values.
func copyFile(t *testing.T, dest string, source string) {
	sourceFile, err := os.Open(source)
	if err != nil {
		t.Fatalf("Source file open failure: could not copy %s to %s: %v", source, dest, err)
	}
	defer sourceFile.Close()

	destination, err := os.Create(dest)
	if err != nil {
		t.Fatalf("Destination file creation failure: could not copy %s to %s: %v", source, dest, err)
	}
	defer destination.Close()

	// Actually perform the copy
	_, err = io.Copy(destination, sourceFile)
	if err != nil {
		t.Fatalf("Could not copy %s to %s: %v", source, dest, err)
	}
}

func TestGetUserHomeDirPath(t *testing.T) {

	// set test global var to dir in place of user home dir
	targetDir := slttestlib.TempDir(t)
	testUserHomeDirPath = targetDir

	actualPath, _ := getUserHomeDirPath()

	if targetDir != actualPath {
		t.Errorf("Expected user home directory path to match.\nExpected: '%s'\nActual: '%s'\n",
			targetDir, actualPath)
	}

	//reset global test var
	testUserHomeDirPath = ""

	actualPath, _ = getUserHomeDirPath()
	if len(actualPath) == 0 {
		t.Errorf("Expected default user home directory path to be provided.\nActual: '%s'\n",
			actualPath)
	}

}

/*
Convert json to compact format without any whitespace or indentation

@param json string with json containing indentation and whitespace
@param t testing harness to report any erros during conversion
@return compact json or empty string on error
*/
func createCompactJsonStr(jsonStr string, t *testing.T) string {
	var expectedJsonBuffer bytes.Buffer

	expectedJsonErr := json.Compact(&expectedJsonBuffer, []byte(jsonStr))

	if expectedJsonErr != nil {
		t.Errorf("Failed to remove whitepsace from expected JSON.\nOriginal JSON: '%s'\nError: '%s'\n", jsonStr, expectedJsonErr.Error())
		return ""
	}
	return expectedJsonBuffer.String()
}

// Created by GitHub Copilot
func TestReadRecipeContent_BothFormats(t *testing.T) {
	// Setup
	core := Core{}
	core.util = util.NewUtilAPI()

	// Define TOML content as hardcoded strings
	goodPkgData := []byte(`version = "0"

[dependency]
  base_sdk = [{ installer = "conan", ref = "base_sdk/1.0.0@silabs#68579df0f86425b215a85d644087a9fb", type = "sdk", version = "1.0.0" }]
  gcc-arm-none-eabi = [{ installer = "conan", ref = "gcc-arm-none-eabi/12.2.rel1@silabs#ae1178bdc0132d9a4ecbdda761d086ea", type = "toolchain", version = "12.2.rel1" }]
  java21 = [{ installer = "archive", type = "tools", version = "21.0.5" }]
  slc_cli = [{ installer = "archive", type = "apack", version = "6.0.9" }]
  slc_cli_base = [{ installer = "archive", type = "software", version = "6.0.9" }]

[engine]
  conan-repos = [
    "https://artifactory-local.silabs.net/artifactory/api/conan/silabs-conan-production",
    "https://artifactory.silabs.net/artifactory/api/conan/cpc-conan-sqa",
  ]
`)

	badPkgData := []byte(`version = "0"

[dependency]
[[dependency.base_sdk]]
installer = "conan"
ref = "base_sdk/1.0.0@silabs#68579df0f86425b215a85d644087a9fb"
type = "sdk"
version = "1.0.0"

[[dependency.gcc-arm-none-eabi]]
installer = "conan"
ref = "gcc-arm-none-eabi/12.2.rel1@silabs#ae1178bdc0132d9a4ecbdda761d086ea"
type = "toolchain"
version = "12.2.rel1"

[[dependency.java21]]
installer = "archive"
type = "tools"
version = "21.0.5"

[[dependency.slc_cli]]
installer = "archive"
type = "apack"
version = "6.0.9"

[[dependency.slc_cli_base]]
installer = "archive"
type = "software"
version = "6.0.9"

[engine]
conan-repos = [ "https://artifactory-local.silabs.net/artifactory/api/conan/silabs-conan-production", "https://artifactory.silabs.net/artifactory/api/conan/cpc-conan-sqa",]
`)

	// Parse both files
	goodRecipe, err := core.ReadRecipeContent(goodPkgData)
	assert.NoError(t, err, "Failed to parse good_pkg.slt")
	assert.NotNil(t, goodRecipe, "good_pkg.slt recipe should not be nil")

	badRecipe, err := core.ReadRecipeContent(badPkgData)
	assert.NoError(t, err, "Failed to parse bad_pkg.slt")
	assert.NotNil(t, badRecipe, "bad_pkg.slt recipe should not be nil")

	// Both recipes should have the same structure
	assert.Equal(t, goodRecipe.Version, badRecipe.Version, "Versions should match")
	assert.Equal(t, len(goodRecipe.Packages), len(badRecipe.Packages), "Package count should match")
	assert.Equal(t, len(goodRecipe.ConanRepos), len(badRecipe.ConanRepos), "ConanRepos count should match")

	// Compare ConanRepos
	assert.ElementsMatch(t, goodRecipe.ConanRepos, badRecipe.ConanRepos, "ConanRepos should match")

	// Compare packages - create maps for easier comparison
	goodPkgMap := make(map[string]metadata.RecipePackage)
	for _, pkg := range goodRecipe.Packages {
		goodPkgMap[pkg.Id] = pkg
	}

	badPkgMap := make(map[string]metadata.RecipePackage)
	for _, pkg := range badRecipe.Packages {
		badPkgMap[pkg.Id] = pkg
	}

	// Verify all packages from good_pkg exist in bad_pkg with same properties
	for pkgId, goodPkg := range goodPkgMap {
		badPkg, exists := badPkgMap[pkgId]
		assert.True(t, exists, "Package %s should exist in both recipes", pkgId)

		if exists {
			assert.Equal(t, goodPkg.Id, badPkg.Id, "Package ID should match for %s", pkgId)
			assert.Equal(t, goodPkg.Version, badPkg.Version, "Package version should match for %s", pkgId)
			assert.Equal(t, goodPkg.InstallerType, badPkg.InstallerType, "Package installer type should match for %s", pkgId)
			assert.Equal(t, goodPkg.PackageType, badPkg.PackageType, "Package type should match for %s", pkgId)
			assert.Equal(t, goodPkg.Reference, badPkg.Reference, "Package reference should match for %s", pkgId)
			assert.Equal(t, goodPkg.PreRelease, badPkg.PreRelease, "Package prerelease should match for %s", pkgId)
			assert.Equal(t, goodPkg.Force, badPkg.Force, "Package force should match for %s", pkgId)
			assert.Equal(t, goodPkg.User, badPkg.User, "Package user should match for %s", pkgId)
			assert.Equal(t, goodPkg.Channel, badPkg.Channel, "Package channel should match for %s", pkgId)
			assert.Equal(t, goodPkg.Optional, badPkg.Optional, "Package optional should match for %s", pkgId)
		}
	}
}

func TestReadRecipeContent_ErrorCases(t *testing.T) {
	core := Core{}

	// Test error case for map[string]interface{} - line 303
	t.Run("Error in map[string]interface{} case", func(t *testing.T) {
		mapErrorData := []byte(`version = "0"

[dependency]
  test_pkg = { version = "1.0.0", unknown_property = "invalid" }
`)

		_, err := core.ReadRecipeContent(mapErrorData)
		assert.Error(t, err, "Should return error for unknown property in map case")
		assert.Contains(t, err.Error(), "dependency \"test_pkg\": unknown property: \"unknown_property\"")
	})

	// Test error case for []interface{} - line 311
	t.Run("Error in []interface{} case", func(t *testing.T) {
		arrayInterfaceErrorData := []byte(`version = "0"

[dependency]
  test_pkg = [{ version = "1.0.0", invalid_field = "bad_value" }]
`)

		_, err := core.ReadRecipeContent(arrayInterfaceErrorData)
		assert.Error(t, err, "Should return error for unknown property in []interface{} case")
		assert.Contains(t, err.Error(), "dependency \"test_pkg\": unknown property: \"invalid_field\"")
	})

	// Test error case for []map[string]interface{} - line 320
	t.Run("Error in []map[string]interface{} case", func(t *testing.T) {
		arrayMapErrorData := []byte(`version = "0"

[dependency]
[[dependency.test_pkg]]
version = "1.0.0"
bad_property = "error_value"
`)

		_, err := core.ReadRecipeContent(arrayMapErrorData)
		assert.Error(t, err, "Should return error for unknown property in []map[string]interface{} case")
		assert.Contains(t, err.Error(), "dependency \"test_pkg\": unknown property: \"bad_property\"")
	})
}

// Created by GitHub Copilot
func TestReadRecipeContent_DefaultCase(t *testing.T) {
	core := Core{}

	// Test default case for unknown dependency type - line 324
	t.Run("Error in default case for unknown type", func(t *testing.T) {
		// Create TOML data with numeric dependency value (unsupported type)
		defaultCaseErrorData := []byte(`version = "0"

[dependency]
  test_pkg = 123
`)

		_, err := core.ReadRecipeContent(defaultCaseErrorData)
		assert.Error(t, err, "Should return error for unknown dependency type in default case")
		assert.Contains(t, err.Error(), "recipe, dependency test_pkg: unknown type", err.Error())
	})
}

// Created by GitHub Copilot
func TestReadRecipeContent_ConanEngineDefaultAndArchiveRepos(t *testing.T) {
	core := Core{}
	core.util = util.NewUtilAPI()

	// Test lines 334-338: setting default Conan engine when reference is set but installer type is empty
	// Test lines 344-346: setting ArchiveRepos when not nil
	t.Run("Default Conan engine for package with reference and ArchiveRepos", func(t *testing.T) {
		// Create TOML data with package that has reference but no installer type and archive-repos
		conanEngineDefaultData := []byte(`version = "0"

[dependency]
  test_pkg = [{ ref = "test_pkg/1.0.0@user/channel", version = "1.0.0" }]

[engine]
  archive-repos = [
    "https://example.com/archive1",
    "https://example.com/archive2"
  ]
`)

		result, err := core.ReadRecipeContent(conanEngineDefaultData)
		assert.NoError(t, err, "Should successfully parse TOML with reference and archive-repos")
		assert.NotNil(t, result, "Result should not be nil")
		assert.Equal(t, 1, len(result.Packages), "Should have one package")

		// Test Conan engine default behavior
		pkg := result.Packages[0]
		assert.Equal(t, "test_pkg", pkg.Id, "Package ID should be test_pkg")
		assert.Equal(t, "1.0.0", pkg.Version, "Package version should be 1.0.0")
		assert.Equal(t, "test_pkg/1.0.0@user/channel", pkg.Reference, "Package reference should be set")
		assert.Equal(t, "conan", pkg.InstallerType, "InstallerType should default to conan when reference is set")

		// Test ArchiveRepos setting
		assert.NotNil(t, result.ArchiveRepos, "ArchiveRepos should not be nil")
		assert.Equal(t, 2, len(result.ArchiveRepos), "Should have two archive repos")
		assert.Equal(t, "https://example.com/archive1", result.ArchiveRepos[0])
		assert.Equal(t, "https://example.com/archive2", result.ArchiveRepos[1])
	})
}

func TestIsTestEnvironment(t *testing.T) {
	// Save original values
	originalUseForTest := useForTest
	originalEnv := os.Getenv("UNIT_TESTING_ACTIVE")
	defer func() {
		useForTest = originalUseForTest
		os.Setenv("UNIT_TESTING_ACTIVE", originalEnv)
	}()

	t.Run("Returns true when useForTest is true", func(t *testing.T) {
		useForTest = true
		os.Setenv("UNIT_TESTING_ACTIVE", "0")

		result := isTestEnvironment("/some/path/production.exe")

		assert.True(t, result)
		useForTest = false // Reset for next subtest
	})

	t.Run("Returns true when UNIT_TESTING_ACTIVE is 1", func(t *testing.T) {
		useForTest = false
		os.Setenv("UNIT_TESTING_ACTIVE", "1")

		result := isTestEnvironment("/some/path/production.exe")

		assert.True(t, result)
	})

	t.Run("Returns true when exe contains test or _debug_", func(t *testing.T) {
		useForTest = false
		os.Setenv("UNIT_TESTING_ACTIVE", "0")

		// Test with "test" in basename
		result := isTestEnvironment("/some/path/mytest.exe")
		assert.True(t, result, "should return true when basename contains 'test'")

		// Test with "_debug_" in basename
		result = isTestEnvironment("/some/path/slt_debug_build.exe")
		assert.True(t, result, "should return true when basename contains '_debug_'")
	})

	t.Run("Returns false for production executable", func(t *testing.T) {
		useForTest = false
		os.Setenv("UNIT_TESTING_ACTIVE", "0")

		result := isTestEnvironment("/some/path/slt.exe")

		assert.False(t, result)
	})
}

func TestReadRecipeContent_PreservesOrder_Pkg2(t *testing.T) {
	core := Core{}
	core.util = util.NewUtilAPI()
	data, err := os.ReadFile(filenameRecipePkg2)
	assert.NoError(t, err)

	recipe, err := core.ReadRecipeContent(data)
	assert.NoError(t, err)
	assert.NotNil(t, recipe)

	expectedOrder := []string{
		"zigbee",
		"matter",
		"thread",
		"wiseconnect",
		"bluetooth",
		"rail",
		"slc",
		"undefined_conan_pkg",
		"zap",
		"zap",
		"PkgA",
	}

	actualOrder := make([]string, len(recipe.Packages))
	for i, pkg := range recipe.Packages {
		actualOrder[i] = pkg.Id
	}

	assert.Equal(t, expectedOrder, actualOrder,
		"Package order should match the order in the TOML file")
}

func TestReadRecipeContent_PreservesOrder_LockFile(t *testing.T) {
	core := Core{}
	core.util = util.NewUtilAPI()
	data, err := os.ReadFile(filenameLockFile)
	assert.NoError(t, err)

	recipe, err := core.ReadRecipeContent(data)
	assert.NoError(t, err)
	assert.NotNil(t, recipe)

	expectedOrder := []string{
		"base_sdk",
		"board_drivers",
		"boards",
		"bootloader",
		"bootloader_interface",
		"bootloader_interface_trustzone",
		"cmsis",
		"cmsis_common",
		"commander",
		"common_15_4",
		"coremark",
		"delta_dfu",
		"devices",
		"freertos",
		"gcc-arm-none-eabi",
		"glib",
		"java21",
		"micriumos",
		"pintool",
		"platform",
		"platform_common",
		"platform_common_apps",
		"platform_core",
		"printf",
		"python",
		"rail_library",
		"security_libcryptosoc",
		"security_mbedtls",
		"security_mbedtls_source",
		"security_se_cpc",
		"security_se_manager",
		"security_sxsymcrypt",
		"security_tfm",
		"security_trustzone",
		"segger",
		"slc-cli",
		"test_package_cross",
		"unity_test_framework",
		"usb",
		"zap",
		"zigbee",
	}

	actualOrder := make([]string, len(recipe.Packages))
	for i, pkg := range recipe.Packages {
		actualOrder[i] = pkg.Id
	}

	assert.Equal(t, expectedOrder, actualOrder,
		"Package order should match the order in the lock file")
}

func TestReadRecipeContent_InvalidPackageVersion(t *testing.T) {
	core := Core{}
	core.util = util.NewUtilAPI()

	data := []byte(`version = "0"

[dependency]
  commander = [{ installer = "archive", type = "tools", version = "1.16.13@silabs" }]
`)

	recipe, err := core.ReadRecipeContent(data)
	assert.Nil(t, recipe)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "recipe is not valid:")
	assert.Contains(t, err.Error(), "invalid version")
	assert.Contains(t, err.Error(), "1.16.13@silabs")
	assert.Contains(t, err.Error(), "contains disallowed character \"@\"")
}

// TestCore_setSettingsInEngineParams covers every branch of
// setSettingsInEngineParams:
//   - nil userRecipe: early return, engineParams left untouched
//   - empty Settings AND empty EngineSettings (nil maps and explicit empty
//     maps): early return, engineParams left untouched
//   - userRecipe.Settings keys that match metadata.SltCoreSettings are filtered out
//   - userRecipe.Settings non-core entries are emitted as "<name>=<value>"
//   - userRecipe.EngineSettings entries for the requested engine are stripped
//     of the "<engine>." prefix and emitted as "<name>=<value>"
//   - userRecipe.EngineSettings entries for *other* engines are ignored
//   - empty engine name yields no engine-settings contribution
//     (GetEngineSettings("") returns nil)
//   - if all userRecipe.Settings are filtered AND no engine match is found,
//     engineParams.Settings is NOT overwritten (the trailing len > 0 guard)
//   - if at least one entry survives, engineParams.Settings IS overwritten
//   - values containing "=" are passed through verbatim
func TestCore_setSettingsInEngineParams(t *testing.T) {
	tests := []struct {
		name            string
		engine          string
		userRecipe      *metadata.Recipe
		initialParams   *enginesapi.EngineParams
		expectedParams  []string // nil => see expectUntouched
		expectUntouched bool     // when true, ep.Settings must equal initialParams.Settings
	}{
		{
			name:            "nil userRecipe leaves engineParams.Settings untouched",
			engine:          metadata.ConanEngine,
			userRecipe:      nil,
			initialParams:   &enginesapi.EngineParams{Settings: []string{"pre=existing"}},
			expectUntouched: true,
		},
		{
			name:            "userRecipe with both maps nil leaves engineParams.Settings untouched",
			engine:          metadata.ConanEngine,
			userRecipe:      &metadata.Recipe{},
			initialParams:   &enginesapi.EngineParams{Settings: []string{"pre=existing"}},
			expectUntouched: true,
		},
		{
			name:   "userRecipe with explicitly empty (non-nil) maps leaves engineParams.Settings untouched",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				Settings:       map[string]string{},
				EngineSettings: map[string]string{},
			},
			initialParams:   &enginesapi.EngineParams{Settings: []string{"pre=existing"}},
			expectUntouched: true,
		},
		{
			name:   "only SLT-core Settings are filtered out and no engine settings - leaves engineParams.Settings untouched",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				Settings: map[string]string{metadata.DependencyCheckSetting: "true"},
			},
			initialParams:   &enginesapi.EngineParams{Settings: []string{"pre=existing"}},
			expectUntouched: true,
		},
		{
			name:   "single non-core Setting is emitted as name=value",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				Settings: map[string]string{"toolchain": "gcc"},
			},
			initialParams:  &enginesapi.EngineParams{},
			expectedParams: []string{"toolchain=gcc"},
		},
		{
			name:   "Settings core entries are filtered and non-core entries are emitted",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				Settings: map[string]string{
					metadata.DependencyCheckSetting: "true",
					"toolchain":                     "gcc",
					"compiler":                      "msvc",
				},
			},
			initialParams:  &enginesapi.EngineParams{},
			expectedParams: []string{"toolchain=gcc", "compiler=msvc"},
		},
		{
			name:   "EngineSettings for the requested engine are stripped of prefix",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				EngineSettings: map[string]string{
					"conan.build_type":       "release",
					"conan.compiler.version": "14.2.rel1",
				},
			},
			initialParams:  &enginesapi.EngineParams{},
			expectedParams: []string{"build_type=release", "compiler.version=14.2.rel1"},
		},
		{
			name:   "EngineSettings only for other engines are ignored - leaves engineParams.Settings untouched",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				EngineSettings: map[string]string{
					"archive.build_type": "debug",
					"archive.platform":   "linux",
				},
			},
			initialParams:   &enginesapi.EngineParams{Settings: []string{"pre=existing"}},
			expectUntouched: true,
		},
		{
			name:   "Settings (core filtered) and EngineSettings (other engines filtered) combine for the requested engine",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				Settings: map[string]string{
					metadata.DependencyCheckSetting: "true",
					"toolchain":                     "gcc",
				},
				EngineSettings: map[string]string{
					"conan.build_type":   "release",
					"archive.build_type": "debug",
				},
			},
			initialParams:  &enginesapi.EngineParams{},
			expectedParams: []string{"toolchain=gcc", "build_type=release"},
		},
		{
			name:   "pre-existing engineParams.Settings is overwritten when new settings exist",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				Settings: map[string]string{"toolchain": "gcc"},
			},
			initialParams:  &enginesapi.EngineParams{Settings: []string{"old1=v1", "old2=v2"}},
			expectedParams: []string{"toolchain=gcc"},
		},
		{
			name:   "empty engine name discards EngineSettings but keeps Settings",
			engine: "",
			userRecipe: &metadata.Recipe{
				Settings: map[string]string{"toolchain": "gcc"},
				EngineSettings: map[string]string{
					"conan.build_type": "release",
				},
			},
			initialParams:  &enginesapi.EngineParams{},
			expectedParams: []string{"toolchain=gcc"},
		},
		{
			name:   "Setting value containing '=' is passed through verbatim",
			engine: metadata.ConanEngine,
			userRecipe: &metadata.Recipe{
				Settings: map[string]string{"flags": "-O2 -DFOO=1"},
				EngineSettings: map[string]string{
					"conan.options": "shared=True",
				},
			},
			initialParams:  &enginesapi.EngineParams{},
			expectedParams: []string{"flags=-O2 -DFOO=1", "options=shared=True"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ep := tt.initialParams
			require.NotNil(t, ep, "test setup error: initialParams must be non-nil")

			initialSnapshot := append([]string(nil), ep.Settings...)

			setSettingsInEngineParams(tt.engine, ep, tt.userRecipe)

			if tt.expectUntouched {
				assert.Equal(t, initialSnapshot, ep.Settings,
					"engineParams.Settings must be untouched")
				return
			}

			// Settings come from a Go map, so ordering is non-deterministic;
			// compare as multisets.
			assert.ElementsMatch(t, tt.expectedParams, ep.Settings,
				"engineParams.Settings content mismatch (order-insensitive)")
		})
	}
}

// TestMakeRestrictedURLResolver tests all branches of makeRestrictedURLResolver.
func TestMakeRestrictedURLResolver(t *testing.T) {
	origGetAuth := getAuthFn
	origGetArchiveURL := getArchiveURLFn
	defer func() {
		getAuthFn = origGetAuth
		getArchiveURLFn = origGetArchiveURL
	}()

	t.Run("returns nil when GetAuth errors", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return nil, fmt.Errorf("keyring unavailable")
		}
		resolver := makeRestrictedURLResolver()
		assert.Nil(t, resolver)
	})

	t.Run("returns nil when Auth is nil", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return nil, nil
		}
		resolver := makeRestrictedURLResolver()
		assert.Nil(t, resolver)
	})

	t.Run("returns nil when Token is nil", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: nil}, nil
		}
		resolver := makeRestrictedURLResolver()
		assert.Nil(t, resolver)
	})

	t.Run("returns nil when AccessToken is empty", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: &auth.Token{AccessToken: ""}}, nil
		}
		resolver := makeRestrictedURLResolver()
		assert.Nil(t, resolver)
	})

	t.Run("returns resolver when authenticated", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: &auth.Token{AccessToken: "valid-token"}}, nil
		}
		resolver := makeRestrictedURLResolver()
		assert.NotNil(t, resolver)
	})

	t.Run("resolver returns download URL on success", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: &auth.Token{AccessToken: "valid-token"}}, nil
		}
		getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
			return mockArchiveURLResponse("https://s3.example.com/short-lived/" + archiveLink), nil
		}
		resolver := makeRestrictedURLResolver()
		assert.NotNil(t, resolver)

		url, err := resolver("my-archive-link")
		assert.Nil(t, err)
		assert.Equal(t, "https://s3.example.com/short-lived/my-archive-link", url)
	})

	t.Run("resolver returns error when API call fails", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: &auth.Token{AccessToken: "valid-token"}}, nil
		}
		getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
			return nil, fmt.Errorf("API unavailable")
		}
		resolver := makeRestrictedURLResolver()
		assert.NotNil(t, resolver)

		url, err := resolver("my-archive-link")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "restricted URL resolution failed")
		assert.Contains(t, err.Error(), "API unavailable")
		assert.Empty(t, url)
	})

	t.Run("resolver returns error when API returns nil result", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: &auth.Token{AccessToken: "valid-token"}}, nil
		}
		getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
			return nil, nil
		}
		resolver := makeRestrictedURLResolver()
		assert.NotNil(t, resolver)

		url, err := resolver("my-archive-link")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty response")
		assert.Empty(t, url)
	})

	t.Run("resolver returns error when url field is empty string", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: &auth.Token{AccessToken: "valid-token"}}, nil
		}
		getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
			return mockArchiveURLResponse(""), nil
		}
		resolver := makeRestrictedURLResolver()
		assert.NotNil(t, resolver)

		url, err := resolver("my-archive-link")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "did not return a valid download URL")
		assert.Empty(t, url)
	})

	t.Run("resolver returns error when data has no url field", func(t *testing.T) {
		getAuthFn = func() (*auth.Auth, error) {
			return &auth.Auth{Token: &auth.Token{AccessToken: "valid-token"}}, nil
		}
		getArchiveURLFn = func(archiveLink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
			return &metadata.SFResponse[metadata.ArchiveURLData]{
				Success: true,
				Message: "OK",
				Data:    metadata.ArchiveURLData{},
			}, nil
		}
		resolver := makeRestrictedURLResolver()
		assert.NotNil(t, resolver)

		url, err := resolver("my-archive-link")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "did not return a valid download URL")
		assert.Empty(t, url)
	})
}

// TestSaveLockFileRemoveBeforeWrite covers existing .lock is removed before rewrite.
func TestSaveLockFileRemoveBeforeWrite(t *testing.T) {
	tests := []struct {
		name           string
		fileName       string
		fileExists     bool
		removeErr      error
		wantRemove     bool
		wantErrContain string
	}{
		{
			name:       "existing .lock is removed then written",
			fileName:   "pkg.lock",
			fileExists: true,
			wantRemove: true,
		},
		{
			name:       "missing .lock skips remove",
			fileName:   "pkg.lock",
			fileExists: false,
			wantRemove: false,
		},
		{
			name:       "uppercase .LOCK is treated as lock",
			fileName:   "pkg.LOCK",
			fileExists: true,
			wantRemove: true,
		},
		{
			name:           "remove failure is returned",
			fileName:       "pkg.lock",
			fileExists:     true,
			removeErr:      errors.New("OSRemove error"),
			wantRemove:     true,
			wantErrContain: "OSRemove error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			systemMock := mockUtil.NewMockSystemAPI(ctrl)
			systemMock.EXPECT().OSIsNotExist(tt.fileName).Return(!tt.fileExists)
			if tt.wantRemove {
				systemMock.EXPECT().OSRemove(tt.fileName).Return(tt.removeErr)
			}

			core := NewCoreExt(nil, systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
			if tt.wantErrContain != "" {
				err := core.SaveLockFile(tt.fileName, &metadata.Recipe{Version: 2})
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrContain)
				return
			}

			tmpFile, err := os.CreateTemp(slttestlib.TempDir(t), "save-lock-*")
			require.NoError(t, err)
			require.NoError(t, tmpFile.Close())

			systemMock.EXPECT().OSCreate(tt.fileName).DoAndReturn(func(string) (*os.File, error) {
				return os.OpenFile(tmpFile.Name(), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
			})
			systemMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).DoAndReturn(
				func(f *os.File, b []byte) (int, error) {
					return f.Write(b)
				})

			require.NoError(t, core.SaveLockFile(tt.fileName, &metadata.Recipe{Version: 2}))

			data, err := os.ReadFile(tmpFile.Name())
			require.NoError(t, err)
			assert.Contains(t, string(data), `version = 2`)
		})
	}
}

// TestSaveLockFileAndSaveRecipeFileRealFS verifies SaveLockFile replaces an existing
// .lock and SaveRecipeFile rewrites a .slt without a prior remove step.
func TestSaveLockFileAndSaveRecipeFileRealFS(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	tempDir := slttestlib.TempDir(t)

	lockPath := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(lockPath, []byte("stale-lock-content\n"), 0o644))
	require.NoError(t, core.SaveLockFile(lockPath, &metadata.Recipe{
		Version: 2,
		Packages: []metadata.RecipePackage{
			{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		},
	}))
	lockData, err := os.ReadFile(lockPath)
	require.NoError(t, err)
	assert.NotContains(t, string(lockData), "stale-lock-content")
	assert.Contains(t, string(lockData), `version = 2`)
	assert.Contains(t, string(lockData), "pkgA")

	sltPath := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(sltPath, []byte("stale-slt-content\n"), 0o644))
	require.NoError(t, core.SaveRecipeFile(sltPath, &metadata.Recipe{Version: 1}))
	sltData, err := os.ReadFile(sltPath)
	require.NoError(t, err)
	assert.NotContains(t, string(sltData), "stale-slt-content")
	assert.Contains(t, string(sltData), `version = 1`)
}

// TestSaveLockFileOmitsSettingsAndSaveRecipeFileKeepsThem covers .lock writes skip
// settings; non-.lock recipe saves still persist them.
func TestSaveLockFileOmitsSettingsAndSaveRecipeFileKeepsThem(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	tempDir := slttestlib.TempDir(t)

	recipeWithSettings := &metadata.Recipe{
		Version: 2,
		Packages: []metadata.RecipePackage{
			{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
		},
		ConanRepos: []string{"https://conan.example.com"},
		Settings: map[string]string{
			metadata.DependencyCheckSetting: "true",
		},
		EngineSettings: map[string]string{
			"conan.compiler.version": "14.2.rel1",
		},
	}

	lockPath := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, core.SaveLockFile(lockPath, recipeWithSettings))
	lockData, err := os.ReadFile(lockPath)
	require.NoError(t, err)
	lockText := string(lockData)
	assert.Contains(t, lockText, "[dependency]")
	assert.Contains(t, lockText, "[engine]")
	assert.NotContains(t, lockText, "[settings]")
	assert.NotContains(t, lockText, "[conan.settings]")
	assert.NotContains(t, lockText, "dependency-check")
	assert.NotContains(t, lockText, "compiler.version")

	savedLock, err := core.ReadRecipeFile(lockPath)
	require.NoError(t, err)
	assert.Empty(t, savedLock.Settings)
	assert.Empty(t, savedLock.EngineSettings)

	sltPath := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, core.SaveRecipeFile(sltPath, recipeWithSettings))
	sltData, err := os.ReadFile(sltPath)
	require.NoError(t, err)
	sltText := string(sltData)
	assert.Contains(t, sltText, "[settings]")
	assert.Contains(t, sltText, "[conan.settings]")
	assert.Contains(t, sltText, "dependency-check")
	assert.Contains(t, sltText, "compiler.version")
}

func TestCore_SaveRecipeFile(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fileName string
		recipe   *metadata.Recipe
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var context Core
			gotErr := context.SaveRecipeFile(tt.fileName, tt.recipe)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("SaveRecipeFile() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("SaveRecipeFile() succeeded unexpectedly")
			}
		})
	}
}

func TestSaveRecipeFileSingleDependencyWriteShapes(t *testing.T) {
	tests := []struct {
		name       string
		packages   []metadata.RecipePackage
		wantSubstr []string
		wantAbsent []string
	}{
		{
			name: "version-only scalar",
			packages: []metadata.RecipePackage{
				{Id: "ninja", Version: "~"},
			},
			wantSubstr: []string{"ninja = \"~\""},
			wantAbsent: []string{"ninja = [{", "ninja = {"},
		},
		{
			name: "single inline table not wrapped in array",
			packages: []metadata.RecipePackage{
				{Id: "aiml", Version: ">=3.0.1 <3.0.2", InstallerType: metadata.ConanEngine, PreRelease: true, Channel: "2025-12"},
			},
			wantSubstr: []string{"aiml = {", "version = \">=3.0.1 <3.0.2\"", "installer = \"conan\"", "prerelease = true", "channel = \"2025-12\""},
			wantAbsent: []string{"aiml = [{"},
		},
		{
			name: "multi-version same id stays array",
			packages: []metadata.RecipePackage{
				{Id: "slc-cli", Version: "6.0.18", InstallerType: metadata.ArchiveEngine},
				{Id: "slc-cli", Version: "6.0.19", InstallerType: metadata.ArchiveEngine},
			},
			wantSubstr: []string{"slc-cli = [", "version = \"6.0.18\"", "version = \"6.0.19\""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			systemMock := mockUtil.NewMockSystemAPI(ctrl)
			systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
				_, err := os.Stat(path)
				return os.IsNotExist(err)
			}).AnyTimes()
			systemMock.EXPECT().OSCreate(gomock.Any()).DoAndReturn(os.Create).AnyTimes()
			systemMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).DoAndReturn(func(f *os.File, b []byte) (int, error) {
				return f.Write(b)
			}).AnyTimes()
			systemMock.EXPECT().OSRemove(gomock.Any()).DoAndReturn(os.Remove).AnyTimes()

			path := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
			core := Core{system: systemMock}
			require.NoError(t, core.SaveRecipeFile(path, &metadata.Recipe{
				Version:  1,
				Packages: tt.packages,
			}))
			body, err := os.ReadFile(path)
			require.NoError(t, err)
			got := string(body)
			for _, s := range tt.wantSubstr {
				assert.Contains(t, got, s)
			}
			for _, s := range tt.wantAbsent {
				assert.NotContains(t, got, s)
			}
		})
	}
}

func TestSaveRecipeFileRejectsLockAndPreservesOrder(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	tempDir := slttestlib.TempDir(t)

	t.Run("rejects .lock filename", func(t *testing.T) {
		err := core.SaveRecipeFile(filepath.Join(tempDir, "pkg.lock"), &metadata.Recipe{Version: 1})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not accept a .lock file")
	})

	t.Run("rejects uppercase .LOCK filename", func(t *testing.T) {
		err := core.SaveRecipeFile(filepath.Join(tempDir, "pkg.LOCK"), &metadata.Recipe{Version: 1})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not accept a .lock file")
	})

	t.Run("keeps package order and archive ref as given", func(t *testing.T) {
		sltPath := filepath.Join(tempDir, "pkg.slt")
		recipe := &metadata.Recipe{
			Version: 1,
			Packages: []metadata.RecipePackage{
				{Id: "z-pkg", Version: "2.0.0", InstallerType: metadata.ConanEngine, Reference: "z-pkg/2.0.0@silabs#rev"},
				{Id: "a-pkg", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "a-pkg/1.0.0"},
			},
		}
		require.NoError(t, core.SaveRecipeFile(sltPath, recipe))

		body, err := os.ReadFile(sltPath)
		require.NoError(t, err)
		text := string(body)
		zIdx := strings.Index(text, "z-pkg")
		aIdx := strings.Index(text, "a-pkg")
		require.GreaterOrEqual(t, zIdx, 0)
		require.GreaterOrEqual(t, aIdx, 0)
		assert.Less(t, zIdx, aIdx, "SaveRecipeFile must keep caller package order")
		assert.Contains(t, text, `ref = "a-pkg/1.0.0"`)
		assert.Contains(t, text, `ref = "z-pkg/2.0.0@silabs#rev"`)

		saved, err := core.ReadRecipeFile(sltPath)
		require.NoError(t, err)
		require.Len(t, saved.Packages, 2)
		assert.Equal(t, "z-pkg", saved.Packages[0].Id)
		assert.Equal(t, "a-pkg", saved.Packages[1].Id)
		assert.Equal(t, "a-pkg/1.0.0", saved.Packages[1].Reference)
	})
}
