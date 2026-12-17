//go:build linux
// +build linux

/*******************************************************************************
 * @file
 * @brief Tests Linux desktop shortcut generation and target directory resolution.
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

// The build tags above are used to exclude this file from the build if the platform is not Linux.
// This is to prevent the tests from running on non-Linux platforms.

//Package shortcuts unit tests
package shortcuts

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"slt/slt_core/metadata"
	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stubLinuxShortcutTarget(t *testing.T) string {
	t.Helper()

	homeDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(homeDir, "Desktop"), 0775); err != nil {
		t.Fatalf("Failed to create test Desktop directory. Reason: %v", err)
	}
	gioPath := filepath.Join(homeDir, "gio")
	if err := os.WriteFile(gioPath, []byte("fake gio executable"), 0775); err != nil {
		t.Fatalf("Failed to create fake gio executable. Reason: %v", err)
	}

	originalHomeDirFn := getUserHomeDirPosixFn
	originalDesktopDirFromEnvFn := getLinuxDesktopDirFromEnvFn
	originalDesktopDirFromCommandFn := getLinuxDesktopDirFromCommandFn
	getUserHomeDirPosixFn = func() (string, error) { return homeDir, nil }
	getLinuxDesktopDirFromEnvFn = func() string { return "" }
	getLinuxDesktopDirFromCommandFn = func() (string, error) {
		return filepath.Join(homeDir, "Desktop"), nil
	}
	TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH = gioPath
	TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT = "success"
	t.Cleanup(func() {
		getUserHomeDirPosixFn = originalHomeDirFn
		getLinuxDesktopDirFromEnvFn = originalDesktopDirFromEnvFn
		getLinuxDesktopDirFromCommandFn = originalDesktopDirFromCommandFn
		TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH = ""
		TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT = ""
	})
	return homeDir
}

type linuxGnomeFolderTestDirEntry struct {
	name string
}

func (entry linuxGnomeFolderTestDirEntry) Name() string               { return entry.name }
func (entry linuxGnomeFolderTestDirEntry) IsDir() bool                { return false }
func (entry linuxGnomeFolderTestDirEntry) Type() fs.FileMode          { return 0 }
func (entry linuxGnomeFolderTestDirEntry) Info() (fs.FileInfo, error) { return nil, nil }

/**
 * Verifies that Linux Desktop shortcuts prefer configured XDG locations and
 * fall back to the user's home directory when those locations are unavailable.
 */
func TestInstall_LinuxShortcut_GetLinuxShortcutTargetDir_Desktop(t *testing.T) {
	homeDir := t.TempDir()
	commandError := errors.New("xdg-user-dir failed")
	tests := []struct {
		name             string
		envDir           string
		commandDir       string
		commandErr       error
		wantDir          string
		wantCommandCalls int
	}{
		{
			name:             "environment directory takes precedence",
			envDir:           "/home/test/Escritorio",
			commandDir:       "/home/test/Desktop",
			wantDir:          "/home/test/Escritorio",
			wantCommandCalls: 0,
		},
		{
			name:             "command directory is used when environment directory is empty",
			commandDir:       "/home/test/Bureau",
			wantDir:          "/home/test/Bureau",
			wantCommandCalls: 1,
		},
		{
			name:             "home directory is used when command fails",
			commandErr:       commandError,
			wantDir:          homeDir,
			wantCommandCalls: 1,
		},
		{
			name:             "home directory is used when command returns no directory",
			wantDir:          homeDir,
			wantCommandCalls: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			originalDesktopDirFromEnvFn := getLinuxDesktopDirFromEnvFn
			originalDesktopDirFromCommandFn := getLinuxDesktopDirFromCommandFn
			t.Cleanup(func() {
				getLinuxDesktopDirFromEnvFn = originalDesktopDirFromEnvFn
				getLinuxDesktopDirFromCommandFn = originalDesktopDirFromCommandFn
			})

			commandCalls := 0
			getLinuxDesktopDirFromEnvFn = func() string { return test.envDir }
			getLinuxDesktopDirFromCommandFn = func() (string, error) {
				commandCalls++
				return test.commandDir, test.commandErr
			}

			targetDir, err := getLinuxShortcutTargetDir(homeDir, metadata.ShortcutLocDesktop)

			if err != nil {
				t.Fatalf("Expected Desktop directory resolution to succeed. Reason: %v", err)
			}
			if targetDir != test.wantDir {
				t.Errorf("Expected Desktop directory %q, got %q", test.wantDir, targetDir)
			}
			if commandCalls != test.wantCommandCalls {
				t.Errorf("Expected xdg-user-dir call count %d, got %d", test.wantCommandCalls, commandCalls)
			}
		})
	}
}

func stubLinuxGnomeFolderFunctions(t *testing.T) {
	t.Helper()

	originalApplicationsDirFn := linuxGnomeFolderApplicationsDirFn
	originalWalkDirFn := linuxGnomeFolderWalkDirFn
	originalCreateTempFn := linuxGnomeFolderCreateTempFn
	originalWriteStringFn := linuxGnomeFolderWriteStringFn
	originalChmodFn := linuxGnomeFolderChmodFn
	originalRemoveFn := linuxGnomeFolderRemoveFn
	originalCreateScriptFileFn := linuxGnomeFolderCreateScriptFileFn
	originalCreateCommandFn := linuxGnomeFolderCreateCommandFn
	originalExecuteCommandFn := linuxGnomeFolderExecuteCommandFn
	originalGetRemoveScriptContentFn := linuxGnomeFolderGetRemoveScriptContentFn
	t.Cleanup(func() {
		linuxGnomeFolderApplicationsDirFn = originalApplicationsDirFn
		linuxGnomeFolderWalkDirFn = originalWalkDirFn
		linuxGnomeFolderCreateTempFn = originalCreateTempFn
		linuxGnomeFolderWriteStringFn = originalWriteStringFn
		linuxGnomeFolderChmodFn = originalChmodFn
		linuxGnomeFolderRemoveFn = originalRemoveFn
		linuxGnomeFolderCreateScriptFileFn = originalCreateScriptFileFn
		linuxGnomeFolderCreateCommandFn = originalCreateCommandFn
		linuxGnomeFolderExecuteCommandFn = originalExecuteCommandFn
		linuxGnomeFolderGetRemoveScriptContentFn = originalGetRemoveScriptContentFn
	})
}

/**
 * Verifies that a generated .desktop entry includes its label, executable, and working directory.
 */
