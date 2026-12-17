//go:build darwin
// +build darwin

/*******************************************************************************
 * @file
 * @brief Tests resolution of macOS application bundles and shortcut destinations.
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

// The build tags above are used to exclude this file from the build if the platform is not Darwin.
// This is to prevent the tests from running on non-Darwin platforms.

//Package shortcuts unit tests
package shortcuts

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"slt/slt_core/metadata"
	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func isMacOrLinux() bool {
	return runtime.GOOS == "linux" || runtime.GOOS == "darwin"
}

/**
 * Test createMacShortcut creates default and explicitly located proxies for every application.
 *
 * @return On success, all requested proxy bundles and metadata are created; on failure, the test fails.
 */
func TestCreateMacShortcut_DefaultAndExplicitLocations(t *testing.T) {
	// Create two archive-installed application bundles.
	archiveDir := t.TempDir()
	alphaApp := filepath.Join(archiveDir, "Alpha.app")
	betaApp := filepath.Join(archiveDir, "Beta.app")
	require.NoError(t, os.MkdirAll(alphaApp, 0755))
	require.NoError(t, os.MkdirAll(betaApp, 0755))

	// Redirect per-user output locations into a disposable home directory.
	homeDir := t.TempDir()
	getUserHomeDirPosixFn = func() (string, error) { return homeDir, nil }
	t.Cleanup(func() { getUserHomeDirPosixFn = getUserHomeDirPosix })

	// Create one default application-menu proxy and two explicitly located proxies.
	pkg := metadata.LocalPackage{Package: metadata.Package{Id: "test-app"}, Path: archiveDir}
	err := createMacShortcut(&pkg, []metadata.PackageShortcutConfig{
		{TargetPath: "Alpha.app", Label: "Alpha App", IconPath: "Resources/Alpha.icns"},
		{
			TargetPath: "Beta.app",
			Label:      "Beta App",
			IconPath:   "Resources/Beta.icns",
			Locations:  []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocUserAppDir},
		},
	})
	require.NoError(t, err)

	// Confirm every proxy exists in its requested per-user directory.
	alphaProxy := filepath.Join(homeDir, "Applications", "SiliconLabs", "Alpha_App.app")
	betaDesktopProxy := filepath.Join(homeDir, "Desktop", "Beta_App.app")
	betaAppProxy := filepath.Join(homeDir, "Applications", "SiliconLabs", "Beta_App.app")
	for _, proxyPath := range []string{alphaProxy, betaDesktopProxy, betaAppProxy} {
		_, statErr := os.Stat(proxyPath)
		assert.NoError(t, statErr, "expected proxy at %s", proxyPath)
	}

	// Confirm the package records all output paths for cleanup and version updates.
	require.NotEmpty(t, pkg.Shortcuts)
	assert.Equal(t, []string{alphaProxy, betaDesktopProxy, betaAppProxy}, pkg.Shortcuts)
}

/**
 * Test createMacShortcut uses an installed application bundle path without reparsing it.
 *
 * @return On success, a proxy targets pkg.Path; on failure, the test fails.
 */
func TestCreateMacShortcut_DirectPackageApplicationPath(t *testing.T) {
	// Create a package path that already names an application bundle.
	appPath := filepath.Join(t.TempDir(), "Direct App.app")
	require.NoError(t, os.MkdirAll(appPath, 0755))
	homeDir := t.TempDir()
	getUserHomeDirPosixFn = func() (string, error) { return homeDir, nil }
	t.Cleanup(func() { getUserHomeDirPosixFn = getUserHomeDirPosix })

	// Use an empty relative path, which is valid only for direct application package paths.
	pkg := metadata.LocalPackage{Package: metadata.Package{Id: "direct"}, Path: appPath}
	require.NoError(t, createMacShortcut(&pkg, []metadata.PackageShortcutConfig{{
		Label:     "Direct App",
		Locations: []string{metadata.ShortcutLocUserAppDir},
	}}))

	// Confirm the recorded executable path remains the unmodified package path.
	require.NotEmpty(t, pkg.Shortcuts)
	assert.Contains(t, pkg.Shortcuts,
		filepath.Join(homeDir, "Applications", "SiliconLabs", "Direct_App.app"))
}

