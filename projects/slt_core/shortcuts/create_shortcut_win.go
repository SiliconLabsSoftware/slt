//go:build windows
// +build windows

/*******************************************************************************
 * @file
 * @brief Windows shortcut target validation and Start Menu placement.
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
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"slt/slt_core/metadata"
	"slt/slt_libs/logger"

	"golang.org/x/sys/windows"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const (
	maxRetries = 3
	baseDelay  = 100 * time.Millisecond
)

type windowsShortcutSpec struct {
	executablePath string
	label          string
	iconPath       string
	locations      []string
}

/**
 * Create Windows shortcuts for all requested archive applications.
 *
 * @param pkg package with the installed application path
 * @param shortcuts shortcut specifications to create
 * @return On success, nil; on failure, error for failure.
 */
func (context *ShortcutsManager) createWinShortcut(pkg *metadata.LocalPackage, shortcuts []metadata.PackageShortcutConfig) error {
	// Skip COM setup when the package does not request any shortcuts.
	if len(shortcuts) == 0 {
		// Clear stale metadata when no Windows launcher is requested.
		pkg.Shortcuts = nil
		logger.Log("createWinShortcut: no shortcuts requested for %s", pkg.IdVersion())
		return nil
	}

	// Keep COM operations on one STA thread for the Windows Shell automation object.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY); err != nil {
		logger.LogError("createWinShortcut: initialize COM: %v", err)
		return fmt.Errorf("createWinShortcut: initialize COM: %w", err)
	}
	defer ole.CoUninitialize()

	// Create the Shell object used to write .lnk files.
	oleShellObject, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		logger.LogError("createWinShortcut: create WScript.Shell: %v", err)
		return fmt.Errorf("createWinShortcut: create WScript.Shell: %w", err)
	}
	defer oleShellObject.Release()
	wshell, err := oleShellObject.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		logger.LogError("createWinShortcut: query WScript.Shell dispatch: %v", err)
		return fmt.Errorf("createWinShortcut: query WScript.Shell dispatch: %w", err)
	}
	defer wshell.Release()

	// Record successful paths separately so failed pairs never leave stale metadata.
	shortcutPaths := make([]string, 0)
	createdOutputs := make(map[string]struct{})
	var errMessages []string
	recordError := func(shortcut metadata.PackageShortcutConfig, err error) {
		errMessage := fmt.Sprintf("create shortcut %q: %v", shortcut.TargetPath, err)
		logger.LogError("Failure! createWinShortcut: %s", errMessage)
		errMessages = append(errMessages, errMessage)
	}

	// Process every requested application so one failure does not block other launchers.
	for _, shortcut := range shortcuts {
		spec, err := parseWindowsShortcutSpec(shortcut, pkg)
		if err != nil {
			recordError(shortcut, err)
			continue
		}
		appExePath, err := context.resolveWindowsExecutable(pkg.Path, spec.executablePath)
		if err != nil {
			recordError(shortcut, err)
			continue
		}

		for _, shortcutLocation := range spec.locations {
			shortcutKey := windowsShortcutMapKey(shortcutLocation, spec.label)
			if _, exists := createdOutputs[shortcutKey]; exists {
				recordError(shortcut, fmt.Errorf("duplicate shortcut output for %s", shortcutKey))
				continue
			}

			shortcutDir, err := context.getWindowsShortcutDirectory(shortcutLocation)
			if err != nil {
				recordError(shortcut, err)
				continue
			}
			shortcutPath := filepath.Join(shortcutDir, spec.label+".lnk")
			logger.Log("createWinShortcut: creating '%s' shortcut at %s", shortcutLocation, shortcutPath)

			if err := createWindowsShortcutFile(wshell, shortcutPath, appExePath); err != nil {
				recordError(shortcut, fmt.Errorf("%s shortcut: %w", shortcutLocation, err))
				continue
			}

			// Retain only completed shortcuts for later update and removal.
			createdOutputs[shortcutKey] = struct{}{}
			shortcutPaths = append(shortcutPaths, shortcutPath)
			logger.Log("createWinShortcut: shortcuts: %v", shortcutPaths)
			logger.Log("createWinShortcut: created location: '%s' / path: %s / exe: %v", shortcutLocation, shortcutPath, appExePath)
		}
	}

	// Replace shortcut metadata with the complete set of successful creations.
	if len(shortcutPaths) > 0 {
		// Persist completed launchers in the backward-compatible shortcut array.
		pkg.Shortcuts = shortcutPaths
		logger.Log("createWinShortcut: all shortcuts created for %s\n%+v", pkg.IdVersion(), shortcutPaths)
	} else {
		// Clear shortcut metadata when every requested launcher failed.
		pkg.Shortcuts = nil
		logger.Log("createWinShortcut: no shortcuts created for %s", pkg.IdVersion())
	}
	if len(errMessages) > 0 {
		return errors.New(strings.Join(errMessages, "\n"))
	}
	return nil
}

