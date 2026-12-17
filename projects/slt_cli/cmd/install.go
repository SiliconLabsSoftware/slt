/*******************************************************************************
 * @file
 * @brief Installation flags and forwarding of package or recipe requests.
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
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"

	"github.com/spf13/cobra"
)

var (
	installNoLock       = false
	installForce        = false
	installSettings     string
	installCheckUpdates = true
)

func init() {
	rootCmd.AddCommand(installCmd)

	installCmd.Flags().StringVarP(&argFileName, "file", "f", "", "install from recipe")
	installCmd.Flags().StringVarP(&argEngine, "engine", "e", "", "engine name")
	installCmd.Flags().BoolVar(&installNoLock, "no-lock", false, "no lock / no slconf files will be generated")
	installCmd.Flags().BoolVar(&installForce, "force", false, "force to install same version even if already installed, works for Archives only")
	installCmd.Flags().StringVarP(&installSettings, "settings", "s", "", "path to a local settings file")
	installCmd.Flags().BoolVar(&installCheckUpdates, "check-updates", true, "during dependency resolution, any package updates will be applied")
}

var installCmd = &cobra.Command{
	Use:     "install [id id ...]",
	Short:   "Install package(s)",
	Long:    `Install packages(s) by id or recipe by path; id might be in form id/version`,
	GroupID: "package",
	Run: func(cmd *cobra.Command, args []string) {
		var argsMap = commands.Args{}

		if argFileName == "" && len(args) == 0 {
			fmt.Println("No package references nor file supplied. Using local directory pkg.slt")
			// set to {CWD}/pkg.slt
			currentDir, cwdErr := os.Getwd()
			checkErr(cwdErr)

			argFileName = filepath.Join(currentDir, "pkg.slt")
		}
		err := validateSltRefs(args)
		checkErr(err)

		valve := activateOutputSafetyValveIfJson()

		argsMap[metadata.ArgJsonOutput] = argJsonOutput
		argsMap[metadata.ArgRefs] = args
		argsMap[metadata.ArgEngine] = argEngine
		argsMap[metadata.ArgFileName] = argFileName
		argsMap[metadata.ArgNoLock] = installNoLock
		argsMap[metadata.ArgForce] = installForce

		argsMap["uncOutput"] = isUncOutput()

		settingsMap := make(map[string]string)
		if cmd.Flags().Changed("settings") {
			lclSettingsMap, err := utilAPI.LoadSettings(installSettings)
			checkErr(err)
			settingsMap = lclSettingsMap
		} else {
			settingsMap = utilAPI.GetSettings()
		}
		argsMap[metadata.ArgSettings] = settingsMap

		argsMap[metadata.ArgCheckUpdates] = resolveCheckUpdates(
			cmd.Flags().Changed("check-updates"),
			installCheckUpdates,
			settingsMap,
		)

		progressInfo := metadata.ProgressInfo{}
		progressInfo.ProgressConsumer = logProgress

		if argJsonOutput {
			if err := coreAPI.SetProgressInfo(&progressInfo); err != nil {
				cobra.CheckErr(err)
			}
		}

		createCancelChannel()
		logger.Log("Core install command: starting...")
		results, err := coreAPI.Install(argsMap)
		logger.Log("Core install command: completed.")
		valve.closeOutputSafetyValve()
		printResult(results, err)
	},
}

func logProgress(report metadata.ProgressReport) {
	logger.Log(report.Label)
}

// this function validates the ref format matching slt spec:
// "id/version@user/channel|prerelease|force|tool-requires"
// examples of valid references:
// pkgA
// pkgA/~
// pkgA/1.2.3
// pkgA/1.2.3|prerelease
// gecko-sdk/~@wisun/stable|prerelease
// pkgA/~1|prerelease
// pkgA/1.2.3@my-user/my-channel|prerelease
// tool-commander|force|tool-requires
// gecko-sdk/4.5.0-ifc1@matter|tool-requires|force|prerelease
func validateSltRefs(refs []string) error {
	for _, ref := range refs {
		if err := validateOneSltRef(ref); err != nil {
			return err
		}
	}
	return nil
}

// allowedSltRefQualifiers lists the qualifier tokens permitted after a '|'
// in an SLT package reference.
var allowedSltRefQualifiers = map[string]bool{
	"prerelease":    true,
	"force":         true,
	"tool-requires": true,
}

func validateOneSltRef(ref string) error {
	r := strings.TrimSpace(ref)
	if r == "" {
		return fmt.Errorf("invalid package ref %q: empty", ref)
	}
	if strings.ContainsAny(r, " \t\n\r") {
		return fmt.Errorf("invalid package ref %q: must not contain whitespace", ref)
	}

	// Split off qualifiers; everything after the first '|' is a list of qualifier tokens.
	parts := strings.Split(r, "|")
	main := parts[0]
	qualifiers := parts[1:]

	seen := map[string]bool{}
	for _, q := range qualifiers {
		if q == "" {
			return fmt.Errorf("invalid package ref %q: empty qualifier", ref)
		}
		if !allowedSltRefQualifiers[q] {
			return fmt.Errorf("invalid package ref %q: unknown qualifier %q (allowed: prerelease, force, tool-requires)", ref, q)
		}
		if seen[q] {
			return fmt.Errorf("invalid package ref %q: duplicate qualifier %q", ref, q)
		}
		seen[q] = true
	}

	if main == "" {
		return fmt.Errorf("invalid package ref %q: missing id", ref)
	}

	// Split off optional "@user[/channel]".
	idVer := main
	if at := strings.IndexByte(main, '@'); at >= 0 {
		idVer = main[:at]
		userChannel := main[at+1:]
		if userChannel == "" {
			return fmt.Errorf("invalid package ref %q: missing user/channel after '@'", ref)
		}
		ucParts := strings.Split(userChannel, "/")
		if len(ucParts) > 2 {
			return fmt.Errorf("invalid package ref %q: user/channel must be in form 'user' or 'user/channel'", ref)
		}
		for _, p := range ucParts {
			if err := validateSltRefIdentifier(p, ref); err != nil {
				return err
			}
		}
	}

	if idVer == "" {
		return fmt.Errorf("invalid package ref %q: missing id before '@'", ref)
	}

	id := idVer
	version := ""
	if slash := strings.IndexByte(idVer, '/'); slash >= 0 {
		id = idVer[:slash]
		version = idVer[slash+1:]
		if id == "" {
			return fmt.Errorf("invalid package ref %q: missing id before '/'", ref)
		}
		if version == "" {
			return fmt.Errorf("invalid package ref %q: missing version after '/'", ref)
		}
	}
	if err := validateSltRefIdentifier(id, ref); err != nil {
		return err
	}
	if version != "" {
		if err := utilAPI.ValidateVersionAgainstSltSpec(version); err != nil {
			return fmt.Errorf("invalid package ref %q: %w", ref, err)
		}
	}
	return nil
}

// validateSltRefIdentifier checks that an identifier (package id, user, or channel) only
// contains the characters allowed by the SLT ref spec: ASCII letters, digits, '.', '_' and '-'.
func validateSltRefIdentifier(s, original string) error {
	if s == "" {
		return fmt.Errorf("invalid package ref %q: empty identifier", original)
	}
	for _, ch := range s {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '.' || ch == '_' || ch == '-' {
			continue
		}
		return fmt.Errorf("invalid package ref %q: identifier contains invalid character %q", original, string(ch))
	}
	return nil
}

// resolveCheckUpdates applies the shared install/update CLI policy for --check-updates:
// - if the flag was explicitly set, use flagValue
// - else if settings define checkUpdates, use that boolean
// - else keep flagValue (the cobra default, typically true)
func resolveCheckUpdates(flagChanged bool, flagValue bool, settingsMap map[string]string) bool {
	if flagChanged {
		return flagValue
	}
	if settingsMap != nil {
		if v, ok := settingsMap[metadata.ArgCheckUpdates]; ok {
			return strings.ToLower(v) == "true"
		}
	}
	return flagValue
}