/**
 * Test createMacShortcut continues processing later applications after an earlier failure.
 *
 * @return On success, an aggregated error and later successful proxy are observed; on failure, the test fails.
 */
func TestCreateMacShortcut_ContinuesAfterFailure(t *testing.T) {
	// Create only the application requested by the valid shortcut entry.
	archiveDir := t.TempDir()
	validApp := filepath.Join(archiveDir, "Valid.app")
	require.NoError(t, os.MkdirAll(validApp, 0755))
	homeDir := t.TempDir()
	getUserHomeDirPosixFn = func() (string, error) { return homeDir, nil }
	t.Cleanup(func() { getUserHomeDirPosixFn = getUserHomeDirPosix })

	// Place a missing target before a valid default shortcut.
	pkg := metadata.LocalPackage{Package: metadata.Package{Id: "continue"}, Path: archiveDir}
	err := createMacShortcut(&pkg, createTestShortcutConfigs("Missing.app:Missing", "Valid.app:Valid"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Missing.app")

	// Confirm the valid proxy and only its metadata remain after the failure.
	validProxy := filepath.Join(homeDir, "Applications", "SiliconLabs", "Valid.app")
	_, statErr := os.Stat(validProxy)
	assert.NoError(t, statErr)
	require.NotEmpty(t, pkg.Shortcuts)
	assert.Equal(t, []string{validProxy}, pkg.Shortcuts)
}

/**
 * Test parseMacShortcutSpec validates locations and normalizes configured and fallback labels.
 *
 * @param t test context
 * @return On success, valid specifications are parsed and invalid specifications fail; on failure, the test fails.
 */
func TestCreateMacShortcut_ParseMacShortcutSpec_SuccessAndFailure(t *testing.T) {
	// Use a package label as the fallback for an omitted shortcut label.
	pkg := &metadata.LocalPackage{Package: metadata.Package{Id: "test", Label: "Fallback Label"}, Path: "/archive"}
	spec, err := parseMacShortcutSpec(metadata.PackageShortcutConfig{
		TargetPath: "Tool.app",
		Locations:  []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocUserAppDir},
	}, pkg)
	require.NoError(t, err)
	assert.Equal(t, "Tool.app", spec.executablePath)
	assert.Equal(t, "Fallback_Label", spec.label)
	assert.Empty(t, spec.iconPath)
	assert.Equal(t, []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocUserAppDir}, spec.locations)

	// Confirm a fallback package label removes shell-special filename characters.
	spec, err = parseMacShortcutSpec(metadata.PackageShortcutConfig{
		TargetPath: "SimplicityMachineLearning.app",
	}, &metadata.LocalPackage{
		Package: metadata.Package{Id: "sml", Label: "Simplicity Machine Learning (GUI)"},
		Path:    "/archive",
	})
	require.NoError(t, err)
	assert.Equal(t, "Simplicity_Machine_Learning_GUI", spec.label)

	// Confirm an explicit label removes the same shell-special filename characters.
	spec, err = parseMacShortcutSpec(metadata.PackageShortcutConfig{
		TargetPath: "SimplicityMachineLearning.app",
		Label:      "Simplicity Machine Learning (GUI)",
	}, pkg)
	require.NoError(t, err)
	assert.Equal(t, "Simplicity_Machine_Learning_GUI", spec.label)

	// Confirm a non-empty icon is retained while absent and whitespace-only values are empty.
	spec, err = parseMacShortcutSpec(metadata.PackageShortcutConfig{
		TargetPath: "Tool.app",
		Label:      "Tool Name",
		IconPath:   "Resources/Tool.icns",
		Locations:  []string{metadata.ShortcutLocDesktop},
	}, pkg)
	require.NoError(t, err)
	assert.Equal(t, "Tool_Name", spec.label)
	assert.Equal(t, "Resources/Tool.icns", spec.iconPath)
	for _, shortcut := range []metadata.PackageShortcutConfig{
		{TargetPath: "Tool.app", Label: "Tool", Locations: []string{metadata.ShortcutLocDesktop}},
		{TargetPath: "Tool.app", Label: "Tool", IconPath: "   ", Locations: []string{metadata.ShortcutLocDesktop}},
	} {
		spec, err = parseMacShortcutSpec(shortcut, pkg)
		require.NoError(t, err)
		assert.Empty(t, spec.iconPath)
	}

	// Skip unsupported destinations and fall back to the per-user Applications directory.
	spec, err = parseMacShortcutSpec(metadata.PackageShortcutConfig{
		TargetPath: "Tool.app",
		Label:      "Tool",
		Locations:  []string{metadata.ShortcutLocStartMenu},
	}, pkg)
	require.NoError(t, err)
	assert.Equal(t, []string{metadata.ShortcutLocUserAppDir}, spec.locations)

	// Reject empty target paths outside an application package path.
	_, err = parseMacShortcutSpec(createTestShortcutConfigs(":Tool")[0], pkg)
	assert.Error(t, err)
}

