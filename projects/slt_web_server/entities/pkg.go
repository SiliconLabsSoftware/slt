/*******************************************************************************
 * @file
 * @brief The server-side representation of a package.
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

package entities

type Pkg struct {
	Id            string   `json:"id"`
	Version       string   `json:"version"`
	Label         string   `json:"label"`
	Description   string   `json:"description"`
	Icon          string   `json:"icon"`
	PackageType   string   `json:"packageType"`
	InstallerType string   `json:"installerType"`
	Installations []string `json:"installations"`
	Dependencies  []Pkg    `json:"dependencies"`
}
