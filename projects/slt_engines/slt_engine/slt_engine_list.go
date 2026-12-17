/*******************************************************************************
 * @file
 * @brief Listing archive packages and expanding composite package metadata.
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

//Package sltengine implementation
package sltengine

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slt/slt_core/metadata"
	"slt/wing/w_api"
	"strconv"
	"strings"

	"golang.org/x/exp/slices"
)

// List API implementation
func (context *SltEngine) List(ids []string, _ ...[]string) ([]metadata.Package, error) {
	var err error
	if context.remotesURL == nil {
		if context.remotesURL, err = context.Remotes(); err != nil {
			return nil, err
		}
	}
	ret := []metadata.Package{}
	for _, remote := range context.remotesURL {
		resp, err := http.Get(remote)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, err := context.system.IOReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("list resp.Body error; url: %s; %w", remote, err)
		}
		var site *w_api.WingSite
		if err = json.Unmarshal(body, &site); err != nil {
			return nil, fmt.Errorf("list slt response; url: %s; body: %s; parsing error: %w", remote, string(body), err)
		}

		compositePkgs, err := prepareCompositePackages(ids, site)
		if err != nil {
			return nil, fmt.Errorf("error preparing composite packages for %s: %w", remote, err)
		}
		proceedPackages(ids, site, remote, &ret)
		proceedCompositePkgs(compositePkgs, &ret)
	}
	return ret, nil
}

func isSubPackage(site *w_api.WingSite, pkg *w_api.WingPackage) bool {
	if pkg == nil {
		return false
	}
	for _, group := range site.Groups {
		idx := slices.IndexFunc(group.GroupPackages, func(p *w_api.WingGroupPackage) bool {
			return !p.IndependentPackage && p.Id == pkg.Id && (p.Version == pkg.Version || p.Version == "" || pkg.Version == "")
		})
		if idx != -1 {
			return true
		}
	}
	return false
}

func restrictedTypeForPackage(site *w_api.WingSite, sitePackage *w_api.WingPackage) metadata.RestrictedType {
	if sitePackage != nil && sitePackage.RestrictedType != "" {
		return metadata.RestrictedType(sitePackage.RestrictedType)
	}
	if site != nil && site.RestrictedType != "" {
		return metadata.RestrictedType(site.RestrictedType)
	}
	return ""
}

// there are two types of composite packages in WING:
// 1. group: a virtual pkg which combines pkgs to a group, but virtual pkg is not installed itself
// 2. pkg with dependencies: a parent pkg with subpackages
// both types are defined via WingGroup in WING code, SLT will produce two types of pkgs for manifest:
// 1. group pkg is defined as pkg with OS, Arch and URL set to "*" - i.e. virtual pkg
// 2. pkg with dependencies will have actual URLs for install and dependencies as well
func prepareCompositePackages(ids []string, site *w_api.WingSite) ([]metadata.Package, error) {
	ret := []metadata.Package{}
	for _, group := range site.Groups {
		if ids != nil && !slices.Contains(ids, group.Id) {
			continue
		}

		var pkg = metadata.Package{
			Id:                group.Id,
			Label:             group.Name,
			Version:           group.Version,
			InstallerType:     "archive",
			PackageType:       site.PackageType,
			RestrictedType:    restrictedTypeForPackage(site, nil),
			CompatibleVersion: group.CompatibleVersion,
			Archives: []metadata.Archive{
				{
					OS:         "*",
					Arch:       "*",
					URL:        "*",
					ForceClean: group.ForceClean,
				},
			},
		}
		pkg.Dependencies = make([]metadata.DependencyManifest, 0)
		for _, groupPkg := range group.GroupPackages {
			if groupPkg.Id == group.Id {
				return nil, fmt.Errorf("group %s contains itself as package", group.Id)
			}
			pkg.Dependencies = append(pkg.Dependencies, metadata.DependencyManifest{
				Id:      groupPkg.Id,
				Version: groupPkg.Version,
			})
		}
		ret = append(ret, pkg)
	}
	return ret, nil
}

/**
 * shortcutConfigsFromWing copies shortcut configuration metadata from a Wing package into an SLT manifest package.
 *
 * @param configs the Wing shortcut configuration to copy.
 * @return an independent SLT shortcut configuration, or nil when configs is nil.
 */
func shortcutConfigsFromWing(configs *w_api.PackageShortcutConfigs) *metadata.PackageShortcutConfigs {
	if configs == nil {
		return nil
	}

	// Copy each configuration so the manifest does not share mutable Wing slices.
	ret := &metadata.PackageShortcutConfigs{
		Configs: make([]metadata.PackageShortcutConfig, len(configs.Configs)),
	}
	for i, config := range configs.Configs {
		// Copy scalar fields and duplicate locations for an independent manifest value.
		ret.Configs[i] = metadata.PackageShortcutConfig{
			OS:         config.OS,
			TargetPath: config.TargetPath,
			Label:      config.Label,
			Locations:  append([]string(nil), config.Locations...),
			IconPath:   config.IconPath,
		}
	}
	return ret
}

