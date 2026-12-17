/*******************************************************************************
 * @file
 * @brief CLI registration of a local directory as an editable package.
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
Purpose: register package on local filesystem instead of installing from
server/conan remote. This allows user to use package not available on
server/conan remote (e.g. prerelease or custom build of software). Use
'editable remove' command to remove it.

Requirements: Package must be directory with application executable, e.g.
Simplicity Commander, OR editable conan package, e.g. conanfile.py
at root directory.

Usage Examples:

	slt editable add slc-cli/12.3.0 -p /path/to/slc-cli/
	slt editable add bluetooth_mesh/10.1.0-alpha6 -p /path/to/repo/bluetooth_mesh/conanfile.py

*/
package cmd

import (
	"fmt"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"strings"

	"github.com/spf13/cobra"
)

var (
	editableAddCmdPath string
	editableAddCmdType string
)

func init() {
	editableAddCmd.Flags().StringVarP(&editableAddCmdPath, "path", "p", "", "Input: path to package directory. For editable conan package, conanfile.py must be in root directory.")
	editableAddCmd.MarkFlagRequired("path")
	editableAddCmd.Flags().StringVarP(&argEngine, "engine", "e", "", "Input: name of engine that handles package. Accepted values: archive, conan")
	pkgTypes := []string{metadata.PackageTypeApack, metadata.PackageTypeSdk, metadata.PackageTypeToolchain, metadata.PackageTypeTools}
	editableAddCmd.Flags().StringVarP(&editableAddCmdType, "type", "t", "", fmt.Sprintf("Input: type of package. If not specified, the type will be inferred; otherwise, defaults to %s. Accepted values: %s", metadata.PackageTypeTools, strings.Join(pkgTypes, ", ")))

}

// editableAddCmd defines CLI 'editable add' command, which invokes CoreAPI.EditableAdd().
var editableAddCmd = &cobra.Command{
	Use:   "add [id] [--path </path/to/package>] [--type <package_type>]",
	Short: "Register package on local filesystem",
	Long:  `Register package on local filesystem not installed from server/conan remove. Acceptable ID formats: packageName/version (e.g. slc-cli/12.3.0) or conan package reference (e.g. bluetooth_mesh/10.1.0-alpha6@silabs/2027-06). Acceptable packages: editable conan package or application (e.g. IAR toolchain).`,
	Run: func(cmd *cobra.Command, args []string) {

		if len(args) == 0 {
			fmt.Fprint(cmd.OutOrStdout(), "Error: No 'id' package reference supplied\n")
			cmd.Help()
			return
		}

		// Prepare argument map for Core API
		var argsMap = commands.Args{}
		argsMap[metadata.ArgRef] = args
		argsMap[metadata.UseUnc] = argUncOutput
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap[metadata.ArgFileName] = editableAddCmdPath
		argsMap[metadata.ArgEngine] = argEngine
		argsMap["type"] = editableAddCmdType

		progressInfo := metadata.ProgressInfo{}
		progressInfo.ProgressConsumer = logProgress

		if argJsonOutput {
			if err := coreAPI.SetProgressInfo(&progressInfo); err != nil {
				cobra.CheckErr(err)
			}
		}

		valve := activateOutputSafetyValveIfJson()

		createCancelChannel()
		results, err := coreAPI.EditableAdd(argsMap)

		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
