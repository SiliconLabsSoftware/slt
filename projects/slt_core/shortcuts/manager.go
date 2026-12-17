/*******************************************************************************
 * @file
 * @brief Discovery and reconciliation of shortcuts declared by installed packages.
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

//Package shortcuts implementation
package shortcuts

import (
	"errors"
	"fmt"
	"os"
	"path"
	"runtime"
	"slices"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"
)

// shortcut creation for Windows, Linux and MacOS
/**
* UpdateInstalledShortcuts creates or updates OS shortcuts for newly installed packages.
*
* @param installedPkgs packages included in the completed installation
* @param localPkgs all packages recorded in the active installation
* @return On success, return nil; on failure, return an aggregated error.
 */
func (context *ShortcutsManager) UpdateInstalledShortcuts(installedPkgs []metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	var sb strings.Builder
	shortcutPrefix := fmt.Sprintf("shortcut:%s", strings.ToLower(runtime.GOOS))

	//skip shortcut creation in CI environment
	if os.Getenv("SLT_CI") != "true" {
		postRemoveRequired := false
		postCreateRequired := false
		for i := range installedPkgs {
			shortcuts := context.GetPackageShortcuts(&installedPkgs[i], shortcutPrefix)
			logger.Log("INFO: UpdateInstalledShortcuts::CHECK for %s: shortcuts: %+v", installedPkgs[i].IdVersion(), shortcuts)
			var latestPkg *metadata.LocalPackage
			var err error
			if len(shortcuts) > 0 {
				latestPkg, err = metadata.SearchLocalPackage(localPkgs, installedPkgs[i].Id, "")
				if err == nil && latestPkg.CompareVersions(&installedPkgs[i]) > 0 {
					logger.Log("INFO: A newer or same version %s of package %s is installed, skipping shortcut creation for version %s", latestPkg.Version, latestPkg.Id, installedPkgs[i].Version)
					continue
				}
				if latestPkg != nil {
					logger.Log("INFO: UpdateInstalledShortcuts::REMOVE for %s", latestPkg.IdVersion())
					postRemoveRequired = postRemoveRequired || len(latestPkg.Shortcuts) > 0
					if err := context.removeShortcuts(latestPkg, localPkgs); err != nil {
						sb.WriteString(err.Error())
						sb.WriteString("\n")
					}
				}
				logger.Log("INFO: UpdateInstalledShortcuts::CREATE for %s: shortcuts: %+v", installedPkgs[i].IdVersion(), shortcuts)
				postCreateRequired = true
				if err = context.createShortcuts(&installedPkgs[i], shortcuts); err != nil {
					sb.WriteString(err.Error())
					sb.WriteString("\n")
				}
			}
		}
		// Remove OS integration only when no replacement launchers were created.
		// During an update, PostCreateShortcuts refreshes the existing integration
		// in place so desktop environments never observe a remove/recreate cycle.
		if postRemoveRequired && !postCreateRequired {
			if err := context.PostRemoveShortcuts(localPkgs); err != nil {
				sb.WriteString(err.Error())
				sb.WriteString("\n")
			}
		}
		// Refresh OS shortcut integration once after all new launchers are created.
		if postCreateRequired {
			if err := context.PostCreateShortcuts(localPkgs); err != nil {
				sb.WriteString(err.Error())
				sb.WriteString("\n")
			}
		}
	}
	if sb.Len() > 0 {
		return errors.New(sb.String())
	}
	return nil
}

/**
* RemoveAndUpdateShortcuts removes shortcuts for uninstalled packages and
* restores eligible shortcuts from prior package versions.
*
* @param refs installation references for packages being removed
* @param localPkgs all packages recorded in the active installation
* @return On success, return nil; on failure, return an aggregated error.
 */
