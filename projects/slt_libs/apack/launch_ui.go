/*******************************************************************************
 * @file
 * @brief Resolution and launch of installed apack UI functions.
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
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"

	"github.com/Masterminds/semver/v3"
)

type mapSearchApack map[string][]metadata.ApackStruct

func (context *Apack) readLocalsAsync() <-chan []metadata.LocalPackage {
	localPkgsChan := make(chan []metadata.LocalPackage, 1)
	go func() {
		localPkgs, err := context.util.ReadLocals()
		if err != nil {
			logger.LogError("error reading local info %v", err)
		}
		localPkgsChan <- localPkgs
	}()
	return localPkgsChan
}

// LaunchUI funcion - scans path for the 1st apack which have "launchItem" funciton in "ui" section in runs it via apack
func (context *Apack) LaunchUI(path string, launchId string, params *metadata.ApackParams) (string, error) {
	var apack *metadata.ApackStruct
	var fn string
	if path != "" {
		// Start reading local packages in background
		localPkgsChan := context.readLocalsAsync()
		apackSearchMap := mapSearchApack{}

		context.scanApacksForUiFunction(path, launchId, apackSearchMap)

		localPkgs := <-localPkgsChan
		apack, fn := context.findTheLatestApack(apackSearchMap, localPkgs)
		if apack != nil {
			return context.runUI(apack, fn, params)
		}
		return "", fmt.Errorf(`launchUiFunction function was not found in folder %s`, path)
	} else {
		apack, fn = context.searchApacksForUifunction(launchId)
		if apack != nil {
			return context.runUI(apack, fn, params)
		}
		return "", fmt.Errorf(`launchId %s not found`, launchId)
	}
}

func (context *Apack) scanApacksForUiFunction(path string, launchId string, apackSearchMap mapSearchApack) {
	apackLinkFileName := filepath.Join(path, "apack-link.json")
	apackFilename := filepath.Join(path, "apack.json")
	apackLink := context.scanApackLink(apackLinkFileName)
	//check apacklink first
	if apackLink != nil {
		//if apacklink contains apackname - scan each of them for the required fn
		if len(apackLink.LinkFiles) > 0 {
			for _, linkFile := range apackLink.LinkFiles {
				apackFile := filepath.Join(path, linkFile)
				if !context.system.OSIsNotExist(apackFile) {
					apack, err := context.loadApack(apackFile, "", "")
					if err == nil {
						fn := context.checkforFunction(apack, launchId)
						if fn != "" {
							apackSearchMap[fn] = append(apackSearchMap[fn], *apack)
							return
						}
					} else {
						logger.LogError("scanApacksForFunction loadApack for %s error %s", apackFile, err)
					}
				}
			}
		}
		//if required fn still not found - do the recursive search over subdirs - if "search" is present in apackLink
		if len(apackLink.LinkData) > 0 && apackLink.LinkData[0].Type == "search" {
			subDirs, err := os.ReadDir(path)
			if err == nil {
				for _, subDir := range subDirs {
					if subDir.IsDir() {
						newPath := filepath.Join(path, subDir.Name())
						context.scanApacksForUiFunction(newPath, launchId, apackSearchMap)
					}
				}
			} else {
				logger.LogError("scanApacksForFunction os.ReadDir for %s error %s", path, err)
			}
		}
	}
	//try to scan for required fn in the apack.json - if present
	if !context.system.OSIsNotExist(apackFilename) {
		apack, err := context.loadApack(apackFilename, "", "")
		if err == nil {
			fn := context.checkforFunction(apack, launchId)
			if fn != "" {
				apackSearchMap[fn] = append(apackSearchMap[fn], *apack)
				return
			}
		} else {
			logger.LogError("scanApacksForFunction loadApack for %s error %s", apackFilename, err)
		}
	}
	if runtime.GOOS == "darwin" {
		macPath := filepath.Join(path, "Contents", "Resources")
		if !context.system.OSIsNotExist(macPath) {
			context.scanApacksForUiFunction(macPath, launchId, apackSearchMap)
		}
	}
}

func (context *Apack) scanApackLink(path string) *metadata.ApackLink {
	if !context.system.OSIsNotExist(path) {
		buffer, err := context.system.OSReadFile(path)
		if err != nil {
			logger.LogError("scanApackLink OSReadFile error %s", err)
			return nil
		}
		var apackLink *metadata.ApackLink
		err = json.Unmarshal(buffer, &apackLink)
		if err != nil {
			logger.LogError("scanApackLink Unmarshal error %s", err)
			return nil
		}
		var linkStruct *metadata.LinkStruct
		for _, link := range apackLink.Link {
			fileName, ok := link.(string)
			if ok {
				if apackLink.LinkFiles == nil {
					apackLink.LinkFiles = []string{}
				}
				apackLink.LinkFiles = append(apackLink.LinkFiles, fileName)
			} else {
				stringMap, ok := link.(map[string]interface{})
				if ok {
					linkStruct = &metadata.LinkStruct{}
					linkType, ok := stringMap["type"]
					if ok {
						linkStruct.Type = linkType.(string)
					}
					linkDepth, ok := stringMap["depth"]
					if ok {
						linkStruct.Depth = linkDepth.(string)
					}
					filePattern, ok := stringMap["filePattern"]
					if ok {
						linkStruct.FilePattern = filePattern.(string)
					}
					if apackLink.LinkData == nil {
						apackLink.LinkData = []metadata.LinkStruct{}
					}
					apackLink.LinkData = append(apackLink.LinkData, *linkStruct)
					break
				}
			}
		}
		return apackLink
	}
	return nil
}

func (context *Apack) checkforFunction(apack *metadata.ApackStruct, launchId string) string {
	if apack.UI != nil {
		for k, v := range apack.UI {
			if strings.HasPrefix(k, "launchItem") {
				stringMap, ok := v.(map[string]interface{})
				if ok {
					id, ok := stringMap["id"]
					if ok && id.(string) == launchId {
						launchUiFunction, ok := stringMap["launchUiFunction"]
						if ok {
							fnName := launchUiFunction.(string)
							if _, ok = apack.Function[fnName]; ok {
								return fnName
							}
						}
					}
				}
			}
		}
	}
	return ""
}

func (context *Apack) searchApacksForUifunction(launchId string) (*metadata.ApackStruct, string) {
	// Start reading local packages in background
	localPkgsChan := context.readLocalsAsync()

	archiveSetting, err := context.util.GetConfigVal("archiveCacheFolder")
	if err != nil {
		logger.LogError("Archive engine error - cannot detect cache folder: %s", err.Error())
		return nil, ""
	}
	archiveFolder := filepath.Join(context.util.SltDir(), archiveSetting)
	apackSearchMap := mapSearchApack{}
	context.scanApacksForUiFunction(archiveFolder, launchId, apackSearchMap)

	// Wait for the background operation to complete
	localPkgs := <-localPkgsChan
	return context.findTheLatestApack(apackSearchMap, localPkgs)
}

func (context *Apack) findTheLatestApack(apackSearchMap mapSearchApack, localPkgs []metadata.LocalPackage) (*metadata.ApackStruct, string) {
	//iterate through apackSearchMap and find the latest version of metadata.ApackStruct
	//the version info shall be searched in localPkgs by metadata.ApackStruct.id
	//returned string is key from mapSearchApack
	if len(apackSearchMap) == 0 {
		return nil, "" // Empty slice case
	}

	var curApack *metadata.ApackStruct
	var curFn string
	curVer, _ := semver.NewVersion("0.0.0")
	for fnName, apacks := range apackSearchMap {
		if len(apackSearchMap) == 1 && len(apacks) == 1 {
			return &apacks[0], fnName
		}
		if len(apacks) > 0 {
			for i := range apacks {
				idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.Path == apacks[i].ApackDirectory })
				if idx != -1 {
					pkgVer, _ := semver.NewVersion(localPkgs[idx].Version)
					if pkgVer != nil && pkgVer.GreaterThan(curVer) {
						curVer = pkgVer
						curApack = &apacks[i]
						curFn = fnName
					}
				}
			}
		}
	}
	return curApack, curFn
}
