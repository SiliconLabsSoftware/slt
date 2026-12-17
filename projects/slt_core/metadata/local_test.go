/*******************************************************************************
 * @file
 * @brief Tests installed package records, shortcuts, and file association state.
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
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/assert"
)

func TestString(t *testing.T) {
	localPkg := LocalPackage{
		Package: Package{
			PackageType:       "pkg type",
			Id:                "pkg local",
			Version:           "1.2.3",
			InstallerType:     "some installer",
			Label:             "some label",
			Description:       "some description",
			Hidden:            true,
			SubPackage:        true,
			CompatibleVersion: "3.2.3",
			SltPropertyMap: map[string]string{
				"one":   "two",
				"three": "four",
			},
			Dependencies: []DependencyManifest{
				{
					Id:      "pkgA",
					Version: "1.2.3",
				},
				{
					Id:      "pkgB",
					Version: "3.2.3",
				},
			},
			Tags: []string{"tag-1", "tag-2", "tag-3"},
			Archives: []Archive{
				{
					OS:   "os-1",
					Arch: "arch-1",
					URL:  "url-1",
				},
				{
					OS:   "os-2",
					Arch: "arch-2",
					URL:  "url-2",
				},
			},
			Reference: "pkg reference",
		},
		Path:      "local path",
		Overwrite: true,
		Subpackages: []LocalSubPackage{
			{
				Id:      "subPkg-1",
				Version: "version-1",
				Path:    "path1",
			},
			{
				Id:      "subPkg-2",
				Version: "version-2",
				Path:    "path2",
			},
		},
	}

	expectedAll := "  Id: pkg local\n  Version: 1.2.3\n  Label: some label\n  Installer type: some installer\n  Package type: pkg type\n  Dependencies:\n    Id: pkgA\n    Version: 1.2.3\n    Id: pkgB\n    Version: 3.2.3\n  Description: some description\n  CompatibleVersion: 3.2.3\n  SubPackage: true\n  Archives:\n    OS: os-1\n    Archive: arch-1\n    URL: url-1\n    OS: os-2\n    Archive: arch-2\n    URL: url-2\n  Path: local path\n  Reference: pkg reference\n  Subpackages:\n    Id: subPkg-1\n    Version: version-1\n    Path: path1\n    Id: subPkg-2\n    Version: version-2\n    Path: path2\n"
	assert.Equal(t, expectedAll, localPkg.String(FormatTypeAll))

	expectedInstall := "  Id: pkg local\n  Version: 1.2.3\n  Label: some label\n  Installer type: some installer\n  Package type: pkg type\n  Path: local path\n  Reference: pkg reference\n  Subpackages:\n    Id: subPkg-1\n    Version: version-1\n    Path: path1\n    Id: subPkg-2\n    Version: version-2\n    Path: path2\n"
	assert.Equal(t, expectedInstall, localPkg.String(FormatTypeInstall))

	expectedList := "  Id: pkg local\n  Version: 1.2.3\n  Label: some label\n  Installer type: some installer\n  Package type: pkg type\n  Dependencies:\n    Id: pkgA\n    Version: 1.2.3\n    Id: pkgB\n    Version: 3.2.3\n  Path: local path\n  Reference: pkg reference\n  Subpackages:\n    Id: subPkg-1\n    Version: version-1\n    Path: path1\n    Id: subPkg-2\n    Version: version-2\n    Path: path2\n"
	assert.Equal(t, expectedList, localPkg.String(FormatTypeList))
}

/*
TestLocalPackageEditableJSON verifies that the Editable field serializes with
the new JSON key and remains omitted when false.
*/
func TestLocalPackageEditableJSON(t *testing.T) {
	// Marshal an editable package and verify its serialized field name.
	editablePkg := LocalPackage{Editable: true}
	data, err := json.Marshal(editablePkg)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"editable":true`)
	assert.NotContains(t, string(data), `"registered"`) // deprecated field name; registered renamed to editable
	assert.Contains(t, editablePkg.String(FormatTypeList), "Editable: true")

	// Marshal a non-editable package and verify omitempty suppresses the field.
	nonEditablePkg := LocalPackage{}
	data, err = json.Marshal(nonEditablePkg)
	assert.NoError(t, err)
	assert.NotContains(t, string(data), `"editable"`)
	assert.NotContains(t, string(data), `"registered"`) // deprecated field name; registered renamed to editable
}

/**
 * TestLocalPackageShortcutsJSONCompatibility verifies legacy shortcut arrays
 * remain readable and persist without removed executable or icon metadata.
 */
func TestLocalPackageShortcutsJSONCompatibility(t *testing.T) {
	legacyJSON := `{"id":"test-package","shortcuts":["/shortcuts/desktop","/shortcuts/menu"]}`
	var pkg LocalPackage
	assert.NoError(t, json.Unmarshal([]byte(legacyJSON), &pkg))
	assert.Equal(t, []string{"/shortcuts/desktop", "/shortcuts/menu"}, pkg.Shortcuts)

	// Persist shortcut paths in the legacy array shape.
	data, err := json.Marshal(pkg)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id":"test-package",
		"installerType":"",
		"shortcuts":["/shortcuts/desktop","/shortcuts/menu"]
	}`, string(data))
	assert.NotContains(t, string(data), `"shortcutMap"`)
	assert.NotContains(t, string(data), `"exePath"`)
	assert.NotContains(t, string(data), `"iconPath"`)
}

