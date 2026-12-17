/*******************************************************************************
 * @file
 * @brief CLI selection and launch of installed applications by launch ID.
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
	"errors"
	"fmt"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"strings"

	"github.com/spf13/cobra"
)

var launchPackageId string
var launchArguments string
var launchList bool
var launchListMin bool

func init() {
	rootCmd.AddCommand(launchCmd)
	launchCmd.Flags().StringVarP(&launchPackageId, "package", "p", "", "package Id can also be Id/Version")
	launchCmd.Flags().StringVarP(&launchArguments, "args", "a", "", "additional arguments for the launch, must be quotes")
	launchCmd.Flags().BoolVar(&launchList, "list", false, "list launchable UI entries from installed packages (JSON with --json)")
	launchCmd.Flags().BoolVar(&launchListMin, "min", false, "with --list, print only unique launch ids in list order (comma-separated, or JSON array with --json)")
}

var launchCmd = &cobra.Command{
	Use:   "launch [launch-Id] [flags]",
	Short: "Launch given application UI by launch Id, [flags] must be at the end of command arguments",
	Long: `Launch given application by launch Id, it is also possible to use package-Id/version to specify the app version.
Use launch --list to print launch IDs and metadata from locally installed packages; add --min for launch ids only (comma-separated, or a JSON array with --json).`,
	GroupID: "package",
	Args:    cobra.ArbitraryArgs, // Accepts any number of args
	FParseErrWhitelist: cobra.FParseErrWhitelist{
		UnknownFlags: true, // Ignore unknown flags
	},
	Run: func(_ *cobra.Command, args []string) {
		if launchPackageId != "" {
			err := utilAPI.ValidateRefs([]string{launchPackageId})
			checkErr(err)
			if strings.Contains(launchPackageId, "~") {
				checkErr(fmt.Errorf("%q launch command does not support ~", launchPackageId))
			}
		}

		valve := activateOutputSafetyValveIfJson()

		var argsMap = commands.Args{}
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		if launchList {
			argsMap["list"] = true
			if launchListMin {
				argsMap["listMin"] = true
			}
		} else if len(args) == 0 {
			valve.closeOutputSafetyValve()
			checkErr(errors.New("launch-Id is not provided"))
			return
		}
		if len(args) > 0 {
			argsMap["launchId"] = args[0]
		}
		argsMap["packageId"] = launchPackageId
		if len(launchArguments) > 0 {
			argsMap["args"] = strings.Split(launchArguments, " ")
		}

		results, err := coreAPI.Launch(argsMap)
		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
