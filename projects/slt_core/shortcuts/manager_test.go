/*******************************************************************************
 * @file
 * @brief Tests discovery and reconciliation of shortcuts declared by installed packages.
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

//Package shortcuts unit tests
package shortcuts

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slt/slt_core/metadata"
	mockUtil "slt/slt_libs/mocks/util"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

/**
 * createTestShortcutConfigs converts simplified test literals to typed shortcut configurations.
 *
 * @param values target-path and optional-label specifications used by test fixtures
 * @return typed shortcut configurations carrying the equivalent values.
 */
func createTestShortcutConfigs(values ...string) []metadata.PackageShortcutConfig {
	result := make([]metadata.PackageShortcutConfig, 0, len(values))
	for _, value := range values {
		// Split the optional shortcut label from the target path.
		targetPath, label, _ := strings.Cut(value, ":")
		result = append(result, metadata.PackageShortcutConfig{
			TargetPath: strings.TrimSpace(targetPath),
			Label:      strings.TrimSpace(label),
		})
	}
	return result
}

/**
 * TestManager_GetPackageShortcuts_JSONSources verifies manifest config precedence,
 * config-only packages, grouped-label derivation, and legacy tag compatibility.
 */
func TestManager_GetPackageShortcuts_JSONSources(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		os   string
		want []metadata.PackageShortcutConfig
	}{
		{
			name: "v6-base config takes precedence over tags",
			raw:  `{"id":"v6-base","installerType":"archive","label":"Simplicity Studio","version":"6.2.4-324","packageType":"tools","subPackage":true,"tags":["shortcut:darwin=SimplicityStudio-6.app:SimplicityStudio-6.app","shortcut:linux=SimplicityStudio-6/studio-wayland.sh:SimplicityStudio-6","shortcut:windows=SimplicityStudio-6/studio.exe"],"shortcutConfigs":{"configs":[{"os":"darwin","targetPath":"SimplicityStudio-6.app","locations":["userAppDir"],"iconPath":"SimplicityStudio-6.app/Contents/Resources/icon.icns"},{"os":"linux","targetPath":"SimplicityStudio-6/studio-wayland.sh","locations":["userLocalAppDir"],"iconPath":"SimplicityStudio-6/icon.xpm"},{"os":"windows","targetPath":"SimplicityStudio-6/studio.exe","locations":["startMenu","desktop"]}]}}`,
			os:   "windows",
			want: []metadata.PackageShortcutConfig{{OS: "windows", TargetPath: "SimplicityStudio-6/studio.exe", Locations: []string{metadata.ShortcutLocStartMenu, metadata.ShortcutLocDesktop}}},
		},
		{
			name: "aox viewer config only",
			raw:  `{"id":"aox_viewer","installerType":"archive","label":"AoA Viewer","version":"0.9.0","packageType":"tools","shortcutConfigs":{"configs":[{"os":"darwin","targetPath":"AoA-Viewer.app","locations":["userAppDir"],"iconPath":"icon.png"},{"os":"linux","targetPath":"AoA-Viewer","locations":["userLocalAppVirtualDir"],"iconPath":"icon.png"},{"os":"windows","targetPath":"AoA-Viewer.exe","locations":["startMenu"],"iconPath":"icon.png"}]}}`,
			os:   "linux",
			want: []metadata.PackageShortcutConfig{{OS: "linux", TargetPath: "AoA-Viewer", Locations: []string{metadata.ShortcutLocUserLocalAppVirtualFolder}, IconPath: "icon.png"}},
		},
		{
			name: "commander returns multiple windows entries",
			raw:  `{"id":"commander","installerType":"archive","label":"Simplicity Commander","version":"1.25.0","packageType":"apack","shortcutConfigs":{"configs":[{"os":"darwin","targetPath":"commander.app","locations":["userAppDir"],"iconPath":"Resources/Commander.icns"},{"os":"darwin","targetPath":"multicommander.app","locations":["userAppDir"],"iconPath":"Resources/Multicommander.icns"},{"os":"darwin","targetPath":"silink.app","locations":["userAppDir"],"iconPath":"Resources/silink.icns"},{"os":"linux","targetPath":"commander","locations":["userLocalAppVirtualDir"],"iconPath":"icons/commander256.png"},{"os":"linux","targetPath":"multicommander","locations":["userLocalAppVirtualDir"],"iconPath":"icons/multicommander256.png"},{"os":"linux","targetPath":"silink","locations":["userLocalAppVirtualDir"],"iconPath":"icons/slink256.png"},{"os":"windows","targetPath":"commander.exe","locations":["startMenu"]},{"os":"windows","targetPath":"multicommander.exe","locations":["startMenu"]},{"os":"windows","targetPath":"silink.exe","locations":["startMenu"]}]}}`,
			os:   "windows",
			want: []metadata.PackageShortcutConfig{{OS: "windows", TargetPath: "commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}}, {OS: "windows", TargetPath: "multicommander.exe", Label: "Multicommander", Locations: []string{metadata.ShortcutLocStartMenu}}, {OS: "windows", TargetPath: "silink.exe", Label: "Silink", Locations: []string{metadata.ShortcutLocStartMenu}}},
		},
		{
			name: "legacy v6 base tags only",
			raw:  `{"id":"v6-base","installerType":"archive","label":"Simplicity Studio","version":"6.2.1-289","packageType":"tools","tags":["shortcut:windows=SimplicityStudio-6/studio.exe","shortcut:darwin=SimplicityStudio-6.app:SimplicityStudio-6.2.1-289.app","shortcut:linux=SimplicityStudio-6/studio-wayland.sh:SimplicityStudio-6.2.1-289"],"subPackage":true}`,
			os:   "darwin",
			want: []metadata.PackageShortcutConfig{{OS: "darwin", TargetPath: "SimplicityStudio-6.app", Label: "SimplicityStudio-6.2.1-289.app"}},
		},
		{
			name: "present config suppresses tag fallback for unmatched os",
			raw:  `{"id":"config-only","installerType":"archive","tags":["shortcut:windows=legacy.exe"],"shortcutConfigs":{"configs":[{"os":"linux","targetPath":"configured"}]}}`,
			os:   "windows",
			want: []metadata.PackageShortcutConfig{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Decode the supplied manifest JSON into the local package shape used by shortcuts.
			var pkg metadata.LocalPackage
			require.NoError(t, json.Unmarshal([]byte(tt.raw), &pkg))

			// Query the requested OS and verify its typed shortcut entries.
			got := (&ShortcutsManager{}).GetPackageShortcuts(&pkg, "shortcut:"+tt.os)
			assert.Equal(t, tt.want, got)
			if pkg.Id == "commander" {
				// Confirm every supported OS retains all three Commander shortcut entries.
				for _, osName := range []string{"darwin", "linux", "windows"} {
					assert.Len(t, (&ShortcutsManager{}).GetPackageShortcuts(&pkg, "shortcut:"+osName), 3)
				}
			}
			if pkg.Id == "aox_viewer" {
				// Confirm config-only metadata supplies one shortcut entry for every OS.
				for _, osName := range []string{"darwin", "linux", "windows"} {
					assert.Len(t, (&ShortcutsManager{}).GetPackageShortcuts(&pkg, "shortcut:"+osName), 1)
				}
			}
			if pkg.Id == "v6-base" && pkg.Version == "6.2.4-324" {
				// Confirm config entries win over every legacy tag, including their labels.
				for _, osName := range []string{"darwin", "linux", "windows"} {
					configs := (&ShortcutsManager{}).GetPackageShortcuts(&pkg, "shortcut:"+osName)
					require.Len(t, configs, 1)
					assert.Empty(t, configs[0].Label)
				}
			}
			if pkg.Id == "v6-base" && pkg.Version == "6.2.1-289" {
				// Confirm every legacy OS tag is converted to a typed configuration.
				expectedLabels := map[string]string{
					"windows": "",
					"darwin":  "SimplicityStudio-6.2.1-289.app",
					"linux":   "SimplicityStudio-6.2.1-289",
				}
				for osName, label := range expectedLabels {
					configs := (&ShortcutsManager{}).GetPackageShortcuts(&pkg, "shortcut:"+osName)
					require.Len(t, configs, 1)
					assert.Equal(t, label, configs[0].Label)
				}
			}
		})
	}
}

/**
 * TestManager_GetPackageShortcuts_DerivesGroupedLabels verifies target-based
 * label derivation applies to each unlabeled configuration in multi-shortcut
 * results and reserves explicit labels while disambiguating generated labels.
 */
func TestManager_GetPackageShortcuts_DerivesGroupedLabels(t *testing.T) {
	tests := []struct {
		name    string
		configs []metadata.PackageShortcutConfig
		want    []metadata.PackageShortcutConfig
	}{
		{
			name: "derive labels for matching executable shortcuts",
			configs: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "commander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "MultiCommander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
			want: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "MultiCommander.exe", Label: "MultiCommander", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
		},
		{
			name: "derive unlabeled peer while preserving configured label",
			configs: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "bin/MultiCommander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
			want: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "bin/MultiCommander.exe", Label: "MultiCommander", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
		},
		{
			name: "derive labels without shared location",
			configs: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "bin/MultiCommander.exe", Locations: []string{metadata.ShortcutLocDesktop}},
			},
			want: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "bin/MultiCommander.exe", Label: "MultiCommander", Locations: []string{metadata.ShortcutLocDesktop}},
			},
		},
		{
			name: "derive labels from different target directories",
			configs: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "tools/MultiCommander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
			want: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "tools/MultiCommander.exe", Label: "MultiCommander", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
		},
		{
			name: "disambiguate duplicate application file names",
			configs: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "bin/Commander.exe", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
			want: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "bin/Commander.exe", Label: "Commander_2", Locations: []string{metadata.ShortcutLocStartMenu}},
			},
		},
		{
			name: "reserve explicit labels while disambiguating generated labels",
			configs: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "tools/commander.exe", Locations: []string{metadata.ShortcutLocDesktop}},
				{OS: "windows", TargetPath: "tools/Commander.exe", Locations: []string{metadata.ShortcutLocDesktop}},
			},
			want: []metadata.PackageShortcutConfig{
				{OS: "windows", TargetPath: "bin/commander.exe", Label: "Commander", Locations: []string{metadata.ShortcutLocStartMenu}},
				{OS: "windows", TargetPath: "tools/commander.exe", Label: "Commander_2", Locations: []string{metadata.ShortcutLocDesktop}},
				{OS: "windows", TargetPath: "tools/Commander.exe", Label: "Commander_3", Locations: []string{metadata.ShortcutLocDesktop}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create an archive package with only the manifest configurations under test.
			pkg := &metadata.LocalPackage{Package: metadata.Package{
				InstallerType:   metadata.ArchiveEngine,
				ShortcutConfigs: &metadata.PackageShortcutConfigs{Configs: tt.configs},
			}}

			// Request the Windows shortcut configurations and compare all preserved fields.
			got := (&ShortcutsManager{}).GetPackageShortcuts(pkg, "shortcut:windows")
			assert.Equal(t, tt.want, got)
		})
	}
}