/**
 * TestCreateMacShortcut_CreateShortcutBundleNormalizesPath verifies that
 * bundle paths normalize spaces without changing generated display metadata.
 *
 * @param t Go test context
 * @return On success, return normalized bundle paths; on failure, return test failures.
 */
func TestCreateMacShortcut_CreateShortcutBundleNormalizesPath(t *testing.T) {
	shortcutDir := t.TempDir()
	targetPath := filepath.Join(t.TempDir(), "Target.app")
	require.NoError(t, os.MkdirAll(targetPath, 0755))

	// A space-containing label must use underscores only in the output path.
	shortcutBundle, err := createShortcutBundle(shortcutDir, "Application Name", "test", targetPath, "")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(shortcutDir, "Application_Name.app"), shortcutBundle)
	plistData, err := os.ReadFile(filepath.Join(shortcutBundle, "Contents", "Info.plist"))
	require.NoError(t, err)
	assert.Contains(t, string(plistData), "<string>Application Name</string>")

	// An existing application suffix must not be appended a second time.
	shortcutBundle, err = createShortcutBundle(shortcutDir, "Application Name.app", "test", targetPath, "")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(shortcutDir, "Application_Name.app"), shortcutBundle)
	assert.NotContains(t, shortcutBundle, ".app.app")
}

/**
 * Test proxy bundle helpers quote shell paths and escape plist values.
 *
 * @return On success, generated files preserve special characters safely; on failure, the test fails.
 */
func TestCreateMacShortcut_MacProxyBundleHelpers_EscapeSpecialCharacters(t *testing.T) {
	// Create a script for an application path containing spaces and shell metacharacters.
	execDir := filepath.Join(t.TempDir(), "Contents", "MacOS")
	require.NoError(t, os.MkdirAll(execDir, 0755))
	targetPath := `/archive/Tool "Special" $HOME.app`
	require.NoError(t, createBundleScript(execDir, targetPath))

	// Confirm the proxy script contains a quoted application path.
	scriptData, err := os.ReadFile(filepath.Join(execDir, "run.sh"))
	require.NoError(t, err)
	assert.Contains(t, string(scriptData), strconv.Quote(targetPath))

	// Create a plist with XML-significant characters in its display name.
	shortcutBundle := filepath.Join(t.TempDir(), "Tool.app")
	require.NoError(t, os.MkdirAll(filepath.Join(shortcutBundle, "Contents"), 0755))
	require.NoError(t, createInfoPlist(shortcutBundle, `Tool & "More"`, ""))

	// Confirm display metadata is XML-escaped in the generated plist.
	plistData, err := os.ReadFile(filepath.Join(shortcutBundle, "Contents", "Info.plist"))
	require.NoError(t, err)
	assert.Contains(t, string(plistData), "Tool &amp; &#34;More&#34;")
}

