/*******************************************************************************
 * @file
 * @brief Tests manifest source fields and recipe package references.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"

	"github.com/stretchr/testify/assert"
)

// TestManifestSource_Fields covers the ManifestSource type.
func TestManifestSource_Fields(t *testing.T) {
	s := ManifestSource{Name: "prod", URL: "https://example.com/m.zip"}
	assert.Equal(t, "prod", s.Name)
	assert.Equal(t, "https://example.com/m.zip", s.URL)
	assert.Empty(t, s.DownloadURL)
	assert.Empty(t, s.TimestampDownloadURL)
	assert.Nil(t, s.Resolver)
}

// TestManifestRemote_Fields covers the ManifestRemote type.
func TestManifestRemote_Fields(t *testing.T) {
	r := ManifestRemote{Name: "staging", URL: "https://staging.example.com"}
	assert.Equal(t, "staging", r.Name)
	assert.Equal(t, "https://staging.example.com", r.URL)
}

var manifest []Package

//var recipe RecipeTOML

func prepareObjects() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	filename := filepath.Join(wd, "../../slt_libs/mocks/data/manifest/manifest.json")
	buf, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	if err = json.Unmarshal(buf, &manifest); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
}

func TestRecipeFile(t *testing.T) {
	r1 := Recipe{
		Version:    123,
		ConanRepos: []string{"url1", "url2"},
		Packages: []RecipePackage{
			{
				Id:            "pkg1",
				InstallerType: "type1",
				Version:       "1.2.3",
			},
			{
				Id:            "pkg2",
				InstallerType: "type2",
				Version:       "3.2.3",
			},
		},
	}
	r2 := Recipe{
		Version:    123,
		ConanRepos: []string{"url2", "url1"},
		Packages: []RecipePackage{
			{
				Id:            "pkg2",
				InstallerType: "type2",
				Version:       "3.2.3",
			},
			{
				Id:            "pkg1",
				InstallerType: "type1",
				Version:       "1.2.3",
			},
		},
	}
	r3 := Recipe{
		Version:      123,
		ConanRepos:   []string{"url2", "url1"},
		ArchiveRepos: []string{"url4", "url3"},
		Packages: []RecipePackage{
			{
				Id:            "pkg2",
				InstallerType: "type2",
				Version:       "3.2.3",
			},
			{
				Id:            "pkg1",
				InstallerType: "type1",
				Version:       "1.2.3",
			},
		},
	}

	assert.True(t, r1.Equal(r2))
	assert.False(t, r1.Equal(r3))
}

func TestRecipeMakeRef(t *testing.T) {
	r := RecipePackage{
		Id:          "id",
		Version:     "1.2.3",
		PreRelease:  true,
		Force:       true,
		PackageType: PackageTypeTools,
		User:        "my-user",
		Channel:     "my-channel",
	}
	assert.Equal(t, "id/1.2.3@my-user/my-channel|prerelease|force|tool-requires", r.MakeRef())
	r1, err := MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.True(t, r.Equal(*r1))

	r = RecipePackage{
		Id:   "id",
		User: "my-user",
	}
	assert.Equal(t, "id@my-user", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.True(t, r.Equal(*r1))

	r = RecipePackage{
		Id:    "id",
		User:  "my-user",
		Force: true,
	}
	assert.Equal(t, "id@my-user|force", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.True(t, r.Equal(*r1))

	r = RecipePackage{
		Id: "id",
	}
	assert.Equal(t, "id", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.True(t, r.Equal(*r1))

	r = RecipePackage{
		Id:          "id",
		PackageType: PackageTypeTools,
	}
	assert.Equal(t, "id|tool-requires", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.True(t, r.Equal(*r1))

	r = RecipePackage{
		Id:         "id",
		Version:    "",
		PreRelease: false,
		Force:      false,
		User:       "",
		Channel:    "my-channel",
	}
	// Channel without user → default @silabs (Conan requires user when channel is set).
	assert.Equal(t, "id@silabs/my-channel", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.Equal(t, "id", r1.Id)
	assert.Equal(t, DefaultConanUser, r1.User)
	assert.Equal(t, "my-channel", r1.Channel)

	r = RecipePackage{
		Id:          "id",
		Version:     "~",
		PreRelease:  false,
		Force:       false,
		PackageType: PackageTypeTools,
		User:        "",
		Channel:     "my-channel",
	}
	assert.Equal(t, "id/~@silabs/my-channel|tool-requires", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.Equal(t, "~", r1.Version)
	assert.Equal(t, DefaultConanUser, r1.User)
	assert.Equal(t, "my-channel", r1.Channel)
	assert.Equal(t, PackageTypeTools, r1.PackageType)

	r = RecipePackage{
		Id:      "aiml",
		Version: ">=3.0.1 <3.0.2",
		Channel: "2027-06",
		PreRelease: true,
	}
	assert.Equal(t, "aiml/>=3.0.1 <3.0.2@silabs/2027-06|prerelease", r.MakeRef())

	r = RecipePackage{
		Id:         "id",
		Version:    "",
		PreRelease: false,
		Force:      true,
		User:       "my-user",
		Channel:    "",
	}
	assert.Equal(t, "id@my-user|force", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.True(t, r.Equal(*r1))

	r = RecipePackage{
		Id:      "rail",
		Version: "1.0.1",
		User:    "my-user",
		Channel: "2027-06",
		Escape:  true,
	}
	assert.Equal(t, "rail/1.0.1@my-user/2027-06|escape", r.MakeRef())
	r1, err = MakeReсipeFromRef(r.MakeRef())
	assert.Nil(t, err)
	assert.True(t, r.Equal(*r1))

	// No channel → still omit user when empty (do not force @silabs).
	r = RecipePackage{Id: "pkg", Version: "1.0.0"}
	assert.Equal(t, "pkg/1.0.0", r.MakeRef())
}

func TestMakeRecipeFromRef_RejectsFilePaths(t *testing.T) {
	paths := []string{
		`C:\Users\me\pkg.slt`,
		`D:\projects\recipe.toml`,
		"/Users/wicollin/projects/devel/uc_cli_test/data/pkg.slt",
		"/home/user/recipe.toml",
		"./pkg.slt",
		"../data/pkg.slt",
		"recipe.slt",
		"config.slconf",
		"packages.json",
		"recipe.toml",
	}
	for _, p := range paths {
		_, err := MakeReсipeFromRef(p)
		assert.NotNil(t, err, "expected error for path-like ref %q", p)
		assert.Contains(t, err.Error(), "looks like a file path", "wrong error message for %q", p)
	}
}

func TestRef(t *testing.T) {
	ref, err := MakeRef("")
	assert.Nil(t, ref)
	assert.EqualError(t, err, "cannot make ref from empty string")

	ref, err = MakeRef("pkgA/1.2.3")
	assert.Nil(t, err)
	assert.Equal(t, "pkgA", ref.Id)
	assert.Equal(t, "1.2.3", ref.Version)

	ref, err = MakeRef("pkgB")
	assert.Nil(t, err)
	assert.Equal(t, "pkgB", ref.Id)
	assert.Equal(t, "", ref.Version)

	ref, err = MakeRef("pkgA/1.2.3/blah")
	assert.Nil(t, ref)
	assert.EqualError(t, err, "wrong string to make ref: pkgA/1.2.3/blah")
}

func TestCopy(t *testing.T) {
	pkg1 := Package{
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
		SltPropertyMap: map[string]string{
			"one":   "two",
			"three": "four",
		},
	}
	pkg2 := pkg1.Copy()
	assert.True(t, pkg2.IsEqual(pkg1))

	p := "blah"
	ret, err := CopyStructViaReflect(p)
	assert.NotNil(t, ret)
	assert.EqualError(t, err, "the source must be a struct")
}

func TestPackageIsEqual_EdgeCases(t *testing.T) {
	// Test empty packages
	empty1 := Package{}
	empty2 := Package{}
	assert.True(t, empty1.IsEqual(empty2))

	// Test nil vs empty slices
	pkg1 := Package{
		Id:           "test",
		Tags:         nil,
		Dependencies: nil,
		Archives:     nil,
	}
	pkg2 := Package{
		Id:           "test",
		Tags:         []string{},
		Dependencies: []DependencyManifest{},
		Archives:     []Archive{},
	}
	assert.True(t, pkg1.IsEqual(pkg2))

	// Test nil vs empty maps
	pkg3 := Package{
		Id:             "test",
		SltPropertyMap: nil,
	}
	pkg4 := Package{
		Id:             "test",
		SltPropertyMap: map[string]string{},
	}
	assert.True(t, pkg3.IsEqual(pkg4))
}

func TestPackageIsEqual_TagsOrderIndependent(t *testing.T) {
	pkg1 := Package{
		Id:   "test",
		Tags: []string{"apple", "banana", "cherry"},
	}
	pkg2 := Package{
		Id:   "test",
		Tags: []string{"cherry", "apple", "banana"},
	}
	pkg3 := Package{
		Id:   "test",
		Tags: []string{"apple", "banana", "date"}, // different content
	}

	assert.True(t, pkg1.IsEqual(pkg2), "Tags with same content but different order should be equal")
	assert.False(t, pkg1.IsEqual(pkg3), "Tags with different content should not be equal")

	// Test with duplicate tags
	pkg4 := Package{
		Id:   "test",
		Tags: []string{"apple", "banana", "apple"},
	}
	pkg5 := Package{
		Id:   "test",
		Tags: []string{"banana", "apple", "apple"},
	}
	assert.True(t, pkg4.IsEqual(pkg5), "Tags with duplicates in different order should be equal")
}

func TestPackageIsEqual_DependenciesOrderIndependent(t *testing.T) {
	pkg1 := Package{
		Id: "test",
		Dependencies: []DependencyManifest{
			{Id: "depA", Version: "1.0.0"},
			{Id: "depB", Version: "2.0.0"},
			{Id: "depC", Version: "3.0.0"},
		},
	}
	pkg2 := Package{
		Id: "test",
		Dependencies: []DependencyManifest{
			{Id: "depC", Version: "3.0.0"},
			{Id: "depA", Version: "1.0.0"},
			{Id: "depB", Version: "2.0.0"},
		},
	}
	pkg3 := Package{
		Id: "test",
		Dependencies: []DependencyManifest{
			{Id: "depA", Version: "1.0.0"},
			{Id: "depB", Version: "2.1.0"}, // different version
			{Id: "depC", Version: "3.0.0"},
		},
	}

	assert.True(t, pkg1.IsEqual(pkg2), "Dependencies with same content but different order should be equal")
	assert.False(t, pkg1.IsEqual(pkg3), "Dependencies with different versions should not be equal")
}

func TestPackageIsEqual_ArchivesOrderIndependent(t *testing.T) {
	pkg1 := Package{
		Id: "test",
		Archives: []Archive{
			{OS: "linux", Arch: "amd64", URL: "url1"},
			{OS: "windows", Arch: "amd64", URL: "url2"},
			{OS: "darwin", Arch: "arm64", URL: "url3"},
		},
	}
	pkg2 := Package{
		Id: "test",
		Archives: []Archive{
			{OS: "windows", Arch: "amd64", URL: "url2"},
			{OS: "darwin", Arch: "arm64", URL: "url3"},
			{OS: "linux", Arch: "amd64", URL: "url1"},
		},
	}
	pkg3 := Package{
		Id: "test",
		Archives: []Archive{
			{OS: "linux", Arch: "amd64", URL: "different_url"},
			{OS: "windows", Arch: "amd64", URL: "url2"},
			{OS: "darwin", Arch: "arm64", URL: "url3"},
		},
	}

	assert.True(t, pkg1.IsEqual(pkg2), "Archives with same content but different order should be equal")
	assert.False(t, pkg1.IsEqual(pkg3), "Archives with different URLs should not be equal")

	// Test all Archive fields
	pkg4 := Package{
		Id: "test",
		Archives: []Archive{
			{
				OS:         "linux",
				Arch:       "amd64",
				URL:        "url",
				Content:    "content",
				Build:      "build",
				ReadmeUrl:  "readme",
				ForceClean: true,
				Dir:        "dir",
				Signature:  "sig",
			},
		},
	}
	pkg5 := Package{
		Id: "test",
		Archives: []Archive{
			{
				OS:         "linux",
				Arch:       "amd64",
				URL:        "url",
				Content:    "content",
				Build:      "build",
				ReadmeUrl:  "readme",
				ForceClean: false, // different boolean value
				Dir:        "dir",
				Signature:  "sig",
			},
		},
	}
	assert.False(t, pkg4.IsEqual(pkg5), "Archives with different ForceClean should not be equal")
}

func TestPackageIsEqual_SltPropertyMap(t *testing.T) {
	pkg1 := Package{
		Id: "test",
		SltPropertyMap: map[string]string{
			"key1": "value1",
			"key2": "value2",
			"key3": "value3",
		},
	}
	pkg2 := Package{
		Id: "test",
		SltPropertyMap: map[string]string{
			"key3": "value3",
			"key1": "value1",
			"key2": "value2",
		},
	}
	pkg3 := Package{
		Id: "test",
		SltPropertyMap: map[string]string{
			"key1": "value1",
			"key2": "different_value",
			"key3": "value3",
		},
	}

	assert.True(t, pkg1.IsEqual(pkg2), "Maps with same key-value pairs in different order should be equal")
	assert.False(t, pkg1.IsEqual(pkg3), "Maps with different values should not be equal")

	// Test missing keys
	pkg4 := Package{
		Id: "test",
		SltPropertyMap: map[string]string{
			"key1": "value1",
			"key2": "value2",
		},
	}
	assert.False(t, pkg1.IsEqual(pkg4), "Maps with different number of keys should not be equal")
}

func TestPackageIsEqual_LengthMismatches(t *testing.T) {
	base := Package{Id: "test"}

	// Different Tags lengths
	pkg1 := Package{
		Id:   "test",
		Tags: []string{"tag1", "tag2"},
	}
	pkg2 := Package{
		Id:   "test",
		Tags: []string{"tag1"},
	}
	assert.False(t, pkg1.IsEqual(pkg2), "Packages with different Tags lengths should not be equal")

	// Different Dependencies lengths
	pkg3 := Package{
		Id: "test",
		Dependencies: []DependencyManifest{
			{Id: "dep1", Version: "1.0.0"},
			{Id: "dep2", Version: "2.0.0"},
		},
	}
	pkg4 := Package{
		Id: "test",
		Dependencies: []DependencyManifest{
			{Id: "dep1", Version: "1.0.0"},
		},
	}
	assert.False(t, pkg3.IsEqual(pkg4), "Packages with different Dependencies lengths should not be equal")

	// Different Archives lengths
	pkg5 := Package{
		Id: "test",
		Archives: []Archive{
			{OS: "linux", Arch: "amd64"},
			{OS: "windows", Arch: "amd64"},
		},
	}
	pkg6 := Package{
		Id: "test",
		Archives: []Archive{
			{OS: "linux", Arch: "amd64"},
		},
	}
	assert.False(t, pkg5.IsEqual(pkg6), "Packages with different Archives lengths should not be equal")

	// Empty vs non-empty
	assert.False(t, base.IsEqual(pkg1), "Empty vs non-empty Tags should not be equal")
	assert.False(t, base.IsEqual(pkg3), "Empty vs non-empty Dependencies should not be equal")
	assert.False(t, base.IsEqual(pkg5), "Empty vs non-empty Archives should not be equal")
}

func TestPackageIsEqual_RestrictedType(t *testing.T) {
	pkg1 := Package{Id: "pkg", RestrictedType: RestrictedHidden}
	pkg2 := Package{Id: "pkg", RestrictedType: RestrictedHidden}
	pkg3 := Package{Id: "pkg", RestrictedType: RestrictedNone}
	pkg4 := Package{Id: "pkg", RestrictedType: RestrictedAdvertised}

	assert.True(t, pkg1.IsEqual(pkg2), "Both hidden-restricted should be equal")
	assert.False(t, pkg1.IsEqual(pkg3), "Restricted vs non-restricted should not be equal")
	assert.False(t, pkg1.IsEqual(pkg4), "Different restriction types should not be equal")
}

func TestPackageRequiresAuth(t *testing.T) {
	assert.True(t, (&Package{RestrictedType: RestrictedHidden}).RequiresAuth())
	assert.False(t, (&Package{RestrictedType: RestrictedAdvertised}).RequiresAuth())
	assert.False(t, (&Package{RestrictedType: RestrictedNone}).RequiresAuth())
	assert.False(t, (&Package{}).RequiresAuth())
}

func TestPackageRestrictedType_JSONRoundTrip(t *testing.T) {
	t.Run("hidden-restricted survives marshal/unmarshal", func(t *testing.T) {
		pkg := Package{
			Id:             "restricted-sdk",
			Version:        "1.2.3",
			RestrictedType: RestrictedHidden,
			Archives: []Archive{
				{OS: "darwin", Arch: "arm64", URL: "archive-link-key"},
			},
		}
		data, err := json.Marshal(pkg)
		assert.Nil(t, err)
		assert.Contains(t, string(data), `"restrictedType":"hidden-restricted"`)

		var decoded Package
		err = json.Unmarshal(data, &decoded)
		assert.Nil(t, err)
		assert.Equal(t, RestrictedHidden, decoded.RestrictedType)
		assert.True(t, decoded.RequiresAuth())
		assert.Equal(t, "restricted-sdk", decoded.Id)
		assert.Equal(t, "archive-link-key", decoded.Archives[0].URL)
	})

	t.Run("advertised-restricted round trips", func(t *testing.T) {
		pkg := Package{Id: "adv-sdk", Version: "2.0.0", RestrictedType: RestrictedAdvertised}
		data, err := json.Marshal(pkg)
		assert.Nil(t, err)
		assert.Contains(t, string(data), `"restrictedType":"advertised-restricted"`)

		var decoded Package
		err = json.Unmarshal(data, &decoded)
		assert.Nil(t, err)
		assert.Equal(t, RestrictedAdvertised, decoded.RestrictedType)
	})

	t.Run("empty restrictedType is omitted from JSON", func(t *testing.T) {
		pkg := Package{Id: "public-sdk", Version: "1.0.0"}
		data, err := json.Marshal(pkg)
		assert.Nil(t, err)
		assert.NotContains(t, string(data), "restrictedType")
	})

	t.Run("JSON without restrictedType field defaults to empty", func(t *testing.T) {
		raw := `{"id":"legacy-pkg","version":"2.0.0"}`
		var pkg Package
		err := json.Unmarshal([]byte(raw), &pkg)
		assert.Nil(t, err)
		assert.Equal(t, RestrictedNone, pkg.RestrictedType)
		assert.False(t, pkg.RequiresAuth())
		assert.Equal(t, "legacy-pkg", pkg.Id)
	})

	t.Run("JSON with restrictedType parses correctly", func(t *testing.T) {
		raw := `{"id":"new-restricted","version":"3.0.0","restrictedType":"hidden-restricted","archives":[{"os":"*","arch":"*","url":"link"}]}`
		var pkg Package
		err := json.Unmarshal([]byte(raw), &pkg)
		assert.Nil(t, err)
		assert.Equal(t, RestrictedHidden, pkg.RestrictedType)
		assert.True(t, pkg.RequiresAuth())
		assert.Equal(t, "link", pkg.Archives[0].URL)
	})
}

// TestPackageContactUrl_JSONRoundTrip pins the JSON wire shape so the
// web_server presenter and GUI model can rely on "contactUrl" unchanged.
func TestPackageContactUrl_JSONRoundTrip(t *testing.T) {
	t.Run("populated contactUrl survives marshal/unmarshal", func(t *testing.T) {
		pkg := Package{
			Id:             "adv-sdk",
			Version:        "1.0.0",
			InstallerType:  ConanEngine,
			RestrictedType: RestrictedAdvertised,
			ContactUrl:     "https://example.com/sales",
		}
		data, err := json.Marshal(pkg)
		assert.Nil(t, err)
		assert.Contains(t, string(data), `"contactUrl":"https://example.com/sales"`)

		var decoded Package
		err = json.Unmarshal(data, &decoded)
		assert.Nil(t, err)
		assert.Equal(t, "https://example.com/sales", decoded.ContactUrl)
	})

	t.Run("empty contactUrl is omitted from JSON", func(t *testing.T) {
		pkg := Package{Id: "public-sdk", Version: "1.0.0", InstallerType: ArchiveEngine}
		data, err := json.Marshal(pkg)
		assert.Nil(t, err)
		assert.NotContains(t, string(data), "contactUrl")
	})
}

// Created by GitHub Copilot
// TestRefIdVersion tests the IdVersion function for Ref struct
func TestRefIdVersion(t *testing.T) {
	tests := []struct {
		name        string
		ref         Ref
		expected    string
		description string
	}{
		{
			name: "id with version",
			ref: Ref{
				Id:      "test-package",
				Version: "1.0.0",
			},
			expected:    "test-package/1.0.0",
			description: "should return id/version format when both id and version are present",
		},
		{
			name: "id without version",
			ref: Ref{
				Id:      "test-package",
				Version: "",
			},
			expected:    "test-package",
			description: "should return only id when version is empty",
		},
		{
			name: "empty id with version",
			ref: Ref{
				Id:      "",
				Version: "1.0.0",
			},
			expected:    "/1.0.0",
			description: "should return /version format when id is empty but version is present",
		},
		{
			name: "both empty",
			ref: Ref{
				Id:      "",
				Version: "",
			},
			expected:    "",
			description: "should return empty string when both id and version are empty",
		},
		{
			name: "id with complex version",
			ref: Ref{
				Id:      "test-package",
				Version: "1.0.0-alpha.1+build.123",
			},
			expected:    "test-package/1.0.0-alpha.1+build.123",
			description: "should handle complex semantic versions",
		},
		{
			name: "id with special characters",
			ref: Ref{
				Id:      "test@package#name",
				Version: "1.0.0",
			},
			expected:    "test@package#name/1.0.0",
			description: "should handle special characters in id",
		},
		{
			name: "version with special characters",
			ref: Ref{
				Id:      "test-package",
				Version: "v1.0.0-beta@special",
			},
			expected:    "test-package/v1.0.0-beta@special",
			description: "should handle special characters in version",
		},
		{
			name: "very long id and version",
			ref: Ref{
				Id:      strings.Repeat("long-package-name", 10),
				Version: strings.Repeat("1.0.", 50) + "0",
			},
			expected:    strings.Repeat("long-package-name", 10) + "/" + strings.Repeat("1.0.", 50) + "0",
			description: "should handle very long id and version strings",
		},
		{
			name: "unicode characters",
			ref: Ref{
				Id:      "тест-пакет",
				Version: "версия-1.0.0",
			},
			expected:    "тест-пакет/версия-1.0.0",
			description: "should handle Unicode characters in id and version",
		},
		{
			name: "whitespace in fields",
			ref: Ref{
				Id:      " test package ",
				Version: " 1.0.0 ",
			},
			expected:    " test package / 1.0.0 ",
			description: "should preserve whitespace in id and version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.ref.IdVersion()
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// TestRefIdVersionEdgeCases tests edge cases for Ref IdVersion function
func TestRefIdVersionEdgeCases(t *testing.T) {
	// Test with newlines and tabs
	ref1 := Ref{
		Id:      "test\npackage",
		Version: "1.0\t0",
	}
	expected1 := "test\npackage/1.0\t0"
	assert.Equal(t, expected1, ref1.IdVersion(), "should handle newlines and tabs")

	// Test with slash in version (edge case)
	ref2 := Ref{
		Id:      "test-package",
		Version: "1.0.0/special",
	}
	expected2 := "test-package/1.0.0/special"
	assert.Equal(t, expected2, ref2.IdVersion(), "should handle slash in version")

	// Test with slash in id (edge case)
	ref3 := Ref{
		Id:      "namespace/package",
		Version: "1.0.0",
	}
	expected3 := "namespace/package/1.0.0"
	assert.Equal(t, expected3, ref3.IdVersion(), "should handle slash in id")

	// Test with only whitespace version
	ref4 := Ref{
		Id:      "test-package",
		Version: "   ",
	}
	expected4 := "test-package/   "
	assert.Equal(t, expected4, ref4.IdVersion(), "should treat whitespace-only version as non-empty")

	// Test with zero version
	ref5 := Ref{
		Id:      "test-package",
		Version: "0",
	}
	expected5 := "test-package/0"
	assert.Equal(t, expected5, ref5.IdVersion(), "should handle zero version")

	// Test with very large numbers
	ref6 := Ref{
		Id:      "test-package",
		Version: "999999999.999999999.999999999",
	}
	expected6 := "test-package/999999999.999999999.999999999"
	assert.Equal(t, expected6, ref6.IdVersion(), "should handle very large version numbers")
}

// TestRefIdVersionPointer tests IdVersion with pointer receiver
func TestRefIdVersionPointer(t *testing.T) {
	// Test with pointer to ensure receiver works correctly
	ref := &Ref{
		Id:      "pointer-test",
		Version: "1.0.0",
	}
	expected := "pointer-test/1.0.0"
	assert.Equal(t, expected, ref.IdVersion(), "should work correctly with pointer receiver")

	// Test with nil checks aren't needed since it's a method on struct, not pointer
	// But test with zero values
	var zeroRef Ref
	expected2 := ""
	assert.Equal(t, expected2, zeroRef.IdVersion(), "should handle zero value struct")
}

// Created by GitHub Copilot
// TestDependencyManifestIdVersion tests the IdVersion function for DependencyManifest struct (line 53)
func TestDependencyManifestIdVersion(t *testing.T) {
	dep := DependencyManifest{
		Id:      "test-dependency",
		Version: "1.0.0",
	}
	expected := "test-dependency/1.0.0"
	assert.Equal(t, expected, dep.IdVersion(), "should return id/version format for DependencyManifest")
}

// Created by GitHub Copilot
// TestPackageIsLatest tests the IsLatest function for Package struct (lines 247-264)
func TestPackageIsLatest(t *testing.T) {
	pkg := Package{Version: ""}
	assert.True(t, pkg.IsLatest(), "should return true for empty version")

	pkg.Version = "~"
	assert.True(t, pkg.IsLatest(), "should return true for tilde version")

	pkg.Version = "1.0.0"
	assert.False(t, pkg.IsLatest(), "should return false for specific version")
}

// Created by GitHub Copilot
// TestDependencyManifestIsLatest tests the IsLatest function for DependencyManifest struct (lines 247-264)
func TestDependencyManifestIsLatest(t *testing.T) {
	dep := DependencyManifest{Version: ""}
	assert.True(t, dep.IsLatest(), "should return true for empty version")

	dep.Version = "~"
	assert.True(t, dep.IsLatest(), "should return true for tilde version")

	dep.Version = "1.0.0"
	assert.False(t, dep.IsLatest(), "should return false for specific version")
}

// Created by GitHub Copilot
// TestPackageIdVersion tests the IdVersion function for Package struct (lines 247-264)
func TestPackageIdVersion(t *testing.T) {
	pkg := Package{
		Id:      "test-package",
		Version: "1.0.0",
	}
	expected := "test-package/1.0.0"
	assert.Equal(t, expected, pkg.IdVersion(), "should return id/version format for Package")
}

// Created by GitHub Copilot
// TestPackageIsCompatibleVersion tests the IsCompatibleVersion function for Package struct (line 268)
func TestPackageIsCompatibleVersion(t *testing.T) {
	tests := []struct {
		name              string
		compatibleVersion string
		testVersion       string
		expected          bool
		description       string
	}{
		{
			name:              "Empty compatible version",
			compatibleVersion: "",
			testVersion:       "1.2.3",
			expected:          true,
			description:       "should return true for empty compatible version",
		},
		{
			name:              "ANY compatible version",
			compatibleVersion: AnyCompatibleVersion,
			testVersion:       "5.4.3",
			expected:          true,
			description:       "should return true for ANY compatible version",
		},
		{
			name:              "Major version match with minor 0",
			compatibleVersion: "2.0",
			testVersion:       "2.5.8",
			expected:          true,
			description:       "should return true when major matches and compatible minor is 0",
		},
		{
			name:              "Major version match with minor 0 and patch 0",
			compatibleVersion: "3.0.0",
			testVersion:       "3.7.9",
			expected:          true,
			description:       "should return true when major matches and compatible minor is 0",
		},
		{
			name:              "Exact major.minor match with patch 0",
			compatibleVersion: "2.5.0",
			testVersion:       "2.5.8",
			expected:          true,
			description:       "should return true when major.minor matches and compatible patch is 0",
		},
		{
			name:              "Exact major.minor.patch match",
			compatibleVersion: "2.5.8",
			testVersion:       "2.5.8",
			expected:          true,
			description:       "should return true for exact version match",
		},
		{
			name:              "Major version mismatch",
			compatibleVersion: "2.0.0",
			testVersion:       "3.0.0",
			expected:          false,
			description:       "should return false when major versions don't match",
		},
		{
			name:              "Minor version mismatch",
			compatibleVersion: "2.5.0",
			testVersion:       "2.6.0",
			expected:          false,
			description:       "should return false when minor versions don't match",
		},
		{
			name:              "Patch version mismatch",
			compatibleVersion: "2.5.8",
			testVersion:       "2.5.9",
			expected:          false,
			description:       "should return false when patch versions don't match",
		},
		{
			name:              "Major only compatible version",
			compatibleVersion: "2",
			testVersion:       "2.5.8",
			expected:          true,
			description:       "should return true when only major matches and compatible has no minor",
		},
		{
			name:              "Major only mismatch",
			compatibleVersion: "2",
			testVersion:       "3.5.8",
			expected:          false,
			description:       "should return false when major doesn't match",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pkg := Package{
				CompatibleVersion: tt.compatibleVersion,
			}

			testVer, err := semver.NewVersion(tt.testVersion)
			assert.Nil(t, err, "test version should be valid")

			result := pkg.IsCompatibleVersion(testVer)
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// Created by GitHub Copilot
// TestPackageIsCompatibleVersion_InvalidCompatibleVersion tests error handling for invalid compatible versions
func TestPackageIsCompatibleVersion_InvalidCompatibleVersion(t *testing.T) {
	tests := []struct {
		name              string
		compatibleVersion string
		testVersion       string
		expected          bool
		description       string
	}{
		{
			name:              "Invalid compatible version format",
			compatibleVersion: "invalid-version",
			testVersion:       "1.0.0",
			expected:          false,
			description:       "should return false for invalid compatible version format",
		},
		{
			name:              "Non-numeric compatible version",
			compatibleVersion: "abc.def.ghi",
			testVersion:       "1.0.0",
			expected:          false,
			description:       "should return false for non-numeric compatible version",
		},
		{
			name:              "Empty parts in compatible version",
			compatibleVersion: "1..3",
			testVersion:       "1.0.3",
			expected:          false,
			description:       "should return false for malformed compatible version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pkg := Package{
				CompatibleVersion: tt.compatibleVersion,
			}

			testVer, err := semver.NewVersion(tt.testVersion)
			assert.Nil(t, err, "test version should be valid")

			result := pkg.IsCompatibleVersion(testVer)
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// Created by GitHub Copilot
// TestPackageIsCompatibleVersion_EdgeCases tests edge cases for IsCompatibleVersion
func TestPackageIsCompatibleVersion_EdgeCases(t *testing.T) {
	tests := []struct {
		name              string
		compatibleVersion string
		testVersion       string
		expected          bool
		description       string
	}{
		{
			name:              "Zero major version match",
			compatibleVersion: "0.1.0",
			testVersion:       "0.1.5",
			expected:          true,
			description:       "should work with zero major version",
		},
		{
			name:              "Zero minor version match",
			compatibleVersion: "1.0.5",
			testVersion:       "1.0.5",
			expected:          true,
			description:       "should work with zero minor version",
		},
		{
			name:              "Large version numbers",
			compatibleVersion: "999.888.777",
			testVersion:       "999.888.777",
			expected:          true,
			description:       "should work with large version numbers",
		},
		{
			name:              "Compatible version with leading zeros",
			compatibleVersion: "01.02.03",
			testVersion:       "1.2.3",
			expected:          true,
			description:       "should handle leading zeros in compatible version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pkg := Package{
				CompatibleVersion: tt.compatibleVersion,
			}

			testVer, err := semver.NewVersion(tt.testVersion)
			assert.Nil(t, err, "test version should be valid")

			result := pkg.IsCompatibleVersion(testVer)
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

func TestIsVirtual(t *testing.T) {
	pkg := Package{
		Dependencies: []DependencyManifest{
			{Id: "dep1", Version: "1.0.0"},
		},
		Archives: []Archive{
			{URL: "*"},
		},
	}
	assert.True(t, pkg.IsVirtual(), "should return true for virtual package")
}

func TestGetArchive(t *testing.T) {
	t.Run("exact OS and Arch match", func(t *testing.T) {
		// Test that GetArchive returns archive matching exact OS and Arch
		// Use fake OS/Arch values to avoid conflicts with any real runtime environment
		pkg := Package{
			Archives: []Archive{
				{
					OS:   "fake-os-1",
					Arch: "fake-arch-1",
					URL:  "fake-os-1-url",
				},
				{
					OS:   runtime.GOOS,
					Arch: runtime.GOARCH,
					URL:  "exact-match-url",
				},
				{
					OS:   "fake-os-2",
					Arch: "fake-arch-2",
					URL:  "fake-os-2-url",
				},
			},
		}

		result := pkg.GetArchive()
		assert.NotNil(t, result, "Should return archive for exact OS/Arch match")
		assert.Equal(t, "exact-match-url", result.URL, "Should return archive with exact OS/Arch match")
		assert.Equal(t, runtime.GOOS, result.OS, "Should match current OS")
		assert.Equal(t, runtime.GOARCH, result.Arch, "Should match current Arch")
	})

	t.Run("wildcard match when no exact match", func(t *testing.T) {
		// Test that GetArchive returns wildcard archive when no exact match exists
		// Use fake OS/Arch values to ensure test runs on all platforms
		pkg := Package{
			Archives: []Archive{
				{
					OS:   "fake-os-1",
					Arch: "fake-arch-1",
					URL:  "fake-os-1-url",
				},
				{
					OS:   "*",
					Arch: "*",
					URL:  "wildcard-url",
				},
				{
					OS:   "fake-os-2",
					Arch: "fake-arch-2",
					URL:  "fake-os-2-url",
				},
			},
		}

		result := pkg.GetArchive()
		assert.NotNil(t, result, "Should return wildcard archive when no exact match")
		assert.Equal(t, "wildcard-url", result.URL, "Should return wildcard archive")
		assert.Equal(t, "*", result.OS, "Should be wildcard OS")
		assert.Equal(t, "*", result.Arch, "Should be wildcard Arch")
	})

	t.Run("returns first match when both wildcard and exact exist", func(t *testing.T) {
		// Test that GetArchive returns the first matching archive in slice order
		// When exact match comes first, it returns exact match
		pkg := Package{
			Archives: []Archive{
				{
					OS:   runtime.GOOS,
					Arch: runtime.GOARCH,
					URL:  "exact-match-url",
				},
				{
					OS:   "*",
					Arch: "*",
					URL:  "wildcard-url",
				},
			},
		}

		result := pkg.GetArchive()
		assert.NotNil(t, result, "Should return archive")
		assert.Equal(t, "exact-match-url", result.URL, "Should return first match (exact match)")
		assert.Equal(t, runtime.GOOS, result.OS, "Should return exact OS match")
		assert.Equal(t, runtime.GOARCH, result.Arch, "Should return exact Arch match")
	})

	t.Run("returns wildcard when it comes before exact match", func(t *testing.T) {
		// Test that GetArchive returns the first matching archive in slice order
		// When wildcard comes first, it returns wildcard
		pkg := Package{
			Archives: []Archive{
				{
					OS:   "*",
					Arch: "*",
					URL:  "wildcard-url",
				},
				{
					OS:   runtime.GOOS,
					Arch: runtime.GOARCH,
					URL:  "exact-match-url",
				},
			},
		}

		result := pkg.GetArchive()
		assert.NotNil(t, result, "Should return archive")
		assert.Equal(t, "wildcard-url", result.URL, "Should return first match (wildcard)")
		assert.Equal(t, "*", result.OS, "Should return wildcard OS")
		assert.Equal(t, "*", result.Arch, "Should return wildcard Arch")
	})

	t.Run("returns nil when no match", func(t *testing.T) {
		// Test that GetArchive returns nil when no archive matches
		// Use fake OS/Arch values to ensure test runs on all platforms
		pkg := Package{
			Archives: []Archive{
				{
					OS:   "fake-os-1",
					Arch: "fake-arch-1",
					URL:  "fake-os-1-url",
				},
				{
					OS:   "fake-os-2",
					Arch: "fake-arch-2",
					URL:  "fake-os-2-url",
				},
			},
		}

		result := pkg.GetArchive()
		assert.Nil(t, result, "Should return nil when no archive matches")
	})

	t.Run("returns first matching archive when multiple matches exist", func(t *testing.T) {
		// Test that GetArchive returns the first matching archive in the slice
		pkg := Package{
			Archives: []Archive{
				{
					OS:   runtime.GOOS,
					Arch: runtime.GOARCH,
					URL:  "first-match-url",
				},
				{
					OS:   runtime.GOOS,
					Arch: runtime.GOARCH,
					URL:  "second-match-url",
				},
				{
					OS:   "*",
					Arch: "*",
					URL:  "wildcard-url",
				},
			},
		}

		result := pkg.GetArchive()
		assert.NotNil(t, result, "Should return archive")
		assert.Equal(t, "first-match-url", result.URL, "Should return first matching archive")
	})

	t.Run("empty archives returns nil", func(t *testing.T) {
		// Test that GetArchive returns nil when Archives slice is empty
		pkg := Package{
			Archives: []Archive{},
		}

		result := pkg.GetArchive()
		assert.Nil(t, result, "Should return nil when Archives is empty")
	})

	t.Run("nil archives returns nil", func(t *testing.T) {
		// Test that GetArchive returns nil when Archives is nil
		pkg := Package{
			Archives: nil,
		}

		result := pkg.GetArchive()
		assert.Nil(t, result, "Should return nil when Archives is nil")
	})

	t.Run("wildcard only archive", func(t *testing.T) {
		// Test that GetArchive returns wildcard archive when it's the only one
		pkg := Package{
			Archives: []Archive{
				{
					OS:   "*",
					Arch: "*",
					URL:  "wildcard-only-url",
				},
			},
		}

		result := pkg.GetArchive()
		assert.NotNil(t, result, "Should return wildcard archive")
		assert.Equal(t, "wildcard-only-url", result.URL, "Should return wildcard archive")
		assert.Equal(t, "*", result.OS, "Should be wildcard OS")
		assert.Equal(t, "*", result.Arch, "Should be wildcard Arch")
	})
}
