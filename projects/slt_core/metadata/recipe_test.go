/*******************************************************************************
 * @file
 * @brief Tests recipe package references, requirements, and equality checks.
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

func TestRecipeEqual(t *testing.T) {
	tests := []struct {
		name     string
		recipe1  Recipe
		recipe2  Recipe
		expected bool
	}{
		{
			name: "Equal recipes",
			recipe1: Recipe{
				Version:      1,
				ConanRepos:   []string{"repo1", "repo2"},
				ArchiveRepos: []string{"archiverepo1"},
				Packages: []RecipePackage{
					{
						Id:            "pkg1",
						Version:       "1.0.0",
						PreRelease:    false,
						Force:         false,
						InstallerType: "installer1",
						PackageType:   "type1",
						User:          "user1",
						Channel:       "channel1",
					},
					{
						Id:            "pkg2",
						Version:       "2.0.0",
						PreRelease:    true,
						Force:         true,
						InstallerType: "installer2",
						PackageType:   "type2",
						User:          "user2",
						Channel:       "channel2",
					},
				},
			},
			recipe2: Recipe{
				Version:      1,
				ConanRepos:   []string{"repo1", "repo2"},
				ArchiveRepos: []string{"archiverepo1"},
				Packages: []RecipePackage{
					{
						Id:            "pkg1",
						Version:       "1.0.0",
						PreRelease:    false,
						Force:         false,
						InstallerType: "installer1",
						PackageType:   "type1",
						User:          "user1",
						Channel:       "channel1",
					},
					{
						Id:            "pkg2",
						Version:       "2.0.0",
						PreRelease:    true,
						Force:         true,
						InstallerType: "installer2",
						PackageType:   "type2",
						User:          "user2",
						Channel:       "channel2",
					},
				},
			},
			expected: true,
		},
		{
			name: "Different versions",
			recipe1: Recipe{
				Version: 1,
			},
			recipe2: Recipe{
				Version: 2,
			},
			expected: false,
		},
		{
			name: "Different ConanRepos",
			recipe1: Recipe{
				Version:    1,
				ConanRepos: []string{"repo1", "repo2"},
			},
			recipe2: Recipe{
				Version:    1,
				ConanRepos: []string{"repo1", "repo3"},
			},
			expected: false,
		},
		{
			name: "Different P2Repos",
			recipe1: Recipe{
				Version: 1,
			},
			recipe2: Recipe{
				Version: 1,
			},
			expected: true,
		},
		{
			name: "Different ArchiveRepos",
			recipe1: Recipe{
				Version:      1,
				ArchiveRepos: []string{"archiverepo1"},
			},
			recipe2: Recipe{
				Version:      1,
				ArchiveRepos: []string{"archiverepo2"},
			},
			expected: false,
		},
		{
			name: "Different number of packages",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
					{
						Id:      "pkg2",
						Version: "2.0.0",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package IDs",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg2",
						Version: "1.0.0",
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package versions",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "2.0.0",
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package PreRelease flags",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:         "pkg1",
						Version:    "1.0.0",
						PreRelease: true,
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:         "pkg1",
						Version:    "1.0.0",
						PreRelease: false,
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package Force flags",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
						Force:   true,
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
						Force:   false,
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package InstallerType",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:            "pkg1",
						Version:       "1.0.0",
						InstallerType: "installer1",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:            "pkg1",
						Version:       "1.0.0",
						InstallerType: "installer2",
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package PackageType",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:          "pkg1",
						Version:     "1.0.0",
						PackageType: "type1",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:          "pkg1",
						Version:     "1.0.0",
						PackageType: "type2",
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package User",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
						User:    "user1",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
						User:    "user2",
					},
				},
			},
			expected: false,
		},
		{
			name: "Different package Channel",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
						Channel: "channel1",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
						Channel: "channel2",
					},
				},
			},
			expected: false,
		},
		{
			name: "Different order of packages",
			recipe1: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
					{
						Id:      "pkg2",
						Version: "2.0.0",
					},
				},
			},
			recipe2: Recipe{
				Version: 1,
				Packages: []RecipePackage{
					{
						Id:      "pkg2",
						Version: "2.0.0",
					},
					{
						Id:      "pkg1",
						Version: "1.0.0",
					},
				},
			},
			expected: true,
		},
		{
			name: "Empty slices",
			recipe1: Recipe{
				Version:      1,
				ConanRepos:   []string{},
				ArchiveRepos: []string{},
				Packages:     []RecipePackage{},
			},
			recipe2: Recipe{
				Version:      1,
				ConanRepos:   []string{},
				ArchiveRepos: []string{},
				Packages:     []RecipePackage{},
			},
			expected: true,
		},
		{
			name: "Nil slices versus empty slices",
			recipe1: Recipe{
				Version:      1,
				ConanRepos:   nil,
				ArchiveRepos: nil,
				Packages:     nil,
			},
			recipe2: Recipe{
				Version:      1,
				ConanRepos:   []string{},
				ArchiveRepos: []string{},
				Packages:     []RecipePackage{},
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.recipe1.Equal(tt.recipe2)
			if got != tt.expected {
				t.Errorf("Recipe.Equal() = %v, want %v", got, tt.expected)
			}

			// Test symmetry: if r1.Equal(r2) then r2.Equal(r1) should also be true
			got2 := tt.recipe2.Equal(tt.recipe1)
			if got2 != tt.expected {
				t.Errorf("Symmetry check failed: Recipe.Equal() = %v, want %v", got2, tt.expected)
			}
		})
	}
}

func TestRecipePackageEqual(t *testing.T) {
	tests := []struct {
		name     string
		pkg1     RecipePackage
		pkg2     RecipePackage
		expected bool
	}{
		{
			name: "Equal packages",
			pkg1: RecipePackage{
				Id:            "pkg1",
				Version:       "1.0.0",
				PreRelease:    false,
				Force:         false,
				InstallerType: "installer1",
				PackageType:   "type1",
				User:          "user1",
				Channel:       "channel1",
			},
			pkg2: RecipePackage{
				Id:            "pkg1",
				Version:       "1.0.0",
				PreRelease:    false,
				Force:         false,
				InstallerType: "installer1",
				PackageType:   "type1",
				User:          "user1",
				Channel:       "channel1",
			},
			expected: true,
		},
		{
			name: "Different Id",
			pkg1: RecipePackage{
				Id: "pkg1",
			},
			pkg2: RecipePackage{
				Id: "pkg2",
			},
			expected: false,
		},
		{
			name: "Different Version",
			pkg1: RecipePackage{
				Id:      "pkg1",
				Version: "1.0.0",
			},
			pkg2: RecipePackage{
				Id:      "pkg1",
				Version: "2.0.0",
			},
			expected: false,
		},
		{
			name: "Different PreRelease",
			pkg1: RecipePackage{
				Id:         "pkg1",
				PreRelease: true,
			},
			pkg2: RecipePackage{
				Id:         "pkg1",
				PreRelease: false,
			},
			expected: false,
		},
		{
			name: "Different Force",
			pkg1: RecipePackage{
				Id:    "pkg1",
				Force: true,
			},
			pkg2: RecipePackage{
				Id:    "pkg1",
				Force: false,
			},
			expected: false,
		},
		{
			name: "Different InstallerType",
			pkg1: RecipePackage{
				Id:            "pkg1",
				InstallerType: "installer1",
			},
			pkg2: RecipePackage{
				Id:            "pkg1",
				InstallerType: "installer2",
			},
			expected: false,
		},
		{
			name: "Different PackageType",
			pkg1: RecipePackage{
				Id:          "pkg1",
				PackageType: "type1",
			},
			pkg2: RecipePackage{
				Id:          "pkg1",
				PackageType: "type2",
			},
			expected: false,
		},
		{
			name: "Different User",
			pkg1: RecipePackage{
				Id:   "pkg1",
				User: "user1",
			},
			pkg2: RecipePackage{
				Id:   "pkg1",
				User: "user2",
			},
			expected: false,
		},
		{
			name: "Different Channel",
			pkg1: RecipePackage{
				Id:      "pkg1",
				Channel: "channel1",
			},
			pkg2: RecipePackage{
				Id:      "pkg1",
				Channel: "channel2",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pkg1.Equal(tt.pkg2)
			if got != tt.expected {
				t.Errorf("RecipePackage.Equal() = %v, want %v", got, tt.expected)
			}

			// Test symmetry: if p1.Equal(p2) then p2.Equal(p1) should also be true
			got2 := tt.pkg2.Equal(tt.pkg1)
			if got2 != tt.expected {
				t.Errorf("Symmetry check failed: RecipePackage.Equal() = %v, want %v", got2, tt.expected)
			}
		})
	}
}

func TestFindPackage(t *testing.T) {
	tests := []struct {
		name          string
		recipe        Recipe
		searchId      string
		searchVersion string
		expectedPkg   *RecipePackage
		expectedNil   bool
	}{
		{
			name: "Tilde version ~1.0.0 finds compatible version",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.0", InstallerType: "installer1"},
					{Id: "pkg1", Version: "1.0.1-alpha", InstallerType: "installer1"},
					{Id: "pkg1", Version: "1.1.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~1.0.0",
			expectedPkg:   &RecipePackage{Id: "pkg1", Version: "1.0.1-alpha"},
		},
		{
			name: "Tilde version picks latest among compatible versions",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.2.0", InstallerType: "installer1"},
					{Id: "pkg1", Version: "1.5.0", InstallerType: "installer1"},
					{Id: "pkg1", Version: "1.0.3", InstallerType: "installer1"},
					{Id: "pkg1", Version: "2.0.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~1.0",
			expectedPkg:   &RecipePackage{Id: "pkg1", Version: "1.0.3"},
		},
		{
			name: "Tilde version no compatible version found",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "2.0.0", InstallerType: "installer1"},
					{Id: "pkg1", Version: "3.0.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~1.0",
			expectedNil:   true,
		},
		{
			name: "Tilde version with empty version package as fallback",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.3", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~1.0",
			expectedPkg:   &RecipePackage{Id: "pkg1", Version: "1.0.3", InstallerType: "installer1"},
		},
		{
			name: "Multiple packages different ids",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.0", InstallerType: "installer1"},
					{Id: "pkg2", Version: "2.0.0", InstallerType: "installer1"},
					{Id: "pkg3", Version: "3.0.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg2",
			searchVersion: "2.0.0",
			expectedPkg:   &RecipePackage{Id: "pkg2", Version: "2.0.0"},
		},
		{
			name: "Multiple packages same id, different versions",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.0", InstallerType: "installer1"},
					{Id: "pkg1", Version: "2.0.0", InstallerType: "installer2"},
					{Id: "pkg1", Version: "3.0.0"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~",
			expectedPkg:   &RecipePackage{Id: "pkg1", Version: "2.0.0", InstallerType: "installer2"},
		},
		{
			name: "Malformed search version returns nil",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "not-a-version",
			expectedNil:   true,
		},
		{
			name: "Malformed tilde version returns nil",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~invalid",
			expectedNil:   true,
		},
		{
			name: "Returns package with all fields preserved",
			recipe: Recipe{
				Packages: []RecipePackage{
					{
						Id:            "pkg1",
						Version:       "1.0.0",
						InstallerType: "archive",
						PreRelease:    true,
						Force:         true,
						User:          "testuser",
						Channel:       "stable",
					},
				},
			},
			searchId:      "pkg1",
			searchVersion: "1.0.0",
			expectedPkg: &RecipePackage{
				Id:            "pkg1",
				Version:       "1.0.0",
				InstallerType: "archive",
				PreRelease:    true,
				Force:         true,
				User:          "testuser",
				Channel:       "stable",
			},
		},
		{
			name: "Patch version comparison in tilde mode",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.1", InstallerType: "installer1"},
					{Id: "pkg1", Version: "1.0.9", InstallerType: "installer1"},
					{Id: "pkg1", Version: "1.0.5", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~1",
			expectedPkg:   &RecipePackage{Id: "pkg1", Version: "1.0.9"},
		},
		{
			name: "Tilde version boundary - excludes next minor",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.9", InstallerType: "installer1"},
					{Id: "pkg1", Version: "1.1.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~1.0",
			expectedPkg:   &RecipePackage{Id: "pkg1", Version: "1.0.9"},
		},
		{
			name: "Tilde major version boundary - excludes next major",
			recipe: Recipe{
				Packages: []RecipePackage{
					{Id: "pkg1", Version: "1.0.9", InstallerType: "installer1"},
					{Id: "pkg1", Version: "2.0.0", InstallerType: "installer1"},
				},
			},
			searchId:      "pkg1",
			searchVersion: "~1.0",
			expectedPkg:   &RecipePackage{Id: "pkg1", Version: "1.0.9"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.recipe.FindInstallablePackage(tt.searchId, tt.searchVersion)

			if tt.expectedNil {
				if got != nil {
					t.Errorf("FindPackage() = %+v, want nil", got)
				}
				return
			}

			if got == nil {
				t.Errorf("FindPackage() = nil, want %+v", tt.expectedPkg)
				return
			}

			if got.Id != tt.expectedPkg.Id {
				t.Errorf("FindPackage().Id = %v, want %v", got.Id, tt.expectedPkg.Id)
			}
			if got.Version != tt.expectedPkg.Version {
				t.Errorf("FindPackage().Version = %v, want %v", got.Version, tt.expectedPkg.Version)
			}
			if tt.expectedPkg.InstallerType != "" && got.InstallerType != tt.expectedPkg.InstallerType {
				t.Errorf("FindPackage().InstallerType = %v, want %v", got.InstallerType, tt.expectedPkg.InstallerType)
			}
			if got.PreRelease != tt.expectedPkg.PreRelease {
				t.Errorf("FindPackage().PreRelease = %v, want %v", got.PreRelease, tt.expectedPkg.PreRelease)
			}
			if got.Force != tt.expectedPkg.Force {
				t.Errorf("FindPackage().Force = %v, want %v", got.Force, tt.expectedPkg.Force)
			}
			if tt.expectedPkg.User != "" && got.User != tt.expectedPkg.User {
				t.Errorf("FindPackage().User = %v, want %v", got.User, tt.expectedPkg.User)
			}
			if tt.expectedPkg.Channel != "" && got.Channel != tt.expectedPkg.Channel {
				t.Errorf("FindPackage().Channel = %v, want %v", got.Channel, tt.expectedPkg.Channel)
			}
		})
	}
}

func TestFindPackage_MalformedVersionInRecipe(t *testing.T) {
	// Test case: package in recipe has malformed version during latest search
	recipe := Recipe{
		Packages: []RecipePackage{
			{Id: "pkg1", Version: "not-valid-semver"},
		},
	}

	got := recipe.FindInstallablePackage("pkg1", "")
	if got != nil {
		t.Errorf("FindPackage() with malformed version in recipe should return nil, got %+v", got)
	}
}

func TestFindPackage_MalformedVersionInRecipeDuringTildaSearch(t *testing.T) {
	// Test case: package in recipe has malformed version during tilda compatibility search
	recipe := Recipe{
		Packages: []RecipePackage{
			{Id: "pkg1", Version: "invalid-version"},
		},
	}

	got := recipe.FindInstallablePackage("pkg1", "~1.0")
	if got != nil {
		t.Errorf("FindPackage() with malformed version in recipe during tilda search should return nil, got %+v", got)
	}
}

func TestFindPackage_NilRecipePackages(t *testing.T) {
	recipe := Recipe{
		Packages: nil,
	}

	got := recipe.FindInstallablePackage("pkg1", "1.0.0")
	if got != nil {
		t.Errorf("FindPackage() with nil packages should return nil, got %+v", got)
	}
}

func TestIdVersion(t *testing.T) {
	recipe := RecipePackage{
		Id:      "pkg1",
		Version: "1.0.0",
	}
	expected := "pkg1/1.0.0"
	assert.Equal(t, expected, recipe.IdVersion(), "should return id/version format for RecipePackage")

	recipe.Version = ""
	expected = "pkg1"
	assert.Equal(t, expected, recipe.IdVersion(), "should return id format for RecipePackage")
}

func TestMakeRef(t *testing.T) {
	recipe := RecipePackage{
		Id:            "pkg1",
		Version:       "1.0.0",
		InstallerType: ArchiveEngine,
	}
	expected := "pkg1/1.0.0"
	assert.Equal(t, expected, recipe.MakeRef(), "should return id/version format for RecipePackage with ArchiveEngine")
}

func Test_isCompleteConanReference(t *testing.T) {
	tests := []struct {
		name     string
		ref      string
		expected bool
	}{
		{
			name:     "Complete reference with all parts",
			ref:      "pkg/1.0.0@user#abc123",
			expected: true,
		},
		{
			name:     "Complete reference with channel",
			ref:      "pkg/1.0.0@user/stable#abc123",
			expected: true,
		},
		{
			name:     "Complete reference with package ID after revision",
			ref:      "pkg/1.0.0@user#abc123:pkgid",
			expected: true,
		},
		{
			name:     "Empty string",
			ref:      "",
			expected: false,
		},
		{
			name:     "Missing hash/revision",
			ref:      "pkg/1.0.0@user",
			expected: false,
		},
		{
			name:     "Hash at end with no revision",
			ref:      "pkg/1.0.0@user#",
			expected: false,
		},
		{
			name:     "Missing @ sign",
			ref:      "pkg/1.0.0#abc123",
			expected: false,
		},
		{
			name:     "@ at end with no user",
			ref:      "pkg/1.0.0@#abc123",
			expected: false,
		},
		{
			name:     "Missing version slash",
			ref:      "pkg@user#abc123",
			expected: false,
		},
		{
			name:     "Slash at start - empty name",
			ref:      "/1.0.0@user#abc123",
			expected: false,
		},
		{
			name:     "Slash at end of name/version - empty version",
			ref:      "pkg/@user#abc123",
			expected: false,
		},
		{
			name:     "Empty revision before colon",
			ref:      "pkg/1.0.0@user#:pkgid",
			expected: false,
		},
		{
			name:     "Only name, no version or user",
			ref:      "pkg",
			expected: false,
		},
		{
			name:     "Real-world complete conan reference",
			ref:      "zlib/1.3.1@_/_#f52e03ae3d251dec704634230cd8a0fe",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isCompleteConanReference(tt.ref)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestIsCompleteReference(t *testing.T) {
	tests := []struct {
		name     string
		pkg      RecipePackage
		expected bool
	}{
		// --- Conan engine ---
		{
			name: "Conan - complete reference",
			pkg: RecipePackage{
				InstallerType: ConanEngine,
				Reference:     "pkg/1.0.0@user#rev123",
			},
			expected: true,
		},
		{
			name: "Conan - incomplete reference (no revision)",
			pkg: RecipePackage{
				InstallerType: ConanEngine,
				Reference:     "pkg/1.0.0@user",
			},
			expected: false,
		},
		{
			name: "Conan - empty reference",
			pkg: RecipePackage{
				InstallerType: ConanEngine,
				Reference:     "",
			},
			expected: false,
		},
		{
			name: "Conan - reference with channel",
			pkg: RecipePackage{
				InstallerType: ConanEngine,
				Reference:     "pkg/1.0.0@user/stable#rev123",
			},
			expected: true,
		},
		// --- P2 engine ---
		{
			name: "P2 - complete (version and reference set)",
			pkg: RecipePackage{
				InstallerType: P2Engine,
				Version:       "1.0.0",
				Reference:     "some-p2-ref",
			},
			expected: true,
		},
		{
			name: "P2 - missing version",
			pkg: RecipePackage{
				InstallerType: P2Engine,
				Version:       "",
				Reference:     "some-p2-ref",
			},
			expected: false,
		},
		{
			name: "P2 - missing reference",
			pkg: RecipePackage{
				InstallerType: P2Engine,
				Version:       "1.0.0",
				Reference:     "",
			},
			expected: false,
		},
		{
			name: "P2 - both empty",
			pkg: RecipePackage{
				InstallerType: P2Engine,
				Version:       "",
				Reference:     "",
			},
			expected: false,
		},
		// --- Archive engine ---
		{
			name: "Archive - version and id set",
			pkg: RecipePackage{
				InstallerType: ArchiveEngine,
				Id:            "my-archive",
				Version:       "2.0.0",
			},
			expected: true,
		},
		{
			name: "Archive - reference set (no version/id needed)",
			pkg: RecipePackage{
				InstallerType: ArchiveEngine,
				Reference:     "https://example.com/archive.zip",
			},
			expected: true,
		},
		{
			name: "Archive - version set but id empty",
			pkg: RecipePackage{
				InstallerType: ArchiveEngine,
				Id:            "",
				Version:       "2.0.0",
			},
			expected: false,
		},
		{
			name: "Archive - id set but version empty",
			pkg: RecipePackage{
				InstallerType: ArchiveEngine,
				Id:            "my-archive",
				Version:       "",
			},
			expected: false,
		},
		{
			name: "Archive - all empty",
			pkg: RecipePackage{
				InstallerType: ArchiveEngine,
			},
			expected: false,
		},
		// --- Unknown / empty engine ---
		{
			name: "Unknown installer type",
			pkg: RecipePackage{
				InstallerType: "unknown",
				Version:       "1.0.0",
				Reference:     "pkg/1.0.0@user#rev",
			},
			expected: false,
		},
		{
			name: "Empty installer type",
			pkg: RecipePackage{
				InstallerType: "",
				Version:       "1.0.0",
				Reference:     "pkg/1.0.0@user#rev",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pkg.IsCompleteReference()
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestContainsCompleteReferences(t *testing.T) {
	tests := []struct {
		name     string
		recipe   Recipe
		expected bool
	}{
		{
			name:     "Empty packages list",
			recipe:   Recipe{Packages: []RecipePackage{}},
			expected: false,
		},
		{
			name:     "Nil packages list",
			recipe:   Recipe{Packages: nil},
			expected: false,
		},
		{
			name: "Single conan package with complete reference",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkg/1.0.0@user#rev123"},
				},
			},
			expected: true,
		},
		{
			name: "Single conan package with incomplete reference",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkg/1.0.0@user"},
				},
			},
			expected: false,
		},
		{
			name: "Single conan package with empty reference",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: ""},
				},
			},
			expected: false,
		},
		{
			name: "Multiple conan packages all complete",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkgA/1.0.0@user#rev1"},
					{InstallerType: ConanEngine, Reference: "pkgB/2.0.0@user/stable#rev2"},
				},
			},
			expected: true,
		},
		{
			name: "Multiple conan packages - first complete, second incomplete",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkgA/1.0.0@user#rev1"},
					{InstallerType: ConanEngine, Reference: "pkgB/2.0.0@user"},
				},
			},
			expected: false,
		},
		{
			name: "Multiple conan packages - first incomplete, second complete",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkgA/1.0.0"},
					{InstallerType: ConanEngine, Reference: "pkgB/2.0.0@user#rev2"},
				},
			},
			expected: false,
		},
		{
			name: "Single P2 package with complete reference",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: P2Engine, Version: "1.0.0", Reference: "p2-ref"},
				},
			},
			expected: true,
		},
		{
			name: "Single P2 package missing version",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: P2Engine, Reference: "p2-ref"},
				},
			},
			expected: false,
		},
		{
			name: "Single archive package with id and version",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ArchiveEngine, Id: "my-archive", Version: "3.0.0"},
				},
			},
			expected: true,
		},
		{
			name: "Single archive package with reference only",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ArchiveEngine, Reference: "https://example.com/archive.zip"},
				},
			},
			expected: true,
		},
		{
			name: "Single archive package missing id",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ArchiveEngine, Version: "3.0.0"},
				},
			},
			expected: false,
		},
		{
			name: "Mixed engines - all complete",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkg/1.0.0@user#rev"},
					{InstallerType: P2Engine, Version: "2.0.0", Reference: "p2-ref"},
					{InstallerType: ArchiveEngine, Id: "archive-pkg", Version: "3.0.0"},
				},
			},
			expected: true,
		},
		{
			name: "Mixed engines - conan incomplete breaks the chain",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkg/1.0.0@user"},
					{InstallerType: P2Engine, Version: "2.0.0", Reference: "p2-ref"},
					{InstallerType: ArchiveEngine, Id: "archive-pkg", Version: "3.0.0"},
				},
			},
			expected: false,
		},
		{
			name: "Mixed engines - p2 incomplete breaks the chain",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkg/1.0.0@user#rev"},
					{InstallerType: P2Engine, Version: "", Reference: "p2-ref"},
					{InstallerType: ArchiveEngine, Id: "archive-pkg", Version: "3.0.0"},
				},
			},
			expected: false,
		},
		{
			name: "Mixed engines - archive incomplete breaks the chain",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: ConanEngine, Reference: "pkg/1.0.0@user#rev"},
					{InstallerType: P2Engine, Version: "2.0.0", Reference: "p2-ref"},
					{InstallerType: ArchiveEngine, Id: "", Version: "3.0.0"},
				},
			},
			expected: false,
		},
		{
			name: "Package with unknown installer type fails",
			recipe: Recipe{
				Packages: []RecipePackage{
					{InstallerType: "unknown", Version: "1.0.0", Reference: "ref"},
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.recipe.ContainsCompleteReferences()
			assert.Equal(t, tt.expected, got)
		})
	}
}

// TestRecipeFindPackage exercises the full decision tree of Recipe.FindPackage.
// Covered branches:
//   - empty recipe
//   - id not present
//   - single id match (returns regardless of version)
//   - prefix-match short-circuit (recipe Version is prefix of requested version)
//   - range operators (>, <, >=, <=) rewritten to "~"
//   - fallthrough to SearchRecipeClosestPackage (exact, tilde, latest, closest)
//   - error path when no version can be resolved
//   - returned pointer aliases the recipe slice (mutations through the pointer
//     are visible in r.Packages)
//   - all preserved fields: InstallerType, Force, PreRelease, User, Channel,
//     Reference, CompatibleVersion, PackageType
func TestRecipeFindPackage(t *testing.T) {
	intPtr := func(i int) *int { return &i }

	tests := []struct {
		name          string
		recipe        Recipe
		searchId      string
		searchVersion string

		expectedNil bool
		expected    RecipePackage // non-zero fields are asserted individually

		aliasAtIndex *int // if set, assert returned pointer == &recipe.Packages[*aliasAtIndex]
		mutate       func(t *testing.T, got *RecipePackage, recipe *Recipe)
	}{
		{
			name:          "empty recipe returns nil",
			recipe:        Recipe{},
			searchId:      "pkg",
			searchVersion: "1.0.0",
			expectedNil:   true,
		},
		{
			name: "id not in recipe returns nil",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "other",
			searchVersion: "1.0.0",
			expectedNil:   true,
		},
		{
			name: "single id match returns pointer even when version differs",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "9.9.9",
			expected:      RecipePackage{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(0),
		},
		{
			name: "single id match returns pointer even for malformed version",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "not-a-version",
			expected:      RecipePackage{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(0),
		},
		{
			name: "multi-match exact version returns matching entry and preserves all fields",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
				{
					Id:                "pkgA",
					Version:           "1.2.3",
					InstallerType:     ConanEngine,
					PreRelease:        true,
					Force:             true,
					User:              "silabs",
					Channel:           "stable",
					Reference:         "pkgA/1.2.3@silabs/stable",
					CompatibleVersion: "1.2",
					PackageType:       PackageTypeTools,
				},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.2.3",
			expected: RecipePackage{
				Id:                "pkgA",
				Version:           "1.2.3",
				InstallerType:     ConanEngine,
				PreRelease:        true,
				Force:             true,
				User:              "silabs",
				Channel:           "stable",
				Reference:         "pkgA/1.2.3@silabs/stable",
				CompatibleVersion: "1.2",
				PackageType:       PackageTypeTools,
			},
			aliasAtIndex: intPtr(1),
		},
		{
			name: "prefix match recipe version is prefix of requested prerelease",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.1.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.2.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.1.0-alpha.47.15",
			expected:      RecipePackage{Id: "pkgA", Version: "1.1.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(0),
		},
		{
			name: "prefix match prefers first declaration order among multiple valid prefixes",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.2", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.3", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.2.3-rc1",
			expected:      RecipePackage{Id: "pkgA", Version: "1.2", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(0),
		},
		{
			name: "empty recipe version acts as prefix wildcard for first match",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.0.0",
			expected:      RecipePackage{Id: "pkgA", Version: "", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(0),
		},
		{
			name: "multi-match empty version returns latest via search",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.3", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "",
			expected:      RecipePackage{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(2),
		},
		{
			name: "multi-match tilde only returns latest via search",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.3", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "~",
			expected:      RecipePackage{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(2),
		},
		{
			name: "multi-match tilde minor picks highest in band",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.9", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.3.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "~1.2",
			expected:      RecipePackage{Id: "pkgA", Version: "1.2.9", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(1),
		},
		{
			name: "multi-match tilde with no candidate in range returns nil",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "3.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "~1.0",
			expectedNil:   true,
		},
		{
			name: "multi-match closest-not-exceeding picks highest <= requested",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.1.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.2.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.5.0",
			expected:      RecipePackage{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
			expectedNil:   true,
		},
		{
			name: "multi-match closest-not-exceeding errors when all candidates exceed request",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.1.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.2.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.0.5",
			expectedNil:   true,
		},
		{
			name: "range operator gt rewrites to tilde and picks latest",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.5.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: ">1.0.0",
			expected:      RecipePackage{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(2),
		},
		{
			name: "range operator lt rewrites to tilde and picks latest",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.5.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "<2.0.0",
			expected:      RecipePackage{Id: "pkgA", Version: "1.5.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(1),
		},
		{
			name: "range operator compound rewrites to tilde and picks latest",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.5.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: ">=1.0.0 <=1.9.0",
			expected:      RecipePackage{Id: "pkgA", Version: "1.5.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(1),
		},
		{
			name: "returned pointer mutation persists in recipe",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "2.0.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.2.0",
			expected:      RecipePackage{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(1),
			mutate: func(t *testing.T, got *RecipePackage, recipe *Recipe) {
				got.Force = true
				got.User = "mutated"
				assert.True(t, recipe.Packages[1].Force, "Force mutation must be visible in recipe")
				assert.Equal(t, "mutated", recipe.Packages[1].User, "User mutation must be visible in recipe")
				assert.False(t, recipe.Packages[0].Force, "neighbors must be untouched")
				assert.False(t, recipe.Packages[2].Force, "neighbors must be untouched")
			},
		},
		{
			name: "prefix-match path returns pointer aliased to recipe slice and mutation persists",
			recipe: Recipe{Packages: []RecipePackage{
				{Id: "pkgA", Version: "1.1.0", InstallerType: ConanEngine},
				{Id: "pkgA", Version: "1.2.0", InstallerType: ConanEngine},
			}},
			searchId:      "pkgA",
			searchVersion: "1.1.0-alpha.47.15",
			expected:      RecipePackage{Id: "pkgA", Version: "1.1.0", InstallerType: ConanEngine},
			aliasAtIndex:  intPtr(0),
			mutate: func(t *testing.T, got *RecipePackage, recipe *Recipe) {
				got.Reference = "mutated-ref"
				assert.Equal(t, "mutated-ref", recipe.Packages[0].Reference)
				assert.Empty(t, recipe.Packages[1].Reference)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recipe := tt.recipe
			got := recipe.FindPackage(tt.searchId, tt.searchVersion)

			if tt.expectedNil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)

			assert.Equal(t, tt.expected.Id, got.Id, "Id mismatch")
			assert.Equal(t, tt.expected.Version, got.Version, "Version mismatch")
			assert.Equal(t, tt.expected.InstallerType, got.InstallerType, "InstallerType mismatch")
			assert.Equal(t, tt.expected.Force, got.Force, "Force mismatch")
			assert.Equal(t, tt.expected.PreRelease, got.PreRelease, "PreRelease mismatch")
			assert.Equal(t, tt.expected.User, got.User, "User mismatch")
			assert.Equal(t, tt.expected.Channel, got.Channel, "Channel mismatch")
			assert.Equal(t, tt.expected.Reference, got.Reference, "Reference mismatch")
			assert.Equal(t, tt.expected.CompatibleVersion, got.CompatibleVersion, "CompatibleVersion mismatch")
			assert.Equal(t, tt.expected.PackageType, got.PackageType, "PackageType mismatch")

			if tt.aliasAtIndex != nil {
				require.Less(t, *tt.aliasAtIndex, len(recipe.Packages))
				assert.Same(t, &recipe.Packages[*tt.aliasAtIndex], got,
					"returned pointer must alias recipe.Packages[%d]", *tt.aliasAtIndex)
			}

			if tt.mutate != nil {
				tt.mutate(t, got, &recipe)
			}
		})
	}
}

// TestRecipe_GetEngineSettings exercises every branch of GetEngineSettings:
//   - early return when EngineSettings is nil
//   - early return when EngineSettings is empty
//   - early return when the engine argument is empty
//   - per-key skip when the key has no dot (strings.Cut returns ok=false)
//   - per-key skip when the head differs from the requested engine
//     (including the case where the requested engine is a prefix of, or is
//     prefixed by, a real key's head: must be an exact head match)
//   - lazy allocation: returns nil when no key matches (not an empty map)
//   - happy path: prefix is stripped, and a rest containing additional
//     dots is preserved verbatim ("conan.compiler.version" -> "compiler.version")
//   - multiple matching keys are all included
//   - empty values are preserved
func TestRecipe_GetEngineSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings map[string]string
		engine   string
		expected map[string]string // nil means we expect a nil return
	}{
		{
			name:     "nil EngineSettings returns nil",
			settings: nil,
			engine:   ConanEngine,
			expected: nil,
		},
		{
			name:     "empty EngineSettings returns nil",
			settings: map[string]string{},
			engine:   ConanEngine,
			expected: nil,
		},
		{
			name: "empty engine argument returns nil even when settings exist",
			settings: map[string]string{
				"conan.build_type": "release",
			},
			engine:   "",
			expected: nil,
		},
		{
			name: "no matching engine returns nil and does not allocate",
			settings: map[string]string{
				"conan.build_type": "release",
				"conan.compiler":   "gcc",
			},
			engine:   ArchiveEngine,
			expected: nil,
		},
		{
			name: "key without a dot is skipped",
			settings: map[string]string{
				"conan":            "should-be-ignored",
				"conan.build_type": "release",
			},
			engine:   ConanEngine,
			expected: map[string]string{"build_type": "release"},
		},
		{
			name: "all keys lack a dot - returns nil",
			settings: map[string]string{
				"conan":   "x",
				"archive": "y",
			},
			engine:   ConanEngine,
			expected: nil,
		},
		{
			name: "single matching key strips the engine prefix",
			settings: map[string]string{
				"conan.build_type": "release",
			},
			engine:   ConanEngine,
			expected: map[string]string{"build_type": "release"},
		},
		{
			name: "multiple matching keys are all returned",
			settings: map[string]string{
				"conan.build_type": "release",
				"conan.compiler":   "gcc",
				"conan.target":     "armv7",
			},
			engine: ConanEngine,
			expected: map[string]string{
				"build_type": "release",
				"compiler":   "gcc",
				"target":     "armv7",
			},
		},
		{
			name: "rest containing additional dots is preserved verbatim",
			settings: map[string]string{
				"conan.compiler.version": "14.2.rel1",
				"conan.compiler.libcxx":  "libstdc++11",
			},
			engine: ConanEngine,
			expected: map[string]string{
				"compiler.version": "14.2.rel1",
				"compiler.libcxx":  "libstdc++11",
			},
		},
		{
			name: "isolation: only the requested engine is returned",
			settings: map[string]string{
				"conan.build_type":   "release",
				"conan.compiler":     "gcc",
				"archive.build_type": "debug",
				"archive.setting":    "archive",
			},
			engine: ArchiveEngine,
			expected: map[string]string{
				"build_type": "debug",
				"setting":    "archive",
			},
		},
		{
			name: "head must match exactly, not as a prefix",
			settings: map[string]string{
				"conan.build_type":  "release",
				"conanX.build_type": "should-be-ignored",
			},
			engine:   "conan",
			expected: map[string]string{"build_type": "release"},
		},
		{
			name: "requested engine that is a prefix of real heads matches nothing",
			settings: map[string]string{
				"conan.build_type":   "release",
				"archive.build_type": "debug",
			},
			engine:   "con",
			expected: nil,
		},
		{
			name: "empty value is preserved",
			settings: map[string]string{
				"conan.build_type": "",
			},
			engine:   ConanEngine,
			expected: map[string]string{"build_type": ""},
		},
		{
			name: "key with empty rest after the dot is preserved",
			settings: map[string]string{
				"conan.": "value-with-empty-suffix",
			},
			engine:   ConanEngine,
			expected: map[string]string{"": "value-with-empty-suffix"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Recipe{EngineSettings: tt.settings}
			got := r.GetEngineSettings(tt.engine)

			if tt.expected == nil {
				assert.Nil(t, got, "expected nil result")
				return
			}
			assert.Equal(t, tt.expected, got)
		})
	}
}

// TestRecipe_GetEngineSettings_ReturnedMapIsIndependent verifies that the
// caller can mutate the returned map without affecting the recipe's internal
// EngineSettings storage (the returned map is a fresh allocation, not an alias).
func TestRecipe_GetEngineSettings_ReturnedMapIsIndependent(t *testing.T) {
	r := Recipe{EngineSettings: map[string]string{
		"conan.build_type": "release",
		"conan.compiler":   "gcc",
	}}

	got := r.GetEngineSettings(ConanEngine)
	require.NotNil(t, got)
	require.Equal(t, "release", got["build_type"])

	got["build_type"] = "mutated"
	got["new_key"] = "new_value"
	delete(got, "compiler")

	assert.Equal(t, "release", r.EngineSettings["conan.build_type"],
		"mutating the returned map must not alter EngineSettings")
	assert.Equal(t, "gcc", r.EngineSettings["conan.compiler"],
		"deleting from the returned map must not alter EngineSettings")
	_, hasNewKey := r.EngineSettings["conan.new_key"]
	assert.False(t, hasNewKey, "adding to the returned map must not leak into EngineSettings")
}

// TestRecipe_GetEngineSettings_LazyAllocation verifies that when no keys match
// the requested engine, the function returns the untyped nil (not an
// allocated empty map). This contract matters for callers that distinguish
// "no settings at all" (nil) from "settings table exists but is empty".
func TestRecipe_GetEngineSettings_LazyAllocation(t *testing.T) {
	r := Recipe{EngineSettings: map[string]string{
		"archive.build_type": "release",
		"archive.setting":    "archive",
	}}

	got := r.GetEngineSettings(ConanEngine)

	assert.Nil(t, got, "no matching engine must return nil, not an empty map")
}

// TestRecipeEqual_ExtendedCases supplements TestRecipeEqual with scenarios
// the original table didn't cover: order-insensitivity of slice fields,
// equality of the Settings / EngineSettings map fields, the nil-vs-empty
// contract for those maps, "present in one recipe only" cases, self-equality
// and a fully-populated all-fields-equal sanity case. Each case is also
// asserted symmetrically — r1.Equal(r2) must equal r2.Equal(r1).
func TestRecipeEqual_ExtendedCases(t *testing.T) {
	pkgA := RecipePackage{Id: "pkgA", Version: "1.0.0", InstallerType: ConanEngine}
	pkgB := RecipePackage{Id: "pkgB", Version: "2.0.0", InstallerType: ArchiveEngine}
	pkgC := RecipePackage{Id: "pkgC", Version: "3.0.0", InstallerType: ConanEngine}

	tests := []struct {
		name     string
		r1       Recipe
		r2       Recipe
		expected bool
	}{
		// --- slice ordering (order-insensitive contract) ---
		{
			name: "Packages same content but different order",
			r1: Recipe{
				Packages: []RecipePackage{pkgA, pkgB, pkgC},
			},
			r2: Recipe{
				Packages: []RecipePackage{pkgC, pkgA, pkgB},
			},
			expected: true,
		},
		{
			name: "ConanRepos same content but different order",
			r1: Recipe{
				ConanRepos: []string{"https://a", "https://b", "https://c"},
			},
			r2: Recipe{
				ConanRepos: []string{"https://c", "https://b", "https://a"},
			},
			expected: true,
		},
		{
			name: "ArchiveRepos same content but different order",
			r1: Recipe{
				ArchiveRepos: []string{"r1", "r2"},
			},
			r2: Recipe{
				ArchiveRepos: []string{"r2", "r1"},
			},
			expected: true,
		},

		// --- Settings ---
		{
			name: "Settings same key/value pairs are equal",
			r1: Recipe{
				Settings: map[string]string{"toolchain": "gcc", "dependency-check": "true"},
			},
			r2: Recipe{
				Settings: map[string]string{"dependency-check": "true", "toolchain": "gcc"},
			},
			expected: true,
		},
		{
			name: "Settings differ in value for the same key",
			r1: Recipe{
				Settings: map[string]string{"toolchain": "gcc"},
			},
			r2: Recipe{
				Settings: map[string]string{"toolchain": "clang"},
			},
			expected: false,
		},
		{
			name: "Settings differ in key set (extra key in r2)",
			r1: Recipe{
				Settings: map[string]string{"toolchain": "gcc"},
			},
			r2: Recipe{
				Settings: map[string]string{"toolchain": "gcc", "dependency-check": "true"},
			},
			expected: false,
		},
		{
			name: "Settings present only in one recipe",
			r1: Recipe{
				Settings: map[string]string{"toolchain": "gcc"},
			},
			r2:       Recipe{},
			expected: false,
		},
		{
			name: "Settings nil vs empty map are equal",
			r1: Recipe{
				Settings: nil,
			},
			r2: Recipe{
				Settings: map[string]string{},
			},
			expected: true,
		},

		// --- EngineSettings ---
		{
			name: "EngineSettings same key/value pairs are equal",
			r1: Recipe{
				EngineSettings: map[string]string{
					"conan.build_type":   "release",
					"archive.build_type": "debug",
				},
			},
			r2: Recipe{
				EngineSettings: map[string]string{
					"archive.build_type": "debug",
					"conan.build_type":   "release",
				},
			},
			expected: true,
		},
		{
			name: "EngineSettings differ in value for the same key",
			r1: Recipe{
				EngineSettings: map[string]string{"conan.build_type": "release"},
			},
			r2: Recipe{
				EngineSettings: map[string]string{"conan.build_type": "debug"},
			},
			expected: false,
		},
		{
			name: "EngineSettings present only in one recipe",
			r1: Recipe{
				EngineSettings: map[string]string{"conan.build_type": "release"},
			},
			r2:       Recipe{},
			expected: false,
		},
		{
			name: "EngineSettings nil vs empty map are equal",
			r1: Recipe{
				EngineSettings: nil,
			},
			r2: Recipe{
				EngineSettings: map[string]string{},
			},
			expected: true,
		},

		// --- combined / sanity ---
		{
			name: "Fully populated recipes with identical content are equal",
			r1: Recipe{
				Version:      1,
				ConanRepos:   []string{"https://a", "https://b"},
				ArchiveRepos: []string{"r1"},
				Packages:     []RecipePackage{pkgA, pkgB},
				Settings:     map[string]string{"toolchain": "gcc"},
				EngineSettings: map[string]string{
					"conan.build_type": "release",
				},
			},
			r2: Recipe{
				Version:      1,
				ConanRepos:   []string{"https://b", "https://a"},
				ArchiveRepos: []string{"r1"},
				Packages:     []RecipePackage{pkgB, pkgA},
				Settings:     map[string]string{"toolchain": "gcc"},
				EngineSettings: map[string]string{
					"conan.build_type": "release",
				},
			},
			expected: true,
		},
		{
			name: "Fully populated, only EngineSettings differs",
			r1: Recipe{
				Version:      1,
				ConanRepos:   []string{"https://a"},
				ArchiveRepos: []string{"r1"},
				Packages:     []RecipePackage{pkgA},
				Settings:     map[string]string{"toolchain": "gcc"},
				EngineSettings: map[string]string{
					"conan.build_type": "release",
				},
			},
			r2: Recipe{
				Version:      1,
				ConanRepos:   []string{"https://a"},
				ArchiveRepos: []string{"r1"},
				Packages:     []RecipePackage{pkgA},
				Settings:     map[string]string{"toolchain": "gcc"},
				EngineSettings: map[string]string{
					"conan.build_type": "debug",
				},
			},
			expected: false,
		},
		{
			name: "Fully populated, only Settings differs",
			r1: Recipe{
				Version:        1,
				Packages:       []RecipePackage{pkgA},
				Settings:       map[string]string{"toolchain": "gcc"},
				EngineSettings: map[string]string{"conan.build_type": "release"},
			},
			r2: Recipe{
				Version:        1,
				Packages:       []RecipePackage{pkgA},
				Settings:       map[string]string{"toolchain": "clang"},
				EngineSettings: map[string]string{"conan.build_type": "release"},
			},
			expected: false,
		},
		{
			name:     "Both zero-value recipes are equal",
			r1:       Recipe{},
			r2:       Recipe{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.r1.Equal(tt.r2)
			assert.Equal(t, tt.expected, got, "Recipe.Equal mismatch")

			gotSym := tt.r2.Equal(tt.r1)
			assert.Equal(t, tt.expected, gotSym,
				"Recipe.Equal must be symmetric: r2.Equal(r1) must match r1.Equal(r2)")

			assert.True(t, tt.r1.Equal(tt.r1), "self-equality must hold for r1")
			assert.True(t, tt.r2.Equal(tt.r2), "self-equality must hold for r2")
		})
	}
}
