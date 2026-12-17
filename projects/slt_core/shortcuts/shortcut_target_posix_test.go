//go:build !windows

/*******************************************************************************
 * @file
 * @brief Provides platform target substitution for shortcut tests on POSIX systems.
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
	"os"
	"path/filepath"
	"testing"
	slttestlib "slt/slt_test_lib"
)

/*
stubShortcutTarget redirects shortcut creation into a temporary home directory so
tests can run the real Linux/Mac implementation without touching the Desktop or
the Applications folder of the user running the suite. The 'gio' call used to
trust a .desktop file is stubbed as well, since gio is not available on the
build agents.
@return the temporary directory shortcuts are written into
*/
func stubShortcutTarget(t *testing.T) string {
	t.Helper()

	homeDir := slttestlib.TempDir(t)
	if err := os.MkdirAll(filepath.Join(homeDir, "Desktop"), 0775); err != nil {
		t.Fatalf("failed to create test Desktop directory: %v", err)
	}

	gioPath := filepath.Join(homeDir, "gio")
	if err := os.WriteFile(gioPath, []byte("fake gio executable"), 0775); err != nil {
		t.Fatalf("failed to create fake gio executable: %v", err)
	}

	originalHomeDirFn := getUserHomeDirPosixFn
	getUserHomeDirPosixFn = func() (string, error) {
		return homeDir, nil
	}
	TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH = gioPath
	TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT = "success"

	t.Cleanup(func() {
		getUserHomeDirPosixFn = originalHomeDirFn
		TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH = ""
		TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT = ""
	})

	return homeDir
}
