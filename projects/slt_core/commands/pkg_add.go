/*******************************************************************************
 * @file
 * @brief Recipe package insertion, installer validation, and rollback.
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

const recipeBackupSuffix = ".bak"

// PkgAdd adds one dependency to a recipe, runs PkgLint, then the same sibling-lock
// backup + install path as UpdateRecipe. See release-stream-dev.md § "slt pkg add".
func (context *Core) PkgAdd(args Args) (string, error) {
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
		return "", fmt.Errorf("pkg add does not accept a .lock file: %s", fileName)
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

	escape, err := extractOption(args, metadata.ArgEscape, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgEscape], escape, metadata.ArgEscape)
	}

	engine, err := extractOption(args, metadata.ArgEngine, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgEngine], engine, metadata.ArgEngine)
	}
	engine = strings.TrimSpace(engine)
	if engine != "" {
		if err := validatePkgAddEngine(engine); err != nil {
			return "", err
		}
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
	version := strings.TrimSpace(pkgRef.Version)
	if version == "" {
		version = "~"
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

	for _, existing := range recipe.Packages {
		if existing.Id == pkgRef.Id {
			return "", fmt.Errorf("package %q already exists in recipe", pkgRef.Id)
		}
	}

	newPkg := metadata.RecipePackage{
		Id:            pkgRef.Id,
		Version:       version,
		InstallerType: engine,
		Escape:        escape,
	}
	if err := context.validateRecipePackage(&newPkg); err != nil {
		return "", err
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
		// Rename moved the live recipe aside; write the edited recipe to fileName.
		// On lint failure we restore from .bak.
	}

	recipe.Packages = append(recipe.Packages, newPkg)
	if err := context.SaveRecipeFile(fileName, recipe); err != nil {
		if didRecipeBackup {
			_ = context.restoreRecipeFromBackup(fileName, recipeBak)
		}
		return "", fmt.Errorf("failed to save recipe after add: %w", err)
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

func validatePkgAddEngine(engine string) error {
	switch engine {
	case metadata.ArchiveEngine, metadata.ConanEngine:
		return nil
	default:
		return fmt.Errorf("invalid --engine %q (allowed: %s, %s)", engine, metadata.ArchiveEngine, metadata.ConanEngine)
	}
}

// restoreRecipeFromBackup renames recipeBak back to fileName (after removing a
// failed edited recipe at fileName if present).
func (context *Core) restoreRecipeFromBackup(fileName, recipeBak string) error {
	context.progressInfo.ReportProgess(fmt.Sprintf("Restoring recipe file: %s <- %s", fileName, recipeBak))
	if context.util.FileExists(fileName) {
		if err := context.system.OSRemove(fileName); err != nil {
			return fmt.Errorf("failed to remove recipe file %s before restore: %w", fileName, err)
		}
	}
	if err := context.system.OSRename(recipeBak, fileName); err != nil {
		return fmt.Errorf("failed to restore recipe file from %s: %w", recipeBak, err)
	}
	return nil
}
