/*******************************************************************************
 * @file
 * @brief Tests validation of locked dependencies against recipe versions and prerelease requirements.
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

//Package commands implementation
package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockAssets "slt/slt_libs/mocks/assets"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func TestRecipeLockValidation(t *testing.T) {
	tests := []struct {
		name                string
		userPkgs            []metadata.RecipePackage
		lockPkgs            []metadata.RecipePackage
		resolvedDeps        []metadata.Dependency
		providerErr         error
		expectProviderCalls int
		expectErr           bool
	}{
		{
			name: "passes exact direct version without resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.3", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.3", false),
			},
			expectProviderCalls: 0,
		},
		{
			name: "fails when direct recipe package is missing in lock without resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.3", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgB", "1.2.3", false),
			},
			expectProviderCalls: 0,
			expectErr:           true,
		},
		{
			name: "fails when exact direct recipe version differs from lock without resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.3", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.4", false),
			},
			expectProviderCalls: 0,
			expectErr:           true,
		},
		{
			name: "passes direct range match without resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", ">=1.0.0 <2.0.0", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.5.0", false),
			},
			expectProviderCalls: 0,
		},
		{
			name: "passes open tilde without resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "9.9.9", false),
			},
			expectProviderCalls: 0,
		},
		{
			name: "passes transitive lock package justified by resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.4.1", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("pkgA", "~", false),
				testDependency("pkgB", ">=2.0.0 <3.0.0", false),
			},
			expectProviderCalls: 1,
		},
		{
			name: "fails when transitive lock package is not justified by resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.4.1", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("pkgA", "~", false),
			},
			expectProviderCalls: 1,
			expectErr:           true,
		},
		{
			name: "fails when transitive lock package violates resolved range",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "3.1.0", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("pkgA", "~", false),
				testDependency("pkgB", ">=2.0.0 <3.0.0", false),
			},
			expectProviderCalls: 1,
			expectErr:           true,
		},
		{
			name: "calls resolved deps provider only once for multiple transitive lock packages",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.4.1", false),
				testRecipePkg("pkgC", "5.0.0", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("pkgA", "~", false),
				testDependency("pkgB", ">=2.0.0 <3.0.0", false),
				testDependency("pkgC", "~", false),
			},
			expectProviderCalls: 1,
		},
		{
			name: "propagates resolved deps provider error when phase 2 is needed",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.4.1", false),
			},
			providerErr:         errors.New("dependency resolution failed"),
			expectProviderCalls: 1,
			expectErr:           true,
		},
		{
			name: "passes when one of multiple same-id lock entries satisfies exact direct requirement",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("java21", "21.0.5", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("java21", "21.0.5", false),
				testRecipePkg("java21", "21.0.6", false),
			},
			expectProviderCalls: 0,
		},
		{
			name: "passes prerelease requirement for direct recipe without resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.3-beta.1", true),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.3-beta.1", false),
			},
			expectProviderCalls: 0,
		},
		{
			name: "fails when direct requirement does not allow prerelease",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~1.2.3", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.4-beta.1", false),
			},
			expectProviderCalls: 0,
			expectErr:           true,
		},
		{
			name: "fails when transitive prerelease is not allowed by resolved deps",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.4.1-beta.1", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("pkgA", "~", false),
				testDependency("pkgB", ">=2.0.0 <3.0.0", false),
			},
			expectProviderCalls: 1,
			expectErr:           true,
		},
		//manually added tests
		{
			name:                "passes when both recipe and lock are empty",
			expectProviderCalls: 0,
		},
		{
			name:                "passes id-only direct requirement with any locked version",
			userPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "", false)},
			lockPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "42.7.9", false)},
			expectProviderCalls: 0,
		},
		{
			name:                "passes pinned tilde direct requirement",
			userPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "~1.2.3", false)},
			lockPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "1.2.9", false)},
			expectProviderCalls: 0,
		},
		{
			name:                "fails pinned tilde direct requirement outside compatible range",
			userPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "~1.2.3", false)},
			lockPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "1.3.0", false)},
			expectProviderCalls: 0,
			expectErr:           true,
		},
		{
			name:     "passes when all same-id direct lock entries satisfy requirement",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", ">=1.0.0 <2.0.0", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.0", false),
				testRecipePkg("pkgA", "1.8.0", false),
			},
			expectProviderCalls: 0,
		},
		{
			name: "validates direct packages independent of order",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.3", false),
				testRecipePkg("pkgB", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgB", "9.9.9", false),
				testRecipePkg("pkgA", "1.2.3", false),
			},
			expectProviderCalls: 0,
		},
		{
			name:     "does not call provider when phase 1 fails even if provider would fail",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", "1.2.3", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.2.4", false),
				testRecipePkg("pkgB", "2.0.0", false),
			},
			providerErr:         errors.New("must not be called"),
			expectProviderCalls: 0,
			expectErr:           true,
		},
		{
			name:     "fails with nil provider when phase 2 is needed",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", "~", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.0.0", false),
			},
			expectProviderCalls: 0,
			expectErr:           true,
		},
		{
			name:     "passes transitive dependency with no version requirement",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", "~", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "99.88.77", false),
			},
			resolvedDeps:        []metadata.Dependency{testDependency("pkgB", "", false)},
			expectProviderCalls: 1,
		},
		{
			name:     "passes transitive dependency with exact version",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", "~", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.4.1", false),
			},
			resolvedDeps:        []metadata.Dependency{testDependency("pkgB", "2.4.1", false)},
			expectProviderCalls: 1,
		},
		{
			name: "passes transitive exact prerelease when only prerelease suffix differs",
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("netstack_silabs_lwip", "1.2.0-alpha.2", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("netstack_silabs_lwip", "1.2.0-alpha.9", false),
			},
			expectProviderCalls: 1,
		},
		{
			name:     "fails transitive dependency with different exact version",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", "~", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.4.2", false),
			},
			resolvedDeps:        []metadata.Dependency{testDependency("pkgB", "2.4.1", false)},
			expectProviderCalls: 1,
			expectErr:           true,
		},
		{
			name: "fails transitive exact prerelease when base release differs",
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("netstack_silabs_lwip", "1.2.0-alpha.2", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("netstack_silabs_lwip", "1.2.1-alpha.9", false),
			},
			expectProviderCalls: 1,
			expectErr:           true,
		},
		{
			name:     "passes when all same-id transitive lock entries satisfy requirement",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", "~", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.1.0", false),
				testRecipePkg("pkgB", "2.9.0", false),
			},
			resolvedDeps:        []metadata.Dependency{testDependency("pkgB", ">=2.0.0 <3.0.0", false)},
			expectProviderCalls: 1,
		},
		{
			name:     "fails when one same-id transitive lock entry violates requirement",
			userPkgs: []metadata.RecipePackage{testRecipePkg("pkgA", "~", false)},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("pkgB", "2.1.0", false),
				testRecipePkg("pkgB", "3.0.0", false),
			},
			resolvedDeps:        []metadata.Dependency{testDependency("pkgB", ">=2.0.0 <3.0.0", false)},
			expectProviderCalls: 1,
			expectErr:           true,
		},
		{
			name:                "fails when direct requirement requires prerelease but lock is stable",
			userPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "1.2.3-beta.1", true)},
			lockPkgs:            []metadata.RecipePackage{testRecipePkg("pkgA", "1.2.3", false)},
			expectProviderCalls: 0,
			expectErr:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			callCount := 0
			provider := func() ([]metadata.Dependency, error) {
				callCount++
				if tt.providerErr != nil {
					return nil, tt.providerErr
				}
				return tt.resolvedDeps, nil
			}

			var providerFn recipeLockResolvedDepsProvider = provider
			if tt.name == "fails with nil provider when phase 2 is needed" {
				providerFn = nil
			}

			err := recipeLockValidation(
				&metadata.Recipe{Packages: tt.userPkgs},
				&metadata.Recipe{Packages: tt.lockPkgs},
				providerFn,
			)

			require.Equal(t, tt.expectProviderCalls, callCount)
			if tt.expectErr {
				require.Error(t, err)
				if tt.name == "propagates resolved deps provider error when phase 2 is needed" {
					require.Contains(t, err.Error(), "recipe lock validation: resolve recipe dependencies")
				}
				if tt.name == "fails with nil provider when phase 2 is needed" {
					require.Contains(t, err.Error(), "resolved dependency provider is nil")
				}
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestRequirementRequiresPrerelease(t *testing.T) {
	tests := []struct {
		name        string
		requirement string
		want        bool
	}{
		{name: "bare tilde allows prerelease", requirement: "~", want: true},
		{name: "exact prerelease", requirement: "1.2.3-beta.1", want: true},
		{name: "comparison prerelease", requirement: ">=1.2.3-beta <2.0.0", want: true},
		{name: "tilde prerelease", requirement: "~1.2.3-beta.1", want: true},
		{name: "hyphen range is not prerelease", requirement: "1.2.3 - 2.0.0", want: false},
		{name: "build metadata is not prerelease", requirement: "1.2.3+build.5", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, requirementRequiresPrerelease(tt.requirement))
		})
	}
}

func TestVersionHasPrerelease(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    bool
	}{
		{name: "plain release", version: "1.2.3", want: false},
		{name: "prerelease", version: "1.2.3-beta.1", want: true},
		{name: "build metadata only", version: "1.2.3+build-5", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, versionHasPrerelease(tt.version))
		})
	}
}

func TestRecipeValidationDepsProvider(t *testing.T) {
	t.Run("calls dependency resolution once and caches flattened deps", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
		assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return(pkgTypesFilename, nil)

		conanAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
		conanAPIMock.EXPECT().GetDependencies(gomock.Any()).Times(1).DoAndReturn(
			func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
				require.NotNil(t, params)
				require.Equal(t, []string{"pkgA"}, lockTestRecipeIDs(params.RecipePkgs))
				return []metadata.Dependency{
					{
						Id:            "pkgA",
						Version:       "1.0.0",
						InstallerType: metadata.ConanEngine,
						CrossBoundary: []metadata.Dependency{
							{Id: "slc_cli", Version: "~"},
						},
					},
				}, nil
			},
		)

		archiveAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
		archiveAPIMock.EXPECT().GetDependencies(gomock.Any()).Times(1).DoAndReturn(
			func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
				require.NotNil(t, params)
				require.Equal(t, []string{"slc_cli"}, lockTestRecipeIDs(params.RecipePkgs))
				require.Equal(t, "~", params.RecipePkgs[0].Version)
				require.Equal(t, metadata.ArchiveEngine, params.RecipePkgs[0].InstallerType)
				return nil, nil
			},
		)

		engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
		engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Times(1).Return(
			[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPIMock}}, nil,
		)
		engineManagerMock.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).Times(1).Return(
			[]enginesapi.EngineInfo{{Name: metadata.ArchiveEngine, API: archiveAPIMock}}, nil,
		)

		core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, util.NewUtilAPI(), nil)

		provider := core.recipeValidationDepsProvider(&preparedInstallRecipe{
			manifest: []metadata.Package{
				{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ConanEngine},
			},
			pkgsByEngine: pkgsByEngineMap{
				metadata.ConanEngine: {
					testRecipePkg("pkgA", "~", false),
				},
			},
			userRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					testRecipePkg("pkgA", "~", false),
				},
			},
		}, nil)

		deps1, err := provider()
		require.NoError(t, err)
		deps2, err := provider()
		require.NoError(t, err)

		require.Equal(t, []string{"pkgA", "slc_cli"}, lockTestDependencyIDs(deps1))
		require.Equal(t, []string{"pkgA", "slc_cli"}, lockTestDependencyIDs(deps2))
		require.Equal(t, "~", findDependencyByID(deps1, "slc_cli").Version)

		deps1[0].Id = "changed"
		deps3, err := provider()
		require.NoError(t, err)
		require.Equal(t, []string{"pkgA", "slc_cli"}, lockTestDependencyIDs(deps3))
	})

	t.Run("caches dependency resolution error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
		assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return("", errors.New("pkg types failed"))

		core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, util.NewUtilAPI(), nil)

		provider := core.recipeValidationDepsProvider(&preparedInstallRecipe{
			userRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					testRecipePkg("pkgA", "~", false),
				},
			},
		}, nil)

		deps1, err1 := provider()
		require.Error(t, err1)
		require.Contains(t, err1.Error(), "pkg types failed")
		require.Nil(t, deps1)

		deps2, err2 := provider()
		require.Error(t, err2)
		require.Contains(t, err2.Error(), "pkg types failed")
		require.Nil(t, deps2)
	})
}

func testRecipePkg(id, version string, prerelease bool) metadata.RecipePackage {
	return metadata.RecipePackage{
		Id:         id,
		Version:    version,
		PreRelease: prerelease,
	}
}

func lockTestRecipeIDs(pkgs []metadata.RecipePackage) []string {
	ids := make([]string, 0, len(pkgs))
	for _, pkg := range pkgs {
		ids = append(ids, pkg.Id)
	}
	slices.Sort(ids)
	return ids
}

func lockTestDependencyIDs(deps []metadata.Dependency) []string {
	ids := make([]string, 0, len(deps))
	for _, dep := range deps {
		ids = append(ids, dep.Id)
	}
	slices.Sort(ids)
	return ids
}

func findDependencyByID(deps []metadata.Dependency, id string) metadata.Dependency {
	for _, dep := range deps {
		if dep.Id == id {
			return dep
		}
	}
	return metadata.Dependency{}
}

func testDependency(id, version string, prerelease bool) metadata.Dependency {
	return metadata.Dependency{
		Id:      id,
		Version: version,
		LocalPackage: &metadata.LocalPackage{
			Package: metadata.Package{
				Id:      id,
				Version: version,
			},
		},
	}
}

func TestRecipeLockValidation_PrereleaseAllowanceAcceptsStableOrPrereleaseLock(t *testing.T) {
	tests := []struct {
		name         string
		userPkgs     []metadata.RecipePackage
		lockPkgs     []metadata.RecipePackage
		resolvedDeps []metadata.Dependency
	}{
		{
			name: "direct range with prerelease allowance accepts prerelease lock version",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("aiml", ">=3.0.0 <3.0.1", true),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("aiml", "3.0.0-rc.5", false),
			},
		},
		{
			name: "direct exact version with prerelease allowance accepts stable lock version",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("platform", "6.0.3", true),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("platform", "6.0.3", false),
			},
		},
		{
			name: "transitive range with prerelease allowance accepts prerelease lock version",
			userPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "~", false),
			},
			lockPkgs: []metadata.RecipePackage{
				testRecipePkg("pkgA", "1.0.0", false),
				testRecipePkg("aiml", "3.0.0-rc.5", false),
			},
			resolvedDeps: []metadata.Dependency{
				testDependency("aiml", ">=3.0.0 <3.0.1-0", false),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			providerCalls := 0
			err := recipeLockValidation(
				&metadata.Recipe{Packages: tt.userPkgs},
				&metadata.Recipe{Packages: tt.lockPkgs},
				func() ([]metadata.Dependency, error) {
					providerCalls++
					return tt.resolvedDeps, nil
				},
			)

			require.NoError(t, err)
			if len(tt.resolvedDeps) == 0 {
				require.Equal(t, 0, providerCalls)
				return
			}
			require.Equal(t, 1, providerCalls)
		})
	}
}

func TestLockValidate(t *testing.T) {
	tests := []struct {
		name              string
		setup             func(t *testing.T, root string) string
		validateFn        func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe, _ recipeLockResolvedDepsProvider) error
		expectErrContains []string
		expectValidateIDs []string
	}{
		{
			name: "returns error for non recipe file",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "input.txt")
				require.NoError(t, os.WriteFile(path, []byte("test"), 0o644))
				return path
			},
			expectErrContains: []string{"must have .slt extension"},
		},
		{
			name: "skips recipe file without sibling lock",
			setup: func(t *testing.T, root string) string {
				recipePath := filepath.Join(root, "pkg.slt")
				writeLockValidateRecipe(t, recipePath, "goodpkg")
				return recipePath
			},
		},
		{
			name: "validates recipe file with sibling lock",
			setup: func(t *testing.T, root string) string {
				recipePath := filepath.Join(root, "pkg.slt")
				lockPath := filepath.Join(root, "pkg.lock")
				writeLockValidateRecipe(t, recipePath, "goodpkg")
				writeLockValidateLock(t, lockPath, "goodpkg")
				return recipePath
			},
			expectValidateIDs: []string{"goodpkg"},
		},
		{
			name: "recursively validates sibling pairs and combines errors",
			setup: func(t *testing.T, root string) string {
				writeLockValidateRecipe(t, filepath.Join(root, "a.slt"), "goodpkg")
				writeLockValidateLock(t, filepath.Join(root, "a.lock"), "goodpkg")
				writeLockValidateRecipe(t, filepath.Join(root, "b.slt"), "skippedpkg")
				subdir := filepath.Join(root, "nested")
				writeLockValidateRecipe(t, filepath.Join(subdir, "c.slt"), "badpkg")
				writeLockValidateLock(t, filepath.Join(subdir, "c.lock"), "badpkg")
				return root
			},
			validateFn: func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe, _ recipeLockResolvedDepsProvider) error {
				if userRecipe.Packages[0].Id == "badpkg" {
					return errors.New("validation failed")
				}
				require.Equal(t, userRecipe.Packages[0].Id, lockRecipe.Packages[0].Id)
				return nil
			},
			expectErrContains: []string{"c.slt", "validation failed"},
			expectValidateIDs: []string{"goodpkg", "badpkg"},
		},
		{
			name: "returns error for missing path",
			setup: func(t *testing.T, root string) string {
				return filepath.Join(root, "missing")
			},
			expectErrContains: []string{"stat path"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := slttestlib.TempDir(t)
			targetPath := tt.setup(t, root)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(
				[]enginesapi.EngineInfo{{Name: metadata.ConanEngine}}, nil,
			)

			core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, util.NewUtilAPI(), nil)
			core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
				return []metadata.Package{}, nil
			}

			validatedIDs := make([]string, 0)
			core.recipeLockValidationFn = func(userRecipe *metadata.Recipe, lockRecipe *metadata.Recipe,
				provider recipeLockResolvedDepsProvider) error {
				validatedIDs = append(validatedIDs, userRecipe.Packages[0].Id)
				if tt.validateFn != nil {
					return tt.validateFn(userRecipe, lockRecipe, provider)
				}
				return nil
			}

			err := core.LockValidate(targetPath)
			if len(tt.expectErrContains) > 0 {
				require.Error(t, err)
				for _, msg := range tt.expectErrContains {
					require.Contains(t, err.Error(), msg)
				}
			} else {
				require.NoError(t, err)
			}
			require.ElementsMatch(t, tt.expectValidateIDs, validatedIDs)
		})
	}
}

func writeLockValidateRecipe(t *testing.T, path string, pkgID string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	content := fmt.Sprintf(`version = "0"

[dependency]
%s = {version = "1.0.0", installer = "conan"}
`, pkgID)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func writeLockValidateLock(t *testing.T, path string, pkgID string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	content := fmt.Sprintf(`version = "0"

[dependency]
%s = [{version = "1.0.0", installer = "conan"}]
`, pkgID)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestRecipeLockValidation_DirectSameIDMultipleRequirements(t *testing.T) {
	err := recipeLockValidation(
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("java21", "21.0.5", false),
			testRecipePkg("java21", "21.0.6", false),
		}},
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("java21", "21.0.5", false),
			testRecipePkg("java21", "21.0.6", false),
		}},
		func() ([]metadata.Dependency, error) {
			return nil, nil
		},
	)

	require.NoError(t, err)
}

func TestRecipeLockValidation_DirectExactRequirementMatchesOneOfMultipleLockEntries(t *testing.T) {
	err := recipeLockValidation(
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("java21", "21.0.5", false),
		}},
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("java21", "21.0.5", false),
			testRecipePkg("java21", "21.0.6", false),
		}},
		func() ([]metadata.Dependency, error) {
			return nil, nil
		},
	)

	require.NoError(t, err)
}

func TestLockValidateHelperCoverage(t *testing.T) {
	t.Run("rewrite tilde for prerelease", func(t *testing.T) {
		tests := []struct {
			name string
			in   string
			want string
		}{
			{name: "plain tilde expands to floored comparison range", in: "~1.2.3", want: ">=1.2.3-0 <1.3.0.0-0"},
			{name: "tilde prerelease stays unchanged", in: "~1.2.3-beta.1", want: "~1.2.3-beta.1"},
			{name: "bare tilde stays unchanged", in: "~", want: "~"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				require.Equal(t, tt.want, rewriteTildeRequirementForPrerelease(tt.in))
			})
		}
	})

	t.Run("rewrite comparison preserves unsupported operators", func(t *testing.T) {
		require.Equal(t, "<=1.2.3", rewriteComparisonRequirementForPrerelease("<=1.2.3"))
		require.Equal(t, ">1.2.3", rewriteComparisonRequirementForPrerelease(">1.2.3"))
		require.Equal(t, "", rewriteComparisonRequirementForPrerelease(""))
	})

	t.Run("convert plain version to prerelease range", func(t *testing.T) {
		tests := []struct {
			name   string
			in     string
			want   string
			wantOK bool
		}{
			{name: "major only", in: "5", want: ">=5-0 <6-0", wantOK: true},
			{name: "major minor", in: "5.1", want: ">=5.1-0 <5.2-0", wantOK: true},
			{name: "major minor patch", in: "5.1.2", want: ">=5.1.2-0 <5.1.3-0", wantOK: true},
			{name: "too many segments", in: "1.2.3.4", want: "", wantOK: false},
			{name: "non numeric", in: "abc", want: "", wantOK: false},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, ok := convertPlainVersionToPrereleaseRange(tt.in)
				require.Equal(t, tt.wantOK, ok)
				require.Equal(t, tt.want, got)
			})
		}
	})

	t.Run("resolved dependency constraints formats empty version", func(t *testing.T) {
		got := resolvedDependencyConstraints([]metadata.Dependency{
			testDependency("pkgA", "", false),
			testDependency("pkgB", "1.2.3", false),
		})
		require.Equal(t, []string{"<any>", "1.2.3"}, got)
	})
}

func TestLockValidateAdditionalErrorPaths(t *testing.T) {
	t.Run("returns normalize path error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		utilMock := mock_util.NewMockUtilAPI(ctrl)
		utilMock.EXPECT().NormalizeAbsolutePath("bad").Return("", errors.New("normalize failed"))

		core := NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, nil)
		err := core.LockValidate("bad")
		require.Error(t, err)
		require.Contains(t, err.Error(), "normalize path")
		require.Contains(t, err.Error(), "normalize failed")
	})

	t.Run("returns manifest read error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		utilMock := mock_util.NewMockUtilAPI(ctrl)
		recipePath := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
		require.NoError(t, os.WriteFile(recipePath, []byte("version = \"0\"\n"), 0o644))
		utilMock.EXPECT().NormalizeAbsolutePath(recipePath).Return(recipePath, nil)

		core := NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, nil)
		core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
			return nil, errors.New("manifest failed")
		}

		err := core.LockValidate(recipePath)
		require.Error(t, err)
		require.Contains(t, err.Error(), "manifest failed")
	})

	t.Run("lock validate pair returns prepare remotes error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
		engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(
			[]enginesapi.EngineInfo{{Name: metadata.ConanEngine}}, nil,
		)

		utilMock := mock_util.NewMockUtilAPI(ctrl)
		utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
		utilMock.EXPECT().GetConfigVal("engines").Return("", errors.New("config failed"))

		root := slttestlib.TempDir(t)
		recipePath := filepath.Join(root, "pkg.slt")
		lockPath := filepath.Join(root, "pkg.lock")
		writeLockValidateRecipe(t, recipePath, "goodpkg")
		writeLockValidateLock(t, lockPath, "goodpkg")

		core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, utilMock, nil)
		err := core.lockValidatePair(recipePath, lockPath, []metadata.Package{})
		require.Error(t, err)
		// Engines config is required during recipe validation before prepareRemotes.
		require.Contains(t, err.Error(), "recipe is not valid")
		require.Contains(t, err.Error(), "config failed")
	})
}

func TestRecipeLockValidation_DirectExactPrereleaseVersionAllowsPrerelease(t *testing.T) {
	err := recipeLockValidation(
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("netstack_silabs_lwip", "1.2.0-alpha.2", false),
		}},
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("netstack_silabs_lwip", "1.2.0-alpha.2", false),
		}},
		func() ([]metadata.Dependency, error) {
			return nil, nil
		},
	)

	require.NoError(t, err)
}

func TestRecipeLockValidation_ResolvedBareTildeAllowsPrerelease(t *testing.T) {
	err := recipeLockValidation(
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("platform", "~1.0.0", false),
		}},
		&metadata.Recipe{Packages: []metadata.RecipePackage{
			testRecipePkg("platform", "1.0.0", false),
			testRecipePkg("slc-cli", "6.0.24-beta3", false),
		}},
		func() ([]metadata.Dependency, error) {
			return []metadata.Dependency{
				{
					Id:            "base_sdk",
					Version:       "2026.12.0",
					InstallerType: metadata.ConanEngine,
				},
				{
					Id:            "slc-cli",
					Version:       "~",
					InstallerType: metadata.ArchiveEngine,
				},
			}, nil
		},
	)

	require.NoError(t, err)
}

func TestRecipeLockValidation_LockAwarePhase2UsesLockedDirectRoots(t *testing.T) {
	tests := []struct {
		name            string
		resolvedVersion string
		wantErrContains string
	}{
		{
			name:            "passes historical slc-cli lock when locked direct version requires older python",
			resolvedVersion: "3.10.1",
		},
		{
			name:            "fails when locked direct version really requires different python",
			resolvedVersion: "3.10.3",
			wantErrContains: `package "python" version "3.10.1" does not satisfy resolved dependency requirements [3.10.3]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
			assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return(pkgTypesFilename, nil)

			archiveAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
			archiveAPIMock.EXPECT().GetDependencies(gomock.Any()).Times(1).DoAndReturn(
				func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
					require.NotNil(t, params)
					require.Len(t, params.RecipePkgs, 1)
					require.Equal(t, "slc-cli", params.RecipePkgs[0].Id)
					require.Equal(t, "6.0.20", params.RecipePkgs[0].Version)
					require.Equal(t, metadata.ArchiveEngine, params.RecipePkgs[0].InstallerType)
					return []metadata.Dependency{
						{
							Id:            "python",
							Version:       tt.resolvedVersion,
							InstallerType: metadata.ArchiveEngine,
							PackageType:   metadata.PackageTypeApack,
						},
					}, nil
				},
			)

			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).Times(1).Return(
				[]enginesapi.EngineInfo{{Name: metadata.ArchiveEngine, API: archiveAPIMock}}, nil,
			)

			core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, util.NewUtilAPI(), nil)
			recipeInputs := &preparedInstallRecipe{
				manifest: []metadata.Package{
					{
						Id:            "slc-cli",
						Version:       "6.0.20",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeTools,
					},
					{
						Id:            "python",
						Version:       "3.10.1",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeApack,
					},
					{
						Id:            "python",
						Version:       "3.10.3",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeApack,
					},
				},
				pkgsByEngine: pkgsByEngineMap{
					metadata.ArchiveEngine: {
						{
							Id:            "slc-cli",
							Version:       "~6.0.20",
							InstallerType: metadata.ArchiveEngine,
						},
					},
				},
				userRecipe: &metadata.Recipe{
					Packages: []metadata.RecipePackage{
						{
							Id:            "slc-cli",
							Version:       "~6.0.20",
							InstallerType: metadata.ArchiveEngine,
						},
					},
				},
			}
			lockRecipe := &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:            "slc-cli",
						Version:       "6.0.20",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeTools,
					},
					{
						Id:            "python",
						Version:       "3.10.1",
						InstallerType: metadata.ArchiveEngine,
						PackageType:   metadata.PackageTypeApack,
					},
				},
			}

			err := recipeLockValidation(
				recipeInputs.userRecipe,
				lockRecipe,
				core.recipeLockValidationDepsProvider(recipeInputs, lockRecipe, &enginesapi.EngineOptions{}),
			)

			if tt.wantErrContains != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tt.wantErrContains)
				return
			}

			require.NoError(t, err)
		})
	}
}
