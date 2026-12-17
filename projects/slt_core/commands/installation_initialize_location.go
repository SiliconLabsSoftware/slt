/*******************************************************************************
 * @file
 * @brief Initialization of the installation location confirmation state.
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

// Package commands implementation
package commands

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"slt/slt_libs/settings"
)

const simplicityInstallerToolID = "simplicity-installer"

// InstallationInitializeLocationConfirmation initializes a missing
// location_confirmed value from the pre-existing Simplicity Installer tools
// registration.
func (context *Core) InstallationInitializeLocationConfirmation() error {
	globalSltDir := context.util.GlobalSltDir()

	unlock, err := context.lockCoreFn()
	if err != nil {
		return err
	}
	defer unlock()

	section, defined, err := settings.InspectInstallations(globalSltDir)
	if err != nil {
		return fmt.Errorf("inspect installation location setting: %w", err)
	}
	if defined && section.LocationConfirmedDefined() {
		logger.Log(
			"installation location confirmation: using explicit location_confirmed=%t; directory popup will be %s",
			section.LocationConfirmed,
			installationLocationPopupState(section.LocationConfirmed),
		)
		return nil
	}

	confirmed, reason := context.simplicityInstallerRegistration(globalSltDir)
	if err := settings.InitializeInstallationsLocationConfirmed(globalSltDir, globalSltDir, confirmed); err != nil {
		return fmt.Errorf("initialize installation location setting: %w", err)
	}
	logger.Log(
		"installation location confirmation: initialized location_confirmed=%t; directory popup will be %s; reason: %s",
		confirmed,
		installationLocationPopupState(confirmed),
		reason,
	)
	return nil
}

func installationLocationPopupState(confirmed bool) string {
	if confirmed {
		return "hidden"
	}
	return "shown"
}

// simplicityInstallerRegistration reads shared discovery state without
// modifying it and returns the classification reason for diagnostics.
func (context *Core) simplicityInstallerRegistration(globalSltDir string) (bool, string) {
	toolsPath := filepath.Join(filepath.Dir(globalSltDir), "tools.json")
	data, err := context.system.OSReadFile(toolsPath)
	if err != nil {
		return false, fmt.Sprintf("tools registry %q could not be read: %v", toolsPath, err)
	}
	var tools metadata.ToolsPackagesMap
	if err := json.Unmarshal(data, &tools); err != nil {
		return false, fmt.Sprintf("tools registry %q is malformed: %v", toolsPath, err)
	}
	entries := tools[simplicityInstallerToolID]
	if len(entries) == 0 {
		return false, fmt.Sprintf("tools registry %q has no %q entry", toolsPath, simplicityInstallerToolID)
	}
	return true, fmt.Sprintf("tools registry %q has a pre-existing %q entry", toolsPath, simplicityInstallerToolID)
}