func TestLocalPkg(t *testing.T) {
	localPkg1 := LocalPackage{
		Package: Package{
			PackageType:       "pkg type",
			Id:                "pkg local",
			Version:           "1.2.3",
			InstallerType:     "some installer",
			Label:             "some label",
			Description:       "some description",
			Hidden:            true,
			SubPackage:        true,
			CompatibleVersion: "3.2.3",
			Reference:         "pkg reference",
		},
		Path:      "local path",
		Overwrite: true,
	}

	localPkg2 := LocalPackage{
		Package: Package{
			Id:                "pkg local",
			Version:           "1.2.3",
			InstallerType:     "some installer",
			Label:             "some label",
			Description:       "some description",
			Hidden:            true,
			SubPackage:        true,
			CompatibleVersion: "3.2.3",
			PackageType:       "pkg type",
			Reference:         "pkg reference",
		},
		Path:      "local path",
		Overwrite: true,
	}
	assert.True(t, localPkg1.DeepEqual(localPkg2))
	localPkg2.Hidden = false
	assert.False(t, localPkg1.DeepEqual(localPkg2))
}

// TestCompareVersions tests the CompareVersions function
func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name        string
		pkg         LocalPackage
		other       *LocalPackage
		expected    int
		description string
	}{
		{
			name: "same version",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			expected:    0,
			description: "should return 0 when versions are identical",
		},
		{
			name: "pkg newer than other",
			pkg: LocalPackage{
				Package: Package{
					Version:       "2.0.0",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			expected:    1,
			description: "should return 1 when pkg is newer",
		},
		{
			name: "pkg older than other",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "2.0.0",
					InstallerType: "test",
				},
			},
			expected:    -1,
			description: "should return -1 when pkg is older",
		},
		{
			name: "minor version comparison - pkg newer",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.2.0",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "1.1.0",
					InstallerType: "test",
				},
			},
			expected:    1,
			description: "should return 1 when pkg has newer minor version",
		},
		{
			name: "patch version comparison - pkg newer",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.0.2",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "1.0.1",
					InstallerType: "test",
				},
			},
			expected:    1,
			description: "should return 1 when pkg has newer patch version",
		},
		{
			name: "prerelease version comparison",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "1.0.0-alpha",
					InstallerType: "test",
				},
			},
			expected:    1,
			description: "should return 1 when pkg is release and other is prerelease",
		},
		{
			name: "nil other package",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			other:       nil,
			expected:    0,
			description: "should return 0 when other package is nil",
		},
		{
			name: "invalid version in pkg",
			pkg: LocalPackage{
				Package: Package{
					Version:       "invalid-version",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			expected:    0,
			description: "should return 0 when pkg version is invalid",
		},
		{
			name: "invalid version in other",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "invalid-version",
					InstallerType: "test",
				},
			},
			expected:    0,
			description: "should return 0 when other version is invalid",
		},
		{
			name: "both versions invalid",
			pkg: LocalPackage{
				Package: Package{
					Version:       "invalid-version-1",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "invalid-version-2",
					InstallerType: "test",
				},
			},
			expected:    0,
			description: "should return 0 when both versions are invalid",
		},
		{
			name: "complex version comparison",
			pkg: LocalPackage{
				Package: Package{
					Version:       "2.1.3-beta.1",
					InstallerType: "test",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "2.1.3-alpha.2",
					InstallerType: "test",
				},
			},
			expected:    1,
			description: "should return 1 when pkg has newer prerelease",
		},
		{
			name: "different installer types same version",
			pkg: LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "type1",
				},
			},
			other: &LocalPackage{
				Package: Package{
					Version:       "1.0.0",
					InstallerType: "type2",
				},
			},
			expected:    0,
			description: "should return 0 when versions are same regardless of installer type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.pkg.CompareVersions(tt.other)
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// TestCompareVersionsEdgeCases tests edge cases for CompareVersions function
func TestCompareVersionsEdgeCases(t *testing.T) {
	// Test with empty versions
	pkg1 := LocalPackage{
		Package: Package{
			Version:       "",
			InstallerType: "test",
		},
	}
	pkg2 := &LocalPackage{
		Package: Package{
			Version:       "1.0.0",
			InstallerType: "test",
		},
	}

	result := pkg1.CompareVersions(pkg2)
	assert.Equal(t, 0, result, "should return 0 when pkg version is empty")

	// Test with zero versions
	pkg3 := LocalPackage{
		Package: Package{
			Version:       "0.0.0",
			InstallerType: "test",
		},
	}
	pkg4 := &LocalPackage{
		Package: Package{
			Version:       "0.0.1",
			InstallerType: "test",
		},
	}

	result = pkg3.CompareVersions(pkg4)
	assert.Equal(t, -1, result, "should return -1 when comparing 0.0.0 to 0.0.1")

	// Test with very large version numbers
	pkg5 := LocalPackage{
		Package: Package{
			Version:       "999.999.999",
			InstallerType: "test",
		},
	}
	pkg6 := &LocalPackage{
		Package: Package{
			Version:       "1000.0.0",
			InstallerType: "test",
		},
	}

	result = pkg5.CompareVersions(pkg6)
	assert.Equal(t, -1, result, "should handle large version numbers correctly")
}

