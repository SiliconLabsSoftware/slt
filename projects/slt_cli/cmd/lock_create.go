/*******************************************************************************
 * @file
 * @brief The CLI command for creating a recipe lockfile.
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
	"github.com/spf13/cobra"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
)

var (
	lockCreateOutput       string
	lockOffline            bool
	lockCreateCheckUpdates = true
)

func init() {
	lockCmd.AddCommand(lockCreateCmd)
	lockCreateCmd.Flags().StringVarP(&argFileName, "file", "f", "", "input recipe file")
	lockCreateCmd.Flags().StringVarP(&lockCreateOutput, "output", "o", "", "output lock file")
	lockCreateCmd.Flags().BoolVar(&lockOffline, "offline", false, "resolve dependencies from local cache only")
	lockCreateCmd.Flags().BoolVar(&lockCreateCheckUpdates, "check-updates", true, "during dependency resolution, any package updates will be applied")
}

var lockCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a lockfile",
	Long:  `Generate a lockfile from a pkg.slt recipe without installing dependencies.`,
	Run: func(cmd *cobra.Command, _ []string) {
		var argsMap = commands.Args{}

		var err error
		argFileName, lockCreateOutput, err = utilAPI.NormalizeLockCreatePaths(argFileName, lockCreateOutput)
		checkErr(err)

		valve := activateOutputSafetyValveIfJson()

		argsMap[metadata.ArgFileName] = argFileName
		argsMap[metadata.ArgOutput] = lockCreateOutput
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap[metadata.ArgOffline] = lockOffline
		argsMap[metadata.ArgCheckUpdates] = resolveCheckUpdates(
			cmd.Flags().Changed("check-updates"),
			lockCreateCheckUpdates,
			utilAPI.GetSettings(),
		)

		progressInfo := metadata.ProgressInfo{}
		progressInfo.ProgressConsumer = logProgress
		if argJsonOutput {
			if err := coreAPI.SetProgressInfo(&progressInfo); err != nil {
				cobra.CheckErr(err)
			}
		}

		createCancelChannel()
		results, err := coreAPI.LockCreate(argsMap)
		valve.closeOutputSafetyValve()
		printResult(results, err)
	},
}
