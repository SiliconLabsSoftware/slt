/*******************************************************************************
 * @file
 * @brief Verification and construction of locked recipe manifests.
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
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/engine_data"
	"slt/slt_libs/util"
)

const addArchiveRemotesSetting = "add-archive-remotes"

// lockSchemaVersionV2 is the install-generated lock schema version target for use case #14.
const lockSchemaVersionV2 = 2

// verifyLock validates a sibling lock recipe before install:
// - every Conan package must have a non-empty ref (whitespace-only is missing; no format parsing)
// - if any Conan package is present, [engine].conan-repos must be non-empty
func verifyLock(lockRecipe *metadata.Recipe) error {
	if lockRecipe == nil {
		return fmt.Errorf("verify lock: lock recipe is nil")
	}
	hasConan := false
	for _, pkg := range lockRecipe.Packages {
		if !strings.EqualFold(pkg.InstallerType, metadata.ConanEngine) {
			continue
		}
		hasConan = true
		if strings.TrimSpace(pkg.Reference) == "" {
			return fmt.Errorf("verify lock: package %s/%s is missing ref", pkg.Id, pkg.Version)
		}
	}
	if hasConan && len(lockRecipe.ConanRepos) == 0 {
		return fmt.Errorf("verify lock: remotes are not specified for Conan pkgs")
	}
	return nil
}

// buildLockManifest builds a lock-manifest from archive packages listed in the
// lock recipe by looking up each id/version in the generic manifest.
// Missing packages fail the entire operation. Duplicate id/version entries are skipped.
func buildLockManifest(lockRecipe *metadata.Recipe, genericManifest []metadata.Package) ([]metadata.Package, error) {
	if lockRecipe == nil {
		return nil, fmt.Errorf("build lock manifest: lock recipe is nil")
	}

	result := make([]metadata.Package, 0)
	seen := make(map[string]struct{})
	for _, pkg := range lockRecipe.Packages {
		if !strings.EqualFold(pkg.InstallerType, metadata.ArchiveEngine) {
			continue
		}
		key := pkg.Id + "\x00" + pkg.Version
		if _, ok := seen[key]; ok {
			continue
		}
		manifestPkg, err := metadata.SearchManifestPackage(genericManifest, pkg.Id, pkg.ManifestSearchVersion(), pkg.ManifestSearchAllowPrerelease())
		if err != nil {
			return nil, fmt.Errorf("build lock manifest: %w", err)
		}
		seen[key] = struct{}{}
		result = append(result, manifestPkg)
	}
	return result, nil
}

// collectLockRefsByEngine groups non-empty lock package refs by installer/engine
// (engine key lowercased), preserving lock package order within each engine.
// Archive packages are skipped — they are constrained via lock-manifest, not --deps.
func collectLockRefsByEngine(lockRecipe *metadata.Recipe) map[string][]engine_data.ConanDeps {
	result := make(map[string][]engine_data.ConanDeps)
	if lockRecipe == nil {
		return result
	}
	for _, pkg := range lockRecipe.Packages {
		if pkg.InstallerType == "" || strings.EqualFold(pkg.InstallerType, metadata.ArchiveEngine) {
			continue
		}
		ref := strings.TrimSpace(pkg.Reference)
		if ref == "" {
			continue
		}
		engine := strings.ToLower(pkg.InstallerType)
		result[engine] = append(result[engine], engine_data.ConanDeps{Ref: ref, Child: pkg.PackageType})
	}
	return result
}

func defaultCoreLockFilePath(recipeFile string) string {
	return util.DeriveLockFilePath(recipeFile)
}

// resolveLockSchemaVersionForInstall applies the shared install lock schema version write rule:
// previous < 2 → 2; previous >= 2 → leave unchanged.
// Missing previous (0) is treated as schema 0 (so a newly created lock becomes 2).
func resolveLockSchemaVersionForInstall(previousVersion int) int {
	if previousVersion < lockSchemaVersionV2 {
		return lockSchemaVersionV2
	}
	return previousVersion
}

func buildLockRecipe(userRecipe *metadata.Recipe, lockPackages []metadata.RecipePackage) *metadata.Recipe {
	recipe := &metadata.Recipe{
		Packages: slices.Clone(lockPackages),
	}
	if userRecipe != nil {
		recipe.Version = userRecipe.Version
		recipe.ConanRepos = slices.Clone(userRecipe.ConanRepos)
		if shouldAddArchiveRemotesToGeneratedLock(userRecipe) {
			recipe.ArchiveRepos = slices.Clone(userRecipe.ArchiveRepos)
		}
		// Lock files must not carry [settings] / [*.settings].
		// Archive-remotes gating still reads userRecipe.Settings above.
	}
	return recipe
}

func shouldAddArchiveRemotesToGeneratedLock(recipe *metadata.Recipe) bool {
	if recipe == nil || recipe.Settings == nil {
		return false
	}
	return recipe.Settings[addArchiveRemotesSetting] == "true"
}

func recipePackageFromInstalledPackage(localPkg metadata.LocalPackage, userRecipe *metadata.Recipe) metadata.RecipePackage {
	recipePkg := metadata.RecipePackage{
		Id:            localPkg.Id,
		Version:       localPkg.Version,
		InstallerType: localPkg.InstallerType,
		PackageType:   localPkg.PackageType,
		Reference:     localPkg.Reference,
	}
	if userRecipe != nil {
		userRecipePkg := userRecipe.FindPackage(localPkg.Id, localPkg.Version)
		if userRecipePkg != nil && userRecipePkg.Force {
			recipePkg.Force = true
		}
	}
	return recipePkg
}

func buildInstalledLockPackages(installedPkgs []metadata.LocalPackage, userRecipe *metadata.Recipe) []metadata.RecipePackage {
	lockPkgs := make([]metadata.RecipePackage, 0, len(installedPkgs))
	for _, localPkg := range installedPkgs {
		lockPkgs = append(lockPkgs, recipePackageFromInstalledPackage(localPkg, userRecipe))
	}
	return lockPkgs
}

func (context *Core) populateMissingLockRecipeRemotes(recipe *metadata.Recipe, manifest []metadata.Package,
	lockPackages []metadata.RecipePackage) []error {
	if recipe == nil || len(lockPackages) == 0 {
		return nil
	}

	engines := make([]string, 0)
	seen := make(map[string]struct{})
	for _, pkg := range lockPackages {
		if pkg.InstallerType == "" {
			continue
		}
		if _, ok := seen[pkg.InstallerType]; ok {
			continue
		}
		seen[pkg.InstallerType] = struct{}{}
		engines = append(engines, pkg.InstallerType)
	}

	var errs []error
	for _, engine := range engines {
		if engine == metadata.ArchiveEngine && !shouldAddArchiveRemotesToGeneratedLock(recipe) {
			continue
		}
		if getRemotes(engine, recipe) != nil {
			continue
		}
		if context.engineManager == nil {
			errs = append(errs, fmt.Errorf("engine manager is not configured for %s remotes", engine))
			continue
		}

		engineInfo, err := context.engineManager.GetEngines(engine, manifest)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if len(engineInfo) == 0 || engineInfo[0].API == nil {
			errs = append(errs, fmt.Errorf("could not determine engine info for %s", engine))
			continue
		}

		remotes, err := engineInfo[0].API.Remotes()
		if err != nil {
			errs = append(errs, err)
			setRemotes(engine, recipe, []string{})
			continue
		}
		setRemotes(engine, recipe, remotes)
	}

	return errs
}

func setRemotes(engine string, recipe *metadata.Recipe, repos []string) {
	if recipe == nil {
		return
	}

	fieldName := strings.ToUpper(engine[:1]) + engine[1:] + "Repos"
	recipeValue := reflect.ValueOf(recipe).Elem()
	fieldValue := recipeValue.FieldByName(fieldName)
	if !fieldValue.IsValid() || !fieldValue.CanSet() || fieldValue.Type() != reflect.TypeOf([]string{}) {
		return
	}
	fieldValue.Set(reflect.ValueOf(repos))
}

// SaveLockFile writes a .lock file. It is internal to Core and is not part of CoreAPI.
// The caller's recipe is not modified.
func (context *Core) SaveLockFile(fileName string, recipe *metadata.Recipe) error {
	if !strings.EqualFold(filepath.Ext(fileName), ".lock") {
		return fmt.Errorf("SaveLockFile accepts only a .lock file: %s", fileName)
	}
	if recipe == nil {
		return fmt.Errorf("SaveLockFile: recipe is nil")
	}

	copied := *recipe
	copied.Packages = slices.Clone(recipe.Packages)
	for i := range copied.Packages {
		if strings.EqualFold(copied.Packages[i].InstallerType, metadata.ArchiveEngine) {
			copied.Packages[i].Reference = ""
		}
	}
	sort.SliceStable(copied.Packages, func(i, j int) bool {
		if copied.Packages[i].InstallerType != copied.Packages[j].InstallerType {
			return copied.Packages[i].InstallerType < copied.Packages[j].InstallerType
		}
		if copied.Packages[i].Id != copied.Packages[j].Id {
			return copied.Packages[i].Id < copied.Packages[j].Id
		}
		if copied.Packages[i].Version != copied.Packages[j].Version {
			return copied.Packages[i].Version < copied.Packages[j].Version
		}
		return copied.Packages[i].Reference < copied.Packages[j].Reference
	})
	copied.Settings = nil
	copied.EngineSettings = nil

	if !context.system.OSIsNotExist(fileName) {
		if err := context.system.OSRemove(fileName); err != nil {
			return fmt.Errorf("Error while removing existing lock file %s: %w", fileName, err)
		}
	}
	return context.writeRecipeContent(fileName, &copied)
}

func (context *Core) writeLockRecipe(fileName string, recipe *metadata.Recipe) error {
	return context.SaveLockFile(fileName, recipe)
}

func formatLockLocationJSON(lockFileName string) (string, error) {
	data, err := json.MarshalIndent(map[string]any{"lock": lockFileName}, "", " ")
	if err != nil {
		return "", fmt.Errorf("issues converting to json for lock file location: %w", err)
	}
	return string(data), nil
}