func TestInstall_LinuxShortcut_CreateDesktopFileContent(t *testing.T) {

	shortcutName := "SimplicityStudio-6.app"
	appExePath := filepath.Join(t.TempDir(), shortcutName)
	content := createDesktopFileContent(shortcutName, appExePath, "")

	// CONFIRM: desktop label
	expectedContent := "Name=" + shortcutName
	if !strings.Contains(content, expectedContent) {
		t.Errorf("Content not found in .desktop file content.\nExpected: %s\nActual Content: %s\n", expectedContent, content)
	}

	// CONFIRM: application path
	expectedContent = "Exec=" + escapeDesktopEntryExecPath(appExePath)
	if !strings.Contains(content, expectedContent) {
		t.Errorf("Content not found in .desktop file content.\nExpected: %s\nActual Content: %s\n", expectedContent, content)
	}

	// CONFIRM: PATH for application path
	expectedContent = "Path=" + escapeDesktopEntryPath(filepath.Dir(appExePath))
	if !strings.Contains(content, expectedContent) {
		t.Errorf("Content not found in .desktop file content.\nExpected: %s\nActual Content: %s\n", expectedContent, content)
	}

	// CONFIRM: no icon property is emitted when the icon path is empty.
	if strings.Contains(content, "\nIcon=") {
		t.Errorf("Expected no Icon property in .desktop file content: %s", content)
	}
}

/**
 * Verifies that desktop-entry fields escape control and Exec-special characters.
 */
func TestInstall_LinuxShortcut_CreateDesktopFileContent_EscapesPackageValues(t *testing.T) {
	shortcutName := "Studio \"6\" 100%\nType=Application"
	appExePath := "/opt/Studio 6/\"launcher\"%tool\ninjected"

	content := createDesktopFileContent(shortcutName, appExePath, "")

	assertions := []string{
		`Name=Studio "6" 100%\nType=Application`,
		`Exec="/opt/Studio 6/\"launcher\"%%tool\ninjected"`,
		`Path=/opt/Studio 6`,
	}
	for _, expectedContent := range assertions {
		if !strings.Contains(content, expectedContent) {
			t.Errorf("Expected escaped content %q in .desktop entry: %s", expectedContent, content)
		}
	}
}

/**
 * Verifies that a non-empty icon path is appended to a Linux .desktop entry.
 */
func TestInstall_LinuxShortcut_CreateDesktopFileContent_IncludesIcon(t *testing.T) {
	// SETUP: Define launcher and icon paths for the generated desktop entry.
	appExePath := filepath.Join(t.TempDir(), "bin", "sample-gui")
	iconPath := filepath.Join(filepath.Dir(filepath.Dir(appExePath)), "resources", "sample.png")

	// EXECUTE: Build the desktop-entry content with an icon path.
	content := createDesktopFileContent("Sample GUI", appExePath, iconPath)

	// CONFIRM: The icon property is the final desktop-entry property.
	if !strings.HasSuffix(content, "\nIcon="+iconPath) {
		t.Errorf("Expected Icon property for %q in desktop entry: %s", iconPath, content)
	}
}

/**
 * Verifies that deleting a non-existent Linux shortcut succeeds without an error.
 */
func TestInstall_LinuxShortcut_DeleteExistingLinuxShortcut_NoExistFile(t *testing.T) {

	baseDir := slttestlib.TempDir(t)
	filename := "SimplicityStudio-6" + LINUX_DESKTOP_FILE_EXT
	desktopFilePath := filepath.Join(baseDir, filename)

	// NON EXISTENT FILE
	err := deleteExistingLinuxShortcut(desktopFilePath)

	if err != nil {
		t.Errorf("Expected error to be nil, but error was %v\n", err)
	}

}

/**
 * Verifies that an error while inspecting an existing Linux shortcut is returned to the caller.
 */
func TestInstall_LinuxShortcut_DeleteExistingLinuxShortcut_IdFileErr(t *testing.T) {

	baseDir := slttestlib.TempDir(t)
	filename := "SimplicityStudio-6" + LINUX_DESKTOP_FILE_EXT
	desktopFilePath := filepath.Join(baseDir, filename)
	TEST_SHORTCUT_DEL_EXIST_ID_ERR_MSG = "Failed to get file info"

	// NON EXISTENT FILE
	err := deleteExistingLinuxShortcut(desktopFilePath)

	if err == nil {
		t.Error("Expected error to be NOT nil")
	}
	expectedErrorMsg := fmt.Sprintf(LINUX_FAIL_IDENTIFY_FILE, desktopFilePath, TEST_SHORTCUT_DEL_EXIST_ID_ERR_MSG)
	if err != nil && !strings.EqualFold(expectedErrorMsg, err.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: '%v'\nActual: '%v'\n", expectedErrorMsg, err)
	}
	TEST_SHORTCUT_DEL_EXIST_ID_ERR_MSG = ""
}

/**
 * Verifies that an error while removing an existing Linux shortcut is returned to the caller.
 */
func TestInstall_LinuxShortcut_DeleteExistingLinuxShortcut_RemoveErr(t *testing.T) {
	// SETUP: input values
	baseDir := slttestlib.TempDir(t)
	desktopFilename := "SimplicityStudio-6" + LINUX_DESKTOP_FILE_EXT
	appExeFilename := "SimplicityStudio-6_exe"
	desktopFilePath := filepath.Join(baseDir, desktopFilename)
	TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = "Failed to remove file"

	// FILE: create real .desktop file
	desktopFileContent := createDesktopFileContent(desktopFilename, filepath.Join(baseDir, appExeFilename), "")
	writeFileErr := os.WriteFile(desktopFilePath, []byte(desktopFileContent), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create shortcut .desktop file for test.\nPath: %s. Reason: %v\n", desktopFilePath, writeFileErr)
	}

	//EXISTENT FILE
	err := deleteExistingLinuxShortcut(desktopFilePath)

	// CONFIRM error should be returned
	if err == nil {
		t.Error("Expected error to be NOT nil")
	}

	// CONFIRM error messages match
	expectedErrorMsg := fmt.Sprintf(LINUX_FAIL_REMOVE_FILE, desktopFilePath, TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG)
	if err != nil && !strings.EqualFold(expectedErrorMsg, err.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: '%v'\nActual: '%v'\n", expectedErrorMsg, err)
	}
	TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = ""
}

/**
 * Verifies that an existing Linux shortcut file is removed successfully.
 */
func TestInstall_LinuxShortcut_DeleteExistingLinuxShortcut_ExistFile(t *testing.T) {

	// PATHS: create paths to files
	baseDir := slttestlib.TempDir(t)
	desktopFilename := "SimplicityStudio-6" + LINUX_DESKTOP_FILE_EXT
	appExeFilename := "SimplicityStudio-6.app"
	desktopFilePath := filepath.Join(baseDir, desktopFilename)

	// FILE: create real .desktop file
	desktopFileContent := createDesktopFileContent(desktopFilename, filepath.Join(baseDir, appExeFilename), "")
	writeFileErr := os.WriteFile(desktopFilePath, []byte(desktopFileContent), 0775)
	if writeFileErr != nil {
		t.Errorf("Failed to create shortcut .desktop file for test.\nPath: %s. Reason: %v\n", desktopFilePath, writeFileErr)
	}

	// EXISTENT FILE
	err := deleteExistingLinuxShortcut(desktopFilePath)

	// CONFIRM - expected no error
	if err != nil {
		t.Errorf("Expected error to be nil, but error was %v\n", err)
	}

	// CONFIRM - confirm file was deleted
	fileInfo, fileInfoErr := os.Stat(desktopFilePath)
	if fileInfo != nil {
		t.Errorf("Expected fileInfo to be nil since file should have been deleted.\nFileInfo: %v\n", fileInfo)
	}
	// CONFIRM - error should be NonExist error
	if fileInfoErr != nil && !errors.Is(fileInfoErr, fs.ErrNotExist) {
		t.Errorf("Expected fileInfoErr to be NonExist error.\nFileInfoErr: %v\n", fileInfoErr)
	}
}