// TestCompareVersionsWithSelf tests comparing a package with itself
func TestCompareVersionsWithSelf(t *testing.T) {
	pkg := LocalPackage{
		Package: Package{
			Version:       "1.2.3",
			InstallerType: "test",
		},
	}

	result := pkg.CompareVersions(&pkg)
	assert.Equal(t, 0, result, "should return 0 when comparing package with itself")
}

func TestLocalIsCompatibleVersion(t *testing.T) {
	pkg := LocalPackage{
		Package: Package{
			CompatibleVersion: "",
		},
	}
	ver, _ := semver.NewVersion("1.2.3")
	assert.True(t, pkg.IsCompatibleVersion(ver))

	pkg = LocalPackage{
		Package: Package{
			CompatibleVersion: AnyCompatibleVersion,
		},
	}
	assert.True(t, pkg.IsCompatibleVersion(ver))

	pkg = LocalPackage{
		Package: Package{
			CompatibleVersion: "1",
		},
	}
	assert.True(t, pkg.IsCompatibleVersion(ver))

	pkg = LocalPackage{
		Package: Package{
			CompatibleVersion: "1.2",
		},
	}
	assert.True(t, pkg.IsCompatibleVersion(ver))

	pkg = LocalPackage{
		Package: Package{
			CompatibleVersion: "1.2.3",
		},
	}
	assert.True(t, pkg.IsCompatibleVersion(ver))

	pkg = LocalPackage{
		Package: Package{
			CompatibleVersion: "1.2.4",
		},
	}
	assert.False(t, pkg.IsCompatibleVersion(ver))

	pkg = LocalPackage{
		Package: Package{
			CompatibleVersion: "2.2.4",
		},
	}
	assert.False(t, pkg.IsCompatibleVersion(ver))
}

