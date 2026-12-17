/*******************************************************************************
 * @file
 * @brief Removal of locally installed Wing packages.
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

package w_pkg

import (
	"fmt"
	"slt/wing/w_api"
)

// Uninstalls a given specific package by removing it and potentially any dependencies depending on other parameter settings,
// if possible.
func UninstallPackage(pkgId string, version string, includeDeps bool, force bool) (*w_api.WingLocalPackage, error) {
	// TODO part of later tickets to implement these features here.
	if includeDeps || !force {
		return nil, fmt.Errorf("non-forced package removal or total dependency uninstallation are currently not supported. Cannot uninstall %s %s under these conditions", pkgId, version)
	}

	localPkg, err := RemoveVersionedPackage(pkgId, version, nil)
	if err != nil {
		return nil, fmt.Errorf("could not uninstall %s %s: %v", pkgId, version, err)
	}

	// Package removal has been indicated successful at this point. Return what we removed for clients.
	return localPkg, nil
}
