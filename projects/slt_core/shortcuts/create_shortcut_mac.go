/*******************************************************************************
 * @file
 * @brief Resolution of macOS application bundles and shortcut destinations.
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
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strconv"
	"strings"
)

type macShortcutSpec struct {
	executablePath string
	label          string
	iconPath       string
	locations      []string
}

/**
 * Create per-user macOS application-proxy bundles for all requested applications.
 *
 * @param pkg package with the installed application path
 * @param shortcuts shortcut specifications to create
 * @return On success, nil; on failure, aggregated errors for failed proxy creations.
 */
func createMacShortcut(pkg *metadata.LocalPackage, shortcuts []metadata.PackageShortcutConfig) error {
	// Skip shortcut creation when no shortcut metadata was supplied.
	if len(shortcuts) == 0 {
		if pkg != nil {
			// Clear stale metadata when no macOS proxy is requested.
			pkg.Shortcuts = nil
		}
		logger.Log("createMacShortcut: no shortcuts requested")
		return nil
	}
	if pkg == nil {
		err := errors.New("createMacShortcut: package is nil")
		logger.LogError("%v", err)
		return err
	}

	// Resolve the home directory once because all supported locations are per-user.
	homeDir, err := getUserHomeDirPosixFn()
	if err != nil {
		err = fmt.Errorf("failed to get user home directory: %w", err)
		logger.LogError("createMacShortcut: %v", err)
		return err
	}

	// Keep completed proxy paths separate so failed pairs never leave stale metadata.
	shortcutPaths := make([]string, 0)
	createdOutputs := make(map[string]struct{})
	var errMessages []string
	recordError := func(shortcut metadata.PackageShortcutConfig, location string, createErr error) {
		errMessage := fmt.Sprintf("create macOS shortcut %q at %s: %v", shortcut.TargetPath, location, createErr)
		logger.LogError("createMacShortcut: %s", errMessage)
		errMessages = append(errMessages, errMessage)
	}

	// Process each application specification independently.
	for _, shortcut := range shortcuts {
		spec, parseErr := parseMacShortcutSpec(shortcut, pkg)
		if parseErr != nil {
			recordError(shortcut, "parse", parseErr)
			continue
		}
		targetPath, targetErr := resolveMacApplicationPath(pkg.Path, spec.executablePath)
		if targetErr != nil {
			recordError(shortcut, "target", targetErr)
			continue
		}
		iconPath := ""
		if spec.iconPath != "" {
			iconPath = filepath.Join(pkg.Path, spec.iconPath)
		}

		// Create each requested proxy so one destination failure does not block others.
		for _, shortcutLocation := range spec.locations {
			shortcutKey := macShortcutMapKey(shortcutLocation, spec.label)
			if _, exists := createdOutputs[shortcutKey]; exists {
				recordError(shortcut, shortcutLocation, fmt.Errorf("duplicate shortcut output for %s", shortcutKey))
				continue
			}
			shortcutDir, dirErr := getMacShortcutTargetDir(homeDir, shortcutLocation)
			if dirErr != nil {
				recordError(shortcut, shortcutLocation, dirErr)
				continue
			}
			if dirErr = os.MkdirAll(shortcutDir, 0755); dirErr != nil {
				recordError(shortcut, shortcutLocation, fmt.Errorf("create shortcut directory %s: %w", shortcutDir, dirErr))
				continue
			}

			logger.Log("createMacShortcut: creating %s proxy for %s at %s", shortcutLocation, targetPath, shortcutDir)
			shortcutPath, createErr := createShortcutBundle(shortcutDir, spec.label, pkg.Id, targetPath, iconPath)
			if createErr != nil {
				recordError(shortcut, shortcutLocation, createErr)
				continue
			}
			// Persist only successfully completed proxies for removal and version updates.
			createdOutputs[shortcutKey] = struct{}{}
			shortcutPaths = append(shortcutPaths, shortcutPath)
			logger.Log("createMacShortcut: created %s", shortcutPath)
		}
	}

	// Replace package metadata with the complete set of successful creations.
	if len(shortcutPaths) > 0 {
		// Persist successful proxies in the backward-compatible shortcut array.
		pkg.Shortcuts = shortcutPaths
		logger.Log("createMacShortcut: package metadata updated. shortcuts[%v]", pkg.Shortcuts)
	} else {
		// Clear shortcut metadata when every requested proxy failed.
		pkg.Shortcuts = nil
		logger.Log("createMacShortcut: package metadata removed. shortcuts: %v", pkg.Shortcuts)
	}
	if len(errMessages) > 0 {
		return errors.New(strings.Join(errMessages, "\n"))
	}
	return nil
}

