/*******************************************************************************
 * @file
 * @brief Tests dependency resolution and serialization for new recipe lockfiles.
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
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/apack"
	mockAssets "slt/slt_libs/mocks/assets"
	mockEngine "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func expectLockPathUtilMocks(utilMock *mockUtil.MockUtilAPI) {
	utilMock.EXPECT().NormalizeAbsolutePath(gomock.Any()).AnyTimes().DoAndReturn(util.NormalizeAbsolutePath)
	utilMock.EXPECT().NormalizeLockRecipePath(gomock.Any()).AnyTimes().DoAndReturn(util.NormalizeLockRecipePath)
	utilMock.EXPECT().DeriveLockFilePath(gomock.Any()).AnyTimes().DoAndReturn(util.DeriveLockFilePath)
	utilMock.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(util.FileExists)
}

func TestPrepareLockCreateInputs(t *testing.T) {
	tests := []struct {
		name          string
		recipeContent string
		manifestPkgs  []metadata.Package
		assetErr      error
		wantErr       string
		check         func(t *testing.T, actual *lockCreateInputs, recipeFile string)
	}{
		{
			name: "reads manifest recipe and remotes",
			recipeContent: `version = "1"

[dependency]
  testpkg = "1.2.3"

[engine]
  conan-repos = ["https://example.com/conan-main", "https://example.com/conan-backup"]

[settings]
  dependency-check = "true"
`,
			manifestPkgs: []metadata.Package{
				{
					Id:            "testpkg",
					Version:       "1.2.3",
					InstallerType: metadata.ConanEngine,
					PackageType:   metadata.PackageTypeSoftware,
				},
			},
			check: func(t *testing.T, actual *lockCreateInputs, recipeFile string) {
				require.NotNil(t, actual)
				assert.Equal(t, recipeFile, actual.fileName)
				assert.Equal(t, filepath.Join(filepath.Dir(recipeFile), "pkg.lock"), actual.output)
				assert.True(t, actual.isJSON)
				require.Len(t, actual.manifest, 1)
				require.NotNil(t, actual.userRecipe)
				assert.Equal(t, 1, actual.userRecipe.Version)
				require.Contains(t, actual.pkgsByEngine, metadata.ConanEngine)
				require.Len(t, actual.pkgsByEngine[metadata.ConanEngine], 1)
				assert.Equal(t, "testpkg", actual.pkgsByEngine[metadata.ConanEngine][0].Id)
				remotesRaw, ok := actual.engineOpts.Options["remotes"]
				require.True(t, ok)
				remotesMap, ok := remotesRaw.(map[string][]string)
				require.True(t, ok)
				assert.Equal(t, []string{"https://example.com/conan-main", "https://example.com/conan-backup"}, remotesMap[metadata.ConanEngine])
				_, hasOffline := actual.engineOpts.Options["offline"]
				assert.False(t, hasOffline)
			},
		},
		{
			name:          "returns manifest read error",
			recipeContent: `[dependency]`,
			assetErr:      errors.New("could not read manifest: manifest sync failed"),
			wantErr:       "could not read manifest: manifest sync failed",
		},
		{
			name:          "returns recipe parsing error",
			recipeContent: `this is not valid toml`,
			manifestPkgs: []metadata.Package{
				{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
			},
			wantErr: "failed to decode recipe from bytes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			defer os.RemoveAll(tempDir)
			recipeFile := filepath.Join(tempDir, "pkg.slt")
			require.NoError(t, os.WriteFile(recipeFile, []byte(tt.recipeContent), 0o644))

			assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
			utilMock := mockUtil.NewMockUtilAPI(ctrl)
			expectLockPathUtilMocks(utilMock)
			utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

			core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
			if tt.name == "returns manifest read error" {
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return nil, tt.assetErr
				}
			} else {
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return tt.manifestPkgs, nil
				}
			}

			actual, err := core.prepareLockCreateInputs(Args{
				metadata.ArgFileName:   recipeFile,
				metadata.ArgOutput:     filepath.Join(tempDir, "pkg.lock"),
				metadata.ArgJsonOutput: true,
			})

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			if tt.check != nil {
				tt.check(t, actual, recipeFile)
			}
		})
	}
}

func TestPrepareLockCreateInputsNormalizesRelativePaths(t *testing.T) {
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

	recipeDir := filepath.Join(tempDir, "recipes")
	require.NoError(t, os.MkdirAll(recipeDir, 0o755))
	recipeFile := filepath.Join(recipeDir, "pkg.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	prevCwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tempDir))
	defer func() {
		require.NoError(t, os.Chdir(prevCwd))
	}()

	actual, err := core.prepareLockCreateInputs(Args{
		metadata.ArgFileName: filepath.Join("recipes", "pkg.slt"),
		metadata.ArgOutput:   filepath.Join("locks", "pkg.lock"),
	})
	require.NoError(t, err)
	require.NotNil(t, actual)
	expectedRecipePath, err := filepath.Abs(filepath.Join("recipes", "pkg.slt"))
	require.NoError(t, err)
	expectedLockPath, err := filepath.Abs(filepath.Join("locks", "pkg.lock"))
	require.NoError(t, err)
	assert.Equal(t, expectedRecipePath, actual.fileName)
	assert.Equal(t, expectedLockPath, actual.output)
}

func TestPrepareLockCreateInputsSetsOfflineOption(t *testing.T) {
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
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	actual, err := core.prepareLockCreateInputs(Args{
		metadata.ArgFileName: recipeFile,
		metadata.ArgOffline:  true,
	})
	require.NoError(t, err)
	require.NotNil(t, actual)
	assert.Equal(t, true, actual.engineOpts.Options["offline"])
	assert.Equal(t, false, actual.engineOpts.Options[enginesapi.EngineOptionsCheckUpdates])
	assert.Equal(t, false, actual.engineOpts.Options[enginesapi.EngineOptionsUpdate])
}

func TestPrepareLockCreateInputsOfflineClearsCheckUpdates(t *testing.T) {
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
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}

	actual, err := core.prepareLockCreateInputs(Args{
		metadata.ArgFileName:     recipeFile,
		metadata.ArgOffline:      true,
		metadata.ArgCheckUpdates: true,
	})
	require.NoError(t, err)
	require.NotNil(t, actual)
	assert.Equal(t, false, actual.engineOpts.Options[enginesapi.EngineOptionsCheckUpdates])
	assert.Equal(t, false, actual.engineOpts.Options[enginesapi.EngineOptionsUpdate])
}

func TestLockCreateWritesLockFileAfterPreparation(t *testing.T) {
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

[conan.settings]
  "compiler.version" = "14.2.rel1"

[settings]
  dependency-check = "true"
`), 0o644))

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

	res, err := core.LockCreate(Args{
		metadata.ArgFileName:   recipeFile,
		metadata.ArgJsonOutput: true,
	})

	require.NoError(t, err)

	var output map[string]string
	require.NoError(t, json.Unmarshal([]byte(res), &output))
	lockFile := filepath.Join(tempDir, "pkg.lock")
	assert.Equal(t, lockFile, output["lock"])

	lockRecipe, err := core.ReadRecipeFile(lockFile)
	require.NoError(t, err)
	assert.Equal(t, 2, lockRecipe.Version)
	assert.Equal(t, []string{"https://example.com/conan-main"}, lockRecipe.ConanRepos)
	assert.Empty(t, lockRecipe.Settings)
	assert.Empty(t, lockRecipe.EngineSettings)
	assert.Empty(t, lockRecipe.GetEngineSettings(metadata.ConanEngine))
	require.Len(t, lockRecipe.Packages, 1)
	assert.Equal(t, metadata.RecipePackage{
		Id:            "testpkg",
		Version:       "1.2.3",
		InstallerType: metadata.ConanEngine,
		PackageType:   metadata.PackageTypeSoftware,
		Reference:     "testpkg/1.2.3@silabs/stable#rev123",
	}, lockRecipe.Packages[0])
	assert.NoFileExists(t, filepath.Join(tempDir, "user.slconf"))
	assert.NoFileExists(t, filepath.Join(tempDir, "pkg.slconf"))
	assert.NoFileExists(t, filepath.Join(tempDir, "pkg.slconf.ok"))
}

func TestLockCreateForwardsOfflineToDependencyResolution(t *testing.T) {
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
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"

[engine]
  conan-repos = ["https://example.com/conan-main"]
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
		require.NotNil(t, params.EngineOps)
		assert.Equal(t, true, params.EngineOps.Options["offline"])
		assert.Equal(t, false, params.EngineOps.Options[enginesapi.EngineOptionsCheckUpdates])
		assert.Equal(t, false, params.EngineOps.Options[enginesapi.EngineOptionsUpdate])
		return []metadata.Dependency{
			{
				Id:            "testpkg",
				Version:       "1.2.3",
				InstallerType: metadata.ConanEngine,
				Reference:     "testpkg/1.2.3@silabs/stable#rev123",
				PackageType:   metadata.PackageTypeSoftware,
			},
		}, nil
	})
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

	_, err := core.LockCreate(Args{
		metadata.ArgFileName: recipeFile,
		metadata.ArgOffline:  true,
	})
	require.NoError(t, err)
}

func TestBuildLockCreateResolution(t *testing.T) {
	tests := []struct {
		name         string
		deps         []metadata.Dependency
		expectedPkgs []metadata.RecipePackage
	}{
		{
			name: "maps resolved dependencies directly to lock recipe packages",
			deps: []metadata.Dependency{
				{
					Id:            "conan-pkg",
					Version:       "1.2.3",
					InstallerType: metadata.ConanEngine,
					Reference:     "conan-pkg/1.2.3@silabs/stable#rev123",
					Force:         true,
					PackageType:   metadata.PackageTypeSoftware,
				},
				{
					Id:            "archive-tool",
					Version:       "6.0.18",
					InstallerType: metadata.ArchiveEngine,
					Reference:     "archive-tool/6.0.18",
					PackageType:   metadata.PackageTypeTools,
				},
			},
			expectedPkgs: []metadata.RecipePackage{
				{
					Id:            "conan-pkg",
					Version:       "1.2.3",
					Force:         true,
					InstallerType: metadata.ConanEngine,
					PackageType:   metadata.PackageTypeSoftware,
					Reference:     "conan-pkg/1.2.3@silabs/stable#rev123",
				},
				{
					Id:            "archive-tool",
					Version:       "6.0.18",
					InstallerType: metadata.ArchiveEngine,
					PackageType:   metadata.PackageTypeTools,
				},
			},
		},
		{
			name:         "handles empty dependency list",
			deps:         []metadata.Dependency{},
			expectedPkgs: []metadata.RecipePackage{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := buildLockCreateResolution(tt.deps)
			require.NotNil(t, actual)
			assert.Equal(t, tt.deps, actual.dependencies)
			assert.Equal(t, tt.expectedPkgs, actual.lockPackages)
		})
	}
}

func TestBuildInstalledLockPackages(t *testing.T) {
	userRecipe := &metadata.Recipe{
		Packages: []metadata.RecipePackage{
			{
				Id:            "forced-pkg",
				Version:       "1.2.3",
				InstallerType: metadata.ConanEngine,
				Force:         true,
			},
		},
	}

	installedPkgs := []metadata.LocalPackage{
		{
			Package: metadata.Package{
				Id:            "forced-pkg",
				Version:       "1.2.3",
				InstallerType: metadata.ConanEngine,
				PackageType:   metadata.PackageTypeSoftware,
				Reference:     "forced-pkg/1.2.3@silabs/stable#rev123",
			},
		},
	}

	actual := buildInstalledLockPackages(installedPkgs, userRecipe)
	require.Len(t, actual, 1)
	assert.Equal(t, metadata.RecipePackage{
		Id:            "forced-pkg",
		Version:       "1.2.3",
		Force:         true,
		InstallerType: metadata.ConanEngine,
		PackageType:   metadata.PackageTypeSoftware,
		Reference:     "forced-pkg/1.2.3@silabs/stable#rev123",
	}, actual[0])
}

func TestPopulateMissingLockRecipeRemotes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().Remotes().Return([]string{"https://conan.example.com"}, nil)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{
		{
			Name: metadata.ConanEngine,
			API:  engineAPIMock,
		},
	}, nil)

	core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, nil, apack.NewApackAPI())
	recipe := buildLockRecipe(&metadata.Recipe{}, []metadata.RecipePackage{
		{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
	})

	errs := core.populateMissingLockRecipeRemotes(recipe, nil, recipe.Packages)
	require.Empty(t, errs)
	assert.Equal(t, []string{"https://conan.example.com"}, recipe.ConanRepos)
}

func TestLockCreateReturnsDependencyResolutionError(t *testing.T) {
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
	require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
	engineAPIMock := mockEngine.NewMockEngineAPI(ctrl)
	engineAPIMock.EXPECT().GetDependencies(gomock.Any()).Return(nil, errors.New("dependency lookup failed"))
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

	res, err := core.LockCreate(Args{
		metadata.ArgFileName: recipeFile,
	})

	assert.Equal(t, "", res)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "could not compute dependencies: dependency lookup failed")
	assert.NoFileExists(t, filepath.Join(tempDir, "pkg.lock"))
}

func TestLockCreateReturnsMissingRecipeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)
	manifestDir := filepath.Join(tempDir, "manifests")
	require.NoError(t, os.MkdirAll(manifestDir, 0o755))

	manifestFile := filepath.Join(manifestDir, "manifest.json")
	manifestBytes, err := json.Marshal([]metadata.Package{})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(manifestFile, manifestBytes, 0o644))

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

	missingRecipe := filepath.Join(tempDir, "missing", "pkg.slt")
	lockFile := filepath.Join(tempDir, "missing", "pkg.lock")
	res, err := core.LockCreate(Args{
		metadata.ArgFileName: missingRecipe,
		metadata.ArgOutput:   lockFile,
	})

	assert.Equal(t, "", res)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "File not found: "+missingRecipe)
	assert.NoFileExists(t, lockFile)
}

func TestPrepareLockCreateInputsValidationErrors(t *testing.T) {
	t.Run("option type validation", func(t *testing.T) {
		tests := []struct {
			name    string
			args    Args
			wantErr string
		}{
			{
				name: "wrong file type",
				args: Args{
					metadata.ArgFileName: 123,
				},
				wantErr: "fileName parameter of wrong type",
			},
			{
				name:    "missing file name",
				args:    Args{},
				wantErr: "fileName parameter is required",
			},
			{
				name: "wrong output type",
				args: Args{
					metadata.ArgFileName: "pkg.slt",
					metadata.ArgOutput:   true,
				},
				wantErr: "output parameter of wrong type",
			},
			{
				name: "wrong json type",
				args: Args{
					metadata.ArgFileName:   "pkg.slt",
					metadata.ArgJsonOutput: "true",
				},
				wantErr: "json parameter of wrong type",
			},
			{
				name: "wrong engine option type",
				args: Args{
					metadata.ArgFileName:     "pkg.slt",
					metadata.ArgCheckUpdates: "true",
				},
				wantErr: "checkUpdates parameter of wrong type",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				core := NewCoreExt(nil, util.NewSystemAPI(), nil, util.NewUtilAPI(), apack.NewApackAPI())
				_, err := core.prepareLockCreateInputs(tt.args)
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			})
		}
	})

	t.Run("wrong offline type", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		tempDir := slttestlib.TempDir(t)
		defer os.RemoveAll(tempDir)
		manifestPkgs := []metadata.Package{
			{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
		}

		recipeFile := filepath.Join(tempDir, "pkg.slt")
		require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

		assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
		assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

		utilMock := mockUtil.NewMockUtilAPI(ctrl)
		expectLockPathUtilMocks(utilMock)
		utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
		utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

		core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
		core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
			return manifestPkgs, nil
		}

		_, err := core.prepareLockCreateInputs(Args{
			metadata.ArgFileName: recipeFile,
			metadata.ArgOffline:  "true",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "offline parameter of wrong type")
	})

	t.Run("set remotes error is wrapped", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		tempDir := slttestlib.TempDir(t)
		defer os.RemoveAll(tempDir)
		manifestPkgs := []metadata.Package{
			{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine},
		}

		recipeFile := filepath.Join(tempDir, "pkg.slt")
		require.NoError(t, os.WriteFile(recipeFile, []byte(`[dependency]
  testpkg = "1.2.3"
`), 0o644))

		assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
		assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

		utilMock := mockUtil.NewMockUtilAPI(ctrl)
		expectLockPathUtilMocks(utilMock)
		utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
		utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("", errors.New("config failed"))

		core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
		core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
			return manifestPkgs, nil
		}

		_, err := core.prepareLockCreateInputs(Args{
			metadata.ArgFileName: recipeFile,
		})
		require.Error(t, err)
		// Engines config is required during recipe validation before prepareRemotes.
		assert.Contains(t, err.Error(), "recipe is not valid")
		assert.Contains(t, err.Error(), "config failed")
	})
}

func TestLockCreateAdditionalPaths(t *testing.T) {
	tests := []struct {
		name       string
		recipeText string
		outputPath func(tempDir string) string
		setupCore  func(t *testing.T, tempDir string, manifestDir string, recipeFile string) *Core
		wantRes    string
		wantErr    string
	}{
		{
			name:       "returns lock core error",
			recipeText: `[dependency]`,
			outputPath: func(tempDir string) string { return filepath.Join(tempDir, "pkg.lock") },
			setupCore: func(t *testing.T, _ string, _ string, _ string) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)

				engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)

				core := NewCoreExt(nil, util.NewSystemAPI(), engineManagerMock, nil, apack.NewApackAPI())
				core.lockCoreFn = func() (func(), error) {
					return nil, errors.New("lock busy")
				}
				return core
			},
			wantErr: "lock busy",
		},
		{
			name: "returns cancelled after resolve",
			recipeText: `[dependency]
  testpkg = "1.2.3"

[engine]
  conan-repos = ["https://example.com/conan-main"]
`,
			outputPath: func(tempDir string) string { return filepath.Join(tempDir, "pkg.lock") },
			setupCore: func(t *testing.T, tempDir string, manifestDir string, recipeFile string) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)

				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

				engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)

				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					switch key {
					case "engines":
						return "archive conan", nil
					default:
						return "", nil
					}
				})

				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.splitIntoDependentRefsFn = func(params *installParams) (metadata.EnginesDepsMap, error) {
					core.isCancelled.Store(true)
					return metadata.EnginesDepsMap{}, nil
				}
				return core
			},
			wantErr: metadata.ErrCancelled.Error(),
		},
		{
			name: "returns remote population error",
			recipeText: `[dependency]
  testpkg = "1.2.3"
`,
			outputPath: func(tempDir string) string { return filepath.Join(tempDir, "pkg.lock") },
			setupCore: func(t *testing.T, tempDir string, manifestDir string, recipeFile string) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)

				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

				engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)
				engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return(nil, errors.New("remote lookup failed"))

				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					switch key {
					case "engines":
						return "archive conan", nil
					default:
						return "", nil
					}
				})

				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.splitIntoDependentRefsFn = func(params *installParams) (metadata.EnginesDepsMap, error) {
					return metadata.EnginesDepsMap{
						metadata.ConanEngine: {
							{
								Id:            "testpkg",
								Version:       "1.2.3",
								InstallerType: metadata.ConanEngine,
								PackageType:   metadata.PackageTypeSoftware,
								Reference:     "testpkg/1.2.3@silabs#rev123",
							},
						},
					}, nil
				}
				return core
			},
			wantErr: "remote lookup failed",
		},
		{
			name: "returns write lock error",
			recipeText: `version = "1"

[dependency]
  testpkg = "1.2.3"

[engine]
  conan-repos = ["https://example.com/conan-main"]
`,
			// Parent directory is missing so OSCreate fails after the .lock extension check.
			outputPath: func(tempDir string) string { return filepath.Join(tempDir, "missing-dir", "pkg.lock") },
			setupCore: func(t *testing.T, tempDir string, manifestDir string, recipeFile string) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)

				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

				engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)

				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					switch key {
					case "engines":
						return "archive conan", nil
					default:
						return "", nil
					}
				})

				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.splitIntoDependentRefsFn = func(params *installParams) (metadata.EnginesDepsMap, error) {
					return metadata.EnginesDepsMap{
						metadata.ConanEngine: {
							{
								Id:            "testpkg",
								Version:       "1.2.3",
								InstallerType: metadata.ConanEngine,
								PackageType:   metadata.PackageTypeSoftware,
								Reference:     "testpkg/1.2.3@silabs#rev123",
							},
						},
					}, nil
				}
				return core
			},
			wantErr: "Error while creating lock file",
		},
		{
			name: "returns non json success output",
			recipeText: `version = "1"

[dependency]
  testpkg = "1.2.3"

[engine]
  conan-repos = ["https://example.com/conan-main"]
`,
			outputPath: func(tempDir string) string { return filepath.Join(tempDir, "custom.lock") },
			setupCore: func(t *testing.T, tempDir string, manifestDir string, recipeFile string) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)

				assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
				assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(manifestDir, nil)

				engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)

				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				expectLockPathUtilMocks(utilMock)
				utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					switch key {
					case "engines":
						return "archive conan", nil
					default:
						return "", nil
					}
				})

				core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
				core.lockCoreFn = doLockCoreTest
				core.splitIntoDependentRefsFn = func(params *installParams) (metadata.EnginesDepsMap, error) {
					return metadata.EnginesDepsMap{
						metadata.ConanEngine: {
							{
								Id:            "testpkg",
								Version:       "1.2.3",
								InstallerType: metadata.ConanEngine,
								PackageType:   metadata.PackageTypeSoftware,
								Reference:     "testpkg/1.2.3@silabs#rev123",
							},
						},
					}, nil
				}
				return core
			},
			wantRes: "Lock file created: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := slttestlib.TempDir(t)
			defer os.RemoveAll(tempDir)
			manifestPkgs := []metadata.Package{
				{Id: "testpkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
			}

			recipeFile := filepath.Join(tempDir, "pkg.slt")
			require.NoError(t, os.WriteFile(recipeFile, []byte(tt.recipeText), 0o644))

			core := tt.setupCore(t, tempDir, manifestDir, recipeFile)
			core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
				return manifestPkgs, nil
			}

			outputPath := tt.outputPath(tempDir)
			res, err := core.LockCreate(Args{
				metadata.ArgFileName: recipeFile,
				metadata.ArgOutput:   outputPath,
			})

			if tt.wantErr != "" {
				assert.Equal(t, "", res)
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantRes+outputPath, res)
			assert.FileExists(t, outputPath)
		})
	}
}

func TestFlattenLockCreateDependencies(t *testing.T) {
	tests := []struct {
		name  string
		input metadata.EnginesDepsMap
		want  []metadata.Dependency
	}{
		{
			name:  "handles empty dependency map",
			input: metadata.EnginesDepsMap{},
			want:  []metadata.Dependency{},
		},
		{
			name: "concatenates every engine dependency without sorting",
			input: metadata.EnginesDepsMap{
				metadata.ConanEngine: {
					{Id: "b", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "b/1.0.0@silabs#2"},
					{Id: "a", Version: "2.0.0", InstallerType: metadata.ConanEngine, Reference: "a/2.0.0@silabs#1"},
					{Id: "a", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "a/1.0.0@silabs#2"},
				},
				metadata.ArchiveEngine: {
					{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "a/1.0.0"},
					{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "a/1.0.0-alt"},
				},
			},
			want: []metadata.Dependency{
				{Id: "b", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "b/1.0.0@silabs#2"},
				{Id: "a", Version: "2.0.0", InstallerType: metadata.ConanEngine, Reference: "a/2.0.0@silabs#1"},
				{Id: "a", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "a/1.0.0@silabs#2"},
				{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "a/1.0.0"},
				{Id: "a", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "a/1.0.0-alt"},
			},
		},
		{
			name: "preserves per-engine slices and includes all engines",
			input: metadata.EnginesDepsMap{
				metadata.ConanEngine: {
					{Id: "boards", Version: "1.1.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.1.0"},
					{Id: "base_sdk", Version: "2026.6.0", InstallerType: metadata.ConanEngine, Reference: "base_sdk/2026.6.0"},
				},
				metadata.ArchiveEngine: {
					{Id: "slc_cli_base", Version: "6.0.11", InstallerType: metadata.ArchiveEngine, Reference: "slc_cli_base/6.0.11"},
					{Id: "java21", Version: "21.0.5", InstallerType: metadata.ArchiveEngine, Reference: "java21/21.0.5"},
					{Id: "commander", Version: "1.24.3", InstallerType: metadata.ArchiveEngine, Reference: "commander/1.24.3"},
				},
			},
			want: []metadata.Dependency{
				{Id: "boards", Version: "1.1.0", InstallerType: metadata.ConanEngine, Reference: "boards/1.1.0"},
				{Id: "base_sdk", Version: "2026.6.0", InstallerType: metadata.ConanEngine, Reference: "base_sdk/2026.6.0"},
				{Id: "slc_cli_base", Version: "6.0.11", InstallerType: metadata.ArchiveEngine, Reference: "slc_cli_base/6.0.11"},
				{Id: "java21", Version: "21.0.5", InstallerType: metadata.ArchiveEngine, Reference: "java21/21.0.5"},
				{Id: "commander", Version: "1.24.3", InstallerType: metadata.ArchiveEngine, Reference: "commander/1.24.3"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := flattenLockCreateDependencies(tt.input)
			// Order across engines follows map iteration and is not part of the contract.
			assert.ElementsMatch(t, tt.want, actual)
		})
	}
}

func TestFormatLockCreateOutput(t *testing.T) {
	tests := []struct {
		name     string
		lockFile string
		isJSON   bool
		want     string
	}{
		{
			name:     "returns plain text output",
			lockFile: "C:/temp/pkg.lock",
			isJSON:   false,
			want:     "Lock file created: C:/temp/pkg.lock",
		},
		{
			name:     "returns json output",
			lockFile: "C:/temp/pkg.lock",
			isJSON:   true,
			want:     "{\n \"lock\": \"C:/temp/pkg.lock\"\n}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := formatLockCreateOutput(tt.lockFile, tt.isJSON)
			require.NoError(t, err)
			assert.Equal(t, tt.want, actual)
		})
	}
}

func TestFillMissingLockPackageTypesFromAssets(t *testing.T) {
	pkgTypes := []metadata.PkgTypes{
		{Id: "cmake", PackageType: metadata.PackageTypeApack},
		{Id: "ninja", PackageType: metadata.PackageTypeApack},
		{Id: "gcc-arm-none-eabi", PackageType: metadata.PackageTypeToolchain},
	}

	tests := []struct {
		name     string
		pkgs     []metadata.RecipePackage
		pkgTypes []metadata.PkgTypes
		want     []metadata.RecipePackage
	}{
		{
			name: "fills empty types from assets by id",
			pkgs: []metadata.RecipePackage{
				{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine},
				{Id: "ninja", Version: "1.12.1", InstallerType: metadata.ConanEngine},
				{Id: "gcc-arm-none-eabi", Version: "14.2.rel1", InstallerType: metadata.ConanEngine},
			},
			pkgTypes: pkgTypes,
			want: []metadata.RecipePackage{
				{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeApack},
				{Id: "ninja", Version: "1.12.1", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeApack},
				{Id: "gcc-arm-none-eabi", Version: "14.2.rel1", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeToolchain},
			},
		},
		{
			name: "preserves already set types",
			pkgs: []metadata.RecipePackage{
				{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
				{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
			},
			pkgTypes: pkgTypes,
			want: []metadata.RecipePackage{
				{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
				{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
			},
		},
		{
			name: "leaves unknown ids empty",
			pkgs: []metadata.RecipePackage{
				{Id: "unknown-pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine},
			},
			pkgTypes: pkgTypes,
			want: []metadata.RecipePackage{
				{Id: "unknown-pkg", Version: "1.0.0", InstallerType: metadata.ConanEngine},
			},
		},
		{
			name:     "no-op on empty package list",
			pkgs:     nil,
			pkgTypes: pkgTypes,
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fillMissingLockPackageTypesFromAssets(tt.pkgs, tt.pkgTypes)
			assert.Equal(t, tt.want, tt.pkgs)
		})
	}
}

func TestEnrichLockPackagesPackageTypes(t *testing.T) {
	tests := []struct {
		name            string
		pkgs            []metadata.RecipePackage
		assetContent    string
		assetSyncErr    error
		wantErr         string
		wantTypes       map[string]string
		expectAssetCall bool
	}{
		{
			name: "skips asset load when all types are already set",
			pkgs: []metadata.RecipePackage{
				{Id: "aiml", Version: "3.0.0", PackageType: metadata.PackageTypeSdk},
			},
			expectAssetCall: false,
			wantTypes: map[string]string{
				"aiml": metadata.PackageTypeSdk,
			},
		},
		{
			name: "fills missing types from packages_types asset",
			pkgs: []metadata.RecipePackage{
				{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine},
				{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
				{Id: "gcc-arm-none-eabi", Version: "14.2.rel1", InstallerType: metadata.ConanEngine},
			},
			assetContent: `[
  {"id":"cmake","packageType":"apack"},
  {"id":"gcc-arm-none-eabi","packageType":"toolchain"}
]`,
			expectAssetCall: true,
			wantTypes: map[string]string{
				"cmake":             metadata.PackageTypeApack,
				"aiml":              metadata.PackageTypeSdk,
				"gcc-arm-none-eabi": metadata.PackageTypeToolchain,
			},
		},
		{
			name: "returns error when asset sync fails and enrichment is needed",
			pkgs: []metadata.RecipePackage{
				{Id: "cmake", Version: "3.30.2"},
			},
			assetSyncErr:    errors.New("asset sync failed"),
			expectAssetCall: true,
			wantErr:         "could not enrich lock package types",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
			if tt.expectAssetCall {
				if tt.assetSyncErr != nil {
					assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return("", tt.assetSyncErr)
				} else {
					pkgTypesFile := filepath.Join(slttestlib.TempDir(t), "packages_types.json")
					require.NoError(t, os.WriteFile(pkgTypesFile, []byte(tt.assetContent), 0o644))
					assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return(pkgTypesFile, nil)
				}
			}

			core := NewCoreExt(assetsMock, util.NewSystemAPI(), nil, nil, apack.NewApackAPI())
			err := core.enrichLockPackagesPackageTypes(tt.pkgs)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			for _, pkg := range tt.pkgs {
				assert.Equal(t, tt.wantTypes[pkg.Id], pkg.PackageType, "package %s", pkg.Id)
			}
		})
	}
}

func TestLockCreateFillsMissingPackageTypesFromAssets(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tempDir := slttestlib.TempDir(t)
	defer os.RemoveAll(tempDir)

	pkgTypesFile := filepath.Join(tempDir, "packages_types.json")
	require.NoError(t, os.WriteFile(pkgTypesFile, []byte(`[
  {"id":"cmake","packageType":"apack"},
  {"id":"ninja","packageType":"apack"},
  {"id":"gcc-arm-none-eabi","packageType":"toolchain"}
]`), 0o644))

	manifestPkgs := []metadata.Package{
		{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
	}
	recipeFile := filepath.Join(tempDir, "aiml.slt")
	require.NoError(t, os.WriteFile(recipeFile, []byte(`version = "0"

[dependency]
  aiml = "3.0.0"

[engine]
  conan-repos = ["https://example.com/conan-main"]
`), 0o644))

	assetsMock := mockAssets.NewMockAssetsAPI(ctrl)
	assetsMock.EXPECT().SyncAssetByType("assetsPkgTypes").Times(1).Return(pkgTypesFile, nil)
	assetsMock.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return(tempDir, nil)

	engineManagerMock := mockEngine.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetInstalledEngines().AnyTimes().Return(nil, nil)

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	expectLockPathUtilMocks(utilMock)
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilMock.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		switch key {
		case "engines":
			return "archive conan", nil
		default:
			return "", nil
		}
	})

	core := NewCoreExt(assetsMock, util.NewSystemAPI(), engineManagerMock, utilMock, apack.NewApackAPI())
	core.lockCoreFn = doLockCoreTest
	core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
		return manifestPkgs, nil
	}
	core.splitIntoDependentRefsFn = func(params *installParams) (metadata.EnginesDepsMap, error) {
		return metadata.EnginesDepsMap{
			metadata.ConanEngine: {
				{Id: "aiml", Version: "3.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk, Reference: "aiml/3.0.0@silabs#rev"},
				{Id: "cmake", Version: "3.30.2", InstallerType: metadata.ConanEngine, Reference: "cmake/3.30.2@silabs#rev"},
				{Id: "ninja", Version: "1.12.1", InstallerType: metadata.ConanEngine, Reference: "ninja/1.12.1@silabs#rev"},
				{Id: "gcc-arm-none-eabi", Version: "14.2.rel1", InstallerType: metadata.ConanEngine, Reference: "gcc-arm-none-eabi/14.2.rel1@silabs#rev"},
			},
		}, nil
	}

	res, err := core.LockCreate(Args{
		metadata.ArgFileName:   recipeFile,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)

	var output map[string]string
	require.NoError(t, json.Unmarshal([]byte(res), &output))
	lockFile := filepath.Join(tempDir, "aiml.lock")
	assert.Equal(t, lockFile, output["lock"])

	lockRecipe, err := core.ReadRecipeFile(lockFile)
	require.NoError(t, err)
	require.Len(t, lockRecipe.Packages, 4)

	byID := map[string]metadata.RecipePackage{}
	for _, pkg := range lockRecipe.Packages {
		byID[pkg.Id] = pkg
	}
	assert.Equal(t, metadata.PackageTypeSdk, byID["aiml"].PackageType)
	assert.Equal(t, metadata.PackageTypeApack, byID["cmake"].PackageType)
	assert.Equal(t, metadata.PackageTypeApack, byID["ninja"].PackageType)
	assert.Equal(t, metadata.PackageTypeToolchain, byID["gcc-arm-none-eabi"].PackageType)
}

func TestLockCreateReleaseStreamHandoff(t *testing.T) {
	tests := []struct {
		name          string
		releaseStream string
		wantRef       string
	}{
		{
			name:          "forwards recipe release stream and writes stream-qualified ref",
			releaseStream: "2026-12",
			wantRef:       "testpkg/1.2.3@silabs/2026-12#rev123",
		},
		{
			name:    "omitted release stream preserves existing behavior",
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

			_, err := core.LockCreate(Args{metadata.ArgFileName: recipeFile})
			require.NoError(t, err)

			lockRecipe, err := core.ReadRecipeFile(lockFile)
			require.NoError(t, err)
			assert.Equal(t, lockSchemaVersionV2, lockRecipe.Version)
			assert.Empty(t, lockRecipe.ReleaseStream)
			assert.False(t, lockRecipe.ReleaseStreamPresent)
			require.Len(t, lockRecipe.Packages, 1)
			assert.Equal(t, tt.wantRef, lockRecipe.Packages[0].Reference)

			lockContent, err := os.ReadFile(lockFile)
			require.NoError(t, err)
			assert.NotContains(t, string(lockContent), "release-stream")
		})
	}
}
