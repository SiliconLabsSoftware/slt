/*******************************************************************************
 * @file
 * @brief Command-line lookup of installed packages in global or project context.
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

var argIsAll bool
var argSlconfFile string
var argIgnoreSlconf bool

func init() {
	rootCmd.AddCommand(locateCmd)

	locateCmd.Flags().BoolVar(&argIsAll, "all", false, "Show all installed packages. By default only the latest version is found.")
	setSlconfLocateSlconfFlags(locateCmd)
}

// shared by Where and Locate -- sets up the semantically identical flags common to both commands
func setSlconfLocateSlconfFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&argSlconfFile, "slconf", "",
		"Path to the slconf file to use to reduce locate scope to a specific context. If omitted (and not using --ignore-slconf) uses the .slconf in the current directory, erroring if there is more than one.")
	cmd.Flags().BoolVar(&argIgnoreSlconf, "ignore-slconf", false, "Turns off auto-detection of .slconf files in current directory, forcing the command to use the global state.")

	// additional restrictions on arguments
	cmd.MarkFlagsMutuallyExclusive("slconf", "ignore-slconf")
}

var locateCmd = &cobra.Command{
	Use:     "locate [id | id/version | id/version@user[/channel] ...]",
	Short:   "Locate installed packages either globally or via .slconf context",
	Long:    `Print out the list of installed packages [id | id/version | id/version@user[/channel] ...]. If an .slconf is used, only finds packages that make up the dependencies used in the .slconf.`,
	GroupID: "package",
	Run: func(cmd *cobra.Command, args []string) {
		var argsMap = commands.Args{}
		argsMap[metadata.ArgJsonOutput] = argJsonOutput

		err := validateSltRefs(args)
		checkErr(err)

		valve := activateOutputSafetyValveIfJson()

		argsMap["ids"] = args
		argsMap[metadata.ArgSlconfFile] = argSlconfFile
		argsMap["uncOutput"] = isUncOutput()

		// CLI default opts into context-aware locate and latest version only, hence these settings are inverted.
		argsMap[metadata.ArgUseSlconf] = !argIgnoreSlconf
		argsMap[metadata.ArgLimitLatestVersion] = !argIsAll

		results, err := coreAPI.Locate(argsMap)
		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
