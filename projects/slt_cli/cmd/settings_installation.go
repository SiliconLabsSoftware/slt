/*******************************************************************************
 * @file
 * @brief The command group for managing SLT installation roots.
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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/installations"

	"github.com/spf13/cobra"
)

func init() {
	settingsCmd.AddCommand(settingsInstallationCmd)
}

var settingsInstallationCmd = &cobra.Command{
	Use:   "installation",
	Short: "Manage SLT installations",
	Long:  `List, select, and delete SLT installation directories.`,
	Run: func(cmd *cobra.Command, _ []string) {
		_ = cmd.Help()
	},
}

// printInstallationList writes the catalog result for list/set/delete in text
// or JSON form. Installations are already ordered active-first by Core.
func printInstallationList(w io.Writer, result metadata.InstallationList) error {
	if argJsonOutput {
		payload, err := json.Marshal(result)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s\n", payload)
		return nil
	}

	var lines []string
	for _, entry := range result.Installations {
		line := entry.Path
		if installations.SamePath(entry.Path, result.Active) {
			line += " (active)"
		}
		if entry.Missing {
			line += " (missing)"
		}
		lines = append(lines, line)
	}
	fmt.Fprintln(w, strings.Join(lines, "\n"))
	return nil
}

// authorizeInstallationStopRunning reports whether CLI may pass stopRunning on
// the first Core set/delete attempt without an interactive prompt.
func authorizeInstallationStopRunning(force bool) bool {
	return force || nonInteractive || argJsonOutput || os.Getenv("SLT_CI") == "true"
}

// runInstallationMutation applies the Step 10d two-attempt process contract:
// Core reports a target-specific conflict without mutation; CLI prompts when
// needed, then retries with stop authorization. No Core lock is held while
// waiting for the user.
func runInstallationMutation(
	operation string,
	force bool,
	mutate func(stopRunning bool) (metadata.InstallationList, error),
) (metadata.InstallationList, error) {
	stopRunning := authorizeInstallationStopRunning(force)
	result, err := mutate(stopRunning)
	if err == nil || stopRunning {
		return result, err
	}

	var conflict *commands.InstallationProcessesRunningError
	if !errors.As(err, &conflict) {
		return result, err
	}
	if !promptStopRunningFn(conflict.Running, operation) {
		return metadata.InstallationList{}, fmt.Errorf(
			"cannot proceed: the following processes are currently running and must be stopped first:\n%s",
			metadata.FormatRunningPackagesForDisplay(conflict.Running),
		)
	}
	return mutate(true)
}

// printInstallationMutationResult prints a successful or post-commit partial
// result, then reports any error with the usual JSON/text exit behavior.
func printInstallationMutationResult(w io.Writer, result metadata.InstallationList, err error) {
	if result.Active != "" || len(result.Installations) > 0 {
		if printErr := printInstallationList(w, result); printErr != nil {
			checkErr(printErr)
			return
		}
	}
	checkErr(err)
}
