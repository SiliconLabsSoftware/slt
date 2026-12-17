/*******************************************************************************
 * @file
 * @brief The installer remote metadata model.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

//Package metadata implementation
package metadata

//Remote struct
type Remote struct {
	Name      string `json:"name,omitempty"`
	Url       string `json:"url,omitempty"`
	VerifySsl bool   `json:"verify_ssl,omitempty"`
	Enabled   bool   `json:"enabled,omitempty"`
}
