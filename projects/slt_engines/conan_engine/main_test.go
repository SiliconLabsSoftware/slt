/*******************************************************************************
 * @file
 * @brief Tests startup of the SLT Conan installer engine.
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

	"slt/slt_engines/conan_engine/cmd"
)

func TestMainHappyPath(t *testing.T) {
	prevTestsRunning := cmd.CONAN_TESTS_RUNNING
	prevArgs := os.Args
	t.Cleanup(func() {
		cmd.CONAN_TESTS_RUNNING = prevTestsRunning
		os.Args = prevArgs
	})

	// Avoid real logger I/O and keep cobra from parsing go test flags.
	cmd.CONAN_TESTS_RUNNING = true
	os.Args = []string{"conan_engine"}

	main()
}
