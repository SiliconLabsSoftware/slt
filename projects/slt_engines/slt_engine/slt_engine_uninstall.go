/*******************************************************************************
 * @file
 * @brief Removal of packages and cleanup of archive installation directories.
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

//Package sltengine implementation
package sltengine

import (
	"errors"
	"fmt"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
	"strings"

	// Import with alias
	"golang.org/x/exp/slices"
)

// UninstallPackages func
func (context *SltEngine) UninstallPackages(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
	if _, err := context.configureArchiveCache(); err != nil {
		return nil, err
	}

	var uninstalled []metadata.LocalPackage
	var issues strings.Builder
	var err error

	localPkgs := params.LocalPkgs
	if localPkgs == nil {
		if localPkgs, err = context.util.ReadLocals(); err != nil {
			return nil, fmt.Errorf("error reading local packages: %w", err)
		}
	}

	for _, ref := range params.Refs {
		if context.isCancelled.Load() {
			break
		}
		vals := strings.Split(ref, "/")
		if len(vals) == 0 || vals[0] == "" {
			return nil, fmt.Errorf("invalid ref: %s", ref)
		}

		pId := vals[0]
		var pVersion string
		if len(vals) > 1 {
			pVersion = vals[1]
		}
		idx := -1
		var localPkg *metadata.LocalPackage
		if pVersion != "" {
			idx = slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Id == pId && p.Version == pVersion })
		} else {
			idx = slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Id == pId })
		}
		if idx != -1 {
			localPkg = &localPkgs[idx]
		}

		wLocal, err := context.wing.UninstallPackage(pId, pVersion, params.IncludeDeps, params.Force)
		if err != nil {
			logger.LogError("WING uninstall error for %s: %s", ref, err)
			if localPkg != nil {
				err := context.tryAnotherUninstall(localPkg)
				if err == nil {
					uninstalled = append(uninstalled, *localPkg)
				} else {
					issues.WriteString(fmt.Sprintf("%v\n", err))
				}
			} else {
				issues.WriteString(fmt.Sprintf("failed to uninstall %s: %v\n", ref, err))
			}
		} else {
			uninstalled = append(uninstalled, metadata.LocalPackage{
				Package: metadata.Package{
					Id:            wLocal.Id,
					Version:       wLocal.Version,
					InstallerType: metadata.ArchiveEngine,
					Label:         wLocal.Name,
					Tags:          wLocal.Tags,
					PackageType:   localPkg.PackageType,
				},
				Path:      wLocal.InstallPath,
				Overwrite: wLocal.ForceClean,
				Content:   wLocal.Content,
			})
		}
	}

	if issues.Len() != 0 {
		return uninstalled, errors.New(issues.String())
	} else {
		return uninstalled, nil
	}
}

func (context *SltEngine) tryAnotherUninstall(localPkg *metadata.LocalPackage) error {
	if localPkg != nil {
		if !context.system.OSIsNotExist(localPkg.DownloadFile) {
			if err := context.system.OSRemove(localPkg.DownloadFile); err != nil {
				return fmt.Errorf("error removing file %s: %w", localPkg.DownloadFile, err)
			}
		}
		if !context.system.OSIsNotExist(localPkg.Path) {
			if err := context.system.OSRemoveAll(localPkg.Path); err != nil {
				return fmt.Errorf("error removing folder %s: %w", localPkg.Path, err)
			}
		}
	}
	return nil
}
