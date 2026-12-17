/*******************************************************************************
 * @file
 * @brief Listing apacks available to the CLI.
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
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"slt/slt_core/metadata"
	"strings"

	"github.com/spf13/cobra"
)

// apackListCmd represents the apack list command
var apackListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available apacks",
	Long: `List all available apacks in the system.
	
This command displays information about installed and available apacks.`,
	Run: func(cmd *cobra.Command, args []string) {
		var (
			apackRegistry *metadata.ApackRegistry
			err           error
		)

		apackRegistry, argsMap := prepareApackArgs()

		apacks, _, err := coreAPI.LocateApacks(apackRegistry, argsMap)
		if err != nil {
			printResult("", err)
		}

		if argJsonOutput {
			type ApackInfo struct {
				PackageId      string                            `json:"packageId,omitempty"`
				PackageVersion string                            `json:"packageVersion,omitempty"`
				ApackId        string                            `json:"apackId,omitempty"`
				Label          string                            `json:"label,omitempty"`
				Description    string                            `json:"description,omitempty"`
				ApackFileName  string                            `json:"apackFileName,omitempty"`
				AiVisibility   string                            `json:"aiVisibility,omitempty"`
				Function       map[string]metadata.ApackFunction `json:"function,omitempty"`
			}
			var apackInfos []ApackInfo
			for _, apack := range apacks {
				var apackInfo ApackInfo
				apackInfo.PackageId = apack.PackageId
				apackInfo.PackageVersion = apack.PackageVersion
				apackInfo.ApackId = apack.Id
				apackInfo.Label = apack.Label
				apackInfo.Description = apack.Description
				apackInfo.ApackFileName = apack.ApackFileName
				apackInfo.AiVisibility = apack.AiVisibility
				apackInfo.Function = apack.Function
				apackInfos = append(apackInfos, apackInfo)

				ret, err := json.MarshalIndent(apackInfos, "", " ")
				if err != nil {
					printResult("", err)
				}
				printResult(string(ret), nil)
			}
		} else {
			for i, apack := range apacks {
				if i != 0 {
					fmt.Println()
				}
				if apack.PackageId != "" {
					fmt.Printf("package Id: %s\n", apack.PackageId)
				}
				if apack.PackageVersion != "" {
					fmt.Printf("package Version: %s\n", apack.PackageVersion)
				}
				if apack.Id != "" {
					fmt.Printf("  apack id: %s\n", apack.Id)
				}
				if apack.Label != "" {
					fmt.Printf("  label: %s\n", apack.Label)
				}
				if apack.ApackFileName != "" {
					fmt.Printf("  apackFileName: %s\n", apack.ApackFileName)
				}
				fmt.Println("  functions:")
				// Sort the functions by name
				fnNames := slices.Sorted(maps.Keys(apack.Function))
				for _, fnName := range fnNames {
					fnInfo := apack.Function[fnName]
					fmt.Printf("    %s\n", fnName)
					if len(fnInfo.Compatibility) > 0 {
						fmt.Printf("      Compatibility: %s\n", strings.Join(fnInfo.Compatibility, ", "))
					}
					if fnInfo.Description != "" {
						fmt.Printf("      Description: %s\n", fnInfo.Description)
					}
				}
			}
		}
	},
}

func init() {
	apackCmd.AddCommand(apackListCmd)

	apackListCmd.Flags().BoolVarP(&apackAll, "all", "a", false, "list all avaible apack versions for each package")
}
