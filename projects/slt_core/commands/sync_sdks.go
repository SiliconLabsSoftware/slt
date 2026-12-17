/*******************************************************************************
 * @file
 * @brief Grouping installed SDKs and extensions into the SDK registry.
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

package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

const SimplicitySDKRootID = "simplicity-sdk"

func (context *Core) SyncSDKs(localPkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error) {
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return nil, fmt.Errorf("SyncSDKs: core lock error: %w", err)
	}
	defer unlockFn()

	return context.syncSDKsUnlocked(localPkgs, sdkRootID)
}

func (context *Core) syncSDKsUnlocked(localPkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error) {
	siSDKs, err := context.GetSDKs(localPkgs, sdkRootID)
	if err != nil {
		return nil, err
	}
	if err := context.saveSiSDKs(siSDKs); err != nil {
		return nil, err
	}

	return siSDKs, nil
}

func (context *Core) GetSDKs(localPkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error) {
	if localPkgs == nil {
		var err error
		localPkgs, err = context.util.ReadLocals()
		if err != nil {
			return nil, fmt.Errorf("GetSDKs: failed to read local packages: %w", err)
		}
	}

	siSDKs := CreateSiSDKsFromLocalPackages(localPkgs, sdkRootID)
	registeredSiSDKs, err := context.readRegisteredSiSDKs()
	if err != nil {
		return nil, err
	}

	siSDKs = ConsolidateSiSDKs(siSDKs, registeredSiSDKs)
	return siSDKs, nil
}

// getSDKsFile returns the path to sdks.json. It lives next to the global SLT
// directory, alongside tools.json, so external tooling can discover installed
// Simplicity SDKs without knowing SLT internals.
func (context *Core) getSDKsFile() string {
	return filepath.Join(filepath.Dir(context.util.GlobalSltDir()), "sdks.json")
}

func (context *Core) readRegisteredSiSDKs() ([]metadata.SiSDK, error) {
	sdksFile := context.getSDKsFile()
	if context.system.OSIsNotExist(sdksFile) {
		return []metadata.SiSDK{}, nil
	}

	fileContent, err := context.system.OSReadFile(sdksFile)
	if err != nil {
		return []metadata.SiSDK{}, fmt.Errorf("could not read sdks.json file with error: %w", err)
	}

	var siSDKs []metadata.SiSDK
	if len(fileContent) == 0 {
		return siSDKs, nil
	}
	if err := json.Unmarshal(fileContent, &siSDKs); err != nil {
		return []metadata.SiSDK{}, fmt.Errorf("unable to read and parse sdks.json %s with error: %w", sdksFile, err)
	}
	return siSDKs, nil
}

func (context *Core) saveSiSDKs(siSDKs []metadata.SiSDK) error {
	sdksFile := context.getSDKsFile()
	sdksCopyFile := filepath.Join(filepath.Dir(sdksFile), "sdks.json.copy")
	// This is an SLT-internal coordination file only. Other products can write
	// sdks.json and need not honor it.
	lockFilename := filepath.Join(filepath.Dir(sdksFile), "sdks.json.lock")

	unlockFn, err := createLock(lockFilename)
	if err != nil {
		return fmt.Errorf("SyncSDKs: lock file %s creation error: %w", lockFilename, err)
	}
	defer cleanupLock(unlockFn, lockFilename)

	fileContent, err := json.MarshalIndent(siSDKs, "", " ")
	if err != nil {
		return fmt.Errorf("could not marshal sisdks to JSON with error: %w", err)
	}

	f, err := context.system.OSCreate(sdksCopyFile)
	if err != nil {
		return fmt.Errorf("could not create sdks.json copy file with error: %w", err)
	}
	defer func() {
		f.Close()
		os.Remove(sdksCopyFile)
	}()

	if _, err = context.system.FileWrite(f, fileContent); err != nil {
		return fmt.Errorf("could not write sdks.json copy file with error: %w", err)
	}
	if err = f.Close(); err != nil {
		return fmt.Errorf("could not close sdks.json copy file with error: %w", err)
	}
	if err = context.system.OSRename(sdksCopyFile, sdksFile); err != nil {
		return fmt.Errorf("could not replace sdks.json file with error: %w", err)
	}

	logger.Log("wrote sisdks to sdks.json file: %s", sdksFile)
	return nil
}

func SDKPackageFromLocalPackage(pkg metadata.LocalPackage) metadata.SDKPackage {
	sdkPkg := SDKPackageFromPackage(pkg.Package)
	sdkPkg.Path = pkg.Path
	return sdkPkg
}

func SDKPackageFromPackage(pkg metadata.Package) metadata.SDKPackage {
	dependencies := make([]metadata.SDKPackage, 0, len(pkg.Dependencies))
	for _, dep := range pkg.Dependencies {
		dependencies = append(dependencies, metadata.SDKPackage{
			Id:      dep.Id,
			Version: dep.Version,
		})
	}

	return metadata.SDKPackage{
		Id:             pkg.Id,
		Version:        pkg.Version,
		Label:          pkg.Label,
		Description:    pkg.Description,
		Icon:           pkg.SltPropertyMap["icon"],
		PackageType:    pkg.PackageType,
		SltPropertyMap: pkg.SltPropertyMap,
		InstallerType:  pkg.InstallerType,
		Dependencies:   dependencies,
		SubPackage:     pkg.SubPackage,
		Hidden:         pkg.Hidden,
		RestrictedType: pkg.RestrictedType,
		ContactUrl:     pkg.ContactUrl,
	}
}

func CreateSiSDKsFromLocalPackages(pkgs []metadata.LocalPackage, sdkRootID string) []metadata.SiSDK {
	sdkPkgs := make([]metadata.SDKPackage, 0, len(pkgs))
	for _, pkg := range pkgs {
		sdkPkgs = append(sdkPkgs, SDKPackageFromLocalPackage(pkg))
	}
	return CreateSiSDKs(sdkPkgs, sdkRootID)
}

func CreateSiSDKs(pkgs []metadata.SDKPackage, sdkRootID string) []metadata.SiSDK {
	siSDKMap := make(map[string]*metadata.SiSDK)
	orphans := make(map[string][]metadata.SDKPackage)

	for _, pkg := range pkgs {
		keys := siSDKGroupKeys(pkg.SltPropertyMap)
		if pkg.Id == sdkRootID && pkg.PackageType == metadata.PackageTypeSdk && len(keys) > 0 {
			createSiSDK(pkg, siSDKGroupID(pkg, keys), siSDKMap, orphans)
			continue
		}
		addSDKExtensions(pkg, keys, siSDKMap, orphans)
	}

	siSDKs := make([]metadata.SiSDK, 0, len(siSDKMap))
	for _, siSDK := range siSDKMap {
		siSDKs = append(siSDKs, *siSDK)
	}
	return siSDKs
}

func CollectUserAddedSiSDKExtensions(siSDKs []metadata.SiSDK) map[string][]metadata.SDKPackage {
	siSDKMap := make(map[string][]metadata.SDKPackage)
	for _, siSDK := range siSDKs {
		userAdded := make([]metadata.SDKPackage, 0)
		for _, ext := range siSDK.Extensions {
			if ext.UserAdded {
				userAdded = append(userAdded, ext)
			}
		}
		if len(userAdded) > 0 {
			siSDKMap[siSDK.Id] = userAdded
		}
	}
	return siSDKMap
}

func ConsolidateSiSDKs(siSDKs []metadata.SiSDK, registeredSiSDKs []metadata.SiSDK) []metadata.SiSDK {
	userAddedExts := CollectUserAddedSiSDKExtensions(registeredSiSDKs)
	for i := range siSDKs {
		if extensions := userAddedExts[siSDKs[i].Id]; len(extensions) > 0 {
			siSDKs[i].Extensions = append(siSDKs[i].Extensions, extensions...)
		}
	}
	return siSDKs
}

func createSiSDK(pkg metadata.SDKPackage, groupID string, siSDKMap map[string]*metadata.SiSDK, orphans map[string][]metadata.SDKPackage) {
	if existing, ok := siSDKMap[groupID]; ok {
		existing.Extensions = append(existing.Extensions, pkg)
		return
	}
	siSDK := &metadata.SiSDK{
		Id:          groupID,
		Label:       "Simplicity SDK " + pkg.Version,
		Description: "Silicon Labs Simplicity SDK " + pkg.Version,
		Extensions:  []metadata.SDKPackage{pkg},
	}
	if orphan, exists := orphans[groupID]; exists {
		siSDK.Extensions = append(siSDK.Extensions, orphan...)
		delete(orphans, groupID)
	}
	siSDKMap[groupID] = siSDK
}

func addSDKExtensions(pkg metadata.SDKPackage, keys []string, siSDKMap map[string]*metadata.SiSDK, orphans map[string][]metadata.SDKPackage) {
	for _, key := range keys {
		if siSDK, exists := siSDKMap[key]; exists {
			siSDK.Extensions = append(siSDK.Extensions, pkg)
		} else {
			orphans[key] = append(orphans[key], pkg)
		}
	}
}

// siSDKGroupKeys returns the keys used to attach a package to SiSDK groups.
// Non-empty releaseStream wins and is the only key; otherwise sdkLtsTags, else sdkLtsTag.
func siSDKGroupKeys(properties map[string]string) []string {
	if properties == nil {
		return nil
	}
	if stream := strings.TrimSpace(properties[metadata.ReleaseStreamKey]); stream != "" {
		return []string{stream}
	}
	return sdkLtsTags(properties)
}

// siSDKGroupID is the sdks.json group id for a simplicity-sdk root: stream if
// releaseStream is set, otherwise the SDK version (LTS path).
func siSDKGroupID(pkg metadata.SDKPackage, keys []string) string {
	if stream := strings.TrimSpace(pkg.SltPropertyMap[metadata.ReleaseStreamKey]); stream != "" {
		if len(keys) > 0 {
			return keys[0]
		}
		return stream
	}
	return pkg.Version
}

func sdkLtsTags(properties map[string]string) []string {
	if properties == nil {
		return nil
	}
	if val := properties[metadata.SDKLtsTagsKey]; val != "" {
		return parseSDKArrayString(val)
	}
	if val := properties[metadata.SDKLtsTagKey]; val != "" {
		return []string{val}
	}
	return nil
}

func parseSDKArrayString(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" || s == "[]" {
		return []string{}
	}
	s = strings.Trim(s, "[]")
	if s == "" {
		return []string{}
	}
	re := regexp.MustCompile(`'([^']*)'`)
	matches := re.FindAllStringSubmatch(s, -1)
	result := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			result = append(result, match[1])
		}
	}
	return result
}
