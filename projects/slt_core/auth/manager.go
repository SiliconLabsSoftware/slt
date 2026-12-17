/*******************************************************************************
 * @file
 * @brief Coordination of device login and credential management.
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

// Manager is the concrete implementation of AuthAPI. It currently delegates
// to the package-level functions; future refactors can move dependencies
// (keyring, storage paths, HTTP client) onto the struct.
type Manager struct{}

// NewManager returns a Manager bound to the package defaults.
func NewManager() *Manager { return &Manager{} }

// defaultManager backs NewAuthAPI and the package-level API.
var defaultManager = NewManager()

// FetchDeviceCode requests a device code from the OAuth server.
func (m *Manager) FetchDeviceCode() (*DeviceCodeResponse, error) { return FetchDeviceCode() }

// CompleteDeviceCodeLogin polls for a token and fetches user info without
// persisting anything.
func (m *Manager) CompleteDeviceCodeLogin(dc *DeviceCodeResponse, cb StatusCallback) (*LoginResult, error) {
	return CompleteDeviceCodeLogin(dc, cb)
}

// LoginWithDeviceCode runs CompleteDeviceCodeLogin and persists the result.
func (m *Manager) LoginWithDeviceCode(dc *DeviceCodeResponse, cb StatusCallback) (*LoginResult, error) {
	return LoginWithDeviceCode(dc, cb)
}

// LoginAndReturnRefreshToken performs a device-code login and returns the
// refresh token without persisting anything. Used by `slt login --export-token`.
func (m *Manager) LoginAndReturnRefreshToken(dc *DeviceCodeResponse, cb StatusCallback) (string, error) {
	return LoginAndReturnRefreshToken(dc, cb)
}

// LoadEphemeralFromRefreshToken boots an in-memory session for the current
// process from a refresh token. Used by --token-file / $SLT_SECURE_TOKEN.
func (m *Manager) LoadEphemeralFromRefreshToken(refreshToken string) error {
	return LoadEphemeralFromRefreshToken(refreshToken)
}

// SaveAuth persists a token and optional user info.
func (m *Manager) SaveAuth(token *TokenResponse, user *UserInfo) error {
	return SaveAuth(token, user)
}

// DeleteAuth removes persisted session data.
func (m *Manager) DeleteAuth() error { return DeleteAuth() }

// GetAuth returns the current session or (nil, nil) if none.
func (m *Manager) GetAuth() (*Auth, error) { return GetAuth() }

// Status reports the current authentication state without side effects.
func (m *Manager) Status() (*AuthStatus, error) { return Status() }

// CheckAuthStatus returns Status after refreshing or pruning as needed.
func (m *Manager) CheckAuthStatus() (*AuthStatus, error) { return CheckAuthStatus() }

// EnsureValidAccessToken refreshes the access token when expired or near
// expiry.
func (m *Manager) EnsureValidAccessToken() error { return EnsureValidAccessToken() }

// GetAccessToken returns the current valid access token (refreshing if
// needed). See AuthAPI.GetAccessToken for the contract.
func (m *Manager) GetAccessToken() (string, error) { return GetAccessToken() }

// GetVerificationURLWithUserCode appends user_code to verificationURI.
func (m *Manager) GetVerificationURLWithUserCode(verificationURI, userCode string) string {
	return GetVerificationURLWithUserCode(verificationURI, userCode)
}
