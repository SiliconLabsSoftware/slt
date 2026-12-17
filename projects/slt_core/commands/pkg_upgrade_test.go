/*******************************************************************************
 * @file
 * @brief Tests rewriting of stream-aware dependencies during recipe upgrades.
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

func defaultManifestScan() manifestReleaseStreamData {
	return manifestReleaseStreamData{
		streams:        []string{"2025-12", "2026-12", "2027-6"},
		streamAwareIds: map[string]bool{"matter": true, "aiml": true, "simplicity-sdk": true},
		manifestIds:    map[string]bool{"matter": true, "aiml": true, "simplicity-sdk": true, "zap": true},
		installableIds: []string{"matter", "zap"},
	}
}

func lintManifestPackages() []metadata.Package {
	return []metadata.Package{
		{Id: "matter", Version: "1.2", InstallerType: metadata.ConanEngine},
		{Id: "aiml", Version: "1.2", InstallerType: metadata.ConanEngine},
		{Id: "zap", Version: "2025.12", InstallerType: metadata.ConanEngine},
	}
}

func TestPkgUpgrade(t *testing.T) {
	tests := []struct {
		name               string
		initialRecipe      string
		releaseStream      string
		force              bool
		isJSON             bool
		manifestData       manifestReleaseStreamData
		wantInstall        bool
		wantErrSubstr      string
		wantResSubstr      string
		wantRecipeContains string
		wantRecipeAbsent   string
		wantStream         string
		lockPresent        bool
		installErr         error
	}{
		{
			name:          "version 0 fails before manifest scan",
			initialRecipe: "version = 0\n\n[dependency]\nzap = \"~\"\n",
			wantErrSubstr: "version >= 1",
		},
		{
			name:          "version 0 with release-stream fails on read",
			initialRecipe: "version = 0\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = \"~\"\n",
			wantErrSubstr: "to support release-stream the recipe version shall be >= 1",
		},
		{
			name:          "missing release-stream fails",
			initialRecipe: "version = 1\n\n[dependency]\nzap = { version = \"~\", installer = \"conan\" }\n",
			wantErrSubstr: "release-stream is not set in recipe",
		},
		{
			name:          "empty manifest streams fails",
			initialRecipe: "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\nzap = \"~\"\n",
			manifestData: manifestReleaseStreamData{
				streams:     nil,
				manifestIds: map[string]bool{"zap": true},
			},
			wantErrSubstr: "no release streams found in manifest",
		},
		{
			name:          "unknown release-stream flag fails",
			initialRecipe: "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\nzap = \"~\"\n",
			releaseStream: "2099-01",
			wantErrSubstr: `release stream "2099-01" not found in manifest`,
		},
		{
			name: "already on target stream still runs install",
			initialRecipe: "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\n" +
				"zap = { version = \"~\", installer = \"conan\" }\n",
			releaseStream: "2026-12",
			wantResSubstr: "2026-12 is already set in recipe",
			wantInstall:   true,
			installErr:    errors.New("install reached"),
		},
		{
			name: "already on latest when flag omitted still runs install",
			initialRecipe: "version = 1\nrelease-stream = \"2027-6\"\n\n[dependency]\n" +
				"zap = { version = \"~\", installer = \"conan\" }\n",
			wantResSubstr: "2027-6 is already set in recipe",
			wantInstall:   true,
			installErr:    errors.New("install reached"),
		},
		{
			name: "stream change with zero dep rewrites still runs install",
			initialRecipe: "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n" +
				"zap = { version = \"2025.12\", installer = \"conan\" }\n",
			releaseStream: "2026-12",
			wantResSubstr: "no dependency versions changed",
			wantInstall:   true,
			wantStream:    "2026-12",
			installErr:    errors.New("install reached"),
		},
		{
			name: "rewrites stream-aware deps and reaches install",
			initialRecipe: "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n" +
				"matter = { version = \"1.2\", installer = \"conan\" }\n" +
				"aiml = { channel = \"2025-12\", version = \"1.2\", installer = \"conan\" }\n" +
				"zap = { version = \"2025.12\", installer = \"conan\" }\n",
			releaseStream:      "2026-12",
			wantInstall:        true,
			wantRecipeContains: "release-stream = \"2026-12\"",
			wantResSubstr:      "release-stream is set to 2026-12",
			wantStream:         "2026-12",
			installErr:         errors.New("install reached"),
			lockPresent:        true,
		},
		{
			name: "escape skips rewrite but still upgrades stream and installs",
			initialRecipe: "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n" +
				"gcc-arm-eabi = { version = \"1.2.3\", escape = true, installer = \"conan\" }\n",
			manifestData: manifestReleaseStreamData{
				streams:        []string{"2026-12"},
				streamAwareIds: map[string]bool{"gcc-arm-eabi": true},
				manifestIds:    map[string]bool{"gcc-arm-eabi": true},
			},
			releaseStream: "2026-12",
			wantResSubstr: "no dependency versions changed",
			wantInstall:   true,
			wantStream:    "2026-12",
			installErr:    errors.New("install reached"),
		},
		{
			name: "json mode proceeds to install without informational json wrapper",
			initialRecipe: "version = 1\nrelease-stream = \"2026-12\"\n\n[dependency]\n" +
				"zap = { version = \"~\", installer = \"conan\" }\n",
			releaseStream: "2026-12",
			isJSON:        true,
			wantInstall:   true,
			installErr:    errors.New("install reached"),
		},
		{
			name: "lint failure after save without recipe rollback",
			initialRecipe: "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n" +
				"aiml = { channel = \"2026-12\", version = \"1.2.3\", installer = \"conan\" }\n",
			releaseStream:      "2026-12",
			wantInstall:        false,
			wantErrSubstr:      "lint failed",
			wantRecipeContains: "release-stream = \"2026-12\"",
			wantStream:         "2026-12",
		},
		{
			name: "force continues after lint warnings",
			initialRecipe: "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n" +
				"matter = { channel = \"2025-12\", version = \"1.2.3\", installer = \"conan\" }\n",
			releaseStream:      "2026-12",
			force:              true,
			wantInstall:        true,
			wantRecipeContains: "version = \"~\"",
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
			require.NoError(t, os.WriteFile(recipePath, []byte(tt.initialRecipe), 0o644))
			if tt.lockPresent {
				require.NoError(t, os.WriteFile(lockPath, []byte("old lock"), 0o644))
			}

			manifestData := tt.manifestData
			if manifestData.streams == nil && manifestData.manifestIds == nil {
				manifestData = defaultManifestScan()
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
			core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
				return manifestData, nil
			}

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
					return lintManifestPackages(), nil
				}
			} else if tt.wantErrSubstr == "" {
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

			args := Args{
				metadata.ArgFileName:   recipePath,
				metadata.ArgForce:      tt.force,
				metadata.ArgJsonOutput: tt.isJSON,
			}
			if tt.releaseStream != "" {
				args[metadata.ArgReleaseStream] = tt.releaseStream
			}

			res, err := core.PkgUpgrade(args)
			w.Close()
			out, _ := io.ReadAll(r)

			if tt.wantInstall {
				assert.True(t, installCalled)
				if tt.installErr != nil {
					assert.EqualError(t, err, tt.installErr.Error())
				} else {
					assert.NoError(t, err)
				}
			} else if tt.wantErrSubstr != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrSubstr)
			} else {
				assert.NoError(t, err)
				if !tt.wantInstall && tt.wantErrSubstr == "" && tt.wantResSubstr == "" {
					assert.False(t, installCalled, "install should not run")
				}
			}

			if tt.wantResSubstr != "" {
				assert.Contains(t, res, tt.wantResSubstr)
			}

			body, readErr := os.ReadFile(recipePath)
			require.NoError(t, readErr)
			recipeText := string(body)
			if tt.wantRecipeContains != "" {
				assert.Contains(t, recipeText, tt.wantRecipeContains)
			}
			if tt.wantRecipeAbsent != "" {
				assert.NotContains(t, recipeText, tt.wantRecipeAbsent)
			}
			if tt.wantStream != "" {
				assert.Contains(t, recipeText, `release-stream = "`+tt.wantStream+`"`)
			}

			if tt.isJSON && tt.wantResSubstr != "" {
				var payload pkgUpgradeInfoResponse
				require.NoError(t, json.Unmarshal([]byte(res), &payload))
				assert.Equal(t, "ok", payload.Status)
				assert.Equal(t, recipePath, payload.Recipe)
			}

			_ = out
		})
	}
}

func TestResolveUpgradeTargetStream(t *testing.T) {
	streams := []string{"2025-12", "2026-12", "2027-6"}

	got, err := resolveUpgradeTargetStream(streams, "")
	require.NoError(t, err)
	assert.Equal(t, "2027-6", got)

	got, err = resolveUpgradeTargetStream(streams, "2026-12")
	require.NoError(t, err)
	assert.Equal(t, "2026-12", got)

	_, err = resolveUpgradeTargetStream(streams, "missing")
	assert.ErrorContains(t, err, "not found in manifest")

	_, err = resolveUpgradeTargetStream(nil, "")
	assert.ErrorContains(t, err, "no release streams found")
}

func TestCountPkgUpgradeDepChanges(t *testing.T) {
	recipe := &metadata.Recipe{
		Packages: []metadata.RecipePackage{
			{Id: "matter", Version: "1.2"},
			{Id: "zap", Version: "2025.12"},
			{Id: "missing", Version: "1.0"},
			{Id: "escaped", Version: "1.0", Escape: true},
			{Id: "aiml", Version: "~"},
		},
	}
	streamAware := map[string]bool{"matter": true, "aiml": true, "escaped": true}
	manifestIds := map[string]bool{"matter": true, "zap": true, "escaped": true, "aiml": true}

	changes, warnings := countPkgUpgradeDepChanges(recipe, streamAware, manifestIds)
	assert.Equal(t, 1, changes)
	assert.Contains(t, warnings[0], "missing")
}

func TestCountPkgUpgradeDepChangesNilRecipe(t *testing.T) {
	changes, warnings := countPkgUpgradeDepChanges(nil, nil, nil)
	assert.Equal(t, 0, changes)
	assert.Nil(t, warnings)
}

func TestValidatePkgUpgradeRecipeReleaseStream(t *testing.T) {
	assert.ErrorContains(t, validatePkgUpgradeRecipeReleaseStream(nil), "recipe is required")
	assert.ErrorContains(t, validatePkgUpgradeRecipeReleaseStream(&metadata.Recipe{}), "release-stream is not set")
	assert.NoError(t, validatePkgUpgradeRecipeReleaseStream(&metadata.Recipe{ReleaseStream: "2026-12"}))
}

func TestApplyPkgUpgradeRewrites(t *testing.T) {
	recipe := &metadata.Recipe{
		ReleaseStream: "2025-12",
		Packages: []metadata.RecipePackage{
			{Id: "matter", Version: "1.2"},
			{Id: "zap", Version: "2025.12"},
			{Id: "missing", Version: "1.0"},
			{Id: "missing", Version: "2.0"},
			{Id: "escaped", Version: "1.0", Escape: true},
			{Id: "aiml", Version: "~"},
		},
	}
	streamAware := map[string]bool{"matter": true, "aiml": true, "escaped": true}
	manifestIds := map[string]bool{"matter": true, "zap": true, "escaped": true, "aiml": true}

	warnings := applyPkgUpgradeRewrites(recipe, "2026-12", streamAware, manifestIds)
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "missing")
	assert.Equal(t, "2026-12", recipe.ReleaseStream)
	assert.True(t, recipe.ReleaseStreamPresent)
	assert.Equal(t, "~", recipe.Packages[0].Version)
	assert.Equal(t, "2025.12", recipe.Packages[1].Version)
	assert.Equal(t, "1.0", recipe.Packages[4].Version)
	assert.Equal(t, "~", recipe.Packages[5].Version)
}

func TestFormatPkgUpgradeInfo(t *testing.T) {
	assert.Equal(t, "already set", formatPkgUpgradeInfo("/r.slt", "already set", false))

	got := formatPkgUpgradeInfo("/r.slt", "already set", true)
	var payload pkgUpgradeInfoResponse
	require.NoError(t, json.Unmarshal([]byte(got), &payload))
	assert.Equal(t, "ok", payload.Status)
	assert.Equal(t, "/r.slt", payload.Recipe)
	assert.Equal(t, "already set", payload.Warning)
}

func TestPrependPkgUpgradeStreamSet(t *testing.T) {
	assert.Equal(t, "release-stream is set to 2026-12", prependPkgUpgradeStreamSet("", "2026-12"))
	assert.Equal(t, "release-stream is set to 2026-12\ninstalled ok", prependPkgUpgradeStreamSet("installed ok", "2026-12"))
	assert.Equal(t, "release-stream is set to 2026-12\ninstalled ok", prependPkgUpgradeStreamSet("installed ok\n", "2026-12"))
}

func TestPrependPkgUpgradeInfo(t *testing.T) {
	assert.Equal(t, "already set", prependPkgUpgradeInfo("", "already set"))
	assert.Equal(t, "already set\ninstalled ok", prependPkgUpgradeInfo("installed ok", "already set"))
}

func TestAppendPkgUpgradeWarnings(t *testing.T) {
	assert.Equal(t, "result", appendPkgUpgradeWarnings("result", nil))
	assert.Equal(t, "result", appendPkgUpgradeWarnings("result", []string{}))

	got := appendPkgUpgradeWarnings("partial result", []string{`package "x" not found in manifest`})
	assert.Contains(t, got, "partial result")
	assert.Contains(t, got, `Warning: package "x" not found in manifest`)

	got = appendPkgUpgradeWarnings("", []string{"warn one"})
	assert.Equal(t, "Warning: warn one\n", got)
}

func newPkgUpgradeHarness(t *testing.T, recipeBody string) (*Core, string, *pkgAddHarness) {
	t.Helper()
	return newPkgAddHarness(t, recipeBody)
}

func TestPkgUpgradeUncoveredBranches(t *testing.T) {
	validRecipe := "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n" +
		"matter = { version = \"1.2\", installer = \"conan\" }\n"
	manifestOK := func() manifestReleaseStreamData {
		return manifestReleaseStreamData{
			streams:        []string{"2026-12"},
			streamAwareIds: map[string]bool{"matter": true},
			manifestIds:    map[string]bool{"matter": true},
		}
	}

	tests := []struct {
		name        string
		setup       func(t *testing.T) (*Core, Args)
		wantErr     string
		wantRes     string
		wantResAlso []string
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
			name: "normalize path error",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("", errors.New("normalize failed"))
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt"}
			},
			wantErr: "normalize failed",
		},
		{
			name: "lock file rejected",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.lock", nil)
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt"}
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
				return &Core{util: utilMock}, Args{metadata.ArgFileName: "pkg.slt"}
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
					metadata.ArgForce:    "yes",
				}
			},
			wantErr: "force parameter of wrong type",
		},
		{
			name: "releaseStream wrong type",
			setup: func(t *testing.T) (*Core, Args) {
				ctrl := gomock.NewController(t)
				utilMock := mockUtil.NewMockUtilAPI(ctrl)
				utilMock.EXPECT().NormalizeLockRecipePath("pkg.slt").Return("pkg.slt", nil)
				utilMock.EXPECT().FileExists("pkg.slt").Return(true)
				return &Core{util: utilMock}, Args{
					metadata.ArgFileName:      "pkg.slt",
					metadata.ArgReleaseStream: 123,
				}
			},
			wantErr: "releaseStream parameter of wrong type",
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
					metadata.ArgCheckUpdates: "yes",
				}
			},
			wantErr: "checkUpdates parameter of wrong type",
		},
		{
			name: "lockCoreFn error",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, _ := newPkgUpgradeHarness(t, validRecipe)
				core.lockCoreFn = func() (func(), error) { return nil, errors.New("lock busy") }
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestOK(), nil
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgReleaseStream: "2026-12"}
			},
			wantErr: "lock busy",
		},
		{
			name: "ReadRecipeFile error",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgUpgradeHarness(t, validRecipe)
				h.read = func(string) ([]byte, error) { return nil, errors.New("read failed") }
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestOK(), nil
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgReleaseStream: "2026-12"}
			},
			wantErr: "read failed",
		},
		{
			name: "manifest scan error",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, _ := newPkgUpgradeHarness(t, validRecipe)
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestReleaseStreamData{}, errors.New("manifest sync failed")
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgReleaseStream: "2026-12"}
			},
			wantErr: "manifest sync failed",
		},
		{
			name: "save after rewrite fails",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, h := newPkgUpgradeHarness(t, validRecipe)
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestOK(), nil
				}
				h.create = func(string) (*os.File, error) {
					return nil, errors.New("create failed")
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgReleaseStream: "2026-12"}
			},
			wantErr: "failed to save recipe after upgrade",
		},
		{
			name: "json nothing-to-rewrite still runs install",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, _ := newPkgUpgradeHarness(t, "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n"+
					"zap = { version = \"2025.12\", installer = \"conan\" }\n")
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestReleaseStreamData{
						streams:     []string{"2026-12"},
						manifestIds: map[string]bool{"zap": true},
					}, nil
				}
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return lintManifestPackages(), nil
				}
				core.doInstallFn = func(*installParams) (string, error) {
					return "installed ok", nil
				}
				return core, Args{
					metadata.ArgFileName:      recipe,
					metadata.ArgReleaseStream: "2026-12",
					metadata.ArgJsonOutput:    true,
				}
			},
			wantRes: "installed ok",
		},
		{
			name: "install failure appends manifest warnings",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, _ := newPkgUpgradeHarness(t, "version = 1\nrelease-stream = \"2025-12\"\n\n[dependency]\n"+
					"matter = { version = \"1.2\", installer = \"conan\" }\n"+
					"unknown = { version = \"1.0\", installer = \"conan\" }\n")
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestReleaseStreamData{
						streams:        []string{"2026-12"},
						streamAwareIds: map[string]bool{"matter": true},
						manifestIds:    map[string]bool{"matter": true},
					}, nil
				}
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return lintManifestPackages(), nil
				}
				core.doInstallFn = func(*installParams) (string, error) {
					return "install output", errors.New("install failed")
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgReleaseStream: "2026-12"}
			},
			wantErr: "install failed",
			wantRes: "release-stream is set to 2026-12",
			wantResAlso: []string{
				`Warning: package "unknown" not found in manifest`,
				"install output",
			},
		},
		{
			name: "successful install returns result",
			setup: func(t *testing.T) (*Core, Args) {
				core, recipe, _ := newPkgUpgradeHarness(t, validRecipe)
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestOK(), nil
				}
				core.readManifestFn = func(_ []string, _ string) ([]metadata.Package, error) {
					return lintManifestPackages(), nil
				}
				core.doInstallFn = func(*installParams) (string, error) {
					return "installed ok", nil
				}
				return core, Args{metadata.ArgFileName: recipe, metadata.ArgReleaseStream: "2026-12"}
			},
			wantRes:     "release-stream is set to 2026-12",
			wantResAlso: []string{"installed ok"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, args := tt.setup(t)
			res, err := core.PkgUpgrade(args)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			if tt.wantRes != "" {
				assert.Contains(t, res, tt.wantRes)
			}
			for _, extra := range tt.wantResAlso {
				assert.Contains(t, res, extra)
			}
		})
	}
}
