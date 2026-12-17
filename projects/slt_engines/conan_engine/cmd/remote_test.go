/*******************************************************************************
 * @file
 * @brief Tests the command group for managing Conan remotes.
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

package cmd

import "testing"

/*
	Cmd: remote <no_args>
	System Level Test: No arguments. Test using rootCmd.
*/
func TestRemoteNoArgs(t *testing.T) {
	args := []string{"remote"}
	expectedOutputStrings := []string{"Use this command to add, edit and remove Conan repositories from the Conan remote registry.", "Usage:", "Flags:"}

	RootSystemLevelTester(args, expectedOutputStrings, t)

}
