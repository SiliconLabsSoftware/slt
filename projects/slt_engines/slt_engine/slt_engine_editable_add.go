/*******************************************************************************
 * @file
 * @brief Handling of editable package registration in the archive engine.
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
Add local package without installing it from remote. Companion function of Unregister().

IMPORTANT: command is no operation; function exist to satisfy the interface.
slt_core/commands/register.go will handle the work for now.

Acceptable packages: applications (i.e. IAR, Simplicity Commander) and editable conan package.

@param packageId - package ID to register, e.g. "iar-arm/1.0.0" or "bluetooth_sdk/1.0.0"
@param packagePath - path to root directory of package/application
@return on success, JSON string with removed package data and nil for error; on failure,
empty string and error with cause
*/
func (context *SltEngine) EditableAdd(packageId, packagePath string) ([]metadata.LocalPackage, error) {
	logger.Log("Archive Engine::EditableAdd:: arguments - packageId: '%s' / packagePath: '%s'. command is no operation.", packageId, packagePath)

	return []metadata.LocalPackage{}, nil
}
