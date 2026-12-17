/*******************************************************************************
 * @file
 * @brief Reconciliation of file associations during package changes.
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

//Package commands implementation
package commands

import (
	"errors"

	"slt/slt_core/metadata"
)

// The fileAssoc* helpers wrap Core.fileAssocManager. They are no-ops when the
// manager is not configured, so Core values built without it keep working.

// fileAssocUpdateInstalled registers file associations for newly installed packages.
func (context *Core) fileAssocUpdateInstalled(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	if context.fileAssocManager == nil {
		return nil
	}
	context.progressInfo.ReportProgess("Updating file associations...")
	return context.fileAssocManager.UpdateInstalled(installedPkgs, localPkgs)
}

// fileAssocRemoveAndUpdate removes associations of packages being uninstalled.
func (context *Core) fileAssocRemoveAndUpdate(refs []string, localPkgs []metadata.LocalPackage) error {
	if context.fileAssocManager == nil {
		return nil
	}
	context.progressInfo.ReportProgess("Removing file associations...")
	return context.fileAssocManager.RemoveAndUpdate(refs, localPkgs)
}

// fileAssocReconcile moves associations between installations.
func (context *Core) fileAssocReconcile(previousPkgs []metadata.LocalPackage, activePkgs []metadata.LocalPackage) error {
	if context.fileAssocManager == nil {
		return nil
	}
	return context.fileAssocManager.Reconcile(previousPkgs, activePkgs)
}

// joinFirstOrBoth returns the single non-nil error as is, so callers keep
// matching it, and joins them only when both failed.
func joinFirstOrBoth(first, second error) error {
	switch {
	case first == nil:
		return second
	case second == nil:
		return first
	default:
		return errors.Join(first, second)
	}
}
