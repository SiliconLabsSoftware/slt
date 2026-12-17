/*******************************************************************************
 * @file
 * @brief The server-side model for distraction content.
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

type Distraction struct {
	Id          string `json:"id"`
	URL         string `json:"url"`
	Label       string `json:"label"`
	Description string `json:"description"`
	ButtonLabel string `json:"buttonlabel"`
	Icon        string `json:"icon"`
}
