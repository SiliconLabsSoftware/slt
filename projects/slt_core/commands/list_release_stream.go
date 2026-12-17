/*******************************************************************************
 * @file
 * @brief Release-stream package and version listings from manifest and Conan sources.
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
	"slices"
	"sort"
	"strings"

	"github.com/fatih/color"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/util"
)

// releaseStreamListItem is one printable id/version entry for a release-stream listing.
type releaseStreamListItem struct {
	id            string
	version       string
	packageType   string
	installerType string
}

func (i releaseStreamListItem) idVersion() string {
	if i.version == "" {
		return i.id
	}
	return i.id + "/" + i.version
}

// releaseStreamIdRequest is what the user asked for about a single package id
// across all positional refs / --file entries.
type releaseStreamIdRequest struct {
	anyVersion bool     // bare id given → latest version (or every version with --versions)
	versions   []string // explicit versions given, in the order they appeared
}

func errUnknownReleaseStream(stream string) error {
	return fmt.Errorf("there is no release stream named %q", stream)
}

// printReleaseStream lists packages for --release-stream=<stream>.
// Default path uses synced manifest data; --deps consults the Conan engine and
// expands via the install dependency graph with relstream set.
func (context *Core) printReleaseStream(
	stream string,
	ids []string,
	fileName string,
	deps bool,
	listVersions bool,
	packageIdsOnly bool,
	isJSON bool,
	engineOptions *enginesapi.EngineOptions,
) (string, error) {
	stream = strings.TrimSpace(stream)
	if stream == "" {
		return "", errUnknownReleaseStream(stream)
	}

	var (
		pkgs []metadata.Package
		err  error
	)
	if deps {
		pkgs, err = context.packagesForReleaseStreamFromConan(stream)
	} else {
		pkgs, err = context.packagesForReleaseStreamFromManifest(stream)
	}
	if err != nil {
		return "", err
	}

	selected, err := context.selectReleaseStreamPackages(pkgs, ids, fileName, listVersions)
	if err != nil {
		return "", err
	}

	if deps {
		selected, err = context.expandReleaseStreamWithDeps(selected, stream, engineOptions)
		if err != nil {
			return "", err
		}
	}

	return printReleaseStreamPackages(stream, selected, packageIdsOnly, isJSON)
}

func (context *Core) packagesForReleaseStreamFromManifest(stream string) ([]metadata.Package, error) {
	data, err := context.collectManifestReleaseStreamData()
	if err != nil {
		return nil, err
	}
	if !slices.Contains(data.streams, stream) {
		return nil, errUnknownReleaseStream(stream)
	}
	pkgs := data.streamPackages[stream]
	if len(pkgs) == 0 {
		return nil, errUnknownReleaseStream(stream)
	}
	return pkgs, nil
}

func (context *Core) packagesForReleaseStreamFromConan(stream string) ([]metadata.Package, error) {
	manifest, err := context.readManifest(nil, "")
	if err != nil {
		return nil, err
	}
	enginesInfo, err := context.engineManager.GetEngines(metadata.ConanEngine, manifest)
	if err != nil {
		return nil, err
	}
	if len(enginesInfo) == 0 || enginesInfo[0].API == nil {
		return nil, fmt.Errorf("conan engine is not available")
	}

	pattern := fmt.Sprintf("*/*@*/%s", stream)
	remoteFiles := context.remoteFilesForEngine(metadata.ConanEngine)
	var pkgs []metadata.Package
	if len(remoteFiles) > 0 {
		pkgs, err = enginesInfo[0].API.List([]string{pattern}, remoteFiles)
	} else {
		pkgs, err = enginesInfo[0].API.List([]string{pattern})
	}
	if err != nil {
		return nil, err
	}

	filtered := make([]metadata.Package, 0, len(pkgs))
	for _, pkg := range pkgs {
		if !pkg.IsInstallable() || pkg.PackageType == metadata.PackageTypeSystem || pkg.SubPackage {
			continue
		}
		filtered = append(filtered, pkg)
	}
	if len(filtered) == 0 {
		return nil, errUnknownReleaseStream(stream)
	}
	return filtered, nil
}

