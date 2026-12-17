/*******************************************************************************
 * @file
 * @brief Tests lookup of packages by reference in an apack engine.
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

package enginesmanager

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
)

func TestSearchByRef(t *testing.T) {
	conanPackage := func(label, ref string) metadata.Package {
		return metadata.Package{
			Id: "boards", Version: "1.1.0", InstallerType: metadata.ConanEngine,
			Label: label, Reference: ref,
		}
	}
	legacyPackage := func(label string, properties map[string]string) metadata.Package {
		return metadata.Package{
			Id: "boards", Version: "1.1.0", InstallerType: metadata.ConanEngine,
			Label: label, SltPropertyMap: properties,
		}
	}

	tests := []struct {
		name      string
		query     string
		manifest  []metadata.Package
		wantLabel string
		wantError bool
	}{
		{
			name:  "ignores recipe revision",
			query: "simplicity-sdk/2026.12.0@silabs#f3dcb0d3",
			manifest: []metadata.Package{{
				Id: "simplicity-sdk", Version: "2026.12.0", InstallerType: metadata.ConanEngine,
				Label: "same ref without revision", Reference: "simplicity-sdk/2026.12.0@silabs",
			}},
			wantLabel: "same ref without revision",
		},
		{
			name:  "ignores SLT flags and recipe revision",
			query: "boards/1.1.0@silabs/2026-12|python_requires#f3dcb0d3",
			manifest: []metadata.Package{
				conanPackage("matching stream", "boards/1.1.0@silabs/2026-12"),
				conanPackage("other stream", "boards/1.1.0@silabs/sisdk_2025.12"),
			},
			wantLabel: "matching stream",
		},
		{
			name:  "query with omitted user matches silabs row",
			query: "simplicity-sdk/2026.12.0",
			manifest: []metadata.Package{{
				Id: "simplicity-sdk", Version: "2026.12.0", InstallerType: metadata.ConanEngine,
				Label: "silabs", Reference: "simplicity-sdk/2026.12.0@silabs",
			}},
			wantLabel: "silabs",
		},
		{
			name:  "exact stream beats channel-less row",
			query: "boards/1.1.0@silabs/2026-12",
			manifest: []metadata.Package{
				conanPackage("channel-less", "boards/1.1.0@silabs"),
				conanPackage("stream", "boards/1.1.0@silabs/2026-12"),
			},
			wantLabel: "stream",
		},
		{
			name:  "legacy stream ref is synthesized before lookup",
			query: "boards/1.1.0@silabs/2026-12",
			manifest: []metadata.Package{
				conanPackage("channel-less", "boards/1.1.0@silabs"),
				legacyPackage("legacy stream", map[string]string{metadata.ReleaseStreamKey: "2026-12"}),
			},
			wantLabel: "legacy stream",
		},
		{
			name:  "legacy row without stream is fallback",
			query: "boards/1.1.0@silabs/2026-12",
			manifest: []metadata.Package{
				legacyPackage("legacy fallback", nil),
			},
			wantLabel: "legacy fallback",
		},
		{
			name:  "legacy fallback cannot outrank matching stream",
			query: "boards/1.1.0@silabs/2026-12",
			manifest: []metadata.Package{
				legacyPackage("legacy fallback", nil),
				legacyPackage("legacy stream", map[string]string{metadata.ReleaseStreamKey: "2026-12"}),
			},
			wantLabel: "legacy stream",
		},
		{
			name:  "bare query prefers channel-less row by score",
			query: "boards/1.1.0",
			manifest: []metadata.Package{
				conanPackage("stream", "boards/1.1.0@silabs/2026-12"),
				conanPackage("channel-less", "boards/1.1.0@silabs"),
			},
			wantLabel: "channel-less",
		},
		{
			name:  "different non-empty channels are incompatible",
			query: "boards/1.1.0@silabs/2026-12",
			manifest: []metadata.Package{
				conanPackage("other stream", "boards/1.1.0@silabs/sisdk_2025.12"),
			},
			wantError: true,
		},
		{
			name:  "different non-empty users are incompatible",
			query: "boards/1.1.0@other-user/2026-12",
			manifest: []metadata.Package{
				conanPackage("silabs user", "boards/1.1.0@silabs/2026-12"),
			},
			wantError: true,
		},
		{
			name:  "exact id and version are required",
			query: "simplicity-sdk/2026.12.0@silabs",
			manifest: []metadata.Package{{
				Id: "simplicity-sdk", Version: "2026.12.0-rc1", InstallerType: metadata.ConanEngine,
				Reference: "simplicity-sdk/2026.12.0-rc1@silabs",
			}},
			wantError: true,
		},
		{
			name:      "invalid query ref returns an error",
			query:     "boards/1.1.0@silabs/2026-12/extra",
			manifest:  []metadata.Package{conanPackage("stream", "boards/1.1.0@silabs/2026-12")},
			wantError: true,
		},
		{
			name:  "equal scores keep manifest order",
			query: "boards/1.1.0",
			manifest: []metadata.Package{
				conanPackage("first", "boards/1.1.0@silabs"),
				conanPackage("second", "boards/1.1.0@other-user"),
			},
			wantLabel: "first",
		},
		{
			name:  "non-Conan row without ref matches with empty user and channel",
			query: "boards/1.1.0@silabs/2026-12",
			manifest: []metadata.Package{{
				Id: "boards", Version: "1.1.0", InstallerType: metadata.ArchiveEngine,
				Label: "archive row",
			}},
			wantLabel: "archive row",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := range tt.manifest {
				tt.manifest[i].FillMissingConanReference()
			}

			got, err := searchByRef(tt.manifest, tt.query)
			if tt.wantError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantLabel, got.Label)
		})
	}
}
