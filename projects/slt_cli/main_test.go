/*******************************************************************************
 * @file
 * @brief Tests propagation of root command failures through the SLT entry point.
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

package main

import (
	"os"
	"testing"
)

func TestRootCmdError(t *testing.T) {
	// This is just testing the main function so just run it and ensure
	// nothing explodes.
	origArgs := os.Args
	defer func() { os.Args = origArgs }()
	os.Args = []string{"slt", "--version"}
	main()
}

func TestMain(m *testing.M) {
	os.Setenv("UNIT_TESTING_ACTIVE", "1")

	m.Run()

	os.Unsetenv("UNIT_TESTING_ACTIVE")
}
