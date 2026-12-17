/*******************************************************************************
 * @file
 * @brief Scanning of installed packages and caching of the apack registry.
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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// CreateApackRegistry creates the apack registry file if it doesn't exist
// if apack_registry.json already exist - it will be removed
func (context *Apack) CreateApackRegistry(toolsPkgsMap metadata.ToolsPackagesMap) (*metadata.ApackRegistry, error) {
	sltDir := context.util.SltDir()
	apackRegistry := metadata.ApackRegistry{}

	for id, toolsPkgs := range toolsPkgsMap {
		if id == metadata.SltСliId || id == metadata.ConanEngineId {
			continue
		}
		for _, toolsPkg := range toolsPkgs {
			if toolsPkg.Type == metadata.PackageTypeApack || toolsPkg.Type == metadata.PackageTypeTools {
				apacks, ok := apackRegistry[id]
				if ok {
					idx := slices.IndexFunc(apacks, func(p metadata.ApackStruct) bool { return p.PackageVersion == toolsPkg.Version })
					if idx == -1 {
						apacksNew, err := context.scanForApacks(id, toolsPkg.Version, toolsPkg.Path)
						if err != nil {
							logger.LogError("error apack scanning for %s: %s", toolsPkg.Path, err)
						} else if len(apacksNew) > 0 {
							apacks = append(apacks, apacksNew...)
							apackRegistry[id] = apacks
						}
					}
				} else {
					apacks, err := context.scanForApacks(id, toolsPkg.Version, toolsPkg.Path)
					if err != nil {
						logger.LogError("error apack scanning for %s: %s", toolsPkg.Path, err)
					} else if len(apacks) > 0 {
						apackRegistry[id] = apacks
					}
				}
			}
		}
	}

	context.loadConanEngineApackAt(&apackRegistry, sltDir)

	data, err := json.MarshalIndent(apackRegistry, "", " ")
	if err != nil {
		return nil, fmt.Errorf("CreateApackRegistry - JSON marshaling error: %w", err)
	}

	registryFileName := filepath.Join(sltDir, "apack_registry.json")
	registryFileNameCopy := filepath.Join(sltDir, "apack_registry.json.copy")

	f, err := context.system.OSCreate(registryFileNameCopy)
	if err != nil {
		return nil, fmt.Errorf("CreateApackRegistry - File create error %s: %w", registryFileNameCopy, err)
	}
	defer func() {
		context.system.OSRemove(registryFileNameCopy)
	}()
	if _, err = context.system.FileWrite(f, data); err != nil {
		f.Close()
		return nil, fmt.Errorf("CreateApackRegistry - File write error %s: %w", registryFileNameCopy, err)
	}
	f.Close()

	lockFileName := strings.TrimSuffix(registryFileName, ".json") + ".lock"
	unlockFunc, err := context.util.FileMutexLock(lockFileName)
	defer context.util.FileMutexUnlock(unlockFunc, lockFileName)
	if err != nil {
		return nil, fmt.Errorf("error creating file mutex for %s: %v", lockFileName, err)
	}
	if err := context.system.OSRename(registryFileNameCopy, registryFileName); err != nil {
		return nil, fmt.Errorf("error renaming apack registry copy %s to %s: %w", registryFileNameCopy, registryFileName, err)
	}

	context.apackRegistry = &apackRegistry
	context.apackRegistryDir = sltDir
	return &apackRegistry, nil
}

// ScanPackageApacks scans the installed package directory for apack.json files.
// Unlike LoadApackRegistry it reads the files directly, so it also works during
// install, before apack_registry.json has been rebuilt.
func (context *Apack) ScanPackageApacks(pkg metadata.LocalPackage) ([]metadata.ApackStruct, error) {
	return context.scanForApacks(pkg.Id, pkg.Version, pkg.Path)
}

var osStatFunc = os.Stat
var loadapackFunc = (*Apack).loadApack

// ScanForApacks scans for the specified apack file at the given path.
func (context *Apack) scanForApacks(id, version, path string) ([]metadata.ApackStruct, error) {
	info, err := osStatFunc(path)
	if err != nil {
		return nil, fmt.Errorf("error getting file info while scanning for apack in %s: %w", path, err) // Path doesn't exist or other error
	}
	if info.IsDir() {
		return context.doScanApacksRecursively(id, version, path)
	}
	apack, err := loadapackFunc(context, path, id, version)
	if err != nil {
		return nil, fmt.Errorf("error apack loading at %s: %w", path, err)
	}
	return []metadata.ApackStruct{*apack}, nil
}

var osReadDirFunc = os.ReadDir

func (context *Apack) doScanApacksRecursively(id, version, path string) ([]metadata.ApackStruct, error) {
	var result []metadata.ApackStruct

	apackLinkFileName := filepath.Join(path, "apack-link.json")
	apackFilename := filepath.Join(path, "apack.json")
	apackLink := context.scanApackLink(apackLinkFileName)

	if apackLink != nil && len(apackLink.LinkFiles) > 0 {
		for _, linkFile := range apackLink.LinkFiles {
			apackFile := filepath.Join(path, linkFile)
			if !context.system.OSIsNotExist(apackFile) {
				apack, err := context.loadApack(apackFile, id, version)
				if err == nil {
					result = append(result, *apack)
				} else {
					logger.LogError("doScanApacksRecursively: loadApack for %s error %s", apackFile, err)
				}
			}
		}
		//do the recursive search over subdirs - if "search" is present in apackLink
		if len(apackLink.LinkData) > 0 && apackLink.LinkData[0].Type == "search" {
			subDirs, err := osReadDirFunc(path)
			if err == nil {
				for _, subDir := range subDirs {
					if subDir.IsDir() {
						newPath := filepath.Join(path, subDir.Name())
						subResults, err := context.doScanApacksRecursively(id, version, newPath)
						if err == nil {
							result = append(result, subResults...)
						}
					}
				}
			} else {
				logger.LogError("doScanApacksRecursively: os.ReadDir %s: %s", path, err)
			}
		}
	}
	//try to scan the apack.json - if present
	if !context.system.OSIsNotExist(apackFilename) {
		apack, err := loadapackFunc(context, apackFilename, id, version)
		if err == nil {
			result = append(result, *apack)
		} else {
			logger.LogError("doScanApacksRecursively: loadApack.json for %s error %s", apackFilename, err)
		}
	}
	if runtime.GOOS == "darwin" {
		macPath := filepath.Join(path, "Contents", "Resources")
		if !context.system.OSIsNotExist(macPath) {
			macResults, err := context.doScanApacksRecursively(id, version, macPath)
			if err == nil {
				result = append(result, macResults...)
			}
		}
	}

	return result, nil
}

// LoadApackRegistry func - loads apack registry from apack_registry.json
func (context *Apack) LoadApackRegistry() (*metadata.ApackRegistry, error) {
	sltDir := context.util.SltDir()
	if context.apackRegistry != nil && context.apackRegistryDir == sltDir {
		return context.apackRegistry, nil
	}
	context.apackRegistry = nil
	context.apackRegistryDir = ""

	registryFileName := filepath.Join(sltDir, "apack_registry.json")
	if context.system.OSIsNotExist(registryFileName) {
		return nil, fmt.Errorf("LoadApackRegistry - File does not exist: %s", registryFileName)
	}

	// Acquire file mutex to synchronize access to apack_registry.json
	lockFileName := strings.TrimSuffix(registryFileName, ".json") + ".lock"
	unlockFunc, err := context.util.FileMutexLock(lockFileName)
	defer context.util.FileMutexUnlock(unlockFunc, lockFileName)
	if err != nil {
		return nil, fmt.Errorf("error creating file mutex for %s: %v", lockFileName, err)
	}

	data, err := context.system.OSReadFile(registryFileName)
	if err != nil {
		return nil, fmt.Errorf("LoadApackRegistry - File read error %s: %w", registryFileName, err)
	}

	var apackRegistry metadata.ApackRegistry
	if err := json.Unmarshal(data, &apackRegistry); err != nil {
		return nil, fmt.Errorf("LoadApackRegistry - JSON unmarshaling error: %w", err)
	}

	// Verify that all apack files in the registry actually exist
	updateRequired := false
	for id, apacks := range apackRegistry {
		validApacks := make([]metadata.ApackStruct, 0, len(apacks))
		for _, apack := range apacks {
			if !context.system.OSIsNotExist(apack.ApackFileName) {
				validApacks = append(validApacks, apack)
			} else {
				updateRequired = true
				logger.Log("LoadApackRegistry - Removing non-existent apack file: %s", apack.ApackFileName)
			}
		}
		if len(validApacks) > 0 {
			apackRegistry[id] = validApacks
		} else {
			delete(apackRegistry, id)
		}
	}

	if context.loadConanEngineApackAt(&apackRegistry, sltDir) {
		updateRequired = true
	}

	// Save the updated registry if any deletions occurred
	if updateRequired {
		data, err := json.MarshalIndent(apackRegistry, "", " ")
		if err != nil {
			return nil, fmt.Errorf("LoadApackRegistry - JSON marshaling error after cleanup: %w", err)
		}
		registryFileNameCopy := filepath.Join(sltDir, "apack_registry.json.copy")
		f, err := context.system.OSCreate(registryFileNameCopy)
		if err != nil {
			return nil, fmt.Errorf("LoadApackRegistry - File create error %s: %w", registryFileNameCopy, err)
		}
		defer func() {
			context.system.OSRemove(registryFileNameCopy)
		}()
		if _, err = context.system.FileWrite(f, data); err != nil {
			f.Close()
			return nil, fmt.Errorf("LoadApackRegistry - File write error %s: %w", registryFileNameCopy, err)
		}
		f.Close()
		if err := context.system.OSRename(registryFileNameCopy, registryFileName); err != nil {
			return nil, fmt.Errorf("error renaming apack registry copy %s to %s: %w", registryFileNameCopy, registryFileName, err)
		}
	}

	context.apackRegistry = &apackRegistry
	context.apackRegistryDir = sltDir
	return &apackRegistry, nil
}

var loadApackFunc = (*Apack).loadApack

func (context *Apack) loadConanEngineApack(apackRegistry *metadata.ApackRegistry) bool {
	return context.loadConanEngineApackAt(apackRegistry, context.util.SltDir())
}

func (context *Apack) loadConanEngineApackAt(apackRegistry *metadata.ApackRegistry, sltDir string) bool {
	if _, exists := (*apackRegistry)[metadata.ConanEngineId]; !exists {
		conanApack := filepath.Join(sltDir, "engines", "conan", "conan_engine.json")
		if !context.system.OSIsNotExist(conanApack) {
			apack, err := loadApackFunc(context, conanApack, metadata.ConanEngineId, "")
			if err == nil {
				(*apackRegistry)[metadata.ConanEngineId] = []metadata.ApackStruct{*apack}
				return true
			} else {
				logger.LogError("loadConanEngineApack: loadApack for %s error %s", conanApack, err)
			}
		}
	}
	return false
}
