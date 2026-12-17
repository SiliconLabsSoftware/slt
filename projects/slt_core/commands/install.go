/*******************************************************************************
 * @file
 * @brief Partitioning of install requests and orchestration of recipe installation.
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
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/fatih/color"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/engine_data"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
)

var engineDataWriteDepsFileFunc = engine_data.WriteConanDepsToFile

// Install API implementation
func (context *Core) Install(args Args) (string, error) {
	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()
	return context.installUnlocked(args)
}

// installUnlocked performs an install while the caller holds the global Core
// lock. It is used by DownloadMetadata when it needs to install a metadata
// package as part of the already-locked download operation.
func (context *Core) installUnlocked(args Args) (string, error) {

	logger.Log("install command: %v", args)

	refs, err := extractOption(args, metadata.ArgRefs, []string{})
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgRefs], refs, metadata.ArgRefs)
	}

	var fileName string
	if _, ok := args[metadata.ArgFileName]; ok {
		fileName = args[metadata.ArgFileName].(string)

		if len(fileName) > 0 && !filepath.IsAbs(fileName) {
			absFileName, absErr := filepath.Abs(fileName)
			if absErr != nil {
				return "", absErr
			}
			fileName = absFileName
		}
	}

	noLock, err := extractOption(args, metadata.ArgNoLock, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgNoLock], noLock, metadata.ArgNoLock)
	}

	force, err := extractOption(args, metadata.ArgForce, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgForce], force, metadata.ArgForce)
	}

	isJson, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgJsonOutput], isJson, metadata.ArgJsonOutput)
	}

	isUncOutput, err := extractOption(args, "uncOutput", false)
	if err != nil {
		return "", wrongTypeWarning(args["uncOutput"], isUncOutput, "uncOutput")
	}

	engine, err := extractOption(args, "engine", "")
	if err != nil {
		return "", wrongTypeWarning(args["engine"], engine, "engine")
	}

	// MCUDT-36750 pass through arguments specific to engine
	engineOptions, err := createEngineOptions(args)
	if err != nil {
		return "", err
	}

	var settings map[string]string
	if _, ok := args[metadata.ArgSettings]; ok {
		settings = args[metadata.ArgSettings].(map[string]string)
		if len(settings) > 0 {
			prevSettings := context.util.GetSettings()
			defer func() {
				context.util.UpdateSettings(prevSettings)
			}()
			if err := context.util.UpdateSettings(settings); err != nil {
				return "", err
			}
		}
	}

	if fileName != "" {
		return context.installRecipe(fileName, noLock, isJson, &engineOptions)
	}
	if len(refs) > 1 {
		engine = ""
	}

	return context.installIds(refs, isJson, engine, force, isUncOutput, &engineOptions)
}

func (context *Core) installIds(refs []string, isJSON bool, engine string, force bool, isUncOutput bool, engineOptions *enginesapi.EngineOptions) (string, error) {
	manifest, err := context.readManifest(nil, "")
	if err != nil {
		return "", fmt.Errorf("could not read manifest: %v", err)
	}

	pkgsByEngine, badPackages, err := context.partitionRefsToEngineRecipes(manifest, refs, engine)
	if err != nil {
		return "", fmt.Errorf("could not partition packages by engine: %v", err)
	}

	var sb strings.Builder
	var enginesInfo []enginesapi.EngineInfo
	if len(badPackages) > 0 {
		enginesInfo, err = context.checkAndInstallEngines(&badPackages, manifest)
		if len(badPackages) > 0 {
			sb.WriteString("The following package(s) cannot be installed by the user:\n")
			for _, bad := range badPackages {
				sb.WriteString(fmt.Sprintln(bad.Id))
			}
		}
	}

	ret := ""
	if len(enginesInfo) > 0 {
		ret = context.generateEnginesInfo(enginesInfo, isJSON)
	}

	if sb.Len() > 0 {
		if err != nil {
			sb.WriteString(err.Error())
		}
		sb.WriteString("Abort.")
		return ret, errors.New(sb.String())
	} else if len(enginesInfo) > 0 {
		return ret, nil
	}
	return context.doInstall(&installParams{
		pkgsByEngine:                  pkgsByEngine,
		manifest:                      manifest,
		remoteFilesByEngine:           context.remoteFilesByEngine(pkgsByEngine),
		restrictedRemoteFilesByEngine: context.restrictedRemoteFilesByEngine(pkgsByEngine),
		userRecipe:                    nil,
		noLock:                        true,
		fileNameRecipe:                "",
		isJSON:                        isJSON,
		force:                         force,
		isUncOutput:                   isUncOutput,
		engineOptions:                 engineOptions,
		resolveRestrictedURL:          makeRestrictedURLResolver(),
	})
}

// For a given slice of package references (according to spec defined by metadata.RecipePackage), converts
// them into proper recipe structures and organises them based on the engine that would handle them. If an engine
// cannot handle them, it will be part of the second return value, the slice of recipe packages directly (in other words,
// it won't be mapped to an engine).
// If an error occurs whilst performing the necessary engine manifest lookups, it will be returned. The returned map and slice should be
// ignored as being incomplete in the event of an error (this function does not spend additional time making zero values for them)
func (context *Core) partitionRefsToEngineRecipes(manifest []metadata.Package, refs []string, engine string) (pkgsByEngineMap, []metadata.RecipePackage, error) {
	var pkgsByEngine = make(pkgsByEngineMap)
	badPackages := []metadata.RecipePackage{}

	for _, ref := range refs {
		curEngine := strings.Clone(engine)
		r, err := metadata.MakeReсipeFromRef(ref)
		if err != nil {
			return make(pkgsByEngineMap), []metadata.RecipePackage{}, fmt.Errorf("ref %s is not translateable to package recipe:\n%v ", ref, err)
		}
		// Single closest-match manifest lookup, reused for both the engine (when not
		// already known) and the PackageType/CompatibleVersion hint. SearchClosest means
		// the manifest only determines which engine owns this id; it is not the source of
		// truth for which versions are installable. Conan forwards the original request to
		// conan_engine, which resolves the real version itself. Archive still fails
		// downstream when the manifest truly lacks the requested version.
		// Using the SAME lookup (and the SAME closest match) for PackageType keeps the
		// "system package" guard below in sync with whichever manifest entry decided the
		// engine -- a separate exact-match-only lookup here could miss PackageType for the
		// very packages SearchClosest was meant to let through, silently bypassing the guard.
		manifestPkg, manifestErr := metadata.SearchManifestPackage(manifest, r.Id, r.ManifestSearchVersion(), r.ManifestSearchAllowPrerelease(), metadata.SearchClosest())
		if curEngine == "" {
			if manifestErr != nil {
				return pkgsByEngine, badPackages, manifestErr
			}
			curEngine = manifestPkg.InstallerType
			if curEngine == "" {
				return pkgsByEngine, badPackages, fmt.Errorf("Installer type is not found for package %s/%s", r.Id, r.Version)
			}
		}
		r.InstallerType = curEngine
		if r.PackageType == "" && manifestErr == nil {
			r.PackageType = manifestPkg.PackageType
			r.CompatibleVersion = manifestPkg.CompatibleVersion
		}
		if r.PackageType == metadata.PackageTypeSystem {
			badPackages = append(badPackages, *r)
		} else {
			addIdToMap(pkgsByEngine, r)
		}
	}

	return pkgsByEngine, badPackages, nil
}

func getLockFileName(path string) string {
	return filepath.Base(util.DeriveLockFilePath(path))
}

type preparedInstallRecipe struct {
	fileName string
	manifest []metadata.Package
	// streamAwareManifest is the full generic manifest used for release-stream
	// awareness. Set on sibling lock-install where Manifest is the archive-only
	// lock-manifest; empty means use Manifest.
	streamAwareManifest []metadata.Package
	pkgsByEngine        pkgsByEngineMap
	userRecipe          *metadata.Recipe
	skipDependencies    bool
}

// recipeInstallParams carries inputs for executePreparedRecipeInstall.
type recipeInstallParams struct {
	installSource             *preparedInstallRecipe
	userRecipe                *metadata.Recipe
	fileNameRecipe            string
	noLock                    bool
	isJSON                    bool
	engineOptions             *enginesapi.EngineOptions
	skipDependencies          bool
	enginesDepsMap            metadata.EnginesDepsMap
	applyLockSchemaWriteRule  bool
	preserveLockSchemaVersion bool
	previousLockSchemaVersion int
	// skipLockFileWrite: when true, do not create/overwrite the sibling .lock
	// (version >= 2 sibling-lock install). .slconf generation is unchanged.
	skipLockFileWrite bool
}

func (context *Core) prepareInstallRecipe(fileName string, manifest []metadata.Package) (*preparedInstallRecipe, error) {
	pkgsByEngine, userRecipe, err := context.readRecipeToMap(fileName, manifest, true)
	if err != nil {
		return nil, err
	}

	skipDependencies := false
	depsCheck, ok := userRecipe.GetSetting(metadata.DependencyCheckSetting)
	if ok {
		skipDependencies = depsCheck == "false"
	}

	var sb strings.Builder
	for _, pkgs := range pkgsByEngine {
		for _, pkg := range pkgs {
			if pkg.PackageType == metadata.PackageTypeSystem {
				if sb.Len() == 0 {
					sb.WriteString("The following package(s) cannot be installed by the user:\n")
				}
				sb.WriteString(fmt.Sprintln(pkg.Id))
			}
		}
	}
	if sb.Len() > 0 {
		sb.WriteString("Abort.")
		return nil, errors.New(sb.String())
	}

	for engine := range pkgsByEngine {
		_, err := context.engineManager.GetEngines(engine, manifest)
		if err != nil {
			return nil, fmt.Errorf("installRecipe: get engines error: %w", err)
		}
	}

	return &preparedInstallRecipe{
		fileName:         fileName,
		manifest:         manifest,
		pkgsByEngine:     pkgsByEngine,
		userRecipe:       userRecipe,
		skipDependencies: skipDependencies,
	}, nil
}

func (context *Core) executePreparedRecipeInstall(params recipeInstallParams) (string, error) {
	doInstallFn := context.doInstallFn
	if doInstallFn == nil {
		doInstallFn = context.doInstall
	}

	return doInstallFn(&installParams{
		pkgsByEngine:                  params.installSource.pkgsByEngine,
		enginesDepsMap:                params.enginesDepsMap,
		skipDependencies:              params.skipDependencies,
		manifest:                      params.installSource.manifest,
		streamAwareManifest:           params.installSource.streamAwareManifest,
		remoteFilesByEngine:           context.remoteFilesByEngine(params.installSource.pkgsByEngine),
		restrictedRemoteFilesByEngine: context.restrictedRemoteFilesByEngine(params.installSource.pkgsByEngine),
		userRecipe:                    params.userRecipe,
		noLock:                        params.noLock,
		fileNameRecipe:                params.fileNameRecipe,
		isJSON:                        params.isJSON,
		force:                         false,
		isUncOutput:                   false,
		engineOptions:                 params.engineOptions,
		resolveRestrictedURL:          makeRestrictedURLResolver(),
		applyLockSchemaWriteRule:      params.applyLockSchemaWriteRule,
		preserveLockSchemaVersion:     params.preserveLockSchemaVersion,
		previousLockSchemaVersion:     params.previousLockSchemaVersion,
		skipLockFileWrite:             params.skipLockFileWrite,
	})
}

// enginesDepsMapFromLockRecipe converts validated lock-recipe packages into an exact
// EnginesDepsMap for sibling-lock install (use case #14.3 / lock-install-flow).
// Source of truth is the lock packages only; no dependency re-resolution and no locals enrichment.
func enginesDepsMapFromLockRecipe(lockRecipe *metadata.Recipe) metadata.EnginesDepsMap {
	result := metadata.EnginesDepsMap{}
	if lockRecipe == nil {
		return result
	}

	for _, pkg := range lockRecipe.Packages {
		engine := pkg.InstallerType
		if engine == "" {
			continue
		}
		dep := metadata.Dependency{
			Id:            pkg.Id,
			Version:       pkg.Version,
			InstallerType: engine,
			Reference:     pkg.Reference,
			Force:         pkg.Force,
			PackageType:   pkg.PackageType,
		}
		deps := result[engine]
		if slices.IndexFunc(deps, func(p metadata.Dependency) bool { return p.Equal(dep) }) == -1 {
			deps = append(deps, dep)
		}
		result[engine] = deps
	}
	return result
}

// installRecipeWithSiblingLock is unused. Kept for reference / possible future use.
// Sibling-lock install now uses installRecipeWithSiblingLockV2.
func (context *Core) installRecipeWithSiblingLock(manifest []metadata.Package, recipeFile string, lockFile string,
	noLock bool, isJSON bool, engineOptions *enginesapi.EngineOptions) (string, error) {
	recipeInputs, err := context.prepareInstallRecipe(recipeFile, manifest)
	if err != nil {
		return "", err
	}
	lockInputs, err := context.prepareInstallRecipe(lockFile, recipeInputs.manifest)
	if err != nil {
		return "", err
	}
	if err := context.setRemotesInEngineOptions(engineOptions, recipeInputs.userRecipe); err != nil {
		return "", fmt.Errorf("installRecipeWithSiblingLock: prepareRemotes error: %w", err)
	}

	validateFn := context.recipeLockValidationFn
	if validateFn == nil {
		validateFn = recipeLockValidation
	}
	if err := validateFn(recipeInputs.userRecipe, lockInputs.userRecipe,
		context.recipeLockValidationDepsProvider(recipeInputs, lockInputs.userRecipe, engineOptions)); err != nil {
		return "", err
	}

	context.emitUsingLockFile(lockFile)

	if err := context.setRemotesInEngineOptions(engineOptions, lockInputs.userRecipe); err != nil {
		return "", fmt.Errorf("installRecipeWithSiblingLock: prepareRemotes error: %w", err)
	}

	enginesDepsMap := enginesDepsMapFromLockRecipe(lockInputs.userRecipe)
	previousLockSchemaVersion := 0
	if lockInputs.userRecipe != nil {
		previousLockSchemaVersion = lockInputs.userRecipe.Version
	}
	// after success, full-overwrite the sibling lock and apply the
	// shared schema version write rule using the previous lock schema version.
	return context.executePreparedRecipeInstall(recipeInstallParams{
		installSource:             lockInputs,
		userRecipe:                lockInputs.userRecipe,
		fileNameRecipe:            lockFile,
		noLock:                    noLock,
		isJSON:                    isJSON,
		engineOptions:             engineOptions,
		skipDependencies:          true,
		enginesDepsMap:            enginesDepsMap,
		applyLockSchemaWriteRule:  true,
		previousLockSchemaVersion: previousLockSchemaVersion,
	})
}

// installRecipeWithSiblingLockV2 installs from a recipe when a sibling lock is present:
// recipe packages are roots; lock archive pkgs become the lock-manifest; lock Conan refs
// are passed via engine option "deps". No recipe↔lock validation.
// Conan remotes come from the lock (resolve + install share engineOptions); Archive uses
// package URLs in the lock-manifest, not engine remotes.
// When the recipe has a non-empty release-stream, set relstream so stream-aware roots get
// the same per-pkg channel overwrite as no-lock install (versions still come from lock pins).
func (context *Core) installRecipeWithSiblingLockV2(manifest []metadata.Package, recipeFile string, lockFile string,
	noLock bool, isJSON bool, engineOptions *enginesapi.EngineOptions) (string, error) {
	recipeInputs, err := context.prepareInstallRecipe(recipeFile, manifest)
	if err != nil {
		return "", err
	}
	lockInputs, err := context.prepareInstallRecipe(lockFile, manifest)
	if err != nil {
		return "", err
	}
	if err := verifyLock(lockInputs.userRecipe); err != nil {
		return "", err
	}
	lockManifest, err := buildLockManifest(lockInputs.userRecipe, manifest)
	if err != nil {
		return "", err
	}

	if engineOptions == nil {
		engineOptions = &enginesapi.EngineOptions{}
	}
	// Lock pins versions/revisions; release-stream still applies for channel on stream-aware roots.
	setReleaseStreamInEngineOptions(engineOptions, recipeInputs.userRecipe)
	context.emitReleaseStreamInstallInfo(true, recipeInputs.userRecipe)
	if err := context.setRemotesInEngineOptions(engineOptions, lockInputs.userRecipe); err != nil {
		return "", fmt.Errorf("installRecipeWithSiblingLockV2: prepareRemotes error: %w", err)
	}
	if engineOptions.Options == nil {
		engineOptions.Options = make(map[string]any)
	}

	if depsByEngine := collectLockRefsByEngine(lockInputs.userRecipe); len(depsByEngine) > 0 {
		// Per-engine refs (same shape as remotes). Apack joins the current engine's
		// slice with ';' for --deps — not the '|' delimiter used for remotes.
		// Write deps to temporary file
		var (
			tempDepsJsonFilePath string
			err                  error
		)
		if tempDepsJsonFilePath, err = engineDataWriteDepsFileFunc(depsByEngine[metadata.ConanEngine]); err != nil {
			return "", fmt.Errorf("installRecipeWithSiblingLockV2: write deps error: %w", err)
		}
		defer os.Remove(tempDepsJsonFilePath)

		engineOptions.Options["deps"] = tempDepsJsonFilePath
	}
	engineOptions.Options[enginesapi.EngineOptionsManifestOnly] = true

	context.emitUsingLockFile(lockFile)

	previousLockSchemaVersion := 0
	if lockInputs.userRecipe != nil {
		previousLockSchemaVersion = lockInputs.userRecipe.Version
	}
	installSource := &preparedInstallRecipe{
		fileName:            recipeInputs.fileName,
		manifest:            lockManifest,
		streamAwareManifest: manifest,
		pkgsByEngine:        recipeInputs.pkgsByEngine,
		userRecipe:          recipeInputs.userRecipe,
		skipDependencies:    recipeInputs.skipDependencies,
	}
	// Sibling-lock install: use lock for resolve/install but never modify it.
	result, err := context.executePreparedRecipeInstall(recipeInstallParams{
		installSource:             installSource,
		userRecipe:                recipeInputs.userRecipe,
		fileNameRecipe:            recipeFile,
		noLock:                    noLock,
		isJSON:                    isJSON,
		engineOptions:             engineOptions,
		skipDependencies:          recipeInputs.skipDependencies,
		enginesDepsMap:            nil,
		applyLockSchemaWriteRule:  false,
		previousLockSchemaVersion: previousLockSchemaVersion,
		skipLockFileWrite:         true,
	})
	var failure *lockedResolutionFailure
	if errors.As(err, &failure) && failure.lockMismatch(recipeInputs.pkgsByEngine[failure.engine], lockManifest, manifest) {
		return "", lockOutOfSyncError(recipeFile, lockFile)
	}
	return result, err
}

func (context *Core) installRecipe(fileName string, noLock bool, isJSON bool, engineOptions *enginesapi.EngineOptions) (string, error) {
	resolveManifestFn := context.readManifestFn
	if resolveManifestFn == nil {
		resolveManifestFn = context.readManifest
	}
	manifest, err := resolveManifestFn(nil, "")
	if err != nil {
		return "", err
	}

	// explicit `slt install -f *.lock` is blocked when lock schema version >= 2.
	// Sibling-lock install via a recipe path (.slt) is handled by installRecipeWithSiblingLockV2.
	if strings.EqualFold(filepath.Ext(fileName), ".lock") {
		if err := context.rejectDirectLockInstallIfVersionAtLeast2(fileName); err != nil {
			return "", err
		}
	}

	if strings.EqualFold(filepath.Ext(fileName), ".slt") {
		lockFile := context.util.DeriveLockFilePath(fileName)
		if lockFile != fileName && context.util.FileExists(lockFile) {
			lockRecipe, readErr := context.ReadRecipeFile(lockFile)
			if readErr != nil {
				return "", readErr
			}
			// version >= 2: sibling-lock install (read-only lock on disk).
			// version < 2 (missing/0/1): ignore lock for resolve; basic install may overwrite lock after success.
			if lockRecipe.Version >= lockSchemaVersionV2 {
				return context.installRecipeWithSiblingLockV2(manifest, fileName, lockFile, noLock, isJSON, engineOptions)
			}
		}
	}

	inputs, err := context.prepareInstallRecipe(fileName, manifest)
	if err != nil {
		return "", err
	}
	setReleaseStreamInEngineOptions(engineOptions, inputs.userRecipe)
	context.emitReleaseStreamInstallInfo(true, inputs.userRecipe)
	if err := context.setRemotesInEngineOptions(engineOptions, inputs.userRecipe); err != nil {
		return "", fmt.Errorf("installRecipe: prepareRemotes error: %w", err)
	}

	// Recipe installs apply the lock schema write rule. Explicit `.lock` installs
	// (allowed path, version < 2) preserve the original lock schema version.
	applyLockSchemaWriteRule := !strings.EqualFold(filepath.Ext(fileName), ".lock")
	return context.executePreparedRecipeInstall(recipeInstallParams{
		installSource:            inputs,
		userRecipe:               inputs.userRecipe,
		fileNameRecipe:           fileName,
		noLock:                   noLock,
		isJSON:                   isJSON,
		engineOptions:            engineOptions,
		skipDependencies:         inputs.skipDependencies,
		enginesDepsMap:           nil,
		applyLockSchemaWriteRule: applyLockSchemaWriteRule,
	})
}

const envSkipLockCheck = "SLT_SKIP_LOCK_CHECK"

// skipLockCheckEnabled reports whether use case #14.4 skip mode is active.
func skipLockCheckEnabled() bool {
	return os.Getenv(envSkipLockCheck) == "1"
}

// parseLockSchemaVersion converts a recipe/lock schema version string to int.
// Empty / missing is treated as schema 0.
func parseLockSchemaVersion(version string) (int, error) {
	if version == "" {
		return 0, nil
	}
	return strconv.Atoi(version)
}

// rejectDirectLockInstallIfVersionAtLeast2 enforces use case for explicit lock installs.
// Lock schema versions < 2 remain allowed on the historical direct-lock path.
// Unreadable / unparsable lock files, or invalid schema versions, fail.
func (context *Core) rejectDirectLockInstallIfVersionAtLeast2(lockFile string) error {
	lockRecipe, err := context.ReadRecipeFile(lockFile)
	if err != nil {
		return err
	}
	if err := validateRecipeEarlyGates(lockRecipe, RecipeGateDirectLockInstall); err != nil {
		return fmt.Errorf("direct install of lock file is not allowed: %s", lockFile)
	}
	return nil
}

// For a given mapping of engine to packages for a ref-accepting command and manifests,
// creates an engineRefMap type to tie each engine to a series of commands the engine must execute to
// complete the request.
// Critically, this method will check if cross boundary packages are part of the request, and create a dependency
// graph. In other words, this can return more packages than requested if it is determined those packages are
// dependent on any of the passed packages. Otherwise, the individual engines themselves are responsible for
// performing their tasks and computing dependency graphs within their own world.
// This does not report any progress, so it is up to callers to report what and/or why before calling this function.
// The returned map object is in an incomplate state and should be ignored if the returned error is non-nil
func (context *Core) splitIntoDependentRefs(params *installParams) (metadata.EnginesDepsMap, error) {
	engineDictionary := metadata.EnginesDepsMap{}
	var err error

	if !params.skipDependencies {
		checkCrossBoundary, _ := context.util.GetConfigVal("checkCrossBoundary")
		if checkCrossBoundary == "false" {
			logger.Log("Core splitIntoDependentRefs: skipping dependencies due to checkCrossBoundary setting")
			params.skipDependencies = true
		}
	}
	if !params.skipDependencies {
		context.progressInfo.ReportProgess("Building dependencies...")

		logger.Log("Core splitIntoDependentRefs: building dependencies")
		_, engineDictionary, err = context.buildDependencyGraph(params)
		if err != nil {
			return engineDictionary, err
		}
	} else {
		context.progressInfo.ReportProgess("Dependencies check skipped")
		logger.Log("Core splitIntoDependentRefs: skipping dependencies")
		for engine, recipePkgs := range params.pkgsByEngine {
			deps, ok := engineDictionary[engine]
			if !ok {
				deps = make([]metadata.Dependency, 0)
			}
			for _, recipePkg := range recipePkgs {
				dep := metadata.Dependency{
					Id:            recipePkg.Id,
					Version:       recipePkg.Version,
					InstallerType: engine,
					Reference:     recipePkg.Reference,
				}
				idx := slices.IndexFunc(deps, func(p metadata.Dependency) bool { return p.Equal(dep) })
				if idx == -1 {
					deps = append(deps, dep)
				}
				engineDictionary[engine] = deps
			}
		}
	}

	// Note that force here *is not* the same as 'force' from the CLI and conan will
	// treat it differently from archive (and pretty much every other installer).
	// Conan will override a dependency whereas archive will reinstall.
	if params.userRecipe != nil {
		if err := applyForce(params.userRecipe, engineDictionary); err != nil {
			return engineDictionary, err
		}
	}

	return engineDictionary, nil
}

type installParams struct {
	pkgsByEngine   pkgsByEngineMap
	enginesDepsMap metadata.EnginesDepsMap
	manifest       []metadata.Package
	// streamAwareManifest: when set (sibling lock-install), used for release-stream
	// awareness while Manifest stays the archive lock-manifest. Empty → use Manifest.
	streamAwareManifest           []metadata.Package
	pkgTypes                      []metadata.PkgTypes
	remoteFilesByEngine           map[string][]string
	restrictedRemoteFilesByEngine map[string][]string
	userRecipe                    *metadata.Recipe
	engineOptions                 *enginesapi.EngineOptions
	noLock                        bool
	fileNameRecipe                string
	isJSON                        bool
	force                         bool
	isUncOutput                   bool
	skipDependencies              bool
	slconfDir                     string
	localPkgs                     []metadata.LocalPackage
	resolveRestrictedURL          enginesapi.RestrictedURLResolver
	// applyLockSchemaWriteRule selects the install lock schema version policy:
	// - true: set Version via resolveLockSchemaVersionForInstall(previousLockSchemaVersion)
	//   (recipe install without sibling lock / version < 2 sibling)
	// - false + preserveLockSchemaVersion: keep previous sibling lock schema version as-is
	// - false otherwise: keep Version from buildLockRecipe / userRecipe (explicit .lock install)
	applyLockSchemaWriteRule  bool
	preserveLockSchemaVersion bool
	previousLockSchemaVersion int
	// skipLockFileWrite: version >= 2 sibling-lock install must not modify pkg.lock
	skipLockFileWrite bool
}

func remoteFilesForEngineName(engine string, params *installParams) []string {
	if params == nil || params.remoteFilesByEngine == nil {
		return nil
	}
	return params.remoteFilesByEngine[engine]
}

func recipeRemotesByEngine(params *installParams) map[string][]string {
	if params == nil || params.engineOptions == nil || params.engineOptions.Options == nil {
		return nil
	}
	remotes, _ := params.engineOptions.Options["remotes"].(map[string][]string)
	return remotes
}

func removeRecipeRemoteOverrides(params *installParams) {
	for engine, remotes := range recipeRemotesByEngine(params) {
		if len(remotes) == 0 {
			continue
		}
		delete(params.remoteFilesByEngine, engine)
		delete(params.restrictedRemoteFilesByEngine, engine)
	}
}

// gateAdvertisedRestricted refuses to install any targeted package whose surviving
// manifest entry is still advertised-restricted (i.e. no entitled variant won the
// merge). The error message adapts to whether the user is logged in, so the CLI
// never recommends "contact sales" to a user who just needs to authenticate.
//
// The recipe the installer hands us may carry an empty version (e.g. `slt install <id>`)
// so we resolve the same closest-match package the engine would consume rather than
// doing a naive id+version key lookup.
func (context *Core) gateAdvertisedRestricted(params *installParams) error {
	// Single O(M) pass to collect advertised-restricted ids. Most manifests
	// have none, in which case we return immediately and skip the per-target
	// SearchManifestClosestPackage calls entirely.
	advertisedIds := map[string]bool{}
	for i := range params.manifest {
		if params.manifest[i].RestrictedType == metadata.RestrictedAdvertised {
			advertisedIds[params.manifest[i].Id] = true
		}
	}
	if len(advertisedIds) == 0 {
		return nil
	}

	seen := map[string]bool{}
	var blocked []metadata.Package
	for _, recipePkgs := range params.pkgsByEngine {
		for _, r := range recipePkgs {
			if !advertisedIds[r.Id] {
				continue
			}
			p, err := metadata.SearchManifestPackage(params.manifest, r.Id, r.ManifestSearchVersion(), r.ManifestSearchAllowPrerelease())
			if err != nil || p.RestrictedType != metadata.RestrictedAdvertised {
				continue
			}
			key := p.Id + "/" + p.Version
			if seen[key] {
				continue
			}
			seen[key] = true
			blocked = append(blocked, p)
		}
	}
	if len(blocked) == 0 {
		return nil
	}

	var sb strings.Builder
	sb.WriteString("Cannot install the following restricted package(s):\n")
	for i := range blocked {
		p := blocked[i]
		sb.WriteString(fmt.Sprintf("  %s/%s    %s\n", p.Id, p.Version, advertisedAccessMessage(&p)))
	}
	sb.WriteString("Abort.")
	return errors.New(sb.String())
}

func (context *Core) doInstall(params *installParams) (string, error) {
	if err := context.gateAdvertisedRestricted(params); err != nil {
		return "", err
	}

	var err error
	var enginesDepsMap metadata.EnginesDepsMap

	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return "", err
	}
	params.localPkgs = localPkgs
	removeRecipeRemoteOverrides(params)

	if err := context.ensureRemoteAuthForEngines(params.pkgsByEngine, params.manifest, params.restrictedRemoteFilesByEngine); err != nil {
		logger.LogError("doInstall: ensureRemoteAuth failed: %v", err)
	}

	if !params.noLock {
		params.slconfDir, err = os.MkdirTemp("", "sltInstallSlconf*")
		if err != nil {
			return "", err
		}
		// clean up
		defer func() {
			rmAllErr := os.RemoveAll(params.slconfDir)
			if rmAllErr != nil {
				fmt.Fprintln(os.Stderr, rmAllErr)
			}
		}()
	}

	if params.enginesDepsMap == nil {
		if context.isCancelled.Load() {
			return "", metadata.ErrCancelled
		}
		enginesDepsMap, err = context.splitIntoDependentRefs(params)
		if err != nil {
			return "", fmt.Errorf("could not compute dependencies: %w", err)
		}
	} else {
		enginesDepsMap = params.enginesDepsMap
	}

	if context.isCancelled.Load() {
		return "", metadata.ErrCancelled
	}

	context.progressInfo.SetInstallPkgs(enginesDepsMap)
	context.progressInfo.ReportProgess("Installing packages...")

	//reading pkg types from assets
	var pkgTypes []metadata.PkgTypes
	var wgPkgTypes sync.WaitGroup
	wgPkgTypes.Add(1)
	defer wgPkgTypes.Wait() // Guarantees the goroutine is joined on every (including early-return) path.
	var errPkgTypes error
	go func() {
		defer wgPkgTypes.Done()
		pkgTypes, errPkgTypes = context.readPkgTypesFromAssets()
		if errPkgTypes != nil {
			pkgTypes = make([]metadata.PkgTypes, 0)
		}
	}()

	installedPkgs := make([]metadata.LocalPackage, 0)

	if context.isCancelled.Load() {
		return "", metadata.ErrCancelled
	}

	var installErrors strings.Builder
	// Determine whether this install uses dependencies resolved from a lock file.
	precomputedEnginesDepsMap := params.enginesDepsMap != nil

	//TODO: installation for each engine can be done in parallel
	// Iterate engines in sorted order so installedPkgs (and the generated lock
	// [dependency] section) are deterministic across runs. Go map range order is random.
	for _, engine := range sortedEngineNames(enginesDepsMap) {
		deps := enginesDepsMap[engine]
		pkgs := []metadata.LocalPackage{}
		var installErr error

		if engine == metadata.ArchiveEngine {
			depsToInstall := []metadata.Dependency{}
			for _, dep := range deps {
				if dep.Path == "" {
					// Reuse a package SLT already recorded in local.json, such as one added with editable add.
					installedPkg := findInstalledPackage(dep, localPkgs, precomputedEnginesDepsMap)
					if installedPkg.Id != "" {
						logger.Log("Core doInstall: archive engine: found installed package: %+v", installedPkg)
						pkgs = append(pkgs, installedPkg)
					} else {
						logger.Log("Core doInstall: archive engine: did not find installed package. need to install it: %+v", dep)
						depsToInstall = append(depsToInstall, dep)
					}
				} else {
					installedPkg := archiveInstalledPkgFromDependency(dep)
					pkgs = append(pkgs, installedPkg)
				}
			}
			if len(depsToInstall) > 0 {
				pkgs = append(pkgs, context.installByRefs(engine, params, &installErrors, depsToInstall)...)
			}
		} else {
			pkgs = context.getAlreadyInstalledPkgs(deps)
			if len(pkgs) == 0 {
				engineInfo, err := context.engineManager.GetEngines(engine, params.manifest)
				if err != nil {
					installErrors.WriteString(fmt.Sprintf("%s\n", err))
				} else {
					refs := []string{}
					for _, dep := range deps {
						refs = append(refs, dep.MakeRef())
					}
					engineParams := &enginesapi.EngineParams{
						Refs:                 refs,
						ConfDir:              params.slconfDir,
						Force:                params.force,
						Manifest:             params.manifest,
						RemoteFiles:          remoteFilesForEngineName(engine, params),
						EngineOps:            params.engineOptions,
						ResolveRestrictedURL: params.resolveRestrictedURL,
					}
					setSettingsInEngineParams(engine, engineParams, params.userRecipe)
					pkgs, installErr = engineInfo[0].API.InstallPackages(engineParams)
					if installErr != nil {
						installErrors.WriteString(fmt.Sprintf("%s\n", installErr))
					}
				}
			}
		}

		if pkgTypes == nil {
			wgPkgTypes.Wait()
		}
		if errPkgTypes != nil {
			installErrors.WriteString(fmt.Sprintf("%s\n", errPkgTypes))
		}

		installedPkgs = append(installedPkgs, pkgs...)
	}

	logger.Log("Core doInstall: InstallPackages by engines completed")

	setPackagesTypes(installedPkgs, localPkgs, pkgTypes, params, &installErrors)

	context.doPostProcessing(installedPkgs, localPkgs, &installErrors)

	logger.Log("Core doInstall: postProcessing completed")

	//generate .lock and .conf files if requested
	if !params.noLock && len(installedPkgs) > 0 && installErrors.Len() == 0 && !context.isCancelled.Load() {
		logger.Log("Core doInstall: generating lock and conf files")
		return context.generateLockAndConf(params, installedPkgs, &installErrors)
	}

	if context.isCancelled.Load() {
		logger.Log("Core doInstall: generateLockAndConf skipped due to cancellation")
	}
	if installErrors.Len() > 0 && len(installedPkgs) > 0 {
		logger.Log("Core doInstall: generateLockAndConf skipped due to errors or no packages installed: %s", installErrors.String())
	} else if len(installedPkgs) == 0 {
		logger.Log("Core doInstall: generateLockAndConf skipped due to no packages installed")
	}
	logger.Log("Core doInstall: generateInstallOutput")
	return context.generateInstallOutput(installedPkgs, params.isUncOutput, params.isJSON, &installErrors, "Installed Packages")

}

// sortedEngineNames returns EnginesDepsMap keys in deterministic lexical order.
// Used by doInstall so multi-engine installs (and generated lock dependency order)
// do not depend on Go's randomized map iteration.
func sortedEngineNames(enginesDepsMap metadata.EnginesDepsMap) []string {
	names := make([]string, 0, len(enginesDepsMap))
	for engine := range enginesDepsMap {
		names = append(names, engine)
	}
	sort.Strings(names)
	return names
}

/*
Install packages by references
@param engine - the engine
@param params - the parameters
@param installErrors - the install errors
@param deps - the dependencies
@return the installed packages or empty list if error occurs
*/
func (context *Core) installByRefs(
	engine string,
	params *installParams,
	installErrors *strings.Builder,
	deps []metadata.Dependency) []metadata.LocalPackage {

	engineInfo, err := context.engineManager.GetEngines(engine, params.manifest)
	if err != nil {
		installErrors.WriteString(fmt.Sprintf("%s\n", err))
	} else {
		refs := []string{}
		for _, dep := range deps {
			refs = append(refs, dep.MakeRef())
		}
		engineParams := &enginesapi.EngineParams{
			Refs:                 refs,
			ConfDir:              params.slconfDir,
			Force:                params.force,
			Manifest:             params.manifest,
			RemoteFiles:          remoteFilesForEngineName(engine, params),
			EngineOps:            params.engineOptions,
			ResolveRestrictedURL: params.resolveRestrictedURL,
		}
		setSettingsInEngineParams(engine, engineParams, params.userRecipe)
		pkgs, installErr := engineInfo[0].API.InstallPackages(engineParams)
		if installErr != nil {
			installErrors.WriteString(fmt.Sprintf("%s\n", installErr))
		}
		return pkgs
	}
	return []metadata.LocalPackage{}
}

