/*******************************************************************************
 * @file
 * @brief The CLI command group for recipe lockfiles.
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

import "github.com/spf13/cobra"

func init() {
	rootCmd.AddCommand(lockCmd)
}

var lockCmd = &cobra.Command{
	Use:     "lock",
	Short:   "Manage lockfiles",
	Long:    `Create and update SLT lockfiles.`,
	GroupID: "package",
	Run: func(cmd *cobra.Command, _ []string) {
		cmd.Help()
	},
}
