/*******************************************************************************
 * @file
 * @brief Package listing, filtering, and formatting by package type.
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
	"slices"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/util"
)

// List API implementation
func (context *Core) List(args Args) (string, error) {
	ids, err := extractOption(args, "ids", []string{})
	if err != nil {
		return "", wrongTypeWarning(args["ids"], ids, "ids")
	}

	packageIds, err := extractOption(args, "packageIds", false)
	if err != nil {
		return "", wrongTypeWarning(args["packageIds"], packageIds, "packageIds")
	}

	fileName, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], fileName, metadata.ArgFileName)
	}

	deps, err := extractOption(args, "deps", false)
	if err != nil {
		return "", wrongTypeWarning(args["deps"], deps, "deps")
	}

	listVersions, err := extractOption(args, "listVersions", false)
	if err != nil {
		return "", wrongTypeWarning(args["listVersions"], listVersions, "listVersions")
	}

	filterVersion, err := extractOption(args, "filterVersion", "")
	if err != nil {
		return "", wrongTypeWarning(args["filterVersion"], filterVersion, "filterVersion")
	}

	engine, err := extractOption(args, "engine", "")
	if err != nil {
		return "", wrongTypeWarning(args["engine"], engine, "engine")
	}

	isJSON, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgJsonOutput], isJSON, metadata.ArgJsonOutput)
	}

	isUncOutput, err := extractOption(args, "uncOutput", false)
	if err != nil {
		return "", wrongTypeWarning(args["uncOutput"], isUncOutput, "uncOutput")
	}

	settings, err := extractOption(args, metadata.ArgSettings, map[string]string{})
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgSettings], settings, metadata.ArgSettings)
	}

	if len(settings) > 0 {
		prevSettings := context.util.GetSettings()
		defer func() {
			context.util.UpdateSettings(prevSettings)
		}()
		if err := context.util.UpdateSettings(settings); err != nil {
			return "", err
		}
	}

	// MCUDT-36750 create enginesApi passthru
	engineOptions, err := createEngineOptions(args)
	if err != nil {
		return "", err
	}

	releaseStream, err := extractOption(args, metadata.ArgReleaseStream, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgReleaseStream], releaseStream, metadata.ArgReleaseStream)
	}
	releaseStream = strings.TrimSpace(releaseStream)
	if releaseStream != "" {
		return context.printReleaseStream(releaseStream, ids, fileName, deps, listVersions, packageIds, isJSON, &engineOptions)
	}

	if fileName != "" {
		return context.printDepsFile(fileName, isJSON, &engineOptions)
	} else if deps {
		if len(ids) == 0 {
			return "", fmt.Errorf("id for dependencies list missed")
		} else if len(ids) > 1 {
			return "", fmt.Errorf("it shall be only one id for dependencies list")
		}
		return context.printDepsIds(ids[0], isJSON, engine, filterVersion, &engineOptions)
	} else if len(ids) == 0 || packageIds {
		return context.printIds(isJSON, packageIds)
	}
	return context.printContent(ids, listVersions, filterVersion, isJSON, isUncOutput)
}

// packageIdsListJSON is the JSON shape for `slt list --json` when listing all package
// ids (not packageIds=true). Includes release streams alongside package ids.
type packageIdsListJSON struct {
	ReleaseStreams []string `json:"releaseStreams"`
	Packages       []string `json:"packages"`
}

func (context *Core) printIds(isJSON bool, packageIdsOnly bool) (string, error) {
	data, err := context.collectManifestReleaseStreamData()
	if err != nil {
		return "", err
	}
	ids := data.installableIds
	streams := make([]string, 0, len(data.streams))
	streams = append(streams, data.streams...)
	sort.Strings(streams)

	if isJSON {
		// packageIds=true (e.g. web_server first List hop): keep bare []string for compat.
		if packageIdsOnly {
			ret, err := json.MarshalIndent(ids, "", " ")
			return string(ret), err
		}
		sort.Strings(ids)
		payload := packageIdsListJSON{
			ReleaseStreams: streams,
			Packages:       ids,
		}
		ret, err := json.MarshalIndent(payload, "", " ")
		return string(ret), err
	}

	grouped := groupPackageIdsBySection(data.installableByType)
	termWidth := util.TerminalWidth()

	color.Cyan("Release Streams:")
	printItemsInColumns(streams, listStreamColumnFormat(termWidth, streams))
	fmt.Println()
	printPackageIdsByType(grouped, listPackageColumnFormat(termWidth, grouped))
	return "", nil
}

// listColumnSpaceBuffer is the gap between columns in package id / release stream listings.
const listColumnSpaceBuffer = 3

// listItemIndent prefixes every line of a column listing.
const listItemIndent = "   "

// listStreamColumnFormat sizes columns from release stream names only.
func listStreamColumnFormat(termWidth int, streams []string) util.ColumnFormat {
	return util.NewColumnFormatForWidth(termWidth-len(listItemIndent), listColumnSpaceBuffer, streams)
}

// listPackageColumnFormat sizes columns from every package section together,
// so package categories share a column count independent of release streams.
func listPackageColumnFormat(termWidth int, grouped map[string][]string) util.ColumnFormat {
	lists := make([][]string, 0, len(grouped))
	for _, ids := range grouped {
		lists = append(lists, ids)
	}
	return util.NewColumnFormatForWidth(termWidth-len(listItemIndent), listColumnSpaceBuffer, lists...)
}

// list section header names for human-readable package id listing.
const (
	listSectionToolPackages      = "Tool Packages"
	listSectionSDKPackages       = "SDK Packages"
	listSectionToolchainPackages = "Toolchain Packages"
	listSectionSoftwarePackages  = "Software Packages"
)

// Ordered List of packages
var orderedPackageSections = []string{
	listSectionToolPackages,
	listSectionSDKPackages,
	listSectionToolchainPackages,
	listSectionSoftwarePackages,
}

// listSectionForPackageType maps a manifest packageType to a text section.
// other and empty types are hidden (visible=false). Unexpected non-empty types
// fold into Tool Packages so they are not silently dropped.
func listSectionForPackageType(packageType string) (section string, visible bool) {
	switch packageType {
	case metadata.PackageTypeSoftware:
		return listSectionSoftwarePackages, true
	case metadata.PackageTypeTools, metadata.PackageTypeApack,
		metadata.PackageTypeAdapterFirmware, metadata.PackageTypeV5tool, "studio":
		return listSectionToolPackages, true
	case metadata.PackageTypeSdk:
		return listSectionSDKPackages, true
	case metadata.PackageTypeToolchain:
		return listSectionToolchainPackages, true
	default:
		return "", false
	}
}

// groupPackageIdsBySection groups installable package ids by their text section.
// IDs typed other or empty are omitted. Each group is sorted.
func groupPackageIdsBySection(idToType map[string]string) map[string][]string {
	grouped := map[string][]string{}
	for id, pkgType := range idToType {
		section, visible := listSectionForPackageType(pkgType)
		if !visible {
			continue
		}
		grouped[section] = append(grouped[section], id)
	}
	for _, ids := range grouped {
		sort.Strings(ids)
	}
	return grouped
}

// printPackageIdsByType prints grouped package ids under Tool / SDK / Toolchain /
// Software section headers using the same column format for every section.
func printPackageIdsByType(grouped map[string][]string, format util.ColumnFormat) {
	for _, section := range orderedPackageSections {
		ids := grouped[section]
		if len(ids) == 0 {
			continue
		}
		color.Cyan("%s:", section)
		printItemsInColumns(ids, format)
		fmt.Println()
	}
}

func (context *Core) printDepsIds(id string, isJSON bool, engine string, version string, passthruOptions *enginesapi.EngineOptions) (string, error) {
	manifest, err := context.readManifest(nil, "")
	if err != nil {
		return "", err
	}
	var pkgsByEngine = make(pkgsByEngineMap)
	if id == "*" {
		for _, manifestPkg := range manifest {
			addIdToMap(pkgsByEngine, &metadata.RecipePackage{
				Id:            manifestPkg.Id,
				InstallerType: manifestPkg.InstallerType,
				Version:       manifestPkg.Version,
			})
		}
	} else {
		r, err := metadata.MakeReсipeFromRef(id)
		if err != nil {
			return "", err
		}
		if engine != metadata.ConanEngine && r.Version == "" && version != "" {
			r.Version = version
		}
		if engine == "" {
			engine, err = metadata.SearchManifestEngine(manifest, r.Id, r.ManifestSearchVersion(), r.ManifestSearchAllowPrerelease())
			if err != nil {
				return "", err
			}
		}
		r.InstallerType = engine
		addIdToMap(pkgsByEngine, r)
	}
	return context.prepareDependenciesList(pkgsByEngine, manifest, isJSON, false, passthruOptions)
}

func (context *Core) printDepsFile(fileName string, isJSON bool, engineOptions *enginesapi.EngineOptions) (string, error) {
	manifest, err := context.readManifest(nil, "")
	if err != nil {
		return "", err
	}
	pkgsByEngine, _, err := context.readRecipeToMap(fileName, manifest, true)
	if err != nil {
		return "", err
	}
	return context.prepareDependenciesList(pkgsByEngine, manifest, isJSON, true, engineOptions)
}

func (context *Core) prepareDependenciesForRecipe(pkgsByEngine pkgsByEngineMap, manifest []metadata.Package,
	passthruOptions *enginesapi.EngineOptions) ([]metadata.Dependency, metadata.EnginesDepsMap, error) {
	pkgs := []metadata.Dependency{}
	enginesRefMap := metadata.EnginesDepsMap{}

	for engineName, enginePkgs := range pkgsByEngine {
		for _, pkg := range enginePkgs {
			pkgsByEngineCur := pkgsByEngineMap{}
			pkgsByEngineCur[engineName] = []metadata.RecipePackage{pkg}
			pkgsCur, enginesRefMapCur, err := context.buildDependencyGraph(&installParams{
				pkgsByEngine:                  pkgsByEngineCur,
				manifest:                      manifest,
				remoteFilesByEngine:           context.remoteFilesByEngine(pkgsByEngineCur),
				restrictedRemoteFilesByEngine: context.restrictedRemoteFilesByEngine(pkgsByEngineCur),
				engineOptions:                 passthruOptions,
			})
			if err != nil {
				if pkg.Optional {
					warning := fmt.Sprintf("Warning: dependency preparation error for the optional package %s: %v", pkg.IdVersion(), err)
					if context.progressInfo != nil {
						context.progressInfo.ReportProgess(warning)
					} else {
						fmt.Printf("%s\n", warning)
					}
					continue
				}
				return nil, nil, fmt.Errorf("error preparing dependencies for package %s: %w", pkg.IdVersion(), err)
			}
			for _, pkgCur := range pkgsCur {
				idx := slices.IndexFunc(pkgs, func(p metadata.Dependency) bool {
					return p.Id == pkgCur.Id && p.Version == pkgCur.Version
				})
				if idx == -1 {
					pkgs = append(pkgs, pkgCur)
				}
			}

			for name, refs := range enginesRefMapCur {
				if _, ok := enginesRefMap[name]; ok {
					for _, ref := range refs {
						if !enginesRefMap.Contains(name, ref) {
							enginesRefMap[name] = append(enginesRefMap[name], ref)
						}
					}
				} else {
					enginesRefMap[name] = refs
				}
			}
		}
	}
	return pkgs, enginesRefMap, nil
}

func (context *Core) prepareDependenciesList(pkgsByEngine pkgsByEngineMap, manifest []metadata.Package, isJSON bool, isRecipe bool, passthruOptions *enginesapi.EngineOptions) (string, error) {
	pkgs := []metadata.Dependency{}
	enginesRefMap := metadata.EnginesDepsMap{}
	var err error
	restrictedRemoteFilesByEngine := context.restrictedRemoteFilesByEngine(pkgsByEngine)
	if err := context.ensureRemoteAuthForEngines(pkgsByEngine, manifest, restrictedRemoteFilesByEngine); err != nil {
		return "", err
	}
	if isRecipe {
		pkgs, enginesRefMap, err = context.prepareDependenciesForRecipe(pkgsByEngine, manifest, passthruOptions)
	} else {
		pkgs, enginesRefMap, err = context.buildDependencyGraph(&installParams{
			pkgsByEngine:                  pkgsByEngine,
			manifest:                      manifest,
			remoteFilesByEngine:           context.remoteFilesByEngine(pkgsByEngine),
			restrictedRemoteFilesByEngine: restrictedRemoteFilesByEngine,
			engineOptions:                 passthruOptions,
		})
	}
	if err != nil {
		return "", err
	}

	if isJSON {
		ret, err := json.MarshalIndent(pkgs, "", " ")
		return string(ret), err
	}

	color.Cyan("All Packages:\n")
	for _, pkg := range pkgs {
		pkg.ColorPrint()
	}

	color.Cyan("\nPackages By Engine:\n")
	engines := make([]string, 0)
	for k := range enginesRefMap {
		engines = append(engines, k)
		ePkgs := enginesRefMap[k]
		sort.Slice(ePkgs, func(i, j int) bool {
			return ePkgs[i].Id < ePkgs[j].Id
		})
		enginesRefMap[k] = ePkgs
	}
	sort.Strings(engines)

	tWriter := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	for _, e := range engines {
		color.Green("Engine: %s", e)
		for _, deps := range enginesRefMap[e] {
			var depsList []metadata.Dependency
			depsList = append(depsList, deps)
			for _, dep := range depsList {
				color.White("  %s", dep.Id)
				color.White("    Version: %s", dep.Version)
				if dep.Reference != "" {
					color.White("    Reference: %s", dep.Reference)
				}
				if dep.Path != "" {
					color.White("    Path: %s", dep.Path)
				}
			}
		}
		tWriter.Flush()
	}

	return "", nil
}

func (context *Core) getPackageIdsAndReleaseStreams() ([]string, []string, error) {
	data, err := context.collectManifestReleaseStreamData()
	if err != nil {
		return nil, nil, err
	}

	streams := make([]string, 0, len(data.streams))
	streams = append(streams, data.streams...)
	sort.Strings(streams)
	return data.installableIds, streams, nil
}

// printItemsInColumns prints items using format with list indent/color.
func printItemsInColumns(items []string, format util.ColumnFormat) {
	formatted := util.FormatInColumns(items, format)
	if formatted == "" {
		return
	}
	for _, line := range strings.Split(strings.TrimSuffix(formatted, "\n"), "\n") {
		color.White("%s%s", listItemIndent, line)
	}
}

// print content for one id only, must be the first item in ids slice
func (context *Core) printContent(ids []string, listVersions bool, filterVersion string, isJson bool,
	isUncOutput bool) (string, error) {
	pkgs, err := context.readManifest(ids, filterVersion)
	if err != nil {
		return "", err
	}
	if len(pkgs) == 0 {
		return "", fmt.Errorf("No packages are found")
	}
	return context.printPackages(pkgs, listVersions, isJson, ids, isUncOutput)
}

type listPkg struct {
	metadata.Package
	Installations    []string         `json:"installations,omitempty"`
	Dependencies     []dependencyList `json:"dependencies,omitempty"`
	Virtual          bool             `json:"virtual,omitempty"`
	RestrictedAction string           `json:"restrictedAction,omitempty"`
}
type dependencyList struct {
	Id            string   `json:"id"`
	Version       string   `json:"version,omitempty"`
	Installations []string `json:"installations,omitempty"`
}

func (l *listPkg) MakeString() string {
	var sb strings.Builder

	sb.WriteString(l.Package.String(metadata.FormatTypeList))
	if len(l.Installations) > 0 {
		sb.WriteString("  Installation:\n")
		for _, install := range l.Installations {
			sb.WriteString(fmt.Sprintf("    %s\n", install))
		}
	}
	if len(l.Dependencies) > 0 {
		sb.WriteString("  Dependencies:\n")
		for _, dep := range l.Dependencies {
			sb.WriteString(fmt.Sprintf("    Id: %s\n", dep.Id))
			if dep.Version != "" {
				sb.WriteString(fmt.Sprintf("    Version: %s\n", dep.Version))
			}
			if len(dep.Installations) > 0 {
				sb.WriteString("    Installation:\n")
				for _, install := range dep.Installations {
					sb.WriteString(fmt.Sprintf("      %s\n", install))
				}
			}
		}
	}
	return sb.String()
}

func createListPkgLocal(p metadata.Package) listPkg {
	ret := listPkg{
		Package: p,
		Virtual: p.IsVirtual(),
	}
	ret.Package.Dependencies = nil
	if len(p.Dependencies) > 0 {
		ret.Dependencies = make([]dependencyList, len(p.Dependencies))
		for i := range p.Dependencies {
			ret.Dependencies[i] = dependencyList{
				Id:      p.Dependencies[i].Id,
				Version: p.Dependencies[i].Version,
			}
		}
	}
	return ret
}

func myFilter[T any](ss []T, test func(T) bool) (ret []T) {
	for _, s := range ss {
		if test(s) {
			ret = append(ret, s)
		}
	}
	return
}

func (context *Core) printPackages(pkgs []metadata.Package, listVersions bool, isJSON bool, ids []string,
	isUncOutput bool) (string, error) {
	if listVersions {
		return printPackageVersions(pkgs, isJSON)
	}

	listPkgs := buildListPackages(pkgs, ids)
	context.addLocalInstallations(listPkgs)
	context.convertListPackageInstallations(listPkgs, isUncOutput)
	sortListPackagesByVersion(listPkgs)

	if isJSON {
		return marshalListPackages(listPkgs)
	}
	return printListPackages(listPkgs, ids)
}

/**
 * Prints or serializes the sorted package versions.
 *
 * @param pkgs manifest packages whose versions are listed
 * @param isJSON true to return JSON; false to print to stdout
 * @return serialized JSON or an empty string after text output, with any marshal error
 */
