/*******************************************************************************
 * @file
 * @brief Tests selection of local and remote asset sources and cache destinations.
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

package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	mock_assets "slt/slt_libs/mocks/assets"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	"strings"
	"testing"

	"net/http"
	"net/http/httptest"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

var testFile *os.File
var ctrl *gomock.Controller
var wingMock *mock_util.MockWingGoAPI
var utilMock *mock_util.MockUtilAPI
var lockFileMock *mock_assets.MockFileMutexAPI
var systemMock *mock_util.MockSystemAPI
var assets Assets
var unlockCount int
var wd string

const timeStampOld = "702514211898"
const timeStampNew = "2702514211898"
const timeStampCur = "1702514211898"

func TestMain(m *testing.M) {

	slttestlib.BeginPackageTests()
	testFile, _ = os.CreateTemp(filepath.Join(slttestlib.PackageTestDir(), "tmp"), "test")
	var err error
	wd, err = os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	exitVal := m.Run()

	os.RemoveAll(filepath.Join(wd, "../../slt_libs/mocks/data/zip/"))
	os.Remove("test.txt")
	os.Remove("lock.txt")
	os.Exit(exitVal)
}

func initMocks(t *testing.T) *gomock.Controller {
	ctrl = gomock.NewController(t)
	wingMock = mock_util.NewMockWingGoAPI(ctrl)
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	lockFileMock = mock_assets.NewMockFileMutexAPI(ctrl)
	systemMock = mock_util.NewMockSystemAPI(ctrl)
	assets = Assets{
		util:      utilMock,
		wing:      wingMock,
		system:    systemMock,
		fileMutex: lockFileMock,
	}

	utilMock.EXPECT().SltDir().AnyTimes().Return(".")
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)

	return ctrl
}

func httpTestHandlerNewTimestamp(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, timeStampNew)
}

func httpTestHandlerOldTimestamp(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, timeStampOld)
}

func unlockMock() {
	unlockCount++
}

func prepareHappyPass(ts *httptest.Server, timestamp1 string, timestamp2 string) {
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().DoAndReturn(func(name string) ([]byte, error) {
		if strings.HasSuffix(name, ".timestamp.partial") {
			return []byte(timestamp2), nil
		}
		return []byte(timestamp1), nil
	})
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(testFile, nil)
	systemMock.EXPECT().IOReadAll(gomock.Any()).AnyTimes().Return([]byte(timestamp2), nil)
	systemMock.EXPECT().OSRemoveAll(gomock.Any()).AnyTimes().Return(nil)
	wingMock.EXPECT().DownloadFileFromURL(gomock.Any(), gomock.Any(), "").AnyTimes().Return(nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
}

func mockDirectoryEntries(t *testing.T, names ...string) []os.DirEntry {
	t.Helper()
	root := slttestlib.TempDir(t)
	for _, name := range names {
		require.NoError(t, os.Mkdir(filepath.Join(root, name), 0o755))
	}
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	return entries
}

func TestSyncHappyPassLocalZip(t *testing.T) {
	ctrl = gomock.NewController(t)
	defer ctrl.Finish()
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	zipFile := filepath.Join(wd, "../../slt_libs/mocks/data/zip.zip")
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return(zipFile, nil)
	assets = Assets{
		util:      utilMock,
		wing:      util.NewWingGoAPI(),
		system:    util.NewSystemAPI(),
		fileMutex: NewFileMutexAPI(),
	}

	val, err := assets.SyncAssetByType(AssetTypeManifest)
	assert.Nil(t, err)
	assert.Equal(t, filepath.Join(wd, "../../slt_libs/mocks/data/zip/"), val)
}

func TestSyncHappyPassLocal(t *testing.T) {
	ctrl = gomock.NewController(t)
	defer ctrl.Finish()
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	zipFile := filepath.Join(wd, "../../slt_libs/mocks/data/test.ini")
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return("file:///"+zipFile, nil)
	assets = Assets{
		util:      utilMock,
		wing:      util.NewWingGoAPI(),
		system:    util.NewSystemAPI(),
		fileMutex: NewFileMutexAPI(),
	}
	val, err := assets.SyncAssetByType(AssetTypeManifest)
	assert.Nil(t, err)
	assert.True(t, strings.Contains(val, zipFile), val)
}

func TestSyncErrorLocal(t *testing.T) {
	ctrl = gomock.NewController(t)
	defer ctrl.Finish()
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return(filepath.Join(wd, "../../slt_libs/mocks/data/nothing.txt"), nil)
	assets = Assets{
		util:      utilMock,
		wing:      util.NewWingGoAPI(),
		system:    util.NewSystemAPI(),
		fileMutex: NewFileMutexAPI(),
	}

	_, err := assets.SyncAssetByType(AssetTypeManifest)
	assert.True(t, strings.Contains(err.Error(), "nothing.txt"), err.Error())
}

func TestSyncErrorLocalDir(t *testing.T) {
	ctrl = gomock.NewController(t)
	defer ctrl.Finish()
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return(filepath.Join(wd, "../../slt_libs/mocks/data/"), nil)
	assets = Assets{
		util:      utilMock,
		wing:      util.NewWingGoAPI(),
		system:    util.NewSystemAPI(),
		fileMutex: NewFileMutexAPI(),
	}

	_, err := assets.SyncAssetByType(AssetTypeManifest)
	assert.True(t, strings.Contains(err.Error(), "error: path cannot be folder"), err.Error())
}

func TestSyncWrongURL(t *testing.T) {
	ctrl = gomock.NewController(t)
	defer ctrl.Finish()
	utilMock = mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return("I'm worng url", nil)
	assets = Assets{
		util:      utilMock,
		wing:      util.NewWingGoAPI(),
		system:    util.NewSystemAPI(),
		fileMutex: NewFileMutexAPI(),
	}
	_, err := assets.SyncAssetByType(AssetTypeManifest)
	assert.True(t, strings.Contains(err.Error(), "invalid URI for request"), err.Error())
}

func TestSyncHappyPassUrlZip(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerOldTimestamp))
	defer ts.Close()
	prepareHappyPass(ts, timeStampCur, timeStampCur)
	utilMock.EXPECT().CleanupDir(gomock.Any()).AnyTimes().Return(nil)
	wingMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return(ts.URL+"/data.zip", nil)

	_, err := assets.SyncAssetByType(AssetTypeManifest)

	assert.Nil(t, err)
	assert.True(t, unlockCount > 0, "Unlock must be called")
}

func TestSyncHappyPassUrl(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerOldTimestamp))
	defer ts.Close()
	prepareHappyPass(ts, timeStampCur, timeStampCur)
	utilMock.EXPECT().CleanupDir(gomock.Any()).AnyTimes().Return(nil)
	wingMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return(ts.URL+"/data.asset", nil)

	val, err := assets.SyncAssetByType(AssetTypeManifest)

	assert.Nil(t, err)
	assert.True(t, unlockCount > 0, "Unlock must be called")
	assert.True(t, strings.HasSuffix(val, "data.asset"))
	assert.True(t, strings.HasPrefix(val, "assets"))
}

func TestCleanupFailure(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerNewTimestamp))
	defer ts.Close()
	prepareHappyPass(ts, timeStampCur, timeStampNew)
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	wingMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	systemMock.EXPECT().OSReadDir(gomock.Any()).Return(mockDirectoryEntries(t, "data"), nil)
	systemMock.EXPECT().OSRename(gomock.Any(), gomock.Any()).Return(errors.New("rename failure"))
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return(ts.URL+"/data.zip", nil)

	var err error
	stderr := captureStderr(t, func() {
		_, err = assets.SyncAssetByType(AssetTypeManifest)
	})

	assert.NoError(t, err)
	assert.Contains(t, stderr, "Unable to load packages from remote at "+ts.URL+"/data.zip")
	assert.Contains(t, stderr, "Showing packages from previously loaded data")
}

func TestUnzipFailure(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerOldTimestamp))
	defer ts.Close()
	prepareHappyPass(ts, timeStampCur, timeStampNew)
	wingMock.EXPECT().EnsureDirectory(gomock.Any()).AnyTimes().Return(nil)
	wingMock.EXPECT().Unzip(gomock.Any(), gomock.Any()).AnyTimes().Return(errors.New("Unzip failure"))
	utilMock.EXPECT().GetConfigVal(AssetTypeManifest).AnyTimes().Return(ts.URL+"/data.zip", nil)

	var err error
	stderr := captureStderr(t, func() {
		_, err = assets.SyncAssetByType(AssetTypeManifest)
	})

	assert.NoError(t, err)
	assert.Contains(t, stderr, "Unable to load packages from remote at "+ts.URL+"/data.zip")
	assert.Contains(t, stderr, "Showing packages from previously loaded data")
}

func TestHttpGetError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerNewTimestamp))
	defer ts.Close()
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("1702514211898"), nil)

	_, err := assets.syncAsset("", "", "")

	assert.NotNil(t, err)
}

func TestOSCreateError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerNewTimestamp))
	defer ts.Close()
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	lockFileMock.EXPECT().Lock(gomock.Any()).Times(1).Return(unlockMock, nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("702514211898"), nil)
	systemMock.EXPECT().IOReadAll(gomock.Any()).AnyTimes().Return([]byte("1702514211898"), nil)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(nil, errors.New("api.OsAPi.Create failure"))

	_, err := assets.syncAsset(ts.URL+"/testAsset", "testAsset", "")

	assert.Contains(t, err.Error(), "api.OsAPi.Create failure", err.Error())
	assert.True(t, unlockCount > 0, "Unlock must be called")
}

func TestFileWriteStringError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerNewTimestamp))
	defer ts.Close()
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	lockFileMock.EXPECT().Lock(gomock.Any()).Times(1).Return(unlockMock, nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("702514211898"), nil)
	systemMock.EXPECT().IOReadAll(gomock.Any()).AnyTimes().Return([]byte("1702514211898"), nil)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(testFile, nil)
	systemMock.EXPECT().FileWriteString(testFile, gomock.Any()).Return(10, errors.New("FileWriteString failure"))

	_, err := assets.syncAsset(ts.URL+"/testAsset", "testAsset", "")

	assert.Contains(t, err.Error(), "FileWriteString failure", err.Error())
	assert.True(t, unlockCount > 0, "Unlock must be called")
}

func TestSyncErrorGetConfigUriError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilMock.EXPECT().GetConfigVal("assetsGui").Times(1).Return(
		"", errors.New("GetConfigVal(util.AssetsUri) failure"))

	_, err := assets.SyncAssetByType("assetsGui")

	assert.EqualError(t, err, "error GetConfigVal assetsGui: GetConfigVal(util.AssetsUri) failure")
}

func TestSyncErrorGetConfigError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilMock.EXPECT().GetConfigVal("assetsGui").AnyTimes().Return(
		"", errors.New("GetConfigVal(util.assetsGui) failure"))

	_, err := assets.SyncAssetByType("assetsGui")

	assert.EqualError(t, err, "error GetConfigVal assetsGui: GetConfigVal(util.assetsGui) failure")
}

func TestSynLockError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	utilMock.EXPECT().GetConfigVal("assetsGui").AnyTimes().Return("https:\\fake.test", nil)
	utilMock.EXPECT().SltDir().AnyTimes().Return(".")
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(nil, errors.New("Lock failure"))

	_, err := assets.SyncAssetByType("assetsGui")

	assert.EqualError(t, err, "Lock failure")
}

func TestSyncAssetOSReadFileTimestampError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return(nil, errors.New("OSReadFileTimestampError failure"))
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)

	_, err := assets.syncAsset("", "", "")

	assert.Contains(t, err.Error(), "OSReadFileTimestampError failure", err.Error())
}

func TestSyncAssetOSReadFileParseIntError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("I'm not int"), nil)
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)

	_, err := assets.syncAsset("", "", "")

	assert.True(t, strings.HasSuffix(err.Error(), ": invalid syntax"), err.Error())
}

func TestSyncAssetDownloadFileFromUrlTimestampError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(false)
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	wingMock.EXPECT().DownloadFileFromURL(
		gomock.Any(), gomock.Any(), "").AnyTimes().Return(errors.New("DownloadFileFromUrl failure"))

	_, err := assets.syncAsset("", "", "")

	assert.Contains(t, err.Error(), "DownloadFileFromUrl failure", err.Error())
}

func TestSyncAssetOSRemoveError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerNewTimestamp))
	defer ts.Close()
	utilMock.EXPECT().GetConfigVal("assetsGui").AnyTimes().Return("/testRecipe", nil)
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("1702514211898"), nil)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(testFile, nil)
	systemMock.EXPECT().IOReadAll(gomock.Any()).AnyTimes().Return([]byte("1702514211898"), nil)
	wingMock.EXPECT().DownloadFileFromURL(gomock.Any(), gomock.Any(), "").AnyTimes().Return(nil)
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(errors.New("OSRemove failure"))
	wingMock.EXPECT().PathExists("testAsset").AnyTimes().Return(true)
	wingMock.EXPECT().PathExists("testAsset.timestamp").AnyTimes().Return(false)

	_, err := assets.syncAsset("testAsset", "testAsset", "")

	assert.EqualError(t, err, "OSRemove failure")
}

func TestSyncAssetIOReadAllError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerNewTimestamp))
	defer ts.Close()
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("1702514211898"), nil)
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(testFile, nil)
	systemMock.EXPECT().IOReadAll(gomock.Any()).AnyTimes().Return(nil, errors.New("IOReadAll failure"))
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)

	_, err := assets.syncAsset(ts.URL+"/", "testAsset", "")

	assert.Contains(t, err.Error(), "IOReadAll failure", err.Error())
}

func TestSyncAssetIOReadAllparseIntError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerNewTimestamp))
	defer ts.Close()
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(true)
	systemMock.EXPECT().OSReadFile(gomock.Any()).AnyTimes().Return([]byte("1702514211898"), nil)
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	systemMock.EXPECT().OSCreate(gomock.Any()).AnyTimes().Return(testFile, nil)
	systemMock.EXPECT().IOReadAll(gomock.Any()).AnyTimes().Return([]byte("I'm not an int"), nil)
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)

	_, err := assets.syncAsset(ts.URL+"/", "testAsset", "")

	assert.True(t, strings.HasSuffix(err.Error(), ": invalid syntax"), err.Error())
}

func TestDownloadFileFromUrlAssetError(t *testing.T) {
	ctrl := initMocks(t)
	defer ctrl.Finish()
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(nil)
	wingMock.EXPECT().PathExists(gomock.Any()).AnyTimes().Return(false)
	lockFileMock.EXPECT().Lock(gomock.Any()).AnyTimes().Return(unlockMock, nil)
	wingMock.EXPECT().DownloadFileFromURL(
		"testAsset.timestamp", gomock.Any(), "").AnyTimes().Return(nil)
	wingMock.EXPECT().DownloadFileFromURL(
		"testAsset", gomock.Any(), "").AnyTimes().Return(errors.New("TestDownloadFileFromUrlAssetError failure"))

	_, err := assets.syncAsset("testAsset", "testAsset", "")

	assert.Contains(t, err.Error(), "TestDownloadFileFromUrlAssetError failure", err.Error())
}

func TestAssetsApi(t *testing.T) {
	wingAPI := util.NewWingGoAPI()

	assert.False(t, wingAPI.PathExists("wrong path"))

	err := wingAPI.DownloadFileFromURL("url", "wrong", "")
	assert.NotNil(t, err)

	err = wingAPI.Unzip("url", "wrong")
	assert.NotNil(t, err)

	fMutex := NewFileMutexAPI()
	assert.NotNil(t, fMutex)

	unLockFn, err := fMutex.Lock("lock.txt")
	assert.Nil(t, err)
	unLockFn()
	os.Remove("lock.txt")

	system := util.NewSystemAPI()
	assert.NotNil(t, system)

	_, err = system.OSReadFile("wrong file")
	assert.NotNil(t, err)

	err = system.OSRemove("wrong file")
	assert.NotNil(t, err)

	f, err := system.OSCreate("test.txt")
	assert.Nil(t, err)
	f.Close()
	os.Remove("test.txt")

	assets := NewAssetsAPI()
	assert.NotNil(t, assets)
}

func TestCleanupAssetsRemoveAssetError(t *testing.T) {
	defer func() { recover() }()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes().Return(errors.New("Os.Remove failure"))
	sltAsset := Assets{
		system: systemMock,
	}

	err := sltAsset.cleanupAssets("")

	assert.EqualError(t, err, "Os.Remove failure")
}

func TestCleanupAssetsRemoveFolderError(t *testing.T) {
	defer func() { recover() }()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	myDir, _ := os.Executable()
	myFile := filepath.Join(myDir, "test.test")
	target := strings.TrimSuffix(myFile, filepath.Ext(myFile))

	systemMock.EXPECT().OSRemove(myFile).AnyTimes().Return(nil)
	systemMock.EXPECT().OSRemove(target).AnyTimes().Return(errors.New("Os.Remove dir failure"))

	sltAsset := Assets{
		system: systemMock,
	}

	err := sltAsset.cleanupAssets(myFile)
	assert.EqualError(t, err, "Os.Remove dir failure")
}

func TestCleanupAssetsRemoveTimestampError(t *testing.T) {
	defer func() { recover() }()
	ctrl := initMocks(t)
	defer ctrl.Finish()
	myDir, _ := os.Executable()
	myFile := filepath.Join(myDir, "test.test")
	target := strings.TrimSuffix(myFile, filepath.Ext(myFile))

	systemMock.EXPECT().OSRemove(myFile).AnyTimes().Return(nil)
	systemMock.EXPECT().OSRemove(target).AnyTimes().Return(nil)
	systemMock.EXPECT().OSRemove(myFile + ".timestamp").AnyTimes().Return(errors.New("Os.Remove timestamp failure"))

	sltAsset := Assets{
		system: systemMock,
	}

	err := sltAsset.cleanupAssets(myFile)
	assert.EqualError(t, err, "Os.Remove timestamp failure")
}

func TestPrepareAssetPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	assets := Assets{
		util:   utilMock,
		system: systemMock,
	}
	const sltDir = "/test/slt/dir"
	utilMock.EXPECT().SltDir().Times(1).Return(sltDir)
	url := "https://artifactory-local.silabs.net/artifactory/studio-generic-development/v5/assets/test_not_live/assets/slt/manifest.zip"
	hash := sha256.Sum256([]byte(url))
	fullHash := hex.EncodeToString(hash[:])
	hashPrefix := fullHash[:16]
	dirName := sanitizeFilename(hashPrefix)
	expectedDir := filepath.Join(sltDir, "assets", dirName)
	systemMock.EXPECT().OSIsNotExist(expectedDir).Times(1).Return(true)
	systemMock.EXPECT().OSMkdirAll(expectedDir, os.ModePerm).Times(1).Return(nil)
	expectedPath := filepath.Join(expectedDir, "manifest.zip")

	ret, err := assets.prepareAssetPath(url)

	assert.Nil(t, err)
	assert.Equal(t, expectedPath, ret)
}

func TestPrepareAssetPathErrorOSMkdirAll(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	assets := Assets{
		util:   utilMock,
		system: systemMock,
	}
	const sltDir = "/test/slt/dir"
	utilMock.EXPECT().SltDir().Times(1).Return(sltDir)
	url := "https://artifactory-local.silabs.net/artifactory/studio-generic-development/v5/assets/test_not_live/assets/slt/manifest.zip"
	systemMock.EXPECT().OSMkdirAll(gomock.Any(), os.ModePerm).Times(1).Return(errors.New("OSMkdirAll failure"))
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).Times(1).Return(true)

	ret, err := assets.prepareAssetPath(url)

	assert.Equal(t, "", ret)
	assert.True(t, strings.HasSuffix(err.Error(), "OSMkdirAll failure"), err)
}

func TestSyncAssetByURL(t *testing.T) {
	t.Run("invalid asset url returns parse error", func(t *testing.T) {
		ctrl := initMocks(t)
		defer ctrl.Finish()

		_, err := assets.SyncAssetByURL("I'm worng url", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "error parsing url I'm worng url")
	})

	t.Run("invalid download url returns parse error", func(t *testing.T) {
		ctrl := initMocks(t)
		defer ctrl.Finish()

		_, err := assets.SyncAssetByURL("https://example.com/manifest.asset", "I'm worng url", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "error parsing download url I'm worng url")
	})

	t.Run("http non zip uses asset url for cache path and download override for fetch", func(t *testing.T) {
		unlockCount = 0
		ctrl := initMocks(t)
		defer ctrl.Finish()
		ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerOldTimestamp))
		defer ts.Close()

		prepareHappyPass(ts, timeStampCur, timeStampCur)

		val, err := assets.SyncAssetByURL("mnfst://cache/manifest.asset", ts.URL+"/download.asset", ts.URL+"/download.asset.timestamp")

		require.NoError(t, err)
		assert.True(t, strings.HasSuffix(val, "manifest.asset"), val)
		assert.True(t, strings.Contains(val, "assets"), val)
		assert.True(t, unlockCount > 0, "Unlock must be called")
	})

	t.Run("http zip uses zip sync path", func(t *testing.T) {
		unlockCount = 0
		ctrl := initMocks(t)
		defer ctrl.Finish()
		ts := httptest.NewServer(http.HandlerFunc(httpTestHandlerOldTimestamp))
		defer ts.Close()

		prepareHappyPass(ts, timeStampCur, timeStampCur)

		val, err := assets.SyncAssetByURL("mnfst://cache/manifest.zip", ts.URL+"/download.zip", ts.URL+"/download.zip.timestamp")

		require.NoError(t, err)
		assert.True(t, strings.HasSuffix(val, "manifest"), val)
		assert.True(t, strings.Contains(val, "assets"), val)
		assert.True(t, unlockCount > 0, "Unlock must be called")
	})

	t.Run("file scheme returns local file", func(t *testing.T) {
		ctrl := initMocks(t)
		defer ctrl.Finish()
		tmpDir := slttestlib.TempDir(t)
		localFile := filepath.Join(tmpDir, "manifest.asset")
		require.NoError(t, os.WriteFile(localFile, []byte("test"), 0o600))

		fileURL := "file:///" + filepath.ToSlash(localFile)
		val, err := assets.SyncAssetByURL("mnfst://cache/manifest.asset", fileURL, "")

		require.NoError(t, err)
		assert.True(t, strings.Contains(filepath.Clean(val), filepath.Clean(localFile)), val)
	})

	t.Run("plain local path falls back to useLocalFile", func(t *testing.T) {
		ctrl := initMocks(t)
		defer ctrl.Finish()
		tmpDir := slttestlib.TempDir(t)
		localFile := filepath.Join(tmpDir, "manifest.asset")
		require.NoError(t, os.WriteFile(localFile, []byte("test"), 0o600))

		val, err := assets.SyncAssetByURL(localFile, "", "")

		require.NoError(t, err)
		assert.Equal(t, localFile, val)
	})
}
