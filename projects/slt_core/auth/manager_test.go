/*******************************************************************************
 * @file
 * @brief Tests coordination of device login and credential management.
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
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestManager_VerificationURLWithUserCode(t *testing.T) {
	m := NewManager()
	got := m.GetVerificationURLWithUserCode("https://login.example.com/connect", "ABC123")
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	if u.Query().Get("user_code") != "ABC123" {
		t.Errorf("expected user_code query param, got %s", got)
	}
}

func TestManager_DelegatesAreNonNilAndStable(t *testing.T) {
	m := NewManager()
	if m == nil {
		t.Fatal("NewManager returned nil")
	}
	// AuthAPI interface compliance is asserted at compile time via
	// `var _ AuthAPI = (*Manager)(nil)`; this just ensures NewAuthAPI
	// returns a usable value.
	api := NewAuthAPI()
	if api == nil {
		t.Fatal("NewAuthAPI returned nil")
	}
	if _, ok := api.(*Manager); !ok {
		t.Fatalf("NewAuthAPI should return *Manager, got %T", api)
	}
}

// TestManager_WrapperDelegation covers every Manager method in its simplest
// "no session" form. For read-ish/idempotent methods we just assert the call
// returns without panicking. For action methods we exercise error paths that
// don't require a live OAuth server.
func TestManager_WrapperDelegation(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	ctrl, _ := setupTestAuthStorage(t)
	defer ctrl.Finish()
	defer cleanupTestAuthStorage(t)
	setupMockKeyring(t)

	m := NewManager()

	if _, err := m.Status(); err != nil {
		t.Errorf("Status() error = %v", err)
	}
	if _, err := m.GetAuth(); err != nil {
		t.Errorf("GetAuth() error = %v", err)
	}
	if err := m.EnsureValidAccessToken(); err != nil {
		t.Errorf("EnsureValidAccessToken() error = %v", err)
	}
	if _, err := m.CheckAuthStatus(); err != nil {
		t.Errorf("CheckAuthStatus() error = %v", err)
	}

	// LoadEphemeralFromRefreshToken with empty input -> error path; also
	// ensures the Manager method reaches the package function.
	if err := m.LoadEphemeralFromRefreshToken(""); err == nil {
		t.Error("LoadEphemeralFromRefreshToken(\"\") should error")
	}

	// DeleteAuth is idempotent and should not error with no session.
	if err := m.DeleteAuth(); err != nil {
		t.Errorf("DeleteAuth() error = %v", err)
	}
}

func TestManager_SaveAuth_RejectsEphemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})

	m := NewManager()
	err := m.SaveAuth(&TokenResponse{AccessToken: "a"}, nil)
	if err != ErrEphemeralActive {
		t.Errorf("expected ErrEphemeralActive, got %v", err)
	}
}

// managerOAuthServer returns an httptest server that serves device-code,
// token exchange, and userinfo endpoints with the supplied user email.
func managerOAuthServer(t *testing.T, email string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/oauth2/token"):
			// Differentiate device-code request vs token exchange by checking
			// the form values.
			_ = r.ParseForm()
			if r.Form.Get("response_type") == "device_code" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"device_code":      "dc",
					"user_code":        "uc",
					"verification_uri": "https://example.com/verify",
					"interval":         1,
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token":  "a",
				"refresh_token": "r",
				"token_type":    "Bearer",
				"issued_at":     time.Now().UnixMilli(),
			})
		case strings.HasSuffix(r.URL.Path, "/oauth2/userinfo"):
			_ = json.NewEncoder(w).Encode(map[string]string{
				"user_id":     "u-1",
				"email":       email,
				"given_name":  "Ada",
				"family_name": "Lovelace",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestManager_FetchDeviceCode(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := managerOAuthServer(t, "x@y.z")
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	m := NewManager()
	dc, err := m.FetchDeviceCode()
	if err != nil {
		t.Fatalf("FetchDeviceCode() error = %v", err)
	}
	if dc.UserCode != "uc" || dc.DeviceCode != "dc" {
		t.Fatalf("unexpected device code: %+v", dc)
	}
}

func TestManager_CompleteDeviceCodeLogin(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := managerOAuthServer(t, "ada@example.com")
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	m := NewManager()
	result, err := m.CompleteDeviceCodeLogin(&DeviceCodeResponse{
		DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://example.com/v", Interval: 1,
	}, nil)
	if err != nil {
		t.Fatalf("CompleteDeviceCodeLogin() error = %v", err)
	}
	if result.Token == nil || result.Token.AccessToken != "a" {
		t.Fatalf("unexpected token: %+v", result.Token)
	}
	if result.UserInfo == nil || result.UserInfo.Email != "ada@example.com" {
		t.Fatalf("unexpected user info: %+v", result.UserInfo)
	}
}

func TestManager_LoginAndReturnRefreshToken(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := managerOAuthServer(t, "ada@example.com")
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	m := NewManager()
	got, err := m.LoginAndReturnRefreshToken(&DeviceCodeResponse{
		DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://example.com/v",
	}, nil)
	if err != nil {
		t.Fatalf("LoginAndReturnRefreshToken() error = %v", err)
	}
	if got != "r" {
		t.Fatalf("got refresh %q, want %q", got, "r")
	}
}

func TestManager_LoginWithDeviceCode_PersistsOrRejectsEphemeral(t *testing.T) {
	ClearEphemeralSession()
	defer ClearEphemeralSession()

	srv := managerOAuthServer(t, "ada@example.com")
	defer srv.Close()
	defer setOAuthBaseURL(t, srv.URL)()

	// With an ephemeral session active, persistence must be refused.
	setEphemeralAuth(&Auth{Token: &Token{AccessToken: "x"}})
	m := NewManager()
	_, err := m.LoginWithDeviceCode(&DeviceCodeResponse{
		DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://example.com/v",
	}, nil)
	if err == nil {
		t.Fatal("LoginWithDeviceCode should return ErrEphemeralActive while ephemeral")
	}

	// Clearing the ephemeral session and retrying should persist to the mock keyring.
	ClearEphemeralSession()
	setupMockKeyring(t)

	_, err = m.LoginWithDeviceCode(&DeviceCodeResponse{
		DeviceCode: "dc", UserCode: "uc", VerificationUri: "https://example.com/v",
	}, func(string) {})
	if err != nil {
		t.Fatalf("LoginWithDeviceCode() error = %v", err)
	}
}

// avoid unused imports if certain tests are removed
var _ = url.Parse