func (context *Core) doPostProcessing(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage,
	installErrors *strings.Builder) {
	if len(installedPkgs) > 0 {
		err := context.doPostInstall(installedPkgs, localPkgs)
		if err != nil {
			installErrors.WriteString(fmt.Sprintf("%s\n", err))
		}

		_, err = context.util.ReadLocals()
		if err != nil {
			installErrors.WriteString(fmt.Sprintf("failed to read local packages before post-processing: %s\n", err))
			return
		}
		// Preserve shortcut metadata mutations made during post-install processing.
		localPkgsAfterInstall, hasSDK := mergeInstalledLocalPackages(localPkgs, installedPkgs)

		//3 post install steps to be ran in parallel via go routines
		context.doSaveLocalAndSyncTools(localPkgsAfterInstall, installedPkgs, localPkgs, installErrors, hasSDK)

		// Execute postinstall hooks for archive packages
		hookResults := context.executeHooks(installedPkgs, "postinstall")
		for _, result := range hookResults {
			if !result.Success {
				installErrors.WriteString(fmt.Sprintf("postinstall hook failed for %s: %v\n", result.PackageId, result.Error))
			}
		}
	}
}

/*
Saves the installed packages to the local.json file and syncs the tools to the tools.json file.

@param installedPkgs - the installed packages
@param localPkgs - the local packages read from local.json
@param installErrors - the install errors. Caller is responsible handling/reporting errors defined in installErrors.
*/
func (context *Core) doSaveLocalAndSyncTools(localPkgsAfterInstall []metadata.LocalPackage,
	installedPkgs []metadata.LocalPackage, _ []metadata.LocalPackage, installErrors *strings.Builder, hasSDK bool) {
	numRoutines := 2
	if hasSDK {
		numRoutines++
	}
	var wg sync.WaitGroup
	errorsChan := make(chan error, numRoutines)
	wg.Add(numRoutines)

	go context.doSaveLocalsSnapshot(localPkgsAfterInstall, &wg, errorsChan)
	go context.doSyncToolsAndUpdateRegistry(installedPkgs, &wg, errorsChan)
	if hasSDK {
		go context.doSyncSDKs(localPkgsAfterInstall, &wg, errorsChan)
	}

	wg.Wait()
	close(errorsChan)

	// Collect and report errors
	for errCh := range errorsChan {
		if errCh != nil {
			installErrors.WriteString(errCh.Error() + "\n")
		}
	}
}