/**
 * Parse a macOS shortcut specification and apply label defaults.
 *
 * @param shortcut typed shortcut configuration from package metadata
 * @param pkg package used to derive an omitted shortcut label
 * @return On success, parsed specification and nil; on failure, an error describing invalid metadata.
 */
func parseMacShortcutSpec(shortcut metadata.PackageShortcutConfig, pkg *metadata.LocalPackage) (macShortcutSpec, error) {
	// Read the target path and optional label directly from typed metadata.
	executablePath := strings.TrimSpace(shortcut.TargetPath)
	shortcutLabel := strings.TrimSpace(shortcut.Label)
	if executablePath == "" && (pkg == nil || !isMacApplicationBundle(pkg.Path)) {
		return macShortcutSpec{}, errors.New("macOS shortcut executable path is empty")
	}

	// Derive an omitted label from package metadata or the target bundle basename.
	if shortcutLabel == "" {
		shortcutLabel = pkg.Label
		if shortcutLabel == "" {
			shortcutLabel = strings.TrimSuffix(filepath.Base(pkg.Path), ".app")
		}
	}

	// Normalize every proxy bundle name for shell-safe output and replace spaces with underscores.
	shortcutLabel = normalizeShortcutName(shortcutLabel)
	if err := validateMacShortcutLabel(shortcutLabel); err != nil {
		return macShortcutSpec{}, err
	}

	// Default configurations without valid locations to the per-user Applications folder.
	defaultLocations := []string{metadata.ShortcutLocUserAppDir}
	locations := defaultLocations
	if len(shortcut.Locations) > 0 {
		locations = make([]string, 0, len(shortcut.Locations))
		for _, location := range shortcut.Locations {
			location = strings.TrimSpace(location)
			if location == "" {
				logger.LogError("Skipping empty macOS shortcut location for %s", executablePath)
				continue
			}
			if location != metadata.ShortcutLocDesktop && location != metadata.ShortcutLocUserAppDir {
				logger.LogError("Skipping unsupported macOS shortcut location %q for %s", location, executablePath)
				continue
			}
			locations = append(locations, location)
		}
		if len(locations) == 0 {
			locations = defaultLocations
		}
	}
	logger.Log("parseMacShortcutSpec: parsed %q for locations %v", executablePath, locations)
	return macShortcutSpec{executablePath: executablePath, label: shortcutLabel, iconPath: strings.TrimSpace(shortcut.IconPath), locations: locations}, nil
}

/**
 * Resolve an installed macOS application bundle from package metadata.
 *
 * @param packagePath archive package installation path
 * @param executablePath relative application bundle path from shortcut metadata
 * @return On success, absolute `.app` bundle path and nil; on failure, an error describing the invalid target.
 */
