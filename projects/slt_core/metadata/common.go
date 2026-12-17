/*******************************************************************************
 * @file
 * @brief Shared types for manifest remotes and line-oriented output.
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
	"errors"
	"reflect"
)

// series of constant values for argument names in the args map passed to, and used from Core API
const (
	// ArgRefs []string list of references 'id/version' (version is optional)
	ArgRefs = "refs"
	// ArgRef string - a single references 'id/version' (version is optional)
	ArgRef = "ref"
	// ArgFileName - string, path to a file
	ArgFileName = "fileName"
	// ArgRecipeFile - string, path to a recipe (pkg.slt) file used as the package list of a command
	// whose ArgFileName is already taken by another meaning (for example 'download', where it is the metadata path)
	ArgRecipeFile = "recipeFile"
	// ArgOutput - string, output path
	ArgOutput = "output"
	// ArgLockfile - string, lockfile path for lock update
	ArgLockfile = "lockfile"
	ArgEngine   = "engine"
	// ArgNoLock - bool, if true - no lock file will be generated
	ArgNoLock = "noLock"
	// ArgForce - bool, if true - force the operation
	ArgForce = "force"
	// ArgPkgLintChecks - []string, optional lint rule IDs for PkgLint (--checks).
	// Omitted → all checks. Values: "all", "none", "release-stream", "version", "channel".
	ArgPkgLintChecks = "checks"
	// ArgReleaseStream - string, target release stream for pkg upgrade (--release-stream).
	ArgReleaseStream = "releaseStream"
	// ArgEscape - bool, if true - write escape=true on the added recipe dependency
	ArgEscape = "escape"
	// ArgJsonOutput - bool, if true - JSON ouptut is required
	ArgJsonOutput = "json"
	// ArgOffline - bool, if true - offline mode is enabled
	ArgOffline = "offline"
	// ArgDryRun - bool, if true - preview changes without writing
	ArgDryRun = "dryRun"
	// ArgCheckUpdates - bool Conan specfic command, Conan shall check for updates during dependencies and installation
	ArgCheckUpdates = "checkUpdates"
	// ArgSkipRunningCheck - bool, if true - skip running check during uninstall or update
	ArgSkipRunningCheck = "skipRunningCheck"
	// ArgSettings map[string]string - settings map: name (key) - value (string)
	ArgSettings = "settings"
	// ArgUseSlconf if set to true, an slconf file will try to be used. This is implicitly active if 'ArgSlconfFile' is also
	// series of constant values for argument names in the args map passed to, and used from,
	// the core API.
	// if set to true, an slconf file will try to be used. This is implicitly active if 'ArgSlconfFile' is also
	// set, but this also means an attempt will be made to search the current working directory for .slconf files
	ArgUseSlconf = "useSlconf"
	// ArgSlconfFile indicates specifically to use this given slconf file to refine the context of a locate.
	ArgSlconfFile = "slconfFile"
	// ArgLimitLatestVersion if set to true, this only returns the latest versions of packages IF AND ONLY IF there are multiple
	// found. Specifying a specific id/version of course would take priority over this.
	ArgLimitLatestVersion = "limitLatestVersion"
	// ArchiveEngine = archive installer type
	ArchiveEngine = "archive"
	// ConanEngine = archive installer type
	ConanEngine = "conan"
	// P2Engine = archive installer type
	P2Engine = "p2"
	// PackageTypeTools = tools pkgs
	PackageTypeTools = "tools"
	// PackageTypeApack = apack pkgs
	PackageTypeApack = "apack"
	// PackageTypeSoftware = software pkgs
	PackageTypeSoftware = "software"
	// PackageTypeSystem = system pkgs
	PackageTypeSystem = "system"
	// PackageTypeOther = other pkgs
	PackageTypeOther = "other"
	// PackageTypeSdk - sdk
	PackageTypeSdk = "sdk"
	// PackageTypeToolchain const
	PackageTypeToolchain = "toolchain"
	// AnyCompatibleVersion const
	AnyCompatibleVersion = "ANY"
	// PackageTypeAdapterFirmware const
	PackageTypeAdapterFirmware = "adapter-firmware"
	// UseUnc const
	UseUnc = "useUnc"
	// SltСliId - slt_cli id
	SltСliId = "slt-cli"
	// ArgAll - all packages
	ArgAll            = "all"
	PackageTypeV5tool = "v5-tool"
	SkipV5ToolSetting = "skipV5Tool"
	//id for conan engine
	ConanEngineId = "conan"
)

// SlConf const
const SlConf = "slconf"

// ManifestRemote is a named remote manifest source as stored in settings.toml or auth.json.
type ManifestRemote struct {
	Name string `toml:"name" json:"name"`
	URL  string `toml:"url"  json:"url"`
}

// LineConsumer func - used to deliver progress to UI / stdout
type LineConsumer func(string)

// PkgTypes struct
type PkgTypes struct {
	Id          string `json:"id,omitempty"`
	PackageType string `json:"packageType,omitempty"`
	Icon        string `json:"icon,omitempty"`
}

// ErrCancelled error
var ErrCancelled = errors.New("cancelled")

// CopyStructViaReflect func: generic func to copy obj via reflect
func CopyStructViaReflect[T any](source T) (T, error) {
	// Check if the source is a struct
	if reflect.ValueOf(source).Kind() != reflect.Struct {
		return source, errors.New("the source must be a struct")
	}

	// Create a new instance of the struct type
	destination := reflect.New(reflect.TypeOf(source)).Elem()

	// Get the value of the source struct
	sourceValue := reflect.ValueOf(source)

	// Copy the fields from the source to the destination
	for i := 0; i < sourceValue.NumField(); i++ {
		if sourceValue.Field(i).Kind() == reflect.Slice {
			copiedSlice := reflect.MakeSlice(sourceValue.Field(i).Type(), sourceValue.Field(i).Len(), sourceValue.Field(i).Len())
			reflect.Copy(copiedSlice, sourceValue.Field(i))
			destination.Field(i).Set(copiedSlice)
		}
		destination.Field(i).Set(sourceValue.Field(i))
	}

	// Return the copied struct
	return destination.Interface().(T), nil
}

// FormatType - type for printing result
type FormatType int

// defines enum
const (
	FormatTypeList FormatType = iota
	FormatTypeInstall
	FormatTypeAll
)

// SltExternalEngines - list of external engines
var SltExternalEngines = []string{
	ConanEngine,
	P2Engine,
}
