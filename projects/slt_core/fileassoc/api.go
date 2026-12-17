/*******************************************************************************
 * @file
 * @brief The package file association manager interface.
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

//Package fileassoc implementation
package fileassoc

import (
	"runtime"

	"slt/slt_core/metadata"
	"slt/slt_libs/apack"
	"slt/slt_libs/util"
)

// FileAssocManagerAPI is the surface used by commands (install / uninstall /
// installation set and delete). It is mocked in tests; FileAssocManager is the
// concrete implementation.
//
// An apack declares file associations in its "association" list. The manager
// registers them at user level, and records what it created on the
// LocalPackage (FileAssociations) so they can be removed later without the
// apack.json.
type FileAssocManagerAPI interface {
	/**
	 * UpdateInstalled registers file associations for newly installed packages.
	 * Mutations are made on installedPkgs (new records) and on localPkgs (records
	 * removed from the version that previously owned the associations).
	 *
	 * @param installedPkgs packages included in the completed installation
	 * @param localPkgs all packages recorded in the active installation before this install
	 * @return On success, return nil; on failure, return an aggregated error.
	 */
	UpdateInstalled(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error

	/**
	 * RemoveAndUpdate removes associations of packages being uninstalled and
	 * re-registers them for the newest remaining version of the same package.
	 *
	 * @param refs installation references for packages being removed
	 * @param localPkgs all packages recorded in the active installation
	 * @return On success, return nil; on failure, return an aggregated error.
	 */
	RemoveAndUpdate(refs []string, localPkgs []metadata.LocalPackage) error

	/**
	 * Reconcile removes associations of the deactivated installation and
	 * registers those of the installation becoming active.
	 *
	 * @param previousPkgs packages from the installation being deactivated
	 * @param activePkgs packages from the installation becoming active
	 * @return On success, return nil; on failure, return a combined error.
	 */
	Reconcile(previousPkgs []metadata.LocalPackage, activePkgs []metadata.LocalPackage) error
}

// FileAssocManager implements FileAssocManagerAPI.
type FileAssocManager struct {
	apack apack.ApackAPI
	util  util.UtilAPI
	reg   registrar
}

// NewFileAssocManagerAPI constructs a FileAssocManager for the current OS.
func NewFileAssocManagerAPI(apackAPI apack.ApackAPI, utilAPI util.UtilAPI) FileAssocManagerAPI {
	return &FileAssocManager{
		apack: apackAPI,
		util:  utilAPI,
		reg:   newRegistrar(runtime.GOOS),
	}
}

var _ FileAssocManagerAPI = (*FileAssocManager)(nil)
