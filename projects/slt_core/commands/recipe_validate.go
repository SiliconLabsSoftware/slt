/*******************************************************************************
 * @file
 * @brief Validation of recipe packages and installer-specific properties.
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
	"strings"

	"slt/slt_core/metadata"
)

// validateRecipePackage applies per-package recipe rules after parse.
// Call from ReadRecipeContent (and any future recipe-construction path) so all
// recipe flows share one gate. Supported installers come from config key
// "engines" (see supportedRecipeEngines).
//
// Structure (version, installer type, then installer-specific properties) is
// intentional: tomorrow Archive may deny escape/channel/user here without
// reshaping parse.
func (context *Core) validateRecipePackage(pkg *metadata.RecipePackage) error {
	if pkg == nil {
		return fmt.Errorf("package is required")
	}
	if err := context.util.ValidateVersionAgainstSltSpec(pkg.Version); err != nil {
		return fmt.Errorf("package %q: %s", pkg.Id, err)
	}
	allowedEngines, err := context.supportedRecipeEngines()
	if err != nil {
		return err
	}
	if err := validateRecipeInstallerType(pkg, allowedEngines); err != nil {
		return err
	}
	return validateRecipeInstallerProperties(pkg)
}

// supportedRecipeEngines returns configured engine names from util config key "engines"
// (space-separated, e.g. "archive conan").
func (context *Core) supportedRecipeEngines() ([]string, error) {
	enginesStr, err := context.util.GetConfigVal("engines")
	if err != nil {
		return nil, fmt.Errorf("failed to get engines from config: %w", err)
	}
	engines := strings.Fields(enginesStr)
	if len(engines) == 0 {
		return nil, fmt.Errorf("engines config is empty")
	}
	return engines, nil
}

// validateRecipeInstallerType allows unset installer, or an engine listed in config.
func validateRecipeInstallerType(pkg *metadata.RecipePackage, allowed []string) error {
	if pkg.InstallerType == "" {
		return nil
	}
	for _, engine := range allowed {
		if pkg.InstallerType == engine {
			return nil
		}
	}
	return fmt.Errorf("package %q: unsupported installer %q (allowed: %s)",
		pkg.Id, pkg.InstallerType, strings.Join(allowed, ", "))
}

// validateRecipeInstallerProperties dispatches Conan- vs Archive-specific rules.
// Unset installer skips property checks until resolution (lint/install) knows the type.
func validateRecipeInstallerProperties(pkg *metadata.RecipePackage) error {
	switch pkg.InstallerType {
	case metadata.ArchiveEngine:
		return validateArchiveRecipePackage(pkg)
	case metadata.ConanEngine:
		return validateConanRecipePackage(pkg)
	default:
		return nil
	}
}

// validateArchiveRecipePackage holds Archive-only recipe property rules.
// Future: reject Conan-only fields such as escape, channel, user when set.
func validateArchiveRecipePackage(_ *metadata.RecipePackage) error {
	return nil
}

// validateConanRecipePackage holds Conan-only recipe property rules (none yet).
func validateConanRecipePackage(_ *metadata.RecipePackage) error {
	return nil
}
