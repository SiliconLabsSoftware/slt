/*******************************************************************************
 * @file
 * @brief Enumeration and latest-version selection of locally installed archive packages.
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

//Package sltengine implementation
package sltengine

import (
	"fmt"
	"sort"

	"slt/slt_core/metadata"
)

// GetInstalledPackages returns the latest installed archive package per id from local.json.
func (context *SltEngine) GetInstalledPackages() ([]metadata.LocalPackage, error) {
	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return nil, fmt.Errorf("sltEngine: GetInstalledPackages: %w", err)
	}

	archivePkgs := make([]metadata.LocalPackage, 0, len(localPkgs))
	for _, pkg := range localPkgs {
		if pkg.PackageType == metadata.PackageTypeSystem {
			continue
		}
		if pkg.InstallerType != metadata.ArchiveEngine {
			continue
		}
		archivePkgs = append(archivePkgs, pkg)
	}

	return latestLocalPackagesPerID(archivePkgs)
}

// latestLocalPackagesPerID keeps one entry per package id — the highest version.
func latestLocalPackagesPerID(pkgs []metadata.LocalPackage) ([]metadata.LocalPackage, error) {
	if len(pkgs) == 0 {
		return []metadata.LocalPackage{}, nil
	}

	sorted := append([]metadata.LocalPackage{}, pkgs...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Id == sorted[j].Id {
			return sorted[i].Version < sorted[j].Version
		}
		return sorted[i].Id < sorted[j].Id
	})

	ret := make([]metadata.LocalPackage, 0, len(sorted))
	var best *metadata.LocalPackage
	for i := range sorted {
		cur := &sorted[i]
		if best == nil {
			best = cur
			continue
		}
		if cur.Id != best.Id {
			ret = append(ret, *best)
			best = cur
			continue
		}
		bestVer, err := metadata.PkgSemVer(best.Version, best.InstallerType)
		if err != nil {
			return nil, fmt.Errorf("sltEngine: GetInstalledPackages: error getting version for %s, version: %s; %w", best.Id, best.Version, err)
		}
		curVer, err := metadata.PkgSemVer(cur.Version, cur.InstallerType)
		if err != nil {
			return nil, fmt.Errorf("sltEngine: GetInstalledPackages: error getting version for %s, version: %s; %w", cur.Id, cur.Version, err)
		}
		if curVer.Compare(bestVer) > 0 {
			best = cur
		}
	}
	if best != nil {
		ret = append(ret, *best)
	}
	return ret, nil
}