/**
 * Test createMacShortcut creates a legacy application-directory proxy.
 *
 * @return On success, the proxy bundle files are created; on failure, the test fails.
 */
func TestCreateMacShortcut_CreateMacShortcut_Success(t *testing.T) {

	// SETUP: Create path to fake application exe file
	appDir := slttestlib.TempDir(t)
	appExeName := "SimplicityStudio-6.app"
	appPath := filepath.Join(appDir, appExeName)
	appResourcesName := "SimplicityStudioResources-6"
	appResourcesPath := filepath.Join(appDir, appResourcesName)
	os.Mkdir(appPath, 0775)
	os.Mkdir(appResourcesPath, 0775)

	shortcutPath := "../SimplicityStudio-6.app"
	shortcutName := "SimplicityStudio-6"
	shortcutValue := fmt.Sprintf("%s:%s", shortcutPath, shortcutName)
	shortcuts := createTestShortcutConfigs(shortcutValue)

	//target dir setup
	targetDirTemp := filepath.Join(slttestlib.TempDir(t), "slt-test")
	getUserHomeDirPosixFn = func() (string, error) {
		return targetDirTemp, nil
	}
	defer func() {
		getUserHomeDirPosixFn = getUserHomeDirPosix
	}()
	defer os.RemoveAll(targetDirTemp)

	//CREATE: create package that refers to fake application exe
	// on MacOS, pkg has path to resources directory. simulate
	// scenario in this test.
	pkg := metadata.LocalPackage{
		Package: metadata.Package{
			InstallerType: metadata.ArchiveEngine,
		},
		Path: appResourcesPath,
	}

	// EXEUCTE: execute method to test behavior
	actualErr := createMacShortcut(&pkg, shortcuts)

	// VERIFY: validate results only on Mac & Linux
	if isMacOrLinux() {
		// CONFIRM: error should NOT occur
		if actualErr != nil {
			t.Errorf("Expected error to be nil. Error: %v\n", actualErr)
		}

		// VERIFY: paths for symlink match
		expectedAppBundlePath := filepath.Join(targetDirTemp, "Applications", "SiliconLabs", shortcutName+".app")

		// VERIFY: expectedAppBundlePath actually exists
		if _, err := os.Stat(expectedAppBundlePath); os.IsNotExist(err) {
			t.Errorf("Expected app bundle path does not exist: %s", expectedAppBundlePath)
		}

		// VERIFY: bundle contains Info.plist file
		infoPlistPath := filepath.Join(expectedAppBundlePath, "Contents", "Info.plist")
		if _, err := os.Stat(infoPlistPath); os.IsNotExist(err) {
			t.Errorf("Info.plist file not found in bundle: %s", infoPlistPath)
		}

		// VERIFY: bundle contains Contents/MacOS/run.sh
		runScriptPath := filepath.Join(expectedAppBundlePath, "Contents", "MacOS", "run.sh")
		if _, err := os.Stat(runScriptPath); os.IsNotExist(err) {
			t.Errorf("run.sh file not found in bundle: %s", runScriptPath)
		}
	}
}

/**
 * Test createMacShortcut accepts a package path that already names an application bundle.
 *
 * @return On success, the proxy bundle files are created; on failure, the test fails.
 */
