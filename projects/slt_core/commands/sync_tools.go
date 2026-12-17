/*******************************************************************************
 * @file
 * @brief Synchronization of registered tools with installed packages.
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

//Package commands implementation
package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

var (
	isTestEnvironmentFunc = isTestEnvironment
)

// SyncTools function:
// SLT needs to copy  the content of local.json file out of the internal SLT location
// into the common location at ~/.silabs/tools.json/
func (i *Core) SyncTools(addedPkgs []metadata.LocalPackage, removedPkgs []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
	// Start getting executable path in background
	type exeResult struct {
		path string
		err  error
	}
	exeChan := make(chan exeResult, 1)
	go func() {
		path, err := os.Executable()
		exeChan <- exeResult{path, err}
	}()

	toolsPackages := metadata.ToolsPackagesMap{}

	sharedDir := filepath.Dir(i.util.GlobalSltDir())
	toolsFilename := filepath.Join(sharedDir, "tools.json")
	toolsFilenameCopy := filepath.Join(sharedDir, "toolsCopy.json")
	// This is an SLT-internal coordination file only. Other products can write
	// tools.json and need not honor it.
	locksFilename := filepath.Join(sharedDir, "tools.json.lock")
	lockFn, err := createLock(locksFilename)
	if err != nil {
		logger.LogError("SyncTools: lock file %s creation error: %s", locksFilename, err)
	}
	defer cleanupLock(lockFn, locksFilename)

	if !i.system.OSIsNotExist(toolsFilename) {
		data, err := i.system.OSReadFile(toolsFilename)
		if err != nil {
			return nil, err
		}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &toolsPackages); err != nil {
				logger.LogError("tools.json parsing error; file will be removed; %s", err.Error())
				if err := i.system.OSRemove(toolsFilename); err != nil {
					return nil, fmt.Errorf("the content of tools.json is corrupted; file cannot be removed, the error: %s", err)
				}
			}
		}
	}

	//convert paths from slashes for Windows
	if runtime.GOOS == "windows" {
		for i := range toolsPackages {
			pkgs := toolsPackages[i]
			for j := range pkgs {
				pkgs[j].Path = filepath.FromSlash(pkgs[j].Path)
			}
		}
	}

	var updateRequired = false
	//adding new pkgs to tools
	for _, addPkg := range addedPkgs {
		toolsPkg, exists := toolsPackages[addPkg.Id]
		if exists {
			if addPkg.Overwrite && i.isOverwriteRequired(toolsPkg, addPkg) {
				updateRequired = true
				toolsPackages[addPkg.Id] = []metadata.ToolsPackage{
					{
						Version: addPkg.Version,
						Path:    addPkg.Path,
						Type:    addPkg.PackageType,
					},
				}
			} else {
				idxFold := slices.IndexFunc(toolsPkg, func(p metadata.ToolsPackage) bool {
					return p.Version == addPkg.Version && i.pathEqualFold(p.Path, addPkg.Path)

				})
				//the new pkg shall be added
				if idxFold == -1 {
					updateRequired = true
					updatedToolPkgs := append(toolsPkg, metadata.ToolsPackage{
						Version: addPkg.Version,
						Path:    addPkg.Path,
						Type:    addPkg.PackageType,
					})
					toolsPackages[addPkg.Id] = updatedToolPkgs
				} else {
					//that might be already installed pkg but different format (UNC vs Standard)
					idx := slices.IndexFunc(toolsPkg, func(p metadata.ToolsPackage) bool {
						return p.Version == addPkg.Version && strings.EqualFold(p.Path, addPkg.Path)
					})
					if idx == -1 {
						toolsPkg[idxFold].Path = addPkg.Path
						updateRequired = true
					}
				}
			}
		} else {
			updateRequired = true
			toolsPackages[addPkg.Id] = []metadata.ToolsPackage{
				{
					Version: addPkg.Version,
					Path:    addPkg.Path,
					Type:    addPkg.PackageType,
				},
			}
		}
	}

	//removing deleted pkgs from tools
	for _, removePkg := range removedPkgs {
		toolsPkg, exists := toolsPackages[removePkg.Id]
		if exists {
			idx := slices.IndexFunc(toolsPkg, func(p metadata.ToolsPackage) bool {
				return p.Version == removePkg.Version && strings.EqualFold(p.Path, removePkg.Path)
			})
			if idx != -1 {
				updateRequired = true
				updatedToolPks := append(toolsPkg[:idx], toolsPkg[idx+1:]...)
				if len(updatedToolPks) == 0 {
					delete(toolsPackages, removePkg.Id)
				} else {
					toolsPackages[removePkg.Id] = updatedToolPks
				}
			}
		}
	}

	//setting slt executable path - only in case if this not a debug or unit test environment
	exeRes := <-exeChan
	if exeRes.err != nil {
		return nil, fmt.Errorf("sync tools: failed to get executable path: %s", exeRes.err)
	}
	exe := exeRes.path
	if !isTestEnvironmentFunc(exe) {
		slcCliPkgCurrent := metadata.ToolsPackage{
			Version: i.sltVersion,
			Path:    exe,
			Type:    metadata.PackageTypeSystem,
		}
		sltCliPkgPrev, ok := toolsPackages[metadata.SltСliId]
		if ok {
			if len(sltCliPkgPrev) > 1 {
				updateRequired = true
				delete(toolsPackages, metadata.SltСliId)
				toolsPackages[metadata.SltСliId] = []metadata.ToolsPackage{
					slcCliPkgCurrent,
				}
			} else if !slcCliPkgCurrent.Equal(sltCliPkgPrev[0]) {
				updateRequired = true
				sltCliPkgPrev[0] = slcCliPkgCurrent
				toolsPackages[metadata.SltСliId] = sltCliPkgPrev
			}
		} else {
			updateRequired = true
			toolsPackages[metadata.SltСliId] = []metadata.ToolsPackage{
				slcCliPkgCurrent,
			}
		}
	}

	//cleanup tools:
	// remove pkgs which are not actually exist
	for id, pkgs := range toolsPackages {
		for idx := len(pkgs) - 1; idx >= 0; idx-- {
			if i.system.OSIsNotExist(pkgs[idx].Path) {
				updateRequired = true
				pkgs = append(pkgs[:idx], pkgs[idx+1:]...)
				if len(pkgs) == 0 {
					delete(toolsPackages, id)
					break
				}
			}
		}
		// it shall not be two versions of the same pkg and same location
		if len(pkgs) > 1 {
			stringSemVerMap := map[string]*semver.Version{}
			for idx := len(pkgs) - 1; idx >= 0; idx-- {
				if toBeDeleted(idx, pkgs, stringSemVerMap) {
					updateRequired = true
					pkgs = append(pkgs[:idx], pkgs[idx+1:]...)
				}
			}
		}
		if len(pkgs) > 0 {
			toolsPackages[id] = pkgs
		}
	}

	if updateRequired {
		f, err := i.system.OSCreate(toolsFilenameCopy)
		if err != nil {
			return nil, fmt.Errorf("%s creation error: %s", toolsFilenameCopy, err)
		}
		defer func() {
			f.Close()
			os.Remove(toolsFilenameCopy)
		}()
		data, err := json.MarshalIndent(toolsPackages, "", " ")
		if err != nil {
			return nil, fmt.Errorf("%s update error MarshalIndent: %s", toolsFilename, err)
		}
		if _, err = f.Write(data); err != nil {
			return nil, fmt.Errorf("%s FileWrite error: %s", toolsFilenameCopy, err)
		}
		f.Close()
		return toolsPackages, os.Rename(toolsFilenameCopy, toolsFilename)
	}
	return toolsPackages, nil
}

func toBeDeleted(i int, pkgs []metadata.ToolsPackage, stringSemVerMap map[string]*semver.Version) bool {
	semVer, err := getSemVer(pkgs[i].Version, stringSemVerMap)
	if err != nil {
		return true
	}
	for j := range pkgs {
		if j == i || !strings.EqualFold(pkgs[j].Path, pkgs[i].Path) {
			continue
		}
		newSemVer, err := getSemVer(pkgs[j].Version, stringSemVerMap)
		check := semVer.Compare(newSemVer)
		if err == nil && check <= 0 {
			return true
		}
	}
	return false
}

func getSemVer(v string, stringSemVerMap map[string]*semver.Version) (*semver.Version, error) {
	if semVer, exists := stringSemVerMap[v]; exists {
		return semVer, nil
	}
	semVer, err := metadata.PkgSemVer(v, "")
	if err != nil {
		return nil, err
	}
	stringSemVerMap[v] = semVer
	return semVer, nil
}

func (i *Core) isOverwriteRequired(toolsPkg []metadata.ToolsPackage, addPkg metadata.LocalPackage) bool {
	if len(toolsPkg) > 0 {
		return toolsPkg[0].Version != addPkg.Version ||
			!i.pathEqualFold(toolsPkg[0].Path, addPkg.Path) ||
			toolsPkg[0].Type != addPkg.PackageType
	}
	return true
}

func (i *Core) pathEqualFold(p1 string, p2 string) bool {
	p1Fold := i.util.ConvertToFromUnc(false, p1)
	p2Fold := i.util.ConvertToFromUnc(false, p2)
	return strings.EqualFold(p1Fold, p2Fold)

}