func (context *Core) generateInstallOutput(installedPkgs []metadata.LocalPackage, isUncOutput bool,
	isJSON bool, installErrors *strings.Builder, title string) (string, error) {
	for i := range installedPkgs {
		installedPkgs[i].Path = context.util.ConvertToFromUnc(isUncOutput, installedPkgs[i].Path)
	}
	if isJSON {
		data, err := json.MarshalIndent(installedPkgs, "", " ")
		if err != nil {
			installErrors.WriteString(fmt.Sprintf("%s\n", err))
			return "", errors.New(installErrors.String())
		}
		if installErrors.Len() > 0 {
			return string(data), errors.New(installErrors.String())
		}
		return string(data), nil
	}
	err := prepareError(installErrors.String())
	color.Cyan(title + ":\n")
	for _, pkg := range installedPkgs {
		if !pkg.Hidden {
			color.White("%s\n", pkg.String(metadata.FormatTypeInstall))
		}
	}
	return "", err
}

// generates the .lock file for a given recipe, adding to 'installErrors' as errors occur during engine detection
// or I/O on the filesystem.
// For standard output, a success message is returned on lock file creation
// For json, the lock file location is returned as an already marhsalled JSON chunk, with the intention this is the terminal
// operation of a command line call and thus would be directly returned.
func (context *Core) generateLockAndConf(params *installParams, installedPkgs []metadata.LocalPackage,
	installErrors *strings.Builder) (string, error) {
	lockPackages := buildInstalledLockPackages(installedPkgs, params.userRecipe)
	recipe := buildLockRecipe(params.userRecipe, lockPackages)
	// Full lockfile overwrite always rewrites package content from the installed set above.
	// Schema version policy:
	// - applyLockSchemaWriteRule: recipe / sibling-lock installs
	// - preserveLockSchemaVersion: skip-lock-check with existing sibling lock
	// - otherwise: explicit `.lock` install keeps the original schema version
	switch {
	case params.preserveLockSchemaVersion:
		recipe.Version = params.previousLockSchemaVersion
	case params.applyLockSchemaWriteRule:
		recipe.Version = resolveLockSchemaVersionForInstall(params.previousLockSchemaVersion)
	}
	for _, err := range context.populateMissingLockRecipeRemotes(recipe, params.manifest, lockPackages) {
		installErrors.WriteString(fmt.Sprintf("%s\n", err))
	}

	lockFileName := defaultCoreLockFilePath(params.fileNameRecipe)

	numRoutines := 2
	var wg sync.WaitGroup
	errorsChan := make(chan error, numRoutines)
	wg.Add(numRoutines)

	go func(wg *sync.WaitGroup, errCh chan error) {
		defer wg.Done()
		if params.skipLockFileWrite {
			errCh <- nil
			return
		}
		errCh <- context.writeLockRecipe(lockFileName, recipe)
	}(&wg, errorsChan)

	go func(wg *sync.WaitGroup, errCh chan error) {
		defer wg.Done()
		errCh <- context.prepareSlConf(params.slconfDir, filepath.Dir(params.fileNameRecipe),
			filepath.Base(params.fileNameRecipe), installedPkgs, installErrors)
	}(&wg, errorsChan)

	wg.Wait()
	close(errorsChan)
	// Collect and report errors
	for errCh := range errorsChan {
		if errCh != nil {
			installErrors.WriteString(errCh.Error())
			installErrors.WriteByte('\n')
		}
	}

	err := prepareError(installErrors.String())
	// At this point we will include status information even if errors had occurred. As such, the error, if it exists,
	// is bundled with the standard return type.

	if params.isJSON {
		data, jsonErr := formatLockLocationJSON(lockFileName)
		if jsonErr != nil {
			// give we hardcoded the map type here, this really shouldn't be something that can happen.
			return "", jsonErr
		}
		return data, err
	} else if params.skipLockFileWrite {
		return fmt.Sprintf("Installation completed; lock file unchanged: %s", lockFileName), err
	} else {
		return fmt.Sprintf("Installation completed; lock file: %s", lockFileName), err
	}
}