/**
 * TestManager_ParseLegacyShortcutTag verifies the target-and-optional-label legacy schema.
 */
func TestManager_ParseLegacyShortcutTag(t *testing.T) {
	tests := []struct {
		name string
		tag  string
		want metadata.PackageShortcutConfig
		ok   bool
	}{
		{
			name: "target only",
			tag:  "shortcut:windows=SimplicityStudio-6/studio.exe",
			want: metadata.PackageShortcutConfig{OS: "windows", TargetPath: "SimplicityStudio-6/studio.exe"},
			ok:   true,
		},
		{
			name: "target and label",
			tag:  "shortcut:darwin=SimplicityStudio-6.app:SimplicityStudio-6.4.0-2364.app",
			want: metadata.PackageShortcutConfig{OS: "darwin", TargetPath: "SimplicityStudio-6.app", Label: "SimplicityStudio-6.4.0-2364.app"},
			ok:   true,
		},
		{
			name: "missing target",
			tag:  "shortcut:linux=:Studio",
			ok:   false,
		},
		{
			name: "retired icon and location fields",
			tag:  "shortcut:linux=studio;icon.png|userLocalAppDir",
			ok:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse the legacy tag using the OS prefix encoded by its key.
			osName, _, _ := strings.Cut(strings.TrimPrefix(tt.tag, "shortcut:"), "=")
			got, ok := parseLegacyShortcutTag(tt.tag, "shortcut:"+osName)

			// Confirm valid tags produce only target and optional label metadata.
			assert.Equal(t, tt.ok, ok)
			if ok {
				assert.Equal(t, tt.want, got)
				assert.Empty(t, got.Locations)
				assert.Empty(t, got.IconPath)
			}
		})
	}
}

