/*******************************************************************************
 * @file
 * @brief The command group for managing Conan remotes.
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

import (
	"github.com/spf13/cobra"
)

// remoteCmd represents the remote command
var remoteCmd = &cobra.Command{
	Use:   "remote",
	Short: "Manage the Conan remote repositories",
	Long:  `Use this command to add, edit and remove Conan repositories from the Conan remote registry.`,
}

func init() {
	// add subcommands to remoteCmd.
	// NB: 1) subcommand variable declarations must have capital first
	// letter to export them, so that code in other packages can access
	// them. 2) subcommand variables are referenced here by package name.
	remoteCmd.AddCommand(remoteAddCmd)
	remoteCmd.AddCommand(remoteClearAuthCmd)
	remoteCmd.AddCommand(remoteDisableCmd)
	remoteCmd.AddCommand(remoteEnableCmd)
	remoteCmd.AddCommand(remoteListCmd)
	remoteCmd.AddCommand(remoteLoginCmd)
	remoteCmd.AddCommand(remoteRemoveCmd)
	remoteCmd.AddCommand(remoteUpdateCmd)
}
