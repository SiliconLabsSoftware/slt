/*******************************************************************************
 * @file
 * @brief Handling of editable package removal in the archive engine.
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

//Package sltengine implementation
package sltengine

import (
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

/*
Remove local package without deleting its contents. Companion function of Register().

IMPORTANT: command is no operation; function exist to satisfy the interface.
Acceptable packages: applications (i.e. IAR, Simplicity Commander) and editable conan package.

@param packageId - one or more package IDs separated by semicolon (e.g. pkgID1;pkgID2) to
unregister, e.g. "iar-arm/1.0.0" or "bluetooth_sdk/1.0.0"
@return on success, JSON string with removed package data and nil for error; on failure,
empty string and error with cause
*/
func (context *SltEngine) EditableRemove(packageIds string) ([]metadata.LocalPackage, error) {
	logger.Log("Archive Engine::EditableRemove:: arguments - packageId: '%s'. command is no operation.", packageIds)

	// Parse: parse pkg ID
	return []metadata.LocalPackage{}, nil

}
