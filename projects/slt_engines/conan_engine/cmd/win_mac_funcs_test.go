/*******************************************************************************
 * @file
 * @brief Tests conditional addition of Windows UNC path prefixes.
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

package cmd

import "testing"

/**
Unit Test: PrependWinUNCPrefix() prepends the UNC prefix when Windows UNC
handling is enabled and the input path has no prefix.
*/
func TestWinMac_PrependWinUNCPrefix_Success_Enabled(t *testing.T) {
	// skip because this behavior is specific to Windows
	if !IsWindowsOS() {
		t.Skip("Windows UNC prefix behavior is only supported on Windows")
	}

	// enable Windows UNC path handling
	t.Setenv(ENV_VAR_SLT_UNC, "1")
	path := `C:\test\conan`

	// execute UNC prefix handling
	actualPath := PrependWinUNCPrefix(path)

	// verify the UNC prefix is prepended once
	expectedPath := UNC_PATH_PREFIX + path
	if actualPath != expectedPath {
		t.Errorf("Expected UNC-prefixed path to match.\nExpected: %s\nActual: %s\n", expectedPath, actualPath)
	}
}

/**
Unit Test: PrependWinUNCPrefix() returns the original path when Windows UNC
handling is disabled.
*/
func TestWinMac_PrependWinUNCPrefix_Success_Disabled(t *testing.T) {
	// skip because this behavior is specific to Windows
	if !IsWindowsOS() {
		t.Skip("Windows UNC prefix behavior is only supported on Windows")
	}

	// disable Windows UNC path handling
	t.Setenv(ENV_VAR_SLT_UNC, "0")
	path := `C:\test\conan`

	// execute UNC prefix handling
	actualPath := PrependWinUNCPrefix(path)

	// verify the original path is returned
	if actualPath != path {
		t.Errorf("Expected original path to match.\nExpected: %s\nActual: %s\n", path, actualPath)
	}
}

/**
Unit Test: PrependWinUNCPrefix() returns an already UNC-prefixed path without
adding a second prefix when Windows UNC handling is enabled.
*/
func TestWinMac_PrependWinUNCPrefix_Success_AlreadyPrefixed(t *testing.T) {
	// skip because this behavior is specific to Windows
	if !IsWindowsOS() {
		t.Skip("Windows UNC prefix behavior is only supported on Windows")
	}

	// enable Windows UNC path handling with a pre-prefixed path
	t.Setenv(ENV_VAR_SLT_UNC, "1")
	path := UNC_PATH_PREFIX + `C:\test\conan`

	// execute UNC prefix handling
	actualPath := PrependWinUNCPrefix(path)

	// verify the original singly prefixed path is returned
	if actualPath != path {
		t.Errorf("Expected original UNC-prefixed path to match.\nExpected: %s\nActual: %s\n", path, actualPath)
	}
}
