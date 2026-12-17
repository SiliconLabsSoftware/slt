/*******************************************************************************
 * @file
 * @brief Tests rewriting of version constraints for prerelease-aware manifest searches.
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

package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrereleaseAwareRequirementVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		allow   bool
		want    string
	}{
		{name: "flag off leaves tilde unchanged", version: "~11.2", allow: false, want: "~11.2"},
		{name: "flag off leaves comparison unchanged", version: ">=11.2.0 <11.3.0", allow: false, want: ">=11.2.0 <11.3.0"},
		{name: "flag off leaves plain version unchanged", version: "11.2.0", allow: false, want: "11.2.0"},
		{name: "empty stays empty", version: "", allow: true, want: ""},
		{name: "bare tilde stays bare tilde", version: "~", allow: true, want: "~"},
		{name: "tilde expands to floored comparison range", version: "~11.2", allow: true, want: ">=11.2.0-0 <11.3.0-0"},
		{name: "tilde that already names a prerelease is unchanged", version: "~11.2.0-beta.1", allow: true, want: "~11.2.0-beta.1"},
		{name: "authored tilde with -0 is unchanged", version: "~1.2-0", allow: true, want: "~1.2-0"},
		{name: "comparison bounds gain prerelease floor", version: ">=11.2.0 <11.3.0", allow: true, want: ">=11.2.0-0 <11.3.0-0"},
		{name: "less-equal and greater stay unchanged", version: "<=11.2.0 >11.0.0", allow: true, want: "<=11.2.0 >11.0.0"},
		{name: "single greater stays unchanged", version: ">1.0.0", allow: true, want: ">1.0.0"},
		{name: "single less-equal stays unchanged", version: "<=1.0.0", allow: true, want: "<=1.0.0"},
		{name: "plain patch widens to the next patch", version: "11.2.0", allow: true, want: ">=11.2.0-0 <11.2.1-0"},
		{name: "plain major.minor widens to the next minor", version: "11.2", allow: true, want: ">=11.2-0 <11.3-0"},
		{name: "plain major widens to the next major", version: "11", allow: true, want: ">=11-0 <12-0"},
		{name: "plain version that already is a prerelease is unchanged", version: "11.2.0-12345", allow: true, want: "11.2.0-12345"},
		{name: "whitespace is trimmed", version: "  ~11.2  ", allow: true, want: ">=11.2.0-0 <11.3.0-0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, PrereleaseAwareRequirementVersion(tt.version, tt.allow))
		})
	}
}

func TestManifestSearchVersion(t *testing.T) {
	t.Run("nil package", func(t *testing.T) {
		var recipePkg *RecipePackage
		assert.Equal(t, "", recipePkg.ManifestSearchVersion())
		assert.False(t, recipePkg.ManifestSearchAllowPrerelease())
	})

	tests := []struct {
		name       string
		version    string
		prerelease bool
		want       string
		wantAllow  bool
	}{
		{name: "without flag returns authored version", version: "~11.2", prerelease: false, want: "~11.2", wantAllow: false},
		{name: "with flag expands tilde to floored comparison", version: "~11.2", prerelease: true, want: ">=11.2.0-0 <11.3.0-0", wantAllow: true},
		{name: "with flag rewrites a comparison range", version: ">=11.2.0 <11.3.0", prerelease: true, want: ">=11.2.0-0 <11.3.0-0", wantAllow: true},
		{name: "with flag widens a plain version", version: "11.2.0", prerelease: true, want: ">=11.2.0-0 <11.2.1-0", wantAllow: true},
		{name: "with flag leaves greater-than unchanged", version: ">1.0.0", prerelease: true, want: ">1.0.0", wantAllow: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recipePkg := &RecipePackage{Id: "bluetooth_le", Version: tt.version, PreRelease: tt.prerelease}
			assert.Equal(t, tt.want, recipePkg.ManifestSearchVersion())
			assert.Equal(t, tt.wantAllow, recipePkg.ManifestSearchAllowPrerelease())
			require.Equal(t, tt.version, recipePkg.Version, "authored version must stay unchanged")
		})
	}
}

func TestPrereleaseRequirementHelpers_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "public wrappers match unexported helpers",
			run: func(t *testing.T) {
				assert.Equal(t, ">=11.2.0-0 <11.3.0-0", RewriteComparisonRequirementForPrerelease(">=11.2.0 <11.3.0"))
				assert.Equal(t, ">=11.2.0-0 <11.3.0-0", RewriteTildeRequirementForPrerelease("~11.2"))
				got, ok := ConvertPlainVersionToPrereleaseRange("11.2.0")
				require.True(t, ok)
				assert.Equal(t, ">=11.2.0-0 <11.2.1-0", got)
			},
		},
		{
			name: "PrereleaseAwareRequirementVersion leaves non-convertible plain versions unchanged",
			run: func(t *testing.T) {
				cases := []string{"11.2.3.4", "not.a.version", "11.x.0", "1.2.3.4.5"}
				for _, version := range cases {
					assert.Equal(t, version, PrereleaseAwareRequirementVersion(version, true), version)
				}
			},
		},
		{
			name: "rewriteComparisonRequirementForPrerelease handles empty and mixed tokens",
			run: func(t *testing.T) {
				assert.Equal(t, "   ", rewriteComparisonRequirementForPrerelease("   "))
				assert.Equal(t, ">=1.0.0-0 weird <2.0.0-0", rewriteComparisonRequirementForPrerelease(">=1.0.0 weird <2.0.0"))
			},
		},
		{
			name: "rewriteTildeRequirementForPrerelease falls back when tilde bounds fail",
			run: func(t *testing.T) {
				assert.Equal(t, "~1.two.3-0", rewriteTildeRequirementForPrerelease("~1.two.3"))
				assert.Equal(t, "~1..2-0", rewriteTildeRequirementForPrerelease("~1..2"))
				assert.Equal(t, "~", rewriteTildeRequirementForPrerelease("~"))
				assert.Equal(t, "~1.2.0-rc.1", rewriteTildeRequirementForPrerelease("~1.2.0-rc.1"))
			},
		},
		{
			name: "convertPlainVersionToPrereleaseRange rejects invalid shapes",
			run: func(t *testing.T) {
				cases := []string{"11.2.0-rc.1", "1.2.3.4", "1.two.3", "", "1.2.3.4.5", "..."}
				for _, version := range cases {
					got, ok := convertPlainVersionToPrereleaseRange(version)
					assert.False(t, ok, version)
					assert.Empty(t, got, version)
				}
			},
		},
		{
			name: "addPrereleaseFloor and versionHasPrereleaseSuffix edge cases",
			run: func(t *testing.T) {
				assert.Equal(t, "", addPrereleaseFloor(""))
				assert.Equal(t, "1.2.0-rc.1", addPrereleaseFloor("1.2.0-rc.1"))
				assert.Equal(t, "1.2.0-0", addPrereleaseFloor(" 1.2.0 "))
				assert.False(t, versionHasPrereleaseSuffix(""))
				assert.False(t, versionHasPrereleaseSuffix("1.2.0"))
				assert.True(t, versionHasPrereleaseSuffix("1.2.0-rc.1"))
				assert.True(t, versionHasPrereleaseSuffix("1.2.0-0+build.1"))
				assert.False(t, versionHasPrereleaseSuffix("1.2.0+build.1"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
