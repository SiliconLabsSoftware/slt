/*******************************************************************************
 * @file
 * @brief Tests selection of synchronized remote files by installer engine.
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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	slttestlib "slt/slt_test_lib"
)

func TestReadSyncedTimestamp(t *testing.T) {
	root := slttestlib.TempDir(t)
	dir := filepath.Join(root, "manifest")

	assert.Zero(t, readSyncedTimestamp(dir))

	slttestlib.CreateTestFile(t, dir+".zip.timestamp", "not-an-epoch")
	assert.Zero(t, readSyncedTimestamp(dir))

	slttestlib.CreateTestFile(t, dir+".zip.timestamp", " 1735689600\n")
	assert.Equal(t, int64(1735689600), readSyncedTimestamp(dir))
}

func TestGatherRemoteFilesForEngine(t *testing.T) {
	root := slttestlib.TempDir(t)
	firstDir := filepath.Join(root, "first", "manifest")
	secondDir := filepath.Join(root, "second", "manifest")
	firstRemote := filepath.Join(root, "first", "remotes", "conan-remotes.json")
	secondRemote := filepath.Join(root, "second", "remotes", "conan-remotes.json")
	slttestlib.CreateTestFile(t, firstRemote, "[]")
	slttestlib.CreateTestFile(t, secondRemote, "[]")

	sources := []syncedSource{
		{Dir: firstDir},
		{Dir: firstDir},
		{Dir: secondDir},
		{Dir: filepath.Join(root, "missing", "manifest")},
		{},
	}

	assert.Nil(t, gatherRemoteFilesForEngine(nil, "conan"))
	assert.Nil(t, gatherRemoteFilesForEngine(sources, ""))
	assert.Equal(t, []string{firstRemote, secondRemote}, gatherRemoteFilesForEngine(sources, "conan"))
}

func TestRemoteFilesByEngineFiltersSourcesAndEmptyResults(t *testing.T) {
	root := slttestlib.TempDir(t)
	publicDir := filepath.Join(root, "public", "manifest")
	restrictedDir := filepath.Join(root, "restricted", "manifest")
	publicConan := filepath.Join(root, "public", "remotes", "conan-remotes.json")
	restrictedConan := filepath.Join(root, "restricted", "remotes", "conan-remotes.json")
	slttestlib.CreateTestFile(t, publicConan, "[]")
	slttestlib.CreateTestFile(t, restrictedConan, "[]")

	public := syncedSource{Dir: publicDir}
	restricted := syncedSource{Dir: restrictedDir, IsHR: true}
	core := &Core{syncedManifestSources: []syncedSource{public, restricted}}
	engines := map[string][]metadata.RecipePackage{
		"conan": nil,
		"git":   nil,
	}

	assert.Equal(t, []syncedSource{restricted}, filterRestrictedSyncedSources(core.syncedManifestSources))
	assert.Equal(t, []string{publicConan, restrictedConan}, core.remoteFilesForEngine("conan"))
	assert.Equal(t, []string{restrictedConan}, core.restrictedRemoteFilesForEngine("conan"))
	assert.Equal(t, map[string][]string{"conan": {publicConan, restrictedConan}}, core.remoteFilesByEngine(engines))
	assert.Equal(t, map[string][]string{"conan": {restrictedConan}}, core.restrictedRemoteFilesByEngine(engines))
}
