/*******************************************************************************
 * @file
 * @brief Assembly of package dependency graphs across engines.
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
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"

	"slt/slt_core/metadata"
	enginesApi "slt/slt_engines/engines_api"
	enginesapi "slt/slt_engines/engines_api"
)

type enginesRefMap map[string][]string

// findRef returns the first ref whose string prefix matches id or id/version (see below).
// Caller assumes at most one such ref per engine (no duplicate package ids in enginesRefMap for the same prefix).
func (e *enginesRefMap) findRef(id string, version string, engine string) string {
	// enginesRefMap refs use resolved concrete versions (e.g. blah/1.2.5@user/channel), never
	// the tilde recipe form (blah/~1.2.3). Prefix on id only so tilde specs still match candidates.
	searchStr := id
	if version != "" && !strings.HasPrefix(version, "~") {
		searchStr = id + "/" + version
	}
	if engine != "" {
		if refs, ok := (*e)[engine]; ok {
			for _, ref := range refs {
				if strings.HasPrefix(ref, searchStr) {
					return ref
				}
			}
		}
	} else {
		for _, refs := range *e {
			for _, ref := range refs {
				if strings.HasPrefix(ref, searchStr) {
					return ref
				}
			}
		}
	}
	return ""
}

func (e *enginesRefMap) updateRef(ref string, newRef string, engine string) {
	if engine != "" {
		if refs, ok := (*e)[engine]; ok {
			for i := range refs {
				if refs[i] == ref {
					refs[i] = newRef
					return
				}
			}
		}
	} else {
		for _, refs := range *e {
			for i := range refs {
				if refs[i] == ref {
					refs[i] = newRef
					return
				}
			}
		}
	}
}

type pkgsByEngineMap map[string][]metadata.RecipePackage

type engineData struct {
	engine       string
	sync         bool
	recipePkgs   []metadata.RecipePackage
	dependencies []metadata.Dependency
}

func (i *engineData) addNewRecipePkg(pkg metadata.RecipePackage) error {
	if i.engine != pkg.InstallerType {
		return fmt.Errorf(
			"Engines mismatch during dependencies preparation pkg: %s engine: %s but data is for %s engine",
			pkg.Id, pkg.InstallerType, i.engine)
	}
	for _, r := range i.recipePkgs {
		if r.Id == pkg.Id {
			if r.Version == pkg.Version {
				//nothing to do
				return nil
			}
			if r.Version != "~" && strings.HasPrefix(r.Version, "~") {
				regEx := regexp.MustCompile(`^([~])?(\d+)[.]?(\d*)[.]?(\d*)$`)
				matches := regEx.FindStringSubmatch(r.Version)
				if len(matches) != 5 {
					return fmt.Errorf("Package %s; version: %s - version compatibility format error", r.Id, r.Version)
				}
				var sb strings.Builder
				sb.WriteString(matches[2])
				if matches[3] != "" {
					sb.WriteString(".")
					sb.WriteString(matches[3])
					if matches[4] != "" {
						sb.WriteString(".")
						sb.WriteString(matches[4])
					} else {
						sb.WriteString(".0")
					}
				} else {
					sb.WriteString(".0.0")
				}
				checkVerion, err := semver.NewVersion(sb.String())
				if err != nil {
					return fmt.Errorf("%s version %s - parsing error: %s", r.Id, r.Version, err.Error())
				}
				semVer, err := metadata.PkgSemVer(pkg.Version, i.engine)
				if err != nil {
					return fmt.Errorf(
						"%s engine %s version %s - semver parsing error: %s", pkg.Id, pkg.InstallerType, pkg.Version, err.Error())
				}
				if semVer.Compare(checkVerion) > 0 {
					return nil
				}
			}
		}
	}

	i.recipePkgs = append(i.recipePkgs, pkg)
	i.dependencies = []metadata.Dependency{}
	i.sync = false
	return nil
}

type enginesDataMap map[string]engineData

func (i *Core) buildDependencyGraph(params *installParams) (
	[]metadata.Dependency, metadata.EnginesDepsMap, error) {

	var enginesData = make(enginesDataMap)
	for k, v := range params.pkgsByEngine {
		enginesData[k] = engineData{
			engine:       k,
			recipePkgs:   v,
			sync:         false,
			dependencies: []metadata.Dependency{},
		}
	}

	allSynced := false
	for !allSynced {
		for engine, data := range enginesData {
			if !data.sync {
				engineInfo, err := i.engineManager.GetEngines(engine, params.manifest)
				if err != nil {
					return nil, nil, err
				}
				err = i.getDepsByEngine(&engineInfo[0], enginesData, params)
				if err != nil {
					return nil, nil, err
				}
				eData := enginesData[engine]
				eData.sync = true
				enginesData[engine] = eData
				break
			}
		}
		allSynced = true
		for _, data := range enginesData {
			if !data.sync {
				allSynced = false
				break
			}
		}
	}

	deps := []metadata.Dependency{}
	for _, data := range enginesData {
		for _, dep := range data.dependencies {
			deps = append(deps, dep)
		}
	}

	enginesDeps := metadata.EnginesDepsMap{}
	for _, dep := range deps {
		addDependency(dep, enginesDeps)
	}

	return deps, enginesDeps, nil
}

func addDependency(pkg metadata.Dependency, deps metadata.EnginesDepsMap) {
	addDependencyWithStack(pkg, deps, make(map[string]bool))
}

func addDependencyWithStack(pkg metadata.Dependency, deps metadata.EnginesDepsMap, stack map[string]bool) {
	key := dependencyTraversalKey(pkg)
	if stack[key] {
		return
	}
	stack[key] = true
	defer delete(stack, key)

	var val []metadata.Dependency
	var ok bool

	val, ok = deps[pkg.InstallerType]
	if !ok {
		val = make([]metadata.Dependency, 0)
	}
	if !slices.ContainsFunc(val, func(p metadata.Dependency) bool { return p.Equal(pkg) }) {
		val = append(val, pkg)
	}

	deps[pkg.InstallerType] = val
	for _, d := range pkg.CrossBoundary {
		addDependencyWithStack(d, deps, stack)
	}
}

func dependencyTraversalKey(dep metadata.Dependency) string {
	return strings.Join([]string{
		dep.InstallerType,
		dep.Id,
		dep.Version,
		dep.Reference,
		dep.Path,
		dep.PackageType,
		fmt.Sprintf("%t", dep.Force),
	}, "\x00")
}

func (i *Core) getDepsByEngine(engineInfo *enginesApi.EngineInfo, enginesData enginesDataMap, params *installParams) error {
	engineParams := &enginesapi.EngineParams{
		RecipePkgs:          enginesData[engineInfo.Name].recipePkgs,
		Manifest:            params.manifest,
		StreamAwareManifest: params.streamAwareManifest,
		RemoteFiles:         remoteFilesForEngineName(engineInfo.Name, params),
		EngineOps:           params.engineOptions,
		ConfDir:             params.slconfDir,
		LocalPkgs:           params.localPkgs,
	}
	setSettingsInEngineParams(engineInfo.Name, engineParams, params.userRecipe)
	deps, err := engineInfo.API.GetDependencies(engineParams)
	if err != nil {
		if params.skipLockFileWrite {
			return &lockedResolutionFailure{err, engineInfo.Name}
		}
		return err
	}
	for index := range deps {
		if err = i.walkDependency(&deps[index], params, enginesData); err != nil {
			return err
		}
		data := enginesData[engineInfo.Name]

		data.dependencies = append(data.dependencies, metadata.Dependency{
			Id:            deps[index].Id,
			Version:       deps[index].Version,
			InstallerType: deps[index].InstallerType,
			Reference:     deps[index].Reference,
			Path:          deps[index].Path,
			LocalPackage:  deps[index].LocalPackage,
			PackageType:   deps[index].PackageType,
			Force:         deps[index].Force,
		})
		enginesData[engineInfo.Name] = data
	}
	return nil
}

func (i *Core) walkDependency(dep *metadata.Dependency, params *installParams, enginesData enginesDataMap) error {
	if len(dep.CrossBoundary) > 0 {
		for _, cb := range dep.CrossBoundary {
			installerType := ""
			version := ""
			reference := ""
			var recipePkg *metadata.RecipePackage

			if params.userRecipe != nil {
				recipePkg = params.userRecipe.FindInstallablePackage(cb.Id, cb.Version)
			}
			if recipePkg == nil {
				manifestPkg, err := metadata.SearchManifestPackage(params.manifest, cb.Id, cb.Version, false)
				if err != nil {
					return fmt.Errorf("Cannot find the installer type for cross-boundary id: %s, version: %s", cb.Id, cb.Version)
				}
				installerType = manifestPkg.InstallerType
				version = manifestPkg.Version
			} else {
				installerType = recipePkg.InstallerType
				if recipePkg.Version != "" {
					version = recipePkg.Version
				}
				if recipePkg.Reference != "" {
					reference = recipePkg.Reference
				}
			}

			data, ok := enginesData[installerType]
			if !ok {
				data = engineData{
					engine:       installerType,
					sync:         false,
					dependencies: make([]metadata.Dependency, 0),
					recipePkgs:   make([]metadata.RecipePackage, 0),
				}
			}
			if err := data.addNewRecipePkg(metadata.RecipePackage{
				Id:            cb.Id,
				Version:       version,
				InstallerType: installerType,
				Reference:     reference,
			}); err != nil {
				return fmt.Errorf("Cannot add new recipe package %s to engine data: %w", cb.MakeRef(), err)
			}
			enginesData[installerType] = data
		}
	}
	return nil
}

func dependencyResolverNextUnsyncedEngine(enginesData enginesDataMap) string {
	for engine, data := range enginesData {
		if !data.sync {
			return engine
		}
	}
	return ""
}

func dependencyResolverPkgTypeByID(id string, pkgTypes []metadata.PkgTypes) string {
	index := slices.IndexFunc(pkgTypes, func(pkgType metadata.PkgTypes) bool {
		return pkgType.Id == id
	})
	if index < 0 {
		return ""
	}
	return pkgTypes[index].PackageType
}

func dependencyResolverInstallerFromPackageType(packageType string) string {
	switch packageType {
	case metadata.PackageTypeTools, metadata.PackageTypeApack:
		return metadata.ArchiveEngine
	case "":
		return ""
	default:
		return metadata.ConanEngine
	}
}

func dependencyResolverPackageMetadata(id string, version string, params *installParams) (string, string, error) {
	manifestPkg, err := metadata.SearchManifestPackage(params.manifest, id, version, false)
	if err == nil {
		return manifestPkg.InstallerType, manifestPkg.PackageType, nil
	}

	packageType := dependencyResolverPkgTypeByID(id, params.pkgTypes)
	installerType := dependencyResolverInstallerFromPackageType(packageType)
	if installerType != "" {
		return installerType, packageType, nil
	}

	return "", "", fmt.Errorf("cannot determine installer type for cross-boundary id: %s, version: %s", id, version)
}

func dependencyResolverRecipePackage(cb metadata.Dependency, params *installParams) (metadata.RecipePackage, error) {
	recipePkg := metadata.RecipePackage{
		Id:        cb.Id,
		Version:   cb.Version,
		Reference: cb.Reference,
	}

	if params.userRecipe != nil {
		if userPkg := params.userRecipe.FindInstallablePackage(cb.Id, cb.Version); userPkg != nil {
			recipePkg.InstallerType = userPkg.InstallerType
			if recipePkg.Version == "" && userPkg.Version != "" {
				recipePkg.Version = userPkg.Version
			}
			if recipePkg.Reference == "" && cb.Version == "" && userPkg.Reference != "" {
				recipePkg.Reference = userPkg.Reference
			}
			if userPkg.PackageType != "" {
				recipePkg.PackageType = userPkg.PackageType
			}
		}
	}

	if recipePkg.InstallerType == "" || recipePkg.PackageType == "" {
		installerType, packageType, err := dependencyResolverPackageMetadata(cb.Id, cb.Version, params)
		if err != nil {
			return metadata.RecipePackage{}, err
		}
		if recipePkg.InstallerType == "" {
			recipePkg.InstallerType = installerType
		}
		if recipePkg.PackageType == "" {
			recipePkg.PackageType = packageType
		}
	}

	return recipePkg, nil
}

func dependencyResolverAddRecipePkg(pkg metadata.RecipePackage, enginesData enginesDataMap) error {
	data, ok := enginesData[pkg.InstallerType]
	if !ok {
		data = engineData{
			engine:       pkg.InstallerType,
			sync:         false,
			dependencies: make([]metadata.Dependency, 0),
			recipePkgs:   make([]metadata.RecipePackage, 0),
		}
	}
	if err := data.addNewRecipePkg(pkg); err != nil {
		return fmt.Errorf("cannot add new recipe package %s to engine data: %w", pkg.MakeRef(), err)
	}
	enginesData[pkg.InstallerType] = data
	return nil
}

func (i *Core) dependencyResolverExpand(dep *metadata.Dependency, params *installParams, enginesData enginesDataMap) error {
	for index := range dep.CrossBoundary {
		recipePkg, err := dependencyResolverRecipePackage(dep.CrossBoundary[index], params)
		if err != nil {
			return err
		}
		if err := dependencyResolverAddRecipePkg(recipePkg, enginesData); err != nil {
			return err
		}
		dep.CrossBoundary[index].InstallerType = recipePkg.InstallerType
		if dep.CrossBoundary[index].Reference == "" {
			dep.CrossBoundary[index].Reference = recipePkg.Reference
		}
		if dep.CrossBoundary[index].PackageType == "" {
			dep.CrossBoundary[index].PackageType = recipePkg.PackageType
		}
	}
	return nil
}

func (i *Core) dependencyResolverGetDepsByEngine(engineInfo *enginesApi.EngineInfo,
	enginesData enginesDataMap, params *installParams) error {
	engineParams := &enginesapi.EngineParams{
		RecipePkgs:          enginesData[engineInfo.Name].recipePkgs,
		Manifest:            params.manifest,
		StreamAwareManifest: params.streamAwareManifest,
		RemoteFiles:         remoteFilesForEngineName(engineInfo.Name, params),
		EngineOps:           params.engineOptions,
		ConfDir:             params.slconfDir,
		LocalPkgs:           params.localPkgs,
	}
	setSettingsInEngineParams(engineInfo.Name, engineParams, params.userRecipe)
	deps, err := engineInfo.API.GetDependencies(engineParams)
	if err != nil {
		return err
	}

	for index := range deps {
		if err := i.dependencyResolverExpand(&deps[index], params, enginesData); err != nil {
			return err
		}
		data := enginesData[engineInfo.Name]
		data.dependencies = append(data.dependencies, deps[index])
		enginesData[engineInfo.Name] = data
	}
	return nil
}

// dependencyResolver
//
// Purpose:
//   - validation-specific dependency resolver for recipeLockValidation phase 2
//   - unlike install-oriented dependency preparation, this resolver must preserve
//     dependency constraint shape instead of collapsing everything to the
//     currently selected latest version
//
// Inputs:
//   - params *installParams
//   - uses params.pkgsByEngine as the initial work set
//   - uses params.manifest, params.userRecipe, params.engineOptions, remote
//     files, and other existing install parameters needed by engine
//     GetDependencies(...)
//
// Output:
//   - []metadata.Dependency describing the complete dependency set needed for
//     validation
//   - returned dependencies must preserve the version/constraint semantics that
//     came from engine dependency data and cross-boundary edges
//
// High-level behavior:
//   - similar to buildDependencyGraph, but dedicated to validation input
//   - call engine GetDependencies(...) for the current engine work items
//   - collect the returned dependencies
//   - inspect CrossBoundary dependencies and expand the work set as needed
//   - continue until no new engine work items are discovered
//   - a queue / iterative expansion model is expected; implementation does not
//     need to copy the exact `for !allSynced {}` structure from
//     buildDependencyGraph
//
// Critical semantic difference from buildDependencyGraph:
//   - do not resolve cross-boundary dependency versions through
//     metadata.SearchManifestPackage(...) just to pick a concrete latest version
//   - preserve the original dependency requirement shape whenever possible, e.g.:
//   - `~`
//   - `>=... <...`
//   - exact prerelease
//   - exact release
//
// Cross-boundary package enrichment rules:
//   - determine the target installer type for each cross-boundary dependency
//   - if userRecipe explicitly provides an override for that package, reuse the
//     recipe installer/reference/version data as appropriate
//   - otherwise, determine installer/type metadata from manifest first
//   - if manifest does not contain the package, fall back to params.pkgTypes
//   - in all cases, do not replace a permissive version constraint with a
//     chosen latest concrete version
//
// Termination / completeness:
//   - the resolver shall build the full dependency list for the given
//     installParams input
//   - stop only when all newly discovered cross-boundary dependencies have been
//     expanded
//
// Non-goals:
//   - no installation
//   - no lock generation
//   - no package state mutation
//   - no preference for "latest" when validation only needs the allowed
//     dependency constraint
func (i *Core) dependencyResolver(params *installParams) ([]metadata.Dependency, error) {
	enginesData := make(enginesDataMap)
	for engine, recipePkgs := range params.pkgsByEngine {
		enginesData[engine] = engineData{
			engine:       engine,
			recipePkgs:   slices.Clone(recipePkgs),
			sync:         false,
			dependencies: []metadata.Dependency{},
		}
	}

	for {
		engine := dependencyResolverNextUnsyncedEngine(enginesData)
		if engine == "" {
			break
		}
		recipePkgCountBefore := len(enginesData[engine].recipePkgs)

		engineInfo, err := i.engineManager.GetEngines(engine, params.manifest)
		if err != nil {
			return nil, err
		}
		if len(engineInfo) == 0 {
			return nil, fmt.Errorf("engine %s is not found", engine)
		}
		if err := i.dependencyResolverGetDepsByEngine(&engineInfo[0], enginesData, params); err != nil {
			return nil, err
		}

		data := enginesData[engine]
		data.sync = len(data.recipePkgs) == recipePkgCountBefore
		enginesData[engine] = data
	}

	enginesDeps := metadata.EnginesDepsMap{}
	for _, data := range enginesData {
		for _, dep := range data.dependencies {
			addDependency(dep, enginesDeps)
		}
	}

	deps := make([]metadata.Dependency, 0)
	for _, engineDeps := range enginesDeps {
		deps = append(deps, engineDeps...)
	}
	return deps, nil
}
