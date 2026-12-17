/*******************************************************************************
 * @file
 * @brief Command-line upgrades of recipe release streams and dependencies.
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
	"fmt"

	"github.com/spf13/cobra"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
)

var (
	pkgUpgradeForce         bool
	pkgUpgradeReleaseStream string
)

func init() {
	pkgCmd.AddCommand(pkgUpgradeCmd)
	pkgUpgradeCmd.Flags().StringVarP(&argFileName, "file", "f", "", "input recipe file")
	pkgUpgradeCmd.Flags().BoolVar(&pkgUpgradeForce, "force", false, "report lint findings as warnings and continue install")
	pkgUpgradeCmd.Flags().StringVar(&pkgUpgradeReleaseStream, "release-stream", "", "target release stream (default: latest from manifest)")
}

var pkgUpgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Upgrade recipe release stream and refresh stream-aware dependencies",
	Long: `Move pkg.slt (or -f recipe) onto a target release stream, rewrite stream-aware dependency versions to ~, lint, then install via the same lock-backup path as slt update.

Recipe must already have release-stream set. Informational messages may print when the stream is already on target or when no dependency versions change; lint and install still run.`,
	Args: cobra.NoArgs,
	Run: func(_ *cobra.Command, _ []string) {
		recipePath, err := utilAPI.NormalizeLockRecipePath(argFileName)
		checkErr(err)
		if !utilAPI.FileExists(recipePath) {
			checkErr(fmt.Errorf("recipe file not found: %s", recipePath))
			return
		}

		valve := activateOutputSafetyValveIfJson()
		argsMap := commands.Args{
			metadata.ArgFileName:     recipePath,
			metadata.ArgForce:        pkgUpgradeForce,
			metadata.ArgJsonOutput:   argJsonOutput,
			metadata.ArgCheckUpdates: resolveCheckUpdates(false, true, utilAPI.GetSettings()),
		}
		if pkgUpgradeReleaseStream != "" {
			argsMap[metadata.ArgReleaseStream] = pkgUpgradeReleaseStream
		}

		results, err := coreAPI.PkgUpgrade(argsMap)
		valve.closeOutputSafetyValve()
		printResult(results, err)
	},
}