/**
 * Parse one Windows shortcut specification and apply package label defaults.
 *
 * @param shortcut typed shortcut configuration from package metadata
 * @param pkg package used to derive an omitted shortcut label
 * @return On success, parsed shortcut specification and nil; on failure, error for failure.
 */
func parseWindowsShortcutSpec(shortcut metadata.PackageShortcutConfig, pkg *metadata.LocalPackage) (windowsShortcutSpec, error) {
	// Read the executable path and optional label directly from typed metadata.
	executablePath := strings.TrimSpace(shortcut.TargetPath)
	if executablePath == "" {
		return windowsShortcutSpec{}, fmt.Errorf("Windows shortcut executable path is empty")
	}
	shortcutLabel := strings.TrimSpace(shortcut.Label)
	if shortcutLabel == "" {
		shortcutLabel = pkg.Label
		if shortcutLabel == "" {
			shortcutLabel = pkg.Id
		}
	}

	// Normalize every shortcut file name for shell-safe output and replace spaces with underscores.
	shortcutLabel = normalizeShortcutName(shortcutLabel)
	if err := validateWindowsShortcutLabel(shortcutLabel); err != nil {
		return windowsShortcutSpec{}, err
	}

	// Default configurations without valid locations to the per-user Start Menu.
	defaultLocations := []string{metadata.ShortcutLocStartMenu}
	locations := defaultLocations
	if len(shortcut.Locations) > 0 {
		locations = make([]string, 0, len(shortcut.Locations))
		for _, location := range shortcut.Locations {
			location = strings.TrimSpace(location)
			if location == "" {
				logger.LogError("Skipping empty Windows shortcut location for %s", executablePath)
				continue
			}
			if location != metadata.ShortcutLocDesktop && location != metadata.ShortcutLocStartMenu {
				logger.LogError("Skipping unsupported Windows shortcut location %q for %s", location, executablePath)
				continue
			}
			locations = append(locations, location)
		}
		if len(locations) == 0 {
			locations = defaultLocations
		}
	}
	logger.Log("parseWindowsShortcutSpec: parsed %q for locations %v", executablePath, locations)
	return windowsShortcutSpec{executablePath: executablePath, label: shortcutLabel, iconPath: strings.TrimSpace(shortcut.IconPath), locations: locations}, nil
}

/**
 * Validate a Windows shortcut label before using it as a file name.
 *
 * @param shortcutLabel launcher label used for the .lnk file name
 * @return On success, nil; on failure, error for failure.
 */
func validateWindowsShortcutLabel(shortcutLabel string) error {
	// Reject empty and path-like labels before they become shortcut output paths.
	if shortcutLabel == "" || strings.TrimRight(shortcutLabel, ". ") != shortcutLabel || strings.ContainsAny(shortcutLabel, `<>:"/\|?*`) {
		return fmt.Errorf("invalid Windows shortcut label: %q", shortcutLabel)
	}
	// Reject Windows device names, including device names followed by a file extension.
	labelBase := strings.ToUpper(strings.Split(shortcutLabel, ".")[0])
	if labelBase == "CON" || labelBase == "PRN" || labelBase == "AUX" || labelBase == "NUL" ||
		(len(labelBase) == 4 && (strings.HasPrefix(labelBase, "COM") || strings.HasPrefix(labelBase, "LPT")) && labelBase[3] >= '1' && labelBase[3] <= '9') {
		return fmt.Errorf("invalid Windows shortcut label: %q", shortcutLabel)
	}
	return nil
}

/**
 * Resolve an archive-relative executable path beneath a package installation.
 *
 * @param packagePath archive package installation directory
 * @param executablePath relative executable path from shortcut metadata
 * @return On success, absolute executable path and nil; on failure, error for failure.
 */
func (context *ShortcutsManager) resolveWindowsExecutable(packagePath, executablePath string) (string, error) {
	// Reject absolute and escaping paths before locating the application.
	executablePath = filepath.Clean(filepath.FromSlash(executablePath))
	if filepath.IsAbs(executablePath) || executablePath == "." || executablePath == ".." || strings.HasPrefix(executablePath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid archive-relative executable path: %s", executablePath)
	}
	targetPath := filepath.Join(packagePath, executablePath)
	if !context.system.OSIsNotExist(targetPath) {
		logger.Log("resolveWindowsExecutable: resolved executable %s", targetPath)
		return targetPath, nil
	}

	// Retain the previous archive-root basename fallback for older shortcut metadata.
	targetPath = filepath.Join(packagePath, filepath.Base(executablePath))
	if context.system.OSIsNotExist(targetPath) {
		return "", fmt.Errorf("cannot create shortcut - path does not exist: %s", targetPath)
	}
	logger.Log("resolveWindowsExecutable: using basename fallback %s", targetPath)
	return targetPath, nil
}