func TestCreateMacShortcut_CreateMacShortcut_Success_Case2(t *testing.T) {

	// SETUP: Create path to fake application exe file
	appDir := slttestlib.TempDir(t)
	appExeName := "SimplicityStudio-6.app"
	appResourcesName := "SimplicityStudioResources-6"
	appPath := filepath.Join(appDir, appResourcesName, appExeName)
	appResourcesPath := appPath
	createDirErr := os.MkdirAll(appPath, 0775)
	if createDirErr != nil {
		t.Errorf("Failed to create test appPath dir: %s", appPath)
	}

	shortcutPath := appExeName
	shortcutName := "SimplicityStudio-6"
	shortcutValue := fmt.Sprintf("%s:%s", shortcutPath, shortcutName)
	shortcuts := createTestShortcutConfigs(shortcutValue)

	//target dir setup
	targetDirTemp := filepath.Join(slttestlib.TempDir(t), "slt-test")
	getUserHomeDirPosixFn = func() (string, error) {
		return targetDirTemp, nil
	}
	defer func() {
		getUserHomeDirPosixFn = getUserHomeDirPosix
	}()
	defer os.RemoveAll(targetDirTemp)

	//CREATE: create package that refers to fake application exe
	// on MacOS, pkg has path to resources directory. simulate
	// scenario in this test.
	pkg := metadata.LocalPackage{
		Package: metadata.Package{
			InstallerType: metadata.ArchiveEngine,
		},
		Path: appResourcesPath,
	}

	// EXEUCTE: execute method to test behavior
	actualErr := createMacShortcut(&pkg, shortcuts)

	// VERIFY: validate results only on Mac & Linux
	if isMacOrLinux() {
		// CONFIRM: error should NOT occur
		if actualErr != nil {
			t.Errorf("Expected error to be nil. Error: %v\n", actualErr)
		}

		// VERIFY: paths for symlink match
		expectedAppBundlePath := filepath.Join(targetDirTemp, "Applications", "SiliconLabs", shortcutName+".app")

		// VERIFY: expectedAppBundlePath actually exists
		if _, err := os.Stat(expectedAppBundlePath); os.IsNotExist(err) {
			t.Errorf("Expected app bundle path does not exist: %s", expectedAppBundlePath)
		}

		// VERIFY: bundle contains Info.plist file
		infoPlistPath := filepath.Join(expectedAppBundlePath, "Contents", "Info.plist")
		if _, err := os.Stat(infoPlistPath); os.IsNotExist(err) {
			t.Errorf("Info.plist file not found in bundle: %s", infoPlistPath)
		}

		// VERIFY: bundle contains Contents/MacOS/run.sh
		runScriptPath := filepath.Join(expectedAppBundlePath, "Contents", "MacOS", "run.sh")
		if _, err := os.Stat(runScriptPath); os.IsNotExist(err) {
			t.Errorf("run.sh file not found in bundle: %s", runScriptPath)
		}
	}
}

/**
 * Test parseShortcutPathAndName preserves a shortcut without a label separator.
 *
 * @return On success, the expected path and package-derived label are returned; on failure, the test fails.
 */
func TestCreateMacShortcut_ParseShortcutPathAndName_SingleValue(t *testing.T) {

	shortcut := "SimplicityStudio-6"
	label := "Simplicity Studio V6"
	pkg := metadata.LocalPackage{
		Package: metadata.Package{
			Label:   label,
			Version: "6.0.0",
		},
	}
	path, name := parseShortcutPathAndName(shortcut, &pkg)

	expectedPath := shortcut

	if !strings.EqualFold(expectedPath, path) {
		t.Errorf("Expected path to match. Expected: %s\nActual: %s\n", expectedPath, path)
	}

	if !strings.EqualFold(pkg.Label, name) {
		t.Errorf("Expected name to match. Expected: %s\nActual: %s\n", pkg.Label, name)
	}
}

/**
 * Test parseShortcutPathAndName separates a relative path and label.
 *
 * @return On success, the expected path and label are returned; on failure, the test fails.
 */
func TestCreateMacShortcut_ParseShortcutPathAndName_PathAndName(t *testing.T) {

	expectedPath := "SimplicityStudio-6"
	expectedName := "STS_v6"
	shortcut := fmt.Sprintf("%s:%s", expectedPath, expectedName)
	pkg := metadata.LocalPackage{
		Package: metadata.Package{
			Label:   expectedName,
			Version: "6.0.0",
		},
	}
	path, name := parseShortcutPathAndName(shortcut, &pkg)

	if !strings.EqualFold(expectedPath, path) {
		t.Errorf("Expected path to match. Expected: %s\nActual: %s\n", expectedPath, path)
	}

	if !strings.EqualFold(pkg.Label, name) {
		t.Errorf("Expected name to match. Expected: %s\nActual: %s\n", pkg.Label, name)
	}
}

