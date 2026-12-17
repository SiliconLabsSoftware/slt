/*******************************************************************************
 * @file
 * @brief CLI filters and output options for listing packages.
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
	"slt/slt_core/commands"
	"slt/slt_core/metadata"

	"github.com/spf13/cobra"
)

var (
	listPackageIds    bool
	listDeps          bool
	listFilterVersion string
	listVersions      bool
	listSettings      string
	listReleaseStream string
)

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVarP(&listPackageIds, "packages", "p", false, "list all installable packages IDs")
	listCmd.Flags().StringVarP(&argFileName, "file", "f", "", "print dependencies from file")
	listCmd.Flags().StringVarP(&argEngine, "engine", "e", "", "engine name, used together with --deps, specifies the engine to use for the dependencies list")
	listCmd.Flags().BoolVarP(&listDeps, "deps", "d", false, "print dependencies for ids")
	listCmd.Flags().BoolVar(&listVersions, "versions", false, "print all avaible versions of package for the given [id]")
	listCmd.Flags().StringVarP(&listFilterVersion, "version", "v", "", "print dependency graph or content for the given [id] for the given [version]")
	listCmd.Flags().StringVarP(&listSettings, "settings", "s", "", "path to a local settings file")
	listCmd.Flags().StringVar(&listReleaseStream, "release-stream", "", "list latest version of packages that belong to the given release stream")
}

var listCmd = &cobra.Command{
	Use:     "list [id id ...]",
	Short:   "Lists available packages",
	Long:    `Print out the list of available packages or print the content for the given [id id ...] recipe/package or print dependencies. Use --release-stream to list packages that belong to a release stream as id/version.`,
	GroupID: "package",
	Run: func(_ *cobra.Command, args []string) {
		var argsMap = commands.Args{}
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		valve := activateOutputSafetyValveIfJson()

		err := utilAPI.ValidateRefs(args)
		checkErr(err)

		argsMap["ids"] = args
		argsMap["packageIds"] = listPackageIds
		argsMap[metadata.ArgFileName] = argFileName
		argsMap["deps"] = listDeps
		argsMap["listVersions"] = listVersions
		argsMap["filterVersion"] = listFilterVersion
		argsMap["engine"] = argEngine
		argsMap["uncOutput"] = isUncOutput()
		if listReleaseStream != "" {
			argsMap[metadata.ArgReleaseStream] = listReleaseStream
		}

		if listSettings != "" {
			settingsMap, err := utilAPI.LoadSettings(listSettings)
			checkErr(err)
			argsMap[metadata.ArgSettings] = settingsMap
		}

		results, err := coreAPI.List(argsMap)
		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