func TestLocalConvertToPackage(t *testing.T) {
	pkgLocal := LocalPackage{
		Package: Package{
			Id:                "Id",
			InstallerType:     "InstallerType",
			Label:             "Label",
			Description:       "Description",
			Version:           "Version",
			PackageType:       "PackageType",
			CompatibleVersion: "CompatibleVersion",
			SubPackage:        true,
			Reference:         "Reference",
		},
		Path:      "Path",
		Overwrite: true,
	}

	pkg := pkgLocal.ConvertToPackage()
	ori := Package{
		Reference:         "Reference",
		Id:                "Id",
		InstallerType:     "InstallerType",
		Label:             "Label",
		Description:       "Description",
		Version:           "Version",
		PackageType:       "PackageType",
		CompatibleVersion: "CompatibleVersion",
		SubPackage:        true,
	}
	assert.True(t, ori.IsEqual(*pkg))
}

func TestLocalCopy(t *testing.T) {
	pkgLocal := LocalPackage{
		Package: Package{
			Id:                "Id",
			InstallerType:     "InstallerType",
			Label:             "Label",
			Description:       "Description",
			Version:           "Version",
			PackageType:       "PackageType",
			CompatibleVersion: "CompatibleVersion",
			SubPackage:        true,
			Reference:         "Reference",
		},
		Path:      "Path",
		Overwrite: true,
	}
	pkgCopy := pkgLocal.Copy()
	assert.True(t, pkgCopy.DeepEqual(pkgLocal))
}

func TestConvertToLocalPackage(t *testing.T) {
	pkg := Package{
		Id:            "Id",
		InstallerType: "InstallerType",
		Label:         "Label",
		Description:   "Description",
		Version:       "Version",
		TargetLayout:  "TargetLayout",
		Dependencies: []DependencyManifest{
			{
				Id:      "pkgA",
				Version: "1.2.3",
			},
			{
				Id:      "pkgB",
				Version: "2.2.3",
			},
		},
		GitRepo: "GitRepo",
		Archives: []Archive{
			{
				OS:         "OS-1",
				Arch:       "Arch-1",
				URL:        "URL",
				Content:    "Content",
				Build:      "Build",
				ReadmeUrl:  "ReadmeUrl",
				ForceClean: true,
				Dir:        "Dir",
			},
			{
				OS:         "OS-2",
				Arch:       "Arch-2",
				URL:        "URL",
				Content:    "Content",
				Build:      "Build",
				ReadmeUrl:  "ReadmeUrl",
				ForceClean: true,
				Dir:        "Dir",
			},
		},
		Hidden:            true,
		PackageType:       "PackageType",
		Tags:              []string{"tag-1", "tag-2", "tag-3"},
		CompatibleVersion: "CompatibleVersion",
	}

	localPkg := pkg.ConvertToLocalPackage()
	otherPkg := LocalPackage{
		Package: Package{
			Id:                "Id",
			InstallerType:     "InstallerType",
			Label:             "Label",
			Description:       "Description",
			Version:           "Version",
			PackageType:       "PackageType",
			CompatibleVersion: "CompatibleVersion",
		},
	}
	assert.True(t, otherPkg.DeepEqual(*localPkg))
}

