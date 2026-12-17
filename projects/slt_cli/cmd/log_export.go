/*******************************************************************************
 * @file
 * @brief CLI export of SLT logs with overwrite and JSON output options.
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
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	logExportDir       string
	logExportOverwrite bool
)

// apackListCmd represents the apack list command
var logExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export SLT logs",
	Long:  `Export SLT logs to a designated directory and archives them into slt_logs.zip file.`,
	Run: func(cmd *cobra.Command, args []string) {
		valve := activateOutputSafetyValveIfJson()

		// Cobra can bind the next flag (e.g. --non-interactive) as --directory's value
		// when the path is omitted; reject empty / flag-looking values.
		if strings.TrimSpace(logExportDir) == "" || strings.HasPrefix(logExportDir, "-") {
			valve.closeOutputSafetyValve()
			printResult("", fmt.Errorf("--directory requires a directory path"))
			return
		}

		// Check if path looks like a file (has common extension)
		if ext := filepath.Ext(logExportDir); ext != "" && ext != logExportDir {
			valve.closeOutputSafetyValve()
			printResult("", fmt.Errorf("path %s appears to be a file, not a directory", logExportDir))
			return
		}

		results, err := coreAPI.ExportLogs(logExportDir, logExportOverwrite)
		valve.closeOutputSafetyValve()

		printResult(results, err)

	},
}

func init() {
	logCmd.AddCommand(logExportCmd)

	logExportCmd.Flags().StringVarP(&logExportDir, "directory", "d", "", "the target directory to export the logs")
	logExportCmd.Flags().BoolVarP(&logExportOverwrite, "overwrite", "o", false, "overwrite the existing slt_logs.zip in the target directory")
	logExportCmd.MarkFlagRequired("directory")
}
