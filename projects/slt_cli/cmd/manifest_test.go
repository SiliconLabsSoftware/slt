/*******************************************************************************
 * @file
 * @brief Tests command-line generation of package manifests.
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
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/assets"
	mock_assets "slt/slt_libs/mocks/assets"
	mockCore "slt/slt_libs/mocks/core"
	mock_enginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

var (
	enginesManagerAPIMock *mock_enginesapi.MockEngineManagerAPI
	enginesMock           []enginesapi.EngineInfo
	enginesAPIMock1       *mock_enginesapi.MockEngineAPI
	enginesAPIMock2       *mock_enginesapi.MockEngineAPI
	pkg1                  []metadata.Package
	pkg2                  []metadata.Package
	remotes1              = []string{"https:\\remote1.test"}
	remotes2              = []string{"https:\\remote2.test"}
)

func MarshalIndentFailure(v any, prefix, indent string) ([]byte, error) {
	return nil, errors.New("MarshalIndentFailure failure")
}

func MarshalIndentFailureSingleFile(v any, prefix, indent string) ([]byte, error) {
	return nil, errors.New("MarshalIndentFailure failure single file")
}

func prepareObjects() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	jsonFilename := filepath.Join(wd, "../../slt_libs/mocks/engine/pkg1.json")
	buf, err := os.ReadFile(jsonFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	if err = json.Unmarshal(buf, &pkg1); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	jsonFilename = filepath.Join(wd, "../../slt_libs/mocks/engine/pkg2.json")
	buf, err = os.ReadFile(jsonFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	if err = json.Unmarshal(buf, &pkg2); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
}

func initManifestMocks(t *testing.T) *gomock.Controller {
	mockController := gomock.NewController(t)
	enginesManagerAPIMock = mock_enginesapi.NewMockEngineManagerAPI(mockController)
	enginesManagerAPI = enginesManagerAPIMock
	enginesAPIMock1 = mock_enginesapi.NewMockEngineAPI(mockController)
	enginesAPIMock2 = mock_enginesapi.NewMockEngineAPI(mockController)
	systemAPIMock = mockUtil.NewMockSystemAPI(mockController)

	enginesMock = make([]enginesapi.EngineInfo, 0)
	engineMock := enginesapi.EngineInfo{}
	engineMock.Name = "mock engine 1"
	engineMock.BuiltIn = true
	engineMock.API = enginesAPIMock1
	enginesMock = append(enginesMock, engineMock)

	engineMock = enginesapi.EngineInfo{}
	engineMock.Name = "mock engine 2"
	engineMock.BuiltIn = false
	engineMock.API = enginesAPIMock2
	enginesMock = append(enginesMock, engineMock)

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	pkgTypesFilename := filepath.Join(wd, "../../slt_libs/mocks/data/packages_types.json")
	assetsAPIMock = mock_assets.NewMockAssetsAPI(mockController)
	assetsAPIMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(pkgTypesFilename, nil)
	assetsAPI = assetsAPIMock

	return mockController
}

// setCompletedUpdateToolsDone makes direct generateManifest calls independent
// of Execute, which normally creates and completes this synchronization channel.
func setCompletedUpdateToolsDone(t *testing.T) {
	t.Helper()
	originalUpdateToolsDone := updateToolsDone
	updateToolsDone = make(chan struct{})
	close(updateToolsDone)
	t.Cleanup(func() {
		updateToolsDone = originalUpdateToolsDone
	})
}

func TestManifestJson(t *testing.T) {
	pwd, _ := os.Getwd()
	fileName := filepath.Join(pwd, "manifest", "manifest.json")
	ctrl := initManifestMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	enginesManagerAPIMock.EXPECT().SetSltVersion(gomock.Any()).Times(1)
	enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
	enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
	enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)

	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"manifest", "-f", pwd, "-s"})
	err := rootCmd.Execute()

	assert.Nil(t, err)
	verifyTestManifest(t, fileName)
	os.Remove("manifest.json")
}

func TestManifestArchive(t *testing.T) {
	pwd, _ := os.Getwd()
	fileName := filepath.Join(pwd, "manifest.zip")
	ctrl := initManifestMocks(t)
	defer ctrl.Finish()
	prepareObjects()
	enginesManagerAPIMock.EXPECT().SetSltVersion(gomock.Any()).Times(1)
	enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
	enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
	enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)

	actual := new(bytes.Buffer)
	rootCmd.SetOut(actual)
	rootCmd.SetErr(actual)
	rootCmd.SetArgs([]string{"manifest", "-f", pwd, "-s", "-a"})
	err := rootCmd.Execute()

	assert.Nil(t, err)
	_, err = os.Stat(fileName)
	assert.False(t, os.IsNotExist(err), "manifest.zip not found")
	os.Remove(fileName)
}

func verifyTestManifest(t *testing.T, filename string) {
	var pkgsActual []metadata.Package
	pkgsExpected := append(pkg1, pkg1...)
	buf, err := os.ReadFile(filename)
	assert.Nil(t, err, "Cannot open %s", filename)
	if err = json.Unmarshal(buf, &pkgsActual); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	assert.Equal(t, len(pkgsExpected), len(pkgsActual))
	for _, pkgExpected := range pkgsExpected {
		idx := slices.IndexFunc(pkgsActual, func(p metadata.Package) bool {
			return p.Id == pkgExpected.Id && p.Version == pkgExpected.Version
		})
		if idx == -1 {
			assert.Fail(t, fmt.Sprintf("%s/%s not found in resulted manifest", pkgExpected.Id, pkgExpected.Version))
		} else {
			ret := reflect.DeepEqual(pkgExpected.Archives, pkgsActual[idx].Archives)
			assert.True(t, ret, fmt.Sprintf("Archives do not match for %s/%s", pkgExpected.Id, pkgExpected.Version))
		}
	}
	//some special use cases check
	//pkgType shall be taken from asset
	idx := slices.IndexFunc(pkgsActual, func(p metadata.Package) bool {
		return p.Id == "sdm-service"
	})
	if idx == -1 {
		assert.Fail(t, "sdm-service not found")
	} else {
		assert.Equal(t, "tools", pkgsActual[idx].PackageType)
		assert.Equal(t, "sdm-service-icon", pkgsActual[idx].SltPropertyMap["icon"])
	}

	//pkgType shall be taken from pkg1
	idx = slices.IndexFunc(pkgsActual, func(p metadata.Package) bool {
		return p.Id == "sdm-cli"
	})
	if idx == -1 {
		assert.Fail(t, "sdm-cli not found")
	} else {
		assert.Equal(t, "sdk", pkgsActual[idx].PackageType)
		assert.Equal(t, "2.0.0", pkgsActual[idx].CompatibleVersion)
		assert.Equal(t, true, pkgsActual[idx].SubPackage)
		assert.Equal(t, "sdm-cli-icon", pkgsActual[idx].SltPropertyMap["icon"])
		assert.Equal(t, "mock engine 1", pkgsActual[idx].InstallerType)
	}
}

func TestManifestGetEnginesError(t *testing.T) {
	if os.Getenv("TestManifestGetEnginesError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(nil, errors.New("getEngines failure"))

		rootCmd.SetArgs([]string{"manifest"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestGetEnginesError=1",
		"-test.run=TestManifestGetEnginesError",
		"Error: getEngines failure",
		false)
}

func TestManifestListError(t *testing.T) {
	if os.Getenv("TestManifestListError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(nil, errors.New("list failure"))

		rootCmd.SetArgs([]string{"manifest"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestListError=1",
		"-test.run=TestManifestListError",
		"Error: list failure",
		false)
}

func TestManifestVerifyError(t *testing.T) {
	if os.Getenv("TestManifestVerifyError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		prepareObjects()
		enginesManagerAPIMock.EXPECT().SetSltVersion(gomock.Any()).Times(1)
		errorFile, err := os.Create(filepath.Join(slttestlib.TempDir(t), "error.txt"))
		if err != nil {
			os.Exit(3)
		}

		pkg1Broken := make([]metadata.Package, len(pkg1))
		copy(pkg1Broken, pkg1)
		idx := slices.IndexFunc(pkg1Broken, func(p metadata.Package) bool { return p.Id == "commander" })
		if idx == -1 {
			errorFile.WriteString("TestManifestVerifyError: pkg1 content has been changed - cannot find commander in it")
			os.Exit(2)
		}

		errorFile.Close()
		os.Remove("error.txt")

		pkg1Broken = append(pkg1Broken[:idx], pkg1Broken[idx+1:]...)

		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1Broken, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)

		rootCmd.SetArgs([]string{"manifest", "-v"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestVerifyError=1",
		"-test.run=TestManifestVerifyError",
		"Error: archive composite pkg: sdm, dependency no version found for id commander/0.99.14",
		true)
}

func TestManifestJSONMarshallErrorSingleFile(t *testing.T) {
	if os.Getenv("TestManifestJSONMarshallErrorSingleFile") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)
		marshalIndentProd = MarshalIndentFailureSingleFile

		rootCmd.SetArgs([]string{"manifest", "-s"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestJSONMarshallErrorSingleFile=1",
		"-test.run=TestManifestJSONMarshallErrorSingleFile",
		"Error: MarshalIndentFailure failure single file",
		false)
}

func TestManifestOSMkDirError(t *testing.T) {
	if os.Getenv("TestManifestOSMkDirError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		initManifestMocks(t)
		utilSystemAPI = systemAPIMock

		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)
		systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).Return(true)
		systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).Times(1).Return(errors.New("OSMkdirAll failure"))

		rootCmd.SetArgs([]string{"manifest", "-f", "./test/"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestOSMkDirError=1",
		"-test.run=TestManifestOSMkDirError",
		"Error: OSMkdirAll failure",
		false)
}

func TestManifestUtilCleanupDirError(t *testing.T) {
	if os.Getenv("TestManifestUtilCleanupDirError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		utilAPIMock := mockUtil.NewMockUtilAPI(gomock.NewController(t))
		utilAPIMock.EXPECT().CleanupDir(gomock.Any()).Return(errors.New("CleanupDir failure"))

		utilSystemAPI = systemAPIMock
		utilAPI = utilAPIMock

		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)
		systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).Return(false)

		rootCmd.SetArgs([]string{"manifest", "-f", "./test/"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestUtilCleanupDirError=1",
		"-test.run=TestManifestUtilCleanupDirError",
		"Error: CleanupDir failure",
		false)
}

func TestManifestOSCreateError(t *testing.T) {
	if os.Getenv("TestManifestOSCreateError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		utilSystemAPI = systemAPIMock

		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)
		systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
		systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).Times(1).Return(nil)
		systemAPIMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, errors.New("OSCreate failure"))
		systemAPIMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("[]"), nil)

		rootCmd.SetArgs([]string{"manifest"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestOSCreateError=1",
		"-test.run=TestManifestOSCreateError",
		"Error: OSCreate failure",
		false)
}

func TestManifestOSCreateErrorSingleFile(t *testing.T) {
	if os.Getenv("TestManifestOSCreateErrorSingleFile") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()

		utilSystemAPI = systemAPIMock

		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)
		systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
		systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).Times(1).Return(nil)
		systemAPIMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, errors.New("OSCreate failure"))
		systemAPIMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("[]"), nil)

		rootCmd.SetArgs([]string{"manifest", "-s"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestOSCreateErrorSingleFile=1",
		"-test.run=TestManifestOSCreateErrorSingleFile",
		"Error: OSCreate failure",
		false)
}

func TestManifestFileWriteError(t *testing.T) {
	f, err := os.Create(filepath.Join(slttestlib.TempDir(t), "manifest.json"))
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	f.Close()
	if os.Getenv("TestManifestFileWriteError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		utilSystemAPI = systemAPIMock
		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)
		systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
		systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).Times(1).Return(nil)
		systemAPIMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(f, nil)
		systemAPIMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).AnyTimes().Return(1, errors.New("FileWrite failure"))
		systemAPIMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("[]"), nil)

		rootCmd.SetArgs([]string{"manifest"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestFileWriteError=1",
		"-test.run=TestManifestFileWriteError",
		"Error: FileWrite failure",
		false)
}

func TestManifestFileWriteErrorSingleFile(t *testing.T) {
	f, err := os.Create(filepath.Join(slttestlib.TempDir(t), "manifest.json"))
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	f.Close()
	if os.Getenv("TestManifestFileWriteErrorSingleFile") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		utilSystemAPI = systemAPIMock
		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)
		systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)
		systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).Times(1).Return(nil)
		systemAPIMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(f, nil)
		systemAPIMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).AnyTimes().Return(1, errors.New("FileWrite failure"))
		systemAPIMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("[]"), nil)

		rootCmd.SetArgs([]string{"manifest", "-s"})
		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestFileWriteErrorSingleFile=1",
		"-test.run=TestManifestFileWriteErrorSingleFile",
		"Error: FileWrite failure",
		false)
}

func TestVerifyManifestWinMissed(t *testing.T) {
	pkgs := []metadata.Package{{
		Id:            "id",
		InstallerType: "archive",
		Version:       "1.2.3",
	}}
	err := verifyManifest(pkgs)
	assert.EqualError(t, err, "Pkg id: no dependencies and no archives defined")

	pkgs = []metadata.Package{{
		Id:            "id",
		InstallerType: "archive",
	}}
	err = verifyManifest(pkgs)
	assert.EqualError(t, err, "Package id: is archive; and must have version")

	pkgs = []metadata.Package{{
		InstallerType: "archive",
	}}
	err = verifyManifest(pkgs)
	assert.EqualError(t, err, "Package number 0: Id is missed")

	pkgs = []metadata.Package{{
		Id:            "id",
		InstallerType: "archive",
		Version:       "1.2.3.4",
	}}
	err = verifyManifest(pkgs)
	assert.EqualError(t, err, "Package id, version 1.2.3.4: must be Semanitc, parsing error: Invalid Semantic Version")
}

func TestVerifyManifestLinuxMissed(t *testing.T) {
	pkgs := []metadata.Package{{
		Id:            "id",
		Version:       "1.2.3",
		InstallerType: "archive",
		Archives: []metadata.Archive{{
			OS:   "windows",
			Arch: "amd64",
		}},
	}}
	err := verifyManifest(pkgs)
	assert.EqualError(t, err, "Archive pkg: id, Linux AMD64 archive is missed")
}

func TestVerifyManifestDarwinMissed(t *testing.T) {
	pkgs := []metadata.Package{{
		Id:            "id",
		Version:       "1.2.3",
		InstallerType: "archive",
		Archives: []metadata.Archive{
			{
				OS:   "windows",
				Arch: "amd64",
			}, {
				OS:   "linux",
				Arch: "amd64",
			}},
	}}
	err := verifyManifest(pkgs)
	assert.EqualError(t, err, "Archive pkg: id, Darwin AMD64 archive is missed")
}

func TestVerifyManifestInstallerTypeMissed(t *testing.T) {
	pkgs := []metadata.Package{{
		Id: "id",
		Archives: []metadata.Archive{
			{
				OS:   "windows",
				Arch: "amd64",
			}, {
				OS:   "linux",
				Arch: "amd64",
			}},
	}}
	err := verifyManifest(pkgs)
	assert.EqualError(t, err, "Package id: InstallerType is missed")
}

func TestManifestJSONMarshallError(t *testing.T) {
	if os.Getenv("TestManifestJSONMarshallError") == "1" {
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)

		rootCmd.SetArgs([]string{"manifest"})
		marshalIndentProd = MarshalIndentFailure

		rootCmd.Execute()
		return
	}
	verifyError(
		t,
		"TestManifestJSONMarshallError=1",
		"-test.run=TestManifestJSONMarshallError",
		"Error: MarshalIndentFailure failure",
		false)
}

func TestManifestArchiveError(t *testing.T) {
	if os.Getenv("TestManifestArchiveError") == "1" {
		pwd, _ := os.Getwd()
		ctrl := initManifestMocks(t)
		defer ctrl.Finish()
		prepareObjects()

		utilAPIMock := mockUtil.NewMockUtilAPI(gomock.NewController(t))
		utilAPIMock.EXPECT().CleanupDir(gomock.Any()).Return(nil)
		utilAPIMock.EXPECT().ZipDir(gomock.Any(), gomock.Any()).Return("", errors.New("ZipDir failure"))
		utilAPI = utilAPIMock

		enginesManagerAPIMock.EXPECT().GetEngines("", nil).Times(1).Return(enginesMock, nil)
		enginesAPIMock1.EXPECT().Remotes().Times(1).Return(remotes1, nil)
		enginesAPIMock2.EXPECT().Remotes().Times(1).Return(remotes2, nil)
		enginesAPIMock1.EXPECT().List(nil).Times(1).Return(pkg1, nil)
		enginesAPIMock2.EXPECT().List(nil).Times(1).Return(pkg2, nil)

		actual := new(bytes.Buffer)
		rootCmd.SetOut(actual)
		rootCmd.SetErr(actual)
		rootCmd.SetArgs([]string{"manifest", "-f", pwd, "-s", "-a"})

		rootCmd.Execute()
		return
	}

	verifyError(
		t,
		"TestManifestArchiveError=1",
		"-test.run=TestManifestArchiveError",
		"Error: ZipDir failure",
		false)
}

func TestVerifyManifestDependencies(t *testing.T) {
	pkgs := []metadata.Package{
		{
			Id:            "id",
			Version:       "1.2.3",
			InstallerType: "archive",
			Dependencies: []metadata.DependencyManifest{
				{
					Id:      "missed id",
					Version: "1.2.3",
				},
			},
		},
	}
	err := verifyManifest(pkgs)
	assert.EqualError(t, err, "archive composite pkg: id, dependency no version found for id missed id/1.2.3")

	pkgs = []metadata.Package{
		{
			Id:            "id",
			Version:       "1.2.3",
			InstallerType: "archive",
			Dependencies: []metadata.DependencyManifest{
				{
					Id:      "missed id",
					Version: "",
				},
			},
		},
	}
	err = verifyManifest(pkgs)
	assert.EqualError(t, err, "archive composite pkg: id, dependency not found: missed id")

	pkgs = []metadata.Package{
		{
			Id:            "id",
			Version:       "1.2.3",
			InstallerType: "conan",
		},
		{
			Id:            "id",
			Version:       "1.2.3",
			InstallerType: "conan",
		},
	}
	err = verifyManifest(pkgs)
	assert.EqualError(t, err, "pkg id: two instances with the same version: engine1: conan; engine2: conan; version: 1.2.3")

	pkgs = []metadata.Package{
		{
			Id:            "id",
			Version:       "1.2.3",
			InstallerType: "conan",
		},
	}
	err = verifyManifest(pkgs)
	assert.Nil(t, err)
}

func TestVerifyManifestToString(t *testing.T) {
	pkgs := []metadata.Package{
		{
			Id:            "",
			Version:       "1.2.3",
			InstallerType: "conan",
		},
		{
			Id:      "id",
			Version: "1.2.3",
		},
		{
			Id:            "id-2",
			InstallerType: "archive",
		},
		{
			Id:            "id-3",
			InstallerType: "archive",
			Version:       "I'm wrong verson",
		},
	}
	str := verifyManifestToString(pkgs)

	assert.True(t, strings.Contains(str, "Package number 0: Id is missed"))
	assert.True(t, strings.Contains(str, "Package id: InstallerType is missed"))
	assert.True(t, strings.Contains(str, "Package id-2: is archive; and must have version"))
	assert.True(t, strings.Contains(str, "Package id-3, version I'm wrong verson: must be Semanitc"))
	pkgs = []metadata.Package{
		{
			Id:            "id",
			Version:       "1.2.3",
			InstallerType: "archive",
			Dependencies: []metadata.DependencyManifest{
				{
					Id:      "missed id",
					Version: "1.2.3",
				},
			},
		},
	}
	str = verifyManifestToString(pkgs)
	assert.True(t, strings.Contains(str, "archive composite pkg: id, dependency no version found for id missed id/1.2.3"))
}

func TestGenerateManifestErrorAsset(t *testing.T) {
	setCompletedUpdateToolsDone(t)
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	systemAPIMock = mockUtil.NewMockSystemAPI(mockController)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).Return(false)
	systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	utilSystemAPI = systemAPIMock
	utilAPIMock := mockUtil.NewMockUtilAPI(mockController)
	utilAPIMock.EXPECT().CleanupDir(gomock.Any()).Return(nil)
	utilAPI = utilAPIMock
	assetsAPIMock = mock_assets.NewMockAssetsAPI(mockController)
	assetsAPIMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return("", errors.New("SyncAssetByType error"))
	assetsAPI = assetsAPIMock

	res, err := generateManifest()
	assert.Nil(t, res)
	assert.EqualError(t, err, "SyncAssetByType error")
}

func TestGenerateManifestErrorReadFile(t *testing.T) {
	setCompletedUpdateToolsDone(t)
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	systemAPIMock = mockUtil.NewMockSystemAPI(mockController)
	systemAPIMock.EXPECT().OSIsNotExist(gomock.Any()).Return(false)
	systemAPIMock.EXPECT().OSMkdirAll(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	systemAPIMock.EXPECT().OSReadFile("file-path").Times(1).Return(nil, errors.New("OSReadFile error"))
	utilSystemAPI = systemAPIMock
	utilAPIMock := mockUtil.NewMockUtilAPI(mockController)
	utilAPIMock.EXPECT().CleanupDir(gomock.Any()).Return(nil)
	utilAPI = utilAPIMock
	assetsAPIMock = mock_assets.NewMockAssetsAPI(mockController)
	assetsAPIMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return("file-path", nil)
	assetsAPI = assetsAPIMock

	res, err := generateManifest()
	assert.Nil(t, res)
	assert.EqualError(t, err, "OSReadFile error")
}

// This test function was created by GitHub Copilot
func TestPreparePkgsForRecipe(t *testing.T) {
	// Test cases for preparePkgsForRecipe function
	testCases := []struct {
		name          string
		manifest      []metadata.Package
		recipe        *metadata.Recipe
		expectedPkgs  int
		errorExpected bool
		errorContains string
	}{
		{
			name: "Happy path with packages and dependencies",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
					Dependencies: []metadata.DependencyManifest{
						{
							Id:      "dep1",
							Version: "2.0.0",
						},
					},
				},
				{
					Id:            "dep1",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
				},
			},
			expectedPkgs:  2, // pkg1 and dep1
			errorExpected: false,
		},
		{
			name: "Recipe package not found",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "nonexistent",
						Version: "1.0.0",
					},
				},
			},
			expectedPkgs:  0,
			errorExpected: true,
			errorContains: "not found in the manifest",
		},
		{
			name: "Dependency not found",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
					Dependencies: []metadata.DependencyManifest{
						{
							Id:      "nonexistent-dep",
							Version: "2.0.0",
						},
					},
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
				},
			},
			expectedPkgs:  2,
			errorExpected: false,
			errorContains: "",
		},
		{
			name: "Multiple packages with dependencies",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
					Dependencies: []metadata.DependencyManifest{
						{
							Id:      "dep1",
							Version: "2.0.0",
						},
					},
				},
				{
					Id:            "pkg2",
					Version:       "3.0.0",
					InstallerType: "archive",
					Dependencies: []metadata.DependencyManifest{
						{
							Id:      "dep2",
							Version: "4.0.0",
						},
					},
				},
				{
					Id:            "dep1",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
				{
					Id:            "dep2",
					Version:       "4.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
					{
						Id:      "pkg2",
						Version: "3.0.0",
					},
				},
			},
			expectedPkgs:  4, // pkg1, pkg2, dep1, dep2
			errorExpected: false,
		},
		{
			name: "Duplicate packages in recipe and dependencies",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
					Dependencies: []metadata.DependencyManifest{
						{
							Id:      "pkg2",
							Version: "2.0.0",
						},
					},
				},
				{
					Id:            "pkg2",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
					{
						Id:      "pkg2",
						Version: "2.0.0",
					},
				},
			},
			expectedPkgs:  2, // pkg1 and pkg2 (no duplicates)
			errorExpected: false,
		},
		{
			name: "Package with tilda version range",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "1.1.0",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "~1.1", // Should match 1.1.0 as highest compatible version
					},
				},
			},
			expectedPkgs:  1,
			errorExpected: false,
		},
		{
			name: "Empty recipe",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{},
			},
			expectedPkgs:  0,
			errorExpected: false,
		}, {
			name: "Latest version when no version specified",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "1.5.0",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "", // Should match the latest version 2.0.0
					},
				},
			},
			expectedPkgs:  1,
			errorExpected: false,
		},
		{
			name: "Tilda major version only",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "1.9.0",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "2.0.0",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "~1", // Should match the highest 1.x.x version (1.9.0)
					},
				},
			},
			expectedPkgs:  1,
			errorExpected: false,
		},
		{
			name: "Complex version formats",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.2.3-alpha",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "1.2.3-beta",
					InstallerType: "archive",
				},
				{
					Id:            "pkg1",
					Version:       "1.2.3",
					InstallerType: "archive",
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:      "pkg1",
						Version: "~1.2", // Should match the highest non-prerelease version 1.2.3
					},
				},
			},
			expectedPkgs:  1,
			errorExpected: false,
		},
		{
			name: "With Optional=true flag - missing dependency",
			manifest: []metadata.Package{
				{
					Id:            "pkg1",
					Version:       "1.0.0",
					InstallerType: "archive",
					Dependencies: []metadata.DependencyManifest{
						{
							Id:      "nonexistent-dep",
							Version: "2.0.0",
						},
					},
				},
			},
			recipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:       "pkg1",
						Version:  "1.0.0",
						Optional: true, // This flag indicates that missing dependencies are allowed
					},
				},
			},
			expectedPkgs:  2,     // Should include pkg1 even though dependency is missing when Required=false
			errorExpected: false, // No error expected because this test assumes Required=false
		}}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Execute the function
			result, err := preparePkgsForRecipe(tc.manifest, tc.recipe)

			// Check error expectations
			if tc.errorExpected {
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedPkgs, len(result))

				// Verify no duplicates in the result
				pkgMap := make(map[string]map[string]bool)
				for _, pkg := range result {
					if _, exists := pkgMap[pkg.Id]; !exists {
						pkgMap[pkg.Id] = make(map[string]bool)
					}
					assert.False(t, pkgMap[pkg.Id][pkg.Version], "Duplicate package found in result: %s@%s", pkg.Id, pkg.Version)
					pkgMap[pkg.Id][pkg.Version] = true
				}

				// Additional verification for specific test cases
				if tc.name == "Happy path with packages and dependencies" {
					// Check that both pkg1 and dep1 are in the result
					foundPkg1 := false
					foundDep1 := false
					for _, pkg := range result {
						if pkg.Id == "pkg1" && pkg.Version == "1.0.0" {
							foundPkg1 = true
						}
						if pkg.Id == "dep1" && pkg.Version == "2.0.0" {
							foundDep1 = true
						}
					}
					assert.True(t, foundPkg1, "pkg1 should be in the result")
					assert.True(t, foundDep1, "dep1 should be in the result")
				}

				if tc.name == "Package with tilda version range" {
					// Check that the highest compatible version was selected
					foundVersion := ""
					for _, pkg := range result {
						if pkg.Id == "pkg1" {
							foundVersion = pkg.Version
							break
						}
					}
					assert.Equal(t, "1.1.0", foundVersion, "Expected highest compatible version to be selected")
				}

				if tc.name == "Latest version when no version specified" {
					// Check that the latest version was selected
					foundVersion := ""
					for _, pkg := range result {
						if pkg.Id == "pkg1" {
							foundVersion = pkg.Version
							break
						}
					}
					assert.Equal(t, "2.0.0", foundVersion, "Expected latest version to be selected")
				}

				if tc.name == "Tilda major version only" {
					// Check that the highest compatible version was selected
					foundVersion := ""
					for _, pkg := range result {
						if pkg.Id == "pkg1" {
							foundVersion = pkg.Version
							break
						}
					}
					assert.Equal(t, "1.9.0", foundVersion, "Expected highest compatible version with same major to be selected")
				}

				if tc.name == "Complex version formats" {
					// Check that the correct version was selected
					foundVersion := ""
					for _, pkg := range result {
						if pkg.Id == "pkg1" {
							foundVersion = pkg.Version
							break
						}
					}
					assert.Equal(t, "1.2.3", foundVersion, "Expected highest compatible non-prerelease version to be selected")
				}

				if tc.name == "With Required=false flag - missing dependency" {
					// Check that pkg1 is in the result but the missing dependency isn't causing an error
					foundPkg1 := false
					for _, pkg := range result {
						if pkg.Id == "pkg1" && pkg.Version == "1.0.0" {
							foundPkg1 = true
							break
						}
					}
					assert.True(t, foundPkg1, "pkg1 should be in the result when Required=false flag is set")
					assert.Equal(t, 1, len(result), "Result should only contain pkg1")
				}
			}
		})
	}
}

// This test function was created by GitHub Copilot
func TestCheckDuplicates(t *testing.T) {
	// Create test packages
	pkg1 := metadata.Package{
		Id:      "pkg1",
		Version: "1.0.0",
	}
	pkg2 := metadata.Package{
		Id:      "pkg2",
		Version: "2.0.0",
	}

	// Test cases
	testCases := []struct {
		name           string
		existingPkgs   []metadata.Package
		pkgToCheck     metadata.Package
		expectedResult bool
	}{
		{
			name:           "Empty list - should not be a duplicate",
			existingPkgs:   []metadata.Package{},
			pkgToCheck:     pkg1,
			expectedResult: true, // Not a duplicate
		},
		{
			name:           "Different packages - should not be a duplicate",
			existingPkgs:   []metadata.Package{pkg2},
			pkgToCheck:     pkg1,
			expectedResult: true, // Not a duplicate
		},
		{
			name:           "Exact match - should be a duplicate",
			existingPkgs:   []metadata.Package{pkg1},
			pkgToCheck:     pkg1,
			expectedResult: false, // Is a duplicate
		},
		{
			name: "Same ID different version - should not be a duplicate",
			existingPkgs: []metadata.Package{
				{
					Id:      "pkg1",
					Version: "2.0.0",
				},
			},
			pkgToCheck:     pkg1,
			expectedResult: true, // Not a duplicate
		},
		{
			name: "Multiple packages with one match - should be a duplicate",
			existingPkgs: []metadata.Package{
				pkg2,
				pkg1,
			},
			pkgToCheck:     pkg1,
			expectedResult: false, // Is a duplicate
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := checkDuplicates(tc.existingPkgs, tc.pkgToCheck)
			assert.Equal(t, tc.expectedResult, result)
		})
	}
}

func manifestCleanup() {
	utilAPI = util.NewUtilAPI()
	utilSystemAPI = util.NewSystemAPI()
	coreAPI = commands.NewCoreAPI()
	os.Setenv("UNIT_TESTING_ACTIVE", "1")
	assetsAPI = assets.NewAssetsAPI()
	manifestRecipe = ""
	manifestSettings = ""
	manifestDistro = ""
}

func TestGenerateManifestRecipe(t *testing.T) {
	setCompletedUpdateToolsDone(t)

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	wrongPkgTypesPath := filepath.Join(wd, "../../slt_libs/mocks/data/zip.zip")

	ctrl := gomock.NewController(t)
	defer manifestCleanup()
	defer ctrl.Finish()
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	coreAPI = coreAPIMock
	manifestRecipe = "my-recipe"
	manifestSettings = "my-settings"
	recipeTest := metadata.Recipe{
		Packages: []metadata.RecipePackage{
			{
				Id:      "pkg1",
				Version: "1.0.0",
			},
		},
	}
	settingsTest := map[string]string{
		"setting1":  "value1",
		"setting2":  "value2",
		"distroUri": "https://test.test/distro/distro.json",
	}
	coreAPIMock.EXPECT().ReadRecipeFile(manifestRecipe).AnyTimes().Return(&recipeTest, nil)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	utilAPI = mockUtilAPI
	mockUtilAPI.EXPECT().LoadSettings(manifestSettings).Times(1).Return(settingsTest, nil)
	manifestDistro = "https://test.test/distro/distro.json"
	mockUtilAPI.EXPECT().UpdateSettings(settingsTest).Times(1).Return(nil)
	manifestPath = ""
	utilSystemAPI = util.NewSystemAPI()
	assetsAPIMock = mock_assets.NewMockAssetsAPI(ctrl)
	assetsAPIMock.EXPECT().SyncAssetByType("assetsPkgTypes").AnyTimes().Return(wrongPkgTypesPath, nil)
	assetsAPI = assetsAPIMock
	mockUtilAPI.EXPECT().CleanupDir(gomock.Any()).AnyTimes().Return(nil)

	ret, err := generateManifest()

	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "zip.zip parsing error"), err)
}

func TestPreparePkgsForRecipePkgNotFound(t *testing.T) {
	defer manifestCleanup()
	recipe := metadata.Recipe{
		Packages: []metadata.RecipePackage{
			{
				Id:      "pkg",
				Version: "1.0.0",
			},
		},
	}

	ret, err := preparePkgsForRecipe([]metadata.Package{}, &recipe)
	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "error searching manifest for package pkg"), err)

	ret, err = preparePkgsForRecipe([]metadata.Package{
		{
			Id:      "pkg",
			Version: "1.0.0",
			Dependencies: []metadata.DependencyManifest{
				{
					Id: "dep1",
				},
			},
		},
	}, &recipe)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(ret), "Expected 2 packages in the result")
}

func TestGenerateManifestSettingsError(t *testing.T) {
	setCompletedUpdateToolsDone(t)
	ctrl := gomock.NewController(t)
	defer manifestCleanup()
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	utilAPI = mockUtilAPI
	manifestRecipe = ""
	manifestSettings = "manifest-settings"
	mockUtilAPI.EXPECT().LoadSettings(manifestSettings).Times(1).Return(nil, fmt.Errorf("error loading settings"))

	ret, err := generateManifest()

	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "error loading settings"), err)
}

func TestGenerateManifestSettingsError2(t *testing.T) {
	setCompletedUpdateToolsDone(t)
	ctrl := gomock.NewController(t)
	defer manifestCleanup()
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	utilAPI = mockUtilAPI
	manifestRecipe = ""
	manifestSettings = "manifest-settings"
	settings := map[string]string{
		"setting1": "value1",
	}
	mockUtilAPI.EXPECT().LoadSettings(manifestSettings).Times(1).Return(settings, nil)
	mockUtilAPI.EXPECT().UpdateSettings(settings).Times(1).Return(errors.New("error updating settings"))

	ret, err := generateManifest()

	assert.Nil(t, ret)
	assert.True(t, strings.Contains(err.Error(), "error updating settings"), err)
}

// Created by GitHub Copilot
func TestDeduplicatePackages(t *testing.T) {
	type P = metadata.Package

	newPkg := func(id, ver, engine string) P {
		return P{
			Id:            id,
			Version:       ver,
			InstallerType: engine,
			// any other fields not relevant for IsEqual can stay zero-value
		}
	}

	tests := []struct {
		name string
		in   []P
		want []P
	}{
		{
			name: "NilSlice",
			in:   nil,
			want: nil,
		},
		{
			name: "EmptySlice",
			in:   []P{},
			want: []P{},
		},
		{
			name: "SingleItem",
			in:   []P{newPkg("a", "1.0.0", "eng1")},
			want: []P{newPkg("a", "1.0.0", "eng1")},
		},
		{
			name: "NoDuplicatesMultiple",
			in: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("b", "1.0.0", "eng1"),
				newPkg("c", "2.0.0", "eng2"),
			},
			want: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("b", "1.0.0", "eng1"),
				newPkg("c", "2.0.0", "eng2"),
			},
		},
		{
			name: "AdjacentDuplicates",
			in: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("a", "1.0.0", "eng2"),
				newPkg("b", "2.0.0", "eng1"),
			},
			want: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("a", "1.0.0", "eng2"),
				newPkg("b", "2.0.0", "eng1"),
			},
		},
		{
			name: "SeparatedDuplicates",
			in: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("b", "1.0.0", "eng1"),
				newPkg("a", "1.0.0", "eng1"), // duplicate of first
				newPkg("c", "3.0.0", "eng1"),
				newPkg("b", "1.0.0", "eng1"), // duplicate of second
			},
			want: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("b", "1.0.0", "eng1"),
				newPkg("c", "3.0.0", "eng1"),
			},
		},
		{
			name: "DifferentVersionsNotDuplicates",
			in: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("a", "1.0.1", "eng1"), // different version => keep
				newPkg("a", "2.0.0", "eng2"),
			},
			want: []P{
				newPkg("a", "1.0.0", "eng1"),
				newPkg("a", "1.0.1", "eng1"),
				newPkg("a", "2.0.0", "eng2"),
			},
		},
		{
			name: "MultipleIdenticalCopies",
			in: []P{
				newPkg("x", "9.9.9", "eng1"),
				newPkg("x", "9.9.9", "eng1"),
				newPkg("x", "9.9.9", "eng1"),
				newPkg("y", "1.0.0", "eng1"),
				newPkg("y", "1.0.0", "eng1"),
			},
			want: []P{
				newPkg("x", "9.9.9", "eng1"),
				newPkg("y", "1.0.0", "eng1"),
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := deduplicatePackages(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("length mismatch: got=%d want=%d\n got=%#v\nwant=%#v", len(got), len(tc.want), got, tc.want)
			}
			for i := range got {
				if !got[i].IsEqual(tc.want[i]) {
					t.Fatalf("item %d mismatch: got=%#v want=%#v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

// Created by GitHub Copilot
func TestDeduplicatePackages_Idempotent(t *testing.T) {
	orig := []metadata.Package{
		{Id: "a", Version: "1.0.0"},
		{Id: "b", Version: "2.0.0"},
		{Id: "a", Version: "1.0.0"}, // dup
	}
	first := deduplicatePackages(orig)
	second := deduplicatePackages(first)
	if len(first) != len(second) {
		t.Fatalf("expected idempotent result lengths equal, first=%d second=%d", len(first), len(second))
	}
	for i := range first {
		if !first[i].IsEqual(second[i]) {
			t.Fatalf("idempotent check failed at %d: first=%#v second=%#v", i, first[i], second[i])
		}
	}
}
