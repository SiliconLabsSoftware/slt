/*******************************************************************************
 * @file
 * @brief SLT-specific Wing API extensions retained for archive install metadata.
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

package w_api

const (
	// Deprecated aliases kept for in-tree callers after upstream URI renames.
	AdapterInfoInput_adapterId        = AdapterGetInfoInput_adapterId
	AdapterConnectionsInput_adapterId = AdapterListConnectionsInput_adapterId

	// Retained for wing/w_rest until these endpoints are removed from callers.
	ApackFunctionRunURI              = "/api/apack/function-run/:functionId" // post
	ApackFunctionRunInput_functionId = "functionId"
	JlinkStatusInfoURI               = "/api/jlink/status" // get

	// Retained HTTP header used by wing/w_http alongside the upstream API version header.
	WingHttpHeaders_wingClientFeatureLevel WingHttpHeaders = "x-wing-client-feature-level"
)

// WingJlinkStatus is retained for wing/w_rest JLinkStatus().
type WingJlinkStatus struct {
	Status string
}
