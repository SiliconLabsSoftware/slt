/*******************************************************************************
 * @file
 * @brief Comparison of resolved recipe updates against installed packages without applying changes.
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
	"path/filepath"
	"sort"
	"strings"

	"slt/slt_core/metadata"
)

// UpdateRecipeDryRun implements use case #5: early gates + lint (same rules as
// UpdateRecipe / --force), resolve to the latest dependency graph, compare
// against local.json (matching resolved targets by ref/channel when already
// installed), and return a #10-style dry-run diff. Does not delete locks or
// install packages.
func (context *Core) UpdateRecipeDryRun(args Args) (string, error) {
	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}
	if fileName == "" {
		return "", fmt.Errorf("recipe file path is required")
	}

	fileName, err = context.util.NormalizeLockRecipePath(fileName)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(filepath.Ext(fileName), ".lock") {
		return "", fmt.Errorf("recipe update does not accept a .lock file: %s", fileName)
	}
	if !context.util.FileExists(fileName) {
		return "", fmt.Errorf("recipe file does not exist: %s", fileName)
	}

	isJSON, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgJsonOutput], isJSON, metadata.ArgJsonOutput)
	}

	force, err := extractOption(args, metadata.ArgForce, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgForce], force, metadata.ArgForce)
	}

	// Match #4 / install: forward CLI-resolved checkUpdates (do not force true).
	argsCopy := Args{}
	for k, v := range args {
		argsCopy[k] = v
	}
	argsCopy[metadata.ArgFileName] = fileName

	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	recipe, err := context.ReadRecipeFile(fileName)
	if err != nil {
		return "", err
	}
	if err := validateRecipeEarlyGates(recipe, RecipeGateUpdate); err != nil {
		return "", err
	}

	lintReport, lintErr := context.PkgLint(Args{
		metadata.ArgFileName:   fileName,
		metadata.ArgForce:      force,
		metadata.ArgJsonOutput: isJSON,
	})
	if lintErr != nil {
		return formatUpdateLintBlock(lintReport), lintErr
	}
	emitUpdateLintReport(context, lintReport)

	inputs, err := context.prepareLockCreateInputs(argsCopy)
	if err != nil {
		return "", err
	}
	setReleaseStreamInEngineOptions(&inputs.engineOpts, recipe)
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

	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return "", fmt.Errorf("UpdateRecipeDryRun: read local packages: %w", err)
	}

	baseline := buildUpdateDryRunBaseline(resolution.lockPackages, localPkgs)
	diff := buildLockUpdateDiff(baseline, resolution.lockPackages)
	return formatLockUpdateDryRunOutput(diff, inputs.isJSON)
}

func enginesFromResolvedPackages(pkgs []metadata.RecipePackage) []string {
	seen := make(map[string]struct{}, len(pkgs))
	for _, pkg := range pkgs {
		if pkg.InstallerType == "" {
			continue
		}
		seen[pkg.InstallerType] = struct{}{}
	}
	engineNames := make([]string, 0, len(seen))
	for engine := range seen {
		engineNames = append(engineNames, engine)
	}
	sort.Strings(engineNames)
	return engineNames
}

// buildUpdateDryRunBaseline builds the dry-run "from" set for update --dry-run.
// When the resolved target (id/version/channel/ref) is already registered in
// local.json, that entry is used so the diff shows unchanged — matching real
// update, which skips reinstall for packages already on disk.
func buildUpdateDryRunBaseline(resolved []metadata.RecipePackage, locals []metadata.LocalPackage) []metadata.RecipePackage {
	byKey := make(map[lockPackageIdentity]metadata.RecipePackage, len(locals))
	byID := make(map[string]metadata.RecipePackage, len(locals))
	for _, pkg := range locals {
		rp := recipePackageFromLocalPackage(pkg)
		key := lockPackageKey(rp)
		byKey[key] = rp
		byID[pkg.Id] = rp
	}

	baseline := make([]metadata.RecipePackage, 0, len(resolved))
	for _, resolvedPkg := range resolved {
		if local, ok := findLocalMatchingResolvedTarget(resolvedPkg, locals); ok {
			baseline = append(baseline, recipePackageFromLocalPackage(local))
			continue
		}
		key := lockPackageKey(resolvedPkg)
		if inst, ok := byKey[key]; ok {
			baseline = append(baseline, inst)
			continue
		}
		if inst, ok := byID[resolvedPkg.Id]; ok {
			baseline = append(baseline, inst)
		}
	}
	return baseline
}

// findLocalMatchingResolvedTarget reports whether local.json already contains
// the dependency-resolution target (same archive id/version or Conan coordinates).
func findLocalMatchingResolvedTarget(resolved metadata.RecipePackage, locals []metadata.LocalPackage) (metadata.LocalPackage, bool) {
	if resolved.InstallerType == metadata.ArchiveEngine {
		for _, local := range locals {
			if local.Id == resolved.Id &&
				local.Version == resolved.Version &&
				strings.EqualFold(local.InstallerType, resolved.InstallerType) {
				return local, true
			}
		}
		return metadata.LocalPackage{}, false
	}

	target, ok := conanCoordinatesFromPackageRef(resolved)
	if !ok {
		return metadata.LocalPackage{}, false
	}
	for _, local := range locals {
		if local.Id != target.id || !strings.EqualFold(local.InstallerType, resolved.InstallerType) {
			continue
		}
		localCoords, lok := conanCoordinatesFromPackageRef(metadata.RecipePackage{
			Id:            local.Id,
			Version:       local.Version,
			InstallerType: local.InstallerType,
			Reference:     local.Reference,
		})
		if !lok {
			continue
		}
		if localCoords.matches(target) {
			return local, true
		}
	}
	return metadata.LocalPackage{}, false
}

type conanDryRunCoordinates struct {
	id      string
	version string
	user    string
	channel string
}

func (c conanDryRunCoordinates) matches(other conanDryRunCoordinates) bool {
	return c.id == other.id &&
		c.version == other.version &&
		c.user == other.user &&
		c.channel == other.channel
}

func conanCoordinatesFromPackageRef(pkg metadata.RecipePackage) (conanDryRunCoordinates, bool) {
	ref := strings.TrimSpace(pkg.Reference)
	if ref == "" {
		if pkg.Id == "" || pkg.Version == "" {
			return conanDryRunCoordinates{}, false
		}
		return conanDryRunCoordinates{
			id:      pkg.Id,
			version: pkg.Version,
			user:    pkg.User,
			channel: pkg.Channel,
		}, true
	}
	if idx := strings.Index(ref, "#"); idx != -1 {
		ref = ref[:idx]
	}
	parsed, err := metadata.MakeReсipeFromRef(ref)
	if err != nil {
		return conanDryRunCoordinates{}, false
	}
	user := parsed.User
	if user == "" && parsed.Channel != "" {
		user = metadata.DefaultConanUser
	}
	return conanDryRunCoordinates{
		id:      parsed.Id,
		version: parsed.Version,
		user:    user,
		channel: parsed.Channel,
	}, parsed.Id != "" && parsed.Version != ""
}

// buildInstalledBaselineForResolved builds the dry-run "from" set: only packages
// that appear in the resolved graph, with versions taken from the installed set.
// This avoids treating unrelated installed packages as removals.
func buildInstalledBaselineForResolved(resolved []metadata.RecipePackage, installed []metadata.LocalPackage) []metadata.RecipePackage {
	byKey := make(map[lockPackageIdentity]metadata.RecipePackage, len(installed))
	byID := make(map[string]metadata.RecipePackage, len(installed))
	for _, pkg := range installed {
		rp := recipePackageFromLocalPackage(pkg)
		key := lockPackageKey(rp)
		byKey[key] = rp
		byID[pkg.Id] = rp
	}

	baseline := make([]metadata.RecipePackage, 0, len(resolved))
	for _, resolvedPkg := range resolved {
		key := lockPackageKey(resolvedPkg)
		if inst, ok := byKey[key]; ok {
			baseline = append(baseline, inst)
			continue
		}
		if inst, ok := byID[resolvedPkg.Id]; ok {
			baseline = append(baseline, inst)
		}
	}
	return baseline
}

func recipePackageFromLocalPackage(pkg metadata.LocalPackage) metadata.RecipePackage {
	reference := pkg.Reference
	if pkg.InstallerType == metadata.ArchiveEngine {
		reference = ""
	}
	return metadata.RecipePackage{
		Id:            pkg.Id,
		Version:       pkg.Version,
		InstallerType: pkg.InstallerType,
		PackageType:   pkg.PackageType,
		Reference:     reference,
	}
}