func printPackageVersions(pkgs []metadata.Package, isJSON bool) (string, error) {
	// Sort versions before rendering either output format.
	sort.Slice(pkgs, func(i, j int) bool {
		return metadata.CompareVersionStrings(pkgs[i].Version, pkgs[j].Version) < 0
	})

	// Build the JSON payload when structured output is requested.
	if isJSON {
		versions := make([]string, 0, len(pkgs))
		for _, pkg := range pkgs {
			versions = append(versions, pkg.Version)
		}
		ret, err := json.MarshalIndent(versions, "", " ")
		return string(ret), err
	}

	// Print the header and versions only when a version is available.
	if len(pkgs) > 0 {
		color.Cyan("Versions for package %s:\n", pkgs[0].Id)
		for _, pkg := range pkgs {
			color.White("  %s\n", pkg.Version)
		}
	}
	return "", nil
}

/**
 * Builds list rows for requested package references.
 *
 * @param pkgs manifest packages that may be included in the list
 * @param ids requested bare IDs or ID/version references
 * @return unsorted, installable package rows matching the requested references
 */
func buildListPackages(pkgs []metadata.Package, ids []string) []listPkg {
	listPkgs := make([]listPkg, 0, len(pkgs))
	for _, id := range ids {
		ref := strings.Split(id, "/")

		// Add every installable version when the request is a bare package ID.
		if len(ref) == 1 {
			//if input pkg contains only Id (i.e. no version) - all available versions of this pkg shall be added to output list.
			for _, pkg := range pkgs {
				if pkg.IsInstallable() && pkg.Id == id {
					listPkgs = append(listPkgs, createListPkgLocal(pkg))
				}
			}
			continue
		}

		// Add the requested or latest installable version for an ID/version reference.
		if len(ref) == 2 {
			pkg, err := metadata.SearchManifestPackage(pkgs, ref[0], ref[1], false)
			if err == nil && pkg.IsInstallable() {
				listPkgs = append(listPkgs, createListPkgLocal(pkg))
			}
		}
	}
	return listPkgs
}

