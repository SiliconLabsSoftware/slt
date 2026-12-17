/*******************************************************************************
 * @file
 * @brief CLI reporting of paths for installed package references.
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
	rootCmd.AddCommand(whereCmd)

	setSlconfLocateSlconfFlags(whereCmd)
}

var whereCmd = &cobra.Command{
	Use:   "where [id/version]",
	Short: "Prints out the path to an installed package",
	Long: "Finds the package if it exists, and returns either the location as a string or no results at all.\n" +
		"If an id only is specified, the latest version is found. Otherwise, the specified version is found.",
	GroupID: "package",
	Run: func(_ *cobra.Command, args []string) {
		if err := utilAPI.ValidateRefs(args); err != nil {
			checkErr(err)
		}

		valve := activateOutputSafetyValveIfJson()

		var argsMap = commands.Args{}
		argsMap["ids"] = args
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap["uncOutput"] = isUncOutput()
		argsMap["machineReadable"] = true
		argsMap[metadata.ArgSlconfFile] = argSlconfFile
		argsMap[metadata.ArgUseSlconf] = !argIgnoreSlconf
		argsMap[metadata.ArgLimitLatestVersion] = true

		results, err := coreAPI.Locate(argsMap)
		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
