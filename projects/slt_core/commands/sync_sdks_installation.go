/*******************************************************************************
 * @file
 * @brief Synchronization of SDK registry entries when the active installation changes.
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

//Package commands implementation
package commands

import (
	"fmt"

	"slt/slt_core/metadata"
)

// syncSDKsInstallation rebuilds the shared SDK projection from the current
// active installation after its catalog change has committed. It is not on
// CoreAPI; InstallationSet/InstallationDelete will call it after commit.
// Those callers hold the global Core lock. Incremental SyncSDKs stays the
// public path for ordinary package work.
func (context *Core) syncSDKsInstallation() ([]metadata.SiSDK, error) {
	activePkgs, err := context.util.ReadLocals()
	if err != nil {
		return nil, fmt.Errorf("SyncSDKsInstallation: read active local packages: %w", err)
	}

	return context.syncSDKsUnlocked(activePkgs, SimplicitySDKRootID)
}