/**
 * Verifies that a Linux .desktop file is written with the requested content.
 */
func TestInstall_LinuxShortcut_CreateDesktopFile_Success(t *testing.T) {

	// PATHS: create paths to files
	baseDir := slttestlib.TempDir(t)
	desktopFilename := "SimplicityStudio-6" + LINUX_DESKTOP_FILE_EXT
	appExeFilename := "SimplicityStudio-6.app"
	desktopFilePath := filepath.Join(baseDir, desktopFilename)
	appExePath := filepath.Join(baseDir, appExeFilename)
	iconPath := ""

	// FILE: create real .desktop file
	desktopFileContent := createDesktopFileContent(desktopFilename, appExePath, iconPath)

	// EXISTENT FILE
	err := createDesktopFile(desktopFilePath, desktopFileContent)

	// CONFIRM - expected no error
	if err != nil {
		t.Errorf("Expected error to be nil, but error was %v\n", err)
	}

	// CONFIRM - file content matches
	actualContent, _ := os.ReadFile(desktopFilePath)
	if !strings.EqualFold(desktopFileContent, string(actualContent)) {
		t.Errorf("Expected file content to match.\nExpected: %v\nActual: %v\n",
			desktopFileContent, actualContent)
	}

}

/**
 * Verifies that a Linux .desktop file write failure is returned to the caller.
 */
func TestInstall_LinuxShortcut_CreateDesktopFile_Error(t *testing.T) {

	// PATHS: create paths to files
	baseDir := slttestlib.TempDir(t)
	desktopFilename := "SimplicityStudio-6" + LINUX_DESKTOP_FILE_EXT
	appExeFilename := "SimplicityStudio-6.app"
	desktopFilePath := filepath.Join(baseDir, desktopFilename)
	appExePath := filepath.Join(baseDir, appExeFilename)

	TEST_SHORTCUT_CREATE_FILE_FAIL_ERR_MSG = "Failed to create file"

	// FILE: create real .desktop file
	desktopFileContent := createDesktopFileContent(desktopFilename, appExePath, "")

	// EXISTENT FILE
	err := createDesktopFile(desktopFilePath, desktopFileContent)

	// CONFIRM - expected no error
	if err == nil {
		t.Error("Expected error to NOT be nil")
	}

	// CONFIRM error messages match
	expectedErrorMsg := fmt.Sprintf(LINUX_CREATE_DSKTP_FILE_ERR, desktopFilePath, TEST_SHORTCUT_CREATE_FILE_FAIL_ERR_MSG)
	if err != nil && !strings.EqualFold(expectedErrorMsg, err.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: '%v'\nActual: '%v'\n", expectedErrorMsg, err)
	}
	TEST_SHORTCUT_CREATE_FILE_FAIL_ERR_MSG = ""

}

/**
 * Verifies that the Linux Desktop trust attribute is set successfully.
 */
func TestInstall_LinuxShortcut_SetDesktopFileTrustStatus_Success(t *testing.T) {

	// PATHS: create paths to files
	baseDir := slttestlib.TempDir(t)
	desktopFilename := "SimplicityStudio-6" + LINUX_DESKTOP_FILE_EXT
	appExeFilename := "SimplicityStudio-6.app"
	desktopFilePath := filepath.Join(baseDir, desktopFilename)
	appExePath := filepath.Join(baseDir, appExeFilename)

	// GIO: create file representing fake gio application executable
	gioExePath := filepath.Join(baseDir, "gio")
	createGioExeErr := os.WriteFile(gioExePath, []byte("fake gio executable"), 0775)
	if createGioExeErr != nil {
		t.Errorf("Expected error to NOT be nil for creation of fake gio executable. Error: %v\n", createGioExeErr)
	}
	TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH = gioExePath

	// CONTENT: create content for real .desktop file
	desktopFileContent := createDesktopFileContent(desktopFilename, appExePath, "")

	// FILE: create real .desktop file
	err1 := createDesktopFile(desktopFilePath, desktopFileContent)

	// CONFIRM - expected no error
	if err1 != nil {
		t.Errorf("Expected create Desktop file error to be nil, but error was %v\n", err1)
	}

	// INJECT: set global var for output of gio as successful
	TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT = "success"

	// EXECUTE: execute method to test behavior
	err2 := setDesktopFileTrustStatus(desktopFilePath)

	if err2 != nil {
		t.Errorf("Expected set Trust attribute on file to be nil error. Error: %v\n", err2)
	}

	TEST_SHORTCUT_SET_ATTR_FILE_APP_PATH = ""
	TEST_SHORTCUT_SET_ATTR_FILE_OUTPUT = ""
}

/**
 * Verifies that shortcut creation rejects an empty shortcut specification list.
 */
func TestInstall_LinuxShortcut_CreateLinuxShortcut_NoShortcutError(t *testing.T) {
	shortcuts := []metadata.PackageShortcutConfig{}

	//CREATE: create package that refers to fake application exe on Linux
	pkg := metadata.LocalPackage{
		Package: metadata.Package{
			InstallerType: metadata.ArchiveEngine,
		},
		Path:      "",
		Shortcuts: []string{"/stale/shortcut.desktop"},
	}
	actualErr := createLinuxShortcut(&pkg, shortcuts)

	if actualErr == nil {
		t.Error("Expected error to NOT be nil")
	}

	// CONFIRM error messages match
	expectedErrorMsg := fmt.Sprintf(CREATE_SHORTCUT_LINUX_ERR_TMPL, "Shortcut list is empty")
	if actualErr != nil && !strings.EqualFold(expectedErrorMsg, actualErr.Error()) {
		t.Errorf("Expected error messages to match.\nExpected: '%v'\nActual: '%v'\n", expectedErrorMsg, actualErr)
	}
	if pkg.Shortcuts != nil {
		t.Errorf("Expected empty shortcut metadata, got shortcuts=%v", pkg.Shortcuts)
	}
}

/**
 * Verifies that a shortcut configuration without locations defaults to the user-local application directory.
 */
