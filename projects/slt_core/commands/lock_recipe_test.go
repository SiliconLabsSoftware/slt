/*******************************************************************************
 * @file
 * @brief Tests verification and construction of locked recipe manifests.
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
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/apack"
	"slt/slt_libs/engine_data"
	mockEngine "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestDefaultCoreLockFilePath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "returns existing lock path unchanged",
			input:    `C:\temp\pkg.lock`,
			expected: `C:\temp\pkg.lock`,
		},
		{
			name:     "derives lock name from recipe path",
			input:    `C:\temp\pkg.slt`,
			expected: `C:\temp\pkg.lock`,
		},
		{
			name:     "derives lock name from extensionless path",
			input:    `C:\temp\pkg`,
			expected: `C:\temp\pkg.lock`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, defaultCoreLockFilePath(tt.input))
		})
	}
}

func TestSetRemotes(t *testing.T) {
	tests := []struct {
		name        string
		engine      string
		recipe      *metadata.Recipe
		repos       []string
		assertState func(t *testing.T, recipe *metadata.Recipe)
	}{
		{
			name:   "nil recipe is ignored",
			engine: metadata.ConanEngine,
			recipe: nil,
			repos:  []string{"https://example.com/conan"},
			assertState: func(t *testing.T, recipe *metadata.Recipe) {
				assert.Nil(t, recipe)
			},
		},
		{
			name:   "sets conan repos",
			engine: metadata.ConanEngine,
			recipe: &metadata.Recipe{},
			repos:  []string{"https://example.com/conan"},
			assertState: func(t *testing.T, recipe *metadata.Recipe) {
				assert.Equal(t, []string{"https://example.com/conan"}, recipe.ConanRepos)
			},
		},
		{
			name:   "sets archive repos",
			engine: metadata.ArchiveEngine,
			recipe: &metadata.Recipe{},
			repos:  []string{"https://example.com/archive"},
			assertState: func(t *testing.T, recipe *metadata.Recipe) {
				assert.Equal(t, []string{"https://example.com/archive"}, recipe.ArchiveRepos)
			},
		},
		{
			name:   "invalid field is ignored",
			engine: metadata.P2Engine,
			recipe: &metadata.Recipe{ConanRepos: []string{"keep"}},
			repos:  []string{"https://example.com/p2"},
			assertState: func(t *testing.T, recipe *metadata.Recipe) {
				assert.Equal(t, []string{"keep"}, recipe.ConanRepos)
				assert.Nil(t, recipe.ArchiveRepos)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRemotes(tt.engine, tt.recipe, tt.repos)
			tt.assertState(t, tt.recipe)
		})
	}
}

func TestPopulateMissingLockRecipeRemotesBranches(t *testing.T) {
	tests := []struct {
		name        string
		recipe      *metadata.Recipe
		lockPkgs    []metadata.RecipePackage
		setupCore   func(t *testing.T) *Core
		assertState func(t *testing.T, errs []error, recipe *metadata.Recipe)
	}{
		{
			name:   "nil recipe returns nil errors",
			recipe: nil,
			lockPkgs: []metadata.RecipePackage{
				{Id: "pkg", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				return NewCoreExt(nil, util.NewSystemAPI(), nil, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				assert.Nil(t, errs)
				assert.Nil(t, recipe)
			},
		},
		{
			name:   "empty lock packages returns nil errors",
			recipe: &metadata.Recipe{},
			setupCore: func(t *testing.T) *Core {
				return NewCoreExt(nil, util.NewSystemAPI(), nil, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				assert.Nil(t, errs)
				assert.Empty(t, recipe.ConanRepos)
			},
		},
		{
			name:   "existing remotes are preserved and skip engine lookup",
			recipe: &metadata.Recipe{ConanRepos: []string{"https://existing.example.com"}},
			lockPkgs: []metadata.RecipePackage{
				{Id: "pkg", InstallerType: metadata.ConanEngine},
				{Id: "ignored", InstallerType: ""},
				{Id: "dup", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				assert.Empty(t, errs)
				assert.Equal(t, []string{"https://existing.example.com"}, recipe.ConanRepos)
			},
		},
		{
			name:   "missing engine manager returns error",
			recipe: &metadata.Recipe{},
			lockPkgs: []metadata.RecipePackage{
				{Id: "pkg", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				return NewCoreExt(nil, util.NewSystemAPI(), nil, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				require.Len(t, errs, 1)
				assert.Contains(t, errs[0].Error(), "engine manager is not configured")
			},
		},
		{
			name:   "engine lookup failure is returned",
			recipe: &metadata.Recipe{},
			lockPkgs: []metadata.RecipePackage{
				{Id: "pkg", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManager.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return(nil, assert.AnError)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				require.Len(t, errs, 1)
				assert.ErrorIs(t, errs[0], assert.AnError)
			},
		},
		{
			name:   "empty engine info returns error",
			recipe: &metadata.Recipe{},
			lockPkgs: []metadata.RecipePackage{
				{Id: "pkg", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManager.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{}, nil)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				require.Len(t, errs, 1)
				assert.Contains(t, errs[0].Error(), "could not determine engine info for conan")
			},
		},
		{
			name:   "nil api in engine info returns error",
			recipe: &metadata.Recipe{},
			lockPkgs: []metadata.RecipePackage{
				{Id: "pkg", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManager.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{Name: metadata.ConanEngine}}, nil)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				require.Len(t, errs, 1)
				assert.Contains(t, errs[0].Error(), "could not determine engine info for conan")
			},
		},
		{
			name:   "remotes failure stores empty slice",
			recipe: &metadata.Recipe{},
			lockPkgs: []metadata.RecipePackage{
				{Id: "pkg", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				engineAPI := mockEngine.NewMockEngineAPI(ctrl)
				engineAPI.EXPECT().Remotes().Return(nil, assert.AnError)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManager.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
					Name: metadata.ConanEngine,
					API:  engineAPI,
				}}, nil)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				require.Len(t, errs, 1)
				assert.ErrorIs(t, errs[0], assert.AnError)
				assert.Equal(t, []string{}, recipe.ConanRepos)
			},
		},
		{
			name: "successful population across multiple engines",
			recipe: &metadata.Recipe{
				Settings: map[string]string{
					addArchiveRemotesSetting: "true",
				},
			},
			lockPkgs: []metadata.RecipePackage{
				{Id: "a", InstallerType: metadata.ConanEngine},
				{Id: "b", InstallerType: metadata.ArchiveEngine},
				{Id: "dup", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				conanAPI := mockEngine.NewMockEngineAPI(ctrl)
				conanAPI.EXPECT().Remotes().Return([]string{"https://conan.example.com"}, nil)
				archiveAPI := mockEngine.NewMockEngineAPI(ctrl)
				archiveAPI.EXPECT().Remotes().Return([]string{"https://archive.example.com"}, nil)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManager.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
					Name: metadata.ConanEngine,
					API:  conanAPI,
				}}, nil)
				engineManager.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
					Name: metadata.ArchiveEngine,
					API:  archiveAPI,
				}}, nil)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			assertState: func(t *testing.T, errs []error, recipe *metadata.Recipe) {
				assert.Empty(t, errs)
				assert.Equal(t, []string{"https://conan.example.com"}, recipe.ConanRepos)
				assert.Equal(t, []string{"https://archive.example.com"}, recipe.ArchiveRepos)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core := tt.setupCore(t)
			errs := core.populateMissingLockRecipeRemotes(tt.recipe, nil, tt.lockPkgs)
			tt.assertState(t, errs, tt.recipe)
		})
	}
}

func TestWriteLockRecipeAndFormatLockLocationJSON(t *testing.T) {
	t.Run("write lock recipe saves file", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		utilMock := mockUtil.NewMockUtilAPI(ctrl)
		utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
		utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)

		core := NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
		tempDir := slttestlib.TempDir(t)
		lockFile := tempDir + `\pkg.lock`
		recipe := &metadata.Recipe{
			Version: 1,
			Packages: []metadata.RecipePackage{
				{Id: "pkg", Version: "1.2.3", InstallerType: metadata.ConanEngine, Reference: "pkg/1.2.3@silabs#rev"},
			},
		}

		err := core.writeLockRecipe(lockFile, recipe)
		require.NoError(t, err)

		saved, err := core.ReadRecipeFile(lockFile)
		require.NoError(t, err)
		assert.Equal(t, 1, saved.Version)
		require.Len(t, saved.Packages, 1)
		assert.Equal(t, "pkg", saved.Packages[0].Id)
	})

	t.Run("format lock location json returns expected payload", func(t *testing.T) {
		actual, err := formatLockLocationJSON(`C:\temp\pkg.lock`)
		require.NoError(t, err)
		assert.Equal(t, "{\n \"lock\": \"C:\\\\temp\\\\pkg.lock\"\n}", actual)
	})
}

func TestShouldAddArchiveRemotesToGeneratedLock(t *testing.T) {
	tests := []struct {
		name   string
		recipe *metadata.Recipe
		want   bool
	}{
		{
			name:   "nil recipe disables archive remotes",
			recipe: nil,
			want:   false,
		},
		{
			name:   "missing settings disables archive remotes",
			recipe: &metadata.Recipe{},
			want:   false,
		},
		{
			name: "missing flag disables archive remotes",
			recipe: &metadata.Recipe{
				Settings: map[string]string{
					metadata.DependencyCheckSetting: "true",
				},
			},
			want: false,
		},
		{
			name: "strict true enables archive remotes",
			recipe: &metadata.Recipe{
				Settings: map[string]string{
					addArchiveRemotesSetting: "true",
				},
			},
			want: true,
		},
		{
			name: "other values disable archive remotes",
			recipe: &metadata.Recipe{
				Settings: map[string]string{
					addArchiveRemotesSetting: "True",
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, shouldAddArchiveRemotesToGeneratedLock(tt.recipe))
		})
	}
}

func TestBuildLockRecipeArchiveRemotesSetting(t *testing.T) {
	lockPkgs := []metadata.RecipePackage{
		{Id: "archive-pkg", Version: "1.2.3", InstallerType: metadata.ArchiveEngine},
	}

	tests := []struct {
		name        string
		userRecipe  *metadata.Recipe
		wantArchive []string
		wantConan   []string
	}{
		{
			name: "archive remotes omitted by default",
			userRecipe: &metadata.Recipe{
				ConanRepos:   []string{"https://conan.example.com"},
				ArchiveRepos: []string{"https://archive.example.com"},
				Settings: map[string]string{
					metadata.DependencyCheckSetting: "true",
				},
			},
			wantArchive: nil,
			wantConan:   []string{"https://conan.example.com"},
		},
		{
			name: "archive remotes included when enabled on user recipe",
			userRecipe: &metadata.Recipe{
				ConanRepos:   []string{"https://conan.example.com"},
				ArchiveRepos: []string{"https://archive.example.com"},
				Settings: map[string]string{
					addArchiveRemotesSetting: "true",
				},
				EngineSettings: map[string]string{
					"conan.compiler.version": "14.2.rel1",
				},
			},
			wantArchive: []string{"https://archive.example.com"},
			wantConan:   []string{"https://conan.example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildLockRecipe(tt.userRecipe, lockPkgs)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantArchive, got.ArchiveRepos)
			assert.Equal(t, tt.wantConan, got.ConanRepos)
			assert.Empty(t, got.Settings)
			assert.Empty(t, got.EngineSettings)
			assert.Equal(t, lockPkgs, got.Packages)
		})
	}
}

func TestPopulateMissingLockRecipeRemotesArchiveSetting(t *testing.T) {
	tests := []struct {
		name        string
		recipe      *metadata.Recipe
		lockPkgs    []metadata.RecipePackage
		setupCore   func(t *testing.T) *Core
		wantArchive []string
		wantConan   []string
		wantErrs    int
	}{
		{
			name: "archive remotes skipped when setting disabled",
			recipe: &metadata.Recipe{
				Settings: map[string]string{},
			},
			lockPkgs: []metadata.RecipePackage{
				{Id: "archive-pkg", InstallerType: metadata.ArchiveEngine},
				{Id: "conan-pkg", InstallerType: metadata.ConanEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				conanAPI := mockEngine.NewMockEngineAPI(ctrl)
				conanAPI.EXPECT().Remotes().Return([]string{"https://conan.example.com"}, nil)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManager.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
					Name: metadata.ConanEngine,
					API:  conanAPI,
				}}, nil)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			wantArchive: nil,
			wantConan:   []string{"https://conan.example.com"},
			wantErrs:    0,
		},
		{
			name: "archive remotes populated when setting enabled",
			recipe: &metadata.Recipe{
				Settings: map[string]string{
					addArchiveRemotesSetting: "true",
				},
			},
			lockPkgs: []metadata.RecipePackage{
				{Id: "archive-pkg", InstallerType: metadata.ArchiveEngine},
			},
			setupCore: func(t *testing.T) *Core {
				ctrl := gomock.NewController(t)
				t.Cleanup(ctrl.Finish)
				archiveAPI := mockEngine.NewMockEngineAPI(ctrl)
				archiveAPI.EXPECT().Remotes().Return([]string{"https://archive.example.com"}, nil)
				engineManager := mockEngine.NewMockEngineManagerAPI(ctrl)
				engineManager.EXPECT().GetEngines(metadata.ArchiveEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{
					Name: metadata.ArchiveEngine,
					API:  archiveAPI,
				}}, nil)
				return NewCoreExt(nil, util.NewSystemAPI(), engineManager, nil, apack.NewApackAPI())
			},
			wantArchive: []string{"https://archive.example.com"},
			wantConan:   nil,
			wantErrs:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core := tt.setupCore(t)
			errs := core.populateMissingLockRecipeRemotes(tt.recipe, nil, tt.lockPkgs)
			require.Len(t, errs, tt.wantErrs)
			assert.Equal(t, tt.wantArchive, tt.recipe.ArchiveRepos)
			assert.Equal(t, tt.wantConan, tt.recipe.ConanRepos)
		})
	}
}

func TestVerifyLock(t *testing.T) {
	tests := []struct {
		name       string
		lockRecipe *metadata.Recipe
		wantErr    string
	}{
		{
			name:       "nil lock recipe",
			lockRecipe: nil,
			wantErr:    "verify lock: lock recipe is nil",
		},
		{
			name:       "empty packages",
			lockRecipe: &metadata.Recipe{},
		},
		{
			name: "archive only ignored",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{Id: "sdm", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
				},
			},
		},
		{
			name: "conan with valid ref and remotes",
			lockRecipe: &metadata.Recipe{
				ConanRepos: []string{"https://conan.example.com"},
				Packages: []metadata.RecipePackage{
					{
						Id:            "aiml",
						Version:       "3.0.0-rc.5",
						InstallerType: metadata.ConanEngine,
						Reference:     "aiml/3.0.0-rc.5@silabs#12634312555de617c720738640ca4ffe522dcd6c",
					},
				},
			},
		},
		{
			name: "conan missing ref",
			lockRecipe: &metadata.Recipe{
				ConanRepos: []string{"https://conan.example.com"},
				Packages: []metadata.RecipePackage{
					{Id: "aiml", Version: "3.0.0-rc.5", InstallerType: metadata.ConanEngine},
				},
			},
			wantErr: "verify lock: package aiml/3.0.0-rc.5 is missing ref",
		},
		{
			name: "conan whitespace-only ref",
			lockRecipe: &metadata.Recipe{
				ConanRepos: []string{"https://conan.example.com"},
				Packages: []metadata.RecipePackage{
					{
						Id:            "aiml",
						Version:       "3.0.0-rc.5",
						InstallerType: metadata.ConanEngine,
						Reference:     "   ",
					},
				},
			},
			wantErr: "verify lock: package aiml/3.0.0-rc.5 is missing ref",
		},
		{
			name: "mixed packages fails on first missing conan ref",
			lockRecipe: &metadata.Recipe{
				ConanRepos: []string{"https://conan.example.com"},
				Packages: []metadata.RecipePackage{
					{Id: "sdm", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
					{
						Id:            "ok",
						Version:       "1.0.0",
						InstallerType: metadata.ConanEngine,
						Reference:     "ok/1.0.0@silabs#abc",
					},
					{Id: "bad", Version: "2.0.0", InstallerType: "Conan", Reference: ""},
				},
			},
			wantErr: "verify lock: package bad/2.0.0 is missing ref",
		},
		{
			name: "conan pkgs without conan-repos",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:            "aiml",
						Version:       "3.0.0",
						InstallerType: metadata.ConanEngine,
						Reference:     "aiml/3.0.0@silabs#abc",
					},
				},
			},
			wantErr: "verify lock: remotes are not specified for Conan pkgs",
		},
		{
			name: "conan pkgs with empty conan-repos",
			lockRecipe: &metadata.Recipe{
				ConanRepos: []string{},
				Packages: []metadata.RecipePackage{
					{
						Id:            "aiml",
						Version:       "3.0.0",
						InstallerType: metadata.ConanEngine,
						Reference:     "aiml/3.0.0@silabs#abc",
					},
				},
			},
			wantErr: "verify lock: remotes are not specified for Conan pkgs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verifyLock(tt.lockRecipe)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.EqualError(t, err, tt.wantErr)
		})
	}
}

func TestBuildLockManifest(t *testing.T) {
	genericManifest := []metadata.Package{
		{
			Id:            "sdm",
			Version:       "1.0.0",
			InstallerType: metadata.ArchiveEngine,
			Label:         "SDM",
			Dependencies: []metadata.DependencyManifest{
				{Id: "zap", Version: "2.0.0"},
			},
		},
		{
			Id:            "zap",
			Version:       "2.0.0",
			InstallerType: metadata.ArchiveEngine,
			Label:         "ZAP",
		},
		{
			Id:            "aiml",
			Version:       "3.0.0-rc.5",
			InstallerType: metadata.ConanEngine,
		},
	}

	tests := []struct {
		name            string
		lockRecipe      *metadata.Recipe
		genericManifest []metadata.Package
		want            []metadata.Package
		wantErr         string
	}{
		{
			name:       "nil lock recipe",
			lockRecipe: nil,
			wantErr:    "build lock manifest: lock recipe is nil",
		},
		{
			name:       "empty lock packages",
			lockRecipe: &metadata.Recipe{},
			want:       []metadata.Package{},
		},
		{
			name: "conan packages ignored",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:            "aiml",
						Version:       "3.0.0-rc.5",
						InstallerType: metadata.ConanEngine,
						Reference:     "aiml/3.0.0-rc.5@silabs#abc",
					},
				},
			},
			genericManifest: genericManifest,
			want:            []metadata.Package{},
		},
		{
			name: "archive packages copied from generic manifest",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{Id: "sdm", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
					{Id: "zap", Version: "2.0.0", InstallerType: metadata.ArchiveEngine},
				},
			},
			genericManifest: genericManifest,
			want: []metadata.Package{
				genericManifest[0],
				genericManifest[1],
			},
		},
		{
			name: "deduplicates same archive id/version",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{Id: "sdm", Version: "1.0.0", InstallerType: metadata.ArchiveEngine},
					{Id: "sdm", Version: "1.0.0", InstallerType: "Archive"},
				},
			},
			genericManifest: genericManifest,
			want: []metadata.Package{
				genericManifest[0],
			},
		},
		{
			name: "missing archive package fails",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{Id: "missing", Version: "9.9.9", InstallerType: metadata.ArchiveEngine},
				},
			},
			genericManifest: genericManifest,
			wantErr:         `build lock manifest: package: "missing"; version: "9.9.9" not found in the manifest`,
		},
		{
			name: "version mismatch fails",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{Id: "sdm", Version: "9.9.9", InstallerType: metadata.ArchiveEngine},
				},
			},
			genericManifest: genericManifest,
			wantErr:         `build lock manifest: package: "sdm"; version "9.9.9" not found in the manifest`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildLockManifest(tt.lockRecipe, tt.genericManifest)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

/*
Test Case: verifies that non-archive lock references are grouped
by engine with their package type represented as the dependency child value.
*/
func TestCollectLockRefsByEngine(t *testing.T) {
	// Define inputs (lockRecipe) and their expected results (want).
	tests := []struct {
		name       string
		lockRecipe *metadata.Recipe
		want       map[string][]engine_data.ConanDeps
	}{
		{
			name:       "nil lock recipe",
			lockRecipe: nil,
			want:       map[string][]engine_data.ConanDeps{},
		},
		{
			name:       "empty packages",
			lockRecipe: &metadata.Recipe{},
			want:       map[string][]engine_data.ConanDeps{},
		},
		{
			name: "archive packages ignored",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{
						Id:            "sdm",
						Version:       "1.0.0",
						InstallerType: metadata.ArchiveEngine,
						Reference:     "sdm/1.0.0",
					},
				},
			},
			want: map[string][]engine_data.ConanDeps{},
		},
		{
			name: "groups non-archive refs by lowercased engine",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{Id: "sdm", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "sdm/1.0.0"},
					{
						Id:            "cmsis_dsp",
						Version:       "1.16.2",
						InstallerType: metadata.ConanEngine,
						PackageType:   metadata.PackageTypeSdk,
						Reference:     "cmsis_dsp/1.16.2@silabs#5d5a4fc17f804c27f212a7050eb50f5ffa53d5d8",
					},
					{
						Id:            "compute",
						Version:       "6.0.0-rc.5",
						InstallerType: "Conan",
						PackageType:   metadata.PackageTypeSdk,
						Reference:     "compute/6.0.0-rc.5@silabs#12634312555de617c720738640ca4ffe522dcd6c",
					},
					{
						Id:            "myrepo",
						Version:       "1.0.0",
						InstallerType: "git",
						PackageType:   metadata.PackageTypeSdk,
						Reference:     "myrepo@abcdef",
					},
					{
						Id:            "freertos",
						Version:       "1.1.0",
						InstallerType: metadata.ConanEngine,
						PackageType:   metadata.PackageTypeSdk,
						Reference:     " freertos/1.1.0@silabs#be38adcbcedd1ae236a70a9d2c66d908 ",
					},
				},
			},
			want: map[string][]engine_data.ConanDeps{
				"conan": {
					{Ref: "cmsis_dsp/1.16.2@silabs#5d5a4fc17f804c27f212a7050eb50f5ffa53d5d8", Child: metadata.PackageTypeSdk},
					{Ref: "compute/6.0.0-rc.5@silabs#12634312555de617c720738640ca4ffe522dcd6c", Child: metadata.PackageTypeSdk},
					{Ref: "freertos/1.1.0@silabs#be38adcbcedd1ae236a70a9d2c66d908", Child: metadata.PackageTypeSdk},
				},
				"git": {{Ref: "myrepo@abcdef", Child: metadata.PackageTypeSdk}},
			},
		},
		{
			name: "skips empty and whitespace-only refs",
			lockRecipe: &metadata.Recipe{
				Packages: []metadata.RecipePackage{
					{Id: "empty", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: ""},
					{Id: "spaces", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "   "},
					{
						Id:            "ok",
						Version:       "1.0.0",
						InstallerType: metadata.ConanEngine,
						Reference:     "ok/1.0.0@silabs#abc",
					},
				},
			},
			want: map[string][]engine_data.ConanDeps{
				"conan": {{Ref: "ok/1.0.0@silabs#abc"}},
			},
		},
	}

	// Run each grouping scenario.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Compare the expected and grouped lock references.
			assert.Equal(t, tt.want, collectLockRefsByEngine(tt.lockRecipe))
		})
	}
}

