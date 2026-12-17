/*******************************************************************************
 * @file
 * @brief OAuth token form submission and refresh-token exchange.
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
)

// httpClient is overridable in tests.
var httpClient = http.DefaultClient

// postTokenForm posts form-encoded values to the oauth2/token endpoint and
// returns the parsed body plus HTTP status. Non-2xx statuses are returned
// with the parsed body so callers can inspect .Error (e.g. the device-code
// "authorization_pending" case); Go errors are only produced on transport or
// parse failure.
func postTokenForm(config *OAuthConfig, form url.Values) (*TokenResponse, int, error) {
	endpoint := config.BaseURL + "oauth2/token"

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create token request: %w", err)
	}
	req.Header.Add("Accept", "*/*")
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("token request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, res.StatusCode, fmt.Errorf("failed to read token response: %w", err)
	}

	var tokenResp TokenResponse
	if len(body) > 0 {
		if err := json.Unmarshal(body, &tokenResp); err != nil {
			return nil, res.StatusCode, fmt.Errorf("failed to parse token response: %w (body=%s)", err, string(body))
		}
	}
	return &tokenResp, res.StatusCode, nil
}

// postTokenFormSuccess calls postTokenForm and treats any non-200 status as
// an error. Use postTokenForm directly when the caller needs to act on 4xx
// error codes (e.g. device-code polling).
func postTokenFormSuccess(config *OAuthConfig, form url.Values) (*TokenResponse, error) {
	resp, status, err := postTokenForm(config, form)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		if resp != nil && resp.Error != "" {
			return nil, fmt.Errorf("token request failed: status %d, error %q: %s", status, resp.Error, resp.ErrorDescription)
		}
		return nil, fmt.Errorf("token request failed: status %d", status)
	}
	return resp, nil
}

// exchangeRefreshToken performs an OAuth refresh_token grant against
// Salesforce and returns the parsed response.
func exchangeRefreshToken(config *OAuthConfig, refreshToken string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", config.ClientID)
	form.Set("refresh_token", refreshToken)
	return postTokenFormSuccess(config, form)
}
