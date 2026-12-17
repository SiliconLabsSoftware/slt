/*******************************************************************************
 * @file
 * @brief Tests selection and copying of log files for export.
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

//Package commands unit tests
package commands

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestExportLogs_Success(t *testing.T) {
	// Create temp directory for test
	tempDir := slttestlib.TempDir(t)

	// Use real system API - no mocks
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	result, err := core.ExportLogs(tempDir, false)

	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(result, "slt_logs.zip"), "Expected zip file path")

	// Verify zip file was created
	_, statErr := os.Stat(result)
	assert.Nil(t, statErr, "Zip file should exist")

	// Verify zip contains readme.txt
	zipReader, err := zip.OpenReader(result)
	assert.Nil(t, err)
	defer zipReader.Close()

	hasReadme := false
	for _, file := range zipReader.File {
		if file.Name == "readme.txt" {
			hasReadme = true
			break
		}
	}
	assert.True(t, hasReadme, "Zip should contain readme.txt")
}

func TestExportLogs_CreateDirectory(t *testing.T) {
	// Create temp directory for test
	baseDir := slttestlib.TempDir(t)
	newDir := filepath.Join(baseDir, "new_export_dir")

	// Use real system API - no mocks
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	result, err := core.ExportLogs(newDir, false)

	assert.Nil(t, err)
	assert.True(t, strings.Contains(result, "slt_logs"), "Expected zip file path")

	// Verify the directory was actually created
	_, statErr := os.Stat(newDir)
	assert.Nil(t, statErr, "Directory should have been created")

	// Verify zip file exists
	_, zipStatErr := os.Stat(result)
	assert.Nil(t, zipStatErr, "Zip file should exist")
}

func TestExportLogs_CreateDirectoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	newDir := "/invalid/path/that/cannot/be/created"

	// Setup mock expectations
	systemMock.EXPECT().OSIsNotExist(newDir).Return(true)
	systemMock.EXPECT().OSMkdirAll(newDir, os.ModePerm).Return(os.ErrPermission)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	_, err := core.ExportLogs(newDir, false)

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to create directory")
}

func TestExportLogs_WithOverwrite(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	// Create temp directory and existing zip file
	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)
	existingZip := filepath.Join(tempDir, "slt_logs.zip")
	os.WriteFile(existingZip, []byte("dummy"), 0644)

	// Setup mock expectations
	systemMock.EXPECT().OSIsNotExist(tempDir).Return(false)
	systemMock.EXPECT().OSIsNotExist(existingZip).Return(false)
	systemMock.EXPECT().OSRemove(existingZip).Return(nil)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(true)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	result, err := core.ExportLogs(tempDir, true)

	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(result, "slt_logs.zip"), "Expected zip file path")
}

func TestCopyLogFiles_WithDirectory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	// Create source directory with log files
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)
	logFile1 := filepath.Join(sourceDir, "test1.log")
	logFile2 := filepath.Join(sourceDir, "test2.log")
	os.WriteFile(logFile1, []byte("log content 1"), 0644)
	os.WriteFile(logFile2, []byte("log content 2"), 0644)

	// Create destination directory
	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)
	// Setup mock expectations
	systemMock.EXPECT().OSIsNotExist(sourceDir).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	err := core.copyLogFiles([]logExportSource{{name: "logs", path: sourceDir}}, destDir)

	assert.Nil(t, err)

	// Verify files were copied under the named subfolder
	_, err1 := os.Stat(filepath.Join(destDir, "logs", "test1.log"))
	_, err2 := os.Stat(filepath.Join(destDir, "logs", "test2.log"))
	assert.Nil(t, err1, "test1.log should be copied")
	assert.Nil(t, err2, "test2.log should be copied")
}

func TestCopyLogFiles_WithSingleFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	// Create source file
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)
	sourceFile := filepath.Join(sourceDir, "single.log")
	os.WriteFile(sourceFile, []byte("single log content"), 0644)

	// Create destination directory
	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	// Setup mock expectations
	systemMock.EXPECT().OSIsNotExist(sourceFile).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	err := core.copyLogFiles([]logExportSource{{name: "single", path: sourceFile}}, destDir)

	assert.Nil(t, err)

	// Verify file was copied under the named subfolder
	_, statErr := os.Stat(filepath.Join(destDir, "single", "single.log"))
	assert.Nil(t, statErr, "single.log should be copied")
}

func TestCopyLogFiles_FileNotExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	// Setup mock expectations - file doesn't exist
	systemMock.EXPECT().OSIsNotExist("/non/existent/path").Return(true)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	err := core.copyLogFiles([]logExportSource{{name: "missing", path: "/non/existent/path"}}, destDir)

	// Should not return error, just skip the file
	assert.Nil(t, err)
}

func TestCopyLogFiles_GlobalLogDir(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	logsRoot := slttestlib.TempDir(t)
	defer os.RemoveAll(logsRoot)
	sltNested := filepath.Join(logsRoot, "slt", "nested")
	os.MkdirAll(sltNested, 0755)
	os.WriteFile(filepath.Join(sltNested, "a.log"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(logsRoot, "top.log"), []byte("top"), 0644)

	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	systemMock.EXPECT().OSIsNotExist(logsRoot).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	err := core.copyLogFiles([]logExportSource{{name: "global_logs", path: logsRoot, isGlobalLogDir: true}}, destDir)

	assert.Nil(t, err)
	_, errA := os.Stat(filepath.Join(destDir, "slt", "nested", "a.log"))
	_, errTop := os.Stat(filepath.Join(destDir, "top.log"))
	assert.Nil(t, errA, "nested path under global logs should be preserved")
	assert.Nil(t, errTop, "top-level file under global logs should be copied")
}

func TestRelPathDepth(t *testing.T) {
	assert.Equal(t, 0, relPathDepth("."))
	assert.Equal(t, 0, relPathDepth(""))
	assert.Equal(t, 1, relPathDepth("a"))
	assert.Equal(t, 3, relPathDepth(filepath.Join("a", "b", "c")))
}

func TestCopyEntireLogDirectory_MaxPathDepth(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	logsRoot := slttestlib.TempDir(t)
	defer os.RemoveAll(logsRoot)

	// Exactly maxEntireLogDirectoryDepth path segments under root: d0/.../d8 + atLimit.log
	atLimitRelPath := ""
	for i := range maxEntireLogDirectoryDepth - 1 {
		atLimitRelPath = filepath.Join(atLimitRelPath, fmt.Sprintf("d%d", i))
	}
	// Make the directories
	assert.Nil(t, os.MkdirAll(filepath.Join(logsRoot, atLimitRelPath), 0755))
	// Now create the file
	atLimitRelPath = filepath.Join(atLimitRelPath, "atLimit.log")
	atLimit := filepath.Join(logsRoot, atLimitRelPath)
	assert.Nil(t, os.WriteFile(atLimit, []byte("ok"), 0644))

	// maxEntireLogDirectoryDepth + 1 segments: e0/.../e9 + tooDeep.log — must not be copied
	tooDeepRelPath := ""
	for i := range maxEntireLogDirectoryDepth {
		tooDeepRelPath = filepath.Join(tooDeepRelPath, fmt.Sprintf("e%d", i))
	}
	// Make the directories
	assert.Nil(t, os.MkdirAll(filepath.Join(logsRoot, tooDeepRelPath), 0755))
	// Now create the file
	tooDeepRelPath = filepath.Join(tooDeepRelPath, "tooDeep.log")
	tooDeep := filepath.Join(logsRoot, tooDeepRelPath)
	assert.Nil(t, os.WriteFile(tooDeep, []byte("no"), 0644))

	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)
	systemMock.EXPECT().OSIsNotExist(logsRoot).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyEntireLogDirectory(logExportSource{path: logsRoot, isGlobalLogDir: true}, destDir)

	assert.Empty(t, msg)
	_, err10 := os.Stat(filepath.Join(destDir, atLimitRelPath))
	assert.Nil(t, err10, "file at depth maxEntireLogDirectoryDepth should be copied")
	_, err11 := os.Stat(filepath.Join(destDir, tooDeepRelPath))
	assert.True(t, os.IsNotExist(err11), "file at depth maxEntireLogDirectoryDepth + 1 must be skipped")
}

func TestCopyFile_Success(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	// Create source file
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)
	sourceFile := filepath.Join(sourceDir, "source.txt")
	content := "test content for copy"
	os.WriteFile(sourceFile, []byte(content), 0644)

	// Create destination directory
	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	destPath := filepath.Join(destDir, "source.txt")
	err := core.copyFile(sourceFile, destPath)

	assert.Nil(t, err)

	// Verify content
	destContent, _ := os.ReadFile(destPath)
	assert.Equal(t, content, string(destContent))
}

func TestCopyFile_SourceNotExists(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	err := core.copyFile("/non/existent/source.txt", destDir)

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to open source file")
}

func TestCopyFile_DestinationError(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	// Create source file
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)
	sourceFile := filepath.Join(sourceDir, "source.txt")
	os.WriteFile(sourceFile, []byte("content"), 0644)

	// We're hitting the mkdirAll error path so lets make a file at the destination path
	os.WriteFile(filepath.Join(sourceDir, "out"), []byte("content"), 0644)
	err := core.copyFile(sourceFile, filepath.Join(sourceDir, "out", "out.txt"))

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to create destination")
}

func TestGetAvailableZipPath_FirstAvailable(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)
	expectedPath := filepath.Join(tempDir, "slt_logs.zip")

	// First zip doesn't exist
	systemMock.EXPECT().OSIsNotExist(expectedPath).Return(true)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	result := core.getAvailableZipPath(tempDir)

	assert.Equal(t, expectedPath, result)
}

func TestGetAvailableZipPath_NumberedVersion(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	// First zip exists, second doesn't
	systemMock.EXPECT().OSIsNotExist(filepath.Join(tempDir, "slt_logs.zip")).Return(false)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(tempDir, "slt_logs_01.zip")).Return(true)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	result := core.getAvailableZipPath(tempDir)

	assert.Equal(t, filepath.Join(tempDir, "slt_logs_01.zip"), result)
}

func TestGetAvailableZipPath_MultipleExist(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	// Multiple zips exist
	systemMock.EXPECT().OSIsNotExist(filepath.Join(tempDir, "slt_logs.zip")).Return(false)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(tempDir, "slt_logs_01.zip")).Return(false)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(tempDir, "slt_logs_02.zip")).Return(false)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(tempDir, "slt_logs_03.zip")).Return(true)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	result := core.getAvailableZipPath(tempDir)

	assert.Equal(t, filepath.Join(tempDir, "slt_logs_03.zip"), result)
}

func TestCreateZipFromDir_Success(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	// Create source directory with files
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)

	os.WriteFile(filepath.Join(sourceDir, "file1.txt"), []byte("content1"), 0644)
	os.WriteFile(filepath.Join(sourceDir, "file2.txt"), []byte("content2"), 0644)

	// Create destination zip path
	destDir := slttestlib.TempDir(t)
	zipPath := filepath.Join(destDir, "test.zip")

	err := core.createZipFromDir(sourceDir, zipPath)

	assert.Nil(t, err)

	// Verify zip contents
	zipReader, err := zip.OpenReader(zipPath)
	assert.Nil(t, err)
	defer zipReader.Close()

	fileNames := make([]string, 0)
	for _, file := range zipReader.File {
		fileNames = append(fileNames, file.Name)
	}

	assert.Contains(t, fileNames, "file1.txt")
	assert.Contains(t, fileNames, "file2.txt")
}

func TestCreateZipFromDir_EmptyDirectory(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	// Create empty source directory
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)

	// Create destination zip path
	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	zipPath := filepath.Join(destDir, "empty.zip")

	err := core.createZipFromDir(sourceDir, zipPath)

	assert.Nil(t, err)

	// Verify zip was created (even if empty)
	_, statErr := os.Stat(zipPath)
	assert.Nil(t, statErr)
}

func TestCreateZipFromDir_InvalidSourceDir(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	zipPath := filepath.Join(destDir, "test.zip")

	err := core.createZipFromDir("/non/existent/dir", zipPath)

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to read source directory")
}

func TestCreateZipFromDir_InvalidZipPath(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)

	os.WriteFile(filepath.Join(sourceDir, "file.txt"), []byte("content"), 0644)

	err := core.createZipFromDir(sourceDir, "/non/existent/path/test.zip")

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to create zip file")
}

func TestCreateZipFromDir_IncludesNestedFiles(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	// Create source directory with files and subdirectory (log export layout uses per-source folders)
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)

	os.WriteFile(filepath.Join(sourceDir, "file.txt"), []byte("content"), 0644)
	os.MkdirAll(filepath.Join(sourceDir, "subdir"), 0755)
	os.WriteFile(filepath.Join(sourceDir, "subdir", "nested.txt"), []byte("nested"), 0644)

	destDir := slttestlib.TempDir(t)
	zipPath := filepath.Join(destDir, "test.zip")

	err := core.createZipFromDir(sourceDir, zipPath)

	assert.Nil(t, err)

	zipReader, err := zip.OpenReader(zipPath)
	assert.Nil(t, err)
	defer zipReader.Close()

	assert.Equal(t, 2, len(zipReader.File))
	names := make([]string, len(zipReader.File))
	for i, f := range zipReader.File {
		names[i] = f.Name
	}
	assert.Contains(t, names, "file.txt")
	assert.Contains(t, names, "subdir/nested.txt")
}

func TestAddFileToZip_Success(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	// Create source file
	sourceDir := slttestlib.TempDir(t)
	defer os.RemoveAll(sourceDir)

	sourceFile := filepath.Join(sourceDir, "testfile.txt")
	content := "test content for zip"
	os.WriteFile(sourceFile, []byte(content), 0644)

	// Create zip file
	destDir := slttestlib.TempDir(t)
	zipPath := filepath.Join(destDir, "test.zip")
	zipFile, _ := os.Create(zipPath)
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)

	err := core.addFileToZip(zipWriter, sourceFile, "testfile.txt")
	zipWriter.Close()

	assert.Nil(t, err)

	// Verify content in zip
	zipReader, _ := zip.OpenReader(zipPath)
	defer zipReader.Close()

	assert.Equal(t, 1, len(zipReader.File))
	assert.Equal(t, "testfile.txt", zipReader.File[0].Name)
}

func TestAddFileToZip_FileNotExists(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	destDir := slttestlib.TempDir(t)
	defer os.RemoveAll(destDir)

	zipPath := filepath.Join(destDir, "test.zip")
	zipFile, _ := os.Create(zipPath)
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	err := core.addFileToZip(zipWriter, "/non/existent/file.txt", "file.txt")

	assert.NotNil(t, err)
}

func TestExportLogs_MkdirTempError(t *testing.T) {
	// Save original function and restore after test
	originalMkdirTempFunc := mkdirTempFunc
	defer func() { mkdirTempFunc = originalMkdirTempFunc }()

	// Mock mkdirTempFunc to return error
	mkdirTempFunc = func(dir, pattern string) (string, error) {
		return "", fmt.Errorf("failed to create temp directory")
	}

	tempDir := slttestlib.TempDir(t)
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	_, err := core.ExportLogs(tempDir, false)

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to create temporary directory")
}

func TestExportLogs_UserHomeDirError(t *testing.T) {
	// Save original function and restore after test
	originalUserHomeDirFunc := userHomeDirFunc
	defer func() { userHomeDirFunc = originalUserHomeDirFunc }()

	// Mock userHomeDirFunc to return error
	userHomeDirFunc = func() (string, error) {
		return "", fmt.Errorf("cannot determine home directory")
	}

	tempDir := slttestlib.TempDir(t)
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	_, err := core.ExportLogs(tempDir, false)

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to get user home directory")
}

func TestExportLogs_WriteFileError(t *testing.T) {
	originalWriteFileFunc := writeFileFunc
	defer func() { writeFileFunc = originalWriteFileFunc }()

	// Fail only readme.txt; other writes (e.g. slt_logs_error.txt) still succeed.
	writeFileFunc = func(name string, data []byte, perm os.FileMode) error {
		if strings.Contains(name, "readme.txt") {
			return fmt.Errorf("cannot write file")
		}
		return originalWriteFileFunc(name, data, perm)
	}

	tempDir := slttestlib.TempDir(t)
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	result, err := core.ExportLogs(tempDir, false)

	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(result, ".zip"))
	errBody, rerr := os.ReadFile(filepath.Join(tempDir, "slt_logs_error.txt"))
	assert.Nil(t, rerr)
	assert.Contains(t, string(errBody), "failed to create readme.txt")
}

func TestCopyFile_IoCopyError(t *testing.T) {
	// Save original function and restore after test
	originalIoCopyFunc := ioCopyFunc
	defer func() { ioCopyFunc = originalIoCopyFunc }()

	// Mock ioCopyFunc to return error
	ioCopyFunc = func(dst io.Writer, src io.Reader) (int64, error) {
		return 0, fmt.Errorf("io copy failed")
	}

	// Create source file
	sourceDir := slttestlib.TempDir(t)
	sourceFile := filepath.Join(sourceDir, "source.txt")
	os.WriteFile(sourceFile, []byte("test content"), 0644)

	// Create destination directory
	destDir := slttestlib.TempDir(t)

	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	err := core.copyFile(sourceFile, filepath.Join(destDir, "out.txt"))

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to copy file contents")
}

func TestAddFileToZip_ZipFileInfoHeaderError(t *testing.T) {
	// Save original function and restore after test
	originalZipFileInfoHeaderFunc := zipFileInfoHeaderFunc
	defer func() { zipFileInfoHeaderFunc = originalZipFileInfoHeaderFunc }()

	// Mock zipFileInfoHeaderFunc to return error
	zipFileInfoHeaderFunc = func(fi os.FileInfo) (*zip.FileHeader, error) {
		return nil, fmt.Errorf("failed to create file info header")
	}

	// Create source file
	sourceDir := slttestlib.TempDir(t)
	sourceFile := filepath.Join(sourceDir, "testfile.txt")
	os.WriteFile(sourceFile, []byte("test content"), 0644)

	// Create zip file
	destDir := slttestlib.TempDir(t)
	zipPath := filepath.Join(destDir, "test.zip")
	zipFile, _ := os.Create(zipPath)
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	err := core.addFileToZip(zipWriter, sourceFile, "testfile.txt")

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to create file info header")
}

func TestAddFileToZip_IoCopyError(t *testing.T) {
	// Save original function and restore after test
	originalIoCopyFunc := ioCopyFunc
	defer func() { ioCopyFunc = originalIoCopyFunc }()

	// Mock ioCopyFunc to return error
	ioCopyFunc = func(dst io.Writer, src io.Reader) (int64, error) {
		return 0, fmt.Errorf("io copy to zip failed")
	}

	// Create source file
	sourceDir := slttestlib.TempDir(t)
	sourceFile := filepath.Join(sourceDir, "testfile.txt")
	os.WriteFile(sourceFile, []byte("test content"), 0644)

	// Create zip file
	destDir := slttestlib.TempDir(t)
	zipPath := filepath.Join(destDir, "test.zip")
	zipFile, _ := os.Create(zipPath)
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	err := core.addFileToZip(zipWriter, sourceFile, "testfile.txt")

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to copy file contents to zip")
}

// TestExportLogs_CopyLogFilesError ensures copy failures are returned and recorded in slt_logs_error.txt while the zip is still produced.
func TestExportLogs_CopyLogFilesError(t *testing.T) {
	// Save original functions and restore after test
	originalUserHomeDirFunc := userHomeDirFunc
	originalIoCopyFunc := ioCopyFunc
	defer func() {
		userHomeDirFunc = originalUserHomeDirFunc
		ioCopyFunc = originalIoCopyFunc
	}()

	// Create a fake home directory with log files
	fakeHomeDir := slttestlib.TempDir(t)
	sltLogsDir := filepath.Join(fakeHomeDir, ".silabs", "logs", "slt")
	os.MkdirAll(sltLogsDir, 0755)

	// Create a log file that will be found and attempted to copy
	logFile := filepath.Join(sltLogsDir, "test.log")
	os.WriteFile(logFile, []byte("log content"), 0644)

	// Mock userHomeDirFunc to return our fake home directory
	userHomeDirFunc = func() (string, error) {
		return fakeHomeDir, nil
	}

	// Fail only the first io.Copy (log file); later copies (zip) must succeed.
	var copyCalls int
	ioCopyFunc = func(dst io.Writer, src io.Reader) (int64, error) {
		copyCalls++
		if copyCalls == 1 {
			return 0, fmt.Errorf("simulated io copy failure")
		}
		return io.Copy(dst, src)
	}

	outputDir := slttestlib.TempDir(t)

	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())

	zipPath, err := core.ExportLogs(outputDir, false)

	assert.NotEmpty(t, zipPath, "Zip should still be written when copy errors are non-fatal")
	assert.NotNil(t, err, "copyLogFilesErr should be returned from ExportLogs")
	assert.Contains(t, err.Error(), "simulated io copy failure")
	errBody, rerr := os.ReadFile(filepath.Join(outputDir, "slt_logs_error.txt"))
	assert.Nil(t, rerr)
	assert.Contains(t, string(errBody), "simulated io copy failure")
}

func TestListRelativeFilePaths_Error(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	_, err := core.listRelativeFilePaths(filepath.Join(slttestlib.TempDir(t), "nonexistent_sub"), "readme.txt")
	assert.NotNil(t, err)
}

func TestListRelativeFilePaths_SkipsReadme(t *testing.T) {
	core := NewCoreExt(assets.NewAssetsAPI(), util.NewSystemAPI(), enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	root := slttestlib.TempDir(t)
	os.WriteFile(filepath.Join(root, "readme.txt"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(root, "keep.log"), []byte("y"), 0644)
	out, err := core.listRelativeFilePaths(root, "readme.txt")
	assert.Nil(t, err)
	assert.Equal(t, []string{"keep.log"}, out)
}

func TestCopyEntireLogDirectory_NotADirectory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	f := filepath.Join(slttestlib.TempDir(t), "file_not_dir")
	os.WriteFile(f, []byte("x"), 0644)
	destDir := slttestlib.TempDir(t)
	systemMock.EXPECT().OSIsNotExist(f).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyEntireLogDirectory(logExportSource{path: f, isGlobalLogDir: true}, destDir)

	assert.Contains(t, msg, "not a directory")
}

func TestCopyEntireLogDirectory_StatError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	original := osStatFunc
	defer func() { osStatFunc = original }()
	osStatFunc = func(string) (os.FileInfo, error) {
		return nil, fmt.Errorf("stat boom")
	}

	root := slttestlib.TempDir(t)
	destDir := slttestlib.TempDir(t)
	systemMock.EXPECT().OSIsNotExist(root).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyEntireLogDirectory(logExportSource{path: root, isGlobalLogDir: true}, destDir)

	assert.Contains(t, msg, "failed to stat")
}

func TestCopyEntireLogDirectory_CopyErrorRecorded(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	original := ioCopyFunc
	defer func() { ioCopyFunc = original }()
	ioCopyFunc = func(io.Writer, io.Reader) (int64, error) {
		return 0, fmt.Errorf("copy failed")
	}

	root := slttestlib.TempDir(t)
	os.WriteFile(filepath.Join(root, "one.log"), []byte("z"), 0644)
	destDir := slttestlib.TempDir(t)
	systemMock.EXPECT().OSIsNotExist(root).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyEntireLogDirectory(logExportSource{path: root, isGlobalLogDir: true}, destDir)

	assert.Contains(t, msg, "failed to copy")
}

func TestCopyRestrictedLogFiles_MkdirAllError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	srcDir := slttestlib.TempDir(t)
	os.WriteFile(filepath.Join(srcDir, "a.log"), []byte("1"), 0644)
	// tempDir is a file so MkdirAll(tempDir/name) cannot create a directory under it.
	destRoot := filepath.Join(slttestlib.TempDir(t), "not_a_directory")
	os.WriteFile(destRoot, []byte("x"), 0644)

	systemMock.EXPECT().OSIsNotExist(srcDir).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyRestrictedLogFiles(logExportSource{name: "na", path: srcDir}, destRoot)

	assert.Contains(t, msg, "failed to create export subdir")
}

func TestCopyRestrictedLogFiles_StatError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	original := osStatFunc
	defer func() { osStatFunc = original }()
	osStatFunc = func(string) (os.FileInfo, error) {
		return nil, fmt.Errorf("stat err")
	}

	p := filepath.Join(slttestlib.TempDir(t), "exists")
	os.WriteFile(p, []byte("x"), 0644)
	destDir := slttestlib.TempDir(t)
	systemMock.EXPECT().OSIsNotExist(p).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyRestrictedLogFiles(logExportSource{name: "na", path: p}, destDir)

	assert.Contains(t, msg, "failed to get file info")
}

func TestCopyRestrictedLogFiles_GlobError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	original := filepathGlobFunc
	defer func() { filepathGlobFunc = original }()
	filepathGlobFunc = func(string) ([]string, error) {
		return nil, fmt.Errorf("glob err")
	}

	srcDir := slttestlib.TempDir(t)
	os.WriteFile(filepath.Join(srcDir, "a.log"), []byte("1"), 0644)
	destDir := slttestlib.TempDir(t)
	systemMock.EXPECT().OSIsNotExist(srcDir).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyRestrictedLogFiles(logExportSource{name: "na", path: srcDir}, destDir)

	assert.Contains(t, msg, "failed to glob log files")
}

func TestCopyRestrictedLogFiles_CopyError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	original := ioCopyFunc
	defer func() { ioCopyFunc = original }()
	ioCopyFunc = func(io.Writer, io.Reader) (int64, error) {
		return 0, fmt.Errorf("copy denied")
	}

	srcDir := slttestlib.TempDir(t)
	os.WriteFile(filepath.Join(srcDir, "a.log"), []byte("1"), 0644)
	destDir := slttestlib.TempDir(t)
	systemMock.EXPECT().OSIsNotExist(srcDir).Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	msg := core.copyRestrictedLogFiles(logExportSource{name: "na", path: srcDir}, destDir)

	assert.Contains(t, msg, "failed to copy")
}

func TestGetAvailableZipPath_TimestampFallback(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	tempDir := slttestlib.TempDir(t)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().Return(false)

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	result := core.getAvailableZipPath(tempDir)

	assert.Regexp(t, regexp.MustCompile(`slt_logs_\d{8}_\d{6}\.zip$`), filepath.Base(result))
}

func TestExportLogs_OverwriteRemoveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	systemMock := mockUtil.NewMockSystemAPI(ctrl)

	outDir := slttestlib.TempDir(t)
	existingZip := filepath.Join(outDir, "slt_logs.zip")
	os.WriteFile(existingZip, []byte("old"), 0644)

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).AnyTimes().DoAndReturn(func(p string) bool {
		switch p {
		case outDir, existingZip:
			return false
		default:
			return true
		}
	})
	systemMock.EXPECT().OSRemove(existingZip).Return(fmt.Errorf("cannot remove"))

	core := NewCoreExt(assets.NewAssetsAPI(), systemMock, enginesmanager.NewEngineManagerAPI(), util.NewUtilAPI(), apack.NewApackAPI())
	_, err := core.ExportLogs(outDir, true)

	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "failed to remove existing zip file")
}
