/*******************************************************************************
 * @file
 * @brief Tests consistency between Conan engine command flags and the published apack API.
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

/*
Purpose: confirm that the API defined in conan_engine.json
matches the API defined in CLI executable. Flag any CLI
executable arguments that are not defined in conan_engine.json.
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/spf13/pflag"
)

var conanEngineApackAPIMap map[string][]string

func TestConanEngineApackAPI_Test_Setup(t *testing.T) {
	var err error
	conanEngineApackAPIMap, err = extractApackFunctionArgs("../conan_engine.json")
	if err != nil {
		t.Fatalf("TestApackAPI_Test_Setup: failed to extract apack function args: %v", err)
	}
}

func TestConanEngineApackAPI_Dependencies_API_Matches(t *testing.T) {
	cmdName := "dependencies"

	// get the flags for the dependencies command
	dependenciesFlags := dependenciesCmd.Flags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, dependenciesFlags, apackArgs, t)
}

func TestConanEngineApackAPI_Download_API_Matches(t *testing.T) {
	cmdName := "download"

	// get the flags for the download command
	downloadFlags := downloadMetadataCmd.Flags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, downloadFlags, apackArgs, t)
}

func TestConanEngineApackAPI_Initialize_API_Matches(t *testing.T) {
	cmdName := "initialize"

	// get the flags for the initialize command
	initializeFlags := initializeCmd.Flags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, initializeFlags, apackArgs, t)
}

func TestConanEngineApackAPI_Install_API_Matches(t *testing.T) {
	cmdName := "install"

	// get the flags for the install command
	installFlags := installCmd.Flags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, installFlags, apackArgs, t)
}

func TestConanEngineApackAPI_List_API_Matches(t *testing.T) {
	cmdName := "list"

	// get the flags for the list command
	listFlags := listCmd.Flags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, listFlags, apackArgs, t)
}

func TestConanEngineApackAPI_RemoteList_API_Matches(t *testing.T) {
	cmdName := "remoteList"

	// get the flags for the list command
	remoteListFlags := remoteListCmd.Flags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, remoteListFlags, apackArgs, t)
}

func TestConanEngineApackAPI_Uninstall_API_Matches(t *testing.T) {
	cmdName := "uninstall"

	// get the flags for the uninstall command
	uninstallFlags := uninstallCmd.Flags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, uninstallFlags, apackArgs, t)
}

func TestConanEngineApackAPI_Version_API_Matches(t *testing.T) {
	cmdName := "version"

	// get the flags for the version command
	versionFlags := rootCmd.PersistentFlags()

	// get cmd args from conan_engine.json
	apackArgs := conanEngineApackAPIMap[cmdName]

	ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName, versionFlags, apackArgs, t)
}

// =========================== HELPER FUNCTIONS ===========================

/*
Validate that all flags for a given command are defined in conan_engine.json
*/
func ConanEngineApackAPI_Validate_Flags_In_Apack_API(cmdName string, cmdFlags *pflag.FlagSet, apackArgs []string, t *testing.T) {
	// get the flags for the dependencies command
	cmdFlags.VisitAll(func(flag *pflag.Flag) {
		if !slices.Contains(apackArgs, flag.Name) {
			t.Errorf("Command '%s' flag missing in conan_engine.json. Missing: %s / Apack Args: %v\n", cmdName, flag.Name, apackArgs)
		}
	})
}

/*
extractApackFunctionArgs reads the apack JSON file at jsonPath, walks the
top-level "function" node, and for every direct child (an apack function)
extracts the list of argument names found in its "cmd" string.

In the JSON, arguments are identified by a "--" prefix and may appear in
two forms:
  - direct flags, e.g.  --id ${id}
  - conditional flags, e.g.  ${pretty-print?--pretty-print:}

The "--" prefix is stripped from the returned values so they can be
compared directly with pflag.Flag.Name. If a cmd has no "--" arguments
the corresponding slice in the returned map is empty but non-nil.
*/
func extractApackFunctionArgs(jsonPath string) (map[string][]string, error) {
	// minimal typed view of the apack JSON: only the parts we need
	type apackFunctionsFile struct {
		Function map[string]struct {
			Cmd string `json:"cmd"`
		} `json:"function"`
	}

	// read the JSON file from disk
	buffer, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("extractApackFunctionArgs: failed to read %s: %w", jsonPath, err)
	}

	// unmarshal into the typed view, which locates the "function" node and
	// each child's "cmd" string in a single step
	var parsed apackFunctionsFile
	if err := json.Unmarshal(buffer, &parsed); err != nil {
		return nil, fmt.Errorf("extractApackFunctionArgs: failed to parse %s: %w", jsonPath, err)
	}

	// regex matches any "--<name>" token; capture group 1 yields the name
	// without the "--" prefix. Works for both direct flags and conditionals.
	flagRe := regexp.MustCompile(`--([A-Za-z][A-Za-z0-9_-]*)`)

	result := make(map[string][]string, len(parsed.Function))
	for name, fn := range parsed.Function {
		// always seed the slice as empty (not nil) so callers can iterate
		// without nil-checks even when a cmd has zero "--" arguments
		args := make([]string, 0)

		// scan the cmd string and collect each "--" argument name (in order
		// of appearance) with the prefix already stripped via the regex
		// capture group
		for _, match := range flagRe.FindAllStringSubmatch(fn.Cmd, -1) {
			args = append(args, match[1])
		}

		result[name] = args
	}

	return result, nil
}
