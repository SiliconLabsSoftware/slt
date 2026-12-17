/*******************************************************************************
 * @file
 * @brief Session status and refresh of expired access tokens.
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
	"time"
)

// AuthStatus is the result of a status check. Ephemeral is true when the
// session came from --token-file / $SLT_SECURE_TOKEN; UserInfo is nil for
// ephemeral sessions.
type AuthStatus struct {
	Authenticated bool
	UserInfo      *UserInfo
	Ephemeral     bool
}

// Access tokens last 2 hours on the communityqa connected app; refresh
// proactively when less than 5 minutes remain.
const (
	tokenLifetime     = 2 * time.Hour
	tokenRefreshSlack = 5 * time.Minute
)

// tokenExpiration returns IssuedAt + tokenLifetime, or the zero time when
// IssuedAt is unset.
func tokenExpiration(t *Token) time.Time {
	if t == nil || t.IssuedAt <= 0 {
		return time.Time{}
	}
	return time.Unix(t.IssuedAt/1000, (t.IssuedAt%1000)*1000000).Add(tokenLifetime)
}

// Status reports the current authentication state without refreshing or
// pruning. Authenticated is true when a token (and, for persisted sessions,
// user info) is present; token expiration is not consulted.
func Status() (*AuthStatus, error) {
	if HasEphemeralSession() {
		a := getEphemeralAuth()
		if a == nil || a.Token == nil {
			return &AuthStatus{Authenticated: false, Ephemeral: true}, nil
		}
		return &AuthStatus{Authenticated: true, Ephemeral: true}, nil
	}

	authData, err := GetAuth()
	if err != nil {
		return nil, err
	}
	if authData == nil || authData.Token == nil || authData.UserInfo == nil {
		return &AuthStatus{Authenticated: false}, nil
	}
	return &AuthStatus{Authenticated: true, UserInfo: authData.UserInfo}, nil
}

// EnsureValidAccessToken refreshes the access token if it is expired or
// near expiry. No-op when no session is present. Errors are returned as-is;
// use PruneIfExpired for inactivity cleanup.
func EnsureValidAccessToken() error {
	if HasEphemeralSession() {
		return ensureEphemeralValid()
	}
	authData, err := GetAuth()
	if err != nil {
		return err
	}
	if authData == nil || authData.Token == nil {
		return nil
	}
	exp := tokenExpiration(authData.Token)
	if exp.IsZero() {
		return nil
	}
	remaining := time.Until(exp)
	if remaining > tokenRefreshSlack {
		return nil
	}
	if authData.Token.RefreshToken == "" {
		return ErrNoRefreshToken
	}
	return RefreshAccessToken()
}

// GetAccessToken returns the current valid access token, refreshing it via
// EnsureValidAccessToken first. Returns ("", nil) when no session is active
// so callers can treat the anonymous case as "skip remote-auth steps". Real
// errors (keyring I/O, refresh failure with a still-valid refresh token)
// surface as the second return value.
func GetAccessToken() (string, error) {
	if err := EnsureValidAccessToken(); err != nil {
		// ErrNoRefreshToken / ErrRefreshTokenExpired mean we have no usable
		// session; downgrade to ("", nil) so callers can no-op rather than
		// abort whatever flow they're running.
		if errors.Is(err, ErrNoRefreshToken) || errors.Is(err, ErrRefreshTokenExpired) {
			return "", nil
		}
		return "", err
	}
	a, err := getCurrentAuth()
	if err != nil {
		return "", err
	}
	if !IsLoggedIn(a) {
		return "", nil
	}
	return a.Token.AccessToken, nil
}

// ensureEphemeralValid refreshes the in-memory access token if expired/near.
func ensureEphemeralValid() error {
	a := getEphemeralAuth()
	if a == nil || a.Token == nil {
		return nil
	}
	exp := tokenExpiration(a.Token)
	if exp.IsZero() {
		return nil
	}
	if time.Until(exp) > tokenRefreshSlack {
		return nil
	}
	return refreshEphemeralAccessToken()
}

// PruneIfExpired deletes persisted session data if the refresh token has
// exceeded the 30-day inactivity window. Returns (pruned, err). No-op for
// ephemeral sessions.
func PruneIfExpired() (bool, error) {
	if HasEphemeralSession() {
		return false, nil
	}
	expired, err := IsRefreshTokenExpired()
	if err != nil {
		return false, err
	}
	if !expired {
		return false, nil
	}
	if err := DeleteAuth(); err != nil {
		return false, err
	}
	return true, nil
}

// CheckAuthStatus prunes inactive sessions, attempts a proactive refresh,
// and returns the resulting Status. When refresh fails but the current
// access token has not physically expired yet, the session is reported as
// authenticated so the in-flight command can continue; the 401-retry path
// in MakeAuthenticatedRequest covers server-side invalidation.
func CheckAuthStatus() (*AuthStatus, error) {
	if pruned, err := PruneIfExpired(); err == nil && pruned {
		return &AuthStatus{Authenticated: false}, nil
	}

	// Capture current auth before refresh so we can still report
	// authenticated if refresh fails on a token that hasn't fully expired.
	preRefresh, _ := getCurrentAuth()

	if err := EnsureValidAccessToken(); err != nil {
		ephemeral := HasEphemeralSession()
		if preRefresh != nil && preRefresh.Token != nil && !isTokenFullyExpired(preRefresh.Token) &&
			!errors.Is(err, ErrNoRefreshToken) && !errors.Is(err, ErrRefreshTokenExpired) {
			return &AuthStatus{Authenticated: true, UserInfo: preRefresh.UserInfo, Ephemeral: ephemeral}, nil
		}
		return &AuthStatus{Authenticated: false, Ephemeral: ephemeral}, nil
	}

	return Status()
}

// getCurrentAuth returns the active Auth (ephemeral or persisted).
func getCurrentAuth() (*Auth, error) {
	if HasEphemeralSession() {
		return getEphemeralAuth(), nil
	}
	return GetAuth()
}

// isTokenFullyExpired reports whether issued_at + lifetime has passed.
func isTokenFullyExpired(t *Token) bool {
	exp := tokenExpiration(t)
	if exp.IsZero() {
		return false
	}
	return time.Now().After(exp)
}
