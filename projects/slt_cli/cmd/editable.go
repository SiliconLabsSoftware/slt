/*******************************************************************************
 * @file
 * @brief The command group for locally registered packages.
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

var editableCmd = &cobra.Command{
	Use:     "editable",
	Short:   "Manage registered packages on local filesystem not installed from server/remote",
	Long:    "Manage registered packages on local filesystem not installed from server/remote. Acceptable packages: editable conan package or application (e.g. IAR toolchain).",
	GroupID: "package",
}

func init() {
	rootCmd.AddCommand(editableCmd)
	editableCmd.AddCommand(editableAddCmd)
	editableCmd.AddCommand(editableRemoveCmd)
}
