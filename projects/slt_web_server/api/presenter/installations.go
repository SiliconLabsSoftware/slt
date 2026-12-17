/*******************************************************************************
 * @file
 * @brief Success and error responses for installation catalog requests.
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

package presenter

import "slt/slt_core/metadata"

// InstallationAPIError is the stable error envelope used by installation
// management endpoints. Running process details are populated for conflicts;
// Committed indicates that the catalog mutation succeeded before a later
// projection or reconciliation failure.
type InstallationAPIError struct {
	Code         string                    `json:"code"`
	Message      string                    `json:"message"`
	TargetSltDir string                    `json:"targetSltDir,omitempty"`
	Running      []metadata.RunningPackage `json:"running,omitempty"`
	Committed    bool                      `json:"committed,omitempty"`
}

type InstallationResponse struct {
	Status bool                       `json:"status"`
	Data   *metadata.InstallationList `json:"data"`
	Error  *InstallationAPIError      `json:"error"`
}

func InstallationSuccessResponse(data metadata.InstallationList) *InstallationResponse {
	return &InstallationResponse{Status: true, Data: &data}
}

func InstallationFailureResponse(code, message string, data *metadata.InstallationList) *InstallationResponse {
	return &InstallationResponse{
		Status: false,
		Data:   data,
		Error: &InstallationAPIError{
			Code:    code,
			Message: message,
		},
	}
}
