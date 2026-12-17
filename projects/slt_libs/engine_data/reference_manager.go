/*******************************************************************************
 * @file
 * @brief Construction of installer-specific references from release-stream metadata.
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

//Package engine_data implementation
package engine_data

import (
	"strings"

	"slt/slt_core/metadata"
)

// BuildStreamAwareIndex returns package ids that are release-stream aware: any manifest
// row for the id has a non-empty sltPropertyMap.releaseStream value.
func BuildStreamAwareIndex(manifest []metadata.Package) map[string]bool {
	index := make(map[string]bool)
	for _, pkg := range manifest {
		if stream, ok := pkg.SltPropertyMap[metadata.ReleaseStreamKey]; ok {
			if strings.TrimSpace(stream) != "" {
				index[pkg.Id] = true
			}
		}
	}
	return index
}

// ResolveRecipePackageReleaseStream sets transient ReleaseStream on a recipe package
// when global relStream is in effect. Marks ReleaseStreamResolved so repeated
// GetDependencies calls skip re-evaluation.
func ResolveRecipePackageReleaseStream(pkg *metadata.RecipePackage, streamAwareIndex map[string]bool, relStream string) {
	if pkg == nil || pkg.ReleaseStreamResolved {
		return
	}
	pkg.ReleaseStreamResolved = true
	if pkg.Escape {
		pkg.ReleaseStream = ""
		return
	}
	if streamAwareIndex != nil && streamAwareIndex[pkg.Id] {
		pkg.ReleaseStream = relStream
		return
	}
	pkg.ReleaseStream = ""
}

// CreateEngineReference builds the ref string passed to engine dependencies.
// For Conan (and non-archive apack engines), when transient ReleaseStream is set,
// the channel in the ref is overwritten.
func CreateEngineReference(engine string, pkg metadata.RecipePackage) string {
	if !usesConanRefFormat(engine, pkg) {
		if pkg.Reference != "" {
			return pkg.Reference
		}
		return pkg.MakeRef()
	}
	if strings.TrimSpace(pkg.ReleaseStream) == "" {
		if pkg.Reference != "" {
			return pkg.Reference
		}
		return pkg.MakeRef()
	}
	refPkg := conanRefPackageForStream(pkg)
	refPkg.Channel = pkg.ReleaseStream
	refPkg.Reference = ""
	return refPkg.MakeRef()
}

func usesConanRefFormat(engine string, pkg metadata.RecipePackage) bool {
	if pkg.InstallerType == metadata.ArchiveEngine || engine == metadata.ArchiveEngine {
		return false
	}
	return true
}

func conanRefPackageForStream(pkg metadata.RecipePackage) metadata.RecipePackage {
	if pkg.Reference == "" {
		return pkg
	}
	parsed, err := metadata.MakeReсipeFromRef(pkg.Reference)
	if err != nil {
		return pkg
	}
	refPkg := *parsed
	refPkg.PreRelease = refPkg.PreRelease || pkg.PreRelease
	refPkg.Force = refPkg.Force || pkg.Force
	refPkg.Escape = refPkg.Escape || pkg.Escape
	if pkg.PackageType != "" {
		refPkg.PackageType = pkg.PackageType
	}
	if pkg.InstallerType != "" {
		refPkg.InstallerType = pkg.InstallerType
	}
	refPkg.ReleaseStream = pkg.ReleaseStream
	return refPkg
}