func resolveMacApplicationPath(packagePath, executablePath string) (string, error) {
	// Prefer a package path that already identifies the application bundle.
	targetPath := packagePath
	packagePathIsApplication := isMacApplicationBundle(packagePath)
	if !packagePathIsApplication {
		targetPath = getUnixAppPath(packagePath, executablePath)
		if _, err := os.Stat(targetPath); err != nil {
			// Retain the historic archive-root basename fallback for legacy package layouts.
			targetPath = filepath.Join(packagePath, filepath.Base(targetPath))
		}
		// Normalize only an archive-relative target; direct package bundle paths stay unchanged.
		targetPath = filepath.Clean(targetPath)
	}
	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		return "", fmt.Errorf("cannot create shortcut - path does not exist: %s", targetPath)
	}
	if !targetInfo.IsDir() || !isMacApplicationBundle(targetPath) {
		return "", fmt.Errorf("shortcut target is not an application bundle: %s", targetPath)
	}
	logger.Log("resolveMacApplicationPath: resolved application bundle %s", targetPath)
	return targetPath, nil
}

/**
 * Resolve the directory for a per-user macOS shortcut location.
 *
 * @param homeDir current user home directory
 * @param shortcutLocation requested destination location
 * @return On success, destination directory and nil; on failure, an error for an unsupported location.
 */
func getMacShortcutTargetDir(homeDir, shortcutLocation string) (string, error) {
	// Select the user's Desktop for direct application access.
	if shortcutLocation == metadata.ShortcutLocDesktop {
		return filepath.Join(homeDir, "Desktop"), nil
	}
	// Select the per-user Applications hierarchy indexed by Finder and Spotlight.
	if shortcutLocation == metadata.ShortcutLocUserAppDir {
		return filepath.Join(homeDir, "Applications", "SiliconLabs"), nil
	}
	return "", fmt.Errorf("unsupported macOS shortcut location: %s", shortcutLocation)
}

/**
 * Validate a macOS proxy label before using it as a bundle filename.
 *
 * @param shortcutLabel application proxy label
 * @return On success, nil; on failure, an error for an unsafe label.
 */
func validateMacShortcutLabel(shortcutLabel string) error {
	// Reject empty and path-like labels before constructing an output path.
	if shortcutLabel == "" || shortcutLabel == "." || shortcutLabel == ".." ||
		strings.ContainsAny(shortcutLabel, `/\:`) {
		return fmt.Errorf("invalid macOS shortcut label: %q", shortcutLabel)
	}
	return nil
}

/**
 * Report whether a path names a macOS application bundle.
 *
 * @param path filesystem path to inspect
 * @return On success, true for a `.app` suffix; on failure, false for every other suffix.
 */
func isMacApplicationBundle(path string) bool {
	// Compare the extension case-insensitively for bundle names from metadata.
	return strings.EqualFold(filepath.Ext(filepath.Clean(path)), ".app")
}

/**
 * Build the persistent metadata key for a macOS proxy.
 *
 * @param shortcutLocation requested proxy destination
 * @param shortcutLabel application proxy label
 * @return On success, a location-and-label key; on failure, no error is possible.
 */
func macShortcutMapKey(shortcutLocation, shortcutLabel string) string {
	// Keep map keys aligned with normalized proxy bundle names.
	normalizedShortcutLabel := strings.ReplaceAll(shortcutLabel, " ", "_")
	return fmt.Sprintf("%s:%s", shortcutLocation, normalizedShortcutLabel)
}

/**
 * Delete an existing Unix shortcut file, symlink, or directory.
 *
 * @param targetPath shortcut path which may or may not exist
 * @return On success, nil; on failure, an error while inspecting or removing the shortcut.
 */
