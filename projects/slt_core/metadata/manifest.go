/*******************************************************************************
 * @file
 * @brief Package manifest entries, references, and installability checks.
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

//Package metadata implementation
package metadata

import (
	"fmt"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// URLResolver maps a logical URL string to a concrete fetch URL (e.g. presigned HTTPS). Engines may
// supply their own implementation when URL alone is not sufficient to download.
type URLResolver func(url string) (string, error)

// ManifestSource is a single manifest URL with optional resolved download overrides.
// URL is always used for cache-path identity and .zip detection (see assets.SyncAssetByURL).
// When DownloadURL and TimestampDownloadURL are empty, URL is also the fetch URL (typical https
// manifest from settings.toml or .ini). When they are set—after calling Resolver when non-nil—those
// fields are the HTTPS download targets while URL may remain a logical identifier.
type ManifestSource struct {
	Name                 string
	URL                  string
	DownloadURL          string
	TimestampDownloadURL string
	Resolver             URLResolver
}

// RestrictedType represents the access restriction level for a package.
type RestrictedType string

const (
	RestrictedNone       RestrictedType = ""
	RestrictedHidden     RestrictedType = "hidden-restricted"
	RestrictedAdvertised RestrictedType = "advertised-restricted"
)

// Package struct
type Package struct {
	Id                string                  `json:"id"`
	InstallerType     string                  `json:"installerType"`
	Label             string                  `json:"label,omitempty"`
	Description       string                  `json:"description,omitempty"`
	Version           string                  `json:"version,omitempty"`
	Reference         string                  `json:"ref,omitempty"`
	TargetLayout      string                  `json:"targetLayout,omitempty"`
	Dependencies      []DependencyManifest    `json:"dependencies,omitempty"`
	GitRepo           string                  `json:"gitRepo,omitempty"`
	Archives          []Archive               `json:"archives,omitempty"`
	Hidden            bool                    `json:"hidden,omitempty"`
	PackageType       string                  `json:"packageType,omitempty"`
	Tags              []string                `json:"tags,omitempty"`
	CompatibleVersion string                  `json:"compatibleVersion,omitempty"`
	SubPackage        bool                    `json:"subPackage,omitempty"`
	SltPropertyMap    map[string]string       `json:"sltPropertyMap,omitempty"`
	SourceUrl         string                  `json:"sourceUrl,omitempty"`
	SaveContent       bool                    `json:"saveContent,omitempty"`
	RestrictedType    RestrictedType          `json:"restrictedType,omitempty"`
	ContactUrl        string                  `json:"contactUrl,omitempty"`
	ShortcutConfigs   *PackageShortcutConfigs `json:"shortcutConfigs,omitempty"`
	// ConanChannel is the Conan channel associated with the package in the manifest (release stream membership).
	ConanChannel string `json:"conanChannel,omitempty"`
}

// PackageShortcutConfigs defines the shortcut configurations supplied by a package manifest.
type PackageShortcutConfigs struct {
	Configs []PackageShortcutConfig `json:"configs,omitempty"`
}

// PackageShortcutConfig defines a platform-specific shortcut configuration.
type PackageShortcutConfig struct {
	OS         string   `json:"os,omitempty"`
	TargetPath string   `json:"targetPath,omitempty"`
	Label      string   `json:"label,omitempty"`
	Locations  []string `json:"locations,omitempty"`
	IconPath   string   `json:"iconPath,omitempty"`
}

// FillMissingConanReference populates the reference for older Conan manifest
// rows that predate the ref field. The user defaults to silabs when the user
// property is missing or empty; releaseStream is used as the channel when set.
// Existing references and non-Conan packages are left unchanged.
func (p *Package) FillMissingConanReference() {
	if p == nil || p.InstallerType != ConanEngine || strings.TrimSpace(p.Reference) != "" {
		return
	}
	user := strings.TrimSpace(p.SltPropertyMap[UserKey])
	if user == "" {
		user = "silabs"
	}
	ref := fmt.Sprintf("%s/%s@%s", p.Id, p.Version, user)
	if stream := strings.TrimSpace(p.SltPropertyMap[ReleaseStreamKey]); stream != "" {
		ref += "/" + stream
	}
	p.Reference = ref
}

/*
SltPropertyMap contains:
	compatibleVersion
	packageType
	subPackage
	releaseNotesUrl
	sdkLtsTag
	icon
	releaseStream
*/

// DependencyManifest struct
type DependencyManifest struct {
	Id      string `json:"id"`
	Version string `json:"version,omitempty"`
}

