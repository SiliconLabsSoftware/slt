/*******************************************************************************
 * @file
 * @brief Startup of the SLT Conan installer engine.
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
	"slt/slt_engines/conan_engine/cmd"
)

func main() {
	// Single cleanup point - called on normal exit or panic
	defer func() {
		// Recover from any panic to ensure cleanup runs
		if r := recover(); r != nil {
			cmd.ConanLogError("Panic occurred: %v", r)
			cmd.CloseLogger()
			panic(r) // Re-panic after cleanup
		}
		cmd.CloseLogger()
	}()

	// Initialize logger early in main
	cmd.InitLogger()

	cmd.Execute()
}