func (context *Core) selectReleaseStreamPackages(
	pkgs []metadata.Package,
	ids []string,
	fileName string,
	listVersions bool,
) ([]releaseStreamListItem, error) {
	// idFilter collects every positional ref per id so that the same id may be
	// requested with several versions (e.g. `aiml/3.0.0 aiml/2.0.0`).
	idFilter := map[string]*releaseStreamIdRequest{}
	if len(ids) > 0 {
		for _, ref := range ids {
			r, err := metadata.MakeReсipeFromRef(ref)
			if err != nil {
				return nil, err
			}
			req := idFilter[r.Id]
			if req == nil {
				req = &releaseStreamIdRequest{}
				idFilter[r.Id] = req
			}
			if r.Version == "" {
				req.anyVersion = true
			} else if !slices.Contains(req.versions, r.Version) {
				req.versions = append(req.versions, r.Version)
			}
		}
	} else if fileName != "" {
		inUse, err := context.inUsePackageIdsFromFile(fileName)
		if err != nil {
			return nil, err
		}
		for id := range inUse {
			idFilter[id] = &releaseStreamIdRequest{anyVersion: true}
		}
	}

	byID := map[string][]metadata.Package{}
	for _, pkg := range pkgs {
		if len(idFilter) > 0 {
			if _, ok := idFilter[pkg.Id]; !ok {
				continue
			}
		}
		byID[pkg.Id] = append(byID[pkg.Id], pkg)
	}

	// Ids whose candidate list has already been narrowed to the exact versions
	// to print; the latest/all-versions logic below must not re-filter them.
	resolved := map[string]bool{}
	if len(idFilter) > 0 {
		for id, req := range idFilter {
			candidates := byID[id]
			if len(candidates) == 0 {
				// --file may include packages outside the stream; keep resolving from
				// the broader manifest when possible.
				if fileName != "" && len(ids) == 0 {
					outside, err := context.resolveInUseOutsideStream(id, "")
					if err != nil {
						return nil, err
					}
					if outside != nil {
						byID[id] = []metadata.Package{*outside}
						continue
					}
				}
				return nil, fmt.Errorf("package %q is not in release stream", id)
			}
			if len(req.versions) == 0 {
				continue
			}
			selected := make([]metadata.Package, 0, len(req.versions)+1)
			if req.anyVersion {
				// A bare id alongside explicit versions still contributes its
				// latest (or every version with --versions).
				if listVersions {
					selected = append(selected, candidates...)
				} else if latest := pickLatestReleaseStreamPackage(candidates); latest != nil {
					selected = append(selected, *latest)
				}
			}
			for _, wantVersion := range req.versions {
				idx := slices.IndexFunc(candidates, func(pkg metadata.Package) bool {
					return pkg.Version == wantVersion
				})
				if idx < 0 {
					return nil, fmt.Errorf("package %s/%s is not in release stream", id, wantVersion)
				}
				already := slices.ContainsFunc(selected, func(pkg metadata.Package) bool {
					return pkg.Version == wantVersion
				})
				if !already {
					selected = append(selected, candidates[idx])
				}
			}
			byID[id] = selected
			resolved[id] = true
		}
	}

	items := make([]releaseStreamListItem, 0)
	for id, candidates := range byID {
		if listVersions || resolved[id] {
			sort.Slice(candidates, func(i, j int) bool {
				return metadata.CompareVersionStrings(candidates[i].Version, candidates[j].Version) < 0
			})
			for _, pkg := range candidates {
				items = append(items, releaseStreamListItem{
					id:            pkg.Id,
					version:       pkg.Version,
					packageType:   pkg.PackageType,
					installerType: pkg.InstallerType,
				})
			}
			continue
		}
		latest := pickLatestReleaseStreamPackage(candidates)
		if latest == nil {
			return nil, fmt.Errorf("package %q is not in release stream", id)
		}
		items = append(items, releaseStreamListItem{
			id:            latest.Id,
			version:       latest.Version,
			packageType:   latest.PackageType,
			installerType: latest.InstallerType,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].id != items[j].id {
			return items[i].id < items[j].id
		}
		return metadata.CompareVersionStrings(items[i].version, items[j].version) < 0
	})
	return items, nil
}

func (context *Core) inUsePackageIdsFromFile(fileName string) (map[string]bool, error) {
	recipe, err := context.ReadRecipeFile(fileName)
	if err != nil {
		return nil, err
	}
	inUse := map[string]bool{}
	for _, pkg := range recipe.Packages {
		if pkg.Id != "" {
			inUse[pkg.Id] = true
		}
	}
	return inUse, nil
}

func (context *Core) resolveInUseOutsideStream(id, version string) (*metadata.Package, error) {
	manifest, err := context.readManifest([]string{id}, version)
	if err != nil {
		return nil, err
	}
	filtered, err := filterPackages(manifest, id, version)
	if err != nil {
		return nil, err
	}
	if len(filtered) == 0 {
		return nil, nil
	}
	return &filtered[0], nil
}

