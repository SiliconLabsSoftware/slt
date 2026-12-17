/*******************************************************************************
 * @file
 * @brief Decoding and validation of apack function and association declarations.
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

//Package metadata implementation
package metadata

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"slt/slt_libs/logger"
	"strings"
)

// ApackArgsMap map
type ApackArgsMap map[string]any

//type ApackArgsMapV2 map[string]any

// ApackParams sruct - used to pass params to apack
type ApackParams struct {
	ArgsMap    ApackArgsMap
	EnvVars    []string
	Consumer   LineConsumer
	ArgsString []string
	SltExe     string
	SlConf     string
	// InheritStdio attaches the parent process stdin, stdout, and stderr to the
	// launched tool so it sees a real terminal. Output is not captured.
	InheritStdio bool
}

// LineConsumer func

// ApackExecutionResults struct
type ApackExecutionResults struct {
	Stdout string
	Stderr string
}

// ApackOption struct
type ApackOption struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Default     string `json:"default"`
}

// ApackMapOptions map
type ApackMapOptions map[string]ApackOption

// LaunchListItem describes one UI launch entry discovered under an installed package.
type LaunchListItem struct {
	LaunchId         string `json:"launchId"`
	PackageId        string `json:"packageId"`
	PackageVersion   string `json:"packageVersion,omitempty"`
	PackagePath      string `json:"packagePath"`
	ApackId          string `json:"apackId,omitempty"`
	ApackPath        string `json:"apackPath,omitempty"`
	Label            string `json:"label,omitempty"`
	ToolTip          string `json:"toolTip,omitempty"`
	Category         string `json:"category,omitempty"`
	LaunchUiFunction string `json:"launchUiFunction,omitempty"`
	UiKey            string `json:"uiKey,omitempty"`
}

// ApackExecutable struct
type ApackExecutable struct {
	Exe      string   `json:"exe,omitempty"`
	Optional bool     `json:"optional,omitempty"`
	Engine   string   `json:"engine,omitempty"`
	Lib      []string `json:"lib,omitempty"`
	Args     []string `json:"args,omitempty"`
}

type ApackFunction struct {
	Cmd           string   `json:"cmd,omitempty"`
	Description   string   `json:"description,omitempty"`
	AiVisibility  string   `json:"aiVisibility,omitempty"`
	Script        string   `json:"script,omitempty"`
	Compatibility []string `json:"compatibility,omitempty"`
}

// ApackAssociation declares a file extension that should open with one of the
// executables defined in the same apack.
type ApackAssociation struct {
	// Executable is the executable name as used in the apack "executable" map
	// (the part of the key before ':'), for example "radioconf".
	Executable  string `json:"executable"`
	Extension   string `json:"extension"`
	Description string `json:"description,omitempty"`
	Mime        string `json:"mime,omitempty"`
	Uti         string `json:"uti,omitempty"`
}

var (
	associationExtensionRegexp = regexp.MustCompile(`^\.[A-Za-z0-9_-]{1,32}$`)
	associationMimeRegexp      = regexp.MustCompile(`^[a-z0-9][a-z0-9.+-]*/[a-z0-9][a-z0-9.+-]*$`)
	associationUtiRegexp       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*$`)
)

// Validate checks the association against the apack that declares it. It does
// not touch the file system. A valid extension is stored in lowercase so every
// platform matches the same key.
func (a *ApackAssociation) Validate(apack *ApackStruct) error {
	if err := a.normalizeExtension(); err != nil {
		return err
	}
	if err := a.validateOptionalTypes(); err != nil {
		return err
	}
	if a.Executable == "" {
		return fmt.Errorf("association %s does not name an executable", a.Extension)
	}
	if apack != nil && !apack.hasExecutable(a.Executable) {
		return fmt.Errorf("association %s references unknown executable %q", a.Extension, a.Executable)
	}
	return nil
}

func (a *ApackAssociation) normalizeExtension() error {
	if a == nil || !associationExtensionRegexp.MatchString(a.Extension) {
		ext := ""
		if a != nil {
			ext = a.Extension
		}
		return fmt.Errorf("invalid association extension %q", ext)
	}
	a.Extension = strings.ToLower(a.Extension)
	return nil
}

func (a *ApackAssociation) validateOptionalTypes() error {
	if a.Mime != "" && !associationMimeRegexp.MatchString(a.Mime) {
		return fmt.Errorf("invalid association mime type %q for %s", a.Mime, a.Extension)
	}
	if a.Uti != "" && !associationUtiRegexp.MatchString(a.Uti) {
		return fmt.Errorf("invalid association uti %q for %s", a.Uti, a.Extension)
	}
	return nil
}

