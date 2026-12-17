/*******************************************************************************
 * @file
 * @brief Regeneration of recipe lockfiles and reporting of dependency changes.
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
	"sort"
	"strings"

	"slt/slt_core/metadata"
)

type lockUpdateInputs struct {
	lockCreateInputs
	lockExists  bool
	isDryRun    bool
	currentLock *metadata.Recipe
}

func (context *Core) prepareLockUpdatePaths(args Args) (*lockUpdatePaths, error) {
	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}

	fileName, err = context.util.NormalizeLockRecipePath(fileName)
	if err != nil {
		return nil, err
	}

	lockFileName, err := extractOption(args, metadata.ArgLockfile, "")
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgLockfile], lockFileName, metadata.ArgLockfile)
	}

	output := lockFileName
	if output == "" {
		output = context.util.DeriveLockFilePath(fileName)
	} else {
		output, err = context.util.NormalizeAbsolutePath(output)
		if err != nil {
			return nil, err
		}
	}

	lockExists := context.util.FileExists(output)

	isJSON, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgJsonOutput], isJSON, metadata.ArgJsonOutput)
	}

	isDryRun, err := extractOption(args, metadata.ArgDryRun, false)
	if err != nil {
		return nil, wrongTypeWarning(args[metadata.ArgDryRun], isDryRun, metadata.ArgDryRun)
	}
	if isDryRun && !lockExists {
		return nil, fmt.Errorf("File not found: %s", output)
	}

	return &lockUpdatePaths{
		fileName:   fileName,
		output:     output,
		lockExists: lockExists,
		isJSON:     isJSON,
		isDryRun:   isDryRun,
	}, nil
}

type lockUpdatePaths struct {
	fileName   string
	output     string
	lockExists bool
	isJSON     bool
	isDryRun   bool
}

func (context *Core) prepareLockUpdateInputs(args Args) (*lockUpdateInputs, error) {
	paths, err := context.prepareLockUpdatePaths(args)
	if err != nil {
		return nil, err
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
		return nil, fmt.Errorf("could not read manifest: %w", err)
	}

	pkgsByEngine, userRecipe, err := context.readRecipeToMap(paths.fileName, manifest, true)
	if err != nil {
		return nil, err
	}

	if err := context.setRemotesInEngineOptions(&engineOpts, userRecipe); err != nil {
		return nil, fmt.Errorf("lock update: prepareRemotes error: %w", err)
	}
	setReleaseStreamInEngineOptions(&engineOpts, userRecipe)

	var currentLock *metadata.Recipe
	if paths.isDryRun {
		currentLock, err = context.ReadRecipeFile(paths.output)
		if err != nil {
			return nil, err
		}
	}

	return &lockUpdateInputs{
		lockCreateInputs: lockCreateInputs{
			fileName:     paths.fileName,
			output:       paths.output,
			isJSON:       paths.isJSON,
			manifest:     manifest,
			userRecipe:   userRecipe,
			pkgsByEngine: pkgsByEngine,
			engineOpts:   engineOpts,
		},
		lockExists:  paths.lockExists,
		isDryRun:    paths.isDryRun,
		currentLock: currentLock,
	}, nil
}

// LockUpdate is the Core entrypoint for `slt lock update`.
func (context *Core) LockUpdate(args Args) (string, error) {
	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	inputs, err := context.prepareLockUpdateInputs(args)
	if err != nil {
		return "", err
	}
	if context.isCancelled.Load() {
		return "", metadata.ErrCancelled
	}

	resolution, err := context.resolveLockCreate(&inputs.lockCreateInputs)
	if err != nil {
		return "", err
	}
	if context.isCancelled.Load() {
		return "", metadata.ErrCancelled
	}

	if inputs.isDryRun {
		diff := buildLockUpdateReferenceDiff(inputs.currentLock.Packages, resolution.lockPackages)
		return formatLockUpdateDryRunOutput(diff, inputs.isJSON)
	}

	if err := context.writeResolvedLock(&inputs.lockCreateInputs, resolution); err != nil {
		return "", err
	}

	return formatLockUpdateOutput(inputs.output, inputs.isJSON, inputs.lockExists)
}

func formatLockUpdateOutput(lockFileName string, isJSON bool, lockExists bool) (string, error) {
	if isJSON {
		return formatLockLocationJSON(lockFileName)
	}
	if lockExists {
		return fmt.Sprintf("Lock file updated: %s", lockFileName), nil
	}
	return fmt.Sprintf("Lock file created: %s", lockFileName), nil
}

type lockUpdateDiff struct {
	PackageChanges    []lockPackageChange    `json:"packageChanges"`
	UnchangedPackages []lockUnchangedPackage `json:"unchangedPackages"`
}

type lockPackageChange struct {
	ID   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
}

type lockUnchangedPackage struct {
	ID        string `json:"id"`
	Version   string `json:"version"`
	Reference string `json:"reference,omitempty"`
}

type lockPackageIdentity struct {
	ID            string
	InstallerType string
}

func buildLockUpdateDiff(currentLock, resolvedLock []metadata.RecipePackage) lockUpdateDiff {
	return buildLockUpdateDiffWithReferenceComparison(currentLock, resolvedLock, false)
}

func buildLockUpdateReferenceDiff(currentLock, resolvedLock []metadata.RecipePackage) lockUpdateDiff {
	return buildLockUpdateDiffWithReferenceComparison(currentLock, resolvedLock, true)
}

func buildLockUpdateDiffWithReferenceComparison(
	currentLock, resolvedLock []metadata.RecipePackage,
	compareReferences bool,
) lockUpdateDiff {
	currentByKey := map[lockPackageIdentity]metadata.RecipePackage{}
	for _, pkg := range currentLock {
		currentByKey[lockPackageKey(pkg)] = pkg
	}

	resolvedByKey := map[lockPackageIdentity]metadata.RecipePackage{}
	for _, pkg := range resolvedLock {
		resolvedByKey[lockPackageKey(pkg)] = pkg
	}

	keys := make([]lockPackageIdentity, 0, len(currentByKey)+len(resolvedByKey))
	seen := make(map[lockPackageIdentity]struct{}, len(currentByKey)+len(resolvedByKey))
	for key := range currentByKey {
		keys = append(keys, key)
		seen[key] = struct{}{}
	}
	for key := range resolvedByKey {
		if _, ok := seen[key]; ok {
			continue
		}
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		left := lockPackageSortValue(currentByKey, resolvedByKey, keys[i])
		right := lockPackageSortValue(currentByKey, resolvedByKey, keys[j])
		if left.Id != right.Id {
			return left.Id < right.Id
		}
		if left.InstallerType != right.InstallerType {
			return left.InstallerType < right.InstallerType
		}
		return left.PackageType < right.PackageType
	})

	diff := lockUpdateDiff{
		PackageChanges:    []lockPackageChange{},
		UnchangedPackages: []lockUnchangedPackage{},
	}
	for _, key := range keys {
		currentPkg, hasCurrent := currentByKey[key]
		resolvedPkg, hasResolved := resolvedByKey[key]

		switch {
		case hasCurrent && hasResolved && lockPackagesAreUnchangedForDiff(currentPkg, resolvedPkg, compareReferences):
			diff.UnchangedPackages = append(diff.UnchangedPackages, lockUnchangedPackage{
				ID:        resolvedPkg.Id,
				Version:   resolvedPkg.Version,
				Reference: resolvedPkg.Reference,
			})
		case hasCurrent && hasResolved:
			fromVal, toVal := lockPackageChangeValues(&currentPkg, &resolvedPkg)
			diff.PackageChanges = append(diff.PackageChanges, lockPackageChange{
				ID:   resolvedPkg.Id,
				From: fromVal,
				To:   toVal,
			})
		case hasCurrent:
			diff.PackageChanges = append(diff.PackageChanges, lockPackageChange{
				ID:   currentPkg.Id,
				From: lockPackageValue(&currentPkg),
				To:   "",
			})
		case hasResolved:
			diff.PackageChanges = append(diff.PackageChanges, lockPackageChange{
				ID:   resolvedPkg.Id,
				From: "",
				To:   lockPackageValue(&resolvedPkg),
			})
		}
	}

	return diff
}

func formatLockUpdateDryRunOutput(diff lockUpdateDiff, isJSON bool) (string, error) {
	if isJSON {
		data, err := json.MarshalIndent(diff, "", " ")
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	var sb strings.Builder
	sb.WriteString("Package Changes:\n\n")
	if len(diff.PackageChanges) == 0 {
		sb.WriteString("none\n")
	} else {
		for _, change := range diff.PackageChanges {
			sb.WriteString(fmt.Sprintf("%s %s → %s\n", change.ID, change.From, change.To))
		}
	}

	sb.WriteString("\nUnchanged Packages:\n\n")
	if len(diff.UnchangedPackages) == 0 {
		sb.WriteString("none")
	} else {
		for i, pkg := range diff.UnchangedPackages {
			sb.WriteString(fmt.Sprintf("%s %s", pkg.ID, lockUnchangedPackageValue(pkg)))
			if i < len(diff.UnchangedPackages)-1 {
				sb.WriteString("\n")
			}
		}
	}

	return sb.String(), nil
}

func lockPackageKey(pkg metadata.RecipePackage) lockPackageIdentity {
	return lockPackageIdentity{
		ID:            pkg.Id,
		InstallerType: pkg.InstallerType,
	}
}

func lockPackageSortValue(currentByKey map[lockPackageIdentity]metadata.RecipePackage,
	resolvedByKey map[lockPackageIdentity]metadata.RecipePackage, key lockPackageIdentity) metadata.RecipePackage {
	if pkg, ok := resolvedByKey[key]; ok {
		return pkg
	}
	return currentByKey[key]
}

func lockPackageValue(pkg *metadata.RecipePackage) string {
	if pkg == nil {
		return ""
	}
	if pkg.Version != "" {
		return pkg.Version
	}
	return pkg.Reference
}

func lockPackageChangeValues(currentPkg, resolvedPkg *metadata.RecipePackage) (string, string) {
	if currentPkg != nil && resolvedPkg != nil &&
		currentPkg.Version == resolvedPkg.Version &&
		currentPkg.Reference != resolvedPkg.Reference {
		return lockPackageReferenceValue(currentPkg), lockPackageReferenceValue(resolvedPkg)
	}
	return lockPackageValue(currentPkg), lockPackageValue(resolvedPkg)
}

func lockPackageReferenceValue(pkg *metadata.RecipePackage) string {
	if pkg == nil {
		return ""
	}
	if pkg.Reference != "" {
		return pkg.Reference
	}
	return pkg.Version
}

func lockUnchangedPackageValue(pkg lockUnchangedPackage) string {
	if pkg.Version != "" {
		return pkg.Version
	}
	return pkg.Reference
}

func lockPackagesAreUnchanged(currentPkg, resolvedPkg metadata.RecipePackage) bool {
	return currentPkg.Id == resolvedPkg.Id && lockPackageValue(&currentPkg) == lockPackageValue(&resolvedPkg)
}

func lockPackagesAreUnchangedForDiff(
	currentPkg, resolvedPkg metadata.RecipePackage,
	compareReferences bool,
) bool {
	if !compareReferences {
		return lockPackagesAreUnchanged(currentPkg, resolvedPkg)
	}
	return currentPkg.Id == resolvedPkg.Id &&
		currentPkg.Version == resolvedPkg.Version &&
		currentPkg.Reference == resolvedPkg.Reference
}
