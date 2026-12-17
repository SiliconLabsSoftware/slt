/*******************************************************************************
 * @file
 * @brief Startup of the SLT command-line application.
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

//Package main implementation
package main

import (
	"slt/slt_cli/cmd"
	"slt/slt_libs/logger"
)

func main() {
	// Single cleanup point - called on normal exit, panic, or signal
	defer func() {
		// Recover from any panic to ensure cleanup runs
		if r := recover(); r != nil {
			logger.LogError("Panic occurred: %v", r)
			logger.FlushLog()
			panic(r) // Re-panic after cleanup
		}
		logger.FlushLog()
	}()

	log := logger.NewAsyncLogger("slt.log")
	logger.SetGlobalLogger(log)

	cmd.Execute()
}
