/*******************************************************************************
 * @file
 * @brief Installation catalog list and entry representations.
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

//Package metadata implementation
package metadata

// InstallationInfo describes one catalogued SLT installation. Missing is true
// when the catalogued path is absent from disk or is not a directory.
type InstallationInfo struct {
	Path         string `json:"path"`
	Missing      bool   `json:"missing"`
	PackageCount *int   `json:"packageCount,omitempty"`
}

// InstallationList is the reusable result of an installation catalog query.
// Active identifies the active installation; Installations always places its
// corresponding entry first, with remaining entries in creation order.
type InstallationList struct {
	Active            string             `json:"active"`
	Installations     []InstallationInfo `json:"installations"`
	LocationConfirmed bool               `json:"locationConfirmed"`
}
