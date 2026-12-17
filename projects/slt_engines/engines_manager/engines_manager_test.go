/*******************************************************************************
 * @file
 * @brief Tests discovery, initialization, and caching of installation-specific engines.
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

package enginesmanager

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	sltengine "slt/slt_engines/slt_engine"
	"slt/slt_libs/assets"
	mockApack "slt/slt_libs/mocks/apack"
	mock_enginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
)

const respJSON = `
[
	{
		"id": "com.silabs.ss.tool.launcher",
		"installerType": "p2",
		"label": "sdk explorer",
		"description": "blah",
		"version": "x.y.z",
		"targetLayout": "v6-backend",
		"dependencies": [
		 {
			"id": "com.silabs.ss.ui.feature",
			"version": "x.y.z"
		 },
		 {
			"id": "sdm",
			"version": "x.y.z"
		 },
		 {
			"id": "commander",
			"version": "x.y.z"
		 }
		]
	 },
	 {
		"id": "com.silabs.ss.ui.feature",
		"installerType": "p2",
		"label": "some ui feature",
		"version": "x.y.z",
		"targetLayout": "v6-ui"
	 },
	 {
		"id": "com.silabs.ss.backend.new.feature",
		"installerType": "p2",
		"label": "some user selectable backend feature",
		"version": "x.y.z",
		"targetLayout": "v6-backend"
	 },
	 {
		"id": "com.silabs.ss.backend.new.feature",
		"installerType": "p2",
		"label": "some new user selectable backend feature",
		"version": "x.y.z",
		"targetLayout": "v6-backend"
	 },
	 {
		"id": "com.silabs.ss.ui.new.feature",
		"installerType": "p2",
		"label": "some new user selectable ui feature",
		"version": "x.y.z",
		"targetLayout": "v6-ui"
	 }
]
`

var recipePkgsTest = []metadata.RecipePackage{
	{
		Id:         "pkgA",
		Version:    "1.2.3",
		PreRelease: true,
		Force:      true,
		User:       "my-user",
		Channel:    "my-channel",
	},
	{
		Id:          "pkgB",
		Version:     "3.2.3",
		PackageType: metadata.PackageTypeSoftware,
	},
}

var apackAPIMock *mockApack.MockApackAPI
var utilAPIMock *mockUtil.MockUtilAPI
var wingAPIMock *mockUtil.MockWingGoAPI
var engineApack enginesapi.EngineAPI
var enginesAPIMock *mock_enginesapi.MockEngineAPI
var engineManager EngineManager
var remotes = []string{"https:\\remote.test"}

func initMocks(t *testing.T) *gomock.Controller {
	mockController := gomock.NewController(t)
	apackAPIMock = mockApack.NewMockApackAPI(mockController)
	utilAPIMock = mockUtil.NewMockUtilAPI(mockController)
	enginesAPIMock = mock_enginesapi.NewMockEngineAPI(mockController)
	engineApack = newApackEngineExt("test", apackAPIMock, utilAPIMock)
	return mockController
}

func initEngineMocks(t *testing.T) *gomock.Controller {
	engines = nil
	sltEngineInfo = enginesapi.EngineInfo{}
	enginesInstallationDir = ""
	mockController := gomock.NewController(t)
	utilAPIMock = mockUtil.NewMockUtilAPI(mockController)
	utilAPIMock.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	wingAPIMock = mockUtil.NewMockWingGoAPI(mockController)
	enginesAPIMock = mock_enginesapi.NewMockEngineAPI(mockController)
	engineManager = EngineManager{
		util: utilAPIMock,
		wing: wingAPIMock,
	}
	return mockController
}

func TestLoadEngineCapturesActiveInstallation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	activeDir := slttestlib.TempDir(t)
	enginesInstallationDir = ""
	t.Cleanup(func() { enginesInstallationDir = "" })
	utilMock.EXPECT().SltDir().Times(1).Return(activeDir)
	manager := EngineManager{
		util: utilMock,
		installEngineFn: func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
			assert.Equal(t, activeDir, params.InstallDir)
			return &metadata.LocalPackage{Package: metadata.Package{Id: "conan", Version: "1.2.3"}}, nil
		},
	}
	localPkgs := []metadata.LocalPackage{}

	version, err := manager.loadEngine("conan", &localPkgs, nil)

	assert.NoError(t, err)
	assert.Equal(t, "1.2.3", version)
	assert.Len(t, localPkgs, 1)
}

func TestCheckAndUpdateEngineCapturesActiveInstallation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	engineMock := mock_enginesapi.NewMockEngineAPI(ctrl)
	activeDir := slttestlib.TempDir(t)
	enginesInstallationDir = ""
	t.Cleanup(func() { enginesInstallationDir = "" })
	utilMock.EXPECT().SltDir().Times(1).Return(activeDir)
	engineMock.EXPECT().Initialize().Times(1).Return("", nil)
	manager := EngineManager{
		util:       utilMock,
		sltVersion: "1.2.3",
		installEngineFn: func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
			assert.Equal(t, activeDir, params.InstallDir)
			return &metadata.LocalPackage{Package: metadata.Package{Id: "conan", Version: "1.2.3"}}, nil
		},
	}
	installed := []enginesapi.EngineInfo{{Name: "conan", Version: "1.2.2", API: engineMock}}
	localPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "conan", Version: "1.2.2"}}}

	version, err := manager.checkAndUpdateEngine(installed, 0, nil, &localPkgs)

	assert.NoError(t, err)
	assert.Equal(t, "1.2.3", version)
	assert.Equal(t, "1.2.3", localPkgs[0].Version)
}

func TestGetInstalledEnginesResetsCacheAfterActiveInstallationChange(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	previousDir := slttestlib.TempDir(t)
	activeDir := slttestlib.TempDir(t)
	engines = []enginesapi.EngineInfo{{Name: metadata.ConanEngine}}
	sltEngineInfo = enginesapi.EngineInfo{}
	enginesInstallationDir = previousDir
	t.Cleanup(func() {
		engines = nil
		sltEngineInfo = enginesapi.EngineInfo{}
		enginesInstallationDir = ""
	})

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Times(1).Return(activeDir)
	utilMock.EXPECT().GetConfigVal("engines").Times(1).Return(metadata.ConanEngine, nil)
	utilMock.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{}, nil)
	manager := EngineManager{util: utilMock}

	installed, err := manager.GetInstalledEngines()

	assert.NoError(t, err)
	assert.Equal(t, activeDir, enginesInstallationDir)
	assert.Len(t, installed, 1)
	assert.Equal(t, metadata.ArchiveEngine, installed[0].Name)
}

func installEngineTest(engineName string, wing util.WingGoAPI, assestApi assets.AssetsAPI, system util.SystemAPI, util util.UtilAPI) (*metadata.LocalPackage, error) {
	if engineName != "conan" {
		return nil, errors.New("Unknown engine")
	}
	return &metadata.LocalPackage{
		Package: metadata.Package{
			Id:      engineName,
			Version: "1.2.3",
		},
	}, nil
}

func TestGetEngines(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	wingSites := make([]*w_api.WingSite, 0)
	URL := "https:\\some.url"
	wingURL, _ := url.Parse(URL)
	wPkg := w_api.WingPackage{
		Url:     URL,
		Version: "1.2.3",
	}
	unzipDir := filepath.Join("dir", "slt", "engines", "conan")
	engineNames := metadata.ArchiveEngine + " " + metadata.ConanEngine
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return(engineNames, nil)
	utilAPIMock.EXPECT().GetConfigVal("mode").AnyTimes().Return("prod", nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("some uri", nil)
	wingAPIMock.EXPECT().SetRootDistroUrl("some uri").AnyTimes()
	wingAPIMock.EXPECT().ReadRemoteInfo().AnyTimes().Return(wingSites, wingURL, nil)
	wingAPIMock.EXPECT().SearchClosestPackage(gomock.Any(), gomock.Any(), gomock.Any(), true).AnyTimes().Return(&wPkg, nil)
	wingAPIMock.EXPECT().DownloadFileFromURL(URL, gomock.Any(), "").AnyTimes().Return(nil)
	wingAPIMock.EXPECT().SilabsDirectory().AnyTimes().Return("dir")
	wingAPIMock.EXPECT().Unzip(gomock.Any(), unzipDir).AnyTimes().Return(nil)
	utilAPIMock.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	enginesAPIMock.EXPECT().Initialize().MinTimes(1).Return("", nil)
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{
				Id:      "test-engine",
				Version: "1.2.3",
			},
		}, nil
	}

	// temporary override of function pointer to newApackEngine() to provide
	// mock object enginesAPIMock, which returns values for Initialize()
	newApackEngFn := engineManagerNewApackEngineFn
	defer func() { engineManagerNewApackEngineFn = newApackEngFn }()
	engineManagerNewApackEngineFn = func(engineName string) enginesapi.EngineAPI {
		return enginesAPIMock
	}

	engines, err := engineManager.GetEngines("", nil)

	assert.Nil(t, err)
	assert.Equal(t, 2, len(engines), "it shall be 2 engines created")
	enginesNames := []string{"archive", "conan"}
	for _, engineName := range enginesNames {
		idx := slices.IndexFunc(engines, func(p enginesapi.EngineInfo) bool { return p.Name == engineName })
		assert.True(t, idx >= 0)
	}
}

func TestGetEnginesErrorGetConfigVal(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("", errors.New("GetConfigVal error"))

	engines, err := engineManager.GetEngines("", nil)

	assert.Nil(t, engines)
	assert.EqualError(t, err, "GetConfigVal error")
}

func TestGetEnginesErrorReadLocals(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	engineNames := metadata.ArchiveEngine + " " + metadata.ConanEngine
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return(engineNames, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return(nil, errors.New("ReadLocals error"))

	engines, err := engineManager.GetEngines("", nil)

	assert.Nil(t, engines)
	assert.Contains(t, err.Error(), "ReadLocals error")
}

func TestGetEnginesErrorLoadEngine(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	engineNames := metadata.ArchiveEngine + " " + metadata.ConanEngine
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return(engineNames, nil)
	utilAPIMock.EXPECT().GetConfigVal("mode").AnyTimes().Return("", errors.New("GetConfigVal error"))
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id: "test",
			},
		},
	}, nil)
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{
				Id: "test-engine",
			},
		}, nil
	}

	engineManager.SetSltVersion("1.2.3")
	engines, err := engineManager.GetEngines("test", nil)

	assert.Nil(t, engines)
	assert.True(t, strings.Contains(err.Error(), "unknown engine: test"), err)
}

func TestGetInstalledEngines(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	localPkgsActual := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "conan",
				Version: "1.2.3",
			},
		},
	}
	engineNames := metadata.ArchiveEngine + " " + metadata.ConanEngine
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return(engineNames, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return(localPkgsActual, nil)

	engines, err := engineManager.GetInstalledEngines()

	assert.Nil(t, err)
	enginesNames := []string{"archive", "conan"}
	for _, engineName := range enginesNames {
		idx := slices.IndexFunc(engines, func(p enginesapi.EngineInfo) bool { return p.Name == engineName })
		assert.True(t, idx >= 0)
	}
}

func TestGetInstalledEnginesErrorUtil(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("", errors.New("GetConfigVal error"))

	_, err := engineManager.GetInstalledEngines()

	assert.EqualError(t, err, "GetConfigVal error")
}

func TestGetInstalledEnginesErrorReadlocals(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	engineNames := metadata.ArchiveEngine + " " + metadata.ConanEngine
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return(engineNames, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return(nil, errors.New("ReadLocals error"))

	_, err := engineManager.GetInstalledEngines()

	assert.EqualError(t, err, "ReadLocals error")
}

func TestSetLineConsumer(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()
	localPkgsActual := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "conan",
				Version: "1.2.3",
			},
		},
	}
	engineNames := metadata.ArchiveEngine + " " + metadata.ConanEngine
	utilAPIMock.EXPECT().GetConfigVal("engines").AnyTimes().Return(engineNames, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return(localPkgsActual, nil)

	err := engineManager.SetProgressInfo(&metadata.ProgressInfo{
		ProgressConsumer: lineConsumerTest,
	})

	assert.Nil(t, err)
}

// Created by GitHub Copilot
func TestCheckAndUpdateEngine_LocalBuild(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	engines := []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0"},
	}
	localPkgs := []metadata.LocalPackage{}

	// Test with local build version (0.0.1)
	engineManager.sltVersion = "0.0.1"

	version, err := engineManager.checkAndUpdateEngine(engines, 0, nil, &localPkgs)

	assert.Nil(t, err)
	assert.Equal(t, "", version)

	// Test with empty version
	engineManager.sltVersion = ""

	version, err = engineManager.checkAndUpdateEngine(engines, 0, nil, &localPkgs)

	assert.Nil(t, err)
	assert.Equal(t, "", version)
}

// Created by GitHub Copilot
func TestCheckAndUpdateEngine_UpdateNeeded_EngineNotFoundInLocals(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	engines := []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0"},
	}
	localPkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "other-engine", Version: "1.0.0"}},
	}
	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"},
	}

	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{Id: "test-engine", Version: "1.1.0"},
		}, nil
	}

	version, err := engineManager.checkAndUpdateEngine(engines, 0, manifest, &localPkgs)

	assert.NotNil(t, err)
	assert.Equal(t, "", version)
	assert.Contains(t, err.Error(), "test-engine engine update went wrong: engine was not found in local packages")
}

// Created by GitHub Copilot
func TestCheckAndUpdateEngine_UpdateSuccess(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	engines := []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0", API: enginesAPIMock},
	}
	enginesAPIMock.EXPECT().Initialize().MinTimes(1).Return("", nil)

	localPkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "test-engine", Version: "1.0.0"}},
		{Package: metadata.Package{Id: "other-engine", Version: "1.0.0"}},
	}
	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"},
	}

	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{Id: "test-engine", Version: "1.1.0"},
		}, nil
	}

	version, err := engineManager.checkAndUpdateEngine(engines, 0, manifest, &localPkgs)

	assert.Nil(t, err)
	assert.Equal(t, "1.1.0", version)
	// Verify that the local package was updated
	assert.Equal(t, "1.1.0", localPkgs[0].Version)
}

func TestGetOrInstallEngine_NewInstall_InitializeFailed(t *testing.T) {
	// simulate scenario were engine 'test-engine' is a new installed,
	// but error occurs during test-engine's initialzation
	includeLocalTestEnginePkg := false
	isProvideTestEnginePkgVersion := false
	isProvideTestEnginePkgVersionError := false

	Helper_GetOrInstallEngine_InitializeFailed(t, includeLocalTestEnginePkg,
		isProvideTestEnginePkgVersion,
		isProvideTestEnginePkgVersionError)
}

func TestGetOrInstallEngine_ExistingInstall_VersionError_InitializeFailed(t *testing.T) {
	// simulate scenario were engine 'test-engine' is existing installation,
	// but error occurs getting test-engine's version. this triggers re-installation
	// of 'test-engine', but engine initialzation fails
	includeLocalTestEnginePkg := true
	isProvideTestEnginePkgVersion := false
	isProvideTestEnginPkgVersionError := true

	Helper_GetOrInstallEngine_InitializeFailed(t, includeLocalTestEnginePkg,
		isProvideTestEnginePkgVersion,
		isProvideTestEnginPkgVersionError)
}

func TestGetOrInstallEngine_ExistingInstallWithVersion_InitializeFailed(t *testing.T) {
	// simulate scenario were engine 'test-engine' is existing installation,
	// but engine initialzation fails
	includeLocalTestEnginePkg := true
	isProvideTestEnginePkgVersion := true
	isProvideTestEnginPkgVersionError := false

	Helper_GetOrInstallEngine_InitializeFailed(t, includeLocalTestEnginePkg,
		isProvideTestEnginePkgVersion,
		isProvideTestEnginPkgVersionError)
}

// Created by GitHub Copilot
func TestCheckAndUpdateEngine_UpdateSuccess_MultiplePackages(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	engines := []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0", API: enginesAPIMock},
	}
	enginesAPIMock.EXPECT().Initialize().MinTimes(1).Return("", nil)

	localPkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "other-engine", Version: "2.0.0"}},
		{Package: metadata.Package{Id: "test-engine", Version: "1.0.0"}},
		{Package: metadata.Package{Id: "another-engine", Version: "3.0.0"}},
	}
	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"},
	}

	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{Id: "test-engine", Version: "1.1.0"},
		}, nil
	}

	version, err := engineManager.checkAndUpdateEngine(engines, 0, manifest, &localPkgs)

	assert.Nil(t, err)
	assert.Equal(t, "1.1.0", version)
	// Verify that the correct local package was updated
	assert.Equal(t, "2.0.0", localPkgs[0].Version) // other-engine unchanged
	assert.Equal(t, "1.1.0", localPkgs[1].Version) // test-engine updated
	assert.Equal(t, "3.0.0", localPkgs[2].Version) // another-engine unchanged
}

// Created by GitHub Copilot
func TestHandleExistingEngine_NilManifest(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines global variable with test engine
	engines = []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0", BuiltIn: false},
	}

	loader := &localPkgsLoader{
		localPkgs: []metadata.LocalPackage{},
		err:       nil,
		loaded:    true,
	}

	engineInfo, needsSave, err := engineManager.handleExistingEngine(0, nil, loader)

	assert.Nil(t, err)
	assert.False(t, needsSave)
	assert.Equal(t, "test-engine", engineInfo.Name)
	assert.Equal(t, "1.0.0", engineInfo.Version)
	assert.False(t, engineInfo.BuiltIn)
}

// Created by GitHub Copilot
func TestHandleExistingEngine_LoaderError(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines global variable with test engine
	engines = []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0", BuiltIn: false},
	}

	loader := &localPkgsLoader{
		localPkgs: nil,
		err:       errors.New("loader error"),
		loaded:    true,
	}

	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"},
	}

	engineInfo, needsSave, err := engineManager.handleExistingEngine(0, manifest, loader)

	assert.NotNil(t, err)
	assert.False(t, needsSave)
	assert.Contains(t, err.Error(), "error reading local info: loader error")
	assert.Equal(t, enginesapi.EngineInfo{}, engineInfo)
}

// Created by GitHub Copilot
func TestHandleExistingEngine_UpdateNeeded_Success(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines global variable with test engine
	engines = []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0", BuiltIn: false, API: enginesAPIMock},
	}
	enginesAPIMock.EXPECT().Initialize().MinTimes(1).Return("", nil)

	loader := &localPkgsLoader{
		localPkgs: []metadata.LocalPackage{
			{Package: metadata.Package{Id: "test-engine", Version: "1.0.0"}},
		},
		err:    nil,
		loaded: true,
	}

	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"}, // Newer version in manifest
	}

	// Set SLT version and install function to trigger successful update
	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{Id: "test-engine", Version: "1.1.0"},
		}, nil
	}

	engineInfo, needsSave, err := engineManager.handleExistingEngine(0, manifest, loader)

	assert.Nil(t, err)
	assert.True(t, needsSave) // Update occurred
	assert.Equal(t, "test-engine", engineInfo.Name)
	assert.Equal(t, "1.1.0", engineInfo.Version) // Version updated
	assert.False(t, engineInfo.BuiltIn)
	// Verify that the global engines slice was updated
	assert.Equal(t, "1.1.0", engines[0].Version)
}

func TestHandleExistingEngine_UpdateNeeded_InitializeFailed(t *testing.T) {
	// setup mocks
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// simulate engine 'test-engine' is installed as local package
	engines = []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0", BuiltIn: false, API: enginesAPIMock},
	}

	// configure apack_engine mock to simulate error on engines[index].API.Initialize()
	engineInitErrMsg := "failed to install config files"
	enginesAPIMock.EXPECT().Initialize().MinTimes(1).Return("", errors.New(engineInitErrMsg))

	// configure metadata loader with older version of engine 'test-engine'
	loader := &localPkgsLoader{
		localPkgs: []metadata.LocalPackage{
			{Package: metadata.Package{Id: "test-engine", Version: "1.0.0"}},
		},
		err:    nil,
		loaded: true,
	}

	// configure manifest with newer version of engine 'test-engine'
	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"}, // Newer version in manifest
	}

	// Set SLT version and install function to trigger successful update
	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{Id: "test-engine", Version: "1.1.0"},
		}, nil
	}

	// execute method to test behavior
	_, _, err := engineManager.handleExistingEngine(0, manifest, loader)

	// confirm expected error
	assert.NotNil(t, err)
	expectedErrMsg := fmt.Sprintf("error on engine test-engine update: Failed to initialize engine. Reason: %v", engineInitErrMsg)
	assert.Equal(t, expectedErrMsg, err.Error())
}

// Created by GitHub Copilot
func TestHandleExistingEngine_LazyLoaderNotLoaded(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines global variable with test engine
	engines = []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0", BuiltIn: false, API: enginesAPIMock},
	}
	enginesAPIMock.EXPECT().Initialize().MinTimes(1).Return("", nil)

	// Create a loader that simulates async loading
	loader := &localPkgsLoader{
		localPkgs: []metadata.LocalPackage{
			{Package: metadata.Package{Id: "test-engine", Version: "1.0.0"}},
		},
		err:    nil,
		loaded: false, // Not loaded yet
	}
	loader.wg.Add(1)
	go func() {
		defer loader.wg.Done()
		// Simulate async work
	}()

	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"},
	}

	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{Id: "test-engine", Version: "1.1.0"},
		}, nil
	}

	engineInfo, needsSave, err := engineManager.handleExistingEngine(0, manifest, loader)

	assert.Nil(t, err)
	assert.True(t, needsSave)
	assert.Equal(t, "test-engine", engineInfo.Name)
	assert.Equal(t, "1.1.0", engineInfo.Version)
	// Verify loader is now loaded
	assert.True(t, loader.loaded)
}

// Created by GitHub Copilot
func TestGetEngines_ArchiveEngine_Success(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines global variable with archive engine
	engines = []enginesapi.EngineInfo{
		{Name: "archive", Version: "", BuiltIn: true},
	}

	result, err := engineManager.GetEngines("archive", nil)

	assert.Nil(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "archive", result[0].Name)
	assert.True(t, result[0].BuiltIn)
}

// Created by GitHub Copilot
func TestGetEngines_ArchiveEngine_NotFound(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize empty engines slice (archive engine missing)
	engines = []enginesapi.EngineInfo{}

	result, err := engineManager.GetEngines("archive", nil)

	assert.Nil(t, result)
	assert.NotNil(t, err)
	assert.Equal(t, "SLT initialization error Archive engine is not found", err.Error())
}

// Created by GitHub Copilot
func TestGetEngines_ArchiveEngine_WithOtherEngines(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines with archive and other engines
	engines = []enginesapi.EngineInfo{
		{Name: "conan", Version: "1.0.0", BuiltIn: false},
		{Name: "archive", Version: "", BuiltIn: true},
		{Name: "other", Version: "2.0.0", BuiltIn: false},
	}

	result, err := engineManager.GetEngines("archive", nil)

	assert.Nil(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "archive", result[0].Name)
	assert.True(t, result[0].BuiltIn)
	// Verify only archive engine is returned, not other engines
	for _, engine := range result {
		assert.Equal(t, "archive", engine.Name)
	}
}

// Created by GitHub Copilot
func TestGetEngines_ArchiveEngine_CaseMatching(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines with archive engine
	engines = []enginesapi.EngineInfo{
		{Name: "archive", Version: "", BuiltIn: true},
	}

	// Test exact match (metadata.ArchiveEngine should be "archive")
	result, err := engineManager.GetEngines(metadata.ArchiveEngine, nil)

	assert.Nil(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "archive", result[0].Name)
	assert.True(t, result[0].BuiltIn)
}

// Created by GitHub Copilot
func TestGetEngines_ArchiveEngine_WithManifest(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// Initialize engines with archive engine
	engines = []enginesapi.EngineInfo{
		{Name: "archive", Version: "", BuiltIn: true},
	}

	manifest := []metadata.Package{
		{Id: "some-package", Version: "1.0.0"},
		{Id: "another-package", Version: "2.0.0"},
	}

	result, err := engineManager.GetEngines("archive", manifest)

	assert.Nil(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "archive", result[0].Name)
	assert.True(t, result[0].BuiltIn)
	// Manifest should be ignored for archive engine special case
}

// ================= HELPER METHODS ==============

/*
Execute getOrInstallEngine() with different flows to test apack_engine#Initialize() failure. test-engine
is engine to get or install

@param t testing framework object
@param includeLocalTestEnginePkg on true, simulate pacakge test-engine as installed package; on false,
simulate package test-engine as NOT installed package
@param isProvideTestEnginePkgVersion on true, simulate provide version for package test-engine; on false,
do not simulate providing version for package test-engine
@param isProvideTestEnginePkgVersionError on true, simulate error providing version for package test-engine;
on false, do not simulate failure to provide version for package test-engine
*/
func Helper_GetOrInstallEngine_InitializeFailed(t *testing.T, includeLocalTestEnginePkg bool,
	isProvideTestEnginePkgVersion bool,
	isProvideTestEnginePkgVersionError bool) {
	// set up mocks
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	// simulate installed packages
	localPkgs := []metadata.LocalPackage{}
	if includeLocalTestEnginePkg {
		localPkgs = append(localPkgs, metadata.LocalPackage{Package: metadata.Package{Id: "test-engine", Version: "1.1.0"}})
		localPkgs = append(localPkgs, metadata.LocalPackage{Package: metadata.Package{Id: "other-engine", Version: "1.0.0"}})
	}

	// simulate successful installation of pacakge test-engine
	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return &metadata.LocalPackage{
			Package: metadata.Package{Id: "test-engine", Version: "1.1.0"},
		}, nil
	}

	// temporary override of function pointer to newApackEngine() to provide
	// mock object enginesAPIMock, which returns error from Version() and/or Initialize()
	newApackEngFn := engineManagerNewApackEngineFn
	defer func() { engineManagerNewApackEngineFn = newApackEngFn }()
	engineManagerNewApackEngineFn = func(engineName string) enginesapi.EngineAPI {
		return enginesAPIMock
	}

	if isProvideTestEnginePkgVersionError {
		// simulate failure to get version for package test-engine
		// to trigger re-install flow
		enginesAPIMock.EXPECT().Version().MinTimes(1).Return("", errors.New("no version available"))
	} else if isProvideTestEnginePkgVersion {
		// simulate success to get version for package test-engine
		enginesAPIMock.EXPECT().Version().MinTimes(1).Return("1.1.0", nil)
	}

	// simulate failure during Initialize()
	errMsg := "failed to install config files"
	enginesAPIMock.EXPECT().Initialize().MinTimes(1).Return("", errors.New(errMsg))

	// test method behavior for engine 'test-engine'
	_, _, err := engineManager.getOrInstallEngine("test-engine", &localPkgs, nil)

	// confirm error returned
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errMsg)
}

