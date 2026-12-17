/*******************************************************************************
 * @file
 * @brief Sentinel errors for authentication failures.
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

import "errors"

// Sentinel errors for the auth package. Compare with errors.Is.
var (
	// ErrNotAuthenticated indicates no valid authenticated session.
	ErrNotAuthenticated = errors.New("not authenticated")

	// ErrNoAuthData indicates no token or user info is available.
	ErrNoAuthData = errors.New("no auth data")

	// ErrNoRefreshToken indicates a refresh is required but no refresh
	// token is available.
	ErrNoRefreshToken = errors.New("no refresh token available")

	// ErrRefreshTokenExpired indicates the refresh token was unused past
	// the 30-day inactivity window.
	ErrRefreshTokenExpired = errors.New("refresh token expired (30 days of inactivity)")

	// ErrEphemeralActive indicates an ephemeral session is active and
	// persisting auth data is refused.
	ErrEphemeralActive = errors.New("ephemeral session active; refusing to persist auth data")
)
