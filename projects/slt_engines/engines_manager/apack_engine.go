/*******************************************************************************
 * @file
 * @brief Execution and progress monitoring of apack-based installer engines.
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

//Package enginesmanager implementation
package enginesmanager

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"sync/atomic"

	"path/filepath"
	"strings"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/apack"
	"slt/slt_libs/engine_data"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
)

const progressPrefix = "Progress::"
const progressStatus = "Progress::Status::"
const progressStatusSuccess = "Progress::Status::Success::"
const progressStatusFail = "Progress::Status::Fail::"
const downloadComplete = "Download Complete"
const conanUninstallReportSuccess = "Success: Removed "
const conanUninstallReportFailure = "Failure: Failed to remove "
const sltConanHomeEnvVar = "SLT_CONAN_HOME"

var isUnitTestEnvironment bool

type apackEngine struct {
	name  string
	apack apack.ApackAPI
	util  util.UtilAPI

	progressInfo *metadata.ProgressInfo
	isCancelled  atomic.Bool
}

func newApackEngine(s string) enginesapi.EngineAPI {
	return &apackEngine{
		name:  s,
		apack: apack.NewApackAPI(),
		util:  util.NewUtilAPI(),
	}
}

func newApackEngineExt(s string, apiApack apack.ApackAPI, apiUtil util.UtilAPI) enginesapi.EngineAPI {
	return &apackEngine{
		name:  s,
		apack: apiApack,
		util:  apiUtil,
	}
}

// runEngine applies engine-specific child-process settings before dispatching
// through the generic apack executor.
func (context *apackEngine) runEngine(functionName string, params *metadata.ApackParams) (*metadata.ApackExecutionResults, error) {
	return context.apack.RunEngine(context.name, functionName, context.engineParams(params))
}

func (context *apackEngine) engineParams(params *metadata.ApackParams) *metadata.ApackParams {
	if context.name != metadata.ConanEngine {
		return params
	}

	engineParams := metadata.ApackParams{}
	if params != nil {
		engineParams = *params
	}
	engineParams.EnvVars = setEnvironmentVariable(
		engineParams.EnvVars,
		sltConanHomeEnvVar,
		filepath.Join(context.util.SltDir(), "installs", "conan"),
	)
	return &engineParams
}

func setEnvironmentVariable(envVars []string, name string, value string) []string {
	updatedEnvVars := make([]string, 0, len(envVars)+1)
	for _, envVar := range envVars {
		envName, _, _ := strings.Cut(envVar, "=")
		if strings.EqualFold(envName, name) {
			continue
		}
		updatedEnvVars = append(updatedEnvVars, envVar)
	}
	return append(updatedEnvVars, name+"="+value)
}

// progress reporting
// This will be called with output from the engine. This function interprets the strings to determine what
// kind of progress is being reported, reformatting it as necessary.
// For proper string interpretation, the specific pieces this looks at must be in English.
func (context *apackEngine) makeProgress(s string, state *progressMonitor) {
	if strings.HasPrefix(s, progressStatus) {
		if strings.HasPrefix(s, progressStatusSuccess) || strings.HasPrefix(s, progressStatusFail) {
			//example progress::status::pkgA - work on pkgA completed; it can be success or failure, does not matter here
			//we just need to send notification on UI to update percentages info
			s = strings.Replace(s, progressStatusSuccess, "", 1)
			s = strings.Replace(s, progressStatusFail, "", 1)
			idVer := strings.Split(s, "/")
			if context.progressInfo != nil {
				if len(idVer) == 2 {
					context.progressInfo.UpdateProgress(idVer[0], idVer[1])
				} else {
					context.progressInfo.UpdateProgress(s, "")
				}
			}
		}
		//some additional statuses processing goes here - if any
	} else if strings.HasPrefix(s, progressPrefix) {
		s = strings.Replace(s, progressPrefix, "", 1)

		// for download progress, we do something special (MCUDT-36325) and inject carriage return ANSI
		// code to avoid a long line of 'downloaded x% of <package>' when printing to a console. Such strings
		// will look like
		// Progress::<package>/<version>@<vendor>: Downloaded <size> <0-100>% <package_file_name>
		// example
		// Progress::simplicity-sdk/2024.12.0@silabs: Downloaded 32.2MB 7% conan_package.tgz
		if state.isOverwrite {
			// check to see if we escape overwriting, and if so report the download is complete first
			// note -- sometimes we will get a 'downloaded 99%' and then a completely different followup. It is
			// not enough to check for a download complete message. We MUST check for the absence of a 'Downloaded' message.
			if isADownloadProgress(s) {
				state.overwriteLength = context.doProgressPrintOverwrite(s, false)
			} else {
				// Just printing 'Download Complete' is not enough to clear the current line
				clear := ""
				whitespace := state.overwriteLength - len(downloadComplete)
				if whitespace > 0 {
					clear = strings.Repeat(" ", whitespace)
				}
				context.doProgressPrintOverwrite(fmt.Sprintf("%s%s", downloadComplete, clear), true)
				context.doProgressPrint(fmt.Sprintf("%s\n", s))
				state.isOverwrite = false
			}
		} else {
			if isADownloadProgress(s) {
				// Already a new line, safe to use overwrite method.
				state.overwriteLength = context.doProgressPrintOverwrite(s, false)
				state.isOverwrite = true
			} else {
				// base case
				context.doProgressPrint(fmt.Sprintf("%s\n", s))
			}
		}
	}

	// implicit: Progress::Done is ignored as it likely contains JSON for core intepretation, and is not intended to be shown
	// to audiences.
}

// stateful structure allowing the 'makeProgress' function to have state. There are different ways we can detect, based on
// conan's return data, that a download is complete or not, which flips between overwrite mode (for download progress) and
// newline mode (for all standard output)
type progressMonitor struct {
	// core progress function
	doProgress func(s string)
	// true when in overwrite mode (download % reporting), false otherwise
	isOverwrite bool
	// The last string length of something written in overwrite mode. Intended to allow line clearing. This allows
	// line clearing without requiring the destination support VT100 escape codes.
	overwriteLength int
}

// returns a new monitor state whose function delegates to the main progress function automatically
// passing the created state object.
func (context *apackEngine) newMakeProgressState() *progressMonitor {
	monitor := progressMonitor{
		doProgress:      nil,
		isOverwrite:     false,
		overwriteLength: 0,
	}

	monitor.doProgress = func(s string) {
		context.makeProgress(s, &monitor)
	}

	return &monitor
}

// determine if a given progress string represents a midpoint in a download of something, which typically is progress
// that need not be constantly repeated.
// Limitation: this currently only works with English.
func isADownloadProgress(s string) bool {
	return strings.Contains(s, "Downloaded") && strings.Contains(s, "%")
}

// forwards a string to be printed to a defined line consumer, or if none is defined to standard output.
func (context *apackEngine) doProgressPrint(s string) {
	if context.progressInfo != nil {
		context.progressInfo.ReportProgess(s)
	} else {
		fmt.Print(s)
	}
}

// Print out progress to the line consumer or standard output, overwriting the last printed line.
// if 'final' is true, a newline is inserted. Otherwise the 'cursor' is kept at the end of the current line
// for the next '\r' ANSI code.
// Finally, this function is used under the assumption that it is called repeatedly with a string that may increase in
// length but never decrease -- we do not use VT100 escape codes as we cannot rely on them being as supported as \r.
// Returns: length of the string printed
func (context *apackEngine) doProgressPrintOverwrite(s string, final bool) int {
	newlineOrBust := ""
	if final {
		newlineOrBust = "\n"
	}
	printThis := fmt.Sprintf("\r%s%s", s, newlineOrBust)
	if context.progressInfo != nil {
		context.progressInfo.ReportProgess(printThis)
	} else {
		fmt.Print(printThis)
	}
	// eliminate \r (always there) and \n (sometimes there) from total. Those are not overwritten.
	baseLength := len(printThis) - 1
	if final {
		baseLength--
	}
	return baseLength
}

func (context *apackEngine) Remotes() ([]string, error) {
	progressState := context.newMakeProgressState()
	res, err := context.runEngine("remotelist", &metadata.ApackParams{
		Consumer: progressState.doProgress,
	})
	if err = prepareError(context.name, "engine remotes", err, res); err != nil {
		return nil, err
	}

	var remotes []metadata.Remote
	err = json.Unmarshal([]byte(res.Stdout), &remotes)
	if err != nil || res.Stderr != "" {
		return nil, fmt.Errorf("%s apack engine remotes error: %w", context.name, err)
	}
	ret := []string{}
	for _, remote := range remotes {
		if remote.Enabled {
			ret = append(ret, remote.Url)
		}
	}
	return ret, nil
}

func (context *apackEngine) List(ids []string, remoteFiles ...[]string) ([]metadata.Package, error) {
	var packages []metadata.Package

	var argsMap = metadata.ApackArgsMap{}
	argsMap["osarch"] = "true"
	argsMap["release-notes"] = "true"
	argsMap["props"] = "true"
	// Stub: pass release-stream so conan_engine list can populate sltPropertyMap.releaseStream.
	// Replace with real channel-driven behavior when Conan remotes expose streams.
	argsMap["release-stream"] = "true"
	if ids != nil {
		argsMap["id"] = strings.Join(ids, ";")
	} else {
		argsMap["id"] = "*"
	}
	mode, _ := context.util.GetConfigVal("mode")
	if mode != "develop" {
		argsMap["allpkgs"] = "true"
	}
	if files := firstRemoteFiles(remoteFiles); len(files) > 0 {
		argsMap["remoteFiles"] = files
	}

	progressState := context.newMakeProgressState()
	res, err := context.runEngine("list", &metadata.ApackParams{
		ArgsMap:  argsMap,
		Consumer: progressState.doProgress,
	})
	if err = prepareError(context.name, "engine list", err, res); err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(res.Stdout), &packages); err != nil {
		return nil, fmt.Errorf("`list` apack response `%s` parsing error: %w", res.Stdout, err)
	}
	return packages, nil
}

// GetInstalledPackages returns the latest SLT-installed package per id for this
// engine from local.json (same source as `slt locate`). Conan local cache is
// intentionally not used: cache entries from dependency resolution / downloads
// are not SLT installs and would falsely appear as "unchanged" in dry-run.
func (context *apackEngine) GetInstalledPackages() ([]metadata.LocalPackage, error) {
	localPkgs, err := context.util.ReadLocals()
	if err != nil {
		return nil, fmt.Errorf("%s: GetInstalledPackages: %w", context.name, err)
	}

	enginePkgs := make([]metadata.LocalPackage, 0, len(localPkgs))
	for _, pkg := range localPkgs {
		if pkg.PackageType == metadata.PackageTypeSystem {
			continue
		}
		if pkg.InstallerType != context.name {
			continue
		}
		enginePkgs = append(enginePkgs, pkg)
	}

	return latestLocalPackagesPerID(enginePkgs, context.name)
}

func latestLocalPackagesPerID(pkgs []metadata.LocalPackage, engineName string) ([]metadata.LocalPackage, error) {
	if len(pkgs) == 0 {
		return []metadata.LocalPackage{}, nil
	}

	sorted := append([]metadata.LocalPackage{}, pkgs...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Id == sorted[j].Id {
			return sorted[i].Version < sorted[j].Version
		}
		return sorted[i].Id < sorted[j].Id
	})

	ret := make([]metadata.LocalPackage, 0, len(sorted))
	var best *metadata.LocalPackage
	for i := range sorted {
		cur := &sorted[i]
		if best == nil {
			best = cur
			continue
		}
		if cur.Id != best.Id {
			ret = append(ret, *best)
			best = cur
			continue
		}
		bestVer, err := metadata.PkgSemVer(best.Version, best.InstallerType)
		if err != nil {
			return nil, fmt.Errorf("%s: GetInstalledPackages: error getting version for %s, version: %s; %w", engineName, best.Id, best.Version, err)
		}
		curVer, err := metadata.PkgSemVer(cur.Version, cur.InstallerType)
		if err != nil {
			return nil, fmt.Errorf("%s: GetInstalledPackages: error getting version for %s, version: %s; %w", engineName, cur.Id, cur.Version, err)
		}
		if curVer.Compare(bestVer) > 0 {
			best = cur
		}
	}
	if best != nil {
		ret = append(ret, *best)
	}
	return ret, nil
}

func prepareError(name string, text string, err error, res *metadata.ApackExecutionResults) error {
	if err != nil && res != nil && res.Stderr != "" {
		return fmt.Errorf("%s %s %w\ndetails: %s", name, text, err, res.Stderr)
	} else if err != nil {
		return fmt.Errorf("%s %s %w", name, text, err)
	} else if res != nil && res.Stderr != "" {
		return fmt.Errorf("%s %s\ndetails: %s", name, text, res.Stderr)
	}
	return nil
}

// uncEnvVars returns the engine environment that makes reported package paths honour the
// 'useUnc' setting. Every engine command that reports installed package paths must pass this,
// otherwise the engine derives its home directory without the UNC prefix and the paths it
// returns disagree with the ones recorded by install.
func uncEnvVars() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	val, err := util.NewUtilAPI().GetConfigVal("useUnc")
	if err != nil || val != "true" {
		return nil
	}
	return []string{`SLT_UNC=1`}
}

// GetDependenciesFlat func
func (context *apackEngine) GetDependencies(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
	var refs strings.Builder

	localPkgs := params.LocalPkgs
	var localPkgsChan <-chan util.AsyncResult
	if localPkgs == nil {
		localPkgsChan = util.RunAsync(func() ([]metadata.LocalPackage, error) {
			return context.util.ReadLocals()
		}, isUnitTestEnvironment)
	} else {
		localPkgsChan = nil
	}

	relStream := engineReleaseStream(params.EngineOps)
	removeReleaseStream(params.EngineOps)
	streamAwareIndex := engine_data.BuildStreamAwareIndex(streamAwareManifestForIndex(params))
	for i := range params.RecipePkgs {
		pkg := &params.RecipePkgs[i]
		if relStream != "" {
			engine_data.ResolveRecipePackageReleaseStream(pkg, streamAwareIndex, relStream)
		}
		ref := engine_data.CreateEngineReference(context.name, *pkg)
		if ref == "" {
			logger.Log("GetDependencies: skipping recipe package with empty ref (id=%q ref=%q)", pkg.Id, pkg.Reference)
			continue
		}
		if len(refs.String()) > 0 {
			refs.WriteString(";")
		}
		refs.WriteString(ref)
	}
	argsMap := metadata.ApackArgsMap{
		"showprogress": "true",
		"pretty-print": "true",
	}
	if len(refs.String()) > 0 {
		argsMap["ref"] = refs.String()
	}
	if params.ConfDir != "" {
		argsMap["conf"] = filepath.FromSlash(params.ConfDir)
	}
	if len(params.RemoteFiles) > 0 && !hasEngineRemotesOverride(params.EngineOps, context.name) {
		argsMap["remoteFiles"] = params.RemoteFiles
	}

	// MCUDT-36750 propagate additional engine options
	if params.EngineOps != nil {
		for option, value := range params.EngineOps.EngineOptionsToCmdMapping("|", context.name) {
			// "deps" is applied separately with ';' (see applyEngineDepsOption).
			if option == "deps" {
				continue
			}
			argsMap[option] = value
		}
		applyEngineDepsOption(argsMap, params.EngineOps, context.name)
	}

	if len(params.Settings) > 0 {
		argsMap["compiler"] = params.Settings
	}

	progressState := context.newMakeProgressState()

	if context.isCancelled.Load() {
		return nil, metadata.ErrCancelled
	}
	res, err := context.runEngine("dependencies", &metadata.ApackParams{
		ArgsMap:  argsMap,
		EnvVars:  uncEnvVars(),
		Consumer: progressState.doProgress})
	if res != nil {
		logger.Log("apack dependencies result: %s", res.Stdout)
	}
	if err != nil {
		logger.LogError("apack dependencies error: %v", err)
	}
	logger.Log("isCancelled: %v", context.isCancelled.Load())
	if context.isCancelled.Load() {
		return nil, metadata.ErrCancelled
	}

	if err = prepareError(context.name, "engine dependencies", err, res); err != nil {
		return nil, err
	}
	jsonStr := getResult(res.Stdout)

	var deps []metadata.Dependency
	if err = json.Unmarshal([]byte(jsonStr), &deps); err != nil {
		return nil, fmt.Errorf("`dependencies` apack response `%s` parsing error: %w", jsonStr, err)
	}

	if localPkgsChan != nil {
		var errChan error
		localPkgs, errChan = util.ExtractAsyncData[[]metadata.LocalPackage](<-localPkgsChan, "ReadLocals")
		if errChan != nil {
			logger.LogError("Error extracting local packages: %v", errChan)
		}
	}
	context.util.UpdateDependenciesWithLocalPkgs(deps, localPkgs)

	return deps, nil
}

// getResult extracts the JSON portion of an engine response by stripping every
// "Progress::*" line and returning the substring starting at the first '[' or '{'.
//
// Engine subprocesses emit progress events on the same stream as their JSON
// payload. Because the engine merges its own stdout and stderr (see
// slt_engines/conan_engine/cmd/dependencies.go), additional "Progress::*" lines
// can race past the previously-used "Progress::DONE" sentinel and land between
// it and the JSON payload (notably "Progress::Writing Slconf" on loaded CI
// runners). Stripping all "Progress::*" lines makes the parser tolerant of any
// such ordering, current or future.
func getResult(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), progressPrefix) {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	out := strings.TrimSpace(b.String())
	if i := strings.IndexAny(out, "[{"); i >= 0 {
		return out[i:]
	}
	return out
}

// searchByRef returns the best matching manifest package for an installed
// package reference.
//
// The query and each non-empty manifest ref are parsed with
// metadata.ParseInstallIdentity, which removes Conan recipe revisions and SLT
// flags. Revisions are ignored. Candidate rows must have exactly the same
// Package.Id and Package.Version as the query. A manifest row without a ref
// is treated as having empty user and channel fields; older Conan rows should
// have been enriched with Package.FillMissingConanReference before lookup.
//
// User and channel are matched independently. Equal values (including two
// empty values) are compatible and score 2. An empty query field matches any
// row field and scores 1 when the row field is non-empty. An empty row field
// matches any query field and scores 0 when the query field is non-empty.
// Different non-empty values are incompatible. The compatible row with the
// highest total score is returned; equal scores keep the first row in manifest
// order. This makes an explicitly requested channel outrank an unchanneled
// fallback, while bare queries remain ambiguous by design.
func searchByRef(manifest []metadata.Package, ref string) (metadata.Package, error) {
	query, err := metadata.ParseInstallIdentity(ref)
	if err != nil {
		return metadata.Package{}, err
	}

	bestScore := -1
	bestIndex := -1
	for i, pkg := range manifest {
		if pkg.Id != query.Id || pkg.Version != query.Version {
			continue
		}

		row := metadata.InstallIdentityParts{Id: pkg.Id, Version: pkg.Version}
		if strings.TrimSpace(pkg.Reference) != "" {
			row, err = metadata.ParseInstallIdentity(pkg.Reference)
			if err != nil {
				continue
			}
		}

		score := 0
		compatible := true
		for _, fields := range [][2]string{{query.User, row.User}, {query.Channel, row.Channel}} {
			queryValue, rowValue := fields[0], fields[1]
			switch {
			case queryValue == rowValue:
				score += 2
			case queryValue == "":
				score++
			case rowValue == "":
				// A missing manifest field is compatible, but receives no points.
			default:
				compatible = false
			}
		}
		if compatible && score > bestScore {
			bestScore = score
			bestIndex = i
		}
	}
	if bestIndex < 0 {
		return metadata.Package{}, fmt.Errorf("manifest package matching reference %q not found", ref)
	}
	return manifest[bestIndex], nil
}

func (context *apackEngine) InstallPackages(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
	removeReleaseStream(params.EngineOps)

	var argsMap = metadata.ApackArgsMap{
		"showprogress": "true",
		"pretty-print": "true",
	}
	if context.name == metadata.ConanEngine {
		argsMap["ref"] = strings.Join(params.Refs, ";")
	} else {
		argsMap["id"] = strings.Join(params.Refs, ";")
	}

	if params.ConfDir != "" {
		argsMap["conf"] = filepath.FromSlash(params.ConfDir)
	}
	if len(params.RemoteFiles) > 0 && !hasEngineRemotesOverride(params.EngineOps, context.name) {
		argsMap["remoteFiles"] = params.RemoteFiles
	}

	// MCUDT-36750 pass through all engine options we have been given in case the given engine can
	// handle them
	if params.EngineOps != nil {
		additionalOptions := params.EngineOps.EngineOptionsToCmdMapping("|", context.name)
		for option, value := range additionalOptions {
			argsMap[option] = value
		}
	}
	if len(params.Settings) > 0 {
		argsMap["compiler"] = params.Settings
	}
	ignoreCheckUpdateForInstall, _ := context.util.GetConfigVal("ignoreCheckUpdateForInstall")
	if ignoreCheckUpdateForInstall == "true" {
		logger.Log("ignoreCheckUpdateForInstall is enabled, deleting update option from argsMap")
		delete(argsMap, enginesapi.EngineOptionsUpdate)
	}

	localPkgs := make([]metadata.LocalPackage, 0)
	progressState := context.newMakeProgressState()

	if context.isCancelled.Load() {
		return nil, metadata.ErrCancelled
	}
	res, err := context.runEngine("install", &metadata.ApackParams{
		ArgsMap:  argsMap,
		EnvVars:  uncEnvVars(),
		Consumer: progressState.doProgress})
	if res != nil {
		logger.Log("apack install result: %s", res.Stdout)
	}
	if err != nil {
		logger.LogError("apack install error: %v", err)
	}
	logger.Log("InstallPackages: isCancelled: %v", context.isCancelled.Load())

	err = prepareError(context.name, "engine install", err, res)

	if res != nil && len(res.Stdout) > 0 {
		jsonStr := getResult(res.Stdout)
		if len(jsonStr) > 0 {
			if errJSON := json.Unmarshal([]byte(jsonStr), &localPkgs); errJSON != nil {
				return nil, fmt.Errorf("`install` apack response `%s` parsing error: %w", jsonStr, errJSON)
			}
			for idx := range localPkgs {
				//in case if unc is enabed but output shall be in standard way - convert from UNC
				localPkgs[idx].InstallerType = context.name
				var manifestPkg metadata.Package
				var err error
				if context.name == metadata.ConanEngine && strings.TrimSpace(localPkgs[idx].Reference) != "" {
					manifestPkg, err = searchByRef(params.Manifest, localPkgs[idx].Reference)
				} else {
					manifestPkg, err = metadata.SearchManifestPackage(params.Manifest, localPkgs[idx].Id, localPkgs[idx].Version, false)
				}
				if err == nil {
					localPkgs[idx].Label = manifestPkg.Label
					localPkgs[idx].Description = manifestPkg.Description
					localPkgs[idx].SltPropertyMap = manifestPkg.SltPropertyMap
					localPkgs[idx].CompatibleVersion = manifestPkg.CompatibleVersion
					localPkgs[idx].SubPackage = manifestPkg.SubPackage
					localPkgs[idx].Hidden = manifestPkg.Hidden
				}
			}
			return localPkgs, err
		}
	}
	return nil, err
}

func (context *apackEngine) UninstallPackages(params *enginesapi.EngineParams) ([]metadata.LocalPackage, error) {
	// Future MCUDT-36521
	if params.IncludeDeps {
		return nil, fmt.Errorf("unsupported apack uninstallation request - cannot uninstall dependency tree at this time for %+v", params.Refs)
	}

	if !params.Force {
		// Future MCUDT-36522
		return nil, fmt.Errorf("unsupported apack installation request - we can only forcibly remove dependencies without sanity checking for %v. Please use the --force", params.Refs)
	}

	// Apacks uninstallation are default-defined to be 'remove this, no questions asked, and nothing else'. By contract,
	// we will only uninstall precisely what this function asks to uninstall, giving full dependency checking control to here.
	// For now, checks above ensure we only allow the one supported operation, which is the default uninstall operation for apacks anyway.
	argsMap := metadata.ApackArgsMap{
		"id": strings.Join(params.Refs, ";"),
	}

	// Actually run uninstallation
	progressState := context.newMakeProgressState()
	res, err := context.runEngine("uninstall", &metadata.ApackParams{
		ArgsMap:  argsMap,
		Consumer: progressState.doProgress})
	err = prepareError(context.name, "engine uninstall", err, res)
	if err != nil {
		return nil, err
	}

	// Examine command results. Uninstall's return result mirrors that of install,
	// For conan it won't be json, but for other apacks we should assume it will be.
	potentialSuccessResults := getResult(res.Stdout)
	uninstalledPkgs := make([]metadata.LocalPackage, 0)

	if err = json.Unmarshal([]byte(potentialSuccessResults), &uninstalledPkgs); err != nil {
		return nil, fmt.Errorf("`uninstall` apack response `%s` json parsing error: %w", potentialSuccessResults, err)
	}

	return uninstalledPkgs, nil
}

// Parses a conan full string (must be a COMPLETE reference!) of the form
// <name>/<version>@<vendor>/<channel>[#hash]
// into a local package. The hash may be omitted.
func parseConanRefIntoLocalPackage(conanRef string) (metadata.LocalPackage, error) {
	workingString := conanRef
	// <name>/...
	name, workingString, found := strings.Cut(workingString, "/")
	if !found {
		return metadata.LocalPackage{}, fmt.Errorf("could not parse conan package ref -- no name %s", conanRef)
	}

	// <version>@....
	version, _, found := strings.Cut(workingString, "@")
	if !found {
		return metadata.LocalPackage{}, fmt.Errorf("could not parse conan package ref -- no version %s", conanRef)
	}

	// vendor and channel are not currently relevant to constructing the local package data. We now
	// have what we need.
	return metadata.LocalPackage{
		Package: metadata.Package{
			Id:            name,
			Version:       version,
			InstallerType: "conan",
			Reference:     conanRef,
		},
	}, nil
}

func (context *apackEngine) Version() (string, error) {
	res, err := context.runEngine("version", nil)
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

// SetProgressInfo func
func (context *apackEngine) SetProgressInfo(pi *metadata.ProgressInfo) {
	context.progressInfo = pi
}

func (context *apackEngine) Cancel(userConsole bool) error {
	//mutex not needed here - managed by core
	logger.Log("apackEngine cancel is received")
	context.isCancelled.Store(true)
	//in case if ctrl+c is pressed by the user via console - no needs to send signal to apack:
	// the signal will be delivered by OS itself, to all child processes
	if !userConsole {
		return context.apack.Cancel()
	}
	return nil
}

func (context *apackEngine) ResetCancel() {
	//mutex not needed here - managed by core
	context.isCancelled.Store(false)
}

func (context *apackEngine) DownloadMetadata(refs []string, metadataFilename string, engineOps enginesapi.EngineOptions, remoteFiles ...[]string) (map[string]string, error) {
	progressState := context.newMakeProgressState()
	argsMap := metadata.ApackArgsMap{
		"ref":          strings.Join(refs, ";"),
		"metadata":     metadataFilename,
		"showprogress": "true",
	}
	if files := firstRemoteFiles(remoteFiles); len(files) > 0 && !hasEngineRemotesOverride(&engineOps, context.name) {
		argsMap["remoteFiles"] = files
	}
	additionalOptions := engineOps.EngineOptionsToCmdMapping("|", context.name)
	for option, value := range additionalOptions {
		argsMap[option] = value
	}

	if context.isCancelled.Load() {
		return nil, metadata.ErrCancelled
	}

	res, err := context.runEngine("download", &metadata.ApackParams{
		ArgsMap:  argsMap,
		EnvVars:  uncEnvVars(),
		Consumer: progressState.doProgress})
	if res != nil {
		logger.Log("apack DownloadMetadata result: %s", res.Stdout)
	}
	if err != nil {
		logger.LogError("apack DownloadMetadata error: %v", err)
	}
	logger.Log("DownloadMetadata: apack isCancelled: %v", context.isCancelled.Load())

	err = prepareError(context.name, "engine DownloadMetadata", err, res)
	if err != nil {
		return nil, err
	}

	ret := ""
	if res != nil {
		ret = getResult(res.Stdout)
	}
	var out map[string]string
	if unmarshalErr := json.Unmarshal([]byte(ret), &out); unmarshalErr != nil {
		return nil, fmt.Errorf("failed to parse download metadata result: %w", unmarshalErr)
	}
	return out, nil
}

/*
Perform engine initialization to setup engine environment, e.g. install conan config files,
for executing its commands
@return on success, string with stdout from initialize cmd output and nil for error; on failure,
empty string for output and error with cause of failure
*/
func (context *apackEngine) Initialize() (string, error) {
	// setup args
	var argsMap = metadata.ApackArgsMap{}
	if context.name == metadata.ConanEngine {
		argsMap["silent"] = "true"
	}

	// execute command
	res, err := context.runEngine("initialize", &metadata.ApackParams{
		ArgsMap: argsMap})

	// provide results
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

/*
Add local package without installing it from remote

@return on success, array of registered packages and nil for error; on failure,
pointer to empty slice and error with cause
*/
func (context *apackEngine) EditableAdd(id, path string) ([]metadata.LocalPackage, error) {
	logger.Log("Apack Engine::EditableAdd:: arguments - engine: '%s' / ID: '%s' / Path: '%s'", context.name, id, path)

	if len(id) == 0 || len(path) == 0 {
		return []metadata.LocalPackage{}, fmt.Errorf("no package ID or path supplied")
	}
	// prepare arguments
	progressState := context.newMakeProgressState()
	var argsMap = metadata.ApackArgsMap{}
	argsMap["id"] = id
	argsMap["path"] = path
	if context.name == metadata.ConanEngine {
		argsMap["showprogress"] = true
	}

	// execute command
	logger.Log("Apack Engine::EditableAdd:: execute '%v' engine editableAdd command with ID '%v' / Path '%v'", context.name, id, path)
	res, err := context.runEngine("editableAdd", &metadata.ApackParams{
		ArgsMap:  argsMap,
		Consumer: progressState.doProgress,
	})

	logger.Log("Apack Engine::EditableAdd:: '%v' engine results.\nOutput: '%+v' / Error: %v", context.name, res, err)
	localPkgs := []metadata.LocalPackage{}
	if err != nil {
		return localPkgs, err
	}
	cmdName := "EditableAdd"
	//if res != nil {
	if res != nil && len(res.Stderr) > 0 {
		logger.Log("Apack Engine::EditableAdd:: report stderr %s results:\n%s", context.name, res.Stderr)
		if strings.Contains(strings.ToLower(res.Stderr), "already exists") {
			logger.Log("Apack Engine::EditableAdd:: package already registered")
			registeredExistingPkgs, processErr := processEditableResults(res.Stderr, cmdName, context.name)
			if processErr != nil {
				return localPkgs, processErr
			}
			return registeredExistingPkgs, nil
		}
		return localPkgs, fmt.Errorf("%s command failed to add package. %s", cmdName, res.Stderr)
	}
	if res != nil && len(res.Stdout) > 0 {
		logger.Log("Apack Engine::EditableAdd:: process stdout results::%s", res.Stdout)
		registeredPkgs, processErr := processEditableResults(res.Stdout, cmdName, context.name)
		if processErr != nil {
			return localPkgs, processErr
		}

		logger.Log("Apack Engine::EditableAdd:: return package results: '%+v'", registeredPkgs)
		return registeredPkgs, nil
	}

	if res != nil && len(res.Stdout) == 0 && len(res.Stderr) == 0 {
		logger.Log("Apack Engine::EditableAdd:: empty stdout and stderr results")
		return []metadata.LocalPackage{}, fmt.Errorf("%s command result is unknown. Reason: empty stdout & stderr responses", cmdName)
	}
	//}
	logger.Log("Apack Engine::EditableAdd:: results are nil")
	return []metadata.LocalPackage{}, fmt.Errorf("%s command response was nil", cmdName)
}

/*
Remove local package not installed from remote.

@return on success, array of removed packages and nil for error; on failure,
empty array and error with cause
*/
func (context *apackEngine) EditableRemove(id string) ([]metadata.LocalPackage, error) {
	logger.Log("Apack Engine::EditableRemove:: arguments - engine: '%s' / id: '%s'", context.name, id)

	if len(id) == 0 {
		return []metadata.LocalPackage{}, fmt.Errorf("no package ID supplied")
	}

	// inputs
	progressState := context.newMakeProgressState()
	var argsMap = metadata.ApackArgsMap{}
	argsMap["id"] = id
	argsMap["showprogress"] = true

	// execute command
	logger.Log("Apack Engine::EditableRemove:: execute editableRemove command using '%v' engine with ID '%v'", context.name, id)
	res, err := context.runEngine("editableRemove", &metadata.ApackParams{
		ArgsMap:  argsMap,
		Consumer: progressState.doProgress,
	})

	if err != nil {
		logger.LogError("Apack Engine::EditableRemove:: failed to execute EditableRemove command. Cause: %w", err)
		return []metadata.LocalPackage{}, err
	}
	cmdName := "EditableRemove"
	if res != nil && len(res.Stderr) > 0 {
		errMsg := fmt.Sprintf("failed to remove package. Cause: %s", res.Stderr)
		logger.LogError("Apack Engine::EditableRemove:: %s", res.Stderr)
		return []metadata.LocalPackage{}, errors.New(errMsg)
	}

	if res != nil && len(res.Stdout) > 0 {
		unregisteredPkgs, processError := processEditableResults(res.Stdout, cmdName, context.name)
		if processError != nil {
			errMsg := fmt.Sprintf("failed to process results. Cause: %s", processError.Error())
			logger.LogError("Apack Engine::EditableRemove:: %s", errMsg)
			return []metadata.LocalPackage{}, errors.New(errMsg)

		}
		return unregisteredPkgs, nil

	}
	if res != nil && len(res.Stdout) == 0 && len(res.Stderr) == 0 {
		errMsg := fmt.Sprintf("%s command result is unknown. Reason: empty stdout & stderr responses", cmdName)
		logger.LogError("Apack Engine::EditableRemove:: %s", errMsg)
		return []metadata.LocalPackage{}, errors.New(errMsg)
	}

	logger.LogError("Apack Engine::EditableRemove:: command response was nil")
	return []metadata.LocalPackage{}, fmt.Errorf("%s command response was nil", cmdName)
}

/*
Process EditableAdd/EditableRemove results

@param cmdOutput text output (stdout) from EditableAdd/EditableRemove command
@param cmdName name of command
@param installerType type of installer
@return on success, array of local packages and nil for error; on failure,
empty array and error with cause
*/
func processEditableResults(cmdOutput string, cmdName string, installerType string) ([]metadata.LocalPackage, error) {
	// output should be JSON string using struct LocalPackage format
	jsonStr := ""
	if len(cmdOutput) > 0 {
		// 2. search for start of JSON
		jsonStartIndex := strings.Index(cmdOutput, "[")

		if jsonStartIndex >= 0 {
			// 3. get substring with JSON data
			jsonStr = cmdOutput[jsonStartIndex:]
		} else {
			errMsg := fmt.Sprintf("failed to find start of JSON in '%s' command output. Reason: no '[' found", cmdName)
			logger.LogError("Apack Engine::%s:: %s / output: '%s'", cmdName, errMsg, cmdOutput)
			return []metadata.LocalPackage{}, errors.New(errMsg)
		}
	}

	localPkgs := []metadata.LocalPackage{}
	if errJSON := json.Unmarshal([]byte(jsonStr), &localPkgs); errJSON != nil {
		errMsg := fmt.Sprintf("failed to parse apack response for command '%s'. error: %v", cmdName, errJSON)
		logger.LogError("Apack Engine::%s:: %s", cmdName, errMsg)
		return localPkgs, errors.New(errMsg)
	}

	// for all pkgs set additional parameters
	for index := range localPkgs {
		localPkgs[index].Editable = true
		localPkgs[index].InstallerType = installerType
	}
	return localPkgs, nil

}

// sltConanAuthTokenEnvVar mirrors SLT_CONAN_AUTH_TOKEN_ENV_VAR in the conan
// engine; the password is passed via this env var so it never appears on argv.
const sltConanAuthTokenEnvVar = "SLT_CONAN_AUTH_TOKEN"

// RemoteLogin dispatches to the engine's "remote-login" apack function for
// engines that declare it. Engines that do not declare the function are
// treated as having no remote-auth concept and the call is a no-op (the
// underlying apack layer surfaces missing functions as a "function not
// found" error which we recognize and downgrade).
//
// The password is forwarded only via ApackParams.EnvVars so it is never
// rendered into the argv of the spawned engine process.
func (context *apackEngine) RemoteLogin(remoteFiles []string, user string, password string) error {
	if len(remoteFiles) == 0 {
		return nil
	}

	argsMap := metadata.ApackArgsMap{
		"remoteFiles": remoteFiles,
		"user":        user,
	}
	envVars := []string{fmt.Sprintf("%s=%s", sltConanAuthTokenEnvVar, password)}

	res, err := context.runEngine("remote-login", &metadata.ApackParams{
		ArgsMap: argsMap,
		EnvVars: envVars,
	})
	if res != nil {
		logger.Log("apack RemoteLogin result: %s", res.Stdout)
	}
	if isApackFunctionNotFound(err) {
		logger.Log("apack engine %q has no remote-login function; skipping", context.name)
		return nil
	}
	return prepareError(context.name, "engine remote-login", err, res)
}

// ClearAuth dispatches to the engine's "remote-clear-auth" apack function.
// Engines that do not declare the function are treated as no-op (they have
// no auth state to clear).
func (context *apackEngine) ClearAuth(remoteFiles ...[]string) error {
	argsMap := metadata.ApackArgsMap{}
	if files := firstRemoteFiles(remoteFiles); len(files) > 0 {
		argsMap["remoteFiles"] = files
	}
	res, err := context.runEngine("remote-clear-auth", &metadata.ApackParams{ArgsMap: argsMap})
	if res != nil {
		logger.Log("apack ClearAuth result: %s", res.Stdout)
	}
	if isApackFunctionNotFound(err) {
		logger.Log("apack engine %q has no remote-clear-auth function; skipping", context.name)
		return nil
	}
	return prepareError(context.name, "engine remote-clear-auth", err, res)
}

// isApackFunctionNotFound reports whether err is the sentinel returned by
// the apack layer when the requested function is absent from the manifest.
// Matching by error-string is a deliberate trade-off: the apack package
// does not export a typed error and we want both new generic engine APIs
// to remain optional.
func isApackFunctionNotFound(err error) bool {
	return err != nil && strings.Contains(err.Error(), "function not found for:")
}

func firstRemoteFiles(remoteFiles [][]string) []string {
	if len(remoteFiles) == 0 {
		return nil
	}
	return remoteFiles[0]
}

// streamAwareManifestForIndex prefers StreamAwareManifest when set (sibling lock-install
// keeps Manifest as the archive lock-manifest). Otherwise falls back to Manifest.
func streamAwareManifestForIndex(params *enginesapi.EngineParams) []metadata.Package {
	if params == nil {
		return nil
	}
	if len(params.StreamAwareManifest) > 0 {
		return params.StreamAwareManifest
	}
	return params.Manifest
}

func engineReleaseStream(engineOps *enginesapi.EngineOptions) string {
	if engineOps == nil || engineOps.Options == nil {
		return ""
	}
	v, ok := engineOps.Options[enginesapi.EngineOptionsReleaseStream]
	if !ok {
		return ""
	}
	stream, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(stream)
}

// removeReleaseStream strips relstream from engine options so it is not passed to
// conan --release-stream CLI. v1 applies release-stream per dependency ref instead.
func removeReleaseStream(engineOps *enginesapi.EngineOptions) {
	if engineOps == nil || engineOps.Options == nil {
		return
	}
	delete(engineOps.Options, enginesapi.EngineOptionsReleaseStream)
}

func hasEngineRemotesOverride(engineOps *enginesapi.EngineOptions, engine string) bool {
	if engineOps == nil || engineOps.Options == nil {
		return false
	}
	remotesByEngine, ok := engineOps.Options["remotes"].(map[string][]string)
	if !ok {
		return false
	}
	return len(remotesByEngine[engine]) > 0
}

const engineOptionsDepsKey = "deps"
const engineDepsDelimiter = ";"

// applyEngineDepsOption sets argsMap["deps"] from EngineOptions.
// Preferred shape is map[string][]string keyed by engine (like remotes); refs for
// the current engine are joined with ';' (Conan --id/--ref style), not '|'.
// Also accepts a pre-joined string or a flat []string for compatibility.
func applyEngineDepsOption(argsMap metadata.ApackArgsMap, engineOps *enginesapi.EngineOptions, engineName string) {
	if engineOps == nil || engineOps.Options == nil || argsMap == nil {
		return
	}
	switch v := engineOps.Options[engineOptionsDepsKey].(type) {
	case map[string][]string:
		for engineKey, refs := range v {
			if strings.EqualFold(engineKey, engineName) && len(refs) > 0 {
				argsMap[engineOptionsDepsKey] = strings.Join(refs, engineDepsDelimiter)
				return
			}
		}
	case []string:
		if len(v) > 0 {
			argsMap[engineOptionsDepsKey] = strings.Join(v, engineDepsDelimiter)
		}
	case string:
		if strings.TrimSpace(v) != "" {
			argsMap[engineOptionsDepsKey] = v
		}
	}
}
