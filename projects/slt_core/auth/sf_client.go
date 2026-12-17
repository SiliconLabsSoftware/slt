/*******************************************************************************
 * @file
 * @brief Authenticated HTTP requests to Salesforce.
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
	"fmt"
	"io"
	"net/http"
	"strings"
)

// SalesforceRequestOptions contains options for making Salesforce API requests.
type SalesforceRequestOptions struct {
	Method  string            // HTTP method (GET, POST, PUT, DELETE, etc.)
	Path    string            // API path (e.g., "/services/data/v58.0/sobjects/Account")
	Body    interface{}       // Request body (JSON encoded if not string/[]byte/io.Reader)
	Headers map[string]string // Additional headers to include
}

// SalesforceResponse represents a Salesforce API response.
type SalesforceResponse struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

// MakeAuthenticatedRequest issues a request to the Salesforce API with the
// current access token, refreshing proactively when near expiry and retrying
// once on 401 after a forced refresh.
func MakeAuthenticatedRequest(opts SalesforceRequestOptions) (*SalesforceResponse, error) {
	authStatus, err := CheckAuthStatus()
	if err != nil {
		return nil, fmt.Errorf("failed to check auth status: %w", err)
	}
	if !authStatus.Authenticated {
		return nil, ErrNotAuthenticated
	}

	resp, err := doAuthenticatedRequest(opts)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusUnauthorized {
		return resp, nil
	}

	if rerr := RefreshAccessToken(); rerr != nil {
		return resp, fmt.Errorf("request returned 401 and refresh failed: %w", rerr)
	}
	return doAuthenticatedRequest(opts)
}

// doAuthenticatedRequest performs a single request with the current access
// token and returns the parsed response.
func doAuthenticatedRequest(opts SalesforceRequestOptions) (*SalesforceResponse, error) {
	auth, err := GetAuth()
	if err != nil {
		return nil, fmt.Errorf("failed to get auth data: %w", err)
	}
	if auth == nil || auth.Token == nil {
		return nil, ErrNotAuthenticated
	}

	instanceURL := strings.TrimSuffix(auth.Token.InstanceURL, "/")
	path := strings.TrimPrefix(opts.Path, "/")
	url := instanceURL + "/" + path

	bodyReader, setJSONContentType, err := buildRequestBody(opts.Body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(opts.Method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	tokenType := auth.Token.TokenType
	if tokenType == "" {
		tokenType = "Bearer"
	}
	req.Header.Set("Authorization", tokenType+" "+auth.Token.AccessToken)
	req.Header.Set("Accept", "application/json")
	if setJSONContentType {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	return &SalesforceResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       body,
	}, nil
}

// buildRequestBody converts body into an io.Reader. The returned bool is
// true when the body was JSON-encoded and Content-Type should be set to
// application/json.
func buildRequestBody(body interface{}) (io.Reader, bool, error) {
	if body == nil {
		return nil, false, nil
	}
	switch v := body.(type) {
	case string:
		return strings.NewReader(v), false, nil
	case []byte:
		return bytes.NewReader(v), false, nil
	case io.Reader:
		return v, false, nil
	default:
		jsonData, err := json.Marshal(v)
		if err != nil {
			return nil, false, fmt.Errorf("failed to marshal request body: %w", err)
		}
		return bytes.NewReader(jsonData), true, nil
	}
}

// Get makes a GET request to the Salesforce API.
func Get(path string, headers map[string]string) (*SalesforceResponse, error) {
	return MakeAuthenticatedRequest(SalesforceRequestOptions{Method: "GET", Path: path, Headers: headers})
}

// Post makes a POST request to the Salesforce API.
func Post(path string, body interface{}, headers map[string]string) (*SalesforceResponse, error) {
	return MakeAuthenticatedRequest(SalesforceRequestOptions{Method: "POST", Path: path, Body: body, Headers: headers})
}

// Put makes a PUT request to the Salesforce API.
func Put(path string, body interface{}, headers map[string]string) (*SalesforceResponse, error) {
	return MakeAuthenticatedRequest(SalesforceRequestOptions{Method: "PUT", Path: path, Body: body, Headers: headers})
}

// Patch makes a PATCH request to the Salesforce API.
func Patch(path string, body interface{}, headers map[string]string) (*SalesforceResponse, error) {
	return MakeAuthenticatedRequest(SalesforceRequestOptions{Method: "PATCH", Path: path, Body: body, Headers: headers})
}

// Delete makes a DELETE request to the Salesforce API.
func Delete(path string, headers map[string]string) (*SalesforceResponse, error) {
	return MakeAuthenticatedRequest(SalesforceRequestOptions{Method: "DELETE", Path: path, Headers: headers})
}

// ParseJSONResponse parses the response body as JSON into the provided struct.
func (r *SalesforceResponse) ParseJSONResponse(v interface{}) error {
	if len(r.Body) == 0 {
		return fmt.Errorf("response body is empty")
	}
	return json.Unmarshal(r.Body, v)
}

// BodyString returns the response body as a string.
func (r *SalesforceResponse) BodyString() string {
	return string(r.Body)
}

// String returns the body as a string. Prefer BodyString in new code.
func (r *SalesforceResponse) String() string {
	return string(r.Body)
}

// IsSuccess returns true if the status code indicates success (2xx).
func (r *SalesforceResponse) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}
