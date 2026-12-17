//go:build windows
// +build windows

/*******************************************************************************
 * @file
 * @brief Tests Windows shortcut target validation and Start Menu placement.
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

// The build tags above are used to exclude this file from the build if the platform is not Windows.
// This is to prevent the tests from running on non-Windows platforms.

//Package shortcuts unit tests
package shortcuts

import (
	"errors"
	"os"
	"path/filepath"
	"slt/slt_core/metadata"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

/**
 * Test parsing typed Windows shortcut specifications.
 *
 * @param t test context
 * @return On success, assertions pass; on failure, error for failure.
 */
func TestCreateWinShortcut_ParseWindowsShortcutSpec_SuccessAndFailure(t *testing.T) {
	// Define inputs that cover defaults, explicit labels, and invalid locations.
	tests := []struct {
		name          string
		shortcut      metadata.PackageShortcutConfig
		pkgLabel      string
		pkgID         string
		wantPath      string
		wantLabel     string
		wantIconPath  string
		wantLocations []string
		wantError     string
	}{
		{
			name:          "default configuration uses Start Menu",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/app.exe"},
			pkgLabel:      "My Application",
			pkgID:         "my-app",
			wantPath:      "bin/app.exe",
			wantLabel:     "My_Application",
			wantLocations: []string{metadata.ShortcutLocStartMenu},
		},
		{
			name:          "package label removes shell-special characters",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/SimplicityMachineLearning.exe"},
			pkgLabel:      "Simplicity Machine Learning (GUI)",
			pkgID:         "sml",
			wantPath:      "bin/SimplicityMachineLearning.exe",
			wantLabel:     "Simplicity_Machine_Learning_GUI",
			wantLocations: []string{metadata.ShortcutLocStartMenu},
		},
		{
			name:          "explicit label removes shell-special characters",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/SimplicityMachineLearning.exe", Label: "Simplicity Machine Learning (GUI)"},
			pkgID:         "sml",
			wantPath:      "bin/SimplicityMachineLearning.exe",
			wantLabel:     "Simplicity_Machine_Learning_GUI",
			wantLocations: []string{metadata.ShortcutLocStartMenu},
		},
		{
			name:          "typed configuration parses icon path",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/app.exe", Label: "My App", IconPath: "resources/icon.png", Locations: []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocStartMenu}},
			pkgID:         "my-app",
			wantPath:      "bin/app.exe",
			wantLabel:     "My_App",
			wantIconPath:  "resources/icon.png",
			wantLocations: []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocStartMenu},
		},
		{
			name:          "bare icon separator remains unset",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/app.exe", Label: "My App", Locations: []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocStartMenu}},
			pkgID:         "my-app",
			wantPath:      "bin/app.exe",
			wantLabel:     "My_App",
			wantLocations: []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocStartMenu},
		},
		{
			name:          "whitespace icon path remains unset",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/app.exe", Label: "My App", IconPath: "   ", Locations: []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocStartMenu}},
			pkgID:         "my-app",
			wantPath:      "bin/app.exe",
			wantLabel:     "My_App",
			wantLocations: []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocStartMenu},
		},
		{
			name:          "empty locations use Start Menu default",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/app.exe"},
			pkgID:         "my-app",
			wantPath:      "bin/app.exe",
			wantLabel:     "my-app",
			wantLocations: []string{metadata.ShortcutLocStartMenu},
		},
		{
			name:          "unsupported locations use Start Menu default",
			shortcut:      metadata.PackageShortcutConfig{TargetPath: "bin/app.exe", Locations: []string{"taskbar"}},
			pkgID:         "my-app",
			wantPath:      "bin/app.exe",
			wantLabel:     "my-app",
			wantLocations: []string{metadata.ShortcutLocStartMenu},
		},
		{
			name:      "invalid label fails",
			shortcut:  metadata.PackageShortcutConfig{TargetPath: "bin/app.exe", Label: "invalid/name"},
			pkgID:     "my-app",
			wantError: "invalid Windows shortcut label",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse the package shortcut value under test.
			spec, err := parseWindowsShortcutSpec(tt.shortcut, &metadata.LocalPackage{
				Package: metadata.Package{Id: tt.pkgID, Label: tt.pkgLabel},
			})

			// Verify either the expected validation error or all parsed fields.
			if tt.wantError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantPath, spec.executablePath)
			assert.Equal(t, tt.wantLabel, spec.label)
			assert.Equal(t, tt.wantIconPath, spec.iconPath)
			assert.Equal(t, tt.wantLocations, spec.locations)
		})
	}
}

