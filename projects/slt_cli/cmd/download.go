/*******************************************************************************
 * @file
 * @brief Command-line selection of package metadata to download.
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
// slt download meta_data_test/1.0.0@metadata -p other_pkg/2.0.0 demos/brd2601b/ml_blink.s37 -e conan
// slt download -p demos/brd2601b/ml_blink.s37 -f pkg.slt
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"

	"github.com/spf13/cobra"
)

var (
	downloadPath          string
	downloadReleaseStream string
)

func init() {
	rootCmd.AddCommand(downloadCmd)

	downloadCmd.Flags().StringVarP(&downloadPath, "path", "p", "", "path: path in the package to download")
	downloadCmd.MarkFlagRequired("path")
	downloadCmd.Flags().StringVarP(&argFileName, "file", "f", "", "download the packages listed in a recipe (pkg.slt)")
	downloadCmd.Flags().StringVar(&downloadReleaseStream, "release-stream", "", "a release stream to search for packages in")
	downloadCmd.Flags().StringVarP(&argEngine, "engine", "e", "", "engine name")
	downloadCmd.Flags().StringVarP(&installSettings, "settings", "s", "", "path to a local settings file")
	downloadCmd.Flags().MarkHidden("settings")
}

// downloadCmd defines the 'download' command which triggers a CoreAPI.Download call (not yet implemented)
var downloadCmd = &cobra.Command{
	Use:     "download [id id ...] --path <package_path> [--file <recipe>]",
	Short:   "Download package metadata, Supported for Conan packages only",
	Long:    `Download the package metadata for the input package ids, where <package_path> is a metadata path within remote package. The packages can also come from a recipe: use --file, or run without ids to use pkg.slt in the current directory.`,
	GroupID: "package",
	Run: func(cmd *cobra.Command, args []string) {
		var argsMap = commands.Args{}

		if argFileName != "" && len(args) > 0 {
			checkErr(errors.New("package references cannot be combined with --file"))
			return //needed for the unit tests to pass
		}
		if argFileName == "" && len(args) == 0 {
			// The fallback still happens with --json, but the notice would land on stdout
			// ahead of the JSON result. Human-readable mode is the only place it is printed.
			if !argJsonOutput {
				fmt.Println("No package references nor file supplied. Using local directory pkg.slt")
			}
			// set to {CWD}/pkg.slt
			currentDir, cwdErr := os.Getwd()
			checkErr(cwdErr)

			argFileName = filepath.Join(currentDir, "pkg.slt")
		}
		err := utilAPI.ValidateRefs(args)
		checkErr(err)

		valve := activateOutputSafetyValveIfJson()

		// Prepare argument map for Core API
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap[metadata.ArgRefs] = args
		argsMap[metadata.UseUnc] = argUncOutput
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		// ArgFileName is the metadata path inside the package; the recipe has its own key.
		argsMap[metadata.ArgFileName] = downloadPath
		argsMap[metadata.ArgRecipeFile] = argFileName
		argsMap[metadata.ArgEngine] = argEngine
		argsMap[metadata.ArgReleaseStream] = downloadReleaseStream

		settingsMap := make(map[string]string)
		if cmd.Flags().Changed("settings") {
			lclSettingsMap, err := utilAPI.LoadSettings(installSettings)
			checkErr(err)
			settingsMap = lclSettingsMap
		} else {
			settingsMap = utilAPI.GetSettings()
		}
		argsMap[metadata.ArgSettings] = settingsMap

		// Pull directly from the settings. We don't care about user input for this option
		argsMap[metadata.ArgCheckUpdates] = resolveCheckUpdates(false, false, settingsMap)

		results, err := coreAPI.DownloadMetadata(argsMap)

		valve.closeOutputSafetyValve()
		printResult(results, err)
	},
}
