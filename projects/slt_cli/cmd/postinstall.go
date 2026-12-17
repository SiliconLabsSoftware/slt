/*******************************************************************************
 * @file
 * @brief Command-line invocation of archive postinstall hooks.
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
	"slt/slt_core/commands"
	"slt/slt_core/metadata"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(postinstallCmd)
	postinstallCmd.Hidden = true // Hidden from help and usage output
}

var postinstallCmd = &cobra.Command{
	Use:   "postinstall <id[/version]>",
	Short: "Run postinstall hook for an installed archive package",
	Long:  `Run the postinstall function from apack.json for a specific installed archive package. If version is not specified, the latest installed version will be used.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var argsMap = commands.Args{}
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap["ref"] = args[0]
		argsMap["uncOutput"] = isUncOutput()

		valve := activateOutputSafetyValveIfJson()
		results, err := coreAPI.RunPostInstall(argsMap)
		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
