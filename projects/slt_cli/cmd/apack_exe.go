/*******************************************************************************
 * @file
 * @brief Executable path lookup for an apack.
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
	"slt/slt_core/metadata"
	"strings"

	"github.com/spf13/cobra"
)

var (
	apackExeName string
)

// apackExeCmd represents the apack exe command
var apackExeCmd = &cobra.Command{
	Use:   "exe [packageId]",
	Short: "Returns path to the apack executable",

	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			printResult("", fmt.Errorf("please provide exactly one packageId"))
		}
		apackRegistry, argsMap := prepareApackArgs()
		argsMap["id"] = args[0]

		apacks, _, err := coreAPI.LocateApacks(apackRegistry, argsMap)
		if err != nil {
			printResult("", err)
		}
		var finalApack metadata.ApackStruct
		if len(apacks) == 0 {
			printResult("", fmt.Errorf("apack for %s package not found", args[0]))
		} else {
			finalApack = apacks[0]
		}
		exeData, err := apackApi.PrepareExe(apackExeName, &finalApack)
		if err != nil {
			printResult("", err)
		}
		if utilSystemAPI.OSIsNotExist(exeData.Path) {
			printResult("", fmt.Errorf("executable for apack %s is found: %s but not actually exists", args[0], exeData.Path))
		}
		exeArgs := ""
		res := exeData.Path
		if len(exeData.Args) > 0 {
			exeArgs = strings.Join(exeData.Args, " ")
			res += " " + exeArgs
		}
		if argJsonOutput {
			fmt.Printf(`{"exe": "%s"}`+"\n", res)
		} else {
			fmt.Printf("%s\n", res)
		}
	},
}

func init() {
	apackCmd.AddCommand(apackExeCmd)

	apackExeCmd.Flags().BoolVarP(&apackAll, "all", "a", false, "list all available apack executables for all versions")
	apackExeCmd.Flags().StringVarP(&apackExeName, "exe", "e", "", "name of the apack executable")
}