func (context *ShortcutsManager) RemoveAndUpdateShortcuts(refs []string, localPkgs []metadata.LocalPackage) error {
	var sb strings.Builder
	//skip shortcut update in CI environment
	if os.Getenv("SLT_CI") != "true" {

		saveLocals := false
		removing := make(map[string]bool, len(refs))
		for _, ref := range refs {
			// Track every scheduled removal before creating a fallback shortcut.
			removing[metadata.NormalizeInstallRef(ref)] = true
		}
		for _, ref := range refs {
			normalized := metadata.NormalizeInstallRef(ref)
			idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool {
				return p.InstallIdentity() == normalized
			})
			if idx != -1 {
				//removing shortcuts for the removed package
				if err := context.removeShortcuts(&localPkgs[idx], localPkgs); err != nil {
					sb.WriteString(err.Error())
					sb.WriteString("\n")
				}
				//perform post remove shortcuts actions once
				if err := context.PostRemoveShortcuts(localPkgs); err != nil {
					sb.WriteString(err.Error())
					sb.WriteString("\n")
				}
				//move shortcuts to the previous version of the package, if any
				latestPkg, err := metadata.SearchLocalPackage(localPkgs, localPkgs[idx].Id, "")
				if err == nil && latestPkg != nil && latestPkg.Version == localPkgs[idx].Version {
					//find the package which version is before latestPkg and have tags
					prevIndex := findPrevVersionIndex(localPkgs, latestPkg)
					// only create shortcut for previous pkg if it will not be uninstalled
					if prevIndex != -1 && !removing[localPkgs[prevIndex].InstallIdentity()] {
						//create shortcuts for the previous version of the package
						shortcutPrefix := fmt.Sprintf("shortcut:%s", strings.ToLower(runtime.GOOS))
						shortcuts := context.GetPackageShortcuts(&localPkgs[prevIndex], shortcutPrefix)
						if len(shortcuts) > 0 {
							saveLocals = true
							if err = context.createShortcuts(&localPkgs[prevIndex], shortcuts); err != nil {
								sb.WriteString(err.Error())
								sb.WriteString("\n")
							}
							if err := context.PostCreateShortcuts(localPkgs); err != nil {
								sb.WriteString(err.Error())
								sb.WriteString("\n")
							}
						}
					}
				}
			} else {
				logger.Log("WARNING: local package not found for ref %s", ref)
			}
		}
		if saveLocals {
			if err := context.util.SaveLocals(localPkgs); err != nil {
				sb.WriteString(err.Error())
				sb.WriteString("\n")
			}
		}
	}
	if sb.Len() > 0 {
		return errors.New(sb.String())
	}
	return nil
}

/**
 * GetPackageShortcuts extracts shortcut configurations matching an OS tag prefix.
*
 * @param pkg package whose shortcut configuration or tags are inspected
* Example of Tags in the package:
*      "shortcut:darwin=zap.app;zap.app/Contents/Resources/icon.icns|userAppDir",
*      "shortcut:linux=zap;zap.png|userLocalAppDir_silabsFolder",
*      "shortcut:windows=zap.exe|startMenu"
* Example of ShortcutConfigs in the package:
*      "shortcutConfigs": {
*          "configs": [
*              {"os": "windows", "targetPath": "zap.exe", "label": "Zap", "locations": ["startMenu"], "iconPath": "images/icon.ico"}
*          ]
*      }
* @param tagPrefix OS-specific shortcut tag prefix, e.g. shortcut:windows
 * @return matching shortcut configurations, or nil when no shortcut metadata is available.
*/
func (context *ShortcutsManager) GetPackageShortcuts(pkg *metadata.LocalPackage, tagPrefix string) []metadata.PackageShortcutConfig {
	// Restrict shortcut creation to archive packages with package metadata.
	if pkg == nil || pkg.InstallerType != metadata.ArchiveEngine {
		return nil
	}

	// Extract and validate the requested OS from the caller's shortcut tag prefix.
	osName, ok := strings.CutPrefix(tagPrefix, "shortcut:")
	osName = strings.TrimSpace(osName)
	if !ok || osName == "" {
		logger.LogError("ERROR: wrong shortcut tag prefix: %s for pkg %s", tagPrefix, pkg.Id)
		return nil
	}

	// Prefer explicit manifest configuration over legacy tags when it is present.
	if pkg.ShortcutConfigs != nil {
		ret := make([]metadata.PackageShortcutConfig, 0)
		for _, shortcut := range pkg.ShortcutConfigs.Configs {
			// Match configuration OS values after trimming surrounding whitespace.
			if strings.EqualFold(strings.TrimSpace(shortcut.OS), osName) {
				ret = append(ret, shortcut)
			}
		}
		return deriveGroupedShortcutLabels(ret)
	}

	// Stop when neither explicit configuration nor legacy tags provide shortcut metadata.
	if len(pkg.Tags) == 0 {
		return nil
	}

	// Convert matching legacy tags into the typed shortcut representation.
	ret := make([]metadata.PackageShortcutConfig, 0)
	for _, tag := range pkg.Tags {
		shortcut, ok := parseLegacyShortcutTag(tag, tagPrefix)
		if !ok {
			continue
		}
		ret = append(ret, shortcut)
	}
	return deriveGroupedShortcutLabels(ret)
}

