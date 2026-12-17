/*******************************************************************************
 * @file
 * @brief Command-line linting of release-stream recipe rules.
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
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
)

var (
	pkgLintForce  bool
	pkgLintChecks string
)

func init() {
	pkgCmd.AddCommand(pkgLintCmd)
	pkgLintCmd.Flags().StringVarP(&argFileName, "file", "f", "", "input recipe file")
	pkgLintCmd.Flags().BoolVar(&pkgLintForce, "force", false, "report lint findings as warnings and exit 0")
	pkgLintCmd.Flags().StringVar(&pkgLintChecks, "checks", "", "comma-separated lint rules to run: all, none, release-stream, version, channel (default: all)")
}

var pkgLintCmd = &cobra.Command{
	Use:   "lint",
	Short: "Lint a recipe for release-stream rules",
	Long: `Validate pkg.slt against release-stream lint checks. Reports all findings from enabled checks; without --force, findings are errors (non-zero). With --force, findings are warnings (exit 0). Recipe version 0 skips checks.

Use --checks to select rules (default: all). Examples: --checks version,channel  --checks release-stream  --checks all  --checks none`,
	Run: func(cmd *cobra.Command, _ []string) {
		recipePath, err := utilAPI.NormalizeLockRecipePath(argFileName)
		checkErr(err)
		if !utilAPI.FileExists(recipePath) {
			checkErr(fmt.Errorf("recipe file not found: %s", recipePath))
			return
		}

		valve := activateOutputSafetyValveIfJson()
		argsMap := commands.Args{
			metadata.ArgFileName:   recipePath,
			metadata.ArgForce:      pkgLintForce,
			metadata.ArgJsonOutput: argJsonOutput,
		}
		if cmd.Flags().Changed("checks") {
			argsMap[metadata.ArgPkgLintChecks] = splitPkgLintChecksFlag(pkgLintChecks)
		}

		results, err := coreAPI.PkgLint(argsMap)
		valve.closeOutputSafetyValve()
		printResult(results, err)
	},
}

// splitPkgLintChecksFlag turns the --checks string into tokens for Core.
// Empty string becomes an empty slice so Core can reject it.
func splitPkgLintChecksFlag(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