/**
 * Test parseShortcutPathAndName preserves an explicitly empty label.
 *
 * @return On success, the expected path and empty label are returned; on failure, the test fails.
 */
func TestCreateMacShortcut_ParseShortcutPathAndName_PathAndMissingName(t *testing.T) {

	expectedPath := "../../SiliconLabs/SimplicityStudio-6.app"
	expectedName := ""
	shortcut := fmt.Sprintf("%s:%s", expectedPath, expectedName)
	pkg := metadata.LocalPackage{
		Package: metadata.Package{
			Label: expectedName,
		},
	}
	path, name := parseShortcutPathAndName(shortcut, &pkg)

	if !strings.EqualFold(expectedPath, path) {
		t.Errorf("Expected path to match. Expected: %s\nActual: %s\n", expectedPath, path)
	}

	if !strings.EqualFold(expectedName, name) {
		t.Errorf("Expected name to match. Expected: %s\nActual: %s\n", expectedName, name)
	}
}

/**
 * Test deleteExistingUnixShortcut succeeds for a path that does not exist.
 *
 * @return On success, no error is returned; on failure, the test fails.
 */
func TestCreateMacShortcut_DeleteExistingUnixShortcut_NoExist(t *testing.T) {

	// Create path to non-exist application
	appDir := slttestlib.TempDir(t)
	appExeName := "appExe"
	appPath := filepath.Join(appDir, appExeName)

	// EXECUTE: provide path to non-existent symlink
	actualErr := deleteExistingUnixShortcut(appPath)

	// CONFIRM: no error because symlink file does not exist
	if actualErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", actualErr)
	}

}

/**
 * Test deleteExistingUnixShortcut removes an existing symlink.
 *
 * @return On success, the symlink is removed; on failure, the test fails.
 */
func TestCreateMacShortcut_DeleteExistingUnixShortcut_Success(t *testing.T) {
	// VERIFY: validate results only on Mac & Linux
	if isMacOrLinux() {

		// Create path to fake application exe file
		appDir := slttestlib.TempDir(t)
		appExeName := "appExe"
		appPath := filepath.Join(appDir, appExeName)
		// create empty file represetning application exe
		writeFileAppeExeErr := os.WriteFile(appPath, []byte(""), 0775)
		// check for errors creating file
		if writeFileAppeExeErr != nil {
			t.Errorf("Failed to create test app exe file: %s", appPath)
		}

		//Create Symlink to fake app exe file
		symlinkDir := slttestlib.TempDir(t)
		symlinkAppPath := filepath.Join(symlinkDir, appExeName)
		createSymlinkErr := createUnixSymlinkTest(appPath, symlinkAppPath)
		assert.NoError(t, createSymlinkErr)
		if isMacOrLinux() && createSymlinkErr != nil {
			t.Errorf("Expected create symlink error to NOT be nil. Error: %v\n", createSymlinkErr)
		}

		// VERIFY: paths for symlink match
		actualPath, actualErr := os.Readlink(symlinkAppPath)
		if isMacOrLinux() && actualErr != nil {
			t.Errorf("Expected readlink error to be nil. Error: %v\n", actualErr)
		}
		if isMacOrLinux() && !strings.EqualFold(appPath, actualPath) {
			t.Errorf("Expected symlink dest paths to match.\nExpected: %v\nActual: %v\n", appPath, actualPath)
		}

		// EXECUTE: delete the symlink
		actualErr = deleteExistingUnixShortcut(symlinkAppPath)

		// CONFIRM: verify no error from method
		if actualErr != nil {
			t.Errorf("Expected error to be nil. Error: %v\n", actualErr)
		}

		//CONFIRM: verify symlink was deleted
		_, actualErr = os.Readlink(symlinkAppPath)
		if actualErr == nil {
			t.Errorf("Expected readlink error to be NOT nil. Error: %v\n", actualErr)
		}
		errorMsg := "no such file or directory"
		if !strings.Contains(actualErr.Error(), errorMsg) {
			t.Errorf("Expected error to contain '%s'.\nError: %v\n", errorMsg, actualErr)
		}
	}
}