func prepareError(installErrors string) error {
	if len(installErrors) > 0 {
		//red := color.New(color.FgRed, color.Bold)
		//whiteBackground := red.Add(color.BgWhite)
		//red.Println("\nErrors during installation:")
		//red.Println(installErrors)
		return fmt.Errorf("%s", installErrors)
	}
	return nil
}

func (context *Core) doPostInstall(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	context.progressInfo.ReportProgess("Updating shortcuts...")
	shortcutErr := context.shortcutsManager.UpdateInstalledShortcuts(installedPkgs, localPkgs)
	return joinFirstOrBoth(shortcutErr, context.fileAssocUpdateInstalled(installedPkgs, localPkgs))
}

// PostInstallResult holds the result of a postinstall hook execution for a single package
type PostInstallResult struct {
	PackageId string
	Success   bool
	Result    *metadata.ApackExecutionResults
	Error     error
}

// executePostInstallHooks executes postinstall functions from apack.json files for the given packages.
// Returns a slice of results for packages that had postinstall hooks (skips packages without hooks).
func (context *Core) executePostInstallHooks(pkgs []metadata.LocalPackage) []PostInstallResult {
	var results []PostInstallResult

	for _, pkg := range pkgs {
		// Only process archive packages
		if pkg.InstallerType != metadata.ArchiveEngine {
			continue
		}

		// Find apack with postinstall function using the registry-based logic
		apack, found := context.apack.FindApackWithFunction(pkg, "postinstall")
		if !found {
			continue
		}

		if context.progressInfo != nil {
			context.progressInfo.ReportProgess(fmt.Sprintf("Running postinstall hook for %s...", pkg.Id))
		}
		logger.Log("Executing postinstall hook for package %s from %s", pkg.Id, apack.ApackFileName)

		result, err := context.apack.RunApackFunc(apack, "postinstall", nil)

		hookResult := PostInstallResult{
			PackageId: pkg.Id,
			Result:    result,
			Error:     err,
			Success:   err == nil,
		}
		results = append(results, hookResult)

		if err != nil {
			// print the stderr of the result
			if result != nil {
				logger.Log("Postinstall stderr: %s", result.Stderr)
			}
			errorMsg := fmt.Sprintf("Warning: postinstall hook failed for package %s: %v", pkg.Id, err)
			logger.Log("%s", errorMsg)
			if context.progressInfo != nil {
				context.progressInfo.ReportProgess(errorMsg)
			}
		} else {
			logger.Log("Postinstall hook completed successfully for package %s", pkg.Id)
			if context.progressInfo != nil {
				context.progressInfo.ReportProgess(fmt.Sprintf("Postinstall hook completed for %s", pkg.Id))
			}
		}
	}

	return results
}