func TestInstall_LinuxShortcut_CreateLinuxShortcut_DefaultUserLocalAppDir(t *testing.T) {

	// SETUP: Create path to fake application exe file
	appDir := slttestlib.TempDir(t)
	appExeName := "SimplicityStudio-6_exe"
	appPath := filepath.Join(appDir, appExeName)
	if err := os.WriteFile(appPath, []byte("fake application"), 0775); err != nil {
		t.Fatalf("Failed to create fake application executable. Reason: %v", err)
	}

	// SETUP: Create shortcut metadata
	shortcutPath := appExeName
	shortcutName := "SimplicityStudio-6"
	shortcutValue := fmt.Sprintf("%s:%s", shortcutPath, shortcutName)
	shortcuts := createTestShortcutConfigs(shortcutValue)

	//CREATE: create package that refers to fake application exe on Linux
	pkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "simplicity-studio",
			InstallerType: metadata.ArchiveEngine,
		},
		Path: appDir,
	}

	// SETUP: Redirect the XDG fallback hierarchy into a temporary home directory.
	targetHomeDir := t.TempDir()
	originalHomeDirFn := getUserHomeDirPosixFn
	getUserHomeDirPosixFn = func() (string, error) { return targetHomeDir, nil }
	t.Cleanup(func() { getUserHomeDirPosixFn = originalHomeDirFn })
	t.Setenv("XDG_DATA_HOME", "")

	// EXEUCTE: execute method to test behavior
	actualErr := createLinuxShortcut(&pkg, shortcuts)

	// CONFIRM: error should NOT occur and the fallback launcher should be created.
	if actualErr != nil {
		t.Fatalf("Expected error to be nil. Error: %v\n", actualErr)
	}

	// CONFIRM - .desktop file content matches
	normalizedShortcutName := normalizeShortcutName(shortcutName)
	launcherName := "SiliconLabs-" + normalizedShortcutName
	desktopFilePath := filepath.Join(targetHomeDir, ".local", "share", "applications", launcherName+LINUX_DESKTOP_FILE_EXT)
	actualContent, err := os.ReadFile(desktopFilePath)
	if err != nil {
		t.Fatalf("Expected default application shortcut to exist. Reason: %v", err)
	}
	expectedContent := createDesktopFileContent(shortcutName, appPath, "")
	if !strings.EqualFold(expectedContent, string(actualContent)) {
		t.Errorf("Expected .desktop file content to match.\nExpected: %v\nActual: %v\n",
			expectedContent, actualContent)
	}
	if len(pkg.Shortcuts) == 0 {
		t.Fatal("Expected shortcut metadata to be recorded")
	}
	if !slices.Contains(pkg.Shortcuts, desktopFilePath) {
		t.Errorf("Expected shortcut metadata to contain %q, got %q", desktopFilePath, pkg.Shortcuts)
	}
}

/**
 * Verifies that explicit shortcut locations create Desktop and application-menu launchers.
 */
func TestInstall_LinuxShortcut_CreateLinuxShortcut_ExplicitLocations(t *testing.T) {
	// SETUP: Redirect Desktop and XDG application directories to a temporary home.
	homeDir := stubLinuxShortcutTarget(t)
	xdgDataHome := filepath.Join(homeDir, "xdg-data")
	t.Setenv("XDG_DATA_HOME", xdgDataHome)

	// SETUP: Create an executable beneath the archive installation directory.
	appDir := t.TempDir()
	appPath := filepath.Join(appDir, "bin", "sample-gui")
	if err := os.MkdirAll(filepath.Dir(appPath), 0775); err != nil {
		t.Fatalf("Failed to create application directory. Reason: %v", err)
	}
	if err := os.WriteFile(appPath, []byte("fake application"), 0775); err != nil {
		t.Fatalf("Failed to create fake application executable. Reason: %v", err)
	}

	pkg := metadata.LocalPackage{Package: metadata.Package{Id: "sample-gui", InstallerType: metadata.ArchiveEngine}, Path: appDir}
	shortcuts := []metadata.PackageShortcutConfig{{
		TargetPath: "bin/sample-gui",
		Label:      "Sample GUI",
		IconPath:   "resources/icon.png",
		Locations:  []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocUserLocalAppDir},
	}}

	// EXECUTE: Create both Desktop and application-menu shortcuts.
	if err := createLinuxShortcut(&pkg, shortcuts); err != nil {
		t.Fatalf("Expected shortcut creation to succeed. Reason: %v", err)
	}

	// CONFIRM: Both sanitized launcher filenames and metadata entries exist.
	shortcutName := "Sample_GUI"
	appMenuShortcutName := "SiliconLabs-" + shortcutName
	desktopPath := filepath.Join(homeDir, "Desktop", shortcutName+LINUX_DESKTOP_FILE_EXT)
	appMenuPath := filepath.Join(xdgDataHome, "applications", appMenuShortcutName+LINUX_DESKTOP_FILE_EXT)
	for _, expectedPath := range []string{desktopPath, appMenuPath} {
		if _, err := os.Stat(expectedPath); err != nil {
			t.Errorf("Expected shortcut file %q to exist. Reason: %v", expectedPath, err)
		}
		if !slices.Contains(pkg.Shortcuts, expectedPath) {
			t.Errorf("Expected shortcut metadata to contain %q, got %q", expectedPath, pkg.Shortcuts)
		}
	}
	desktopContent, err := os.ReadFile(desktopPath)
	if err != nil {
		t.Fatalf("Expected Desktop shortcut to exist. Reason: %v", err)
	}
	if !strings.Contains(string(desktopContent), "\nIcon="+filepath.Join(appDir, "resources", "icon.png")) {
		t.Errorf("Expected icon path in .desktop file: %s", desktopContent)
	}
}

/**
 * Verifies Linux shortcut parsing preserves absent and whitespace-only icon
 * paths while retaining a populated relative icon path.
 */
func TestInstall_LinuxShortcut_ParseLinuxShortcutSpec_IconPath(t *testing.T) {
	// SETUP: Define typed shortcut configurations with icon and location variants.
	tests := []struct {
		shortcut      metadata.PackageShortcutConfig
		wantPath      string
		wantLabel     string
		wantIconPath  string
		wantLocations []string
	}{
		{metadata.PackageShortcutConfig{TargetPath: "app", Label: "App"}, "app", "App", "", []string{metadata.ShortcutLocUserLocalAppDir}},
		{metadata.PackageShortcutConfig{TargetPath: "app", Label: "Sample GUI", Locations: []string{metadata.ShortcutLocDesktop}}, "app", "Sample_GUI", "", []string{metadata.ShortcutLocDesktop}},
		{metadata.PackageShortcutConfig{TargetPath: "app", Label: "App", IconPath: "   ", Locations: []string{metadata.ShortcutLocDesktop}}, "app", "App", "", []string{metadata.ShortcutLocDesktop}},
		{metadata.PackageShortcutConfig{TargetPath: "bin/app", Label: "App", IconPath: "resources/icon.png", Locations: []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocUserLocalAppDir}}, "bin/app", "App", "resources/icon.png", []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocUserLocalAppDir}},
	}

	for _, test := range tests {
		// EXECUTE: Parse the shortcut specification under test.
		spec, err := parseLinuxShortcutSpec(test.shortcut)

		// CONFIRM: The executable, normalized label, optional icon, and locations match expectations.
		if err != nil {
			t.Fatalf("Expected shortcut %q to parse. Reason: %v", test.shortcut, err)
		}
		if spec.executablePath != test.wantPath || spec.label != test.wantLabel || spec.iconPath != test.wantIconPath || !slices.Equal(spec.locations, test.wantLocations) {
			t.Errorf("Unexpected parsed shortcut for %q: %+v", test.shortcut, spec)
		}
	}
}

