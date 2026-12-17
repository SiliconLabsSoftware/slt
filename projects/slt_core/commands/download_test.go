/*******************************************************************************
 * @file
 * @brief Tests engine selection and output paths for package metadata downloads.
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
	"fmt"
	"path/filepath"
	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
	"slt/slt_libs/assets"
	mockAssets "slt/slt_libs/mocks/assets"
	mock_enginesapi "slt/slt_libs/mocks/engine"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// downloadTestCore bundles the core under test with the mocks the download
// tests drive directly.
type downloadTestCore struct {
	core        *Core
	engine      *mock_enginesapi.MockEngineAPI
	mgr         *mock_enginesapi.MockEngineManagerAPI
	manifestDir string
	util        *mock_util.MockUtilAPI
}

// newDownloadTestCore builds a Core whose manifest is served from a directory
// holding manifestPkgs, so DownloadMetadata resolves installer types from the
// remote manifest instead of a local install.
func newDownloadTestCore(t *testing.T, ctrl *gomock.Controller, manifestPkgs []metadata.Package) downloadTestCore {
	t.Helper()
	t.Cleanup(withNoBootstrap())

	dir := slttestlib.TempDir(t)
	data, err := json.Marshal(manifestPkgs)
	require.NoError(t, err)
	slttestlib.CreateTestFile(t, filepath.Join(dir, "manifest.json"), string(data))

	mockEngine := mock_enginesapi.NewMockEngineAPI(ctrl)
	mockMgr := mock_enginesapi.NewMockEngineManagerAPI(ctrl)
	// this is for context.resetCancel()
	mockMgr.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	mockUtil := mock_util.NewMockUtilAPI(ctrl)
	sltDir := slttestlib.TempDir(t)
	mockUtil.EXPECT().ConvertToFromUnc(false, gomock.Any()).AnyTimes().DoAndReturn(func(_ bool, s string) string { return s })
	mockUtil.EXPECT().SltDir().AnyTimes().Return(sltDir)
	// getManifestSources (post-installations rebase) reads remotes via GlobalSltDir.
	mockUtil.EXPECT().GlobalSltDir().AnyTimes().Return(sltDir)
	mockUtil.EXPECT().GetConfigVal(assets.AssetTypeManifest).AnyTimes().Return("", nil)

	mockAssetsAPI := mockAssets.NewMockAssetsAPI(ctrl)
	mockAssetsAPI.EXPECT().SyncAssetByType(assets.AssetTypeManifest).AnyTimes().Return(dir, nil)
	mockAssetsAPI.EXPECT().SyncAssetByURL(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().Return(dir, nil)

	return downloadTestCore{
		core: &Core{
			engineManager: mockMgr,
			util:          mockUtil,
			assets:        mockAssetsAPI,
			system:        util.NewSystemAPI(),
			progressInfo:  &metadata.ProgressInfo{},
			lockCoreFn:    func() (func(), error) { return func() {}, nil },
		},
		engine:      mockEngine,
		mgr:         mockMgr,
		manifestDir: dir,
		util:        mockUtil,
	}
}

func conanManifestPkg(id string, version string) metadata.Package {
	return metadata.Package{Id: id, Version: version, InstallerType: metadata.ConanEngine}
}

func archiveManifestPkg(id string, version string) metadata.Package {
	return metadata.Package{Id: id, Version: version, InstallerType: metadata.ArchiveEngine}
}

// streamAwareConanManifestPkg is a Conan manifest row that is release-stream
// aware: sltPropertyMap.releaseStream is non-empty (see engine_data.BuildStreamAwareIndex).
func streamAwareConanManifestPkg(id string, version string, stream string) metadata.Package {
	pkg := conanManifestPkg(id, version)
	pkg.SltPropertyMap = map[string]string{metadata.ReleaseStreamKey: stream}
	return pkg
}

// The engine receives the ref exactly as the user typed it (version ranges,
// missing revisions, and all). It resolves the recipe and returns the result
// keyed by its own resolved <pkgId>/<version>; core forwards that map
// unchanged rather than re-keying it from the input ref.
func TestDownloadMetadata_HappyPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const ref = "pkgX/1.0.0@user"
	const metadataFileName = "meta.bin"
	const engineDir = "/cache/x"

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkgX", "1.0.0")})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).AnyTimes().
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata([]string{ref}, metadataFileName, gomock.Any(), gomock.Len(0)).AnyTimes().
		Return(map[string]string{"pkgX/1.0.0": engineDir}, nil)

	args := Args{
		metadata.ArgRefs:       []string{ref},
		metadata.ArgFileName:   metadataFileName,
		metadata.ArgJsonOutput: true,
	}

	got, err := testCore.core.DownloadMetadata(args)
	require.NoError(t, err)

	var decoded map[string]string
	require.NoError(t, json.Unmarshal([]byte(got), &decoded))
	expectedPath := filepath.Join(engineDir, metadataFileName)
	assert.Equal(t, expectedPath, decoded["pkgX/1.0.0"])

	args[metadata.ArgJsonOutput] = false
	stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
		res, err := testCore.core.DownloadMetadata(args)
		assert.NoError(t, err)
		assert.Equal(t, "", res)
	})

	assert.Contains(t, stdout, expectedPath)
	assert.Contains(t, stdout, "pkgX/1.0.0")
}

// Synced manifest remotes are forwarded as the engine's remote-files argument,
// the same list install passes into the Conan engine.
func TestDownloadMetadata_PassesRemoteFiles(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const ref = "pkgX/1.0.0@user"
	const metadataFileName = "meta.bin"

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkgX", "1.0.0")})
	remoteFile := filepath.Join(filepath.Dir(testCore.manifestDir), "remotes", "conan-remotes.json")
	slttestlib.CreateTestFile(t, remoteFile, "{}")

	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata([]string{ref}, metadataFileName, gomock.Any(), []string{remoteFile}).
		Return(map[string]string{"pkgX/1.0.0": "/cache/x"}, nil)

	_, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRefs:       []string{ref},
		metadata.ArgFileName:   metadataFileName,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)
}

// checkUpdates is forwarded as the engine option that becomes --check-updates.
func TestDownloadMetadata_PassesCheckUpdates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const ref = "pkgX/1.0.0@user"
	const metadataFileName = "meta.bin"

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkgX", "1.0.0")})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata([]string{ref}, metadataFileName, gomock.Any(), gomock.Len(0)).
		DoAndReturn(func(_ []string, _ string, ops enginesapi.EngineOptions, _ ...[]string) (map[string]string, error) {
			assert.Equal(t, true, ops.Options[enginesapi.EngineOptionsCheckUpdates])
			return map[string]string{"pkgX/1.0.0": "/cache/x"}, nil
		})

	_, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRefs:         []string{ref},
		metadata.ArgFileName:     metadataFileName,
		metadata.ArgJsonOutput:   true,
		metadata.ArgCheckUpdates: true,
	})
	require.NoError(t, err)
}

// --engine conan skips the manifest installer check, so download proceeds
// even when the newest manifest entry is archive.
func TestDownloadMetadata_EngineOverrideConan(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const ref = "pkgX/1.0.0@user"
	const metadataFileName = "meta.bin"
	const engineDir = "/cache/x"

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{
		archiveManifestPkg("pkgX", "2.0.0"),
		conanManifestPkg("pkgX", "1.0.0"),
	})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata([]string{ref}, metadataFileName, gomock.Any(), gomock.Len(0)).
		Return(map[string]string{"pkgX/1.0.0": engineDir}, nil)

	got, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRefs:       []string{ref},
		metadata.ArgFileName:   metadataFileName,
		metadata.ArgJsonOutput: true,
		metadata.ArgEngine:     metadata.ConanEngine,
	})
	require.NoError(t, err)

	var decoded map[string]string
	require.NoError(t, json.Unmarshal([]byte(got), &decoded))
	assert.Equal(t, filepath.Join(engineDir, metadataFileName), decoded["pkgX/1.0.0"])
}

// The same id is published on Conan (1.0.0) and archive (2.0.0). The installer
// is chosen per requested ref: a ref on the Conan version downloads, a ref on
// the archive version fails before any engine is called. Where the engine
// resolves a version range to a concrete version, the mocked engine result
// reports that resolved version - core no longer knows or cares what the
// caller originally asked for.
func TestDownloadMetadata_LatestPackageConan(t *testing.T) {
	const metadataFileName = "meta.bin"

	manifest := []metadata.Package{
		conanManifestPkg("pkgX", "1.0.0"),
		archiveManifestPkg("pkgX", "2.0.0"),
		archiveManifestPkg("pkgY", "2.0.0"),
	}
	archiveErr := fmt.Sprintf("unsupported installer type: %s, download is supported for Conan packages only",
		metadata.ArchiveEngine)

	tests := []struct {
		name string
		refs []string
		// enginePaths is what the (mocked) Conan engine returns: already
		// resolved <pkgId>/<version> -> cache dir. nil when no engine call
		// is expected.
		enginePaths map[string]string
		// want is the decoded JSON result. Core forwards enginePaths
		// unmodified (just path-joined with metadataFileName).
		want    map[string]string
		wantErr string
	}{
		{
			name:        "ref on the conan version",
			refs:        []string{"pkgX/1.0.0@user"},
			enginePaths: map[string]string{"pkgX/1.0.0": "/cache/x1"},
			want:        map[string]string{"pkgX/1.0.0": filepath.Join("/cache/x1", metadataFileName)},
		},
		{
			name:    "ref on the archive version",
			refs:    []string{"pkgX/2.0.0@user"},
			wantErr: archiveErr,
		},
		{
			name:    "ref without a version resolves to the archive latest",
			refs:    []string{"pkgX"},
			wantErr: archiveErr,
		},
		{
			name:    "one conan ref and one archive ref",
			refs:    []string{"pkgX/1.0.0@user", "pkgX/2.0.0@user"},
			wantErr: archiveErr,
		},
		{
			name:    "closest version of an archive-only id",
			refs:    []string{"pkgY/3.0.0@user"},
			wantErr: archiveErr,
		},
		{
			name:    "requested version below every manifest entry",
			refs:    []string{"pkgY/1.0.0@user"},
			wantErr: `package: "pkgY"; version "1.0.0" not found in the manifest`,
		},
		// Compatibility inputs
		{
			name:    "bare tilde resolves to the archive latest",
			refs:    []string{"pkgX/~@user"},
			wantErr: archiveErr,
		},
		{
			name: "tilde band on the conan version resolves to a concrete version",
			refs: []string{"pkgX/~1@user"},
			// The caller asked for a band with no concrete version; only the
			// engine's resolved answer has one.
			enginePaths: map[string]string{"pkgX/1.2.0": "/cache/x1"},
			want:        map[string]string{"pkgX/1.2.0": filepath.Join("/cache/x1", metadataFileName)},
		},
		{
			name:        "major.minor tilde band on the conan version resolves to a concrete version",
			refs:        []string{"pkgX/~1.0@user"},
			enginePaths: map[string]string{"pkgX/1.0.5": "/cache/x1"},
			want:        map[string]string{"pkgX/1.0.5": filepath.Join("/cache/x1", metadataFileName)},
		},
		{
			name:        "major.minor tilde band thats not in the manifest resolves to a concrete version",
			refs:        []string{"pkgX/~1.4@user"},
			enginePaths: map[string]string{"pkgX/1.4.2": "/cache/x1"},
			want:        map[string]string{"pkgX/1.4.2": filepath.Join("/cache/x1", metadataFileName)},
		},
		{
			name:    "tilde band on the archive version",
			refs:    []string{"pkgX/~2@user"},
			wantErr: archiveErr,
		},
		{
			name:    "comparison range is not a parsable version and resolves to the archive latest",
			refs:    []string{"pkgX/[>0 <2.0.0]@user"},
			wantErr: archiveErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			testCore := newDownloadTestCore(t, ctrl, manifest)
			if tc.wantErr == "" {
				testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
					Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
				testCore.engine.EXPECT().DownloadMetadata(tc.refs, metadataFileName, gomock.Any(), gomock.Len(0)).
					Return(tc.enginePaths, nil)
			}

			got, err := testCore.core.DownloadMetadata(Args{
				metadata.ArgRefs:       tc.refs,
				metadata.ArgFileName:   metadataFileName,
				metadata.ArgJsonOutput: true,
			})
			if tc.wantErr != "" {
				assert.Empty(t, got)
				if assert.Error(t, err) {
					assert.Equal(t, tc.wantErr, err.Error())
				}
				return
			}
			require.NoError(t, err)

			var decoded map[string]string
			require.NoError(t, json.Unmarshal([]byte(got), &decoded))
			assert.Equal(t, tc.want, decoded)
		})
	}
}

// The manifest is only consulted for the installer type. The requested version
// does not have to be listed: the greatest manifest version that does not
// exceed it selects the installer, and the requested ref is what is downloaded.
func TestDownloadMetadata_ManifestVersionDiffers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const ref = "pkgY/10.0.0@user"
	const metadataFileName = "meta.bin"
	const engineDir = "/cache/y"

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkgY", "9.9.9")})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata([]string{ref}, metadataFileName, gomock.Any(), gomock.Len(0)).
		Return(map[string]string{"pkgY/10.0.0": engineDir}, nil)

	got, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRefs:       []string{ref},
		metadata.ArgFileName:   metadataFileName,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)

	var decoded map[string]string
	require.NoError(t, json.Unmarshal([]byte(got), &decoded))
	assert.Equal(t, filepath.Join(engineDir, metadataFileName), decoded["pkgY/10.0.0"])
}

func TestDownloadMetadata_MultiplePackages(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const refA = "pkgA/1.0.0@user"
	const refB = "pkgB/2.0.0@user"
	const metadataFileName = "meta.bin"

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{
		conanManifestPkg("pkgA", "1.0.0"),
		conanManifestPkg("pkgB", "2.0.0"),
	})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata([]string{refA, refB}, metadataFileName, gomock.Any(), gomock.Len(0)).
		Return(map[string]string{"pkgA/1.0.0": "/cache/a", "pkgB/2.0.0": "/cache/b"}, nil)

	got, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRefs:       []string{refA, refB},
		metadata.ArgFileName:   metadataFileName,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)

	var decoded map[string]string
	require.NoError(t, json.Unmarshal([]byte(got), &decoded))
	assert.Equal(t, filepath.Join("/cache/a", metadataFileName), decoded["pkgA/1.0.0"])
	assert.Equal(t, filepath.Join("/cache/b", metadataFileName), decoded["pkgB/2.0.0"])
}

// --release-stream is applied in core the way install applies a recipe
// release-stream: only manifest stream-aware packages get the stream as their
// Conan channel, |escape refs are untouched, a channel the user typed is kept,
// and the engine never receives the relstream option. The engine strips the
// channel (and any revision) back off before returning its result, so the
// mocked engine result here is already in bare <pkgId>/<version> form, and
// core forwards it unchanged.
func TestDownloadMetadata_ReleaseStream(t *testing.T) {
	const stream = "2026-12"
	const metadataFileName = "meta.bin"

	manifest := []metadata.Package{
		streamAwareConanManifestPkg("aware", "1.0.0", stream),
		streamAwareConanManifestPkg("pinned", "3.0.0", stream),
		conanManifestPkg("plain", "2.0.0"),
	}

	tests := []struct {
		name          string
		releaseStream string
		refs          []string
		engineRefs    []string
		// keys are the bare <pkgId>/<version> keys the engine reports for
		// each engineRef, in the same order.
		keys []string
	}{
		{
			name:          "stream-aware without channel gets the stream",
			releaseStream: stream,
			refs:          []string{"aware/1.0.0"},
			engineRefs:    []string{"aware/1.0.0@silabs/" + stream},
			keys:          []string{"aware/1.0.0"},
		},
		{
			name:          "stream-aware with explicit user keeps the user",
			releaseStream: stream,
			refs:          []string{"aware/1.0.0@acme"},
			engineRefs:    []string{"aware/1.0.0@acme/" + stream},
			keys:          []string{"aware/1.0.0"},
		},
		{
			name:          "stream-aware with explicit channel is unchanged",
			releaseStream: stream,
			refs:          []string{"aware/1.0.0@silabs/2027-06"},
			engineRefs:    []string{"aware/1.0.0@silabs/2027-06"},
			keys:          []string{"aware/1.0.0"},
		},
		{
			name:          "stream-aware with escape is unchanged",
			releaseStream: stream,
			refs:          []string{"aware/1.0.0|escape"},
			engineRefs:    []string{"aware/1.0.0|escape"},
			keys:          []string{"aware/1.0.0"},
		},
		{
			name:          "not stream-aware is unchanged",
			releaseStream: stream,
			refs:          []string{"plain/2.0.0"},
			engineRefs:    []string{"plain/2.0.0"},
			keys:          []string{"plain/2.0.0"},
		},
		{
			name:          "empty stream is unchanged",
			releaseStream: "",
			refs:          []string{"aware/1.0.0"},
			engineRefs:    []string{"aware/1.0.0"},
			keys:          []string{"aware/1.0.0"},
		},
		{
			name:          "whitespace stream is unchanged",
			releaseStream: "   ",
			refs:          []string{"aware/1.0.0"},
			engineRefs:    []string{"aware/1.0.0"},
			keys:          []string{"aware/1.0.0"},
		},
		{
			name:          "mixed batch keeps order",
			releaseStream: stream,
			refs:          []string{"plain/2.0.0", "aware/1.0.0", "pinned/3.0.0@silabs/2027-06"},
			engineRefs:    []string{"plain/2.0.0", "aware/1.0.0@silabs/" + stream, "pinned/3.0.0@silabs/2027-06"},
			keys:          []string{"plain/2.0.0", "aware/1.0.0", "pinned/3.0.0"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			testCore := newDownloadTestCore(t, ctrl, manifest)
			testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
				Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)

			enginePaths := make(map[string]string, len(tc.keys))
			want := make(map[string]string, len(tc.keys))
			for i, key := range tc.keys {
				dir := fmt.Sprintf("/cache/%d", i)
				enginePaths[key] = dir
				want[key] = filepath.Join(dir, metadataFileName)
			}
			testCore.engine.EXPECT().DownloadMetadata(tc.engineRefs, metadataFileName, gomock.Any(), gomock.Len(0)).
				DoAndReturn(func(_ []string, _ string, engineOps enginesapi.EngineOptions, _ ...[]string) (map[string]string, error) {
					assert.NotContains(t, engineOps.Options, enginesapi.EngineOptionsReleaseStream,
						"release stream must be applied to refs, not passed to Conan")
					return enginePaths, nil
				})

			got, err := testCore.core.DownloadMetadata(Args{
				metadata.ArgRefs:          tc.refs,
				metadata.ArgFileName:      metadataFileName,
				metadata.ArgJsonOutput:    true,
				metadata.ArgReleaseStream: tc.releaseStream,
			})
			require.NoError(t, err)

			var decoded map[string]string
			require.NoError(t, json.Unmarshal([]byte(got), &decoded))
			assert.Equal(t, want, decoded)
		})
	}
}

// In human-readable mode the applied release stream is reported, the same
// message install prints.
func TestDownloadMetadata_ReleaseStreamReportsUsage(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const stream = "2026-12"
	const ref = "aware/1.0.0"
	const engineRef = "aware/1.0.0@silabs/" + stream

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{streamAwareConanManifestPkg("aware", "1.0.0", stream)})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata([]string{engineRef}, "meta.bin", gomock.Any(), gomock.Len(0)).
		Return(map[string]string{"aware/1.0.0": "/cache/aware"}, nil)

	stdout, _ := slttestlib.StealOutErrAndReport(t, func() {
		res, err := testCore.core.DownloadMetadata(Args{
			metadata.ArgRefs:          []string{ref},
			metadata.ArgFileName:      "meta.bin",
			metadata.ArgJsonOutput:    false,
			metadata.ArgReleaseStream: stream,
		})
		assert.NoError(t, err)
		assert.Equal(t, "", res)
	})

	assert.Contains(t, stdout, "Using release-stream: "+stream)
	assert.Contains(t, stdout, ref)
}

func TestDownloadMetadata_GetEnginesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkgX", "1.0.0")})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return(nil, errors.New("GetEngines error"))

	got, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRefs:       []string{"pkgX/1.0.0@user"},
		metadata.ArgFileName:   "meta.bin",
		metadata.ArgJsonOutput: true,
	})
	assert.Empty(t, got)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "GetEngines error")
	}
}

func TestDownloadMetadata_EngineDownloadError(t *testing.T) {
	ctrl := gomock.NewController(t)

	const message = "DownloadMetadata error\ncheck \"remote settings\""
	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkgX", "1.0.0")})
	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil).Times(2)
	testCore.engine.EXPECT().DownloadMetadata(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Len(0)).
		Return(nil, errors.New(message)).Times(2)

	for _, mode := range []struct {
		name string
		json bool
	}{{"text", false}, {"json", true}} {
		t.Run(mode.name, func(t *testing.T) {
			got, err := testCore.core.DownloadMetadata(Args{
				metadata.ArgRefs:       []string{"pkgX/1.0.0@user"},
				metadata.ArgFileName:   "meta.bin",
				metadata.ArgJsonOutput: mode.json,
			})
			assert.Empty(t, got)
			require.EqualError(t, err, "failed to download metadata: "+message)
		})
	}
}

func TestDownloadMetadata_WrongArgs(t *testing.T) { // Created by GitHub Copilot
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockMgr := mock_enginesapi.NewMockEngineManagerAPI(ctrl)
	mockMgr.EXPECT().GetInstalledEngines().AnyTimes().Return([]enginesapi.EngineInfo{}, nil)

	coreTest := &Core{
		engineManager: mockMgr,
		util:          util.NewUtilAPI(),
	}
	validRef := "pkgX/1.0.0@user"

	tests := []struct {
		name    string
		args    Args
		wantErr string
	}{
		{"missing refs", Args{}, "no package references supplied"},
		{"bad refs", Args{metadata.ArgRefs: 25}, "refs parameter of wrong type: 25 (expected []string)"},
		{"bad useUnc", Args{metadata.ArgRefs: []string{validRef}, metadata.UseUnc: "true"}, "useUnc parameter of wrong type: true (expected bool)"},
		{"bad json", Args{metadata.ArgRefs: []string{validRef}, metadata.ArgJsonOutput: "true"}, "json parameter of wrong type: true (expected bool)"},
		{"bad fileName", Args{metadata.ArgRefs: []string{validRef}, metadata.ArgFileName: 7}, "fileName parameter of wrong type: 7 (expected string)"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ret, err := coreTest.DownloadMetadata(tc.args)
			assert.Empty(t, ret, "expect no return payload on error")
			if assert.Error(t, err) {
				assert.Equal(t, tc.wantErr, err.Error())
			}
		})
	}
}

func TestDoDownloadMetadata_Errors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkg", "1.2.3")})

	t.Run("unparsable ref", func(t *testing.T) {
		ret, err := testCore.core.doDownloadMetadata([]string{"pkg/~wrong.version"}, "", true, true, "", false, "")
		assert.Empty(t, ret)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "wrong references")
		}
	})

	t.Run("id missing from manifest", func(t *testing.T) {
		ret, err := testCore.core.doDownloadMetadata([]string{"ghost/1.0.0"}, "meta.bin", true, false, "", false, "")
		assert.Empty(t, ret)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), `package: "ghost"; version: "1.0.0" not found in the manifest`)
		}
	})
}

// findInstallerForRef resolves the ref with the same search install uses
// (exact, "~", "~1.2", "|prerelease") plus SearchClosest. A version the
// manifest does not contain resolves to the greatest listed version that does
// not exceed it. Download succeeds only when that entry's installer is Conan.
func TestDownloadInstallerForRef(t *testing.T) {
	archiveErr := fmt.Sprintf("unsupported installer type: %s, download is supported for Conan packages only",
		metadata.ArchiveEngine)
	mixed := []metadata.Package{
		conanManifestPkg("pkgX", "1.0.0"),
		conanManifestPkg("pkgX", "1.2.0"),
		archiveManifestPkg("pkgX", "2.0.0"),
	}
	// Latest release is archive; a newer conan prerelease exists.
	withPrerelease := append(append([]metadata.Package{}, mixed...), conanManifestPkg("pkgX", "3.0.0-beta.1"))
	// Not installable on this platform. Like install, the manifest search does
	// not filter on IsInstallable, so this entry is still a candidate.
	foreignArchive := metadata.Package{
		Id:            "pkgX",
		Version:       "3.0.0",
		InstallerType: metadata.ArchiveEngine,
		Archives:      []metadata.Archive{{OS: "plan9", Arch: "mips"}},
	}

	tests := []struct {
		name     string
		manifest []metadata.Package
		ref      string
		want     string
		wantErr  string
	}{
		{
			name: "all conan at any version",
			manifest: []metadata.Package{
				conanManifestPkg("pkgX", "1.0.0"),
				conanManifestPkg("pkgX", "2.0.0"),
				conanManifestPkg("other", "1.0.0"),
			},
			ref:  "pkgX",
			want: metadata.ConanEngine,
		},
		{
			name:     "non installable entries are not filtered",
			manifest: []metadata.Package{conanManifestPkg("pkgX", "1.0.0"), foreignArchive},
			ref:      "pkgX",
			wantErr:  archiveErr,
		},
		{
			name:     "id not in manifest",
			manifest: []metadata.Package{conanManifestPkg("pkgX", "1.0.0")},
			ref:      "ghost",
			wantErr:  `package: "ghost"; version: "" not found in the manifest`,
		},
		{
			name:     "empty installer type",
			manifest: []metadata.Package{{Id: "pkgX", Version: "1.0.0"}},
			ref:      "pkgX",
			wantErr:  "Installer type is not found for package pkgX/",
		},
		{
			name:     "empty installer type on one entry",
			manifest: []metadata.Package{conanManifestPkg("pkgX", "1.0.0"), {Id: "pkgX", Version: "2.0.0"}},
			ref:      "pkgX",
			wantErr:  "Installer type is not found for package pkgX/",
		},
		{
			name: "latest entry is conan",
			manifest: []metadata.Package{
				archiveManifestPkg("pkgX", "1.0.0"),
				conanManifestPkg("pkgX", "2.0.0"),
			},
			ref:  "pkgX",
			want: metadata.ConanEngine,
		},
		{
			name:     "latest entry is archive",
			manifest: mixed,
			ref:      "pkgX",
			wantErr:  archiveErr,
		},
		{
			name:     "unsupported installer type",
			manifest: []metadata.Package{{Id: "pkgX", Version: "1.0.0", InstallerType: metadata.ArchiveEngine}},
			ref:      "pkgX",
			wantErr:  archiveErr,
		},
		// Per-ref version resolution
		{
			name:     "exact version on conan entry",
			manifest: mixed,
			ref:      "pkgX/1.0.0",
			want:     metadata.ConanEngine,
		},
		{
			name:     "exact version on archive entry",
			manifest: mixed,
			ref:      "pkgX/2.0.0",
			wantErr:  archiveErr,
		},
		{
			name:     "bare tilde picks latest release",
			manifest: mixed,
			ref:      "pkgX/~",
			wantErr:  archiveErr,
		},
		{
			name:     "tilde major band picks conan",
			manifest: mixed,
			ref:      "pkgX/~1",
			want:     metadata.ConanEngine,
		},
		{
			name:     "tilde major.minor band picks conan",
			manifest: mixed,
			ref:      "pkgX/~1.2",
			want:     metadata.ConanEngine,
		},
		{
			name:     "tilde major.minor.patch band picks conan",
			manifest: mixed,
			ref:      "pkgX/~1.0.0",
			want:     metadata.ConanEngine,
		},
		{
			name:     "tilde band picks archive",
			manifest: mixed,
			ref:      "pkgX/~2",
			wantErr:  archiveErr,
		},
		{
			name:     "empty version counts prereleases as latest",
			manifest: withPrerelease,
			ref:      "pkgX",
			want:     metadata.ConanEngine,
		},
		{
			// ~3 excludes 3.0.0-beta.1 without |prerelease, so the band is empty.
			// The greatest release below that band is the archive 2.0.0.
			name:     "tilde band without prerelease qualifier resolves below the band",
			manifest: withPrerelease,
			ref:      "pkgX/~3",
			wantErr:  archiveErr,
		},
		{
			name:     "tilde band with prerelease qualifier picks conan prerelease",
			manifest: withPrerelease,
			ref:      "pkgX/~3|prerelease",
			want:     metadata.ConanEngine,
		},
		{
			name:     "requested version above the only manifest entry",
			manifest: []metadata.Package{conanManifestPkg("pkgY", "9.9.9")},
			ref:      "pkgY/10.0.0",
			want:     metadata.ConanEngine,
		},
		{
			name:     "requested version below every manifest entry",
			manifest: []metadata.Package{conanManifestPkg("pkgY", "9.9.9")},
			ref:      "pkgY/1.0.0",
			wantErr:  `package: "pkgY"; version "1.0.0" not found in the manifest`,
		},
		{
			name:     "requested version between conan releases",
			manifest: mixed,
			ref:      "pkgX/1.5.0",
			want:     metadata.ConanEngine,
		},
		{
			name: "closest tilde and exact versions",
			manifest: []metadata.Package{
				conanManifestPkg("pkgX", "1.0.0"),
				conanManifestPkg("pkgX", "1.5.0"),
				archiveManifestPkg("pkgX", "2.0.0"),
			},
			ref:  "pkgX/~1.4",
			want: metadata.ConanEngine,
		},
		{
			name: "closest tilde between releases",
			manifest: []metadata.Package{
				conanManifestPkg("pkgX", "1.0.0"),
				conanManifestPkg("pkgX", "1.5.0"),
				archiveManifestPkg("pkgX", "2.0.0"),
			},
			ref:  "pkgX/~1.6",
			want: metadata.ConanEngine,
		},
		{
			name: "closest tilde above every release",
			manifest: []metadata.Package{
				conanManifestPkg("pkgX", "1.0.0"),
				conanManifestPkg("pkgX", "1.5.0"),
				archiveManifestPkg("pkgX", "2.0.0"),
			},
			ref:     "pkgX/~9.4",
			wantErr: archiveErr,
		},
		{
			name: "closest exact version",
			manifest: []metadata.Package{
				conanManifestPkg("pkgX", "1.0.0"),
				conanManifestPkg("pkgX", "1.5.0"),
				archiveManifestPkg("pkgX", "2.0.0"),
			},
			ref:  "pkgX/1.7.5",
			want: metadata.ConanEngine,
		},
		{
			name: "closest prerelease request",
			manifest: []metadata.Package{
				conanManifestPkg("pkgX", "1.0.0"),
				conanManifestPkg("pkgX", "1.5.0"),
				archiveManifestPkg("pkgX", "2.0.0"),
			},
			ref:  "pkgX/1.8.2-alpha1",
			want: metadata.ConanEngine,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recipe, err := metadata.MakeReсipeFromRef(tc.ref)
			require.NoError(t, err)
			got, err := findInstallerForRef(tc.manifest, recipe)
			if tc.wantErr != "" {
				assert.Empty(t, got)
				if assert.Error(t, err) {
					assert.Equal(t, tc.wantErr, err.Error())
				}
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// In Conan, * is not a filepath glob: it means any file at any depth under the
// path before the first segment containing *.
func TestMetadataResultPath(t *testing.T) {
	metadataDir := filepath.Join("cache", "metadata")

	tests := []struct {
		metadataPath string
		want         string
	}{
		{"demos/a.s37", filepath.Join(metadataDir, "demos/a.s37")},
		{"studio/*", filepath.Join(metadataDir, "studio")},
		{"studio/board/*", filepath.Join(metadataDir, "studio/board")},
		{"*", metadataDir},
	}

	for _, tc := range tests {
		t.Run(tc.metadataPath, func(t *testing.T) {
			assert.Equal(t, tc.want, metadataResultPath(metadataDir, tc.metadataPath))
		})
	}
}

// writeDownloadRecipe writes a pkg.slt fixture and returns its path. It also
// primes the util mock with what ReadRecipeFile validation asks for.
func writeDownloadRecipe(t *testing.T, testCore downloadTestCore, content string) string {
	t.Helper()
	testCore.util.EXPECT().ValidateVersionAgainstSltSpec(gomock.Any()).AnyTimes().Return(nil)
	testCore.util.EXPECT().GetConfigVal("engines").AnyTimes().Return("archive conan", nil)
	path := filepath.Join(slttestlib.TempDir(t), "pkg.slt")
	slttestlib.CreateTestFile(t, path, content)
	return path
}

// A recipe supplies the package list: every dependency becomes an engine ref
// in recipe order, and the recipe release-stream is applied exactly like
// --release-stream (stream-aware packages only).
func TestDownloadMetadata_RecipeFile(t *testing.T) {
	const stream = "2026-12"
	const metadataFileName = "meta.bin"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{
		streamAwareConanManifestPkg("aware", "1.0.0", stream),
		conanManifestPkg("plain", "2.0.0"),
	})
	recipe := writeDownloadRecipe(t, testCore, `version = 1
release-stream = "`+stream+`"

[dependency]
  aware = { version = "1.0.0", installer = "conan" }
  plain = { version = "2.0.0" }
`)

	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata(
		[]string{"aware/1.0.0@silabs/" + stream, "plain/2.0.0"}, metadataFileName, gomock.Any(), gomock.Len(0)).
		Return(map[string]string{"aware/1.0.0": "/cache/aware", "plain/2.0.0": "/cache/plain"}, nil)

	got, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRecipeFile: recipe,
		metadata.ArgFileName:   metadataFileName,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)

	var decoded map[string]string
	require.NoError(t, json.Unmarshal([]byte(got), &decoded))
	assert.Equal(t, map[string]string{
		"aware/1.0.0": filepath.Join("/cache/aware", metadataFileName),
		"plain/2.0.0": filepath.Join("/cache/plain", metadataFileName),
	}, decoded)
}

// Without a release-stream in the recipe or on the command line the recipe
// refs reach the engine as written.
func TestDownloadMetadata_RecipeFileNoStream(t *testing.T) {
	const metadataFileName = "meta.bin"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("plain", "2.0.0")})
	recipe := writeDownloadRecipe(t, testCore, `version = 1

[dependency]
  plain = { version = "2.0.0", user = "acme", channel = "dev", prerelease = true }
`)

	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata(
		[]string{"plain/2.0.0@acme/dev|prerelease"}, metadataFileName, gomock.Any(), gomock.Len(0)).
		Return(map[string]string{"plain/2.0.0": "/cache/plain"}, nil)

	_, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRecipeFile: recipe,
		metadata.ArgFileName:   metadataFileName,
		metadata.ArgJsonOutput: true,
	})
	require.NoError(t, err)
}

// A non-empty --release-stream wins over the recipe release-stream.
func TestDownloadMetadata_RecipeFileCliReleaseStreamWins(t *testing.T) {
	const recipeStream = "2026-12"
	const cliStream = "2027-06"
	const metadataFileName = "meta.bin"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{
		streamAwareConanManifestPkg("aware", "1.0.0", recipeStream),
	})
	recipe := writeDownloadRecipe(t, testCore, `version = 1
release-stream = "`+recipeStream+`"

[dependency]
  aware = { version = "1.0.0" }
`)

	testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
		Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
	testCore.engine.EXPECT().DownloadMetadata(
		[]string{"aware/1.0.0@silabs/" + cliStream}, metadataFileName, gomock.Any(), gomock.Len(0)).
		Return(map[string]string{"aware/1.0.0": "/cache/aware"}, nil)

	_, err := testCore.core.DownloadMetadata(Args{
		metadata.ArgRecipeFile:    recipe,
		metadata.ArgFileName:      metadataFileName,
		metadata.ArgJsonOutput:    true,
		metadata.ArgReleaseStream: cliStream,
	})
	require.NoError(t, err)
}

// The recipe installer decides per package: conan skips the manifest lookup,
// anything else is rejected before an engine is called, and an unset installer
// falls back to the manifest. --engine conan overrides the recipe installer.
func TestDownloadMetadata_RecipeFileInstaller(t *testing.T) {
	const metadataFileName = "meta.bin"
	archiveErr := fmt.Sprintf("unsupported installer type: %s, download is supported for Conan packages only",
		metadata.ArchiveEngine)

	tests := []struct {
		name         string
		manifest     []metadata.Package
		recipeDeps   string
		engine       string
		wantEngine   bool
		wantErr      string
		engineResult map[string]string
	}{
		{
			name:         "conan installer is not in the manifest",
			manifest:     []metadata.Package{archiveManifestPkg("other", "1.0.0")},
			recipeDeps:   `ghost = { version = "1.0.0", installer = "conan" }`,
			wantEngine:   true,
			engineResult: map[string]string{"ghost/1.0.0": "/cache/ghost"},
		},
		{
			name:       "archive installer in the recipe is rejected",
			manifest:   []metadata.Package{conanManifestPkg("pkgX", "1.0.0")},
			recipeDeps: `pkgX = { version = "1.0.0", installer = "archive" }`,
			wantErr:    archiveErr,
		},
		{
			name:       "unset installer resolved to archive by the manifest is rejected",
			manifest:   []metadata.Package{archiveManifestPkg("pkgX", "1.0.0")},
			recipeDeps: `pkgX = { version = "1.0.0" }`,
			wantErr:    archiveErr,
		},
		{
			name:         "engine override skips the recipe installer check",
			manifest:     []metadata.Package{conanManifestPkg("pkgX", "1.0.0")},
			recipeDeps:   `pkgX = { version = "1.0.0", installer = "archive" }`,
			engine:       metadata.ConanEngine,
			wantEngine:   true,
			engineResult: map[string]string{"pkgX/1.0.0": "/cache/x"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			testCore := newDownloadTestCore(t, ctrl, tc.manifest)
			recipe := writeDownloadRecipe(t, testCore, "version = 1\n\n[dependency]\n  "+tc.recipeDeps+"\n")
			if tc.wantEngine {
				testCore.mgr.EXPECT().GetEngines(metadata.ConanEngine, gomock.Any()).
					Return([]enginesapi.EngineInfo{{API: testCore.engine}}, nil)
				testCore.engine.EXPECT().DownloadMetadata(gomock.Any(), metadataFileName, gomock.Any(), gomock.Len(0)).
					Return(tc.engineResult, nil)
			}

			got, err := testCore.core.DownloadMetadata(Args{
				metadata.ArgRecipeFile: recipe,
				metadata.ArgFileName:   metadataFileName,
				metadata.ArgJsonOutput: true,
				metadata.ArgEngine:     tc.engine,
			})
			if tc.wantErr != "" {
				assert.Empty(t, got)
				if assert.Error(t, err) {
					assert.Equal(t, tc.wantErr, err.Error())
				}
				return
			}
			require.NoError(t, err)
			assert.NotEmpty(t, got)
		})
	}
}

// A missing recipe file fails before any manifest or engine work, and a recipe
// cannot be combined with explicit refs.
func TestDownloadMetadata_RecipeFileErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	testCore := newDownloadTestCore(t, ctrl, []metadata.Package{conanManifestPkg("pkgX", "1.0.0")})
	missing := filepath.Join(slttestlib.TempDir(t), "missing", "pkg.slt")

	t.Run("missing file", func(t *testing.T) {
		got, err := testCore.core.DownloadMetadata(Args{
			metadata.ArgRecipeFile: missing,
			metadata.ArgFileName:   "meta.bin",
			metadata.ArgJsonOutput: true,
		})
		assert.Empty(t, got)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "File not found: "+missing)
		}
	})

	t.Run("recipe and refs together", func(t *testing.T) {
		got, err := testCore.core.DownloadMetadata(Args{
			metadata.ArgRecipeFile: missing,
			metadata.ArgRefs:       []string{"pkgX/1.0.0"},
			metadata.ArgFileName:   "meta.bin",
		})
		assert.Empty(t, got)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "cannot be combined")
		}
	})

	t.Run("wrong type", func(t *testing.T) {
		got, err := testCore.core.DownloadMetadata(Args{
			metadata.ArgRecipeFile: 7,
			metadata.ArgFileName:   "meta.bin",
		})
		assert.Empty(t, got)
		if assert.Error(t, err) {
			assert.Equal(t, "recipeFile parameter of wrong type: 7 (expected string)", err.Error())
		}
	})
}