// RunPostInstall runs the postinstall function from apack.json for a specific package
func (context *Core) RunPostInstall(args Args) (string, error) {
	return context.runHookForPackage(args, "postinstall")
}

func (context *Core) doSaveLocalsSnapshot(localPkgs []metadata.LocalPackage, wg *sync.WaitGroup, errCh chan error) {
	defer wg.Done()
	errCh <- context.util.SaveLocals(localPkgs)
}

func mergeInstalledLocalPackages(localPkgs []metadata.LocalPackage, installedPkgs []metadata.LocalPackage) ([]metadata.LocalPackage, bool) {
	mergedPkgs := append([]metadata.LocalPackage{}, localPkgs...)
	hasSDK := false
	for _, pkg := range installedPkgs {
		if pkg.PackageType == metadata.PackageTypeSdk {
			hasSDK = true
		}
		var idx int
		if pkg.Overwrite {
			idx = slices.IndexFunc(mergedPkgs, func(l metadata.LocalPackage) bool {
				return sameOverwriteMergeSlot(l, pkg)
			})
		} else {
			// Revision-aware: two SDK versions may pin different Conan recipe revisions of
			// the same id/version@user, and both stay installed in the cache. Matching on the
			// revision-free identity would drop the sibling row from local.json even though
			// its files are still present and still referenced by the other recipe.
			idx = slices.IndexFunc(mergedPkgs, func(l metadata.LocalPackage) bool {
				return metadata.SameInstallIdentityWithRevision(l, pkg)
			})
		}
		if idx == -1 {
			mergedPkgs = append(mergedPkgs, pkg)
		} else {
			mergedPkgs[idx] = pkg
		}
	}
	return mergedPkgs, hasSDK
}

