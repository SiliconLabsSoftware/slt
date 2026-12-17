/*******************************************************************************
 * @file
 * @brief The SLT authentication service interface and constructor.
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

// AuthAPI is the surface used by callers outside the auth package (CLI, web
// server). It is mocked in tests; Manager is the concrete implementation.
type AuthAPI interface {
	// Device-code login.
	FetchDeviceCode() (*DeviceCodeResponse, error)
	GetVerificationURLWithUserCode(verificationURI, userCode string) string

	// Login variants:
	//   - LoginWithDeviceCode: poll, fetch userinfo, persist.
	//   - CompleteDeviceCodeLogin: poll and fetch userinfo without persisting.
	//   - LoginAndReturnRefreshToken: poll and return the refresh token only.
	LoginWithDeviceCode(dc *DeviceCodeResponse, cb StatusCallback) (*LoginResult, error)
	CompleteDeviceCodeLogin(dc *DeviceCodeResponse, cb StatusCallback) (*LoginResult, error)
	LoginAndReturnRefreshToken(dc *DeviceCodeResponse, cb StatusCallback) (string, error)

	// SaveAuth persists the result of CompleteDeviceCodeLogin.
	SaveAuth(token *TokenResponse, user *UserInfo) error

	// LoadEphemeralFromRefreshToken boots a process-scoped session from
	// --token-file or $SLT_SECURE_TOKEN.
	LoadEphemeralFromRefreshToken(refreshToken string) error

	CheckAuthStatus() (*AuthStatus, error)
	DeleteAuth() error

	// GetAccessToken returns a current valid access token, refreshing it if
	// it is expired or near expiry. Returns ("", nil) when no session is
	// active so callers can degrade gracefully (e.g. skip remote-auth on
	// anonymous installs). Returns ("", err) only on unexpected failures
	// such as keyring I/O or refresh failures with a still-valid refresh
	// token.
	GetAccessToken() (string, error)
}

// NewAuthAPI returns the shared Manager as an AuthAPI.
func NewAuthAPI() AuthAPI { return defaultManager }

var _ AuthAPI = (*Manager)(nil)
