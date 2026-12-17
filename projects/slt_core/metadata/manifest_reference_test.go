/*******************************************************************************
 * @file
 * @brief Tests JSON compatibility and conversion of manifest package references.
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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPackageReferenceJSONCompatibility(t *testing.T) {
	for _, ref := range []string{"", "boards/1.1.0@silabs", "boards/1.1.0@silabs/2026-12#revision"} {
		t.Run(ref, func(t *testing.T) {
			// The JSON layout must stay flat for both manifests and existing local.json rows.
			wire := map[string]string{"id": "boards", "version": "1.1.0", "installerType": ConanEngine, "path": "cache/boards"}
			if ref != "" {
				wire["ref"] = ref
			}
			data, err := json.Marshal(wire)
			require.NoError(t, err)
			var local LocalPackage
			require.NoError(t, json.Unmarshal(data, &local))
			assert.Equal(t, ref, local.Reference)
			assert.Equal(t, ref, local.Package.Reference)
			assert.Equal(t, wire["path"], local.Path)
			var manifest Package
			require.NoError(t, json.Unmarshal(data, &manifest))
			assert.Equal(t, ref, manifest.Reference)
			for _, pkg := range []any{local, manifest} {
				encoded, err := json.Marshal(pkg)
				require.NoError(t, err)
				var fields map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(encoded, &fields))
				if ref == "" {
					assert.NotContains(t, fields, "ref")
				} else {
					var actual string
					require.NoError(t, json.Unmarshal(fields["ref"], &actual))
					assert.Equal(t, ref, actual)
				}
				assert.NotContains(t, fields, "Package")
			}
		})
	}
}

/*
TestManifestRef_PackageShortcutConfigsJSONRoundTrip verifies shortcut configurations
from a package manifest is preserved when decoded and encoded as JSON.
*/
func TestManifestRef_PackageShortcutConfigs_JSONRoundTrip(t *testing.T) {
	// Decode the multi-platform shortcut configuration supplied by the manifest.
	raw := []byte(`{
		"id": "v6-base",
		"installerType": "archive",
		"shortcutConfigs": {
			"configs": [
				{
					"os": "darwin",
					"targetPath": "SimplicityStudio-6.app",
					"locations": ["userAppDir"],
					"iconPath": "SimplicityStudio-6.app/Contents/Resources/icon.icns"
				},
				{
					"os": "linux",
					"targetPath": "SimplicityStudio-6/studio-wayland.sh",
					"locations": ["userLocalAppDir"],
					"iconPath": "SimplicityStudio-6/icon.xpm"
				},
				{
					"os": "windows",
					"targetPath": "SimplicityStudio-6/studio.exe",
					"locations": ["startMenu", "desktop"]
				}
			]
		}
	}`)
	var pkg Package
	require.NoError(t, json.Unmarshal(raw, &pkg))

	// Verify every shortcut property, including an omitted optional icon, is stored.
	require.NotNil(t, pkg.ShortcutConfigs)
	require.Len(t, pkg.ShortcutConfigs.Configs, 3)
	assert.Equal(t, PackageShortcutConfig{
		OS:         "darwin",
		TargetPath: "SimplicityStudio-6.app",
		Locations:  []string{ShortcutLocUserAppDir},
		IconPath:   "SimplicityStudio-6.app/Contents/Resources/icon.icns",
	}, pkg.ShortcutConfigs.Configs[0])
	assert.Equal(t, PackageShortcutConfig{
		OS:         "linux",
		TargetPath: "SimplicityStudio-6/studio-wayland.sh",
		Locations:  []string{ShortcutLocUserLocalAppDir},
		IconPath:   "SimplicityStudio-6/icon.xpm",
	}, pkg.ShortcutConfigs.Configs[1])
	assert.Equal(t, PackageShortcutConfig{
		OS:         "windows",
		TargetPath: "SimplicityStudio-6/studio.exe",
		Locations:  []string{ShortcutLocStartMenu, ShortcutLocDesktop},
	}, pkg.ShortcutConfigs.Configs[2])

	// Encode the package and confirm it uses the manifest-specific field name.
	encoded, err := json.Marshal(pkg)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &fields))
	assert.Contains(t, fields, "shortcutConfigs")
	assert.NotContains(t, fields, "shortcutsConfig")
	var shortcutConfigFields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(fields["shortcutConfigs"], &shortcutConfigFields))
	assert.Contains(t, shortcutConfigFields, "configs")
	assert.NotContains(t, shortcutConfigFields, "items")

	// Decode the encoded value again to confirm the shortcut data round-trips unchanged.
	var roundTrip Package
	require.NoError(t, json.Unmarshal(encoded, &roundTrip))
	assert.Equal(t, pkg.ShortcutConfigs, roundTrip.ShortcutConfigs)
}