func proceedPackages(ids []string, site *w_api.WingSite, remote string, ret *[]metadata.Package) {
	for _, sitePackage := range site.Packages {
		if ids != nil && !slices.Contains(ids, sitePackage.Id) {
			continue
		}
		var pkg metadata.Package
		idx := slices.IndexFunc(*ret, func(p metadata.Package) bool {
			return p.Id == sitePackage.Id && p.Version == sitePackage.Version
		})
		if idx != -1 {
			pkg = (*ret)[idx]
		} else {
			pkg.Id = sitePackage.Id
			pkg.Label = sitePackage.Name
			pkg.Description = sitePackage.Description
			pkg.Version = sitePackage.Version
			pkg.InstallerType = "archive"
			if sitePackage.SaveContent {
				pkg.SaveContent = true
			}
			pkg.Archives = make([]metadata.Archive, 0)
			if sitePackage.PackageType != "" {
				pkg.PackageType = sitePackage.PackageType
			} else {
				pkg.PackageType = site.PackageType
			}
			pkg.Tags = append(pkg.Tags, sitePackage.Tags...)
			pkg.CompatibleVersion = sitePackage.CompatibleVersion
			if sitePackage.ReleaseNotesUrl != "" {
				pkg.SltPropertyMap = make(map[string]string)
				pkg.SltPropertyMap["releaseNotesUrl"] = sitePackage.ReleaseNotesUrl
			}
			if isSubPackage(site, sitePackage) {
				pkg.SubPackage = true
			}
			if pkg.Id == metadata.PackageTypeAdapterFirmware && sitePackage.Build != "" {
				if _, err := strconv.Atoi(sitePackage.Build); err == nil {
					pkg.Version = fmt.Sprintf("%s-%s", pkg.Version, sitePackage.Build)
				}
			}
		}

		//Preserve the first available configuration while combining package platform rows.
		if pkg.ShortcutConfigs == nil && sitePackage.ShortcutConfigs != nil {
			// Use the first non-nil configuration to keep merging deterministic.
			pkg.ShortcutConfigs = shortcutConfigsFromWing(sitePackage.ShortcutConfigs)
		}
		var arch metadata.Archive
		if sitePackage.Os == "" && sitePackage.Arch == "" {
			arch.OS = "*"
			arch.Arch = "*"
		} else {
			arch.OS = sitePackage.Os
			arch.Arch = sitePackage.Arch
		}
		arch.Content = sitePackage.Content
		arch.Build = sitePackage.Build
		arch.Dir = sitePackage.Dir
		arch.ReadmeUrl = sitePackage.ReadmeUrl
		if sitePackage.ForceClean {
			arch.ForceClean = true
		}
		arch.Signature = sitePackage.Hash

		_, err := url.ParseRequestURI(sitePackage.Url)
		if err == nil {
			arch.URL = sitePackage.Url
		} else {
			i := strings.LastIndex(remote, "/")
			arch.URL = remote[0:i+1] + sitePackage.Url
		}
		if len(pkg.Archives) > 0 {
			idx := slices.IndexFunc(pkg.Archives, func(p metadata.Archive) bool {
				return p.OS == arch.OS && p.Arch == arch.Arch && p.URL == arch.URL
			})
			if idx == -1 {
				pkg.Archives = append(pkg.Archives, arch)
			}
		} else {
			pkg.Archives = append(pkg.Archives, arch)
		}
		pkg.RestrictedType = restrictedTypeForPackage(site, sitePackage)
		if idx == -1 {
			*ret = append(*ret, pkg)
		} else {
			(*ret)[idx] = pkg
		}
	}
}

func proceedCompositePkgs(deps []metadata.Package, ret *[]metadata.Package) {
	for _, dep := range deps {
		var idx int
		if dep.Version != "" {
			idx = slices.IndexFunc(*ret, func(p metadata.Package) bool {
				return p.Id == dep.Id && p.Version == dep.Version
			})
		} else {
			pkg, err := metadata.SearchManifestPackage(*ret, dep.Id, "", false)
			if err != nil {
				idx = -1
			} else {
				idx = slices.IndexFunc(*ret, func(p metadata.Package) bool {
					return p.Id == pkg.Id && p.Version == pkg.Version
				})
			}
		}
		if idx != -1 {
			(*ret)[idx].Dependencies = dep.Dependencies
		} else {
			*ret = append(*ret, dep)
		}
	}
}
