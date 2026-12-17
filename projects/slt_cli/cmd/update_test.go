/*******************************************************************************
 * @file
 * @brief Tests command-line updates of SLT and installed packages.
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

package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"runtime"
	"strings"

	//"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	//"path/filepath"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/fatih/color"
	"github.com/golang/mock/gomock"
	"github.com/minio/selfupdate"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	//"slt/slt_core/commands"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockCore "slt/slt_libs/mocks/core"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
)

var expectedPkgs = []metadata.UpdatePkg{
	{
		OriginalPkg: &metadata.LocalPackage{
			Package: metadata.Package{
				Id:      "PkgA",
				Version: "1.2.3",
			},
		},
		UpdatedPkg: &metadata.LocalPackage{
			Package: metadata.Package{
				Id:      "PkgA",
				Version: "2.2.3",
			},
			Path: "my/new/path",
		},
	},
}

const testURL = "https://test.com/test.zip"

func applyMockSuccess(update io.Reader, opts selfupdate.Options) error {
	return nil
}

func applyMockFailure(update io.Reader, opts selfupdate.Options) error {
	return errors.New("selfupdate.Apply error")
}

func initUpdateMocks(t *testing.T) *gomock.Controller {
	ctrl := gomock.NewController(t)
	coreAPIMock = mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	enginesManagerAPIMock = mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesManagerAPI = enginesManagerAPIMock
	enginesAPIMock1 = mockEnginesapi.NewMockEngineAPI(ctrl)
	systemAPIMock = mockUtil.NewMockSystemAPI(ctrl)
	utilSystemAPI = systemAPIMock
	utilAPIMock = mockUtil.NewMockUtilAPI(ctrl)
	utilAPIMock.EXPECT().ValidateRefs(gomock.Any()).Return(nil).AnyTimes()
	utilAPI = utilAPIMock
	wingAPIMock = mockUtil.NewMockWingGoAPI(ctrl)
	wingAPI = wingAPIMock

	argJsonOutput = false
	updateSetup()

	return ctrl
}

func expectUpdateCheckUpdatesSettings(settings map[string]string) {
	if settings == nil {
		settings = map[string]string{}
	}
	utilAPIMock.EXPECT().GetSettings().Return(settings).AnyTimes()
}

func expectCoreLock() {
	coreAPIMock.EXPECT().WithCoreLock(gomock.Any()).DoAndReturn(func(action func() error) error {
		return action()
	}).AnyTimes()
}

func updateSetup() {
	sltUpdate = false
	engineName = ""
	forceUpdateVersion = ""
	updateList = false
	updateAll = false
	updatePath = ""
	updateNoCleanup = false
	updateDryRun = false
	updateCheckUpdates = true
	updateForce = false
	argSkipRunningCheck = false
	argFileName = ""
	argJsonOutput = false
	// Non-interactive so Update passes skipRunningCheck: false to core (core does its own running check)
	nonInteractive = true

	// Reset cobra Changed bits so a prior test's --check-updates=false does not
	// keep flagChanged=true after we restore updateCheckUpdates to the default.
	updateCmd.Flags().VisitAll(func(flag *pflag.Flag) {
		flag.Changed = false
	})
	updateCmd.PersistentFlags().VisitAll(func(flag *pflag.Flag) {
		flag.Changed = false
	})
}

func prepareSelfUpdatePkg() metadata.Package {
	wingAPIMock.EXPECT().DownloadFileFromURL(testURL, gomock.Any(), "").AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemAPIMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	utilAPIMock.EXPECT().SltDir().AnyTimes().Return(".")

	sltVersion = "2.0.0"
	curVersion, _ := semver.NewVersion(sltVersion)
	pkgVersion := curVersion.IncMajor()
	sltPkg := metadata.Package{
		Id:            "slt-cli",
		Version:       pkgVersion.String(),
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  testURL,
			},
		},
	}
	coreAPIMock.EXPECT().SearchPackagesOnRemotes("slt-cli", gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return([]metadata.Package{sltPkg}, nil)
	coreAPIMock.EXPECT().SearchManifestPackages("slt-cli", gomock.Any()).AnyTimes().Return([]metadata.Package{sltPkg}, nil)
	return sltPkg
}

func TestUpdateSelf(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	prepareSelfUpdatePkg()
	enginesInfo := []enginesapi.EngineInfo{
		{
			Name: metadata.ArchiveEngine,
			API:  enginesAPIMock1,
		},
	}
	f, err := os.Create(filepath.Join(slttestlib.TempDir(t), "test.test"))
	if err != nil {
		t.Fatal("Could not create file for test: " + err.Error())
	}
	defer f.Close()
	defer os.Remove("test.test")

	expectCoreLock()
	coreAPIMock.EXPECT().SyncTools(gomock.Any(), nil).AnyTimes().Return(nil, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ArchiveEngine, nil).AnyTimes().Return(enginesInfo, nil)
	systemAPIMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(f, nil)
	applyUpdateFn = applyMockSuccess
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return(enginesInfo, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	rootCmd.SetArgs([]string{"update", "--self"})
	sltUpdate = true
	forceUpdateVersion = ""
	engineName = ""

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err = rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Equal(t, "SLT core: updated to the version: 3.0.0\n", string(stdout))
	assert.Equal(t, "", string(stderr))

	_, err = engineUpdate("unknown engine")
	assert.EqualError(t, err, "engine unknown engine is not installed")
}

func TestEngineUpdateResponseUnknownEngine(t *testing.T) {
	initUpdateMocks(t)
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	_, err := engineUpdate("unknown engine")
	assert.EqualError(t, err, "engine unknown engine is not installed")

}

func TestUpdateSelfErrorSyncTools(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	prepareSelfUpdatePkg()
	f, err := os.Create(filepath.Join(slttestlib.TempDir(t), "test.test"))
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	defer f.Close()
	defer os.Remove("test.test")
	argJsonOutput = true
	coreAPIMock.EXPECT().SyncTools(gomock.Any(), nil).AnyTimes().Return(nil, errors.New("SyncTools error"))
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ArchiveEngine, nil).AnyTimes().Return([]enginesapi.EngineInfo{
		{
			Name: metadata.ArchiveEngine,
			API:  enginesAPIMock1,
		},
	}, nil)
	applyUpdateFn = applyMockSuccess
	systemAPIMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(f, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)

	res, err := sltSelfUpdate()

	assert.Nil(t, err)
	assert.True(t, strings.Contains(res, `{"SLTCoreVersion": `), res)
}

func TestUpdateSelfForce(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	sltPkg := prepareSelfUpdatePkg()
	enginesInfo := []enginesapi.EngineInfo{
		{
			Name: metadata.ArchiveEngine,
			API:  enginesAPIMock1,
		},
	}
	f, err := os.Create(filepath.Join(slttestlib.TempDir(t), "test.test"))
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	defer f.Close()
	defer os.Remove("test.test")
	expectCoreLock()
	coreAPIMock.EXPECT().SyncTools(gomock.Any(), nil).AnyTimes().Return(nil, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ArchiveEngine, nil).AnyTimes().Return(enginesInfo, nil)
	applyUpdateFn = applyMockSuccess
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return(enginesInfo, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)
	systemAPIMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(f, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)

	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update", "--self", "force-update", sltPkg.Version})
	sltUpdate = true
	forceUpdateVersion = sltPkg.Version
	engineName = ""
	err = rootCmd.Execute()

	w.Close()
	out, _ := io.ReadAll(r)
	assert.Nil(t, err)
	assert.Equal(t, "SLT core: updated to the version: 3.0.0\n", string(out))
}

func TestUpdateSelfFindPkgError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().SearchPackagesOnRemotes("slt-cli", gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return(nil, errors.New("SearchPackagesOnRemotes error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)

	res, err := sltSelfUpdate()

	assert.Equal(t, "", res)
	assert.EqualError(t, err, "SearchPackagesOnRemotes error")
}

func TestUpdateSelfError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().SearchPackagesOnRemotes("slt-cli", gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return(nil, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	sltUpdate = true
	forceUpdateVersion = ""
	engineName = ""

	ret, err := sltSelfUpdate()

	assert.Nil(t, err)
	assert.Equal(t, fmt.Sprintf("SLT Core current version %s: no updates available\n", sltVersion), ret)

	sltUpdate = true
	forceUpdateVersion = "5.5.5"
	engineName = ""
	ret, err = sltSelfUpdate()

	assert.Nil(t, err)
	assert.Equal(t, fmt.Sprintf("SLT Core current version %s: no updates to version %s available\n", sltVersion, forceUpdateVersion), ret)
}

func TestUpdateSelfOSIsNotExistError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().DownloadFileFromURL(testURL, gomock.Any(), "").AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	utilAPIMock.EXPECT().SltDir().AnyTimes().Return(".")
	sltVersion = "2.0.0"
	curVersion, _ := semver.NewVersion(sltVersion)
	pkgVersion := curVersion.IncMajor()
	sltPkg := metadata.Package{
		Id:            "slt-cli",
		Version:       pkgVersion.String(),
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  testURL,
			},
		},
	}
	coreAPIMock.EXPECT().SearchPackagesOnRemotes("slt-cli", gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return([]metadata.Package{sltPkg}, nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	sltUpdate = true
	forceUpdateVersion = sltPkg.Version
	engineName = ""

	_, err := sltSelfUpdate()

	assert.True(t, strings.HasPrefix(err.Error(), "cannot find update file:"))
}

func TestUpdateSelfOSOpenError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().DownloadFileFromURL(testURL, gomock.Any(), "").AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	utilAPIMock.EXPECT().SltDir().AnyTimes().Return(".")
	sltVersion = "2.0.0"
	curVersion, _ := semver.NewVersion(sltVersion)
	pkgVersion := curVersion.IncMajor()
	sltPkg := metadata.Package{
		Id:            "slt-cli",
		Version:       pkgVersion.String(),
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  testURL,
			},
		},
	}
	coreAPIMock.EXPECT().SearchPackagesOnRemotes("slt-cli", gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return([]metadata.Package{sltPkg}, nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemAPIMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(nil, errors.New("OSOpen error"))
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)

	sltUpdate = true
	forceUpdateVersion = sltPkg.Version
	engineName = ""
	_, err := sltSelfUpdate()

	assert.EqualError(t, err, "OSOpen error")
}

func TestUpdateSelfApplyUpdateError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	sltPkg := prepareSelfUpdatePkg()
	f, err := os.Create(filepath.Join(slttestlib.TempDir(t), "test.test"))
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	defer f.Close()
	defer os.Remove("test.test")
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)
	systemAPIMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(f, nil)
	applyUpdateFn = applyMockFailure
	sltUpdate = true
	forceUpdateVersion = sltPkg.Version
	engineName = ""

	_, err = sltSelfUpdate()

	assert.EqualError(t, err, "selfupdate.Apply error")
}

func TestUpdateEngine(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	defer func() {
		os.RemoveAll("./slt/")
	}()

	conanPkg := metadata.Package{
		Id:      metadata.ConanEngine,
		Version: "2.0.0",
		Archives: []metadata.Archive{
			{
				OS:   "windows",
				Arch: "amd64",
				URL:  "https://url.com",
			},
			{
				OS:   "linux",
				URL:  "https://url.com",
				Arch: "amd64",
			},
			{
				OS:   "darwin",
				URL:  "https://url.com",
				Arch: "amd64",
			},
			{
				OS:   "darwin",
				URL:  "https://url.com",
				Arch: "arm64",
			},
		},
	}
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      metadata.ConanEngine,
				Version: "1.0.0",
			},
		},
	}
	enginesInfo := []enginesapi.EngineInfo{
		{
			Name:    metadata.ConanEngine,
			API:     enginesAPIMock1,
			Version: "1.0.0",
		},
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	expectCoreLock()
	coreAPIMock.EXPECT().SearchPackagesOnRemotes(metadata.ConanEngine, gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return([]metadata.Package{conanPkg}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, nil).AnyTimes().Return(enginesInfo, nil)
	enginesAPIMock1.EXPECT().Initialize().MinTimes(1).Return("", nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	applyUpdateFn = applyMockSuccess
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return(enginesInfo, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return(localPkgs, nil)
	utilAPIMock.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), os.ModePerm).AnyTimes()
	wingAPIMock.EXPECT().DownloadFileFromURL("https://url.com", gomock.Any(), "").AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	wingAPIMock.EXPECT().SilabsDirectory().AnyTimes().Return(wd)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update", "--engine", "conan"})
	sltUpdate = false
	forceUpdateVersion = ""
	engineName = "conan"
	err = rootCmd.Execute()

	w.Close()
	out, _ := io.ReadAll(r)

	assert.Nil(t, err)
	assert.Equal(t, "conan updated to the version: 2.0.0\n", string(out))
}

func TestUpdateEngine_InitializeFailed(t *testing.T) {
	// set up mocks
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()

	// delete temp directory 'slt' after test completes
	defer func() {
		os.RemoveAll("./slt/")
	}()

	// simulate conan engine 2.0.0 available for update
	conanPkg := metadata.Package{
		Id:      metadata.ConanEngine,
		Version: "2.0.0",
		Archives: []metadata.Archive{
			{
				OS:   "windows",
				Arch: "amd64",
				URL:  "https://url.com",
			},
			{
				OS:   "linux",
				URL:  "https://url.com",
				Arch: "amd64",
			},
			{
				OS:   "darwin",
				URL:  "https://url.com",
				Arch: "amd64",
			},
			{
				OS:   "darwin",
				URL:  "https://url.com",
				Arch: "arm64",
			},
		},
	}
	// simulate conan engine 1.0.0 installed as local pkg
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      metadata.ConanEngine,
				Version: "1.0.0",
			},
		},
	}
	// simulate conan engine 1.0.0 installed
	enginesInfo := []enginesapi.EngineInfo{
		{
			Name:    metadata.ConanEngine,
			API:     enginesAPIMock1,
			Version: "1.0.0",
		},
	}
	// create temp dir 'slt' in CWD for simulating download and installation of new engine pkg
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	//configure mocks
	coreAPIMock.EXPECT().SearchPackagesOnRemotes(metadata.ConanEngine, gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return([]metadata.Package{conanPkg}, nil)
	enginesManagerAPIMock.EXPECT().GetEngines(metadata.ConanEngine, nil).AnyTimes().Return(enginesInfo, nil)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	applyUpdateFn = applyMockSuccess
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return(enginesInfo, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return(localPkgs, nil)
	utilAPIMock.EXPECT().SaveLocals(gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), os.ModePerm).AnyTimes()
	wingAPIMock.EXPECT().DownloadFileFromURL("https://url.com", gomock.Any(), "").AnyTimes().Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	wingAPIMock.EXPECT().SilabsDirectory().AnyTimes().Return(wd)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)

	// configure mock to simulate error from apackEngine.API.Initialize()
	errorMsg := "failed to install config files"
	enginesAPIMock1.EXPECT().Initialize().MinTimes(1).Return("", errors.New(errorMsg))

	// execute method to test behavior
	sltUpdate = false
	forceUpdateVersion = ""
	engineName = "conan"
	_, err = engineUpdate(metadata.ConanEngine)

	// confirm error returned
	assert.NotNil(t, err)

	// confirm error from apackEngine.API.Initialize()
	expectedErrMsg := fmt.Sprintf("Failed to initialize engine. Reason: %v", errorMsg)
	assert.EqualError(t, err, expectedErrMsg)
}

func TestUpdateEngineNotInstalled(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	defer func() {
		os.RemoveAll("./slt/")
	}()

	enginesInfo := []enginesapi.EngineInfo{
		{
			Name:    metadata.ConanEngine,
			API:     enginesAPIMock1,
			Version: "1.0.0",
		},
	}
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return(enginesInfo, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return([]metadata.LocalPackage{}, nil)

	_, err := engineUpdate("conan")
	assert.EqualError(t, err, "engine conan is not installed")
}

func TestUpdateEngineNoUpdatePkg(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	defer func() {
		os.RemoveAll("./slt/")
	}()
	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      metadata.ConanEngine,
				Version: "1.0.0",
			},
		},
	}
	enginesInfo := []enginesapi.EngineInfo{
		{
			Name:    metadata.ConanEngine,
			API:     enginesAPIMock1,
			Version: "1.0.0",
		},
	}
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return(enginesInfo, nil)
	utilAPIMock.EXPECT().ReadLocals().AnyTimes().Return(localPkgs, nil)
	coreAPIMock.EXPECT().SearchPackagesOnRemotes(metadata.ConanEngine, gomock.Any(), metadata.ArchiveEngine).AnyTimes().Return([]metadata.Package{}, nil)
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("blah", nil)

	res, err := engineUpdate("conan")
	assert.Nil(t, err)
	assert.True(t, strings.Contains(res, "no updates found"))
}

func TestUpdateEngineWrongEngine(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	ret, err := engineUpdate(metadata.ArchiveEngine)
	assert.Nil(t, err)
	assert.Equal(t, "Archive engine is built-in to slt_cli, use 'slt update' command to update it", ret)

	forceUpdateVersion = ""
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, errors.New("GetInstalledEngines error"))
	_, err = engineUpdate("")
	assert.EqualError(t, err, "GetInstalledEngines error")

	enginesManagerAPIMock.EXPECT().GetEngines("test", nil).AnyTimes().Return(nil, errors.New("GetEngines error"))
	_, err = engineUpdate("test")
	assert.EqualError(t, err, "GetInstalledEngines error")
}

func TestUpdateEngineReadLocalsError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{
		{
			Name:    metadata.ConanEngine,
			API:     enginesAPIMock1,
			Version: "1.0.0",
		},
	}, nil)
	utilAPIMock.EXPECT().ReadLocals().Times(1).Return(nil, errors.New("ReadLocals error"))

	_, err := engineUpdate(metadata.ConanEngine)

	assert.EqualError(t, err, "ReadLocals error")
}

func TestUpdateHelp(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().FileExists(gomock.Any()).Return(false).AnyTimes()

	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"update"})

	err := rootCmd.Execute()

	assert.Nil(t, err)
	assert.True(t, strings.Contains(actual.String(), "update [id id ...]"), actual.String())
}

func TestUpdateRecipeFromFileFlag(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(nil)

	recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	coreAPIMock.EXPECT().UpdateRecipe(commands.Args{
		metadata.ArgFileName:     recipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgCheckUpdates: true,
		metadata.ArgForce:        false,
	}).Times(1).Return("install ok", nil)

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update", "-f", recipe})
	err := rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Contains(t, string(out), "install ok")
}

func TestUpdateRecipeFromDefaultPkgSlt(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(nil)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	defaultRecipe := filepath.Join(cwd, "pkg.slt")
	utilAPIMock.EXPECT().FileExists(defaultRecipe).Return(true).Times(1)
	coreAPIMock.EXPECT().UpdateRecipe(commands.Args{
		metadata.ArgFileName:     defaultRecipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgCheckUpdates: true,
		metadata.ArgForce:        false,
	}).Times(1).Return("install from default", nil)

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update"})
	err = rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Contains(t, string(out), "Using local directory pkg.slt")
	assert.Contains(t, string(out), "install from default")
}

func TestUpdateRecipeRejectsLockExtension(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()

	rescueErr := color.Error
	defer func() { color.Error = rescueErr }()
	r, w, _ := os.Pipe()
	color.Error = w

	rootCmd.SetArgs([]string{"update", "-f", "pkg.lock"})
	_ = rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.Contains(t, string(out), "recipe update does not accept a .lock file")
}

func TestUpdateRecipeRejectsConflicts(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "with package id", args: []string{"update", "-f", "pkg.slt", "PkgA"}},
		{name: "with path", args: []string{"update", "-f", "pkg.slt", "-p", "some/path"}},
		{name: "with all", args: []string{"update", "-f", "pkg.slt", "-a"}},
		{name: "with list", args: []string{"update", "-f", "pkg.slt", "-l"}},
		{name: "with self", args: []string{"update", "-f", "pkg.slt", "--self"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initUpdateMocks(t)
			defer ctrl.Finish()

			rescueErr := color.Error
			defer func() { color.Error = rescueErr }()
			r, w, _ := os.Pipe()
			color.Error = w

			rootCmd.SetArgs(tt.args)
			_ = rootCmd.Execute()
			w.Close()
			out, _ := io.ReadAll(r)

			assert.Contains(t, string(out), "wrong arguments: -f/--file cannot be combined")
		})
	}
}

func TestUpdateDryRunFromFileFlag(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(nil)

	recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	require.NoError(t, os.WriteFile(recipe, []byte("placeholder"), 0o644))
	utilAPIMock.EXPECT().FileExists(recipe).Return(true).Times(1)

	coreAPIMock.EXPECT().UpdateRecipeDryRun(commands.Args{
		metadata.ArgFileName:     recipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgDryRun:       true,
		metadata.ArgCheckUpdates: true,
		metadata.ArgForce:        false,
	}).Times(1).Return("Package Changes:\n\nnone\n\nUnchanged Packages:\n\nnone", nil)

	rescueStdout := os.Stdout
	rescueOutput := color.Output
	defer func() {
		os.Stdout = rescueStdout
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	color.Output = w

	rootCmd.SetArgs([]string{"update", "--dry-run", "-f", recipe})
	err := rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Contains(t, string(out), "Package Changes:")
	assert.Contains(t, string(out), "Unchanged Packages:")
}

func TestUpdateDryRunFromDefaultPkgSlt(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(nil)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	defaultRecipe := filepath.Join(cwd, "pkg.slt")
	utilAPIMock.EXPECT().FileExists(defaultRecipe).Return(true).Times(1)
	coreAPIMock.EXPECT().UpdateRecipeDryRun(commands.Args{
		metadata.ArgFileName:     defaultRecipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgDryRun:       true,
		metadata.ArgCheckUpdates: true,
		metadata.ArgForce:        false,
	}).Times(1).Return("dry-run ok", nil)

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update", "--dry-run"})
	err = rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Contains(t, string(out), "dry-run ok")
}

func TestUpdateDryRunWithoutPkgSltShowsHelp(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().FileExists(gomock.Any()).Return(false).AnyTimes()

	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"update", "--dry-run"})

	err := rootCmd.Execute()

	assert.Nil(t, err)
	assert.True(t, strings.Contains(actual.String(), "update [id id ...]"), actual.String())
}

func TestUpdateDryRunMissingExplicitFileErrors(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()

	missing := filepath.Join(slttestlib.TempDir(t), "missing.slt")
	absMissing, err := filepath.Abs(missing)
	require.NoError(t, err)
	utilAPIMock.EXPECT().FileExists(absMissing).Return(false).Times(1)

	rescueErr := color.Error
	defer func() { color.Error = rescueErr }()
	r, w, _ := os.Pipe()
	color.Error = w

	rootCmd.SetArgs([]string{"update", "--dry-run", "-f", missing})
	_ = rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.Contains(t, string(out), "recipe file does not exist")
}

func TestUpdateDryRunRejectsLockExtension(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()

	lockPath := filepath.Join(slttestlib.TempDir(t), "pkg.lock")
	require.NoError(t, os.WriteFile(lockPath, []byte("lock"), 0o644))
	utilAPIMock.EXPECT().FileExists(lockPath).Return(true).Times(1)

	rescueErr := color.Error
	defer func() { color.Error = rescueErr }()
	r, w, _ := os.Pipe()
	color.Error = w

	rootCmd.SetArgs([]string{"update", "--dry-run", "-f", lockPath})
	_ = rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.Contains(t, string(out), "recipe update does not accept a .lock file")
}

func TestUpdateDryRunRejectsConflicts(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "with package id", args: []string{"update", "--dry-run", "PkgA"}},
		{name: "with path", args: []string{"update", "--dry-run", "-p", "some/path"}},
		{name: "with all", args: []string{"update", "--dry-run", "-a"}},
		{name: "with list", args: []string{"update", "--dry-run", "-l"}},
		{name: "with self", args: []string{"update", "--dry-run", "--self"}},
		{name: "with file and id", args: []string{"update", "--dry-run", "-f", "pkg.slt", "PkgA"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initUpdateMocks(t)
			defer ctrl.Finish()

			rescueErr := color.Error
			defer func() { color.Error = rescueErr }()
			r, w, _ := os.Pipe()
			color.Error = w

			rootCmd.SetArgs(tt.args)
			_ = rootCmd.Execute()
			w.Close()
			out, _ := io.ReadAll(r)

			assert.Contains(t, string(out), "wrong arguments: --dry-run applies only to recipe update")
		})
	}
}

func TestUpdateCheckUpdatesRejectsConflicts(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "with package id", args: []string{"update", "--check-updates", "PkgA"}},
		{name: "with path", args: []string{"update", "--check-updates", "-p", "some/path"}},
		{name: "with all", args: []string{"update", "--check-updates", "-a"}},
		{name: "with list", args: []string{"update", "--check-updates", "-l"}},
		{name: "with self", args: []string{"update", "--check-updates", "--self"}},
		{name: "with file and id", args: []string{"update", "-f", "pkg.slt", "--check-updates", "PkgA"}},
		{name: "dry-run with all and check-updates", args: []string{"update", "--dry-run", "--check-updates", "-a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initUpdateMocks(t)
			defer ctrl.Finish()

			rescueErr := color.Error
			defer func() { color.Error = rescueErr }()
			r, w, _ := os.Pipe()
			color.Error = w

			rootCmd.SetArgs(tt.args)
			_ = rootCmd.Execute()
			w.Close()
			out, _ := io.ReadAll(r)

			assert.Contains(t, string(out), "wrong arguments:")
			assert.Contains(t, string(out), "only to recipe update")
			assert.Contains(t, string(out), "cannot be combined with")
		})
	}
}

func TestUpdateDryRunWithCheckUpdatesAllowed(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(nil)

	recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	require.NoError(t, os.WriteFile(recipe, []byte("placeholder"), 0o644))
	utilAPIMock.EXPECT().FileExists(recipe).Return(true).Times(1)

	coreAPIMock.EXPECT().UpdateRecipeDryRun(commands.Args{
		metadata.ArgFileName:     recipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgDryRun:       true,
		metadata.ArgCheckUpdates: false,
		metadata.ArgForce:        false,
	}).Times(1).Return("Package Changes:\n\nnone\n\nUnchanged Packages:\n\nnone", nil)

	rescueStdout := os.Stdout
	rescueOutput := color.Output
	defer func() {
		os.Stdout = rescueStdout
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	color.Output = w

	rootCmd.SetArgs([]string{"update", "--dry-run", "-f", recipe, "--check-updates=false"})
	err := rootCmd.Execute()
	w.Close()
	_, _ = io.ReadAll(r)

	assert.NoError(t, err)
}

func TestUpdateDryRunForwardsJson(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(nil)

	recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	require.NoError(t, os.WriteFile(recipe, []byte("placeholder"), 0o644))
	utilAPIMock.EXPECT().FileExists(recipe).Return(true).Times(1)

	coreAPIMock.EXPECT().UpdateRecipeDryRun(commands.Args{
		metadata.ArgFileName:     recipe,
		metadata.ArgJsonOutput:   true,
		metadata.ArgDryRun:       true,
		metadata.ArgCheckUpdates: true,
		metadata.ArgForce:        false,
	}).Times(1).Return(`{"packageChanges":[],"unchangedPackages":[]}`, nil)

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update", "--dry-run", "-f", recipe, "--json"})
	argJsonOutput = true
	err := rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.Contains(t, string(out), `"packageChanges"`)
}

func TestUpdateCmdHasDryRunFlag(t *testing.T) {
	flag := updateCmd.Flags().Lookup("dry-run")
	assert.NotNil(t, flag)
}

func TestUpdateWrongArgs(t *testing.T) {
	updateSetup()
	rootCmd.SetArgs([]string{"update", "PkgA", "-p", "some path"})

	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)

	assert.Contains(t, "Wrong arguments: both id(s) and path cannot be used together\n", string(out))
}

func TestUpdateList(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().Running(gomock.Any()).Times(0)
	argsMap := commands.Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	coreAPIMock.EXPECT().Update(argsMap).Times(1).Return(expectedPkgs, nil)

	rootCmd.SetArgs([]string{"update", "-l"})
	rescueOutput := color.Output
	defer func() {
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	color.Output = w
	rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)
	actual := string(out)

	assert.True(t, strings.Contains(actual, "Updatable packages:"), actual)
	assert.True(t, strings.Contains(actual, "PkgA: current version: 1.2.3, latest version: 2.2.3"), actual)
}

func TestUpdateListJson(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().Running(gomock.Any()).Times(0)
	argsMap := commands.Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	coreAPIMock.EXPECT().Update(argsMap).Times(1).Return(expectedPkgs, nil)

	rootCmd.SetArgs([]string{"update", "-l", "--json"})
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		rootCmd.Execute()
	})

	assert.Equal(t, "", stderr)
	var actualPkgs []metadata.UpdatePkg
	if err := json.Unmarshal([]byte(stdout), &actualPkgs); err != nil {
		t.Fatal("Json unmarshalling issue in test: " + err.Error())
	}
	assert.True(t, expectedPkgs[0].OriginalPkg.DeepEqual(*actualPkgs[0].OriginalPkg))
	assert.True(t, expectedPkgs[0].UpdatedPkg.DeepEqual(*actualPkgs[0].UpdatedPkg))
}

// TestUpdateListDoesNotCheckRunningProcesses verifies that "slt update -l" does not call Running or StopRunning.
func TestUpdateListDoesNotCheckRunningProcesses(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().Running(gomock.Any()).Times(0)
	argsMap := commands.Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = true
	argsMap["all"] = false
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	coreAPIMock.EXPECT().Update(argsMap).Times(1).Return(expectedPkgs, nil)

	rootCmd.SetArgs([]string{"update", "-l"})
	rescueOutput := color.Output
	defer func() {
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	color.Output = w
	rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)
	actual := string(out)

	assert.True(t, strings.Contains(actual, "Updatable packages:"), actual)
	assert.True(t, strings.Contains(actual, "PkgA: current version: 1.2.3, latest version: 2.2.3"), actual)
}

func TestUpdateAll(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{}, nil).AnyTimes()
	argsMap := commands.Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = false
	argsMap["all"] = true
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	coreAPIMock.EXPECT().Update(argsMap).Times(1).Return(expectedPkgs, nil)

	rootCmd.SetArgs([]string{"update", "-a"})
	rescueOutput := color.Output
	defer func() {
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	color.Output = w
	rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)
	actual := string(out)

	assert.True(t, strings.Contains(actual, "Updated packages:"), actual)
	assert.True(t, strings.Contains(actual, "previous version: 1.2.3"), actual)
	assert.True(t, strings.Contains(actual, "previous version: 1.2.3"), actual)
	assert.True(t, strings.Contains(actual, "updated to:       2.2.3"), actual)
	assert.True(t, strings.Contains(actual, "updated path:     my/new/path"), actual)
}

func TestUpdateNone(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{}, nil).AnyTimes()
	argsMap := commands.Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = false
	argsMap["all"] = true
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	coreAPIMock.EXPECT().Update(argsMap).Times(1).Return([]metadata.UpdatePkg{}, nil)

	rootCmd.SetArgs([]string{"update", "-a"})
	rescueOutput := color.Output
	defer func() {
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	color.Output = w
	rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)
	actual := string(out)

	assert.True(t, strings.Contains(actual, "Updated packages:"), actual)
	assert.True(t, strings.Contains(actual, "none"), actual)
}

func TestUpdateDependencies(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{}, nil).AnyTimes()
	argsMap := commands.Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = false
	argsMap["all"] = true
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	coreAPIMock.EXPECT().Update(argsMap).Times(1).Return([]metadata.UpdatePkg{
		{
			OriginalPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "PkgA",
					Version: "1.2.3",
				},
			},
			UpdatedPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "PkgA",
					Version: "2.2.3",
				},
				Path: "my/new/path",
			},
		},
		{
			UpdatedPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "DependPkg",
					Version: "7.2.3",
				},
				Path: "test-path",
			},
		},
	}, nil)

	rootCmd.SetArgs([]string{"update", "-a"})
	rescueOutput := color.Output
	defer func() {
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	color.Output = w
	rootCmd.Execute()
	w.Close()
	out, _ := io.ReadAll(r)
	actual := string(out)

	assert.True(t, strings.Contains(actual, "Installed dependencies:"), actual)
	assert.True(t, strings.Contains(actual, "DependPkg; version: 7.2.3; path: test-path"), actual)
}

func TestUpdateJson(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	coreAPIMock.EXPECT().Running(gomock.Any()).Return([]metadata.RunningPackage{}, nil).AnyTimes()
	argsMap := commands.Args{}
	argsMap["ids"] = []string{}
	argsMap["list"] = false
	argsMap["all"] = true
	argsMap["path"] = ""
	argsMap["noCleanup"] = false
	argsMap[metadata.ArgSkipRunningCheck] = true
	coreAPIMock.EXPECT().Update(argsMap).Times(1).Return(expectedPkgs, nil)

	rootCmd.SetArgs([]string{"update", "-a", "--json"})
	rescueStdout := os.Stdout
	defer func() {
		os.Stdout = rescueStdout
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	rootCmd.Execute()
	w.Close()
	data, _ := io.ReadAll(r)

	var actualPkgs []metadata.UpdatePkg
	if err := json.Unmarshal(data, &actualPkgs); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	assert.True(t, expectedPkgs[0].OriginalPkg.DeepEqual(*actualPkgs[0].OriginalPkg))
	assert.True(t, expectedPkgs[0].UpdatedPkg.DeepEqual(*actualPkgs[0].UpdatedPkg))
}

func prepareInstallObejcts() metadata.Package {
	const id = "testId"

	const sltDir = "sltDir"

	wingAPIMock.EXPECT().DownloadFileFromURL(testURL, gomock.Any(), "").Times(1).Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).Times(1).Return(nil)
	utilAPIMock.EXPECT().SltDir().AnyTimes().Return(sltDir)
	systemAPIMock.EXPECT().OSRemove(gomock.Any()).Times(1).Return(nil)

	pkg := metadata.Package{
		Id:            id,
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
				URL:  testURL,
			},
		},
	}
	return pkg
}

func TestInstallPackageHappyPassToCache(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	pkg := prepareInstallObejcts()
	_, err := installSlt(pkg)

	assert.Nil(t, err)
}

func TestInstallPackageErrors(t *testing.T) {
	_, err := installSlt(metadata.Package{
		Id:            "someId",
		InstallerType: "notArchive",
	})
	assert.EqualError(t, err, "package someId: notArchive is wrong type for SLT engine, must be: archive")

	_, err = installSlt(metadata.Package{
		Id:            "someId",
		InstallerType: metadata.ArchiveEngine,
	})
	assert.EqualError(t, err, "package someId: no Archive info")

	_, err = installSlt(metadata.Package{
		Id:            "someId",
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				Arch: "some arch",
				OS:   "some os",
				URL:  "",
			},
		},
	})
	assert.True(t, strings.HasPrefix(err.Error(), "package someId: no archive URL for"), err)

	_, err = installSlt(metadata.Package{
		Id:            "$$\\~~~///$%$%$%$",
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				Arch: runtime.GOARCH,
				OS:   runtime.GOOS,
				URL:  testURL,
			},
		},
	})
	assert.NotNil(t, err)
}

func TestInstallPackageErrorDownload(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().DownloadFileFromURL(gomock.Any(), gomock.Any(), "").Times(1).Return(errors.New("DownloadFileFromURL failure"))
	_, err := installSlt(metadata.Package{
		Id:            "someId",
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				Arch: runtime.GOARCH,
				OS:   runtime.GOOS,
				URL:  testURL,
			},
		},
	})
	assert.True(t, strings.Contains(err.Error(), "DownloadFileFromURL failure"), err.Error())
}

func TestInstallPackageErrorUnzip(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().DownloadFileFromURL(gomock.Any(), gomock.Any(), "").Times(1).Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).Return(errors.New("Unzip failure"))
	_, err := installSlt(metadata.Package{
		Id:            "someId",
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				Arch: runtime.GOARCH,
				OS:   runtime.GOOS,
				URL:  testURL,
			},
		},
	})
	assert.True(t, strings.Contains(err.Error(), "Unzip failure"), err.Error())
}

func TestInstallPackageErrorOSRemove(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	wingAPIMock.EXPECT().DownloadFileFromURL(gomock.Any(), gomock.Any(), "").Times(1).Return(nil)
	wingAPIMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).Return(nil)
	systemAPIMock.EXPECT().OSRemove(gomock.Any()).Times(1).Return(errors.New("OSRemove failure"))
	_, err := installSlt(metadata.Package{
		Id:            "someId",
		InstallerType: metadata.ArchiveEngine,
		Archives: []metadata.Archive{
			{
				Arch: runtime.GOARCH,
				OS:   runtime.GOOS,
				URL:  testURL,
			},
		},
	})
	assert.True(t, strings.Contains(err.Error(), "OSRemove failure"), err.Error())
}

func TestFindUpdatePkgError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("distroUri").AnyTimes().Return("", nil)
	coreAPIMock.EXPECT().SearchManifestPackages("engine", "1.2.3").Return(nil, errors.New("SearchManifestPackages error"))

	pkg, err := findUpdatePkg("engine", "1.2.3")

	assert.Nil(t, pkg)
	assert.EqualError(t, err, "SearchManifestPackages error")
}

func TestMakeUrlfromBase(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	const updateSite = "https://update-site.com/data/"
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return(updateSite, nil)

	ret, err := makeUrlFromBase("manifest.zip")

	assert.Nil(t, err)
	assert.Equal(t, "https://update-site.com/data/manifest.zip", ret)
}

func TestMakeUrlfromBaseConfigError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return("", errors.New("Config error"))

	ret, err := makeUrlFromBase("manifest.zip")

	assert.EqualError(t, err, "cannot get assetsManifest config: Config error")
	assert.Equal(t, "", ret)
}

func TestMakeUrlfromBaseURLError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return("!@#$%^", nil)

	ret, err := makeUrlFromBase("manifest.zip")

	assert.True(t, strings.Contains(err.Error(), "cannot make URL"), err)
	assert.Equal(t, "", ret)
}

func TestGetArchive(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	const updateSite = "https://update-site.com/data/"
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return(updateSite, nil)

	ret, err := getArchive(metadata.Package{
		Archives: []metadata.Archive{
			{
				Arch: runtime.GOARCH,
				OS:   runtime.GOOS,
				URL:  "data.zip",
			},
		},
	})

	assert.Nil(t, err)
	assert.Equal(t, "https://update-site.com/data/data.zip", ret.URL)
}

func TestGetArchiveUsesPackageSourceURL(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()

	ret, err := getArchive(metadata.Package{
		SourceUrl: "https://source.example.com/update_site/manifest.zip",
		Archives: []metadata.Archive{
			{
				Arch: runtime.GOARCH,
				OS:   runtime.GOOS,
				URL:  "archives/data.zip",
			},
		},
	})

	assert.Nil(t, err)
	assert.Equal(t, "https://source.example.com/update_site/archives/data.zip", ret.URL)
}

func TestGetArchiveURLError(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	utilAPIMock.EXPECT().GetConfigVal("assetsManifest").AnyTimes().Return("", errors.New("Config error"))

	// SourceUrl is empty, so makeUrlFromBase falls back to GetConfigVal which errors.
	_, err := getArchive(metadata.Package{
		Id: "my-pkg",
		Archives: []metadata.Archive{
			{
				Arch: runtime.GOARCH,
				OS:   runtime.GOOS,
				URL:  "relative/path.zip",
			},
		},
	})

	assert.ErrorContains(t, err, "cannot get assetsManifest config")
}

func TestUpdateCmdHasCheckUpdatesFlag(t *testing.T) {
	flag := updateCmd.Flags().Lookup("check-updates")
	assert.NotNil(t, flag)
	assert.Equal(t, "true", flag.DefValue)
}

func TestUpdateRecipeCheckUpdatesFromSettings(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(map[string]string{metadata.ArgCheckUpdates: "false"})

	recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	coreAPIMock.EXPECT().UpdateRecipe(commands.Args{
		metadata.ArgFileName:     recipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgCheckUpdates: false,
		metadata.ArgForce:        false,
	}).Times(1).Return("install ok", nil)

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update", "-f", recipe})
	err := rootCmd.Execute()
	w.Close()
	_, _ = io.ReadAll(r)

	assert.NoError(t, err)
}

func TestUpdateRecipeCheckUpdatesExplicitFalse(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(map[string]string{metadata.ArgCheckUpdates: "true"})

	recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	coreAPIMock.EXPECT().UpdateRecipe(commands.Args{
		metadata.ArgFileName:     recipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgCheckUpdates: false,
		metadata.ArgForce:        false,
	}).Times(1).Return("install ok", nil)

	rescueStdout := os.Stdout
	defer func() { os.Stdout = rescueStdout }()
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"update", "-f", recipe, "--check-updates=false"})
	err := rootCmd.Execute()
	w.Close()
	_, _ = io.ReadAll(r)

	assert.NoError(t, err)
}

func TestUpdateDryRunCheckUpdatesFromSettings(t *testing.T) {
	ctrl := initUpdateMocks(t)
	defer ctrl.Finish()
	expectUpdateCheckUpdatesSettings(map[string]string{metadata.ArgCheckUpdates: "false"})

	recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	require.NoError(t, os.WriteFile(recipe, []byte("placeholder"), 0o644))
	utilAPIMock.EXPECT().FileExists(recipe).Return(true).Times(1)

	coreAPIMock.EXPECT().UpdateRecipeDryRun(commands.Args{
		metadata.ArgFileName:     recipe,
		metadata.ArgJsonOutput:   false,
		metadata.ArgDryRun:       true,
		metadata.ArgCheckUpdates: false,
		metadata.ArgForce:        false,
	}).Times(1).Return("Package Changes:\n\nnone\n\nUnchanged Packages:\n\nnone", nil)

	rescueStdout := os.Stdout
	rescueOutput := color.Output
	defer func() {
		os.Stdout = rescueStdout
		color.Output = rescueOutput
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	color.Output = w

	rootCmd.SetArgs([]string{"update", "--dry-run", "-f", recipe})
	err := rootCmd.Execute()
	w.Close()
	_, _ = io.ReadAll(r)

	assert.NoError(t, err)
}

func TestUpdateRecipeForwardsForce(t *testing.T) {
	tests := []struct {
		name        string
		cliArgs     []string
		expectForce bool
		coreResult  string
	}{
		{
			name:        "without force",
			cliArgs:     []string{"update", "-f", "PLACEHOLDER"},
			expectForce: false,
			coreResult:  "update ok",
		},
		{
			name:        "with force",
			cliArgs:     []string{"update", "-f", "PLACEHOLDER", "--force"},
			expectForce: true,
			coreResult:  "update forced ok",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initUpdateMocks(t)
			defer ctrl.Finish()
			expectUpdateCheckUpdatesSettings(nil)

			recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
			cliArgs := make([]string, len(tt.cliArgs))
			copy(cliArgs, tt.cliArgs)
			for i, a := range cliArgs {
				if a == "PLACEHOLDER" {
					cliArgs[i] = recipe
				}
			}

			coreAPIMock.EXPECT().UpdateRecipe(commands.Args{
				metadata.ArgFileName:     recipe,
				metadata.ArgJsonOutput:   false,
				metadata.ArgCheckUpdates: true,
				metadata.ArgForce:        tt.expectForce,
			}).Times(1).Return(tt.coreResult, nil)

			rescueStdout := os.Stdout
			defer func() { os.Stdout = rescueStdout }()
			r, w, _ := os.Pipe()
			os.Stdout = w

			rootCmd.SetArgs(cliArgs)
			err := rootCmd.Execute()
			w.Close()
			out, _ := io.ReadAll(r)

			assert.NoError(t, err)
			assert.Contains(t, string(out), tt.coreResult)
		})
	}
}

func TestUpdateCmdHasForceFlag(t *testing.T) {
	flag := updateCmd.Flags().Lookup("force")
	assert.NotNil(t, flag)
	assert.Equal(t, "force", flag.Name)
	assert.Empty(t, flag.Shorthand) // -f is already --file
}

func TestUpdateDryRunForwardsForce(t *testing.T) {
	tests := []struct {
		name        string
		cliArgs     []string
		expectForce bool
	}{
		{
			name:        "without force",
			cliArgs:     []string{"update", "--dry-run", "-f", "PLACEHOLDER"},
			expectForce: false,
		},
		{
			name:        "with force",
			cliArgs:     []string{"update", "--dry-run", "-f", "PLACEHOLDER", "--force"},
			expectForce: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := initUpdateMocks(t)
			defer ctrl.Finish()
			expectUpdateCheckUpdatesSettings(nil)

			recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
			require.NoError(t, os.WriteFile(recipe, []byte("placeholder"), 0o644))
			utilAPIMock.EXPECT().FileExists(recipe).Return(true).Times(1)

			cliArgs := make([]string, len(tt.cliArgs))
			copy(cliArgs, tt.cliArgs)
			for i, a := range cliArgs {
				if a == "PLACEHOLDER" {
					cliArgs[i] = recipe
				}
			}

			coreAPIMock.EXPECT().UpdateRecipeDryRun(commands.Args{
				metadata.ArgFileName:     recipe,
				metadata.ArgJsonOutput:   false,
				metadata.ArgDryRun:       true,
				metadata.ArgCheckUpdates: true,
				metadata.ArgForce:        tt.expectForce,
			}).Times(1).Return("dry-run ok", nil)

			rescueStdout := os.Stdout
			defer func() { os.Stdout = rescueStdout }()
			r, w, _ := os.Pipe()
			os.Stdout = w

			rootCmd.SetArgs(cliArgs)
			err := rootCmd.Execute()
			w.Close()
			out, _ := io.ReadAll(r)

			assert.NoError(t, err)
			assert.Contains(t, string(out), "dry-run ok")
		})
	}
}
