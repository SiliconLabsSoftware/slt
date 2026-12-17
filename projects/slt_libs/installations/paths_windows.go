//go:build windows

/*******************************************************************************
 * @file
 * @brief Windows network path, reparse point, and case comparison rules.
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

import (
	"io/fs"
	"strings"
	"syscall"
)

// isNetworkPath rejects Windows UNC paths before filesystem access.
func isNetworkPath(path string) bool {
	return strings.HasPrefix(strings.ReplaceAll(path, "/", `\`), `\\`)
}

// isPlatformAlias rejects Windows reparse points, including junctions. Go's
// ModeSymlink check covers symbolic links; this handles the remaining reparse
// point kinds that must not become installation roots or ancestors.
func isPlatformAlias(info fs.FileInfo) bool {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// isSystemSymlinkAlias is false on Windows. Windows aliases are rejected as
// reparse points by isPlatformAlias.
func isSystemSymlinkAlias(string) bool { return false }

// pathComparisonIsCaseInsensitive follows Windows filesystem path semantics.
func pathComparisonIsCaseInsensitive() bool { return true }
