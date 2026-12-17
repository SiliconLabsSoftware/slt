/*******************************************************************************
 * @file
 * @brief Linux desktop shortcut generation and target directory resolution.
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
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
)

// Error Messages
const CREATE_SHORTCUT_LINUX_ERR_TMPL = "Failed to create shortcut. Reason: %v"

var LINUX_FAIL_IDENTIFY_FILE string = "Failed to identify .desktop file '%v'. Reason: %v\n"
var LINUX_FAIL_REMOVE_FILE string = "Failed to remove old .desktop file '%v'. Reason: %v"
var LINUX_CREATE_DSKTP_FILE_ERR string = "Failed to create shortcut .desktop file: %s. Reason: %v"

// CONSTANTS
const LINUX_DESKTOP_FILE_EXT string = ".desktop"

// GLOBAL VAR FOR TESTS
var TEST_SHORTCUT_DEL_EXIST_ID_ERR_MSG string = ""
var TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG string = ""
var TEST_SHORTCUT_CREATE_FILE_FAIL_ERR_MSG string = ""
var TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH string = ""
var TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT string = ""
var TEST_SHORTCUT_SET_ATTR_FILE_ERR string = ""

var linuxGnomeFolderApplicationsDirFn = linuxGnomeFolderGetApplicationsDir
var linuxGnomeFolderWalkDirFn = filepath.WalkDir
var linuxGnomeFolderCreateTempFn = os.CreateTemp
var linuxGnomeFolderWriteStringFn = func(file *os.File, content string) (int, error) {
	return file.WriteString(content)
}
var linuxGnomeFolderChmodFn = os.Chmod
var linuxGnomeFolderRemoveFn = os.Remove
var linuxGnomeFolderCreateScriptFileFn = linuxGnomeFolderCreateScriptFile
var linuxGnomeFolderCreateCommandFn = func(name string, args ...string) (*exec.Cmd, error) {
	return exec.Command(name, args...), nil
}
var linuxGnomeFolderExecuteCommandFn = linuxGnomeFolderExecuteCommand
var linuxGnomeFolderGetRemoveScriptContentFn = linuxGnomeFolderGetRemoveScriptContent

/**
 * Create .desktop shortcuts to installed applications on Linux.
 *
 * NB: shortcut creation solution was inspired by
 * https://askubuntu.com/questions/1218954/desktop-files-allow-launching-set-this-via-cli
 *
 * @param pkg package with the installed application path
 * @param shortcuts shortcut specifications to create
 * @return On success, nil; on failure, error for failure.
 */