func deleteExistingUnixShortcut(targetPath string) error {
	// get info about existing shortcut
	targetPathInfo, destpathInfoErr := os.Lstat(targetPath)

	// when error is Not Exist error, report it
	if destpathInfoErr != nil && !os.IsNotExist(destpathInfoErr) {
		err := fmt.Errorf("failed to identify shortcut '%v'. Reason: %v", targetPath, destpathInfoErr)
		logger.LogError("deleteExistingUnixShortcut: %v", err)
		return err
	}
	// confirm path is to shortcut and not real application
	if destpathInfoErr == nil && targetPathInfo != nil {
		if (targetPathInfo.Mode() & os.ModeSymlink) != 0 {
			// delete existing symlink
			logger.Log("deleteExistingUnixShortcut: remove file at %s", targetPath)
			if rmErr := os.Remove(targetPath); rmErr != nil {
				err := fmt.Errorf("failed to remove old symlink '%v'. Reason: %v", targetPath, rmErr)
				logger.LogError("deleteExistingUnixShortcut: %v", err)
				return err
			}
		} else if (targetPathInfo.Mode() & os.ModeDir) != 0 {
			// delete existing directory
			logger.Log("deleteExistingUnixShortcut: remove dir at %s", targetPath)
			if rmErr := os.RemoveAll(targetPath); rmErr != nil {
				err := fmt.Errorf("failed to remove old directory '%v'. Reason: %v", targetPath, rmErr)
				logger.LogError("deleteExistingUnixShortcut: %v", err)
				return err
			}
		}
	}
	return nil
}

/**
 * Create a macOS proxy application bundle for an installed application.
 *
 * @param shortcutDir directory in which to create the proxy bundle
 * @param shortcutName proxy bundle name without `.app`
 * @param id installed package ID used for logging
 * @param targetPath installed `.app` bundle path to launch
 * @param iconPath optional configured icon path used when the target bundle omits one
 * @return On success, proxy bundle path and nil; on failure, an empty path and an error.
 */
func createShortcutBundle(shortcutDir, shortcutName, id, targetPath, iconPath string) (string, error) {
	logger.Log("Creating Mac shortcut, createShortcutBundle shortcutDir: %s shortcutName: %s id: %s targetPath: %s",
		shortcutDir, shortcutName, id, targetPath)

	// Normalize only the filesystem bundle name while preserving the display metadata.
	shortcutBundleName := strings.ReplaceAll(shortcutName, " ", "_")
	if !isMacApplicationBundle(shortcutBundleName) {
		shortcutBundleName += ".app"
	}
	shortcutBundle := filepath.Join(shortcutDir, shortcutBundleName)

	// Remove any existing shortcut (symlink, file, or directory) to avoid conflicts.
	if err := os.RemoveAll(shortcutBundle); err != nil {
		logger.LogError("createShortcutBundle: remove existing bundle %s: %v", shortcutBundle, err)
		return "", fmt.Errorf("remove existing shortcut bundle %s: %w", shortcutBundle, err)
	}

	execDir := filepath.Join(shortcutBundle, "Contents", "MacOS")
	if err := os.MkdirAll(execDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %s: %v", execDir, err)
	}

	// Create run.sh script in execDir
	if err := createBundleScript(execDir, targetPath); err != nil {
		return "", fmt.Errorf("failed to create run.sh script in execDir %s: for targetPath %s. Reason: %v", execDir, targetPath, err)
	}
	logger.Log("Created run.sh script in execDir %s for targetPath %s", execDir, targetPath)

	// Grab the icon
	iconName, err := grabTheIcon(targetPath, shortcutBundle, iconPath)
	if err != nil {
		iconName = ""
		logger.LogError("icon not found in targetPath %s: for shortcutBundle %s. Reason: %v", targetPath, shortcutBundle, err)
	}
	logger.Log("Icon name: %s", iconName)

	// Create Info.plist file in Contents directory
	if err := createInfoPlist(shortcutBundle, shortcutName, iconName); err != nil {
		return "", fmt.Errorf("failed to create Info.plist in shortcutBundle %s: for shortcutName %s. Reason: %v", shortcutBundle, shortcutName, err)
	}
	logger.Log("Created Info.plist in shortcutBundle %s for shortcutName %s", shortcutBundle, shortcutName)

	return shortcutBundle, nil
}

/**
 * Create the executable script inside a macOS proxy bundle.
 *
 * @param execDir proxy bundle `Contents/MacOS` directory
 * @param targetPath installed application bundle to open
 * @return On success, nil; on failure, an error writing the script.
 */