// Created by GitHub Copilot
// TestUpdateInstalledShortcuts tests the UpdateInstalledShortcuts function
func TestManager_UpdateInstalledShortcuts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	testMgr := &ShortcutsManager{
		system: mockSystem,
	}

	tests := []struct {
		name          string
		installedPkgs []metadata.LocalPackage
		localPkgs     []metadata.LocalPackage
		skipCI        bool
		realShortcuts bool
		expectError   bool
		setupMocks    func(appDir string)
		description   string
	}{
		{
			name: "skip shortcut creation in CI environment",
			installedPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Tags:          []string{getShortcutTag("test-app")},
					},
					Path: "/test/path",
				},
			},
			localPkgs:   []metadata.LocalPackage{},
			skipCI:      false, // CI env variable will be set
			expectError: false,
			setupMocks:  func(string) {},
			description: "should skip shortcut creation when SLT_CI=true",
		},
		{
			name: "create shortcuts for installed package",
			installedPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Tags:          []string{getShortcutTag(testShortcutAppName())},
					},
					Path: "/test/path",
				},
			},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
					},
				},
			},
			skipCI:        true,
			realShortcuts: true,
			expectError:   false,
			setupMocks: func(appDir string) {
				mockSystem.EXPECT().OSIsNotExist(appDir).AnyTimes().Return(false)
				mockSystem.EXPECT().OSIsNotExist(filepath.Join(appDir, testShortcutAppName())).AnyTimes().Return(false)
				if runtime.GOOS == "windows" {
					// Windows resolves the desktop directory through SystemAPI; on Linux and Mac
					// the expectation is simply never used.
					mockSystem.EXPECT().OSIsNotExist(stubShortcutTarget(t)).AnyTimes().Return(false)
				}
			},
			description: "should create shortcuts for installed package",
		},
		{
			name: "skip shortcut creation when newer version exists",
			installedPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Tags:          []string{getShortcutTag("test-app")},
					},
					Path: "/test/path",
				},
			},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "2.0.0",
						InstallerType: metadata.ArchiveEngine,
					},
				},
			},
			skipCI:      true,
			expectError: false,
			setupMocks:  func(string) {},
			description: "should skip shortcut creation when newer version exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up CI environment variable
			originalCI := os.Getenv("SLT_CI")
			if tt.skipCI {
				os.Setenv("SLT_CI", "false")
			} else {
				os.Setenv("SLT_CI", "true")
			}
			defer os.Setenv("SLT_CI", originalCI)

			appDir := ""
			if tt.realShortcuts {
				appDir = prepareShortcutApp(t, mockSystem)
				retargetPackagePaths(tt.installedPkgs, appDir)
			}

			tt.setupMocks(appDir)

			err := testMgr.UpdateInstalledShortcuts(tt.installedPkgs, tt.localPkgs)

			if tt.expectError {
				assert.Error(t, err, tt.description)
			} else {
				assert.NoError(t, err, tt.description)
			}
		})
	}
}

func TestManager_PostShortcutsHooksAreDisabled(t *testing.T) {
	originalPostRemove := DoLinuxPostRemoveShortcutsFn
	originalPostCreate := DoLinuxPostCreateShortcutsFn
	t.Cleanup(func() {
		DoLinuxPostRemoveShortcutsFn = originalPostRemove
		DoLinuxPostCreateShortcutsFn = originalPostCreate
	})

	postRemoveCalls := 0
	postCreateCalls := 0
	DoLinuxPostRemoveShortcutsFn = func([]metadata.LocalPackage) error {
		postRemoveCalls++
		return errors.New("post-remove delegate must not be called")
	}
	DoLinuxPostCreateShortcutsFn = func([]metadata.LocalPackage) error {
		postCreateCalls++
		return errors.New("post-create delegate must not be called")
	}

	manager := &ShortcutsManager{}
	assert.NoError(t, manager.PostRemoveShortcuts(nil))
	assert.NoError(t, manager.PostCreateShortcuts(nil))
	assert.Zero(t, postRemoveCalls)
	assert.Zero(t, postCreateCalls)
}

/**
 * TestManager_ReconcileInstallationShortcuts verifies that reconciliation
 * removes previous metadata and recreates active-installation metadata.
 *
 * @param t Go test context
 * @return On success, return verified reconciliation behavior; on failure, return test failures.
 */
