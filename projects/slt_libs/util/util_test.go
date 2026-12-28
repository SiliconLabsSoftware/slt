/*******************************************************************************
 * @file
 * @brief Tests directory cleanup and resolution of SLT filesystem locations.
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

package util

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/ini.v1"

	"slt/slt_libs/installations"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/settings"
	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
	"slt/wing/w_go"
	"slt/wing/w_pkg"
)

const (
	testDirName     = "TestDir/"
	testFileName    = "test.txt"
	testZipFileName = "test.zip"
)

var (
	systemMock *mock_util.MockSystemAPI
	wingMock   *mock_util.MockWingGoAPI
	api        UtilAPI
)

func TestMain(m *testing.M) {
	os.RemoveAll(testDirName)
	os.Remove("Test2")
	os.Remove(testZipFileName)
	os.Remove("slt_template.ini")
	os.Remove("slt.ini")
	setTestMode(true)
	defer func() {
		setTestMode(false)
	}()

	err := os.MkdirAll("slt", os.ModePerm)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	exitVal := m.Run()

	err = os.RemoveAll("slt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	os.RemoveAll(testDirName)
	err = os.Remove(testFileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	os.Remove("test.zip")
	os.Remove("slt.location")
	os.Remove("slt_template.ini")
	os.Remove("slt.ini")

	os.Exit(exitVal)
}

func createTestDir() (string, error) {
	curDir, err := os.Executable()
	if err != nil {
		return "", err
	}
	basepath := filepath.Dir(curDir)
	testDir := filepath.Join(basepath, testDirName)
	err = os.MkdirAll(testDir, os.ModePerm)
	if err != nil {
		return "", err
	}
	filePath := filepath.Join(testDir, testFileName)
	f, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = os.Stat(filePath)
	if err != nil {
		return "", err
	}
	_, err = f.WriteString("test")
	return testDir, err
}

func TestCleanupDir(t *testing.T) {
	var api UtilAPI = NewUtilAPI()
	t.Run("verify cleanup", func(t *testing.T) {
		testDir, err := createTestDir()
		if err != nil {
			t.Logf("Cannot create dir for testing: %s", err)
			t.Fail()
		}
		err = api.CleanupDir(testDir)
		assert.Nil(t, err)
		filePath := filepath.Join(testDir, "test.txt")
		_, err = os.Stat(filePath)
		assert.Equal(t, true, os.IsNotExist(err), "Error while CleanupDir")
	})

	t.Run("verify cleanup errors", func(t *testing.T) {
		err := api.CleanupDir("wrongDir")
		assert.NotNil(t, err)
	})
}

func TestCleanupDirOsRemoveAllErr(t *testing.T) {
	var api UtilAPI = NewUtilAPI()
	osRemoveAll = func(path string) error {
		return errors.New("osRemoveAll failure")
	}
	curDir, err := os.Executable()
	if err != nil {
		t.Logf("cannot get current folder: %s", err)
		t.Fail()
	}
	basepath := filepath.Dir(curDir)
	testDir := filepath.Join(basepath, testDirName)
	err = os.MkdirAll(testDir, os.ModePerm)
	if err == nil {
		filePath := filepath.Join(testDir, testFileName)
		_, err := os.Create(filePath)
		if err == nil {
			err = api.CleanupDir(testDir)
			assert.EqualError(t, err, "osRemoveAll failure")
		} else {
			t.Logf("Cannot create file for testing: %s", err)
			t.Fail()
		}
	} else {
		t.Logf("Cannot create folder for testing: %s", err)
		t.Fail()
	}
}

func TestPanicCaseSilabsDir(t *testing.T) {
	defer func() { recover() }()

	initMocks(t)
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")

	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(errors.New("Ensure dir failure"))
	api.ResetConfig()

	globalSltDir = ""
	api.SltDir()

	t.Errorf("SltDir() should have panicked  on silabs dir")
}

func TestPanicCaseSltDir(t *testing.T) {
	defer func() { recover() }()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	silabsDir := "test"
	sltDirTest := filepath.Join(silabsDir, "slt")
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	iniFile := filepath.Join(wd, defaultConfig)
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return(silabsDir)
	wingMock.EXPECT().EnsureDirectory(silabsDir).AnyTimes().Return(nil)
	wingMock.EXPECT().EnsureDirectory(sltDirTest).AnyTimes().Return(errors.New("Ensure dir failure"))
	systemMock.EXPECT().OSIsNotExist(iniFile).Times(1).Return(true)

	api.ResetConfig()
	globalSltDir = ""
	api.SltDir()

	t.Errorf("SltDir() should have panicked on slt fir")
}

func initMocks(t *testing.T) *gomock.Controller {
	ctrl := gomock.NewController(t)
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	api = NewUtilAPIExt(wingMock, systemMock)
	return ctrl
}

func TestGlobalSltDirDoesNotLoadConfig(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	savedDir, savedConfig := globalSltDir, sltConfig
	t.Cleanup(func() {
		globalSltDir = savedDir
		sltConfig = savedConfig
	})
	globalSltDir = ""
	sltConfig = nil

	silabsDir := filepath.Join(slttestlib.TempDir(t), "silabs")
	want := filepath.Join(silabsDir, "slt")
	wingMock.EXPECT().SilabsDirectory().Return(silabsDir)
	wingMock.EXPECT().EnsureDirectory(silabsDir).Return(nil)
	wingMock.EXPECT().EnsureDirectory(want).Return(nil)

	assert.Equal(t, want, api.GlobalSltDir())
	assert.Nil(t, sltConfig)
}

func TestSltDirReloadsActiveCatalogWithoutConfigInitialization(t *testing.T) {
	savedDir, savedConfig := globalSltDir, sltConfig
	t.Cleanup(func() {
		globalSltDir = savedDir
		sltConfig = savedConfig
	})
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	globalSltDir = global
	sltConfig = nil
	u := NewUtilAPI().(*Util)
	t.Cleanup(u.closeActiveCatalogService)

	catalogAPI := installations.NewInstallationsAPI(global)
	catalog, err := catalogAPI.LoadOrMigrate(global)
	require.NoError(t, err)
	require.Equal(t, global, u.SltDir())
	firstService := u.activeCatalog
	require.NotNil(t, firstService)

	second := filepath.Join(slttestlib.TempDir(t), "second", "slt")
	catalog.Active = second
	catalog.Entries = append(catalog.Entries, installations.Entry{Path: second})
	require.NoError(t, catalogAPI.Save(catalog))

	// The watcher can refresh the settings cache before publishing the active path.
	require.Eventually(t, func() bool {
		active, err := firstService.Active()
		return err == nil && active == second
	}, 3*time.Second, 20*time.Millisecond)
	require.Equal(t, second, u.SltDir())
	require.Same(t, firstService, u.activeCatalog)
	require.Nil(t, sltConfig)
}

func TestSltDirRefreshesAfterExternalCatalogReplacementAndRecovery(t *testing.T) {
	savedDir, savedConfig := globalSltDir, sltConfig
	t.Cleanup(func() {
		globalSltDir = savedDir
		sltConfig = savedConfig
	})
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	globalSltDir = global
	sltConfig = nil
	u := NewUtilAPI().(*Util)
	t.Cleanup(u.closeActiveCatalogService)

	catalogAPI := installations.NewInstallationsAPI(global)
	_, err := catalogAPI.LoadOrMigrate(global)
	require.NoError(t, err)
	require.Equal(t, global, u.SltDir())
	service := u.activeCatalog

	second := filepath.Join(slttestlib.TempDir(t), "second", "slt")
	writeExternalInstallationsCatalog(t, global, second, []string{global, second})
	require.Eventually(t, func() bool {
		return u.SltDir() == second
	}, 3*time.Second, 20*time.Millisecond)
	require.Same(t, service, u.activeCatalog)

	writeExternalInstallationsCatalog(t, global, "", []string{global, second})
	require.Eventually(t, func() bool {
		_, err := service.Active()
		return err != nil
	}, 3*time.Second, 20*time.Millisecond)

	writeExternalInstallationsCatalog(t, global, global, []string{global, second})
	require.Eventually(t, func() bool {
		active, err := service.Active()
		return err == nil && active == global
	}, 3*time.Second, 20*time.Millisecond)
	require.Equal(t, global, u.SltDir())
}

func TestSltDirConcurrentCachedReads(t *testing.T) {
	savedDir, savedConfig := globalSltDir, sltConfig
	t.Cleanup(func() {
		globalSltDir = savedDir
		sltConfig = savedConfig
	})
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	globalSltDir = global
	sltConfig = nil
	u := NewUtilAPI().(*Util)
	t.Cleanup(u.closeActiveCatalogService)

	_, err := installations.NewInstallationsAPI(global).LoadOrMigrate(global)
	require.NoError(t, err)
	require.Equal(t, global, u.SltDir())
	service := u.activeCatalog

	const callers = 32
	results := make(chan string, callers)
	var wait sync.WaitGroup
	for range callers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			results <- u.SltDir()
		}()
	}
	wait.Wait()
	close(results)
	for active := range results {
		require.Equal(t, global, active)
	}
	require.Same(t, service, u.activeCatalog)
}

func writeExternalInstallationsCatalog(t *testing.T, global, active string, entries []string) {
	t.Helper()
	var content strings.Builder
	fmt.Fprintf(&content, "[installations]\nactive = %q\n", active)
	for _, entry := range entries {
		fmt.Fprintf(&content, "\n[[installations.entries]]\npath = %q\n", entry)
	}
	replacement := settings.Path(global) + ".external-replacement"
	require.NoError(t, os.WriteFile(replacement, []byte(content.String()), 0o600))
	require.NoError(t, os.Rename(replacement, settings.Path(global)))
}

func TestResolveActiveSltDirReportsMalformedCatalog(t *testing.T) {
	savedDir, savedConfig := globalSltDir, sltConfig
	t.Cleanup(func() {
		globalSltDir = savedDir
		sltConfig = savedConfig
	})
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	globalSltDir = global
	sltConfig = nil
	require.NoError(t, os.MkdirAll(global, 0o755))
	require.NoError(t, os.WriteFile(settings.Path(global), []byte("[installations]\nactive = \"\"\n"), 0o600))

	_, err := NewUtilAPI().ResolveActiveSltDir()

	require.ErrorContains(t, err, "active must be non-empty")
}

func TestGetParam(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	val, err := api.GetConfigVal("assetsGui")
	assert.Nil(t, err)
	assert.Equal(t, "https://updates.silabs.com/studio/v6/updates/update_site/gui.zip", val)

	val, err = api.GetConfigVal("assets")
	assert.Equal(t, "", val)
	assert.NotNil(t, err)
	assert.EqualError(t, err, "param not found: assets")

	time.Sleep(2 * time.Second)
	configDir := filepath.Join("slt", "slt_template.ini")
	_, err = os.Stat(configDir)
	assert.True(t, os.IsNotExist(err))
}

func TestGetNewParam(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	api = NewUtilAPIExt(wingMock, NewSystemAPI())

	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)

	api.ResetConfig()

	val, err := api.GetConfigVal("assetsGui")
	assert.Nil(t, err)
	assert.Equal(t, "https://updates.silabs.com/studio/v6/updates/update_site/gui.zip", val)

	configFile := filepath.Join("slt", "slt_template.ini")
	_, err = os.Stat(configFile)
	assert.True(t, os.IsNotExist(err))
}

func TestDeleteConfig(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	api = NewUtilAPIExt(wingMock, NewSystemAPI())

	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)

	configFile := filepath.Join("slt", "slt.ini")
	os.Remove(configFile)

	api.ResetConfig()

	val, err := api.GetConfigVal("assetsGui")
	assert.Nil(t, err)
	assert.Equal(t, "https://updates.silabs.com/studio/v6/updates/update_site/gui.zip", val)

	api.DeleteConfig()

	_, err = os.Stat(configFile)
	assert.True(t, os.IsNotExist(err))
}

// TestGetConfiguredVal_KeyNotInFile verifies that a key present only in the
// hardcoded defaults (not in any real config file) is NOT returned by
// GetConfiguredVal.
func TestGetConfiguredVal_KeyNotInFile(t *testing.T) {
	// White-box: force hardcoded-only state.
	sltConfig = ini.Empty()
	_, _ = sltConfig.NewSection("settings")
	configuredKeys = map[string]struct{}{} // nothing explicitly configured

	val, ok, err := (&Util{}).GetConfiguredVal("assetsGui")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Empty(t, val)
}

// TestGetConfiguredVal_KeyInFile verifies that a key recorded in
// configuredKeys (i.e. came from a real config file) is returned.
func TestGetConfiguredVal_KeyInFile(t *testing.T) {
	sltConfig = ini.Empty()
	section, _ := sltConfig.NewSection("settings")
	_, _ = section.NewKey("assetsManifest", "https://my-override.example.com/manifest.zip")
	configuredKeys = map[string]struct{}{"assetsManifest": {}}

	val, ok, err := (&Util{}).GetConfiguredVal("assetsManifest")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "https://my-override.example.com/manifest.zip", val)
}

// TestGetConfiguredVal_EmptyValue verifies that a key explicitly set to ""
// in the ini file is NOT treated as configured (empty string → not ok).
func TestGetConfiguredVal_EmptyValue(t *testing.T) {
	sltConfig = ini.Empty()
	section, _ := sltConfig.NewSection("settings")
	_, _ = section.NewKey("assetsManifest", "")
	configuredKeys = map[string]struct{}{"assetsManifest": {}}

	val, ok, err := (&Util{}).GetConfiguredVal("assetsManifest")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Empty(t, val)
}

// TestUpdateSettings_NonDefaultValueMarksConfigured verifies that
// UpdateSettings with a value different from the hardcoded default records
// the key in configuredKeys, making it retrievable via GetConfiguredVal.
func TestUpdateSettings_NonDefaultValueMarksConfigured(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	api.ResetConfig()
	err := api.UpdateSettings(map[string]string{"assetsManifest": "https://custom.example.com/manifest.zip"})
	assert.NoError(t, err)

	val, ok, err := api.(*Util).GetConfiguredVal("assetsManifest")
	assert.NoError(t, err)
	assert.True(t, ok, "non-default value must be marked as configured")
	assert.Equal(t, "https://custom.example.com/manifest.zip", val)
}

// TestUpdateSettings_DefaultValueDoesNotMarkConfigured verifies that setting
// a value equal to the hardcoded default via UpdateSettings does NOT add it
// to configuredKeys (it is indistinguishable from "not explicitly set").
func TestUpdateSettings_DefaultValueDoesNotMarkConfigured(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	api.ResetConfig()
	defaultManifest := configMap["assetsManifest"]
	err := api.UpdateSettings(map[string]string{"assetsManifest": defaultManifest})
	assert.NoError(t, err)

	_, ok, err := api.(*Util).GetConfiguredVal("assetsManifest")
	assert.NoError(t, err)
	assert.False(t, ok, "value equal to default must NOT be marked as configured")
}

// TestUpdateSettings_PreviouslyConfiguredKeyRetainedWhenSetToDefault verifies
// that once a key was explicitly configured (e.g. loaded from a real ini),
// a subsequent UpdateSettings call with the default value still keeps it in
// configuredKeys (wasConfigured=true path).
func TestUpdateSettings_PreviouslyConfiguredKeyRetainedWhenSetToDefault(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	api.ResetConfig()
	// Simulate key coming from a real config file.
	err := api.UpdateSettings(map[string]string{"assetsManifest": "https://custom.example.com/manifest.zip"})
	assert.NoError(t, err)

	// Now override it back to the hardcoded default; wasConfigured=true so it stays.
	defaultManifest := configMap["assetsManifest"]
	err = api.UpdateSettings(map[string]string{"assetsManifest": defaultManifest})
	assert.NoError(t, err)

	val, ok, err := api.(*Util).GetConfiguredVal("assetsManifest")
	assert.NoError(t, err)
	assert.True(t, ok, "previously-configured key must remain configured even after reset to default")
	assert.Equal(t, defaultManifest, val)
}

func TestGetParamError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().IniLoad(gomock.Any()).AnyTimes().Return(nil, errors.New("ini load failure"))

	api.ResetConfig()
	val, err := api.GetConfigVal("assetsGui")
	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(val, "gui.zip"), val)
}

func TestApiFunctions(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	os.Remove(testFileName)

	wingMock.EXPECT().EnsureDirectory("test").AnyTimes().Return(nil)

	assert.NotNil(t, NewUtilAPI())
	assert.Nil(t, wingMock.EnsureDirectory("test"))

	systemAPI := NewSystemAPI()

	if systemAPI.OSIsNotExist("test") {
		test, _ := systemAPI.OSCreate(testFileName)
		test.Close()
	}

	_, err := systemAPI.OSReadFile("none")
	assert.NotNil(t, err)

	err = systemAPI.OSRemove("none")
	assert.NotNil(t, err)

	err = systemAPI.OSRemoveAll("none")
	assert.NoError(t, err)

	f, err := systemAPI.OSCreate(testFileName)
	assert.Nil(t, err)

	_, err = systemAPI.FileWriteString(f, "my test string")
	assert.Nil(t, err)
	f.Close()

	f, err = os.Open(testFileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	buf, err := systemAPI.OSReadFile(testFileName)
	assert.NotNil(t, buf)
	assert.Nil(t, err)
	assert.Equal(t, "my test string", string(buf))

	var r io.ReadCloser = (*os.File)(f)
	buf, err = systemAPI.IOReadAll(r)
	assert.NotNil(t, buf)
	assert.Nil(t, err)
	assert.Equal(t, "my test string", string(buf))

	err = systemAPI.OSMkdirAll(testDirName, os.ModePerm)
	assert.Nil(t, err)

	f.Close()
	r.Close()

	f, err = systemAPI.OSCreate(testFileName)
	assert.Nil(t, err)
	_, err = systemAPI.FileWrite(f, []byte("abc"))
	assert.Nil(t, err)
	f.Close()

	err = systemAPI.OSRename("old", "new")
	assert.NotNil(t, err)

	err = systemAPI.VerifyUrl("none")
	assert.NotNil(t, err)

	w_pkg.SetRootDistroUrl("none")
	w_pkg.SetDownloadCacheDirectory("non")
	wingAPI := NewWingGoAPI()
	dir := wingAPI.SilabsDirectory()
	assert.True(t, len(dir) > 0)

	res := wingAPI.PathExists("wrong/path")
	assert.False(t, res)

	err = wingAPI.DownloadFileFromURL("none", "none", "")
	assert.NotNil(t, err)

	err = wingAPI.Unzip("none", "none")
	assert.NotNil(t, err)

	_, err = wingAPI.ReadLocalInfo()
	assert.Nil(t, err)

	_, _, err = wingAPI.ReadRemoteInfo()
	assert.NotNil(t, err)

	_, err = wingAPI.InstallPackage("id", "", false, nil, nil, nil, nil)
	assert.NotNil(t, err)

	_, err = wingAPI.SearchClosestPackage("id", "", nil, true)
	assert.NotNil(t, err)

	_, err = wingAPI.SearchClosestCompositePackage("id", "", nil, true)
	assert.NotNil(t, err)

	err = wingAPI.EnsureDirectory("slt")
	assert.Nil(t, err)

	wingAPI.SetRootDistroUrl("id")

	_, err = wingAPI.GetFolderFromZip("test.zip")
	assert.NotNil(t, err)

	wingAPI.SetDownloadCacheDirectory("none")
}

func TestWingGoSetDownloadCacheDirectorySetsBothWingAccessors(t *testing.T) {
	previousAPIPath := w_api.DownloadCacheDirectory()
	previousPackagePath := w_pkg.DownloadCacheDirectory()
	t.Cleanup(func() {
		w_api.SetDownloadCacheDirectory(previousAPIPath)
		w_pkg.SetDownloadCacheDirectory(previousPackagePath)
	})

	cacheDirectory := filepath.Join(slttestlib.TempDir(t), "archive-cache")
	NewWingGoAPI().SetDownloadCacheDirectory(cacheDirectory)

	assert.Equal(t, cacheDirectory, w_api.DownloadCacheDirectory())
	assert.Equal(t, cacheDirectory, w_pkg.DownloadCacheDirectory())
}

func TestZipDir(t *testing.T) {
	os.RemoveAll(testDirName)
	testDir, err := createTestDir()
	if err != nil {
		t.Logf("Cannot create dir for testing: %s", err)
		t.Fail()
	}
	api := NewUtilAPI()
	z, err := api.ZipDir(testDir, testZipFileName)
	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(z, testZipFileName), z)

	_, err = api.ZipDir("wrong\\dir", testZipFileName)
	assert.True(t, strings.HasPrefix(err.Error(), "dir does not exist:"), err.Error())
}

func TestZipDirFailureOSCreate(t *testing.T) {
	os.RemoveAll(testDirName)
	testDir, err := createTestDir()
	if err != nil {
		t.Logf("Cannot create dir for testing: %s", err)
		t.Fail()
	}

	initMocks(t)

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, errors.New("OSCreate failure"))

	_, err = api.ZipDir(testDir, "zip.zip")
	assert.True(t, strings.HasPrefix(err.Error(), "OSCreate failure"), err.Error())
}

func TestZipDirFailureOSOpen(t *testing.T) {
	os.RemoveAll(testDirName)
	testDir, err := createTestDir()
	if err != nil {
		t.Logf("Cannot create dir for testing: %s", err)
		t.Fail()
	}

	ctrl := initMocks(t)
	defer ctrl.Finish()

	f, err := os.Create(testZipFileName)
	if err != nil {
		t.Logf("Cannot create test zip file for testing: %s", err)
		t.Fail()
	}
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(f, nil)
	systemMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(nil, errors.New("OSOpen failure"))

	_, err = api.ZipDir(testDir, "zip.zip")
	assert.True(t, strings.HasPrefix(err.Error(), "OSOpen failure"), err.Error())
}

func TestZipDirFailuresZipWriter(t *testing.T) {
	os.RemoveAll(testDirName)
	testDir, err := createTestDir()
	if err != nil {
		t.Logf("Cannot create dir for testing: %s", err)
		t.Fail()
	}

	ctrl := initMocks(t)
	defer ctrl.Finish()

	f, err := os.Create(testZipFileName)
	if err != nil {
		t.Logf("Cannot create test zip file for testing: %s", err)
		t.Fail()
	}
	defer f.Close()

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(f, nil)
	systemMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(f, nil)
	systemMock.EXPECT().ZipWriterCreate(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, errors.New("ZipWriter failure"))

	_, err = api.ZipDir(testDir, "zip.zip")
	assert.True(t, strings.HasPrefix(err.Error(), "ZipWriter failure"), err.Error())
}

func TestZipDirFailuresWalker(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, nil)

	_, err := api.ZipDir("wrong/dir", "zip.zip")
	assert.NotNil(t, err, "shall be failure on the wrong dir to zip")
}

func TestZipDirFailureCopy(t *testing.T) {
	os.RemoveAll(testDirName)
	testDir, err := createTestDir()
	if err != nil {
		t.Logf("Cannot create dir for testing: %s", err)
		t.Fail()
	}

	ctrl := initMocks(t)
	defer ctrl.Finish()

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, nil)
	systemMock.EXPECT().OSOpen(gomock.Any()).AnyTimes().Return(nil, nil)
	systemMock.EXPECT().ZipWriterCreate(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)

	_, err = api.ZipDir(testDir, "zip.zip")
	assert.Equal(t, "invalid argument", err.Error())
}

func TestLoadSettings(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	utilApi := NewUtilAPI()

	data, err := utilApi.LoadSettings(iniFile)

	assert.Nil(t, err)
	assert.Equal(t, 8, len(data))
}

func TestLoadSettings_WrongSetting(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "wrong_setting.ini")
	utilApi := NewUtilAPI()

	_, err := utilApi.LoadSettings(iniFile)
	assert.Contains(t, err.Error(), "unknown setting")
	assert.Contains(t, err.Error(), "testSetting")
}

func TestLoadSettingsErrorNotExist(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	systemMock.EXPECT().OSIsNotExist("test").AnyTimes().Return(true)
	_, err := api.LoadSettings("test")
	assert.EqualError(t, err, "test does not exist")
}

func TestDeleteConfigErrorNotExist(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return("")
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(errors.New("OSRemove error"))
	err := api.DeleteConfig()
	assert.EqualError(t, err, "OSRemove error")
}

func TestLoadSettingsErrorIniLoad(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	systemMock.EXPECT().OSIsNotExist("test").AnyTimes().Return(false)
	systemMock.EXPECT().IniLoad("test").AnyTimes().Return(nil, errors.New("iniLoad error"))
	_, err := api.LoadSettings("test")
	assert.Contains(t, err.Error(), "iniLoad error")
}

func TestDefaultSettings(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	globalSltDir = wd
	cfgTest.SaveTo(filepath.Join(globalSltDir, "slt.ini"))
	utilApi := NewUtilAPI()
	utilApi.ResetConfig()

	val, err := utilApi.GetConfigVal("mode")
	assert.NoError(t, err)
	assert.Equal(t, "develop", val)
}

func TestGetDistroErrorDistroUri(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	sltConfigCopy := sltConfig
	defer func(copy *ini.File) {
		sltConfig = copy
	}(sltConfigCopy)
	sltConfig = cfgTest
	sltConfig.DeleteSection("settings")
	delete(configMap, "distroUri")

	utilApi := NewUtilAPI()

	_, err = utilApi.GetDistro()
	assert.EqualError(t, err, "param not found: distroUri")
}

func TestGetDistroErrorDistroGet(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	sltConfigCopy := sltConfig
	defer func(copy *ini.File) {
		sltConfig = copy
	}(sltConfigCopy)
	sltConfig = cfgTest
	section := sltConfig.Section("settings")
	section.DeleteKey("distroUri")
	section.NewKey("distroUri", "I'm worng url")

	utilApi := NewUtilAPI()

	_, err = utilApi.GetDistro()
	assert.True(t, strings.Contains(err.Error(), " unsupported protocol scheme"), err.Error())
}

func TestGetDistroFailUrlParse(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	sltConfigCopy := sltConfig
	defer func(copy *ini.File) {
		sltConfig = copy
	}(sltConfigCopy)
	sltConfig = cfgTest
	section := sltConfig.Section("settings")
	section.DeleteKey("distroUri")
	section.NewKey("distroUri", "htt ps://artifactory.silabs.net/#slt#/distro.json")

	utilApi := NewUtilAPI()

	_, err = utilApi.GetDistro()
	assert.True(t, strings.Contains(err.Error(), " URL cannot contain colon"), err.Error())
}

func TestGetSettings(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	//wingMock.EXPECT().SilabsDirectory().Times(1).Return(".")
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	data := api.GetSettings()
	assert.NotNil(t, data)
}

func TestVerifyUrl(t *testing.T) {
	systemApi := NewSystemAPI()
	assert.Nil(t, systemApi.VerifyUrl("*"))
	assert.NotNil(t, systemApi.VerifyUrl("blah"))
}

func TestCancel(t *testing.T) {
	winGo := NewWingGoAPI()
	winGo.SetCancel(true)
	assert.Equal(t, true, w_go.GetCancelToken())
	winGo.SetCancel(false)
	assert.Equal(t, false, w_go.GetCancelToken())
}

func copyFile(source string, dest string) {
	sourceFile, err := os.Open(source)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer sourceFile.Close()
	os.Mkdir(filepath.Dir(dest), os.ModePerm)
	destFile, err := os.Create(dest)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer destFile.Close()
	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func TestLoadSameFolderConfig(t *testing.T) {
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")

	sltExe, err := os.Executable()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	dst := filepath.Join(filepath.Dir(sltExe), defaultConfig)
	defer os.Remove(dst)
	copyFile(iniFile, dst)

	util := Util{
		system: NewSystemAPI(),
	}
	util.ResetConfig()
	res := util.loadStagingConfig()

	assert.Equal(t, dst, res)
	assert.NotNil(t, sltConfig)

	globalSltDir = "test"
	defer func() { globalSltDir = "" }()
}

func TestLoadConfigPrefersExecutableRelativeConfigOverInstallationConfig(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	previousGlobalSltDir := globalSltDir
	previousConfig := sltConfig
	previousConfiguredKeys := configuredKeys
	defer func() {
		globalSltDir = previousGlobalSltDir
		sltConfig = previousConfig
		configuredKeys = previousConfiguredKeys
	}()

	globalRoot := slttestlib.TempDir(t)
	installationDir := filepath.Join(slttestlib.TempDir(t), "installation", "slt")
	require.NoError(t, os.MkdirAll(installationDir, os.ModePerm))
	require.NoError(t, os.WriteFile(
		filepath.Join(installationDir, "slt.ini"),
		[]byte("[settings]\nmode = installation\n"),
		os.ModePerm,
	))

	sltExe, err := os.Executable()
	require.NoError(t, err)
	sltExeFolder := filepath.Dir(sltExe)
	stagingConfigPath := filepath.Join(sltExeFolder, defaultConfig)
	stagingConfig := ini.Empty()
	_, err = stagingConfig.NewSection("settings")
	require.NoError(t, err)
	_, err = stagingConfig.Section("settings").NewKey("mode", "staging")
	require.NoError(t, err)

	wingMock.EXPECT().SilabsDirectory().Times(1).Return(globalRoot)
	wingMock.EXPECT().EnsureDirectory(globalRoot).Times(1).Return(nil)
	wingMock.EXPECT().EnsureDirectory(filepath.Join(globalRoot, "slt")).Times(1).Return(nil)
	systemMock.EXPECT().OSIsNotExist(stagingConfigPath).Times(1).Return(false)
	systemMock.EXPECT().IniLoad(stagingConfigPath).Times(1).Return(stagingConfig, nil)

	globalSltDir = ""
	sltConfig = nil
	configuredKeys = map[string]struct{}{}
	util := Util{wing: wingMock, system: systemMock}
	util.loadConfig()

	assert.Equal(t, "staging", sltConfig.Section("settings").Key("mode").String())
	_, err = os.Stat(filepath.Join(globalRoot, "slt", "slt_template.ini"))
	assert.True(t, os.IsNotExist(err))
}

func TestCreateTemplateFile(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	previousGlobalSltDir := globalSltDir
	defer func() { globalSltDir = previousGlobalSltDir }()

	globalRoot := slttestlib.TempDir(t)
	globalDir := filepath.Join(globalRoot, "slt")
	wingMock.EXPECT().SilabsDirectory().Times(1).Return(globalRoot)
	wingMock.EXPECT().EnsureDirectory(globalRoot).Times(1).DoAndReturn(func(path string) error {
		return os.MkdirAll(path, 0o755)
	})
	wingMock.EXPECT().EnsureDirectory(globalDir).Times(1).DoAndReturn(func(path string) error {
		return os.MkdirAll(path, 0o755)
	})

	globalSltDir = ""
	util := Util{wing: wingMock, system: NewSystemAPI()}
	util.createTemplateFile()
	util.createTemplateFile()

	contents, err := os.ReadFile(filepath.Join(globalDir, "slt_template.ini"))
	require.NoError(t, err)
	assert.Contains(t, string(contents), templateComments[0])
	assert.Contains(t, string(contents), templateComments[1])
	assert.Contains(t, string(contents), "[settings]")
}

func TestSystemOSCwdAndUtilFileExists(t *testing.T) {
	currentDir, err := NewSystemAPI().OSCwd()
	require.NoError(t, err)
	assert.NotEmpty(t, currentDir)

	path := filepath.Join(slttestlib.TempDir(t), "exists.txt")
	require.NoError(t, os.WriteFile(path, []byte("exists"), 0o644))
	assert.True(t, (&Util{}).FileExists(path))
}

func prepareSltLocation(location string) (*Util, string) {
	sltLocation = ""
	globalSltDir = ""
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	sltDir := filepath.Join(wd, "slt")
	os.Mkdir(sltDir, os.ModePerm)

	sltLocationFileName := filepath.Join(wd, "slt", sltLocationFile)
	if location == "" {
		location = sltLocationFileName
	}
	if err := os.WriteFile(sltLocationFileName, []byte(location), os.ModePerm); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	wingMock.EXPECT().SilabsDirectory().Times(1).Return(wd)
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).Times(2).Return(nil)

	util := Util{
		wing:   wingMock,
		system: NewSystemAPI(),
	}

	return &util, sltLocationFileName
}

func TestGetParamDefault(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	wingMock.EXPECT().SilabsDirectory().AnyTimes().Return(wd)
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	dst := filepath.Join(wd, "slt", "slt.ini")
	defer os.Remove(dst)
	copyFile(iniFile, dst)
	sltConfig = nil
	globalSltDir = ""

	util := Util{
		wing:   wingMock,
		system: NewSystemAPI(),
	}

	val, err := util.GetConfigVal("checkCrossBoundary")
	assert.Equal(t, "true", val)
	assert.Nil(t, err)
}

func TestLoadStagingConfigStep2(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	util := Util{
		system: systemMock,
	}
	sltExe, err := os.Executable()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	sltExeFolder := filepath.Join(filepath.Dir(sltExe))
	ini1 := filepath.Join(sltExeFolder, defaultConfig)
	ini2 := filepath.Join(filepath.Clean(sltExeFolder+"/../.."), defaultConfig)
	gomock.InOrder(
		systemMock.EXPECT().OSIsNotExist(ini1).Times(1).Return(true),
		systemMock.EXPECT().OSIsNotExist(ini2).Times(1).Return(false),
		systemMock.EXPECT().IniLoad(ini2).Times(1).Return(cfgTest, nil),
	)

	sltConfig = nil
	ret := util.loadStagingConfig()

	assert.Equal(t, ini2, ret)
	assert.NotNil(t, sltConfig)
}

func TestLoadStagingConfigStep3(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	iniFile := filepath.Join(slttestlib.RepoRoot(), "slt_libs", "mocks", "data", "test.ini")
	cfgTest, err := ini.Load(iniFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	util := Util{
		system: systemMock,
	}
	sltExe, err := os.Executable()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	sltExeFolder := filepath.Join(filepath.Dir(sltExe))

	ini1 := filepath.Join(sltExeFolder, defaultConfig)
	ini2 := filepath.Join(filepath.Clean(sltExeFolder+"/../.."), defaultConfig)
	ini3 := filepath.Join(filepath.Clean(sltExeFolder+"/../../.."), defaultConfig)
	gomock.InOrder(
		systemMock.EXPECT().OSIsNotExist(ini1).Times(1).Return(true),
		systemMock.EXPECT().OSIsNotExist(ini2).Times(1).Return(true),
		systemMock.EXPECT().OSIsNotExist(ini3).Times(1).Return(false),
		systemMock.EXPECT().IniLoad(ini3).Times(1).Return(cfgTest, nil),
	)

	sltConfig = nil
	ret := util.loadStagingConfig()

	assert.Equal(t, ini3, ret)
	assert.NotNil(t, sltConfig)
}

func TestConvertToFromUnc(t *testing.T) {
	util := Util{}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	wdUnc := uncPrefix + wd

	assert.Equal(t, wdUnc, util.ConvertToFromUnc(true, wd))
	assert.Equal(t, wdUnc, util.ConvertToFromUnc(true, wdUnc))
	assert.Equal(t, wd, util.ConvertToFromUnc(false, wdUnc))
	assert.Equal(t, wd, util.ConvertToFromUnc(false, wd))
}