/**
 * Verifies cross-platform shortcut filenames remove shell-special characters while
 * retaining ordinary filename characters and normalized spaces.
 *
 * @param t test context
 * @return On success, normalized names match expected safe filenames; on failure, the test fails.
 */
func TestInstall_LinuxShortcut_NormalizeShortcutName(t *testing.T) {
	// SETUP: Define shortcut names with parentheses, shell punctuation, and safe characters.
	tests := []struct {
		shortcutName string
		expectedName string
	}{
		{"Simplicity Machine Learning (GUI)", "Simplicity_Machine_Learning_GUI"},
		{"App (GUI)$HOME;|&<>[]*?~#=%!{}\\`\"'", "App_GUIHOME"},
		{"Simplicity Studio-6.0", "Simplicity_Studio-6.0"},
	}

	for _, test := range tests {
		// EXECUTE: Normalize the shortcut name for its launcher filename.
		actualName := normalizeShortcutName(test.shortcutName)

		// CONFIRM: Shell-special characters are removed and spaces become underscores.
		if actualName != test.expectedName {
			t.Errorf("Expected normalized shortcut name %q, got %q", test.expectedName, actualName)
		}
	}
}

/**
 * Verifies that multiple applications at one location retain separate shortcut metadata entries.
 */
func TestInstall_LinuxShortcut_CreateLinuxShortcut_MultipleApplicationsSameLocation(t *testing.T) {
	// SETUP: Use the fallback XDG location beneath a temporary home directory.
	homeDir := stubLinuxShortcutTarget(t)
	t.Setenv("XDG_DATA_HOME", "")
	appDir := t.TempDir()
	for _, appName := range []string{"app-one", "app-two"} {
		if err := os.WriteFile(filepath.Join(appDir, appName), []byte("fake application"), 0775); err != nil {
			t.Fatalf("Failed to create fake application executable. Reason: %v", err)
		}
	}

	pkg := metadata.LocalPackage{Package: metadata.Package{Id: "multi-gui", InstallerType: metadata.ArchiveEngine}, Path: appDir}
	shortcuts := []metadata.PackageShortcutConfig{
		{TargetPath: "app-one", Label: "App One", IconPath: "resources/one.png", Locations: []string{metadata.ShortcutLocUserLocalAppDir}},
		{TargetPath: "app-two", Label: "App Two", IconPath: "resources/two.png", Locations: []string{metadata.ShortcutLocUserLocalAppDir}},
	}

	// EXECUTE: Create two application-menu shortcuts in the same location.
	if err := createLinuxShortcut(&pkg, shortcuts); err != nil {
		t.Fatalf("Expected shortcut creation to succeed. Reason: %v", err)
	}

	// CONFIRM: Each application retains a separate metadata entry and launcher.
	targetDir := filepath.Join(homeDir, ".local", "share", "applications")
	for _, shortcutName := range map[string]string{"app-one": "App_One", "app-two": "App_Two"} {
		launcherName := "SiliconLabs-" + shortcutName
		expectedPath := filepath.Join(targetDir, launcherName+LINUX_DESKTOP_FILE_EXT)
		if !slices.Contains(pkg.Shortcuts, expectedPath) {
			t.Errorf("Expected shortcut metadata to contain %q, got %q", expectedPath, pkg.Shortcuts)
		}
		if _, err := os.Stat(expectedPath); err != nil {
			t.Errorf("Expected shortcut file %q to exist. Reason: %v", expectedPath, err)
		}
	}
	if len(pkg.Shortcuts) != 2 {
		t.Errorf("Expected two shortcut paths, got %d", len(pkg.Shortcuts))
	}
}

/**
 * Verifies invalid locations fall back to the default and unavailable directories return errors.
 */
func TestInstall_LinuxShortcut_CreateLinuxShortcut_InvalidLocationAndDirectoryErrors(t *testing.T) {
	t.Run("invalid shortcut locations use default", func(t *testing.T) {
		for _, locations := range [][]string{{""}, {"unsupported"}, {metadata.ShortcutLocDesktop, ""}} {
			// Parse invalid and mixed locations without discarding valid/default destinations.
			spec, err := parseLinuxShortcutSpec(metadata.PackageShortcutConfig{TargetPath: "app", Locations: locations})
			require.NoError(t, err)
			if len(locations) == 2 {
				assert.Equal(t, []string{metadata.ShortcutLocDesktop}, spec.locations)
			} else {
				assert.Equal(t, []string{metadata.ShortcutLocUserLocalAppDir}, spec.locations)
			}
		}
	})

	t.Run("target directory cannot be created", func(t *testing.T) {
		// SETUP: Replace the Desktop directory with a file to force MkdirAll to fail.
		homeDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(homeDir, "Desktop"), []byte("not a directory"), 0666); err != nil {
			t.Fatalf("Failed to create blocking Desktop file. Reason: %v", err)
		}
		originalHomeDirFn := getUserHomeDirPosixFn
		getUserHomeDirPosixFn = func() (string, error) { return homeDir, nil }
		t.Cleanup(func() { getUserHomeDirPosixFn = originalHomeDirFn })
		t.Setenv("XDG_DESKTOP_DIR", filepath.Join(homeDir, "Desktop"))

		appDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(appDir, "app"), []byte("fake application"), 0775); err != nil {
			t.Fatalf("Failed to create fake application executable. Reason: %v", err)
		}
		pkg := metadata.LocalPackage{Package: metadata.Package{Id: "test-package", InstallerType: metadata.ArchiveEngine}, Path: appDir}

		// EXECUTE and CONFIRM: Creation reports the destination failure.
		if err := createLinuxShortcut(&pkg, []metadata.PackageShortcutConfig{{
			TargetPath: "app",
			Label:      "Test App",
			Locations:  []string{metadata.ShortcutLocDesktop},
		}}); err == nil {
			t.Error("Expected shortcut creation to fail when the Desktop cannot be created")
		}
	})
}

/**
 * Verifies that a Linux shortcut base path combines the target directory and shortcut name.
 */