// IdVersion func
func (d *DependencyManifest) IdVersion() string {
	if d.Version != "" {
		return fmt.Sprintf("%s/%s", d.Id, d.Version)
	}
	return d.Id
}

// Archive struct
type Archive struct {
	OS         string `json:"os,omitempty"`
	Arch       string `json:"arch,omitempty"`
	URL        string `json:"url,omitempty"`
	Content    string `json:"content,omitempty"`
	Build      string `json:"build,omitempty"`
	ReadmeUrl  string `json:"readmeUrl,omitempty"`
	ForceClean bool   `json:"forceClean,omitempty"`
	Dir        string `json:"dir,omitempty"`
	Signature  string `json:"signature,omitempty"`
}

// Size struct
type Size struct {
	Id            string `json:"id"`
	InstallerType string `json:"installerType"`
	Label         string `json:"label"`
}

func (p *Package) String(format FormatType) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("  Id: %s\n", p.Id))
	if p.Version != "" {
		sb.WriteString(fmt.Sprintf("  Version: %s\n", p.Version))
	}
	if p.Label != "" {
		sb.WriteString(fmt.Sprintf("  Label: %s\n", p.Label))
	}
	sb.WriteString(fmt.Sprintf("  Installer type: %s\n", p.InstallerType))
	if p.PackageType != "" {
		sb.WriteString(fmt.Sprintf("  Package type: %s\n", p.PackageType))
	}
	if format == FormatTypeInstall {
		return sb.String()
	}
	if len(p.Dependencies) > 0 {
		sb.WriteString("  Dependencies:\n")
		for _, dep := range p.Dependencies {
			sb.WriteString(fmt.Sprintf("    Id: %s\n", dep.Id))
			if dep.Version != "" {
				sb.WriteString(fmt.Sprintf("    Version: %s\n", dep.Version))
			}
		}
	}
	if format == FormatTypeList {
		return sb.String()
	}
	if p.Description != "" {
		sb.WriteString(fmt.Sprintf("  Description: %s\n", p.Description))
	}
	if p.TargetLayout != "" {
		sb.WriteString(fmt.Sprintf("  TargetLayout: %s\n", p.TargetLayout))
	}
	if p.CompatibleVersion != "" {
		sb.WriteString(fmt.Sprintf("  CompatibleVersion: %s\n", p.CompatibleVersion))
	}
	if p.SubPackage {
		sb.WriteString("  SubPackage: true\n")
	}
	if p.SltPropertyMap != nil {
		if val, ok := p.SltPropertyMap["releaseNotesUrl"]; ok {
			sb.WriteString(fmt.Sprintf("  ReleaseNotesUrl: %s\n", val))
		}
	}
	if p.GitRepo != "" {
		sb.WriteString(fmt.Sprintf("  Git Repo: %s\n", p.GitRepo))
	}
	if len(p.Archives) > 0 {
		sb.WriteString("  Archives:\n")
		for _, arch := range p.Archives {
			sb.WriteString(fmt.Sprintf("    OS: %s\n", arch.OS))
			sb.WriteString(fmt.Sprintf("    Archive: %s\n", arch.Arch))
			sb.WriteString(fmt.Sprintf("    URL: %s\n", arch.URL))
		}
	}
	return sb.String()
}

// IsInstallable returns true if given package is installable on the current OS and Arch
func (p *Package) IsInstallable() bool {
	if len(p.Archives) > 0 {
		return slices.IndexFunc(p.Archives, func(a Archive) bool {
			return (a.OS == "*" && a.Arch == "*") || (a.OS == runtime.GOOS && a.Arch == "") ||
				(a.OS == runtime.GOOS && a.Arch == runtime.GOARCH)
		}) != -1
	}
	//return true if no Archives info is present
	return true
}

// RequiresAuth returns true if the package requires authentication to download.
func (p *Package) RequiresAuth() bool {
	return p.RestrictedType == RestrictedHidden
}

// ConvertToLocalPackage func - converts Package to LocalPackage
func (p *Package) ConvertToLocalPackage() *LocalPackage {
	return &LocalPackage{
		Package: Package{
			Id:                p.Id,
			InstallerType:     p.InstallerType,
			Label:             p.Label,
			Description:       p.Description,
			Version:           p.Version,
			Reference:         p.Reference,
			PackageType:       p.PackageType,
			CompatibleVersion: p.CompatibleVersion,
			SubPackage:        p.SubPackage,
			SaveContent:       p.SaveContent,
		},
	}
}