func pickLatestReleaseStreamPackage(pkgs []metadata.Package) *metadata.Package {
	if len(pkgs) == 0 {
		return nil
	}
	best := pkgs[0]
	for _, pkg := range pkgs[1:] {
		if metadata.CompareVersionStrings(pkg.Version, best.Version) > 0 {
			best = pkg
		}
	}
	return &best
}

func (context *Core) expandReleaseStreamWithDeps(
	roots []releaseStreamListItem,
	stream string,
	engineOptions *enginesapi.EngineOptions,
) ([]releaseStreamListItem, error) {
	if len(roots) == 0 {
		return roots, nil
	}
	manifest, err := context.readManifest(nil, "")
	if err != nil {
		return nil, err
	}

	pkgsByEngine := make(pkgsByEngineMap)
	for _, root := range roots {
		engine := root.installerType
		if engine == "" {
			engine, err = metadata.SearchManifestEngine(manifest, root.id, root.version, true)
			if err != nil {
				engine = metadata.ConanEngine
			}
		}
		addIdToMap(pkgsByEngine, &metadata.RecipePackage{
			Id:            root.id,
			Version:       root.version,
			InstallerType: engine,
		})
	}

	opts := enginesapi.EngineOptions{}
	if engineOptions != nil {
		opts = *engineOptions
	}
	if opts.Options == nil {
		opts.Options = map[string]any{}
	}
	opts.Options[enginesapi.EngineOptionsReleaseStream] = stream

	deps, _, err := context.buildDependencyGraph(&installParams{
		pkgsByEngine:                  pkgsByEngine,
		manifest:                      manifest,
		remoteFilesByEngine:           context.remoteFilesByEngine(pkgsByEngine),
		restrictedRemoteFilesByEngine: context.restrictedRemoteFilesByEngine(pkgsByEngine),
		engineOptions:                 &opts,
	})
	if err != nil {
		return nil, err
	}

	typeByID := map[string]string{}
	for _, pkg := range manifest {
		if _, ok := typeByID[pkg.Id]; !ok {
			typeByID[pkg.Id] = pkg.PackageType
		}
	}
	for _, root := range roots {
		if root.packageType != "" {
			typeByID[root.id] = root.packageType
		}
	}

	merged := map[string]releaseStreamListItem{}
	for _, root := range roots {
		merged[root.idVersion()] = root
	}
	for _, dep := range deps {
		item := releaseStreamListItem{
			id:            dep.Id,
			version:       dep.Version,
			packageType:   typeByID[dep.Id],
			installerType: dep.InstallerType,
		}
		key := item.idVersion()
		if existing, ok := merged[key]; ok {
			if existing.packageType == "" && item.packageType != "" {
				merged[key] = item
			}
			continue
		}
		merged[key] = item
	}

	out := make([]releaseStreamListItem, 0, len(merged))
	for _, item := range merged {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].id != out[j].id {
			return out[i].id < out[j].id
		}
		return metadata.CompareVersionStrings(out[i].version, out[j].version) < 0
	})
	return out, nil
}

func printReleaseStreamPackages(stream string, items []releaseStreamListItem, packageIdsOnly bool, isJSON bool) (string, error) {
	refs := make([]string, 0, len(items))
	idToType := map[string]string{}
	for _, item := range items {
		ref := item.idVersion()
		refs = append(refs, ref)
		if item.packageType != "" {
			idToType[ref] = item.packageType
		}
	}
	sort.Strings(refs)

	if isJSON {
		if packageIdsOnly {
			ret, err := json.MarshalIndent(refs, "", " ")
			return string(ret), err
		}
		payload := packageIdsListJSON{
			ReleaseStreams: []string{stream},
			Packages:       refs,
		}
		ret, err := json.MarshalIndent(payload, "", " ")
		return string(ret), err
	}

	color.Cyan("Release Stream: %s", stream)
	fmt.Println()
	grouped := groupPackageIdsBySection(idToType)
	// Items whose type is missing/hidden still appear under Tool Packages so they
	// are not silently dropped from human output.
	for _, ref := range refs {
		if _, ok := idToType[ref]; ok {
			section, visible := listSectionForPackageType(idToType[ref])
			if visible && section != "" {
				continue
			}
		}
		grouped[listSectionToolPackages] = append(grouped[listSectionToolPackages], ref)
	}
	for section, list := range grouped {
		sort.Strings(list)
		grouped[section] = slicesUniqueSorted(list)
	}
	termWidth := util.TerminalWidth()
	printPackageIdsByType(grouped, listPackageColumnFormat(termWidth, grouped))
	return "", nil
}

func slicesUniqueSorted(values []string) []string {
	if len(values) == 0 {
		return values
	}
	sort.Strings(values)
	out := values[:1]
	for _, v := range values[1:] {
		if v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}