func createLinuxShortcut(pkg *metadata.LocalPackage, shortcuts []metadata.PackageShortcutConfig) error {
	if len(shortcuts) == 0 {
		// Clear stale metadata when no Linux launcher is requested.
		pkg.Shortcuts = nil
		logger.LogError(CREATE_SHORTCUT_LINUX_ERR_TMPL, "Shortcut list is empty")
		return fmt.Errorf(CREATE_SHORTCUT_LINUX_ERR_TMPL, "Shortcut list is empty")
	}

	// Resolve the current user's home directory once for all shortcut targets.
	userHomeDir, err := getUserHomeDirPosixFn()
	if err != nil {
		logger.LogError("Failed to get path to user home directory. Reason: %v", err)
		return fmt.Errorf("failed to get path to user home directory. Reason: %v", err)
	}

	// Stage unique created paths so package metadata is updated only after all creations succeed.
	shortcutPaths := make([]string, 0)
	createdOutputs := make(map[string]struct{})
	for _, shortcut := range shortcuts {
		// Parse the executable specification and requested output locations.
		shortcutSpec, err := parseLinuxShortcutSpec(shortcut)
		if err != nil {
			logger.LogError("Failed to parse Linux shortcut %q. Reason: %v", shortcut, err)
			return err
		}
		shortcutPath := shortcutSpec.executablePath
		shortcutName := shortcutSpec.label
		if shortcutName == "" {
			_, shortcutName = parseShortcutPathAndName(shortcutSpec.executablePath, pkg)
		}
		normalizedShortcutName := normalizeShortcutName(shortcutName)
		iconPath := ""
		if shortcutSpec.iconPath != "" {
			iconPath = filepath.Join(pkg.Path, shortcutSpec.iconPath)
		}

		// Resolve the installed executable path, retaining the legacy basename fallback.
		appExePath := getUnixAppPath(pkg.Path, shortcutPath)
		if _, err := os.Stat(appExePath); err != nil {
			appExePath = filepath.Join(pkg.Path, filepath.Base(appExePath))
			if _, err := os.Stat(appExePath); err != nil {
				err := fmt.Errorf("cannot create shortcut - path does not exist: %s", appExePath)
				logger.LogError("%v", err)
				return err
			}
		}
		logger.Log("Creating Linux shortcuts for executable %s at locations %v", appExePath, shortcutSpec.locations)

		// Build the launcher content with the user-facing shortcut name.
		desktopFileContent := createDesktopFileContent(shortcutName, appExePath, iconPath)

		for _, shortcutLocation := range shortcutSpec.locations {

			// Resolve and create the requested target directory.
			targetDir, err := getLinuxShortcutTargetDir(userHomeDir, shortcutLocation)
			if err != nil {
				logger.LogError("Failed to resolve Linux shortcut location %q. Reason: %v", shortcutLocation, err)
				return err
			}
			if err := os.MkdirAll(targetDir, 0755); err != nil {
				err := fmt.Errorf("failed to create shortcut directory %s: %v", targetDir, err)
				logger.LogError("%v", err)
				return err
			}

			// Create or replace the launcher file in the resolved destination.
			switch shortcutLocation {
			case metadata.ShortcutLocUserLocalAppVirtualFolder:
				// use -Dir- to distinguish shortcuts included in virtual directory using gsettings cmds
				normalizedShortcutName = "SiliconLabs-Dir-" + normalizedShortcutName
			case metadata.ShortcutLocUserLocalAppDir:
				normalizedShortcutName = "SiliconLabs-" + normalizedShortcutName
			}
			targetPath, err := createUnixShortcutPathLinux(targetDir, normalizedShortcutName)
			if err != nil {
				logger.LogError(CREATE_SHORTCUT_LINUX_ERR_TMPL, err)
				return err
			}
			desktopFilePath := targetPath + LINUX_DESKTOP_FILE_EXT
			if err := deleteExistingLinuxShortcut(desktopFilePath); err != nil {
				logger.LogError(CREATE_SHORTCUT_LINUX_ERR_TMPL, err)
				return err
			}
			if err := createDesktopFile(desktopFilePath, desktopFileContent); err != nil {
				logger.LogError(CREATE_SHORTCUT_LINUX_ERR_TMPL, err)
				return err
			}

			// Mark Desktop files as trusted so they can be launched directly.
			if shortcutLocation == metadata.ShortcutLocDesktop {
				if err := setDesktopFileTrustStatus(desktopFilePath); err != nil {
					logger.LogError(CREATE_SHORTCUT_LINUX_ERR_TMPL, err)
					return err
				}
			}

			// Retain each distinct location/application output for later update and removal.
			shortcutKey := linuxShortcutMapKey(shortcutLocation, normalizedShortcutName)
			if _, alreadyRecorded := createdOutputs[shortcutKey]; !alreadyRecorded {
				createdOutputs[shortcutKey] = struct{}{}
				shortcutPaths = append(shortcutPaths, desktopFilePath)
			}
			logger.Log("Created Linux shortcut at %s", desktopFilePath)
		}
	}

	// Save array-compatible metadata only after every requested shortcut was created successfully.
	pkg.Shortcuts = shortcutPaths
	return nil
}

var getUserHomeDirPosixFn = getUserHomeDirPosix
var getLinuxDesktopDirFromEnvFn = getLinuxDesktopDirFromEnv
var getLinuxDesktopDirFromCommandFn = getLinuxDesktopDirFromCommand

/**
 * Hold the parsed executable, optional icon, and locations for a Linux shortcut.
 */
type linuxShortcutSpec struct {
	executablePath string
	label          string
	iconPath       string
	locations      []string
}

/**
 * Parse a Linux shortcut specification and its requested destinations.
 *
 * @param shortcut typed shortcut configuration from package metadata
 * @return On success, parsed shortcut specification; on failure, an error describing invalid metadata.
 */
func parseLinuxShortcutSpec(shortcut metadata.PackageShortcutConfig) (linuxShortcutSpec, error) {
	// Read the target path and optional label directly from typed metadata.
	executablePath := strings.TrimSpace(shortcut.TargetPath)
	if executablePath == "" {
		return linuxShortcutSpec{}, fmt.Errorf("Linux shortcut executable path is empty")
	}

	// Default configurations without valid locations to the user-local applications directory.
	defaultLocations := []string{metadata.ShortcutLocUserLocalAppDir}
	locations := defaultLocations
	if len(shortcut.Locations) > 0 {
		locations = make([]string, 0, len(shortcut.Locations))
		for _, location := range shortcut.Locations {
			location = strings.TrimSpace(location)
			if location == "" {
				logger.LogError("Skipping empty Linux shortcut location for %s", executablePath)
				continue
			}
			isValidLocation := location == metadata.ShortcutLocDesktop ||
				location == metadata.ShortcutLocUserLocalAppDir ||
				location == metadata.ShortcutLocUserLocalAppVirtualFolder
			if !isValidLocation {
				logger.LogError("Skipping unsupported Linux shortcut location %q for %s", location, executablePath)
				continue
			}
			locations = append(locations, location)
		}
		if len(locations) == 0 {
			locations = defaultLocations
		}
	}
	// Normalize the configured label for Linux desktop-entry naming.
	shortcutLabel := strings.ReplaceAll(strings.TrimSpace(shortcut.Label), " ", "_")
	logger.Log("Parsed Linux shortcut %q with locations %v", executablePath, locations)
	return linuxShortcutSpec{
		executablePath: executablePath,
		label:          shortcutLabel,
		iconPath:       strings.TrimSpace(shortcut.IconPath),
		locations:      locations,
	}, nil
}