/**
 * Resolve a requested Windows shortcut destination directory.
 *
 * @param shortcutLocation requested shortcut location
 * @return On success, destination directory and nil; on failure, error for failure.
 */
func (context *ShortcutsManager) getWindowsShortcutDirectory(shortcutLocation string) (string, error) {
	// Resolve the user's desktop for direct-access launchers.
	if shortcutLocation == metadata.ShortcutLocDesktop {
		desktopPath, err := context.getDesktopPath()
		if err != nil {
			return "", err
		}
		logger.Log("getWindowsShortcutDirectory: desktop directory: %s", desktopPath)
		return desktopPath, nil
	}

	// Resolve or create the per-user Silicon Labs Start Menu hierarchy.
	if shortcutLocation == metadata.ShortcutLocStartMenu {
		startMenuPath, err := getWindowsStartMenuSilabsFolderFn(context)
		if err != nil {
			return "", err
		}
		logger.Log("getWindowsShortcutDirectory: Start Menu directory: %s", startMenuPath)
		return startMenuPath, nil
	}
	return "", fmt.Errorf("unsupported Windows shortcut location: %s", shortcutLocation)
}

/**
 * Build the unique metadata key for one Windows shortcut location and application.
 *
 * @param shortcutLocation requested shortcut location
 * @param shortcutLabel launcher label
 * @return On success, location-and-application key; on failure, error for failure.
 */
func windowsShortcutMapKey(shortcutLocation, shortcutLabel string) string {
	// Keep multiple applications at the same destination distinct in persisted metadata.
	return fmt.Sprintf("%s:%s", shortcutLocation, shortcutLabel)
}

/**
 * Create one Windows .lnk file through the WScript.Shell COM automation object.
 *
 * @param shell WScript.Shell dispatch used to create the shortcut
 * @param shortcutPath full path of the .lnk file to write
 * @param executablePath full path of the application executable
 * @return On success, nil; on failure, error for failure.
 */
func createWindowsShortcutFile(shell *ole.IDispatch, shortcutPath, executablePath string) error {
	// Retry transient Shell shortcut creation failures with exponential backoff.
	var shortcutVariant *ole.VARIANT
	var err error
	for retry := 0; retry < maxRetries; retry++ {
		if retry > 0 {
			time.Sleep(time.Duration(1<<uint(retry-1)) * baseDelay)
		}
		shortcutVariant, err = oleutil.CallMethod(shell, "CreateShortcut", shortcutPath)
		if err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("create shortcut %s after %d attempts: %w", shortcutPath, maxRetries, err)
	}
	defer func() {
		_ = shortcutVariant.Clear()
	}()

	// Configure and save the Shell shortcut; the VARIANT owns the dispatch lifetime.
	shortcutDispatch := shortcutVariant.ToIDispatch()
	if _, err = oleutil.PutProperty(shortcutDispatch, "TargetPath", executablePath); err != nil {
		return fmt.Errorf("set TargetPath: %w", err)
	}
	if _, err = oleutil.PutProperty(shortcutDispatch, "WindowStyle", 1); err != nil {
		return fmt.Errorf("set WindowStyle: %w", err)
	}
	if _, err = oleutil.PutProperty(shortcutDispatch, "WorkingDirectory", filepath.Dir(executablePath)); err != nil {
		return fmt.Errorf("set WorkingDirectory: %w", err)
	}
	if _, err = oleutil.CallMethod(shortcutDispatch, "Save"); err != nil {
		return fmt.Errorf("save shortcut: %w", err)
	}
	return nil
}

var (
	modShell32               = windows.NewLazySystemDLL("shell32.dll")
	procSHGetKnownFolderPath = modShell32.NewProc("SHGetKnownFolderPath")

	folderIdDesktop = windows.GUID{
		Data1: 0xB4BFCC3A,
		Data2: 0xDB2C,
		Data3: 0x424C,
		Data4: [8]byte{0xB0, 0x29, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41},
	}
)

var getDesktopPathWinApiFn = getDesktopPathWinApi

/**
 * Resolve the current user's Desktop directory using the Windows known-folder API.
 *
 * @return On success, Desktop directory and nil; on failure, error for failure.
 */