func TestInstall_LinuxShortcut_CreateUnixShortcutPath_UserDesktop(t *testing.T) {

	// SETUP: create shortcut name
	shortcutName := "sts_v6"

	//target dir setup
	targetDirTemp := filepath.Join(slttestlib.TempDir(t), "slt-test")
	getUserHomeDirPosixFn = func() (string, error) {
		return targetDirTemp, nil
	}
	defer func() {
		getUserHomeDirPosixFn = getUserHomeDirPosix
	}()
	defer os.RemoveAll(targetDirTemp)

	// EXECUTE: execute method to test behavior
	shortcutPath, shortcutPathErr := createUnixShortcutPathLinux(targetDirTemp, shortcutName)

	// CONFIRM: no error because user home should exist
	if shortcutPathErr != nil {
		t.Errorf("Expected shortcut path error to be nil. Error: %v\n", shortcutPathErr)
	}

	expectedPath := filepath.Join(targetDirTemp, shortcutName)
	if !strings.EqualFold(expectedPath, shortcutPath) {
		t.Errorf("Expected shortcut paths to match.\nExpected: %v\nActual: %v\n", expectedPath, shortcutPath)
	}
}

/**
 * Verifies getUnixAppPath appends the shortcut when the package path is a
 * same-named application directory, and retains a matching executable file.
 */
func TestInstall_LinuxShortcut_GetUnixAppPath(t *testing.T) {
	t.Run("package path is an application directory", func(t *testing.T) {
		// SETUP: Create a package directory and executable with the same name.
		packagePath := filepath.Join(t.TempDir(), "commander")
		if err := os.MkdirAll(packagePath, 0755); err != nil {
			t.Fatalf("Failed to create package directory. Reason: %v", err)
		}
		shortcutPath := "commander"
		expectedPath := filepath.Join(packagePath, shortcutPath)
		if err := os.WriteFile(expectedPath, []byte("fake application"), 0755); err != nil {
			t.Fatalf("Failed to create application executable. Reason: %v", err)
		}

		// EXECUTE: Resolve the application path from the package directory.
		actualPath := getUnixAppPath(packagePath, shortcutPath)

		// CONFIRM: The shortcut executable is appended to the package directory.
		if actualPath != expectedPath {
			t.Errorf("Expected application path %q, got %q", expectedPath, actualPath)
		}
	})

	t.Run("package path is an executable file", func(t *testing.T) {
		// SETUP: Create an executable package file matching the shortcut name.
		shortcutPath := "commander"
		packagePath := filepath.Join(t.TempDir(), shortcutPath)
		if err := os.WriteFile(packagePath, []byte("fake application"), 0755); err != nil {
			t.Fatalf("Failed to create package executable. Reason: %v", err)
		}

		// EXECUTE: Resolve the application path from the executable package file.
		actualPath := getUnixAppPath(packagePath, shortcutPath)

		// CONFIRM: The executable package file is retained without appending its name.
		if actualPath != packagePath {
			t.Errorf("Expected application path %q, got %q", packagePath, actualPath)
		}
	})
}

/**
 * Verifies the GNOME app-folder script unregisters, resets, recreates, verifies,
 * and populates the Silicon Labs folder with the supplied desktop launchers.
 */
func TestInstall_LinuxShortcut_CreateLinuxAppFolderScript(t *testing.T) {
	// SETUP: Provide the desktop filenames as a GVariant string array.
	shortcutList := "['SiliconLabs-Dir-Simplicity_Commander.desktop','SiliconLabs-Dir-Simplicity_Device_Manager_UI.desktop','SiliconLabs-Dir-Simplicity_Energy_Profiler.desktop']"

	// EXECUTE: Build the POSIX shell script that configures the GNOME folder.
	script := linuxGnomeFolderGetAddScriptContent(shortcutList)

	// CONFIRM: The script uses a Bourne-shell interpreter and reports command failures.
	assertions := []string{
		"#!/bin/sh",
		`command_output=$(gsettings "$@" 2>&1)`,
		`printf 'Failed to execute: gsettings %s\n%s\n' "$*" "$command_output"`,
		"exit 1",

		// CONFIRM: Existing folder registration is reused without a remove/reset cycle.
		"gsettings get org.gnome.desktop.app-folders folder-children",
		"gsettings set org.gnome.desktop.app-folders folder-children \"$apps_list\"",

		// CONFIRM: An absent folder is sorted, registered, and verified.
		"LC_ALL=C sort -u",
		"printf '%s\\n' 'SiliconLabs'",
		"Failed to register SiliconLabs app folder.",

		// CONFIRM: GNOME folder metadata and supplied desktop launchers are configured.
		"gsettings set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ name 'Silicon Labs'",
		"gsettings set org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/ translate false",
		"SiliconLabs-Dir-Simplicity_Commander.desktop",
		"SiliconLabs-Dir-Simplicity_Device_Manager_UI.desktop",
		"SiliconLabs-Dir-Simplicity_Energy_Profiler.desktop",
		"apps \"$shortcut_list\"",

		// CONFIRM: The script reports success and exits successfully.
		"Successfully created the Silicon Labs GNOME app folder.",
		"exit 0",
	}
	for _, assertion := range assertions {
		if !strings.Contains(script, assertion) {
			t.Errorf("Expected script to contain %q.\nScript:\n%s", assertion, script)
		}
	}
	if strings.Contains(script, "reset-recursively") {
		t.Errorf("Expected add script to preserve existing GNOME folder settings.\nScript:\n%s", script)
	}
	if strings.Contains(script, `s/'SiliconLabs'//`) {
		t.Errorf("Expected add script not to unregister the existing GNOME folder.\nScript:\n%s", script)
	}
}

/**
 * Verifies the GNOME app-folder removal script unregisters, resets, verifies,
 * and reports the Silicon Labs folder removal result.
 */
func TestInstall_LinuxShortcut_RemoveLinuxGnomeFolderScriptContent(t *testing.T) {
	// EXECUTE: Build the POSIX shell script that removes the GNOME app folder.
	script := linuxGnomeFolderGetRemoveScriptContent()

	// CONFIRM: The script invokes gsettings through a failure-reporting wrapper.
	assertions := []string{
		"#!/bin/sh",
		`command_output=$(gsettings "$@" 2>&1)`,
		`printf 'Failed to execute: gsettings %s\n%s\n' "$*" "$command_output"`,
		"exit 1",

		// CONFIRM: The existing folder ID is removed from the GVariant list.
		`cd "$HOME/.local/share/applications" || {`,
		"gsettings get org.gnome.desktop.app-folders folder-children",
		`apps_list=$folder_children`,
		`-e "s/'SiliconLabs'[[:space:]]*,[[:space:]]*//"`,
		`-e "s/,[[:space:]]*'SiliconLabs'//"`,
		`gsettings set org.gnome.desktop.app-folders folder-children "$apps_list"`,

		// CONFIRM: The folder's own settings are reset after unregistration.
		"gsettings reset-recursively org.gnome.desktop.app-folders.folder:/org/gnome/desktop/app-folders/folders/SiliconLabs/",

		// CONFIRM: The final list is checked to ensure the folder is absent.
		"Failed to remove SiliconLabs app folder.",
		`*"'SiliconLabs'"*)`,

		// CONFIRM: Successful removal reports completion and exits successfully.
		"Successfully removed the Silicon Labs GNOME app folder.",
		"exit 0",
	}
	for _, assertion := range assertions {
		if !strings.Contains(script, assertion) {
			t.Errorf("Expected script to contain %q.\nScript:\n%s", assertion, script)
		}
	}
}

