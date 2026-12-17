/*******************************************************************************
 * @file
 * @brief Display of effective SLT configuration defaults.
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
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"slt/slt_libs/assets"
)

var defaultAll bool

func init() {
	rootCmd.AddCommand(defaultCmd)
	defaultCmd.Flags().BoolVar(&defaultAll, "all", false, "display all available information")
}

var defaultCmd = &cobra.Command{
	Use:    "default",
	Hidden: true,
	Short:  "This command lists the default values that slt will operate with.",
	Long: `This command lists the default values that slt will operate with.

Without flags, prints the assetsManifest value from the active SLT configuration.

With --all, print every key from the active configuration as "key: value".`,
	Run: func(_ *cobra.Command, _ []string) {
		if defaultAll {
			printAllDefaultSettings()
			return
		}

		val, err := utilAPI.GetConfigVal(assets.AssetTypeManifest)
		checkErr(err)
		fmt.Println(val)
	},
}

func printAllDefaultSettings() {
	settings := utilAPI.GetSettings()
	keys := make([]string, 0, len(settings))
	for key := range settings {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	var lines []string
	for _, key := range keys {
		lines = append(lines, fmt.Sprintf("%s: %s", key, settings[key]))
	}
	fmt.Println(strings.Join(lines, "\n"))
}
