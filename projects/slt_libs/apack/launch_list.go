/*******************************************************************************
 * @file
 * @brief Discovery and deduplication of launch items from installed apacks.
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

//Package apack implementation
package apack

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// ListLaunchItems returns launch UI entries declared in apack metadata for locally installed packages.
func (context *Apack) ListLaunchItems() ([]metadata.LaunchListItem, error) {
	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return nil, err
	}
	var out []metadata.LaunchListItem
	for i := range localPkgs {
		lp := localPkgs[i]
		if lp.Path != "" {
			context.scanPathCollectLaunchItems(lp.Path, lp, &out)
		}
		for j := range lp.Subpackages {
			sub := lp.Subpackages[j]
			if sub.Path == "" {
				continue
			}
			subLP := metadata.LocalPackage{
				Package: metadata.Package{Id: sub.Id, Version: sub.Version},
				Path:    sub.Path,
			}
			context.scanPathCollectLaunchItems(sub.Path, subLP, &out)
		}
	}
	slices.SortFunc(out, func(a, b metadata.LaunchListItem) int {
		if c := strings.Compare(a.PackageId, b.PackageId); c != 0 {
			return c
		}
		if c := strings.Compare(a.PackageVersion, b.PackageVersion); c != 0 {
			return c
		}
		if c := strings.Compare(a.LaunchId, b.LaunchId); c != 0 {
			return c
		}
		return strings.Compare(a.UiKey, b.UiKey)
	})
	out = dedupeLaunchListItems(out)
	return out, nil
}

// dedupeLaunchListItems must be called on a slice already sorted like ListLaunchItems
// (package id, version, launch id, ui key). It drops later rows that describe the same
// launch surface: same cleaned install path, launch id, and UI key. That removes
// duplicates when ReadLocals lists multiple package ids (e.g. sdm-cli and sdm-mcp)
// for one on-disk install, or when a subpackage repeats the parent path.
func dedupeLaunchListItems(items []metadata.LaunchListItem) []metadata.LaunchListItem {
	if len(items) <= 1 {
		return items
	}
	seen := make(map[string]struct{}, len(items))
	dst := items[:0]
	for _, it := range items {
		key := strings.Join([]string{
			filepath.Clean(it.PackagePath),
			it.LaunchId,
			it.UiKey,
		}, "\x00")
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		dst = append(dst, it)
	}
	return dst
}

func (context *Apack) scanPathCollectLaunchItems(path string, pkg metadata.LocalPackage, out *[]metadata.LaunchListItem) {
	apackLinkFileName := filepath.Join(path, "apack-link.json")
	apackFilename := filepath.Join(path, "apack.json")
	apackLink := context.scanApackLink(apackLinkFileName)

	if apackLink != nil {
		for _, linkFile := range apackLink.LinkFiles {
			apackFile := filepath.Join(path, linkFile)
			if context.system.OSIsNotExist(apackFile) {
				continue
			}
			apackData, err := context.loadApack(apackFile, pkg.Id, pkg.Version)
			if err != nil {
				logger.LogError("ListLaunchItems loadApack for %s error %s", apackFile, err)
				continue
			}
			appendLaunchItemsFromApack(apackData, pkg, out)
		}
		if len(apackLink.LinkData) > 0 && apackLink.LinkData[0].Type == "search" {
			subDirs, err := os.ReadDir(path)
			if err != nil {
				logger.LogError("ListLaunchItems ReadDir for %s error %s", path, err)
			} else {
				for _, subDir := range subDirs {
					if subDir.IsDir() {
						context.scanPathCollectLaunchItems(filepath.Join(path, subDir.Name()), pkg, out)
					}
				}
			}
		}
	}

	if !context.system.OSIsNotExist(apackFilename) {
		apackData, err := context.loadApack(apackFilename, pkg.Id, pkg.Version)
		if err != nil {
			logger.LogError("ListLaunchItems loadApack for %s error %s", apackFilename, err)
		} else {
			appendLaunchItemsFromApack(apackData, pkg, out)
		}
	}

	if runtime.GOOS == "darwin" {
		macPath := filepath.Join(path, "Contents", "Resources")
		if info, err := os.Stat(macPath); err == nil && info.IsDir() {
			context.scanPathCollectLaunchItems(macPath, pkg, out)
		}
	}
}

func appendLaunchItemsFromApack(apack *metadata.ApackStruct, pkg metadata.LocalPackage, out *[]metadata.LaunchListItem) {
	if apack == nil || apack.UI == nil {
		return
	}
	for uiKey, v := range apack.UI {
		if !strings.HasPrefix(uiKey, "launchItem") {
			continue
		}
		stringMap, ok := v.(map[string]interface{})
		if !ok {
			logger.Log("ListLaunchItems appendLaunchItemsFromApack: ui %s in apack %s (%s) expected object map, got %T",
				uiKey, apack.Id, apack.ApackFileName, v)
			continue
		}
		id, ok := stringMap["id"].(string)
		if !ok || id == "" {
			logger.Log("ListLaunchItems appendLaunchItemsFromApack: ui %s in apack %s (%s) skipped: missing or non-string id",
				uiKey, apack.Id, apack.ApackFileName)
			continue
		}
		fnName, ok := stringMap["launchUiFunction"].(string)
		if !ok || fnName == "" {
			logger.Log("ListLaunchItems appendLaunchItemsFromApack: ui %s in apack %s (%s) skipped: missing or empty launchUiFunction",
				uiKey, apack.Id, apack.ApackFileName)
			continue
		}
		if _, ok := apack.Function[fnName]; !ok {
			logger.Log("ListLaunchItems appendLaunchItemsFromApack: ui %s in apack %s (%s) skipped: launchUiFunction %q not defined in apack function map",
				uiKey, apack.Id, apack.ApackFileName, fnName)
			continue
		}
		*out = append(*out, metadata.LaunchListItem{
			LaunchId:         id,
			PackageId:        pkg.Id,
			PackageVersion:   pkg.Version,
			PackagePath:      pkg.Path,
			ApackId:          apack.Id,
			ApackPath:        apack.ApackDirectory,
			Label:            launchUIMapString(stringMap, "label"),
			ToolTip:          launchUIMapString(stringMap, "toolTip"),
			Category:         launchUIMapString(stringMap, "category"),
			LaunchUiFunction: fnName,
			UiKey:            uiKey,
		})
	}
}

func launchUIMapString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}