// sameOverwriteMergeSlot reports whether an existing local occupies the overwrite
// slot for an incoming overwrite install. Archive (and non-Conan) keep the historical
// id + Overwrite match so a newer version can replace the previous overwrite row.
// Conan also requires the same user/channel so a stream install cannot wipe a sibling.
func sameOverwriteMergeSlot(existing, incoming metadata.LocalPackage) bool {
	if existing.Id != incoming.Id || existing.Overwrite != incoming.Overwrite {
		return false
	}
	if incoming.InstallerType != metadata.ConanEngine {
		return true
	}
	if existing.InstallerType != metadata.ConanEngine {
		return false
	}
	existingParts, errExisting := metadata.ParseInstallIdentity(existing.InstallIdentity())
	incomingParts, errIncoming := metadata.ParseInstallIdentity(incoming.InstallIdentity())
	if errExisting != nil || errIncoming != nil {
		return metadata.SameInstallIdentity(existing, incoming)
	}
	return existingParts.User == incomingParts.User && existingParts.Channel == incomingParts.Channel
}

func (context *Core) doSyncToolsAndUpdateRegistry(installedPkgs []metadata.LocalPackage, wg *sync.WaitGroup, errCh chan error) {
	defer wg.Done()

	var toolsPkg metadata.ToolsPackagesMap
	var err error
	if context.syncToolsFn != nil {
		toolsPkg, err = context.syncToolsFn(installedPkgs, []metadata.LocalPackage{})
	} else {
		toolsPkg, err = context.SyncTools(installedPkgs, []metadata.LocalPackage{})
	}
	if err != nil {
		errCh <- err
	} else {
		_, err := context.apack.CreateApackRegistry(toolsPkg)
		errCh <- err
	}
}

