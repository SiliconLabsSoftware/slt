/*******************************************************************************
 * @file
 * @brief CLI removal of editable registrations without deleting package contents.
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

/*
Purpose: unregister package on local filesystem, which was not installed
from server/conan remote. Package contents are not deleted. This is the
inverse command of 'editable add' command.

	Package must be directory with application executable, e.g. Simplicity Commander, or editable
	conan package, e.g. conanfile.py at root directory.

Usage Examples:

	slt editable remove slc-cli/12.3.0
	slt editable remove bluetooth_mesh/10.1.0-alpha6

*/
package cmd

import (
	"fmt"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"

	"github.com/spf13/cobra"
)

func init() {
	editableRemoveCmd.Flags().StringVarP(&argEngine, "engine", "e", "", "Input: name of engine that handles packages. Accepted values: archive, conan")

}

// editableRemoveCmd defines the CLI 'editable remove' command, which invokes CoreAPI.EditableRemove().
var editableRemoveCmd = &cobra.Command{
	Use:   "remove [id1 id2 ...]",
	Short: "Unregister package on local filesystem",
	Long:  `Unregister package on local filesystem not installed from server/conan remove.  Package contents are not deleted. Package ID format: packageName/version or set to '*' to unregister all packages.`,
	Run: func(cmd *cobra.Command, args []string) {

		if len(args) == 0 {
			fmt.Fprint(cmd.OutOrStdout(), "Error:No 'id' package reference supplied\n")
			cmd.Help()
			return
		}

		// Prepare argument map for Core API
		var argsMap = commands.Args{}
		argsMap[metadata.ArgRef] = args
		argsMap[metadata.UseUnc] = argUncOutput
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap[metadata.ArgEngine] = argEngine

		progressInfo := metadata.ProgressInfo{}
		progressInfo.ProgressConsumer = logProgress

		if argJsonOutput {
			if err := coreAPI.SetProgressInfo(&progressInfo); err != nil {
				cobra.CheckErr(err)
			}
		}

		valve := activateOutputSafetyValveIfJson()

		createCancelChannel()
		results, err := coreAPI.EditableRemove(argsMap)

		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