func createBundleScript(execDir, targetPath string) error {
	// Build a shell-quoted `open` invocation so paths with spaces remain intact.
	runScriptPath := filepath.Join(execDir, "run.sh")
	runScriptContent := fmt.Sprintf("#!/bin/bash\nopen -- %s\n", strconv.Quote(targetPath))
	if err := os.WriteFile(runScriptPath, []byte(runScriptContent), 0755); err != nil {
		logger.LogError("createBundleScript: write %s: %v", runScriptPath, err)
		return err
	}
	logger.Log("createBundleScript: created %s", runScriptPath)
	return nil
}

/**
 * Create the Info.plist for a macOS proxy application bundle.
 *
 * @param shortcutBundle proxy bundle path
 * @param shortcutName proxy display name
 * @param iconName optional copied icon filename
 * @return On success, nil; on failure, an error writing the plist.
 */
func createInfoPlist(shortcutBundle, shortcutName, iconName string) error {
	const infoPlistTemplateIcon = `<?xml version="1.0" encoding="UTF-8"?>
	<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
	 "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
	<plist version="1.0">
	<dict>
		<key>CFBundleExecutable</key>
		<string>run.sh</string>
	
		<key>CFBundleIdentifier</key>
		<string>%s</string>
	
		<key>CFBundleIconFile</key>
		<string>%s</string>
	
		<key>CFBundleName</key>
		<string>%s</string>
	
		<key>CFBundleDisplayName</key>
		<string>%s</string>
	
		<key>CFBundlePackageType</key>
		<string>APPL</string>
	
		<key>CFBundleVersion</key>
		<string>1.0</string>
	
		<key>CFBundleShortVersionString</key>
		<string>1.0</string>
	</dict>
	</plist>
	`
	const infoPlistTemplateNoIcon = `<?xml version="1.0" encoding="UTF-8"?>
	<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
	 "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
	<plist version="1.0">
	<dict>
		<key>CFBundleExecutable</key>
		<string>run.sh</string>
	
		<key>CFBundleIdentifier</key>
		<string>%s</string>
	
		<key>CFBundleName</key>
		<string>%s</string>
	
		<key>CFBundleDisplayName</key>
		<string>%s</string>
	
		<key>CFBundlePackageType</key>
		<string>APPL</string>
	
		<key>CFBundleVersion</key>
		<string>1.0</string>
	
		<key>CFBundleShortVersionString</key>
		<string>1.0</string>
	</dict>
	</plist>
	`
	const bundleIdentifierPrefix = "com.silabs.slt.launcher."

	// Escape user-controlled metadata before inserting it into XML templates.
	escapedShortcutName := escapePlistText(shortcutName)
	escapedIconName := escapePlistText(iconName)
	bundleSuffix := strings.ToLower(strings.ReplaceAll(shortcutName, " ", ""))
	bundleIdentifier := bundleIdentifierPrefix + bundleSuffix
	contentsDir := filepath.Join(shortcutBundle, "Contents")
	infoPlistPath := filepath.Join(contentsDir, "Info.plist")
	infoPlistData := ""
	if iconName != "" {
		infoPlistData = fmt.Sprintf(infoPlistTemplateIcon, escapePlistText(bundleIdentifier), escapedIconName, escapedShortcutName, escapedShortcutName)
	} else {
		infoPlistData = fmt.Sprintf(infoPlistTemplateNoIcon, escapePlistText(bundleIdentifier), escapedShortcutName, escapedShortcutName)
	}
	if err := os.WriteFile(infoPlistPath, []byte(infoPlistData), 0644); err != nil {
		logger.LogError("createInfoPlist: write %s: %v", infoPlistPath, err)
		return err
	}
	logger.Log("createInfoPlist: created %s", infoPlistPath)
	return nil
}

/**
 * Escape text inserted into an XML plist value.
 *
 * @param value source text
 * @return On success, XML-escaped text; on failure, the original text because escaping cannot fail for strings.
 */
