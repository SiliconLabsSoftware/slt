/*******************************************************************************
 * @file
 * @brief Refresh-token login sessions that do not persist credentials.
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
	"fmt"
	"sync"

	"slt/slt_core/metadata"
)

// ephemeralSession holds the in-memory session used when --token-file or
// SLT_SECURE_TOKEN is supplied. It is scoped to the current process and is
// never written to the keyring or auth.json.
type ephemeralSession struct {
	auth    *Auth
	remotes []metadata.ManifestRemote
}

var (
	ephMu   sync.RWMutex
	ephSess *ephemeralSession
)

// HasEphemeralSession reports whether an ephemeral session is active.
func HasEphemeralSession() bool {
	ephMu.RLock()
	defer ephMu.RUnlock()
	return ephSess != nil
}

// ClearEphemeralSession drops the in-memory session. Used by tests.
func ClearEphemeralSession() {
	ephMu.Lock()
	defer ephMu.Unlock()
	ephSess = nil
}

func getEphemeralAuth() *Auth {
	ephMu.RLock()
	defer ephMu.RUnlock()
	if ephSess == nil {
		return nil
	}
	return ephSess.auth
}

func getEphemeralRemotes() []metadata.ManifestRemote {
	ephMu.RLock()
	defer ephMu.RUnlock()
	if ephSess == nil {
		return nil
	}
	return ephSess.remotes
}

func setEphemeralAuth(a *Auth) {
	ephMu.Lock()
	defer ephMu.Unlock()
	if ephSess == nil {
		ephSess = &ephemeralSession{}
	}
	ephSess.auth = a
}

func setEphemeralRemotes(r []metadata.ManifestRemote) {
	ephMu.Lock()
	defer ephMu.Unlock()
	if ephSess == nil {
		ephSess = &ephemeralSession{}
	}
	ephSess.remotes = r
}

// LoadEphemeralFromRefreshToken exchanges refreshToken for an access token
// and installs the result as the process-scoped ephemeral session, then
// fetches manifest remotes into memory on a best-effort basis. Nothing is
// written to disk.
func LoadEphemeralFromRefreshToken(refreshToken string) error {
	if refreshToken == "" {
		return fmt.Errorf("refresh token is empty")
	}

	config, err := DefaultOAuthConfig()
	if err != nil {
		return fmt.Errorf("oauth config: %w", err)
	}

	a, err := buildAuthFromRefresh(config, refreshToken)
	if err != nil {
		return err
	}
	setEphemeralAuth(a)

	// Best-effort: load restricted manifest remotes into memory so later
	// commands can resolve them without consulting auth.json.
	if remotes, rerr := GetUserContentAccess(); rerr == nil {
		setEphemeralRemotes(remotes)
	}
	return nil
}

// refreshEphemeralAccessToken re-exchanges the ephemeral refresh token and
// replaces the in-memory access token.
func refreshEphemeralAccessToken() error {
	cur := getEphemeralAuth()
	if cur == nil || cur.Token == nil || cur.Token.RefreshToken == "" {
		return ErrNoRefreshToken
	}
	config, err := DefaultOAuthConfig()
	if err != nil {
		return fmt.Errorf("oauth config: %w", err)
	}
	a, err := buildAuthFromRefresh(config, cur.Token.RefreshToken)
	if err != nil {
		return err
	}
	setEphemeralAuth(a)
	return nil
}

// buildAuthFromRefresh runs the refresh_token grant and returns the result
// as an *Auth (UserInfo left nil).
func buildAuthFromRefresh(config *OAuthConfig, refreshToken string) (*Auth, error) {
	tokenResp, err := exchangeRefreshToken(config, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh token exchange: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("token response missing access_token")
	}
	// Salesforce does not rotate refresh tokens; carry the input forward
	// when the response omits one.
	if tokenResp.RefreshToken == "" {
		tokenResp.RefreshToken = refreshToken
	}
	return &Auth{Token: tokenResp.ToToken()}, nil
}

// LoginAndReturnRefreshToken performs a device-code login and returns the
// refresh token without persisting anything. Used by
// `slt login --export-token`.
func LoginAndReturnRefreshToken(deviceCodeResp *DeviceCodeResponse, callback StatusCallback) (string, error) {
	if callback != nil {
		callback(fmt.Sprintf("Visit: %s", deviceCodeResp.VerificationURLWithUserCode()))
		callback(fmt.Sprintf("Enter code: %s", deviceCodeResp.UserCode))
		callback("Waiting for authorization...")
	}

	tokenResp, err := PollForToken(deviceCodeResp, callback)
	if err != nil {
		return "", fmt.Errorf("failed to get token: %w", err)
	}
	if tokenResp.RefreshToken == "" {
		return "", fmt.Errorf("device-code response did not include a refresh_token (check the connected app's 'refresh_token' scope)")
	}
	return tokenResp.RefreshToken, nil
}
