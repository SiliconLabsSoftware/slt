/*******************************************************************************
 * @file
 * @brief Recipe package references, requirements, and equality checks.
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
	"path/filepath"
	"slices"
	"slt/slt_libs/logger"
	"strings"
	"unicode"

	"github.com/Masterminds/semver/v3"
)

// DependencyCheckSetting is the name of the setting to skip dependency check
const DependencyCheckSetting = "dependency-check"
const toolchainSetting = "toolchain"

// GlobalSettingsForEngines Settings that are global to SLT and all engines
var GlobalSettingsForEngines = []string{DependencyCheckSetting, toolchainSetting}

// SltCoreSettings Settings that are supported by SLT core only
var SltCoreSettings = []string{DependencyCheckSetting}

// Recipe struct
//
// Settings holds the values from the common top-level [settings] TOML table
// (e.g. compiler, target). EngineSettings holds values from per-engine
// sub-tables such as [conan.settings], [archive.settings],
// and is keyed by engine name (use the ConanEngine / ArchiveEngine constants from common.go).
type Recipe struct {
	Version       int    `toml:"version" json:"version"`
	ReleaseStream string `toml:"release-stream,omitempty" json:"release-stream,omitempty"`
	// ReleaseStreamPresent is true when the recipe TOML included a release-stream key
	// (even if the value is empty). Omitted key → false. Not persisted.
	ReleaseStreamPresent bool              `toml:"-" json:"-"`
	ConanRepos           []string          `toml:"conan-repos,omitempty" json:"conan.repos,omitempty"`
	ArchiveRepos         []string          `toml:"archive-repos,omitempty" json:"archive.repos,omitempty"`
	Packages             []RecipePackage   `toml:"dependency,omitempty" json:"dependency,omitempty"`
	Settings             map[string]string `toml:"settings,omitempty" json:"settings,omitempty"`
	EngineSettings       map[string]string `toml:"-" json:"engine.settings,omitempty"`
}

// RecipeFile struct - deprecated
// is kept here for backward compatibility with slt_web_server
type RecipeFileDeprecated struct {
	Dependency map[string]interface{} `toml:"dependency,omitzero" json:"dependency,omitzero"`
}

// RecipePackage struct
// *package - package which can be installed by the user (stored in the manifest)
// *localPackage - already installed package
// *RecipePackage - package to be installed
type RecipePackage struct {
	Id                string `toml:"-" json:"id"`
	Version           string `toml:"version,omitempty" json:"version,omitempty"`
	PreRelease        bool   `toml:"prerelease,omitempty" json:"prerelease,omitempty"`
	Force             bool   `toml:"force,omitempty" json:"force,omitempty"`
	InstallerType     string `toml:"installer,omitempty" json:"installer,omitempty"`
	PackageType       string `toml:"type,omitempty" json:"type,omitempty"`
	User              string `toml:"user,omitempty" json:"user,omitempty"`
	Channel           string `toml:"channel,omitempty" json:"channel,omitempty"`
	Reference         string `toml:"ref,omitempty" json:"ref,omitempty"`
	CompatibleVersion string `toml:"compatibleVersion,omitempty" json:"compatibleVersion,omitempty"`
	Optional          bool   `toml:"optional,omitempty" json:"optional,omitempty"`
	Escape            bool   `toml:"escape,omitempty" json:"escape,omitempty"`
	ReleaseStream     string `toml:"releaseStream,omitempty" json:"releaseStream,omitempty"`
	// ReleaseStreamResolved marks in-memory release-stream handoff for dependency
	// resolution; not persisted to recipe or lock files.
	ReleaseStreamResolved bool `toml:"-" json:"-"`
}

// DefaultConanUser is used when building a Conan ref that has a channel but no
// explicit user. Conan requires user whenever channel is set (pkg/version@user/channel).
const DefaultConanUser = "silabs"

// MakeRef func
func (recipePkg *RecipePackage) MakeRef() string {
	if recipePkg.InstallerType == ArchiveEngine {
		if recipePkg.Version == "" {
			return recipePkg.Id
		}
		return recipePkg.Id + "/" + recipePkg.Version
	}
	var sb strings.Builder

	sb.WriteString(recipePkg.Id)
	if recipePkg.Version != "" {
		sb.WriteString("/")
		sb.WriteString(recipePkg.Version)
	}
	// Conan: channel requires user. Prefer recipe user; else default when channel is set.
	user := recipePkg.User
	if user == "" && recipePkg.Channel != "" {
		user = DefaultConanUser
	}
	if user != "" {
		sb.WriteString("@")
		sb.WriteString(user)
	}
	if recipePkg.Channel != "" {
		sb.WriteString("/")
		sb.WriteString(recipePkg.Channel)
	}
	if recipePkg.PreRelease {
		sb.WriteString("|")
		sb.WriteString("prerelease")
	}
	if recipePkg.Force {
		sb.WriteString("|")
		sb.WriteString("force")
	}
	if recipePkg.Escape {
		sb.WriteString("|")
		sb.WriteString("escape")
	}
	if recipePkg.PackageType == PackageTypeTools {
		sb.WriteString("|")
		sb.WriteString("tool-requires")
	}
	return sb.String()
}

// Equal func
func (recipePkg *RecipePackage) Equal(other RecipePackage) bool {
	return *recipePkg == other
}

// IdVersion func
func (recipePkg *RecipePackage) IdVersion() string {
	if recipePkg.Version != "" {
		return recipePkg.Id + "/" + recipePkg.Version
	}
	return recipePkg.Id
}

// IsInstallable func
// Returns true if the package is installable
// A package is installable if it has an installer type and a version or reference
func (recipePkg *RecipePackage) IsInstallable() bool {
	return recipePkg.InstallerType != "" && recipePkg.Version != ""
}

// IsCompleteReference func
// Returns true if the package is a complete reference
func (recipePkg *RecipePackage) IsCompleteReference() bool {
	switch recipePkg.InstallerType {
	case ConanEngine:
		if recipePkg.Reference != "" {
			return isCompleteConanReference(recipePkg.Reference)
		}
		return false
	case P2Engine:
		return recipePkg.Version != "" && recipePkg.Reference != ""
	case ArchiveEngine:
		return (recipePkg.Version != "" && recipePkg.Id != "") || (recipePkg.Reference != "")
	}
	return false
}

// isCompleteConanReference checks whether ref matches the complete Conan
// reference format: name/version@user#recipeRevision (with optional extras
// like channel, or package ID after the revision).
func isCompleteConanReference(ref string) bool {
	if ref == "" {
		return false
	}

	hashIdx := strings.Index(ref, "#")
	if hashIdx == -1 {
		return false
	}
	if hashIdx == len(ref)-1 {
		return false
	}

	main := ref[:hashIdx]
	revisionAndExtras := ref[hashIdx+1:]

	revision := revisionAndExtras
	if i := strings.IndexAny(revisionAndExtras, "%:"); i != -1 {
		revision = revisionAndExtras[:i]
	}
	if revision == "" {
		return false
	}

	atIdx := strings.Index(main, "@")
	if atIdx == -1 {
		return false
	}
	if atIdx == len(main)-1 {
		return false
	}

	nameVersion := main[:atIdx]
	userPart := main[atIdx+1:]

	user := userPart
	if i := strings.Index(userPart, "/"); i != -1 {
		user = userPart[:i]
	}
	if user == "" {
		return false
	}

	slashIdx := strings.Index(nameVersion, "/")
	if slashIdx == -1 {
		return false
	}
	if slashIdx == 0 {
		return false
	}
	if slashIdx == len(nameVersion)-1 {
		return false
	}

	name := nameVersion[:slashIdx]
	version := nameVersion[slashIdx+1:]

	if name == "" {
		return false
	}
	if version == "" {
		return false
	}
	return true
}

// looksLikeFilePath returns true when ref appears to be a filesystem path
// rather than a package reference.
func looksLikeFilePath(ref string) bool {
	if strings.ContainsRune(ref, '\\') {
		return true
	}
	if strings.HasPrefix(ref, "/") || strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../") {
		return true
	}
	if len(ref) >= 3 && unicode.IsLetter(rune(ref[0])) && ref[1] == ':' && (ref[2] == '/' || ref[2] == '\\') {
		return true
	}
	ext := strings.ToLower(filepath.Ext(ref))
	switch ext {
	case ".slt", ".slconf", ".toml", ".json", ".yaml", ".yml", ".xml":
		return true
	}
	return false
}

// MakeReсipeFromRef func
//
//		id/version@user/channel|prerelease|force|escape|tool-requires
//	 converts a reference string, whose format is defined above and that can be supplied by a user,
//	 into a more easily referencable structure
func MakeReсipeFromRef(ref string) (*RecipePackage, error) {
	if looksLikeFilePath(ref) {
		return nil, fmt.Errorf("%q looks like a file path, not a package reference; use the -f flag to install from a file", ref)
	}
	ret := RecipePackage{}
	var flags []string
	var items []string
	flags = strings.Split(ref, "|")
	if len(flags) > 1 {
		items = strings.Split(flags[0], "/")
	} else {
		items = strings.Split(ref, "/")
	}
	if len(items) == 1 {
		idUser := strings.Split(items[0], "@")
		ret.Id = idUser[0]
		if len(idUser) == 2 {
			ret.User = idUser[1]
		}
	} else if len(items) > 1 {
		ret.Id = items[0]
		idx := slices.IndexFunc(items, func(p string) bool { return strings.Contains(p, "@") })
		if idx != -1 {
			versionUser := items[idx]
			i := strings.Index(versionUser, "@")
			ret.User = versionUser[i+1:]
			items[idx] = versionUser[:i]
			// When ref is id@user/channel (no version), @ is on items[0]; refresh Id.
			if idx == 0 {
				ret.Id = items[0]
			}
		}
		if strings.Contains(items[1], "~") {
			if items[1] == "~" {
				ret.Version = "~"
			} else {
				_, _, err := semVersFromTilda(items[1])
				if err == nil {
					ret.Version = items[1]
				} else {
					return nil, fmt.Errorf("wrong references %s: %s", ref, err)
				}
			}
		} else {
			_, err := PkgSemVer(items[1], "")
			if err == nil {
				ret.Version = items[1]
			}
		}
		if len(items) == 2 && ret.Version == "" {
			ret.Channel = items[1]
		} else if len(items) == 3 {
			ret.Channel = items[2]
		}
	}
	if strings.Contains(ref, "prerelease") {
		ret.PreRelease = true
	}
	if strings.Contains(ref, "force") {
		ret.Force = true
	}
	if strings.Contains(ref, "escape") {
		ret.Escape = true
	}
	if strings.Contains(ref, "tool-requires") {
		ret.PackageType = PackageTypeTools
	}
	return &ret, nil
}

func slicesEqual(slice1 []string, slice2 []string) bool {
	if len(slice1) != len(slice2) {
		return false
	}
	for _, s1 := range slice1 {
		if !slices.Contains(slice2, s1) {
			return false
		}
	}
	return true
}

func recipePackagesEqual(slice1 []RecipePackage, slice2 []RecipePackage) bool {
	if len(slice1) != len(slice2) {
		return false
	}
	for _, s1 := range slice1 {
		idx := slices.IndexFunc(slice2, func(p RecipePackage) bool {
			return p.Equal(s1)
			// return p.Id == s1.Id &&
			// 	p.Force == s1.Force &&
			// 	p.PreRelease == s1.PreRelease &&
			// 	p.InstallerType == s1.InstallerType && p.Version == s1.Version && p.PackageType == s1.PackageType &&
			// 	p.Optional == s1.Optional && p.User == s1.User && p.Channel == s1.Channel
		})
		if idx == -1 {
			return false
		}
	}
	return true
}

// Equal func
func (r *Recipe) Equal(other Recipe) bool {
	return r.Version == other.Version &&
		r.ReleaseStream == other.ReleaseStream &&
		r.ReleaseStreamPresent == other.ReleaseStreamPresent &&
		slicesEqual(r.ArchiveRepos, other.ArchiveRepos) &&
		slicesEqual(r.ConanRepos, other.ConanRepos) &&
		recipePackagesEqual(r.Packages, other.Packages) &&
		maps.Equal(r.Settings, other.Settings) &&
		maps.Equal(r.EngineSettings, other.EngineSettings)
}

// FindInstallablePackage func
// Finds a package in the recipe by id and version
// If version is empty or "~", returns the latest package with the given id
// If version is a semver, returns the package with the exact version
// If version is a tilda version, returns the package with the compatible version
// If the package is not found, returns nil
func (r *Recipe) FindInstallablePackage(id string, version string) *RecipePackage {
	if len(r.Packages) == 0 {
		return nil
	}

	var minVersion *semver.Version
	var maxVersion *semver.Version
	latestVersion, _ := semver.NewVersion("0.0.0")
	var latestPkg RecipePackage
	var useTilda, useLatest bool
	var err error

	if version != "~" && strings.HasPrefix(version, "~") {
		minVersion, maxVersion, err = semVersFromTilda(version)
		if err != nil {
			logger.LogError("Recipe, FindInstallablePackage: Package %s; version: %s - version conversion error: %v", id, version, err)
			return nil
		}
		useTilda = true
	} else if version == "" || version == "~" {
		useLatest = true
	} else {
		_, err = PkgSemVer(version, "")
		if err != nil {
			logger.LogError("Recipe, FindInstallablePackage: Package %s; version: %s; error: %s - malformed version error", id, version, err.Error())
			return nil
		}
	}

	for _, pkg := range r.Packages {
		if pkg.IsInstallable() {
			if pkg.Id == id {
				if pkg.Version == version {
					//exact version match - return it
					return &pkg
				} else if useTilda {
					//serch via compatibility format https://confluence.silabs.com/display/SS/SLT+Lock+and+Recipe+Files#SLTLockandRecipeFiles-versionCompatibilityVersionCompatibilityFormat
					if pkg.Version == "" && latestPkg.Id == "" {
						//pick the latest as most compatible for now
						latestPkg = pkg
					} else {
						pkgVersion, err := PkgSemVer(pkg.Version, pkg.InstallerType)
						if err != nil {
							logger.LogError("Recipe, FindInstallablePackage: Package %s; version: %s, conversion error: %v", pkg.Id, pkg.Version, err)
							return nil
						}
						minCheck := pkgVersion.Compare(minVersion)
						maxCheck := pkgVersion.Compare(maxVersion)
						if minCheck >= 0 && maxCheck < 0 {
							//if there are few compatible version - pick the latest
							if latestVersion.Compare(pkgVersion) <= 0 {
								latestVersion = pkgVersion
								latestPkg = pkg
							}
						}
					}
				} else if useLatest {
					//search for the latest
					pkgVersion, err := PkgSemVer(pkg.Version, pkg.InstallerType)
					if err != nil {
						logger.LogError("Recipe, FindInstallablePackage: Package %s; version: %s, conversion error: %v", pkg.Id, pkg.Version, err)
						return nil
					}
					if latestVersion.Compare(pkgVersion) <= 0 {
						latestVersion = pkgVersion
						latestPkg = pkg
					}
				}
			} //if pkg.Id == id {
		}
	}
	if latestPkg.Id == "" {
		logger.Log("Recipe, FindInstallablePackage: Package %s; version: %s not found in the recipe", id, version)
		return nil
	}
	return &latestPkg
}

// GetSetting returns the value of a setting by name.
// Returns the value and true if found, or empty string and false if not.
func (r *Recipe) GetSetting(name string) (string, bool) {
	if r.Settings == nil {
		return "", false
	}
	val, ok := r.Settings[name]
	return val, ok
}

// ContainsCompleteReferences func
// Returns true if the recipe contains complete references
func (r *Recipe) ContainsCompleteReferences() bool {
	if len(r.Packages) == 0 {
		return false
	}
	for _, pkg := range r.Packages {
		if !pkg.IsCompleteReference() {
			if pkg.Reference != "" {
				logger.Log("Recipe, ContainsCompleteReferences: package %s is not a complete reference: %s", pkg.IdVersion(), pkg.Reference)
			} else {
				logger.Log("Recipe, ContainsCompleteReferences: package %s is not a complete reference", pkg.IdVersion())
			}
			return false
		}
	}
	return true
}

// FindPackage func
// Finds a package in the recipe by id, version and installer type
func (r *Recipe) FindPackage(id string, version string) *RecipePackage {
	if len(r.Packages) == 0 {
		return nil
	}
	idxs := make([]int, 0)
	for i := range r.Packages {
		if r.Packages[i].Id == id {
			idxs = append(idxs, i)
		}
	}
	if len(idxs) == 0 {
		logger.Log("Recipe, FindPackage: Package %s; version: %s not found in the recipe", id, version)
		return nil
	}
	if len(idxs) == 1 {
		return &r.Packages[idxs[0]]
	}

	matches := make([]RecipePackage, len(idxs))
	for i, idx := range idxs {
		if strings.HasPrefix(version, r.Packages[idx].Version) {
			return &r.Packages[idx]
		}
		matches[i] = r.Packages[idx]
	}

	picked, err := SearchRecipePackage(matches, id, version)
	if err != nil {
		logger.LogError("FindPackage: No recipe found for id: %s, version: %s; recipe packages: %+v", id, version, matches)
		return nil
	}
	for _, idx := range idxs {
		if r.Packages[idx].Equal(picked) {
			return &r.Packages[idx]
		}
	}
	logger.LogError("FindPackage: picked recipe not found back in engine deps: id: %s, version: %s, engine: %s", id, version)

	return nil
}

// GetEngineSettings returns the settings for a given engine
// the settings are presented in the following format:
// "archive.build_type": "release", "archive.setting": "archive",
// "conan.build_type": "debug", "conan.compiler.version": "14.2.rel1",
// this method shall return the settings in the following format:
// "build_type": "release", "setting": "archive",
func (r *Recipe) GetEngineSettings(engine string) map[string]string {
	if len(r.EngineSettings) == 0 || engine == "" {
		return nil
	}
	var ret map[string]string
	for key, value := range r.EngineSettings {
		head, rest, ok := strings.Cut(key, ".")
		if !ok || head != engine {
			continue
		}
		if ret == nil {
			ret = make(map[string]string)
		}
		ret[rest] = value
	}
	return ret
}
