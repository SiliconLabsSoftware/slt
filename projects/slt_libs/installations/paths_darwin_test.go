//go:build darwin

/*******************************************************************************
 * @file
 * @brief Tests macOS alias handling and path comparison for installation roots.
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

import "testing"

import "github.com/stretchr/testify/require"

func TestIsSystemSymlinkAliasAcceptsOnlyMacOSCompatibilityAliases(t *testing.T) {
	require.True(t, isSystemSymlinkAlias("/var"))
	require.False(t, isSystemSymlinkAlias("/var/folders"))
	require.False(t, isSystemSymlinkAlias("/not-a-system-alias"))
}