func TestManager_ReconcileInstallationShortcuts(t *testing.T) {
	t.Run("skips all mutations in CI", func(t *testing.T) {
		originalCI := os.Getenv("SLT_CI")
		os.Setenv("SLT_CI", "true")
		t.Cleanup(func() { os.Setenv("SLT_CI", originalCI) })

		previousPkgs := []metadata.LocalPackage{{Shortcuts: []string{"/old"}}}
		activePkgs := []metadata.LocalPackage{{Shortcuts: []string{"/active"}}}

		// CI must leave both package slices untouched.
		err := (&ShortcutsManager{}).ReconcileInstallationShortcuts(previousPkgs, activePkgs)
		require.NoError(t, err)
		assert.NotNil(t, previousPkgs[0].Shortcuts)
		assert.NotNil(t, activePkgs[0].Shortcuts)
	})

	t.Run("removes already absent previous shortcuts without saving active locals", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockSystem := mockUtil.NewMockSystemAPI(ctrl)
		originalCI := os.Getenv("SLT_CI")
		os.Setenv("SLT_CI", "false")
		t.Cleanup(func() { os.Setenv("SLT_CI", originalCI) })

		previousPkgs := []metadata.LocalPackage{{
			Package:   metadata.Package{Id: "previous", Version: "1.0.0"},
			Shortcuts: []string{"/missing/shortcut"},
		}}
		mockSystem.EXPECT().OSIsNotExist("/missing/shortcut").Return(true)

		// An empty active install must only reconcile the previous launchers.
		err := (&ShortcutsManager{system: mockSystem}).ReconcileInstallationShortcuts(previousPkgs, nil)
		require.NoError(t, err)
		assert.Nil(t, previousPkgs[0].Shortcuts)
	})

	t.Run("clears stale active metadata and persists it when recreation fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockSystem := mockUtil.NewMockSystemAPI(ctrl)
		mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
		originalCI := os.Getenv("SLT_CI")
		os.Setenv("SLT_CI", "false")
		t.Cleanup(func() { os.Setenv("SLT_CI", originalCI) })

		activePkgs := []metadata.LocalPackage{{
			Package: metadata.Package{
				Id:            "active",
				Version:       "1.0.0",
				InstallerType: metadata.ArchiveEngine,
				Tags:          []string{getShortcutTag(testShortcutAppName())},
			},
			Shortcuts: []string{"/stale"},
		}}
		mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).DoAndReturn(func(pkgs []metadata.LocalPackage) error {
			// Persist the active slice after its stale shortcut metadata is cleared.
			assert.Nil(t, pkgs[0].Shortcuts)
			return nil
		})

		err := (&ShortcutsManager{system: mockSystem, util: mockUtilAPI}).ReconcileInstallationShortcuts(nil, activePkgs)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "path  is wrong")
		assert.Nil(t, activePkgs[0].Shortcuts)
	})

	t.Run("creates only the latest active package version", func(t *testing.T) {
		originalCI := os.Getenv("SLT_CI")
		os.Setenv("SLT_CI", "false")
		t.Cleanup(func() { os.Setenv("SLT_CI", originalCI) })

		activePkgs := []metadata.LocalPackage{
			{
				Package: metadata.Package{
					Id:            "active",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
					Tags:          []string{getShortcutTag(testShortcutAppName())},
				},
			},
			{
				Package: metadata.Package{
					Id:            "active",
					Version:       "2.0.0",
					InstallerType: metadata.ArchiveEngine,
					Tags:          []string{getShortcutTag(testShortcutAppName())},
				},
			},
		}

		// Both paths are invalid, but only the newest version is eligible for creation.
		err := (&ShortcutsManager{}).ReconcileInstallationShortcuts(nil, activePkgs)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "active/2.0.0")
		assert.NotContains(t, err.Error(), "active/1.0.0")
	})
}

/**
 * TestManager_ReconcileInstallationShortcutsCreatesNewMetadata verifies that
 * successful reconciliation records only newly created active shortcut values.
 *
 * @param t Go test context
 * @return On success, return recorded shortcut metadata; on failure, return test failures.
 */
func TestManager_ReconcileInstallationShortcutsCreatesNewMetadata(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	originalCI := os.Getenv("SLT_CI")
	os.Setenv("SLT_CI", "false")
	t.Cleanup(func() { os.Setenv("SLT_CI", originalCI) })

	activePkgs := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "active",
			Version:       "1.0.0",
			InstallerType: metadata.ArchiveEngine,
			Tags:          []string{getShortcutTag(testShortcutAppName())},
		},
		Path:      "/test/path",
		Shortcuts: []string{"/stale/shortcut"},
	}}
	appDir := prepareShortcutApp(t, mockSystem)
	retargetPackagePaths(activePkgs, appDir)
	mockSystem.EXPECT().OSIsNotExist(appDir).AnyTimes().Return(false)
	mockSystem.EXPECT().OSIsNotExist(filepath.Join(appDir, testShortcutAppName())).AnyTimes().Return(false)
	if runtime.GOOS == "windows" {
		mockSystem.EXPECT().OSIsNotExist(stubShortcutTarget(t)).AnyTimes().Return(false)
	}
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Return(nil)

	// Reconciliation must replace stale metadata with paths created for the active package.
	err := (&ShortcutsManager{system: mockSystem, util: mockUtilAPI}).ReconcileInstallationShortcuts(nil, activePkgs)
	require.NoError(t, err)
	require.NotEmpty(t, activePkgs[0].Shortcuts)
	assert.NotContains(t, activePkgs[0].Shortcuts, "/stale/shortcut")
}

// Created by GitHub Copilot
// TestRemoveAndUpdateShortcuts tests the removeAndUpdateShortcuts function
func TestManager_RemoveAndUpdateShortcuts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	testMgr := &ShortcutsManager{
		system: mockSystem,
		util:   mockUtilAPI,
	}

	tests := []struct {
		name          string
		refs          []string
		localPkgs     []metadata.LocalPackage
		skipCI        bool
		realShortcuts bool
		expectError   bool
		setupMocks    func(appDir string)
		description   string
	}{
		{
			name:        "skip shortcut update in CI environment",
			refs:        []string{"test-pkg/1.0.0"},
			localPkgs:   []metadata.LocalPackage{},
			skipCI:      false, // CI env variable will be set
			expectError: false,
			setupMocks:  func(string) {},
			description: "should skip shortcut update when SLT_CI=true",
		},
		{
			name: "remove shortcuts for uninstalled package",
			refs: []string{"test-pkg/1.0.0"},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
					},
					Shortcuts: []string{"/path/to/shortcut"},
				},
			},
			skipCI:      true,
			expectError: false,
			setupMocks: func(string) {
				mockSystem.EXPECT().OSIsNotExist("/path/to/shortcut").Return(false)
				mockSystem.EXPECT().OSRemove("/path/to/shortcut").AnyTimes().Return(nil)
			},
			description: "should remove shortcuts for uninstalled package",
		},
		{
			name: "handle incomplete ref",
			refs: []string{"incomplete-ref"},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
					},
				},
			},
			skipCI:      true,
			expectError: false,
			setupMocks:  func(string) {},
			description: "should handle incomplete ref gracefully",
		},
		{
			name: "create shortcuts for previous version",
			refs: []string{"test-pkg/2.0.0"},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "2.0.0",
						InstallerType: metadata.ArchiveEngine,
					},
				},
				{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Tags:          []string{getShortcutTag(testShortcutAppName())},
					},
					Path: "/test/path",
				},
			},
			skipCI:        true,
			realShortcuts: true,
			expectError:   false,
			setupMocks: func(appDir string) {
				mockSystem.EXPECT().OSIsNotExist(appDir).AnyTimes().Return(false)
				mockSystem.EXPECT().OSIsNotExist(filepath.Join(appDir, testShortcutAppName())).AnyTimes().Return(false)
				if runtime.GOOS == "windows" {
					// Windows resolves the desktop directory through SystemAPI; on Linux and Mac
					// the expectation is simply never used.
					stubShortcutTarget(t)
					//mockSystem.EXPECT().OSIsNotExist(stubShortcutTarget(t)).AnyTimes().Return(false)
				}
				mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Return(nil)
			},
			description: "should create shortcuts for previous version when current is removed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up CI environment variable
			originalCI := os.Getenv("SLT_CI")
			if tt.skipCI {
				os.Setenv("SLT_CI", "false")
			} else {
				os.Setenv("SLT_CI", "true")
			}
			defer os.Setenv("SLT_CI", originalCI)

			appDir := ""
			if tt.realShortcuts {
				appDir = prepareShortcutApp(t, mockSystem)
				retargetPackagePaths(tt.localPkgs, appDir)
			}

			tt.setupMocks(appDir)

			err := testMgr.RemoveAndUpdateShortcuts(tt.refs, tt.localPkgs)

			if tt.expectError {
				assert.Error(t, err, tt.description)
			} else {
				assert.NoError(t, err, tt.description)
			}
		})
	}
}