/**
 * deriveGroupedShortcutLabels assigns unique target-derived labels to unlabeled
 * shortcut configurations when a package supplies multiple shortcuts.
 *
 * @param shortcuts shortcut configurations filtered for one requested operating system
 * @return shortcut configurations with labels derived for qualifying shortcut groups
 */
func deriveGroupedShortcutLabels(shortcuts []metadata.PackageShortcutConfig) []metadata.PackageShortcutConfig {
	// A single shortcut keeps the established package-label fallback behavior.
	if len(shortcuts) < 2 {
		return shortcuts
	}

	// Reserve configured labels so generated labels never overwrite or duplicate them.
	usedLabels := make(map[string]struct{}, len(shortcuts))
	for _, shortcut := range shortcuts {
		if label := strings.TrimSpace(shortcut.Label); label != "" {
			usedLabels[strings.ToLower(label)] = struct{}{}
		}
	}

	// Derive one unique filename label for every shortcut that does not have a configured label.
	for i := range shortcuts {
		if strings.TrimSpace(shortcuts[i].Label) != "" {
			continue
		}

		// Extract and normalize the executable filename before using it as a shortcut label.
		_, targetName := shortcutTargetDirectoryAndName(shortcuts[i].TargetPath)
		baseLabel := strings.TrimSuffix(targetName, path.Ext(targetName))
		if baseLabel == "" {
			continue
		}
		baseLabel = strings.ToUpper(baseLabel[:1]) + baseLabel[1:]

		// Append a stable numeric suffix until the generated label is unique within the result.
		label := baseLabel
		for suffix := 2; ; suffix++ {
			if _, exists := usedLabels[strings.ToLower(label)]; !exists {
				shortcuts[i].Label = label
				usedLabels[strings.ToLower(label)] = struct{}{}
				break
			}
			label = fmt.Sprintf("%s_%d", baseLabel, suffix)
		}
	}
	return shortcuts
}

/**
 * shortcutTargetDirectoryAndName separates a package-relative target into a
 * slash-normalized parent directory and its file name.
 *
 * @param targetPath package-relative shortcut target path
 * @return normalized parent directory and target file name, respectively
 */