/**
 * Adds local installation paths to package rows and their dependencies.
 *
 * @param listPkgs package rows to enrich in place
 * @return none; rows remain unchanged when local package data cannot be read
 */
func (context *Core) addLocalInstallations(listPkgs []listPkg) {
	// Leave rows unchanged when local package data is unavailable.
	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return
	}

	// Match each package row and dependency to its local installations.
	for idxI := range listPkgs {
		filterPkgs := myFilter(localPkgs, func(p metadata.LocalPackage) bool {
			return p.Id == listPkgs[idxI].Id && p.Version == listPkgs[idxI].Version
		})
		if len(filterPkgs) > 0 {
			listPkgs[idxI].Installations = make([]string, len(filterPkgs))
			for index := range filterPkgs {
				listPkgs[idxI].Installations[index] = filterPkgs[index].Path
			}
		}
		for idxJ := range listPkgs[idxI].Dependencies {
			setDependencyInstallations(&listPkgs[idxI].Dependencies[idxJ], localPkgs)
		}
	}
}

/**
 * Converts top-level package installation paths according to the UNC output option.
 *
 * @param listPkgs package rows whose installation paths are converted in place
 * @param isUncOutput true to emit UNC paths; false for native paths
 * @return none; dependency installation paths are intentionally left unchanged
 */