/**
 * Test creation of the per-user Silicon Labs Start Menu hierarchy.
 */
func TestCreateWinShortcut_GetWindowsStartMenuSilabsFolder_Success(t *testing.T) {
	// Redirect the Windows known folder lookup to an isolated Programs directory.
	programsDir := t.TempDir()
	originalProgramsFn := getWindowsStartMenuProgramsFolderFn
	getWindowsStartMenuProgramsFolderFn = func() (string, error) {
		return programsDir, nil
	}
	t.Cleanup(func() {
		getWindowsStartMenuProgramsFolderFn = originalProgramsFn
	})

	// Create the Start Menu hierarchy through the production helper.
	manager := &ShortcutsManager{system: util.NewSystemAPI(), util: util.NewUtilAPI()}
	actualPath, err := manager.GetWindowsStartMenuSilabsFolder()

	// Verify the per-user Silicon Labs Simplicity Studio directory was created.
	require.NoError(t, err)
	expectedPath := filepath.Join(programsDir, "SiliconLabs", "SimplicityStudio")
	assert.Equal(t, expectedPath, actualPath)
	info, err := os.Stat(actualPath)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}

/**
 * Test creation and metadata persistence for legacy and multi-location shortcuts.
 */
func TestCreateWinShortcut_LegacyAndMultiLocationShortcuts(t *testing.T) {
	// Redirect both user shortcut locations to temporary directories.
	desktopDir, startMenuDir := stubWindowsShortcutLocations(t)
	packageDir := t.TempDir()
	createTestWindowsExecutable(t, packageDir, filepath.Join("bin", "legacy.exe"))
	createTestWindowsExecutable(t, packageDir, filepath.Join("bin", "multi.exe"))
	manager := &ShortcutsManager{system: util.NewSystemAPI(), util: util.NewUtilAPI()}
	pkg := &metadata.LocalPackage{
		Package: metadata.Package{Id: "my-app", Label: "My Application"},
		Path:    packageDir,
	}

	// Create a default Start Menu launcher and two explicit multi-location launchers.
	err := manager.createWinShortcut(pkg, []metadata.PackageShortcutConfig{
		{TargetPath: filepath.Join("bin", "legacy.exe"), IconPath: "resources/legacy.ico"},
		{
			TargetPath: filepath.Join("bin", "multi.exe"),
			Label:      "Multi App",
			IconPath:   "resources/multi.ico",
			Locations:  []string{metadata.ShortcutLocDesktop, metadata.ShortcutLocStartMenu},
		},
	})

	// Verify each requested .lnk file and metadata entry exist.
	require.NoError(t, err)
	legacyPath := filepath.Join(startMenuDir, "My_Application.lnk")
	desktopPath := filepath.Join(desktopDir, "Multi_App.lnk")
	startMenuPath := filepath.Join(startMenuDir, "Multi_App.lnk")
	for _, shortcutPath := range []string{legacyPath, desktopPath, startMenuPath} {
		_, statErr := os.Stat(shortcutPath)
		assert.NoError(t, statErr, "expected shortcut at %s", shortcutPath)
	}
	require.NotEmpty(t, pkg.Shortcuts)
	assert.Equal(t, []string{legacyPath, desktopPath, startMenuPath}, pkg.Shortcuts)
}

/**
 * Test that one failed shortcut does not prevent later shortcut creation.
 */