// IsEqual func
func (p *Package) IsEqual(other Package) bool {
	ret := p.Id == other.Id &&
		p.InstallerType == other.InstallerType &&
		p.Label == other.Label &&
		p.Description == other.Description &&
		p.Version == other.Version &&
		p.Reference == other.Reference &&
		p.TargetLayout == other.TargetLayout &&
		p.GitRepo == other.GitRepo &&
		p.Hidden == other.Hidden &&
		p.PackageType == other.PackageType &&
		p.CompatibleVersion == other.CompatibleVersion &&
		p.SubPackage == other.SubPackage &&
		p.SaveContent == other.SaveContent &&
		p.RestrictedType == other.RestrictedType &&
		reflect.DeepEqual(p.ShortcutConfigs, other.ShortcutConfigs)
	if !ret {
		return false
	}
	if !maps.Equal(p.SltPropertyMap, other.SltPropertyMap) {
		return false
	}
	if len(p.Tags) != len(other.Tags) {
		return false
	}
	slices.Sort(p.Tags)
	slices.Sort(other.Tags)
	if !slices.Equal(p.Tags, other.Tags) {
		return false
	}
	if len(p.Dependencies) != len(other.Dependencies) {
		return false
	}
	//we need that extra check for the case for example: p.Dependencies is null and other.Dependencies is not null but empty
	if len(p.Dependencies) > 0 {
		sort.Slice(p.Dependencies, func(i, j int) bool {
			return p.Dependencies[i].Id < p.Dependencies[j].Id
		})
		sort.Slice(other.Dependencies, func(i, j int) bool {
			return other.Dependencies[i].Id < other.Dependencies[j].Id
		})
		if !reflect.DeepEqual(p.Dependencies, other.Dependencies) {
			return false
		}
	}
	if len(p.Archives) != len(other.Archives) {
		return false
	}
	if len(p.Archives) > 0 {

		sort.Slice(p.Archives, func(i, j int) bool {
			switch strings.Compare(p.Archives[i].OS, p.Archives[j].OS) {
			case -1:
				return true
			case 1:
				return false
			}
			return p.Archives[i].Arch < p.Archives[j].Arch
		})
		sort.Slice(other.Archives, func(i, j int) bool {
			switch strings.Compare(other.Archives[i].OS, other.Archives[j].OS) {
			case -1:
				return true
			case 1:
				return false
			}
			return other.Archives[i].Arch < other.Archives[j].Arch
		})
		if !reflect.DeepEqual(p.Archives, other.Archives) {
			return false
		}
	}
	return true
}

// Copy func - makes a hard copy of p
func (p Package) Copy() *Package {
	if ret, err := CopyStructViaReflect(p); err == nil {
		return &ret
	}
	return nil
}

// IsLatest func returns true if package version is empty or equal "~"
func (p *Package) IsLatest() bool {
	return p.Version == "" || p.Version == "~"
}

// IsLatest func returns true if DependencyManifest version is empty or equal "~"
func (d *DependencyManifest) IsLatest() bool {
	return d.Version == "" || d.Version == "~"
}

// IdVersion func
func (p *Package) IdVersion() string {
	if p.Version != "" {
		return p.Id + "/" + p.Version
	}
	return p.Id
}

// IsCompatibleVersion func
func (p *Package) IsCompatibleVersion(version *semver.Version) bool {
	if p.CompatibleVersion == "" || p.CompatibleVersion == AnyCompatibleVersion {
		return true
	}
	pkgVersion, _, err := semVersFromTilda(fmt.Sprintf("~%s", p.CompatibleVersion))
	if err == nil {
		if pkgVersion.Major() == version.Major() {
			if pkgVersion.Minor() == 0 {
				return true
			} else if pkgVersion.Minor() == version.Minor() {
				if pkgVersion.Patch() == 0 {
					return true
				} else if pkgVersion.Patch() == version.Patch() {
					return true
				}
			}
		}
	}
	return false
}

// IsVirtual return true is packae is virtual one (has dependencies and "*" archive)
func (p *Package) IsVirtual() bool {
	return len(p.Dependencies) > 0 && len(p.Archives) == 1 && p.Archives[0].URL == "*"
}

// GetArchive returns archive for the current OS and Arch
func (p *Package) GetArchive() *Archive {
	idx := slices.IndexFunc(p.Archives, func(a Archive) bool {
		return (a.OS == "*" && a.Arch == "*") || (a.OS == runtime.GOOS && a.Arch == runtime.GOARCH)
	})
	if idx != -1 {
		return &p.Archives[idx]
	}
	return nil
}
