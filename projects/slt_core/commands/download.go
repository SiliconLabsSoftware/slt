/*******************************************************************************
 * @file
 * @brief Engine selection and output paths for package metadata downloads.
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

// Package commands implements core command functionality.
//
package commands

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/engine_data"
	"sort"
	"strings"

	"github.com/fatih/color"
)

// DownloadMetadata implements CoreAPI.DownloadMetadata.
func (context *Core) DownloadMetadata(args Args) (string, error) {
	// Reset cancellation state and obtain core lock (mirrors other mutating operations when implemented later).
	context.resetCancel()

	//extracting args
	refs, err := extractOption(args, metadata.ArgRefs, []string{})
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgRefs], refs, metadata.ArgRefs)
	}
	recipeFile, err := extractOption(args, metadata.ArgRecipeFile, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgRecipeFile], recipeFile, metadata.ArgRecipeFile)
	}
	if recipeFile != "" && len(refs) > 0 {
		return "", fmt.Errorf("package references cannot be combined with a recipe file")
	}
	if recipeFile == "" && len(refs) == 0 {
		return "", fmt.Errorf("no package references supplied")
	}
	useUnc, err := extractOption(args, metadata.UseUnc, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.UseUnc], useUnc, metadata.UseUnc)
	}
	useJson, err := extractOption(args, metadata.ArgJsonOutput, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgJsonOutput], useJson, metadata.ArgJsonOutput)
	}
	metadataPath, err := extractOption(args, metadata.ArgFileName, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgFileName], metadataPath, metadata.ArgFileName)
	}
	metadataPath = context.util.ConvertToFromUnc(useUnc, metadataPath)

	releaseStream, err := extractOption(args, metadata.ArgReleaseStream, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgReleaseStream], releaseStream, metadata.ArgReleaseStream)
	}

	// The engine setup is has special temporary restrictions for now.
	engineOverride, err := extractOption(args, metadata.ArgEngine, "")
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgEngine], engineOverride, metadata.ArgEngine)
	}
	if engineOverride != "" && engineOverride != metadata.ConanEngine {
		return "", fmt.Errorf("engine %s is not supported for download, only %s is supported", engineOverride, metadata.ConanEngine)
	}

	checkUpdates, err := extractOption(args, metadata.ArgCheckUpdates, false)
	if err != nil {
		return "", wrongTypeWarning(args[metadata.ArgCheckUpdates], checkUpdates, metadata.ArgCheckUpdates)
	}

	var settings map[string]string
	if _, ok := args[metadata.ArgSettings]; ok {
		settings = args[metadata.ArgSettings].(map[string]string)
		if len(settings) > 0 {
			prevSettings := context.util.GetSettings()
			defer func() {
				context.util.UpdateSettings(prevSettings)
			}()
			if err := context.util.UpdateSettings(settings); err != nil {
				return "", err
			}
		}
	}

	targets := make([]downloadTarget, 0, len(refs))
	if recipeFile != "" {
		recipe, err := context.ReadRecipeFile(recipeFile)
		if err != nil {
			return "", err
		}
		// The CLI --release-stream wins; otherwise the recipe's applies.
		if strings.TrimSpace(releaseStream) == "" {
			releaseStream = recipe.ReleaseStream
		}
		for _, pkg := range recipe.Packages {
			targets = append(targets, downloadTarget{ref: engine_data.CreateEngineReference(metadata.ConanEngine, pkg), installer: pkg.InstallerType})
		}
	} else {
		for _, ref := range refs {
			targets = append(targets, downloadTarget{ref: ref})
		}
	}

	return context.downloadMetadataTargets(targets, metadataPath, useJson, useUnc, engineOverride, checkUpdates, releaseStream)
}

// downloadTarget is one package to download. installer is the installer the
// caller already chose for the package (a recipe "installer" key); empty means
// the remote manifest decides.
type downloadTarget struct {
	ref       string
	installer string
}

// doDownloadMetadata resolves each ref from the remote manifest and downloads
// its metadata through the Conan engine.
//
// releaseStream is applied the same way install applies a recipe release-stream
// (apack_engine.GetDependencies): only manifest stream-aware packages get the
// stream as their Conan channel, |escape refs are left alone, and Conan never
// receives --release-stream. Unlike install, a channel the user typed is kept.
//
// The engine owns resolving each ref (including any version range or recipe
// revision) and reports its result keyed by its own resolved <pkgId>/<version>.
// Core does not know what that key will be ahead of time, so it forwards the
// engine's map unmodified rather than re-keying it against the input refs.
func (context *Core) doDownloadMetadata(refs []string, metadataPath string, isJson bool, useUnc bool, engineOverride string, checkUpdates bool, releaseStream string) (string, error) {
	targets := make([]downloadTarget, 0, len(refs))
	for _, ref := range refs {
		targets = append(targets, downloadTarget{ref: ref})
	}
	return context.downloadMetadataTargets(targets, metadataPath, isJson, useUnc, engineOverride, checkUpdates, releaseStream)
}

// downloadMetadataTargets is doDownloadMetadata for targets that may already
// carry an installer. A target installer of conan is accepted without the
// manifest lookup, any other installer is rejected, and an unset one is
// resolved from the manifest. engineOverride still replaces every installer.
func (context *Core) downloadMetadataTargets(targets []downloadTarget, metadataPath string, isJson bool, useUnc bool, engineOverride string, checkUpdates bool, releaseStream string) (string, error) {
	manifest, err := context.readManifest(nil, "")
	if err != nil {
		return "", fmt.Errorf("failed to read manifest: %w", err)
	}

	releaseStream = strings.TrimSpace(releaseStream)
	var streamAwareIndex map[string]bool
	if releaseStream != "" {
		streamAwareIndex = engine_data.BuildStreamAwareIndex(manifest)
	}

	engineRefs := make([]string, 0, len(targets))
	for _, target := range targets {
		ref := target.ref
		recipe, err := metadata.MakeReсipeFromRef(ref)
		if err != nil {
			return "", fmt.Errorf("failed to parse reference %s: %w", ref, err)
		}
		switch {
		case engineOverride != "":
			recipe.InstallerType = engineOverride
		case target.installer == metadata.ConanEngine:
			recipe.InstallerType = target.installer
		case target.installer != "":
			return "", fmt.Errorf("unsupported installer type: %s, download is supported for Conan packages only", target.installer)
		default:
			if _, err := findInstallerForRef(manifest, recipe); err != nil {
				return "", err
			}
		}
		engineRef := ref
		if releaseStream != "" && recipe.Channel == "" {
			engine_data.ResolveRecipePackageReleaseStream(recipe, streamAwareIndex, releaseStream)
			if recipe.ReleaseStream != "" {
				engineRef = engine_data.CreateEngineReference(metadata.ConanEngine, *recipe)
			}
		}
		engineRefs = append(engineRefs, engineRef)
	}

	if releaseStream != "" && !isJson && context.progressInfo != nil {
		context.progressInfo.ReportProgess(fmt.Sprintf("Using release-stream: %s", releaseStream))
	}

	if context.isCancelled.Load() {
		return "", metadata.ErrCancelled
	}
	engineInfo, err := context.engineManager.GetEngines(metadata.ConanEngine, manifest)
	if err != nil {
		return "", fmt.Errorf("failed to get Conan engine: %w", err)
	}

	var engineOptions enginesapi.EngineOptions
	if !isJson {
		engineOptions.Options = map[string]any{"showprogress": true}
	}
	if checkUpdates {
		if engineOptions.Options == nil {
			engineOptions.Options = map[string]any{}
		}
		engineOptions.Options[enginesapi.EngineOptionsCheckUpdates] = true
	}

	defer context.lockCleanUp()
	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return "", err
	}
	defer unlockFn()

	remoteFiles := context.remoteFilesForEngine(metadata.ConanEngine)
	enginePaths, err := engineInfo[0].API.DownloadMetadata(engineRefs, metadataPath, engineOptions, remoteFiles)
	if err != nil {
		return "", fmt.Errorf("failed to download metadata: %v", err)
	}

	result := make(map[string]string, len(enginePaths))
	for key, dir := range enginePaths {
		if dir == "" {
			return "", fmt.Errorf("download result missing path for %s", key)
		}
		result[key] = metadataResultPath(context.util.ConvertToFromUnc(useUnc, dir), metadataPath)
	}
	if isJson {
		encoded, err := json.Marshal(result)
		if err != nil {
			return "", err
		}
		return string(encoded), nil
	}
	keys := make([]string, 0, len(result))
	for key := range result {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		color.Cyan(key)
		color.White("   %s", result[key])
	}
	return "", nil
}

// findInstallerForRef returns the installer type of the closest manifest entry
// for the recipe. It uses the same search as install (exact version, "~" /
// "~1.2" compatibility bands, and "|prerelease") with SearchClosest, so a
// request the manifest does not contain resolves to the greatest listed
// version that does not exceed it. Download only supports Conan.
func findInstallerForRef(manifest []metadata.Package, recipe *metadata.RecipePackage) (string, error) {
	installer, err := metadata.SearchManifestEngine(
		manifest,
		recipe.Id,
		recipe.ManifestSearchVersion(),
		recipe.ManifestSearchAllowPrerelease(),
		metadata.SearchClosest(),
	)
	if err != nil {
		return "", err
	}
	if installer != metadata.ConanEngine {
		return "", fmt.Errorf("unsupported installer type: %s, download is supported for Conan packages only", installer)
	}
	return installer, nil
}

// metadataResultPath returns the path reported for metadataPath under metadataDir.
// A path containing * returns the directory before the first * segment.
func metadataResultPath(metadataDir string, metadataPath string) string {
	segments := strings.Split(metadataPath, "/")
	for i, segment := range segments {
		if strings.Contains(segment, "*") {
			base := strings.Join(segments[:i], "/")
			if base == "" {
				return metadataDir
			}
			return filepath.Join(metadataDir, base)
		}
	}
	return filepath.Join(metadataDir, metadataPath)
}
