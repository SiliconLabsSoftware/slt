/*******************************************************************************
 * @file
 * @brief Tests collection of release-stream data from package manifests.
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
	"path/filepath"
	"sort"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	"slt/slt_libs/assets"
	mockAssets "slt/slt_libs/mocks/assets"
	mockUtil "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func newManifestReleaseStreamCore(t *testing.T, manifestPath string) *Core {
	t.Helper()
	ctrl := gomock.NewController(t)
	assetsAPI := mockAssets.NewMockAssetsAPI(ctrl)
	assetsAPI.EXPECT().SyncAssetByType(assets.AssetTypeManifest).Return(manifestPath, nil)
	utilAPI := mockUtil.NewMockUtilAPI(ctrl)
	testRoot := slttestlib.TempDir(t)
	utilAPI.EXPECT().SltDir().AnyTimes().Return(testRoot)
	utilAPI.EXPECT().GlobalSltDir().AnyTimes().Return(testRoot)
	utilAPI.EXPECT().GetConfigVal(assets.AssetTypeManifest).Return("", nil)

	oldEnsureDefaults := ensureDefaultRemotesFn
	oldRestrictedRemotes := getRestrictedManifestRemotesFn
	ensureDefaultRemotesFn = func(string) error { return nil }
	getRestrictedManifestRemotesFn = func() ([]metadata.ManifestRemote, error) { return nil, nil }
	t.Cleanup(func() {
		ensureDefaultRemotesFn = oldEnsureDefaults
		getRestrictedManifestRemotesFn = oldRestrictedRemotes
	})

	return &Core{assets: assetsAPI, system: util.NewSystemAPI(), util: utilAPI}
}

func TestScanManifestReleaseStreamDataDirect(t *testing.T) {
	manifestPath := slttestlib.TempDir(t)
	slttestlib.CreateTestFile(t, filepath.Join(manifestPath, "packages.json"), `[
		{"id":"sdk","version":"1.0.0","installerType":"conan","packageType":"sdk","sltPropertyMap":{"releaseStream":" 2026-12 "}},
		{"id":"sdk","version":"2.0.0","installerType":"conan","packageType":"sdk","sltPropertyMap":{"releaseStream":"2026-12"}},
		{"id":"system","installerType":"archive","packageType":"system","sltPropertyMap":{"releaseStream":"internal"}},
		{"id":"sub","installerType":"archive","packageType":"software","subPackage":true,"sltPropertyMap":{"releaseStream":"internal"}},
		{"id":"other-os","installerType":"archive","packageType":"software","archives":[{"os":"never","arch":"never"}],"sltPropertyMap":{"releaseStream":"internal"}},
		{"id":"plain","installerType":"git","packageType":"software","sltPropertyMap":{"releaseStream":"  "}}
	]`)
	core := newManifestReleaseStreamCore(t, manifestPath)

	data, err := core.scanManifestReleaseStreamData()
	require.NoError(t, err)
	sort.Strings(data.streams)

	assert.Equal(t, []string{"2026-12", "internal"}, data.streams)
	assert.Equal(t, []string{"sdk", "plain"}, data.installableIds)
	assert.Equal(t, "sdk", data.installableByType["sdk"])
	assert.Equal(t, "software", data.installableByType["plain"])
	assert.True(t, data.manifestIds["system"])
	assert.True(t, data.streamAwareIds["other-os"])
	assert.Len(t, data.streamPackages["2026-12"], 2)
	assert.Empty(t, data.streamPackages["internal"])
}

func TestScanManifestReleaseStreamDataErrors(t *testing.T) {
	t.Run("invalid JSON", func(t *testing.T) {
		manifestPath := slttestlib.TempDir(t)
		slttestlib.CreateTestFile(t, filepath.Join(manifestPath, "bad.json"), "{")
		core := newManifestReleaseStreamCore(t, manifestPath)

		_, err := core.scanManifestReleaseStreamData()
		require.Error(t, err)
		assert.ErrorContains(t, err, "parsing error")
	})

	t.Run("manifest entry cannot be read", func(t *testing.T) {
		manifestPath := slttestlib.TempDir(t)
		slttestlib.CreateTestFile(t, filepath.Join(manifestPath, "directory", "child"), "content")
		core := newManifestReleaseStreamCore(t, manifestPath)

		_, err := core.scanManifestReleaseStreamData()
		require.Error(t, err)
	})
}

func TestCollectManifestReleaseStreamDataUsesInjectedScanner(t *testing.T) {
	want := manifestReleaseStreamData{streams: []string{"injected"}}
	core := &Core{manifestReleaseStreamScanFn: func() (manifestReleaseStreamData, error) {
		return want, errors.New("scan failed")
	}}

	got, err := core.collectManifestReleaseStreamData()
	assert.Equal(t, want, got)
	assert.EqualError(t, err, "scan failed")
}