/**
 * TestManager_GetPackageShortcuts verifies typed legacy tag fallback behavior
 * and target-derived labels for multiple matching tags.
 */
func TestManager_GetPackageShortcuts(t *testing.T) {
	tests := []struct {
		name        string
		pkg         *metadata.LocalPackage
		tagPrefix   string
		expected    []metadata.PackageShortcutConfig
		description string
	}{
		{
			name: "extract shortcuts from archive package",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					InstallerType: metadata.ArchiveEngine,
					Tags:          []string{getShortcutTag("test-app"), getShortcutTag("another-app")},
				},
			},
			tagPrefix: getShortcutPrefix(),
			expected: []metadata.PackageShortcutConfig{
				{OS: runtime.GOOS, TargetPath: "test-app", Label: "Test-app"},
				{OS: runtime.GOOS, TargetPath: "another-app", Label: "Another-app"},
			},
			description: "should extract shortcuts from archive package tags",
		},
		{
			name: "return nil for non-archive package",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					InstallerType: "conan",
					Tags:          []string{getShortcutTag("test-app")},
				},
			},
			tagPrefix:   getShortcutPrefix(),
			expected:    nil,
			description: "should return nil for non-archive package",
		},
		{
			name: "return nil when no tags",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					InstallerType: metadata.ArchiveEngine,
					Tags:          []string{},
				},
			},
			tagPrefix:   getShortcutPrefix(),
			expected:    nil,
			description: "should return nil when package has no tags",
		},
		{
			name: "match configured os ignoring case and whitespace",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					InstallerType: metadata.ArchiveEngine,
					ShortcutConfigs: &metadata.PackageShortcutConfigs{Configs: []metadata.PackageShortcutConfig{{
						OS:         " WINDOWS ",
						TargetPath: "test-app.exe",
					}}},
				},
			},
			tagPrefix: "shortcut:windows",
			expected: []metadata.PackageShortcutConfig{{
				OS:         " WINDOWS ",
				TargetPath: "test-app.exe",
			}},
			description: "should match configured OS values case-insensitively after trimming whitespace",
		},
		{
			name: "return empty slice when no matching tags",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					InstallerType: metadata.ArchiveEngine,
					Tags:          []string{"other:tag=value"},
				},
			},
			tagPrefix:   getShortcutPrefix(),
			expected:    []metadata.PackageShortcutConfig{},
			description: "should return empty slice when no matching shortcut tags",
		},
		{
			name: "handle malformed shortcut tag",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:            "test-pkg",
					InstallerType: metadata.ArchiveEngine,
					Tags:          []string{getShortcutPrefix() + "malformed-tag"},
				},
			},
			tagPrefix:   getShortcutPrefix(),
			expected:    []metadata.PackageShortcutConfig{},
			description: "should handle malformed shortcut tag gracefully",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute lookup with the configured metadata source.
			result := (&ShortcutsManager{}).GetPackageShortcuts(tt.pkg, tt.tagPrefix)
			// Confirm the typed shortcut entries match the expected fallback behavior.
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// Created by GitHub Copilot
// TestRemoveShortcuts tests the removeShortcuts function
func TestManager_RemoveShortcuts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	testMgr := &ShortcutsManager{
		system: mockSystem,
	}

	tests := []struct {
		name        string
		latestPkg   *metadata.LocalPackage
		localPkgs   []metadata.LocalPackage
		expectError bool
		setupMocks  func()
		description string
	}{
		{
			name: "remove existing shortcuts",
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
					},
					Path:      "/test/path",
					Shortcuts: []string{"/path/to/shortcut1", "/path/to/shortcut2"},
				},
			},
			expectError: false,
			setupMocks: func() {
				mockSystem.EXPECT().OSIsNotExist("/path/to/shortcut1").AnyTimes().Return(false)
				mockSystem.EXPECT().OSIsNotExist("/path/to/shortcut2").AnyTimes().Return(false)
				mockSystem.EXPECT().OSRemove("/path/to/shortcut1").AnyTimes().Return(nil)
				mockSystem.EXPECT().OSRemove("/path/to/shortcut2").AnyTimes().Return(nil)
			},
			description: "should remove existing shortcuts",
		},
		{
			name: "skip non-existent shortcuts",
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
					},
					Path:      "/test/path",
					Shortcuts: []string{"/path/to/nonexistent"},
				},
			},
			expectError: false,
			setupMocks: func() {
				mockSystem.EXPECT().OSIsNotExist("/path/to/nonexistent").AnyTimes().Return(true)
			},
			description: "should skip non-existent shortcuts",
		},
		{
			name: "handle package not found in locals",
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "missing-pkg",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			localPkgs:   []metadata.LocalPackage{},
			expectError: false,
			setupMocks:  func() {},
			description: "should handle package not found in locals gracefully",
		},
		{
			name: "handle shortcut removal error",
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "1.0.0",
				},
				Path: "/test/path",
			},
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
					},
					Path:      "/test/path",
					Shortcuts: []string{"/path/to/shortcut"},
				},
			},
			expectError: true,
			setupMocks: func() {
				mockSystem.EXPECT().OSIsNotExist("/path/to/shortcut").AnyTimes().Return(false)
				mockSystem.EXPECT().OSRemove("/path/to/shortcut").AnyTimes().Return(errors.New("removal failed"))
			},
			description: "should handle shortcut removal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			err := testMgr.removeShortcuts(tt.latestPkg, tt.localPkgs)

			if tt.expectError {
				if runtime.GOOS == "windows" {
					assert.Error(t, err, tt.description)
					// Keep a failed Windows shortcut path available for a future retry.
					assert.Equal(t, []string{"/path/to/shortcut"}, tt.localPkgs[0].Shortcuts)
				}
			} else {
				assert.NoError(t, err, tt.description)
				if tt.name == "remove existing shortcuts" {
					assert.Nil(t, tt.localPkgs[0].Shortcuts)
				}
			}
		})
	}
}

