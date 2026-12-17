/*******************************************************************************
 * @file
 * @brief Tests isolation of package test data and fake home directories under the repository.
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

package slttestlib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepoRootFindsWorkspace(t *testing.T) {
	root := RepoRoot()
	require.NotEmpty(t, root)
	assert.True(t, fileExists(filepath.Join(root, "go.work")) || fileExists(filepath.Join(root, ".git")),
		"expected go.work or .git under %s", root)
}

func TestTestDataRootUnderRepo(t *testing.T) {
	root := RepoRoot()
	assert.Equal(t, filepath.Join(root, "target", "test_data"), TestDataRoot())
}

func TestPackageTestDirUnderTestData(t *testing.T) {
	pkgDir := PackageTestDir()
	assert.True(t, strings.HasPrefix(pkgDir, TestDataRoot()), "PackageTestDir=%s TestDataRoot=%s", pkgDir, TestDataRoot())
	assert.Contains(t, pkgDir, filepath.Join("packages", "slt_test_lib"))
}

func TestTempDirIsUnderPackageTestDir(t *testing.T) {
	EnsureSandbox()
	dir := TempDir(t)
	assert.True(t, strings.HasPrefix(dir, PackageTestDir()), "TempDir=%s PackageTestDir=%s", dir, PackageTestDir())
	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	// directory must be empty
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestFakeHomeSetsEnvAndIsUnderPackage(t *testing.T) {
	EnsureSandbox()
	home := FakeHome(t)
	assert.True(t, strings.HasPrefix(home, PackageTestDir()))
	assert.Equal(t, home, os.Getenv("HOME"))
	assert.Equal(t, home, os.Getenv("USERPROFILE"))
	SeedSilabsLayout(t, home)
	_, err := os.Stat(filepath.Join(home, ".silabs", "logs", "slt"))
	require.NoError(t, err)
}

func TestTempDirDoesNotClobberFakeHome(t *testing.T) {
	home := FakeHome(t)
	_ = TempDir(t)
	assert.Equal(t, home, os.Getenv("HOME"), "TempDir must not reset HOME after FakeHome")
}

func TestSharedDirPersistsWithoutTestCleanup(t *testing.T) {
	dir := SharedDir("suite_fixture")
	require.DirExists(t, dir)
	marker := filepath.Join(dir, "keep.txt")
	require.NoError(t, os.WriteFile(marker, []byte("x"), 0o644))
	// SharedDir is not tied to t.Cleanup; recreate under a new name to avoid wipe.
	assert.FileExists(t, marker)
}

func TestEnsureSandboxSetsEnv(t *testing.T) {
	pkg := PackageTestDir()
	outsideHome := filepath.Join(pkg, "..", "outside_home_probe")
	_ = os.Setenv("HOME", outsideHome)
	_ = os.Setenv("TMPDIR", filepath.Join(pkg, "..", "outside_tmp_probe"))
	got := EnsureSandbox()
	assert.Equal(t, pkg, got)
	assert.Equal(t, filepath.Join(pkg, "home"), os.Getenv("HOME"))
	assert.Equal(t, filepath.Join(pkg, "tmp"), os.Getenv("TMPDIR"))
}
