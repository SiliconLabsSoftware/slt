/*******************************************************************************
 * @file
 * @brief Tests release-stream package and version listings from manifest and Conan sources.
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
	"slt/slt_libs/assets"
	mock_assets "slt/slt_libs/mocks/assets"
	mock_enginesapi "slt/slt_libs/mocks/engine"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func newReleaseStreamListCore(t *testing.T) (*Core, *mock_enginesapi.MockEngineManagerAPI, *mock_enginesapi.MockEngineAPI) {
	t.Helper()
	ctrl := gomock.NewController(t)

	assetsAPI := mock_assets.NewMockAssetsAPI(ctrl)
	assetsAPI.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsAPI.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)

	utilAPI := mock_util.NewMockUtilAPI(ctrl)
	utilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
	utilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
	utilAPI.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
		if key == "engines" {
			return "archive conan git p2", nil
		}
		return "", nil
	})
	utilAPI.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	})
	utilAPI.EXPECT().NormalizeLockRecipePath(gomock.Any()).AnyTimes().DoAndReturn(func(path string) (string, error) {
		return path, nil
	})
	utilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	utilAPI.EXPECT().GetSettings().AnyTimes().Return(map[string]string{})
	utilAPI.EXPECT().UpdateSettings(gomock.Any()).AnyTimes().Return(nil)

	engineMgr := mock_enginesapi.NewMockEngineManagerAPI(ctrl)
	conanAPI := mock_enginesapi.NewMockEngineAPI(ctrl)
	core := NewCoreExt(assetsAPI, util.NewSystemAPI(), engineMgr, utilAPI, apack.NewApackAPI())
	return core, engineMgr, conanAPI
}

func TestListReleaseStreamManifestJson(t *testing.T) {
	core, _, _ := newReleaseStreamListCore(t)

	res, err := core.List(Args{
		"ids":                     []string{},
		"packageIds":              false,
		metadata.ArgFileName:      "",
		"deps":                    false,
		"listVersions":            false,
		metadata.ArgJsonOutput:    true,
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgSettings:      map[string]string{},
	})
	require.NoError(t, err)

	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(res), &payload))
	assert.Equal(t, []string{"2026-12"}, payload.ReleaseStreams)
	assert.Contains(t, payload.Packages, "matter/1.2.3")
	assert.Contains(t, payload.Packages, "sdm/0.99.20")
	assert.NotContains(t, payload.Packages, "zigbee/3.2.1-include-prerelease")
}

func TestListReleaseStreamUnknown(t *testing.T) {
	core, _, _ := newReleaseStreamListCore(t)

	_, err := core.List(Args{
		"ids":                     []string{},
		metadata.ArgReleaseStream: "no-such-stream",
		metadata.ArgJsonOutput:    true,
	})
	require.Error(t, err)
	assert.ErrorContains(t, err, `there is no release stream named "no-such-stream"`)
}

func TestListReleaseStreamPositionalId(t *testing.T) {
	core, _, _ := newReleaseStreamListCore(t)

	res, err := core.List(Args{
		"ids":                     []string{"matter"},
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgJsonOutput:    true,
	})
	require.NoError(t, err)

	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(res), &payload))
	assert.Equal(t, []string{"matter/1.2.3"}, payload.Packages)
}

func TestListReleaseStreamVersions(t *testing.T) {
	core, engineMgr, _ := newReleaseStreamListCore(t)
	engineMgr.EXPECT().GetEngines(gomock.Any(), gomock.Any()).Times(0)

	core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
		return manifestReleaseStreamData{
			streams: []string{"2026-12"},
			streamPackages: map[string][]metadata.Package{
				"2026-12": {
					{Id: "aiml", Version: "2.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
					{Id: "aiml", Version: "3.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
					{Id: "matter", Version: "1.2.3", PackageType: metadata.PackageTypeSdk, InstallerType: metadata.ConanEngine},
				},
			},
		}, nil
	}

	res, err := core.List(Args{
		"ids":                     []string{"aiml"},
		"listVersions":            true,
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgJsonOutput:    true,
	})
	require.NoError(t, err)

	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(res), &payload))
	assert.Equal(t, []string{"aiml/2.0.0", "aiml/3.0.0"}, payload.Packages)
}

func newReleaseStreamListCoreWithAiml(t *testing.T) *Core {
	t.Helper()
	core, engineMgr, _ := newReleaseStreamListCore(t)
	engineMgr.EXPECT().GetEngines(gomock.Any(), gomock.Any()).Times(0)

	core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
		return manifestReleaseStreamData{
			streams: []string{"2026-12"},
			streamPackages: map[string][]metadata.Package{
				"2026-12": {
					{Id: "aiml", Version: "1.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
					{Id: "aiml", Version: "2.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
					{Id: "aiml", Version: "3.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
					{Id: "matter", Version: "1.2.3", PackageType: metadata.PackageTypeSdk, InstallerType: metadata.ConanEngine},
				},
			},
		}, nil
	}
	return core
}

func listReleaseStreamPackages(t *testing.T, core *Core, ids []string, listVersions bool) []string {
	t.Helper()
	res, err := core.List(Args{
		"ids":                     ids,
		"listVersions":            listVersions,
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgJsonOutput:    true,
	})
	require.NoError(t, err)

	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(res), &payload))
	return payload.Packages
}

func TestListReleaseStreamSameIdMultipleVersions(t *testing.T) {
	core := newReleaseStreamListCoreWithAiml(t)

	// Order given by the user must not matter and neither version may be dropped.
	pkgs := listReleaseStreamPackages(t, core, []string{"aiml/3.0.0", "aiml/2.0.0"}, false)
	assert.Equal(t, []string{"aiml/2.0.0", "aiml/3.0.0"}, pkgs)

	// Duplicated refs collapse to one entry.
	pkgs = listReleaseStreamPackages(t, core, []string{"aiml/2.0.0", "aiml/2.0.0"}, false)
	assert.Equal(t, []string{"aiml/2.0.0"}, pkgs)

	// Explicit versions are still honored with --versions.
	pkgs = listReleaseStreamPackages(t, core, []string{"aiml/3.0.0", "aiml/1.0.0"}, true)
	assert.Equal(t, []string{"aiml/1.0.0", "aiml/3.0.0"}, pkgs)
}

func TestListReleaseStreamBareIdMixedWithVersion(t *testing.T) {
	core := newReleaseStreamListCoreWithAiml(t)

	// Bare id contributes the latest version in addition to the explicit one.
	pkgs := listReleaseStreamPackages(t, core, []string{"aiml", "aiml/1.0.0"}, false)
	assert.Equal(t, []string{"aiml/1.0.0", "aiml/3.0.0"}, pkgs)

	// Bare id matching the explicit version is not duplicated.
	pkgs = listReleaseStreamPackages(t, core, []string{"aiml/3.0.0", "aiml"}, false)
	assert.Equal(t, []string{"aiml/3.0.0"}, pkgs)

	// With --versions the bare id expands to every version.
	pkgs = listReleaseStreamPackages(t, core, []string{"aiml/2.0.0", "aiml"}, true)
	assert.Equal(t, []string{"aiml/1.0.0", "aiml/2.0.0", "aiml/3.0.0"}, pkgs)

	// Other ids are unaffected.
	pkgs = listReleaseStreamPackages(t, core, []string{"aiml/1.0.0", "aiml/2.0.0", "matter"}, false)
	assert.Equal(t, []string{"aiml/1.0.0", "aiml/2.0.0", "matter/1.2.3"}, pkgs)
}

func TestListReleaseStreamSameIdMissingVersion(t *testing.T) {
	core := newReleaseStreamListCoreWithAiml(t)

	_, err := core.List(Args{
		"ids":                     []string{"aiml/3.0.0", "aiml/9.9.9"},
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgJsonOutput:    true,
	})
	require.Error(t, err)
	assert.ErrorContains(t, err, "package aiml/9.9.9 is not in release stream")
}

func TestListReleaseStreamFileInUse(t *testing.T) {
	ctrl := gomock.NewController(t)

	assetsAPI := mock_assets.NewMockAssetsAPI(ctrl)
	assetsAPI.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(manifestDir, nil)
	assetsAPI.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(manifestDir, nil)

	engineMgr := mock_enginesapi.NewMockEngineManagerAPI(ctrl)
	core := NewCoreExt(assetsAPI, util.NewSystemAPI(), engineMgr, util.NewUtilAPI(), apack.NewApackAPI())

	recipePath := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	require.NoError(t, os.WriteFile(recipePath, []byte(`
[dependency]
matter = "1.2.3"
`), 0o644))

	res, err := core.List(Args{
		"ids":                     []string{},
		metadata.ArgFileName:      recipePath,
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgJsonOutput:    true,
	})
	require.NoError(t, err)

	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(res), &payload))
	assert.Equal(t, []string{"matter/1.2.3"}, payload.Packages)
}

func TestListReleaseStreamDepsExpandsViaConan(t *testing.T) {
	core, engineMgr, conanAPI := newReleaseStreamListCore(t)

	engineMgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(
		[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPI}}, nil,
	)
	conanAPI.EXPECT().List(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(ids []string, remoteFiles ...[]string) ([]metadata.Package, error) {
			require.Equal(t, []string{"*/*@*/2026-12"}, ids)
			return []metadata.Package{
				{Id: "matter", Version: "1.2.3", PackageType: metadata.PackageTypeSdk, InstallerType: metadata.ConanEngine},
			}, nil
		},
	)
	conanAPI.EXPECT().GetDependencies(gomock.Any()).Times(1).DoAndReturn(
		func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
			require.NotNil(t, params.EngineOps)
			assert.Equal(t, "2026-12", params.EngineOps.Options[enginesapi.EngineOptionsReleaseStream])
			return []metadata.Dependency{
				{Id: "matter", Version: "1.2.3", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSdk},
				{Id: "dep-extra", Version: "9.9.9", InstallerType: metadata.ConanEngine, PackageType: metadata.PackageTypeSoftware},
			}, nil
		},
	)

	res, err := core.List(Args{
		"ids":                     []string{},
		"deps":                    true,
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgJsonOutput:    true,
	})
	require.NoError(t, err)

	var payload packageIdsListJSON
	require.NoError(t, json.Unmarshal([]byte(res), &payload))
	assert.Contains(t, payload.Packages, "matter/1.2.3")
	assert.Contains(t, payload.Packages, "dep-extra/9.9.9")
}

