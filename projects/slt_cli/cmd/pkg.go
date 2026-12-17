/*******************************************************************************
 * @file
 * @brief The CLI command group for recipe packages and release streams.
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
	rootCmd.AddCommand(pkgCmd)
}

var pkgCmd = &cobra.Command{
	Use:     "pkg",
	Short:   "Manage recipe packages and release-stream helpers",
	Long:    `Commands that operate on pkg.slt recipes (lint, add, remove, upgrade).`,
	GroupID: "package",
	Run: func(cmd *cobra.Command, _ []string) {
		cmd.Help()
	},
}
