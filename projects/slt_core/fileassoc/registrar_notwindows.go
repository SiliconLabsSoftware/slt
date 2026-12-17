//go:build !windows

/*******************************************************************************
 * @file
 * @brief The Windows registrar fallback on non-Windows platforms.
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

//Package fileassoc implementation
package fileassoc

// newWindowsRegistrar is never selected outside Windows; the stub keeps the
// package compiling on every OS.
func newWindowsRegistrar() registrar {
	return unsupportedRegistrar{goos: "windows"}
}