func TestLocalPkgEqual(t *testing.T) {
	localPkg1 := LocalPackage{
		Package: Package{
			Id:      "id",
			Version: "1.2.3",
			Label:   "lbl",
			Dependencies: []DependencyManifest{
				{
					Id:      "dep-1",
					Version: "2.2.3",
				},
			},
		},
		Path: "install-path",
		Subpackages: []LocalSubPackage{
			{
				Id:      "id-1",
				Path:    "local path",
				Version: "1.2.3",
			},
		},
	}
	localPkg2 := LocalPackage{
		Package: Package{
			Id:      "id",
			Version: "1.2.3",
			Label:   "lbl",
			Dependencies: []DependencyManifest{
				{
					Id:      "dep-1",
					Version: "2.2.3",
				},
			},
		},
		Path: "install-path",
		Subpackages: []LocalSubPackage{
			{
				Id:      "id-1",
				Path:    "local path",
				Version: "1.2.3",
			},
		},
	}
	localPkg3 := LocalPackage{
		Package: Package{
			Id:      "id",
			Version: "1.2.3",
			Label:   "lbl",
			Dependencies: []DependencyManifest{
				{
					Id:      "dep",
					Version: "2.2.3",
				},
			},
		},
		Path: "install-path",
		Subpackages: []LocalSubPackage{
			{
				Id:      "id-",
				Path:    "local path",
				Version: "1.2.3",
			},
		},
	}
	assert.True(t, localPkg1.DeepEqual(localPkg2))
	assert.False(t, localPkg1.DeepEqual(localPkg3))
}