func (context *Core) doSyncSDKs(localPkgs []metadata.LocalPackage, wg *sync.WaitGroup, errCh chan error) {
	defer wg.Done()
	_, err := context.syncSDKsFn(localPkgs, SimplicitySDKRootID)
	errCh <- err
}

func (context *Core) checkAndInstallEngines(badPackages *[]metadata.RecipePackage, manifest []metadata.Package) ([]enginesapi.EngineInfo, error) {
	var sb strings.Builder
	ret := []enginesapi.EngineInfo{}
	for _, engine := range metadata.SltExternalEngines {
		idx := slices.IndexFunc(*badPackages, func(p metadata.RecipePackage) bool { return p.Id == engine })
		if idx != -1 {
			engineInfo, err := context.engineManager.GetEngines(engine, manifest)
			if err != nil {
				sb.WriteString(fmt.Sprintf("failed to get engine %s: %v\n", engine, err))
			} else if len(engineInfo) > 0 {
				ret = append(ret, engineInfo[0])
				*badPackages = append((*badPackages)[:idx], (*badPackages)[idx+1:]...)
			}
		}
	}
	if sb.Len() > 0 {
		return ret, errors.New(sb.String())
	}
	return ret, nil
}

func (context *Core) generateEnginesInfo(enginesInfo []enginesapi.EngineInfo, isJSON bool) string {
	if isJSON {
		data, err := json.Marshal(enginesInfo)
		if err == nil {
			return string(data)
		}
		return fmt.Sprintf("json.Marshal error: %v", err)
	}
	color.Cyan("Installed Engines:\n")
	for _, engineInfo := range enginesInfo {
		color.White("%s v%s\n", engineInfo.Name, engineInfo.Version)
	}
	return ""
}

func (context *Core) setRemotesInEngineOptions(engineOptions *enginesapi.EngineOptions, userRecipe *metadata.Recipe) error {
	if engineOptions == nil {
		engineOptions = &enginesapi.EngineOptions{}
	}
	if engineOptions.Options == nil {
		engineOptions.Options = make(map[string]any)
	}
	remotesMap := make(map[string][]string)

	enginesStr, err := context.util.GetConfigVal("engines")
	if err != nil {
		return fmt.Errorf("prepareRemotes:failed to get engines from config: %w", err)
	}
	engines := strings.Split(enginesStr, " ")
	for _, engine := range engines {
		remotes := getRemotes(engine, userRecipe)
		if remotes != nil {
			remotesMap[engine] = remotes
		}
	}
	if len(remotesMap) > 0 {
		engineOptions.Options["remotes"] = remotesMap
	}
	return nil
}

func getRemotes(engine string, recipe *metadata.Recipe) []string {
	if recipe != nil {
		// Convert engine name to field name: "archive" -> "ArchiveRepos"
		fieldName := strings.ToUpper(engine[:1]) + engine[1:] + "Repos"

		recipeValue := reflect.ValueOf(recipe).Elem()
		fieldValue := recipeValue.FieldByName(fieldName)

		if !fieldValue.IsValid() {
			return nil
		}

		// Convert to []string
		if fieldValue.Type() == reflect.TypeOf([]string{}) {
			return fieldValue.Interface().([]string)
		}
	}
	return nil
}

