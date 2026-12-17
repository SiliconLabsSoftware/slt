/*******************************************************************************
 * @file
 * @brief Apack command registration and argument preparation.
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

var (
	apackSlconf     string
	apackSkipSlconf bool
	apackAll        bool
)

// apackCmd represents the apack parent command
var apackCmd = &cobra.Command{
	Use:   "apack",
	Short: "Manage and execute apack commands",
	Long: `The apack command provides subcommands to list, run, and execute 
apack-related operations.`,
}

func init() {
	rootCmd.AddCommand(apackCmd)

	// Add persistent flags that are available to all apack subcommands
	apackCmd.PersistentFlags().StringVar(&apackSlconf, "slconf", "", "Use the specified slconf file to search for the apack function")
	apackCmd.PersistentFlags().BoolVar(&apackSkipSlconf, "skip-slconf", false, "Skip using the slconf file when searching for the apack function")
}

var createApackRegistryFn = createApackRegistry

func prepareApackArgs() (*metadata.ApackRegistry, commands.Args) {
	apackRegistry, err := apackApi.LoadApackRegistry()
	if err != nil {
		if apackRegistry, err = createApackRegistryFn(); err != nil {
			printResult("", err)
		}
	}

	var argsMap = commands.Args{}
	argsMap[metadata.ArgSlconfFile] = apackSlconf
	argsMap["skipSlconf"] = apackSkipSlconf
	argsMap["locateAll"] = apackAll
	return apackRegistry, argsMap
}
