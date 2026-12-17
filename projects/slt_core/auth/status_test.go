/*******************************************************************************
 * @file
 * @brief Tests session status and refresh of expired access tokens.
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
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/zalando/go-keyring"
)

// TestCheckAuthStatusNotAuthenticated tests auth status when not authenticated
func TestCheckAuthStatusNotAuthenticated(t *testing.T) {
	// Setup
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Test
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	if status.Authenticated {
		t.Error("Authenticated should be false when no auth data exists")
	}

	if status.UserInfo != nil {
		t.Error("UserInfo should be nil when not authenticated")
	}
}

// TestCheckAuthStatusAuthenticated tests auth status when authenticated with valid token
func TestCheckAuthStatusAuthenticated(t *testing.T) {
	// Setup
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create auth data with valid token (issued 30 minutes ago, expires in 1.5 hours)
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
		"instance_url":  "https://na1.salesforce.com",
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	if !status.Authenticated {
		t.Error("Authenticated should be true with valid token")
	}

	if status.UserInfo == nil {
		t.Fatal("UserInfo should not be nil when authenticated")
	}

	if status.UserInfo.UserID != "test_user" {
		t.Errorf("UserID = %v, want test_user", status.UserInfo.UserID)
	}
}

// TestCheckAuthStatusExpiredToken tests auth status when token is expired
func TestCheckAuthStatusExpiredToken(t *testing.T) {
	// Setup
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create auth data with expired token (issued 3 hours ago, expired 1 hour ago)
	now := time.Now()
	issuedAt := now.Add(-3 * time.Hour)

	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "", // No refresh token, so auth should be deleted
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
		"instance_url":  "https://na1.salesforce.com",
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	// Token should be expired and deleted (no refresh token available)
	if status.Authenticated {
		t.Error("Authenticated should be false with expired token and no refresh token")
	}

	if status.UserInfo != nil {
		t.Error("UserInfo should be nil after auth deletion")
	}
}

// TestCheckAuthStatusRefreshTokenExpired tests auth status when refresh token is expired
func TestCheckAuthStatusRefreshTokenExpired(t *testing.T) {
	// Setup
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create auth data with expired refresh token (last used 31 days ago)
	now := time.Now()
	issuedAt := now.Add(-1 * time.Hour) // Token itself is valid

	authData := &AuthData{
		TokenType:            "Bearer",
		IssuedAt:             issuedAt.UnixMilli(),
		InstanceURL:          "https://na1.salesforce.com",
		RefreshTokenLastUsed: now.Add(-31 * 24 * time.Hour), // 31 days ago
		UserID:               "test_user",
		Email:                "test@example.com",
	}

	if err := writeAuthData(authData); err != nil {
		t.Fatalf("writeAuthData() error = %v", err)
	}

	// Store tokens in mock keyring
	if err := keyring.Set(keyringService, keyringUserAccessToken, "test_access_token"); err != nil {
		t.Fatal(err)
	}
	if err := keyring.Set(keyringService, keyringUserRefreshToken, "test_refresh_token"); err != nil {
		t.Fatal(err)
	}

	// Test
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	// Refresh token expired due to inactivity, auth should be deleted
	if status.Authenticated {
		t.Error("Authenticated should be false with expired refresh token")
	}

	if status.UserInfo != nil {
		t.Error("UserInfo should be nil after auth deletion")
	}
	if _, err := os.Stat(authJSONPath); !os.IsNotExist(err) {
		t.Errorf("auth.json should be deleted after refresh token expiration, stat error = %v", err)
	}
}

// TestCheckAuthStatusNoUserInfo tests auth status when token exists but no user info
func TestCheckAuthStatusNoUserInfo(t *testing.T) {
	// Setup
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create auth data with token but no user info
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
		"instance_url":  "https://na1.salesforce.com",
	}

	// Save without user info
	if err := SaveAuth(tokenFromMap(tokenData), nil); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	// Should not be authenticated without user info
	if status.Authenticated {
		t.Error("Authenticated should be false without user info")
	}

	if status.UserInfo != nil {
		t.Error("UserInfo should be nil")
	}
}

// TestCheckAuthStatusTokenRefreshSuccess tests CheckAuthStatus with successful token refresh
func TestCheckAuthStatusTokenRefreshSuccess(t *testing.T) {
	// Setup mock server for token refresh
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/oauth2/token") {
			// Token refresh endpoint
			response := map[string]interface{}{
				"access_token": "new_access_token",
				"token_type":   "Bearer",
				"issued_at":    time.Now().UnixMilli(),
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Setup mock config
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	// Create auth data with expired token (issued 3 hours ago)
	now := time.Now()
	issuedAt := now.Add(-3 * time.Hour)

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

	// Test - should refresh token and return authenticated
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	if !status.Authenticated {
		t.Error("Authenticated should be true after successful token refresh")
	}

	if status.UserInfo == nil {
		t.Error("UserInfo should not be nil after successful refresh")
	}
}

// TestCheckAuthStatusTokenCloseToExpiring tests proactive token refresh
func TestCheckAuthStatusTokenCloseToExpiring(t *testing.T) {
	// Setup mock server for token refresh
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/oauth2/token") {
			// Token refresh endpoint
			response := map[string]interface{}{
				"access_token": "new_access_token",
				"token_type":   "Bearer",
				"issued_at":    time.Now().UnixMilli(),
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Setup mock config
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	// Create auth data with token close to expiring (issued 1h 56m ago, expires in 4 minutes)
	now := time.Now()
	issuedAt := now.Add(-1*time.Hour - 56*time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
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

	// Test - should proactively refresh token
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	if !status.Authenticated {
		t.Error("Authenticated should be true after proactive refresh")
	}
}

// TestCheckAuthStatusTokenCloseToExpiringRefreshFails tests when proactive refresh fails
func TestCheckAuthStatusTokenCloseToExpiringRefreshFails(t *testing.T) {
	// Setup mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/oauth2/token") {
			// Token refresh endpoint - return error
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
		}
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Setup mock config
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	// Create auth data with token close to expiring
	now := time.Now()
	issuedAt := now.Add(-1*time.Hour - 56*time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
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

	// Test - should continue with existing token even if refresh fails
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	// Token is still valid, so should be authenticated
	if !status.Authenticated {
		t.Error("Authenticated should be true (token still valid even if refresh failed)")
	}
}

// TestCheckAuthStatusTokenNoIssuedAt tests CheckAuthStatus when token has no IssuedAt
func TestCheckAuthStatusTokenNoIssuedAt(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create auth data with token but no IssuedAt
	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		// No issued_at
		"instance_url": "https://na1.salesforce.com",
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test - should skip expiration check and return authenticated
	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("CheckAuthStatus() returned nil")
	}

	if !status.Authenticated {
		t.Error("Authenticated should be true when token has no IssuedAt")
	}
}

func TestTokenExpiration_ZeroCases(t *testing.T) {
	if !tokenExpiration(nil).IsZero() {
		t.Error("nil token -> zero time")
	}
	if !tokenExpiration(&Token{IssuedAt: 0}).IsZero() {
		t.Error("IssuedAt=0 -> zero time")
	}
	exp := tokenExpiration(&Token{IssuedAt: 1_700_000_000_000})
	if exp.IsZero() {
		t.Error("positive IssuedAt -> non-zero expiration")
	}
}

func TestIsTokenFullyExpired(t *testing.T) {
	if isTokenFullyExpired(nil) {
		t.Error("nil token should not be considered expired")
	}
	if isTokenFullyExpired(&Token{IssuedAt: 0}) {
		t.Error("IssuedAt=0 should not be considered expired")
	}
	past := time.Now().Add(-3 * time.Hour).UnixMilli()
	if !isTokenFullyExpired(&Token{IssuedAt: past}) {
		t.Error("issued 3h ago should be expired (2h lifetime)")
	}
	if isTokenFullyExpired(&Token{IssuedAt: time.Now().UnixMilli()}) {
		t.Error("fresh token should not be expired")
	}
}

func TestEnsureEphemeralValid_Branches(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	if err := ensureEphemeralValid(); err != nil {
		t.Fatalf("no-session case errored: %v", err)
	}

	setEphemeralAuth(&Auth{Token: &Token{
		AccessToken: "x",
		IssuedAt:    time.Now().UnixMilli(),
	}})
	if err := ensureEphemeralValid(); err != nil {
		t.Fatalf("fresh-token case errored: %v", err)
	}

	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})
	if err := ensureEphemeralValid(); err != nil {
		t.Fatalf("no-issued_at case errored: %v", err)
	}
}

func TestStatus_EphemeralNoToken(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	setEphemeralAuth(&Auth{Token: nil})
	status, err := Status()
	if err != nil {
		t.Fatalf("Status() error: %v", err)
	}
	if !status.Ephemeral || status.Authenticated {
		t.Fatalf("expected ephemeral=true, authenticated=false, got %+v", status)
	}
}

func TestPruneIfExpired_Ephemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})

	pruned, err := PruneIfExpired()
	if err != nil || pruned {
		t.Fatalf("ephemeral PruneIfExpired should be no-op, got pruned=%v err=%v", pruned, err)
	}
}

func TestCheckAuthStatus_ExpiredRefreshTokenPrunes(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	tok := &TokenResponse{
		AccessToken: "x", RefreshToken: "y", TokenType: "Bearer",
		IssuedAt: time.Now().UnixMilli(),
	}
	if err := SaveAuth(tok, &UserInfo{UserID: "u", Email: "e"}); err != nil {
		t.Fatalf("SaveAuth: %v", err)
	}

	data, err := readAuthData()
	if err != nil {
		t.Fatalf("readAuthData: %v", err)
	}
	data.RefreshTokenLastUsed = time.Now().Add(-31 * 24 * time.Hour)
	if err := writeAuthData(data); err != nil {
		t.Fatalf("writeAuthData: %v", err)
	}

	status, err := CheckAuthStatus()
	if err != nil {
		t.Fatalf("CheckAuthStatus: %v", err)
	}
	if status.Authenticated {
		t.Fatal("expected unauthenticated after 30-day inactivity")
	}
	got, _ := GetAuth()
	if got != nil {
		t.Fatalf("expected auth pruned, got %+v", got)
	}
}

// TestGetAccessToken_NoSessionReturnsEmpty: with neither persisted nor
// ephemeral auth, GetAccessToken must downgrade to ("", nil) so callers can
// treat the anonymous case as "skip remote-auth steps".
func TestGetAccessToken_NoSessionReturnsEmpty(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	ClearEphemeralSession()

	tok, err := GetAccessToken()
	assert.NoError(t, err)
	assert.Empty(t, tok)
}

// TestGetAccessToken_EphemeralReturnsToken: an ephemeral session whose
// access token has not expired must surface that token directly without
// triggering a refresh.
func TestGetAccessToken_EphemeralReturnsToken(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	defer ClearEphemeralSession()

	// 30 minutes ago: still well within the 2h lifetime, so no refresh fires.
	issuedAt := time.Now().Add(-30 * time.Minute).UnixMilli()
	setEphemeralAuth(&Auth{Token: &Token{
		AccessToken: "ephemeral-secret",
		IssuedAt:    issuedAt,
	}})

	tok, err := GetAccessToken()
	assert.NoError(t, err)
	assert.Equal(t, "ephemeral-secret", tok)
}

// TestGetAccessToken_EphemeralWithoutIssuedAtSkipsRefresh: when IssuedAt is
// zero, EnsureValidAccessToken does not attempt a refresh (no expiry to
// compute) and the token flows through unchanged.
func TestGetAccessToken_EphemeralWithoutIssuedAtSkipsRefresh(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	defer ClearEphemeralSession()

	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "no-issuedat"}})

	tok, err := GetAccessToken()
	assert.NoError(t, err)
	assert.Equal(t, "no-issuedat", tok)
}