/**
 * TestManager_CreateShortcuts verifies typed shortcut creation rejects invalid package paths.
 */
func TestManager_CreateShortcuts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	testMgr := &ShortcutsManager{
		system: mockSystem,
	}

	tests := []struct {
		name        string
		pkg         *metadata.LocalPackage
		shortcuts   []metadata.PackageShortcutConfig
		expectError bool
		setupMocks  func()
		description string
	}{
		{
			name: "error when package path is empty",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "1.0.0",
				},
				Path: "",
			},
			shortcuts:   createTestShortcutConfigs("test-app"),
			expectError: true,
			setupMocks:  func() {},
			description: "should return error when package path is empty",
		},
		{
			name: "error when package path does not exist",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "1.0.0",
				},
				Path: "/nonexistent/path",
			},
			shortcuts:   createTestShortcutConfigs("test-app"),
			expectError: true,
			setupMocks: func() {
				mockSystem.EXPECT().OSIsNotExist("/nonexistent/path").Return(true)
			},
			description: "should return error when package path does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			err := testMgr.createShortcuts(tt.pkg, tt.shortcuts)

			if tt.pkg != nil && len(tt.pkg.Shortcuts) > 0 {
				for _, shortcut := range tt.pkg.Shortcuts {
					os.Remove(shortcut)
				}
			}

			if tt.expectError {
				assert.Error(t, err, tt.description)
			} else {
				assert.NoError(t, err, tt.description)
			}
		})
	}
}

/**
 * TestManager_FindPrevVersionIndex verifies selection of an eligible prior shortcut package.
 */
func TestManager_FindPrevVersionIndex(t *testing.T) {
	tests := []struct {
		name        string
		localPkgs   []metadata.LocalPackage
		latestPkg   *metadata.LocalPackage
		expected    int
		description string
	}{
		{
			name: "find previous version with tags",
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
						Tags:    []string{"tag1"},
					},
				},
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.5.0",
						Tags:    []string{"tag2"},
					},
				},
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "2.0.0",
					},
				},
			},
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "2.0.0",
				},
			},
			expected:    1, // Index of version 1.5.0 (highest version < 2.0.0 with tags)
			description: "should find the highest previous version with tags",
		},
		{
			name: "find previous version with config only",
			localPkgs: []metadata.LocalPackage{
				{Package: metadata.Package{
					Id: "test-pkg", Version: "1.5.0",
					ShortcutConfigs: &metadata.PackageShortcutConfigs{Configs: []metadata.PackageShortcutConfig{{OS: runtime.GOOS, TargetPath: "app"}}},
				}},
				{Package: metadata.Package{Id: "test-pkg", Version: "2.0.0"}},
			},
			latestPkg:   &metadata.LocalPackage{Package: metadata.Package{Id: "test-pkg", Version: "2.0.0"}},
			expected:    0,
			description: "should find config-only previous package",
		},
		{
			name: "no previous version found",
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "2.0.0",
					},
				},
			},
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "1.0.0",
				},
			},
			expected:    -1,
			description: "should return -1 when no previous version found",
		},
		{
			name: "skip packages without tags",
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
						Tags:    []string{}, // No tags
					},
				},
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.5.0",
						Tags:    []string{"tag1"},
					},
				},
			},
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "2.0.0",
				},
			},
			expected:    1, // Index of version 1.5.0 (has tags)
			description: "should skip packages without tags",
		},
		{
			name: "skip same version as latest",
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
						Tags:    []string{"tag1"},
					},
				},
				{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "2.0.0",
						Tags:    []string{"tag2"},
					},
				},
			},
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "2.0.0",
				},
			},
			expected:    0, // Index of version 1.0.0 (skips same version 2.0.0)
			description: "should skip same version as latest",
		},
		{
			name: "skip different package id",
			localPkgs: []metadata.LocalPackage{
				{
					Package: metadata.Package{
						Id:      "other-pkg",
						Version: "1.0.0",
						Tags:    []string{"tag1"},
					},
				},
			},
			latestPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "test-pkg",
					Version: "2.0.0",
				},
			},
			expected:    -1,
			description: "should skip packages with different id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Select the highest eligible package older than the latest version.
			result := findPrevVersionIndex(tt.localPkgs, tt.latestPkg)
			// Confirm the selected index matches the fixture expectation.
			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

// Created by GitHub Copilot
// TestRemoveAndUpdateShortcuts_CreateShortcutsError tests error handling when createShortcuts returns an error
func TestManager_RemoveAndUpdateShortcuts_CreateShortcutsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	testMgr := &ShortcutsManager{
		system: mockSystem,
		util:   mockUtilAPI,
	}

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:      "test-pkg",
				Version: "2.0.0",
			},
		},
		{
			Package: metadata.Package{
				Id:            "test-pkg",
				Version:       "1.0.0",
				InstallerType: metadata.ArchiveEngine,
				Tags:          []string{getShortcutTag("test-app")},
			},
			Path: "/test/path",
		},
	}

	// Set up CI environment variable to false to enable shortcut processing
	originalCI := os.Getenv("SLT_CI")
	os.Setenv("SLT_CI", "false")
	defer os.Setenv("SLT_CI", originalCI)

	mockSystem.EXPECT().OSIsNotExist("/test/path").AnyTimes().Return(true)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Return(nil)

	refs := []string{"test-pkg/2.0.0"}
	err := testMgr.RemoveAndUpdateShortcuts(refs, localPkgs)

	assert.Error(t, err, "should return error when createShortcuts fails")
	assert.Contains(t, err.Error(), "path /test/path is wrong", "final error should contain the createShortcuts error message")
}

