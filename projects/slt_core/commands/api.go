/*******************************************************************************
 * @file
 * @brief The core command interface and its dependencies.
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

//Package commands implementation
package commands

import (
	"sync"
	"sync/atomic"

	"github.com/gofrs/flock"

	"slt/slt_core/fileassoc"
	"slt/slt_core/metadata"
	"slt/slt_core/shortcuts"
	enginesapi "slt/slt_engines/engines_api"
	enginesmanager "slt/slt_engines/engines_manager"
	"slt/slt_libs/apack"
	"slt/slt_libs/assets"
	"slt/slt_libs/util"
)

// Args type
type Args map[string]any

// CoreAPI interface definition
type CoreAPI interface {
	// list packages
	// the args values:
	// 	"ids" - []string: 'id/version' (version is optional) the list of ids for pkgs to be listed; print the detailed content for the provided ids
	//	"packageIds" - bool; true by default: lists all the user availble pkgs, ids only
	//	"fileName" - string, path to a file (shall be absolute path): display all the packages with dependencies in hierarchical way from the given recipe / lock file
	//	"deps" - bool, false by default: works together with "ids" if both 'ids' and 'deps' are set - display all the packages with dependencies in hierarchical way for the given ids
	//	"listVersions" - bool, false by default: works with single id ('ids' slice shall have one id only) - list the versions available for the given id
	//	"filterVersion" - string: works with single id ('ids' slice shall have one id only) - list the content of package for the given id  for the given version
	//	"json" - bool, false by default - if true: the response will be in JSON format
	List(args Args) (string, error)

	// InstallationList returns the catalogued SLT installations with the active
	// entry first and remembered missing-on-disk entries preserved.
	InstallationList() (metadata.InstallationList, error)

	// InstallationInitializeLocationConfirmation initializes a missing
	// location_confirmed value from the pre-existing Simplicity Installer tools
	// registration. Explicit values are left unchanged.
	InstallationInitializeLocationConfirmation() error

	// InstallationSet selects an existing installation or creates and selects a
	// new one. stopRunning authorizes stopping processes in the active
	// installation being left; when it is false, a running-process conflict is
	// returned without changing the catalog. Full success, including a healthy
	// active-path no-op, confirms the installation location.
	InstallationSet(path string, stopRunning bool) (metadata.InstallationList, error)

	// InstallationCreate creates and activates an installation at the absolute
	// path as entered. Registered destinations are rejected; use
	// InstallationSet to activate them. Full success confirms the installation
	// location.
	InstallationCreate(path string, stopRunning bool) (metadata.InstallationList, error)

	// InstallationConfirmLocation records that the UI accepted the current
	// active installation. It sets location_confirmed only when path resolves
	// to that active installation and the directory is present. It does not
	// create, switch, or delete an installation.
	InstallationConfirmLocation(path string) (metadata.InstallationList, error)

	// InstallationDelete removes one exact catalogued installation. stopRunning
	// authorizes stopping processes in that target; when it is false, a
	// running-process conflict is returned without changing the catalog.
	InstallationDelete(path string, stopRunning bool) (metadata.InstallationList, error)

	// install packages
	// the args values:
	// "refs" - []string - the list of references 'id/version' (version is optional) for the packages to be installed
	// "fileName" - string:  path to a recipe file, "refs" are if fileName is specified
	// "noLock" - bool, false by default: if true - no lock file will be generated
	// "json" - bool, false be default: if true - the output will be in JSON format
	// this may return both a response and an error
	Install(args Args) (string, error)

	// lock create
	// the args values:
	// "fileName" - string: path to an input recipe file
	// "output" - string: path to an output lock file
	// "json" - bool, false by default: if true - the output will be in JSON format
	LockCreate(args Args) (string, error)

	// lock update
	// the args values:
	// "fileName" - string: path to an input recipe file
	// "lockfile" - string: path to the target lock file; if omitted, defaults to the sibling lock path
	// "dryRun" - bool, false by default: if true - preview diff only, do not write the lock file
	// "json" - bool, false by default: if true - the output will be in JSON format
	LockUpdate(args Args) (string, error)

	// pkg lint
	// the args values:
	// "fileName" - string: path to an input recipe file
	// "force" - bool, false by default: if true - findings are warnings (exit 0); otherwise errors (non-zero)
	// "json" - bool, false by default: if true - the output will be in JSON format
	PkgLint(args Args) (string, error)

	// PkgAdd adds one dependency to a recipe, lints, then lock-backup + install (same
	// post-lint path as UpdateRecipe). Without --force: recipe .bak around the edit;
	// lint failure restores the recipe. With --force: no recipe backup; lint warnings.
	// the args values:
	// "fileName" - string: path to a recipe file (any extension except .lock)
	// "ref" - string: package id or id/version_range (version defaults to "~")
	// "force" - bool, false by default: forwarded to PkgLint; skips recipe .bak
	// "json" - bool, false by default: if true - the output will be in JSON format
	// "escape" - bool, false by default: write escape=true on the new dependency
	// "engine" - string: optional installer ("archive" or "conan"); omitted → unset
	// "checkUpdates" - bool: forwarded to engine options (same policy as UpdateRecipe)
	PkgAdd(args Args) (string, error)

	// PkgRemove removes matching dependencies from a recipe, lints, then lock-backup
	// + install (same post-lint path as UpdateRecipe / PkgAdd). Without --force:
	// recipe .bak around the edit; lint failure restores the recipe. With --force:
	// no recipe backup; lint warnings. Does not uninstall packages from the machine.
	// the args values:
	// "fileName" - string: path to a recipe file (any extension except .lock)
	// "ref" - string: package id or id/version (omitted version removes all versions of id)
	// "force" - bool, false by default: forwarded to PkgLint; skips recipe .bak
	// "json" - bool, false by default: if true - the output will be in JSON format
	// "checkUpdates" - bool: forwarded to engine options (same policy as UpdateRecipe)
	PkgRemove(args Args) (string, error)

	// PkgUpgrade moves a recipe onto a target release stream (specified or latest from
	// manifest), rewrites stream-aware dependency versions to ~, then lock-backup +
	// install (same post-edit path as UpdateRecipe). No recipe .bak in v1.
	// the args values:
	// "fileName" - string: path to a recipe file (any extension except .lock)
	// "releaseStream" - string: optional target stream (--release-stream); omitted → latest
	// "force" - bool, false by default: forwarded to PkgLint / update install path
	// "json" - bool, false by default: if true - the output will be in JSON format
	// "checkUpdates" - bool: forwarded to engine options (same policy as UpdateRecipe)
	PkgUpgrade(args Args) (string, error)

	// lock validate
	// path - string: path passed from slt lock test; may point to a file or folder
	LockValidate(path string) error

	// uninstall packages
	// "refs" - []string - list of references 'id/version' (version is optional) to uninstall. Version is optional
	//    but if any reference is in any way ambigious, the command will fail.
	// "noLock" - bool, false by default (not implemented yet)
	// "json" - bool, false by default: if true, the output will be in JSON format
	//    (not implemented yet)
	Uninstall(args Args) (string, error)

	// SearchManifestPackages search for packages by id in the manifest;
	// if version is empty - serach for latest,
	// if version is "*" - returns all pkgs
	// otherwise - return pkgs which versions are greater or equal than provided version
	SearchManifestPackages(id string, version string) ([]metadata.Package, error)

	// SearchManifestPackages search for packages by id on remotes; uses manifest only to determine the engine type (if not set)
	// if engine is set - search for the define package type otherwise goes to manifest first to deteming package type
	// if version is empty - serach for latest,
	// if version is "*" - returns all pkgs
	// otherwise - return pkgs which versions are greater or equal than provided version
	SearchPackagesOnRemotes(id string, version string, engine string) ([]metadata.Package, error)

	// ReadRecipeContent reads recipe content (TOML) into metadata.RecipeFile
	ReadRecipeContent(data []byte) (*metadata.Recipe, error)

	// ReadRecipeFile reads recipe file (TOML) into metadata.RecipeFile
	ReadRecipeFile(fileName string) (*metadata.Recipe, error)

	// SaveRecipeFile saves recipe to fileName
	SaveRecipeFile(fileName string, recipe *metadata.Recipe) error

	// Locate packages
	// 'all' - indicates every package should be found, not merely the latest versions
	// searches tools.json first; local.json second
	Locate(args Args) (string, error)

	// SetProgressInfo function
	SetProgressInfo(pi *metadata.ProgressInfo) error

	//SyncTools
	SyncTools(addedPkgs []metadata.LocalPackage, removedPkgs []metadata.LocalPackage) (metadata.ToolsPackagesMap, error)

	// SyncSDKs writes the shared sdks.json registry used by external Simplicity SDK discovery.
	SyncSDKs(localPkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error)

	// GetSDKs returns the consolidated Simplicity SDK registry without writing sdks.json.
	GetSDKs(localPkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error)

	//Launch applcation
	// the args values:
	//launchId - id for launchUI apack funcion
	//ref - package id; can be id/version
	//args[] - list of app args
	//if no version is specified - SLT will launch the latest one
	//list - bool; if true, lists launch items from installed packages (launchId not required); respects json output flag
	//listMin - bool; if true with list, unique launch ids in list order only (comma-separated, or JSON array when json is true)
	Launch(args Args) (string, error)

	// update packages
	// the args values:
	// "ids" - []string, the list of ids for the packages to be updated
	// "list" - bool, if set will display list of packages available for update
	// "all" - bool, if set all available pkgs will be updated
	// "path" - string, path to folder for a single package to be updated
	// "noCleanup" - bool, if set the present version will not be removed
	// "json" - bool, false be default: if true - the output will be in JSON format
	Update(args Args) ([]metadata.UpdatePkg, error)

	// UpdateRecipe requires recipe version >= 1; rejects present-but-empty release-stream
	// before lint; then lints the recipe, backs up the sibling lock to <.lock>.bak (if
	// present), and installs from the recipe (use case #4). On install success, removes
	// the .bak; on failure or cancel, restores the lock from .bak. Non-empty
	// release-stream is passed to Conan dependencies + install via engine option relstream.
	// the args values:
	// "fileName" - string: path to a recipe file (any extension except .lock)
	// "json" - bool, false by default: if true - the output will be in JSON format
	// "checkUpdates" - bool: forwarded to engine options (CLI defaults true, matching install)
	// "force" - bool, false by default: forwarded to PkgLint (findings as warnings + exit 0)
	UpdateRecipe(args Args) (string, error)

	// UpdateRecipeDryRun previews what UpdateRecipe
	// without backing up/restoring the lock or installing packages (use case #5). Same early gates
	// and lint/`force` as UpdateRecipe; non-empty release-stream is set on resolve options.
	// the args values:
	// "fileName" - string: path to a recipe file (any extension except .lock)
	// "json" - bool, false by default: if true - the output will be in JSON format
	// "dryRun" - bool: expected true for this entrypoint
	// "checkUpdates" - bool: forwarded to engine options (same policy as install / UpdateRecipe)
	// "force" - bool, false by default: forwarded to PkgLint (findings as warnings + exit 0)
	UpdateRecipeDryRun(args Args) (string, error)

	// WithCoreLock executes callback while holding the global SLT action lock.
	// Use this only for CLI-owned flows that must share the same exclusion as
	// core mutating operations but cannot be moved behind a dedicated core API.
	WithCoreLock(action func() error) error

	//Cancel - cancelling current command; works for install, uninstall and update
	Cancel() error

	//used from slt_cli only: core needs to know where it is running from daemon (UI) or from pure CLI console
	//this is needed to correctly process Cancel cmd
	SetUserConsole(userConsole bool)

	// Download packages metadata
	// the specific command to be used by V6 to install demos
	// the args values:
	// "ArgMetadataPath" - string, metadata path
	// "fileName" - string:  path to a recipe file, "refs" are if fileName is specified
	// "noLock" - bool, false by default: if true - no lock file will be generated
	// "json" - bool, false be default: if true - the output will be in JSON format
	// this may return both a response and an error
	DownloadMetadata(args Args) (string, error)

	// Set SLT Version
	// sets the SLT executable version
	SetSltVersion(string)

	// running processes
	// the args values:
	// "refs" - []string - the list of references 'id/version' (version is optional) for packagees to be checked if running
	// "json" - bool, false be default: if true - the output will be in JSON format
	// this may return both a response and an error
	Running(args Args) ([]metadata.RunningPackage, error)

	// StopRunning stops all SLT processes for the given packages (terminate then kill with retries).
	// the args values:
	// "refs" - []string - the list of references 'id/version' (version is optional) for packages whose processes should be stopped
	// "ids" - []string - alternative to refs for package identification
	StopRunning(args Args) error

	//Locate apacks, CLI contributions; using locate cmd for search for pkgs
	//return values:
	// []metadata.ApackStruct - found apacks
	// string - name of slconf file used for the search, if any
	// error - if any
	LocateApacks(apackRegistry *metadata.ApackRegistry, args Args) ([]metadata.ApackStruct, string, error)

	// RunPostInstall runs the postinstall function from apack.json for a specific package
	// the args values:
	// "ref" - string: package reference 'id/version' (version is optional) for the package to run postinstall
	// "json" - bool, false by default: if true - the output will be in JSON format
	// returns the execution result message and error
	RunPostInstall(args Args) (string, error)

	// RunPreUninstall runs the preuninstall function from apack.json for a specific package
	// the args values:
	// "ref" - string: package reference 'id/version' (version is optional) for the package to run preuninstall
	// "json" - bool, false by default: if true - the output will be in JSON format
	// returns the execution result message and error
	RunPreUninstall(args Args) (string, error)

	// ExportLogs exports the SLT logs to a designated directory and archives them
	ExportLogs(dir string, overwrite bool) (string, error)

	// ChangeLog returns the changelog in JSON form or a summary plus generated file path.
	ChangeLog(isJSON bool) string

	// EditableAdd adds a local package without installing it from server/remote.
	// Args:
	// @param id - string - the package ID (format is 'id/version@silabs') for the package to be added
	// @param path - string - path to root directory of package
	// @param engine - string - optional installer-engine override
	// @param type - string - optional package-type override
	// @return on success, JSON with package details and nil for error; on failure, empty JSON object
	// and error with cause for failure
	EditableAdd(args Args) (string, error)

	// EditableRemove removes a local package registration without deleting its contents.
	// Args:
	// @param id - string - the package ID (format is 'id/version@silabs') for the package to be removed
	// @return on success, JSON with package details of removed package and nil for error; on failure,
	// empty JSON object and error with cause for failure
	EditableRemove(args Args) (string, error)

	// ClearAllEngineAuth invokes EngineAPI.ClearAuth on every installed
	// engine so cached engine credentials (e.g. Conan's credentials.json)
	// are dropped. Used by the auth-logout flow and at the end of an
	// ephemeral session. Best-effort: per-engine failures are logged and
	// the first one is returned, but iteration continues.
	ClearAllEngineAuth() error
}

// Core CoreAPI interface implementation
type Core struct {
	assets           assets.AssetsAPI
	system           util.SystemAPI
	engineManager    enginesapi.EngineManagerAPI
	util             util.UtilAPI
	apack            apack.ApackAPI
	shortcutsManager shortcuts.ShortcutsManagerAPI
	// fileAssocManager may be nil; use the fileAssoc* helpers to call it.
	fileAssocManager fileassoc.FileAssocManagerAPI

	//Core states
	manifest              []metadata.Package
	syncedManifestSources []syncedSource
	progressInfo          *metadata.ProgressInfo
	isCancelled           atomic.Bool
	cancelMutex           sync.Mutex
	userConsole           bool
	fileLock              *flock.Flock
	lockFileName          string
	sltVersion            string
	apackRegistry         metadata.ApackRegistry

	//Core internal functions - for the unit testing
	doInstallFn   func(params *installParams) (string, error)
	doUninstallFn func(params uninstallParams) (string, error)
	lockCoreFn    func() (unlock func(), err error)
	// splitIntoDependentRefsFn mirrors splitIntoDependentRefs
	splitIntoDependentRefsFn func(params *installParams) (metadata.EnginesDepsMap, error)
	// syncToolsFn mirrors SyncTools
	syncToolsFn func(addedPkgs []metadata.LocalPackage, removedPkgs []metadata.LocalPackage) (metadata.ToolsPackagesMap, error)
	// syncSDKsFn mirrors syncSDKsUnlocked
	syncSDKsFn func(localPkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error)
	// readManifestFn mirrors readManifest
	readManifestFn func(refs []string, filterVersion string) ([]metadata.Package, error)
	// manifestReleaseStreamScanFn mirrors collectManifestReleaseStreamData (unit tests)
	manifestReleaseStreamScanFn func() (manifestReleaseStreamData, error)
	// recipeLockValidationFn mirrors recipeLockValidation
	recipeLockValidationFn func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe,
		resolvedRecipeDepsProvider recipeLockResolvedDepsProvider) error
}

// NewCoreAPI creates core
func NewCoreAPI() CoreAPI {
	ret := Core{
		assets:        assets.NewAssetsAPI(),
		system:        util.NewSystemAPI(),
		engineManager: enginesmanager.NewEngineManagerAPI(),
		util:          util.NewUtilAPI(),
		apack:         apack.NewApackAPI(),
		progressInfo:  &metadata.ProgressInfo{},
	}
	ret.doInstallFn = ret.doInstall
	ret.doUninstallFn = ret.uninstallRefs
	ret.lockCoreFn = ret.lockCore
	ret.isCancelled = atomic.Bool{}
	ret.cancelMutex = sync.Mutex{}
	ret.splitIntoDependentRefsFn = ret.splitIntoDependentRefs
	ret.shortcutsManager = shortcuts.NewShortcutsManagerAPI(ret.system, ret.util)
	ret.fileAssocManager = fileassoc.NewFileAssocManagerAPI(ret.apack, ret.util)
	ret.syncSDKsFn = ret.syncSDKsUnlocked
	ret.recipeLockValidationFn = recipeLockValidation
	return &ret
}
