/*******************************************************************************
 * @file
 * @brief Tests regeneration of recipe lockfiles and reporting of dependency changes.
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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockEngine "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func newLockUpdateTestCore() *Core {
	return &Core{
		util: util.NewUtilAPI(),
	}
}
func TestPrepareLockUpdatePaths(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)

	tempDir := slttestlib.TempDir(t)
	recipeFile := filepath.Join(tempDir, "recipe.slt")
	lockFile := filepath.Join(tempDir, "recipe.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte("[packages]\n"), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte("[packages]\n"), 0o644))

	core := newLockUpdateTestCore()

	tests := []struct {
		name             string
		args             Args
		expectedFile     string
		expectedOutput   string
		expectedExists   bool
		expectedJSON     bool
		expectedDryRun   bool
		expectErr        bool
		expectErrContain string
	}{
		{
			name:           "defaults recipe to cwd pkg.slt",
			args:           Args{},
			expectedFile:   filepath.Join(cwd, util.DefaultRecipeFileName),
			expectedOutput: filepath.Join(cwd, "pkg.lock"),
			expectedExists: false,
		},
		{
			name: "derives lock from explicit recipe",
			args: Args{
				metadata.ArgFileName: recipeFile,
			},
			expectedFile:   recipeFile,
			expectedOutput: lockFile,
			expectedExists: true,
		},
		{
			name: "derives lock when lockfile is missing",
			args: Args{
				metadata.ArgFileName: filepath.Join(tempDir, "missing.slt"),
			},
			expectedFile:   filepath.Join(tempDir, "missing.slt"),
			expectedOutput: filepath.Join(tempDir, "missing.lock"),
			expectedExists: false,
		},
		{
			name: "normalizes relative recipe path",
			args: Args{
				metadata.ArgFileName: filepath.Join(tempDir, "recipe.slt"),
			},
			expectedFile:   recipeFile,
			expectedOutput: lockFile,
			expectedExists: true,
		},
		{
			name: "forwards json flag",
			args: Args{
				metadata.ArgFileName:   recipeFile,
				metadata.ArgJsonOutput: true,
			},
			expectedFile:   recipeFile,
			expectedOutput: lockFile,
			expectedExists: true,
			expectedJSON:   true,
		},
		{
			name: "forwards dry run flag",
			args: Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgDryRun:   true,
			},
			expectedFile:   recipeFile,
			expectedOutput: lockFile,
			expectedExists: true,
			expectedDryRun: true,
		},
		{
			name: "dry run requires existing lockfile",
			args: Args{
				metadata.ArgFileName: filepath.Join(tempDir, "missing.slt"),
				metadata.ArgDryRun:   true,
			},
			expectErr:        true,
			expectErrContain: "File not found:",
		},
		{
			name: "rejects wrong fileName type",
			args: Args{
				metadata.ArgFileName: 42,
			},
			expectErr:        true,
			expectErrContain: metadata.ArgFileName,
		},
		{
			name: "rejects wrong json type",
			args: Args{
				metadata.ArgFileName:   recipeFile,
				metadata.ArgJsonOutput: "yes",
			},
			expectErr:        true,
			expectErrContain: metadata.ArgJsonOutput,
		},
		{
			name: "rejects wrong dry run type",
			args: Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgDryRun:   "yes",
			},
			expectErr:        true,
			expectErrContain: metadata.ArgDryRun,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := core.prepareLockUpdatePaths(tt.args)
			if tt.expectErr {
				require.Error(t, err)
				if tt.expectErrContain != "" {
					assert.Contains(t, err.Error(), tt.expectErrContain)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, actual)
			assert.Equal(t, tt.expectedFile, actual.fileName)
			assert.Equal(t, tt.expectedOutput, actual.output)
			assert.Equal(t, tt.expectedExists, actual.lockExists)
			assert.Equal(t, tt.expectedJSON, actual.isJSON)
			assert.Equal(t, tt.expectedDryRun, actual.isDryRun)
		})
	}
}

func TestPrepareLockUpdatePathsNormalizesRelativePaths(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	originalWd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tempDir))
	t.Cleanup(func() {
		_ = os.Chdir(originalWd)
	})

	core := newLockUpdateTestCore()
	relativeRecipe := filepath.Join("nested", "recipe.slt")
	expectedRecipe, err := filepath.Abs(relativeRecipe)
	require.NoError(t, err)
	expectedLock, err := filepath.Abs(filepath.Join("nested", "recipe.lock"))
	require.NoError(t, err)

	actual, err := core.prepareLockUpdatePaths(Args{
		metadata.ArgFileName: relativeRecipe,
	})
	require.NoError(t, err)
	assert.Equal(t, expectedRecipe, actual.fileName)
	assert.Equal(t, expectedLock, actual.output)
	assert.False(t, actual.lockExists)
}

func TestPrepareLockUpdatePathsUsesArgLockfile(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	recipeFile := filepath.Join(tempDir, "recipe.slt")
	customLock := filepath.Join(tempDir, "custom.lock")
	core := newLockUpdateTestCore()

	actual, err := core.prepareLockUpdatePaths(Args{
		metadata.ArgFileName: recipeFile,
		metadata.ArgLockfile: customLock,
	})
	require.NoError(t, err)
	assert.Equal(t, customLock, actual.output)
}

func TestPrepareLockUpdateInputs(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)
	manifestPkgs := []metadata.Package{
		{
			Id:            "testpkg",
			Version:       "1.2.3",
			InstallerType: metadata.ConanEngine,
			PackageType:   metadata.PackageTypeSoftware,
		},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = "1"

[dependency]
  testpkg = "1.2.3"

[engine]
  conan-repos = ["https://example.com/conan-main"]
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	actual, err := core.prepareLockUpdateInputs(Args{
		metadata.ArgFileName:   recipeFile,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)
	require.NotNil(t, actual)
	assert.Equal(t, recipeFile, actual.fileName)
	assert.Equal(t, filepath.Join(tempDir, "pkg.lock"), actual.output)
	assert.False(t, actual.lockExists)
	assert.True(t, actual.isJSON)
	assert.False(t, actual.isDryRun)
	require.Len(t, actual.manifest, 1)
	require.NotNil(t, actual.userRecipe)
	assert.Equal(t, 1, actual.userRecipe.Version)
}

func TestLockUpdateWritesLockFileAfterPreparation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)
	manifestPkgs := []metadata.Package{
		{
			Id:            "testpkg",
			Version:       "1.2.3",
			InstallerType: metadata.ConanEngine,
			PackageType:   metadata.PackageTypeSoftware,
		},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = "1"

[dependency]
  testpkg = "1.2.3"

[engine]
  conan-repos = ["https://example.com/conan-main"]

[settings]
  dependency-check = "true"
`), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte(`version = 0`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
		{
			Id:            "testpkg",
			Version:       "1.2.3",
			InstallerType: metadata.ConanEngine,
			Reference:     "testpkg/1.2.3@silabs/stable#rev123",
			PackageType:   metadata.PackageTypeSoftware,
		},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{
		{
			Name: metadata.ConanEngine,
			API:  engineAPIMock,
		},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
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

	res, err := core.LockUpdate(Args{
		metadata.ArgFileName: recipeFile,
	})
	require.NoError(t, err)
	assert.Equal(t, "Lock file updated: "+lockFile, res)

	lockRecipe, err := core.ReadRecipeFile(lockFile)
	require.NoError(t, err)
	assert.Equal(t, 2, lockRecipe.Version)
	require.Len(t, lockRecipe.Packages, 1)
	assert.Equal(t, "testpkg/1.2.3@silabs/stable#rev123", lockRecipe.Packages[0].Reference)
}

func TestLockUpdateCreatesLockWhenMissing(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)
	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
	}

	recipeFile := filepath.Join(tempDir, "recipe.slt")
	lockFile := filepath.Join(tempDir, "recipe.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)
	engineAPIMock.EXPECT().Remotes().AnyTimes().Return([]string{"https://conan.example.com"}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		if key == "engines" {
			return "archive conan", nil
		}
		return "", nil
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	res, err := core.LockUpdate(Args{metadata.ArgFileName: recipeFile})
	require.NoError(t, err)
	assert.Equal(t, "Lock file created: "+lockFile, res)
	assert.FileExists(t, lockFile)
}

func TestLockUpdateDryRunReturnsDiffAndDoesNotWriteLockFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "stablepkg", Version: "2.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = "1"

[dependency]
  testpkg = "1.2.3"
  stablepkg = "2.0.0"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
		{Id: "stablepkg", Version: "2.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "stablepkg/2.0.0@silabs/stable#same"},
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#new"},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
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

	require.NoError(t, core.SaveLockFile(lockFile, &metadata.Recipe{
		Version: 1,
		Packages: []metadata.RecipePackage{
			{Id: "testpkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.0.0@silabs/stable#old"},
			{Id: "stablepkg", Version: "2.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "stablepkg/2.0.0@silabs/stable#same"},
		},
	}))
	before, err := os.ReadFile(lockFile)
	require.NoError(t, err)

	res, err := core.LockUpdate(Args{
		metadata.ArgFileName: recipeFile,
		metadata.ArgDryRun:   true,
	})
	require.NoError(t, err)
	assert.Equal(t, "Package Changes:\n\ntestpkg 1.0.0 → 1.2.3\n\nUnchanged Packages:\n\nstablepkg 2.0.0", res)

	after, err := os.ReadFile(lockFile)
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after))
}

func TestLockUpdateDryRunReturnsJSONDiff(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.2.3@silabs/stable#rev123"},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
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

	require.NoError(t, core.SaveLockFile(lockFile, &metadata.Recipe{
		Packages: []metadata.RecipePackage{
			{Id: "testpkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware, Reference: "testpkg/1.0.0@silabs/stable#old"},
		},
	}))

	res, err := core.LockUpdate(Args{
		metadata.ArgFileName:   recipeFile,
		metadata.ArgDryRun:     true,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)
	assert.Contains(t, res, `"packageChanges"`)
	assert.Contains(t, res, `"id": "testpkg"`)
	assert.Contains(t, res, `"from": "1.0.0"`)
	assert.Contains(t, res, `"to": "1.2.3"`)
	assert.Contains(t, res, `"unchangedPackages": []`)
}

func TestLockUpdateDryRunTreatsSameVersionReferenceDifferencesAsChanged(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	manifestPkgs := []metadata.Package{
		{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeApack},
		{Id: "slc-cli", Version: "6.0.20", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  cmake = "3.30.2"
  slc-cli = "6.0.20"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).AnyTimes().Return([]metadata.Dependency{
		{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeApack, Reference: "cmake/3.30.2@silabs#new"},
		{Id: "slc-cli", Version: "6.0.20", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools, Reference: "slc-cli/6.0.20@silabs#new"},
	}, nil)
	engineManagerMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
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

	require.NoError(t, core.SaveLockFile(lockFile, &metadata.Recipe{
		Packages: []metadata.RecipePackage{
			{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine, Reference: "cmake/3.30.2@silabs#old"},
			{Id: "slc-cli", Version: "6.0.20", InstallerType: metadata.ArchiveEngine},
		},
	}))

	res, err := core.LockUpdate(Args{
		metadata.ArgFileName: recipeFile,
		metadata.ArgDryRun:   true,
	})
	require.NoError(t, err)
	assert.Equal(t, "Package Changes:\n\ncmake cmake/3.30.2@silabs#old → cmake/3.30.2@silabs#new\n\nUnchanged Packages:\n\nslc-cli 6.0.20", res)
}

func TestLockUpdateReturnsMissingRecipeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return []metadata.Package{}, nil
	}

	missingRecipe := filepath.Join(tempDir, "missing.slt")

	res, err := core.LockUpdate(Args{metadata.ArgFileName: missingRecipe})
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Contains(t, err.Error(), "File not found: "+missingRecipe)
}

func TestLockUpdateReturnsDependencyResolutionError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
	}

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)
	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return(nil, errors.New("dependency lookup failed"))
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{
		{Name: metadata.ConanEngine, API: engineAPIMock},
	}, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		if key == "engines" {
			return "archive conan", nil
		}
		return "", nil
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	res, err := core.LockUpdate(Args{metadata.ArgFileName: recipeFile})
	require.Error(t, err)
	assert.Empty(t, res)
	assert.Contains(t, err.Error(), "could not compute dependencies")
}

func TestPrepareLockUpdatePathsAdditionalValidation(t *testing.T) {
	core := newLockUpdateTestCore()
	tempDir := slttestlib.TempDir(t)
	recipeFile := filepath.Join(tempDir, "recipe.slt")
	lockFile := filepath.Join(tempDir, "recipe.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte("[dependency]\n"), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte("[dependency]\n"), 0o644))

	tests := []struct {
		name      string
		args      Args
		wantErr   string
		wantFile  string
		wantLock  string
		wantDry   bool
		wantExist bool
	}{
		{
			name: "rejects wrong lockfile type",
			args: Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgLockfile: 42,
			},
			wantErr: metadata.ArgLockfile,
		},
		{
			name: "dry run accepts explicit existing lockfile",
			args: Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgLockfile: lockFile,
				metadata.ArgDryRun:   true,
			},
			wantFile:  recipeFile,
			wantLock:  lockFile,
			wantDry:   true,
			wantExist: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := core.prepareLockUpdatePaths(tt.args)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantFile, got.fileName)
			assert.Equal(t, tt.wantLock, got.output)
			assert.Equal(t, tt.wantDry, got.isDryRun)
			assert.Equal(t, tt.wantExist, got.lockExists)
		})
	}
}

func TestPrepareLockUpdateInputsDryRunReadLockErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
	}

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

	tests := []struct {
		name         string
		lockContents string
		wantErrPart  string
	}{
		{
			name:         "invalid existing lockfile content",
			lockContents: "not valid toml = [",
			wantErrPart:  "failed to decode recipe from bytes",
		},
		{
			name:         "manifest file content is not a lock recipe",
			lockContents: `{"packages":[{"id":"x"}]}`,
			wantErrPart:  "failed to decode recipe from bytes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, os.WriteFile(lockFile, []byte(tt.lockContents), 0o644))

			core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return manifestPkgs, nil
			}

			got, err := core.prepareLockUpdateInputs(Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgLockfile: lockFile,
				metadata.ArgDryRun:   true,
			})
			require.Error(t, err)
			assert.Nil(t, got)
			assert.Contains(t, strings.ToLower(err.Error()), strings.ToLower(tt.wantErrPart))
		})
	}
}

func TestBuildLockUpdateDiffAdditionalCases(t *testing.T) {
	tests := []struct {
		name          string
		current       []metadata.RecipePackage
		resolved      []metadata.RecipePackage
		wantChanges   []lockPackageChange
		wantUnchanged []lockUnchangedPackage
	}{
		{
			name: "captures additions and removals",
			current: []metadata.RecipePackage{
				{Id: "removed", Version: "1.0.0"},
				{Id: "same", Version: "2.0.0"},
			},
			resolved: []metadata.RecipePackage{
				{Id: "added", Version: "3.0.0"},
				{Id: "same", Version: "2.0.0", Reference: "same/2.0.0@silabs#rev"},
			},
			wantChanges: []lockPackageChange{
				{ID: "added", From: "", To: "3.0.0"},
				{ID: "removed", From: "1.0.0", To: ""},
			},
			wantUnchanged: []lockUnchangedPackage{
				{ID: "same", Version: "2.0.0", Reference: "same/2.0.0@silabs#rev"},
			},
		},
		{
			name: "falls back to reference when version is empty",
			current: []metadata.RecipePackage{
				{Id: "pkg", Reference: "pkg/current"},
			},
			resolved: []metadata.RecipePackage{
				{Id: "pkg", Reference: "pkg/new"},
			},
			wantChanges: []lockPackageChange{
				{ID: "pkg", From: "pkg/current", To: "pkg/new"},
			},
			wantUnchanged: []lockUnchangedPackage{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildLockUpdateDiff(tt.current, tt.resolved)
			assert.Equal(t, tt.wantChanges, got.PackageChanges)
			assert.Equal(t, tt.wantUnchanged, got.UnchangedPackages)
		})
	}
}

func TestFormatLockUpdateOutputBranches(t *testing.T) {
	tests := []struct {
		name       string
		lockFile   string
		isJSON     bool
		lockExists bool
		want       string
	}{
		{
			name:       "json output",
			lockFile:   `C:\temp\pkg.lock`,
			isJSON:     true,
			lockExists: true,
			want:       "{\n \"lock\": \"C:\\\\temp\\\\pkg.lock\"\n}",
		},
		{
			name:       "updated message",
			lockFile:   `C:\temp\pkg.lock`,
			lockExists: true,
			want:       "Lock file updated: C:\\temp\\pkg.lock",
		},
		{
			name:       "created message",
			lockFile:   `C:\temp\pkg.lock`,
			lockExists: false,
			want:       "Lock file created: C:\\temp\\pkg.lock",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := formatLockUpdateOutput(tt.lockFile, tt.isJSON, tt.lockExists)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPrepareLockUpdateInputsReadManifestError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte(`[dependency]
  testpkg = [{version = "1.2.3"}]
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	manifestErr := errors.New("manifest boom")

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return nil, manifestErr
	}

	got, err := core.prepareLockUpdateInputs(Args{
		metadata.ArgFileName: recipeFile,
		metadata.ArgLockfile: lockFile,
	})
	require.Error(t, err)
	assert.Nil(t, got)
	assert.Contains(t, err.Error(), "could not read manifest: manifest boom")
	assert.ErrorIs(t, err, manifestErr)
}

func TestLockUpdateCancelledBranches(t *testing.T) {
	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	manifestPkgs := []metadata.Package{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
	}
	recipeFile := filepath.Join(tempDir, "pkg.slt")
	lockFile := filepath.Join(tempDir, "pkg.lock")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))
	require.NoError(t, os.WriteFile(lockFile, []byte(`[dependency]
  testpkg = [{version = "1.2.3", installer = "conan"}]
`), 0o644))

	tests := []struct {
		name    string
		prepare func(*Core)
		wantErr error
	}{
		{
			name: "cancelled after preparation",
			prepare: func(core *Core) {
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					core.isCancelled.Store(true)
					return manifestPkgs, nil
				}
			},
			wantErr: metadata.ErrCancelled,
		},
		{
			name: "cancelled after resolution",
			prepare: func(core *Core) {
				core.splitIntoDependentRefsFn = func(_ *installParams) (metadata.EnginesDepsMap, error) {
					core.isCancelled.Store(true)
					return metadata.EnginesDepsMap{}, nil
				}
			},
			wantErr: metadata.ErrCancelled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
			engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
			engineManagerMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
			utilMock := mockUtil.NewMockUtilAPI(ctrl)
			expectLockPathUtilMocks(utilMock)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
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
			core.progressInfo = &metadata.ProgressInfo{}
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return manifestPkgs, nil
			}
			tt.prepare(core)

			got, err := core.LockUpdate(Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgLockfile: lockFile,
			})
			require.ErrorIs(t, err, tt.wantErr)
			assert.Empty(t, got)
		})
	}
}

func TestLockUpdateHelperFunctions(t *testing.T) {
	currentKey := lockPackageIdentity{ID: "current", InstallerType: metadata.ConanEngine}
	resolvedKey := lockPackageIdentity{ID: "resolved", InstallerType: metadata.ArchiveEngine}
	currentOnly := map[lockPackageIdentity]metadata.RecipePackage{
		currentKey: {Id: "current", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
	}
	resolvedOnly := map[lockPackageIdentity]metadata.RecipePackage{
		resolvedKey: {Id: "resolved", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
	}

	assert.Equal(t, lockPackageIdentity{ID: "pkg", InstallerType: metadata.ConanEngine},
		lockPackageKey(metadata.RecipePackage{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware}))
	assert.Equal(t, resolvedOnly[resolvedKey], lockPackageSortValue(currentOnly, resolvedOnly, resolvedKey))
	assert.Equal(t, currentOnly[currentKey], lockPackageSortValue(currentOnly, resolvedOnly, currentKey))
	assert.Equal(t, "", lockPackageValue(nil))
	assert.Equal(t, "1.0.0", lockPackageValue(&metadata.RecipePackage{Version: "1.0.0", Reference: "ignored"}))
	assert.Equal(t, "pkg/ref", lockPackageValue(&metadata.RecipePackage{Reference: "pkg/ref"}))
	assert.Equal(t, "old", func() string {
		from, _ := lockPackageChangeValues(&metadata.RecipePackage{Reference: "old"}, &metadata.RecipePackage{Reference: "new"})
		return from
	}())
	assert.Equal(t, "new", func() string {
		_, to := lockPackageChangeValues(&metadata.RecipePackage{Reference: "old"}, &metadata.RecipePackage{Reference: "new"})
		return to
	}())
	assert.Equal(t, "1.0.0", lockUnchangedPackageValue(lockUnchangedPackage{Version: "1.0.0", Reference: "ignored"}))
	assert.Equal(t, "pkg/ref", lockUnchangedPackageValue(lockUnchangedPackage{Reference: "pkg/ref"}))
	assert.True(t, lockPackagesAreUnchanged(metadata.RecipePackage{Id: "same", Version: "1.0.0", Reference: "same"}, metadata.RecipePackage{Id: "same", Version: "1.0.0", Reference: "same"}))
	assert.True(t, lockPackagesAreUnchanged(metadata.RecipePackage{Id: "same", Version: "1.0.0"}, metadata.RecipePackage{Id: "same", Version: "1.0.0", Reference: "diff"}))
	assert.False(t, lockPackagesAreUnchanged(metadata.RecipePackage{Id: "same", Version: "1.0.0"}, metadata.RecipePackage{Id: "same", Version: "2.0.0"}))
}

func TestBuildLockUpdateDiffDistinguishesSameIDByIdentity(t *testing.T) {
	current := []metadata.RecipePackage{
		{Id: "shared", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "shared", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
	}
	resolved := []metadata.RecipePackage{
		{Id: "shared", Version: "1.1.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
		{Id: "shared", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeTools},
	}

	got := buildLockUpdateDiff(current, resolved)
	assert.Equal(t, []lockPackageChange{
		{ID: "shared", From: "1.0.0", To: "1.1.0"},
	}, got.PackageChanges)
	assert.Equal(t, []lockUnchangedPackage{
		{ID: "shared", Version: "2.0.0"},
	}, got.UnchangedPackages)
}

func TestFormatLockUpdateDryRunOutputPreservesReferenceInJSONAndText(t *testing.T) {
	diff := lockUpdateDiff{
		PackageChanges: []lockPackageChange{},
		UnchangedPackages: []lockUnchangedPackage{
			{ID: "archive-pkg", Reference: "archive-pkg/1.2.3"},
			{ID: "conan-pkg", Version: "2.0.0", Reference: "conan-pkg/2.0.0@silabs#rev"},
		},
	}

	textOut, err := formatLockUpdateDryRunOutput(diff, false)
	require.NoError(t, err)
	assert.Equal(t, "Package Changes:\n\nnone\n\nUnchanged Packages:\n\narchive-pkg archive-pkg/1.2.3\nconan-pkg 2.0.0", textOut)

	jsonOut, err := formatLockUpdateDryRunOutput(diff, true)
	require.NoError(t, err)
	assert.Contains(t, jsonOut, `"id": "archive-pkg"`)
	assert.Contains(t, jsonOut, `"version": ""`)
	assert.Contains(t, jsonOut, `"reference": "archive-pkg/1.2.3"`)
	assert.Contains(t, jsonOut, `"id": "conan-pkg"`)
	assert.Contains(t, jsonOut, `"version": "2.0.0"`)
	assert.Contains(t, jsonOut, `"reference": "conan-pkg/2.0.0@silabs#rev"`)
}

func TestLockUpdateReleaseStreamHandoff(t *testing.T) {
	tests := []struct {
		name          string
		releaseStream string
		lockExists    bool
		dryRun        bool
		wantRef       string
	}{
		{
			name:          "normal update forwards recipe stream and rewrites existing lock",
			releaseStream: "2026-12",
			lockExists:    true,
			wantRef:       "testpkg/1.2.3@silabs/2026-12#rev123",
		},
		{
			name:          "missing lock creation forwards recipe stream",
			releaseStream: "2026-12",
			wantRef:       "testpkg/1.2.3@silabs/2026-12#rev123",
		},
		{
			name:          "dry run forwards recipe stream and preserves existing lock",
			releaseStream: "2026-12",
			lockExists:    true,
			dryRun:        true,
			wantRef:       "testpkg/1.2.3@silabs/2026-12#rev123",
		},
		{
			name:    "omitted stream preserves existing resolution behavior",
			wantRef: "testpkg/1.2.3@silabs/stable#rev123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			lockFile := filepath.Join(tempDir, "pkg.lock")
			releaseStreamLine := ""
			if tt.releaseStream != "" {
				releaseStreamLine = `release-stream = "` + tt.releaseStream + `"` + "\n"
			}
			recipeContent := "version = 1\n" + releaseStreamLine + `
[dependency]
  testpkg = "~1.2"

[engine]
  conan-repos = ["https://example.com/conan-main"]
`
			require.NoError(t, os.WriteFile(recipeFile, []byte(recipeContent), 0o644))

			manifestPkgs := []metadata.Package{
				{
					Id:            "testpkg",
					Version:       "1.2.3",
					InstallerType: metadata.ConanEngine,
					PackageType:   metadata.PackageTypeSoftware,
					SltPropertyMap: map[string]string{
						metadata.ReleaseStreamKey: "2026-12",
					},
				},
			}

			assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
			assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(tempDir, nil)

			engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
			engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
			engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
			engineAPIMock.EXPECT().GetDependencies(gomock.Any()).DoAndReturn(
				func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
					require.NotNil(t, params.EngineOps)
					assert.Equal(t, manifestPkgs, params.Manifest)
					assert.Equal(t, map[string][]string{
						metadata.ConanEngine: {"https://example.com/conan-main"},
					}, params.EngineOps.Options["remotes"])

					actualStream, hasStream := params.EngineOps.Options[enginesapi.EngineOptionsReleaseStream]
					if tt.releaseStream == "" {
						assert.False(t, hasStream)
					} else {
						assert.True(t, hasStream)
						assert.Equal(t, tt.releaseStream, actualStream)
					}

					return []metadata.Dependency{
						{
							Id:            "testpkg",
							Version:       "1.2.3",
							InstallerType: metadata.ConanEngine,
							PackageType:   metadata.PackageTypeSoftware,
							Reference:     tt.wantRef,
						},
					}, nil
				})
			engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return(
				[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: engineAPIMock}}, nil)

			utilMock := mockUtil.NewMockUtilAPI(ctrl)
			expectLockPathUtilMocks(utilMock)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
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

			var before []byte
			if tt.lockExists {
				require.NoError(t, core.SaveLockFile(lockFile, &metadata.Recipe{
					Version: lockSchemaVersionV2,
					Packages: []metadata.RecipePackage{
						{
							Id:            "testpkg",
							Version:       "1.2.3",
							InstallerType: metadata.ConanEngine,
							PackageType:   metadata.PackageTypeSoftware,
							Reference:     "testpkg/1.2.3@silabs/2025-12#old",
						},
					},
				}))
				var err error
				before, err = os.ReadFile(lockFile)
				require.NoError(t, err)
			}

			result, err := core.LockUpdate(Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgDryRun:   tt.dryRun,
			})
			require.NoError(t, err)

			if tt.dryRun {
				assert.Equal(t,
					"Package Changes:\n\ntestpkg testpkg/1.2.3@silabs/2025-12#old → "+tt.wantRef+
						"\n\nUnchanged Packages:\n\nnone",
					result)
				after, readErr := os.ReadFile(lockFile)
				require.NoError(t, readErr)
				assert.Equal(t, before, after)
				return
			}

			if tt.lockExists {
				assert.Equal(t, "Lock file updated: "+lockFile, result)
			} else {
				assert.Equal(t, "Lock file created: "+lockFile, result)
			}

			lockRecipe, readErr := core.ReadRecipeFile(lockFile)
			require.NoError(t, readErr)
			assert.Equal(t, lockSchemaVersionV2, lockRecipe.Version)
			assert.Empty(t, lockRecipe.ReleaseStream)
			assert.False(t, lockRecipe.ReleaseStreamPresent)
			require.Len(t, lockRecipe.Packages, 1)
			assert.Equal(t, tt.wantRef, lockRecipe.Packages[0].Reference)

			lockContent, readErr := os.ReadFile(lockFile)
			require.NoError(t, readErr)
			assert.NotContains(t, string(lockContent), "release-stream")
		})
	}
}

func TestBuildLockUpdateDiffComparesCompleteReferences(t *testing.T) {
	tests := []struct {
		name       string
		current    metadata.RecipePackage
		resolved   metadata.RecipePackage
		wantChange *lockPackageChange
	}{
		{
			name: "release stream channel change",
			current: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: "pkg/1.0.0@silabs/2025-12#rev",
			},
			resolved: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: "pkg/1.0.0@silabs/2026-12#rev",
			},
			wantChange: &lockPackageChange{
				ID: "pkg", From: "pkg/1.0.0@silabs/2025-12#rev", To: "pkg/1.0.0@silabs/2026-12#rev",
			},
		},
		{
			name: "revision change",
			current: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: "pkg/1.0.0@silabs/2026-12#rev1",
			},
			resolved: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: "pkg/1.0.0@silabs/2026-12#rev2",
			},
			wantChange: &lockPackageChange{
				ID: "pkg", From: "pkg/1.0.0@silabs/2026-12#rev1", To: "pkg/1.0.0@silabs/2026-12#rev2",
			},
		},
		{
			name: "flags change",
			current: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: `pkg/1.0.0@silabs/2026-12#rev|force`,
			},
			resolved: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: `pkg/1.0.0@silabs/2026-12#rev|escape`,
			},
			wantChange: &lockPackageChange{
				ID:   "pkg",
				From: `pkg/1.0.0@silabs/2026-12#rev|force`,
				To:   `pkg/1.0.0@silabs/2026-12#rev|escape`,
			},
		},
		{
			name: "missing old reference falls back to version",
			current: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
			},
			resolved: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: "pkg/1.0.0@silabs/2026-12#rev",
			},
			wantChange: &lockPackageChange{
				ID: "pkg", From: "1.0.0", To: "pkg/1.0.0@silabs/2026-12#rev",
			},
		},
		{
			name: "version change keeps version-oriented values",
			current: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				Reference: "pkg/1.0.0@silabs/2025-12#old",
			},
			resolved: metadata.RecipePackage{
				Id: "pkg", Version: "2.0.0", InstallerType: metadata.ConanEngine,
				Reference: "pkg/2.0.0@silabs/2026-12#new",
			},
			wantChange: &lockPackageChange{ID: "pkg", From: "1.0.0", To: "2.0.0"},
		},
		{
			name: "package type only remains unchanged",
			current: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				PackageType: metadata.PackageTypeSoftware, Reference: "pkg/1.0.0@silabs/2026-12#rev",
			},
			resolved: metadata.RecipePackage{
				Id: "pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine,
				PackageType: metadata.PackageTypeApack, Reference: "pkg/1.0.0@silabs/2026-12#rev",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildLockUpdateReferenceDiff(
				[]metadata.RecipePackage{tt.current},
				[]metadata.RecipePackage{tt.resolved},
			)

			if tt.wantChange == nil {
				assert.Empty(t, got.PackageChanges)
				assert.Equal(t, []lockUnchangedPackage{{
					ID: tt.resolved.Id, Version: tt.resolved.Version, Reference: tt.resolved.Reference,
				}}, got.UnchangedPackages)
				return
			}

			assert.Equal(t, []lockPackageChange{*tt.wantChange}, got.PackageChanges)
			assert.Empty(t, got.UnchangedPackages)
		})
	}
}