// Created by GitHub Copilot
// TestCreateShortcuts_success tests the createShortcuts function with real implementation
func TestManager_CreateShortcuts_success(t *testing.T) {
	// Skip test on Windows and Linux due to home directory issues on Jenkins
	if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		t.Skip("Skipping shortcut creation test on Windows and Linux due to Jenkins environment limitations")
	}

	// Setup mock system
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSystem := mockUtil.NewMockSystemAPI(ctrl)
	mgr := &ShortcutsManager{
		system: mockSystem,
	}

	// Mock getUserHomeDirPosixFn to use temp directory (avoids contaminating real home directory)
	mockHomeDir := t.TempDir()
	mockSystem.EXPECT().OSIsNotExist(mockHomeDir).AnyTimes().Return(false)
	originalGetUserHomeDirPosixFn := getUserHomeDirPosixFn
	getUserHomeDirPosixFn = func() (string, error) {
		return mockHomeDir, nil
	}
	t.Cleanup(func() {
		getUserHomeDirPosixFn = originalGetUserHomeDirPosixFn
	})

	// Create a test executable/.app application in the temp directory
	testExeRootDir := prepareShortcutApp(t, mockSystem)
	testExePath := filepath.Join(testExeRootDir, testShortcutAppName())
	mockSystem.EXPECT().OSIsNotExist(testExeRootDir).AnyTimes().Return(false)

	// Create test package
	pkg := &metadata.LocalPackage{
		Package: metadata.Package{
			Id:      "test-pkg",
			Version: "1.0.0",
			Label:   "Test Application",
		},
		Path: testExeRootDir,
	}

	shortcuts := createTestShortcutConfigs(filepath.Base(testExePath))

	// Test the createShortcuts function
	err := mgr.createShortcuts(pkg, shortcuts)

	// The function should complete without error
	require.NoError(t, err, "createShortcuts should succeed without error")
	require.NotEmpty(t, pkg.Shortcuts, "shortcut metadata should be recorded")
	assert.Equal(t, 1, len(pkg.Shortcuts), "should create one shortcut")
	for _, shortcut := range pkg.Shortcuts {
		assert.Equal(t, "Test_Application.app", filepath.Base(shortcut), "shortcut should use pkg.Label")
	}

	// Cleanup shortcuts (use RemoveAll since shortcuts are now .app bundles/directories)
	for _, shortcut := range pkg.Shortcuts {
		os.RemoveAll(shortcut)
	}

	// Verify the function doesn't panic on any supported OS
	assert.NotPanics(t, func() {
		mgr.createShortcuts(pkg, shortcuts)
	}, "createShortcuts should not panic on any supported OS")
}

// testShortcutApp is the fake application the shortcut tags point at
const testShortcutApp = "test-app"

// testShortcutAppName returns the fake application name; macOS shortcuts only target `.app` bundles
func testShortcutAppName() string {
	if runtime.GOOS == "darwin" {
		return testShortcutApp + ".app"
	}
	return testShortcutApp
}

/*
prepareShortcutApp creates a temporary package directory holding a fake
application and redirects the created shortcut into a temporary directory, so
the real OS specific shortcut implementation can run in tests on every platform.
@param system mock used by the manager to check paths
@return path to the temporary package directory
*/
func prepareShortcutApp(t *testing.T, system *mockUtil.MockSystemAPI) string {
	t.Helper()

	appDir := t.TempDir()
	if runtime.GOOS == "darwin" {
		err := os.MkdirAll(filepath.Join(appDir, testShortcutAppName()), 0755)
		if err != nil {
			t.Fatalf("failed to create application directory: %v", err)
		}
		stubShortcutTarget(t)
	} else if runtime.GOOS == "windows" || runtime.GOOS == "linux" {
		if err := os.WriteFile(filepath.Join(appDir, testShortcutApp), []byte("fake application"), 0775); err != nil {
			t.Fatalf("failed to create fake application: %v", err)
		}
		if runtime.GOOS == "linux" {
			stubShortcutTarget(t)
		}
	}

	return appDir
}

/*
retargetPackagePaths points every package that has an install path at the
temporary package directory created for the test
@param pkgs packages from the test table
@param appDir temporary package directory
*/
func retargetPackagePaths(pkgs []metadata.LocalPackage, appDir string) {
	for i := range pkgs {
		if pkgs[i].Path != "" {
			pkgs[i].Path = appDir
		}
	}
}

// Helper functions for test setup
func getShortcutPrefix() string {
	return "shortcut:" + runtime.GOOS
}

func getShortcutTag(appName string) string {
	return getShortcutPrefix() + "=" + appName
}

/**
 * TestManager_GetShortcuts verifies invalid legacy shortcut prefixes return no entries.
 */
func TestManager_GetShortcuts(t *testing.T) {
	// Request shortcut metadata using an invalid prefix.
	res := (&ShortcutsManager{}).GetPackageShortcuts(&metadata.LocalPackage{
		Package: metadata.Package{
			InstallerType: metadata.ArchiveEngine,
			Tags: []string{
				"shortcut=test",
				"shortcut:blah",
			},
		},
	}, "shortcut")
	// Confirm no typed entries are returned for the invalid prefix.
	assert.Nil(t, res)
}