func TestListReleaseStreamDepsEmptyConanList(t *testing.T) {
	core, engineMgr, conanAPI := newReleaseStreamListCore(t)

	engineMgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(
		[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPI}}, nil,
	)
	conanAPI.EXPECT().List(gomock.Any(), gomock.Any()).AnyTimes().Return([]metadata.Package{}, nil)

	_, err := core.List(Args{
		"ids":                     []string{},
		"deps":                    true,
		metadata.ArgReleaseStream: "2026-12",
		metadata.ArgJsonOutput:    true,
	})
	require.Error(t, err)
	assert.ErrorContains(t, err, `there is no release stream named "2026-12"`)
}

func TestCollectManifestReleaseStreamDataIncludesStreamPackages(t *testing.T) {
	core, _, _ := newReleaseStreamListCore(t)

	data, err := core.collectManifestReleaseStreamData()
	require.NoError(t, err)

	pkgs := data.streamPackages["2026-12"]
	require.NotEmpty(t, pkgs)
	ids := map[string]bool{}
	for _, pkg := range pkgs {
		ids[pkg.Id] = true
	}
	assert.True(t, ids["matter"])
	assert.True(t, ids["sdm"])
	assert.False(t, ids["sdm-cli"], "subpackages must be excluded")
}

func TestListReleaseStreamHelpers_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "helpers cover empty version idVersion pickLatest and unique slices",
			run: func(t *testing.T) {
				assert.Equal(t, "bare", releaseStreamListItem{id: "bare"}.idVersion())
				assert.Nil(t, pickLatestReleaseStreamPackage(nil))
				assert.Nil(t, slicesUniqueSorted(nil))
				assert.Equal(t, []string{"a", "b"}, slicesUniqueSorted([]string{"b", "a", "a", "b"}))
			},
		},
		{
			name: "printReleaseStream rejects blank stream and surfaces helper failures",
			run: func(t *testing.T) {
				core, _, _ := newReleaseStreamListCore(t)
				_, err := core.printReleaseStream("   ", nil, "", false, false, false, true, nil)
				require.ErrorContains(t, err, `there is no release stream named ""`)

				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestReleaseStreamData{}, errors.New("scan failed")
				}
				_, err = core.printReleaseStream("2026-12", nil, "", false, false, false, true, nil)
				require.ErrorContains(t, err, "scan failed")

				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestReleaseStreamData{
						streams:        []string{"empty-stream"},
						streamPackages: map[string][]metadata.Package{"empty-stream": {}},
					}, nil
				}
				_, err = core.packagesForReleaseStreamFromManifest("empty-stream")
				require.ErrorContains(t, err, `there is no release stream named "empty-stream"`)
			},
		},
		{
			name: "packagesForReleaseStreamFromConan covers engine list and filter paths",
			run: func(t *testing.T) {
				ctrl := gomock.NewController(t)
				assetsAPI := mock_assets.NewMockAssetsAPI(ctrl)
				emptyManifest := slttestlib.TempDir(t)
				require.NoError(t, os.WriteFile(filepath.Join(emptyManifest, "pkgs.json"), []byte(`[]`), 0o644))
				assetsAPI.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(emptyManifest, nil)
				assetsAPI.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(emptyManifest, nil)

				utilAPI := mock_util.NewMockUtilAPI(ctrl)
				utilAPI.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
				utilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
				utilAPI.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().Return("", nil)
				utilAPI.EXPECT().FileExists(gomock.Any()).AnyTimes().Return(false)
				utilAPI.EXPECT().NormalizeLockRecipePath(gomock.Any()).AnyTimes().DoAndReturn(func(path string) (string, error) {
					return path, nil
				})
				utilAPI.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				utilAPI.EXPECT().GetSettings().AnyTimes().Return(map[string]string{})
				utilAPI.EXPECT().UpdateSettings(gomock.Any()).AnyTimes().Return(nil)

				engineMgr := mock_enginesapi.NewMockEngineManagerAPI(ctrl)
				conanAPI := mock_enginesapi.NewMockEngineAPI(ctrl)
				core := NewCoreExt(assetsAPI, util.NewSystemAPI(), engineMgr, utilAPI, apack.NewApackAPI())

				engineMgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return(nil, errors.New("engines down"))
				_, err := core.packagesForReleaseStreamFromConan("2026-12")
				require.ErrorContains(t, err, "engines down")

				engineMgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).Return([]enginesapi.EngineInfo{{Name: metadata.ConanEngine}}, nil)
				_, err = core.packagesForReleaseStreamFromConan("2026-12")
				require.ErrorContains(t, err, "conan engine is not available")

				engineMgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(
					[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPI}}, nil,
				)
				conanAPI.EXPECT().List([]string{"*/*@*/2026-12"}).Return(nil, errors.New("list failed"))
				_, err = core.packagesForReleaseStreamFromConan("2026-12")
				require.ErrorContains(t, err, "list failed")

				conanAPI.EXPECT().List([]string{"*/*@*/2026-12"}).Return([]metadata.Package{
					{Id: "sys", Version: "1.0.0", PackageType: metadata.PackageTypeSystem, InstallerType: metadata.ConanEngine},
					{Id: "sub", Version: "1.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine, SubPackage: true},
					{
						Id: "bad-os", Version: "1.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine,
						Archives: []metadata.Archive{{OS: "plan9", Arch: "arm"}},
					},
					{Id: "ok", Version: "2.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
				}, nil)
				pkgs, err := core.packagesForReleaseStreamFromConan("2026-12")
				require.NoError(t, err)
				require.Len(t, pkgs, 1)
				assert.Equal(t, "ok", pkgs[0].Id)

				brokenCtrl := gomock.NewController(t)
				brokenAssets := mock_assets.NewMockAssetsAPI(brokenCtrl)
				brokenAssets.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return("", errors.New("sync failed"))
				brokenAssets.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return("", errors.New("sync failed"))
				brokenCore := NewCoreExt(brokenAssets, util.NewSystemAPI(), engineMgr, utilAPI, apack.NewApackAPI())
				_, err = brokenCore.packagesForReleaseStreamFromConan("2026-12")
				require.ErrorContains(t, err, "could not sync any manifest source")
			},
		},
		{
			name: "selectReleaseStreamPackages covers invalid refs file errors and outside-stream resolve",
			run: func(t *testing.T) {
				core, engineMgr, _ := newReleaseStreamListCore(t)
				engineMgr.EXPECT().GetEngines(gomock.Any(), gomock.Any()).AnyTimes().Return(nil, nil)
				streamPkgs := []metadata.Package{
					{Id: "aiml", Version: "1.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
					{Id: "aiml", Version: "2.0.0", PackageType: metadata.PackageTypeSoftware, InstallerType: metadata.ConanEngine},
				}
				core.manifestReleaseStreamScanFn = func() (manifestReleaseStreamData, error) {
					return manifestReleaseStreamData{
						streams:        []string{"2026-12"},
						streamPackages: map[string][]metadata.Package{"2026-12": streamPkgs},
					}, nil
				}

				_, err := core.selectReleaseStreamPackages(streamPkgs, []string{"./not-a-ref"}, "", false)
				require.Error(t, err)
				assert.ErrorContains(t, err, "looks like a file path")

				_, err = core.selectReleaseStreamPackages(streamPkgs, nil, filepath.Join(slttestlib.TempDir(t), "missing.slt"), false)
				require.Error(t, err)

				_, err = core.selectReleaseStreamPackages(streamPkgs, []string{"missing-pkg"}, "", false)
				require.ErrorContains(t, err, `package "missing-pkg" is not in release stream`)

				recipePath := filepath.Join(slttestlib.TempDir(t), "outside.slt")
				require.NoError(t, os.WriteFile(recipePath, []byte(`
[dependency]
matter = "1.2.3"
`), 0o644))
				items, err := core.selectReleaseStreamPackages(streamPkgs, nil, recipePath, false)
				require.NoError(t, err)
				require.NotEmpty(t, items)
				assert.Equal(t, "matter", items[0].id)

				missingPath := filepath.Join(slttestlib.TempDir(t), "missing-outside.slt")
				require.NoError(t, os.WriteFile(missingPath, []byte(`
[dependency]
totally-missing-pkg = "1.0.0"
`), 0o644))
				_, err = core.selectReleaseStreamPackages(streamPkgs, nil, missingPath, false)
				require.ErrorContains(t, err, `package "totally-missing-pkg" is not in release stream`)

				_, err = core.inUsePackageIdsFromFile(filepath.Join(slttestlib.TempDir(t), "nope.slt"))
				require.Error(t, err)

				pkg, err := core.resolveInUseOutsideStream("matter", "")
				require.NoError(t, err)
				require.NotNil(t, pkg)
				assert.Equal(t, "matter", pkg.Id)

				pkg, err = core.resolveInUseOutsideStream("totally-missing-pkg", "")
				require.NoError(t, err)
				assert.Nil(t, pkg)

				_, err = core.resolveInUseOutsideStream("matter", "not!semver")
				require.Error(t, err)

				// Outside-stream resolve failure while selecting from --file.
				failCtrl := gomock.NewController(t)
				failAssets := mock_assets.NewMockAssetsAPI(failCtrl)
				failAssets.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return("", errors.New("resolve sync failed"))
				failAssets.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return("", errors.New("resolve sync failed"))
				failUtil := mock_util.NewMockUtilAPI(failCtrl)
				failUtil.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
				failUtil.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
				failUtil.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().DoAndReturn(func(key string) (string, error) {
					if key == "engines" {
						return "archive conan git p2", nil
					}
					return "", nil
				})
				failUtil.EXPECT().FileExists(gomock.Any()).AnyTimes().DoAndReturn(func(path string) bool {
					_, err := os.Stat(path)
					return err == nil
				})
				failUtil.EXPECT().NormalizeLockRecipePath(gomock.Any()).AnyTimes().DoAndReturn(func(path string) (string, error) {
					return path, nil
				})
				failUtil.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
				failUtil.EXPECT().GetSettings().AnyTimes().Return(map[string]string{})
				failCore := NewCoreExt(failAssets, util.NewSystemAPI(), engineMgr, failUtil, apack.NewApackAPI())
				failCore.manifestReleaseStreamScanFn = core.manifestReleaseStreamScanFn
				failRecipe := filepath.Join(slttestlib.TempDir(t), "fail-outside.slt")
				require.NoError(t, os.WriteFile(failRecipe, []byte(`
[dependency]
matter = "1.2.3"
`), 0o644))
				_, err = failCore.selectReleaseStreamPackages(streamPkgs, nil, failRecipe, false)
				require.ErrorContains(t, err, "could not sync any manifest source")

				_, err = failCore.resolveInUseOutsideStream("matter", "")
				require.ErrorContains(t, err, "could not sync any manifest source")
			},
		},
		{
			name: "expandReleaseStreamWithDeps covers empty roots engine fallback options and merge",
			run: func(t *testing.T) {
				core, engineMgr, conanAPI := newReleaseStreamListCore(t)
				out, err := core.expandReleaseStreamWithDeps(nil, "2026-12", nil)
				require.NoError(t, err)
				assert.Nil(t, out)

				engineMgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(
					[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPI}}, nil,
				)
				conanAPI.EXPECT().GetDependencies(gomock.Any()).Return(nil, errors.New("deps failed"))
				_, err = core.expandReleaseStreamWithDeps([]releaseStreamListItem{
					{id: "matter", version: "1.2.3", installerType: metadata.ConanEngine},
				}, "2026-12", nil)
				require.ErrorContains(t, err, "deps failed")

				conanAPI.EXPECT().GetDependencies(gomock.Any()).DoAndReturn(
					func(params *enginesapi.EngineParams) ([]metadata.Dependency, error) {
						require.NotNil(t, params.EngineOps)
						assert.Equal(t, "2026-12", params.EngineOps.Options[enginesapi.EngineOptionsReleaseStream])
						return []metadata.Dependency{
							// Same key as root: fills packageType from manifest when root left it empty.
							{Id: "matter", Version: "1.2.3", InstallerType: metadata.ConanEngine},
							{Id: "dep-a", Version: "1.0.0", InstallerType: metadata.ConanEngine},
							{Id: "dep-a", Version: "2.0.0", InstallerType: metadata.ConanEngine},
						}, nil
					},
				)
				merged, err := core.expandReleaseStreamWithDeps([]releaseStreamListItem{
					{id: "matter", version: "1.2.3"}, // empty installerType (Conan fallback) + empty packageType
				}, "2026-12", nil)
				require.NoError(t, err)
				refs := map[string]releaseStreamListItem{}
				for _, item := range merged {
					refs[item.idVersion()] = item
				}
				assert.Contains(t, refs, "matter/1.2.3")
				assert.Equal(t, metadata.PackageTypeSdk, refs["matter/1.2.3"].packageType)
				assert.Contains(t, refs, "dep-a/1.0.0")
				assert.Contains(t, refs, "dep-a/2.0.0")

				// Empty installerType for an id missing from the manifest falls back to Conan.
				conanAPI.EXPECT().GetDependencies(gomock.Any()).Return([]metadata.Dependency{
					{Id: "zz-not-in-manifest", Version: "1.0.0", InstallerType: metadata.ConanEngine},
				}, nil)
				_, err = core.expandReleaseStreamWithDeps([]releaseStreamListItem{
					{id: "zz-not-in-manifest", version: "1.0.0"},
				}, "2026-12", &enginesapi.EngineOptions{})
				require.NoError(t, err)

				brokenCtrl := gomock.NewController(t)
				brokenAssets := mock_assets.NewMockAssetsAPI(brokenCtrl)
				brokenAssets.EXPECT().SyncAssetByType(gomock.Any()).AnyTimes().Return("", errors.New("manifest sync failed"))
				brokenAssets.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return("", errors.New("manifest sync failed"))
				brokenUtil := mock_util.NewMockUtilAPI(brokenCtrl)
				brokenUtil.EXPECT().SltDir().AnyTimes().Return(slttestlib.TempDir(t))
				brokenUtil.EXPECT().GlobalSltDir().AnyTimes().Return(slttestlib.TempDir(t))
				brokenUtil.EXPECT().GetConfigVal(gomock.Any()).AnyTimes().Return("", nil)
				brokenUtil.EXPECT().GetSettings().AnyTimes().Return(map[string]string{})
				brokenCore := NewCoreExt(brokenAssets, util.NewSystemAPI(), engineMgr, brokenUtil, apack.NewApackAPI())
				_, err = brokenCore.expandReleaseStreamWithDeps([]releaseStreamListItem{
					{id: "x", version: "1", installerType: metadata.ConanEngine},
				}, "s", nil)
				require.ErrorContains(t, err, "could not sync any manifest source")
			},
		},
		{
			name: "printReleaseStreamPackages covers packageIdsOnly JSON and human output",
			run: func(t *testing.T) {
				items := []releaseStreamListItem{
					{id: "toolish", version: "1.0.0", packageType: metadata.PackageTypeTools},
					{id: "sdkish", version: "2.0.0", packageType: metadata.PackageTypeSdk},
					{id: "hidden", version: "3.0.0", packageType: "other"},
					{id: "bare", version: ""},
				}
				out, err := printReleaseStreamPackages("2026-12", items, true, true)
				require.NoError(t, err)
				var refs []string
				require.NoError(t, json.Unmarshal([]byte(out), &refs))
				assert.Contains(t, refs, "bare")
				assert.Contains(t, refs, "sdkish/2.0.0")

				_, err = printReleaseStreamPackages("2026-12", items, false, false)
				require.NoError(t, err)
			},
		},
		{
			name: "printReleaseStream surfaces deps expansion failure and packageIdsOnly list",
			run: func(t *testing.T) {
				core, engineMgr, conanAPI := newReleaseStreamListCore(t)
				engineMgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().Return(
					[]enginesapi.EngineInfo{{Name: metadata.ConanEngine, API: conanAPI}}, nil,
				)
				conanAPI.EXPECT().List(gomock.Any(), gomock.Any()).AnyTimes().Return([]metadata.Package{
					{Id: "matter", Version: "1.2.3", PackageType: metadata.PackageTypeSdk, InstallerType: metadata.ConanEngine},
				}, nil)
				conanAPI.EXPECT().GetDependencies(gomock.Any()).Return(nil, errors.New("expand boom"))

				_, err := core.printReleaseStream("2026-12", nil, "", true, false, false, true, nil)
				require.ErrorContains(t, err, "expand boom")

				core2 := newReleaseStreamListCoreWithAiml(t)
				res, err := core2.List(Args{
					"ids":                     []string{"aiml"},
					"packageIds":              true,
					metadata.ArgReleaseStream: "2026-12",
					metadata.ArgJsonOutput:    true,
				})
				require.NoError(t, err)
				var refs []string
				require.NoError(t, json.Unmarshal([]byte(res), &refs))
				assert.Equal(t, []string{"aiml/3.0.0"}, refs)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
