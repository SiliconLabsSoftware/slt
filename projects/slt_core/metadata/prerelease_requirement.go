/*******************************************************************************
 * @file
 * @brief Rewriting of version constraints for prerelease-aware manifest searches.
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

//Package metadata implementation
package metadata

import (
	"fmt"
	"strconv"
	"strings"
)

// ManifestSearchVersion returns the version to pass to SearchManifestPackage /
// SearchManifestEngine for this recipe package. With PreRelease set it is the
// prerelease-aware rewrite of Version (see PrereleaseAwareRequirementVersion);
// otherwise it is Version unchanged. The recipe package itself is not modified.
//
// Callers must also pass recipePkg.PreRelease as allowPrerelease so comparison
// forms that cannot encode allowance in the string (">", "<=") still admit
// prerelease candidates.
func (recipePkg *RecipePackage) ManifestSearchVersion() string {
	if recipePkg == nil {
		return ""
	}
	return PrereleaseAwareRequirementVersion(recipePkg.Version, recipePkg.PreRelease)
}

// ManifestSearchAllowPrerelease reports whether manifest search for this recipe
// package should admit prerelease candidates (Conan include_prerelease).
func (recipePkg *RecipePackage) ManifestSearchAllowPrerelease() bool {
	return recipePkg != nil && recipePkg.PreRelease
}

// PrereleaseAwareRequirementVersion rewrites a requirement so SearchManifestPackage
// can apply Conan include_prerelease floors. Combined with allowPrerelease=true on
// the search call, this matches Conan behavior.
//
//	~11.2                 → >=11.2.0-0 <11.3.0-0
//	>=11.2.0 <11.3.0      → >=11.2.0-0 <11.3.0-0
//	11.2.0                → >=11.2.0-0 <11.2.1-0
//	>1.0.0 / <=1.0.0      → unchanged (allowance comes from the search flag)
//
// Empty version and bare "~" are unchanged. A constraint that already names a
// prerelease is unchanged (including authored ~1.2-0).
func PrereleaseAwareRequirementVersion(requirementVersion string, allowPrerelease bool) string {
	v := strings.TrimSpace(requirementVersion)
	if !allowPrerelease || v == "" || v == "~" {
		return v
	}
	if strings.HasPrefix(v, ">") || strings.HasPrefix(v, "<") {
		return rewriteComparisonRequirementForPrerelease(v)
	}
	if strings.HasPrefix(v, "~") {
		return rewriteTildeRequirementForPrerelease(v)
	}
	if versionHasPrereleaseSuffix(v) {
		return v
	}
	if rangeVersion, ok := convertPlainVersionToPrereleaseRange(v); ok {
		return rangeVersion
	}
	return v
}

// RewriteComparisonRequirementForPrerelease lowers comparison bounds that do not
// already name a prerelease. <= and > are left unchanged; callers must pass
// allowPrerelease=true so those forms still admit prerelease candidates.
func RewriteComparisonRequirementForPrerelease(requirementVersion string) string {
	return rewriteComparisonRequirementForPrerelease(requirementVersion)
}

// RewriteTildeRequirementForPrerelease expands a tilde without a prerelease label
// into a comparison range with Conan include_prerelease floors on both bounds.
func RewriteTildeRequirementForPrerelease(requirementVersion string) string {
	return rewriteTildeRequirementForPrerelease(requirementVersion)
}

// ConvertPlainVersionToPrereleaseRange widens a plain MAJOR, MAJOR.MINOR, or
// MAJOR.MINOR.PATCH version into a half-open range with a prerelease floor.
func ConvertPlainVersionToPrereleaseRange(version string) (string, bool) {
	return convertPlainVersionToPrereleaseRange(version)
}

func rewriteComparisonRequirementForPrerelease(requirementVersion string) string {
	parts := strings.Fields(strings.TrimSpace(requirementVersion))
	if len(parts) == 0 {
		return requirementVersion
	}

	rewritten := make([]string, 0, len(parts))
	for _, part := range parts {
		switch {
		case strings.HasPrefix(part, ">="):
			rewritten = append(rewritten, ">="+addPrereleaseFloor(strings.TrimPrefix(part, ">=")))
		case strings.HasPrefix(part, "<"):
			version := strings.TrimPrefix(part, "<")
			if strings.HasPrefix(part, "<=") {
				rewritten = append(rewritten, part)
				continue
			}
			rewritten = append(rewritten, "<"+addPrereleaseFloor(version))
		default:
			rewritten = append(rewritten, part)
		}
	}
	return strings.Join(rewritten, " ")
}

func rewriteTildeRequirementForPrerelease(requirementVersion string) string {
	base := strings.TrimSpace(strings.TrimPrefix(requirementVersion, "~"))
	if base == "" || versionHasPrereleaseSuffix(base) {
		return requirementVersion
	}
	minV, maxV, _, err := sltSearchManifestTildeBounds(base)
	if err != nil {
		return "~" + addPrereleaseFloor(base)
	}
	return fmt.Sprintf(">=%s <%s", addPrereleaseFloor(minV), addPrereleaseFloor(maxV))
}

func convertPlainVersionToPrereleaseRange(version string) (string, bool) {
	if versionHasPrereleaseSuffix(version) {
		return "", false
	}

	parts := strings.Split(strings.TrimSpace(version), ".")
	if len(parts) == 0 || len(parts) > 3 {
		return "", false
	}

	ints := make([]int, len(parts))
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return "", false
		}
		ints[i] = n
	}

	lower := addPrereleaseFloor(version)
	var upper string
	switch len(ints) {
	case 1:
		upper = fmt.Sprintf("%d", ints[0]+1)
	case 2:
		upper = fmt.Sprintf("%d.%d", ints[0], ints[1]+1)
	case 3:
		upper = fmt.Sprintf("%d.%d.%d", ints[0], ints[1], ints[2]+1)
	default:
		return "", false
	}

	return fmt.Sprintf(">=%s <%s", lower, addPrereleaseFloor(upper)), true
}

func addPrereleaseFloor(version string) string {
	v := strings.TrimSpace(version)
	if v == "" || versionHasPrereleaseSuffix(v) {
		return v
	}
	return v + "-0"
}

func versionHasPrereleaseSuffix(version string) bool {
	v := strings.TrimSpace(version)
	if v == "" {
		return false
	}
	if idx := strings.Index(v, "+"); idx >= 0 {
		v = v[:idx]
	}
	return strings.Contains(v, "-")
}
