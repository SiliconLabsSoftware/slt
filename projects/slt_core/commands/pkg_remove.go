/*******************************************************************************
 * @file
 * @brief Matching and removal of package entries from recipes.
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
	"strings"

	"slt/slt_core/metadata"
)

// PkgRemove removes matching dependencies from a recipe, runs PkgLint, then the
// same sibling-lock backup + install path as UpdateRecipe / PkgAdd.
// See release-stream-dev.md § "slt pkg remove".
func (context *Core) PkgRemove(args Args) (string, error) {
	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}
	if fileName == "" {
		return "", fmt.Errorf("recipe file path is required")
	}

	refStr, err := extractOption(args, metadata.ArgRef, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgRef], refStr, metadata.ArgRef)
	}
	if strings.TrimSpace(refStr) == "" {
		return "", fmt.Errorf("package reference is required")
	}

	fileName, err = context.util.NormalizeLockRecipePath(fileName)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(filepath.Ext(fileName), ".lock") {
		return "", fmt.Errorf("pkg remove does not accept a .lock file: %s", fileName)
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

	engineOptions, err := createEngineOptions(args)
	if err != nil {
		return "", err
	}

	pkgRef, err := metadata.MakeRef(refStr)
	if err != nil {
		return "", fmt.Errorf("invalid package reference %q: %w", refStr, err)
	}
	if strings.TrimSpace(pkgRef.Id) == "" {
		return "", fmt.Errorf("package id is required")
	}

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

	remaining, removed := removeMatchingRecipePackages(recipe.Packages, pkgRef.Id, strings.TrimSpace(pkgRef.Version))
	if removed == 0 {
		if strings.TrimSpace(pkgRef.Version) == "" {
			return "", fmt.Errorf("package %q not found in recipe", pkgRef.Id)
		}
		return "", fmt.Errorf("package %q version %q not found in recipe", pkgRef.Id, pkgRef.Version)
	}
	if len(remaining) == 0 {
		return "", fmt.Errorf("Recipe: no dependencies are defined")
	}

	recipeBak := fileName + recipeBackupSuffix
	didRecipeBackup := false
	if !force {
		if context.util.FileExists(recipeBak) {
			if err := context.system.OSRemove(recipeBak); err != nil {
				return "", fmt.Errorf("failed to remove existing recipe backup %s: %w", recipeBak, err)
			}
		}
		context.progressInfo.ReportProgess(fmt.Sprintf("Backing up recipe file: %s -> %s", fileName, recipeBak))
		if err := context.system.OSRename(fileName, recipeBak); err != nil {
			return "", fmt.Errorf("failed to back up recipe file %s: %w", fileName, err)
		}
		didRecipeBackup = true
	}

	recipe.Packages = remaining
	if err := context.SaveRecipeFile(fileName, recipe); err != nil {
		if didRecipeBackup {
			_ = context.restoreRecipeFromBackup(fileName, recipeBak)
		}
		return "", fmt.Errorf("failed to save recipe after remove: %w", err)
	}

	lintReport, lintErr := context.PkgLint(Args{
		metadata.ArgFileName:   fileName,
		metadata.ArgForce:      force,
		metadata.ArgJsonOutput: isJSON,
	})
	if lintErr != nil {
		if didRecipeBackup {
			if restoreErr := context.restoreRecipeFromBackup(fileName, recipeBak); restoreErr != nil {
				return formatUpdateLintBlock(lintReport), fmt.Errorf("%w; %v", lintErr, restoreErr)
			}
			rollbackMsg := fmt.Sprintf("Restored recipe from %s after lint failure", recipeBak)
			context.progressInfo.ReportProgess(rollbackMsg)
			block := formatUpdateLintBlock(lintReport)
			if block == "" {
				return rollbackMsg, lintErr
			}
			return block + "\n" + rollbackMsg, lintErr
		}
		return formatUpdateLintBlock(lintReport), lintErr
	}
	emitUpdateLintReport(context, lintReport)

	if didRecipeBackup {
		if err := context.system.OSRemove(recipeBak); err != nil {
			return "", fmt.Errorf("lint succeeded but failed to remove recipe backup %s: %w", recipeBak, err)
		}
	}

	return context.backupSiblingLockAndInstall(fileName, recipe, isJSON, &engineOptions)
}

// removeMatchingRecipePackages drops recipe entries whose id matches, and whose
// version matches when version is non-empty (exact string). Omitted version
// removes every entry for that id.
func removeMatchingRecipePackages(pkgs []metadata.RecipePackage, id, version string) ([]metadata.RecipePackage, int) {
	remaining := make([]metadata.RecipePackage, 0, len(pkgs))
	removed := 0
	for _, pkg := range pkgs {
		if pkg.Id != id {
			remaining = append(remaining, pkg)
			continue
		}
		if version != "" && pkg.Version != version {
			remaining = append(remaining, pkg)
			continue
		}
		removed++
	}
	return remaining, removed
}
