/*******************************************************************************
 * @file
 * @brief Command-line deletion of an SLT installation.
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
	"bufio"
	"fmt"
	"os"
	"strings"

	"slt/slt_core/metadata"

	"github.com/spf13/cobra"
)

var settingsInstallationDeleteForce bool

func init() {
	settingsInstallationCmd.AddCommand(settingsInstallationDeleteCmd)
	settingsInstallationDeleteCmd.Flags().BoolVar(&settingsInstallationDeleteForce, "force", false,
		"skip confirmation and authorize stopping running processes in the target installation")
}

var settingsInstallationDeleteCmd = &cobra.Command{
	Use:   "delete <path>",
	Short: "Delete an SLT installation",
	Long: `Delete one exact catalogued installation.

The path must already be the complete catalogued installation directory. SLT
does not append anything to it. Confirmation is required unless --force,
--non-interactive, --json, or SLT_CI=true applies. Running processes in the
target installation are handled with the same stop prompt / authorization
rules as installation set.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]
		if err := confirmInstallationDelete(path, settingsInstallationDeleteForce); err != nil {
			checkErr(err)
			return
		}

		result, err := runInstallationMutation("installation delete", settingsInstallationDeleteForce, func(stopRunning bool) (metadata.InstallationList, error) {
			return coreAPI.InstallationDelete(path, stopRunning)
		})
		printInstallationMutationResult(cmd.OutOrStdout(), result, err)
	},
}

// confirmInstallationDelete requires an interactive "yes" unless force or
// another non-interactive mode already applies.
func confirmInstallationDelete(path string, force bool) error {
	if authorizeInstallationStopRunning(force) {
		return nil
	}

	fmt.Fprintf(os.Stdout, "Delete SLT installation %q?\nThis removes the installation from disk and from the catalog.\nType 'yes' to continue: ", path)
	reader := bufio.NewReader(confirmReader)
	line, err := reader.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return fmt.Errorf("installation delete cancelled")
	}
	if strings.TrimSpace(line) != "yes" {
		return fmt.Errorf("installation delete cancelled")
	}
	return nil
}
