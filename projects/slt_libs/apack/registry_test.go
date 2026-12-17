/*******************************************************************************
 * @file
 * @brief Tests scanning of installed packages and caching of the apack registry.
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

// Created by GitHub Copilot

package apack

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slt/slt_core/metadata"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

// mockDirEntry implements fs.DirEntry for testing
type mockDirEntry struct {
	name  string
	isDir bool
}

func (m mockDirEntry) Name() string               { return m.name }
func (m mockDirEntry) IsDir() bool                { return m.isDir }
func (m mockDirEntry) Type() fs.FileMode          { return 0 }
func (m mockDirEntry) Info() (fs.FileInfo, error) { return nil, nil }

func TestCreateApackRegistry(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Cleanup before test
	os.Remove(registryFile)
	defer os.Remove(registryFile) // Cleanup after test

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	// Create Apack instance with mocked util and wing
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: util.NewSystemAPI(),
	}

	// Prepare test data - simulating toolsPkgsMap
	toolsPkgsMap := metadata.ToolsPackagesMap{
		"test_apack": []metadata.ToolsPackage{
			{
				Id:      "test_apack",
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
		// Add SltСliId - should be skipped (line 27)
		metadata.SltСliId: []metadata.ToolsPackage{
			{
				Id:      metadata.SltСliId,
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
		// Add ConanEngineId - should be skipped (line 27)
		metadata.ConanEngineId: []metadata.ToolsPackage{
			{
				Id:      metadata.ConanEngineId,
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
	}

	// Execute
	registry, err := apackAPI.CreateApackRegistry(toolsPkgsMap)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, registry)
	assert.NotEmpty(t, *registry)

	// Verify registry file was created
	_, statErr := os.Stat(registryFile)
	assert.NoError(t, statErr, "Registry file should exist")

	// Verify registry contains test_apack
	apacks, found := (*registry)["test_apack"]
	assert.True(t, found, "Registry should contain test_apack")
	assert.NotEmpty(t, apacks, "test_apack should have at least one apack")

	// Verify apack structure
	if len(apacks) > 0 {
		apack := apacks[0]
		assert.Equal(t, "test_apack", apack.PackageId)
		assert.Equal(t, "1.0.0", apack.PackageVersion)
		assert.NotEmpty(t, apack.Function, "Apack should have functions")
	}

	// Verify that SltСliId and ConanEngineId are NOT in the registry (line 27 - continue)
	_, foundSltCli := (*registry)[metadata.SltСliId]
	assert.False(t, foundSltCli, "Registry should NOT contain slt-cli (should be skipped)")

	_, foundConan := (*registry)[metadata.ConanEngineId]
	assert.False(t, foundConan, "Registry should NOT contain conan (should be skipped)")
}

func TestLoadApackRegistry(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Cleanup before test
	os.Remove(registryFile)
	defer os.Remove(registryFile) // Cleanup after test

	// Create mocks for first instance
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	// Create Apack instance with mocked util and wing
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: util.NewSystemAPI(),
	}

	// Prepare test data
	toolsPkgsMap := metadata.ToolsPackagesMap{
		"test_apack": []metadata.ToolsPackage{
			{
				Id:      "test_apack",
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
	}

	// First create the registry
	createdRegistry, createErr := apackAPI.CreateApackRegistry(toolsPkgsMap)
	assert.NoError(t, createErr)
	assert.NotNil(t, createdRegistry)

	// Create a new Apack instance with new mock to simulate fresh load
	utilMock2 := mock_util.NewMockUtilAPI(ctrl)
	utilMock2.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock2.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock2.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	apackAPI2 := &Apack{
		util:   utilMock2,
		system: util.NewSystemAPI(),
	}

	// Execute - Load the registry
	loadedRegistry, loadErr := apackAPI2.LoadApackRegistry()

	// Assert
	assert.NoError(t, loadErr)
	assert.NotNil(t, loadedRegistry)
	assert.NotEmpty(t, *loadedRegistry)

	// Verify loaded registry matches created registry
	assert.Equal(t, len(*createdRegistry), len(*loadedRegistry), "Registry size should match")

	// Verify test_apack exists in loaded registry
	loadedApacks, found := (*loadedRegistry)["test_apack"]
	assert.True(t, found, "Loaded registry should contain test_apack")
	assert.NotEmpty(t, loadedApacks, "test_apack should have at least one apack")

	// Verify loaded apack structure matches
	if len(loadedApacks) > 0 {
		apack := loadedApacks[0]
		assert.Equal(t, "test_apack", apack.PackageId)
		assert.Equal(t, "1.0.0", apack.PackageVersion)
		assert.NotEmpty(t, apack.Function, "Loaded apack should have functions")
	}

	// Test caching - second load should return cached registry
	loadedRegistry2, loadErr2 := apackAPI2.LoadApackRegistry()
	assert.NoError(t, loadErr2)
	assert.Equal(t, loadedRegistry, loadedRegistry2, "Second load should return cached registry")
}

func TestLoadApackRegistryReloadsCacheAfterActiveInstallationChange(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	installDirA := filepath.Join(slttestlib.TempDir(t), "a", "slt")
	installDirB := filepath.Join(slttestlib.TempDir(t), "b", "slt")
	assert.NoError(t, os.MkdirAll(installDirA, 0o755))
	assert.NoError(t, os.MkdirAll(installDirB, 0o755))

	apackFileB := filepath.Join(installDirB, "package.apack.json")
	assert.NoError(t, os.WriteFile(apackFileB, []byte("{}"), 0o644))
	registryB := metadata.ApackRegistry{
		"package-b": {{Id: "package-b", ApackFileName: apackFileB}},
	}
	registryData, err := json.Marshal(registryB)
	assert.NoError(t, err)
	assert.NoError(t, os.WriteFile(filepath.Join(installDirB, "apack_registry.json"), registryData, 0o644))

	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Times(1).Return(installDirB)
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil)
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	registryA := metadata.ApackRegistry{
		"package-a": {{Id: "package-a", ApackFileName: filepath.Join(installDirA, "package.apack.json")}},
	}
	apackAPI := &Apack{
		util:             utilMock,
		system:           util.NewSystemAPI(),
		apackRegistry:    &registryA,
		apackRegistryDir: installDirA,
	}

	loadedRegistry, err := apackAPI.LoadApackRegistry()
	assert.NoError(t, err)
	assert.Equal(t, registryB, *loadedRegistry)
	assert.Equal(t, installDirB, apackAPI.apackRegistryDir)
}

// Created by GitHub Copilot
func TestCreateApackRegistry_ExistingPackageVersion(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Cleanup before test
	os.Remove(registryFile)
	defer os.Remove(registryFile) // Cleanup after test

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	// Create Apack instance with mocked util and wing
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: util.NewSystemAPI(),
	}

	// Prepare test data with two versions of the same package
	// This will trigger the "existing package ID" code path in lines 32-43
	toolsPkgsMap := metadata.ToolsPackagesMap{
		"test_apack": []metadata.ToolsPackage{
			{
				Id:      "test_apack",
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
			{
				Id:      "test_apack",
				Version: "2.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
	}

	// Execute
	registry, err := apackAPI.CreateApackRegistry(toolsPkgsMap)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, registry)
	assert.NotEmpty(t, *registry)

	// Verify registry file was created
	_, statErr := os.Stat(registryFile)
	assert.NoError(t, statErr, "Registry file should exist")

	// Verify registry contains test_apack
	apacks, found := (*registry)["test_apack"]
	assert.True(t, found, "Registry should contain test_apack")
	assert.NotEmpty(t, apacks, "test_apack should have entries")

	// Verify both versions exist
	// scanForApacks may return multiple function entries per version
	versions := make(map[string]bool)
	for _, apack := range apacks {
		assert.Equal(t, "test_apack", apack.PackageId)
		versions[apack.PackageVersion] = true
		assert.NotEmpty(t, apack.Function, "Apack should have functions")
	}

	assert.True(t, versions["1.0.0"], "Registry should contain version 1.0.0")
	assert.True(t, versions["2.0.0"], "Registry should contain version 2.0.0")
	assert.Equal(t, 2, len(versions), "Registry should contain exactly 2 distinct versions")
}

// Created by GitHub Copilot
func TestScanForApacks_FilePath(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")
	apackFile := filepath.Join(enginesDir, "test_apack.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	// Create Apack instance with mocked util and wing
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: util.NewSystemAPI(),
	}

	// Execute - Call scanForApacks with a file path (not directory)
	// This triggers lines 100-104 in registry.go where loadApack is called directly
	apacks, err := apackAPI.scanForApacks("test_apack", "1.0.0", apackFile)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, apacks)
	assert.Equal(t, 1, len(apacks), "Should return exactly one apack for a single file")

	// Verify apack structure
	if len(apacks) > 0 {
		apack := apacks[0]
		assert.Equal(t, "test_apack", apack.PackageId)
		assert.Equal(t, "1.0.0", apack.PackageVersion)
		assert.NotEmpty(t, apack.Function, "Apack should have functions")

		// Verify specific functions from test_apack.json
		_, hasListFunc := apack.Function["list"]
		assert.True(t, hasListFunc, "Apack should have 'list' function")

		_, hasInstallFunc := apack.Function["install"]
		assert.True(t, hasInstallFunc, "Apack should have 'install' function")
	}
}

// Created by GitHub Copilot
func TestDoScanApacksRecursively_SearchType(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testDir := slttestlib.TempDir(t)

	// Create test directory structure
	os.MkdirAll(testDir, 0755)

	subDir1 := filepath.Join(testDir, "subdir1")
	os.MkdirAll(subDir1, 0755)

	// Create apack-link.json with "search" type
	apackLink := map[string]interface{}{
		"version": "2",
		"id":      "test",
		"label":   "test",
		"link": []interface{}{
			"test_apack.json",
			map[string]string{"type": "search"},
		},
	}
	apackLinkData, _ := json.MarshalIndent(apackLink, "", "  ")
	apackLinkFile := filepath.Join(testDir, "apack-link.json")
	os.WriteFile(apackLinkFile, apackLinkData, 0644)

	// Create test_apack.json in main directory
	apackContent := map[string]interface{}{
		"id":           "test_apack",
		"label":        "Test",
		"featureLevel": 1,
		"function": map[string]interface{}{
			"test": map[string]string{"cmd": "test"},
		},
	}
	apackData, _ := json.MarshalIndent(apackContent, "", "  ")
	os.WriteFile(filepath.Join(testDir, "test_apack.json"), apackData, 0644)
	os.WriteFile(filepath.Join(subDir1, "apack.json"), apackData, 0644)

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: util.NewSystemAPI(),
	}

	// Save original osReadDirFunc and restore after test
	originalReadDir := osReadDirFunc
	defer func() { osReadDirFunc = originalReadDir }()

	// Override osReadDirFunc to return mock directory entries
	osReadDirFunc = func(name string) ([]fs.DirEntry, error) {
		if name == testDir {
			return []fs.DirEntry{
				mockDirEntry{name: "subdir1", isDir: true},
				mockDirEntry{name: "test_apack.json", isDir: false},
			}, nil
		}
		return originalReadDir(name)
	}

	// Execute - Call doScanApacksRecursively which triggers lines 129-140
	apacks, err := apackAPI.doScanApacksRecursively("test_apack", "1.0.0", testDir)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, apacks)
	// Should find apacks from:
	// 1. test_apack.json (from apack-link.json link)
	// 2. subdir1/apack.json (from recursive search)
	assert.GreaterOrEqual(t, len(apacks), 2, "Should find apacks from main dir and subdirectory")

	// Verify at least one apack has the correct structure
	foundMainApack := false
	for _, apack := range apacks {
		if apack.PackageId == "test_apack" && apack.PackageVersion == "1.0.0" {
			foundMainApack = true
			break
		}
	}
	assert.True(t, foundMainApack, "Should find apack with correct id and version")
}

// Created by GitHub Copilot
func TestDoScanApacksRecursively_LoadApackError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testDir := slttestlib.TempDir(t)

	// Create test directory structure
	os.MkdirAll(testDir, 0755)

	// Create apack.json in directory (this will trigger the loadApack call on line 151)
	apackContent := map[string]interface{}{
		"id":           "test_apack",
		"label":        "Test",
		"featureLevel": 1,
		"function": map[string]interface{}{
			"test": map[string]string{"cmd": "test"},
		},
	}
	apackData, _ := json.MarshalIndent(apackContent, "", "  ")
	os.WriteFile(filepath.Join(testDir, "apack.json"), apackData, 0644)

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	systemMock := mock_util.NewMockSystemAPI(ctrl)

	// Mock OSIsNotExist to return true for macOS-specific paths (Contents/Resources)
	// This prevents the infinite recursion on macOS
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
		// Return true (does not exist) for Contents/Resources path to avoid macOS recursion
		if strings.Contains(path, "Contents") || strings.Contains(path, "Resources") {
			return true
		}
		// Return false (exists) for apack.json to trigger loadApack call
		if strings.HasSuffix(path, "apack.json") {
			return false
		}
		// For apack-link.json, return true (doesn't exist)
		return true
	}).AnyTimes()

	systemMock.EXPECT().OSReadFile(gomock.Any()).Return(nil, os.ErrNotExist).AnyTimes() // For scanApackLink

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: systemMock,
	}

	// Save original loadapackFunc and restore after test
	originalLoadApackFunc := loadapackFunc
	defer func() { loadapackFunc = originalLoadApackFunc }()

	// Override loadapackFunc to return an error for apack.json
	loadapackFunc = func(context *Apack, path, id, version string) (*metadata.ApackStruct, error) {
		if filepath.Base(path) == "apack.json" {
			return nil, assert.AnError
		}
		return originalLoadApackFunc(context, path, id, version)
	}

	// Execute - Should trigger line 155 (logger.Log for loadApack error on apack.json)
	apacks, err := apackAPI.doScanApacksRecursively("test_apack", "1.0.0", testDir)

	// Assert
	assert.NoError(t, err) // doScanApacksRecursively doesn't return error, just logs
	// The result should be empty since loadApack failed
	assert.Empty(t, apacks, "Should return empty apacks when loadApack fails")
}

// Created by GitHub Copilot
func TestLoadApackRegistry_FileNotExist(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(true)

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute - Should trigger line 175 (file does not exist error)
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "File does not exist")
}

// Created by GitHub Copilot
func TestLoadApackRegistry_MutexLockError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(nil, assert.AnError)
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(false)

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute - Should trigger line 183 (file mutex lock error)
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "error creating file mutex")
}

// Created by GitHub Copilot
func TestLoadApackRegistry_FileReadError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil)
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(false)
	systemMock.EXPECT().OSReadFile(registryFile).Return(nil, assert.AnError)

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute - Should trigger line 188 (file read error)
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "File read error")
}

// Created by GitHub Copilot
func TestLoadApackRegistry_JSONUnmarshalError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Invalid JSON data
	invalidJSON := []byte("{invalid json content")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil)
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(false)
	systemMock.EXPECT().OSReadFile(registryFile).Return(invalidJSON, nil)

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute - Should trigger line 193 (JSON unmarshal error)
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "JSON unmarshaling error")
}

// Created by GitHub Copilot
func TestScanForApacks_StatError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testPath := filepath.Join(".", "nonexistent", "path", "test.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	wingMock := mock_util.NewMockWingGoAPI(ctrl)

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: util.NewSystemAPI(),
	}

	// Save original osStatFunc and restore after test
	originalStatFunc := osStatFunc
	defer func() { osStatFunc = originalStatFunc }()

	// Override osStatFunc to return an error
	osStatFunc = func(name string) (os.FileInfo, error) {
		return nil, os.ErrNotExist
	}

	// Execute - Should trigger line 95 (os.Stat error)
	apacks, err := apackAPI.scanForApacks("test_apack", "1.0.0", testPath)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, apacks)
	assert.Contains(t, err.Error(), "error getting file info while scanning for apack")
}

// Created by GitHub Copilot
func TestScanForApacks_LoadApackError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")
	apackFile := filepath.Join(enginesDir, "test_apack.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	wingMock := mock_util.NewMockWingGoAPI(ctrl)

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: util.NewSystemAPI(),
	}

	// Save original functions and restore after test
	originalStatFunc := osStatFunc
	originalLoadApackFunc := loadapackFunc
	defer func() {
		osStatFunc = originalStatFunc
		loadapackFunc = originalLoadApackFunc
	}()

	// Override osStatFunc to return file info (not a directory)
	osStatFunc = func(name string) (os.FileInfo, error) {
		return &mockFileInfo{isDir: false}, nil
	}

	// Override osLoadapackFunc to return an error
	loadapackFunc = func(context *Apack, path, id, version string) (*metadata.ApackStruct, error) {
		return nil, assert.AnError
	}

	// Execute - Should trigger line 102 (loadApack error)
	apacks, err := apackAPI.scanForApacks("test_apack", "1.0.0", apackFile)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, apacks)
	assert.Contains(t, err.Error(), "error apack loading")
}

// mockFileInfo implements os.FileInfo for testing
type mockFileInfo struct {
	isDir bool
}

func (m *mockFileInfo) Name() string       { return "test.json" }
func (m *mockFileInfo) Size() int64        { return 1024 }
func (m *mockFileInfo) Mode() os.FileMode  { return 0644 }
func (m *mockFileInfo) ModTime() time.Time { return time.Now() }
func (m *mockFileInfo) IsDir() bool        { return m.isDir }
func (m *mockFileInfo) Sys() interface{}   { return nil }

// Created by GitHub Copilot
func TestCreateApackRegistry_FileCreateError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()

	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).Return(true).AnyTimes()
	systemMock.EXPECT().OSCreate(gomock.Any()).Return(nil, assert.AnError)

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: systemMock,
	}

	// Prepare test data
	toolsPkgsMap := metadata.ToolsPackagesMap{
		"test_apack": []metadata.ToolsPackage{
			{
				Id:      "test_apack",
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
	}

	// Execute - Should trigger line 67 (file create error)
	registry, err := apackAPI.CreateApackRegistry(toolsPkgsMap)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "File create error")
}

// Created by GitHub Copilot
func TestCreateApackRegistry_FileWriteError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()

	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	mockFile := &os.File{}
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).Return(true).AnyTimes()
	systemMock.EXPECT().OSCreate(gomock.Any()).Return(mockFile, nil)
	systemMock.EXPECT().FileWrite(mockFile, gomock.Any()).Return(0, assert.AnError)
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes()

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: systemMock,
	}

	// Prepare test data
	toolsPkgsMap := metadata.ToolsPackagesMap{
		"test_apack": []metadata.ToolsPackage{
			{
				Id:      "test_apack",
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
	}

	// Execute - Should trigger line 74 (file write error)
	registry, err := apackAPI.CreateApackRegistry(toolsPkgsMap)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "File write error")
}

// Created by GitHub Copilot
func TestCreateApackRegistry_MutexLockError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(nil, assert.AnError)
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	mockFile := &os.File{}
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).Return(true).AnyTimes()
	systemMock.EXPECT().OSCreate(gomock.Any()).Return(mockFile, nil)
	systemMock.EXPECT().FileWrite(mockFile, gomock.Any()).Return(100, nil)
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes()

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: systemMock,
	}

	// Prepare test data
	toolsPkgsMap := metadata.ToolsPackagesMap{
		"test_apack": []metadata.ToolsPackage{
			{
				Id:      "test_apack",
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
	}

	// Execute - Should trigger line 82 (mutex lock error)
	registry, err := apackAPI.CreateApackRegistry(toolsPkgsMap)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "error creating file mutex")
}

// Created by GitHub Copilot
func TestCreateApackRegistry_RenameError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := filepath.Join(".", "..", "mocks", "apack")
	enginesDir := filepath.Join(mockDir, "engines")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil)
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	wingMock := mock_util.NewMockWingGoAPI(ctrl)
	wingMock.EXPECT().PathExists(gomock.Any()).Return(true).AnyTimes()

	mockFile := &os.File{}
	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(gomock.Any()).Return(true).AnyTimes()
	systemMock.EXPECT().OSCreate(gomock.Any()).Return(mockFile, nil)
	systemMock.EXPECT().FileWrite(mockFile, gomock.Any()).Return(100, nil)
	systemMock.EXPECT().OSRename(gomock.Any(), gomock.Any()).Return(assert.AnError)
	systemMock.EXPECT().OSRemove(gomock.Any()).AnyTimes()

	// Create Apack instance
	apackAPI := &Apack{
		util:   utilMock,
		wing:   wingMock,
		system: systemMock,
	}

	// Prepare test data
	toolsPkgsMap := metadata.ToolsPackagesMap{
		"test_apack": []metadata.ToolsPackage{
			{
				Id:      "test_apack",
				Version: "1.0.0",
				Path:    enginesDir,
				Type:    metadata.PackageTypeApack,
			},
		},
	}

	// Execute - Should trigger line 85 (rename error)
	registry, err := apackAPI.CreateApackRegistry(toolsPkgsMap)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "error renaming apack registry copy")
}

// Created by GitHub Copilot
func TestLoadApackRegistry_RemoveNonExistentFiles(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := slttestlib.TempDir(t)
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Create test registry JSON with multiple apack files
	testRegistry := metadata.ApackRegistry{
		"test_apack1": []metadata.ApackStruct{
			{
				Id:             "test_apack1",
				PackageVersion: "1.0.0",
				ApackFileName:  filepath.Join(mockDir, "existing_file.json"),
			},
			{
				Id:             "test_apack1",
				PackageVersion: "2.0.0",
				ApackFileName:  filepath.Join(mockDir, "nonexistent_file.json"),
			},
		},
		"test_apack2": []metadata.ApackStruct{
			{
				Id:             "test_apack2",
				PackageVersion: "1.0.0",
				ApackFileName:  filepath.Join(mockDir, "another_nonexistent.json"),
			},
		},
	}

	registryJSON, err := json.MarshalIndent(testRegistry, "", " ")
	assert.NoError(t, err)

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)

	// Mock OSIsNotExist for registry file (it should exist)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(false)

	// Mock OSReadFile to return the test registry
	systemMock.EXPECT().OSReadFile(registryFile).Return(registryJSON, nil)

	// Mock OSIsNotExist for apack files (lines 206-207)
	// existing_file.json exists
	systemMock.EXPECT().OSIsNotExist(filepath.Join(mockDir, "existing_file.json")).Return(false)
	// nonexistent_file.json doesn't exist (line 209 - updateRequired = true)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(mockDir, "nonexistent_file.json")).Return(true)
	// another_nonexistent.json doesn't exist (line 212 - delete(apackRegistry, id))
	systemMock.EXPECT().OSIsNotExist(filepath.Join(mockDir, "another_nonexistent.json")).Return(true)

	// Mock for loadConanEngineApack
	conanApack := filepath.Join(mockDir, "engines", "conan", "conan_engine.json")
	systemMock.EXPECT().OSIsNotExist(conanApack).Return(true)

	// Mock file operations for saving updated registry (lines 220-246)
	registryFileNameCopy := filepath.Join(mockDir, "apack_registry.json.copy")
	mockFile := &os.File{}
	systemMock.EXPECT().OSCreate(registryFileNameCopy).Return(mockFile, nil)
	systemMock.EXPECT().FileWrite(mockFile, gomock.Any()).Return(len(registryJSON), nil)
	systemMock.EXPECT().OSRemove(registryFileNameCopy).Return(nil)
	systemMock.EXPECT().OSRename(registryFileNameCopy, registryFile).Return(nil)

	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, registry)

	// Verify that test_apack1 still exists but only with the existing file
	apacks1, found1 := (*registry)["test_apack1"]
	assert.True(t, found1, "test_apack1 should still exist")
	assert.Equal(t, 1, len(apacks1), "test_apack1 should have only 1 apack (non-existent one removed)")
	assert.Equal(t, filepath.Join(mockDir, "existing_file.json"), apacks1[0].ApackFileName)

	// Verify that test_apack2 was completely removed (line 212)
	_, found2 := (*registry)["test_apack2"]
	assert.False(t, found2, "test_apack2 should be deleted (all files were non-existent)")
}

// Created by GitHub Copilot
func TestLoadApackRegistry_FileWriteErrorAfterCleanup(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := slttestlib.TempDir(t)
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Create test registry with a non-existent file to trigger cleanup
	testRegistry := metadata.ApackRegistry{
		"test_apack": []metadata.ApackStruct{
			{
				Id:             "test_apack",
				PackageVersion: "1.0.0",
				ApackFileName:  filepath.Join(mockDir, "nonexistent.json"),
			},
		},
	}

	registryJSON, err := json.MarshalIndent(testRegistry, "", " ")
	assert.NoError(t, err)

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(false)
	systemMock.EXPECT().OSReadFile(registryFile).Return(registryJSON, nil)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(mockDir, "nonexistent.json")).Return(true)

	// Mock for loadConanEngineApack
	conanApack := filepath.Join(mockDir, "engines", "conan", "conan_engine.json")
	systemMock.EXPECT().OSIsNotExist(conanApack).Return(true)

	// Mock file operations - file write error (line 238)
	registryFileNameCopy := filepath.Join(mockDir, "apack_registry.json.copy")
	mockFile := &os.File{}
	systemMock.EXPECT().OSCreate(registryFileNameCopy).Return(mockFile, nil)
	systemMock.EXPECT().FileWrite(mockFile, gomock.Any()).Return(0, assert.AnError)
	systemMock.EXPECT().OSRemove(registryFileNameCopy).Return(nil)

	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute - Should trigger line 238 (file write error)
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "File write error")
}

// Created by GitHub Copilot
func TestLoadApackRegistry_RenameErrorAfterCleanup(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := slttestlib.TempDir(t)
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Create test registry with a non-existent file to trigger cleanup
	testRegistry := metadata.ApackRegistry{
		"test_apack": []metadata.ApackStruct{
			{
				Id:             "test_apack",
				PackageVersion: "1.0.0",
				ApackFileName:  filepath.Join(mockDir, "nonexistent.json"),
			},
		},
	}

	registryJSON, err := json.MarshalIndent(testRegistry, "", " ")
	assert.NoError(t, err)

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(false)
	systemMock.EXPECT().OSReadFile(registryFile).Return(registryJSON, nil)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(mockDir, "nonexistent.json")).Return(true)

	// Mock for loadConanEngineApack
	conanApack := filepath.Join(mockDir, "engines", "conan", "conan_engine.json")
	systemMock.EXPECT().OSIsNotExist(conanApack).Return(true)

	// Mock file operations - rename error (line 243)
	registryFileNameCopy := filepath.Join(mockDir, "apack_registry.json.copy")
	mockFile := &os.File{}
	systemMock.EXPECT().OSCreate(registryFileNameCopy).Return(mockFile, nil)
	systemMock.EXPECT().FileWrite(mockFile, gomock.Any()).Return(len(registryJSON), nil)
	systemMock.EXPECT().OSRemove(registryFileNameCopy).Return(nil)
	systemMock.EXPECT().OSRename(registryFileNameCopy, registryFile).Return(assert.AnError)

	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute - Should trigger line 243 (rename error)
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "error renaming apack registry copy")
}

func TestLoadApackRegistry_OSCreateError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := slttestlib.TempDir(t)
	registryFile := filepath.Join(mockDir, "apack_registry.json")

	// Create test registry with a non-existent file to trigger cleanup
	testRegistry := metadata.ApackRegistry{
		"test_apack": []metadata.ApackStruct{
			{
				Id:             "test_apack",
				PackageVersion: "1.0.0",
				ApackFileName:  filepath.Join(mockDir, "nonexistent.json"),
			},
		},
	}

	registryJSON, err := json.MarshalIndent(testRegistry, "", " ")
	assert.NoError(t, err)

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()
	utilMock.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	utilMock.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	systemMock.EXPECT().OSIsNotExist(registryFile).Return(false)
	systemMock.EXPECT().OSReadFile(registryFile).Return(registryJSON, nil)
	systemMock.EXPECT().OSIsNotExist(filepath.Join(mockDir, "nonexistent.json")).Return(true)

	// Mock for loadConanEngineApack
	conanApack := filepath.Join(mockDir, "engines", "conan", "conan_engine.json")
	systemMock.EXPECT().OSIsNotExist(conanApack).Return(true)

	// Mock file operations - rename error (line 243)
	registryFileNameCopy := filepath.Join(mockDir, "apack_registry.json.copy")
	systemMock.EXPECT().OSCreate(registryFileNameCopy).Return(nil, errors.New("OSCreate error"))

	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Execute - Should trigger line 243 (rename error)
	registry, err := apackAPI.LoadApackRegistry()

	// Assert
	assert.Error(t, err)
	assert.Nil(t, registry)
	assert.Contains(t, err.Error(), "OSCreate error")
}

// Created by GitHub Copilot
func TestLoadConanEngineApack_Success(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := slttestlib.TempDir(t)
	conanApackPath := filepath.Join(mockDir, "engines", "conan", "conan_engine.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	// Mock that conan apack file exists (line 257)
	systemMock.EXPECT().OSIsNotExist(conanApackPath).Return(false)

	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Save original loadApackFunc and restore after test
	originalLoadApackFunc := loadApackFunc
	defer func() { loadApackFunc = originalLoadApackFunc }()

	// Mock loadApackFunc to return a successful apack (lines 258-261)
	loadApackFunc = func(context *Apack, path, id, version string) (*metadata.ApackStruct, error) {
		return &metadata.ApackStruct{
			Id:             metadata.ConanEngineId,
			PackageVersion: version,
			ApackFileName:  path,
		}, nil
	}

	// Create empty registry
	apackRegistry := metadata.ApackRegistry{}

	// Execute - should trigger lines 257-261 (conan apack exists and loads successfully)
	result := apackAPI.loadConanEngineApack(&apackRegistry)

	// Assert
	assert.True(t, result, "Should return true when conan apack is successfully loaded")
	apacks, exists := apackRegistry[metadata.ConanEngineId]
	assert.True(t, exists, "ConanEngineId should be added to registry")
	assert.Equal(t, 1, len(apacks), "Should have exactly one conan apack")
	assert.Equal(t, metadata.ConanEngineId, apacks[0].Id)
}

// Created by GitHub Copilot
func TestLoadConanEngineApack_LoadError(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDir := slttestlib.TempDir(t)
	conanApackPath := filepath.Join(mockDir, "engines", "conan", "conan_engine.json")

	// Create mocks
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().SltDir().Return(mockDir).AnyTimes()

	systemMock := mock_util.NewMockSystemAPI(ctrl)
	// Mock that conan apack file exists (line 257)
	systemMock.EXPECT().OSIsNotExist(conanApackPath).Return(false)

	apackAPI := &Apack{
		util:   utilMock,
		system: systemMock,
	}

	// Save original loadApackFunc and restore after test
	originalLoadApackFunc := loadApackFunc
	defer func() { loadApackFunc = originalLoadApackFunc }()

	// Mock loadApackFunc to return an error (lines 258, 262-263)
	loadApackFunc = func(context *Apack, path, id, version string) (*metadata.ApackStruct, error) {
		return nil, assert.AnError
	}

	// Create empty registry
	apackRegistry := metadata.ApackRegistry{}

	// Execute - should trigger lines 257-258, 262-263 (conan apack exists but load fails)
	result := apackAPI.loadConanEngineApack(&apackRegistry)

	// Assert
	assert.False(t, result, "Should return false when conan apack load fails")
	_, exists := apackRegistry[metadata.ConanEngineId]
	assert.False(t, exists, "ConanEngineId should NOT be added to registry when load fails")
}

// mockOSFile implements io.WriteCloser for testing
type mockOSFile struct{}

func (m *mockOSFile) Write(p []byte) (n int, err error) { return len(p), nil }
func (m *mockOSFile) Close() error                      { return nil }

const apackWithAssociation = `{
  "id": "radioconf",
  "executable": {
    "radioconf:win32.x86_64": {"exe": "radioconf.exe"},
    "radioconf:linux.x86_64": {"exe": "radioconf"},
    "radioconf:macosx.arm64": {"exe": "radioconf"}
  },
  "association": [
    {"executable": "radioconf", "extension": ".radioconf", "description": "Radio configuration",
     "mime": "application/x-silabs-radioconf", "uti": "com.silabs.radioconf"}
  ]
}`

func TestScanPackageApacksReadsAssociationsWithoutRegistry(t *testing.T) {
	pkgDir := slttestlib.TempDir(t)
	slttestlib.CreateTestFile(t, filepath.Join(pkgDir, "tools", "apack.json"), apackWithAssociation)

	pkg := metadata.LocalPackage{
		Package: metadata.Package{Id: "radioconf", Version: "1.2.3"},
		Path:    filepath.Join(pkgDir, "tools"),
	}
	apacks, err := NewApackAPI().ScanPackageApacks(pkg)
	require.NoError(t, err)
	require.Len(t, apacks, 1)
	assert.Equal(t, "radioconf", apacks[0].PackageId)
	assert.Equal(t, "1.2.3", apacks[0].PackageVersion)
	require.Len(t, apacks[0].Association, 1)
	assert.Equal(t, ".radioconf", apacks[0].Association[0].Extension)
	assert.NoError(t, apacks[0].Association[0].Validate(&apacks[0]))
}

func TestScanPackageApacksMissingPath(t *testing.T) {
	pkg := metadata.LocalPackage{
		Package: metadata.Package{Id: "gone", Version: "1.0.0"},
		Path:    filepath.Join(slttestlib.TempDir(t), "does-not-exist"),
	}
	apacks, err := NewApackAPI().ScanPackageApacks(pkg)
	assert.Error(t, err)
	assert.Empty(t, apacks)
}
