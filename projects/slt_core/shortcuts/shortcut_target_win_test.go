//go:build windows

/*******************************************************************************
 * @file
 * @brief Provides platform target substitution for shortcut tests on Windows.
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

//Package shortcuts unit tests
package shortcuts

import (
	"testing"
)

/**
 * Use temporary user-location directories for launchers instead of user-owned folders.
 *
 * @param t test context
 * @return On success, temporary directory for launchers
 */
func stubShortcutTarget(t *testing.T) string {
	t.Helper()

	// Use temp directory for launchers instead of user-owned folders.
	tempDir := t.TempDir()

	originalLinuxHomeDir := getUserHomeDirPosixFn
	getUserHomeDirPosixFn = func() (string, error) {
		return tempDir, nil
	}
	originalDesktopFn := getDesktopPathWinApiFn
	originalStartMenuFn := getWindowsStartMenuSilabsFolderFn
	getDesktopPathWinApiFn = func() (string, error) {
		return tempDir, nil
	}
	getWindowsStartMenuSilabsFolderFn = func(*ShortcutsManager) (string, error) {
		return tempDir, nil
	}

	t.Cleanup(func() {
		getUserHomeDirPosixFn = originalLinuxHomeDir
		getDesktopPathWinApiFn = originalDesktopFn
		getWindowsStartMenuSilabsFolderFn = originalStartMenuFn
	})

	return tempDir
}