/**
 * Resolve the directory for a Linux shortcut location.
 *
 * @param userHomeDir current user's home directory
 * @param shortcutLocation requested shortcut location
 * @return On success, target directory and nil; on failure, error for failure.
 */
func getLinuxShortcutTargetDir(userHomeDir, shortcutLocation string) (string, error) {
	// Resolve the localized Desktop directory before using the home directory fallback.
	if shortcutLocation == metadata.ShortcutLocDesktop {
		if targetDir := getLinuxDesktopDirFromEnvFn(); targetDir != "" {
			logger.Log("Resolved Linux Desktop shortcut directory from XDG_DESKTOP_DIR: %s", targetDir)
			return targetDir, nil
		}

		targetDir, err := getLinuxDesktopDirFromCommandFn()
		if err == nil && targetDir != "" {
			logger.Log("Resolved Linux Desktop shortcut directory from xdg-user-dir: %s", targetDir)
			return targetDir, nil
		}
		if err != nil {
			logger.Log("Failed to resolve Linux Desktop shortcut directory with xdg-user-dir. Reason: %v", err)
		} else {
			logger.Log("xdg-user-dir returned no Linux Desktop shortcut directory")
		}

		logger.Log("Falling back to user home directory for Linux Desktop shortcut directory: %s", userHomeDir)
		return userHomeDir, nil
	}

	// Resolve the XDG data home before creating the application-menu hierarchy.
	if shortcutLocation == metadata.ShortcutLocUserLocalAppDir ||
		shortcutLocation == metadata.ShortcutLocUserLocalAppVirtualFolder {
		// XDG_DATA_HOME defines the base directory relative to which
		// user-specific data files should be stored
		xdgDataHome := strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))
		if xdgDataHome == "" {
			// fallback to default if XDG_DATA_HOME is not set, e.g. typically ~/.local/share
			xdgDataHome = filepath.Join(userHomeDir, ".local", "share")
		}
		targetDir := filepath.Join(xdgDataHome, "applications")
		logger.Log("Resolved Linux application shortcut directory: %s", targetDir)
		return targetDir, nil
	}

	return "", fmt.Errorf("unsupported Linux shortcut location: %s", shortcutLocation)
}

/**
 * Get the Linux Desktop directory configured by XDG_DESKTOP_DIR.
 *
 * @return Configured Desktop directory, or an empty string when the variable is unset or empty.
 */
func getLinuxDesktopDirFromEnv() string {
	// Read and normalize the optional XDG Desktop directory override.
	targetDir := strings.TrimSpace(os.Getenv("XDG_DESKTOP_DIR"))
	if targetDir == "" {
		logger.Log("XDG_DESKTOP_DIR is not set or is empty")
		return ""
	}

	// Record the configured directory to aid shortcut troubleshooting.
	logger.Log("Read Linux Desktop shortcut directory from XDG_DESKTOP_DIR: %s", targetDir)
	return targetDir
}

/**
 * Get the Linux Desktop directory reported by xdg-user-dir.
 *
 * @return On success, Desktop directory and nil; on failure, an error from xdg-user-dir.
 */
func getLinuxDesktopDirFromCommand() (string, error) {
	// Execute the XDG utility that reports the user's localized Desktop directory.
	output, err := exec.Command("xdg-user-dir", "DESKTOP").Output()
	if err != nil {
		logger.Log("xdg-user-dir DESKTOP failed. Reason: %v", err)
		return "", err
	}

	// Normalize command output before returning it to the shortcut resolver.
	targetDir := strings.TrimSpace(string(output))
	if targetDir == "" {
		logger.Log("xdg-user-dir DESKTOP returned no directory")
		return "", nil
	}

	// Record the resolved directory to aid shortcut troubleshooting.
	logger.Log("xdg-user-dir DESKTOP returned: %s", targetDir)
	return targetDir, nil
}

/**
 * Normalize a shortcut name for use in a filename and metadata key.
 *
 * @param shortcutName user-facing shortcut name
 * @return On success, normalized shortcut name; on failure, error for failure.
 */
func normalizeShortcutName(shortcutName string) string {
	// Replace spaces and remove shell-significant punctuation from generated filenames.
	const linuxShellSpecialCharacters = "\"'`\\$|&;<>()[\\]*?~#=%!{}"
	return strings.Map(func(character rune) rune {
		if character == ' ' {
			return '_'
		}
		if character == '\t' || character == '\n' || character == '\r' ||
			strings.ContainsRune(linuxShellSpecialCharacters, character) {
			return -1
		}
		return character
	}, shortcutName)
}

/**
 * Create the metadata key for a Linux shortcut.
 *
 * @param shortcutLocation requested shortcut location
 * @param shortcutName normalized shortcut name
 * @return On success, location-and-application key; on failure, error for failure.
 */
func linuxShortcutMapKey(shortcutLocation, shortcutName string) string {
	// Keep each launcher distinct when a package contains multiple applications.
	return fmt.Sprintf("%s:%s", shortcutLocation, shortcutName)
}

