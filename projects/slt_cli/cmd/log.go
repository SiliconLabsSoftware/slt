/*******************************************************************************
 * @file
 * @brief The CLI command group for SLT logs.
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

//Package cmd implementation
package cmd

import (
	"github.com/spf13/cobra"
)

// apackCmd represents the apack parent command
var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Manange SLT logging",
	Long:  `The log command provides subcommands to manange SLT logging.`,
}

func init() {
	rootCmd.AddCommand(logCmd)
}