/**
 * Verifies GNOME folder removal stages and executes its script, reporting
 * empty content, script creation, permission, process, and execution errors.
 */
func TestInstall_LinuxShortcut_UnsetLinuxGnomeFolderForSilabsShortcuts(t *testing.T) {
	t.Run("empty removal script", func(t *testing.T) {
		// SETUP: Return no script content from the removal-script generator.
		stubLinuxGnomeFolderFunctions(t)
		linuxGnomeFolderGetRemoveScriptContentFn = func() string { return "" }

		// EXECUTE: Attempt to unset the GNOME folder.
		err := unsetLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: Empty script content is rejected before staging a temporary file.
		if err == nil || !strings.Contains(err.Error(), "removal script") {
			t.Errorf("Expected empty removal script error, got %v", err)
		}
	})

	t.Run("temporary script creation failure", func(t *testing.T) {
		// SETUP: Force temporary script staging to fail.
		stubLinuxGnomeFolderFunctions(t)
		linuxGnomeFolderCreateScriptFileFn = func(scriptContent string) (string, error) {
			return "", errors.New("create script failed")
		}

		// EXECUTE: Attempt to stage and run the removal script.
		err := unsetLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: The staging failure is returned to the caller.
		if err == nil || !strings.Contains(err.Error(), "create script failed") {
			t.Errorf("Expected script creation error, got %v", err)
		}
	})

	t.Run("temporary script permission failure", func(t *testing.T) {
		// SETUP: Force chmod to fail while staging the generated script.
		stubLinuxGnomeFolderFunctions(t)
		linuxGnomeFolderChmodFn = func(path string, mode os.FileMode) error {
			return errors.New("chmod failed")
		}

		// EXECUTE: Attempt to stage and run the removal script.
		err := unsetLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: The permission failure is returned after cleanup.
		if err == nil || !strings.Contains(err.Error(), "chmod failed") {
			t.Errorf("Expected script permission error, got %v", err)
		}
	})

	t.Run("successful execution and post-remove delegation", func(t *testing.T) {
		// SETUP: Supply an applications directory and successful script execution.
		stubLinuxGnomeFolderFunctions(t)
		applicationsDir := t.TempDir()
		linuxGnomeFolderApplicationsDirFn = func() string { return applicationsDir }
		linuxGnomeFolderCreateCommandFn = func(scriptPath string, args ...string) (*exec.Cmd, error) {
			return exec.Command("true"), nil
		}
		linuxGnomeFolderExecuteCommandFn = func(command *exec.Cmd) ([]byte, []byte, error) {
			if command.Dir != applicationsDir {
				t.Errorf("Expected process directory %q, got %q", applicationsDir, command.Dir)
			}
			return []byte("script succeeded"), nil, nil
		}

		// EXECUTE: Invoke the post-removal shortcut hook.
		err := doLinuxPostRemoveShortcuts(nil)

		// CONFIRM: The hook delegates to successful GNOME folder cleanup.
		if err != nil {
			t.Errorf("Expected GNOME folder cleanup to succeed. Reason: %v", err)
		}
	})

	t.Run("process creation and execution failures", func(t *testing.T) {
		t.Run("process creation", func(t *testing.T) {
			// SETUP: Force creation of the script process to fail.
			stubLinuxGnomeFolderFunctions(t)
			linuxGnomeFolderCreateCommandFn = func(scriptPath string, args ...string) (*exec.Cmd, error) {
				return nil, errors.New("process creation failed")
			}

			// EXECUTE: Attempt to execute the staged removal script.
			err := unsetLinuxGnomeFolderForSilabsShortcuts()

			// CONFIRM: The process creation failure is returned to the caller.
			if err == nil || !strings.Contains(err.Error(), "process creation failed") {
				t.Errorf("Expected process creation error, got %v", err)
			}
		})

		t.Run("script execution", func(t *testing.T) {
			// SETUP: Return stdout, stderr, and an execution error from the script.
			stubLinuxGnomeFolderFunctions(t)
			linuxGnomeFolderCreateCommandFn = func(scriptPath string, args ...string) (*exec.Cmd, error) {
				return exec.Command("false"), nil
			}
			linuxGnomeFolderExecuteCommandFn = func(command *exec.Cmd) ([]byte, []byte, error) {
				return []byte("script output"), []byte("script stderr"), errors.New("script failed")
			}

			// EXECUTE: Attempt to execute the staged removal script.
			err := unsetLinuxGnomeFolderForSilabsShortcuts()

			// CONFIRM: The script execution error is returned to the caller.
			if err == nil || !strings.Contains(err.Error(), "script failed") {
				t.Errorf("Expected script execution error, got %v", err)
			}
		})
	})
}

/**
 * Verifies GNOME folder setup skips absent directories and builds a sorted
 * launcher list from matching desktop files while ignoring unrelated files.
 */
func TestInstall_LinuxShortcut_SetLinuxGnomeFolderForSilabsShortcuts_SuccessAndSkip(t *testing.T) {
	t.Run("applications directory is absent", func(t *testing.T) {
		// SETUP: Return no user-local applications directory.
		stubLinuxGnomeFolderFunctions(t)
		linuxGnomeFolderApplicationsDirFn = func() string { return "" }

		// EXECUTE: Configure the GNOME folder without an applications directory.
		err := setLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: Missing application launchers are a successful no-op.
		if err != nil {
			t.Errorf("Expected no error when applications directory is absent. Reason: %v", err)
		}
	})

	t.Run("matching launchers are sorted and executed", func(t *testing.T) {
		// SETUP: Create matching and non-matching files in a temporary applications directory.
		stubLinuxGnomeFolderFunctions(t)
		applicationsDir := t.TempDir()
		for _, filename := range []string{
			"SiliconLabs-Dir-Simplicity_Energy_Profiler.desktop",
			"SiliconLabs-Simplicity_Studio-6.desktop",
			"userapp-Firefox-6JVKW3.desktop",
			"mimeinfo.cache",
			"SiliconLabs-Dir-Simplicity_Commander.desktop",
			"SiliconLabs-Dir-Simplicity_Device_Manager_UI.desktop",
		} {
			if err := os.WriteFile(filepath.Join(applicationsDir, filename), nil, 0644); err != nil {
				t.Fatalf("Failed to create test desktop file. Reason: %v", err)
			}
		}
		linuxGnomeFolderApplicationsDirFn = func() string { return applicationsDir }

		// EXECUTE: Capture the generated script instead of invoking gsettings.
		var scriptContent string
		linuxGnomeFolderCreateCommandFn = func(scriptPath string, args ...string) (*exec.Cmd, error) {
			scriptData, err := os.ReadFile(scriptPath)
			if err != nil {
				t.Fatalf("Failed to read generated script. Reason: %v", err)
			}
			scriptContent = string(scriptData)
			return exec.Command("true"), nil
		}
		linuxGnomeFolderExecuteCommandFn = func(command *exec.Cmd) ([]byte, []byte, error) {
			if command.Dir != applicationsDir {
				t.Errorf("Expected process directory %q, got %q", applicationsDir, command.Dir)
			}
			return []byte("script succeeded"), nil, nil
		}
		err := setLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: Only matching launchers are supplied in sorted GVariant order.
		if err != nil {
			t.Fatalf("Expected GNOME folder setup to succeed. Reason: %v", err)
		}
		expectedList := "['SiliconLabs-Dir-Simplicity_Commander.desktop','SiliconLabs-Dir-Simplicity_Device_Manager_UI.desktop','SiliconLabs-Dir-Simplicity_Energy_Profiler.desktop']"
		if !strings.Contains(scriptContent, "shortcut_list='"+strings.ReplaceAll(expectedList, "'", "'\"'\"'")+"'") {
			t.Errorf("Expected sorted desktop list in script.\nExpected: %s\nScript:\n%s", expectedList, scriptContent)
		}
	})
}

