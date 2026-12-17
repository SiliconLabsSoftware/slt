/*******************************************************************************
 * @file
 * @brief Tests numeric and lexical comparison of Conan version segments.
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
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompareConanVersionStrings_PrereleaseOrdering(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{name: "prerelease precedes release", a: "1.2.3-rc.1", b: "1.2.3", want: -1},
		{name: "release follows prerelease", a: "1.2.3", b: "1.2.3-rc.1", want: 1},
		{name: "numeric prerelease segments", a: "1.2.3-rc.2", b: "1.2.3-rc.10", want: -1},
		{name: "lexical prerelease segments", a: "1.2.3-alpha", b: "1.2.3-beta", want: -1},
		{name: "release version wins first", a: "1.3.0-alpha", b: "1.2.9", want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, compareConanVersionStrings(tc.a, tc.b))
		})
	}
}

func TestCompareConanVersionStrings_IgnoresBuildMetadata(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{name: "metadata compared with plain version", a: "1.2.3+build.7", b: "1.2.3", want: 0},
		{name: "different metadata values", a: "1.2.3+linux", b: "1.2.3+windows", want: 0},
		{name: "prerelease metadata", a: "1.2.3-rc.1+build.7", b: "1.2.3-rc.1+build.8", want: 0},
		{name: "metadata does not hide version difference", a: "1.2.4+old", b: "1.2.3+new", want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, compareConanVersionStrings(tc.a, tc.b))
		})
	}
}

func TestCompareConanVersionStrings_NumericAndLexicalSegments(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{name: "numeric segments compare numerically", a: "1.10.0", b: "1.9.0", want: 1},
		{name: "leading zero numeric segments", a: "1.02", b: "1.2", want: 0},
		{name: "missing segments compare as zero", a: "1.2", b: "1.2.0.0", want: 0},
		{name: "lexical segments compare case sensitively", a: "1.Alpha", b: "1.alpha", want: -1},
		{name: "mixed segments use lexical comparison", a: "1.10", b: "1.beta", want: -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, compareConanVersionStrings(tc.a, tc.b))
		})
	}
}

func TestCompareConanVersionStrings_EmptyInputs(t *testing.T) {
	assert.Equal(t, 0, compareConanVersionStrings("", ""))
	assert.Equal(t, -1, compareConanVersionStrings("", "1.0.0"))
	assert.Equal(t, 1, compareConanVersionStrings("1.0.0", ""))
	assert.Equal(t, 0, compareConanVersionStrings("  ", "\t"))
}

func TestSplitVersionSegments_EmptyInput(t *testing.T) {
	release, prerelease := splitVersionSegments(" \t ")
	assert.Nil(t, release)
	assert.Nil(t, prerelease)
}
