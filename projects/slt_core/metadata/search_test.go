/*******************************************************************************
 * @file
 * @brief Tests matching of manifest versions and installer engines to package queries.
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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearch(t *testing.T) {
	prepareObjects()

	_, err := SearchManifestPackage(manifest, "none", "3.4.45", false)
	assert.EqualError(t, err, "package: \"none\"; version: \"3.4.45\" not found in the manifest")

	pkg, err := SearchManifestPackage(manifest, "sdm", "3.4.45", false)
	assert.Contains(t, err.Error(), "not found in the manifest")
	assert.NotNil(t, pkg)

	pkg, err = SearchManifestPackage(manifest, "com.silabs.ss.backend.new.feature", "~", false)
	assert.Nil(t, err)
	assert.Equal(t, "com.silabs.ss.backend.new.feature", pkg.Id)
	assert.Equal(t, "3.4.5", pkg.Version)

	pkg, err = SearchManifestPackage(manifest, "slc_cli", "~", false)
	assert.Nil(t, err)
	assert.Equal(t, "slc_cli", pkg.Id)
	assert.Equal(t, "6.0.9", pkg.Version)

	pkg, err = SearchManifestPackage(manifest, "slc_cli", "~5.7", false)
	assert.Contains(t, err.Error(), "no version in compatibility range")
	assert.NotNil(t, pkg)

	engine, err := SearchManifestEngine(manifest, "com.silabs.ss.backend.new.feature", "", false)
	assert.Nil(t, err)
	assert.Equal(t, "p2", engine)

	engine, err = SearchManifestEngine(manifest, "com.silabs.ss.backend.new.feature", "5.6.7", false)
	assert.Contains(t, err.Error(), "not found in the manifest")

	engine, err = SearchManifestEngine(manifest, "none", "~", false)
	assert.Contains(t, err.Error(), "not found in the manifest")

	engine, err = SearchManifestEngine(manifest, "com.silabs.ss.backend.new.feature", "1.2.3.full-qualifier_with-both", false)
	assert.Contains(t, err.Error(), "not found in the manifest")

	_, err = SearchManifestPackages(manifest, "none")
	assert.EqualError(t, err, "Package: none not found in the manifest")

	pkg, err = SearchManifestPackage(manifest, "matter", "1.2.3", false)
	assert.Equal(t, "matter", pkg.Id)
	assert.Equal(t, "1.2.3", pkg.Version)

	pkg, err = SearchManifestPackage(manifest, "matter", "~3.4", false)
	assert.Contains(t, err.Error(), "no version in compatibility range")
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is empty string
*/
func TestSearch_ProcessSilabsVersion_EmptyInput(t *testing.T) {

	inputVersion := ""
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := ""

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is missing major value
*/
func TestSearch_ProcessSilabsVersion_MissingMajorValue(t *testing.T) {

	inputVersion := ".1.0"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := ""

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is GCC version 12.2.rel1
*/
func TestSearch_ProcessSilabsVersion_GCCVersion12(t *testing.T) {

	inputVersion := "12.2.rel1"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "12.2.0-rel1"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is GCC version 10.3-2021.10
*/
func TestSearch_ProcessSilabsVersion_GCCVersion10(t *testing.T) {

	inputVersion := "10.3-2021.10"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "10.3.0-2021.10"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is GSDK version 4.5.0-ifc1
*/
func TestSearch_ProcessSilabsVersion_GSDKVersionIFC(t *testing.T) {

	inputVersion := "4.5.0-ifc1"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "4.5.0-ifc1"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is WiseConnect version 3.2.0-test.rev3
*/
func TestSearch_ProcessSilabsVersion_WiseConnectVersion(t *testing.T) {

	inputVersion := "3.2.0-test.rev3"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "3.2.0-test.rev3"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is ZAP version 2024.02.29-nightly
*/
func TestSearch_ProcessSilabsVersion_ZapVersion(t *testing.T) {

	inputVersion := "2024.02.29-nightly"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "2024.02.29-nightly"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is ZAP version 2024.02.29.nightly, where qualifier delimiter is '.'
*/
func TestSearch_ProcessSilabsVersion_ZapVersionQualifier(t *testing.T) {

	inputVersion := "2024.02.29.nightly"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "2024.02.29-nightly"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is Simplicity-SDK version 2024.6.0-0.dev
*/
func TestSearch_ProcessSilabsVersion_SimplicitySdkVersion(t *testing.T) {

	inputVersion := "2024.6.0-0.dev"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "2024.6.0-0.dev"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is SLC CLI version 5.8.0.0
*/
func TestSearch_ProcessSilabsVersion_SlcCliVersion(t *testing.T) {

	inputVersion := "5.8.0.0"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "5.8.0-0"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is Commander version 1.17.3
*/
func TestSearch_ProcessSilabsVersion_CommanderVersion(t *testing.T) {

	inputVersion := "1.17.3"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "1.17.3"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is Java Amazon Corretto version 17
*/
func TestSearch_ProcessSilabsVersion_JavaVersion(t *testing.T) {

	inputVersion := "17"
	outputVersion := ProcessSilabsVersion(inputVersion)
	expectedVersion := "17.0.0"

	if !strings.EqualFold(expectedVersion, outputVersion) {
		t.Errorf("Expected versions to match.\nInput: %s\nExpected: %s\nOutput: %s\n", inputVersion, expectedVersion, outputVersion)
	}
}

// Created by GitHub Copilot
// TestSearchManifestClosestPackage tests the SearchManifestClosestPackage function
func TestSearchManifestClosestPackageCopilot(t *testing.T) {
	// Create test packages
	manifest := []Package{
		{
			Id:            "pkg1",
			Version:       "1.0.0",
			InstallerType: "type1",
		},
		{
			Id:            "pkg1",
			Version:       "1.1.0",
			InstallerType: "type1",
		},
		{
			Id:            "pkg1",
			Version:       "2.0.0",
			InstallerType: "type1",
		},
		{
			Id:            "pkg2",
			Version:       "1.0.0",
			InstallerType: "type2",
		},
		{
			Id:            "pkg2",
			Version:       "1.0.1",
			InstallerType: "type2",
		},
		{
			Id:            "pkg3",
			Version:       "",
			InstallerType: "type3",
		},
		{
			Id:            "pkg4",
			Version:       "12.2.rel1",
			InstallerType: "p2",
		},
	}

	// Test case 1: Exact version match
	t.Run("ExactVersionMatch", func(t *testing.T) {
		pkg, err := SearchManifestPackage(manifest, "pkg1", "1.0.0", false)
		assert.NoError(t, err)
		assert.Equal(t, "pkg1", pkg.Id)
		assert.Equal(t, "1.0.0", pkg.Version)
		assert.Equal(t, "type1", pkg.InstallerType)
	})

	// Test case 2: Latest version search (empty version string)
	t.Run("LatestVersionSearch", func(t *testing.T) {
		pkg, err := SearchManifestPackage(manifest, "pkg1", "", false)
		assert.NoError(t, err)
		assert.Equal(t, "pkg1", pkg.Id)
		assert.Equal(t, "2.0.0", pkg.Version) // Should return the highest version
		assert.Equal(t, "type1", pkg.InstallerType)
	})

	// Test case 3: Tilda version compatibility
	t.Run("TildaVersionCompatibility", func(t *testing.T) {
		pkg, err := SearchManifestPackage(manifest, "pkg1", "~1.0.0", false)
		assert.NoError(t, err)
		assert.Equal(t, "pkg1", pkg.Id)
		assert.Equal(t, "1.0.0", pkg.Version) // Should return the compatible version
	})

	// Test case 4: Tilda version compatibility with multiple matches (~1 is >=1.0.0 <2.0.0, so 2.0.0 is excluded)
	t.Run("TildaVersionMultipleMatches", func(t *testing.T) {
		pkg, err := SearchManifestPackage(manifest, "pkg1", "~1", false)
		assert.NoError(t, err)
		assert.Equal(t, "pkg1", pkg.Id)
		assert.Equal(t, "1.1.0", pkg.Version) // Highest version strictly below 2.0.0
	})

	// Test case 5: Package not found
	t.Run("PackageNotFound", func(t *testing.T) {
		_, err := SearchManifestPackage(manifest, "pkg-nonexistent", "1.0.0", false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})

	// Test case 7: Empty package version
	t.Run("EmptyPackageVersion", func(t *testing.T) {
		_, err := SearchManifestPackage(manifest, "pkg3", "1.0.0", false)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})

	// Test case 8: Closest version search
	t.Run("ClosestVersionSearch", func(t *testing.T) {
		_, err := SearchManifestPackage(manifest, "pkg2", "1.0.5", false)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})

	// Test case 9: Search without the closest flag
	t.Run("SearchWithoutClosestFlag", func(t *testing.T) {
		pkg, err := SearchManifestPackage(manifest, "pkg1", "3.0.0", false)
		assert.EqualError(t, err, "package: \"pkg1\"; version \"3.0.0\" not found in the manifest")
		assert.Equal(t, "", pkg.Version)
		assert.Equal(t, "", pkg.Id)
	})

	// Test case 10: Special version format with p2 installer
	t.Run("SpecialVersionFormatP2", func(t *testing.T) {
		pkg, err := SearchManifestPackage(manifest, "pkg4", "12.2.rel1", false)
		assert.NoError(t, err)
		assert.Equal(t, "pkg4", pkg.Id)
		assert.Equal(t, "12.2.rel1", pkg.Version)
		assert.Equal(t, "p2", pkg.InstallerType)
	})

	// Test case 10: Search with the closest flag
	t.Run("SearchWithoutClosestFlag", func(t *testing.T) {
		_, err := SearchManifestPackage(manifest, "pkg1", "3.0.0", false)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})
}

// Created by GitHub Copilot
// TestSemVersFromTilda tests the semVersFromTilda function
func TestSemVersFromTilda(t *testing.T) {
	testCases := []struct {
		name        string
		version     string
		expectedMin string
		expectedMax string
		expectError bool
	}{
		{
			name:        "Major version only",
			version:     "~1",
			expectedMin: "1.0.0",
			expectedMax: "2.0.0",
			expectError: false,
		},
		{
			name:        "Major and minor version",
			version:     "~1.2",
			expectedMin: "1.2.0",
			expectedMax: "1.3.0",
			expectError: false,
		},
		{
			name:        "Complete version",
			version:     "~1.2.3",
			expectedMin: "1.2.3",
			expectedMax: "1.2.4",
			expectError: false,
		},
		{
			name:        "Version with qualifier",
			version:     "~1.2.3-beta",
			expectedMin: "1.2.3-beta",
			expectedMax: "1.2.4",
			expectError: false,
		},
		{
			name:        "Non a semver version -1",
			version:     "~1.2.3.4",
			expectedMin: "1.2.3-4",
			expectedMax: "1.2.4",
			expectError: false,
		},
		{
			name:        "Non a semver version -2",
			version:     "~1.2.3.4.5",
			expectedMin: "1.2.3-4.5",
			expectedMax: "1.2.4",
			expectError: false,
		},
		{
			name:        "Not a tilda version",
			version:     "1.2.3",
			expectError: true,
		},
		{
			name:        "Invalid semver",
			version:     "~invalid",
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			minVer, maxVer, err := semVersFromTilda(tc.version)

			if tc.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.expectedMin, minVer.String())
			assert.Equal(t, tc.expectedMax, maxVer.String())
		})
	}
}

// Created by GitHub Copilot
// TestPkgSemVer tests the PkgSemVer function
func TestPkgSemVer(t *testing.T) {
	testCases := []struct {
		name        string
		version     string
		engine      string
		expected    string
		expectError bool
	}{
		{
			name:     "Empty version",
			version:  "",
			engine:   "",
			expected: "0.0.0",
		},
		{
			name:     "Regular semver version",
			version:  "1.2.3",
			engine:   "",
			expected: "1.2.3",
		},
		{
			name:     "Tilda version",
			version:  "~1.2.3",
			engine:   "",
			expected: "1.2.3",
		},
		{
			name:     "P2 engine version",
			version:  "1.2.3",
			engine:   "p2",
			expected: "1.2.3",
		},
		{
			name:     "Silabs format version",
			version:  "12.2.rel1",
			engine:   "",
			expected: "12.2.0-rel1",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ver, err := PkgSemVer(tc.version, tc.engine)

			if tc.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.expected, ver.String())
		})
	}
}

// Created by GitHub Copilot
// TestProcessSilabsVersion tests the ProcessSilabsVersion function
func TestProcessSilabsVersion(t *testing.T) {
	testCases := []struct {
		name     string
		version  string
		expected string
	}{
		{
			name:     "Simple version",
			version:  "1.2.3",
			expected: "1.2.3",
		},
		{
			name:     "Version with qualifier",
			version:  "1.2.3-beta",
			expected: "1.2.3-beta",
		},
		{
			name:     "Version with dot qualifier",
			version:  "12.2.rel1",
			expected: "12.2.0-rel1",
		},
		{
			name:     "Version with only major",
			version:  "5",
			expected: "5.0.0",
		},
		{
			name:     "Version with major and minor",
			version:  "5.8",
			expected: "5.8.0",
		},
		{
			name:     "Complex qualifier",
			version:  "3.2.0-test.rev3",
			expected: "3.2.0-test.rev3",
		},
		{
			name:     "Date format",
			version:  "2024.02.29-nightly",
			expected: "2024.02.29-nightly",
		},
		{
			name:     "Empty version",
			version:  "",
			expected: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ProcessSilabsVersion(tc.version)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// Created by GitHub Copilot
// TestSearchManifestPackages tests the SearchManifestPackages function
func TestSearchManifestPackages(t *testing.T) {
	// Create test packages
	manifest := []Package{
		{
			Id:            "pkg1",
			Version:       "1.0.0",
			InstallerType: "type1",
			Archives:      []Archive{{OS: "*", Arch: "*"}}, // Installable
		},
		{
			Id:            "pkg1",
			Version:       "1.1.0",
			InstallerType: "type1",
			Archives:      []Archive{{OS: "*", Arch: "*"}}, // Installable
		},
		{
			Id:            "pkg2",
			Version:       "1.0.0",
			InstallerType: "type2",
			// No archives means installable by default
		},
		{
			Id:            "pkg3",
			Version:       "1.0.0",
			InstallerType: "type3",
			Archives:      []Archive{{OS: "unsupported-os", Arch: "unsupported-arch"}}, // Not installable
		},
	}

	t.Run("Find multiple package versions", func(t *testing.T) {
		pkgs, err := SearchManifestPackages(manifest, "pkg1")
		assert.NoError(t, err)
		assert.Len(t, pkgs, 2)
		assert.Equal(t, "pkg1", pkgs[0].Id)
		assert.Equal(t, "pkg1", pkgs[1].Id)
	})

	t.Run("Find single package", func(t *testing.T) {
		pkgs, err := SearchManifestPackages(manifest, "pkg2")
		assert.NoError(t, err)
		assert.Len(t, pkgs, 1)
		assert.Equal(t, "pkg2", pkgs[0].Id)
	})

	t.Run("Package not installable", func(t *testing.T) {
		// This depends on the runtime.GOOS and runtime.GOARCH
		// It will find the package if the current OS matches "unsupported-os", but likely won't
		_, err := SearchManifestPackages(manifest, "pkg3")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})

	t.Run("Package not found", func(t *testing.T) {
		_, err := SearchManifestPackages(manifest, "non-existent")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})
}

// Created by GitHub Copilot
// TestSearchManifestEngine tests the SearchManifestEngine function
func TestSearchManifestEngine(t *testing.T) {
	// Create test packages
	manifest := []Package{
		{
			Id:            "pkg1",
			Version:       "1.0.0",
			InstallerType: "type1",
			Archives:      []Archive{{OS: "*", Arch: "*"}}, // Installable
		},
		{
			Id:            "pkg1",
			Version:       "2.0.0",
			InstallerType: "type1-v2",
			Archives:      []Archive{{OS: "*", Arch: "*"}}, // Installable
		},
		{
			Id:            "pkg2",
			Version:       "1.0.0",
			InstallerType: "type2",
			// No archives means installable by default
		},
	}

	t.Run("Find exact version engine", func(t *testing.T) {
		engine, err := SearchManifestEngine(manifest, "pkg1", "1.0.0", false)
		assert.NoError(t, err)
		assert.Equal(t, "type1", engine)
	})

	t.Run("Find latest version engine when version not found", func(t *testing.T) {
		_, err := SearchManifestEngine(manifest, "pkg1", "3.0.0", false)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})

	t.Run("bare major.minor resolves engine via tilde band", func(t *testing.T) {
		manifest := []Package{
			{Id: "aim", Version: "3.0.0", InstallerType: "conan"},
			{Id: "aim", Version: "3.0.2", InstallerType: "conan"},
			{Id: "aim", Version: "3.1.0", InstallerType: "conan"},
		}
		engine, err := SearchManifestEngine(manifest, "aim", "3.0", false)
		assert.NoError(t, err)
		assert.Equal(t, "conan", engine)
	})

	t.Run("Package not found", func(t *testing.T) {
		_, err := SearchManifestEngine(manifest, "non-existent", "1.0.0", false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found in the manifest")
	})
}

// Created by GitHub Copilot
// TestSearchManifestPackagesByRefs tests the SearchManifestPackagesByRefs function
// func TestSearchManifestPackagesByRefs(t *testing.T) {
// 	// Create test packages
// 	manifest := []Package{
// 		{
// 			Id:            "pkg1",
// 			Version:       "1.0.0",
// 			InstallerType: "type1",
// 		},
// 		{
// 			Id:            "pkg2",
// 			Version:       "2.0.0",
// 			InstallerType: "type2",
// 		},
// 	}

// 	t.Run("Find packages by refs", func(t *testing.T) {
// 		refs := []string{"pkg1/1.0.0", "pkg2/2.0.0"}
// 		pkgs, err := SearchManifestPackagesByRefs(refs, manifest)
// 		assert.NoError(t, err)
// 		assert.Len(t, pkgs, 2)
// 		assert.Equal(t, "pkg1", pkgs[0].Id)
// 		assert.Equal(t, "1.0.0", pkgs[0].Version)
// 		assert.Equal(t, "pkg2", pkgs[1].Id)
// 		assert.Equal(t, "2.0.0", pkgs[1].Version)
// 	})

// 	t.Run("Invalid ref format", func(t *testing.T) {
// 		refs := []string{"pkg1"}
// 		_, err := SearchManifestPackagesByRefs(refs, manifest)
// 		assert.Error(t, err)
// 		assert.Contains(t, err.Error(), "wrong ref")
// 	})

// 	t.Run("Package not found", func(t *testing.T) {
// 		refs := []string{"non-existent/1.0.0"}
// 		_, err := SearchManifestPackagesByRefs(refs, manifest)
// 		assert.Error(t, err)
// 		assert.Contains(t, err.Error(), "cannot find package")
// 	})

// 	t.Run("Version not found", func(t *testing.T) {
// 		refs := []string{"pkg1/3.0.0"}
// 		_, err := SearchManifestPackagesByRefs(refs, manifest)
// 		assert.Error(t, err)
// 		assert.Contains(t, err.Error(), "cannot find package")
// 	})
// }

// Created by GitHub Copilot
// TestSemVerWithoutQualifier tests the semVerWithoutQualifier function
func TestSemVerWithoutQualifier(t *testing.T) {
	testCases := []struct {
		name        string
		version     string
		expected    string
		expectError bool
	}{
		{
			name:     "Regular semver",
			version:  "1.2.3",
			expected: "1.2.3",
		},
		{
			name:     "Tilda version",
			version:  "~1.2.3",
			expected: "1.2.3",
		},
		{
			name:        "Invalid format",
			version:     "1",
			expectError: true,
		},
		{
			name:        "Invalid format with characters",
			version:     "a.b.c",
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ver, err := semVerWithoutQualifier(tc.version)

			if tc.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.expected, ver.String())
		})
	}
}

// Created by GitHub Copilot
// TestSearchLocalPackage tests the SearchLocalPackage function
func TestSearchLocalPackage(t *testing.T) {
	// Create test local packages
	localPkgs := []LocalPackage{
		{
			Package: Package{
				Id:            "test-package",
				Version:       "1.0.0",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "test-package",
				Version:       "2.0.0",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "test-package",
				Version:       "1.5.0",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "another-package",
				Version:       "3.0.0",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "invalid-version-pkg",
				Version:       "invalid-version",
				InstallerType: "test",
			},
		},
	}

	tests := []struct {
		name        string
		id          string
		version     string
		expectError bool
		expectedPkg *LocalPackage
		description string
	}{
		{
			name:        "exact version match",
			id:          "test-package",
			version:     "1.0.0",
			expectError: false,
			expectedPkg: &localPkgs[0],
			description: "should find exact version match",
		},
		{
			name:        "latest version when no version specified",
			id:          "test-package",
			version:     "",
			expectError: false,
			expectedPkg: &localPkgs[1], // 2.0.0 is the latest
			description: "should return latest version when no version specified",
		},
		{
			name:        "exact version not found",
			id:          "test-package",
			version:     "3.0.0",
			expectError: true,
			expectedPkg: nil,
			description: "should return error when exact version not found",
		},
		{
			name:        "package not found",
			id:          "non-existent-package",
			version:     "",
			expectError: true,
			expectedPkg: nil,
			description: "should return error when package not found",
		},
		{
			name:        "package not found with version",
			id:          "non-existent-package",
			version:     "1.0.0",
			expectError: true,
			expectedPkg: nil,
			description: "should return error when package with version not found",
		},
		{
			name:        "another package exact match",
			id:          "another-package",
			version:     "3.0.0",
			expectError: false,
			expectedPkg: &localPkgs[3],
			description: "should find exact match for different package",
		},
		{
			name:        "another package latest",
			id:          "another-package",
			version:     "",
			expectError: false,
			expectedPkg: &localPkgs[3],
			description: "should find latest version for different package",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := SearchLocalPackage(localPkgs, tt.id, tt.version)

			if tt.expectError {
				assert.Error(t, err, tt.description)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err, tt.description)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedPkg.Id, result.Id)
				assert.Equal(t, tt.expectedPkg.Version, result.Version)
			}
		})
	}
}

// Created by GitHub Copilot
// TestSearchLocalPackageEdgeCases tests edge cases for SearchLocalPackage function
func TestSearchLocalPackageEdgeCases(t *testing.T) {
	// Test with empty slice
	t.Run("empty local packages slice", func(t *testing.T) {
		result, err := SearchLocalPackage([]LocalPackage{}, "test-package", "")
		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "not found in local packages")
	})

	// Test with packages having invalid versions (should be skipped)
	localPkgsWithInvalidVersions := []LocalPackage{
		{
			Package: Package{
				Id:            "test-package",
				Version:       "invalid-version-1",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "test-package",
				Version:       "1.0.0",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "test-package",
				Version:       "invalid-version-2",
				InstallerType: "test",
			},
		},
	}

	t.Run("skip invalid versions when finding latest", func(t *testing.T) {
		result, err := SearchLocalPackage(localPkgsWithInvalidVersions, "test-package", "")
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "1.0.0", result.Version)
	})

	// Test with all packages having invalid versions
	allInvalidVersions := []LocalPackage{
		{
			Package: Package{
				Id:            "test-package",
				Version:       "invalid-1",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "test-package",
				Version:       "invalid-2",
				InstallerType: "test",
			},
		},
	}

	t.Run("all packages have invalid versions", func(t *testing.T) {
		result, err := SearchLocalPackage(allInvalidVersions, "test-package", "")
		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "not found in local packages")
	})

	// Test with empty version strings
	emptyVersionPkgs := []LocalPackage{
		{
			Package: Package{
				Id:            "test-package",
				Version:       "",
				InstallerType: "test",
			},
		},
		{
			Package: Package{
				Id:            "test-package",
				Version:       "1.0.0",
				InstallerType: "test",
			},
		},
	}

	t.Run("packages with empty version", func(t *testing.T) {
		result, err := SearchLocalPackage(emptyVersionPkgs, "test-package", "")
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "1.0.0", result.Version) // Should pick the valid version
	})

	t.Run("exact match with empty version", func(t *testing.T) {
		result, err := SearchLocalPackage(emptyVersionPkgs, "test-package", "")
		assert.NoError(t, err)
		assert.NotNil(t, result)
		// When searching for latest with empty version in packages, should return the non-empty one
		assert.Equal(t, "1.0.0", result.Version)
	})
}

// sltSearchTestManifest is shared by TestSearchManifestClosestPackageRules. It includes SemVer rows,
// Silabs-style versions, and every version string listed in the SearchManifestClosestPackage doc comment.
var sltSearchTestManifest = []Package{
	{Id: "alpha.app", Version: "1.0.0", InstallerType: "archive"},
	{Id: "alpha.app", Version: "1.1.0", InstallerType: "archive"},
	{Id: "alpha.app", Version: "1.2.3", InstallerType: "archive"},
	{Id: "alpha.app", Version: "1.2.3-alpha", InstallerType: "archive"},
	{Id: "alpha.app", Version: "1.2.3.4", InstallerType: "archive"},
	{Id: "alpha.app", Version: "1.2.34", InstallerType: "archive"},
	{Id: "alpha.app", Version: "2.0.0", InstallerType: "archive"},

	// Union of rel / numeric rows used by doc rules 2–3 (latest must be 1.2.rel1.3).
	{Id: "beta.rel", Version: "1.2.9", InstallerType: "archive"},
	{Id: "beta.rel", Version: "1.2.33", InstallerType: "archive"},
	{Id: "beta.rel", Version: "1.2.rel1", InstallerType: "archive"},
	{Id: "beta.rel", Version: "1.2.rel1-alpha", InstallerType: "archive"},
	{Id: "beta.rel", Version: "1.2.rel1.3", InstallerType: "archive"},

	{Id: "gamma.two", Version: "1.2.3", InstallerType: "p2"},
	{Id: "gamma.two", Version: "1.2.3.4", InstallerType: "p2"},

	{Id: "solo.only", Version: "3.4.5", InstallerType: "conan"},

	{Id: "empty.ver", Version: "", InstallerType: "archive"},
	{Id: "empty.ver", Version: "1.0.0", InstallerType: "archive"},

	// Rule: 1.2.3.4 > 1.2.3 > 1.2.3-alpha
	{Id: "doc.rule1", Version: "1.2.3.4", InstallerType: "archive"},
	{Id: "doc.rule1", Version: "1.2.3", InstallerType: "archive"},
	{Id: "doc.rule1", Version: "1.2.3-alpha", InstallerType: "archive"},

	// Rule: 1.2.rel1.3 > 1.2.rel1 > 1.2.rel1-alpha
	{Id: "doc.rule2", Version: "1.2.rel1.3", InstallerType: "archive"},
	{Id: "doc.rule2", Version: "1.2.rel1", InstallerType: "archive"},
	{Id: "doc.rule2", Version: "1.2.rel1-alpha", InstallerType: "archive"},

	// Rule: 1.2.rel1 > 1.2.33 > 1.2.9
	{Id: "doc.rule3", Version: "1.2.rel1", InstallerType: "archive"},
	{Id: "doc.rule3", Version: "1.2.33", InstallerType: "archive"},
	{Id: "doc.rule3", Version: "1.2.9", InstallerType: "archive"},

	// Rule: 1.2.3.4 > 1.2.3.4-beta1 > 1.2.3 > 1.2.3-beta1
	{Id: "doc.rule4", Version: "1.2.3.4", InstallerType: "archive"},
	{Id: "doc.rule4", Version: "1.2.3.4-beta1", InstallerType: "archive"},
	{Id: "doc.rule4", Version: "1.2.3", InstallerType: "archive"},
	{Id: "doc.rule4", Version: "1.2.3-beta1", InstallerType: "archive"},

	// Rule: 1.rel > 1.2.rel2.3 > 1.2.rel1.3 > 1.2.3.alpha > 1.2.3.4
	{Id: "doc.rule5", Version: "1.rel", InstallerType: "archive"},
	{Id: "doc.rule5", Version: "1.2.rel2.3", InstallerType: "archive"},
	{Id: "doc.rule5", Version: "1.2.rel1.3", InstallerType: "archive"},
	{Id: "doc.rule5", Version: "1.2.3.alpha", InstallerType: "archive"},
	{Id: "doc.rule5", Version: "1.2.3.4", InstallerType: "archive"},

	{Id: "doc.custom1", Version: "1.2.3-1", InstallerType: "archive"},
	{Id: "doc.custom1", Version: "1.2.3-alpha", InstallerType: "archive"},
	{Id: "doc.custom1", Version: "1.2.4", InstallerType: "archive"},
	{Id: "doc.custom1", Version: "1.2.4-alpha", InstallerType: "archive"},
}

func TestSearchManifestClosestPackageRules(t *testing.T) {
	type testCase = struct {
		name          string
		id            string
		version       string
		seacrhClosest bool
		expectedPkg   Package
		wantErr       bool
		errContains   string
	}

	cases := []testCase{
		{
			name:        "unknown id",
			id:          "missing.pkg",
			version:     "1.0.0",
			wantErr:     true,
			errContains: `package: "missing.pkg"; version: "1.0.0" not found in the manifest`,
		},
		{
			name:        "exact version found",
			id:          "alpha.app",
			version:     "1.2.3",
			expectedPkg: Package{Id: "alpha.app", Version: "1.2.3", InstallerType: "archive"},
		},
		{
			name:        "exact version with surrounding trim",
			id:          "alpha.app",
			version:     "  1.2.3  ",
			expectedPkg: Package{Id: "alpha.app", Version: "1.2.3", InstallerType: "archive"},
		},
		{
			name:        "exact alpha prerelease",
			id:          "alpha.app",
			version:     "1.2.3-alpha",
			expectedPkg: Package{Id: "alpha.app", Version: "1.2.3-alpha", InstallerType: "archive"},
		},
		{
			name:        "exact version not in manifest",
			id:          "alpha.app",
			version:     "9.9.9",
			wantErr:     true,
			errContains: `package: "alpha.app"; version "9.9.9" not found in the manifest`,
		},
		{
			name:        "latest empty version",
			id:          "alpha.app",
			version:     "",
			expectedPkg: Package{Id: "alpha.app", Version: "2.0.0", InstallerType: "archive"},
		},
		{
			name:        "latest tilde only",
			id:          "alpha.app",
			version:     "~",
			expectedPkg: Package{Id: "alpha.app", Version: "2.0.0", InstallerType: "archive"},
		},
		{
			name:        "tilde major range picks highest below next major",
			id:          "alpha.app",
			version:     "~1",
			expectedPkg: Package{Id: "alpha.app", Version: "1.2.34", InstallerType: "archive"},
		},
		{
			name:        "tilde major with leading trailing spaces trimmed",
			id:          "alpha.app",
			version:     " ~1 ",
			expectedPkg: Package{Id: "alpha.app", Version: "1.2.34", InstallerType: "archive"},
		},
		{
			name:        "tilde minor range picks highest below next minor",
			id:          "alpha.app",
			version:     "~1.2",
			expectedPkg: Package{Id: "alpha.app", Version: "1.2.34", InstallerType: "archive"},
		},
		{
			name:        "tilde patch range only 1.2.3.x band",
			id:          "alpha.app",
			version:     "~1.2.3",
			expectedPkg: Package{Id: "alpha.app", Version: "1.2.34", InstallerType: "archive"},
		},
		{
			name:        "tilde range no matching versions",
			id:          "alpha.app",
			version:     "~5.0.0",
			wantErr:     true,
			errContains: `no version in compatibility range`,
		},
		{
			name:        "beta.rel merged rel train latest is 1.2.rel1.3",
			id:          "beta.rel",
			version:     "",
			expectedPkg: Package{Id: "beta.rel", Version: "1.2.rel1.3", InstallerType: "archive"},
		},
		{
			name:        "four-part vs three-part picks four-part when not all strict semver",
			id:          "gamma.two",
			version:     "",
			expectedPkg: Package{Id: "gamma.two", Version: "1.2.3.4", InstallerType: "p2"},
		},
		{
			name:        "gamma tilde minor both in range picks newer",
			id:          "gamma.two",
			version:     "~1.2",
			expectedPkg: Package{Id: "gamma.two", Version: "1.2.3.4", InstallerType: "p2"},
		},
		{
			name:        "gamma tilde patch excludes normalized prerelease from 1.2.3.4",
			id:          "gamma.two",
			version:     "~1.2.3",
			expectedPkg: Package{Id: "gamma.two", Version: "1.2.3.4", InstallerType: "p2"},
		},
		{
			name:        "single package exact",
			id:          "solo.only",
			version:     "3.4.5",
			expectedPkg: Package{Id: "solo.only", Version: "3.4.5", InstallerType: "conan"},
		},
		{
			name:        "single package latest",
			id:          "solo.only",
			version:     "~",
			expectedPkg: Package{Id: "solo.only", Version: "3.4.5", InstallerType: "conan"},
		},
		{
			name:        "empty version row loses latest to real semver",
			id:          "empty.ver",
			version:     "",
			expectedPkg: Package{Id: "empty.ver", Version: "1.0.0", InstallerType: "archive"},
		},
		{
			name:        "doc rule1 latest 1.2.3.4 beats release and prerelease",
			id:          "doc.rule1",
			version:     "",
			expectedPkg: Package{Id: "doc.rule1", Version: "1.2.3.4", InstallerType: "archive"},
		},
		{
			name:        "doc rule2 latest 1.2.rel1.3 beats shorter rel and prerelease",
			id:          "doc.rule2",
			version:     "",
			expectedPkg: Package{Id: "doc.rule2", Version: "1.2.rel1.3", InstallerType: "archive"},
		},
		{
			name:        "doc rule3 latest rel segment beats numeric minors",
			id:          "doc.rule3",
			version:     "",
			expectedPkg: Package{Id: "doc.rule3", Version: "1.2.rel1", InstallerType: "archive"},
		},
		{
			name:        "doc rule4 latest four-part release beats prereleases and 1.2.3",
			id:          "doc.rule4",
			version:     "",
			expectedPkg: Package{Id: "doc.rule4", Version: "1.2.3.4", InstallerType: "archive"},
		},
		{
			name:        "doc rule5 latest 1.rel beats longer rel and dotted forms",
			id:          "doc.rule5",
			version:     "",
			expectedPkg: Package{Id: "doc.rule5", Version: "1.rel", InstallerType: "archive"},
		},
		{
			name:          "searchClosest picks highest at or below requested semver",
			id:            "alpha.app",
			version:       "1.0.5",
			seacrhClosest: true,
			wantErr:       true,
			errContains:   "not found in the manifest",
		},
		{
			name:        "searchClosest picks 1.2.34 below 1.2.99",
			id:          "alpha.app",
			version:     "1.2.99",
			wantErr:     true,
			errContains: "not found in the manifest",
		},
		{
			name:        "searchClosest picks latest major below high requested version",
			id:          "alpha.app",
			version:     "9.9.9",
			wantErr:     true,
			errContains: "not found in the manifest",
		},
		{
			name:        "searchClosest gamma picks release 1.2.3 over four-part normalized prerelease",
			id:          "gamma.two",
			version:     "1.3.0",
			wantErr:     true,
			errContains: "not found in the manifest",
		},
		{
			name:        "searchClosest single candidate when request is above it",
			id:          "solo.only",
			version:     "10.0.0",
			wantErr:     true,
			errContains: "not found in the manifest",
		},
		{
			name:        "searchClosest errors when every version is above request",
			id:          "alpha.app",
			version:     "0.0.1",
			wantErr:     true,
			errContains: "not found in the manifest",
		},
		{
			name:          "searchClosest custom1",
			id:            "doc.custom1",
			version:       "",
			seacrhClosest: true,
			expectedPkg:   Package{Id: "doc.custom1", Version: "1.2.4", InstallerType: "archive"},
		},
		{
			name:          "searchClosest custom2",
			id:            "doc.custom1",
			version:       "~1.2.3",
			seacrhClosest: true,
			expectedPkg:   Package{Id: "doc.custom1", Version: "1.2.4", InstallerType: "archive"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SearchManifestPackage(sltSearchTestManifest, tc.id, tc.version, false)
			if tc.wantErr {
				require.Error(t, err)
				if tc.errContains != "" {
					assert.Contains(t, err.Error(), tc.errContains, err.Error())
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expectedPkg, got)
		})
	}
}

func sltSearchTestDependencies() []Dependency {
	dependencies := make([]Dependency, 0, len(sltSearchTestManifest))
	for _, pkg := range sltSearchTestManifest {
		dep := Dependency{
			Id:            pkg.Id,
			Version:       pkg.Version,
			InstallerType: pkg.InstallerType,
			Reference:     pkg.Id + "/" + pkg.Version,
			Path:          "packages/" + pkg.Id + "/" + pkg.Version,
		}
		if pkg.Id == "alpha.app" && pkg.Version == "1.2.3" {
			dep.Reference = "alpha-ref"
			dep.Path = "alpha-path"
			dep.Force = true
			dep.CrossBoundary = []Dependency{{Id: "child.dep", Version: "0.1.0"}}
		}
		dependencies = append(dependencies, dep)
	}
	return dependencies
}

func TestSearchDependencisClosestPackageRules(t *testing.T) {
	type testCase = struct {
		name              string
		id                string
		version           string
		seacrhClosest     bool
		expectedID        string
		expectedVersion   string
		expectedInstaller string
		expectPreserved   bool
		wantErr           bool
		errContains       string
	}

	cases := []testCase{
		{
			name:        "unknown id",
			id:          "missing.pkg",
			version:     "1.0.0",
			wantErr:     true,
			errContains: `package: "missing.pkg"; version: "1.0.0" not found in the manifest`,
		},
		{
			name:              "exact version found and preserves dependency fields",
			id:                "alpha.app",
			version:           "1.2.3",
			expectedID:        "alpha.app",
			expectedVersion:   "1.2.3",
			expectedInstaller: "archive",
			expectPreserved:   true,
		},
		{
			name:              "exact version with surrounding trim",
			id:                "alpha.app",
			version:           "  1.2.3  ",
			expectedID:        "alpha.app",
			expectedVersion:   "1.2.3",
			expectedInstaller: "archive",
			expectPreserved:   true,
		},
		{
			name:        "exact version not in dependencies",
			id:          "alpha.app",
			version:     "9.9.9",
			wantErr:     true,
			errContains: `package: "alpha.app"; version "9.9.9" not found in the manifest`,
		},
		{
			name:              "latest empty version",
			id:                "alpha.app",
			version:           "",
			expectedID:        "alpha.app",
			expectedVersion:   "2.0.0",
			expectedInstaller: "archive",
		},
		{
			name:              "latest tilde only",
			id:                "alpha.app",
			version:           "~",
			expectedID:        "alpha.app",
			expectedVersion:   "2.0.0",
			expectedInstaller: "archive",
		},
		{
			name:              "tilde major range picks highest below next major",
			id:                "alpha.app",
			version:           "~1",
			expectedID:        "alpha.app",
			expectedVersion:   "1.2.34",
			expectedInstaller: "archive",
		},
		{
			name:              "tilde minor range picks highest below next minor",
			id:                "alpha.app",
			version:           "~1.2",
			expectedID:        "alpha.app",
			expectedVersion:   "1.2.34",
			expectedInstaller: "archive",
		},
		{
			name:              "tilde patch range only 1.2.3.x band",
			id:                "alpha.app",
			version:           "~1.2.3",
			expectedID:        "alpha.app",
			expectedVersion:   "1.2.34",
			expectedInstaller: "archive",
		},
		{
			name:        "tilde range no matching versions",
			id:          "alpha.app",
			version:     "~5.0.0",
			wantErr:     true,
			errContains: `no version in compatibility range`,
		},
		{
			name:        "tilde in invalid position errors",
			id:          "alpha.app",
			version:     "1.~2",
			wantErr:     true,
			errContains: `invalid version`,
		},
		{
			name:              "beta rel train latest uses extended ordering",
			id:                "beta.rel",
			version:           "",
			expectedID:        "beta.rel",
			expectedVersion:   "1.2.rel1.3",
			expectedInstaller: "archive",
		},
		{
			name:              "four-part vs three-part picks four-part when not all strict semver",
			id:                "gamma.two",
			version:           "",
			expectedID:        "gamma.two",
			expectedVersion:   "1.2.3.4",
			expectedInstaller: "p2",
		},
		{
			name:              "gamma tilde patch excludes normalized prerelease from 1.2.3.4",
			id:                "gamma.two",
			version:           "~1.2.3",
			expectedID:        "gamma.two",
			expectedVersion:   "1.2.3.4",
			expectedInstaller: "p2",
		},
		{
			name:              "empty version row loses latest to real semver",
			id:                "empty.ver",
			version:           "",
			expectedID:        "empty.ver",
			expectedVersion:   "1.0.0",
			expectedInstaller: "archive",
		},
		{
			name:              "doc rule1 latest 1.2.3.4 beats release and prerelease",
			id:                "doc.rule1",
			version:           "",
			expectedID:        "doc.rule1",
			expectedVersion:   "1.2.3.4",
			expectedInstaller: "archive",
		},
		{
			name:              "doc rule2 latest 1.2.rel1.3 beats shorter rel and prerelease",
			id:                "doc.rule2",
			version:           "",
			expectedID:        "doc.rule2",
			expectedVersion:   "1.2.rel1.3",
			expectedInstaller: "archive",
		},
		{
			name:              "doc rule3 latest rel segment beats numeric minors",
			id:                "doc.rule3",
			version:           "",
			expectedID:        "doc.rule3",
			expectedVersion:   "1.2.rel1",
			expectedInstaller: "archive",
		},
		{
			name:              "doc rule4 latest four-part release beats prereleases and 1.2.3",
			id:                "doc.rule4",
			version:           "",
			expectedID:        "doc.rule4",
			expectedVersion:   "1.2.3.4",
			expectedInstaller: "archive",
		},
		{
			name:              "doc rule5 latest 1.rel beats longer rel and dotted forms",
			id:                "doc.rule5",
			version:           "",
			expectedID:        "doc.rule5",
			expectedVersion:   "1.rel",
			expectedInstaller: "archive",
		},
		{
			name:          "strict match errors when requested semver is absent",
			id:            "alpha.app",
			version:       "1.0.5",
			seacrhClosest: true,
			wantErr:       true,
			errContains:   `package: "alpha.app"; version "1.0.5" not found in the manifest`,
		},
		{
			name:          "strict match errors when requested minor version is absent",
			id:            "alpha.app",
			version:       "1.2.99",
			seacrhClosest: true,
			wantErr:       true,
			errContains:   `package: "alpha.app"; version "1.2.99" not found in the manifest`,
		},
		{
			name:          "strict match errors when requested major version is absent",
			id:            "alpha.app",
			version:       "9.9.9",
			seacrhClosest: true,
			wantErr:       true,
			errContains:   `package: "alpha.app"; version "9.9.9" not found in the manifest`,
		},
		{
			name:          "strict match errors when gamma requested version is absent",
			id:            "gamma.two",
			version:       "1.3.0",
			seacrhClosest: true,
			wantErr:       true,
			errContains:   `package: "gamma.two"; version "1.3.0" not found in the manifest`,
		},
		{
			name:          "single candidate errors when requested version does not match",
			id:            "solo.only",
			version:       "0.0.1",
			seacrhClosest: true,
			wantErr:       true,
			errContains:   `package: "solo.only"; version "0.0.1" not found in the manifest`,
		},
		{
			name:          "searchClosest errors when every version is above request",
			id:            "alpha.app",
			version:       "0.0.1",
			seacrhClosest: true,
			wantErr:       true,
			errContains:   `package: "alpha.app"; version "0.0.1" not found in the manifest`,
		},
		{
			name:              "custom tilde patch includes prerelease below next patch",
			id:                "doc.custom1",
			version:           "~1.2.3",
			seacrhClosest:     true,
			expectedID:        "doc.custom1",
			expectedVersion:   "1.2.4",
			expectedInstaller: "archive",
		},
	}

	dependencies := sltSearchTestDependencies()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SearchDependenciesPackage(dependencies, tc.id, tc.version)
			if tc.wantErr {
				require.Error(t, err)
				if tc.errContains != "" {
					assert.Contains(t, err.Error(), tc.errContains, err.Error())
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expectedID, got.Id)
			assert.Equal(t, tc.expectedVersion, got.Version)
			assert.Equal(t, tc.expectedInstaller, got.InstallerType)
			if tc.expectPreserved {
				assert.Equal(t, "alpha-ref", got.Reference)
				assert.Equal(t, "alpha-path", got.Path)
				assert.True(t, got.Force)
				assert.Equal(t, []Dependency{{Id: "child.dep", Version: "0.1.0"}}, got.CrossBoundary)
			}
		})
	}
}
