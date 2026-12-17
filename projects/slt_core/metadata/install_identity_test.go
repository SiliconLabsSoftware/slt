/*******************************************************************************
 * @file
 * @brief Tests normalization and comparison of install identities and revisions.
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

//Package metadata unit tests
package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInstallIdentityAndParse(t *testing.T) {
	tests := []struct {
		name          string
		installerType string
		id            string
		version       string
		ref           string
		wantIdentity  string
		parseOK       bool
		wantParts     InstallIdentityParts
	}{
		{
			name:          "archive id/version",
			installerType: ArchiveEngine,
			id:            "zap",
			version:       "2026.06.17",
			ref:           "zap/2026.06.17@ignored",
			wantIdentity:  "zap/2026.06.17",
			parseOK:       true,
			wantParts:     InstallIdentityParts{Id: "zap", Version: "2026.06.17"},
		},
		{
			name:          "conan user only strips flags and revision",
			installerType: ConanEngine,
			id:            "silabs_package_assistant",
			version:       "1.8.0",
			ref:           "silabs_package_assistant/1.8.0@silabs|python_requires#1f4a525f99fdcc0d289cfd2fd532b6aefa7006c7",
			wantIdentity:  "silabs_package_assistant/1.8.0@silabs",
			parseOK:       true,
			wantParts: InstallIdentityParts{
				Id: "silabs_package_assistant", Version: "1.8.0", User: "silabs",
			},
		},
		{
			name:          "conan user and channel",
			installerType: ConanEngine,
			id:            "boards",
			version:       "1.2.0",
			ref:           "boards/1.2.0@silabs/2027-06#3b0013d4f675511a2fcf5fb762c79f5c",
			wantIdentity:  "boards/1.2.0@silabs/2027-06",
			parseOK:       true,
			wantParts: InstallIdentityParts{
				Id: "boards", Version: "1.2.0", User: "silabs", Channel: "2027-06",
			},
		},
		{
			name:          "conan empty ref falls back to id/version",
			installerType: ConanEngine,
			id:            "boards",
			version:       "1.2.0",
			wantIdentity:  "boards/1.2.0",
			parseOK:       true,
			wantParts:     InstallIdentityParts{Id: "boards", Version: "1.2.0"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := InstallIdentity(tt.installerType, tt.id, tt.version, tt.ref)
			assert.Equal(t, tt.wantIdentity, got)

			local := LocalPackage{
				Package: Package{Id: tt.id, Version: tt.version, InstallerType: tt.installerType, Reference: tt.ref},
			}
			assert.Equal(t, tt.wantIdentity, local.InstallIdentity())

			parts, err := ParseInstallIdentity(got)
			if tt.parseOK {
				require.NoError(t, err)
				assert.Equal(t, tt.wantParts, parts)
				assert.Equal(t, tt.wantIdentity, parts.String())
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestSameInstallIdentity(t *testing.T) {
	tests := []struct {
		name string
		a, b LocalPackage
		want bool
	}{
		{
			name: "conan different channels",
			a: LocalPackage{
				Package: Package{Id: "boards", Version: "1.2.0", InstallerType: ConanEngine, Reference: "boards/1.2.0@silabs#rev1"},
			},
			b: LocalPackage{
				Package: Package{Id: "boards", Version: "1.2.0", InstallerType: ConanEngine, Reference: "boards/1.2.0@silabs/2027-06#rev2"},
			},
			want: false,
		},
		{
			name: "conan same channel different revision and flags",
			a: LocalPackage{
				Package: Package{Id: "boards", Version: "1.2.0", InstallerType: ConanEngine, Reference: "boards/1.2.0@silabs/2027-06#rev1"},
			},
			b: LocalPackage{
				Package: Package{Id: "boards", Version: "1.2.0", InstallerType: ConanEngine, Reference: "boards/1.2.0@silabs/2027-06|python_requires#rev2"},
			},
			want: true,
		},
		{
			name: "different installer types",
			a: LocalPackage{
				Package: Package{Id: "zap", Version: "1.0.0", InstallerType: ArchiveEngine},
			},
			b: LocalPackage{
				Package: Package{Id: "zap", Version: "1.0.0", InstallerType: ConanEngine, Reference: "zap/1.0.0@silabs"},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, SameInstallIdentity(tt.a, tt.b))
		})
	}
}

func TestRecipePackageInstallIdentity(t *testing.T) {
	tests := []struct {
		name string
		pkg  RecipePackage
		want string
	}{
		{
			name: "conan from stored ref",
			pkg: RecipePackage{
				Id: "boards", Version: "1.2.0", InstallerType: ConanEngine,
				Reference: "boards/1.2.0@silabs/2027-06#abc",
			},
			want: "boards/1.2.0@silabs/2027-06",
		},
		{
			name: "conan from user and channel fields",
			pkg: RecipePackage{
				Id: "boards", Version: "1.2.0", InstallerType: ConanEngine,
				User: "silabs", Channel: "2027-06", Force: true,
			},
			want: "boards/1.2.0@silabs/2027-06",
		},
		{
			name: "archive",
			pkg:  RecipePackage{Id: "zap", Version: "1.0.0", InstallerType: ArchiveEngine},
			want: "zap/1.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.pkg.InstallIdentity())
		})
	}
}

func TestParseInstallIdentityErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{name: "empty", in: ""},
		{name: "whitespace", in: "   "},
		{name: "missing version after slash", in: "boards/"},
		{name: "missing id before slash", in: "/1.2.0"},
		{name: "empty user", in: "boards/1.2.0@/2027-06"},
		{name: "empty channel", in: "boards/1.2.0@silabs/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseInstallIdentity(tt.in)
			require.Error(t, err)
		})
	}
}

// TestInstallRefRevision covers extracting the Conan recipe revision from refs,
// including refs that carry SLT flags before the '#'.
func TestInstallRefRevision(t *testing.T) {
	tests := []struct {
		name string
		ref  string
		want string
	}{
		{name: "empty", ref: "", want: ""},
		{name: "no revision", ref: "board_drivers/1.0.0@silabs", want: ""},
		{name: "archive id version", ref: "zap/1.0.0", want: ""},
		{
			name: "revision present",
			ref:  "board_drivers/1.0.0@silabs#049d5c5ec562e9e73cb9aa55fb708160",
			want: "049d5c5ec562e9e73cb9aa55fb708160",
		},
		{
			name: "flags before revision",
			ref:  "gcc-arm-none-eabi/12.2.rel1@silabs|force#ae1178bdc0132d9a4ecbdda761d086ea",
			want: "ae1178bdc0132d9a4ecbdda761d086ea",
		},
		{name: "channel and revision", ref: "boards/1.2.0@silabs/2027-06#abc123", want: "abc123"},
		{name: "trailing whitespace", ref: "boards/1.2.0@silabs#abc123  ", want: "abc123"},
		{name: "hash with empty revision", ref: "boards/1.2.0@silabs#", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, InstallRefRevision(tt.ref))
		})
	}
}

// TestParseInstallIdentityRrev verifies ParseInstallIdentity records the recipe
// revision in Rrev and that String() round-trips it, while NormalizeInstallRef and
// LocalPackage.InstallIdentity() stay revision-free.
func TestParseInstallIdentityRrev(t *testing.T) {
	tests := []struct {
		name          string
		in            string
		wantRrev      string
		wantString    string
		wantIdentity  string
		installerType string
	}{
		{
			name:          "conan with revision",
			in:            "board_drivers/1.0.0@silabs#049d5c5e",
			wantRrev:      "049d5c5e",
			wantString:    "board_drivers/1.0.0@silabs#049d5c5e",
			wantIdentity:  "board_drivers/1.0.0@silabs",
			installerType: ConanEngine,
		},
		{
			name:          "conan without revision",
			in:            "board_drivers/1.0.0@silabs",
			wantRrev:      "",
			wantString:    "board_drivers/1.0.0@silabs",
			wantIdentity:  "board_drivers/1.0.0@silabs",
			installerType: ConanEngine,
		},
		{
			name:          "flags and revision",
			in:            "platform/6.0.1@silabs|force#56c15ff0",
			wantRrev:      "56c15ff0",
			wantString:    "platform/6.0.1@silabs#56c15ff0",
			wantIdentity:  "platform/6.0.1@silabs",
			installerType: ConanEngine,
		},
		{
			name:          "channel and revision",
			in:            "boards/1.2.0@silabs/2027-06#abc123",
			wantRrev:      "abc123",
			wantString:    "boards/1.2.0@silabs/2027-06#abc123",
			wantIdentity:  "boards/1.2.0@silabs/2027-06",
			installerType: ConanEngine,
		},
		{
			name:          "archive",
			in:            "zap/2026.06.17",
			wantRrev:      "",
			wantString:    "zap/2026.06.17",
			wantIdentity:  "zap/2026.06.17",
			installerType: ArchiveEngine,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parts, err := ParseInstallIdentity(tt.in)
			require.NoError(t, err)
			assert.Equal(t, tt.wantRrev, parts.Rrev)
			assert.Equal(t, tt.wantString, parts.String())

			// InstallIdentity() must stay revision-free: bare refs have to keep
			// matching every installed revision (locate / uninstall / shortcuts).
			local := LocalPackage{
				Package: Package{Id: parts.Id, Version: parts.Version, InstallerType: tt.installerType, Reference: tt.in},
			}
			assert.Equal(t, tt.wantIdentity, local.InstallIdentity())
			assert.Equal(t, tt.wantIdentity, NormalizeInstallRef(tt.in))
		})
	}
}

// TestSameInstallIdentityWithRevision covers the storage matcher used by install
// merge: two Conan recipe revisions of the same id/version@user are distinct
// installs, while the revision-free matcher still treats them as the same package.
func TestSameInstallIdentityWithRevision(t *testing.T) {
	conan := func(id, version, ref string) LocalPackage {
		return LocalPackage{
			Package: Package{Id: id, Version: version, InstallerType: ConanEngine, Reference: ref},
		}
	}
	archive := func(id, version string) LocalPackage {
		return LocalPackage{Package: Package{Id: id, Version: version, InstallerType: ArchiveEngine}}
	}

	revA := conan("board_drivers", "1.0.0", "board_drivers/1.0.0@silabs#c71c5dd245bbe537b5df0da000a75ada")
	revB := conan("board_drivers", "1.0.0", "board_drivers/1.0.0@silabs#049d5c5ec562e9e73cb9aa55fb708160")

	tests := []struct {
		name             string
		a, b             LocalPackage
		wantWithRevision bool
		wantIdentityOnly bool
	}{
		{
			name: "same identity different revision",
			a:    revA, b: revB,
			wantWithRevision: false,
			wantIdentityOnly: true,
		},
		{
			name: "identical revision",
			a:    revA, b: revA,
			wantWithRevision: true,
			wantIdentityOnly: true,
		},
		{
			name: "flags differ but revision matches",
			a:    revA, b: conan("board_drivers", "1.0.0", "board_drivers/1.0.0@silabs|force#c71c5dd245bbe537b5df0da000a75ada"),
			wantWithRevision: true,
			wantIdentityOnly: true,
		},
		{
			name: "one revision missing",
			a:    revA, b: conan("board_drivers", "1.0.0", "board_drivers/1.0.0@silabs"),
			wantWithRevision: false,
			wantIdentityOnly: true,
		},
		{
			name:             "different channel same revision",
			a:                conan("boards", "1.2.0", "boards/1.2.0@silabs#abc"),
			b:                conan("boards", "1.2.0", "boards/1.2.0@silabs/2027-06#abc"),
			wantWithRevision: false,
			wantIdentityOnly: false,
		},
		{
			name: "different installer type",
			a:    revA, b: archive("board_drivers", "1.0.0"),
			wantWithRevision: false,
			wantIdentityOnly: false,
		},
		{
			name: "archive same id version",
			a:    archive("zap", "1.0.0"), b: archive("zap", "1.0.0"),
			wantWithRevision: true,
			wantIdentityOnly: true,
		},
		{
			name: "archive different version",
			a:    archive("zap", "1.0.0"), b: archive("zap", "2.0.0"),
			wantWithRevision: false,
			wantIdentityOnly: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantWithRevision, SameInstallIdentityWithRevision(tt.a, tt.b),
				"SameInstallIdentityWithRevision")
			assert.Equal(t, tt.wantIdentityOnly, SameInstallIdentity(tt.a, tt.b),
				"SameInstallIdentity must stay revision-free")
		})
	}
}
