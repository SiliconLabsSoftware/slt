/*******************************************************************************
 * @file
 * @brief Tests authenticated HTTP requests to Salesforce.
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
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestSalesforceResponse_ParseJSONResponse tests parsing JSON response
func TestSalesforceResponse_ParseJSONResponse(t *testing.T) {
	// Test successful parsing
	t.Run("valid JSON", func(t *testing.T) {
		resp := &SalesforceResponse{
			StatusCode: 200,
			Body:       []byte(`{"name":"Test","value":123}`),
		}

		var result map[string]interface{}
		err := resp.ParseJSONResponse(&result)
		if err != nil {
			t.Fatalf("ParseJSONResponse() error = %v", err)
		}

		if result["name"] != "Test" {
			t.Errorf("name = %v, want Test", result["name"])
		}
		if result["value"].(float64) != 123 {
			t.Errorf("value = %v, want 123", result["value"])
		}
	})

	// Test empty body
	t.Run("empty body", func(t *testing.T) {
		resp := &SalesforceResponse{
			StatusCode: 200,
			Body:       []byte{},
		}

		var result map[string]interface{}
		err := resp.ParseJSONResponse(&result)
		if err == nil {
			t.Error("ParseJSONResponse() should return error for empty body")
		}
	})

	// Test invalid JSON
	t.Run("invalid JSON", func(t *testing.T) {
		resp := &SalesforceResponse{
			StatusCode: 200,
			Body:       []byte(`{invalid json}`),
		}

		var result map[string]interface{}
		err := resp.ParseJSONResponse(&result)
		if err == nil {
			t.Error("ParseJSONResponse() should return error for invalid JSON")
		}
	})
}

// TestSalesforceResponse_String tests converting response body to string
func TestSalesforceResponse_String(t *testing.T) {
	resp := &SalesforceResponse{
		StatusCode: 200,
		Body:       []byte("test response body"),
	}

	result := resp.String()
	if result != "test response body" {
		t.Errorf("String() = %v, want 'test response body'", result)
	}
}

// TestSalesforceResponse_IsSuccess tests success status check
func TestSalesforceResponse_IsSuccess(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"200 OK", 200, true},
		{"201 Created", 201, true},
		{"204 No Content", 204, true},
		{"299 within 2xx range", 299, true},
		{"300 Redirect", 300, false},
		{"400 Bad Request", 400, false},
		{"401 Unauthorized", 401, false},
		{"404 Not Found", 404, false},
		{"500 Internal Server Error", 500, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &SalesforceResponse{
				StatusCode: tt.statusCode,
			}

			result := resp.IsSuccess()
			if result != tt.expected {
				t.Errorf("IsSuccess() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestMakeAuthenticatedRequest tests making authenticated requests to Salesforce API
func TestMakeAuthenticatedRequest(t *testing.T) {
	// Setup mock Salesforce server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify Authorization header
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			t.Errorf("Expected Bearer token, got: %s", authHeader)
		}
		if !strings.Contains(authHeader, "test_access_token") {
			t.Errorf("Expected test_access_token in Authorization header")
		}

		// Verify Accept header
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Expected Accept: application/json")
		}

		// Return mock response
		response := map[string]interface{}{
			"id":   "123",
			"name": "Test Account",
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
		"instance_url":  server.URL, // Use test server URL
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test GET request
	t.Run("GET request", func(t *testing.T) {
		resp, err := Get("/services/data/v58.0/sobjects/Account/123", nil)
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if !resp.IsSuccess() {
			t.Errorf("Expected successful response, got status %d", resp.StatusCode)
		}

		var result map[string]interface{}
		if err := resp.ParseJSONResponse(&result); err != nil {
			t.Fatalf("ParseJSONResponse() error = %v", err)
		}

		if result["name"] != "Test Account" {
			t.Errorf("name = %v, want Test Account", result["name"])
		}
	})

	// Test POST request
	t.Run("POST request with body", func(t *testing.T) {
		body := map[string]interface{}{
			"Name": "New Account",
		}

		resp, err := Post("/services/data/v58.0/sobjects/Account", body, nil)
		if err != nil {
			t.Fatalf("Post() error = %v", err)
		}

		if !resp.IsSuccess() {
			t.Errorf("Expected successful response, got status %d", resp.StatusCode)
		}
	})
}

// TestMakeAuthenticatedRequestNotAuthenticated tests request when not authenticated
func TestMakeAuthenticatedRequestNotAuthenticated(t *testing.T) {
	// Setup test environment with no auth
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Test - should fail with not authenticated error
	_, err := Get("/services/data/v58.0/sobjects/Account/123", nil)
	if err == nil {
		t.Error("Get() should return error when not authenticated")
	}
	if !strings.Contains(err.Error(), "not authenticated") {
		t.Errorf("Expected 'not authenticated' error, got: %v", err)
	}
}

// TestMakeAuthenticatedRequestDifferentMethods tests different HTTP methods
func TestMakeAuthenticatedRequestDifferentMethods(t *testing.T) {
	// Setup mock server that tracks method
	var receivedMethod string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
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

	// Test different methods
	tests := []struct {
		name           string
		method         string
		expectedMethod string
	}{
		{"GET", "GET", "GET"},
		{"POST", "POST", "POST"},
		{"PUT", "PUT", "PUT"},
		{"PATCH", "PATCH", "PATCH"},
		{"DELETE", "DELETE", "DELETE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			receivedMethod = ""

			var err error
			switch tt.method {
			case "GET":
				_, err = Get("/test", nil)
			case "POST":
				_, err = Post("/test", map[string]string{}, nil)
			case "PUT":
				_, err = Put("/test", map[string]string{}, nil)
			case "PATCH":
				_, err = Patch("/test", map[string]string{}, nil)
			case "DELETE":
				_, err = Delete("/test", nil)
			}

			if err != nil {
				t.Fatalf("%s() error = %v", tt.method, err)
			}

			if receivedMethod != tt.expectedMethod {
				t.Errorf("Expected method %s, got %s", tt.expectedMethod, receivedMethod)
			}
		})
	}
}

// TestMakeAuthenticatedRequestWithHeaders tests custom headers
func TestMakeAuthenticatedRequestWithHeaders(t *testing.T) {
	// Setup mock server that checks for custom header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		customHeader := r.Header.Get("X-Custom-Header")
		if customHeader != "custom-value" {
			t.Errorf("Expected X-Custom-Header: custom-value, got: %s", customHeader)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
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

	// Test with custom headers
	headers := map[string]string{
		"X-Custom-Header": "custom-value",
	}

	resp, err := Get("/test", headers)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if !resp.IsSuccess() {
		t.Errorf("Expected successful response, got status %d", resp.StatusCode)
	}
}

// TestMakeAuthenticatedRequestBodyTypes tests different body types
func TestMakeAuthenticatedRequestBodyTypes(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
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

	// Test with map body (should be JSON encoded)
	t.Run("map body", func(t *testing.T) {
		body := map[string]interface{}{
			"name":  "Test",
			"value": 123,
		}

		resp, err := Post("/test", body, nil)
		if err != nil {
			t.Fatalf("Post() error = %v", err)
		}

		if !resp.IsSuccess() {
			t.Errorf("Expected successful response, got status %d", resp.StatusCode)
		}
	})

	// Test with string body
	t.Run("string body", func(t *testing.T) {
		resp, err := Post("/test", "test string body", nil)
		if err != nil {
			t.Fatalf("Post() error = %v", err)
		}

		if !resp.IsSuccess() {
			t.Errorf("Expected successful response, got status %d", resp.StatusCode)
		}
	})

	// Test with byte array body
	t.Run("byte array body", func(t *testing.T) {
		resp, err := Post("/test", []byte("test byte body"), nil)
		if err != nil {
			t.Fatalf("Post() error = %v", err)
		}

		if !resp.IsSuccess() {
			t.Errorf("Expected successful response, got status %d", resp.StatusCode)
		}
	})
}

// TestMakeAuthenticatedRequestWithIoReaderBody tests MakeAuthenticatedRequest with io.Reader body
func TestMakeAuthenticatedRequestWithIoReaderBody(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify body is read correctly
		body, _ := io.ReadAll(r.Body)
		if len(body) == 0 {
			t.Error("Expected body to be read")
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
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

	// Test with io.Reader body
	bodyReader := strings.NewReader("test body content")
	resp, err := MakeAuthenticatedRequest(SalesforceRequestOptions{
		Method: "POST",
		Path:   "/test",
		Body:   bodyReader,
	})
	if err != nil {
		t.Fatalf("MakeAuthenticatedRequest() error = %v", err)
	}

	if !resp.IsSuccess() {
		t.Errorf("Expected successful response, got status %d", resp.StatusCode)
	}
}

// TestMakeAuthenticatedRequestWithBytesBody tests MakeAuthenticatedRequest with []byte body
func TestMakeAuthenticatedRequestWithBytesBody(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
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

	// Test with []byte body
	bodyBytes := []byte("test body content")
	resp, err := MakeAuthenticatedRequest(SalesforceRequestOptions{
		Method: "POST",
		Path:   "/test",
		Body:   bodyBytes,
	})
	if err != nil {
		t.Fatalf("MakeAuthenticatedRequest() error = %v", err)
	}

	if !resp.IsSuccess() {
		t.Errorf("Expected successful response, got status %d", resp.StatusCode)
	}
}

// TestMakeAuthenticatedRequestMarshalError tests MakeAuthenticatedRequest when body marshal fails
func TestMakeAuthenticatedRequestMarshalError(t *testing.T) {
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
		"instance_url":  "https://na1.salesforce.com",
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test with body that can't be marshaled (channel can't be JSON encoded)
	unmarshalableBody := make(chan int)

	_, err := MakeAuthenticatedRequest(SalesforceRequestOptions{
		Method: "POST",
		Path:   "/test",
		Body:   unmarshalableBody,
	})
	if err == nil {
		t.Error("MakeAuthenticatedRequest() should return error when body marshal fails")
	}
}

// TestMakeAuthenticatedRequestNoToken tests MakeAuthenticatedRequest when GetAuth returns nil token
func TestMakeAuthenticatedRequestNoToken(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	// Don't create any auth data

	// Test - should fail with "not authenticated"
	_, err := MakeAuthenticatedRequest(SalesforceRequestOptions{
		Method: "GET",
		Path:   "/test",
	})
	if err == nil {
		t.Error("MakeAuthenticatedRequest() should return error when no token available")
	}

	if !strings.Contains(err.Error(), "not authenticated") {
		t.Errorf("Error = %v, want 'not authenticated'", err)
	}
}

// TestMakeAuthenticatedRequestEmptyInstanceURL tests MakeAuthenticatedRequest with empty instance URL
func TestMakeAuthenticatedRequestEmptyInstanceURL(t *testing.T) {
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	// Create auth data with empty instance URL
	now := time.Now()
	issuedAt := now.Add(-30 * time.Minute)

	tokenData := map[string]interface{}{
		"access_token":  "test_access_token",
		"refresh_token": "test_refresh_token",
		"token_type":    "Bearer",
		"issued_at":     issuedAt.UnixMilli(),
		"instance_url":  "", // Empty instance URL
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test - should fail when making request (invalid URL)
	_, err := MakeAuthenticatedRequest(SalesforceRequestOptions{
		Method: "GET",
		Path:   "/test",
	})
	if err == nil {
		t.Error("MakeAuthenticatedRequest() should return error with empty instance URL")
	}
}

// TestMakeAuthenticatedRequestWithPathStartingWithSlash tests path handling
func TestMakeAuthenticatedRequestWithPathStartingWithSlash(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify path is correct (should not have double slashes)
		if strings.Contains(r.URL.Path, "//") {
			t.Errorf("URL should not have double slashes: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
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
		"instance_url":  server.URL + "/", // URL with trailing slash
	}

	userInfo := map[string]string{
		"user_id": "test_user",
		"email":   "test@example.com",
	}

	if err := SaveAuth(tokenFromMap(tokenData), userFromMap(userInfo)); err != nil {
		t.Fatalf("SaveAuth() error = %v", err)
	}

	// Test with path starting with slash
	resp, err := MakeAuthenticatedRequest(SalesforceRequestOptions{
		Method: "GET",
		Path:   "/test/path", // Path with leading slash
	})
	if err != nil {
		t.Fatalf("MakeAuthenticatedRequest() error = %v", err)
	}

	if !resp.IsSuccess() {
		t.Errorf("Expected successful response, got status %d", resp.StatusCode)
	}
}

// TestSalesforceResponseParseJSONResponseEmptyBody tests ParseJSONResponse with empty body
func TestSalesforceResponseParseJSONResponseEmptyBody(t *testing.T) {
	resp := &SalesforceResponse{
		StatusCode: 200,
		Body:       []byte{},
	}

	var result map[string]interface{}
	err := resp.ParseJSONResponse(&result)
	if err == nil {
		t.Error("ParseJSONResponse() should return error for empty body")
	}
}

// TestSalesforceResponseParseJSONResponseInvalidJSON tests ParseJSONResponse with invalid JSON
func TestSalesforceResponseParseJSONResponseInvalidJSON(t *testing.T) {
	resp := &SalesforceResponse{
		StatusCode: 200,
		Body:       []byte("{invalid json}"),
	}

	var result map[string]interface{}
	err := resp.ParseJSONResponse(&result)
	if err == nil {
		t.Error("ParseJSONResponse() should return error for invalid JSON")
	}
}

func TestBuildRequestBody(t *testing.T) {
	t.Run("nil body", func(t *testing.T) {
		r, isJSON, err := buildRequestBody(nil)
		if err != nil || r != nil || isJSON {
			t.Fatalf("unexpected: r=%v isJSON=%v err=%v", r, isJSON, err)
		}
	})
	t.Run("string body", func(t *testing.T) {
		r, isJSON, err := buildRequestBody("hello")
		if err != nil || isJSON {
			t.Fatalf("unexpected: isJSON=%v err=%v", isJSON, err)
		}
		data, _ := io.ReadAll(r)
		if string(data) != "hello" {
			t.Fatalf("got %q", data)
		}
	})
	t.Run("bytes body", func(t *testing.T) {
		r, isJSON, err := buildRequestBody([]byte("raw"))
		if err != nil || isJSON {
			t.Fatalf("unexpected: isJSON=%v err=%v", isJSON, err)
		}
		data, _ := io.ReadAll(r)
		if string(data) != "raw" {
			t.Fatalf("got %q", data)
		}
	})
	t.Run("io.Reader body", func(t *testing.T) {
		r, isJSON, err := buildRequestBody(bytes.NewReader([]byte("stream")))
		if err != nil || isJSON {
			t.Fatalf("unexpected: isJSON=%v err=%v", isJSON, err)
		}
		data, _ := io.ReadAll(r)
		if string(data) != "stream" {
			t.Fatalf("got %q", data)
		}
	})
	t.Run("struct body is JSON encoded", func(t *testing.T) {
		r, isJSON, err := buildRequestBody(map[string]string{"k": "v"})
		if err != nil || !isJSON {
			t.Fatalf("expected isJSON=true err=nil, got isJSON=%v err=%v", isJSON, err)
		}
		data, _ := io.ReadAll(r)
		if string(data) != `{"k":"v"}` {
			t.Fatalf("got %q", data)
		}
	})
	t.Run("unmarshalable body errors", func(t *testing.T) {
		_, _, err := buildRequestBody(func() {})
		if err == nil {
			t.Fatal("expected JSON marshal error")
		}
	})
}

func TestSalesforceResponse_BodyString(t *testing.T) {
	r := &SalesforceResponse{Body: []byte("payload")}
	if r.BodyString() != "payload" {
		t.Fatalf("BodyString() = %q", r.BodyString())
	}
}

func TestDoAuthenticatedRequest_NoAuth(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()
	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)

	_, err := doAuthenticatedRequest(SalesforceRequestOptions{Method: "GET", Path: "/x"})
	if err == nil {
		t.Fatal("expected error when no auth data")
	}
}

func TestSalesforceHelpers_PutPatchDelete(t *testing.T) {
	var seen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"ok": "yes"})
	}))
	defer server.Close()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	tok := map[string]interface{}{
		"access_token":  "tok",
		"refresh_token": "rt",
		"token_type":    "Bearer",
		"issued_at":     time.Now().UnixMilli(),
		"instance_url":  server.URL,
	}
	if err := SaveAuth(tokenFromMap(tok), userFromMap(map[string]string{"user_id": "u", "email": "e"})); err != nil {
		t.Fatalf("SaveAuth: %v", err)
	}

	if _, err := Put("/p", map[string]string{"a": "b"}, nil); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := Patch("/p", map[string]string{"a": "b"}, nil); err != nil {
		t.Fatalf("Patch: %v", err)
	}
	if _, err := Delete("/p", nil); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	got := strings.Join(seen, ",")
	if got != "PUT,PATCH,DELETE" {
		t.Fatalf("methods seen: %s", got)
	}
}

func TestMakeAuthenticatedRequest_401TriggersRefreshAndRetry(t *testing.T) {
	var apiHits int32
	var refreshHits int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth2/token") {
			atomic.AddInt32(&refreshHits, 1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token":  "new-token",
				"refresh_token": "rt",
				"token_type":    "Bearer",
				"issued_at":     time.Now().UnixMilli(),
				"instance_url":  server.URL,
			})
			return
		}
		n := atomic.AddInt32(&apiHits, 1)
		auth := r.Header.Get("Authorization")
		if n == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if !strings.Contains(auth, "new-token") {
			t.Errorf("retry should use refreshed access token, got %q", auth)
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"ok": "yes"})
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test", nil).AnyTimes()

	tok := map[string]interface{}{
		"access_token":  "old-token",
		"refresh_token": "rt",
		"token_type":    "Bearer",
		"issued_at":     time.Now().Add(-30 * time.Minute).UnixMilli(),
		"instance_url":  server.URL,
	}
	if err := SaveAuth(tokenFromMap(tok), userFromMap(map[string]string{"user_id": "u", "email": "e"})); err != nil {
		t.Fatalf("SaveAuth: %v", err)
	}

	resp, err := Get("/services/data/v58.0/sobjects/Account/1", nil)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after retry, got %d", resp.StatusCode)
	}
	if atomic.LoadInt32(&apiHits) != 2 {
		t.Fatalf("expected 2 API hits (initial + retry), got %d", atomic.LoadInt32(&apiHits))
	}
	if atomic.LoadInt32(&refreshHits) == 0 {
		t.Fatal("expected token refresh to be attempted")
	}
}

func TestMakeAuthenticatedRequest_401AndRefreshFailureReturns401(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth2/token") {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(server.URL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test", nil).AnyTimes()

	tok := map[string]interface{}{
		"access_token":  "old-token",
		"refresh_token": "rt",
		"token_type":    "Bearer",
		"issued_at":     time.Now().Add(-30 * time.Minute).UnixMilli(),
		"instance_url":  server.URL,
	}
	if err := SaveAuth(tokenFromMap(tok), userFromMap(map[string]string{"user_id": "u", "email": "e"})); err != nil {
		t.Fatalf("SaveAuth: %v", err)
	}

	resp, err := Get("/services/data/v58.0/sobjects/Account/1", nil)
	if err == nil {
		t.Fatal("expected error when refresh fails after 401")
	}
	if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected original 401 response returned, got %+v", resp)
	}
}