/**
 * Test getUnixAppPath resolves a relative shortcut path from a package subdirectory.
 *
 * @return On success, the expected application path is returned; on failure, the test fails.
 */
func TestCreateMacShortcut_GetUnixAppPath_Success(t *testing.T) {

	// Create path to fake application
	appDir := slttestlib.TempDir(t)
	appExeName := "appExe"
	appPath := filepath.Join(appDir, appExeName)

	// Create path that points a sub-dir of appDir; sometimes
	// path provided does not point directly to application
	pkgPath := filepath.Join(appDir, "extraDir")

	// Create shortcut path which adjusts for different location
	shortcutPath := filepath.Join("..", appExeName)

	actualAppPath := getUnixAppPath(pkgPath, shortcutPath)

	if !strings.EqualFold(appPath, actualAppPath) {
		t.Errorf("Expected app paths to match.\nExpected: %v\nActual: %v\n", appPath, actualAppPath)
	}
}

/**
 * Test symlink creation reports an error when the target already exists.
 *
 * @return On success, an expected creation error is returned; on failure, the test fails.
 */
func TestCreateMacShortcut_CreateSymlink_Error(t *testing.T) {

	// PATH: create paths for symlink. since path for targetPath exists,
	// it should cause failure for symlink creation
	sourcePath := slttestlib.TempDir(t)
	targetPath := slttestlib.TempDir(t)

	// EXECUTE: execute method to test behavior
	err := createUnixSymlinkTest(sourcePath, targetPath)
	assert.Error(t, err)

	// VERIFY: validate results only on Mac & Linux
	if isMacOrLinux() {
		// CONFIRM: file exists error from method
		if err == nil {
			t.Errorf("Expected error to NOT be nil. Error: %v\n", err)
		}

		if !strings.Contains(strings.ToLower(err.Error()), "file exists") {
			t.Errorf("Expected error to contain 'file exists', but it did not.\nError: %v\n", err)
		}
	}
}

/**
 * Test symlink creation writes a symlink to the requested source.
 *
 * @return On success, the source path is readable through the symlink; on failure, the test fails.
 */
func TestCreateMacShortcut_CreateSymlink_Success(t *testing.T) {
	if isMacOrLinux() {
		// PATH: create paths for symlink
		sourcePath := slttestlib.TempDir(t)
		targetPath := filepath.Join(slttestlib.TempDir(t), "shortcut")

		// EXECUTE: execute method to test behavior
		err := createUnixSymlinkTest(sourcePath, targetPath)
		assert.NoError(t, err)

		// VERIFY: validate results only on Mac & Linux
		// CONFIRM: no errors from method
		if err != nil {
			t.Errorf("Expected error to NOT be nil. Error: %v\n", err)
		}

		// CONFIRM: paths for symlink match
		actualPath, actualErr := os.Readlink(targetPath)
		if actualErr != nil {
			t.Errorf("Expected readlink error to be nil. Error: %v\n", actualErr)
		}
		if !strings.EqualFold(sourcePath, actualPath) {
			t.Errorf("Expected symlink dest paths to match.\nExpected: %v\nActual: %v\n", sourcePath, actualPath)
		}
	}
}

/**
 * Test createMacShortcut handles an empty shortcut list with a nil package.
 *
 * @return On success, nil is returned; on failure, the test fails.
 */
func TestCreateMacShortcut_InvalidInput(t *testing.T) {
	assert.Equal(t, nil, createMacShortcut(nil, nil))
}

/**
 * Test grabTheIcon copies the declared application icon into a proxy bundle.
 *
 * @return On success, the icon name and copied icon file are verified; on failure, the test fails.
 */