// iterate over the recipe and check if some recipe has force flag set
// if force is present - find the package in the engineDictionary and set the force flag
// force flag shall be set using the following format:
// <name>/<version>@<user>/<channel>|force#<recipeRevision>
//
//	note the it might be name only or name/version or name/version@user/channel
//	   examples for Conan:
//	      gcc-arm-none-eabi/14.2.rel1@silabs|force#25ee5698e2abaa8ff44527f687bbcb54
//	      gcc-arm-none-eabi/14.2.rel1@silabs|force
//	      gcc-arm-none-eabi/14.2.rel1|force
//	      simplicity-sdk/~1.2.3|force
//	  examles for Archive:
//	      slc-cli|force
//	      slc-cli/1.2.3|force
//	      slc-cli/~1.2.3|force
func applyForce(recipe *metadata.Recipe, engineDictionary metadata.EnginesDepsMap) error {
	if recipe == nil {
		return nil
	}
	for _, pkg := range recipe.Packages {
		if !pkg.Force {
			continue
		}
		//first find the reference for the package in the engineDictionary
		dep := engineDictionary.FindDependency(pkg.Id, pkg.Version, pkg.InstallerType)
		if dep == nil {
			return fmt.Errorf("recipe package %q not found in engineDictionary", pkg.IdVersion())
		}

		//check if the reference is already modified
		if dep.Force {
			continue
		}

		// Insert |force after the name[/version][@user/channel] part and before #recipeRevision.
		// If there is no #, append |force at the end of the ref.
		dep.Force = true
	}
	return nil
}

func setPackagesTypes(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage, pkgTypes []metadata.PkgTypes,
	params *installParams, installErrors *strings.Builder) {

	for idx := range installedPkgs {
		//check if package already in local packages - if so: get the package type from there
		index := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool {
			return metadata.SameInstallIdentity(p, installedPkgs[idx])
		})
		// ensure that package registered flag remains set if package is already registered
		if index != -1 && localPkgs[index].Editable {
			installedPkgs[idx].Editable = true
		}
		if index != -1 {
			installedPkgs[idx].PackageType = localPkgs[index].PackageType
			continue
		}
		if installedPkgs[idx].PackageType == "" {
			pkgId := installedPkgs[idx].Id
			pkgVersion := installedPkgs[idx].Version
			recipePkgs, exists := params.pkgsByEngine[installedPkgs[idx].InstallerType]
			if exists {
				index := slices.IndexFunc(recipePkgs, func(p metadata.RecipePackage) bool { return p.Id == pkgId })
				if index != -1 && recipePkgs[index].PackageType != "" {
					//if package type defined in recipe - use it
					installedPkgs[idx].PackageType = recipePkgs[index].PackageType
					continue
				}
			}

			//then - try to use manifest to get package type
			manifestPkg, err := metadata.SearchManifestPackage(params.manifest, pkgId, pkgVersion, false)
			if err == nil {
				installedPkgs[idx].PackageType = manifestPkg.PackageType
				if installedPkgs[idx].CompatibleVersion == "" {
					installedPkgs[idx].CompatibleVersion = manifestPkg.CompatibleVersion
				}
				continue
			}
			//and finally - try to use pkg types from assets
			if installedPkgs[idx].PackageType == "" {
				index := slices.IndexFunc(pkgTypes, func(p metadata.PkgTypes) bool { return p.Id == pkgId })
				if index != -1 {
					installedPkgs[idx].PackageType = pkgTypes[index].PackageType
				} else {
					installErrors.WriteString(fmt.Sprintf("Cannot determine package type for %s\n", installedPkgs[idx].Id))
				}
			}
		}
	}
}

func (context *Core) getAlreadyInstalledPkgs(deps []metadata.Dependency) []metadata.LocalPackage {
	ret := []metadata.LocalPackage{}
	for _, dep := range deps {
		if dep.Path == "" {
			return nil
		}
		if dep.LocalPackage != nil {
			if dep.LocalPackage.PackageType == "" {
				dep.LocalPackage.PackageType = dep.PackageType
			}
			ret = append(ret, *dep.LocalPackage)
		} else {
			ret = append(ret, metadata.LocalPackage{
				Package: metadata.Package{
					Id:            dep.Id,
					Version:       dep.Version,
					InstallerType: dep.InstallerType,
					PackageType:   dep.PackageType,
					Reference:     dep.Reference,
				},
				Path: dep.Path,
			})
		}
	}

	return ret
}

/**
 * findInstalledPackage locates a reusable archive package in local.json.
 *
 * @param dep dependency considered for reuse.
 * @param localPkgs packages registered in local.json.
 * @param precomputedEnginesDepsMap whether dependencies came from a precomputed lock map.
 * @return on success, returns the matching local package; otherwise, returns an empty package.
 */
func findInstalledPackage(dep metadata.Dependency, localPkgs []metadata.LocalPackage,
	precomputedEnginesDepsMap bool) metadata.LocalPackage {

	// Only packages SLT recorded in local.json count as installed.
	if shouldReuseInstalledArchivePackage(dep, precomputedEnginesDepsMap) {
		if installedPkg, found := findInstalledArchivePackage(dep, localPkgs); found {
			return installedPkg
		}
	}
	// Signal that no reusable installed package was found.
	return metadata.LocalPackage{}
}

/**
 * findInstalledArchivePackage finds an installed archive package that satisfies a dependency reference.
 *
 * @param dep archive dependency to match.
 * @param localPkgs packages registered in local.json.
 * @return on success, returns the matching package and true; otherwise, returns an empty package and false.
 */
func findInstalledArchivePackage(dep metadata.Dependency, localPkgs []metadata.LocalPackage) (metadata.LocalPackage, bool) {
	// Build the reference used to compare installed packages.
	ref := dep.MakeRef()
	for _, pkg := range localPkgs {
		// Skip packages that do not satisfy the dependency reference.
		if !locatePkgSatisfiesRef(pkg, ref) {
			continue
		}
		// Keep the local.json record, including subpackages, and fill fields it does not store.
		pkg.InstallerType = metadata.ArchiveEngine
		if pkg.Reference == "" {
			pkg.Reference = dep.Reference
		}
		if pkg.PackageType == "" {
			pkg.PackageType = dep.PackageType
		}
		return pkg, true
	}
	// Signal that local.json does not contain a matching package.
	return metadata.LocalPackage{}, false
}

/**
 * shouldReuseInstalledArchivePackage reports whether an archive dependency may reuse installed metadata.
 *
 * @param dep dependency considered for reuse.
 * @param precomputedEnginesDepsMap whether dependencies came from a precomputed lock map.
 * @return true when the dependency is pathless, unforced, and not from a lock map; otherwise, false.
 */
func shouldReuseInstalledArchivePackage(dep metadata.Dependency, precomputedEnginesDepsMap bool) bool {
	// Reuse only unresolved, non-forced dependencies outside lock installations.
	return dep.Path == "" && !dep.Force && !precomputedEnginesDepsMap
}

/**
 * archiveInstalledPkgFromDependency converts an archive dependency with a resolved path to a local package.
 *
 * @param dep archive dependency to convert.
 * @return on success, returns the local package derived from the dependency.
 */
func archiveInstalledPkgFromDependency(dep metadata.Dependency) metadata.LocalPackage {
	// A resolved path still carries the local.json row. Keep that row so subpackages,
	// label, and the subPackage flag are not replaced by a thin copy.
	if dep.LocalPackage != nil {
		pkg := *dep.LocalPackage
		if dep.Id != "" {
			pkg.Id = dep.Id
		}
		if dep.Version != "" {
			pkg.Version = dep.Version
		}
		if dep.InstallerType != "" {
			pkg.InstallerType = dep.InstallerType
		}
		if dep.Path != "" {
			pkg.Path = dep.Path
		}
		if dep.Reference != "" {
			pkg.Reference = dep.Reference
		}
		if pkg.PackageType == "" {
			pkg.PackageType = dep.PackageType
		}
		return pkg
	}

	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            dep.Id,
			Version:       dep.Version,
			InstallerType: dep.InstallerType,
			Reference:     dep.Reference,
		},
		Path: dep.Path,
	}
}