/**
 * Resolve the current user's POSIX home directory.
 *
 * @return On success, user home directory and nil; on failure, error for failure.
 */
func getUserHomeDirPosix() (string, error) {
	// Resolve the current user's home directory from the operating system.
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		err := fmt.Errorf("failed to get user home directory: %v", err)
		logger.LogError("%v", err)
		return "", err
	}
	logger.Log("Resolved user home directory: %s", userHomeDir)
	return userHomeDir, nil
}

/**
 * Create a Linux shortcut base path in a target directory.
 *
 * @param targetDir destination directory for the shortcut
 * @param shortcutLabel normalized shortcut filename without extension
 * @return On success, shortcut base path and nil; on failure, error for failure.
 */
func createUnixShortcutPathLinux(targetDir, shortcutLabel string) (string, error) {
	// Join the target directory and shortcut label before adding the file extension.
	targetPath := filepath.Join(targetDir, shortcutLabel)
	//logger.Log("Created Linux shortcut base path: %s", targetPath)
	return targetPath, nil
}

/**
 * Create escaped .desktop file content for an application launcher.
 *
 * @param shortcutName label shown in the application launcher
 * @param appPath absolute executable path launched by the entry
 * @param iconPath optional absolute icon path shown by the application launcher
 * @return On success, escaped .desktop file content; on failure, error for failure.
 */
func createDesktopFileContent(shortcutName, appPath, iconPath string) string {
	// Escape desktop-entry string values before interpolating package-controlled data.
	escapedName := escapeDesktopEntryString(shortcutName)
	escapedExecPath := escapeDesktopEntryExecPath(appPath)
	escapedWorkingDir := escapeDesktopEntryString(filepath.Dir(appPath))
	desktopFileContent := fmt.Sprintf(`[Desktop Entry]
Name=%s
Exec=%s
Path=%s
Terminal=false
Type=Application
Version=1.0`, escapedName, escapedExecPath, escapedWorkingDir)
	if iconPath != "" {
		desktopFileContent += "\nIcon=" + escapeDesktopEntryString(iconPath)
	}
	return desktopFileContent
}

/**
 * Escape a string value for a .desktop entry field.
 *
 * @param value desktop-entry string value to escape
 * @return On success, escaped desktop-entry string; on failure, error for failure.
 */
func escapeDesktopEntryString(value string) string {
	// Escape backslashes first, then control characters that could split or corrupt an entry.
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, "\r", `\r`)
	value = strings.ReplaceAll(value, "\t", `\t`)
	return value
}

/**
 * Escape a filesystem path used by a .desktop entry field.
 *
 * @param value filesystem path to escape
 * @return escaped path with spaces represented as backslash-space
 */
func escapeDesktopEntryPath(value string) string {
	value = escapeDesktopEntryString(value)
	return strings.ReplaceAll(value, " ", `\ `)
}

/**
 * Escape an executable path for the Exec field of a .desktop entry.
 *
 * @param appPath absolute executable path to escape
 * @return On success, quoted and escaped Exec value; on failure, error for failure.
 */
func escapeDesktopEntryExecPath(appPath string) string {
	// Quote the path and escape the Exec grammar's special characters and literal field-code marker.
	escapedPath := escapeDesktopEntryString(appPath)
	escapedPath = strings.ReplaceAll(escapedPath, `"`, `\"`)
	escapedPath = strings.ReplaceAll(escapedPath, "`", "\\`")
	escapedPath = strings.ReplaceAll(escapedPath, "$", `\$`)
	escapedPath = strings.ReplaceAll(escapedPath, "%", "%%")
	return `"` + escapedPath + `"`
}

/*
Delete existing shortcut on Linux
@param desktopFilePath path to .desktop shortcut, which may or may not exist
@return error while verifying existing shortcut existence or removing
existing shorttcut
*/
func deleteExistingLinuxShortcut(desktopFilePath string) error {
	// get info about existing file
	targetPathInfo, destpathInfoErr := os.Stat(desktopFilePath)

	// Unit Test: inject error to test error handling
	if len(TEST_SHORTCUT_DEL_EXIST_ID_ERR_MSG) > 0 {
		destpathInfoErr = errors.New(TEST_SHORTCUT_DEL_EXIST_ID_ERR_MSG)
	}

	// when error is not 'Not Exist' error, report it
	if destpathInfoErr != nil && !errors.Is(destpathInfoErr, fs.ErrNotExist) {
		return fmt.Errorf(LINUX_FAIL_IDENTIFY_FILE, desktopFilePath, destpathInfoErr)
	}
	// delete existing file if it exists
	if targetPathInfo != nil {
		// remove old .desktop file
		rmErr := os.Remove(desktopFilePath)
		// Unit Test: inject error message for test flow
		if len(TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG) > 0 {
			rmErr = errors.New(TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG)
		}
		if rmErr != nil {
			return fmt.Errorf(LINUX_FAIL_REMOVE_FILE, desktopFilePath, rmErr)
		}
	}

	return nil
}

