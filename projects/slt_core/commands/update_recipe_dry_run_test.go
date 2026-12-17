/*******************************************************************************
 * @file
 * @brief Tests comparison of resolved recipe updates against installed packages without applying changes.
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

//Package commands unit tests
package commands

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func expectUpdateDryRunReadLocals(utilMock *mockUtil.MockUtilAPI, locals []metadata.LocalPackage, err error) *gomock.Call {
	return utilMock.EXPECT().ReadLocals().Return(locals, err)
}

func TestUpdateRecipeDryRunReturnsDiffAgainstInstalledAndDoesNotTouchLock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "stablepkg", Version: "2.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
  stablepkg = { version = "2.0.0", installer = "conan" }
`), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte("do-not-touch"), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
		{Id: "stablepkg", Version: "2.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "stablepkg/2.0.0@silabs/stable#same"},
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#new"},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	dryRunLocals := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id: "testpkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware,
				Reference: "testpkg/1.0.0@silabs/stable#old",
			},
		},
		{
			Package: metadata.Package{
				Id: "stablepkg", Version: "2.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware,
				Reference: "stablepkg/2.0.0@silabs/stable#same",
			},
		},
		{
			Package: metadata.Package{
				Id: "unrelated", Version: "9.9.9", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware,
				Reference: "unrelated/9.9.9@silabs/stable#x",
			},
		},
	}

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	expectUpdateDryRunReadLocals(utilMock, dryRunLocals, nil)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		switch key {
		case "engines":
			return "archive conan", nil
		case "checkCrossBoundary":
			return "true", nil
		default:
			return "", nil
		}
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	before, err := os.ReadFile(lockFile)
	require.NoError(t, err)

	res, err := core.UpdateRecipeDryRun(Args{
		metadata.ArgFileName: recipeFile,
		metadata.ArgForce:    true,
	})
	require.NoError(t, err)
	assert.Equal(t, "Package Changes:\n\ntestpkg 1.0.0 → 1.2.3\n\nUnchanged Packages:\n\nstablepkg 2.0.0", res)

	after, err := os.ReadFile(lockFile)
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after))
	assert.FileExists(t, lockFile)
}

func TestUpdateRecipeDryRunReturnsJSONDiff(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#rev123"},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	expectUpdateDryRunReadLocals(utilMock, []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id: "testpkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware,
				Reference: "testpkg/1.0.0@silabs/stable#old",
			},
		},
	}, nil)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		switch key {
		case "engines":
			return "archive conan", nil
		case "checkCrossBoundary":
			return "true", nil
		default:
			return "", nil
		}
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	res, err := core.UpdateRecipeDryRun(Args{
		metadata.ArgFileName:   recipeFile,
		metadata.ArgJsonOutput: true,
		metadata.ArgForce:      true,
	})
	require.NoError(t, err)
	assert.Contains(t, res, `"packageChanges"`)
	assert.Contains(t, res, `"id": "testpkg"`)
	assert.Contains(t, res, `"from": "1.0.0"`)
	assert.Contains(t, res, `"to": "1.2.3"`)
	assert.Contains(t, res, `"unchangedPackages": []`)
}

func TestUpdateRecipeDryRunForwardsCheckUpdates(t *testing.T) {
	tests := []struct {
		name               string
		args               Args
		wantCheckUpdates   bool
		expectOptionAbsent bool
	}{
		{
			name:             "forwards true to engine options",
			args:             Args{metadata.ArgCheckUpdates: true},
			wantCheckUpdates: true,
		},
		{
			name:               "forwards false without forcing true",
			args:               Args{metadata.ArgCheckUpdates: false},
			expectOptionAbsent: true,
		},
		{
			name:               "omitted checkUpdates does not force true",
			args:               Args{},
			expectOptionAbsent: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			manifestPkgs := []metadata.Package{
				{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
			}
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			require.NoError(t, os.WriteFile(recipeFile, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))

			assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
			assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
			engineAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
			var sawCheckUpdates bool
			var checkUpdatesPresent bool
			engineAPIMock.EXPECT().GetDependencies(gomock.Any()).DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
				if params != nil && params.EngineOps != nil && params.EngineOps.Options != nil {
					if v, ok := params.EngineOps.Options[enginesapi.EngineOptionsCheckUpdates].(bool); ok {
						checkUpdatesPresent = true
						sawCheckUpdates = v
					}
				}
				return []metadata.Dependency{
					{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#r"},
				}, nil
			})
			engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
				{Name: metadata.ConanEngine, API: engineAPIMock},
			}, nil)

			utilMock := mockUtil.NewMockUtilAPI(ctrl)
			expectLockPathUtilMocks(utilMock)
			expectUpdateDryRunReadLocals(utilMock, nil, nil)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
			utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
				switch key {
				case "engines":
					return "archive conan", nil
				case "checkCrossBoundary":
					return "true", nil
				default:
					return "", nil
				}
			})

			core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
			core.lockCoreFn = doLockCoreTest
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return manifestPkgs, nil
			}

			args := Args{metadata.ArgFileName: recipeFile, metadata.ArgForce: true}
			for k, v := range tt.args {
				args[k] = v
			}
			_, err := core.UpdateRecipeDryRun(args)
			require.NoError(t, err)
			if tt.expectOptionAbsent {
				assert.False(t, checkUpdatesPresent)
				return
			}
			assert.True(t, checkUpdatesPresent)
			assert.Equal(t, tt.wantCheckUpdates, sawCheckUpdates)
		})
	}
}

func TestUpdateRecipeDryRunRejectsLockFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	lockPath := filepath.Join(slttestlib.TempDir(t), "pkg.lock")
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	core := Core{util: mockUtilAPI}
	core.lockCoreFn = doLockCoreTest
	mockUtilAPI.EXPECT().NormalizeLockRecipePath(lockPath).Return(lockPath, nil)

	_, err := core.UpdateRecipeDryRun(Args{metadata.ArgFileName: lockPath})
	assert.ErrorContains(t, err, "recipe update does not accept a .lock file")
}

func TestUpdateRecipeDryRunMissingRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	recipePath := filepath.Join(slttestlib.TempDir(t), "missing.slt")
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	core := Core{util: mockUtilAPI}
	core.lockCoreFn = doLockCoreTest
	mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
	mockUtilAPI.EXPECT().FileExists(recipePath).Return(false)

	_, err := core.UpdateRecipeDryRun(Args{metadata.ArgFileName: recipePath})
	assert.ErrorContains(t, err, "recipe file does not exist")
}

func TestUpdateRecipeDryRunRequiresFileName(t *testing.T) {
	core := Core{}
	core.lockCoreFn = doLockCoreTest
	_, err := core.UpdateRecipeDryRun(Args{})
	assert.EqualError(t, err, "recipe file path is required")
}

func TestBuildInstalledBaselineForResolved(t *testing.T) {
	resolved := []metadata.RecipePackage{
		{Id: "a", Version: "2.0.0", InstallerType: metadata.ConanEngine},
		{Id: "b", Version: "3.0.0", InstallerType: metadata.ArchiveEngine},
		{Id: "c", Version: "1.0.0", InstallerType: metadata.ConanEngine},
	}
	installed := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "a", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "a/1.0.0@x"}},
		{Package: metadata.Package{Id: "b", Version: "2.5.0", InstallerType: metadata.ArchiveEngine, Reference: "ignored"}},
		{Package: metadata.Package{Id: "unrelated", Version: "9.0.0", InstallerType: metadata.ConanEngine}},
	}

	got := buildInstalledBaselineForResolved(resolved, installed)
	require.Len(t, got, 2)
	assert.Equal(t, "a", got[0].Id)
	assert.Equal(t, "1.0.0", got[0].Version)
	assert.Equal(t, "a/1.0.0@x", got[0].Reference)
	assert.Equal(t, "b", got[1].Id)
	assert.Equal(t, "2.5.0", got[1].Version)
	assert.Equal(t, "", got[1].Reference)
}

func TestUpdateRecipeDryRunEmptyChangeStillStructured(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}
	recipeFile := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Times(2).Return([]metadata.Dependency{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#same"},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	expectUpdateDryRunReadLocals(utilMock, []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware,
				Reference: "testpkg/1.2.3@silabs/stable#same",
			},
		},
	}, nil).Times(2)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		switch key {
		case "engines":
			return "archive conan", nil
		case "checkCrossBoundary":
			return "true", nil
		default:
			return "", nil
		}
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	textOut, err := core.UpdateRecipeDryRun(Args{metadata.ArgFileName: recipeFile, metadata.ArgForce: true})
	require.NoError(t, err)
	assert.Equal(t, "Package Changes:\n\nnone\n\nUnchanged Packages:\n\ntestpkg 1.2.3", textOut)

	jsonOut, err := core.UpdateRecipeDryRun(Args{
		metadata.ArgFileName:   recipeFile,
		metadata.ArgJsonOutput: true,
		metadata.ArgForce:      true,
	})
	require.NoError(t, err)
	assert.Contains(t, jsonOut, `"packageChanges": []`)
	assert.Contains(t, jsonOut, `"unchangedPackages"`)
	assert.Contains(t, jsonOut, `"id": "testpkg"`)
	assert.Contains(t, jsonOut, `"version": "1.2.3"`)
}

func TestUpdateRecipeDryRunReadLocalsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}
	recipeFile := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#r"},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	expectUpdateDryRunReadLocals(utilMock, nil, errors.New("local read failed"))
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		switch key {
		case "engines":
			return "archive conan", nil
		case "checkCrossBoundary":
			return "true", nil
		default:
			return "", nil
		}
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	_, err := core.UpdateRecipeDryRun(Args{metadata.ArgFileName: recipeFile, metadata.ArgForce: true})
	assert.ErrorContains(t, err, "read local packages")
	assert.ErrorContains(t, err, "local read failed")
}

func TestUpdateRecipeDryRunUsesLocalJsonForBaseline(t *testing.T) {
	// Resolved graph can include archive transitives; baseline comes from local.json
	// (not per-engine GetInstalledPackages), so already-installed packages show unchanged.
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	manifestPkgs := []metadata.Package{
		{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeApack},
	}
	recipeFile := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  aiml = {version = ">=3.0.0 <3.0.1", installer = "conan"}
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	conanAPI := mockEnginesapi.NewMockEngineAPI(ctrl)

	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineManagerMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(filter string, _ []metadata.Package) ([]enginesapi.EngineInfo, error) {
			switch filter {
			case metadata.ConanEngine:
				return []enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPI}}, nil
			default:
				return nil, fmt.Errorf("unexpected engine %s", filter)
			}
		})

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	expectUpdateDryRunReadLocals(utilMock, []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id: "aiml", Version: "3.0.0-rc.5", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware,
				Reference: "aiml/3.0.0-rc.5@silabs/stable#old",
			},
		},
		{
			Package: metadata.Package{
				Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeApack,
			},
		},
	}, nil)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		switch key {
		case "engines":
			return "archive conan", nil
		case "checkCrossBoundary":
			return "true", nil
		default:
			return "", nil
		}
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}
	core.splitIntoDependentRefsFn = func(_ *installParams) (metadata.EnginesDepsMap, error) {
		return metadata.EnginesDepsMap{
			metadata.ConanEngine: {
				{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "aiml/3.0.0@silabs/stable#new"},
			},
			metadata.ArchiveEngine: {
				{Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeApack},
			},
		}, nil
	}

	res, err := core.UpdateRecipeDryRun(Args{metadata.ArgFileName: recipeFile, metadata.ArgForce: true})
	require.NoError(t, err)
	assert.Equal(t, "Package Changes:\n\naiml 3.0.0-rc.5 → 3.0.0\n\nUnchanged Packages:\n\nzap 2026.06.17", res)
}

func TestBuildUpdateDryRunBaselineResolvedAlreadyInstalled(t *testing.T) {
	// aiml alpha.6@silabs (no channel) may be newest by id, but resolution targets
	// alpha.3@silabs/2027-06 which is already in local.json — dry-run must show unchanged.
	resolved := []metadata.RecipePackage{
		{
			Id: "aiml", Version: "3.1.0-alpha.3", InstallerType: metadata.ConanEngine,
			Reference: "aiml/3.1.0-alpha.3@silabs/2027-06#rev",
		},
	}
	locals := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id: "aiml", Version: "3.1.0-alpha.6", InstallerType: metadata.ConanEngine,
				Reference: "aiml/3.1.0-alpha.6@silabs#other",
			},
		},
		{
			Package: metadata.Package{
				Id: "aiml", Version: "3.1.0-alpha.3", InstallerType: metadata.ConanEngine,
				Reference: "aiml/3.1.0-alpha.3@silabs/2027-06#installed",
			},
		},
	}

	baseline := buildUpdateDryRunBaseline(resolved, locals)
	require.Len(t, baseline, 1)
	assert.Equal(t, "3.1.0-alpha.3", baseline[0].Version)
	assert.Equal(t, "aiml/3.1.0-alpha.3@silabs/2027-06#installed", baseline[0].Reference)

	diff := buildLockUpdateDiff(baseline, resolved)
	assert.Empty(t, diff.PackageChanges)
	require.Len(t, diff.UnchangedPackages, 1)
	assert.Equal(t, "aiml", diff.UnchangedPackages[0].ID)
	assert.Equal(t, "3.1.0-alpha.3", diff.UnchangedPackages[0].Version)
}

func TestEnginesFromResolvedPackages(t *testing.T) {
	got := enginesFromResolvedPackages([]metadata.RecipePackage{
		{Id: "a", InstallerType: metadata.ConanEngine},
		{Id: "b", InstallerType: metadata.ArchiveEngine},
		{Id: "c", InstallerType: metadata.ConanEngine},
		{Id: "d", InstallerType: ""},
	})
	assert.Equal(t, []string{metadata.ArchiveEngine, metadata.ConanEngine}, got)
}

func TestUpdateRecipeDryRunUncoveredBranches(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) (*Core, Args)
		wantErr string
	}{
		{
			name: "fileName wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				return &Core{lockCoreFn: doLockCoreTest}, Args{metadata.ArgFileName: 123}
			},
			wantErr: "fileName parameter of wrong type",
		},
		{
			name: "normalize recipe path error",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("", errors.New("normalize failed"))
				return &Core{util: utilMock, lockCoreFn: doLockCoreTest}, Args{metadata.ArgFileName: "pkg.slt"}
			},
			wantErr: "normalize failed",
		},
		{
			name: "lock core error",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
				require.NoError(t, os.WriteFile(recipe, []byte(`[dependency]`), 0o644))
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath(recipe).Return(recipe, nil)
				utilMock.EXPECT().FileExists(recipe).Return(true)
				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
				core := &Core{util: utilMock, engineManager: engineManagerMock, cancelMutex: sync.Mutex{}}
				core.lockCoreFn = func() (func(), error) { return nil, errors.New("lock busy") }
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgForce: true}
			},
			wantErr: "lock busy",
		},
		{
			name: "prepare inputs error",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
				require.NoError(t, os.WriteFile(recipe, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))
				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return nil, errors.New("manifest boom")
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgForce: true}
			},
			wantErr: "could not read manifest",
		},
		{
			name: "cancelled after prepare",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
				require.NoError(t, os.WriteFile(recipe, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))
				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					if key == "engines" {
						return "archive conan", nil
					}
					return "", nil
				})
				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					core.isCancelled.Store(true)
					return []metadata.Package{
						{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
					}, nil
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgForce: true}
			},
			wantErr: metadata.ErrCancelled.Error(),
		},
		{
			name: "resolve error",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
				require.NoError(t, os.WriteFile(recipe, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))
				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					if key == "engines" {
						return "archive conan", nil
					}
					return "", nil
				})
				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return []metadata.Package{
						{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
					}, nil
				}
				core.splitIntoDependentRefsFn = func(_ *installParams) (metadata.EnginesDepsMap, error) {
					return nil, errors.New("resolve failed")
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgForce: true}
			},
			wantErr: "could not compute dependencies",
		},
		{
			name: "cancelled after resolve",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
				require.NoError(t, os.WriteFile(recipe, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))
				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					if key == "engines" {
						return "archive conan", nil
					}
					return "", nil
				})
				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return []metadata.Package{
						{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
					}, nil
				}
				core.splitIntoDependentRefsFn = func(_ *installParams) (metadata.EnginesDepsMap, error) {
					core.isCancelled.Store(true)
					return metadata.EnginesDepsMap{}, nil
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgForce: true}
			},
			wantErr: metadata.ErrCancelled.Error(),
		},
		{
			name: "ReadLocals error",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				recipe := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
				require.NoError(t, os.WriteFile(recipe, []byte(`version = 1
release-stream = "2026-12"

[dependency]
  testpkg = { version = "1.2.3", installer = "conan" }
`), 0o644))
				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				expectUpdateDryRunReadLocals(utilMock, nil, errors.New("locals unavailable"))
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					if key == "engines" {
						return "archive conan", nil
					}
					return "", nil
				})
				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return []metadata.Package{
						{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
					}, nil
				}
				core.splitIntoDependentRefsFn = func(_ *installParams) (metadata.EnginesDepsMap, error) {
					return metadata.EnginesDepsMap{
						metadata.ConanEngine: {
							{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#r"},
						},
					}, nil
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgForce: true}
			},
			wantErr: "locals unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, args := tt.setup(t)
			_, err := core.UpdateRecipeDryRun(args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestBuildInstalledBaselineForResolvedIDFallback(t *testing.T) {
	// Same id, different installer types: identity key misses, id fallback hits.
	resolved := []metadata.RecipePackage{
		{Id: "zap", Version: "2026.06.17", InstallerType: metadata.ConanEngine},
	}
	installed := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "zap", Version: "2026.06.17", InstallerType: metadata.ArchiveEngine}},
	}
	got := buildInstalledBaselineForResolved(resolved, installed)
	require.Len(t, got, 1)
	assert.Equal(t, "zap", got[0].Id)
	assert.Equal(t, metadata.ArchiveEngine, got[0].InstallerType)
}

func TestUpdateRecipeDryRunLintGate(t *testing.T) {
	tests := []struct {
		name               string
		recipe             string
		force              bool
		wantErrSubstr      string
		wantResSubstr      string
		wantOK             bool
		wantStdoutContains string
	}{
		{
			name:          "lint errors stop dry-run without force",
			recipe:        "version = 1\n\n[dependency]\nmatter = \"~\"\n",
			wantOK:        false,
			wantErrSubstr: "lint failed",
			wantResSubstr: "release-stream is not set",
		},
		{
			name:               "force turns lint findings into warnings and continues",
			recipe:             "version = 1\n\n[dependency]\nmatter = \"~\"\n",
			force:              true,
			wantOK:             true,
			wantStdoutContains: "Lint warnings:",
		},
		{
			name:          "version 0 fails dry-run",
			recipe:        "version = 0\n\n[dependency]\nmatter = \"~\"\n",
			wantOK:        false,
			wantErrSubstr: "version >= 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			lockFile := filepath.Join(tempDir, "pkg.lock")
			require.NoError(t, os.WriteFile(recipeFile, []byte(tt.recipe), 0o644))
			require.NoError(t, os.WriteFile(lockFile, []byte("keep-me"), 0o644))

			manifestPkgs := []metadata.Package{
				{Id: "matter", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
			}

			assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
			assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
			engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
			engineAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
			if tt.wantOK {
				engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
					{Id: "matter", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "matter/1.0.0@silabs/stable#rev"},
				}, nil)
				engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
					{Name: metadata.ConanEngine, API: engineAPIMock},
				}, nil)
			}

			utilMock := mockUtil.NewMockUtilAPI(ctrl)
			expectLockPathUtilMocks(utilMock)
			if tt.wantOK {
				expectUpdateDryRunReadLocals(utilMock, []metadata.LocalPackage{}, nil)
			}
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
			utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
				switch key {
				case "engines":
					return "archive conan", nil
				case "checkCrossBoundary":
					return "true", nil
				default:
					return "", nil
				}
			})

			core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
			core.lockCoreFn = doLockCoreTest
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return manifestPkgs, nil
			}

			rescueStdout := os.Stdout
			defer func() { os.Stdout = rescueStdout }()
			r, w, err := os.Pipe()
			require.NoError(t, err)
			os.Stdout = w

			res, err := core.UpdateRecipeDryRun(Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgForce:    tt.force,
			})
			require.NoError(t, w.Close())
			out, _ := io.ReadAll(r)

			after, readErr := os.ReadFile(lockFile)
			require.NoError(t, readErr)
			assert.Equal(t, "keep-me", string(after), "dry-run must not delete sibling lock")

			if tt.wantOK {
				require.NoError(t, err)
				assert.Contains(t, res, "Package Changes:")
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrSubstr)
				if tt.wantResSubstr != "" {
					assert.Contains(t, res, tt.wantResSubstr)
				}
			}
			if tt.wantStdoutContains != "" {
				assert.Contains(t, string(out), tt.wantStdoutContains)
				assert.Contains(t, string(out), "release-stream is not set")
			}
		})
	}
}
