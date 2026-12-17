/*******************************************************************************
 * @file
 * @brief Credential persistence and session login state.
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
	"errors"
	"fmt"
	"time"

	"github.com/zalando/go-keyring"
)

// Token represents a complete token with both sensitive and non-sensitive data.
type Token struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token,omitempty"`
	TokenType        string    `json:"token_type,omitempty"`
	Scope            string    `json:"scope,omitempty"`
	ID               string    `json:"id,omitempty"`
	InstanceURL      string    `json:"instance_url,omitempty"`
	IssuedAt         int64     `json:"issued_at,omitempty"`
	SfdcCommunityID  string    `json:"sfdc_community_id,omitempty"`
	SfdcCommunityURL string    `json:"sfdc_community_url,omitempty"`
	Signature        string    `json:"signature,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// UserInfo represents user information stored in auth.json.
type UserInfo struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	FirstName string    `json:"given_name"`
	LastName  string    `json:"family_name"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Auth represents the complete auth state (token + user info).
type Auth struct {
	Token    *Token    `json:"token,omitempty"`
	UserInfo *UserInfo `json:"user_info,omitempty"`
}

// isKeyringNotFound reports whether err indicates a missing keyring entry,
// accepting both keyring.ErrNotFound and legacy backend error strings.
func isKeyringNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, keyring.ErrNotFound) {
		return true
	}
	msg := err.Error()
	return msg == "secret not found in keyring" ||
		msg == "The specified item could not be found in the keyring"
}

// GetAuth returns the current auth state.
//
// Returns (nil, nil) when no session exists (including when metadata points
// at a missing keyring secret). Returns a non-nil error only for unexpected
// failures such as keyring I/O or JSON parse errors.
//
// The persisted-session result is cached (see cache.go); the ephemeral path
// is always re-checked first so ephemeral start/clear is reflected immediately.
func GetAuth() (*Auth, error) {
	if a := getEphemeralAuth(); a != nil {
		return a, nil
	}

	if a, ok := getCachedAuth(); ok {
		return a, nil
	}

	a, err := loadPersistedAuth()
	if err != nil {
		return nil, err
	}
	setCachedAuth(a)
	return a, nil
}

// loadPersistedAuth reads the persisted-session *Auth from auth.json + the
// OS keyring. Separate from GetAuth so every return path funnels through a
// single populate-cache site.
func loadPersistedAuth() (*Auth, error) {
	if err := InitAuthStorage(); err != nil {
		return nil, err
	}

	authData, err := readAuthData()
	if err != nil {
		return nil, fmt.Errorf("failed to read auth data: %w", err)
	}

	hasToken := authData.TokenType != "" || authData.IssuedAt != 0
	hasUserInfo := authData.UserID != "" || authData.Email != ""
	if !hasToken && !hasUserInfo {
		return nil, nil
	}

	result := &Auth{}

	if hasToken {
		accessToken, err := keyring.Get(keyringService, keyringUserAccessToken)
		if err != nil {
			if !isKeyringNotFound(err) {
				return nil, fmt.Errorf("failed to get access token from keyring: %w", err)
			}
			// Metadata points at a secret that no longer exists (e.g. OS
			// keyring reset); treat as "no session".
			return nil, nil
		}
		refreshToken, _ := keyring.Get(keyringService, keyringUserRefreshToken)

		result.Token = &Token{
			AccessToken:      accessToken,
			RefreshToken:     refreshToken,
			TokenType:        authData.TokenType,
			Scope:            authData.Scope,
			ID:               authData.ID,
			InstanceURL:      authData.InstanceURL,
			IssuedAt:         authData.IssuedAt,
			SfdcCommunityID:  authData.SfdcCommunityID,
			SfdcCommunityURL: authData.SfdcCommunityURL,
			Signature:        authData.Signature,
			UpdatedAt:        authData.TokenUpdatedAt,
		}
	}

	if hasUserInfo {
		result.UserInfo = &UserInfo{
			UserID:    authData.UserID,
			Email:     authData.Email,
			FirstName: authData.FirstName,
			LastName:  authData.LastName,
			UpdatedAt: authData.UserUpdatedAt,
		}
	}
	return result, nil
}

// IsLoggedIn reports whether the supplied *Auth carries a usable access
// token. Nil-safe.
func IsLoggedIn(a *Auth) bool {
	return a != nil && a.Token != nil && a.Token.AccessToken != ""
}

// CurrentSessionIsLoggedIn wraps GetAuth + IsLoggedIn. Callers that already
// hold an *Auth should use IsLoggedIn directly. GetAuth errors are treated
// as "not logged in" so UX gating stays simple; the real error resurfaces
// on the next operation that uses the token.
func CurrentSessionIsLoggedIn() bool {
	a, err := GetAuth()
	if err != nil {
		return false
	}
	return IsLoggedIn(a)
}

// IsRefreshTokenExpired reports whether the persisted refresh token has
// exceeded the 30-day inactivity window. Always returns false for ephemeral
// sessions, which have no "last used" tracking.
func IsRefreshTokenExpired() (bool, error) {
	if HasEphemeralSession() {
		return false, nil
	}
	storageData, err := readAuthData()
	if err != nil {
		return false, err
	}
	if storageData.RefreshTokenLastUsed.IsZero() {
		return false, nil
	}
	refreshTokenExpiration := storageData.RefreshTokenLastUsed.Add(30 * 24 * time.Hour)
	return time.Now().After(refreshTokenExpiration), nil
}

// SaveAuth persists a token (and optional user info) to the keyring and
// auth.json. Returns ErrEphemeralActive when an ephemeral session is active.
func SaveAuth(token *TokenResponse, userInfo *UserInfo) error {
	if HasEphemeralSession() {
		return ErrEphemeralActive
	}
	if token == nil {
		return fmt.Errorf("SaveAuth: token is nil")
	}
	if err := InitAuthStorage(); err != nil {
		return err
	}

	if token.AccessToken != "" {
		if err := keyring.Set(keyringService, keyringUserAccessToken, token.AccessToken); err != nil {
			return fmt.Errorf("failed to save access token to keyring: %w", err)
		}
	}
	if token.RefreshToken != "" {
		if err := keyring.Set(keyringService, keyringUserRefreshToken, token.RefreshToken); err != nil {
			return fmt.Errorf("failed to save refresh token to keyring: %w", err)
		}
	} else {
		// Clear any previous refresh token when the new response omits one.
		keyring.Delete(keyringService, keyringUserRefreshToken)
	}

	authData, err := readAuthData()
	if err != nil {
		return fmt.Errorf("failed to read auth data: %w", err)
	}

	authData.TokenType = token.TokenType
	authData.Scope = token.Scope
	authData.ID = token.ID
	authData.InstanceURL = token.InstanceURL
	issuedAt := token.IssuedAt
	if issuedAt == 0 {
		issuedAt = time.Now().UnixMilli()
	}
	authData.IssuedAt = issuedAt
	authData.SfdcCommunityID = token.SfdcCommunityID
	authData.SfdcCommunityURL = token.SfdcCommunityURL
	authData.Signature = token.Signature
	authData.TokenUpdatedAt = time.Now()
	authData.RefreshTokenLastUsed = time.Now()

	if userInfo != nil {
		authData.UserID = userInfo.UserID
		authData.Email = userInfo.Email
		authData.FirstName = userInfo.FirstName
		authData.LastName = userInfo.LastName
		authData.UserUpdatedAt = time.Now()
	}

	if err := writeAuthData(authData); err != nil {
		return fmt.Errorf("failed to save auth data: %w", err)
	}
	ClearAuthCache()
	return nil
}

// DeleteAuth removes the persisted token and user info. Ephemeral sessions
// are left untouched; they live only in process memory.
func DeleteAuth() error {
	if err := InitAuthStorage(); err != nil {
		return err
	}
	keyring.Delete(keyringService, keyringUserAccessToken)
	keyring.Delete(keyringService, keyringUserRefreshToken)
	err := deleteAuthData()
	// Invalidate unconditionally: the keyring deletes above already ran, so
	// the cached *Auth no longer reflects reality even on a write failure.
	ClearAuthCache()
	return err
}

// RefreshAccessToken exchanges the refresh token for a new access token.
// Ephemeral sessions update the in-memory token only; persisted sessions are
// rewritten via SaveAuth. On a hard refresh rejection the persisted session
// is cleared.
func RefreshAccessToken() error {
	if HasEphemeralSession() {
		return refreshEphemeralAccessToken()
	}

	config, err := DefaultOAuthConfig()
	if err != nil {
		return fmt.Errorf("failed to get OAuth config: %w", err)
	}

	authData, err := GetAuth()
	if err != nil {
		return fmt.Errorf("failed to get auth data: %w", err)
	}
	if authData == nil || authData.Token == nil || authData.Token.RefreshToken == "" {
		return ErrNoRefreshToken
	}

	expired, err := IsRefreshTokenExpired()
	if err == nil && expired {
		_ = DeleteAuth()
		return ErrRefreshTokenExpired
	}

	tokenResp, err := exchangeRefreshToken(config, authData.Token.RefreshToken)
	if err != nil {
		_ = DeleteAuth()
		return fmt.Errorf("failed to refresh token: %w", err)
	}

	// Salesforce does not rotate refresh tokens, so carry the existing one
	// forward when the response omits it.
	if tokenResp.RefreshToken == "" {
		tokenResp.RefreshToken = authData.Token.RefreshToken
	}

	return SaveAuth(tokenResp, authData.UserInfo)
}