func shortcutTargetDirectoryAndName(targetPath string) (string, string) {
	// Normalize either path separator without changing the target value returned to callers.
	normalizedTargetPath := strings.ReplaceAll(strings.TrimSpace(targetPath), `\`, "/")
	if normalizedTargetPath == "" {
		return "", ""
	}

	// Extract a clean directory and file name for group comparison and label derivation.
	return path.Dir(normalizedTargetPath), path.Base(normalizedTargetPath)
}

/**
 * parseLegacyShortcutTag converts one legacy package tag to typed shortcut configuration.
 *
 * @param tag legacy package tag with format "shortcut:<OS>=<targetPath>:<label>",
 * example: "shortcut:windows=bin/commander.exe:Simplicity Commander"
 * @param tagPrefix OS-specific shortcut tag prefix, e.g. "shortcut:windows"
 * @return parsed shortcut configuration and true, or an empty configuration and false.
 */
func parseLegacyShortcutTag(tag, tagPrefix string) (metadata.PackageShortcutConfig, bool) {
	// Match only tags for the requested OS and split their value from the key.
	expectedPrefix := tagPrefix + "="
	if !strings.HasPrefix(tag, expectedPrefix) {
		// ignore <OS> that do not match
		return metadata.PackageShortcutConfig{}, false
	}
	// get <OS> from "shortcut:<OS>=..."
	osName, ok := strings.CutPrefix(tagPrefix, "shortcut:")
	if !ok || osName == "" {
		logger.LogError("ERROR: wrong shortcut tag prefix: %s", tagPrefix)
		return metadata.PackageShortcutConfig{}, false
	}
	// get <targetPath>:<label>
	value := strings.TrimSpace(strings.TrimPrefix(tag, expectedPrefix))

	// Split the required target path from its optional legacy shortcut label.
	targetPath, label, _ := strings.Cut(value, ":")
	targetPath = strings.TrimSpace(targetPath)
	if targetPath == "" || strings.ContainsAny(targetPath, ";|") {
		logger.LogError("ERROR: wrong shortcut tag format: %s", tag)
		return metadata.PackageShortcutConfig{}, false
	}
	return metadata.PackageShortcutConfig{
		OS:         osName,
		TargetPath: targetPath,
		Label:      strings.TrimSpace(label),
	}, true
}

/**
 * removeShortcuts removes the recorded OS launchers/shortcuts for one local package.
 *
 * @param latestPkg package whose shortcut metadata is being removed
 * @param localPkgs packages containing the mutable shortcut metadata
 * @return On success, return nil; on failure, return an aggregated removal error.
 */
func (context *ShortcutsManager) removeShortcuts(latestPkg *metadata.LocalPackage, localPkgs []metadata.LocalPackage) error {
	sb := strings.Builder{}
	idx := slices.IndexFunc(localPkgs, func(p metadata.LocalPackage) bool { return p.PartialEqual(*latestPkg) })
	if idx != -1 {
		if len(localPkgs[idx].Shortcuts) > 0 {
			// skip unsupported OS
			if runtime.GOOS != "windows" && runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
				return fmt.Errorf("unsupported OS for shortcut removal: %s for package %s", runtime.GOOS, latestPkg.IdVersion())
			}
			// Retain only failed removals so a future shortcut update can retry them.
			retainedShortcuts := make([]string, 0, len(localPkgs[idx].Shortcuts))
			for _, shortcut := range localPkgs[idx].Shortcuts {
				shortcutMissing := context.system.OSIsNotExist(shortcut)
				if !shortcutMissing {
					logger.Log("INFO: removeShortcuts - id: %s, shortcut: %s", localPkgs[idx].IdVersion(), shortcut)
					var err error
					switch runtime.GOOS {
					case "windows":
						err = context.system.OSRemove(shortcut)
					case "darwin":
						err = deleteExistingUnixShortcut(shortcut)
					case "linux":
						err = deleteExistingLinuxShortcut(shortcut)
					}
					if err != nil {
						sb.WriteString(fmt.Sprintf("ERROR: failed to remove shortcut %s: %v\n", shortcut, err))
						// Keep failed paths in metadata so a future reconcile can retry them.
						retainedShortcuts = append(retainedShortcuts, shortcut)
						continue
					}
				}
			}
			localPkgs[idx].Shortcuts = retainedShortcuts
			if len(retainedShortcuts) == 0 {
				// Clear associated metadata after every recorded launcher has been removed.
				localPkgs[idx].Shortcuts = nil
			}
		}
	}
	if sb.Len() > 0 {
		return errors.New(sb.String())
	}
	return nil
}

/**
 * ReconcileInstallationShortcuts removes launchers/shortcuts from the previous active
 * installation and recreates launchers/shortcuts for the new active installation.
 *
 * @param previousPkgs packages from the installation being deactivated
 * @param activePkgs packages from the installation becoming active
 * @return On success, return nil; on failure, return a combined error.
 */
func (context *ShortcutsManager) ReconcileInstallationShortcuts(previousPkgs, activePkgs []metadata.LocalPackage) error {
	var sb strings.Builder

	// Skip shortcut reconciliation entirely in CI, matching existing shortcut operations.
	if os.Getenv("SLT_CI") == "true" {
		return nil
	}

	hadPreviousShortcuts := false
	for i := range previousPkgs {
		if len(previousPkgs[i].Shortcuts) == 0 {
			continue
		}

		hadPreviousShortcuts = true
		// Remove paths from the previous installation's recorded shortcut map.
		if err := context.removeShortcuts(&previousPkgs[i], previousPkgs); err != nil {
			sb.WriteString(err.Error())
			sb.WriteString("\n")
		}
	}
	if hadPreviousShortcuts {
		// Perform OS-specific removal work once after all previous launchers are processed.
		if err := context.PostRemoveShortcuts(previousPkgs); err != nil {
			sb.WriteString(err.Error())
			sb.WriteString("\n")
		}
	}

	shortcutPrefix := fmt.Sprintf("shortcut:%s", strings.ToLower(runtime.GOOS))
	activeMetadataChanged := false
	createAttempted := false
	for i := range activePkgs {
		shortcuts := context.GetPackageShortcuts(&activePkgs[i], shortcutPrefix)
		if len(shortcuts) == 0 {
			continue
		}

		latestPkg, err := metadata.SearchLocalPackage(activePkgs, activePkgs[i].Id, "")
		if err == nil && latestPkg.CompareVersions(&activePkgs[i]) > 0 {
			// Only the latest version in the new active installation owns launchers/shortcuts.
			continue
		}

		if len(activePkgs[i].Shortcuts) > 0 {
			// Rebuild shortcut metadata from the launchers/shortcuts created during this reconcile.
			activePkgs[i].Shortcuts = nil
			activeMetadataChanged = true
		}
		createAttempted = true
		if err := context.createShortcuts(&activePkgs[i], shortcuts); err != nil {
			sb.WriteString(err.Error())
			sb.WriteString("\n")
		} else if len(activePkgs[i].Shortcuts) > 0 {
			activeMetadataChanged = true
		}
	}
	if createAttempted {
		// Perform OS-specific creation work once after all active launchers are processed.
		if err := context.PostCreateShortcuts(activePkgs); err != nil {
			sb.WriteString(err.Error())
			sb.WriteString("\n")
		}
	}
	if activeMetadataChanged {
		// SltDir already points to the active installation, so persist only its locals.
		if err := context.util.SaveLocals(activePkgs); err != nil {
			sb.WriteString(err.Error())
			sb.WriteString("\n")
		}
	}

	if sb.Len() > 0 {
		return errors.New(sb.String())
	}
	return nil
}

/**
 * createShortcuts creates OS launchers/shortcuts for one installed package.
 *
 * @param pkg package whose executable path and shortcut metadata are used
 * @param shortcuts OS-specific typed shortcut configurations to create
 * @return On success, return nil; on failure, return a shortcut creation error.
 */
func (context *ShortcutsManager) createShortcuts(pkg *metadata.LocalPackage, shortcuts []metadata.PackageShortcutConfig) error {
	if pkg.Path == "" || context.system.OSIsNotExist(pkg.Path) {
		return fmt.Errorf("can not create shortcut for %s: path %s is wrong", pkg.IdVersion(), pkg.Path)
	}
	logger.Log("INFO: createShortcuts::choose OS for %s: shortcuts: %+v", pkg.IdVersion(), shortcuts)
	switch runtime.GOOS {
	case "windows":
		return context.createWinShortcut(pkg, shortcuts)
	case "darwin":
		return createMacShortcut(pkg, shortcuts)
	case "linux":
		return createLinuxShortcut(pkg, shortcuts)
	default:
		return fmt.Errorf("unsupported OS for shortcut creation: %s for package %s", runtime.GOOS, pkg.IdVersion())
	}
}

// findPrevVersion finds the highest version that is before the specified latestPkg version
// Returns -1 or index of previous version in localPkgs slice
func findPrevVersionIndex(localPkgs []metadata.LocalPackage, latestPkg *metadata.LocalPackage) int {
	prevIndex := -1
	for j := range localPkgs {
		if localPkgs[j].Id == latestPkg.Id && localPkgs[j].Version != latestPkg.Version &&
			(localPkgs[j].ShortcutConfigs != nil && len(localPkgs[j].ShortcutConfigs.Configs) > 0 ||
				len(localPkgs[j].Tags) > 0) {
			// Compare versions - if this package is older than latestPkg
			if localPkgs[j].CompareVersions(latestPkg) < 0 {
				// Keep the highest version that is still less than latestPkg
				if prevIndex == -1 || localPkgs[j].CompareVersions(&localPkgs[prevIndex]) > 0 {
					prevIndex = j
				}
			}
		}
	}
	return prevIndex
}

var (
	DoLinuxPostRemoveShortcutsFn = doLinuxPostRemoveShortcuts
	DoLinuxPostCreateShortcutsFn = doLinuxPostCreateShortcuts
)

/**
* PostRemoveShortcuts performs OS-specific work after shortcuts are removed.
*
* @param localPkgs packages recorded in the active installation
* @return On success, return nil; on failure, return an error.
 */
func (context *ShortcutsManager) PostRemoveShortcuts(localPkgs []metadata.LocalPackage) error {
	/*Disable for now due to bug in gsettings script that causes
	Gnome shell to crash, which terminates user's Linux session.

	if runtime.GOOS == "linux" {
		return DoLinuxPostRemoveShortcutsFn(localPkgs)
	}*/
	return nil
}

/**
* PostCreateShortcuts performs OS-specific work after shortcuts are created.
*
* @param localPkgs packages recorded in the active installation
* @return On success, return nil; on failure, return an error.
 */
func (context *ShortcutsManager) PostCreateShortcuts(localPkgs []metadata.LocalPackage) error {
	/* Disable for now due to bug in gsettings script that causes
	Gnome shell to crash, which terminates user's Linux session.
	if runtime.GOOS == "linux" {
		return DoLinuxPostCreateShortcutsFn(localPkgs)
	}*/
	return nil
}
