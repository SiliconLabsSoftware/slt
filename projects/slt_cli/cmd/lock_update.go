/*******************************************************************************
 * @file
 * @brief The CLI command for updating a recipe lockfile.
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
	"bytes"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
)

var (
	lockUpdateLockfile     string
	lockUpdateDryRun       bool
	lockUpdateCheckUpdates = true
)

func init() {
	lockCmd.AddCommand(lockUpdateCmd)
	lockUpdateCmd.Flags().StringVarP(&argFileName, "file", "f", "", "input recipe file")
	lockUpdateCmd.Flags().StringVar(&lockUpdateLockfile, "lockfile", "", "output lock file")
	lockUpdateCmd.Flags().BoolVar(&lockUpdateDryRun, "dry-run", false, "preview lockfile changes without writing")
	lockUpdateCmd.Flags().BoolVar(&lockUpdateCheckUpdates, "check-updates", true, "during dependency resolution, any package updates will be applied")
}

var lockUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a lockfile",
	Long:  `Update a lockfile from a pkg.slt recipe without installing dependencies.`,
	Run: func(cmd *cobra.Command, _ []string) {
		var argsMap = commands.Args{}

		recipePath, lockPath, err := utilAPI.NormalizeLockUpdatePaths(argFileName, lockUpdateLockfile)
		checkErr(err)

		valve := activateOutputSafetyValveIfJson()

		argsMap[metadata.ArgFileName] = recipePath
		argsMap[metadata.ArgLockfile] = lockPath
		argsMap[metadata.ArgDryRun] = lockUpdateDryRun
		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap[metadata.ArgCheckUpdates] = resolveCheckUpdates(
			cmd.Flags().Changed("check-updates"),
			lockUpdateCheckUpdates,
			utilAPI.GetSettings(),
		)

		progressInfo := metadata.ProgressInfo{}
		progressInfo.ProgressConsumer = logProgress
		if argJsonOutput {
			if err := coreAPI.SetProgressInfo(&progressInfo); err != nil {
				cobra.CheckErr(err)
			}
		}

		createCancelChannel()
		results, err := coreAPI.LockUpdate(argsMap)
		valve.closeOutputSafetyValve()
		if err == nil && printPackageDiffDryRunResult(results, lockUpdateDryRun) {
			return
		}
		printResult(results, err)
	},
}

func printPackageDiffDryRunResult(msg string, dryRun bool) bool {
	if argJsonOutput || !dryRun {
		return false
	}
	sections := strings.Split(msg, "\n\nUnchanged Packages:\n\n")
	if len(sections) != 2 || !strings.HasPrefix(sections[0], "Package Changes:\n\n") {
		return false
	}

	changesBlock := strings.TrimPrefix(sections[0], "Package Changes:\n\n")
	unchangedBlock := sections[1]

	color.Cyan("Package Changes:")
	printLockUpdateChangesSectionBody(changesBlock)
	color.Cyan("Unchanged Packages:")
	printLockUpdateUnchangedSectionBody(unchangedBlock)

	return true
}

// printLockUpdateDryRunResult keeps the historical name for lock-update tests.
func printLockUpdateDryRunResult(msg string) bool {
	return printPackageDiffDryRunResult(msg, lockUpdateDryRun)
}

func printLockUpdateChangesSectionBody(body string) {
	printLockUpdateTabulatedBody(body, func(w *tabwriter.Writer, line string) {
		left, right, hasArrow := strings.Cut(line, "→")
		if !hasArrow {
			fmt.Fprintln(w, line)
			return
		}

		leftFields := strings.Fields(strings.TrimSpace(left))
		if len(leftFields) == 0 {
			fmt.Fprintf(w, "\t\t→\t%s\n", strings.TrimSpace(right))
			return
		}

		pkgID := leftFields[0]
		fromVal := strings.Join(leftFields[1:], " ")
		toVal := strings.TrimSpace(right)
		fmt.Fprintf(w, "%s\t%s\t→\t%s\n", pkgID, fromVal, toVal)
	})
}

func printLockUpdateUnchangedSectionBody(body string) {
	printLockUpdateTabulatedBody(body, func(w *tabwriter.Writer, line string) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			fmt.Fprintln(w)
			return
		}
		if len(fields) == 1 {
			fmt.Fprintln(w, fields[0])
			return
		}

		pkgID := fields[0]
		version := strings.Join(fields[1:], " ")
		fmt.Fprintf(w, "%s\t%s\n", pkgID, version)
	})
}

func printLockUpdateTabulatedBody(body string, printLine func(w *tabwriter.Writer, line string)) {
	lines := strings.Split(body, "\n")
	white := color.New(color.FgWhite)
	if len(lines) == 1 && lines[0] == "none" {
		white.Fprintln(color.Output, "none")
		return
	}

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
	for _, line := range lines {
		if line == "" {
			continue
		}
		printLine(w, line)
	}
	_ = w.Flush()
	white.Fprint(color.Output, buf.String())
}
