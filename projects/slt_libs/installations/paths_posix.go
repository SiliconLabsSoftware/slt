//go:build !windows && !darwin

/*******************************************************************************
 * @file
 * @brief POSIX path and alias checks for installation roots outside macOS.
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

package installations

import "io/fs"

// isNetworkPath is false on POSIX: UNC is a Windows path form, not a POSIX
// filesystem path. Mounted filesystems retain native POSIX path semantics.
func isNetworkPath(string) bool { return false }

// isPlatformAlias has no additional portable POSIX alias check. The common
// code rejects symbolic links on every platform.
func isPlatformAlias(fs.FileInfo) bool { return false }

// isSystemSymlinkAlias is false on POSIX systems other than macOS. macOS has
// a small set of OS-managed compatibility aliases which are handled separately.
func isSystemSymlinkAlias(string) bool { return false }

// pathComparisonIsCaseInsensitive is false on non-macOS POSIX systems.
func pathComparisonIsCaseInsensitive() bool { return false }