func TestCheckAndUpdateEngine_InstallEngineFnError(t *testing.T) {
	// simulate scenario where engine update is needed (sltVersion != engine version),
	// but installEngineFn returns an error and the installed engine has different
	// major/minor than sltVersion. Expected behavior: return an incompatibility error.
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	engines := []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.0.0"},
	}
	localPkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "test-engine", Version: "1.0.0"}},
	}
	manifest := []metadata.Package{
		{Id: "test-engine", Version: "1.1.0"},
	}

	engineManager.sltVersion = "1.2.0"
	engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
		return nil, errors.New("install engine failed")
	}

	version, err := engineManager.checkAndUpdateEngine(engines, 0, manifest, &localPkgs)

	assert.EqualError(t, err, "test-engine engine version 1.0.0 is incompatible with slt version 1.2.0 after failed update")
	assert.Equal(t, "", version)
	// confirm localPkgs was not updated
	assert.Equal(t, "1.0.0", localPkgs[0].Version)
}

func TestCheckAndUpdateEngine_NoUpdateNeeded(t *testing.T) {
	// simulate scenario where sltVersion equals engine version, so no update
	// is performed and function returns empty version with nil error
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	engines := []enginesapi.EngineInfo{
		{Name: "test-engine", Version: "1.2.0"},
	}
	localPkgs := []metadata.LocalPackage{}

	engineManager.sltVersion = "1.2.0"

	version, err := engineManager.checkAndUpdateEngine(engines, 0, nil, &localPkgs)

	assert.Nil(t, err)
	assert.Equal(t, "", version)
}