func getDesktopPathWinApi() (string, error) {
	var pathPtr uintptr
	hr, _, _ := procSHGetKnownFolderPath.Call(
		uintptr(unsafe.Pointer(&folderIdDesktop)),
		0,
		0,
		uintptr(unsafe.Pointer(&pathPtr)),
	)
	// Cast hr to int32 to interpret as HRESULT
	if int32(hr) != 0 {
		err := syscall.Errno(hr)
		logger.LogError("getDesktopPathWinApi: resolve Desktop known folder: %v", err)
		return "", err
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(pathPtr))
	path := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(pathPtr)))
	return path, nil
}

/**
 * Resolve the current user's Desktop directory with Windows and user-profile fallbacks.
 *
 * @return On success, Desktop directory and nil; on failure, error for failure.
 */
func (context *ShortcutsManager) getDesktopPath() (string, error) {
	// First try the Windows known-folder API for redirected Desktop support.
	desktopPath, err := getDesktopPathWinApiFn()
	if err == nil && !context.system.OSIsNotExist(desktopPath) {
		logger.Log("getDesktopPath: desktop path from WinAPI: %s", desktopPath)
		return desktopPath, nil
	}

	// Next use USERPROFILE when the known-folder API is unavailable.
	userProfile := os.Getenv("USERPROFILE")
	if userProfile != "" {
		desktopPath = filepath.Join(userProfile, "Desktop")
		if !context.system.OSIsNotExist(desktopPath) {
			logger.Log("getDesktopPath: desktop path from env var: %s", desktopPath)
			return desktopPath, nil
		}
	}

	// Finally use the current account home directory.
	usr, err := user.Current()
	if err == nil {
		desktopPath = filepath.Join(usr.HomeDir, "Desktop")
		if !context.system.OSIsNotExist(desktopPath) {
			logger.Log("getDesktopPath: desktop path from user.HomeDir: %s", desktopPath)
			return desktopPath, nil
		}
	}
	err = errors.New("unable to determine desktop path")
	logger.LogError("getDesktopPath: %v", err)
	return "", err
}

var (
	getWindowsStartMenuProgramsFolderFn = GetWindowsStartMenuProgramsFolder
	getWindowsStartMenuSilabsFolderFn   = func(context *ShortcutsManager) (string, error) {
		return context.GetWindowsStartMenuSilabsFolder()
	}
)

/**
 * Resolve and create the per-user Silicon Labs Simplicity Studio Start Menu directory.
 *
 * @return On success, Start Menu directory and nil; on failure, error for failure.
 */
func (context *ShortcutsManager) GetWindowsStartMenuSilabsFolder() (string, error) {
	// Resolve the per-user Programs known folder before building the SLT hierarchy.
	programsFolder, err := getWindowsStartMenuProgramsFolderFn()
	if err != nil {
		logger.LogError("getWindowsStartMenuSilabsFolder: failed to get Windows Start Menu Programs folder from WinAPI: %v", err)
		return "", fmt.Errorf("get Windows Start Menu Programs folder: %w", err)
	}
	// Verify the user Programs directory exists before adding the application hierarchy.
	if context.system.OSIsNotExist(programsFolder) {
		err := errors.New("Windows Start Menu Programs folder does not exist")
		logger.LogError("getWindowsStartMenuSilabsFolder: %v", err)
		return "", err
	}

	// Create the Silicon Labs Simplicity Studio folder when it is absent.
	startMenuSilabsFolder := filepath.Join(programsFolder, "SiliconLabs", "SimplicityStudio")
	if context.system.OSIsNotExist(startMenuSilabsFolder) {
		err = os.MkdirAll(startMenuSilabsFolder, 0755)
		if err != nil {
			logger.LogError("getWindowsStartMenuSilabsFolder: failed to create Windows Start Menu Silabs folder: %v", err)
			return "", fmt.Errorf("create Windows Start Menu Silabs folder: %w", err)
		}
	}
	logger.Log("getWindowsStartMenuSilabsFolder: directory: %s", startMenuSilabsFolder)
	return startMenuSilabsFolder, nil
}

/**
 * Resolve the current user's Windows Start Menu Programs directory.
 *
 * @return On success, Programs directory and nil; on failure, error for failure.
 */
func GetWindowsStartMenuProgramsFolder() (string, error) {
	// Ask Windows for the per-user Programs known folder.
	logger.Log("GetWindowsStartMenuProgramsFolder: getting Start Menu Programs folder")
	path, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if err != nil {
		logger.LogError("GetWindowsStartMenuProgramsFolder: %v", err)
		return "", fmt.Errorf("resolve Start Menu Programs folder: %w", err)
	}

	// Return the resolved Programs directory to Start Menu shortcut callers.
	logger.Log("GetWindowsStartMenuProgramsFolder: Start Menu Programs folder: %s", path)
	return path, nil
}
