/*******************************************************************************
 * @file
 * @brief Salesforce response models and error extraction.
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

package metadata

import "fmt"

// SFResponse is the common envelope for all Salesforce Studio API responses.
// The Data field type varies by endpoint.
type SFResponse[T any] struct {
	Success   bool    `json:"success"`
	Message   string  `json:"message"`
	ErrorCode *string `json:"errorCode"`
	Data      T       `json:"data"`
}

// Err returns an error if the response indicates failure, nil otherwise.
func (r SFResponse[T]) Err() error {
	if r.Success {
		return nil
	}
	errCode := ""
	if r.ErrorCode != nil {
		errCode = *r.ErrorCode
	}
	return fmt.Errorf("%s (errorCode: %s)", r.Message, errCode)
}

// IsValidUserData is the Data payload from the isValidUser Salesforce API.
type IsValidUserData struct {
	IsValid bool `json:"isValid"`
}

// IsValidatedData is the Data payload from the isValidated Salesforce API.
type IsValidatedData struct {
	IsValidated bool `json:"isValidated"`
}

// ArchiveURLData is the Data payload from the getArchiveURLForUser Salesforce API.
type ArchiveURLData struct {
	URL string `json:"url"`
}
