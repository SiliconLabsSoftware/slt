/*******************************************************************************
 * @file
 * @brief Registration and execution of Git engine commands.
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

//Package cmd
package cmd

import (
	"os"

	"slt/slt_libs/apack"
	"slt/slt_libs/util"

	"github.com/spf13/cobra"
)

var jsonOutput = false
var apackAPI apack.ApackAPI
var utilAPI util.UtilAPI

var rootCmd = &cobra.Command{
	Use:   "gitengine",
	Short: "SLT git engine",
	Long:  `SLT git engine.`,
}

// Execute func
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "If specified - output will be in JSON format")
	apackAPI = apack.NewApackAPI()
	utilAPI = util.NewUtilAPI()
}