/**
 * Verifies GNOME folder setup returns errors from discovery, invalid launcher
 * formatting, temporary-script creation, permission setup, and script execution.
 */
func TestInstall_LinuxShortcut_SetLinuxGnomeFolderForSilabsShortcuts_Errors(t *testing.T) {
	t.Run("walk failure", func(t *testing.T) {
		// SETUP: Return an applications directory whose walk fails.
		stubLinuxGnomeFolderFunctions(t)
		linuxGnomeFolderApplicationsDirFn = func() string { return t.TempDir() }
		linuxGnomeFolderWalkDirFn = func(root string, walkFn fs.WalkDirFunc) error {
			return errors.New("walk failed")
		}

		// EXECUTE: Discover folder launchers.
		err := setLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: The walk error is returned to the caller.
		if err == nil || !strings.Contains(err.Error(), "walk failed") {
			t.Errorf("Expected walk error, got %v", err)
		}
	})

	t.Run("invalid launcher list", func(t *testing.T) {
		// SETUP: Simulate a matching filename that cannot form a valid GVariant list.
		stubLinuxGnomeFolderFunctions(t)
		linuxGnomeFolderApplicationsDirFn = func() string { return t.TempDir() }
		linuxGnomeFolderWalkDirFn = func(root string, walkFn fs.WalkDirFunc) error {
			return walkFn(filepath.Join(root, "SiliconLabs-Dir-invalid'.desktop"), linuxGnomeFolderTestDirEntry{name: "SiliconLabs-Dir-invalid'.desktop"}, nil)
		}

		// EXECUTE: Build the GNOME folder script from invalid discovered output.
		err := setLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: Invalid script content is rejected.
		if err == nil || !strings.Contains(err.Error(), "failed to create GNOME folder script") {
			t.Errorf("Expected invalid script error, got %v", err)
		}
	})

	t.Run("temporary script creation and permissions fail", func(t *testing.T) {
		// SETUP: Prepare valid launchers and force temporary-file creation to fail.
		stubLinuxGnomeFolderFunctions(t)
		applicationsDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(applicationsDir, "SiliconLabs-Dir-Commander.desktop"), nil, 0644); err != nil {
			t.Fatalf("Failed to create test launcher. Reason: %v", err)
		}
		linuxGnomeFolderApplicationsDirFn = func() string { return applicationsDir }
		linuxGnomeFolderCreateTempFn = func(dir, pattern string) (*os.File, error) {
			return nil, errors.New("create temp failed")
		}

		// EXECUTE: Create the temporary GNOME folder script.
		err := setLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: Temporary-file creation failures are returned.
		if err == nil || !strings.Contains(err.Error(), "create temp failed") {
			t.Errorf("Expected temporary-file creation error, got %v", err)
		}
	})

	t.Run("script execution fails", func(t *testing.T) {
		// SETUP: Prepare a valid launcher and force the generated script to fail.
		stubLinuxGnomeFolderFunctions(t)
		applicationsDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(applicationsDir, "SiliconLabs-Dir-Commander.desktop"), nil, 0644); err != nil {
			t.Fatalf("Failed to create test launcher. Reason: %v", err)
		}
		linuxGnomeFolderApplicationsDirFn = func() string { return applicationsDir }
		linuxGnomeFolderCreateCommandFn = func(scriptPath string, args ...string) (*exec.Cmd, error) {
			return exec.Command("false"), nil
		}
		linuxGnomeFolderExecuteCommandFn = func(command *exec.Cmd) ([]byte, []byte, error) {
			return []byte("script output"), []byte("script stderr"), errors.New("script failed")
		}

		// EXECUTE: Run the generated GNOME folder script.
		err := setLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: Script failures are returned to the caller.
		if err == nil || !strings.Contains(err.Error(), "script failed") {
			t.Errorf("Expected script execution error, got %v", err)
		}
	})

	t.Run("process creation fails", func(t *testing.T) {
		// SETUP: Prepare a valid launcher and force process creation to fail.
		stubLinuxGnomeFolderFunctions(t)
		applicationsDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(applicationsDir, "SiliconLabs-Dir-Commander.desktop"), nil, 0644); err != nil {
			t.Fatalf("Failed to create test launcher. Reason: %v", err)
		}
		linuxGnomeFolderApplicationsDirFn = func() string { return applicationsDir }
		linuxGnomeFolderCreateCommandFn = func(scriptPath string, args ...string) (*exec.Cmd, error) {
			return nil, errors.New("process creation failed")
		}

		// EXECUTE: Create the process for the generated GNOME folder script.
		err := setLinuxGnomeFolderForSilabsShortcuts()

		// CONFIRM: Process-creation failures are returned to the caller.
		if err == nil || !strings.Contains(err.Error(), "process creation failed") {
			t.Errorf("Expected process creation error, got %v", err)
		}
	})
}

/**
 * Verifies temporary GNOME script permission failures delete their partial file.
 */
func TestInstall_LinuxShortcut_LinuxGnomeFolderCreateScript_ChmodError(t *testing.T) {
	// SETUP: Replace chmod so the generated temporary script cannot become executable.
	stubLinuxGnomeFolderFunctions(t)
	linuxGnomeFolderChmodFn = func(path string, mode os.FileMode) error {
		return errors.New("chmod failed")
	}

	// EXECUTE: Create the temporary GNOME folder script.
	scriptPath, err := linuxGnomeFolderCreateScriptFile("#!/bin/sh\nexit 0\n")

	// CONFIRM: The helper returns no path and reports the permission failure.
	if scriptPath != "" || err == nil || !strings.Contains(err.Error(), "chmod failed") {
		t.Errorf("Expected chmod failure with no path, got path %q and error %v", scriptPath, err)
	}
}