/*
Create .desktop file on user Desktop

@param desktopFilePath path to .desktop file
@param desktopFileContent content for .desktop file
@return on success, error is nil; on failure, error indicates causes for failure
*/
func createDesktopFile(desktopFilePath, desktopFileContent string) error {

	// create empty file .desktop with write perm
	writeFileErr := os.WriteFile(desktopFilePath, []byte(desktopFileContent), 0775)

	// Unit Test: inject error to test error handling flow
	if len(TEST_SHORTCUT_CREATE_FILE_FAIL_ERR_MSG) > 0 {
		writeFileErr = errors.New(TEST_SHORTCUT_CREATE_FILE_FAIL_ERR_MSG)
	}

	// Check for failure to create file with content
	if writeFileErr != nil {
		return fmt.Errorf(LINUX_CREATE_DSKTP_FILE_ERR, desktopFilePath, writeFileErr)
	}

	return nil
}

/*
Set trust status on .desktop file to allow user to launch the application by
double-clicking it. This is equivalent to manual process of right-click
.desktop file > Allow Launching option

NB: GIO command - https://manpages.ubuntu.com/manpages/focal/man1/gio.1.html

@param desktopFilePath path to .desktop file
@return on success, error is nil; on failure, error with cause for failure
*/
func setDesktopFileTrustStatus(desktopFilePath string) error {
	// PATH - find application 'gio' on PATH
	gioExePath, gioExePathErr := exec.LookPath("gio")

	// Unit Test: set path to gio app for unit tests
	if len(gioExePath) == 0 && len(TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH) > 0 {
		gioExePath = TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH
		gioExePathErr = nil
	}

	if gioExePathErr != nil {
		return fmt.Errorf("Failed to find app 'gio' on PATH. Reason: %v", gioExePathErr)
	}

	// ARGS - prepare gio arguments
	gioArgs := []string{"set", desktopFilePath, "metadata::trusted", "true"}

	// CREATE - create command with args
	cmd := exec.Command(gioExePath, gioArgs...)

	// EXECUTE - execute command and get output from stdout & stderr combined
	cmdOutput, cmdErr := cmd.CombinedOutput()

	// Unit Tests - set output from global vars to test flow of execution
	if len(TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT) > 0 {
		cmdOutput = []byte(TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT)
		cmdErr = nil
	}
	if len(TEST_SHORTCUT_SET_ATTR_FILE_ERR) > 0 {
		cmdOutput = []byte("")
		cmdErr = errors.New(TEST_SHORTCUT_SET_ATTR_FILE_ERR)
	}
	if cmdErr != nil {
		return fmt.Errorf("Failure setting trust attribute on file '%s'. Reason: %v", desktopFilePath, cmdErr)
	}

	// CHECK - review output. on success, expect empty string. on error, find
	// error string
	if len(cmdOutput) > 0 {
		cmdOutputLc := strings.ToLower(string(cmdOutput))
		if strings.Contains(cmdOutputLc, "error") || strings.Contains(cmdOutputLc, "fail") {
			return fmt.Errorf("Failure setting trust attribute on file '%s'. Output: %v", desktopFilePath, string(cmdOutput))
		}
	}

	return nil
}

/*
Parse shortcut parse into separate parts when it is formatted as
<relative/path/to/application>:<shortcutName>.

NB: On Mac & Linux, the path provide by Pkg.Path does not always
point directly to the application; the Pkg.Path, may point to sub-directory
or sibiling directory. To compensate for this discrepancy, the shortcut may include
a relative path to point to the application when concatenated with the base directory
path to the application. The shortcutName is used as the name in the application
shortcut label.
@param shortcut string for shortcut creation
@return pair where 1st entry is relative path to application based on
base directory in Pkg.Path and 2nd entry is shortcut label
*/
func parseShortcutPathAndName(shortcut string, pkg *metadata.LocalPackage) (string, string) {
	// set default to shortcut name
	path := shortcut
	name := shortcut
	if strings.Contains(shortcut, ":") {

		shortcutParts := strings.Split(shortcut, ":")

		if len(shortcutParts) == 2 {
			path = shortcutParts[0]
			name = shortcutParts[1]
		}
	}
	if pkg.Label != "" {
		return path, pkg.Label
	}
	return path, name
}

/**
 * Resolve an application path from the installed package path and shortcut path.
 *
 * Retain pkgPath only when it is an executable file that already names the shortcut.
 * Otherwise, treat pkgPath as a directory and append shortcutPath.
 *
 * @param pkgPath path from installed package metadata
 * @param shortcutPath executable path from shortcut metadata
 * @return resolved application path
 */
func getUnixAppPath(pkgPath string, shortcutPath string) string {
	// Retain an installed executable file that already matches the shortcut path.
	pkgPathInfo, err := os.Stat(pkgPath)
	if err == nil && pkgPathInfo.Mode().IsRegular() &&
		pkgPathInfo.Mode().Perm()&0111 != 0 &&
		strings.HasSuffix(pkgPath, shortcutPath) {
		sourcePath := pkgPath
		return filepath.Clean(sourcePath)
	}

	// Treat package paths that are directories or non-executable files as a base directory.
	return filepath.Clean(filepath.Join(pkgPath, shortcutPath))
}

