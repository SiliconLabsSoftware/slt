/*******************************************************************************
 * @file
 * @brief Tests credential persistence and session login state.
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
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/zalando/go-keyring"
	slttestlib "slt/slt_test_lib"
)

// TestIsRefreshTokenExpired tests the refresh token expiration logic
func TestIsRefreshTokenExpired(t *testing.T) {
	tests := []struct {
		name               string
		refreshTokenUsedAt time.Time
		expectedExpired    bool
	}{
		{
			name:               "no refresh token usage tracked",
			refreshTokenUsedAt: time.Time{},
			expectedExpired:    false,
		},
		{
			name:               "refresh token used today",
			refreshTokenUsedAt: time.Now(),
			expectedExpired:    false,
		},
		{
			name:               "refresh token used 29 days ago",
			refreshTokenUsedAt: time.Now().Add(-29 * 24 * time.Hour),
			expectedExpired:    false,
		},
		{
			name:               "refresh token used exactly 30 days ago",
			refreshTokenUsedAt: time.Now().Add(-30 * 24 * time.Hour),
			expectedExpired:    true, // Expires after 30 days of inactivity
		},
		{
			name:               "refresh token used 31 days ago",
			refreshTokenUsedAt: time.Now().Add(-31 * 24 * time.Hour),
			expectedExpired:    true,
		},
		{
			name:               "refresh token used 60 days ago",
			refreshTokenUsedAt: time.Now().Add(-60 * 24 * time.Hour),
			expectedExpired:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup: Create a test auth data with the specified refresh token used time
			ctrl, _ := setupTestAuthStorage(t)
			defer ctrl.Finish()
			defer cleanupTestAuthStorage(t)

			if !tt.refreshTokenUsedAt.IsZero() {
				authData := &AuthData{
					RefreshTokenLastUsed: tt.refreshTokenUsedAt,
				}
				if err := writeAuthData(authData); err != nil {
					t.Fatalf("Failed to write test auth data: %v", err)
				}
			}

			// Test
			expired, err := IsRefreshTokenExpired()
			if err != nil {
				t.Fatalf("IsRefreshTokenExpired() error = %v", err)
			}

			if expired != tt.expectedExpired {
				t.Errorf("IsRefreshTokenExpired() = %v, want %v", expired, tt.expectedExpired)
			}
		})
	}
}

// TestSaveAndGetAuth tests saving and retrieving auth data
func TestSaveAndGetAuth(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Mock keyring for testing
	setupMockKeyring(t)

	// Test data
	tokenData := map[string]interface{}{
		"access_token":       "test_access_token_123",
		"refresh_token":      "test_refresh_token_456",
		"token_type":         "Bearer",
		"scope":              "api refresh_token",
		"id":                 "https://login.salesforce.com/id/00Dxx0000001gPL/005xx000001SwiU",
		"instance_url":       "https://na1.salesforce.com",
		"issued_at":          float64(1640000000000),
		"sfdc_community_id":  "0DBxx0000004C92",
		"sfdc_community_url": "https://example.my.salesforce.com",
		"signature":          "test_signature",
	}

	userInfo := map[string]string{
		"user_id":     "005xx000001SwiU",
		"email":       "test@example.com",
		"given_name":  "Test",
		"family_name": "User",
	}

	// Save auth
	err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo))
	if err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Get auth
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil {
		t.Fatal("GetAuth() returned nil")
	}

	// Verify token data
	if auth.Token == nil {
		t.Fatal("Token is nil")
	}
	if auth.Token.AccessToken != "test_access_token_123" {
		t.Errorf("AccessToken = %v, want %v", auth.Token.AccessToken, "test_access_token_123")
	}
	if auth.Token.RefreshToken != "test_refresh_token_456" {
		t.Errorf("RefreshToken = %v, want %v", auth.Token.RefreshToken, "test_refresh_token_456")
	}
	if auth.Token.TokenType != "Bearer" {
		t.Errorf("TokenType = %v, want %v", auth.Token.TokenType, "Bearer")
	}
	if auth.Token.IssuedAt != 1640000000000 {
		t.Errorf("IssuedAt = %v, want %v", auth.Token.IssuedAt, 1640000000000)
	}

	// Verify user info
	if auth.UserInfo == nil {
		t.Fatal("UserInfo is nil")
	}
	if auth.UserInfo.UserID != "005xx000001SwiU" {
		t.Errorf("UserID = %v, want %v", auth.UserInfo.UserID, "005xx000001SwiU")
	}
	if auth.UserInfo.Email != "test@example.com" {
		t.Errorf("Email = %v, want %v", auth.UserInfo.Email, "test@example.com")
	}
	if auth.UserInfo.FirstName != "Test" {
		t.Errorf("FirstName = %v, want %v", auth.UserInfo.FirstName, "Test")
	}
	if auth.UserInfo.LastName != "User" {
		t.Errorf("LastName = %v, want %v", auth.UserInfo.LastName, "User")
	}
}

// TestDeleteAuth tests deleting auth data
func TestDeleteAuth(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Mock keyring for testing
	setupMockKeyring(t)

	// Save some auth data first
	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     float64(1640000000000),
	}
	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Verify auth exists
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}
	if auth == nil {
		t.Fatal("Auth should exist before deletion")
	}

	// Delete auth
	if err := DeleteAuth(); err != nil {
		t.Fatalf("DeleteAuth() error = %v", err)
	}

	// Verify auth is deleted
	auth, err = GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() after delete error = %v", err)
	}
	if auth != nil {
		t.Error("GetAuth() after delete should return nil")
	}
}

// TestSaveAuthWithIssuedAtString tests saving auth with issued_at as string
func TestSaveAuthWithIssuedAtString(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	setupMockKeyring(t)

	// Test data with issued_at as string
	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     "1640000000000", // String instead of number
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	// Save auth
	err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo))
	if err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Get auth and verify
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil || auth.Token == nil {
		t.Fatal("Auth or Token is nil")
	}

	if auth.Token.IssuedAt != 1640000000000 {
		t.Errorf("IssuedAt = %v, want %v", auth.Token.IssuedAt, 1640000000000)
	}
}

// TestGetAuthNoData tests GetAuth when no auth data exists
func TestGetAuthNoData(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth != nil {
		t.Error("GetAuth() should return nil when no auth data exists")
	}
}

// TestSaveAuthWithoutUserInfo tests saving auth without user info
func TestSaveAuthWithoutUserInfo(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	setupMockKeyring(t)

	// Save auth without user info
	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     float64(1640000000000),
	}

	err := SaveAuth(tokenFromMap(tokenData), nil)
	if err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Get auth and verify token exists but user info doesn't
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil {
		t.Fatal("Auth should not be nil")
	}

	if auth.Token == nil {
		t.Error("Token should exist")
	}

	if auth.UserInfo != nil {
		t.Error("UserInfo should be nil")
	}
}

// TestGetAuthWithOnlyUserInfo tests GetAuth when only user info exists (no token)
func TestGetAuthWithOnlyUserInfo(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Create auth data with only user info
	authData := &AuthData{
		UserID: "test_user",
		Email:  "test@example.com",
	}

	if err := writeAuthData(authData); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Test
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil {
		t.Fatal("GetAuth() should return auth with user info")
	}

	if auth.Token != nil {
		t.Error("Token should be nil when only user info exists")
	}

	if auth.UserInfo == nil {
		t.Fatal("UserInfo should not be nil")
	}

	if auth.UserInfo.UserID != "test_user" {
		t.Errorf("UserID = %v, want test_user", auth.UserInfo.UserID)
	}
}

// TestGetAuthWithOnlyToken tests GetAuth when only token exists (no user info)
func TestGetAuthWithOnlyToken(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create auth data with only token
	authData := &AuthData{
		TokenType: "Bearer",
		IssuedAt:  time.Now().UnixMilli(),
	}

	if err := writeAuthData(authData); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Store token in keyring
	if err := keyring.Set(keyringService, keyringUserAccessToken, "test_access_token"); err != nil {
		t.Fatalf("keyring.Set() error = %v", err)
	}

	// Test
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil {
		t.Fatal("GetAuth() should return auth with token")
	}

	if auth.Token == nil {
		t.Fatal("Token should not be nil")
	}

	if auth.UserInfo != nil {
		t.Error("UserInfo should be nil when only token exists")
	}
}

// TestSaveAuthWithIssuedAtFloat64 tests SaveAuth with issued_at as float64 (from JSON)
func TestSaveAuthWithIssuedAtFloat64(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Test data with issued_at as float64 (as it would come from JSON)
	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     float64(1640000000000), // Float64 from JSON
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	// Save auth
	err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo))
	if err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Get auth and verify
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil || auth.Token == nil {
		t.Fatal("Auth or Token is nil")
	}

	if auth.Token.IssuedAt != 1640000000000 {
		t.Errorf("IssuedAt = %v, want 1640000000000", auth.Token.IssuedAt)
	}
}

// TestSaveAuthWithIssuedAtInt tests SaveAuth with issued_at as int
func TestSaveAuthWithIssuedAtInt(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Test data with issued_at as int
	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     int(1640000000000), // int type
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	// Save auth
	err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo))
	if err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Get auth and verify
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil || auth.Token == nil {
		t.Fatal("Auth or Token is nil")
	}

	if auth.Token.IssuedAt != 1640000000000 {
		t.Errorf("IssuedAt = %v, want 1640000000000", auth.Token.IssuedAt)
	}
}

// TestRefreshAccessTokenSuccess tests successful token refresh
func TestRefreshAccessTokenSuccess(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/oauth2/token") {
			t.Errorf("Unexpected URL path: %s", r.URL.Path)
		}

		// Return mock token response
		response := map[string]interface{}{
			"access_token": "new_access_token",
			"token_type":   "Bearer",
			"issued_at":    time.Now().UnixMilli(),
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Setup mock config with test server URL
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	// Create auth data with valid refresh token
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "old_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
		"instance_url":  server.URL,
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test refresh
	err := RefreshAccessToken()
	if err != nil {
		t.Fatalf("RefreshAccessToken() error = %v", err)
	}

	// Verify new token was saved
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil || auth.Token == nil {
		t.Fatal("Auth should exist after refresh")
	}

	if auth.Token.AccessToken != "new_access_token" {
		t.Errorf("AccessToken = %v, want new_access_token", auth.Token.AccessToken)
	}
}

// TestRefreshAccessTokenError tests token refresh with error response
func TestRefreshAccessTokenError(t *testing.T) {
	// Setup mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		response := map[string]interface{}{
			"error": "invalid_grant",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Setup mock config with test server URL
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	// Create auth data with valid refresh token
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "old_access_token",
		"refresh_token": "invalid_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
		"instance_url":  server.URL,
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test refresh - should fail and delete auth
	err := RefreshAccessToken()
	if err == nil {
		t.Error("RefreshAccessToken() should return error for invalid refresh token")
	}

	// Verify auth was deleted
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth != nil {
		t.Error("Auth should be deleted after refresh failure")
	}
}

// TestRefreshAccessTokenNoRefreshToken tests RefreshAccessToken when no refresh token exists
func TestRefreshAccessTokenNoRefreshToken(t *testing.T) {
	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Setup mock config (RefreshAccessToken calls DefaultOAuthConfig)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("https://login.salesforce.com/services/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	// Test refresh without refresh token
	err := RefreshAccessToken()
	if err == nil {
		t.Error("RefreshAccessToken() should return error when no refresh token exists")
	}

	if err.Error() != "no refresh token available" {
		t.Errorf("Error = %v, want 'no refresh token available'", err)
	}
}

// TestRefreshAccessTokenExpiredRefreshToken tests RefreshAccessToken when refresh token is expired
func TestRefreshAccessTokenExpiredRefreshToken(t *testing.T) {
	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Setup mock config (RefreshAccessToken calls DefaultOAuthConfig)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("https://login.salesforce.com/services/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	// Create auth data with expired refresh token (31 days ago)
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Manually set RefreshTokenLastUsed to 31 days ago
	authData, err := readAuthData()
	if err != nil {
		t.Fatalf("readAuthData() error = %v", err)
	}
	authData.RefreshTokenLastUsed = now.Add(-31 * 24 * time.Hour)
	if err := writeAuthData(authData); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Test refresh - should fail due to expired refresh token
	err = RefreshAccessToken()
	if err == nil {
		t.Error("RefreshAccessToken() should return error when refresh token is expired")
	}

	// Verify auth was deleted
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth != nil {
		t.Error("Auth should be deleted after refresh token expiration")
	}
}

// setupMockKeyring gives a test a fresh in-memory keyring and discards it afterwards.
// The provider is process-wide, so tests using this helper must not run in parallel.
func setupMockKeyring(t *testing.T) {
	t.Helper()
	keyring.MockInit()
	t.Cleanup(keyring.MockInit)
}

// Helper functions for test setup
func setupTestAuthStorage(t *testing.T) (*gomock.Controller, *mockUtil.MockUtilAPI) {
	// Setup test storage paths
	t.Helper()
	tempDir := slttestlib.TempDir(t)
	authJSONPath = filepath.Join(tempDir, "auth.json")
	lockFilePath = filepath.Join(tempDir, "auth.lock")

	// GetAuth is cached at package scope; drop stale entries from prior tests.
	ClearAuthCache()
	t.Cleanup(ClearAuthCache)

	// Setup gomock
	ctrl := gomock.NewController(t)

	// Setup mock util API
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().Return(tempDir).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexLock(gomock.Any()).Return(func() {}, nil).AnyTimes()
	mockUtilAPI.EXPECT().FileMutexUnlock(gomock.Any(), gomock.Any()).AnyTimes()
	utilAPI = mockUtilAPI

	return ctrl, mockUtilAPI
}

func cleanupTestAuthStorage(t *testing.T) {
	t.Helper()
	// Cleanup is automatic with slttestlib.TempDir(t)
}

// tokenFromMap builds a *TokenResponse from the old map[string]interface{}
// shape that these tests were written against. It goes through
// JSON-encode/decode so the flexible issued_at parsing in
// TokenResponse.UnmarshalJSON is exercised, which is where that logic now
// lives (it used to be inline in SaveAuth).
func tokenFromMap(m map[string]interface{}) *TokenResponse {
	b, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	var t TokenResponse
	if err := json.Unmarshal(b, &t); err != nil {
		panic(err)
	}
	return &t
}

// userFromMap mirrors the previous map[string]string user_info shape used by
// tests. Returns nil when the map is nil so callers can test the
// "no user info" path.
func userFromMap(m map[string]string) *UserInfo {
	if m == nil {
		return nil
	}
	return &UserInfo{
		UserID:    m["user_id"],
		Email:     m["email"],
		FirstName: m["given_name"],
		LastName:  m["family_name"],
	}
}

func TestIsKeyringNotFound(t *testing.T) {
	if isKeyringNotFound(nil) {
		t.Error("nil should not match")
	}
	if !isKeyringNotFound(keyring.ErrNotFound) {
		t.Error("keyring.ErrNotFound should match")
	}
	if !isKeyringNotFound(errors.New("secret not found in keyring")) {
		t.Error("legacy string should match")
	}
	if !isKeyringNotFound(errors.New("The specified item could not be found in the keyring")) {
		t.Error("legacy windows string should match")
	}
	if isKeyringNotFound(errors.New("other")) {
		t.Error("unrelated errors must not match")
	}
}

func TestIsRefreshTokenExpiredEphemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})

	expired, err := IsRefreshTokenExpired()
	if err != nil {
		t.Fatalf("IsRefreshTokenExpired() error = %v", err)
	}
	if expired {
		t.Error("ephemeral session should never report refresh-token expiration")
	}
}

func TestSaveAuthNilTokenReturnsError(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	if err := SaveAuth(nil, nil); err == nil {
		t.Fatal("expected error for nil token")
	}
}

func TestDeleteAuthNoFile(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	if authJSONPath != "" {
		_ = os.Remove(authJSONPath)
	}
	if err := DeleteAuth(); err != nil {
		t.Fatalf("DeleteAuth() on missing file should succeed, got %v", err)
	}
}

func TestSaveAuthClearsRefreshWhenOmitted(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	first := &TokenResponse{AccessToken: "a1", RefreshToken: "r1", TokenType: "Bearer", IssuedAt: time.Now().UnixMilli()}
	if err := SaveAuth(first, &UserInfo{UserID: "u", Email: "e"}); err != nil {
		t.Fatalf("SaveAuth #1: %v", err)
	}

	second := &TokenResponse{AccessToken: "a2", TokenType: "Bearer", IssuedAt: time.Now().UnixMilli()}
	if err := SaveAuth(second, &UserInfo{UserID: "u", Email: "e"}); err != nil {
		t.Fatalf("SaveAuth #2: %v", err)
	}

	got, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth: %v", err)
	}
	if got == nil || got.Token == nil {
		t.Fatal("expected token")
	}
	if got.Token.RefreshToken != "" {
		t.Errorf("expected refresh token cleared, got %q", got.Token.RefreshToken)
	}
}

func TestRefreshAccessTokenSuccessStandalone(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "refreshed",
			"refresh_token": "rt2",
			"token_type":    "Bearer",
			"issued_at":     time.Now().UnixMilli(),
			"instance_url":  server.URL,
		})
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test", nil).AnyTimes()
	setupMockKeyring(t)

	initial := &TokenResponse{
		AccessToken: "old", RefreshToken: "rt1", TokenType: "Bearer",
		IssuedAt: time.Now().Add(-1 * time.Hour).UnixMilli(), InstanceURL: server.URL,
	}
	if err := SaveAuth(initial, &UserInfo{UserID: "u", Email: "e"}); err != nil {
		t.Fatalf("SaveAuth: %v", err)
	}

	if err := RefreshAccessToken(); err != nil {
		t.Fatalf("RefreshAccessToken: %v", err)
	}

	got, _ := GetAuth()
	if got == nil || got.Token == nil || got.Token.AccessToken != "refreshed" {
		t.Fatalf("expected refreshed access token, got %+v", got.Token)
	}
}
