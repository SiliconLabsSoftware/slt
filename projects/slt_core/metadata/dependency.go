/*******************************************************************************
 * @file
 * @brief Dependency references, equality, lookup, and presentation.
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
	"slices"
	"slt/slt_libs/logger"
	"strings"

	"github.com/fatih/color"
)

// Dependency struct
type Dependency struct {
	Id            string        `toml:"id" json:"id"`
	Version       string        `toml:"version,omitempty" json:"version,omitempty"`
	CrossBoundary []Dependency  `toml:"crossBoundary,omitempty" json:"crossBoundary,omitempty"`
	InstallerType string        `toml:"type,omitempty" json:"type,omitempty"`
	Reference     string        `toml:"ref" json:"ref,omitempty"`
	Path          string        `toml:"path,omitempty" json:"path,omitempty"`
	Force         bool          `toml:"force,omitempty" json:"force,omitempty"`
	LocalPackage  *LocalPackage `json:"-" toml:"-"`
	PackageType   string        `toml:"package_type,omitempty" json:"package_type,omitempty"`
}

// Equal func
// Note: the manual eaqul is required since it skips some fields like PackageType and Reference
func (d Dependency) Equal(other Dependency) bool {
	if d.Id != other.Id || d.Version != other.Version || d.InstallerType != other.InstallerType ||
		len(d.CrossBoundary) != len(other.CrossBoundary) || d.Path != other.Path || d.Force != other.Force {
		return false
	}
	for _, child := range d.CrossBoundary {
		idx := slices.IndexFunc(other.CrossBoundary, func(p Dependency) bool { return p.Id == child.Id })
		if idx == -1 {
			return false
		}
		res := child.Equal(other.CrossBoundary[idx])
		if !res {
			return false
		}
	}
	return true
}

// MakeRef func
func (d Dependency) MakeRef() string {
	ref := d.Reference
	if ref == "" {
		if d.Version == "" {
			ref = d.Id
		} else {
			ref = fmt.Sprintf("%s/%s", d.Id, d.Version)
		}
	}

	if !d.Force {
		return ref
	}

	// Insert |force after the name[/version][@user/channel] part and before #recipeRevision.
	// If there is no #, append |force at the end of the ref.
	idx := strings.Index(ref, "#")
	var newRef string
	if idx == -1 {
		newRef = ref + "|force"
	} else {
		newRef = ref[:idx] + "|force" + ref[idx:]
	}

	return newRef
}

// ColorPrint pirnts deps graph
func (d Dependency) ColorPrint() {
	color.Green("%s", d.Id)
	if d.InstallerType != "" {
		color.White("  Installer: %s", d.InstallerType)
	}
	if d.Version != "" {
		color.White("  Version: %s", d.Version)
	}
	if d.Reference != "" {
		color.White("  Reference: %s", d.Reference)
	}
	if d.Path != "" {
		color.White("  Path: %s", d.Path)
	}
	if d.Force {
		color.White("  Force: true")
	}
	if len(d.CrossBoundary) > 0 {
		color.Yellow("  Cross-boundary:\n")
		for _, cb := range d.CrossBoundary {
			cb.ColorPrint()
		}
	}
}

// EnginesDepsMap is a map of engine names to a list of dependencies
type EnginesDepsMap map[string][]Dependency

// Contains checks if the engine contains the dependency
func (e EnginesDepsMap) Contains(engine string, dep Dependency) bool {
	deps, ok := e[engine]
	if !ok {
		return false
	}
	return slices.ContainsFunc(deps, func(p Dependency) bool { return p.Equal(dep) })
}

// FindDependency finds the dependency in the engines deps map.
// The returned pointer aliases the slice stored in the map, so modifications
// through it mutate the underlying EnginesDepsMap entry. Callers must not
// append to e[engine] while holding the pointer, as that may reallocate the
// backing array and detach the pointer from the map.
func (e EnginesDepsMap) FindDependency(id string, version string, engine string) *Dependency {
	deps, ok := e[engine]
	if !ok {
		return nil
	}

	idxs := make([]int, 0)
	for i := range deps {
		if deps[i].Id == id {
			idxs = append(idxs, i)
		}
	}
	if len(idxs) == 0 {
		logger.LogError("FindDependency: No dependency found for id: %s; engine: %s; deps: %+v", id, engine, deps)
		return nil
	}
	if len(idxs) == 1 {
		return &deps[idxs[0]]
	}

	//if version contains ranges - temporary search for the latest:
	//TODO: remove this after https://jira.silabs.com/browse/MCUDT-39051
	if strings.Contains(version, ">") ||
		strings.Contains(version, "<") ||
		strings.Contains(version, ">=") ||
		strings.Contains(version, "<=") {
		version = "~"
	}

	matches := make([]Dependency, len(idxs))
	for i, idx := range idxs {
		if strings.HasPrefix(version, deps[idx].Version) {
			return &deps[idx]
		}
		matches[i] = deps[idx]
	}

	picked, err := SearchDependenciesPackage(matches, id, version)
	if err != nil {
		logger.LogError("FindDependency: No dependency found for id: %s, version: %s, engine: %s; engine deps: %+v", id, version, engine, deps)
		return nil
	}
	for _, idx := range idxs {
		if deps[idx].Equal(picked) {
			return &deps[idx]
		}
	}
	logger.LogError("FindDependency: picked dependency not found back in engine deps: id: %s, version: %s, engine: %s", id, version, engine)
	return nil
}
