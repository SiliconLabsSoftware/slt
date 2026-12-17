/*******************************************************************************
 * @file
 * @brief CLI installation of packages through the Git engine.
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

package cmd

import (
	"fmt"
	"path/filepath"
	"slt/slt_core/metadata"

	"github.com/spf13/cobra"
)

var installPath string
var repoUrl string

func init() {
	rootCmd.AddCommand(installCmd)
	installCmd.Flags().StringVarP(&installPath, "path", "p", "", "installation path")
	installCmd.Flags().StringVarP(&repoUrl, "url", "u", "", "repo URL")
	installCmd.MarkFlagRequired("path")
	installCmd.MarkFlagRequired("url")
}

var myCmd *cobra.Command
var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install package",
	Long:  `Install package`,
	Run: func(cmd *cobra.Command, args []string) {
		argsMap := metadata.ApackArgsMap{
			"url":        repoUrl,
			"repoFolder": installPath,
		}
		myCmd = cmd
		apack := filepath.Join(utilAPI.SltDir(), "engines", "gitengine", "git", "git.json")
		_, err := apackAPI.RunApack(apack, "clone", &metadata.ApackParams{
			ArgsMap:  argsMap,
			Consumer: printApack,
		})
		cobra.CheckErr(err)
	},
}

func printApack(s string) {
	fmt.Fprintln(myCmd.OutOrStdout(), s)
}
