/*******************************************************************************
 * @file
 * @brief Installer engine contracts and mapping of options to command arguments.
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

//Package enginesapi implementation
package enginesapi

import (
	"fmt"
	"slt/slt_core/metadata"
	"strings"
)

// EngineOptions struct:
// Any specific options for the engine beyond that of the required paremeters to execute a given call.
// Typically this is used for allowing customisation of the engine's behavior for any engine that supports
// a given customisation. Not all engines are required to react to all options, so all options represented
// here would be merely suggestions. The default zero value means no additional options. The engine may
// choose to ignore any options it does not support. No options here are ever required.
// The actual pass-thru of an option to an engine is via adatper packs -- hence the option key is the key
// used in the apack.json, not the actual --dash-command. The argument isn't even passed unless an apack definition
// indicates support for that key.
type EngineOptions struct {
	Options map[string]any
}

// EngineOptionsToCmdMapping func:
// Converts the mapping used normally, which is a key to any kind of type, into a mapping of command line options.
// This handles stringifying types as well as proper handling of boolean flags.
// delimeter - if specified used to convert []string to string with item separated by delimeter
func (eo EngineOptions) EngineOptionsToCmdMapping(delimiter string, engine string) map[string]string {
	cmdMap := make(map[string]string)
	for k, v := range eo.Options {
		// bool options are empty values (the key on its own means true, and lack of it means false)
		if t, ok := v.(bool); ok {
			if t {
				cmdMap[k] = "true"
			}
		} else if arr, ok := v.([]string); ok {
			// If value is []string, join with delimiter
			if delimiter != "" {
				cmdMap[k] = strings.Join(arr, delimiter)
			} else {
				cmdMap[k] = strings.Join(arr, " ")
			}
		} else if arr, ok := v.(map[string][]string); ok {
			// If value is map[string][]string, join with delimiter
			if delimiter != "" {
				for engineKey, value := range arr {
					if engineKey == engine {
						cmdMap[k] = strings.Join(value, delimiter)
						break
					}
				}
			} else {
				for engineKey, value := range arr {
					if engineKey == engine {
						cmdMap[k] = strings.Join(value, " ")
						break
					}
				}
			}
		} else {
			// all other non bool types, stringify
			cmdMap[k] = fmt.Sprintf("%v", v)
		}
	}
	return cmdMap
}

// EngineOptionsCheckUpdates const:
// EngineOption for the unique 'slt dependencies' extension to conan (defined in cmd.slt.py). Only relevant for
// 'dependencies' calls.
const EngineOptionsCheckUpdates = "checkupdates"

// EngineOptionsUpdate const:
// EngineOption to indicate a given command should run updates if needed, which can be expensive as it will likely
// be checking for
const EngineOptionsUpdate = "update"

// EngineOptionsManifestOnly const:
// When true, archive GetDependencies resolves packages from EngineParams.Manifest only —
// no remotes and no offline local-cache lookup. Used by sibling-lock install (lock-manifest).
const EngineOptionsManifestOnly = "manifestonly"

// EngineOptionsReleaseStream carries recipe release-stream context into dependency
// resolution. The apack engine applies it per ref and removes it before the Conan CLI.
const EngineOptionsReleaseStream = "relstream"

// EngineParams - params to pass to the values to EngineAPI
type EngineParams struct {
	Refs     []string
	ConfDir  string
	Force    bool
	Manifest []metadata.Package
	// StreamAwareManifest, when non-empty, is used to decide which recipe roots
	// are release-stream aware (channel overwrite). Sibling lock-install passes
	// the full generic manifest here while Manifest stays the archive lock-manifest.
	StreamAwareManifest  []metadata.Package
	RemoteFiles          []string
	EngineOps            *EngineOptions
	IncludeDeps          bool
	LocalPkgs            []metadata.LocalPackage
	RecipePkgs           []metadata.RecipePackage
	Settings             []string
	ResolveRestrictedURL RestrictedURLResolver
}

// RestrictedURLResolver resolves a restricted archive link to a short-lived
// download URL via an authenticated API. Returns the resolved download URL or an error.
type RestrictedURLResolver func(archiveLink string) (downloadURL string, err error)

// EngineAPI API
type EngineAPI interface {
	//Remotes returns list of remotes in []string
	Remotes() ([]string, error)

	//List packages
	List(id []string, remoteFiles ...[]string) ([]metadata.Package, error)

	// GetInstalledPackages returns the latest installed version of each package
	// known to this engine (id=* semantics). Used by `slt update --dry-run` (use case #5).
	// Archive and Conan: latest package per id from local.json (filtered by installer type).
	// Conan local cache is not used — cache ≠ SLT install (see locate / local.json).
	GetInstalledPackages() ([]metadata.LocalPackage, error)

	// InstallPackages:
	InstallPackages(params *EngineParams) ([]metadata.LocalPackage, error)

	// UninstallPackages:
	// Returns a list of removed packages during uninstall AND an error, if there is one. An error indicates
	// one or more input packages were not properly uninstalled.
	// engineOps - additional options for the engine, passed through to the engine if relevant.
	UninstallPackages(params *EngineParams) ([]metadata.LocalPackage, error)

	//GetDependencies(recipePkgs []metadata.RecipePackage, manifest []metadata.Package) ([]metadata.Dependency, error)
	GetDependencies(params *EngineParams) ([]metadata.Dependency, error)

	//Version returns engine version in string
	Version() (string, error)

	// SetProgressInfo function
	SetProgressInfo(pi *metadata.ProgressInfo)

	// Cancel func
	Cancel(userConsole bool) error

	//ResetCancel func
	ResetCancel()

	// DownloadMetadata downloads metadataFilename for each ref.
	// The result map is keyed by the ref that was passed in. Each value is the
	// directory that contains the downloaded metadata. Fail-fast behavior is
	// owned by the engine.
	// remoteFiles, when set, are engine remote JSON files merged for the call,
	// the same list install passes as --remote-files.
	DownloadMetadata(refs []string, metadataFilename string, engineOps EngineOptions, remoteFiles ...[]string) (map[string]string, error)

	//Perform engine initialization to setup engine environment for its command execution
	Initialize() (string, error)

	// Add local package (e.g. archive, conan) instead of installing it from remote.
	// id - single package ID - format is packageName/version
	// path - path to package root directory - contains app executable or conanfile.py for editable pkg
	// @return on success, list of registered packages and nil for error; on failure,
	// empty string and error with cause
	EditableAdd(id, path string) ([]metadata.LocalPackage, error)

	// Remove local package (e.g. archive, conan) not installed from remote.
	// @return on success, list of unregistered package and nil for error; on failure,
	// empty string and error with cause
	EditableRemove(id string) ([]metadata.LocalPackage, error)

	// RemoteLogin authenticates the engine against remotes described by the
	// supplied engine-owned remote files using the given user/password.
	RemoteLogin(remoteFiles []string, user string, password string) error

	// ClearAuth removes any persisted authentication state previously
	// established by RemoteLogin. Engines without remote-auth support should
	// return nil. ClearAuth is invoked by SLT during `slt auth logout` and
	// at the end of an ephemeral session.
	ClearAuth(remoteFiles ...[]string) error
}

// EngineManagerAPI interface
// filter - comma separated list of engines; if all - all the availble engines to be returned
type EngineManagerAPI interface {
	GetEngines(filter string, manifest []metadata.Package) ([]EngineInfo, error)
	GetInstalledEngines() ([]EngineInfo, error)
	SetProgressInfo(pi *metadata.ProgressInfo) error
	SetSltVersion(version string)
}

// EngineInfo struct
type EngineInfo struct {
	API     EngineAPI
	Name    string
	BuiltIn bool
	Version string
}
