/*******************************************************************************
 * @file
 * @brief Tests storage of authentication data and restricted manifest remotes.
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

package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"slt/slt_core/metadata"
	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	slttestlib "slt/slt_test_lib"
)

// TestInitAuthStorage tests the initialization of auth storage
func TestInitAuthStorage(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	globalSltDir := slttestlib.TempDir(t)
	activeSltDir := slttestlib.TempDir(t)

	// Mock utilAPI
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(globalSltDir).AnyTimes()
	mockUtilAPI.EXPECT().SltDir().Times(0).Return(activeSltDir)
	utilAPI = mockUtilAPI

	// Test
	err := InitAuthStorage()
	if err != nil {
		t.Fatalf("InitAuthStorage() error = %v", err)
	}

	// Verify paths are set
	if authJSONPath == "" {
		t.Error("authJSONPath should be set")
	}
	if lockFilePath == "" {
		t.Error("lockFilePath should be set")
	}

	// Verify directory exists
	if _, err := os.Stat(globalSltDir); os.IsNotExist(err) {
		t.Error("global SLT directory should exist after initialization")
	}
	if authJSONPath != filepath.Join(globalSltDir, "auth.json") {
		t.Errorf("authJSONPath = %q, want global directory", authJSONPath)
	}
	if lockFilePath != filepath.Join(globalSltDir, "auth.lock") {
		t.Errorf("lockFilePath = %q, want global directory", lockFilePath)
	}
}

// TestReadAuthDataEmpty tests reading auth data when file doesn't exist
func TestReadAuthDataEmpty(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Test
	authData, err := readAuthData()
	if err != nil {
		t.Fatalf("readAuthData() error = %v", err)
	}

	if authData == nil {
		t.Fatal("readAuthData() should return empty AuthData, not nil")
	}

	// Verify all fields are empty/zero values
	if authData.TokenType != "" {
		t.Error("TokenType should be empty")
	}
	if authData.UserID != "" {
		t.Error("UserID should be empty")
	}
}

// TestWriteAndReadAuthData tests writing and reading auth data
func TestWriteAndReadAuthData(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Create test data
	testData := &AuthData{
		TokenType:            "Bearer",
		Scope:                "api refresh_token",
		ID:                   "https://login.salesforce.com/id/00Dxx0000001gPL/005xx000001SwiU",
		InstanceURL:          "https://na1.salesforce.com",
		IssuedAt:             1640000000000,
		SfdcCommunityID:      "0DBxx0000004C92",
		SfdcCommunityURL:     "https://example.my.salesforce.com",
		Signature:            "test_signature",
		TokenUpdatedAt:       time.Now(),
		RefreshTokenLastUsed: time.Now(),
		UserID:               "005xx000001SwiU",
		Email:                "test@example.com",
		FirstName:            "Test",
		LastName:             "User",
		UserUpdatedAt:        time.Now(),
	}

	// Write data
	err := writeAuthData(testData)
	if err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(authJSONPath); os.IsNotExist(err) {
		t.Fatal("auth.json should exist after writing")
	}

	// Verify file permissions (should be 0600 for security)
	info, err := os.Stat(authJSONPath)
	if err != nil {
		t.Fatalf("Failed to stat auth.json: %v", err)
	}
	actualPerm := info.Mode().Perm()

	if runtime.GOOS == "windows" {
		// On Windows, Go cannot enforce Unix-style permissions (0600)
		// Windows file permissions work differently - 0600 is treated as 0666
		// This is a known limitation of Go's os.Chmod on Windows
		// We accept 0666 on Windows as it's the best we can do
		if actualPerm != 0666 {
			t.Errorf("File permissions = %o, want 0666 (Windows limitation: cannot enforce 0600)", actualPerm)
		}
	} else {
		// On Unix systems, we must have 0600 (read/write for owner only)
		if actualPerm != 0600 {
			t.Errorf("File permissions = %o, want 0600 (should not be world-readable/writable)", actualPerm)
		}
	}

	// Read data back
	readData, err := readAuthData()
	if err != nil {
		t.Fatalf("readAuthData() error = %v", err)
	}

	// Verify data matches
	if readData.TokenType != testData.TokenType {
		t.Errorf("TokenType = %v, want %v", readData.TokenType, testData.TokenType)
	}
	if readData.UserID != testData.UserID {
		t.Errorf("UserID = %v, want %v", readData.UserID, testData.UserID)
	}
	if readData.Email != testData.Email {
		t.Errorf("Email = %v, want %v", readData.Email, testData.Email)
	}
	if readData.IssuedAt != testData.IssuedAt {
		t.Errorf("IssuedAt = %v, want %v", readData.IssuedAt, testData.IssuedAt)
	}
}

// TestDeleteAuthData tests deleting auth data
func TestDeleteAuthData(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Create test data
	testData := &AuthData{
		TokenType: "Bearer",
		UserID:    "test_user",
	}

	// Write data
	if err := writeAuthData(testData); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(authJSONPath); os.IsNotExist(err) {
		t.Fatal("auth.json should exist before deletion")
	}

	// Delete data
	err := deleteAuthData()
	if err != nil {
		t.Fatalf("deleteAuthData() error = %v", err)
	}

	// Verify file is deleted
	if _, err := os.Stat(authJSONPath); !os.IsNotExist(err) {
		t.Error("auth.json should not exist after deletion")
	}
}

// TestWriteAuthDataAtomicity tests that write is atomic (uses temp file + rename)
func TestWriteAuthDataAtomicity(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Create test data
	testData := &AuthData{
		TokenType: "Bearer",
		UserID:    "test_user",
	}

	// Write data
	if err := writeAuthData(testData); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Verify temp file doesn't exist (should be cleaned up)
	tempPath := authJSONPath + ".tmp"
	if _, err := os.Stat(tempPath); !os.IsNotExist(err) {
		t.Error("Temporary file should not exist after successful write")
	}

	// Verify final file exists
	if _, err := os.Stat(authJSONPath); os.IsNotExist(err) {
		t.Fatal("auth.json should exist after writing")
	}
}

// TestGetRestrictedManifestRemotes_EmptyOrNil tests GetRestrictedManifestRemotes when file does not exist or ManifestRemotes is empty.
func TestGetRestrictedManifestRemotes_EmptyOrNil(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI
	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	remotes, err := GetRestrictedManifestRemotes()
	if err != nil {
		t.Fatalf("GetRestrictedManifestRemotes() error = %v", err)
	}
	if remotes != nil {
		t.Errorf("GetRestrictedManifestRemotes() = %v, want nil when no file or empty ManifestRemotes", remotes)
	}
}

// TestGetRestrictedManifestRemotes_WithRemotes tests GetRestrictedManifestRemotes when auth.json has manifest_remotes.
func TestGetRestrictedManifestRemotes_WithRemotes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI
	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	testData := &AuthData{
		TokenType: "Bearer",
		UserID:    "user",
		ManifestRemotes: []metadata.ManifestRemote{
			{Name: "restricted-prod", URL: "https://restricted.example.com/manifest.zip"},
			{Name: "restricted-other", URL: "https://other.example.com/manifest.zip"},
		},
	}
	if err := writeAuthData(testData); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	remotes, err := GetRestrictedManifestRemotes()
	if err != nil {
		t.Fatalf("GetRestrictedManifestRemotes() error = %v", err)
	}
	if remotes == nil || len(remotes) != 2 {
		t.Errorf("GetRestrictedManifestRemotes() = %v, want 2 remotes", remotes)
	}
	if len(remotes) >= 1 && remotes[0].URL != testData.ManifestRemotes[0].URL {
		t.Errorf("GetRestrictedManifestRemotes()[0].URL = %q, want %q", remotes[0].URL, testData.ManifestRemotes[0].URL)
	}
	if len(remotes) >= 1 && remotes[0].Name != testData.ManifestRemotes[0].Name {
		t.Errorf("GetRestrictedManifestRemotes()[0].Name = %q, want %q", remotes[0].Name, testData.ManifestRemotes[0].Name)
	}
}

// TestGetRestrictedManifestRemotes_ReadError tests GetRestrictedManifestRemotes when readAuthData fails.
func TestGetRestrictedManifestRemotes_ReadError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(nil, fmt.Errorf("lock failed")).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI
	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	_, err := GetRestrictedManifestRemotes()
	if err == nil {
		t.Error("GetRestrictedManifestRemotes() should return error when readAuthData fails")
	}
}

// TestReadAuthDataInvalidJSON tests reading auth data with invalid JSON
func TestReadAuthDataInvalidJSON(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Write invalid JSON
	err := os.WriteFile(authJSONPath, []byte("invalid json {"), 0600)
	if err != nil {
		t.Fatalf("Failed to write invalid JSON: %v", err)
	}

	// Test - should return error
	_, err = readAuthData()
	if err == nil {
		t.Error("readAuthData() should return error for invalid JSON")
	}
}

// TestAuthDataJSONMarshaling tests that AuthData can be properly marshaled/unmarshaled
func TestAuthDataJSONMarshaling(t *testing.T) {
	// Create test data
	original := &AuthData{
		TokenType:            "Bearer",
		Scope:                "api refresh_token",
		ID:                   "https://login.salesforce.com/id/00Dxx0000001gPL/005xx000001SwiU",
		InstanceURL:          "https://na1.salesforce.com",
		IssuedAt:             1640000000000,
		SfdcCommunityID:      "0DBxx0000004C92",
		SfdcCommunityURL:     "https://example.my.salesforce.com",
		Signature:            "test_signature",
		TokenUpdatedAt:       time.Now().Round(time.Millisecond),
		RefreshTokenLastUsed: time.Now().Round(time.Millisecond),
		UserID:               "005xx000001SwiU",
		Email:                "test@example.com",
		FirstName:            "Test",
		LastName:             "User",
		UserUpdatedAt:        time.Now().Round(time.Millisecond),
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	// Unmarshal back
	var unmarshaled AuthData
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	// Verify data matches
	if unmarshaled.TokenType != original.TokenType {
		t.Errorf("TokenType = %v, want %v", unmarshaled.TokenType, original.TokenType)
	}
	if unmarshaled.UserID != original.UserID {
		t.Errorf("UserID = %v, want %v", unmarshaled.UserID, original.UserID)
	}
	if unmarshaled.IssuedAt != original.IssuedAt {
		t.Errorf("IssuedAt = %v, want %v", unmarshaled.IssuedAt, original.IssuedAt)
	}
	if !unmarshaled.TokenUpdatedAt.Equal(original.TokenUpdatedAt) {
		t.Errorf("TokenUpdatedAt = %v, want %v", unmarshaled.TokenUpdatedAt, original.TokenUpdatedAt)
	}
}

// TestReadAuthDataLockError tests readAuthData when lock acquisition fails
func TestReadAuthDataLockError(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(nil, fmt.Errorf("lock failed"))
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Test - should return error
	_, err := readAuthData()
	if err == nil {
		t.Error("readAuthData() should return error when lock fails")
	}
}

// TestWriteAuthDataLockError tests writeAuthData when lock acquisition fails
func TestWriteAuthDataLockError(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(nil, fmt.Errorf("lock failed"))
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Test - should return error
	testData := &AuthData{
		TokenType: "Bearer",
	}
	err := writeAuthData(testData)
	if err == nil {
		t.Error("writeAuthData() should return error when lock fails")
	}
}

// TestWriteAuthDataWriteError tests writeAuthData when the temp file write fails.
// Privileged CI (e.g. root) can write into read-only dirs, so we inject a failing writer instead of chmod tricks.
func TestWriteAuthDataWriteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")
	defer func() {
		authJSONPath = ""
		lockFilePath = ""
	}()

	origWrite := writeFile
	writeFile = func(string, []byte, os.FileMode) error {
		return fmt.Errorf("simulated write failure")
	}
	defer func() { writeFile = origWrite }()

	testData := &AuthData{TokenType: "Bearer"}
	err := writeAuthData(testData)
	if err == nil {
		t.Fatal("writeAuthData() should return error when write fails")
	}
	if !strings.Contains(err.Error(), "failed to write temp file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestDeleteAuthDataLockError tests deleteAuthData when lock acquisition fails
func TestDeleteAuthDataLockError(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(nil, fmt.Errorf("lock failed"))
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Test - should return error
	err := deleteAuthData()
	if err == nil {
		t.Error("deleteAuthData() should return error when lock fails")
	}
}

// TestReadAuthDataFileReadError tests readAuthData when file read fails
func TestReadAuthDataFileReadError(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Create a directory with the same name as the file to cause read error
	if err := os.MkdirAll(authJSONPath, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	// Test - should return error
	_, err := readAuthData()
	if err == nil {
		t.Error("readAuthData() should return error when file read fails")
	}
}

// TestReadAuthDataWithEmptyFile tests readAuthData with empty file
func TestReadAuthDataWithEmptyFile(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Create empty file
	if err := os.WriteFile(authJSONPath, []byte{}, 0600); err != nil {
		t.Fatalf("Failed to create empty file: %v", err)
	}

	// Test - should return empty AuthData
	authData, err := readAuthData()
	if err != nil {
		t.Fatalf("readAuthData() error = %v", err)
	}

	if authData == nil {
		t.Fatal("readAuthData() should return empty AuthData, not nil")
	}
}

// TestDeleteAuthDataFileNotExists tests deleteAuthData when file doesn't exist
func TestDeleteAuthDataFileNotExists(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Test - should succeed (no error when file doesn't exist)
	err := deleteAuthData()
	if err != nil {
		t.Fatalf("deleteAuthData() error = %v", err)
	}
}

// TestInitAuthStorageWithNilUtilAPI tests InitAuthStorage when utilAPI is nil
func TestInitAuthStorageWithNilUtilAPI(t *testing.T) {
	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Reset utilAPI to nil
	originalUtilAPI := utilAPI
	defer func() { utilAPI = originalUtilAPI }()
	utilAPI = nil

	// Setup mock
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	utilAPI = mockUtilAPI

	// Test
	err := InitAuthStorage()
	if err != nil {
		t.Fatalf("InitAuthStorage() error = %v", err)
	}

	// Verify paths are set
	if authJSONPath == "" {
		t.Error("authJSONPath should be set")
	}
	if lockFilePath == "" {
		t.Error("lockFilePath should be set")
	}
}

// TestWriteAuthDataWithEmptyPath tests writeAuthData when authJSONPath is empty (triggers InitAuthStorage)
func TestWriteAuthDataWithEmptyPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup with empty path
	originalPath := authJSONPath
	authJSONPath = ""
	defer func() { authJSONPath = originalPath }()

	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	// Test - should initialize storage and write
	testData := &AuthData{
		TokenType: "Bearer",
	}
	err := writeAuthData(testData)
	if err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Verify file was created
	if authJSONPath == "" {
		t.Error("authJSONPath should be set after InitAuthStorage")
	}
}

// TestWriteAuthDataRenameError tests writeAuthData when Rename fails
func TestWriteAuthDataRenameError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup with a path that will cause rename to fail (parent dir doesn't exist)
	tempDir := slttestlib.TempDir(t)
	invalidPath := filepath.Join(tempDir, "nonexistent", "auth.json")
	authJSONPath = invalidPath
	lockFilePath = filepath.Join(tempDir, "auth.lock")
	defer func() {
		authJSONPath = ""
		lockFilePath = ""
	}()

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	// Test - should return error on rename
	testData := &AuthData{
		TokenType: "Bearer",
	}
	err := writeAuthData(testData)
	if err == nil {
		t.Error("writeAuthData() should return error when Rename fails")
	}
}

// TestDeleteAuthDataWithEmptyPath tests deleteAuthData when authJSONPath is empty (triggers InitAuthStorage)
func TestDeleteAuthDataWithEmptyPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup with empty path
	originalPath := authJSONPath
	authJSONPath = ""
	defer func() { authJSONPath = originalPath }()

	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	// Test - should initialize storage and succeed (file doesn't exist)
	err := deleteAuthData()
	if err != nil {
		t.Fatalf("deleteAuthData() error = %v", err)
	}

	// Verify path was set
	if authJSONPath == "" {
		t.Error("authJSONPath should be set after InitAuthStorage")
	}
}

// TestDeleteAuthDataRemoveError tests deleteAuthData when removing auth.json fails.
// Privileged CI accounts can delete read-only files, so we inject a failing remove instead of chmod tricks.
func TestDeleteAuthDataRemoveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")
	defer func() {
		authJSONPath = ""
		lockFilePath = ""
	}()

	if err := os.WriteFile(authJSONPath, []byte(`{}`), 0600); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	origRemove := removeFile
	removeFile = func(string) error {
		return fmt.Errorf("simulated remove failure")
	}
	defer func() { removeFile = origRemove }()

	err := deleteAuthData()
	if err == nil {
		t.Fatal("deleteAuthData() should return error when Remove fails")
	}
	if !strings.Contains(err.Error(), "failed to delete auth.json") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSaveRestrictedManifestRemotes_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI
	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Write initial auth data with user info
	initial := &AuthData{TokenType: "Bearer", UserID: "user1", Email: "u@example.com"}
	if err := writeAuthData(initial); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	remotes := []metadata.ManifestRemote{
		{Name: "restricted-prod", URL: "https://restricted.example.com/manifest.zip"},
		{Name: "restricted-beta", URL: "https://beta.example.com/manifest.zip"},
	}

	err := SaveRestrictedManifestRemotes(remotes)
	if err != nil {
		t.Fatalf("SaveRestrictedManifestRemotes() error = %v", err)
	}

	// Verify remotes were saved
	got, err := GetRestrictedManifestRemotes()
	if err != nil {
		t.Fatalf("GetRestrictedManifestRemotes() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 remotes, got %d", len(got))
	}
	if got[0].Name != "restricted-prod" || got[0].URL != "https://restricted.example.com/manifest.zip" {
		t.Errorf("unexpected remote[0]: %+v", got[0])
	}

	// Verify existing auth data was preserved
	data, err := readAuthData()
	if err != nil {
		t.Fatalf("readAuthData() error = %v", err)
	}
	if data.UserID != "user1" {
		t.Errorf("UserID should be preserved, got %q", data.UserID)
	}
	if data.TokenType != "Bearer" {
		t.Errorf("TokenType should be preserved, got %q", data.TokenType)
	}
}

func TestSaveRestrictedManifestRemotes_OverwriteExisting(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI
	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// Write initial data with old remotes
	initial := &AuthData{
		TokenType: "Bearer",
		ManifestRemotes: []metadata.ManifestRemote{
			{Name: "old-remote", URL: "https://old.example.com/manifest.zip"},
		},
	}
	if err := writeAuthData(initial); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Overwrite with new remotes
	newRemotes := []metadata.ManifestRemote{
		{Name: "new-remote", URL: "https://new.example.com/manifest.zip"},
	}
	if err := SaveRestrictedManifestRemotes(newRemotes); err != nil {
		t.Fatalf("SaveRestrictedManifestRemotes() error = %v", err)
	}

	got, err := GetRestrictedManifestRemotes()
	if err != nil {
		t.Fatalf("GetRestrictedManifestRemotes() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 remote, got %d", len(got))
	}
	if got[0].Name != "new-remote" {
		t.Errorf("expected new-remote, got %q", got[0].Name)
	}
}

func TestSaveRestrictedManifestRemotes_ReadError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	tempDir := slttestlib.TempDir(t)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(nil, fmt.Errorf("lock failed")).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI
	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	err := SaveRestrictedManifestRemotes([]metadata.ManifestRemote{{Name: "x", URL: "y"}})
	if err == nil {
		t.Error("SaveRestrictedManifestRemotes() should return error when readAuthData fails")
	}
}

func TestFetchAndSaveUserContentAccess_Ephemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})

	if err := FetchAndSaveUserContentAccess(); err != nil {
		t.Fatalf("ephemeral FetchAndSaveUserContentAccess should be no-op, got %v", err)
	}
}

func TestSaveRestrictedManifestRemotes_Ephemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})
	if err := SaveRestrictedManifestRemotes(nil); err == nil {
		t.Fatal("expected error saving remotes while ephemeral")
	}
}

func TestGetRestrictedManifestRemotes_Ephemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})
	setEphemeralRemotes([]metadata.ManifestRemote{{Name: "in-mem", URL: "https://x"}})

	r, err := GetRestrictedManifestRemotes()
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(r) != 1 || r[0].Name != "in-mem" {
		t.Fatalf("expected in-memory remote, got %+v", r)
	}
}
