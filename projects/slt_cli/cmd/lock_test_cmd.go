/*******************************************************************************
 * @file
 * @brief Command-line validation of a recipe against its lockfile.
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

import "github.com/spf13/cobra"

var lockTestPath string

func init() {
	lockCmd.AddCommand(lockTestCmd)
	lockTestCmd.Flags().StringVarP(&lockTestPath, "file", "f", "", "input file or folder")
	lockTestCmd.MarkFlagRequired("file")
}

var lockTestCmd = &cobra.Command{
	Use:    "test",
	Short:  "Test lock validation",
	Long:   `Internal command for lock validation testing.`,
	Hidden: true,
	Run: func(_ *cobra.Command, _ []string) {
		printResult("", coreAPI.LockValidate(lockTestPath))
	},
}
