/*******************************************************************************
 * @file
 * @brief Display of catalogued installations in the CLI.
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

var printInstallationListFunc = printInstallationList

func init() {
	settingsInstallationCmd.AddCommand(settingsInstallationListCmd)
}

var settingsInstallationListCmd = &cobra.Command{
	Use:   "list",
	Short: "List SLT installations",
	Long: `List remembered SLT installations.

The active installation is listed first and marked. Remaining entries follow
catalog creation order. Catalogued paths that are absent from disk are marked
as missing.`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, _ []string) {
		result, err := coreAPI.InstallationList()
		if err != nil {
			checkErr(err)
			return
		}
		if err := printInstallationListFunc(cmd.OutOrStdout(), result); err != nil {
			checkErr(err)
		}
	},
}
