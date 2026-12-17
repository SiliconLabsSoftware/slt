/*******************************************************************************
 * @file
 * @brief CLI inspection and stopping of running package processes.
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
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"golang.org/x/exp/slices"
)

func init() {
	runningCmd.Hidden = true
	rootCmd.AddCommand(runningCmd)
	runningCmd.Flags().BoolVarP(&runList, "list", "l", false, "list running processes")
	runningCmd.Flags().BoolVarP(&runStop, "stop", "s", false, "stop running processes")
}

var runList bool
var runStop bool

var runningCmd = &cobra.Command{
	Use:   "running [id]",
	Short: "Running process",
	Long:  "List or stop running processes by id/reference. Use --list to list, --stop to stop.",
	Run: func(cmd *cobra.Command, args []string) {
		if runStop {
			runStopRunning(args)
			return
		}
		if runList {
			runListRunning(args)
			return
		}
		cmd.Help()
	},
}

func runListRunning(args []string) {
	var argsMap = commands.Args{}
	argsMap[metadata.ArgJsonOutput] = argJsonOutput
	argsMap["refs"] = args

	valve := activateOutputSafetyValveIfJson()
	running, err := coreAPI.Running(argsMap)
	valve.closeOutputSafetyValve()

	if argJsonOutput {
		if len(running) > 0 {
			data, err := json.MarshalIndent(running, "", " ")
			if err != nil {
				checkErr(fmt.Errorf("error converting results for update to JSON: %v", err))
			}
			fmt.Fprintln(os.Stdout, string(data))
		} else {
			fmt.Fprintln(os.Stdout, "[]")
		}
	} else {
		if len(running) > 0 {
			color.Cyan("Running processes:\n")
			for _, pkg := range running {
				if !pkg.Hidden {
					var block strings.Builder
					block.WriteString(strings.TrimRight(pkg.String(metadata.FormatTypeInstall), " \t\n\r"))
					block.WriteString("\n")
					for _, proc := range pkg.Processes {
						name := proc.Name
						if name == "" {
							name = "Process"
						}
						fmt.Fprintf(&block, "  Process: %s (PID %d)\n", name, proc.Pid)
					}
					color.White("%s", block.String())
				}
			}
		} else {
			color.Cyan("No running processes found")
		}
	}
	checkErr(err)
}

func runStopRunning(args []string) {
	refs := args
	if len(refs) == 0 {
		// Stop all running: get running processes first, then stop by ref
		argsMap := commands.Args{"refs": []string{}, "json": true}
		running, err := coreAPI.Running(argsMap)
		checkErr(err)
		for _, pkg := range running {
			if pkg.Hidden || pkg.PackageType == "sdk" {
				continue
			}
			if pkg.Version != "" {
				refs = append(refs, pkg.Id+"/"+pkg.Version)
			} else {
				refs = append(refs, pkg.Id)
			}
		}
		if len(refs) == 0 {
			if argJsonOutput {
				fmt.Fprintln(os.Stdout, `{"stopped":false,"message":"No running processes to stop"}`)
			} else {
				color.Cyan("No running processes to stop")
			}
			return
		}
	}
	argsMap := commands.Args{"refs": refs, "json": true}
	err := coreAPI.StopRunning(argsMap)
	if err != nil {
		checkErr(err)
		return
	}
	if argJsonOutput {
		fmt.Fprintln(os.Stdout, `{"stopped":true}`)
	} else {
		color.Cyan("Stopped running processes")
	}
}

// promptStopRunningFn asks the user whether to stop the given running processes.
// operation is the action in progress (e.g. "uninstall", "update"). Used so tests can mock stdin.
var promptStopRunningFn = func(running []metadata.RunningPackage, operation string) bool {
	fmt.Fprintf(os.Stdout, "The following processes are currently running and need to be stopped to continue %s:\n%s\n", operation, metadata.FormatRunningPackagesForDisplay(running))
	fmt.Fprint(os.Stdout, "Do you want to stop these processes and their dependencies now? [y/n] ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return false
	}
	return strings.ToUpper(strings.TrimSpace(scanner.Text())) == "Y"
}

// getRunningFiltered returns refs and packages to stop (excluding current exe and optionally Hidden/sdk).
// If no packages to stop, refs and toStop are empty.
func getRunningFiltered(runningArgs commands.Args, exePath string, filterAll bool) (refs []string, toStop []metadata.RunningPackage, err error) {
	running, err := coreAPI.Running(runningArgs)
	if err != nil {
		return nil, nil, err
	}
	running = slices.DeleteFunc(running, func(p metadata.RunningPackage) bool { return p.Path == exePath })
	for _, pkg := range running {
		if filterAll && (pkg.Hidden || pkg.PackageType == "sdk") {
			continue
		}
		toStop = append(toStop, pkg)
		if pkg.Version != "" {
			refs = append(refs, pkg.Id+"/"+pkg.Version)
		} else {
			refs = append(refs, pkg.Id)
		}
	}
	return refs, toStop, nil
}

// ensureRunningProcessesStopped checks for running processes that would block uninstall/update.
// If any exist: in non-interactive mode they are stopped once (core retries internally);
// in interactive mode the user is prompted once; if they confirm, StopRunning is called once
// (core retries terminate/kill up to three times). If processes are still running after that,
// the error from StopRunning is returned. runningArgs are the args passed to the Running API.
func ensureRunningProcessesStopped(runningArgs commands.Args, filterAll bool, operation string) error {
	if argSkipRunningCheck {
		return nil
	}
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	logger.Log("Checking for running processes...")
	if nonInteractive || argJsonOutput {
		return stopRunningNonInteractive(runningArgs, exePath, filterAll)
	}
	return runInteractive(runningArgs, exePath, filterAll, operation)
}

// stopRunningNonInteractive gets running refs, stops them once if any; core will re-check and fail if still running.
func stopRunningNonInteractive(runningArgs commands.Args, exePath string, filterAll bool) error {
	refs, _, err := getRunningFiltered(runningArgs, exePath, filterAll)
	if err != nil {
		return err
	}
	if len(refs) == 0 {
		return nil
	}
	logger.Log("Stopping processes...")
	return coreAPI.StopRunning(commands.Args{"refs": refs, "json": true})
}

// runInteractive checks for running processes once, prompts once; if user confirms, calls StopRunning once and returns its error.
func runInteractive(runningArgs commands.Args, exePath string, filterAll bool, operation string) error {
	refs, toStop, err := getRunningFiltered(runningArgs, exePath, filterAll)
	if err != nil {
		return err
	}
	if len(refs) == 0 {
		return nil
	}
	if !promptStopRunningFn(toStop, operation) {
		return fmt.Errorf("cannot proceed: the following processes are currently running and must be stopped first:\n%s", metadata.FormatRunningPackagesForDisplay(toStop))
	}
	logger.Log("Stopping processes...")
	return coreAPI.StopRunning(commands.Args{"refs": refs, "json": true})
}

func refsToDisplay(refs []string) string {
	return strings.Join(refs, ", ")
}
