/*******************************************************************************
 * @file
 * @brief Dependency resolution and serialization for new recipe lockfiles.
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

//Package commands implementation
package commands

import (
	"fmt"
	"slices"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
)

type lockCreateInputs struct {
	fileName     string
	output       string
	isJSON       bool
	manifest     []metadata.Package
	userRecipe   *metadata.Recipe
	pkgsByEngine pkgsByEngineMap
	engineOpts   enginesapi.EngineOptions
}

type lockCreateResolution struct {
	dependencies []metadata.Dependency
	lockPackages []metadata.RecipePackage
}

// LockCreate is the Core entrypoint for `slt lock create`.
// The implementation is added incrementally; the initial CLI work wires the
// command surface and tests before the resolve-only lock generation flow lands.
func (context *Core) LockCreate(args Args) (string, error) {
	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	inputs, err := context.prepareLockCreateInputs(args)
	if err != nil {
		return "", err
	}
	if context.isCancelled.Load() {
		return "", metadata.ErrCancelled
	}

	resolution, err := context.resolveLockCreate(inputs)
	if err != nil {
		return "", err
	}
	if context.isCancelled.Load() {
		return "", metadata.ErrCancelled
	}

	if err := context.writeResolvedLock(inputs, resolution); err != nil {
		return "", err
	}

	return formatLockCreateOutput(inputs.output, inputs.isJSON)
}

func (context *Core) writeResolvedLock(inputs *lockCreateInputs, resolution *lockCreateResolution) error {
	context.progressInfo.ReportProgess("Writing lock file...")
	lockRecipe := buildLockRecipe(inputs.userRecipe, resolution.lockPackages)
	// lock create / lock update always write schema version 2 (do not copy recipe version).
	lockRecipe.Version = lockSchemaVersionV2
	if remoteErrs := context.populateMissingLockRecipeRemotes(lockRecipe, inputs.manifest, resolution.lockPackages); len(remoteErrs) > 0 {
		return remoteErrs[0]
	}
	return context.writeLockRecipe(inputs.output, lockRecipe)
}

func (context *Core) prepareLockCreateInputs(args Args) (*lockCreateInputs, error) {
	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}
	if fileName == "" {
		return nil, fmt.Errorf("%s parameter is required", metadata.ArgFileName)
	}
	fileName, err = context.util.NormalizeAbsolutePath(fileName)
	if err != nil {
		return nil, err
	}

	output, err := extractOption(args, metadata.ArgOutput, "")
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgOutput], output, metadata.ArgOutput)
	}
	if output == "" {
		output = context.util.DeriveLockFilePath(fileName)
	} else {
		output, err = context.util.NormalizeAbsolutePath(output)
		if err != nil {
			return nil, err
		}
	}

	isJSON, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgJsonOutput], isJSON, metadata.ArgJsonOutput)
	}

	engineOpts, err := createEngineOptions(args)
	if err != nil {
		return nil, err
	}

	resolveFn := context.readManifestFn
	if resolveFn == nil {
		resolveFn = context.readManifest
	}
	manifest, err := resolveFn(nil, "")
	if err != nil {
		return nil, fmt.Errorf("could not read manifest: %v", err)
	}

	pkgsByEngine, userRecipe, err := context.readRecipeToMap(fileName, manifest, true)
	if err != nil {
		return nil, err
	}

	if err := context.setRemotesInEngineOptions(&engineOpts, userRecipe); err != nil {
		return nil, fmt.Errorf("lock create: prepareRemotes error: %w", err)
	}
	setReleaseStreamInEngineOptions(&engineOpts, userRecipe)

	isOffline, err := extractOption(args, metadata.ArgOffline, false)
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgOffline], isOffline, metadata.ArgOffline)
	}
	if isOffline {
		if engineOpts.Options == nil {
			engineOpts.Options = make(map[string]any)
		}
		engineOpts.Options["offline"] = true
		engineOpts.Options[enginesapi.EngineOptionsCheckUpdates] = false
		engineOpts.Options[enginesapi.EngineOptionsUpdate] = false
	}

	return &lockCreateInputs{
		fileName:     fileName,
		output:       output,
		isJSON:       isJSON,
		manifest:     manifest,
		userRecipe:   userRecipe,
		pkgsByEngine: pkgsByEngine,
		engineOpts:   engineOpts,
	}, nil
}

func buildLockCreateResolution(deps []metadata.Dependency) *lockCreateResolution {
	lockPkgs := make([]metadata.RecipePackage, 0, len(deps))
	for _, dep := range deps {
		lockPkgs = append(lockPkgs, recipePackageFromResolvedDependency(dep))
	}

	return &lockCreateResolution{
		dependencies: slices.Clone(deps),
		lockPackages: lockPkgs,
	}
}

func recipePackageFromResolvedDependency(dep metadata.Dependency) metadata.RecipePackage {
	reference := dep.Reference
	if dep.InstallerType == metadata.ArchiveEngine {
		reference = ""
	}
	return metadata.RecipePackage{
		Id:            dep.Id,
		Version:       dep.Version,
		Force:         dep.Force,
		InstallerType: dep.InstallerType,
		PackageType:   dep.PackageType,
		Reference:     reference,
	}
}

func (context *Core) resolveLockCreate(inputs *lockCreateInputs) (*lockCreateResolution, error) {
	params := &installParams{
		pkgsByEngine:  inputs.pkgsByEngine,
		manifest:      inputs.manifest,
		userRecipe:    inputs.userRecipe,
		engineOptions: &inputs.engineOpts,
	}

	resolveFn := context.splitIntoDependentRefsFn
	if resolveFn == nil {
		resolveFn = context.splitIntoDependentRefs
	}

	enginesDepsMap, err := resolveFn(params)
	if err != nil {
		return nil, fmt.Errorf("could not compute dependencies: %v", err)
	}

	resolution := buildLockCreateResolution(flattenLockCreateDependencies(enginesDepsMap))
	if err := context.enrichLockPackagesPackageTypes(resolution.lockPackages); err != nil {
		return nil, err
	}
	return resolution, nil
}

// enrichLockPackagesPackageTypes fills empty PackageType values from the
// packages_types.json asset (same source install uses via setPackagesTypes).
// Already-set types are left unchanged. Asset load is skipped when every
// package already has a type.
func (context *Core) enrichLockPackagesPackageTypes(pkgs []metadata.RecipePackage) error {
	if !lockPackagesNeedPackageTypeEnrichment(pkgs) {
		return nil
	}
	pkgTypes, err := context.readPkgTypesFromAssets()
	if err != nil {
		return fmt.Errorf("could not enrich lock package types: %w", err)
	}
	fillMissingLockPackageTypesFromAssets(pkgs, pkgTypes)
	return nil
}

func lockPackagesNeedPackageTypeEnrichment(pkgs []metadata.RecipePackage) bool {
	for _, pkg := range pkgs {
		if pkg.PackageType == "" {
			return true
		}
	}
	return false
}

// fillMissingLockPackageTypesFromAssets sets PackageType from pkgTypes for
// packages that still have an empty type. Lookup is by package id only.
func fillMissingLockPackageTypesFromAssets(pkgs []metadata.RecipePackage, pkgTypes []metadata.PkgTypes) {
	for i := range pkgs {
		if pkgs[i].PackageType != "" {
			continue
		}
		if packageType := dependencyResolverPkgTypeByID(pkgs[i].Id, pkgTypes); packageType != "" {
			pkgs[i].PackageType = packageType
		}
	}
}

// flattenLockCreateDependencies concatenates every engine's dependencies into one list.
// Order is not significant: SaveLockFile sorts the lock packages before writing.
func flattenLockCreateDependencies(enginesDepsMap metadata.EnginesDepsMap) []metadata.Dependency {
	deps := make([]metadata.Dependency, 0)
	for _, engineDeps := range enginesDepsMap {
		deps = append(deps, engineDeps...)
	}
	return deps
}

func formatLockCreateOutput(lockFileName string, isJSON bool) (string, error) {
	if isJSON {
		return formatLockLocationJSON(lockFileName)
	}
	return fmt.Sprintf("Lock file created: %s", lockFileName), nil
}
