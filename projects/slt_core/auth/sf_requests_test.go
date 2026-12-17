/*******************************************************************************
 * @file
 * @brief Tests Salesforce requests for user validation, content access, and archive URLs.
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
	"strings"
	"testing"
	"time"

	"slt/slt_core/metadata"
)

// sfEnvelope builds a standard Salesforce API envelope response.
func sfEnvelope(success bool, message string, data interface{}) map[string]interface{} {
	return map[string]interface{}{
		"success":   success,
		"message":   message,
		"errorCode": nil,
		"data":      data,
	}
}

// TestIsValidUser tests the IsValidUser function
func TestIsValidUser(t *testing.T) {
	// Setup mock Salesforce server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request path
		if !strings.Contains(r.URL.Path, "/services/apexrest/studio/v1/isValidUser") {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}

		// Verify method
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		// Verify Authorization header
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			t.Errorf("Expected Bearer token, got: %s", authHeader)
		}

		// Return mock response with standard envelope
		response := sfEnvelope(true, "User is valid", map[string]interface{}{
			"isValid": true,
		})
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup test environment
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create valid auth data
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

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

	// Test
	result, err := IsValidUser()
	if err != nil {
		t.Fatalf("IsValidUser() error = %v", err)
	}

	if result == nil {
		t.Fatal("IsValidUser() returned nil")
	}

	if !result.Success {
		t.Error("Expected Success=true")
	}

	if result.Message != "User is valid" {
		t.Errorf("Expected Message='User is valid', got %q", result.Message)
	}

	if !result.Data.IsValid {
		t.Error("Expected data.IsValid=true")
	}
}

// TestIsValidUserNotAuthenticated tests IsValidUser when not authenticated
func TestIsValidUserNotAuthenticated(t *testing.T) {
	// Setup test environment with no auth
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Test - should fail with not authenticated error
	_, err := IsValidUser()
	if err == nil {
		t.Error("IsValidUser() should return error when not authenticated")
	}
	if !strings.Contains(err.Error(), "not authenticated") {
		t.Errorf("Expected 'not authenticated' error, got: %v", err)
	}
}

// TestIsValidUserServerError tests IsValidUser when server returns error
func TestIsValidUserServerError(t *testing.T) {
	errCode := "INVALID_REQUEST"
	// Setup mock server that returns error envelope
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		response := map[string]interface{}{
			"success":   false,
			"message":   "Invalid request",
			"errorCode": errCode,
			"data":      nil,
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup test environment
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create valid auth data
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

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

	// Test - should return error because success=false
	_, err := IsValidUser()
	if err == nil {
		t.Fatal("IsValidUser() should return error for failed response")
	}
	if !strings.Contains(err.Error(), "Invalid request") {
		t.Errorf("Expected error to contain 'Invalid request', got: %v", err)
	}
}

// TestIsValidated tests the IsValidated function
func TestIsValidated(t *testing.T) {
	// Setup mock Salesforce server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request path
		if !strings.Contains(r.URL.Path, "/services/apexrest/studio/v1/isValidated") {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}

		// Verify method
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		// Return mock response with standard envelope
		response := sfEnvelope(true, "User is validated", map[string]interface{}{
			"isValidated": true,
		})
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup test environment
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create valid auth data
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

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

	// Test
	result, err := IsValidated()
	if err != nil {
		t.Fatalf("IsValidated() error = %v", err)
	}

	if result == nil {
		t.Fatal("IsValidated() returned nil")
	}

	if !result.Success {
		t.Error("Expected Success=true")
	}

	if result.Message != "User is validated" {
		t.Errorf("Expected Message='User is validated', got %q", result.Message)
	}

	if !result.Data.IsValidated {
		t.Error("Expected data.IsValidated=true")
	}
}

// TestGetArchiveURLForUser tests the GetArchiveURLForUser function
func TestGetArchiveURLForUser(t *testing.T) {
	// Setup mock Salesforce server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request path
		if !strings.Contains(r.URL.Path, "/services/apexrest/studio/v1/getArchiveURLForUser") {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}

		// Verify method
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		// Verify request body contains archiveP2Links
		var reqBody map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}

		if archiveLink, ok := reqBody["archiveP2Links"].(string); !ok || archiveLink != "test-archive-link" {
			t.Errorf("Expected archiveP2Links='test-archive-link', got %v", reqBody["archiveP2Links"])
		}

		// Return mock response with standard envelope
		response := sfEnvelope(true, "OK", map[string]interface{}{
			"url": "https://example.com/archive/download",
		})
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup test environment
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create valid auth data
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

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

	// Test
	result, err := GetArchiveURLForUser("test-archive-link")
	if err != nil {
		t.Fatalf("GetArchiveURLForUser() error = %v", err)
	}

	if result == nil {
		t.Fatal("GetArchiveURLForUser() returned nil")
	}

	if !result.Success {
		t.Error("Expected Success=true")
	}

	if result.Data.URL != "https://example.com/archive/download" {
		t.Errorf("Expected data.URL='https://example.com/archive/download', got %q", result.Data.URL)
	}
}

// TestGetArchiveURLForUserNotAuthenticated tests GetArchiveURLForUser when not authenticated
func TestGetArchiveURLForUserNotAuthenticated(t *testing.T) {
	// Setup test environment with no auth
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Test - should fail with not authenticated error
	_, err := GetArchiveURLForUser("test-archive-link")
	if err == nil {
		t.Error("GetArchiveURLForUser() should return error when not authenticated")
	}
	if !strings.Contains(err.Error(), "not authenticated") {
		t.Errorf("Expected 'not authenticated' error, got: %v", err)
	}
}

// TestSFRequestsInvalidJSON tests handling of invalid JSON responses
func TestSFRequestsInvalidJSON(t *testing.T) {
	// Setup mock server that returns invalid JSON
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json {"))
	}))
	defer server.Close()

	// Setup test environment
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create valid auth data
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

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

	// Test - should return error for invalid JSON
	_, err := IsValidUser()
	if err == nil {
		t.Fatal("IsValidUser() should return error on invalid JSON")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("Expected parse error, got: %v", err)
	}
}

// TestIsValidatedWithInvalidJSON tests IsValidated when ParseJSONResponse fails
func TestIsValidatedWithInvalidJSON(t *testing.T) {
	// Setup mock server that returns invalid JSON
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/isValidated") {
			t.Errorf("Unexpected URL path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("{invalid json}")) // Invalid JSON
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create valid auth data
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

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

	// Test - should return error for invalid JSON
	_, err := IsValidated()
	if err == nil {
		t.Fatal("IsValidated() should return error on invalid JSON")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("Expected parse error, got: %v", err)
	}
}

// setupAuthForServer configures auth data pointing at the given test server.
func setupAuthForServer(t *testing.T, serverURL string) {
	t.Helper()
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)
	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
		"instance_url":  serverURL,
	}
	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}
	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}
}

func TestIsValidatedServerError(t *testing.T) {
	errCode := "VALIDATION_ERR"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   false,
			"message":   "Validation failed",
			"errorCode": errCode,
			"data":      nil,
		})
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	_, err := IsValidated()
	if err == nil {
		t.Fatal("IsValidated() should return error for failed response")
	}
	if !strings.Contains(err.Error(), "Validation failed") {
		t.Errorf("Expected error to contain 'Validation failed', got: %v", err)
	}
}

func TestGetArchiveURLForUserServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   false,
			"message":   "Access denied",
			"errorCode": "FORBIDDEN",
			"data":      nil,
		})
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	_, err := GetArchiveURLForUser("test-link")
	if err == nil {
		t.Fatal("GetArchiveURLForUser() should return error for failed response")
	}
	if !strings.Contains(err.Error(), "Access denied") {
		t.Errorf("Expected error to contain 'Access denied', got: %v", err)
	}
}

func TestGetArchiveURLForUserInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("not json"))
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	_, err := GetArchiveURLForUser("test-link")
	if err == nil {
		t.Fatal("GetArchiveURLForUser() should return error on invalid JSON")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("Expected parse error, got: %v", err)
	}
}

func TestGetUserContentAccessSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/userContentAccess") {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(sfEnvelope(true, "OK", []map[string]interface{}{
			{"name": "NDA restricted", "url": "https://restricted.example.com/manifest/"},
		}))
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	remotes, err := GetUserContentAccess()
	if err != nil {
		t.Fatalf("GetUserContentAccess() error = %v", err)
	}
	if len(remotes) != 1 {
		t.Fatalf("Expected 1 remote, got %d", len(remotes))
	}
	if remotes[0].Name != "NDA restricted" {
		t.Errorf("Expected name='NDA restricted', got %q", remotes[0].Name)
	}
	if remotes[0].URL != "https://restricted.example.com/manifest/" {
		t.Errorf("Expected url='https://restricted.example.com/manifest/', got %q", remotes[0].URL)
	}
}

func TestGetUserContentAccessHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	_, err := GetUserContentAccess()
	if err == nil {
		t.Fatal("GetUserContentAccess() should return error for HTTP 500")
	}
	if !strings.Contains(err.Error(), "returned status 500") {
		t.Errorf("Expected status 500 error, got: %v", err)
	}
}

func TestGetUserContentAccessInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("not json"))
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	_, err := GetUserContentAccess()
	if err == nil {
		t.Fatal("GetUserContentAccess() should return error on invalid JSON")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("Expected parse error, got: %v", err)
	}
}

func TestGetUserContentAccessAPIFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":   false,
			"message":   "Insufficient privileges",
			"errorCode": "INSUFFICIENT_ACCESS",
			"data":      nil,
		})
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	_, err := GetUserContentAccess()
	if err == nil {
		t.Fatal("GetUserContentAccess() should return error when success=false")
	}
	if !strings.Contains(err.Error(), "Insufficient privileges") {
		t.Errorf("Expected 'Insufficient privileges' error, got: %v", err)
	}
}

func TestGetUserContentAccessNotAuthenticated(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	_, err := GetUserContentAccess()
	if err == nil {
		t.Error("GetUserContentAccess() should return error when not authenticated")
	}
	if !strings.Contains(err.Error(), "not authenticated") {
		t.Errorf("Expected 'not authenticated' error, got: %v", err)
	}
}

func TestSFResponseErr(t *testing.T) {
	t.Run("success returns nil", func(t *testing.T) {
		r := metadata.SFResponse[metadata.IsValidUserData]{Success: true, Message: "OK"}
		if err := r.Err(); err != nil {
			t.Errorf("Expected nil error, got: %v", err)
		}
	})

	t.Run("failure with errorCode", func(t *testing.T) {
		code := "ERR_CODE"
		r := metadata.SFResponse[metadata.IsValidUserData]{Success: false, Message: "Bad", ErrorCode: &code}
		err := r.Err()
		if err == nil {
			t.Fatal("Expected error")
		}
		if !strings.Contains(err.Error(), "Bad") || !strings.Contains(err.Error(), "ERR_CODE") {
			t.Errorf("Expected message and code in error, got: %v", err)
		}
	})

	t.Run("failure without errorCode", func(t *testing.T) {
		r := metadata.SFResponse[metadata.IsValidUserData]{Success: false, Message: "Bad request"}
		err := r.Err()
		if err == nil {
			t.Fatal("Expected error")
		}
		if !strings.Contains(err.Error(), "Bad request") {
			t.Errorf("Expected message in error, got: %v", err)
		}
	})
}

func TestFetchAndSaveUserContentAccess_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(sfEnvelope(true, "OK", []map[string]interface{}{
			{"name": "Restricted", "url": "https://restricted.example.com/v6/"},
		}))
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	if err := FetchAndSaveUserContentAccess(); err != nil {
		t.Fatalf("FetchAndSaveUserContentAccess() error = %v", err)
	}

	remotes, err := GetRestrictedManifestRemotes()
	if err != nil {
		t.Fatalf("GetRestrictedManifestRemotes() error = %v", err)
	}
	if len(remotes) != 1 {
		t.Fatalf("Expected 1 remote, got %d", len(remotes))
	}
	if remotes[0].Name != "Restricted" {
		t.Errorf("Expected name='Restricted', got %q", remotes[0].Name)
	}
}

func TestFetchAndSaveUserContentAccess_EmptyRemotes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(sfEnvelope(true, "OK", []interface{}{}))
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)
	setupAuthForServer(t, server.URL)

	if err := FetchAndSaveUserContentAccess(); err != nil {
		t.Fatalf("FetchAndSaveUserContentAccess() should succeed with empty remotes, got: %v", err)
	}

	remotes, err := GetRestrictedManifestRemotes()
	if err != nil {
		t.Fatalf("GetRestrictedManifestRemotes() error = %v", err)
	}
	if len(remotes) != 0 {
		t.Errorf("Expected 0 remotes, got %d", len(remotes))
	}
}

func TestFetchAndSaveUserContentAccess_FetchError(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	err := FetchAndSaveUserContentAccess()
	if err == nil {
		t.Fatal("FetchAndSaveUserContentAccess() should return error when not authenticated")
	}
	if !strings.Contains(err.Error(), "failed to fetch") {
		t.Errorf("Expected 'failed to fetch' error, got: %v", err)
	}
}

func TestSFResponseWithTypedData(t *testing.T) {
	r := metadata.SFResponse[[]metadata.ManifestRemote]{
		Success: true,
		Message: "OK",
		Data: []metadata.ManifestRemote{
			{Name: "test", URL: "https://example.com"},
		},
	}
	if err := r.Err(); err != nil {
		t.Errorf("Expected nil error, got: %v", err)
	}
	if len(r.Data) != 1 || r.Data[0].Name != "test" {
		t.Errorf("Unexpected data: %+v", r.Data)
	}
}
