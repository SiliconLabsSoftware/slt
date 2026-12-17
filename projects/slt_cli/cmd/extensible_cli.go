/*******************************************************************************
 * @file
 * @brief Dynamic registration of CLI commands advertised by apacks.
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
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

//implements SLT Extensible Command Line, see https://confluence.silabs.com/spaces/SS/pages/715577936/SLT+Extensible+Command+Line

var (
	argSltVerbose   = "--slt-verbose"
	argSkipSlConf   = "--ignore-slconf"
	argSlConf       = "--slconf"
	valueSltVerbose bool
)

func addApackCommands() bool {
	if slices.Contains(os.Args, "-h") || slices.Contains(os.Args, "--help") {
		return true
	}
	if len(os.Args) > 1 {
		// Get the list of all commands already added to rootCmd
		existingCommands := rootCmd.Commands()

		idx := slices.IndexFunc(existingCommands, func(c *cobra.Command) bool { return c.Name() == os.Args[1] })
		if idx != -1 {
			return false
		}
	}
	return true
}

var osExecutableFunc = os.Executable

func prepareApackCommands() error {
	var (
		apackRegistry *metadata.ApackRegistry
		err           error
	)
	exePath, err := osExecutableFunc()
	if err != nil {
		return fmt.Errorf("can not get slt executable path: %v", err)
	}
	apackRegistry, err = apackApi.LoadApackRegistry()
	if err != nil {
		if apackRegistry, err = createApackRegistry(); err != nil {
			return err
		}
	}

	cmdName := ""
	slconfFilename := ""
	skipSlconf := false
	if len(os.Args) > 1 {
		if !strings.HasPrefix(os.Args[1], "-") {
			cmdName = os.Args[1]
		}
		idx := slices.Index(os.Args, argSlConf)
		if idx != -1 && idx+1 < len(os.Args) {
			slconfFilename = os.Args[idx+1]
		} else if slices.Contains(os.Args, argSkipSlConf) {
			skipSlconf = true
		}
	}
	apacks, slconfFile, err := coreAPI.LocateApacks(apackRegistry, commands.Args{
		metadata.ArgSlconfFile: slconfFilename,
		"skipSlconf":           skipSlconf,
		"locateAll":            false,
	})
	if err != nil {
		return fmt.Errorf("error locating apacks: %w", err)
	}

	if slconfFile == "" {
		prepareCommandsGlobal(cmdName, apacks, exePath, cliGroups)
	} else {
		prepareCommandsSlConf(apacks, exePath, slconfFile, cliGroups)
	}

	return nil
}

// global:
// duplicated commands are displayed in the ambigious section of slt -h
func prepareCommandsGlobal(cmdName string, apacks []metadata.ApackStruct, sltExe string, groups *cobraGroups) {
	cliApacks := map[string][]metadata.ApackStruct{}
	for _, apack := range apacks {
		for name := range apack.CliContribution {
			if cmdName == "" || cmdName == name {
				cliApacks[name] = append(cliApacks[name], apack)
			}
		}
	}
	for name, apacks := range cliApacks {
		curName := name
		if len(apacks) > 1 {
			// Capture loop variables to avoid closure issues
			curApacks := apacks
			addAmbigiousCommand(curName, curApacks)
		} else if len(apacks) == 1 {
			curApack := apacks[0]
			addCliCommand(curName, &curApack, sltExe, "", groups)
		}
	}
}

// removes from args the arguments defined in sltCliCommands
func prepareSltSpecificArgs(args []string) []string {
	filtered := args

	idx := slices.Index(filtered, argSltVerbose)
	if idx != -1 {
		valueSltVerbose = true
		filtered = append(filtered[:idx], filtered[idx+1:]...)
	}

	idx = slices.Index(filtered, argSkipSlConf)
	if idx != -1 {
		filtered = append(filtered[:idx], filtered[idx+1:]...)
	}

	idx = slices.Index(filtered, argSlConf)
	if idx != -1 && idx+1 < len(filtered) {
		//remove --slconf and its value from args to avoid duplication
		filtered = append(filtered[:idx], filtered[idx+2:]...)
	}

	return filtered
}

func addCliCommand(cmdName string, apackStruct *metadata.ApackStruct, sltExe string, slConf string, groups *cobraGroups) {
	if cliContribution, ok := apackStruct.CliContribution[cmdName]; ok {
		cobraCmd := cobra.Command{
			Use:                cmdName,
			Short:              "SLT Extension: " + cliContribution.Description,
			DisableFlagParsing: true,
			GroupID:            groups.groupId(rootCmd, cliContribution.Category),
			Run: func(cmd *cobra.Command, args []string) {
				toolArgs := prepareSltSpecificArgs(args)
				// --slt-verbose prints SLT diagnostics only; tool stdout/stderr always pass through.
				if valueSltVerbose {
					fmt.Fprintf(os.Stderr, "SLT: running %s via apack %s (%s/%s)\n",
						cmdName, apackStruct.ApackFileName, apackStruct.PackageId, apackStruct.PackageVersion)
				}
				_, err := apackApi.RunCliFunc(cmdName, apackStruct, &metadata.ApackParams{
					ArgsString:   toolArgs,
					InheritStdio: true,
					SltExe:       sltExe,
					SlConf:       slConf,
				})
				if err != nil {
					if !exitIfToolError(err) {
						red := color.New(color.FgRed, color.Bold)
						red.Println(err)
						logger.FlushLog()
						exitFn(-1)
					}
				}
			},
		}
		rootCmd.AddCommand(&cobraCmd)
		addCliHelp = true
	}
}

// slconf - keep order, first found command is used
func prepareCommandsSlConf(apacks []metadata.ApackStruct, sltExe string, slConf string, groups *cobraGroups) {
	processedCommands := make(map[string]bool)
	for _, apack := range apacks {
		for name := range apack.CliContribution {
			if processedCommands[name] {
				//we have to keep order from .slconf - first found shall be used
				continue
			}
			// Capture loop variables to avoid closure issues
			cmdName := name
			apackStruct := apack
			addCliCommand(cmdName, &apackStruct, sltExe, slConf, groups)
			processedCommands[name] = true
		}
	}
}

func addAmbigiousCommand(cmdName string, apacks []metadata.ApackStruct) {
	var duplicates strings.Builder
	for _, apack := range apacks {
		if len(duplicates.String()) > 0 {
			duplicates.WriteString(" ")
		}
		duplicates.WriteString(fmt.Sprintf("%s/%s", apack.PackageId, apack.PackageVersion))
	}
	text := fmt.Sprintf("slt %s was ambiguously defined by [%s]", cmdName, duplicates.String())
	ambigiousHelp.WriteString("  " + text + "\n")
	cobraCmd := cobra.Command{
		Use:   cmdName,
		Short: "[Ambiguous] " + text,
		Run: func(cmd *cobra.Command, args []string) {
			red := color.New(color.FgRed, color.Bold)
			red.Println("Error: command " + text)
			red.Println(ambigiousInfoSuffix)
			os.Exit(-1)
		},
		DisableFlagParsing: true,
	}
	cobraCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		red := color.New(color.FgRed, color.Bold)
		red.Println("Error: command " + text)
		red.Println(ambigiousInfoSuffix)
	})
	rootCmd.AddCommand(&cobraCmd)
}

// exitIfToolError prints a launched tool's failure and exits with its status.
// It returns false when err is not a tool exit, so the caller can report it.
func exitIfToolError(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	red := color.New(color.FgRed, color.Bold)
	red.Println(err)
	logger.FlushLog()
	exitFn(exitErr.ExitCode())
	return true
}

func createApackRegistry() (*metadata.ApackRegistry, error) {
	localPkgs, err := utilAPI.ReadLocals()
	if err != nil {
		return nil, fmt.Errorf("error creating apack registry (readLocals): %w", err)
	}
	toolsPkgs, err := coreAPI.SyncTools(localPkgs, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating apack registry (SyncTools): %w", err)
	}
	return apackApi.CreateApackRegistry(toolsPkgs)
}
