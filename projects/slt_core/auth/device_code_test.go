/*******************************************************************************
 * @file
 * @brief Tests device authorization codes, verification URLs, and token polling.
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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	mockUtil "slt/slt_libs/mocks/util"
)

// TestGetVerificationURLWithUserCode tests URL generation with user code parameter
func TestGetVerificationURLWithUserCode(t *testing.T) {
	tests := []struct {
		name            string
		verificationURI string
		userCode        string
		expected        string
	}{
		{
			name:            "basic URL",
			verificationURI: "https://login.salesforce.com/setup/connect",
			userCode:        "ABCD-EFGH",
			expected:        "https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH",
		},
		{
			name:            "URL with existing query parameters",
			verificationURI: "https://login.salesforce.com/setup/connect?foo=bar",
			userCode:        "ABCD-EFGH",
			expected:        "https://login.salesforce.com/setup/connect?foo=bar&user_code=ABCD-EFGH",
		},
		{
			name:            "user code with special characters",
			verificationURI: "https://login.salesforce.com/setup/connect",
			userCode:        "ABC+DEF",
			expected:        "https://login.salesforce.com/setup/connect?user_code=ABC%2BDEF",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetVerificationURLWithUserCode(tt.verificationURI, tt.userCode)
			if result != tt.expected {
				t.Errorf("GetVerificationURLWithUserCode() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestFetchDeviceCode tests fetching a device code from the OAuth server
func TestFetchDeviceCode(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/oauth2/token") {
			t.Errorf("Unexpected URL path: %s", r.URL.Path)
		}

		// Check content type
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/x-www-form-urlencoded" {
			t.Errorf("Expected Content-Type application/x-www-form-urlencoded, got %s", contentType)
		}

		// Return mock device code response
		response := DeviceCodeResponse{
			UserCode:        "ABCD-EFGH",
			DeviceCode:      "test_device_code_123",
			Interval:        5,
			VerificationUri: "https://login.salesforce.com/setup/connect",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock config with test server URL
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()
	utilAPI = mockUtilAPI

	// Test
	deviceCode, err := FetchDeviceCode()
	if err != nil {
		t.Fatalf("FetchDeviceCode() error = %v", err)
	}

	if deviceCode == nil {
		t.Fatal("FetchDeviceCode() returned nil")
	}

	// Verify response
	if deviceCode.UserCode != "ABCD-EFGH" {
		t.Errorf("UserCode = %v, want ABCD-EFGH", deviceCode.UserCode)
	}
	if deviceCode.DeviceCode != "test_device_code_123" {
		t.Errorf("DeviceCode = %v, want test_device_code_123", deviceCode.DeviceCode)
	}
	if deviceCode.Interval != 5 {
		t.Errorf("Interval = %v, want 5", deviceCode.Interval)
	}
}

// TestFetchDeviceCodeError tests error handling when device code request fails
func TestFetchDeviceCodeError(t *testing.T) {
	// Setup mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid_client"}`))
	}))
	defer server.Close()

	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock config with test server URL
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()
	utilAPI = mockUtilAPI

	// Test
	_, err := FetchDeviceCode()
	if err == nil {
		t.Error("FetchDeviceCode() should return error for failed request")
	}
}

// TestGetToken tests getting a token using device code
func TestGetToken(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return mock token response
		response := map[string]interface{}{
			"access_token": "test_access_token",
			"token_type":   "Bearer",
			"issued_at":    "1640000000000",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock config with test server URL
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()
	utilAPI = mockUtilAPI

	// Test
	tokenResp, statusCode, err := GetToken("test_device_code")
	if err != nil {
		t.Fatalf("GetToken() error = %v", err)
	}

	if statusCode != http.StatusOK {
		t.Errorf("StatusCode = %v, want %v", statusCode, http.StatusOK)
	}

	if tokenResp["access_token"] != "test_access_token" {
		t.Errorf("access_token = %v, want test_access_token", tokenResp["access_token"])
	}
}

// TestGetTokenAuthorizationPending tests getting a token when authorization is pending
func TestGetTokenAuthorizationPending(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		response := map[string]interface{}{
			"error": "authorization_pending",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock config with test server URL
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()
	utilAPI = mockUtilAPI

	// Test
	tokenResp, statusCode, err := GetToken("test_device_code")
	if err != nil {
		t.Fatalf("GetToken() error = %v", err)
	}

	if statusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %v, want %v", statusCode, http.StatusBadRequest)
	}

	if tokenResp["error"] != "authorization_pending" {
		t.Errorf("error = %v, want authorization_pending", tokenResp["error"])
	}
}

// TestGetUserInfo tests fetching user info with an access token
func TestGetUserInfo(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify Authorization header
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			t.Errorf("Expected Bearer token, got: %s", authHeader)
		}

		// Return mock user info
		response := UserInfo{
			UserID:    "005xx000001SwiU",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock config with test server URL
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()
	utilAPI = mockUtilAPI

	// Test
	userInfo, err := GetUserInfo("test_access_token")
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}

	if userInfo == nil {
		t.Fatal("GetUserInfo() returned nil")
	}

	// Verify user info
	if userInfo.UserID != "005xx000001SwiU" {
		t.Errorf("UserID = %v, want 005xx000001SwiU", userInfo.UserID)
	}
	if userInfo.Email != "test@example.com" {
		t.Errorf("Email = %v, want test@example.com", userInfo.Email)
	}
	if userInfo.FirstName != "Test" {
		t.Errorf("FirstName = %v, want Test", userInfo.FirstName)
	}
	if userInfo.LastName != "User" {
		t.Errorf("LastName = %v, want User", userInfo.LastName)
	}
}

// TestGetUserInfoError tests error handling when user info request fails
func TestGetUserInfoError(t *testing.T) {
	// Setup mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid_token"}`))
	}))
	defer server.Close()

	// Setup gomock
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mock config with test server URL
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()
	utilAPI = mockUtilAPI

	// Test
	_, err := GetUserInfo("invalid_token")
	if err == nil {
		t.Error("GetUserInfo() should return error for failed request")
	}
}

// TestGetVerificationURLWithUserCodeInvalidURL tests GetVerificationURLWithUserCode with invalid URL
func TestGetVerificationURLWithUserCodeInvalidURL(t *testing.T) {
	// Test with invalid URL (should fallback to original)
	invalidURL := "://invalid-url"
	result := GetVerificationURLWithUserCode(invalidURL, "ABCD-EFGH")
	if result != invalidURL {
		t.Errorf("GetVerificationURLWithUserCode() = %v, want %v (fallback to original)", result, invalidURL)
	}
}

// TestLoginWithDeviceCodeUserInfoError tests LoginWithDeviceCode when user info fetch fails
func TestLoginWithDeviceCodeUserInfoError(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/oauth2/token") {
			// Token endpoint - return success
			response := map[string]interface{}{
				"access_token": "test_access_token",
				"token_type":   "Bearer",
				"issued_at":    time.Now().UnixMilli(),
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		} else if strings.Contains(r.URL.Path, "/oauth2/userinfo") {
			// UserInfo endpoint - return error
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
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

	deviceCodeResp := &DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	// Test - should save token even if user info fails
	var callbackMessages []string
	callback := func(msg string) {
		callbackMessages = append(callbackMessages, msg)
	}

	_, err := LoginWithDeviceCode(deviceCodeResp, callback)
	if err == nil {
		t.Error("LoginWithDeviceCode() should return error when user info fetch fails")
	}

	// Verify token was saved despite user info error
	auth, err := GetAuth()
	if err != nil {
		t.Fatalf("GetAuth() error = %v", err)
	}

	if auth == nil || auth.Token == nil {
		t.Error("Token should be saved even if user info fetch fails")
	}
}

// TestPollForTokenWithIntervalZero tests PollForToken with interval 0 (should use default)
func TestPollForTokenWithIntervalZero(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return success immediately
		response := map[string]interface{}{
			"access_token": "test_access_token",
			"token_type":   "Bearer",
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Setup mock config
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	deviceCodeResp := &DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        0, // Zero interval should use default
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	// Test
	tokenResp, err := PollForToken(deviceCodeResp, nil)
	if err != nil {
		t.Fatalf("PollForToken() error = %v", err)
	}

	if tokenResp.AccessToken != "test_access_token" {
		t.Errorf("access_token = %v, want test_access_token", tokenResp.AccessToken)
	}
}

// TestPollForTokenWithOtherError tests PollForToken with non-authorization_pending error
func TestPollForTokenWithOtherError(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return error (not authorization_pending)
		response := map[string]interface{}{
			"error": "invalid_grant",
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Setup mock config
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	deviceCodeResp := &DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	// Test - should return error
	_, err := PollForToken(deviceCodeResp, nil)
	if err == nil {
		t.Error("PollForToken() should return error for invalid_grant")
	}
}

// TestPollForTokenWithUnexpectedResponse tests PollForToken with unexpected response
func TestPollForTokenWithUnexpectedResponse(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return unexpected response (no error field, not OK)
		response := map[string]interface{}{
			"unexpected": "response",
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Setup mock config
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	deviceCodeResp := &DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	// Test - should return error
	_, err := PollForToken(deviceCodeResp, nil)
	if err == nil {
		t.Error("PollForToken() should return error for unexpected response")
	}
}

// TestLoginWithDeviceCodeNoAccessToken tests LoginWithDeviceCode when token response has no access_token
func TestLoginWithDeviceCodeNoAccessToken(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return token response without access_token
		response := map[string]interface{}{
			"token_type": "Bearer",
			// No access_token
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Setup mock config
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()

	deviceCodeResp := &DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	// Test - should return error
	_, err := LoginWithDeviceCode(deviceCodeResp, nil)
	if err == nil {
		t.Error("LoginWithDeviceCode() should return error when no access_token in response")
	}
}

// TestLoginWithDeviceCodeSuccessWithCallback tests LoginWithDeviceCode with callback and IsValidUser success
func TestLoginWithDeviceCodeSuccessWithCallback(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/oauth2/token") {
			// Token endpoint - return success
			response := map[string]interface{}{
				"access_token": "test_access_token",
				"token_type":   "Bearer",
				"issued_at":    time.Now().UnixMilli(),
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		} else if strings.Contains(r.URL.Path, "/oauth2/userinfo") {
			// UserInfo endpoint - return success
			response := map[string]interface{}{
				"user_id":     "test_user",
				"email":       "test@example.com",
				"given_name":  "Test",
				"family_name": "User",
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		} else if strings.Contains(r.URL.Path, "/isValidUser") {
			// IsValidUser endpoint - return success
			response := map[string]interface{}{
				"valid": true,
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

	deviceCodeResp := &DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	// Track callback messages
	var callbackMessages []string
	callback := func(msg string) {
		callbackMessages = append(callbackMessages, msg)
	}

	// Test - should succeed with callback
	result, err := LoginWithDeviceCode(deviceCodeResp, callback)
	if err != nil {
		t.Fatalf("LoginWithDeviceCode() error = %v", err)
	}

	if result == nil {
		t.Fatal("LoginWithDeviceCode() should return result")
	}

	if result.UserInfo == nil {
		t.Error("UserInfo should not be nil")
	}

	// Verify callback was called
	if len(callbackMessages) == 0 {
		t.Error("Callback should have been called")
	}

	// Check for expected callback messages
	foundVisit := false
	foundCode := false
	foundWaiting := false
	foundSuccess := false
	for _, msg := range callbackMessages {
		if strings.Contains(msg, "Visit:") {
			foundVisit = true
		}
		if strings.Contains(msg, "Enter code:") {
			foundCode = true
		}
		if strings.Contains(msg, "Waiting for authorization") {
			foundWaiting = true
		}
		if strings.Contains(msg, "Successfully logged in") {
			foundSuccess = true
		}
	}

	if !foundVisit {
		t.Error("Expected callback message with 'Visit:'")
	}
	if !foundCode {
		t.Error("Expected callback message with 'Enter code:'")
	}
	if !foundWaiting {
		t.Error("Expected callback message with 'Waiting for authorization'")
	}
	if !foundSuccess {
		t.Error("Expected callback message with 'Successfully logged in'")
	}
}

// TestLoginWithDeviceCodeWithIsValidUserError tests LoginWithDeviceCode when IsValidUser returns error (warning path)
func TestLoginWithDeviceCodeWithIsValidUserError(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/oauth2/token") {
			// Token endpoint - return success
			response := map[string]interface{}{
				"access_token": "test_access_token",
				"token_type":   "Bearer",
				"issued_at":    time.Now().UnixMilli(),
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		} else if strings.Contains(r.URL.Path, "/oauth2/userinfo") {
			// UserInfo endpoint - return success
			response := map[string]interface{}{
				"user_id":     "test_user",
				"email":       "test@example.com",
				"given_name":  "Test",
				"family_name": "User",
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		} else if strings.Contains(r.URL.Path, "/isValidUser") {
			// IsValidUser endpoint - return error
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "internal error"})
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

	deviceCodeResp := &DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		DeviceCode:      "test_device_code",
		Interval:        5,
		VerificationUri: "https://login.salesforce.com/setup/connect",
	}

	// Test - should succeed even if IsValidUser fails (just logs warning)
	result, err := LoginWithDeviceCode(deviceCodeResp, nil)
	if err != nil {
		t.Fatalf("LoginWithDeviceCode() should succeed even if IsValidUser fails: %v", err)
	}

	if result == nil {
		t.Fatal("LoginWithDeviceCode() should return result")
	}

	if result.UserInfo == nil {
		t.Error("UserInfo should not be nil")
	}
}

func TestFetchDeviceCode_ConfigError(t *testing.T) {
	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("", fmt.Errorf("boom")).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("", nil).AnyTimes()

	if _, err := FetchDeviceCode(); err == nil {
		t.Fatal("expected config error")
	}
}

func TestFetchDeviceCode_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("not-json"))
	}))
	defer server.Close()
	defer setOAuthBaseURL(t, server.URL)()

	if _, err := FetchDeviceCode(); err == nil || !strings.Contains(err.Error(), "parse") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func TestPollForToken_ConfigError(t *testing.T) {
	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("", fmt.Errorf("boom")).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("x", nil).AnyTimes()

	_, err := PollForToken(&DeviceCodeResponse{Interval: 0}, nil)
	if err == nil {
		t.Fatal("expected config error")
	}
}

func TestPollForToken_AuthorizationPendingThenSuccess(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "a",
			"refresh_token": "r",
			"token_type":    "Bearer",
			"issued_at":     time.Now().UnixMilli(),
		})
	}))
	defer server.Close()
	defer setOAuthBaseURL(t, server.URL)()

	resp, err := PollForToken(&DeviceCodeResponse{DeviceCode: "dc", Interval: 0}, nil)
	if err != nil {
		t.Fatalf("PollForToken() error = %v", err)
	}
	if resp.AccessToken != "a" {
		t.Fatalf("got %q, want a", resp.AccessToken)
	}
	if calls < 2 {
		t.Fatalf("expected at least 2 poll attempts, got %d", calls)
	}
}

func TestGetToken_ConfigError(t *testing.T) {
	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("", fmt.Errorf("boom")).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("", nil).AnyTimes()

	if _, _, err := GetToken("dc"); err == nil {
		t.Fatal("expected config error")
	}
}

func TestGetToken_MapShape(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "a",
			"refresh_token": "r",
			"token_type":    "Bearer",
			"issued_at":     time.Now().UnixMilli(),
		})
	}))
	defer server.Close()
	defer setOAuthBaseURL(t, server.URL)()

	m, status, err := GetToken("dc")
	if err != nil {
		t.Fatalf("GetToken() error = %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if m["access_token"] != "a" {
		t.Fatalf("map missing access_token: %+v", m)
	}
}

func TestGetUserInfo_ConfigError(t *testing.T) {
	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return("", fmt.Errorf("boom")).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("", nil).AnyTimes()

	if _, err := GetUserInfo("tok"); err == nil {
		t.Fatal("expected config error")
	}
}

func TestGetUserInfo_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("not-json"))
	}))
	defer server.Close()
	defer setOAuthBaseURL(t, server.URL)()

	if _, err := GetUserInfo("tok"); err == nil || !strings.Contains(err.Error(), "parse") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func TestCompleteDeviceCodeLogin_MissingAccessToken(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"token_type": "Bearer",
			"issued_at":  time.Now().UnixMilli(),
		})
	}))
	defer server.Close()
	defer setOAuthBaseURL(t, server.URL)()

	_, err := CompleteDeviceCodeLogin(&DeviceCodeResponse{DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://x"}, nil)
	if err == nil || !strings.Contains(err.Error(), "access_token") {
		t.Fatalf("expected missing-access-token error, got %v", err)
	}
}

func TestCompleteDeviceCodeLogin_UserInfoFailurePartialResult(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/oauth2/token"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token":  "a",
				"refresh_token": "r",
				"token_type":    "Bearer",
				"issued_at":     time.Now().UnixMilli(),
			})
		case strings.HasSuffix(r.URL.Path, "/oauth2/userinfo"):
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	defer setOAuthBaseURL(t, server.URL)()

	res, err := CompleteDeviceCodeLogin(&DeviceCodeResponse{DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://x"}, nil)
	if err == nil {
		t.Fatal("expected userinfo error")
	}
	if res == nil || res.Token == nil || res.Token.AccessToken != "a" {
		t.Fatalf("expected partial result with token, got %+v", res)
	}
	if res.UserInfo != nil {
		t.Error("UserInfo should be nil when userinfo fails")
	}
}