// Created by GitHub Copilot
// TestPartialEqual tests the PartialEqual function
func TestPartialEqual(t *testing.T) {
	tests := []struct {
		name        string
		pkg         LocalPackage
		other       LocalPackage
		expected    bool
		description string
	}{
		{
			name: "identical packages",
			pkg: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			expected:    true,
			description: "should return true for packages with same id, version, and path",
		},
		{
			name: "different id",
			pkg: LocalPackage{
				Package: Package{
					Id:      "test-package-1",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "test-package-2",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			expected:    false,
			description: "should return false when ids are different",
		},
		{
			name: "different version",
			pkg: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "2.0.0",
				},
				Path: "/test/path",
			},
			expected:    false,
			description: "should return false when versions are different",
		},
		{
			name: "different path",
			pkg: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "1.0.0",
				},
				Path: "/test/path1",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "1.0.0",
				},
				Path: "/test/path2",
			},
			expected:    false,
			description: "should return false when paths are different",
		},
		{
			name: "empty id both packages",
			pkg: LocalPackage{
				Package: Package{
					Id:      "",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			expected:    true,
			description: "should return true when both packages have empty id but same version and path",
		},
		{
			name: "empty version both packages",
			pkg: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "",
				},
				Path: "/test/path",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "",
				},
				Path: "/test/path",
			},
			expected:    true,
			description: "should return true when both packages have empty version but same id and path",
		},
		{
			name: "empty path both packages",
			pkg: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "1.0.0",
				},
				Path: "",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "test-package",
					Version: "1.0.0",
				},
				Path: "",
			},
			expected:    true,
			description: "should return true when both packages have empty path but same id and version",
		},
		{
			name: "all fields empty",
			pkg: LocalPackage{
				Package: Package{
					Id:      "",
					Version: "",
				},
				Path: "",
			},
			other: LocalPackage{
				Package: Package{
					Id:      "",
					Version: "",
				},
				Path: "",
			},
			expected:    true,
			description: "should return true when all compared fields are empty in both packages",
		},
		{
			name: "different installer types same other fields",
			pkg: LocalPackage{
				Package: Package{
					Id:            "test-package",
					Version:       "1.0.0",
					InstallerType: "type1",
				},
				Path: "/test/path",
			},
			other: LocalPackage{
				Package: Package{
					Id:            "test-package",
					Version:       "1.0.0",
					InstallerType: "type2",
				},
				Path: "/test/path",
			},
			expected:    true,
			description: "should return true when id, version, and path match (installer type not compared)",
		},
		{
			name: "different other fields same compared fields",
			pkg: LocalPackage{
				Package: Package{
					Id:          "test-package",
					Version:     "1.0.0",
					Label:       "Label 1",
					Description: "Description 1",
					Reference:   "ref1",
				},
				Path:      "/test/path",
				Overwrite: true,
			},
			other: LocalPackage{
				Package: Package{
					Id:          "test-package",
					Version:     "1.0.0",
					Label:       "Label 2",
					Description: "Description 2",
					Reference:   "ref2",
				},
				Path:      "/test/path",
				Overwrite: false,
			},
			expected:    true,
			description: "should return true when only id, version, and path match (other fields ignored)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.pkg.PartialEqual(tt.other)
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// TestPartialEqualEdgeCases tests edge cases for PartialEqual function
func TestPartialEqualEdgeCases(t *testing.T) {
	// Test with special characters in paths
	pkg1 := LocalPackage{
		Package: Package{
			Id:      "test-package",
			Version: "1.0.0",
		},
		Path: "/path/with spaces/and-special@chars#",
	}
	pkg2 := LocalPackage{
		Package: Package{
			Id:      "test-package",
			Version: "1.0.0",
		},
		Path: "/path/with spaces/and-special@chars#",
	}

	assert.True(t, pkg1.PartialEqual(pkg2), "should handle special characters in paths")

	// Test with Unicode characters
	pkg3 := LocalPackage{
		Package: Package{
			Id:      "тест-пакет",
			Version: "1.0.0",
		},
		Path: "/тест/путь",
	}
	pkg4 := LocalPackage{
		Package: Package{
			Id:      "тест-пакет",
			Version: "1.0.0",
		},
		Path: "/тест/путь",
	}

	assert.True(t, pkg3.PartialEqual(pkg4), "should handle Unicode characters")

	// Test with very long strings
	longId := strings.Repeat("a", 1000)
	longVersion := strings.Repeat("1.0.", 100) + "0"
	longPath := "/" + strings.Repeat("path/", 100)

	pkg5 := LocalPackage{
		Package: Package{
			Id:      longId,
			Version: longVersion,
		},
		Path: longPath,
	}
	pkg6 := LocalPackage{
		Package: Package{
			Id:      longId,
			Version: longVersion,
		},
		Path: longPath,
	}

	assert.True(t, pkg5.PartialEqual(pkg6), "should handle very long strings")
}

// Created by GitHub Copilot
// TestLocalSubPackageEqual tests the Equal function for LocalSubPackage
func TestLocalSubPackageEqual(t *testing.T) {
	tests := []struct {
		name        string
		pkg         LocalSubPackage
		other       LocalSubPackage
		expected    bool
		description string
	}{
		{
			name: "identical subpackages",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			expected:    true,
			description: "should return true for identical subpackages",
		},
		{
			name: "different id",
			pkg: LocalSubPackage{
				Id:      "test-subpackage-1",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage-2",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			expected:    false,
			description: "should return false when ids are different",
		},
		{
			name: "different version",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "2.0.0",
				Path:    "/test/path",
			},
			expected:    false,
			description: "should return false when versions are different",
		},
		{
			name: "different path",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path1",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path2",
			},
			expected:    false,
			description: "should return false when paths are different",
		},
		{
			name: "empty version in both",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "",
				Path:    "/test/path",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "",
				Path:    "/test/path",
			},
			expected:    true,
			description: "should return true when both have empty version but same id and path",
		},
		{
			name: "empty path in both",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "",
			},
			expected:    true,
			description: "should return true when both have empty path but same id and version",
		},
		{
			name: "all fields empty",
			pkg: LocalSubPackage{
				Id:      "",
				Version: "",
				Path:    "",
			},
			other: LocalSubPackage{
				Id:      "",
				Version: "",
				Path:    "",
			},
			expected:    true,
			description: "should return true when all fields are empty in both subpackages",
		},
		{
			name: "empty version vs non-empty version",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "",
				Path:    "/test/path",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			expected:    false,
			description: "should return false when one has empty version and other doesn't",
		},
		{
			name: "empty path vs non-empty path",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "",
			},
			other: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			expected:    false,
			description: "should return false when one has empty path and other doesn't",
		},
		{
			name: "whitespace differences",
			pkg: LocalSubPackage{
				Id:      "test-subpackage",
				Version: "1.0.0",
				Path:    "/test/path",
			},
			other: LocalSubPackage{
				Id:      " test-subpackage ",
				Version: " 1.0.0 ",
				Path:    " /test/path ",
			},
			expected:    false,
			description: "should return false when fields have whitespace differences",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.pkg.Equal(tt.other)
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// TestLocalSubPackageEqualEdgeCases tests edge cases for LocalSubPackage Equal function
func TestLocalSubPackageEqualEdgeCases(t *testing.T) {
	// Test with special characters
	pkg1 := LocalSubPackage{
		Id:      "test@package#with$special%chars",
		Version: "1.0.0-alpha+build.123",
		Path:    "/path/with spaces/and-special@chars#",
	}
	pkg2 := LocalSubPackage{
		Id:      "test@package#with$special%chars",
		Version: "1.0.0-alpha+build.123",
		Path:    "/path/with spaces/and-special@chars#",
	}

	assert.True(t, pkg1.Equal(pkg2), "should handle special characters correctly")

	// Test with Unicode characters
	pkg3 := LocalSubPackage{
		Id:      "тест-подпакет",
		Version: "версия-1.0.0",
		Path:    "/тест/путь",
	}
	pkg4 := LocalSubPackage{
		Id:      "тест-подпакет",
		Version: "версия-1.0.0",
		Path:    "/тест/путь",
	}

	assert.True(t, pkg3.Equal(pkg4), "should handle Unicode characters correctly")

	// Test with very long strings
	longId := strings.Repeat("subpackage-", 100)
	longVersion := strings.Repeat("1.0.", 100) + "0"
	longPath := "/" + strings.Repeat("subpath/", 100)

	pkg5 := LocalSubPackage{
		Id:      longId,
		Version: longVersion,
		Path:    longPath,
	}
	pkg6 := LocalSubPackage{
		Id:      longId,
		Version: longVersion,
		Path:    longPath,
	}

	assert.True(t, pkg5.Equal(pkg6), "should handle very long strings correctly")

	// Test case sensitivity
	pkg7 := LocalSubPackage{
		Id:      "Test-Package",
		Version: "1.0.0",
		Path:    "/Test/Path",
	}
	pkg8 := LocalSubPackage{
		Id:      "test-package",
		Version: "1.0.0",
		Path:    "/test/path",
	}

	assert.False(t, pkg7.Equal(pkg8), "should be case sensitive")

	// Test with newlines and tabs
	pkg9 := LocalSubPackage{
		Id:      "test\npackage",
		Version: "1.0\t0",
		Path:    "/test\n/path",
	}
	pkg10 := LocalSubPackage{
		Id:      "test\npackage",
		Version: "1.0\t0",
		Path:    "/test\n/path",
	}

	assert.True(t, pkg9.Equal(pkg10), "should handle newlines and tabs correctly")
}

// TestLocalSubPackageEqualWithSelf tests comparing a subpackage with itself
func TestLocalSubPackageEqualWithSelf(t *testing.T) {
	pkg := LocalSubPackage{
		Id:      "test-subpackage",
		Version: "1.2.3",
		Path:    "/some/test/path",
	}

	assert.True(t, pkg.Equal(pkg), "should return true when comparing subpackage with itself")
}

func TestLocalSubPackageIdVersion(t *testing.T) {
	pkg := LocalSubPackage{
		Id:      "test-subpackage",
		Version: "1.2.3",
		Path:    "/some/test/path",
	}
	assert.Equal(t, "test-subpackage/1.2.3", pkg.IdVersion(), "should return id/version format for subpackage")
}