func TestPackageReferenceConversions(t *testing.T) {
	for _, engine := range []string{ConanEngine, ArchiveEngine} {
		t.Run(engine, func(t *testing.T) {
			pkg := Package{Id: "boards", Version: "1.1.0", InstallerType: engine, Reference: "boards/1.1.0@silabs/2026-12#revision"}
			local := pkg.ConvertToLocalPackage()
			assert.Equal(t, pkg.Reference, local.Reference)
			assert.Equal(t, pkg, *local.ConvertToPackage())
			copy := local.Copy()
			require.NotNil(t, copy)
			assert.Equal(t, pkg.Reference, copy.Reference)
			if engine == ArchiveEngine {
				assert.Equal(t, "boards/1.1.0", local.InstallIdentity())
			}
		})
	}
}

func TestPackageIsEqualReference(t *testing.T) {
	pkg := Package{Id: "boards", Version: "1.1.0", InstallerType: ConanEngine, Reference: "boards/1.1.0@silabs"}
	assert.True(t, pkg.IsEqual(pkg))
	for _, ref := range []string{"", "boards/1.1.0@silabs/2026-12", "boards/1.1.0@silabs#revision"} {
		other := pkg
		other.Reference = ref
		assert.False(t, pkg.IsEqual(other), "different reference %q", ref)
		assert.False(t, other.IsEqual(pkg), "different reference %q", ref)
	}
}

func TestFillMissingConanReference(t *testing.T) {
	tests := []struct {
		name string
		pkg  Package
		want string
	}{
		{
			name: "nil property map defaults user to silabs",
			pkg:  Package{Id: "boards", Version: "1.1.0", InstallerType: ConanEngine},
			want: "boards/1.1.0@silabs",
		},
		{
			name: "missing user defaults to silabs and uses release stream",
			pkg: Package{
				Id: "boards", Version: "1.1.0", InstallerType: ConanEngine,
				SltPropertyMap: map[string]string{ReleaseStreamKey: "2026-12"},
			},
			want: "boards/1.1.0@silabs/2026-12",
		},
		{
			name: "empty user defaults to silabs",
			pkg: Package{
				Id: "boards", Version: "1.1.0", InstallerType: ConanEngine,
				SltPropertyMap: map[string]string{UserKey: " "},
			},
			want: "boards/1.1.0@silabs",
		},
		{
			name: "manifest user is used",
			pkg: Package{
				Id: "boards", Version: "1.1.0", InstallerType: ConanEngine,
				SltPropertyMap: map[string]string{UserKey: "future-user", ReleaseStreamKey: "2026-12"},
			},
			want: "boards/1.1.0@future-user/2026-12",
		},
		{
			name: "existing reference is preserved",
			pkg: Package{
				Id: "boards", Version: "1.1.0", InstallerType: ConanEngine,
				Reference: "boards/1.1.0@existing/channel#revision",
			},
			want: "boards/1.1.0@existing/channel#revision",
		},
		{
			name: "non-Conan package is unchanged",
			pkg:  Package{Id: "boards", Version: "1.1.0", InstallerType: ArchiveEngine},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.pkg.FillMissingConanReference()
			assert.Equal(t, tt.want, tt.pkg.Reference)
		})
	}
}