// =========== SET GNOME FOLDER AFTER CREATE SHORTCUTS ===========

/**
 * Create or refresh the GNOME folder after Linux shortcuts are written.
 *
 * @param localPkgs list of local packages
 * @return error when GNOME folder creation fails
 */
func doLinuxPostCreateShortcuts(localPkgs []metadata.LocalPackage) error {
	return setLinuxGnomeFolderForSilabsShortcuts()
}

/**
 * Configure the GNOME Silicon Labs folder from locally installed desktop launchers.
 *
 * @return an error when discovery, script creation, or execution fails
 */
func setLinuxGnomeFolderForSilabsShortcuts() error {
	// Locate existing user-local application launchers before configuring GNOME.
	applicationsDir := linuxGnomeFolderApplicationsDirFn()
	if applicationsDir == "" {
		logger.Log("Skipping GNOME Silicon Labs folder setup because ~/.local/share/applications does not exist")
		return nil
	}
	logger.Log("Configuring GNOME Silicon Labs folder from %s", applicationsDir)

	// Discover the application-menu launchers intended for the Silicon Labs folder.
	desktopFilenames, err := linuxGnomeFolderGetDesktopFilenames(applicationsDir)
	if err != nil {
		return fmt.Errorf("failed to discover GNOME Silicon Labs desktop launchers: %w", err)
	}
	if len(desktopFilenames) == 0 {
		logger.Log("Skipping GNOME Silicon Labs folder setup because no matching desktop launchers were found")
		return nil
	}

	// Format discovered launchers and build a validated GNOME configuration script.
	desktopFilenamesArray := linuxGnomeFolderGetDesktopFilenamesArray(desktopFilenames)
	scriptContent := linuxGnomeFolderGetAddScriptContent(desktopFilenamesArray)
	if scriptContent == "" {
		return fmt.Errorf("failed to create GNOME folder script from desktop launchers: %s", desktopFilenamesArray)
	}

	// Write the generated script to an executable temporary file.
	scriptPath, err := linuxGnomeFolderCreateScriptFileFn(scriptContent)
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := linuxGnomeFolderRemoveFn(scriptPath); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			logger.LogError("Failed to remove GNOME folder script %s. Reason: %v", scriptPath, removeErr)
		}
	}()

	// Execute the script from the applications directory, with the script's cd as a fallback.
	return linuxGnomeFolderExecuteScript(scriptPath, applicationsDir)
}

/**
 * Execute a GNOME folder script and report its output through the logger.
 *
 * @param scriptPath path to the executable GNOME folder script
 * @param applicationsDir application-menu directory used as the process working directory
 * @return an error when process creation or script execution fails
 */
func linuxGnomeFolderExecuteScript(scriptPath, applicationsDir string) error {
	// Create the process for the generated executable script.
	command, err := linuxGnomeFolderCreateCommandFn(scriptPath)
	if err != nil {
		return fmt.Errorf("failed to create GNOME Silicon Labs folder process: %w", err)
	}

	// Set the process working directory when the applications directory is available.
	if applicationsDir != "" {
		command.Dir = applicationsDir
	}

	// Execute the script while collecting stdout and stderr independently.
	stdout, stderr, err := linuxGnomeFolderExecuteCommandFn(command)
	if len(stderr) > 0 {
		logger.LogError("GNOME Silicon Labs folder script stderr: %s", string(stderr))
	}
	if err != nil {
		logger.LogError("GNOME Silicon Labs folder script failed: %s", string(stdout))
		return fmt.Errorf("failed to execute GNOME Silicon Labs folder script: %w", err)
	}
	logger.Log("GNOME Silicon Labs folder script output: %s", string(stdout))
	return nil
}

/**
 * Locate the user's Linux applications directory when it already exists.
 *
 * @return existing applications directory, or an empty string when it is absent
 */
func linuxGnomeFolderGetApplicationsDir() string {
	// Resolve the current user's standard local applications directory.
	userHomeDir, err := getUserHomeDirPosixFn()
	if err != nil {
		logger.Log("Unable to resolve the Linux GNOME applications directory. Reason: %v", err)
		return ""
	}
	applicationsDir := filepath.Join(userHomeDir, ".local", "share", "applications")

	// Return an empty value when shortcut creation has not created the directory.
	pathInfo, err := os.Stat(applicationsDir)
	if err != nil || !pathInfo.IsDir() {
		return ""
	}
	return applicationsDir
}

/**
 * Find sorted Silicon Labs GNOME-folder desktop filenames beneath a directory.
 *
 * @param applicationsDir root directory containing .desktop launchers
 * @return matching desktop filenames and an error when walking fails
 */
