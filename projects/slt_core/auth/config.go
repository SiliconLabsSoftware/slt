/*******************************************************************************
 * @file
 * @brief OAuth client and endpoint configuration defaults.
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

	"slt/slt_libs/util"
)

// OAuthConfig holds OAuth configuration
type OAuthConfig struct {
	BaseURL  string
	ClientID string
}

// DefaultOAuthConfig returns the default OAuth configuration
// Reads from config (slt.ini or configMap) with keys sfOauthBaseUrl and sfClientId
// GetConfigVal automatically falls back to configMap if not found in slt.ini
// Returns an error if config values cannot be retrieved
func DefaultOAuthConfig() (*OAuthConfig, error) {
	// Initialize utilAPI if not already initialized
	if utilAPI == nil {
		utilAPI = util.NewUtilAPI()
	}

	// Get OAuth base URL from config (configMap fallback is handled by GetConfigVal)
	baseURL, err := utilAPI.GetConfigVal("sfOauthBaseUrl")
	if err != nil {
		return nil, fmt.Errorf("sfOauthBaseUrl not found in config: %w", err)
	}

	// Get client ID from config (configMap fallback is handled by GetConfigVal)
	clientID, err := utilAPI.GetConfigVal("sfClientId")
	if err != nil {
		return nil, fmt.Errorf("sfClientId not found in config: %w", err)
	}

	return &OAuthConfig{
		BaseURL:  baseURL,
		ClientID: clientID,
	}, nil
}
