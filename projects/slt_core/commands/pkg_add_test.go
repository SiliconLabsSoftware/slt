/*******************************************************************************
 * @file
 * @brief Tests recipe package insertion, installer validation, and rollback.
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
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	mockEnginesapi "slt/slt_libs/mocks/engine"
	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

func TestPkgAdd(t *testing.T) {
	tests := []struct {
		name               string
		initialRecipe      string
		ref                string
		force              bool
		escape             bool
		engine             string
		wantInstall        bool
		wantErrSubstr      string
		wantResSubstr      string
		wantStdoutContains string
		wantRecipeContains string
		wantRecipeAbsent   string
		lockPresent        bool
		expectLockKept     bool
		installErr         error
	}{
		{
			name:          "version 0 fails before edit",
			initialRecipe: "version = 0\n\n[dependency]\nzap = \"~\"\n",
			ref:           "matter",
			wantInstall:   false,
			wantErrSubstr: "version >= 1",
		},
		{
			name:          "version 0 with release-stream fails on read",
			initialRecipe: "version = 0\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = \"~\"\n",
			ref:           "matter",
			wantInstall:   false,
			wantErrSubstr: "to support release-stream the recipe version shall be >= 1",
		},
		{
			name:               "duplicate id errors without edit",
			initialRecipe:      "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nmatter = \"~\"\n",
			ref:                "matter/~1.2",
			wantInstall:        false,
			wantErrSubstr:      "already exists",
			wantRecipeContains: "matter = \"~\"",
		},
		{
			name:          "invalid engine fails before edit",
			initialRecipe: "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = \"~\"\n",
			ref:           "matter",
			engine:        "p2",
			wantInstall:   false,
			wantErrSubstr: "invalid --engine",
		},
		{
			name:               "lint failure without force restores recipe",
			initialRecipe:      "version = 1\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n",
			ref:                "matter",
			engine:             "conan",
			wantInstall:        false,
			wantErrSubstr:      "lint failed",
			wantResSubstr:      "release-stream is not set",
			wantStdoutContains: "Restored recipe from",
			wantRecipeContains: "zap",
			wantRecipeAbsent:   "matter",
			lockPresent:        true,
			expectLockKept:     true,
		},
		{
			name:               "force continues after lint warnings and reaches install",
			initialRecipe:      "version = 1\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n",
			ref:                "matter",
			force:              true,
			engine:             "conan",
			wantInstall:        true,
			wantStdoutContains: "Lint warnings:",
			wantRecipeContains: "matter",
			lockPresent:        true,
			expectLockKept:     true,
			installErr:         errors.New("install reached"),
		},
		{
			name:               "valid add backs up lock and reaches install",
			initialRecipe:      "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n",
			ref:                "matter/~1.2",
			engine:             "conan",
			wantInstall:        true,
			wantRecipeContains: "matter",
			lockPresent:        true,
			expectLockKept:     true,
			installErr:         errors.New("install reached"),
		},
		{
			name:               "escape and engine written",
			initialRecipe:      "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n",
			ref:                "tools",
			escape:             true,
			engine:             "archive",
			wantInstall:        true,
			wantRecipeContains: "escape = true",
			installErr:         errors.New("install reached"),
		},
		{
			name:               "default version is tilde",
			initialRecipe:      "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n",
			ref:                "matter",
			engine:             "conan",
			wantInstall:        true,
			wantRecipeContains: `version = "~"`,
			installErr:         errors.New("install reached"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			tempDir := slttestlib.TempDir(t)
			recipePath := filepath.Join(tempDir, "pkg.slt")
			lockPath := filepath.Join(tempDir, "pkg.lock")
			lockBakPath := lockPath + ".bak"
			recipeBakPath := recipePath + ".bak"
			require.NoError(t, os.WriteFile(recipePath, []byte(tt.initialRecipe), 0o644))
			if tt.lockPresent {
				require.NoError(t, os.WriteFile(lockPath, []byte("old lock"), 0o644))
			}

			mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
			systemMock := mockUtil.NewMockSystemAPI(ctrl)
			enginesManagerAPIMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
			enginesManagerAPIMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
			enginesManagerAPIMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
				Name: metadata.ConanEngine,
			}}, nil)

			core := Core{
				system:        systemMock,
				util:          mockUtilAPI,
				engineManager: enginesManagerAPIMock,
				progressInfo:  &metadata.ProgressInfo{},
			}
			core.lockCoreFn = doLockCoreTest
			core.isCancelled = atomic.Bool{}
			core.cancelMutex = sync.Mutex{}

			installCalled := false
			if tt.wantInstall {
				core.doInstallFn = func(params *installParams) (string, error) {
					installCalled = true
					if tt.installErr != nil {
						return "", tt.installErr
					}
					return "installed", nil
				}
				core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
					return []metadata.Package{}, nil
				}
			} else {
				core.readManifestFn = func(refs []string, filterVersion string) ([]metadata.Package, error) {
					installCalled = true
					return nil, errors.New("install should not run")
				}
			}

			mockUtilAPI.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
			mockUtilAPI.EXPECT().FileExists(gomock.Any()).DoAndReturn(func(path string) bool {
				_, statErr := os.Stat(path)
				return statErr == nil
			}).AnyTimes()
			mockUtilAPI.EXPECT().DeriveLockFilePath(recipePath).Return(lockPath).AnyTimes()
			mockUtilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
			mockUtilAPI.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
			systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
				_, statErr := os.Stat(path)
				return os.IsNotExist(statErr)
			}).AnyTimes()
			systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(os.ReadFile).AnyTimes()
			systemMock.EXPECT().OSCreate(gomock.Any()).DoAndReturn(os.Create).AnyTimes()
			systemMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).DoAndReturn(func(f *os.File, b []byte) (int, error) {
				return f.Write(b)
			}).AnyTimes()
			systemMock.EXPECT().OSRemove(gomock.Any()).DoAndReturn(os.Remove).AnyTimes()
			systemMock.EXPECT().OSRename(gomock.Any(), gomock.Any()).DoAndReturn(os.Rename).AnyTimes()

			rescueStdout := os.Stdout
			defer func() { os.Stdout = rescueStdout }()
			r, w, err := os.Pipe()
			require.NoError(t, err)
			os.Stdout = w

			res, err := core.PkgAdd(Args{
				metadata.ArgFileName: recipePath,
				metadata.ArgRef:      tt.ref,
				metadata.ArgForce:    tt.force,
				metadata.ArgEscape:   tt.escape,
				metadata.ArgEngine:   tt.engine,
			})
			w.Close()
			out, _ := io.ReadAll(r)

			if tt.wantInstall {
				assert.True(t, installCalled)
				if tt.installErr != nil {
					assert.EqualError(t, err, tt.installErr.Error())
				} else {
					assert.NoError(t, err)
				}
			} else {
				assert.False(t, installCalled)
				require.Error(t, err)
				if tt.wantErrSubstr != "" {
					assert.ErrorContains(t, err, tt.wantErrSubstr)
				}
				if tt.wantResSubstr != "" {
					assert.Contains(t, res, tt.wantResSubstr)
				}
			}
			if tt.wantStdoutContains != "" {
				assert.Contains(t, string(out), tt.wantStdoutContains)
			}
			body, readErr := os.ReadFile(recipePath)
			require.NoError(t, readErr)
			if tt.wantRecipeContains != "" {
				assert.Contains(t, string(body), tt.wantRecipeContains)
			}
			if tt.wantRecipeAbsent != "" {
				assert.NotContains(t, string(body), tt.wantRecipeAbsent)
			}
			assert.NoFileExists(t, recipeBakPath)
			if tt.expectLockKept {
				assert.FileExists(t, lockPath)
				assert.NoFileExists(t, lockBakPath)
			}
		})
	}
}

func TestValidatePkgAddEngine(t *testing.T) {
	assert.NoError(t, validatePkgAddEngine(metadata.ArchiveEngine))
	assert.NoError(t, validatePkgAddEngine(metadata.ConanEngine))
	assert.ErrorContains(t, validatePkgAddEngine("p2"), "invalid --engine")
	assert.ErrorContains(t, validatePkgAddEngine("Conan"), "invalid --engine")
}

type pkgAddHarness struct {
	remove      func(string) error
	rename      func(string, string) error
	read        func(string) ([]byte, error)
	create      func(string) (*os.File, error)
	validateVer func(string) error
}

func newPkgAddHarness(t *testing.T, recipeBody string) (*Core, string, *pkgAddHarness) {
	t.Helper()
	ctrl := gomock.NewController(t)

	recipePath := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	require.NoError(t, os.WriteFile(recipePath, []byte(recipeBody), 0o644))

	h := &pkgAddHarness{
		remove:      os.Remove,
		rename:      os.Rename,
		read:        os.ReadFile,
		create:      os.Create,
		validateVer: func(string) error { return nil },
	}

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	systemMock := mockUtil.NewMockSystemAPI(ctrl)
	enginesMock := mockEnginesapi.NewMockEngineManagerAPI(ctrl)
	enginesMock.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)
	enginesMock.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return([]enginesapi.EngineInfo{{
		Name: metadata.ConanEngine,
	}}, nil)

	core := &Core{
		system:        systemMock,
		util:          utilMock,
		engineManager: enginesMock,
		progressInfo:  &metadata.ProgressInfo{},
		cancelMutex:   sync.Mutex{},
		isCancelled:   atomic.Bool{},
	}
	core.lockCoreFn = doLockCoreTest

	utilMock.EXPECT().NormalizeLockRecipePath(recipePath).Return(recipePath, nil)
	utilMock.EXPECT().FileExists(gomock.Any()).DoAndReturn(func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	}).AnyTimes()
	utilMock.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).DoAndReturn(func(v string) error {
		return h.validateVer(v)
	}).AnyTimes()
	utilMock.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	utilMock.EXPECT().DeriveLockFilePath(recipePath).Return(filepath.Join(filepath.Dir(recipePath), "pkg.lock")).AnyTimes()

	systemMock.EXPECT().OSIsNotExist(gomock.Any()).DoAndReturn(func(path string) bool {
		_, err := os.Stat(path)
		return os.IsNotExist(err)
	}).AnyTimes()
	systemMock.EXPECT().OSReadFile(gomock.Any()).DoAndReturn(func(path string) ([]byte, error) {
		return h.read(path)
	}).AnyTimes()
	systemMock.EXPECT().OSCreate(gomock.Any()).DoAndReturn(func(path string) (*os.File, error) {
		return h.create(path)
	}).AnyTimes()
	systemMock.EXPECT().FileWrite(gomock.Any(), gomock.Any()).DoAndReturn(func(f *os.File, b []byte) (int, error) {
		return f.Write(b)
	}).AnyTimes()
	systemMock.EXPECT().OSRemove(gomock.Any()).DoAndReturn(func(path string) error {
		return h.remove(path)
	}).AnyTimes()
	systemMock.EXPECT().OSRename(gomock.Any(), gomock.Any()).DoAndReturn(func(oldpath, newpath string) error {
		return h.rename(oldpath, newpath)
	}).AnyTimes()

	return core, recipePath, h
}

func TestPkgAddUncoveredBranches(t *testing.T) {
	validRecipe := "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n"
	lintFailRecipe := "version = 1\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n"

	tests := []struct {
		name    string
		setup   func(t *testing.T) (*Core, Args)
		wantErr string
		wantRes string
	}{
		{
			name: "fileName wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				return &Core{}, Args{metadata.ArgFileName: 123}
			},
			wantErr: "fileName parameter of wrong type",
		},
		{
			name: "fileName missing",
			setup: func(t *testing.T) (*Core, Args) {
				return &Core{}, Args{}
			},
			wantErr: "recipe file path is required",
		},
		{
			name: "ref wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				return &Core{}, Args{metadata.ArgFileName: "pkg.slt", metadata.ArgRef: 123}
			},
			wantErr: "ref parameter of wrong type",
		},
		{
			name: "ref missing",
			setup: func(t *testing.T) (*Core, Args) {
				return &Core{}, Args{metadata.ArgFileName: "pkg.slt", metadata.ArgRef: "   "}
			},
			wantErr: "package reference is required",
		},
		{
			name: "normalize path error",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("", errors.New("normalize failed"))
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt", metadata.ArgRef: "matter"}
			},
			wantErr: "normalize failed",
		},
		{
			name: "lock file rejected",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.lock", nil)
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt", metadata.ArgRef: "matter"}
			},
			wantErr: "does not accept a .lock file",
		},
		{
			name: "recipe file missing",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(false)
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt", metadata.ArgRef: "matter"}
			},
			wantErr: "recipe file does not exist",
		},
		{
			name: "json wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{
					metadata.ArgFileName:   "pkg.slt",
					metadata.ArgRef:        "matter",
					metadata.ArgJsonOutput: "yes",
				}
			},
			wantErr: "json parameter of wrong type",
		},
		{
			name: "force wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{
					metadata.ArgFileName: "pkg.slt",
					metadata.ArgRef:      "matter",
					metadata.ArgForce:    "yes",
				}
			},
			wantErr: "force parameter of wrong type",
		},
		{
			name: "escape wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{
					metadata.ArgFileName: "pkg.slt",
					metadata.ArgRef:      "matter",
					metadata.ArgEscape:   "yes",
				}
			},
			wantErr: "escape parameter of wrong type",
		},
		{
			name: "engine wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{
					metadata.ArgFileName: "pkg.slt",
					metadata.ArgRef:      "matter",
					metadata.ArgEngine:   123,
				}
			},
			wantErr: "engine parameter of wrong type",
		},
		{
			name: "createEngineOptions wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{
					metadata.ArgFileName:     "pkg.slt",
					metadata.ArgRef:          "matter",
					metadata.ArgCheckUpdates: "yes",
				}
			},
			wantErr: "checkUpdates parameter of wrong type",
		},
		{
			name: "invalid package reference",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt", metadata.ArgRef: "a/b/c"}
			},
			wantErr: "invalid package reference",
		},
		{
			name: "empty package id",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt", metadata.ArgRef: "/1.0"}
			},
			wantErr: "package id is required",
		},
		{
			name: "lockCoreFn error",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, _ := newPkgAddHarness(t, validRecipe)
				core.lockCoreFn = func() (func(), error) { return nil, errors.New("lock busy") }
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter"}
			},
			wantErr: "lock busy",
		},
		{
			name: "ReadRecipeFile error",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				h.read = func(string) ([]byte, error) { return nil, errors.New("read failed") }
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter"}
			},
			wantErr: "read failed",
		},
		{
			name: "validateRecipePackage rejects new package",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				h.validateVer = func(v string) error {
					if v == "9.9.9" {
						return errors.New("bad version")
					}
					return nil
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter/9.9.9"}
			},
			wantErr: "bad version",
		},
		{
			name: "existing recipe backup cannot be removed",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				require.NoError(t, os.WriteFile(recipe+recipeBackupSuffix, []byte("old bak"), 0o644))
				h.remove = func(path string) error {
					if path == recipe+recipeBackupSuffix {
						return errors.New("remove bak failed")
					}
					return os.Remove(path)
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter", metadata.ArgEngine: "conan"}
			},
			wantErr: "failed to remove existing recipe backup",
		},
		{
			name: "recipe backup rename fails",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				h.rename = func(string, string) error { return errors.New("rename failed") }
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter", metadata.ArgEngine: "conan"}
			},
			wantErr: "failed to back up recipe file",
		},
		{
			name: "save after add fails and restores backup",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				h.create = func(string) (*os.File, error) { return nil, errors.New("create failed") }
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter", metadata.ArgEngine: "conan"}
			},
			wantErr: "failed to save recipe after add",
		},
		{
			name: "lint failure restore remove error",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, lintFailRecipe)
				h.remove = func(path string) error {
					if path == recipe {
						return errors.New("remove edited recipe failed")
					}
					return os.Remove(path)
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter", metadata.ArgEngine: "conan"}
			},
			wantErr: "remove edited recipe failed",
		},
		{
			name: "lint failure restore rename error",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, lintFailRecipe)
				h.rename = func(oldpath, newpath string) error {
					if oldpath == recipe+recipeBackupSuffix {
						return errors.New("restore rename failed")
					}
					return os.Rename(oldpath, newpath)
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter", metadata.ArgEngine: "conan"}
			},
			wantErr: "restore rename failed",
		},
		{
			name: "lint read failure restores with empty report",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				reads := 0
				h.read = func(path string) ([]byte, error) {
					reads++
					if reads > 1 {
						return nil, errors.New("lint read failed")
					}
					return os.ReadFile(path)
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter", metadata.ArgEngine: "conan"}
			},
			wantErr: "lint read failed",
			wantRes: "Restored recipe from",
		},
		{
			name: "force lint hard error skips recipe restore",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				reads := 0
				h.read = func(path string) ([]byte, error) {
					reads++
					if reads > 1 {
						return nil, errors.New("lint read failed")
					}
					return os.ReadFile(path)
				}
				return core, Args{
					metadata.ArgFileName: recipe,
					metadata.ArgRef:      "matter",
					metadata.ArgEngine:   "conan",
					metadata.ArgForce:    true,
				}
			},
			wantErr: "lint read failed",
		},
		{
			name: "lint success but recipe backup remove fails",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgAddHarness(t, validRecipe)
				h.remove = func(path string) error {
					if path == recipe+recipeBackupSuffix {
						return errors.New("remove recipe bak failed")
					}
					return os.Remove(path)
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgRef: "matter", metadata.ArgEngine: "conan"}
			},
			wantErr: "failed to remove recipe backup",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, args := tt.setup(t)
			res, err := core.PkgAdd(args)
			require.Error(t, err)
			assert.ErrorContains(t, err, tt.wantErr)
			if tt.wantRes != "" {
				assert.Contains(t, res, tt.wantRes)
			}
		})
	}
}