func escapePlistText(value string) string {
	// Encode XML special characters before formatting plist templates.
	var builder strings.Builder
	_ = xml.EscapeText(&builder, []byte(value))
	return builder.String()
}

/**
 * Copy an application icon into a macOS proxy bundle when available.
 *
 * @param targetPath installed application bundle path
 * @param shortcutBundle proxy bundle receiving the icon
 * @param fallbackIconPath configured icon path used when CFBundleIconFile is empty
 * @return On success, copied icon filename or an empty name; on failure, an error locating or copying the icon.
 */
func grabTheIcon(targetPath, shortcutBundle, fallbackIconPath string) (string, error) {
	// Read Info.plist from target app bundle
	targetInfoPlist := filepath.Join(targetPath, "Contents", "Info.plist")

	iconName, err := ReadCFBundleIconFile(targetInfoPlist)
	if err != nil {
		return "", err
	}

	// Use the configured icon path when the target bundle declares an empty icon name.
	if iconName == "" {
		if fallbackIconPath == "" {
			return "", nil
		}
		iconName = filepath.Base(fallbackIconPath)
	} else {
		// Remove .icns extension if present (CFBundleIconFile may or may not include it).
		iconName = strings.TrimSuffix(iconName, ".icns")
		fallbackIconPath = filepath.Join(targetPath, "Contents", "Resources", iconName+".icns")
		iconName += ".icns"
	}

	// Copy the selected icon into the proxy bundle.
	targetIconPath := fallbackIconPath
	shortcutResourcesDir := filepath.Join(shortcutBundle, "Contents", "Resources")
	shortcutIconPath := filepath.Join(shortcutResourcesDir, iconName)

	// Check if icon exists in target app
	if _, err := os.Stat(targetIconPath); os.IsNotExist(err) {
		// Icon file doesn't exist, return empty (not an error)
		logger.Log("Icon file not found at %s, skipping icon copy", targetIconPath)
		return "", nil
	}

	// Create Resources directory in shortcut bundle
	if err := os.MkdirAll(shortcutResourcesDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create Resources directory: %w", err)
	}

	// Copy icon file
	if err := copyIconFile(targetIconPath, shortcutIconPath); err != nil {
		return "", fmt.Errorf("failed to copy icon file: %w", err)
	}

	logger.Log("Copied icon from %s to %s", targetIconPath, shortcutIconPath)
	return iconName, nil
}

/**
 * Read the CFBundleIconFile value from an application Info.plist.
 *
 * @param plistPath application Info.plist path
 * @return On success, icon filename and nil; on failure, an empty name and an error.
 */
func ReadCFBundleIconFile(plistPath string) (string, error) {
	type element struct {
		XMLName xml.Name
		Value   string `xml:",chardata"`
	}
	type dict struct {
		Elements []element `xml:",any"`
	}
	type plist struct {
		Dict dict `xml:"dict"`
	}

	data, err := os.ReadFile(plistPath)
	if err != nil {
		return "", fmt.Errorf("failed to read Info.plist from %s: %w", plistPath, err)
	}

	var p plist
	if err := xml.Unmarshal(data, &p); err != nil {
		return "", fmt.Errorf("failed to unmarshal Info.plist from %s: %w", plistPath, err)
	}

	for i := 0; i < len(p.Dict.Elements)-1; i++ {
		if p.Dict.Elements[i].XMLName.Local == "key" &&
			p.Dict.Elements[i].Value == "CFBundleIconFile" &&
			p.Dict.Elements[i+1].XMLName.Local == "string" {
			return p.Dict.Elements[i+1].Value, nil
		}
	}

	return "", fmt.Errorf("CFBundleIconFile not found in %s", plistPath)
}

/**
 * Copy an icon file into a proxy bundle.
 *
 * @param src source icon file path
 * @param dst destination icon file path
 * @return On success, nil; on failure, an error opening, copying, or syncing the file.
 */
func copyIconFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file %s: %w", src, err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	return destFile.Sync()
}
