/*******************************************************************************
 * @file
 * @brief Display labels, package matching, and filesystem locations for Wing API types.
 *******************************************************************************
 * # License
 * <b>Copyright 2024, 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

package w_api

import (
	"fmt"
	"os"
	"path/filepath"
	"slt/wing/w_go"

	"golang.org/x/exp/slices"
)

// This file contains methods that augment the generated API with additional functionality.

func (ref *WingBoardReference) ShortDescription() string {
	var rev string
	if ref.Revision == "" {
		rev = "<no revision>"
	} else {
		rev = "revision " + ref.Revision
	}
	return fmt.Sprintf("Board %s, %s", ref.Id, rev)
}

func (ref *WingBoard) ShortDescription() string {
	var rev string
	if ref.Revision == "" {
		rev = "<no revision>"
	} else {
		rev = "revision " + ref.Revision
	}
	return fmt.Sprintf("Board %s, %s", ref.Id, rev)
}

func (ref *WingKitReference) ShortDescription() string {
	return fmt.Sprintf("Kit %s: %s", ref.Id, ref.Opn)
}

func (p *WingPackage) Label() string {
	platform := ""
	if p.Os != "" || p.Arch != "" {
		platform = fmt.Sprintf(" (%v/%v)", p.Os, p.Arch)
	}
	return fmt.Sprintf("%v %v+%v%v: %v", p.Id, p.Version, p.Build, platform, p.Name)
}

// Every one of tags in the passed string must be present.
func (pkg *WingPackage) TagsMatch(tags []string) bool {
	// No tags passed, it's good.
	if len(tags) == 0 {
		return true
	}
	// Tags are passed, and no tags in a package. Wrong.
	if pkg.Tags == nil {
		return false
	}

	// Check if every tag is present.
	for _, tag := range tags {
		if !slices.Contains(pkg.Tags, tag) {
			return false
		}
	}

	// All good.
	return true
}

func (pkg WingPackage) ArchMatches() bool {

	// No arch, everything matches
	if pkg.Os == "" && pkg.Arch == "" {
		return true
	}

	// Return if it matches local
	return w_go.IsMatchingLocal(pkg.Os, pkg.Arch)
}

func (local *WingLocalInfo) Count() int {
	return len(local.Packages)
}

func (local *WingLocalInfo) AddDownload(pkg *WingPackage, downloadFile string, installPath string) *WingLocalPackage {
	newPackage := WingLocalPackage{
		Id:           pkg.Id,
		Name:         pkg.Name,
		Os:           pkg.Os,
		Arch:         pkg.Arch,
		Version:      pkg.Version,
		Build:        pkg.Build,
		DownloadFile: downloadFile,
		InstallPath:  installPath,
		Content:      pkg.Content,
		ReadmeUrl:    pkg.ReadmeUrl,
		Tags:         pkg.Tags,
		Path:         pkg.Path,
	}
	local.Packages = append(local.Packages, &newPackage)
	return &newPackage
}

func (local *WingLocalInfo) RemovePackage(id string) {
	local.RemoveVersionedPackage(id, "")
}

// Removes the package of the given id and package version. If version is empty, removes all packages of the given id.
func (local *WingLocalInfo) RemoveVersionedPackage(id string, version string) {
	filtered := [](*WingLocalPackage){}
	for _, pkg := range local.Packages {
		if pkg.Id != id {
			filtered = append(filtered, pkg)
		} else {
			// same id, but if we are removing a specific version, we still keep packages
			// of different versions
			if version != "" && pkg.Version != version {
				filtered = append(filtered, pkg)
			}
		}
	}
	local.Packages = filtered
}

func (p *WingLocalPackage) Label() string {
	platform := ""
	if p.Os != "" || p.Arch != "" {
		platform = fmt.Sprintf(" (%v/%v)", p.Os, p.Arch)
	}
	return fmt.Sprintf("%v %v+%v%v: %v", p.Id, p.Version, p.Build, platform, p.Name)
}

func (pkg *WingLocalPackage) IsSameAs(anotherPackage *WingLocalPackage) bool {
	if pkg.Id != anotherPackage.Id {
		return false
	}
	if pkg.Version != anotherPackage.Version {
		return false
	}
	if pkg.Build != anotherPackage.Build {
		return false
	}
	if !slices.Equal(pkg.Tags, anotherPackage.Tags) {
		return false
	}
	return true
}

func (pkg WingSite) Len() int {
	return len(pkg.Packages)
}

func (pkg WingSite) Swap(i, j int) {
	var p = pkg.Packages[i]
	pkg.Packages[i] = pkg.Packages[j]
	pkg.Packages[j] = p
}

func (pkg WingSite) Package(packageId string) *WingPackage {
	for _, p := range pkg.Packages {
		if p.Id == packageId {
			return p
		}
	}
	return nil
}

func (pkg WingSite) Less(i, j int) bool {
	var p1 = pkg.Packages[i]
	var p2 = pkg.Packages[j]

	if p1.Os != p2.Os {
		return p1.Os < p2.Os
	}
	if p1.Arch != p2.Arch {
		return p1.Arch < p2.Arch
	}

	if p1.Id != p2.Id {
		return p1.Id < p2.Id
	}

	if p1.Version != p2.Version {
		return p1.Version < p2.Version
	}
	if p1.Build != p2.Build {
		return p1.Build < p2.Build
	}
	return false
}

func (grp *WingGroup) TagsMatch(tags []string) bool {
	return true
}

func (wci *WingCaptureInterface) AddSource(dch *WingDebugChannelSource) {
	wci.Sources = append(wci.Sources, dch)
}

func (wci *WingCaptureInterface) RemoveSource(token string) {
	i := slices.IndexFunc(wci.Sources, func(dch *WingDebugChannelSource) bool {
		return dch.Token == token
	})
	if i > -1 {
		wci.Sources = append(wci.Sources[:i], wci.Sources[i+1:]...)
	}
}

// Returns the rood app directory for the device manager, typically ~/.silabs/sdm
func SdmAppDirectory() string {
	return filepath.Join(SilabsDirectory(), "sdm")
}

// Returns the root Silabs directory per user, typically ~/.silabs
func SilabsDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic("Could not locate user home directory.")
	}
	dir := filepath.Join(home, SilabsRootDirectory)
	err = w_go.EnsureDirectory(dir)
	if err != nil {
		panic("Could not create silabs root directory: " + err.Error())
	}
	return dir
}

// downloadCacheDirectory overrides Wing's legacy per-user cache directory when
// an embedding application supplies a cache location.
var downloadCacheDirectory string

// SetDownloadCacheDirectory configures the directory returned by
// DownloadCacheDirectory. An empty value restores the legacy per-user default.
func SetDownloadCacheDirectory(path string) {
	downloadCacheDirectory = path
}

// Returns the download cache directory, which is where all the packages
// will be installed.
func DownloadCacheDirectory() string {
	if downloadCacheDirectory != "" {
		return downloadCacheDirectory
	}

	dlCache := filepath.Join(SilabsDirectory(), SilabsRelativeInstallDirectory)
	w_go.EnsureDirectory(dlCache)

	apackJson := filepath.Join(dlCache, "apack-link.json")
	apackJsonContent := `{"version":"2","link":[{"type":"search"}]}`
	if _, err := os.Stat(apackJson); os.IsNotExist(err) {
		os.WriteFile(apackJson, []byte(apackJsonContent), 0666)
	}
	return dlCache
}

func IsTypeStringArray(typeName string) bool {
	return typeName == string(WingConfigType_stringarray)
}

func IsTypeBoolArray(typeName string) bool {
	return typeName == string(WingConfigType_boolarray)
}

func IsTypeNumberArray(typeName string) bool {
	return typeName == string(WingConfigType_numberarray)
}
