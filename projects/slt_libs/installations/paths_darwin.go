//go:build darwin

/*******************************************************************************
 * @file
 * @brief MacOS alias handling and path comparison for installation roots.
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
	"path/filepath"
)

// isNetworkPath is false on macOS: UNC is a Windows path form, not a macOS
// filesystem path.
func isNetworkPath(string) bool { return false }

// isPlatformAlias has no additional macOS alias check. The common code rejects
// symbolic links, except for the OS-managed compatibility aliases below.
func isPlatformAlias(fs.FileInfo) bool { return false }

// isSystemSymlinkAlias permits only macOS's root-owned compatibility aliases.
// In particular, os.TempDir can be reported below /var while /var resolves to
// /private/var. Resolving and checking the exact target keeps user-created
// symbolic links rejected.
func isSystemSymlinkAlias(path string) bool {
	expectedTargets := map[string]string{
		"/etc": "/private/etc",
		"/tmp": "/private/tmp",
		"/var": "/private/var",
	}
	expected, ok := expectedTargets[path]
	if !ok {
		return false
	}
	resolved, err := filepath.EvalSymlinks(path)
	return err == nil && filepath.Clean(resolved) == expected
}

// pathComparisonIsCaseInsensitive is false by default. Although the usual
// macOS volume is case-insensitive, case-sensitive volumes are supported too.
func pathComparisonIsCaseInsensitive() bool { return false }