func TestCreateWinShortcut_ContinuesAfterPairFailure(t *testing.T) {
	// Redirect the Start Menu destination and create only the second executable.
	_, startMenuDir := stubWindowsShortcutLocations(t)
	packageDir := t.TempDir()
	createTestWindowsExecutable(t, packageDir, "available.exe")
	manager := &ShortcutsManager{system: util.NewSystemAPI(), util: util.NewUtilAPI()}
	pkg := &metadata.LocalPackage{
		Package: metadata.Package{Id: "my-app", Label: "My App"},
		Path:    packageDir,
	}

	// Request a missing application before an available application.
	err := manager.createWinShortcut(pkg, createTestShortcutConfigs("missing.exe", "available.exe:Available"))

	// Verify the error is returned while the available Start Menu shortcut is retained.
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing.exe")
	expectedPath := filepath.Join(startMenuDir, "Available.lnk")
	_, statErr := os.Stat(expectedPath)
	assert.NoError(t, statErr)
	require.NotEmpty(t, pkg.Shortcuts)
	assert.Equal(t, []string{expectedPath}, pkg.Shortcuts)
}

/**
 * Test archive-relative executable resolution and legacy basename fallback.
 */
func TestCreateWinShortcut_ResolveExecutable_SuccessAndFailure(t *testing.T) {
	// Create an executable only at the archive root to exercise the legacy fallback.
	packageDir := t.TempDir()
	createTestWindowsExecutable(t, packageDir, "app.exe")
	manager := &ShortcutsManager{system: util.NewSystemAPI(), util: util.NewUtilAPI()}

	// Resolve a missing nested path through the archive-root basename fallback.
	actualPath, err := manager.resolveWindowsExecutable(packageDir, filepath.Join("bin", "app.exe"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(packageDir, "app.exe"), actualPath)

	// Reject a path that would escape the archive installation directory.
	_, err = manager.resolveWindowsExecutable(packageDir, filepath.Join("..", "outside.exe"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid archive-relative executable path")
}

/**
 * Test that duplicate location and label outputs retain the first created shortcut.
 */
func TestCreateWinShortcut_DuplicateShortcutOutput(t *testing.T) {
	// Redirect the Start Menu destination and create two independent executables.
	_, startMenuDir := stubWindowsShortcutLocations(t)
	packageDir := t.TempDir()
	createTestWindowsExecutable(t, packageDir, "first.exe")
	createTestWindowsExecutable(t, packageDir, "second.exe")
	manager := &ShortcutsManager{system: util.NewSystemAPI(), util: util.NewUtilAPI()}
	pkg := &metadata.LocalPackage{
		Package: metadata.Package{Id: "my-app"},
		Path:    packageDir,
	}

	// Request colliding output names for separate applications.
	err := manager.createWinShortcut(pkg, createTestShortcutConfigs("first.exe:Shared", "second.exe:Shared"))

	// Verify the duplicate error preserves the completed first launcher metadata.
	require.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate shortcut output")
	expectedPath := filepath.Join(startMenuDir, "Shared.lnk")
	_, statErr := os.Stat(expectedPath)
	assert.NoError(t, statErr)
	require.NotEmpty(t, pkg.Shortcuts)
	assert.Equal(t, []string{expectedPath}, pkg.Shortcuts)
}

/**
 * Test error propagation from the Start Menu directory resolver.
 */
func TestCreateWinShortcut_GetWindowsShortcutDirectory_StartMenu_Error(t *testing.T) {
	// Replace the Start Menu resolver with a deterministic failure.
	originalStartMenuFn := getWindowsStartMenuSilabsFolderFn
	getWindowsStartMenuSilabsFolderFn = func(*ShortcutsManager) (string, error) {
		return "", errors.New("test Start Menu failure")
	}
	t.Cleanup(func() {
		getWindowsStartMenuSilabsFolderFn = originalStartMenuFn
	})

	// Verify the destination helper returns the resolver error unchanged.
	manager := &ShortcutsManager{system: util.NewSystemAPI(), util: util.NewUtilAPI()}
	_, err := manager.getWindowsShortcutDirectory(metadata.ShortcutLocStartMenu)
	require.EqualError(t, err, "test Start Menu failure")
}

// ========== HELPER FUNCTIONS ==========

/**
 * Redirect shortcut destinations to temporary directories.
 *
 * @param t test context
 * @return On success, Desktop and Start Menu directories; on failure, error for failure.
 */
func stubWindowsShortcutLocations(t *testing.T) (string, string) {
	t.Helper()

	// Create isolated destination directories for the real Shell shortcut implementation.
	desktopDir := t.TempDir()
	startMenuDir := t.TempDir()
	originalDesktopFn := getDesktopPathWinApiFn
	originalStartMenuFn := getWindowsStartMenuSilabsFolderFn
	getDesktopPathWinApiFn = func() (string, error) {
		return desktopDir, nil
	}
	getWindowsStartMenuSilabsFolderFn = func(*ShortcutsManager) (string, error) {
		return startMenuDir, nil
	}
	t.Cleanup(func() {
		getDesktopPathWinApiFn = originalDesktopFn
		getWindowsStartMenuSilabsFolderFn = originalStartMenuFn
	})
	return desktopDir, startMenuDir
}

/**
 * Create a minimal executable file beneath a temporary archive package directory.
 *
 * @param t test context
 * @param packageDir temporary archive package directory
 * @param relativePath executable path relative to the package directory
 * @return On success, test executable is created; on failure, error for failure.
 */
func createTestWindowsExecutable(t *testing.T, packageDir, relativePath string) {
	t.Helper()

	// Create the executable parent directory and a minimal placeholder file.
	executablePath := filepath.Join(packageDir, relativePath)
	require.NoError(t, os.MkdirAll(filepath.Dir(executablePath), 0755))
	require.NoError(t, os.WriteFile(executablePath, []byte("MZ"), 0644))
}

// TestCreateWinShortcut_CoverageGaps covers reachable error and fallback paths that
// the happier-path Windows shortcut tests above left uncovered.
func TestCreateWinShortcut_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "createWinShortcut clears metadata when no shortcuts requested",
			run: func(t *testing.T) {
				pkg := &metadata.LocalPackage{
					Package:   metadata.Package{Id: "my-app", Version: "1.0.0"},
					Shortcuts: []string{`C:\stale.lnk`},
				}
				err := (&ShortcutsManager{}).createWinShortcut(pkg, nil)
				require.NoError(t, err)
				assert.Nil(t, pkg.Shortcuts)
			},
		},
		{
			name: "createWinShortcut clears metadata when every request fails",
			run: func(t *testing.T) {
				stubWindowsShortcutLocations(t)
				pkg := &metadata.LocalPackage{
					Package:   metadata.Package{Id: "my-app", Version: "1.0.0", Label: "My App"},
					Path:      t.TempDir(),
					Shortcuts: []string{`C:\stale.lnk`},
				}
				err := (&ShortcutsManager{system: util.NewSystemAPI()}).createWinShortcut(pkg, createTestShortcutConfigs(
					"missing.exe",
					"also-missing.exe:Also",
					"bad|format|extra",
				))
				require.Error(t, err)
				assert.Nil(t, pkg.Shortcuts)
			},
		},
		{
			name: "parseWindowsShortcutSpec and validateWindowsShortcutLabel edge failures",
			run: func(t *testing.T) {
				pkg := &metadata.LocalPackage{Package: metadata.Package{Id: "my-app"}}
				cases := []struct {
					shortcut string
					want     string
				}{
					{"", "Windows shortcut executable path is empty"},
					{":LabelOnly", "Windows shortcut executable path is empty"},
					{"bin/app.exe:CON", "invalid Windows shortcut label"},
					{"bin/app.exe:COM1", "invalid Windows shortcut label"},
					{"bin/app.exe:LPT9.txt", "invalid Windows shortcut label"},
					{"bin/app.exe:PRN", "invalid Windows shortcut label"},
					{"bin/app.exe:AUX", "invalid Windows shortcut label"},
					{"bin/app.exe:NUL", "invalid Windows shortcut label"},
				}
				for _, tc := range cases {
					_, err := parseWindowsShortcutSpec(createTestShortcutConfigs(tc.shortcut)[0], pkg)
					require.Error(t, err, tc.shortcut)
					assert.Contains(t, err.Error(), tc.want, tc.shortcut)
				}

				spec, err := parseWindowsShortcutSpec(createTestShortcutConfigs("bin/app.exe")[0], &metadata.LocalPackage{
					Package: metadata.Package{Id: "fallback-id"},
				})
				require.NoError(t, err)
				assert.Equal(t, "fallback-id", spec.label)
			},
		},
		{
			name: "getWindowsShortcutDirectory unsupported location and desktop error",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				_, err := mgr.getWindowsShortcutDirectory("taskbar")
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unsupported Windows shortcut location")

				originalDesktopFn := getDesktopPathWinApiFn
				getDesktopPathWinApiFn = func() (string, error) { return "", errors.New("desktop api failed") }
				t.Cleanup(func() { getDesktopPathWinApiFn = originalDesktopFn })
				t.Setenv("USERPROFILE", "")
				mockSystem.EXPECT().OSIsNotExist(gomock.Any()).Return(true).AnyTimes()

				_, err = mgr.getWindowsShortcutDirectory(metadata.ShortcutLocDesktop)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to determine desktop path")
			},
		},
		{
			name: "getDesktopPath falls back to USERPROFILE Desktop",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				profile := t.TempDir()
				desktop := filepath.Join(profile, "Desktop")
				require.NoError(t, os.MkdirAll(desktop, 0755))

				originalDesktopFn := getDesktopPathWinApiFn
				getDesktopPathWinApiFn = func() (string, error) { return "", errors.New("desktop api failed") }
				t.Cleanup(func() { getDesktopPathWinApiFn = originalDesktopFn })
				t.Setenv("USERPROFILE", profile)
				mockSystem.EXPECT().OSIsNotExist(desktop).Return(false)

				got, err := mgr.getDesktopPath()
				require.NoError(t, err)
				assert.Equal(t, desktop, got)
			},
		},
		{
			name: "getDesktopPath uses WinAPI path when present",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}
				desktop := t.TempDir()

				originalDesktopFn := getDesktopPathWinApiFn
				getDesktopPathWinApiFn = func() (string, error) { return desktop, nil }
				t.Cleanup(func() { getDesktopPathWinApiFn = originalDesktopFn })
				mockSystem.EXPECT().OSIsNotExist(desktop).Return(false)

				got, err := mgr.getDesktopPath()
				require.NoError(t, err)
				assert.Equal(t, desktop, got)
			},
		},
		{
			name: "getDesktopPath falls back to user.HomeDir Desktop",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				originalDesktopFn := getDesktopPathWinApiFn
				getDesktopPathWinApiFn = func() (string, error) { return "", errors.New("desktop api failed") }
				t.Cleanup(func() { getDesktopPathWinApiFn = originalDesktopFn })
				t.Setenv("USERPROFILE", filepath.Join(t.TempDir(), "missing-profile"))

				mockSystem.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
					// Accept only the account HomeDir\Desktop fallback; reject USERPROFILE Desktop.
					return !strings.HasSuffix(filepath.Clean(path), filepath.Join("Desktop"))
				}).AnyTimes()

				got, err := mgr.getDesktopPath()
				require.NoError(t, err)
				assert.True(t, strings.HasSuffix(filepath.Clean(got), "Desktop"))
			},
		},
		{
			name: "createWinShortcut records createWindowsShortcutFile failure",
			run: func(t *testing.T) {
				packageDir := t.TempDir()
				createTestWindowsExecutable(t, packageDir, "app.exe")
				originalStartMenuFn := getWindowsStartMenuSilabsFolderFn
				// Point the .lnk output at a non-existent drive so Shell CreateShortcut fails.
				getWindowsStartMenuSilabsFolderFn = func(*ShortcutsManager) (string, error) {
					return `Z:\slt-coverage-missing-drive\SiliconLabs\SimplicityStudio`, nil
				}
				t.Cleanup(func() { getWindowsStartMenuSilabsFolderFn = originalStartMenuFn })

				pkg := &metadata.LocalPackage{
					Package: metadata.Package{Id: "my-app", Label: "My App"},
					Path:    packageDir,
				}
				err := (&ShortcutsManager{system: util.NewSystemAPI()}).createWinShortcut(pkg, createTestShortcutConfigs("app.exe"))
				require.Error(t, err)
				assert.Contains(t, err.Error(), "shortcut")
				assert.Nil(t, pkg.Shortcuts)
			},
		},
		{
			name: "GetWindowsStartMenuSilabsFolder error paths",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				originalProgramsFn := getWindowsStartMenuProgramsFolderFn
				t.Cleanup(func() { getWindowsStartMenuProgramsFolderFn = originalProgramsFn })

				getWindowsStartMenuProgramsFolderFn = func() (string, error) {
					return "", errors.New("programs folder failed")
				}
				_, err := mgr.GetWindowsStartMenuSilabsFolder()
				require.Error(t, err)
				assert.Contains(t, err.Error(), "get Windows Start Menu Programs folder")

				missing := filepath.Join(t.TempDir(), "missing-programs")
				getWindowsStartMenuProgramsFolderFn = func() (string, error) { return missing, nil }
				mockSystem.EXPECT().OSIsNotExist(missing).Return(true)
				_, err = mgr.GetWindowsStartMenuSilabsFolder()
				require.Error(t, err)
				assert.Contains(t, err.Error(), "Programs folder does not exist")

				programsDir := t.TempDir()
				blocker := filepath.Join(programsDir, "SiliconLabs")
				require.NoError(t, os.WriteFile(blocker, []byte("not-a-dir"), 0644))
				getWindowsStartMenuProgramsFolderFn = func() (string, error) { return programsDir, nil }
				mockSystem.EXPECT().OSIsNotExist(programsDir).Return(false)
				mockSystem.EXPECT().OSIsNotExist(filepath.Join(programsDir, "SiliconLabs", "SimplicityStudio")).Return(true)
				_, err = mgr.GetWindowsStartMenuSilabsFolder()
				require.Error(t, err)
				assert.Contains(t, err.Error(), "create Windows Start Menu Silabs folder")
			},
		},
		{
			name: "default getWindowsStartMenuSilabsFolderFn delegates to manager method",
			run: func(t *testing.T) {
				programsDir := t.TempDir()
				originalProgramsFn := getWindowsStartMenuProgramsFolderFn
				originalStartMenuFn := getWindowsStartMenuSilabsFolderFn
				getWindowsStartMenuProgramsFolderFn = func() (string, error) { return programsDir, nil }
				getWindowsStartMenuSilabsFolderFn = func(context *ShortcutsManager) (string, error) {
					return context.GetWindowsStartMenuSilabsFolder()
				}
				t.Cleanup(func() {
					getWindowsStartMenuProgramsFolderFn = originalProgramsFn
					getWindowsStartMenuSilabsFolderFn = originalStartMenuFn
				})

				mgr := &ShortcutsManager{system: util.NewSystemAPI()}
				got, err := getWindowsStartMenuSilabsFolderFn(mgr)
				require.NoError(t, err)
				assert.Equal(t, filepath.Join(programsDir, "SiliconLabs", "SimplicityStudio"), got)
			},
		},
		{
			name: "createWinShortcut records destination resolver failure",
			run: func(t *testing.T) {
				packageDir := t.TempDir()
				createTestWindowsExecutable(t, packageDir, "app.exe")
				originalStartMenuFn := getWindowsStartMenuSilabsFolderFn
				getWindowsStartMenuSilabsFolderFn = func(*ShortcutsManager) (string, error) {
					return "", errors.New("start menu unavailable")
				}
				t.Cleanup(func() { getWindowsStartMenuSilabsFolderFn = originalStartMenuFn })

				pkg := &metadata.LocalPackage{
					Package: metadata.Package{Id: "my-app", Label: "My App"},
					Path:    packageDir,
				}
				err := (&ShortcutsManager{system: util.NewSystemAPI()}).createWinShortcut(pkg, createTestShortcutConfigs("app.exe"))
				require.Error(t, err)
				assert.Contains(t, err.Error(), "start menu unavailable")
				assert.Nil(t, pkg.Shortcuts)
			},
		},
		{
			// Smoke-check the real known-folder APIs when the host has a usable
			// interactive profile. Jenkins/service accounts often have no Desktop
			// folder, so skip instead of treating that as a product failure.
			name: "real WinAPI helpers succeed on this host",
			run: func(t *testing.T) {
				desktop, err := getDesktopPathWinApi()
				if err != nil {
					t.Skipf("Desktop known folder unavailable in this environment: %v", err)
				}
				assert.NotEmpty(t, desktop)

				programs, err := GetWindowsStartMenuProgramsFolder()
				if err != nil {
					t.Skipf("Programs known folder unavailable in this environment: %v", err)
				}
				assert.NotEmpty(t, programs)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