func TestCheckAndUpdateEngine_InstallEngineFnError_MajorMinorCompatibility(t *testing.T) {
	tests := []struct {
		name          string
		sltVersion    string
		engineVersion string
		wantVersion   string
		wantErr       string
	}{
		{
			name:          "patch upgrade stays allowed",
			sltVersion:    "1.2.3",
			engineVersion: "1.2.4",
			wantVersion:   "1.2.4",
		},
		{
			name:          "patch downgrade stays allowed",
			sltVersion:    "1.2.3",
			engineVersion: "1.2.1",
			wantVersion:   "1.2.1",
		},
		{
			name:          "minor mismatch returns error",
			sltVersion:    "1.2.3",
			engineVersion: "1.1.3",
			wantErr:       "test-engine engine version 1.1.3 is incompatible with slt version 1.2.3 after failed update",
		},
		{
			name:          "major mismatch returns error",
			sltVersion:    "2.0.0",
			engineVersion: "1.2.3",
			wantErr:       "test-engine engine version 1.2.3 is incompatible with slt version 2.0.0 after failed update",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initEngineMocks(t)
			defer ctrl.Finish()

			engines := []enginesapi.EngineInfo{
				{Name: "test-engine", Version: tt.engineVersion},
			}
			localPkgs := []metadata.LocalPackage{
				{Package: metadata.Package{Id: "test-engine", Version: tt.engineVersion}},
			}
			manifest := []metadata.Package{
				{Id: "test-engine", Version: tt.sltVersion},
			}

			engineManager.sltVersion = tt.sltVersion
			engineManager.installEngineFn = func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
				return nil, errors.New("install engine failed")
			}

			version, err := engineManager.checkAndUpdateEngine(engines, 0, manifest, &localPkgs)

			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
				assert.Equal(t, "", version)
				assert.Equal(t, tt.engineVersion, localPkgs[0].Version)
				return
			}

			assert.Nil(t, err)
			assert.Equal(t, tt.wantVersion, version)
			assert.Equal(t, tt.engineVersion, localPkgs[0].Version)
		})
	}
}

func TestProcessEngine_ExistingArchiveEngineReturnsWithoutUpdate(t *testing.T) {
	ctrl := initEngineMocks(t)
	defer ctrl.Finish()

	engines = []enginesapi.EngineInfo{
		{
			Name:    metadata.ArchiveEngine,
			Version: "1.2.3",
			BuiltIn: true,
		},
		{
			Name:    metadata.ConanEngine,
			Version: "2.3.4",
		},
	}

	loader := &localPkgsLoader{
		readLocalsFn: func() ([]metadata.LocalPackage, error) {
			t.Fatal("readLocalsFn should not be called for existing archive engine")
			return nil, nil
		},
	}

	engineInfo, needsSave, err := engineManager.processEngine(metadata.ArchiveEngine, nil, loader)

	assert.NoError(t, err)
	assert.False(t, needsSave)
	assert.Equal(t, engines[0], engineInfo)
}
