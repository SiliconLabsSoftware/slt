/*******************************************************************************
 * @file
 * @brief Invocation of a named apack command.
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
	"slt/slt_libs/logger"
	"strings"

	"github.com/spf13/cobra"
)

var (
	apackFuncName string
	apackArgs     []string
	apackSilent   bool
)

// apackRunCmd represents the apack run command
var apackRunCmd = &cobra.Command{
	Use:   "run [packageId]",
	Short: "Run an apack command",
	Long: `Execute a command from an apack.
	
This command runs a specific command provided by an apack.`,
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

		// Convert apackArgs slice (arg=val) to ApackArgsMap
		apackArgsMap := make(metadata.ApackArgsMap)
		for _, arg := range apackArgs {
			parts := strings.SplitN(arg, "=", 2)
			if len(parts) != 2 {
				printResult("", fmt.Errorf("invalid argument format: %s (expected arg=value)", arg))
				return
			}
			key := parts[0]
			value := parts[1]

			if _, exists := apackArgsMap[key]; exists {
				// Append to existing slice if key already exists
				curVal := apackArgsMap[key]
				switch v := curVal.(type) {
				case string:
					apackArgsMap[key] = []string{v, value}
				case []string:
					apackArgsMap[key] = append(v, value)
				}
			} else {
				apackArgsMap[key] = value
			}
		}

		apackLog := strings.Join(apackArgs, " ")
		logger.Log("CLI run apack for %s pkg: func: %s, args: %s", args[0], apackFuncName, apackLog)

		params := &metadata.ApackParams{ArgsMap: apackArgsMap}
		if apackSilent {
			params.Consumer = apackRunLineConsumer
		} else {
			params.InheritStdio = true
		}
		_, err = apackApi.RunApackFunc(&finalApack, apackFuncName, params)
		if !exitIfToolError(err) {
			printResult("", err)
		}
	},
}

func init() {
	apackCmd.AddCommand(apackRunCmd)

	apackRunCmd.Flags().StringVarP(&apackFuncName, "func", "f", "", "apack function name; required")
	apackRunCmd.MarkFlagRequired("func")
	// StringArray (not StringSlice) so values containing commas, e.g. -a "arg=v1,v2", are kept intact.
	apackRunCmd.Flags().StringArrayVarP(&apackArgs, "args", "a", []string{}, "Specify arguments as arg=value strings, note: you have to place -a before each pair arg=value")
	apackCmd.PersistentFlags().BoolVarP(&apackSilent, "silent", "s", false, "Suppress stdout and stderr from apack executables")

}

func apackRunLineConsumer(line string) {
	if apackSilent {
		logger.Log("%s", line)
		return
	}

	if argJsonOutput {
		fmt.Printf(`{"line": "%s"}`+"\n", line)
	} else {
		fmt.Printf("%s\n", line)
	}
}