func (context *Core) convertListPackageInstallations(listPkgs []listPkg, isUncOutput bool) {
	// Convert only top-level package installation paths.
	for i := range listPkgs {
		for j := range listPkgs[i].Installations {
			listPkgs[i].Installations[j] = context.util.ConvertToFromUnc(isUncOutput, listPkgs[i].Installations[j])
		}
	}
}

/**
 * Sorts package rows in ascending package-version order.
 *
 * @param listPkgs package rows to sort in place
 * @return none; the supplied slice is reordered
 */
func sortListPackagesByVersion(listPkgs []listPkg) {
	// Order rows consistently for JSON and text output.
	sort.Slice(listPkgs, func(i, j int) bool {
		return metadata.CompareVersionStrings(listPkgs[i].Version, listPkgs[j].Version) < 0
	})
}

/**
 * Serializes package rows with restricted-access actions for JSON clients.
 *
 * @param listPkgs sorted package rows to serialize
 * @return indented JSON package rows or a marshal error
 */
func marshalListPackages(listPkgs []listPkg) (string, error) {
	// Add login-dependent restricted actions before JSON serialization.
	loggedIn := isLoggedIn()
	for i := range listPkgs {
		listPkgs[i].RestrictedAction = advertisedAccessActionForLogin(&listPkgs[i].Package, loggedIn)
	}

	// Serialize the enriched rows for machine-readable output.
	ret, err := json.MarshalIndent(listPkgs, "", " ")
	return string(ret), err
}

