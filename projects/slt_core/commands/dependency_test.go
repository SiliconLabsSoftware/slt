/*******************************************************************************
 * @file
 * @brief Tests assembly of package dependency graphs across engines.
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

package commands

import (
	"reflect"
	"testing"

	"slt/slt_core/metadata"
	enginesApi "slt/slt_engines/engines_api"
	enginesapi "slt/slt_engines/engines_api"
	mockEnginesapi "slt/slt_libs/mocks/engine"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Created by GitHub Copilot
// Minimal mock for metadata.Recipe with ArchiveRepos and ConanRepos fields
type testRecipe struct {
	ArchiveRepos []string
	ConanRepos   []string
}

func (r *testRecipe) ToRecipe() *metadata.Recipe {
	// Use reflect to set fields dynamically for test
	recipe := &metadata.Recipe{}
	recipeValue := reflect.ValueOf(recipe).Elem()
	archiveField := recipeValue.FieldByName("ArchiveRepos")
	if archiveField.IsValid() && archiveField.CanSet() {
		archiveField.Set(reflect.ValueOf(r.ArchiveRepos))
	}
	conanField := recipeValue.FieldByName("ConanRepos")
	if conanField.IsValid() && conanField.CanSet() {
		conanField.Set(reflect.ValueOf(r.ConanRepos))
	}
	return recipe
}

func TestGetRemotes_ArchiveRepos(t *testing.T) {
	test := &testRecipe{ArchiveRepos: []string{"a1", "a2"}}
	recipe := test.ToRecipe()
	remotes := getRemotes("archive", recipe)
	if len(remotes) != 2 || remotes[0] != "a1" || remotes[1] != "a2" {
		t.Fatalf("expected [a1 a2], got %v", remotes)
	}
}

func TestGetRemotes_ConanRepos(t *testing.T) {
	test := &testRecipe{ConanRepos: []string{"c1", "c2", "c3"}}
	recipe := test.ToRecipe()
	remotes := getRemotes("conan", recipe)
	if len(remotes) != 3 || remotes[2] != "c3" {
		t.Fatalf("expected [c1 c2 c3], got %v", remotes)
	}
}

func TestGetRemotes_InvalidField(t *testing.T) {
	test := &testRecipe{}
	recipe := test.ToRecipe()
	remotes := getRemotes("nonexistent", recipe)
	if remotes != nil {
		t.Fatalf("expected nil for invalid field, got %v", remotes)
	}
}

func TestGetRemotes_NilRecipe(t *testing.T) {
	remotes := getRemotes("archive", nil)
	if remotes != nil {
		t.Fatalf("expected nil for nil recipe, got %v", remotes)
	}
}

func TestWalkDependency_RecipePkgWithInstallerType(t *testing.T) {
	tests := []struct {
		name                  string
		crossBoundaryDep      metadata.Dependency
		recipePkg             metadata.RecipePackage
		expectedVersion       string
		expectedReference     string
		expectedInstallerType string
		manifest              []metadata.Package
	}{
		{
			name: "test 1: recipePkg overrides version and reference",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "2.0.0",
				Reference: "original-ref",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "2.0.0",
				Reference:     "recipe-ref",
				InstallerType: metadata.ArchiveEngine,
			},
			expectedVersion:       "2.0.0",
			expectedReference:     "recipe-ref",
			expectedInstallerType: metadata.ArchiveEngine,
			manifest:              []metadata.Package{},
		},
		{
			name: "test 2: latest dependency version",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "~",
				Reference: "",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "1.2.3",
				Reference:     "recipe-ref",
				InstallerType: metadata.ArchiveEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "5.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
			},
			expectedVersion:       "1.2.3",
			expectedReference:     "recipe-ref",
			expectedInstallerType: metadata.ArchiveEngine,
		},
		{
			name: "test 3: latest dependency, no version in recipePkg",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "~",
				Reference: "",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "",
				Reference:     "recipe-ref",
				InstallerType: metadata.ArchiveEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "5.0.0",
					InstallerType: metadata.ConanEngine,
				},
			},
			expectedVersion:       "5.0.0",
			expectedReference:     "",
			expectedInstallerType: metadata.ConanEngine,
		},
		{
			name: "test 4: dependency version does not match recipePkg version",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "5.0.0",
				Reference: "",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "3.4.5",
				Reference:     "recipe-ref",
				InstallerType: metadata.ArchiveEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "5.0.0",
					InstallerType: metadata.ConanEngine,
				},
			},
			expectedVersion:       "5.0.0",
			expectedReference:     "",
			expectedInstallerType: metadata.ConanEngine,
		},
		{
			name: "test 5: recipePkg with empty version",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "1.0.0",
				Reference: "original-ref",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "",
				Reference:     "recipe-ref",
				InstallerType: metadata.ArchiveEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
			},
			expectedVersion:       "1.0.0",
			expectedReference:     "",
			expectedInstallerType: metadata.ArchiveEngine,
		},
		{
			name: "test 6: take latest from recipe",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "~",
				Reference: "original-ref",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "1.2.3",
				Reference:     "recipe-ref",
				InstallerType: metadata.ArchiveEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "6.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
			},
			expectedVersion:       "1.2.3",
			expectedReference:     "recipe-ref",
			expectedInstallerType: metadata.ArchiveEngine,
		},
		{
			name: "test 7: take latest from manifest",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "~",
				Reference: "original-ref",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "",
				Reference:     "recipe-ref",
				InstallerType: metadata.ArchiveEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "6.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
				{
					Id:            "test-pkg",
					Version:       "7.0.0",
					InstallerType: metadata.ConanEngine,
				},
			},
			expectedVersion:       "7.0.0",
			expectedReference:     "",
			expectedInstallerType: metadata.ConanEngine,
		},
		{
			name: "test 8: recipe version mismatch, use manifest",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "1.0.0",
				Reference: "original-ref",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "2.0.0",
				Reference:     "",
				InstallerType: metadata.ArchiveEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
			},
			expectedVersion:       "1.0.0",
			expectedReference:     "",
			expectedInstallerType: metadata.ArchiveEngine,
		},
		{
			name: "test 9: recipe version empty, use manifest",
			crossBoundaryDep: metadata.Dependency{
				Id:        "test-pkg",
				Version:   "1.0.0",
				Reference: "original-ref",
			},
			recipePkg: metadata.RecipePackage{
				Id:            "test-pkg",
				Version:       "",
				Reference:     "",
				InstallerType: metadata.ConanEngine,
			},
			manifest: []metadata.Package{
				{
					Id:            "test-pkg",
					Version:       "1.0.0",
					InstallerType: metadata.ArchiveEngine,
				},
			},
			expectedVersion:       "1.0.0",
			expectedReference:     "",
			expectedInstallerType: metadata.ArchiveEngine,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core := &Core{}

			// Create dependency with CrossBoundary
			dep := metadata.Dependency{
				Id:            "parent-pkg",
				Version:       "1.0.0",
				InstallerType: metadata.ArchiveEngine,
				CrossBoundary: []metadata.Dependency{tt.crossBoundaryDep},
			}

			// Create userRecipe with the test recipePkg
			userRecipe := &metadata.Recipe{
				Packages: []metadata.RecipePackage{tt.recipePkg},
			}

			params := &installParams{
				userRecipe: userRecipe,
				manifest:   tt.manifest,
			}

			enginesData := make(enginesDataMap)

			err := core.walkDependency(&dep, params, enginesData)

			assert.NoError(t, err)

			// Verify the engine data was created with correct values
			data, ok := enginesData[tt.expectedInstallerType]
			assert.True(t, ok, "Expected engine data for %s", tt.expectedInstallerType)
			assert.Len(t, data.recipePkgs, 1)

			if len(data.recipePkgs) > 0 {
				addedPkg := data.recipePkgs[0]
				assert.Equal(t, tt.crossBoundaryDep.Id, addedPkg.Id)
				assert.Equal(t, tt.expectedVersion, addedPkg.Version)
				assert.Equal(t, tt.expectedReference, addedPkg.Reference)
				assert.Equal(t, tt.expectedInstallerType, addedPkg.InstallerType)
			} else {
				t.Fatalf("Expected recipePkgs to be not empty")
			}
		})
	}
}

func TestEnginesRefMap_findRef(t *testing.T) {
	t.Run("returns empty string when map is nil", func(t *testing.T) {
		var m enginesRefMap
		e := &m
		assert.Equal(t, "", e.findRef("foo", "1.0.0", metadata.ConanEngine))
	})

	t.Run("returns empty string when engine key is missing", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"other/1.0.0"},
		}
		e := &m
		assert.Equal(t, "", e.findRef("foo", "1.0.0", metadata.P2Engine))
	})

	t.Run("returns empty string when engine has refs but none match prefix", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"bar/1.0.0@u/c"},
		}
		e := &m
		assert.Equal(t, "", e.findRef("foo", "1.0.0", metadata.ConanEngine))
	})

	t.Run("matches by id only when version is empty", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"foo/9.9.9@u/c", "other/1.0.0"},
		}
		e := &m
		assert.Equal(t, "foo/9.9.9@u/c", e.findRef("foo", "", metadata.ConanEngine))
	})

	t.Run("matches id slash version when version set and not tilde-prefixed", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"foo/2.0.0@user/stable"},
		}
		e := &m
		assert.Equal(t, "foo/2.0.0@user/stable", e.findRef("foo", "2.0.0", metadata.ConanEngine))
	})

	t.Run("returns empty when id version search does not prefix ref", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"foo/1.0.0"},
		}
		e := &m
		assert.Equal(t, "", e.findRef("foo", "2.0.0", metadata.ConanEngine))
	})

	t.Run("version starting with tilde uses id prefix only not id slash version", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"foo/1.2.3@u/c"},
		}
		e := &m
		assert.Equal(t, "foo/1.2.3@u/c", e.findRef("foo", "~1.0", metadata.ConanEngine))
	})

	t.Run("returns first prefix match in slice order for that engine", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"foo/1.0.0", "foo/2.0.0"},
		}
		e := &m
		assert.Equal(t, "foo/1.0.0", e.findRef("foo", "", metadata.ConanEngine))
	})

	t.Run("empty engine searches all engines and returns match", func(t *testing.T) {
		m := enginesRefMap{
			metadata.P2Engine: {"foo/1.0.0"},
		}
		e := &m
		assert.Equal(t, "foo/1.0.0", e.findRef("foo", "", ""))
	})

	t.Run("empty engine returns empty when no ref matches", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"bar/1.0.0"},
		}
		e := &m
		assert.Equal(t, "", e.findRef("foo", "", ""))
	})

	t.Run("empty engine with empty map returns empty", func(t *testing.T) {
		var m enginesRefMap
		e := &m
		assert.Equal(t, "", e.findRef("x", "1.0.0", ""))
	})

	t.Run("engine specified with empty ref slice returns empty", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {},
		}
		e := &m
		assert.Equal(t, "", e.findRef("foo", "", metadata.ConanEngine))
	})
}

func TestEnginesRefMap_updateRef(t *testing.T) {
	t.Run("replaces ref when engine specified and ref found", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"a/1.0.0", "b/2.0.0"},
		}
		e := &m
		e.updateRef("b/2.0.0", "b/3.0.0", metadata.ConanEngine)
		assert.Equal(t, []string{"a/1.0.0", "b/3.0.0"}, m[metadata.ConanEngine])
	})

	t.Run("no-op when engine specified but key missing", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"a/1.0.0"},
		}
		e := &m
		e.updateRef("a/1.0.0", "x", metadata.P2Engine)
		assert.Equal(t, []string{"a/1.0.0"}, m[metadata.ConanEngine])
		_, ok := m[metadata.P2Engine]
		assert.False(t, ok)
	})

	t.Run("no-op when engine specified but ref not in slice", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"a/1.0.0"},
		}
		e := &m
		e.updateRef("missing", "x", metadata.ConanEngine)
		assert.Equal(t, []string{"a/1.0.0"}, m[metadata.ConanEngine])
	})

	t.Run("no-op when engine specified and slice empty", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {},
		}
		e := &m
		e.updateRef("a", "b", metadata.ConanEngine)
		assert.Equal(t, []string{}, m[metadata.ConanEngine])
	})

	t.Run("replaces ref when engine empty and ref exists", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"old", "keep"},
		}
		e := &m
		e.updateRef("old", "new", "")
		assert.Equal(t, []string{"new", "keep"}, m[metadata.ConanEngine])
	})

	t.Run("engine empty replaces only first matching ref then returns", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"dup", "dup", "other"},
		}
		e := &m
		e.updateRef("dup", "replaced", "")
		assert.Equal(t, []string{"replaced", "dup", "other"}, m[metadata.ConanEngine])
	})

	t.Run("engine empty no-op when ref absent in all engines", func(t *testing.T) {
		m := enginesRefMap{
			metadata.ConanEngine: {"a"},
			metadata.P2Engine:    {"b"},
		}
		e := &m
		e.updateRef("z", "w", "")
		assert.Equal(t, []string{"a"}, m[metadata.ConanEngine])
		assert.Equal(t, []string{"b"}, m[metadata.P2Engine])
	})

	t.Run("nil map no-op with engine set", func(t *testing.T) {
		var m enginesRefMap
		e := &m
		e.updateRef("anything", "x", metadata.ConanEngine)
		assert.Nil(t, m)
	})

	t.Run("nil map no-op with engine empty", func(t *testing.T) {
		var m enginesRefMap
		e := &m
		e.updateRef("anything", "x", "")
		assert.Nil(t, m)
	})
}

// TestGetDepsByEngine_AppendsDependencies verifies that getDepsByEngine appends a
// metadata.Dependency to the engine's data for every dependency returned by the
// engine API, copying all relevant fields (lines 227-235 in dependency.go).
func TestGetDepsByEngine_AppendsDependencies(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const engineName = metadata.ConanEngine

	recipePkgs := []metadata.RecipePackage{
		{Id: "pkgA", Version: "1.0.0", InstallerType: engineName},
	}

	localPkg := &metadata.LocalPackage{
		Package: metadata.Package{Id: "pkgA", Version: "1.0.0", InstallerType: engineName},
		Path:    "/local/path",
	}

	apiDeps := []metadata.Dependency{
		{
			Id:            "pkgA",
			Version:       "1.0.0",
			InstallerType: engineName,
			Reference:     "pkgA/1.0.0@silabs/stable",
			Path:          "/install/pkgA",
			LocalPackage:  localPkg,
			PackageType:   "lib",
			Force:         true,
		},
		{
			Id:            "pkgB",
			Version:       "2.3.4",
			InstallerType: engineName,
			Reference:     "pkgB/2.3.4@silabs/stable",
			Path:          "/install/pkgB",
			PackageType:   "tool",
			Force:         false,
		},
	}

	apiMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	apiMock.EXPECT().GetDependencies(gomock.Any()).
		DoAndReturn(func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
			assert.Equal(t, recipePkgs, params.RecipePkgs)
			return apiDeps, nil
		})

	engineInfo := enginesApi.EngineInfo{
		API:  apiMock,
		Name: engineName,
	}
	enginesData := enginesDataMap{
		engineName: engineData{
			engine:       engineName,
			recipePkgs:   recipePkgs,
			dependencies: []metadata.Dependency{},
		},
	}

	core := &Core{}
	err := core.getDepsByEngine(&engineInfo, enginesData, &installParams{manifest: []metadata.Package{}})
	require.NoError(t, err)

	got := enginesData[engineName].dependencies
	require.Len(t, got, len(apiDeps))

	for i, src := range apiDeps {
		assert.Equal(t, src.Id, got[i].Id)
		assert.Equal(t, src.Version, got[i].Version)
		assert.Equal(t, src.InstallerType, got[i].InstallerType)
		assert.Equal(t, src.Reference, got[i].Reference)
		assert.Equal(t, src.Path, got[i].Path)
		assert.Equal(t, src.LocalPackage, got[i].LocalPackage)
		assert.Equal(t, src.PackageType, got[i].PackageType)
		assert.Equal(t, src.Force, got[i].Force)
		assert.Empty(t, got[i].CrossBoundary, "CrossBoundary must not be carried over by getDepsByEngine")
	}
}

func TestDependencyResolverRecipePackage(t *testing.T) {
	tests := []struct {
		name          string
		crossBoundary metadata.Dependency
		params        *installParams
		want          metadata.RecipePackage
	}{
		{
			name:          "manifest metadata wins over pkg types fallback",
			crossBoundary: metadata.Dependency{Id: "pkgB", Version: "~"},
			params: &installParams{
				manifest: []metadata.Package{
					{Id: "pkgB", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
				},
				pkgTypes: []metadata.PkgTypes{
					{Id: "pkgB", PackageType: metadata.PackageTypeTools},
				},
			},
			want: metadata.RecipePackage{
				Id:            "pkgB",
				Version:       "~",
				InstallerType: metadata.ConanEngine,
				PackageType:   metadata.PackageTypeSdk,
			},
		},
		{
			name:          "pkg types fallback resolves archive tools",
			crossBoundary: metadata.Dependency{Id: "slc_cli", Version: "~"},
			params: &installParams{
				manifest: []metadata.Package{},
				pkgTypes: []metadata.PkgTypes{
					{Id: "slc_cli", PackageType: metadata.PackageTypeTools},
				},
			},
			want: metadata.RecipePackage{
				Id:            "slc_cli",
				Version:       "~",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeTools,
			},
		},
		{
			name:          "user recipe metadata does not narrow cross-boundary version",
			crossBoundary: metadata.Dependency{Id: "pkgC", Version: "~"},
			params: &installParams{
				manifest: []metadata.Package{},
				userRecipe: &metadata.Recipe{
					Packages: []metadata.RecipePackage{
						{Id: "pkgC", Version: "2.4.0", InstallerType: metadata.ArchiveEngine, Reference: "pkgC/2.4.0", PackageType: metadata.PackageTypeTools},
					},
				},
			},
			want: metadata.RecipePackage{
				Id:            "pkgC",
				Version:       "~",
				InstallerType: metadata.ArchiveEngine,
				PackageType:   metadata.PackageTypeTools,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dependencyResolverRecipePackage(tt.crossBoundary, tt.params)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestDependencyResolver(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	conanAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	conanAPIMock.EXPECT().GetDependencies(gomock.Any()).Times(1).DoAndReturn(
		func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
			require.Equal(t, []string{"platform"}, lockTestRecipeIDs(params.RecipePkgs))
			return []metadata.Dependency{
				{
					Id:            "base_sdk",
					Version:       "2026.12.0",
					InstallerType: metadata.ConanEngine,
					PackageType:   metadata.PackageTypeSdk,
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

	core := &Core{engineManager: engineManagerMock}
	deps, err := core.dependencyResolver(&installParams{
		pkgsByEngine: pkgsByEngineMap{
			metadata.ConanEngine: {
				{Id: "platform", Version: "~6.0.0", InstallerType: metadata.ConanEngine},
			},
		},
		manifest: []metadata.Package{
			{Id: "platform", Version: "6.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
		},
		pkgTypes: []metadata.PkgTypes{
			{Id: "slc_cli", PackageType: metadata.PackageTypeTools},
		},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"base_sdk", "slc_cli"}, lockTestDependencyIDs(deps))
	require.Equal(t, "~", findDependencyByID(deps, "slc_cli").Version)
	require.Equal(t, metadata.ArchiveEngine, findDependencyByID(deps, "slc_cli").InstallerType)
	require.Equal(t, metadata.PackageTypeTools, findDependencyByID(deps, "slc_cli").PackageType)
}

func TestDependencyResolver_ReprocessesSameEngineWork(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	callCount := 0
	conanAPIMock := mockEnginesapi.NewMockEngineAPI(ctrl)
	conanAPIMock.EXPECT().GetDependencies(gomock.Any()).Times(2).DoAndReturn(
		func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
			callCount++
			if callCount == 1 {
				require.Equal(t, []string{"pkgA"}, lockTestRecipeIDs(params.RecipePkgs))
				return []metadata.Dependency{
					{
						Id:            "depA",
						Version:       "1.0.0",
						InstallerType: metadata.ConanEngine,
						PackageType:   metadata.PackageTypeSdk,
						CrossBoundary: []metadata.Dependency{
							{Id: "pkgB", Version: "~"},
						},
					},
				}, nil
			}

			require.Equal(t, []string{"pkgA", "pkgB"}, lockTestRecipeIDs(params.RecipePkgs))
			return []metadata.Dependency{
				{
					Id:            "depB",
					Version:       "2.0.0",
					InstallerType: metadata.ConanEngine,
					PackageType:   metadata.PackageTypeSdk,
				},
			}, nil
		},
	)

	engineManagerMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	engineManagerMock.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Times(2).Return(
		[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPIMock}}, nil,
	)

	core := &Core{engineManager: engineManagerMock}
	deps, err := core.dependencyResolver(&installParams{
		pkgsByEngine: pkgsByEngineMap{
			metadata.ConanEngine: {
				{Id: "pkgA", Version: "~1.0.0", InstallerType: metadata.ConanEngine},
			},
		},
		manifest: []metadata.Package{
			{Id: "pkgA", Version: "1.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
			{Id: "pkgB", Version: "2.0.0", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
		},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"depA", "depB", "pkgB"}, lockTestDependencyIDs(deps))
}

func TestAddDependency_CycleSafe(t *testing.T) {
	a := metadata.Dependency{
		Id:            "pkgA",
		Version:       "1.0.0",
		InstallerType: metadata.ConanEngine,
	}
	b := metadata.Dependency{
		Id:            "pkgB",
		Version:       "2.0.0",
		InstallerType: metadata.ArchiveEngine,
	}
	a.CrossBoundary = []metadata.Dependency{b}
	b.CrossBoundary = []metadata.Dependency{a}

	deps := metadata.EnginesDepsMap{}
	addDependency(a, deps)

	require.Equal(t, []string{"pkgA", "pkgB"}, lockTestDependencyIDs(append(
		append([]metadata.Dependency{}, deps[metadata.ConanEngine]...),
		deps[metadata.ArchiveEngine]...,
	)))
}

func TestGetDepsByEngineFailureWithSiblingLock(t *testing.T) {
	api := mockEnginesapi.NewMockEngineAPI(gomock.NewController(t))
	info := &enginesApi.EngineInfo{Name: metadata.ArchiveEngine, API: api}
	api.EXPECT().GetDependencies(gomock.Any()).Return(nil, assert.AnError)

	err := new(Core).getDepsByEngine(info, nil, &installParams{skipLockFileWrite: true})
	var failure *lockedResolutionFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, info.Name, failure.engine)
	assert.ErrorIs(t, err, assert.AnError)
}
