/*******************************************************************************
 * @file
 * @brief Matching of recipe requirements to locked dependencies.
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
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/util"
)

// Validation requirements
//
// This validation is used by the lock-driven install flow from use case #3.
// The goal is to verify that the on-disk lockfile is still compatible with
// the recipe before install consumes the lock as the source of exact package
// versions.
//
// Inputs:
//   - userRecipe:
//     the direct package requirements declared by the user in pkg.slt
//   - lockRecipe:
//     the exact package set currently stored in pkg.lock
//   - resolvedRecipeDepsProvider:
//     a lazy provider for the dependency graph rooted at the exact direct
//     package versions selected in pkg.lock. This provider is used only when
//     direct recipe-vs-lock validation is not sufficient and transitive
//     dependency justification is required.
//
// Validation is order-independent.
//
// Fields that participate in validation:
//   - Id
//   - Version requirement / exact version semantics
//   - prerelease allowance
//
// Fields that are currently outside this validation contract:
//   - installer type
//   - package type
//   - reference / user / channel
//   - force
//
// High-level rules:
//
//  1. Every direct package declared in userRecipe must be represented in
//     lockRecipe. If a package is present in the recipe but missing from the
//     lockfile, validation fails.
//
// 2. Every package stored in lockRecipe must be justified either:
//
//   - directly by userRecipe, or
//
//   - indirectly by the resolved dependency graph as a transitive dependency
//     required by the exact direct package versions selected in the lock.
//     If a lockfile package is not requested directly by the recipe and is not
//     present in that lock-rooted dependency graph, validation fails.
//
//     3. Version compatibility must be checked using the requirement shape that is
//     available at the comparison point:
//
//   - direct recipe package vs lock package:
//     use the direct recipe requirement
//
//   - extra lock package vs resolved dependency:
//     use the resolved dependency requirement produced from the exact locked
//     direct package versions
//
//     4. Multiple lockfile entries with the same Id are allowed. For direct
//     recipe validation, each direct recipe requirement must match at least one
//     same-Id lockfile entry. Extra same-Id lockfile entries are allowed.
//
// Direct recipe package matching:
//
// When searching for a corresponding package in lock, use only the part that
// is explicitly defined by the recipe requirement.
//   - if recipe contains id only -> search by id
//   - if recipe contains id/version exact -> require exact id/version match
//   - if recipe contains id/version range -> lock version must be within range
//   - if recipe contains id/~X.Y.Z -> lock version must satisfy that tilde
//   - if recipe contains id/~ or no version at all -> lock version can be any
//
// Transitive dependency matching:
//
// A package may be absent from userRecipe but still be valid in lockRecipe if
// it is required transitively by the dependency graph resolved from the exact
// direct package versions already selected in lockRecipe. In that case the
// requirement comes from that lock-rooted dependency graph, not from the direct
// recipe entry list and not from a fresh "today" re-resolution of pkg.slt.
//
// For such transitive packages:
//   - if resolved dependency has no version -> skip version check
//   - if resolved dependency has exact version -> require exact match
//   - exception: for phase 2 only, if both lock and resolved dependency use
//     exact prerelease versions with the same base release (for example
//     `1.2.0-alpha.2` vs `1.2.0-alpha.9`), treat that as valid
//   - if resolved dependency has version range -> lock version must satisfy it
//   - if resolved dependency has `~` -> allow any version
//
// Prerelease semantics:
//   - prerelease is allowed when either:
//   - the direct recipe package has `prerelease = true`, or
//   - the compared requirement version string itself is a prerelease, or
//   - the resolved dependency requirement version string itself is a prerelease
//   - if the direct recipe package or resolved dependency allows prerelease,
//     the lock package may be either prerelease or plain release
//   - this follows Conan matching semantics: prerelease allowance expands the
//     accepted set, but does not require the selected lock version itself to be
//     prerelease
//   - if the lock package is prerelease but the compared requirement does not
//     allow prerelease, validation fails
//   - this rule applies equally to direct recipe validation and transitive
//     dependency validation
//
// Examples:
//
//	direct recipe requirements:
//	- recipe contains `pkgA/1.2.3`
//	  -> lock must contain `pkgA/1.2.3`
//	- recipe contains `pkgA/[>1.0.0 <2.0.0]`
//	  -> lock version must be within `[>1.0.0 <2.0.0]`
//	- recipe contains `pkgA/~6.0.0`
//	  -> lock version must meet `~6.0.0`
//	- recipe contains `pkgA/~`
//	  -> lock version can be any
//	- recipe contains `pkgA` with no version at all
//	  -> lock version can be any
//
//	transitive dependency justification:
//	- recipe contains `pkgA`
//	- dependency resolution says `pkgA` requires `pkgB/[>=2.0.0 <3.0.0]`
//	- lock contains `pkgB/2.4.1`
//	  -> valid, because pkgB is justified by the resolved dependency graph and the lock
//	     version is within range
//	- lock contains `pkgB/3.1.0`
//	  -> invalid, because pkgB is justified transitively but the lock version
//	     does not satisfy the resolved requirement
//
//	multiple lock entries with same Id:
//	- recipe contains `pkgA/[>=1.0.0 <2.0.0]`
//	- lock contains `pkgA/1.2.0` and `pkgA/1.8.0`
//	  -> valid, because the direct recipe requirement has matching lock entries
//	- recipe contains `java21/21.0.5`
//	- lock contains `java21/21.0.5` and `java21/21.0.6`
//	  -> valid, because the direct recipe requirement is represented in lock
//
//	prerelease:
//	- recipe or resolved dependency allows prerelease for `pkgA`
//	- lock contains prerelease `pkgA`
//	  -> valid
//	- phase 2 resolved dependency contains exact prerelease `pkgA/1.2.0-alpha.9`
//	- lock contains exact prerelease `pkgA/1.2.0-alpha.2`
//	  -> valid, because the base release matches and only prerelease suffix differs
//	- recipe contains exact prerelease requirement `pkgA/1.2.3-alpha.1`
//	- lock contains `pkgA/1.2.3-alpha.1`
//	  -> valid
//	- recipe or resolved dependency allows prerelease for `pkgA`
//	- lock contains plain release `pkgA`
//	  -> valid
//	- recipe or resolved dependency does not allow prerelease for `pkgA`
//	- lock contains prerelease `pkgA`
//	  -> invalid
//
// Quick single-line examples:
//   - recipe contains `pkgA/1.2.3` -> lock must contain `pkgA/1.2.3`
//   - recipe contains `pkgA/[>1.0.0 <2.0.0]` -> lock version must be within `[>1.0.0 <2.0.0]`
//   - recipe contains `pkgA/~6.0.0` -> lock version must meet `~6.0.0`
//   - recipe contains `pkgA/~` -> lock version can be any
//   - recipe contains `pkgA` with no version -> lock version can be any
//   - recipe contains `pkgA`, resolved deps contain `pkgB/[>=2.0.0 <3.0.0]`, lock contains `pkgB/2.4.1` -> valid
//   - recipe contains `pkgA`, resolved deps contain `pkgB/[>=2.0.0 <3.0.0]`, lock contains `pkgB/3.1.0` -> invalid
//   - recipe contains `pkgA/[>=1.0.0 <2.0.0]`, lock contains `pkgA/1.2.0` and `pkgA/1.8.0` -> valid
//   - recipe contains `java21/21.0.5`, lock contains `java21/21.0.5` and `java21/21.0.6` -> valid
//   - phase 2 resolved deps contain `pkgA/1.2.0-alpha.9`, lock contains `pkgA/1.2.0-alpha.2` -> valid
//   - recipe contains exact prerelease `pkgA/1.2.3-alpha.1`, lock contains `pkgA/1.2.3-alpha.1` -> valid
//   - recipe allows prerelease for `pkgA`, lock contains plain release `pkgA/6.0.3` -> valid
//   - recipe allows prerelease for `pkgA`, lock contains prerelease `pkgA/6.0.3-alpha` -> valid
//   - recipe does not allow prerelease for `pkgA`, lock contains prerelease `pkgA` -> invalid
//
// Validation flow:
//
// Phase 1: recipe -> lock
//   - validate direct userRecipe package requirements against lockRecipe only
//   - this phase must not call resolvedRecipeDepsProvider
//
// Phase 2: lock -> recipe / resolved deps
//   - when lockRecipe contains packages that are not directly justified by
//     userRecipe, call resolvedRecipeDepsProvider once
//   - resolve from the exact direct package versions already selected in
//     lockRecipe, not from the raw version constraints in userRecipe
//   - reuse the gathered resolved dependency list for all remaining lock
//     packages that need transitive justification
//   - the provider is lazy by design so callers do not have to resolve the
//     full dependency graph when phase 1 already fails or when phase 2 is not
//     needed
//
// Design notes for the future implementation:
//   - userRecipe contains the direct user-declared requirements from pkg.slt
//   - lockRecipe contains the on-disk lockfile entries to validate
//   - resolvedRecipeDepsProvider supplies the transitive dependency graph on
//     demand and should be called at most once per validation
type recipeLockResolvedDepsProvider func() ([]metadata.Dependency, error)

// recipeLockValidation validates recipe-to-lock consistency for lock-driven
// install flows.
func recipeLockValidation(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe,
	resolvedRecipeDepsProvider recipeLockResolvedDepsProvider) error {
	if userRecipe == nil {
		return fmt.Errorf("recipe lock validation: user recipe is nil")
	}
	if lockRecipe == nil {
		return fmt.Errorf("recipe lock validation: lock recipe is nil")
	}

	lockByID := make(map[string][]metadata.RecipePackage, len(lockRecipe.Packages))
	for _, lockPkg := range lockRecipe.Packages {
		lockByID[lockPkg.Id] = append(lockByID[lockPkg.Id], lockPkg)
	}
	directRecipeByID := make(map[string][]metadata.RecipePackage, len(userRecipe.Packages))
	directRecipeIDs := make(map[string]struct{}, len(userRecipe.Packages))
	for _, recipePkg := range userRecipe.Packages {
		directRecipeByID[recipePkg.Id] = append(directRecipeByID[recipePkg.Id], recipePkg)
		directRecipeIDs[recipePkg.Id] = struct{}{}
	}

	// Phase 1: direct recipe -> lock validation.
	processedDirectIDs := make(map[string]struct{}, len(directRecipeByID))
	for _, recipePkg := range userRecipe.Packages {
		if _, ok := processedDirectIDs[recipePkg.Id]; ok {
			continue
		}
		if err := validateDirectRecipeGroup(recipePkg.Id, directRecipeByID[recipePkg.Id], lockByID[recipePkg.Id]); err != nil {
			return err
		}
		processedDirectIDs[recipePkg.Id] = struct{}{}
	}

	needsResolvedDeps := false
	for _, lockPkg := range lockRecipe.Packages {
		if _, ok := directRecipeIDs[lockPkg.Id]; !ok {
			needsResolvedDeps = true
			break
		}
	}
	if !needsResolvedDeps {
		return nil
	}
	if resolvedRecipeDepsProvider == nil {
		return fmt.Errorf("recipe lock validation: resolved dependency provider is nil")
	}

	// Phase 2: extra lock entries -> resolved dependency justification.
	resolvedRecipeDeps, err := resolvedRecipeDepsProvider()
	if err != nil {
		return fmt.Errorf("recipe lock validation: resolve recipe dependencies: %w", err)
	}

	resolvedByID := make(map[string][]metadata.Dependency, len(resolvedRecipeDeps))
	for _, dep := range resolvedRecipeDeps {
		resolvedByID[dep.Id] = append(resolvedByID[dep.Id], dep)
	}

	for _, lockPkg := range lockRecipe.Packages {
		if _, ok := directRecipeIDs[lockPkg.Id]; ok {
			continue
		}

		depMatches := resolvedByID[lockPkg.Id]
		if len(depMatches) == 0 {
			return fmt.Errorf("recipe lock validation: package %q is present in lock but not required by recipe dependencies", lockPkg.Id)
		}
		if !lockPkgMatchesAnyResolvedDependency(lockPkg, depMatches) {
			return fmt.Errorf("recipe lock validation: package %q version %q does not satisfy resolved dependency requirements %v",
				lockPkg.Id, lockPkg.Version, resolvedDependencyConstraints(depMatches))
		}
	}

	return nil
}

func validateDirectRecipeGroup(id string, recipePkgs []metadata.RecipePackage, lockPkgs []metadata.RecipePackage) error {
	if len(lockPkgs) == 0 {
		return fmt.Errorf("recipe lock validation: package %q is present in recipe but missing in lock", id)
	}

	for _, recipePkg := range recipePkgs {
		var firstErr error
		matched := false
		for _, lockPkg := range lockPkgs {
			err := validateRecipeRequirementAgainstLock(recipePkg, lockPkg)
			if err == nil {
				matched = true
				break
			}
			if firstErr == nil {
				firstErr = err
			}
		}
		if !matched {
			return firstErr
		}
	}
	return nil
}

func validateRecipeRequirementAgainstLock(recipePkg metadata.RecipePackage, lockPkg metadata.RecipePackage) error {
	if recipePkg.Id != lockPkg.Id {
		return fmt.Errorf("recipe lock validation: package %q is present in recipe but missing in lock", recipePkg.Id)
	}
	allowPrerelease := recipePkg.PreRelease || requirementRequiresPrerelease(recipePkg.Version)
	if err := validatePrereleaseRequirement(allowPrerelease, recipePkg.Version, lockPkg.Version); err != nil {
		return fmt.Errorf("recipe lock validation: package %q: %w", recipePkg.Id, err)
	}
	if !versionMatchesConstraint(lockPkg.Id, lockPkg.Version, recipePkg.Version, allowPrerelease) {
		return fmt.Errorf("recipe lock validation: package %q version %q does not satisfy recipe requirement %q",
			recipePkg.Id, lockPkg.Version, recipePkg.Version)
	}
	return nil
}

func lockPkgMatchesAnyResolvedDependency(lockPkg metadata.RecipePackage, deps []metadata.Dependency) bool {
	for _, dep := range deps {
		allowPrerelease := requirementRequiresPrerelease(dep.Version)
		if err := validatePrereleaseRequirement(allowPrerelease, dep.Version, lockPkg.Version); err != nil {
			continue
		}
		if versionMatchesConstraint(lockPkg.Id, lockPkg.Version, dep.Version, allowPrerelease) {
			return true
		}
		if exactPrereleaseVersionsShareBase(lockPkg.Version, dep.Version) {
			return true
		}
	}
	return false
}

func resolvedDependencyConstraints(deps []metadata.Dependency) []string {
	constraints := make([]string, 0, len(deps))
	for _, dep := range deps {
		if dep.Version == "" {
			constraints = append(constraints, "<any>")
			continue
		}
		constraints = append(constraints, dep.Version)
	}
	return constraints
}

func versionMatchesConstraint(id string, lockVersion string, requirementVersion string, allowPrerelease bool) bool {
	effectiveRequirementVersion := prereleaseAwareRequirementVersion(requirementVersion, allowPrerelease)
	if effectiveRequirementVersion == "" || effectiveRequirementVersion == "~" {
		return true
	}

	_, err := metadata.SearchManifestPackage([]metadata.Package{
		{
			Id:      id,
			Version: lockVersion,
		},
	}, id, effectiveRequirementVersion, allowPrerelease)
	return err == nil
}

func validatePrereleaseRequirement(requirementRequiresPrerelease bool, requirementVersion string, lockVersion string) error {
	lockIsPrerelease := versionHasPrerelease(lockVersion)
	if !requirementRequiresPrerelease && lockIsPrerelease {
		return fmt.Errorf("lock version %q is prerelease but the requirement %q does not allow prerelease",
			lockVersion, requirementVersion)
	}
	return nil
}

func exactPrereleaseVersionsShareBase(lockVersion string, requirementVersion string) bool {
	if !isExactVersionConstraint(lockVersion) || !isExactVersionConstraint(requirementVersion) {
		return false
	}
	if !versionHasPrerelease(lockVersion) || !versionHasPrerelease(requirementVersion) {
		return false
	}

	lockSemver, err := metadata.PkgSemVer(lockVersion, "")
	if err != nil {
		return false
	}
	requirementSemver, err := metadata.PkgSemVer(requirementVersion, "")
	if err != nil {
		return false
	}

	return lockSemver.Major() == requirementSemver.Major() &&
		lockSemver.Minor() == requirementSemver.Minor() &&
		lockSemver.Patch() == requirementSemver.Patch()
}

func isExactVersionConstraint(version string) bool {
	v := strings.TrimSpace(version)
	if v == "" || v == "~" {
		return false
	}
	if strings.HasPrefix(v, "~") || strings.HasPrefix(v, ">") || strings.HasPrefix(v, "<") {
		return false
	}
	return !strings.Contains(v, " ")
}

func prereleaseAwareRequirementVersion(requirementVersion string, allowPrerelease bool) string {
	return metadata.PrereleaseAwareRequirementVersion(requirementVersion, allowPrerelease)
}

func rewriteComparisonRequirementForPrerelease(requirementVersion string) string {
	return metadata.RewriteComparisonRequirementForPrerelease(requirementVersion)
}

func rewriteTildeRequirementForPrerelease(requirementVersion string) string {
	return metadata.RewriteTildeRequirementForPrerelease(requirementVersion)
}

func convertPlainVersionToPrereleaseRange(version string) (string, bool) {
	return metadata.ConvertPlainVersionToPrereleaseRange(version)
}

func requirementRequiresPrerelease(requirementVersion string) bool {
	v := strings.TrimSpace(requirementVersion)
	if v == "" {
		return false
	}
	if v == "~" {
		return true
	}
	if strings.Contains(v, " - ") {
		return false
	}
	if strings.HasPrefix(v, ">") || strings.HasPrefix(v, "<") {
		for _, part := range strings.Fields(v) {
			part = strings.TrimLeft(part, "<>=")
			if versionHasPrerelease(part) {
				return true
			}
		}
		return false
	}
	if strings.HasPrefix(v, "~") {
		return versionHasPrerelease(strings.TrimPrefix(v, "~"))
	}
	return versionHasPrerelease(v)
}

func versionHasPrerelease(version string) bool {
	v := strings.TrimSpace(version)
	if v == "" {
		return false
	}
	if idx := strings.Index(v, "+"); idx >= 0 {
		v = v[:idx]
	}
	return strings.Contains(v, "-")
}

func (context *Core) recipeValidationDepsProvider(inputs *preparedInstallRecipe,
	engineOptions *enginesapi.EngineOptions) recipeLockResolvedDepsProvider {
	return context.recipeValidationDepsProviderForRoots(inputs, inputs.userRecipe, inputs.pkgsByEngine, engineOptions)
}

func (context *Core) recipeValidationDepsProviderForRoots(inputs *preparedInstallRecipe,
	rootRecipe *metadata.Recipe, rootPkgsByEngine pkgsByEngineMap,
	engineOptions *enginesapi.EngineOptions) recipeLockResolvedDepsProvider {
	var once sync.Once
	var deps []metadata.Dependency
	var err error

	return func() ([]metadata.Dependency, error) {
		once.Do(func() {
			pkgTypes, readErr := context.readPkgTypesFromAssets()
			if readErr != nil {
				err = readErr
				return
			}

			deps, err = context.dependencyResolver(&installParams{
				pkgsByEngine:  rootPkgsByEngine,
				manifest:      inputs.manifest,
				pkgTypes:      pkgTypes,
				userRecipe:    rootRecipe,
				engineOptions: engineOptions,
			})
		})

		return slices.Clone(deps), err
	}
}

func recipeLockValidationRootPackages(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe) []metadata.RecipePackage {
	if userRecipe == nil || lockRecipe == nil {
		return nil
	}

	directIDs := make(map[string]struct{}, len(userRecipe.Packages))
	for _, recipePkg := range userRecipe.Packages {
		directIDs[recipePkg.Id] = struct{}{}
	}

	rootPkgs := make([]metadata.RecipePackage, 0, len(lockRecipe.Packages))
	for _, lockPkg := range lockRecipe.Packages {
		if _, ok := directIDs[lockPkg.Id]; ok {
			rootPkgs = append(rootPkgs, lockPkg)
		}
	}

	return rootPkgs
}

func recipeLockValidationRootRecipe(base *metadata.Recipe, rootPkgs []metadata.RecipePackage) *metadata.Recipe {
	if base == nil {
		return &metadata.Recipe{Packages: slices.Clone(rootPkgs)}
	}

	rootRecipe := *base
	rootRecipe.Packages = slices.Clone(rootPkgs)
	return &rootRecipe
}

func recipeLockValidationPkgsByEngine(pkgs []metadata.RecipePackage) pkgsByEngineMap {
	pkgsByEngine := make(pkgsByEngineMap)
	for _, pkg := range pkgs {
		pkgsByEngine[pkg.InstallerType] = append(pkgsByEngine[pkg.InstallerType], pkg)
	}
	return pkgsByEngine
}

func (context *Core) recipeLockValidationDepsProvider(inputs *preparedInstallRecipe,
	lockRecipe *metadata.Recipe, engineOptions *enginesapi.EngineOptions) recipeLockResolvedDepsProvider {
	rootPkgs := recipeLockValidationRootPackages(inputs.userRecipe, lockRecipe)
	rootRecipe := recipeLockValidationRootRecipe(inputs.userRecipe, rootPkgs)
	return context.recipeValidationDepsProviderForRoots(
		inputs,
		rootRecipe,
		recipeLockValidationPkgsByEngine(rootPkgs),
		engineOptions,
	)
}

// LockValidate validates lock-related test input from the hidden CLI command.
// the requirements:
//
//	the validation preparation logic shall similar how it is done installRecipeWithSiblingLock
//
// if path is to a file - it shall be .slt extension
//
//	if not .slt - return error
//	search for the sibling .lock file in the same folder and run validation for these two files
//	if sibling .lock does not exist - skip
//
// if path is to a folder:
//
//	-scan all the subfolder and root folder
//	- for each found .slt file - find its sibbling .lock file and run validation for it
//	- if sibling .lock does not exist - skip
//	- repeat the same for all the found .slt files
//	- errors, if any must be combined and returned at the end
func (context *Core) LockValidate(path string) error {
	utilAPI := context.util
	if utilAPI == nil {
		utilAPI = util.NewUtilAPI()
	}
	normalizePathFn := utilAPI.NormalizeAbsolutePath
	absPath, err := normalizePathFn(path)
	if err != nil {
		return fmt.Errorf("lock validate: normalize path %q: %w", path, err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("lock validate: stat path %q: %w", absPath, err)
	}

	resolveManifestFn := context.readManifestFn
	if resolveManifestFn == nil {
		resolveManifestFn = context.readManifest
	}
	manifest, err := resolveManifestFn(nil, "")
	if err != nil {
		return err
	}

	if info.IsDir() {
		return context.lockValidateFolder(absPath, manifest)
	}
	if !strings.EqualFold(filepath.Ext(absPath), ".slt") {
		return fmt.Errorf("lock validate: file %q must have .slt extension", absPath)
	}
	return context.lockValidateSiblingPair(absPath, manifest)
}

func (context *Core) lockValidateFolder(root string, manifest []metadata.Package) error {
	var errs []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", path, walkErr))
			return nil
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".slt") {
			return nil
		}
		if err := context.lockValidateSiblingPair(path, manifest); err != nil {
			errs = append(errs, err.Error())
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("lock validate: walk folder %q: %w", root, err)
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}

func (context *Core) lockValidateSiblingPair(recipeFile string, manifest []metadata.Package) error {
	utilAPI := context.util
	if utilAPI == nil {
		utilAPI = util.NewUtilAPI()
	}
	lockFile := utilAPI.DeriveLockFilePath(recipeFile)
	if lockFile == recipeFile || !utilAPI.FileExists(lockFile) {
		return nil
	}
	if err := context.lockValidatePair(recipeFile, lockFile, manifest); err != nil {
		return fmt.Errorf("%s: %w", recipeFile, err)
	}
	return nil
}

func (context *Core) lockValidatePair(recipeFile string, lockFile string, manifest []metadata.Package) error {
	recipeInputs, err := context.prepareInstallRecipe(recipeFile, manifest)
	if err != nil {
		return err
	}
	lockInputs, err := context.prepareInstallRecipe(lockFile, recipeInputs.manifest)
	if err != nil {
		return err
	}

	engineOptions := &enginesapi.EngineOptions{}
	if err := context.setRemotesInEngineOptions(engineOptions, recipeInputs.userRecipe); err != nil {
		return fmt.Errorf("lockValidate: prepareRemotes error: %w", err)
	}

	validateFn := context.recipeLockValidationFn
	if validateFn == nil {
		validateFn = recipeLockValidation
	}

	return validateFn(recipeInputs.userRecipe, lockInputs.userRecipe,
		context.recipeLockValidationDepsProvider(recipeInputs, lockInputs.userRecipe, engineOptions))
}
