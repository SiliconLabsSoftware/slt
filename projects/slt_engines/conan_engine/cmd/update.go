/*******************************************************************************
 * @file
 * @brief Updates to resources managed by the Conan engine.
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
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// args - Required - Input
var updateId string

// args - Optional - Input
var updateName string
var updateVersion string
var updateUser string
var updateChannel string
var updateCheck bool
var updateGenerator string
var updateInsecure bool

// args - Optional - Output
var updateVerbose string
var updateFormat string

func init() {
	rootCmd.AddCommand(updateCmd)

	// Required - Input
	updateCmd.Flags().StringVar(&updateId, "id", "", "Path to a folder containing a recipe (conanfile.py or conanfile.txt) or to a recipe file.")
	updateCmd.MarkFlagRequired("id")
	// Optional - Input
	updateCmd.Flags().StringVar(&updateName, "name", "", "Provide a package name if not specified in conanfile")
	updateCmd.Flags().StringVar(&updateVersion, "version", "", "Provide a package version if not specified in conanfile")
	updateCmd.Flags().StringVar(&updateUser, "user", "", "Provide a user if not specified in conanfile")
	updateCmd.Flags().StringVar(&updateChannel, "channel", "", "Provide a channel if not specified in conanfile")
	updateCmd.Flags().BoolVar(&updateCheck, "check", false, "Search for any updates available for package.")
	updateCmd.Flags().StringVar(&updateGenerator, "g", "", "Generators to use")
	// Optional - Output
	updateCmd.Flags().StringVar(&updateVerbose, "v", "", "Level of detail of the output. See Conan -v option for more details")
	updateCmd.Flags().StringVar(&updateFormat, "f", "", "Select the output format: json")
	updateCmd.Flags().BoolVar(&updateInsecure, "insecure", false, "Allow use of conan remotes with HTTP URLs or verify_ssl=false. By using this flag, you acknowledge and accept potential risks of using insecure connections.")
}

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update existing resources to newer versions.",
	Long: `Will install newer versions and/or revisions in the local cache for the given 
		reference, or all in case no argument is supplied.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ConanLog("========================== UPDATE COMMAND ==========================")
		// check for security issues
		securityErrors := SecurityCheckWithInsecureSetting(updateInsecure)
		if len(*securityErrors) > 0 {
			// report issues found
			ReportSecurityErrors(securityErrors)
			return nil
		}
		var cmdArgs []string
		if err := BuildConanUpdateCmd(&cmdArgs, args); err != nil {
			return err
		}
		cmdStdoutStderr, cmdError := ExecuteConanCmd(&cmdArgs)
		if cmdError != nil {
			return cmdError
		}
		fmt.Println(cmdStdoutStderr)
		return nil
	},
}

func BuildConanUpdateCmd(cmdArgs *[]string, args []string) error {
	//confirm required input is provided
	if len(updateId) == 0 {

		return errors.New("update command is missing required argument: -path </path/to/conan_recipe>")
	}

	// build conan command
	*cmdArgs = append(*cmdArgs, "install", "--update")

	if len(updateVerbose) > 0 {
		*cmdArgs = append(*cmdArgs, fmt.Sprintf("-v%s", updateVerbose))
	}

	if len(updateFormat) > 0 {
		*cmdArgs = append(*cmdArgs, "-f", updateFormat)
	}

	if len(updateName) > 0 {
		*cmdArgs = append(*cmdArgs, "--name", updateName)
	}

	if len(updateVersion) > 0 {
		*cmdArgs = append(*cmdArgs, "--version", updateVersion)
	}

	if len(updateUser) > 0 {
		*cmdArgs = append(*cmdArgs, "--user", updateUser)
	}

	if len(updateChannel) > 0 {
		*cmdArgs = append(*cmdArgs, "--channel", updateChannel)
	}

	if len(updateGenerator) > 0 {
		*cmdArgs = append(*cmdArgs, "--generator", updateGenerator)
	}

	// path is last arg
	*cmdArgs = append(*cmdArgs, updateId)

	return nil
}
