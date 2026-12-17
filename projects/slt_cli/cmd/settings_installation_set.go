/*******************************************************************************
 * @file
 * @brief Command-line selection or creation of an installation.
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
	"errors"

	"slt/slt_core/metadata"

	"github.com/spf13/cobra"
)

func init() {
	settingsInstallationCmd.AddCommand(settingsInstallationSetCmd)
}

var settingsInstallationSetCmd = &cobra.Command{
	Use:   "set <path>",
	Short: "Select or create an SLT installation",
	Long: `Select an existing catalogued installation, or create and select a new one.

The path is used as entered. SLT does not append "slt". Relative paths are
resolved from the current working directory. An unregistered destination must
not exist or must be an empty directory. A new destination must not overlap an
existing installation, and its parent must be writable. The active installation
is listed first in the result.`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			checkErr(errors.New("installation path is not provided"))
			return
		}
		result, err := runInstallationMutation("installation set", false, func(stopRunning bool) (metadata.InstallationList, error) {
			return coreAPI.InstallationSet(args[0], stopRunning)
		})
		printInstallationMutationResult(cmd.OutOrStdout(), result, err)
	},
}
