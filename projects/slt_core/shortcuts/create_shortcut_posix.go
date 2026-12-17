//go:build !windows
// +build !windows

/*******************************************************************************
 * @file
 * @brief The Windows shortcut fallback on POSIX systems.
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

//Package shortcuts implementation
package shortcuts

import "slt/slt_core/metadata"

//this func and the file only needed to enable cross-compiling for this code for both Mac, Linux and Windows
func (context *ShortcutsManager) createWinShortcut(_ *metadata.LocalPackage, _ []metadata.PackageShortcutConfig) error {
	return nil
}
