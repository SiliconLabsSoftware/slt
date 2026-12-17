/*******************************************************************************
 * @file
 * @brief Engine-specific package removal and handling of shared subpackages.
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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/logger"
	"strings"

	"github.com/Masterminds/semver/v3"
)

const canNotPartitionRefsError = "cannot partition refs: %w"

// uninstallParams contains parameters for the doUninstall function
type uninstallParams struct {
	pkgsByEngine  enginesRefMap
	isJSON        bool
	includeDeps   bool
	force         bool
	engineOptions enginesapi.EngineOptions
	refs          []string
	localPkgs     []metadata.LocalPackage
	isUpdate      bool
	uninstallAll  bool
}

// Uninstall func
// Runs uninstall with the given argument list.
// Returns a message string for user display unless isJSON is requested, in which case this returns a JSON
// parseable data structure.
// If the uninstallation could not be completed, an error is returned.
func (context *Core) Uninstall(args Args) (string, error) {
	// Uninstall params, reference id/version combos
	refs, err := extractOption(args, "refs", []string{})
	if err != nil {
		return "", wrongTypeWarning(args["refs"], refs, "refs")
	}

	includeDeps, err := extractOption(args, "includeDeps", false)
	if err != nil {
		return "", wrongTypeWarning(args["includeDeps"], includeDeps, "includeDeps")
	}

	force, err := extractOption(args, "force", false)
	if err != nil {
		return "", wrongTypeWarning(args["force"], force, "force")
	}

	isJSON, err := extractOption(args, "json", false)
	if err != nil {
		return "", wrongTypeWarning(args["json"], isJSON, "json")
	}

	uninstallAll, err := extractOption(args, metadata.ArgAll, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgAll], uninstallAll, metadata.ArgAll)
	}
	if uninstallAll {
		refs = nil
		force = true
	}

	engineOptions, err := createEngineOptions(args)
	if err != nil {
		return "", err
	}

	skipRunningCheck, err := extractOption(args, metadata.ArgSkipRunningCheck, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgSkipRunningCheck], skipRunningCheck, metadata.ArgSkipRunningCheck)
	}

	context.resetCancel()
	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	// Running resolves packages from the active installation. Keep the check and
	// the following uninstall under the same global Core lock so an installation
	// switch cannot make them observe different installations.
	if !skipRunningCheck {
		err = checkRunningBeforeUninstall(context.Running, args)
		if err != nil {
			return "", err
		}
	}

	return context.uninstallRefs(uninstallParams{
		refs:          refs,
		isJSON:        isJSON,
		includeDeps:   includeDeps,
		force:         force,
		engineOptions: engineOptions,
		uninstallAll:  uninstallAll,
	})
}

var fnExecutable = os.Executable

func checkRunningBeforeUninstall(runningFunc func(args Args) ([]metadata.RunningPackage, error), args Args) error {
	running, err := runningFunc(args)
	if err != nil {
		logger.LogError("Warning: encountered error(s) while looking for running processes: %v", err)
	}

	if len(running) > 0 {
		return fmt.Errorf("cannot uninstall package(s) as they are currently in use:\n%s", metadata.FormatRunningPackagesForDisplay(running))
	}

	return nil
}

// partitions a list of refs to the engines that the refs refer to. This uses only local package information to determine which engines
// accept which refs, and refs are not decomposed into more advanced structures. This relies on the caller to pass locals in case the locals
// have already been read for other purposes.
// the returned result indicates the partitioning that worked,
// but also includes issues that should be communicated to the client if 1 or more refs could not be properly handled or did not map to an existing
// package.
func (context *Core) partitionRefsToEngine(refs []string, locals []metadata.LocalPackage) partitioningResult {

	// map locals based on just the id -- we will scan particular versions later based on request.

	idToLocals := make(map[string][]metadata.LocalPackage)
	for _, local := range locals {
		idToLocals[local.Id] = append(idToLocals[local.Id], local)
	}

	// For each ref, map it to an actual locally installed package, if one exists, and pull out the engine
	// responsible for managing it (InstallerType)
	engineToRefs := make(enginesRefMap)

	enginesDir := filepath.Join(context.util.SltDir(), "engines")
	exePath, err := fnExecutable()
	if err != nil {
		exePath = ""
	}
	var issues []error
	// Basic checking -- makes sure no refs are repeated. We do something special for unversioned ids but it ultimately comes down
	// to string identicalness
	alreadyExploredRefs := make(map[string]struct{})
	// Finally, record every explicit version reference made.
	for _, ref := range refs {
		localPkg, err := findLocalPkgForRef(ref, idToLocals)
		if err != nil {
			if isAmbiguousInstallIdentityError(err) {
				issues = append(issues, err)
			} else {
				// doesn't mean other refs are an issue, we just skip this one
				logger.LogError("Error finding local package for %s: %v", ref, err)
			}
			continue
		}
		// Must skip, not just report: falling through would hand the package to the engine
		// and delete it despite the reported issue.
		if isProtectedPackage(*localPkg, exePath, enginesDir) {
			issues = append(issues, fmt.Errorf("can not uninstall system package %s", localPkg.IdVersion()))
			continue
		}
		if err = addEffectiveRef(localPkg, alreadyExploredRefs, ref, engineToRefs); err != nil {
			issues = append(issues, err)
			continue
		}

		//now we need to repeat the above steps for the subpackages
		if len(localPkg.Subpackages) > 0 {
			addSubPackages(localPkg, idToLocals, &issues, alreadyExploredRefs, ref, engineToRefs)
		}
	}

	return partitioningResult{engineToRef: engineToRefs, issues: issues}
}

func addSubPackages(localPkg *metadata.LocalPackage, idToLocals map[string][]metadata.LocalPackage, issues *[]error,
	alreadyExploredRefs map[string]struct{}, ref string, engineToRefs enginesRefMap) {
	for _, subPkg := range localPkg.Subpackages {
		effectiveRef := subPkg.Id + "/" + subPkg.Version
		if _, existsAlready := alreadyExploredRefs[effectiveRef]; existsAlready {
			continue
		}
		if !isSharedSubPkg(localPkg, subPkg, idToLocals) {
			subPkgRef := subPkg.Id + "/" + subPkg.Version
			localSubPkg, err := findLocalPkgForRef(subPkgRef, idToLocals)
			if err != nil {
				// doesn't mean other refs are an issue, we just skip this one
				//*issues = append(*issues, err)
				logger.LogError("Error finding local sub package for %s: %v", ref, err)
				continue
			}
			if err = addEffectiveRef(localSubPkg, alreadyExploredRefs, ref, engineToRefs); err != nil {
				*issues = append(*issues, err)
			}
			if len(localSubPkg.Subpackages) > 0 {
				addSubPackages(localSubPkg, idToLocals, issues, alreadyExploredRefs, ref, engineToRefs)
			}
		} else {
			logger.Log("subPkg %s/%s is shared pkg and cannot be deleted", subPkg.Id, subPkg.Version)
		}
	}
}

// this func checks if given subpkg is used by another installation
// NOTE 1: the check is done within same Group Pkg only.
// NOTE 2: it is assumed the localPkg has the subpakcges (i.e. localPkg is a group pkg)
// NOTE 3: subPkg always has a version
func isSharedSubPkg(localPkg *metadata.LocalPackage, subPkg metadata.LocalSubPackage, idToLocals map[string][]metadata.LocalPackage) bool {
	if groupPkgs, ok := idToLocals[localPkg.Id]; ok {
		//if there is only one group pkg installed - no sharing
		if len(groupPkgs) == 1 {
			return false
		}
		for _, groupPkg := range groupPkgs {
			if localPkg.DeepEqual(groupPkg) {
				continue
			}
			idx := slices.IndexFunc(groupPkg.Subpackages, func(p metadata.LocalSubPackage) bool {
				return subPkg.Equal(p)
			})
			if idx != -1 {
				return true
			}
		}
	}
	return false
}

func addEffectiveRef(localPkg *metadata.LocalPackage, alreadyExploredRefs map[string]struct{}, ref string, engineToRefs enginesRefMap) error {
	// Dedup named CLI requests by install identity (Conan includes @user[/channel]).
	effectiveRef := localPkg.InstallIdentity()

	if _, existsAlready := alreadyExploredRefs[effectiveRef]; existsAlready {
		return errors.New("ref " + ref + " listed multiple times. If this ref appeared without a version, it may be conflicting with versioned refs that happen to also refer to the latest version.")
	}

	alreadyExploredRefs[effectiveRef] = struct{}{}
	engineToRefs[localPkg.InstallerType] = append(engineToRefs[localPkg.InstallerType], effectiveRef)
	return nil
}

// Represents a partionining that either totally or partially succeeded.
type partitioningResult struct {
	engineToRef enginesRefMap
	issues      []error
}

// For a given install-identity ref (id, id/version, or id/version@user[/channel]), finds the
// matching version based on locals data (not remote manifest). Only intended for operations
// operating on local content. The passed slice of packages should be mapped by the package id.
// This will also return the version the ref is referring to. This includes if the ref is not
// referring to a version at all -- this will return the latest installed version.
func findEngineForRefLocal(ref string, idToLocals map[string][]metadata.LocalPackage) (string, semver.Version, error) {
	pkg, err := resolveLocalPkgForRef(ref, idToLocals)
	if err != nil {
		return "", semver.Version{}, err
	}
	ver, err := metadata.PkgSemVer(pkg.Version, pkg.InstallerType)
	if err != nil {
		return "", semver.Version{}, fmt.Errorf(canNotPartitionRefsError, err)
	}
	return pkg.InstallerType, *ver, nil
}

// For a given install-identity ref, finds the local package that matches.
// If the ref has no version, the latest local pkg is returned (errors if that version
// has multiple Conan install identities). id/version alone also errors when multiple
// channels match; use id/version@user[/channel] to select one.
func findLocalPkgForRef(ref string, idToLocals map[string][]metadata.LocalPackage) (*metadata.LocalPackage, error) {
	pkg, err := resolveLocalPkgForRef(ref, idToLocals)
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func resolveLocalPkgForRef(ref string, idToLocals map[string][]metadata.LocalPackage) (metadata.LocalPackage, error) {
	parts, err := metadata.ParseInstallIdentity(ref)
	if err != nil {
		return metadata.LocalPackage{}, fmt.Errorf(canNotPartitionRefsError, err)
	}
	if parts.User != "" && parts.Version == "" {
		return metadata.LocalPackage{}, fmt.Errorf(canNotPartitionRefsError,
			fmt.Errorf("user/channel requires id/version in %q", ref))
	}

	candidates := idToLocals[parts.Id]
	if parts.Version == "" {
		latest, latestVer, err := findLatestPackage(candidates)
		if err != nil {
			return metadata.LocalPackage{}, fmt.Errorf("issues finding latest for %s: %w", parts.Id, err)
		}
		sameVer := localsMatchingSemVer(candidates, latestVer)
		if ambiguous := distinctInstallIdentities(sameVer); len(ambiguous) > 1 {
			return metadata.LocalPackage{}, ambiguousInstallIdentityError(ref, ambiguous)
		}
		return latest, nil
	}

	if parts.User != "" {
		want := parts.String()
		for i := range candidates {
			if candidates[i].InstallIdentity() == want {
				return candidates[i], nil
			}
		}
		return metadata.LocalPackage{}, fmt.Errorf("package %s has no local installation matching %s", parts.Id, want)
	}

	var matches []metadata.LocalPackage
	for _, local := range candidates {
		localVers, err := metadata.PkgSemVer(local.Version, local.InstallerType)
		if err != nil {
			return metadata.LocalPackage{}, fmt.Errorf(canNotPartitionRefsError, err)
		}
		refSemVer, err := metadata.PkgSemVer(parts.Version, local.InstallerType)
		if err != nil {
			continue
		}
		if localVers.Equal(refSemVer) {
			matches = append(matches, local)
		}
	}
	if len(matches) == 0 {
		return metadata.LocalPackage{}, fmt.Errorf("package %s has no local installation of version %s", parts.Id, parts.Version)
	}
	if ambiguous := distinctInstallIdentities(matches); len(ambiguous) > 1 {
		return metadata.LocalPackage{}, ambiguousInstallIdentityError(ref, ambiguous)
	}
	return matches[0], nil
}

func localsMatchingSemVer(locals []metadata.LocalPackage, target semver.Version) []metadata.LocalPackage {
	var out []metadata.LocalPackage
	for _, local := range locals {
		v, err := metadata.PkgSemVer(local.Version, local.InstallerType)
		if err != nil {
			continue
		}
		if v.Equal(&target) {
			out = append(out, local)
		}
	}
	return out
}

func distinctInstallIdentities(pkgs []metadata.LocalPackage) []string {
	seen := make(map[string]struct{}, len(pkgs))
	var out []string
	for _, pkg := range pkgs {
		id := pkg.InstallIdentity()
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func ambiguousInstallIdentityError(ref string, identities []string) error {
	return fmt.Errorf("ambiguous package ref %q matches multiple installs (%s); specify a full install identity (id/version@user[/channel])",
		ref, strings.Join(identities, ", "))
}

func isAmbiguousInstallIdentityError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "ambiguous package ref")
}

// From a given list of packages, finds the latest. For this method to make semantic sense, the passed slice
// of packages should all be for the same id. This method will not do any input checking.
// if the slice contains no elements at all, this returns an error (since there is nothing to find)
// Returns both the latest package, as well as the version it has. If this contains no packages, returns
// en error.
func findLatestPackage(versionedLocals []metadata.LocalPackage) (metadata.LocalPackage, semver.Version, error) {
	if len(versionedLocals) == 0 {
		return metadata.LocalPackage{}, semver.Version{}, errors.New("no packages to search")
	}

	var latest semver.Version
	var latestLocal metadata.LocalPackage
	latestLocal = versionedLocals[0]
	for _, local := range versionedLocals {
		nextVersion, err := metadata.PkgSemVer(local.Version, local.InstallerType)
		if err != nil {
			return metadata.LocalPackage{}, semver.Version{}, fmt.Errorf("%s has unparseable version: %w", local.Id, err)
		}

		// the >= 0 is necessary to set 'latestVersion', since its only in the loop we actually try to parse versions, which in turn
		// verifies if the first element is indeed a proper version, as setting 'latestLocal =versionedLocals[0]' as a default assumed.
		// This ensures that even if we accidentally selected the latest version already as a base case, we always run into this code
		// and set the return version at least once.
		if nextVersion.Compare(&latest) >= 0 {
			latestLocal = local
			latest = *nextVersion
		}
	}

	return latestLocal, latest, nil
}

// normalisePathForCompare makes a package path safe to compare against another path on a
// case-insensitive filesystem: UNC prefix removed, separators and redundant elements cleaned,
// case folded. Paths in local.json may be stored in UNC form, with either separator, and with
// arbitrary drive-letter casing, so raw string comparison is not reliable.
func normalisePathForCompare(path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	return strings.ToLower(filepath.Clean(filepath.FromSlash(removeUncPrefix(path))))
}

// isProtectedPackage reports whether a package must never be removed by uninstall: system
// package types, the running slt executable, and anything installed under sltDir/engines.
// exePath and enginesDir may be empty, in which case that particular check is skipped.
func isProtectedPackage(pkg metadata.LocalPackage, exePath string, enginesDir string) bool {
	if pkg.PackageType == metadata.PackageTypeSystem {
		return true
	}
	pkgPath := normalisePathForCompare(pkg.Path)
	if pkgPath == "" {
		return false
	}
	if exe := normalisePathForCompare(exePath); exe != "" && pkgPath == exe {
		return true
	}
	// Deliberately a substring test rather than a prefix test: this is a safety guard, so an
	// over-broad match (refusing to remove) is preferable to a missed one (removing an engine).
	if dir := normalisePathForCompare(enginesDir); dir != "" && strings.Contains(pkgPath, dir) {
		return true
	}
	return false
}

func (context *Core) prepareUninstallAllPartitions(locals []metadata.LocalPackage) partitioningResult {
	ret := partitioningResult{
		engineToRef: make(enginesRefMap),
	}
	exePath, err := fnExecutable()
	if err != nil {
		return partitioningResult{
			issues: []error{fmt.Errorf("failed to get executable path: %w", err)},
		}
	}
	enginesDir := filepath.Join(context.util.SltDir(), "engines")
	// Build a new slice rather than deleting in place: locals shares its backing array with the
	// caller's package list, which is still used for shortcut removal and metadata sync.
	installable := make([]metadata.LocalPackage, 0, len(locals))
	for _, local := range locals {
		if isProtectedPackage(local, exePath, enginesDir) {
			continue
		}
		installable = append(installable, local)
	}
	locals = installable
	usedRefs := []string{}
	for _, local := range locals {
		ref := local.InstallIdentity()
		if slices.Contains(usedRefs, ref) {
			continue
		}
		usedRefs = append(usedRefs, ref)
		ret.engineToRef[local.InstallerType] = append(ret.engineToRef[local.InstallerType], ref)
		for _, subPkg := range local.Subpackages {
			ref := subPkg.IdVersion()
			if slices.Contains(usedRefs, ref) {
				continue
			}
			usedRefs = append(usedRefs, ref)
			ret.engineToRef[local.InstallerType] = append(ret.engineToRef[local.InstallerType], ref)
		}
	}
	return ret
}

// Uninstalls a given slice of package references.
// refs refers to 'id/version' or 'id'.
// if isJSON is true, the return string should be parsed with a json parser to get a readable
// json structure. Otherwise it is human readable for immediate output.
// When includeDeps is true, this will uninstall every INTERNAL ONLY package that satisifies
// the dependencies of this package so long as no other packages depend on it. In other words,
// it removes now unused packages.
// When force is true, all ref'd packages will be uninstalled even if doing so would
// break an existing dependency.
// Returns the same things that Uninstall should.
// func (context *Core) uninstallRefs(refs []string, isJSON bool, includeDeps bool, force bool, engineOptions enginesapi.EngineOptions) (string, error) {
func (context *Core) uninstallRefs(params uninstallParams) (string, error) {
	// TODO only certain aspects of this method are implemented. First we confirm
	// that we are being asked for something that is supported before continuing.

	// Future MCUDT-36521
	if params.includeDeps {
		return "", fmt.Errorf("unsupported uninstallation request - cannot uninstall dependency tree at this time for %+v", params.refs)
	}

	// Future MCUDT-36522
	if !params.uninstallAll && !params.force {
		return "", fmt.Errorf(
			"unsupported installation request - we can only forcibly remove dependencies without sanity checking for %v. Please use the --force", params.refs)
	}

	locals, err := context.util.ReadLocals()
	if err != nil {
		return "", fmt.Errorf("cannot perform uninstall as locals could not be read: %w", err)
	}

	// Filter out registered packages -- managed by register/unregister cmds
	locals, skippedEditableIds := filterOutEditablePackages(locals)
	if len(skippedEditableIds) > 0 {
		logger.Log("Uninstall::core:: skipping editable packages: %v", skippedEditableIds)
		context.progressInfo.ReportProgess(fmt.Sprintf("Skip %d editable packages", len(skippedEditableIds)))
	}

	params.localPkgs = locals
	var pkgsByEngine partitioningResult
	if params.uninstallAll {
		pkgsByEngine = context.prepareUninstallAllPartitions(locals)
	} else {
		params.localPkgs = locals
		pkgsByEngine = context.partitionRefsToEngine(params.refs, locals)
	}
	params.pkgsByEngine = pkgsByEngine.engineToRef

	var sb strings.Builder
	if len(pkgsByEngine.issues) != 0 {
		sb.WriteString("The following package(s) cannot be uninstalled by the user:\n")
		for _, bad := range pkgsByEngine.issues {
			sb.WriteString(fmt.Sprintln(bad))
		}
	}

	if !params.isUpdate && sb.Len() > 0 {
		sb.WriteString("Abort.")
		return "", errors.New(sb.String())
	}

	return context.doUninstall(params)
}

// returns the same things that Uninstall should.
func (context *Core) doUninstall(params uninstallParams) (string, error) {
	context.progressInfo.ReportProgess("Uninstalling packages...")
	localPkgs := params.localPkgs
	if localPkgs == nil {
		var err error
		localPkgs, err = context.util.ReadLocals()
		if err != nil {
			return "", fmt.Errorf("cannot perform uninstall as locals could not be read: %w", err)
		}
	}

	var uninstallErrors strings.Builder
	uninstallErrors.WriteString(context.preUninstallErrors(params, localPkgs))
	allUninstalledPackages, engineErrors := context.uninstallByEngine(params, localPkgs)
	uninstallErrors.WriteString(engineErrors)
	if err := context.uninstallUpdateFiles(allUninstalledPackages, localPkgs); err != nil {
		return "", err
	}
	return uninstallResult(params.isJSON, allUninstalledPackages, &uninstallErrors)
}

func (context *Core) preUninstallErrors(params uninstallParams, localPkgs []metadata.LocalPackage) string {
	archiveRefs := params.pkgsByEngine[metadata.ArchiveEngine]
	var archivePkgs []metadata.LocalPackage
	var uninstallErrors strings.Builder
	if len(archiveRefs) > 0 {
		located, err := context.doLocate(archiveRefs, localPkgs)
		if err != nil {
			uninstallErrors.WriteString(fmt.Sprintf("%v\n", err))
		} else {
			archivePkgs = onePackagePerRef(archiveRefs, located)
		}
	}
	for _, result := range context.executeHooks(archivePkgs, "preuninstall") {
		if !result.Success {
			uninstallErrors.WriteString(fmt.Sprintf("preuninstall hook failed for %s: %v\n", result.PackageId, result.Error))
		}
	}
	return uninstallErrors.String()
}

func (context *Core) uninstallByEngine(params uninstallParams, localPkgs []metadata.LocalPackage) ([]metadata.LocalPackage, string) {
	allUninstalledPackages := make([]metadata.LocalPackage, 0)
	var uninstallErrors strings.Builder
	for engine, refs := range params.pkgsByEngine {
		uninstalled, errText := context.uninstallEngine(engine, refs, params, localPkgs)
		allUninstalledPackages = append(allUninstalledPackages, uninstalled...)
		uninstallErrors.WriteString(errText)
	}
	return allUninstalledPackages, uninstallErrors.String()
}

func (context *Core) uninstallEngine(engine string, refs []string, params uninstallParams, localPkgs []metadata.LocalPackage) ([]metadata.LocalPackage, string) {
	engineInfo, err := context.engineManager.GetEngines(engine, nil)
	var uninstallErrors strings.Builder
	if err != nil {
		uninstallErrors.WriteString(fmt.Sprintf("%v\n", err))
	}
	if engineInfo == nil {
		return nil, uninstallErrors.String()
	}

	context.progressInfo.ReportProgess("Removing shortcuts...")
	if err := context.shortcutsManager.RemoveAndUpdateShortcuts(refs, localPkgs); err != nil {
		uninstallErrors.WriteString(err.Error())
	}
	if err := context.fileAssocRemoveAndUpdate(refs, localPkgs); err != nil {
		uninstallErrors.WriteString(err.Error() + "\n")
	}

	uninstalled, err := engineInfo[0].API.UninstallPackages(&enginesapi.EngineParams{
		Refs:        refs,
		LocalPkgs:   localPkgs,
		IncludeDeps: params.includeDeps,
		Force:       params.force,
		EngineOps:   &params.engineOptions,
	})
	if err != nil {
		uninstallErrors.WriteString(fmt.Sprintf("issues uninstalling from %s engine: %v\n", engineInfo[0].Name, err))
	}
	for _, pkg := range uninstalled {
		reportedPkg := pkg.Reference
		if reportedPkg == "" {
			reportedPkg = pkg.Id + "/" + pkg.Version
		}
		context.progressInfo.ReportProgess("Uninstalled " + reportedPkg)
	}
	return uninstalled, uninstallErrors.String()
}

func uninstallResult(isJSON bool, allUninstalledPackages []metadata.LocalPackage, uninstallErrors *strings.Builder) (string, error) {
	if isJSON {
		data, err := json.MarshalIndent(allUninstalledPackages, "", "")
		if err != nil {
			uninstallErrors.WriteString((fmt.Sprintf("%s\n", err)))
			return "", errors.New(uninstallErrors.String())
		}
		if uninstallErrors.Len() != 0 {
			return string(data), errors.New(uninstallErrors.String())
		}
		return string(data), nil
	}
	if uninstallErrors.Len() != 0 {
		return "Uninstallation encountered issues uninstalling some packages: " + uninstallErrors.String(), nil
	}
	if len(allUninstalledPackages) == 0 {
		return "Nothing uninstalled", nil
	}
	return "Uninstallation complete", nil
}

// onePackagePerRef returns at most one LocalPackage per ref (latest when ref has no version), using findLocalPkgForRef.
// Ref resolution errors are logged and that ref is skipped.
func onePackagePerRef(refs []string, pkgs []metadata.LocalPackage) []metadata.LocalPackage {
	idToLocals := make(map[string][]metadata.LocalPackage)
	for _, p := range pkgs {
		idToLocals[p.Id] = append(idToLocals[p.Id], p)
	}
	var out []metadata.LocalPackage
	for _, ref := range refs {
		pkg, err := findLocalPkgForRef(ref, idToLocals)
		if err != nil {
			logger.Log("onePackagePerRef: skipping ref %s: %v", ref, err)
			continue
		}
		out = append(out, *pkg)
	}
	return out
}

// RunPreUninstall runs the preuninstall function from apack.json for a specific package
func (context *Core) RunPreUninstall(args Args) (string, error) {
	return context.runHookForPackage(args, "preuninstall")
}

func (context *Core) uninstallUpdateFiles(allUninstalledPackages []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	if len(allUninstalledPackages) > 0 {
		localPkgsAfter, err := context.util.ReadLocals()
		if err != nil {
			return fmt.Errorf("packages removed, but metadata could not be read for update: %w", err)
		}
		for _, localPkg := range localPkgs {
			idx := slices.IndexFunc(localPkgsAfter, func(p metadata.LocalPackage) bool {
				return metadata.SameInstallIdentity(p, localPkg)
			})
			if idx == -1 {
				idxUninstalled := slices.IndexFunc(allUninstalledPackages, func(p metadata.LocalPackage) bool {
					return metadata.SameInstallIdentity(p, localPkg)
				})
				if idxUninstalled == -1 {
					allUninstalledPackages = append(allUninstalledPackages, localPkg)
				}
			}
		}
		//remove the uninstalled packages from the localPkgsAfter list
		removedCount := 0
		localPkgsAfter = slices.DeleteFunc(localPkgsAfter, func(p metadata.LocalPackage) bool {
			idxUninstalled := slices.IndexFunc(allUninstalledPackages, func(uninstalledPkg metadata.LocalPackage) bool {
				return metadata.SameInstallIdentity(uninstalledPkg, p)
			})
			if idxUninstalled != -1 {
				removedCount++
				return true
			}
			return false
		})
		if removedCount > 0 {
			if err := context.util.SaveLocals(localPkgsAfter); err != nil {
				return fmt.Errorf("packages removed, but local metadata was not updated: %w", err)
			}
		}
		var toolsPkgs metadata.ToolsPackagesMap
		if context.syncToolsFn != nil {
			toolsPkgs, err = context.syncToolsFn(nil, allUninstalledPackages)
		} else {
			toolsPkgs, err = context.SyncTools(nil, allUninstalledPackages)
		}
		if err != nil {
			return fmt.Errorf("packages removed, but metadata was not updated: %w", err)
		}
		_, err = context.syncSDKsFn(localPkgsAfter, SimplicitySDKRootID)
		if err != nil {
			return fmt.Errorf("packages removed, but sdks metadata was not updated: %w", err)
		}
		for _, pkg := range allUninstalledPackages {
			if pkg.PackageType == metadata.PackageTypeApack || pkg.PackageType == metadata.PackageTypeTools {
				if _, err := context.apack.CreateApackRegistry(toolsPkgs); err != nil {
					return fmt.Errorf("packages removed, apack registry was not updated: %w", err)
				}
				break
			}
		}
	}
	return nil
}

/*
Filter out registered packages from the local packages list. Registered
packages are managed by the register/unregister commands and should not
be removed by uninstall. Returns the filtered locals and a list of
skipped registered package identifiers.

@param locals - the full list of local packages from local.json
@return the filtered list of non-registered local packages and a string
slice of skipped registered package id/version identifiers
*/
func filterOutEditablePackages(locals []metadata.LocalPackage) ([]metadata.LocalPackage, []string) {
	var filtered []metadata.LocalPackage
	var skippedEditableIds []string
	for _, local := range locals {
		if local.Editable {
			skippedEditableIds = append(skippedEditableIds, local.IdVersion())
		} else {
			filtered = append(filtered, local)
		}
	}
	return filtered, skippedEditableIds
}
