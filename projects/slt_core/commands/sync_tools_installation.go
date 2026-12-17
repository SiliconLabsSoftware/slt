/*******************************************************************************
 * @file
 * @brief Replacement of SLT-owned tool registrations for an active installation.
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

//Package commands implementation
package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"

	"slt/slt_core/metadata"
	"slt/slt_libs/installations"
	"slt/slt_libs/logger"
)

// syncToolsInstallation rebuilds SLT's tools.json projection from the current
// active installation after its catalog change has committed. It is not on
// CoreAPI; InstallationSet/InstallationDelete will call it after commit.
// Callers deleting an installation pass its former root so rows beneath that
// now-uncatalogued root are still recognized as SLT-owned. It preserves
// foreign rows; the incremental SyncTools method remains the fast path for
// package changes.
func (i *Core) syncToolsInstallation(staleInstallationRoots ...string) (metadata.ToolsPackagesMap, error) {
	globalSltDir := i.util.GlobalSltDir()
	catalog, err := installations.NewInstallationsAPI(globalSltDir).LoadOrMigrate(globalSltDir)
	if err != nil {
		return nil, fmt.Errorf("SyncToolsInstallation: load installations catalog: %w", err)
	}

	activePkgs, err := i.util.ReadLocals()
	if err != nil {
		return nil, fmt.Errorf("SyncToolsInstallation: read active local packages: %w", err)
	}

	return i.writeToolsInstallationProjection(globalSltDir, catalog, activePkgs, staleInstallationRoots)
}

func (i *Core) writeToolsInstallationProjection(globalSltDir string, catalog installations.Catalog, activePkgs []metadata.LocalPackage, staleInstallationRoots []string) (metadata.ToolsPackagesMap, error) {
	sharedDir := filepath.Dir(globalSltDir)
	toolsFilename := filepath.Join(sharedDir, "tools.json")
	toolsFilenameCopy := filepath.Join(sharedDir, "toolsCopy.json")
	// This lock coordinates SLT writers only. Other products can update the
	// shared discovery file without honoring it.
	locksFilename := filepath.Join(sharedDir, "tools.json.lock")
	unlockFn, err := createLock(locksFilename)
	if err != nil {
		logger.LogError("SyncToolsInstallation: lock file %s creation error: %s", locksFilename, err)
	}
	defer cleanupLock(unlockFn, locksFilename)

	existing, err := i.loadToolsPackages(toolsFilename)
	if err != nil {
		return nil, err
	}

	projected := i.projectToolsPackages(existing, catalog, activePkgs, staleInstallationRoots)
	i.cleanupToolsPackages(projected)
	if reflect.DeepEqual(existing, projected) {
		return projected, nil
	}
	if err := i.writeToolsPackages(toolsFilename, toolsFilenameCopy, projected); err != nil {
		return nil, err
	}
	return projected, nil
}

func (i *Core) loadToolsPackages(toolsFilename string) (metadata.ToolsPackagesMap, error) {
	toolsPackages := metadata.ToolsPackagesMap{}
	if i.system.OSIsNotExist(toolsFilename) {
		return toolsPackages, nil
	}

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
			toolsPackages = metadata.ToolsPackagesMap{}
		}
	}

	if runtime.GOOS == "windows" {
		for id, pkgs := range toolsPackages {
			for index := range pkgs {
				pkgs[index].Path = filepath.FromSlash(pkgs[index].Path)
			}
			toolsPackages[id] = pkgs
		}
	}
	return toolsPackages, nil
}

func (i *Core) projectToolsPackages(existing metadata.ToolsPackagesMap, catalog installations.Catalog, activePkgs []metadata.LocalPackage, staleInstallationRoots []string) metadata.ToolsPackagesMap {
	installationRoots := make([]string, 0, len(catalog.Entries)+len(staleInstallationRoots))
	for _, entry := range catalog.Entries {
		installationRoots = append(installationRoots, entry.Path)
	}
	installationRoots = append(installationRoots, staleInstallationRoots...)

	projected := metadata.ToolsPackagesMap{}
	for id, pkgs := range existing {
		for _, pkg := range pkgs {
			if !i.isSLTOwnedTool(id, pkg, installationRoots, activePkgs) {
				appendToolPackage(projected, id, pkg)
			}
		}
	}
	for _, pkg := range activePkgs {
		appendToolPackage(projected, pkg.Id, metadata.ToolsPackage{
			Version: pkg.Version,
			Path:    pkg.Path,
			Type:    pkg.PackageType,
		})
	}
	i.addCurrentSltCliTool(projected)
	return projected
}

func (i *Core) isSLTOwnedTool(id string, tool metadata.ToolsPackage, installationRoots []string, activePkgs []metadata.LocalPackage) bool {
	if id == metadata.SltСliId && tool.Type == metadata.PackageTypeSystem {
		return true
	}
	for _, root := range installationRoots {
		if root != "" && toolPathWithinInstallation(tool.Path, root) {
			return true
		}
	}
	return slices.ContainsFunc(activePkgs, func(pkg metadata.LocalPackage) bool {
		return id == pkg.Id && tool.Version == pkg.Version && tool.Type == pkg.PackageType && sameToolPath(tool.Path, pkg.Path)
	})
}

func toolPathWithinInstallation(path string, installationPath string) bool {
	path = filepath.Clean(path)
	installationPath = filepath.Clean(installationPath)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
		installationPath = strings.ToLower(installationPath)
	}
	rel, err := filepath.Rel(installationPath, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func sameToolPath(left string, right string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(left), filepath.Clean(right))
	}
	return filepath.Clean(left) == filepath.Clean(right)
}

func appendToolPackage(toolsPackages metadata.ToolsPackagesMap, id string, tool metadata.ToolsPackage) {
	pkgs := toolsPackages[id]
	if slices.ContainsFunc(pkgs, func(existing metadata.ToolsPackage) bool {
		return existing.Version == tool.Version && existing.Type == tool.Type && sameToolPath(existing.Path, tool.Path)
	}) {
		return
	}
	toolsPackages[id] = append(pkgs, tool)
}

func (i *Core) addCurrentSltCliTool(toolsPackages metadata.ToolsPackagesMap) {
	exe, err := os.Executable()
	if err != nil {
		logger.LogError("SyncToolsInstallation: failed to get executable path: %s", err)
		return
	}
	if isTestEnvironmentFunc(exe) {
		return
	}
	appendToolPackage(toolsPackages, metadata.SltСliId, metadata.ToolsPackage{
		Version: i.sltVersion,
		Path:    exe,
		Type:    metadata.PackageTypeSystem,
	})
}

func (i *Core) cleanupToolsPackages(toolsPackages metadata.ToolsPackagesMap) {
	for id, pkgs := range toolsPackages {
		for index := len(pkgs) - 1; index >= 0; index-- {
			if i.system.OSIsNotExist(pkgs[index].Path) {
				pkgs = append(pkgs[:index], pkgs[index+1:]...)
			}
		}
		if len(pkgs) == 0 {
			delete(toolsPackages, id)
			continue
		}

		toolsPackages[id] = pkgs
	}
}

func (i *Core) writeToolsPackages(toolsFilename string, toolsFilenameCopy string, toolsPackages metadata.ToolsPackagesMap) error {
	f, err := i.system.OSCreate(toolsFilenameCopy)
	if err != nil {
		return fmt.Errorf("%s creation error: %s", toolsFilenameCopy, err)
	}
	defer func() {
		f.Close()
		os.Remove(toolsFilenameCopy)
	}()

	data, err := json.MarshalIndent(toolsPackages, "", " ")
	if err != nil {
		return fmt.Errorf("%s update error MarshalIndent: %s", toolsFilename, err)
	}
	if _, err = f.Write(data); err != nil {
		return fmt.Errorf("%s FileWrite error: %s", toolsFilenameCopy, err)
	}
	if err = f.Close(); err != nil {
		return fmt.Errorf("%s close error: %s", toolsFilenameCopy, err)
	}
	return os.Rename(toolsFilenameCopy, toolsFilename)
}