/**
 * Prints package rows or the no-results message for text output.
 *
 * @param listPkgs sorted package rows to print
 * @param ids original request IDs used to produce a version-list hint
 * @return an empty string and nil error after writing to stdout
 */
func printListPackages(listPkgs []listPkg, ids []string) (string, error) {
	// Print the empty-result message and optional version-list hint.
	if len(listPkgs) == 0 {
		fmt.Println("No packages found.")
		if len(ids) == 1 {
			ref := strings.Split(ids[0], "/")
			if len(ref) == 2 {
				fmt.Printf("Try `slt list %s --versions` to see all known versions.\n", ref[0])
			}
		}
		return "", nil
	}

	// Print each package and its restricted-access message when applicable.
	color.Cyan("Packages content:\n")
	for _, pkg := range listPkgs {
		color.White("%s\n", pkg.MakeString())
		if msg := advertisedAccessMessage(&pkg.Package); msg != "" {
			color.Yellow("  Restricted package. %s\n", msg)
		}
	}
	return "", nil
}

// setDependencyInstallations sets the installations for a dependency based on version requirements
func setDependencyInstallations(dependency *dependencyList, localPkgs []metadata.LocalPackage) {
	if dependency.Version == "" {
		// When version is empty, find all packages with matching ID and pick only the latest version
		mytest := func(p metadata.LocalPackage) bool {
			return p.Id == dependency.Id
		}
		filterPkgs := myFilter(localPkgs, mytest)
		latestPkg := findLatestLocalPackage(filterPkgs)
		if latestPkg != nil {
			dependency.Installations = []string{latestPkg.Path}
		}
	} else {
		// When version is specified, find all packages with matching ID and version
		mytest := func(p metadata.LocalPackage) bool {
			return p.Id == dependency.Id && p.Version == dependency.Version
		}
		filterPkgs := myFilter(localPkgs, mytest)
		if len(filterPkgs) > 0 {
			dependency.Installations = make([]string, len(filterPkgs))
			for index := range filterPkgs {
				dependency.Installations[index] = filterPkgs[index].Path
			}
		}
	}
}

// findLatestLocalPackage finds the package with the latest version from a slice of packages
func findLatestLocalPackage(packages []metadata.LocalPackage) *metadata.LocalPackage {
	if len(packages) == 0 {
		return nil
	}
	if len(packages) == 1 {
		return &packages[0]
	}

	var latestPkg *metadata.LocalPackage
	for idx := range packages {
		if latestPkg == nil {
			latestPkg = &packages[idx]
			continue
		}
		currentVer, err1 := metadata.PkgSemVer(packages[idx].Version, packages[idx].InstallerType)
		latestVer, err2 := metadata.PkgSemVer(latestPkg.Version, latestPkg.InstallerType)
		if err1 == nil && err2 == nil {
			if currentVer.GreaterThan(latestVer) {
				latestPkg = &packages[idx]
			}
		} else {
			// Fallback to string comparison if version parsing fails
			if packages[idx].Version > latestPkg.Version {
				latestPkg = &packages[idx]
			}
		}
	}
	return latestPkg
}