func TestCreateMacShortcut_GrabTheIcon_Success(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Skipping test on non-Darwin platforms")
	}
	// SETUP: Get working directory and build path to test.app
	workDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	targetPath := filepath.Join(workDir, "../../slt_libs/mocks/data/test.app")

	// VERIFY: targetPath actually exists
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		t.Fatalf("test.app does not exist at: %s", targetPath)
	}

	// VERIFY: bundle contains Info.plist file
	infoPlistPath := filepath.Join(targetPath, "Contents", "Info.plist")
	if _, err := os.Stat(infoPlistPath); os.IsNotExist(err) {
		t.Fatalf("Info.plist file not found in test.app: %s", infoPlistPath)
	}

	// SETUP: Create temp directory for shortcutBundle
	shortcutBundle := filepath.Join(slttestlib.TempDir(t), "TestShortcut.app")
	defer os.RemoveAll(shortcutBundle)

	// EXECUTE: Call grabTheIcon
	iconName, err := grabTheIcon(targetPath, shortcutBundle, "")

	// VERIFY: No error occurred
	if err != nil {
		t.Errorf("Expected error to be nil. Error: %v", err)
	}

	// VERIFY: Icon name is returned correctly
	expectedIconName := "icon.icns"
	if iconName != expectedIconName {
		t.Errorf("Expected icon name to be %s, got %s", expectedIconName, iconName)
	}

	// VERIFY: Icon file was copied to shortcutBundle/Contents/Resources/
	shortcutIconPath := filepath.Join(shortcutBundle, "Contents", "Resources", expectedIconName)
	if _, err := os.Stat(shortcutIconPath); os.IsNotExist(err) {
		t.Errorf("Icon file was not copied to shortcut bundle: %s", shortcutIconPath)
	}
}

/**
 * Test grabTheIcon copies a configured icon when the target bundle declares
 * an empty CFBundleIconFile value.
 */
func TestCreateMacShortcut_GrabTheIcon_UsesConfiguredFallback(t *testing.T) {
	// SETUP: Create a target bundle with an explicitly empty icon declaration.
	targetPath := filepath.Join(t.TempDir(), "Target.app")
	targetInfoPlist := filepath.Join(targetPath, "Contents", "Info.plist")
	require.NoError(t, os.MkdirAll(filepath.Dir(targetInfoPlist), 0755))
	require.NoError(t, os.WriteFile(targetInfoPlist, []byte(`<?xml version="1.0"?>
<plist version="1.0"><dict>
<key>CFBundleIconFile</key><string></string>
</dict></plist>`), 0644))

	// SETUP: Create the icon path configured in the shortcut specification.
	fallbackIconPath := filepath.Join(t.TempDir(), "Resources", "Configured.icns")
	require.NoError(t, os.MkdirAll(filepath.Dir(fallbackIconPath), 0755))
	require.NoError(t, os.WriteFile(fallbackIconPath, []byte("configured icon"), 0644))
	shortcutBundle := filepath.Join(t.TempDir(), "Shortcut.app")

	// EXECUTE: Copy an icon using the configured fallback path.
	iconName, err := grabTheIcon(targetPath, shortcutBundle, fallbackIconPath)

	// CONFIRM: The configured icon is copied and returned for the proxy Info.plist.
	require.NoError(t, err)
	assert.Equal(t, "Configured.icns", iconName)
	copiedIconPath := filepath.Join(shortcutBundle, "Contents", "Resources", iconName)
	copiedIconData, err := os.ReadFile(copiedIconPath)
	require.NoError(t, err)
	assert.Equal(t, []byte("configured icon"), copiedIconData)
}

// ========== HELPER FUNCTIONS ==========

/*
Create symlink to application as shortcut
@param sourcePath real path to application
@param targetPath path to shortcut
@return on success, error is nil; on failure, error
indicates cause for failure.
*/
func createUnixSymlinkTest(sourcePath string, targetPath string) error {
	// create symlink and report any error
	if createSymlinkErr := os.Symlink(sourcePath, targetPath); createSymlinkErr != nil {
		return fmt.Errorf("failed to create symlink to %v at %v. Reason: %v", sourcePath, targetPath, createSymlinkErr)
	}

	return nil
}
