/*******************************************************************************
 * @file
 * @brief Numeric and lexical comparison of Conan version segments.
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

package cmd

import (
	"cmp"
	"strconv"
	"strings"
)

// splitVersionSegments splits a Conan-style version into release and prerelease segments.
// Returns two slices: the version segments and the prerelease segments.
// It also strips off build metadata (e.g. "1.0.0+1234567890" -> "1.0.0")
// Examples: "1.2.3-rc.1" -> 1,2,3,rc,1 ; "1.2.3.1.dev" -> 1,2,3,1,dev
// @param s string with Conan-style version
// @return two slices: the version segments and the prerelease segments
func splitVersionSegments(s string) ([]string, []string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	// Split on the "+" boundary and drop everything after it.
	versionData := strings.SplitN(s, "+", 2)[0]
	versionToPrerelease := strings.SplitN(versionData, "-", 2)

	versionSegs := splitByVersionBoundaries(versionToPrerelease[0], true)

	var prereleaseSegs []string
	if len(versionToPrerelease) == 2 {
		prereleaseSegs = splitByVersionBoundaries(versionToPrerelease[1], true)
	} else {
		prereleaseSegs = make([]string, 0)
	}

	return versionSegs, prereleaseSegs
}

func splitByVersionBoundaries(s string, dotOnly bool) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		if !dotOnly && r == '-' {
			return true
		}
		return r == '.'
	})
}

func isAllASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// compareVersionSegment compares two segments alphanumerically: if both are non-empty and
// consist only of ASCII digits, compare as integers; otherwise compare case-sensitively as strings.
// Empty segment sorts before a non-empty segment (shorter version prefix is ordered first).
func compareVersionSegment(sa, sb string) int {
	if sa == "" && sb == "" {
		return 0
	}
	if sa == "" {
		return -1
	}
	if sb == "" {
		return 1
	}
	if isAllASCIIDigits(sa) && isAllASCIIDigits(sb) {
		ia, erra := strconv.Atoi(sa)
		ib, errb := strconv.Atoi(sb)
		if erra == nil && errb == nil {
			return cmp.Compare(ia, ib)
		}
		// Fall back to basic string comparison
	}
	// Conan compares segments case-sensitively
	return cmp.Compare(sa, sb)
}

// compareConanVersionStrings orders two version strings for sorting (oldest to newest).
// Numeric segments compare as integers, and a missing segment compares as 0.
// A release is newer than the same version with a prerelease suffix.
// Prerelease segments use the same comparison. Build metadata after '+' is ignored.
// Returns -1 when a is older, 0 when a and b are equal, and 1 when a is newer.
func compareConanVersionStrings(a, b string) int {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == b {
		return 0
	}
	if a == "" {
		return -1
	}
	if b == "" {
		return 1
	}
	segA, prereleaseA := splitVersionSegments(a)
	segB, prereleaseB := splitVersionSegments(b)

	// First we compare the version segments. This does not care about prerelease
	// semantics. 1.5.0-alpha > 1.4.0
	if c := compareVersionGroups(segA, segB); c != 0 {
		return c
	}
	// Now we compare the prerelease segments. If there's no prerelease for one
	// of them, then that's the best.
	if len(prereleaseA) == 0 && len(prereleaseB) > 0 {
		return 1
	} else if len(prereleaseA) > 0 && len(prereleaseB) == 0 {
		return -1
	}
	// If both have prerelease segments, then we compare them.
	return compareVersionGroups(prereleaseA, prereleaseB)
}

func compareVersionGroups(segA, segB []string) int {
	n := max(len(segA), len(segB))
	for i := range n {
		// We auto expand lesser length segments with "0" to match longer length segments.
		// E.g. 1.0 == 1.0.0.0
		sa := "0"
		sb := "0"
		if i < len(segA) {
			sa = segA[i]
		}
		if i < len(segB) {
			sb = segB[i]
		}
		if c := compareVersionSegment(sa, sb); c != 0 {
			return c
		}
	}
	return 0
}
