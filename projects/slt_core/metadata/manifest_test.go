/*******************************************************************************
 * @file
 * @brief Tests package manifest entries, references, and installability checks.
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

//Package metadata implementation
package metadata

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestManifestToString(t *testing.T) {
	prepareObjects()

	for _, pkg := range manifest {
		expected := pkg.String(FormatTypeAll)
		assert.True(t, strings.Contains(expected, "Id:"), expected)
		assert.True(t, strings.Contains(expected, "Installer type:"), expected)
		assert.True(t, strings.Contains(expected, "Package type:"), expected)
		if len(pkg.Dependencies) > 0 {
			assert.True(t, strings.Contains(expected, "Dependencies:"), expected)
		} else if pkg.InstallerType == "archive" {
			assert.True(t, strings.Contains(expected, "Archives:"), expected)
			assert.True(t, strings.Contains(expected, "OS:"), expected)
			assert.True(t, strings.Contains(expected, "Archive:"), expected)
			assert.True(t, strings.Contains(expected, "URL:"), expected)
		} else if pkg.InstallerType == "git" {
			assert.True(t, strings.Contains(expected, "Git Repo:"), expected)
		}
		if pkg.Id == "sdm-cli" {
			assert.True(t, strings.Contains(expected, "ReleaseNotesUrl: release-notes-url"), expected)
		}
	}
}

/*
Unit test - ProcessSilabsVersion(): test output version when input
version is Java Amazon Corretto version 17
*/
func Test_IsInstallable(t *testing.T) {
	pkg := Package{
		Id: "ddd",
	}
	assert.True(t, pkg.IsInstallable())

	pkg.Archives = []Archive{
		{
			OS:   "windows",
			Arch: "amd64",
		},
		{
			OS:   "linux",
			Arch: "amd64",
		},
		{
			OS:   "linux",
			Arch: "arm64",
		},
		{
			OS:   "darwin",
			Arch: "amd64",
		},
		{
			OS:   "darwin",
			Arch: "arm64",
		},
	}
	assert.True(t, pkg.IsInstallable())

	pkg.Archives = []Archive{
		{
			OS:   "test",
			Arch: "test",
		},
	}
	assert.False(t, pkg.IsInstallable())
}

func TestPackageIsEqual(t *testing.T) {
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
		SaveContent: true,
	}

	pkg2 := Package{
		Id:            "Id",
		InstallerType: "InstallerType",
		Label:         "Label",
		Description:   "Description",
		Version:       "Version",
		TargetLayout:  "TargetLayout",
		Dependencies: []DependencyManifest{
			{
				Id:      "pkgB",
				Version: "2.2.3",
			},
			{
				Id:      "pkgA",
				Version: "1.2.3",
			},
		},
		GitRepo: "GitRepo",
		SltPropertyMap: map[string]string{
			"one":   "two",
			"three": "four",
		},
		Archives: []Archive{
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
		},
		Hidden:            true,
		PackageType:       "PackageType",
		Tags:              []string{"tag-1", "tag-2", "tag-3"},
		CompatibleVersion: "CompatibleVersion",
		SaveContent:       true,
	}
	assert.True(t, pkg2.IsEqual(pkg1))

	pkg2.Archives[1].Arch = "OS"
	assert.False(t, pkg2.IsEqual(pkg1))

	pkg2.Tags[0] = "tag"
	assert.False(t, pkg2.IsEqual(pkg1))

	pkg2.Tags[0] = "tag-1"
	pkg2.Dependencies = []DependencyManifest{}
	assert.False(t, pkg2.IsEqual(pkg1))

	pkg2.Label = "new label"
	assert.False(t, pkg2.IsEqual(pkg1))
}

/*
TestManifest_PackageIsEqualShortcutConfigs verifies package comparison detects
differences in declarative shortcut metadata.
*/
func TestManifest_PackageIsEqualShortcutConfigs(t *testing.T) {
	// Set up otherwise-identical packages with different shortcut targets.
	pkg1 := Package{
		Id:            "v6-base",
		InstallerType: ArchiveEngine,
		ShortcutConfigs: &PackageShortcutConfigs{Configs: []PackageShortcutConfig{{
			OS:         "windows",
			TargetPath: "SimplicityStudio-6/studio.exe",
			Locations:  []string{ShortcutLocStartMenu},
		}}},
	}
	pkg2 := pkg1
	pkg2.ShortcutConfigs = &PackageShortcutConfigs{Configs: []PackageShortcutConfig{{
		OS:         "windows",
		TargetPath: "SimplicityStudio-6/alternate.exe",
		Locations:  []string{ShortcutLocStartMenu},
	}}}

	// Compare both directions to ensure shortcut differences are not ignored.
	assert.False(t, pkg1.IsEqual(pkg2))
	assert.False(t, pkg2.IsEqual(pkg1))
}

func TestPackageConvertToLocalPackage(t *testing.T) {
	src := Package{
		Id:                "pkg-id",
		InstallerType:     "archive",
		Label:             "pkg-label",
		Description:       "pkg-desc",
		Version:           "1.0.0",
		TargetLayout:      "layout",
		Dependencies:      []DependencyManifest{{Id: "dep", Version: "1.0.0"}},
		GitRepo:           "https://git/repo",
		Archives:          []Archive{{OS: "linux", Arch: "amd64", URL: "https://x"}},
		Hidden:            true,
		PackageType:       "sdk",
		Tags:              []string{"a"},
		CompatibleVersion: "0.9.0",
		SubPackage:        true,
		SltPropertyMap:    map[string]string{"k": "v"},
		SourceUrl:         "https://src",
		SaveContent:       true,
	}

	got := src.ConvertToLocalPackage()
	assert.NotNil(t, got)
	assert.Empty(t, got.Path)
	assert.Empty(t, got.Reference)
	assert.False(t, got.Overwrite)
	assert.Empty(t, got.Content)
	assert.Nil(t, got.Subpackages)
	assert.Empty(t, got.DownloadFile)
	assert.Nil(t, got.Shortcuts)

	assert.Equal(t, "pkg-id", got.Id)
	assert.Equal(t, "archive", got.InstallerType)
	assert.Equal(t, "pkg-label", got.Label)
	assert.Equal(t, "pkg-desc", got.Description)
	assert.Equal(t, "1.0.0", got.Version)
	assert.Equal(t, "sdk", got.PackageType)
	assert.Equal(t, "0.9.0", got.CompatibleVersion)
	assert.True(t, got.SubPackage)
	assert.True(t, got.SaveContent)

	assert.Empty(t, got.TargetLayout)
	assert.Nil(t, got.Dependencies)
	assert.Empty(t, got.GitRepo)
	assert.Nil(t, got.Archives)
	assert.False(t, got.Hidden)
	assert.Nil(t, got.Tags)
	assert.Nil(t, got.SltPropertyMap)
	assert.Empty(t, got.SourceUrl)
}

func TestPackageIsEqualSaveContentMismatch(t *testing.T) {
	a := Package{
		Id:            "id",
		InstallerType: "archive",
		Label:         "label",
		Version:       "1.0.0",
		SaveContent:   true,
	}
	b := a
	b.SaveContent = false
	assert.False(t, a.IsEqual(b))
	assert.False(t, b.IsEqual(a))
}
