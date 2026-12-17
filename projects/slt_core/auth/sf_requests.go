/*******************************************************************************
 * @file
 * @brief Salesforce requests for user validation, content access, and archive URLs.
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

	"slt/slt_core/metadata"
)

// IsValidUser checks if the current authenticated user is valid.
// POST /services/apexrest/studio/v1/isValidUser
func IsValidUser() (*metadata.SFResponse[metadata.IsValidUserData], error) {
	resp, err := Post("/services/apexrest/studio/v1/isValidUser", map[string]interface{}{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call isValidUser: %w", err)
	}

	var result metadata.SFResponse[metadata.IsValidUserData]
	if err := resp.ParseJSONResponse(&result); err != nil {
		return nil, fmt.Errorf("failed to parse isValidUser response: %w", err)
	}

	if err := result.Err(); err != nil {
		return &result, fmt.Errorf("isValidUser: %w", err)
	}

	return &result, nil
}

// IsValidated checks if the current authenticated user is validated.
// POST /services/apexrest/studio/v1/isValidated
func IsValidated() (*metadata.SFResponse[metadata.IsValidatedData], error) {
	resp, err := Post("/services/apexrest/studio/v1/isValidated", map[string]interface{}{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call isValidated: %w", err)
	}

	var result metadata.SFResponse[metadata.IsValidatedData]
	if err := resp.ParseJSONResponse(&result); err != nil {
		return nil, fmt.Errorf("failed to parse isValidated response: %w", err)
	}

	if err := result.Err(); err != nil {
		return &result, fmt.Errorf("isValidated: %w", err)
	}

	return &result, nil
}

// GetUserContentAccess fetches the restricted content access list for the
// authenticated user.
// POST /services/apexrest/studio/v1/userContentAccess
// Returns the list of restricted manifest remotes the user has access to.
func GetUserContentAccess() ([]metadata.ManifestRemote, error) {
	resp, err := Post("/services/apexrest/studio/v1/userContentAccess", map[string]interface{}{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call userContentAccess: %w", err)
	}

	if !resp.IsSuccess() {
		return nil, fmt.Errorf("userContentAccess returned status %d: %s", resp.StatusCode, resp.BodyString())
	}

	var result metadata.SFResponse[[]metadata.ManifestRemote]
	if err := resp.ParseJSONResponse(&result); err != nil {
		return nil, fmt.Errorf("failed to parse userContentAccess response: %w", err)
	}

	if err := result.Err(); err != nil {
		return nil, fmt.Errorf("userContentAccess: %w", err)
	}

	return result.Data, nil
}

// GetArchiveURLForUser gets the archive URL for a user.
// POST /services/apexrest/studio/v1/getArchiveURLForUser
func GetArchiveURLForUser(archivelink string) (*metadata.SFResponse[metadata.ArchiveURLData], error) {
	body := map[string]interface{}{
		"archiveP2Links": archivelink,
	}
	resp, err := Post("/services/apexrest/studio/v1/getArchiveURLForUser", body, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call getArchiveURLForUser: %w", err)
	}

	var result metadata.SFResponse[metadata.ArchiveURLData]
	if err := resp.ParseJSONResponse(&result); err != nil {
		return nil, fmt.Errorf("failed to parse getArchiveURLForUser response: %w", err)
	}

	if err := result.Err(); err != nil {
		return &result, fmt.Errorf("getArchiveURLForUser: %w", err)
	}

	return &result, nil
}
