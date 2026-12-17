/*******************************************************************************
 * @file
 * @brief Tests closest-match selection among candidate manifest package versions.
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

func TestSearchManifestPackage(t *testing.T) {
	manifest := []Package{
		{Id: "exact.pkg", Version: "1.2.3", InstallerType: "archive"},
		{Id: "exact.pkg", Version: "1.2.3.0", InstallerType: "archive"},
		{Id: "latest.semver", Version: "1.0.0", InstallerType: "archive"},
		{Id: "latest.semver", Version: "1.2.3", InstallerType: "archive"},
		{Id: "latest.semver", Version: "2.0.0", InstallerType: "archive"},
		{Id: "strict.range", Version: "1.0.0", InstallerType: "archive"},
		{Id: "strict.range", Version: "1.0.1", InstallerType: "archive"},
		{Id: "strict.range", Version: "1.0.1-beta", InstallerType: "archive"},
		{Id: "strict.range", Version: "1.0.2", InstallerType: "archive"},
		{Id: "strict.range", Version: "1.1.0", InstallerType: "archive"},
		{Id: "tilde.patch", Version: "1.2.3", InstallerType: "archive"},
		{Id: "tilde.patch", Version: "1.2.3.0", InstallerType: "archive"},
		{Id: "tilde.patch", Version: "1.2.3-alpha", InstallerType: "archive"},
		{Id: "tilde.patch", Version: "1.2.99.99", InstallerType: "archive"},
		{Id: "tilde.patch", Version: "1.3.0", InstallerType: "archive"},
		{Id: "tilde.extended", Version: "1.2.3.4.5", InstallerType: "archive"},
		{Id: "tilde.extended", Version: "1.2.9.9.9", InstallerType: "archive"},
		{Id: "tilde.extended", Version: "1.3.0.0.0.0", InstallerType: "archive"},
		{Id: "tilde.prerelease", Version: "2.5.2-beta.1", InstallerType: "archive"},
		{Id: "tilde.prerelease", Version: "2.5.2-beta.2", InstallerType: "archive"},
		{Id: "tilde.prerelease", Version: "2.5.2-beta.3", InstallerType: "archive"},
		{Id: "tilde.prerelease", Version: "2.5.9", InstallerType: "archive"},
		{Id: "tilde.prerelease", Version: "2.6.0-beta.1", InstallerType: "archive"},
		{Id: "slt.latest", Version: "1.2.9", InstallerType: "archive"},
		{Id: "slt.latest", Version: "1.2.33", InstallerType: "archive"},
		{Id: "slt.latest", Version: "1.2.rel1", InstallerType: "archive"},
		{Id: "slt.latest", Version: "1.2.rel1.3", InstallerType: "archive"},
		{Id: "doc.rule4", Version: "1.2.3.4", InstallerType: "archive"},
		{Id: "doc.rule4", Version: "1.2.3.4-beta1", InstallerType: "archive"},
		{Id: "doc.rule4", Version: "1.2.3", InstallerType: "archive"},
		{Id: "doc.rule4", Version: "1.2.3-beta1", InstallerType: "archive"},
		{Id: "doc.rule5", Version: "1.rel", InstallerType: "archive"},
		{Id: "doc.rule5", Version: "1.2.rel2.3", InstallerType: "archive"},
		{Id: "doc.rule5", Version: "1.2.rel1.3", InstallerType: "archive"},
		{Id: "doc.rule5", Version: "1.2.3.alpha", InstallerType: "archive"},
		{Id: "doc.rule5", Version: "1.2.3.4", InstallerType: "archive"},
		{Id: "duplicate.pkg", Version: "1.0.0", InstallerType: "archive", Label: "first"},
		{Id: "duplicate.pkg", Version: "1.0.0", InstallerType: "archive", Label: "second"},
		{Id: "duplicate.pkg", Version: "0.9.0", InstallerType: "archive", Label: "older"},
		{Id: "invalid.tilde", Version: "1.2.3", InstallerType: "archive"},
		{Id: "pkgA", Version: "2.0.0", InstallerType: "archive"},
		{Id: "pkgA", Version: "3.0.0", InstallerType: "archive"},
		{Id: "alpha.app", Version: "1.0.0", InstallerType: "archive"},
		{Id: "alpha.app", Version: "1.1.0", InstallerType: "archive"},
		{Id: "alpha.app", Version: "1.2.3", InstallerType: "archive"},
		{Id: "alpha.app", Version: "1.2.3-alpha", InstallerType: "archive"},
		{Id: "alpha.app", Version: "1.2.3.4", InstallerType: "archive"},
		{Id: "alpha.app", Version: "1.2.34", InstallerType: "archive"},
		{Id: "alpha.app", Version: "2.0.0", InstallerType: "archive"},
		{Id: "aim", Version: "3.0.0", InstallerType: "archive"},
		{Id: "aim", Version: "3.0.2", InstallerType: "archive"},
		{Id: "aim", Version: "3.1.0", InstallerType: "archive"},
		{Id: "bare.major.minor", Version: "3.0", InstallerType: "archive"},
		{Id: "bare.major.minor", Version: "3.0.0", InstallerType: "archive"},
	}

	type testCase struct {
		name       string
		id         string
		version    string
		want       Package
		wantErr    string
		checkLabel string
	}

	tests := []testCase{
		{
			name:    "unknown id returns v1 style error",
			id:      "missing.pkg",
			version: "1.0.0",
			wantErr: `package: "missing.pkg"; version: "1.0.0" not found in the manifest`,
		},
		{
			name:    "exact match trims request",
			id:      "exact.pkg",
			version: " 1.2.3 ",
			want:    Package{Id: "exact.pkg", Version: "1.2.3", InstallerType: "archive"},
		},
		{
			name:    "exact match is not normalized",
			id:      "exact.pkg",
			version: "1.2.3.0",
			want:    Package{Id: "exact.pkg", Version: "1.2.3.0", InstallerType: "archive"},
		},
		{
			name:    "exact version miss returns v1 style error",
			id:      "exact.pkg",
			version: "9.9.9",
			wantErr: `package: "exact.pkg"; version "9.9.9" not found in the manifest`,
		},
		{
			name:    "empty version returns latest semver",
			id:      "latest.semver",
			version: "",
			want:    Package{Id: "latest.semver", Version: "2.0.0", InstallerType: "archive"},
		},
		{
			name:    "bare tilde returns latest semver",
			id:      "latest.semver",
			version: "~",
			want:    Package{Id: "latest.semver", Version: "2.0.0", InstallerType: "archive"},
		},
		{
			name:    "comparison greater than equal returns latest in range",
			id:      "strict.range",
			version: ">=1.0.1",
			want:    Package{Id: "strict.range", Version: "1.1.0", InstallerType: "archive"},
		},
		{
			name:    "comparison intersection returns latest in closed open range",
			id:      "strict.range",
			version: ">=1.0.0 <1.0.2",
			want:    Package{Id: "strict.range", Version: "1.0.1", InstallerType: "archive"},
		},
		{
			name:    "comparison excludes prerelease by conan default",
			id:      "strict.range",
			version: ">=1.0.0 <1.0.2",
			want:    Package{Id: "strict.range", Version: "1.0.1", InstallerType: "archive"},
		},
		{
			name:    "comparison includes prerelease when constraint specifies prerelease",
			id:      "strict.range",
			version: ">=1.0.1-beta <1.0.2",
			want:    Package{Id: "strict.range", Version: "1.0.1", InstallerType: "archive"},
		},
		{
			name:    "comparison no match returns understandable error",
			id:      "strict.range",
			version: ">9.0.0",
			wantErr: `package: "strict.range"; version ">9.0.0" not found in the manifest`,
		},
		{
			name:    "tilde patch includes shorter padded version and picks latest in band",
			id:      "tilde.patch",
			version: "~1.2.3",
			want:    Package{Id: "tilde.patch", Version: "1.2.99.99", InstallerType: "archive"},
		},
		{
			name:    "tilde patch excludes prerelease unless constraint includes prerelease",
			id:      "tilde.patch",
			version: "~1.2.3",
			want:    Package{Id: "tilde.patch", Version: "1.2.99.99", InstallerType: "archive"},
		},
		{
			name:    "tilde with prerelease constraint includes prerelease candidates below exclusive upper release",
			id:      "tilde.prerelease",
			version: "~2.5.2-beta.2",
			want:    Package{Id: "tilde.prerelease", Version: "2.6.0-beta.1", InstallerType: "archive"},
		},
		{
			name:    "extended tilde uses spec upper bound example",
			id:      "tilde.extended",
			version: "~1.2.3.4.5",
			want:    Package{Id: "tilde.extended", Version: "1.2.9.9.9", InstallerType: "archive"},
		},
		{
			name:    "tilde no match returns compatibility range error",
			id:      "tilde.extended",
			version: "~9.9.9",
			wantErr: `package "tilde.extended": no version in compatibility range "~9.9.9"`,
		},
		{
			name:    "slt ordering picks string train over numeric versions",
			id:      "slt.latest",
			version: "",
			want:    Package{Id: "slt.latest", Version: "1.2.rel1.3", InstallerType: "archive"},
		},
		{
			name:    "doc rule 4 ordering prefers release then prerelease then lower release",
			id:      "doc.rule4",
			version: "",
			want:    Package{Id: "doc.rule4", Version: "1.2.3.4", InstallerType: "archive"},
		},
		{
			name:    "doc rule 5 mixed fidelity ordering",
			id:      "doc.rule5",
			version: "",
			want:    Package{Id: "doc.rule5", Version: "1.rel", InstallerType: "archive"},
		},
		{
			name:       "duplicates return first matching package",
			id:         "duplicate.pkg",
			version:    "1.0.0",
			want:       Package{Id: "duplicate.pkg", Version: "1.0.0", InstallerType: "archive", Label: "first"},
			checkLabel: "first",
		},
		{
			name:    "invalid tilde placement returns v1 style invalid version error",
			id:      "invalid.tilde",
			version: "1~2",
			wantErr: `package "invalid.tilde": invalid version "1~2"`,
		},
		{
			name:    "multi-match tilde with no candidate in range",
			id:      "pkgA",
			version: "~1.0",
			wantErr: `package "pkgA": no version in compatibility range "~1.0"`,
		},
		{
			name:    "tilde patch range only 1.2.3.x band",
			id:      "alpha.app",
			version: "~1.2.3",
			want:    Package{Id: "alpha.app", Version: "1.2.34", InstallerType: "archive"},
		},
		{
			name:    "bare major.minor falls back to tilde band when exact miss",
			id:      "aim",
			version: "3.0",
			want:    Package{Id: "aim", Version: "3.0.2", InstallerType: "archive"},
		},
		{
			name:    "bare major.minor exact string still wins over tilde fallback",
			id:      "bare.major.minor",
			version: "3.0",
			want:    Package{Id: "bare.major.minor", Version: "3.0", InstallerType: "archive"},
		},
		{
			name:    "three segment exact miss does not use major.minor fallback",
			id:      "exact.pkg",
			version: "1.2.3.1",
			wantErr: `package: "exact.pkg"; version "1.2.3.1" not found in the manifest`,
		},
		{
			name:    "bare major.minor no band match returns compatibility range error",
			id:      "pkgA",
			version: "1.0",
			wantErr: `package "pkgA": no version in compatibility range "~1.0"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SearchManifestPackage(manifest, tt.id, tt.version, false)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Equal(t, tt.wantErr, err.Error())
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want.Id, got.Id)
			assert.Equal(t, tt.want.Version, got.Version)
			assert.Equal(t, tt.want.InstallerType, got.InstallerType)
			if tt.checkLabel != "" {
				assert.Equal(t, tt.checkLabel, got.Label)
			}
		})
	}
}

func TestSearchManifestPackageHelpers(t *testing.T) {
	t.Run("tilde bounds follow spec examples", func(t *testing.T) {
		tests := []struct {
			name           string
			rest           string
			wantMin        string
			wantMax        string
			wantPrerelease bool
		}{
			{name: "one segment", rest: "1", wantMin: "1.0.0", wantMax: "2.0.0", wantPrerelease: false},
			{name: "two segments", rest: "1.2", wantMin: "1.2.0", wantMax: "1.3.0", wantPrerelease: false},
			{name: "three segments", rest: "1.2.3", wantMin: "1.2.3", wantMax: "1.3.0.0", wantPrerelease: false},
			{name: "four segments", rest: "2.5.1.3", wantMin: "2.5.1.3", wantMax: "2.6.0.0", wantPrerelease: false},
			{name: "five segments", rest: "1.2.3.4.5", wantMin: "1.2.3.4.5", wantMax: "1.3.0.0.0.0", wantPrerelease: false},
			{name: "prerelease constraint", rest: "2.5.2-beta.2", wantMin: "2.5.2-beta.2", wantMax: "2.6.0.0", wantPrerelease: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				gotMin, gotMax, gotPrerelease, err := sltSearchManifestTildeBounds(tt.rest)
				require.NoError(t, err)
				assert.Equal(t, tt.wantMin, gotMin)
				assert.Equal(t, tt.wantMax, gotMax)
				assert.Equal(t, tt.wantPrerelease, gotPrerelease)
			})
		}
	})

	t.Run("implicit zero padding compares equal at missing numeric tail", func(t *testing.T) {
		assert.Equal(t, 0, sltSearchManifestExtendedCompare("1.2.3", "1.2.3.0"))
		assert.Equal(t, 0, sltSearchManifestExtendedCompare("1.2.0", "1.2"))
		assert.Equal(t, -1, sltSearchManifestExtendedCompare("1.2.3-alpha", "1.2.3"))
		assert.Equal(t, 1, sltSearchManifestExtendedCompare("1.2.rel1", "1.2.33"))
	})
}

func TestSearchManifestPackageAdditionalCoverage(t *testing.T) {
	t.Run("extended compare covers prerelease asymmetry and prerelease lexical compare", func(t *testing.T) {
		assert.Equal(t, 1, sltSearchManifestExtendedCompare("1.2.3", "1.2.3-beta"))
		assert.Equal(t, -1, sltSearchManifestExtendedCompare("1.2.3-beta", "1.2.3"))
		assert.Equal(t, -1, sltSearchManifestExtendedCompare("1.2.3-alpha", "1.2.3-beta"))
		assert.Equal(t, -1, sltSearchManifestExtendedCompare("1.0.0-rc.2", "1.0.0-rc.10"))
		assert.Equal(t, -1, sltSearchManifestExtendedCompare("1.0.0-beta.2", "1.0.0-beta.11"))
		assert.Equal(t, -1, sltSearchManifestExtendedCompare("1.0.0-rc", "1.0.0-rc.1"))
		assert.Equal(t, -1, sltSearchManifestExtendedCompare("1.0.0-alpha.1", "1.0.0-alpha.beta"))
	})

	t.Run("compare core covers string lexical ordering and mixed segment ordering", func(t *testing.T) {
		assert.Equal(t, -1, sltCompareSegments("1.2.alpha", "1.2.beta"))
		assert.Equal(t, -1, sltCompareSegments("1.2.3", "1.2.rel1"))
		assert.Equal(t, 1, sltCompareSegments("1.2.rel1", "1.2.3"))
	})

	t.Run("comparison parser errors and helper defaults", func(t *testing.T) {
		_, _, err := sltSearchManifestParseCompareExprs(">=1 <2 <3")
		require.Error(t, err)

		_, _, err = sltSearchManifestParseCompareExprs(">=1  <2")
		require.Error(t, err)

		_, err = sltSearchManifestParseCompareExpr("1.2.3")
		require.Error(t, err)

		cmp := sltManifestComparator{allStrict: false}
		assert.False(t, sltSearchManifestCompareSatisfied(cmp, "1.2.3", sltManifestCompareExpr{op: "??", version: "1.2.3"}))
	})

	t.Run("tilde helper errors and uncovered min branches", func(t *testing.T) {
		minV, maxV, allowPrerelease, err := sltSearchManifestTildeBounds("1-beta.2")
		require.NoError(t, err)
		assert.Equal(t, "1.0.0-beta.2", minV)
		assert.Equal(t, "2.0.0", maxV)
		assert.True(t, allowPrerelease)

		minV, maxV, allowPrerelease, err = sltSearchManifestTildeBounds("1.2-beta.2")
		require.NoError(t, err)
		assert.Equal(t, "1.2.0-beta.2", minV)
		assert.Equal(t, "1.3.0", maxV)
		assert.True(t, allowPrerelease)

		_, _, _, err = sltSearchManifestTildeBounds("1..2")
		require.Error(t, err)

		_, _, _, err = sltSearchManifestTildeBounds("1.two.3")
		require.Error(t, err)
	})

	t.Run("SearchManifestPackage covers invalid comparison and tilde parse errors", func(t *testing.T) {
		manifest := []Package{
			{Id: "cmp.invalid", Version: "1.0.0", InstallerType: "archive"},
			{Id: "tilde.invalid", Version: "1.0.0", InstallerType: "archive"},
		}

		_, err := SearchManifestPackage(manifest, "cmp.invalid", ">=1.0.0 <2.0.0 <3.0.0", false)
		require.Error(t, err)
		assert.Equal(t, `package "cmp.invalid": invalid version ">=1.0.0 <2.0.0 <3.0.0"`, err.Error())

		_, err = SearchManifestPackage(manifest, "tilde.invalid", "~1..2", false)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `package "tilde.invalid":`)
	})

	t.Run("direct tilde helper covers bare tilde branch", func(t *testing.T) {
		cands := []Package{
			{Id: "bare.tilde", Version: "1.0.0", InstallerType: "archive"},
			{Id: "bare.tilde", Version: "2.0.0", InstallerType: "archive"},
		}
		got, err := sltSearchManifestByTilde(cands, "bare.tilde", "~", false, false)
		require.NoError(t, err)
		assert.Equal(t, "2.0.0", got.Version)
	})

	t.Run("comparison helpers cover all operator branches", func(t *testing.T) {
		cmp := sltManifestComparator{allStrict: false}

		expr, err := sltSearchManifestParseCompareExpr("<=1.2.3")
		require.NoError(t, err)
		assert.Equal(t, "<=", expr.op)
		assert.True(t, sltSearchManifestCompareSatisfied(cmp, "1.2.3", expr))

		expr, err = sltSearchManifestParseCompareExpr("<1.2.4")
		require.NoError(t, err)
		assert.Equal(t, "<", expr.op)
		assert.True(t, sltSearchManifestCompareSatisfied(cmp, "1.2.3", expr))

		expr, err = sltSearchManifestParseCompareExpr(">1.2.2")
		require.NoError(t, err)
		assert.Equal(t, ">", expr.op)
		assert.True(t, sltSearchManifestCompareSatisfied(cmp, "1.2.3", expr))

		expr, err = sltSearchManifestParseCompareExpr(">=1.2.3")
		require.NoError(t, err)
		assert.Equal(t, ">=", expr.op)
		assert.True(t, sltSearchManifestCompareSatisfied(cmp, "1.2.3", expr))
	})
}

func TestSltIsBareMajorMinorNumericVersion(t *testing.T) {
	tests := []struct {
		version string
		want    bool
	}{
		{version: "3.0", want: true},
		{version: "1.2", want: true},
		{version: "3.0.0", want: false},
		{version: "3.0.1", want: false},
		{version: "1.2.rel1", want: false},
		{version: "3.0-beta", want: false},
		{version: "~3.0", want: false},
		{version: ">=3.0", want: false},
		{version: "3", want: false},
		{version: " 3.0 ", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			assert.Equal(t, tt.want, sltIsBareMajorMinorNumericVersion(tt.version))
		})
	}
}

func TestSearchManifestPackagePrereleaseFlag(t *testing.T) {
	prereleaseOnly := []Package{
		{Id: "bluetooth_le", Version: "11.2.0-12345", InstallerType: "conan"},
	}
	inBand := []Package{
		{Id: "bluetooth_le", Version: "10.0.0", InstallerType: "conan"},
		{Id: "bluetooth_le", Version: "11.2.0-12345", InstallerType: "conan"},
		{Id: "bluetooth_le", Version: "11.2.1", InstallerType: "conan"},
		{Id: "bluetooth_le", Version: "12.0.0", InstallerType: "conan"},
	}
	comparison := []Package{
		{Id: "bluetooth_le", Version: "10.0.0", InstallerType: "conan"},
		{Id: "bluetooth_le", Version: "11.2.0-12345", InstallerType: "conan"},
		{Id: "bluetooth_le", Version: "11.2.1", InstallerType: "conan"},
		{Id: "bluetooth_le", Version: "11.3.0-1", InstallerType: "conan"},
		{Id: "bluetooth_le", Version: "12.0.0", InstallerType: "conan"},
	}
	tests := []struct {
		name       string
		manifest   []Package
		version    string
		prerelease bool
		want       string
		wantErr    bool
	}{
		{
			name:       "tilde with prerelease flag matches prerelease of the band floor",
			manifest:   prereleaseOnly,
			version:    "~11.2",
			prerelease: true,
			want:       "11.2.0-12345",
		},
		{
			name:       "tilde without the flag excludes that prerelease",
			manifest:   prereleaseOnly,
			version:    "~11.2",
			prerelease: false,
			wantErr:    true,
		},
		{
			name:       "tilde with flag prefers release inside the band",
			manifest:   inBand,
			version:    "~11.2",
			prerelease: true,
			want:       "11.2.1",
		},
		{
			name:       "comparison with flag stays inside the range",
			manifest:   comparison,
			version:    ">=11.2.0 <11.3.0",
			prerelease: true,
			want:       "11.2.1",
		},
		{
			name:       "comparison with flag matches prerelease-only manifest",
			manifest:   prereleaseOnly,
			version:    ">=11.2.0 <11.3.0",
			prerelease: true,
			want:       "11.2.0-12345",
		},
		{
			name:       "plain version with flag widens to the next patch",
			manifest:   prereleaseOnly,
			version:    "11.2.0",
			prerelease: true,
			want:       "11.2.0-12345",
		},
		{
			name:       "plain version without the flag requires exact match",
			manifest:   prereleaseOnly,
			version:    "11.2.0",
			prerelease: false,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recipePkg := RecipePackage{Id: "bluetooth_le", Version: tt.version, PreRelease: tt.prerelease}
			got, err := SearchManifestPackage(tt.manifest, "bluetooth_le", recipePkg.ManifestSearchVersion(), recipePkg.ManifestSearchAllowPrerelease())
			assert.Equal(t, tt.version, recipePkg.Version, "recipe version must stay as authored")
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Version)
			assert.Equal(t, "conan", got.InstallerType)
		})
	}
}

func TestSearchManifestPackagePrereleaseFlagUseCases(t *testing.T) {
	tests := []struct {
		name     string
		manifest []Package
		version  string
		want     string
	}{
		{
			name: "tilde prerelease flag matches the only prerelease in the band",
			manifest: []Package{
				{Id: "bluetooth_le", Version: "11.2.0-12345", InstallerType: "conan"},
			},
			version: "~11.2",
			want:    "11.2.0-12345",
		},
		{
			name: "tilde prerelease flag rejects a prerelease of the next minor",
			manifest: []Package{
				{Id: "bluetooth_le", Version: "11.2.0-12345", InstallerType: "conan"},
				{Id: "bluetooth_le", Version: "11.3.0-1", InstallerType: "conan"},
			},
			version: "~11.2",
			want:    "11.2.0-12345",
		},
		{
			name: "comparison prerelease flag stays inside the range",
			manifest: []Package{
				{Id: "bluetooth_le", Version: "10.0.0", InstallerType: "conan"},
				{Id: "bluetooth_le", Version: "11.2.1", InstallerType: "conan"},
				{Id: "bluetooth_le", Version: "12.0.0", InstallerType: "conan"},
			},
			version: ">=11.2.0 <11.3.0",
			want:    "11.2.1",
		},
		{
			name: "greater-than with prerelease flag admits higher prerelease",
			manifest: []Package{
				{Id: "bluetooth_le", Version: "1.0.0", InstallerType: "conan"},
				{Id: "bluetooth_le", Version: "1.0.1-alpha.1", InstallerType: "conan"},
			},
			version: ">1.0.0",
			want:    "1.0.1-alpha.1",
		},
		{
			name: "less-equal with prerelease flag admits same-base prerelease",
			manifest: []Package{
				{Id: "bluetooth_le", Version: "0.9.0", InstallerType: "conan"},
				{Id: "bluetooth_le", Version: "1.0.0-rc.1", InstallerType: "conan"},
			},
			version: "<=1.0.0",
			want:    "1.0.0-rc.1",
		},
		{
			name: "authored tilde with -0 keeps release upper bound",
			manifest: []Package{
				{Id: "bluetooth_le", Version: "1.2.9", InstallerType: "conan"},
				{Id: "bluetooth_le", Version: "1.3.0-alpha.1", InstallerType: "conan"},
			},
			version: "~1.2-0",
			want:    "1.3.0-alpha.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recipePkg := RecipePackage{Id: "bluetooth_le", Version: tt.version, PreRelease: true}
			got, err := SearchManifestPackage(tt.manifest, "bluetooth_le",
				recipePkg.ManifestSearchVersion(), recipePkg.ManifestSearchAllowPrerelease())
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Version)
		})
	}
}

// SearchClosest returns the greatest manifest version that does not exceed the
// request when the constraint itself matches nothing. Omitting the option keeps
// the install behavior: an empty band or a missing exact version is an error.
func TestSearchManifestPackageClosest(t *testing.T) {
	manifest := []Package{
		{Id: "pkg", Version: "1.0.0", InstallerType: "conan"},
		{Id: "pkg", Version: "1.5.0", InstallerType: "conan"},
		{Id: "pkg", Version: "2.0.0", InstallerType: "archive"},
	}
	withPrerelease := append(append([]Package{}, manifest...), Package{
		Id: "pkg", Version: "1.6.0-rc1", InstallerType: "conan",
	})

	tests := []struct {
		name            string
		manifest        []Package
		version         string
		allowPrerelease bool
		closest         bool
		want            string
		wantInstaller   string
		wantErr         string
	}{
		{name: "tilde below band", version: "~1.4", closest: true, want: "1.0.0", wantInstaller: "conan"},
		{name: "tilde between releases", version: "~1.6", closest: true, want: "1.5.0", wantInstaller: "conan"},
		{name: "tilde above every release", version: "~9.4", closest: true, want: "2.0.0", wantInstaller: "archive"},
		{name: "exact above a release", version: "1.7.5", closest: true, want: "1.5.0", wantInstaller: "conan"},
		{name: "prerelease request above a release", version: "1.8.2-alpha1", closest: true, want: "1.5.0", wantInstaller: "conan"},
		{name: "exact hit still wins", version: "1.5.0", closest: true, want: "1.5.0", wantInstaller: "conan"},
		{name: "in-band tilde still wins", version: "~1.5", closest: true, want: "1.5.0", wantInstaller: "conan"},
		{name: "tilde major band excludes the next major", version: "~1", closest: true, want: "1.5.0", wantInstaller: "conan"},
		{
			name:    "request below every version",
			version: "0.9.0",
			closest: true,
			wantErr: `package: "pkg"; version "0.9.0" not found in the manifest`,
		},
		{
			name:    "without closest an empty tilde band is an error",
			version: "~1.4",
			wantErr: `package "pkg": no version in compatibility range "~1.4"`,
		},
		{
			name:          "release request skips a closer prerelease",
			manifest:      withPrerelease,
			version:       "1.7.5",
			closest:       true,
			want:          "1.5.0",
			wantInstaller: "conan",
		},
		{
			name:            "allowPrerelease selects the closer prerelease",
			manifest:        withPrerelease,
			version:         "1.7.5",
			allowPrerelease: true,
			closest:         true,
			want:            "1.6.0-rc1",
			wantInstaller:   "conan",
		},
		{
			name:          "prerelease request selects a closer prerelease",
			manifest:      withPrerelease,
			version:       "1.8.2-alpha1",
			closest:       true,
			want:          "1.6.0-rc1",
			wantInstaller: "conan",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			searchManifest := manifest
			if tt.manifest != nil {
				searchManifest = tt.manifest
			}
			var opts []ManifestSearchOption
			if tt.closest {
				opts = append(opts, SearchClosest())
			}
			got, err := SearchManifestPackage(searchManifest, "pkg", tt.version, tt.allowPrerelease, opts...)
			if tt.wantErr != "" {
				assert.Equal(t, Package{}, got)
				if assert.Error(t, err) {
					assert.Equal(t, tt.wantErr, err.Error())
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Version)
			assert.Equal(t, tt.wantInstaller, got.InstallerType)

			engine, err := SearchManifestEngine(searchManifest, "pkg", tt.version, tt.allowPrerelease, opts...)
			require.NoError(t, err)
			assert.Equal(t, tt.wantInstaller, engine)
		})
	}
}

func TestSltSearchManifestClosestComparison(t *testing.T) {
	cands := []Package{
		{Id: "pkg", Version: "1.0.0", InstallerType: "conan"},
		{Id: "pkg", Version: "1.5.0", InstallerType: "conan"},
		{Id: "pkg", Version: "1.6.0-rc1", InstallerType: "conan"},
		{Id: "pkg", Version: "2.0.0", InstallerType: "archive"},
	}
	cmp := newSltManifestComparator(cands)

	tests := []struct {
		name        string
		exprs       []sltManifestCompareExpr
		allow       bool
		wantVersion string
		wantOK      bool
	}{
		{
			name: "upper bound drops lower and picks greatest below ceiling",
			exprs: []sltManifestCompareExpr{
				{op: ">=", version: "1.6.0"},
				{op: "<", version: "1.7.0"},
			},
			wantVersion: "1.5.0",
			wantOK:      true,
		},
		{
			name: "inclusive upper bound keeps <= ceiling",
			exprs: []sltManifestCompareExpr{
				{op: ">=", version: "3.0.0"},
				{op: "<=", version: "1.5.0"},
			},
			wantVersion: "1.5.0",
			wantOK:      true,
		},
		{
			name:        "lower-only >= becomes exclusive ceiling",
			exprs:       []sltManifestCompareExpr{{op: ">=", version: "9.0.0"}},
			wantVersion: "2.0.0",
			wantOK:      true,
		},
		{
			name:        "lower-only > becomes inclusive ceiling",
			exprs:       []sltManifestCompareExpr{{op: ">", version: "1.5.0"}},
			wantVersion: "1.5.0",
			wantOK:      true,
		},
		{
			name: "skips prerelease when not allowed",
			exprs: []sltManifestCompareExpr{
				{op: ">=", version: "1.6.0"},
				{op: "<", version: "1.7.0"},
			},
			allow:       false,
			wantVersion: "1.5.0",
			wantOK:      true,
		},
		{
			name: "allows closer prerelease under upper bound",
			exprs: []sltManifestCompareExpr{
				{op: ">=", version: "1.55.0"},
				{op: "<", version: "1.7.0"},
			},
			allow:       true,
			wantVersion: "1.6.0-rc1",
			wantOK:      true,
		},
		{
			name:   "no candidate under ceiling",
			exprs:  []sltManifestCompareExpr{{op: "<", version: "0.1.0"}},
			wantOK: false,
		},
		{
			name:        "empty exprs pick latest non-prerelease",
			exprs:       nil,
			wantVersion: "2.0.0",
			wantOK:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := sltSearchManifestClosestComparison(cands, cmp, tt.exprs, tt.allow)
			assert.Equal(t, tt.wantOK, ok)
			if !tt.wantOK {
				assert.Equal(t, Package{}, got)
				return
			}
			assert.Equal(t, tt.wantVersion, got.Version)
		})
	}

	t.Run("SearchManifestPackage closest comparison path", func(t *testing.T) {
		got, err := SearchManifestPackage(cands, "pkg", ">=1.6.0 <1.7.0", false, SearchClosest())
		require.NoError(t, err)
		assert.Equal(t, "1.5.0", got.Version)

		_, err = SearchManifestPackage(cands, "pkg", ">=1.6.0 <1.7.0", false)
		require.Error(t, err)
	})
}