func TestSaveLockFile(t *testing.T) {
	utilMockSetup := func(t *testing.T) *Core {
		t.Helper()
		ctrl := gomock.NewController(t)
		utilMock := mockUtil.NewMockUtilAPI(ctrl)
		utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
		utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
		return NewCoreExt(nil, util.NewSystemAPI(), nil, utilMock, apack.NewApackAPI())
	}

	t.Run("rejects non-.lock filename", func(t *testing.T) {
		core := utilMockSetup(t)
		err := core.SaveLockFile(filepath.Join(slttestlib.TempDir(t), "pkg.slt"), &metadata.Recipe{Version: 2})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "accepts only a .lock file")
	})

	t.Run("sorts by installer id version reference, drops archive ref, keeps conan ref, omits settings, leaves caller unchanged", func(t *testing.T) {
		core := utilMockSetup(t)
		lockPath := filepath.Join(slttestlib.TempDir(t), "pkg.lock")
		original := &metadata.Recipe{
			Version: 2,
			Packages: []metadata.RecipePackage{
				{Id: "b-conan", Version: "2.0.0", InstallerType: metadata.ConanEngine, Reference: "b-conan/2.0.0@silabs#rev"},
				{Id: "z-archive", Version: "9.0.0", InstallerType: metadata.ArchiveEngine, Reference: "z-archive/9.0.0"},
				{Id: "a-archive", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "a-archive/1.0.0"},
				{Id: "a-conan", Version: "1.0.0", InstallerType: metadata.ConanEngine, Reference: "a-conan/1.0.0@silabs#rev"},
				{Id: "a-archive", Version: "2.0.0", InstallerType: metadata.ArchiveEngine, Reference: "a-archive/2.0.0"},
			},
			Settings: map[string]string{
				metadata.DependencyCheckSetting: "true",
			},
			EngineSettings: map[string]string{
				"conan.compiler.version": "14.2.rel1",
			},
		}
		callerBefore := slices.Clone(original.Packages)
		settingsBefore := map[string]string{metadata.DependencyCheckSetting: "true"}
		engineSettingsBefore := map[string]string{"conan.compiler.version": "14.2.rel1"}

		require.NoError(t, core.SaveLockFile(lockPath, original))

		assert.Equal(t, callerBefore, original.Packages)
		assert.Equal(t, settingsBefore, original.Settings)
		assert.Equal(t, engineSettingsBefore, original.EngineSettings)

		body, err := os.ReadFile(lockPath)
		require.NoError(t, err)
		text := string(body)
		assert.NotContains(t, text, "[settings]")
		assert.NotContains(t, text, "[conan.settings]")
		assert.NotContains(t, text, `ref = "a-archive/`)
		assert.NotContains(t, text, `ref = "z-archive/`)
		assert.Contains(t, text, `ref = "a-conan/1.0.0@silabs#rev"`)
		assert.Contains(t, text, `ref = "b-conan/2.0.0@silabs#rev"`)

		saved, err := core.ReadRecipeFile(lockPath)
		require.NoError(t, err)
		require.Len(t, saved.Packages, 5)
		assert.Equal(t, []string{"a-archive", "a-archive", "z-archive", "a-conan", "b-conan"},
			[]string{saved.Packages[0].Id, saved.Packages[1].Id, saved.Packages[2].Id, saved.Packages[3].Id, saved.Packages[4].Id})
		assert.Equal(t, []string{"1.0.0", "2.0.0", "9.0.0", "1.0.0", "2.0.0"},
			[]string{saved.Packages[0].Version, saved.Packages[1].Version, saved.Packages[2].Version, saved.Packages[3].Version, saved.Packages[4].Version})
		assert.Equal(t, metadata.ArchiveEngine, saved.Packages[0].InstallerType)
		assert.Equal(t, metadata.ArchiveEngine, saved.Packages[1].InstallerType)
		assert.Equal(t, metadata.ArchiveEngine, saved.Packages[2].InstallerType)
		assert.Equal(t, metadata.ConanEngine, saved.Packages[3].InstallerType)
		assert.Equal(t, metadata.ConanEngine, saved.Packages[4].InstallerType)
		assert.Empty(t, saved.Packages[0].Reference)
		assert.Empty(t, saved.Packages[1].Reference)
		assert.Empty(t, saved.Packages[2].Reference)
		assert.Equal(t, "a-conan/1.0.0@silabs#rev", saved.Packages[3].Reference)
		assert.Equal(t, "b-conan/2.0.0@silabs#rev", saved.Packages[4].Reference)
		assert.Empty(t, saved.Settings)
		assert.Empty(t, saved.EngineSettings)
	})

	t.Run("replaces existing lock file", func(t *testing.T) {
		core := utilMockSetup(t)
		lockPath := filepath.Join(slttestlib.TempDir(t), "pkg.lock")
		require.NoError(t, os.WriteFile(lockPath, []byte("stale-lock-content\n"), 0o644))
		require.NoError(t, core.SaveLockFile(lockPath, &metadata.Recipe{
			Version: 2,
			Packages: []metadata.RecipePackage{
				{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, Reference: "pkgA/1.0.0"},
			},
		}))
		body, err := os.ReadFile(lockPath)
		require.NoError(t, err)
		text := string(body)
		assert.NotContains(t, text, "stale-lock-content")
		assert.Contains(t, text, `version = 2`)
		assert.Contains(t, text, "pkgA")
		assert.NotContains(t, text, `ref = "pkgA/1.0.0"`)
	})
}