func (a *ApackStruct) hasExecutable(executable string) bool {
	for key := range a.Executable {
		name, _, _ := strings.Cut(key, ":")
		if name == executable {
			return true
		}
	}
	return false
}

// ApackStruct struct
type ApackStruct struct {
	Id                   string                     `json:"id,omitempty"`
	Description          string                     `json:"description,omitempty"`
	Label                string                     `json:"label,omitempty"`
	AiVisibility         string                     `json:"aiVisibility,omitempty"`
	Paths                []string                   `json:"path,omitempty"`
	Function             map[string]ApackFunction   `json:"function,omitempty"`
	Executable           map[string]ApackExecutable `json:"executable,omitempty"`
	Association          []ApackAssociation         `json:"association,omitempty"`
	Options              ApackMapOptions            `json:"option,omitempty"`
	FeatureLevel         int                        `json:"featureLevel,omitempty"`
	RequiredFeatureLevel string                     `json:"requiredFeatureLevel,omitempty"`
	UI                   map[string]interface{}     `json:"ui,omitempty"`
	CliContribution      map[string]CliContribution `json:"cli_contribution,omitempty"`
	ApackDirectory       string                     `json:"apack_directory,omitempty"`
	ApackFileName        string                     `json:"apack_file_name,omitempty"`
	PackageId            string                     `json:"package_id,omitempty"`
	PackageVersion       string                     `json:"package_version,omitempty"`
}

// UnmarshalJSON decodes an apack and splits function-key compatibility into
// ApackFunction.Compatibility. Keys may be bare names or
// "<function_name>:<compatibility>,<compatibility>".
func (a *ApackStruct) UnmarshalJSON(data []byte) error {
	type apackStructAlias ApackStruct
	var raw apackStructAlias
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*a = ApackStruct(raw)
	a.Function = NormalizeFunctionMap(a.Function)
	return nil
}

// NormalizeFunctionMap rewrites function map keys of the form
// "<function_name>:<compatibility>,<compatibility>" to bare function names,
// storing the compatibility values on ApackFunction.Compatibility.
// Keys without a ':' are left unchanged.
// When multiple keys normalize to the same name, the first key in sorted
// order is kept and later duplicates are skipped with a warning.
func NormalizeFunctionMap(functions map[string]ApackFunction) map[string]ApackFunction {
	if functions == nil {
		return nil
	}
	normalized := make(map[string]ApackFunction, len(functions))

	// Make sure we get a consistent order in case we have to delete one of them
	keys := slices.Sorted(maps.Keys(functions))
	for _, key := range keys {
		fn := functions[key]
		name, compatibility := splitFunctionKey(key)
		if _, exists := normalized[name]; exists {
			logger.Log("NormalizeFunctionMap: duplicate function %q from key %q; keeping first entry", name, key)
			continue
		}
		if len(compatibility) > 0 {
			fn.Compatibility = compatibility
		}
		normalized[name] = fn
	}
	return normalized
}

// splitFunctionKey parses "<function_name>:<compatibility>,<compatibility>".
func splitFunctionKey(key string) (name string, compatibility []string) {
	name, compatStr, ok := strings.Cut(key, ":")
	if !ok {
		return key, nil
	}
	if name == "" {
		return key, nil
	}
	if compatStr == "" {
		return name, nil
	}
	parts := strings.Split(compatStr, ",")
	compatibility = make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			compatibility = append(compatibility, part)
		}
	}
	return name, compatibility
}

// ApackLink struct
type ApackLink struct {
	Id          string        `json:"id,omitempty"`
	Version     string        `json:"version,omitempty"`
	Label       string        `json:"label,omitempty"`
	Description string        `json:"description,omitempty"`
	Link        []interface{} `json:"link,omitempty"`
	LinkFiles   []string
	LinkData    []LinkStruct
}

// LinkStruct struct
type LinkStruct struct {
	Type        string
	FilePattern string
	Depth       string
}

// CliContribution struct stores the info about CLI contributions
// see https://confluence.silabs.com/spaces/SS/pages/715577936/SLT+Extensible+Command+Line
type CliContribution struct {
	Function    string `json:"function"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

// ApackRecord struct stores one item for Apack registry
// type ApackRecord struct {
// 	CliContributionMap map[string]CliContribution `json:"cli_contribution"`
// 	Apacks             []ApackStruct              `json:"apacks"`
// }

// ApackRegistry map stores the apack registry info in a form of map
type ApackRegistry map[string][]ApackStruct

// ApackExecutableData struct
type ApackExecutableData struct {
	Path string   `json:"path,omitempty"`
	Cwd  string   `json:"cwd,omitempty"`
	Env  []string `json:"env,omitempty"`
	Args []string `json:"args,omitempty"`
}
