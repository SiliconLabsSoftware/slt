/*******************************************************************************
 * @file
 * @brief Restoration of default SLT settings from the CLI.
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

//Package cmd implementation
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	settingsCmd.AddCommand(settingsResetCmd)
}

var settingsResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset SLT settings to default ones",
	Long:  `Reset SLT settings to default ones`,
	Run: func(cmd *cobra.Command, args []string) {
		err := utilAPI.DeleteConfig()
		cobra.CheckErr(err)
		fmt.Fprint(cmd.OutOrStdout(), "SLT settings have been reset")
	},
}