func linuxGnomeFolderGetDesktopFilenames(applicationsDir string) ([]string, error) {
	desktopFilenames := make([]string, 0)

	// Walk the applications directory and retain only regular folder launchers.
	err := linuxGnomeFolderWalkDirFn(applicationsDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}

		// Store only the filename used by GNOME's app-folder apps setting.
		filename := entry.Name()
		if strings.HasPrefix(filename, "SiliconLabs-Dir-") && strings.HasSuffix(filename, LINUX_DESKTOP_FILE_EXT) {
			desktopFilenames = append(desktopFilenames, filename)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Keep the generated apps setting deterministic.
	sort.Strings(desktopFilenames)
	return desktopFilenames, nil
}

/**
 * Format desktop filenames as a GVariant string array for gsettings.
 *
 * @param desktopFilenames sorted desktop filenames
 * @return single-quoted GVariant array, or an empty string for no filenames
 */
func linuxGnomeFolderGetDesktopFilenamesArray(desktopFilenames []string) string {
	if len(desktopFilenames) == 0 {
		return ""
	}

	// Quote each filename for the GVariant string-array representation.
	quotedFilenames := make([]string, 0, len(desktopFilenames))
	for _, filename := range desktopFilenames {
		quotedFilenames = append(quotedFilenames, "'"+filename+"'")
	}
	return "[" + strings.Join(quotedFilenames, ",") + "]"
}

/**
 * Create a temporary executable script file containing GNOME folder configuration.
 *
 * @param scriptContent POSIX shell script content to write
 * @return temporary script path and an error when creation or permission setup fails
 */
func linuxGnomeFolderCreateScriptFile(scriptContent string) (string, error) {
	// Create a uniquely named Bourne-shell script in the system temporary directory.
	scriptFile, err := linuxGnomeFolderCreateTempFn("", "silabsGnomeAppsFolder*.sh")
	if err != nil {
		return "", fmt.Errorf("failed to create GNOME folder script: %w", err)
	}
	scriptPath := scriptFile.Name()

	// Remove the temporary script whenever writing, closing, or chmod fails.
	cleanupOnError := func(cause error) (string, error) {
		_ = scriptFile.Close()
		_ = linuxGnomeFolderRemoveFn(scriptPath)
		return "", cause
	}

	// Write the generated shell content before making the file executable.
	if _, err := linuxGnomeFolderWriteStringFn(scriptFile, scriptContent); err != nil {
		return cleanupOnError(fmt.Errorf("failed to write GNOME folder script: %w", err))
	}
	if err := scriptFile.Close(); err != nil {
		return cleanupOnError(fmt.Errorf("failed to close GNOME folder script: %w", err))
	}
	if err := linuxGnomeFolderChmodFn(scriptPath, 0755); err != nil {
		return cleanupOnError(fmt.Errorf("failed to make GNOME folder script executable: %w", err))
	}
	return scriptPath, nil
}

/**
 * Execute a GNOME folder script and retain stdout and stderr separately.
 *
 * @param command configured process for the generated script
 * @return stdout, stderr, and an execution error
 */
func linuxGnomeFolderExecuteCommand(command *exec.Cmd) ([]byte, []byte, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// Collect both streams so callers can log success and failure details correctly.
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

/**
 * Create a POSIX shell script that recreates the GNOME Silicon Labs app folder.
 *
 * The generated script executes these gsettings commands:
 *   - get org.gnome.desktop.app-folders folder-children
 *   - set org.gnome.desktop.app-folders folder-children <folders> (only when SiliconLabs is absent)
 *   - get org.gnome.desktop.app-folders folder-children (to verify registration)
 *   - set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ name "Silicon Labs"
 *   - set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ translate false
 *   - set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ apps <desktop-files>
 *
 * @param desktopFilenamesArrayStr GVariant string array of .desktop filenames for the folder
 * @return shell script content that configures the GNOME app folder, or empty for invalid input
 */
func linuxGnomeFolderGetAddScriptContent(desktopFilenamesArrayStr string) string {
	validDesktopFilenameArray := regexp.MustCompile(`^\['[A-Za-z0-9._-]+\.desktop'(,'[A-Za-z0-9._-]+\.desktop')*\]$`)
	if !validDesktopFilenameArray.MatchString(desktopFilenamesArrayStr) {
		logger.LogError("Invalid desktop filenames array: %s", desktopFilenamesArrayStr)
		return ""
	}
	// if you modify the script, update the version in the log message
	logger.Log("Generated GNOME Silicon Labs folder add script - version: 10.19.2026")
	const scriptTemplate = `#!/bin/sh

run_gsettings() {
	command_output=$(gsettings "$@" 2>&1)
	command_status=$?
	if [ "$command_status" -ne 0 ]; then
		printf 'Failed to execute: gsettings %s\n%s\n' "$*" "$command_output"
		exit 1
	fi
}

shortcut_list=__SHORTCUT_LIST__

cd "$HOME/.local/share/applications" || {
	printf '%s\n' 'Failed to change to ~/.local/share/applications.'
	exit 1
}

run_gsettings get org.gnome.desktop.app-folders folder-children
folder_children=$command_output

case "$folder_children" in
	*"'SiliconLabs'"*) ;;
	*)
		apps_list=$(
			{
				printf '%s\n' "$folder_children" |
					sed -e 's/^[[:space:]]*\[//' -e 's/\][[:space:]]*$//' |
					tr ',' '\n' |
					sed -n "s/^[[:space:]]*'\([^']*\)'[[:space:]]*$/\1/p"
				printf '%s\n' 'SiliconLabs'
			} |
				LC_ALL=C sort -u |
				sed "s/^/'/; s/$/'/" |
				paste -sd, - |
				sed 's/^/[/; s/$/]/'
		)
		run_gsettings set org.gnome.desktop.app-folders folder-children "$apps_list"
		;;
esac

run_gsettings get org.gnome.desktop.app-folders folder-children
folder_children=$command_output
case "$folder_children" in
	*"'SiliconLabs'"*) ;;
	*)
		printf 'Failed to register SiliconLabs app folder.\n%s\n' "$folder_children"
		exit 1
		;;
esac

run_gsettings set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ name 'Silicon Labs'
run_gsettings set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ translate false
run_gsettings set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ apps "$shortcut_list"

printf '%s\n' 'Successfully created the Silicon Labs GNOME app folder.'
exit 0
`

	// Quote the supplied GVariant list so it is preserved as one shell argument.
	shellShortcutList := "'" + strings.ReplaceAll(desktopFilenamesArrayStr, "'", "'\"'\"'") + "'"
	return strings.ReplaceAll(scriptTemplate, "__SHORTCUT_LIST__", shellShortcutList)
}

// =========== UNSET GNOME FOLDER AFTER REMOVE SHORTCUTS ===========

/**
 * Unset the GNOME Silicon Labs folder after Linux shortcuts are removed.
 *
 * @param localPkgs list of local packages
 * @return error when GNOME folder unsetting fails
 */
func doLinuxPostRemoveShortcuts(localPkgs []metadata.LocalPackage) error {
	return unsetLinuxGnomeFolderForSilabsShortcuts()
}

/**
 * Create a POSIX shell script that removes the GNOME Silicon Labs app folder.
 *
 * The generated script executes these gsettings commands:
 *   - get org.gnome.desktop.app-folders folder-children
 *   - set org.gnome.desktop.app-folders folder-children <folders> (only when SiliconLabs is present)
 *   - reset-recursively org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/
 *   - get org.gnome.desktop.app-folders folder-children (to verify removal)
 *
 * @return shell script content that unregisters and resets the GNOME app folder
 */
func linuxGnomeFolderGetRemoveScriptContent() string {
	// if you modify the script, update the version in the log message here
	logger.Log("Generated GNOME Silicon Labs folder removal script - version: 09.29.2026")
	return `#!/bin/sh

run_gsettings() {
	command_output=$(gsettings "$@" 2>&1)
	command_status=$?
	if [ "$command_status" -ne 0 ]; then
		printf 'Failed to execute: gsettings %s\n%s\n' "$*" "$command_output"
		exit 1
	fi
}

cd "$HOME/.local/share/applications" || {
	printf '%s\n' 'Failed to change to ~/.local/share/applications.'
	exit 1
}

run_gsettings get org.gnome.desktop.app-folders folder-children
folder_children=$command_output
apps_list=$folder_children

case "$folder_children" in
	*"'SiliconLabs'"*)
		apps_list=$(printf '%s\n' "$folder_children" | sed \
			-e "s/'SiliconLabs'[[:space:]]*,[[:space:]]*//" \
			-e "s/,[[:space:]]*'SiliconLabs'//" \
			-e "s/'SiliconLabs'//")
		run_gsettings set org.gnome.desktop.app-folders folder-children "$apps_list"
		;;
esac

run_gsettings reset-recursively org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/

run_gsettings get org.gnome.desktop.app-folders folder-children
folder_children=$command_output
case "$folder_children" in
	*"'SiliconLabs'"*)
		printf 'Failed to remove SiliconLabs app folder.\n%s\n' "$folder_children"
		exit 1
		;;
esac

printf '%s\n' 'Successfully removed the Silicon Labs GNOME app folder.'
exit 0
`
}

/**
 * Unset the GNOME Silicon Labs folder after Linux shortcuts are removed.
 *
 * @return an error when script generation, staging, or execution fails
 */
func unsetLinuxGnomeFolderForSilabsShortcuts() error {
	// Generate the static script that unregisters and resets the GNOME folder.
	scriptContent := linuxGnomeFolderGetRemoveScriptContentFn()
	if scriptContent == "" {
		return fmt.Errorf("failed to create GNOME folder removal script")
	}

	// Write the generated script to an executable temporary file.
	scriptPath, err := linuxGnomeFolderCreateScriptFileFn(scriptContent)
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := linuxGnomeFolderRemoveFn(scriptPath); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			logger.LogError("Failed to remove GNOME folder script %s. Reason: %v", scriptPath, removeErr)
		}
	}()

	// Execute the script from the applications directory when it is available.
	applicationsDir := linuxGnomeFolderApplicationsDirFn()
	return linuxGnomeFolderExecuteScript(scriptPath, applicationsDir)
}
