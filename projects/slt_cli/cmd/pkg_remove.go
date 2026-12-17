/*******************************************************************************
 * @file
 * @brief Removal of a package from a recipe via the CLI.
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
	pkgRemoveForce bool
)

func init() {
	pkgCmd.AddCommand(pkgRemoveCmd)
	pkgRemoveCmd.Flags().StringVarP(&argFileName, "file", "f", "", "input recipe file")
	pkgRemoveCmd.Flags().BoolVar(&pkgRemoveForce, "force", false, "report lint findings as warnings and skip recipe backup")
}

var pkgRemoveCmd = &cobra.Command{
	Use:   "remove <package>[/<version>]",
	Short: "Remove a package from a recipe, lint, and install",
	Long: `Remove matching dependencies from pkg.slt (or -f recipe), lint for release-stream rules, then install via the same lock-backup path as slt update.

Without --force: backs up the recipe while removing; lint failure restores the recipe.
With --force: no recipe backup; lint findings are warnings.
Omitted version removes every entry for that id. Does not uninstall packages from the machine.`,
	Args: cobra.ExactArgs(1),
	Run: func(_ *cobra.Command, args []string) {
		err := utilAPI.ValidateRefs([]string{args[0]})
		checkErr(err)

		recipePath, err := utilAPI.NormalizeLockRecipePath(argFileName)
		checkErr(err)
		if !utilAPI.FileExists(recipePath) {
			checkErr(fmt.Errorf("recipe file not found: %s", recipePath))
			return
		}

		valve := activateOutputSafetyValveIfJson()
		argsMap := commands.Args{
			metadata.ArgFileName:     recipePath,
			metadata.ArgRef:          args[0],
			metadata.ArgForce:        pkgRemoveForce,
			metadata.ArgJsonOutput:   argJsonOutput,
			metadata.ArgCheckUpdates: resolveCheckUpdates(false, true, utilAPI.GetSettings()),
		}

		results, err := coreAPI.PkgRemove(argsMap)
		valve.closeOutputSafetyValve()
		printResult(results, err)
	},
}
