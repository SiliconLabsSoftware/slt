/*******************************************************************************
 * @file
 * @brief CLI validation and forwarding of package removal requests.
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

package cmd

import (
	"errors"
	"fmt"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"strings"

	"github.com/spf13/cobra"
)

var (
	uninstallForce                    = false
	uninstallAll                      = false
	ensureRunningProcessesStoppedFunc = ensureRunningProcessesStopped
)

func init() {
	rootCmd.AddCommand(uninstallCmd)
	uninstallCmd.Flags().BoolVarP(&argSkipRunningCheck, "skip-running-check", "", false, "skip check for running processes, unsafe")
	uninstallCmd.Flags().BoolVarP(&uninstallForce, "force", "f", false, "force uninstall regardless of dependencies")
	uninstallCmd.Flags().BoolVarP(&uninstallAll, "all", "a", false, "uninstall all packages, ids will be ignored in this case")
}

var uninstallCmd = &cobra.Command{
	Use:     "uninstall [id]",
	Short:   "Uninstall package(s)",
	Long:    "Uninstall package(s) by id / reference",
	GroupID: "package",
	Run: func(_ *cobra.Command, args []string) {
		if len(args) == 0 && !uninstallAll {
			checkErr(errors.New("id missed"))
			return //needed for the unit tests to pass
		}

		err := utilAPI.ValidateRefs(args)
		checkErr(err)

		for _, arg := range args {
			if strings.Contains(arg, "~") {
				checkErr(fmt.Errorf("%q uninstall command does not support ~", arg))
				return //needed for the unit tests to pass
			}
		}

		var argsMap = commands.Args{}
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap[metadata.ArgSkipRunningCheck] = true
		argsMap["refs"] = args
		argsMap[metadata.ArgForce] = uninstallForce
		argsMap[metadata.ArgAll] = uninstallAll

		// Check for running processes; in non-interactive mode stop them, in interactive mode prompt
		runningArgs := commands.Args{"refs": args, "json": true}
		if uninstallAll {
			runningArgs["refs"] = []string{}
		}
		if err := ensureRunningProcessesStoppedFunc(runningArgs, uninstallAll, "uninstall"); err != nil {
			printResult("", err)
			return
		}

		//added channel notification for the user cancel scenario
		createCancelChannel()

		valve := activateOutputSafetyValveIfJson()
		results, err := coreAPI.Uninstall(argsMap)
		valve.closeOutputSafetyValve()

		printResult(results, err)
	},
}
