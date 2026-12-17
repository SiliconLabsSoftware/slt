/*******************************************************************************
 * @file
 * @brief Tests refresh-token login sessions that do not persist credentials.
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

// ephemeralTestServer returns an httptest.Server that:
//   - accepts oauth2/token refresh_token grants (returns the configured response)
//   - accepts userContentAccess posts (returns configured manifest remotes)
func ephemeralTestServer(t *testing.T, tokenResp map[string]interface{}, remotesOk bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/oauth2/token"):
			w.Header().Set("Content-Type", "application/json")
			if tokenResp == nil {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
				return
			}
			_ = json.NewEncoder(w).Encode(tokenResp)
		case strings.Contains(r.URL.Path, "/userContentAccess"):
			w.Header().Set("Content-Type", "application/json")
			if !remotesOk {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(metadata.SFResponse[[]metadata.ManifestRemote]{
				Success: true,
				Data: []metadata.ManifestRemote{
					{Name: "eph-remote", URL: "https://example.com/remote"},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func setOAuthBaseURL(t *testing.T, baseURL string) func() {
	t.Helper()
	ctrl, mockUtilAPI := setupTestAuthStorage(t)
	mockUtilAPI.EXPECT().GetConfigVal("sfOauthBaseUrl").Return(baseURL+"/", nil).AnyTimes()
	mockUtilAPI.EXPECT().GetConfigVal("sfClientId").Return("test_client_id", nil).AnyTimes()
	return func() {
		ctrl.Finish()
		cleanupTestAuthStorage(t)
	}
}

func TestLoadEphemeralFromRefreshToken_EmptyToken(t *testing.T) {
	ClearEphemeralSession()
	if err := LoadEphemeralFromRefreshToken(""); err == nil {
		t.Fatal("expected error for empty refresh token")
	}
	if HasEphemeralSession() {
		t.Fatal("no session should be installed on empty-token error")
	}
}

func TestLoadEphemeralFromRefreshToken_Success(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/oauth2/token"):
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token":  "eph-access",
				"refresh_token": "eph-refresh",
				"token_type":    "Bearer",
				"issued_at":     time.Now().UnixMilli(),
				"instance_url":  srvURL,
			})
		case strings.Contains(r.URL.Path, "/userContentAccess"):
			_ = json.NewEncoder(w).Encode(metadata.SFResponse[[]metadata.ManifestRemote]{
				Success: true,
				Data: []metadata.ManifestRemote{
					{Name: "eph-remote", URL: "https://example.com/remote"},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	srvURL = srv.URL
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	if err := LoadEphemeralFromRefreshToken("input-refresh"); err != nil {
		t.Fatalf("LoadEphemeralFromRefreshToken() error = %v", err)
	}
	if !HasEphemeralSession() {
		t.Fatal("expected ephemeral session to be active")
	}
	a := getEphemeralAuth()
	if a == nil || a.Token == nil || a.Token.AccessToken != "eph-access" {
		t.Fatalf("ephemeral auth not populated: %+v", a)
	}
	remotes := getEphemeralRemotes()
	if len(remotes) != 1 || remotes[0].Name != "eph-remote" {
		t.Fatalf("expected ephemeral remotes to be fetched, got %+v", remotes)
	}
}

func TestLoadEphemeralFromRefreshToken_CarriesForwardRefreshToken(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	// Server omits refresh_token in the response to exercise the carry-forward path.
	srv := ephemeralTestServer(t, map[string]interface{}{
		"access_token": "eph-access-2",
		"token_type":   "Bearer",
		"issued_at":    time.Now().UnixMilli(),
	}, true)
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	const refresh = "original-refresh"
	if err := LoadEphemeralFromRefreshToken(refresh); err != nil {
		t.Fatalf("LoadEphemeralFromRefreshToken() error = %v", err)
	}
	a := getEphemeralAuth()
	if a == nil || a.Token == nil || a.Token.RefreshToken != refresh {
		t.Fatalf("expected carried-forward refresh %q, got %+v", refresh, a)
	}
}

func TestLoadEphemeralFromRefreshToken_ServerError(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := ephemeralTestServer(t, nil, false)
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	if err := LoadEphemeralFromRefreshToken("bad"); err == nil {
		t.Fatal("expected refresh exchange error")
	}
	if HasEphemeralSession() {
		t.Fatal("no session should be installed when refresh fails")
	}
}

func TestLoadEphemeralFromRefreshToken_RemotesFailureIsNonFatal(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := ephemeralTestServer(t, map[string]interface{}{
		"access_token":  "eph-access",
		"refresh_token": "eph-refresh",
		"token_type":    "Bearer",
		"issued_at":     time.Now().UnixMilli(),
	}, false)
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	if err := LoadEphemeralFromRefreshToken("input"); err != nil {
		t.Fatalf("expected success despite remotes failure, got %v", err)
	}
	if getEphemeralRemotes() != nil {
		t.Fatal("remotes should be nil when fetch fails")
	}
}

func TestRefreshEphemeralAccessToken_NoSession(t *testing.T) {
	ClearEphemeralSession()
	if err := refreshEphemeralAccessToken(); err == nil {
		t.Fatal("expected error when no ephemeral session is active")
	}
}

func TestRefreshEphemeralAccessToken_ReplacesInMemoryToken(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "eph-access",
			"refresh_token": "eph-refresh",
			"token_type":    "Bearer",
			"issued_at":     time.Now().UnixMilli(),
		})
	}))
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	setEphemeralAuth(&Auth{Token: &Token{
		AccessToken:  "old",
		RefreshToken: "rt",
		IssuedAt:     time.Now().Add(-90 * time.Minute).UnixMilli(),
	}})

	if err := refreshEphemeralAccessToken(); err != nil {
		t.Fatalf("refreshEphemeralAccessToken() error = %v", err)
	}
	a := getEphemeralAuth()
	if a == nil || a.Token == nil || a.Token.AccessToken != "eph-access" {
		t.Fatalf("expected updated access token, got %+v", a)
	}
	if hits == 0 {
		t.Fatal("expected token endpoint to be called")
	}
}

func TestLoginAndReturnRefreshToken_Success(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "x",
			"refresh_token": "got-it",
			"token_type":    "Bearer",
			"issued_at":     time.Now().UnixMilli(),
		})
	}))
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	var statuses []string
	cb := func(m string) { statuses = append(statuses, m) }

	got, err := LoginAndReturnRefreshToken(&DeviceCodeResponse{
		DeviceCode:      "dc",
		UserCode:        "uc",
		VerificationUri: "https://example.com/verify",
		Interval:        1,
	}, cb)
	if err != nil {
		t.Fatalf("LoginAndReturnRefreshToken() error = %v", err)
	}
	if got != "got-it" {
		t.Fatalf("got refresh %q, want %q", got, "got-it")
	}
	if len(statuses) == 0 {
		t.Fatal("expected at least one callback message")
	}
}

func TestLoginAndReturnRefreshToken_MissingRefresh(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": "x",
			"token_type":   "Bearer",
			"issued_at":    time.Now().UnixMilli(),
		})
	}))
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	_, err := LoginAndReturnRefreshToken(&DeviceCodeResponse{DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://example.com/v"}, nil)
	if err == nil {
		t.Fatal("expected error when refresh_token is missing")
	}
}

func TestLoginAndReturnRefreshToken_PollError(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "access_denied"})
	}))
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	_, err := LoginAndReturnRefreshToken(&DeviceCodeResponse{DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://example.com/v"}, nil)
	if err == nil {
		t.Fatal("expected error when poll fails")
	}
}

func TestSetAndGetEphemeralRemotes(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	if getEphemeralRemotes() != nil {
		t.Fatal("expected nil remotes when no session")
	}
	setEphemeralRemotes([]metadata.ManifestRemote{{Name: "r1"}})
	got := getEphemeralRemotes()
	if len(got) != 1 || got[0].Name != "r1" {
		t.Fatalf("unexpected remotes: %+v", got)
	}
}

func TestClearEphemeralSession(t *testing.T) {
	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})
	if !HasEphemeralSession() {
		t.Fatal("expected active session after set")
	}
	ClearEphemeralSession()
	if HasEphemeralSession() {
		t.Fatal("expected session to be cleared")
	}
	if getEphemeralAuth() != nil {
		t.Fatal("expected nil auth after clear")
	}
}
