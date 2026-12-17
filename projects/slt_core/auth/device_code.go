/*******************************************************************************
 * @file
 * @brief Device authorization codes, verification URLs, and token polling.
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
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DeviceCodeResponse represents the response from the device code endpoint.
type DeviceCodeResponse struct {
	UserCode        string `json:"user_code"`
	DeviceCode      string `json:"device_code"`
	Interval        int    `json:"interval"`
	VerificationUri string `json:"verification_uri"`
}

// VerificationURLWithUserCode returns the verification URI with user_code
// appended as a query parameter.
func (d *DeviceCodeResponse) VerificationURLWithUserCode() string {
	return GetVerificationURLWithUserCode(d.VerificationUri, d.UserCode)
}

// StatusCallback receives human-readable progress messages during login.
type StatusCallback func(message string)

// LoginResult is the outcome of a device-code login. UserInfo is nil for
// flows that don't fetch it (e.g. token-export).
type LoginResult struct {
	Token              *TokenResponse
	UserInfo           *UserInfo
	DeviceCodeResponse *DeviceCodeResponse
}

// GetVerificationURLWithUserCode appends user_code to verificationURI as a
// query parameter.
func GetVerificationURLWithUserCode(verificationURI, userCode string) string {
	parsedURL, err := url.Parse(verificationURI)
	if err != nil {
		return verificationURI
	}
	q := parsedURL.Query()
	q.Set("user_code", userCode)
	parsedURL.RawQuery = q.Encode()
	return parsedURL.String()
}

// FetchDeviceCode requests a device code from the OAuth server.
func FetchDeviceCode() (*DeviceCodeResponse, error) {
	config, err := DefaultOAuthConfig()
	if err != nil {
		return nil, err
	}

	form := url.Values{}
	form.Set("response_type", "device_code")
	form.Set("client_id", config.ClientID)

	endpoint := config.BaseURL + "oauth2/token"
	req, err := http.NewRequest("POST", endpoint, newFormReader(form))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Add("Accept", "*/*")
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("device code request failed: status %d, body: %s", res.StatusCode, string(body))
	}

	var deviceCodeResp DeviceCodeResponse
	if err := json.Unmarshal(body, &deviceCodeResp); err != nil {
		return nil, fmt.Errorf("failed to parse device code response: %w", err)
	}
	return &deviceCodeResp, nil
}

// PollForToken polls the token endpoint until the user authorizes the device
// code or the server returns a terminal error.
func PollForToken(deviceCodeResp *DeviceCodeResponse, callback StatusCallback) (*TokenResponse, error) {
	interval := time.Duration(deviceCodeResp.Interval) * time.Second
	if interval == 0 {
		interval = 5 * time.Second
	}

	config, err := DefaultOAuthConfig()
	if err != nil {
		return nil, err
	}

	for {
		tokenResp, status, err := exchangeDeviceCode(config, deviceCodeResp.DeviceCode)
		if err != nil {
			return nil, fmt.Errorf("failed to get token: %w", err)
		}
		if status == http.StatusOK {
			return tokenResp, nil
		}
		if tokenResp != nil && tokenResp.Error == "authorization_pending" {
			time.Sleep(interval)
			continue
		}
		if tokenResp != nil && tokenResp.Error != "" {
			return nil, fmt.Errorf("authorization error: %s", tokenResp.Error)
		}
		return nil, fmt.Errorf("unexpected response: status %d", status)
	}
}

// exchangeDeviceCode performs a single device-code token exchange and
// returns the parsed response plus HTTP status.
func exchangeDeviceCode(config *OAuthConfig, deviceCode string) (*TokenResponse, int, error) {
	form := url.Values{}
	form.Set("grant_type", "device")
	form.Set("client_id", config.ClientID)
	form.Set("code", deviceCode)
	return postTokenForm(config, form)
}

// GetToken performs a single device-code exchange and returns the result as
// a map for legacy callers.
//
// Deprecated: use PollForToken.
func GetToken(deviceCode string) (map[string]interface{}, int, error) {
	config, err := DefaultOAuthConfig()
	if err != nil {
		return nil, 0, err
	}
	resp, status, err := exchangeDeviceCode(config, deviceCode)
	if err != nil {
		return nil, status, err
	}
	b, _ := json.Marshal(resp)
	var m map[string]interface{}
	_ = json.Unmarshal(b, &m)
	return m, status, nil
}

// CompleteDeviceCodeLogin polls for the token and fetches user info, but
// does not persist anything. Persistence and post-login steps are the
// caller's responsibility.
func CompleteDeviceCodeLogin(deviceCodeResp *DeviceCodeResponse, callback StatusCallback) (*LoginResult, error) {
	if callback != nil {
		callback(fmt.Sprintf("Visit: %s", deviceCodeResp.VerificationURLWithUserCode()))
		callback(fmt.Sprintf("Enter code: %s", deviceCodeResp.UserCode))
		callback("Waiting for authorization...")
	}

	tokenResp, err := PollForToken(deviceCodeResp, callback)
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("token response missing access_token")
	}

	userInfo, err := GetUserInfo(tokenResp.AccessToken)
	if err != nil {
		// Token succeeded but userinfo failed; return the partial result so
		// the caller can choose whether to keep the token.
		return &LoginResult{Token: tokenResp, DeviceCodeResponse: deviceCodeResp}, fmt.Errorf("failed to get user info: %w", err)
	}
	return &LoginResult{
		Token:              tokenResp,
		UserInfo:           userInfo,
		DeviceCodeResponse: deviceCodeResp,
	}, nil
}

// LoginWithDeviceCode runs CompleteDeviceCodeLogin and persists the result
// via SaveAuth. Returns ErrEphemeralActive when an ephemeral session is
// active; use CompleteDeviceCodeLogin directly in that case.
func LoginWithDeviceCode(deviceCodeResp *DeviceCodeResponse, callback StatusCallback) (*LoginResult, error) {
	result, err := CompleteDeviceCodeLogin(deviceCodeResp, callback)
	if err != nil {
		// Token obtained but userinfo failed; persist the token so later
		// commands can retry userinfo.
		if result != nil && result.Token != nil {
			_ = SaveAuth(result.Token, nil)
		}
		return nil, err
	}

	if err := SaveAuth(result.Token, result.UserInfo); err != nil {
		return nil, fmt.Errorf("failed to save auth data: %w", err)
	}

	// TODO: re-enable post-login IsValidUser / IsValidated checks.
	// if _, verr := IsValidUser(); verr != nil { ... }

	if callback != nil && result.UserInfo != nil {
		callback(fmt.Sprintf("Successfully logged in as %s", result.UserInfo.Email))
	}
	return result, nil
}

// newFormReader returns an io.Reader over the URL-encoded form values.
func newFormReader(form url.Values) io.Reader {
	return strings.NewReader(form.Encode())
}

// GetUserInfo fetches user information using the access token.
func GetUserInfo(accessToken string) (*UserInfo, error) {
	config, err := DefaultOAuthConfig()
	if err != nil {
		return nil, err
	}
	endpoint := config.BaseURL + "oauth2/userinfo"
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Add("Authorization", "Bearer "+accessToken)
	req.Header.Add("Accept", "application/json")

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("userinfo request failed: status %d, body: %s", res.StatusCode, string(body))
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	var userInfo UserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, fmt.Errorf("failed to parse user info: %w", err)
	}
	return &userInfo, nil
}
