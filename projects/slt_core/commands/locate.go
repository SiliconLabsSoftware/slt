/*******************************************************************************
 * @file
 * @brief Package lookup with project context and version filters.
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
	"slices"
	"sort"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/fatih/color"

	"slt/slt_core/metadata"
)

type locateParams struct {
	ids             []string
	isJson          bool
	isLimitVersions bool
	useSlconf       bool
	slconfFile      string
	isUncOutput     bool
	machineReadable bool
}

// Locate cmd implementation
func (context *Core) Locate(args Args) (string, error) {
	ids, err := extractOption(args, "ids", []string{})
	if err != nil {
		return "", wrongTypeWarning(args["ids"], ids, "ids")
	}

	isJson, err := extractOption(args, "json", false)
	if err != nil {
		return "", wrongTypeWarning(args["json"], isJson, "json")
	}

	isLimitVersions, err := extractOption(args, metadata.ArgLimitLatestVersion, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgLimitLatestVersion], isLimitVersions, metadata.ArgLimitLatestVersion)
	}

	useSlconf, err := extractOption(args, metadata.ArgUseSlconf, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgUseSlconf], useSlconf, metadata.ArgUseSlconf)
	}

	slconfFile, err := extractOption(args, metadata.ArgSlconfFile, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgSlconfFile], slconfFile, metadata.ArgSlconfFile)
	}

	isUncOutput, err := extractOption(args, "uncOutput", false)
	if err != nil {
		return "", wrongTypeWarning(args["uncOutput"], isUncOutput, "uncOutput")
	}

	machineReadable, err := extractOption(args, "machineReadable", false)
	if err != nil {
		return "", wrongTypeWarning(args["machineReadable"], machineReadable, "machineReadable")
	}

	if machineReadable {
		if len(ids) != 1 {
			return "", fmt.Errorf("this command usage is designed for one package id at a time. Got %v", ids)
		}
	}

	// MCUDT-35797 if we are told to use a specific slconfFile, that's effectively meaning slconf is in use
	// implicitly
	if slconfFile != "" {
		useSlconf = true
	}

	locateParams := locateParams{
		ids:             ids,
		isJson:          isJson,
		isLimitVersions: isLimitVersions,
		useSlconf:       useSlconf,
		slconfFile:      slconfFile,
		isUncOutput:     isUncOutput,
		machineReadable: machineReadable,
	}

	filteredPkgs, err := context.coreLocate(&locateParams)
	if err != nil {
		return "", err
	}

	// unless we are in machine readable (where) or JSON output mode (where we should not be dirtying the output
	// unnecessarily), report back that an .slconf file was used to trim down the context of the command, so users
	// aren't surprised if packages seem to be missing.
	var preamble string
	if !machineReadable && !isJson && slconfFile != "" {
		preamble = fmt.Sprintf("Using .slconf file: %s\n", slconfFile)
	}

	out, err := context.getLocateResult(filteredPkgs, locateParams)
	if err != nil {
		return "", err
	}
	return preamble + out, nil
}

func (context *Core) coreLocate(params *locateParams) ([]metadata.LocalPackage, error) {
	// fill in our own slconf file location if we are using them and it isn't set already.
	var err error
	if params.useSlconf && params.slconfFile == "" {
		params.slconfFile, err = context.findSlconfInCwd()
		if err != nil {
			return nil, fmt.Errorf("issues searching current directory for .slconf. Re-run with `--ignore-slconf`: %w", err)
		}
	}

	var slData *slConfData
	if params.slconfFile != "" {
		// UNC paths should not matter here. We will be using any paths as part of comparison of local package
		// paths, and it's easier if they are always consistent in their format. We will not be actually running
		// any file system accesses with these. However, later we will need to undo any potential UNCisms in package paths
		workingSlData, _, err := context.readSlConfForContext(params.slconfFile, false)
		if err != nil {
			return nil, fmt.Errorf("issues reading .slconf file %s. Either fix issues or re-run with `--ignore-slconf`: %w", params.slconfFile, err)
		}

		// Now resolve any inclusions it might have to get the complete picture
		workingSlData, err = workingSlData.resolveInclusions(params.slconfFile, context.system)
		if err != nil {
			return nil, fmt.Errorf("issues resolving inclusions in .slconf file %s: %w", params.slconfFile, err)
		}

		slData = &workingSlData
	}

	// The actual locate call which returns everything.
	pkgs, err := context.doLocate(params.ids)
	if err != nil {
		return nil, err
	}

	filteredPkgs, err := context.filterLocateResults(pkgs, params.ids, params.isLimitVersions, slData, len(params.ids) > 0)
	if err != nil {
		return nil, err
	}

	return filteredPkgs, nil
}

// Searches for the .slconf in the current working directory. Zero or One is fine, but more than one
// will result in an error (as per SLT Configuration File specification for tool handling)
func (context *Core) findSlconfInCwd() (string, error) {
	pwd, err := context.system.OSCwd()
	if err != nil {
		return "", fmt.Errorf("issue getting working directory to find .slconf: %w", err)
	}

	dirEntries, err := os.ReadDir(pwd)
	if err != nil {
		return "", fmt.Errorf("issue reading directory %s to find .slconf: %w", pwd, err)
	}

	var slconfFiles []string
	for _, file := range dirEntries {
		if strings.HasSuffix(file.Name(), ".slconf") {
			slconfFiles = append(slconfFiles, file.Name())
		}
	}

	// No sl conf files
	if len(slconfFiles) == 0 {
		return "", nil
		// at least one -- always choose the first deterministically
	} else if len(slconfFiles) == 1 {
		return filepath.Join(pwd, slconfFiles[0]), nil
	} else {
		return "", fmt.Errorf("multiple .slconf files found: %v", slconfFiles)
	}
}

// Filters the located packages based on any relevant filtering parameters, and returns a new slice
// of just the local packages that match the filtering.
// slConfData is a pointer and 'nil' means something different than 'empty data'. Nil means there was no loaded
// slconf at all, so global context should be used. Non-nil, even if empty, means slConfData was found, and thus
// should be used (and thus if it is empty, we consider no packages being available)
// if fallbackToGlobals is true, then if the filter results in 0 entries and there was relevant slconfData,
// the filter will be redone without the slconfData (essentially 'if you can't find this locally, search globally')
func (context *Core) filterLocateResults(pkgs []metadata.LocalPackage, requestedRefs []string, isLimitVersions bool, slData *slConfData, fallbackToGlobals bool) ([]metadata.LocalPackage, error) {

	// -------- Step 1: Start with a total listing
	runningPackages := pkgs

	// -------- Step 2: Context-aware filtering, fallback to global if requested and necessary
	runningPackages = filterPkgsBySlContext(runningPackages, slData)
	if fallbackToGlobals && len(runningPackages) == 0 {
		runningPackages = pkgs
	}

	//  -------- Step 3: remove packages which package type is "v5-tool" and the appropriate config is set
	if skipV5Tool, err := context.util.GetConfigVal(metadata.SkipV5ToolSetting); err == nil && skipV5Tool == "true" {
		//from runningPackages - remove all packages which PackageType == metadata.PackageTypeV5tool
		for i := len(runningPackages) - 1; i >= 0; i-- {
			if runningPackages[i].PackageType == metadata.PackageTypeV5tool {
				runningPackages = append(runningPackages[:i], runningPackages[i+1:]...)
			}
		}
	}

	// ------ Step 4: Version filtering
	if isLimitVersions && len(runningPackages) > 0 {
		var err error
		runningPackages, err = filterLocateResultsFindLatestVersion(runningPackages, requestedRefs)
		if err != nil {
			return nil, fmt.Errorf("error filtering latest versions: %w", err)
		}
	}

	return runningPackages, nil
}

// filters the given packages such that only ones that actually are part of the passed slconfData show up.
// if there is no slconfData, returns all the packages as-is.
func filterPkgsBySlContext(pkgs []metadata.LocalPackage, slData *slConfData) []metadata.LocalPackage {
	if slData != nil {
		// SLconf files store paths in the same way the package defines its own paths. If it's a relative path, it's probably
		// not a relevant package path anyway. Based on this, no additional processing is done to root these paths to something
		// else before running the comparisons below.
		allNormalisedPathsSet := slData.allProbablePaths()

		containsPkg := func(pkg metadata.LocalPackage, pkgs []metadata.LocalPackage) bool {
			return slices.ContainsFunc(pkgs, func(p metadata.LocalPackage) bool {
				return p.Id == pkg.Id
			})
		}

		// First filter out the context.
		var filteredPackages []metadata.LocalPackage
		if len(allNormalisedPathsSet) > 0 {
			for _, pkg := range pkgs {
				pkgPathN := filepath.Clean(removeUncPrefix(pkg.Path))
				if _, ok := allNormalisedPathsSet[pkgPathN]; ok {
					filteredPackages = append(filteredPackages, pkg)
				} else if !containsPkg(pkg, filteredPackages) {
					// there is still a chance that a subpackage contains this path. if so, we should still return
					// the parent package
					for _, subpkg := range pkg.Subpackages {
						subPkgN := filepath.Clean(removeUncPrefix(subpkg.Path))
						if _, ok := allNormalisedPathsSet[subPkgN]; ok {
							filteredPackages = append(filteredPackages, pkg)
							break
						}
					}
				}
			}
		}
		return filteredPackages
	}

	return pkgs
}

// Finds the latest version of requested id-only packages and preserves any explicitly requested id/version refs.
func filterLocateResultsFindLatestVersion(pkgs []metadata.LocalPackage, requestedRefs []string) ([]metadata.LocalPackage, error) {
	if len(requestedRefs) == 0 {
		return filterLocateResultsKeepLatestPerID(pkgs)
	}

	exactRefs := make(map[string]struct{})
	bareIds := make(map[string]struct{})
	for _, ref := range requestedRefs {
		if locateRefHasExplicitVersion(ref) {
			exactRefs[ref] = struct{}{}
		} else {
			bareIds[ref] = struct{}{}
		}
	}

	latestByID, err := filterLocateResultsLatestByID(pkgs)
	if err != nil {
		return nil, err
	}

	combined := make([]metadata.LocalPackage, 0, len(exactRefs)+len(bareIds))
	seen := make(map[string]struct{})
	for _, pkg := range pkgs {
		for ref := range exactRefs {
			if locatePkgSatisfiesRef(pkg, ref) {
				key := locatePkgRef(pkg)
				if _, alreadyAdded := seen[key]; !alreadyAdded {
					combined = append(combined, pkg)
					seen[key] = struct{}{}
				}
				break
			}
		}
	}

	for ref := range bareIds {
		for _, pkg := range latestByID {
			if locatePkgSatisfiesRef(pkg.localPkg, ref) {
				key := locatePkgRef(pkg.localPkg)
				if _, alreadyAdded := seen[key]; !alreadyAdded {
					combined = append(combined, pkg.localPkg)
					seen[key] = struct{}{}
				}
			}
		}
	}

	return combined, nil
}

func filterLocateResultsKeepLatestPerID(pkgs []metadata.LocalPackage) ([]metadata.LocalPackage, error) {
	idToLatest, err := filterLocateResultsLatestByID(pkgs)
	if err != nil {
		return []metadata.LocalPackage{}, err
	}

	justThePackages := make([]metadata.LocalPackage, 0, len(idToLatest))
	for _, pkg := range idToLatest {
		justThePackages = append(justThePackages, pkg.localPkg)
	}

	return justThePackages, nil
}

func filterLocateResultsLatestByID(pkgs []metadata.LocalPackage) (map[string]packageWithSemver, error) {
	// maps a package Id to the latest package found so far. For ease of comparison, the latest
	// package is stored with an already constructed semver so it can continue to be compared as more
	// packages come in.
	// in 'where' (machine readable) mode, there would only ever be one ref id, but this
	// generic version checking logic will still work just with one map entry.
	//
	// Grouping is by bare Id, not by Conan user/channel: `locate` (without --all) and `where` must
	// return a single package, so sibling release streams have to compete on version here. Use --all
	// to see every stream.
	idToLatest := make(map[string]packageWithSemver)
	for _, nextPkg := range pkgs {
		pkgVersion, err := metadata.PkgSemVer(nextPkg.Version, nextPkg.InstallerType)
		if err != nil {
			return nil, fmt.Errorf("could not sort by latest package when comparing versions: %w", err)
		}

		key := nextPkg.Id
		// if we already encountered this id, compare the version and make sure we are a greater
		// version than it before updating the entry. Otherwise, we add the entry as the baseline or only
		// version
		if pkg, ok := idToLatest[key]; ok {
			if pkg.semver.Compare(pkgVersion) < 0 {
				idToLatest[key] = packageWithSemver{
					localPkg: nextPkg,
					semver:   *pkgVersion,
				}
			}
		} else {
			idToLatest[key] = packageWithSemver{
				localPkg: nextPkg,
				semver:   *pkgVersion,
			}
		}
	}

	return idToLatest, nil
}

type packageWithSemver struct {
	localPkg metadata.LocalPackage
	semver   semver.Version
}

var syncToolsFunc = (*Core).SyncTools

// doLocate resolves ids (refs like "id" or "id/version") to LocalPackages.
// If localPkgs is provided (len(optionalLocalPkgs) > 0), the first element is used and ReadLocals is not called.
// Otherwise ReadLocals is called.
func (context *Core) doLocate(ids []string, optionalLocalPkgs ...[]metadata.LocalPackage) ([]metadata.LocalPackage, error) {
	ids = slices.Clone(ids)
	locateAll := len(ids) == 0

	for _, id := range ids {
		if strings.Contains(id, "~") {
			return nil, fmt.Errorf("%q locate command does not support ~", id)
		}
	}

	var localPkgs []metadata.LocalPackage
	if len(optionalLocalPkgs) > 0 {
		localPkgs = optionalLocalPkgs[0]
	} else {
		var err error
		localPkgs, err = context.util.ReadLocals()
		if err != nil {
			return nil, err
		}
	}

	pkgs, err := syncToolsFunc(context, localPkgs, nil)
	if err != nil {
		return nil, err
	}
	toolPkgs, errTools := context.convertToolsPkgsToLocal(pkgs)
	if errTools != nil {
		return nil, errTools
	}

	foundPkgs := doSearch(toolPkgs, ids)

	if !locateAll {
		for idx := len(ids) - 1; idx >= 0; idx-- {
			index := slices.IndexFunc(foundPkgs, func(p metadata.LocalPackage) bool {
				return locatePkgSatisfiesRef(p, ids[idx])
			})
			if index != -1 {
				ids = append(ids[:idx], ids[idx+1:]...)
			}
		}
	}

	if len(ids) > 0 {
		//local.json goes 2nd - if there is still something to show
		foundPkgs = append(foundPkgs, doSearch(localPkgs, ids)...)
	}

	retPkgs := []metadata.LocalPackage{}
	for i := range foundPkgs {
		idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool {
			return p.Id == foundPkgs[i].Id && p.Version == foundPkgs[i].Version && strings.EqualFold(p.Path, foundPkgs[i].Path)
		})
		if idx != -1 {
			retPkgs = append(retPkgs, localPkgs[idx])
		} else {
			retPkgs = append(retPkgs, foundPkgs[i])
		}
	}

	return uniqueLocatePackages(retPkgs), nil
}

func locatePkgSatisfiesRef(pkg metadata.LocalPackage, ref string) bool {
	parts, err := metadata.ParseInstallIdentity(ref)
	if err != nil {
		return false
	}
	if pkg.Id != parts.Id {
		return false
	}
	if parts.Version != "" && pkg.Version != parts.Version {
		return false
	}
	if parts.User != "" {
		pkgParts, err := metadata.ParseInstallIdentity(pkg.InstallIdentity())
		if err != nil {
			return false
		}
		if pkgParts.User != parts.User || pkgParts.Channel != parts.Channel {
			return false
		}
	}
	return true
}

func locateRefHasExplicitVersion(ref string) bool {
	parts, err := metadata.ParseInstallIdentity(ref)
	if err != nil {
		return false
	}
	return parts.Version != ""
}

func locatePkgRef(pkg metadata.LocalPackage) string {
	return pkg.InstallIdentity()
}

func locatePkgInstanceKey(pkg metadata.LocalPackage) string {
	return pkg.Id + "\x00" + pkg.Version + "\x00" + pkg.Path + "\x00" + pkg.InstallerType + "\x00" + pkg.PackageType
}

func uniqueLocatePackages(pkgs []metadata.LocalPackage) []metadata.LocalPackage {
	seen := make(map[string]struct{}, len(pkgs))
	unique := make([]metadata.LocalPackage, 0, len(pkgs))
	for _, pkg := range pkgs {
		key := locatePkgInstanceKey(pkg)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, pkg)
	}
	return unique
}

func doSearch(pkgs []metadata.LocalPackage, ids []string) []metadata.LocalPackage {
	retPkgs := []metadata.LocalPackage{}
	if len(pkgs) == 0 {
		return retPkgs
	}
	if len(ids) == 0 {
		return append(retPkgs, pkgs...)
	}
	for _, id := range ids {
		for _, pkg := range pkgs {
			if locatePkgSatisfiesRef(pkg, id) {
				retPkgs = append(retPkgs, pkg)
			}
		}
	}
	return retPkgs
}

// note: machine readable only ensures paths are output. It does NOT ensure only one path is output, nor that that path is the latest
// package. Any additional requirements require the caller to trim the retPkgs variable before calling.
func (context *Core) getLocateResult(retPkgs []metadata.LocalPackage, params locateParams) (string, error) {
	if len(retPkgs) == 0 {
		return "", fmt.Errorf("no results found")
	}

	for i := range retPkgs {
		retPkgs[i].Path = context.util.ConvertToFromUnc(params.isUncOutput, filepath.FromSlash(retPkgs[i].Path))
		for j := range retPkgs[i].Subpackages {
			retPkgs[i].Subpackages[j].Path = context.util.ConvertToFromUnc(params.isUncOutput,
				filepath.FromSlash(retPkgs[i].Subpackages[j].Path))
		}
	}

	sort.Slice(retPkgs, func(i, j int) bool {
		if retPkgs[i].Id != retPkgs[j].Id {
			return retPkgs[i].Id < retPkgs[j].Id
		}
		if retPkgs[i].Version != retPkgs[j].Version {
			return retPkgs[i].Version < retPkgs[j].Version
		}
		if retPkgs[i].Path != retPkgs[j].Path {
			return retPkgs[i].Path < retPkgs[j].Path
		}
		if retPkgs[i].InstallerType != retPkgs[j].InstallerType {
			return retPkgs[i].InstallerType < retPkgs[j].InstallerType
		}
		return retPkgs[i].PackageType < retPkgs[j].PackageType
	})

	// if machineReadable is suggested, this variable will be used. Otherwise, it sits in zero'd
	// state and won't affect anything. No matter the options, machine readable always means we ignore every
	// aspect of the package printing except the actual bloody path.
	var justPaths []string
	if params.machineReadable {
		for _, pkg := range retPkgs {
			justPaths = append(justPaths, pkg.Path)
		}
	}

	// Json formatting takes a different path and skips the rest of the method
	if params.isJson {
		var ret []byte
		var err error
		if params.machineReadable {
			ret, err = json.MarshalIndent(justPaths, "", " ")
		} else {
			ret, err = json.MarshalIndent(retPkgs, "", " ")
		}
		return string(ret), err
	}

	// standard formatting or machine readable, no json.
	if params.machineReadable {
		for _, justPath := range justPaths {
			fmt.Println(justPath)
		}
	} else {
		color.Cyan("Located IDs:")
		for _, retPkg := range retPkgs {
			color.White("%s", retPkg.String(metadata.FormatTypeList))
		}
	}

	return "", nil
}

func (context *Core) convertToolsPkgsToLocal(toolsPackages metadata.ToolsPackagesMap) ([]metadata.LocalPackage, error) {
	if len(toolsPackages) == 0 {
		return nil, nil
	}
	ret := []metadata.LocalPackage{}
	for k, v := range toolsPackages {
		for _, toolPkg := range v {
			ret = append(ret, metadata.LocalPackage{
				Package: metadata.Package{
					Id:          k,
					Version:     toolPkg.Version,
					PackageType: toolPkg.Type,
				},
				Path: toolPkg.Path,
			})
		}
	}
	return ret, nil
}