// TestManager_ErrorAndEdgeCoverage exercises reachable error/edge paths in manager.go
// that were still uncovered by the happier-path tests above.
func TestManager_ErrorAndEdgeCoverage(t *testing.T) {
	originalCI := os.Getenv("SLT_CI")
	require.NoError(t, os.Setenv("SLT_CI", "false"))
	t.Cleanup(func() { _ = os.Setenv("SLT_CI", originalCI) })

	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "UpdateInstalledShortcuts aggregates createShortcuts path error",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				installed := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "2.0.0",
						InstallerType: metadata.ArchiveEngine,
						Tags:          []string{getShortcutTag(testShortcutAppName())},
					},
					Path: "/missing/install/path",
				}}
				locals := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
					},
					Shortcuts: []string{"/already/gone"},
				}}
				mockSystem.EXPECT().OSIsNotExist("/already/gone").Return(true)
				mockSystem.EXPECT().OSIsNotExist("/missing/install/path").Return(true)

				err := mgr.UpdateInstalledShortcuts(installed, locals)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "path /missing/install/path is wrong")
			},
		},
		{
			name: "UpdateInstalledShortcuts aggregates removeShortcuts error",
			run: func(t *testing.T) {
				if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
					t.Skip("removeShortcuts failure injection is available on windows/linux only")
				}
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				shortcutPath := "/path/to/failing-shortcut"
				if runtime.GOOS == "linux" {
					tmp := t.TempDir()
					shortcutPath = filepath.Join(tmp, "app.desktop")
					require.NoError(t, os.WriteFile(shortcutPath, []byte("[Desktop Entry]\n"), 0o644))
					TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = "forced remove failure"
					t.Cleanup(func() { TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = "" })
				}

				installed := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:            "test-pkg",
						Version:       "2.0.0",
						InstallerType: metadata.ArchiveEngine,
						Tags:          []string{getShortcutTag(testShortcutAppName())},
					},
					Path: "/missing/install/path",
				}}
				locals := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:      "test-pkg",
						Version: "1.0.0",
					},
					Shortcuts: []string{shortcutPath},
				}}
				mockSystem.EXPECT().OSIsNotExist(shortcutPath).Return(false)
				mockSystem.EXPECT().OSIsNotExist("/missing/install/path").Return(true)
				if runtime.GOOS == "windows" {
					mockSystem.EXPECT().OSRemove(shortcutPath).Return(errors.New("forced remove failure"))
				}

				err := mgr.UpdateInstalledShortcuts(installed, locals)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "forced remove failure")
				assert.Contains(t, err.Error(), "path /missing/install/path is wrong")
			},
		},
		{
			name: "RemoveAndUpdateShortcuts aggregates SaveLocals error",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem, util: mockUtilAPI}

				locals := []metadata.LocalPackage{
					{Package: metadata.Package{Id: "test-pkg", Version: "2.0.0"}},
					{
						Package: metadata.Package{
							Id:            "test-pkg",
							Version:       "1.0.0",
							InstallerType: metadata.ArchiveEngine,
							Tags:          []string{getShortcutTag(testShortcutAppName())},
						},
						Path: "/test/path",
					},
				}
				mockSystem.EXPECT().OSIsNotExist("/test/path").Return(true)
				mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Return(errors.New("save locals failed"))

				err := mgr.RemoveAndUpdateShortcuts([]string{"test-pkg/2.0.0"}, locals)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "save locals failed")
				assert.Contains(t, err.Error(), "path /test/path is wrong")
			},
		},
		{
			name: "RemoveAndUpdateShortcuts aggregates removeShortcuts error",
			run: func(t *testing.T) {
				if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
					t.Skip("removeShortcuts failure injection is available on windows/linux only")
				}
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				shortcutPath := "/path/to/failing-shortcut"
				if runtime.GOOS == "linux" {
					tmp := t.TempDir()
					shortcutPath = filepath.Join(tmp, "app.desktop")
					require.NoError(t, os.WriteFile(shortcutPath, []byte("[Desktop Entry]\n"), 0o644))
					TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = "forced remove failure"
					t.Cleanup(func() { TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = "" })
				}

				locals := []metadata.LocalPackage{{
					Package:   metadata.Package{Id: "test-pkg", Version: "1.0.0"},
					Shortcuts: []string{shortcutPath},
				}}
				mockSystem.EXPECT().OSIsNotExist(shortcutPath).Return(false)
				if runtime.GOOS == "windows" {
					mockSystem.EXPECT().OSRemove(shortcutPath).Return(errors.New("forced remove failure"))
				}

				err := mgr.RemoveAndUpdateShortcuts([]string{"test-pkg/1.0.0"}, locals)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "forced remove failure")
			},
		},
		{
			name: "ReconcileInstallationShortcuts skips empty previous and tag-less active packages",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem}

				previous := []metadata.LocalPackage{
					{Package: metadata.Package{Id: "prev-empty", Version: "1.0.0"}},
					{
						Package:   metadata.Package{Id: "prev-with", Version: "1.0.0"},
						Shortcuts: []string{"/missing/previous"},
					},
				}
				active := []metadata.LocalPackage{
					{
						Package: metadata.Package{
							Id:            "active-no-tags",
							Version:       "1.0.0",
							InstallerType: metadata.ArchiveEngine,
						},
					},
					{
						Package: metadata.Package{
							Id:      "active-non-archive",
							Version: "1.0.0",
							Tags:    []string{getShortcutTag(testShortcutAppName())},
						},
					},
				}
				mockSystem.EXPECT().OSIsNotExist("/missing/previous").Return(true)

				err := mgr.ReconcileInstallationShortcuts(previous, active)
				require.NoError(t, err)
				assert.Nil(t, previous[1].Shortcuts)
			},
		},
		{
			name: "ReconcileInstallationShortcuts aggregates removeShortcuts and SaveLocals errors",
			run: func(t *testing.T) {
				if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
					t.Skip("removeShortcuts failure injection is available on windows/linux only")
				}
				ctrl := gomock.NewController(t)
				mockSystem := mockUtil.NewMockSystemAPI(ctrl)
				mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
				mgr := &ShortcutsManager{system: mockSystem, util: mockUtilAPI}

				shortcutPath := "/path/to/failing-shortcut"
				if runtime.GOOS == "linux" {
					tmp := t.TempDir()
					shortcutPath = filepath.Join(tmp, "app.desktop")
					require.NoError(t, os.WriteFile(shortcutPath, []byte("[Desktop Entry]\n"), 0o644))
					TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = "forced remove failure"
					t.Cleanup(func() { TEST_SHORTCUT_DEL_EXIST_RM_ERR_MSG = "" })
				}

				previous := []metadata.LocalPackage{{
					Package:   metadata.Package{Id: "previous", Version: "1.0.0"},
					Shortcuts: []string{shortcutPath},
				}}
				active := []metadata.LocalPackage{{
					Package: metadata.Package{
						Id:            "active",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Tags:          []string{getShortcutTag(testShortcutAppName())},
					},
					Shortcuts: []string{"/stale"},
				}}
				mockSystem.EXPECT().OSIsNotExist(shortcutPath).Return(false)
				if runtime.GOOS == "windows" {
					mockSystem.EXPECT().OSRemove(shortcutPath).Return(errors.New("forced remove failure"))
				}
				mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Return(errors.New("save locals failed"))

				err := mgr.ReconcileInstallationShortcuts(previous, active)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "forced remove failure")
				assert.Contains(t, err.Error(), "path  is wrong")
				assert.Contains(t, err.Error(), "save locals failed")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
