/*******************************************************************************
 * @file
 * @brief The shortcut manager interface and constructor.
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

//Package shortcuts implementation
package shortcuts

import (
	"slt/slt_core/metadata"
	"slt/slt_libs/util"
)

// ShortcutsManagerAPI is the surface used by commands (install / uninstall).
// It is mocked in tests; ShortcutsManager is the concrete implementation.
type ShortcutsManagerAPI interface {
	/**
	 * UpdateInstalledShortcuts creates or updates OS shortcuts for newly installed packages.
	 *
	 * @param installedPkgs packages included in the completed installation
	 * @param localPkgs all packages recorded in the active installation
	 * @return On success, return nil; on failure, return an aggregated error.
	 */
	UpdateInstalledShortcuts(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error

	/**
	 * RemoveAndUpdateShortcuts removes shortcuts for uninstalled packages and
	 * restores eligible shortcuts from prior package versions.
	 *
	 * @param refs installation references for packages being removed
	 * @param localPkgs all packages recorded in the active installation
	 * @return On success, return nil; on failure, return an aggregated error.
	 */
	RemoveAndUpdateShortcuts(refs []string, localPkgs []metadata.LocalPackage) error

	/**
	* GetPackageShortcuts extracts typed shortcut configuration matching an OS tag prefix.
	*
	* @param pkg package whose tags are inspected
	* Example of Tags in the package:
	*      "shortcut:darwin=zap.app;zap.app/Contents/Resources/icon.icns|userAppDir",
	*       "shortcut:linux=zap;zap.png|userLocalAppDir_silabsFolder",
	*       "shortcut:windows=zap.exe|startMenu"
	* @param tagPrefix OS-specific shortcut tag prefix, e.g. shortcut:windows
	* @return On success, return matching shortcut configurations;
	* on failure, return nil.
	 */
	GetPackageShortcuts(pkg *metadata.LocalPackage, tagPrefix string) []metadata.PackageShortcutConfig

	/**
	 * PostRemoveShortcuts performs OS-specific work after shortcuts are removed.
	 *
	 * @param localPkgs packages recorded in the active installation
	 * @return On success, return nil; on failure, return an error.
	 */
	PostRemoveShortcuts(localPkgs []metadata.LocalPackage) error

	/**
	 * PostCreateShortcuts performs OS-specific work after shortcuts are created.
	 *
	 * @param localPkgs packages recorded in the active installation
	 * @return On success, return nil; on failure, return an error.
	 */
	PostCreateShortcuts(localPkgs []metadata.LocalPackage) error

	/**
	 * ReconcileInstallationShortcuts synchronizes by removing OS launchers/shortcuts
	 * for deactivated installation and adding OS launchers/shortcuts for the active installation.
	 *
	 * @param previousPkgs packages from the installation being deactivated
	 * @param activePkgs packages from the installation becoming active
	 * @return On success, return nil; on failure, return a combined error.
	 */
	ReconcileInstallationShortcuts(previousPkgs []metadata.LocalPackage, activePkgs []metadata.LocalPackage) error
}

// ShortcutsManager implements ShortcutsManagerAPI.
type ShortcutsManager struct {
	system util.SystemAPI
	util   util.UtilAPI
}

// NewShortcutsManagerAPI constructs a ShortcutsManager bound to the given
// system and locals util.
func NewShortcutsManagerAPI(system util.SystemAPI, utilAPI util.UtilAPI) ShortcutsManagerAPI {
	return &ShortcutsManager{
		system: system,
		util:   utilAPI,
	}
}

var _ ShortcutsManagerAPI = (*ShortcutsManager)(nil)
