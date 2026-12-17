/*******************************************************************************
 * @file
 * @brief Tests grouping installed SDKs and extensions into the SDK registry.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

package commands

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"slt/slt_core/metadata"
	mockApack "slt/slt_libs/mocks/apack"
	mock_shortcuts "slt/slt_libs/mocks/core/shortcuts"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func TestSyncSDKsCreatesAndConsolidatesRegistry(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	sltDir := filepath.Join(tempDir, "slt")
	activeSltDir := filepath.Join(tempDir, "active", "slt")
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(sltDir)
	mockUtilAPI.EXPECT().SltDir().Times(0).Return(activeSltDir)

	core := &Core{
		system: util.NewSystemAPI(),
		util:   mockUtilAPI,
	}

	existing := []metadata.SiSDK{
		{
			Id: "2024.12.1",
			Extensions: []metadata.SDKPackage{
				{Id: "custom_extension", Version: "1.0.0", UserAdded: true},
			},
		},
	}
	existingData, err := json.Marshal(existing)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "sdks.json"), existingData, 0644))

	localPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:             "simplicity-sdk",
				Version:        "2024.12.1",
				PackageType:    metadata.PackageTypeSdk,
				SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2024.12.1"},
			},
			Path: "/sdk",
		},
		{
			Package: metadata.Package{
				Id:             "aiml",
				Version:        "2.0.0",
				SltPropertyMap: map[string]string{metadata.SDKLtsTagsKey: "['2024.12.1']"},
			},
			Path: "/aiml",
		},
	}

	siSDKs, err := core.syncSDKsUnlocked(localPkgs, SimplicitySDKRootID)

	require.NoError(t, err)
	require.Len(t, siSDKs, 1)
	assert.Equal(t, "2024.12.1", siSDKs[0].Id)
	assert.Len(t, siSDKs[0].Extensions, 3)
	assert.Equal(t, "custom_extension", siSDKs[0].Extensions[2].Id)
	assert.True(t, siSDKs[0].Extensions[2].UserAdded)

	writtenData, err := os.ReadFile(filepath.Join(tempDir, "sdks.json"))
	require.NoError(t, err)
	assert.NotContains(t, string(writtenData), "isRunning")
	var written []metadata.SiSDK
	require.NoError(t, json.Unmarshal(writtenData, &written))
	assert.Equal(t, siSDKs, written)
}

func TestGetSDKsReturnsCorruptRegistryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(filepath.Join(tempDir, "slt"))

	core := &Core{
		system: util.NewSystemAPI(),
		util:   mockUtilAPI,
	}

	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "sdks.json"), []byte("{"), 0644))

	_, err := core.GetSDKs([]metadata.LocalPackage{}, SimplicitySDKRootID)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable to read and parse sdks.json")
}

func TestGetSDKsReadsLocalPackagesWhenNil(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(filepath.Join(tempDir, "slt"))
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return([]metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:             "simplicity-sdk",
				Version:        "2024.12.1",
				PackageType:    metadata.PackageTypeSdk,
				SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2024.12.1"},
			},
			Path: "/sdk",
		},
	}, nil)

	core := &Core{
		system: util.NewSystemAPI(),
		util:   mockUtilAPI,
	}

	siSDKs, err := core.GetSDKs(nil, SimplicitySDKRootID)

	require.NoError(t, err)
	require.Len(t, siSDKs, 1)
	assert.Equal(t, "2024.12.1", siSDKs[0].Id)
}

func TestCreateSiSDKsGroupsSimplicitySDKExtensions(t *testing.T) {
	pkgs := []metadata.SDKPackage{
		{
			Id:             "aiml",
			Version:        "2.0.0",
			SltPropertyMap: map[string]string{metadata.SDKLtsTagsKey: "['2024.12.1','2024.12.2']"},
		},
		{
			Id:             "simplicity-sdk",
			Version:        "2024.12.1",
			PackageType:    metadata.PackageTypeSdk,
			SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2024.12.1"},
		},
		{
			Id:             "simplicity-sdk",
			Version:        "2024.12.2",
			PackageType:    metadata.PackageTypeSdk,
			SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2024.12.2"},
		},
		{
			Id:             "sidewalk",
			Version:        "1.0.0",
			SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2024.12.2"},
		},
	}

	siSDKs := CreateSiSDKs(pkgs, SimplicitySDKRootID)
	sort.Slice(siSDKs, func(i, j int) bool {
		return siSDKs[i].Id < siSDKs[j].Id
	})

	require.Len(t, siSDKs, 2)
	assert.Equal(t, "2024.12.1", siSDKs[0].Id)
	assert.Equal(t, "Simplicity SDK 2024.12.1", siSDKs[0].Label)
	assert.Equal(t, "Silicon Labs Simplicity SDK 2024.12.1", siSDKs[0].Description)
	assert.ElementsMatch(t, []string{"simplicity-sdk", "aiml"}, sdkPackageIDs(siSDKs[0].Extensions))

	assert.Equal(t, "2024.12.2", siSDKs[1].Id)
	assert.Equal(t, "Simplicity SDK 2024.12.2", siSDKs[1].Label)
	assert.Equal(t, "Silicon Labs Simplicity SDK 2024.12.2", siSDKs[1].Description)
	assert.ElementsMatch(t, []string{"simplicity-sdk", "aiml", "sidewalk"}, sdkPackageIDs(siSDKs[1].Extensions))
}

func TestCreateSiSDKsIgnoresNonSDKRootPackages(t *testing.T) {
	siSDKs := CreateSiSDKs([]metadata.SDKPackage{
		{
			Id:             "simplicity-sdk",
			Version:        "2024.12.1",
			PackageType:    metadata.PackageTypeOther,
			SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2024.12.1"},
		},
		{
			Id:             "aiml",
			Version:        "2.0.0",
			SltPropertyMap: map[string]string{metadata.SDKLtsTagsKey: "['2024.12.1']"},
		},
	}, SimplicitySDKRootID)

	assert.Empty(t, siSDKs)
}

func TestConsolidateSiSDKsPreservesUserAddedExtensions(t *testing.T) {
	siSDKs := []metadata.SiSDK{
		{
			Id:         "2024.12.1",
			Extensions: []metadata.SDKPackage{{Id: "simplicity-sdk", Version: "2024.12.1"}},
		},
	}
	registeredSiSDKs := []metadata.SiSDK{
		{
			Id: "2024.12.1",
			Extensions: []metadata.SDKPackage{
				{Id: "custom-extension", Version: "1.0.0", UserAdded: true},
				{Id: "previous-generated-extension", Version: "1.0.0"},
			},
		},
	}

	consolidated := ConsolidateSiSDKs(siSDKs, registeredSiSDKs)

	require.Len(t, consolidated, 1)
	assert.ElementsMatch(t, []string{"simplicity-sdk", "custom-extension"}, sdkPackageIDs(consolidated[0].Extensions))
}

func TestSDKPackageFromLocalPackageCopiesRegistryFields(t *testing.T) {
	localPkg := metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "simplicity-sdk",
			Version:       "2024.12.1",
			Label:         "Simplicity SDK",
			Description:   "SDK description",
			PackageType:   metadata.PackageTypeSdk,
			InstallerType: metadata.ArchiveEngine,
			SltPropertyMap: map[string]string{
				"icon":                "sdk.png",
				metadata.SDKLtsTagKey: "2024.12.1",
			},
			Dependencies: []metadata.DependencyManifest{{Id: "dep", Version: "1.2.3"}},
			SubPackage:   true,
			Hidden:       true,
		},
		Path: "/sdk/path",
	}

	sdkPkg := SDKPackageFromLocalPackage(localPkg)

	assert.Equal(t, "simplicity-sdk", sdkPkg.Id)
	assert.Equal(t, "2024.12.1", sdkPkg.Version)
	assert.Equal(t, "Simplicity SDK", sdkPkg.Label)
	assert.Equal(t, "SDK description", sdkPkg.Description)
	assert.Equal(t, "sdk.png", sdkPkg.Icon)
	assert.Equal(t, metadata.PackageTypeSdk, sdkPkg.PackageType)
	assert.Equal(t, metadata.ArchiveEngine, sdkPkg.InstallerType)
	assert.Equal(t, "/sdk/path", sdkPkg.Path)
	assert.True(t, sdkPkg.SubPackage)
	assert.True(t, sdkPkg.Hidden)
	require.Len(t, sdkPkg.Dependencies, 1)
	assert.Equal(t, "dep", sdkPkg.Dependencies[0].Id)
	assert.Equal(t, "1.2.3", sdkPkg.Dependencies[0].Version)
}

func TestDoPostProcessingInvokesSyncSDKs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	installedPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "sdk-ext", Version: "1.0.0", PackageType: metadata.PackageTypeSdk}}}
	localPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "existing", Version: "1.0.0"}}}

	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(localPkgs, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).DoAndReturn(func(pkgs []metadata.LocalPackage) error {
		assert.Len(t, pkgs, 2)
		return nil
	})
	mockApackAPI := mockApack.NewMockApackAPI(ctrl)
	mockApackAPI.EXPECT().CreateApackRegistry(gomock.Any()).Times(1).Return(&metadata.ApackRegistry{}, nil)
	mockShortcuts := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	mockShortcuts.EXPECT().UpdateInstalledShortcuts(installedPkgs, localPkgs).Return(nil)

	core := &Core{
		util:             mockUtilAPI,
		apack:            mockApackAPI,
		shortcutsManager: mockShortcuts,
		progressInfo:     &metadata.ProgressInfo{},
		syncToolsFn: func(addedPkgs []metadata.LocalPackage, removedPkgs []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
			assert.Equal(t, installedPkgs, addedPkgs)
			return metadata.ToolsPackagesMap{}, nil
		},
		syncSDKsFn: func(pkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error) {
			assert.Equal(t, SimplicitySDKRootID, sdkRootID)
			assert.Len(t, pkgs, 2)
			return []metadata.SiSDK{}, nil
		},
	}

	var installErrors strings.Builder
	core.doPostProcessing(installedPkgs, localPkgs, &installErrors)
	assert.Empty(t, installErrors.String())
}

func TestDoPostProcessingSkipsSyncSDKsForNonSDKInstall(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	installedPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "tool", Version: "1.0.0", PackageType: metadata.PackageTypeTools}}}
	localPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "existing", Version: "1.0.0"}}}

	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(localPkgs, nil)
	mockUtilAPI.EXPECT().SaveLocals(gomock.Any()).Times(1).Return(nil)
	mockApackAPI := mockApack.NewMockApackAPI(ctrl)
	mockApackAPI.EXPECT().CreateApackRegistry(gomock.Any()).Times(1).Return(&metadata.ApackRegistry{}, nil)
	mockShortcuts := mock_shortcuts.NewMockShortcutsManagerAPI(ctrl)
	mockShortcuts.EXPECT().UpdateInstalledShortcuts(installedPkgs, localPkgs).Return(nil)

	core := &Core{
		util:             mockUtilAPI,
		apack:            mockApackAPI,
		shortcutsManager: mockShortcuts,
		progressInfo:     &metadata.ProgressInfo{},
		syncToolsFn: func(addedPkgs []metadata.LocalPackage, removedPkgs []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
			assert.Equal(t, installedPkgs, addedPkgs)
			return metadata.ToolsPackagesMap{}, nil
		},
		syncSDKsFn: func(pkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error) {
			t.Fatalf("syncSDKsFn should not be called for non-SDK installs")
			return nil, nil
		},
	}

	var installErrors strings.Builder
	core.doPostProcessing(installedPkgs, localPkgs, &installErrors)
	assert.Empty(t, installErrors.String())
}

func TestUninstallUpdateFilesInvokesSyncSDKs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	localPkgsAfter := []metadata.LocalPackage{{Package: metadata.Package{Id: "remaining", Version: "1.0.0"}}}
	uninstalledPkgs := []metadata.LocalPackage{{Package: metadata.Package{Id: "simplicity-sdk", Version: "2024.12.1", PackageType: metadata.PackageTypeSdk}}}
	mockUtilAPI.EXPECT().ReadLocals().Times(1).Return(localPkgsAfter, nil)

	core := &Core{
		util: mockUtilAPI,
		syncToolsFn: func(addedPkgs []metadata.LocalPackage, removedPkgs []metadata.LocalPackage) (metadata.ToolsPackagesMap, error) {
			assert.Nil(t, addedPkgs)
			assert.Equal(t, uninstalledPkgs, removedPkgs)
			return metadata.ToolsPackagesMap{}, nil
		},
		syncSDKsFn: func(pkgs []metadata.LocalPackage, sdkRootID string) ([]metadata.SiSDK, error) {
			assert.Equal(t, SimplicitySDKRootID, sdkRootID)
			assert.Equal(t, localPkgsAfter, pkgs)
			return []metadata.SiSDK{}, nil
		},
	}

	err := core.uninstallUpdateFiles(uninstalledPkgs, localPkgsAfter)

	require.NoError(t, err)
}

func sdkPackageIDs(pkgs []metadata.SDKPackage) []string {
	ids := make([]string, 0, len(pkgs))
	for _, pkg := range pkgs {
		ids = append(ids, pkg.Id)
	}
	return ids
}

func TestCreateSiSDKs_ReleaseStreamGrouping(t *testing.T) {
	tests := []struct {
		name          string
		pkgs          []metadata.SDKPackage
		wantIDs       []string
		wantExtByID   map[string][]string
		wantLabelByID map[string]string
	}{
		{
			name: "stream root and extension group by stream id",
			pkgs: []metadata.SDKPackage{
				{
					Id:          "simplicity-sdk",
					Version:     "2026.6.1",
					PackageType: metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{
						metadata.ReleaseStreamKey: "2026-12",
					},
				},
				{
					Id:      "aiml",
					Version: "3.0.1",
					SltPropertyMap: map[string]string{
						metadata.ReleaseStreamKey: "2026-12",
					},
				},
			},
			wantIDs:       []string{"2026-12"},
			wantExtByID:   map[string][]string{"2026-12": {"simplicity-sdk", "aiml"}},
			wantLabelByID: map[string]string{"2026-12": "Simplicity SDK 2026.6.1"},
		},
		{
			name: "releaseStream wins over LTS tags on the same package",
			pkgs: []metadata.SDKPackage{
				{
					Id:          "simplicity-sdk",
					Version:     "2026.6.1",
					PackageType: metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{
						metadata.ReleaseStreamKey: "2026-12",
						metadata.SDKLtsTagKey:     "2026.6.1",
						metadata.SDKLtsTagsKey:    "['2026.6.1','2025.12.2']",
					},
				},
				{
					Id:      "aiml",
					Version: "3.0.1",
					SltPropertyMap: map[string]string{
						metadata.ReleaseStreamKey: "2026-12",
						metadata.SDKLtsTagsKey:    "['2026.6.1','2025.12.2']",
					},
				},
			},
			wantIDs:     []string{"2026-12"},
			wantExtByID: map[string][]string{"2026-12": {"simplicity-sdk", "aiml"}},
		},
		{
			name: "LTS-only extension does not join a stream-keyed group",
			pkgs: []metadata.SDKPackage{
				{
					Id:          "simplicity-sdk",
					Version:     "2026.6.1",
					PackageType: metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{
						metadata.ReleaseStreamKey: "2026-12",
						metadata.SDKLtsTagKey:     "2026.6.1",
					},
				},
				{
					Id:      "aiml",
					Version: "2.0.0",
					SltPropertyMap: map[string]string{
						metadata.SDKLtsTagKey: "2026.6.1",
					},
				},
			},
			wantIDs:     []string{"2026-12"},
			wantExtByID: map[string][]string{"2026-12": {"simplicity-sdk"}},
		},
		{
			name: "LTS and stream groups coexist",
			pkgs: []metadata.SDKPackage{
				{
					Id:             "simplicity-sdk",
					Version:        "2025.12.2",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2025.12.2"},
				},
				{
					Id:             "simplicity-sdk",
					Version:        "2026.6.1",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"},
				},
				{
					Id:             "sidewalk",
					Version:        "1.0.0",
					SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2025.12.2"},
				},
				{
					Id:             "aiml",
					Version:        "3.0.1",
					SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"},
				},
			},
			wantIDs: []string{"2025.12.2", "2026-12"},
			wantExtByID: map[string][]string{
				"2025.12.2": {"simplicity-sdk", "sidewalk"},
				"2026-12":   {"simplicity-sdk", "aiml"},
			},
		},
		{
			name: "two stream roots with the same stream collapse to one group",
			pkgs: []metadata.SDKPackage{
				{
					Id:             "simplicity-sdk",
					Version:        "2026.6.1",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"},
				},
				{
					Id:             "simplicity-sdk",
					Version:        "2026.6.2",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"},
				},
			},
			wantIDs:     []string{"2026-12"},
			wantExtByID: map[string][]string{"2026-12": {"simplicity-sdk", "simplicity-sdk"}},
		},
		{
			name: "whitespace releaseStream falls back to LTS grouping",
			pkgs: []metadata.SDKPackage{
				{
					Id:          "simplicity-sdk",
					Version:     "2025.12.2",
					PackageType: metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{
						metadata.ReleaseStreamKey: "  ",
						metadata.SDKLtsTagKey:     "2025.12.2",
					},
				},
			},
			wantIDs:     []string{"2025.12.2"},
			wantExtByID: map[string][]string{"2025.12.2": {"simplicity-sdk"}},
		},
		{
			name: "stream-only root without LTS tags still creates a group",
			pkgs: []metadata.SDKPackage{
				{
					Id:             "simplicity-sdk",
					Version:        "2026.6.1",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"},
				},
			},
			wantIDs:     []string{"2026-12"},
			wantExtByID: map[string][]string{"2026-12": {"simplicity-sdk"}},
		},
		{
			name: "two LTS roots with the same group id append both",
			pkgs: []metadata.SDKPackage{
				{
					Id:             "simplicity-sdk",
					Version:        "2025.12.2",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2025.12.2"},
				},
				{
					Id:             "simplicity-sdk",
					Version:        "2025.12.2",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2025.12.2"},
				},
			},
			wantIDs:     []string{"2025.12.2"},
			wantExtByID: map[string][]string{"2025.12.2": {"simplicity-sdk", "simplicity-sdk"}},
		},
		{
			name: "extension before stream root is attached as orphan",
			pkgs: []metadata.SDKPackage{
				{
					Id:             "aiml",
					Version:        "3.0.1",
					SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"},
				},
				{
					Id:             "simplicity-sdk",
					Version:        "2026.6.1",
					PackageType:    metadata.PackageTypeSdk,
					SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"},
				},
			},
			wantIDs:     []string{"2026-12"},
			wantExtByID: map[string][]string{"2026-12": {"simplicity-sdk", "aiml"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			siSDKs := CreateSiSDKs(tt.pkgs, SimplicitySDKRootID)
			sort.Slice(siSDKs, func(i, j int) bool {
				return siSDKs[i].Id < siSDKs[j].Id
			})
			gotIDs := make([]string, 0, len(siSDKs))
			for _, sdk := range siSDKs {
				gotIDs = append(gotIDs, sdk.Id)
			}
			assert.Equal(t, tt.wantIDs, gotIDs)
			for _, sdk := range siSDKs {
				assert.ElementsMatch(t, tt.wantExtByID[sdk.Id], sdkPackageIDs(sdk.Extensions), "extensions for %s", sdk.Id)
				if tt.wantLabelByID != nil {
					if want, ok := tt.wantLabelByID[sdk.Id]; ok {
						assert.Equal(t, want, sdk.Label)
					}
				}
			}
		})
	}
}

func TestSyncSDKsEntryPoint(t *testing.T) {
	tests := []struct {
		name       string
		lockErr    error
		wantErr    string
		wantUnlock bool
	}{
		{
			name:    "lock error",
			lockErr: errors.New("lock failure"),
			wantErr: "SyncSDKs: core lock error: lock failure",
		},
		{
			name:       "success unlocks core",
			wantUnlock: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			tempDir := slttestlib.TempDir(t)
			mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
			unlocked := false

			if tt.lockErr == nil {
				mockUtilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(filepath.Join(tempDir, "slt"))
			}

			core := &Core{
				system:       util.NewSystemAPI(),
				util:         mockUtilAPI,
				progressInfo: &metadata.ProgressInfo{},
				lockCoreFn: func() (func(), error) {
					if tt.lockErr != nil {
						return nil, tt.lockErr
					}
					return func() { unlocked = true }, nil
				},
			}

			siSDKs, err := core.SyncSDKs([]metadata.LocalPackage{}, SimplicitySDKRootID)

			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
				assert.Nil(t, siSDKs)
			} else {
				require.NoError(t, err)
				assert.Empty(t, siSDKs)
			}
			assert.Equal(t, tt.wantUnlock, unlocked)
		})
	}
}

func TestGetSDKsReadLocalsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().ReadLocals().Return(nil, errors.New("read failure"))

	core := &Core{util: mockUtilAPI}
	siSDKs, err := core.GetSDKs(nil, SimplicitySDKRootID)

	assert.Nil(t, siSDKs)
	assert.EqualError(t, err, "GetSDKs: failed to read local packages: read failure")
}

func TestSDKGroupingHelperEdgeCases(t *testing.T) {
	t.Run("group keys", func(t *testing.T) {
		tests := []struct {
			name       string
			properties map[string]string
			want       []string
		}{
			{name: "nil properties", properties: nil, want: nil},
			{name: "no grouping properties", properties: map[string]string{}, want: nil},
			{name: "empty LTS array", properties: map[string]string{metadata.SDKLtsTagsKey: "[]"}, want: []string{}},
			{name: "trimmed stream", properties: map[string]string{metadata.ReleaseStreamKey: " 2027-06 "}, want: []string{"2027-06"}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.Equal(t, tt.want, siSDKGroupKeys(tt.properties))
			})
		}
	})

	t.Run("group id stream without supplied keys", func(t *testing.T) {
		pkg := metadata.SDKPackage{
			Version:        "2026.12.0",
			SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: " 2027-06 "},
		}
		assert.Equal(t, "2027-06", siSDKGroupID(pkg, nil))
	})

	t.Run("array parser", func(t *testing.T) {
		tests := []struct {
			name  string
			value string
			want  []string
		}{
			{name: "empty", value: "", want: []string{}},
			{name: "brackets with whitespace", value: "[ ]", want: []string{}},
			{name: "invalid format", value: "not-an-array", want: []string{}},
			{name: "multiple values", value: "['one', 'two']", want: []string{"one", "two"}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.Equal(t, tt.want, parseSDKArrayString(tt.value))
			})
		}
	})
}
