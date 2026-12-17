/*******************************************************************************
 * @file
 * @brief Tests filesystem operations used to create, inspect, and delete installation roots.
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

package installations

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingFilesystem struct {
	osFilesystem
	mkdirErr      error
	createTempErr error
	removeErr     error
	removeAllErr  error
	statErr       error
	lstatErr      error
	renameErr     error
	readDirErr    error
}

func (f failingFilesystem) ReadDir(path string) ([]os.DirEntry, error) {
	if f.readDirErr != nil {
		return nil, f.readDirErr
	}
	return f.osFilesystem.ReadDir(path)
}

func TestResolveSetPropagatesDirectoryReadFailure(t *testing.T) {
	target := filepath.Join(slttestlib.TempDir(t), "slt")
	require.NoError(t, os.Mkdir(target, 0o755))
	wantErr := errors.New("directory read denied")
	api := newInstallationsAPI("", failingFilesystem{readDirErr: wantErr})
	_, err := api.ResolveSet(Catalog{}, target)
	require.ErrorIs(t, err, wantErr)
	require.ErrorContains(t, err, "read installation destination")
	_, err = os.Stat(filepath.Join(target, "local.json"))
	assert.True(t, os.IsNotExist(err))
}

func (f failingFilesystem) Stat(path string) (os.FileInfo, error) {
	if f.statErr != nil {
		return nil, f.statErr
	}
	return f.osFilesystem.Stat(path)
}

func (f failingFilesystem) Lstat(path string) (os.FileInfo, error) {
	if f.lstatErr != nil {
		return nil, f.lstatErr
	}
	return f.osFilesystem.Lstat(path)
}

func (f failingFilesystem) Rename(oldPath, newPath string) error {
	if f.renameErr != nil {
		return f.renameErr
	}
	return f.osFilesystem.Rename(oldPath, newPath)
}

func (f failingFilesystem) MkdirAll(path string, perm os.FileMode) error {
	if f.mkdirErr != nil {
		return f.mkdirErr
	}
	return f.osFilesystem.MkdirAll(path, perm)
}

func (f failingFilesystem) CreateTemp(dir, pattern string) (*os.File, error) {
	if f.createTempErr != nil {
		return nil, f.createTempErr
	}
	return f.osFilesystem.CreateTemp(dir, pattern)
}

func (f failingFilesystem) RemoveAll(path string) error {
	if f.removeAllErr != nil {
		return f.removeAllErr
	}
	return f.osFilesystem.RemoveAll(path)
}

func (f failingFilesystem) Remove(path string) error {
	if f.removeErr != nil {
		return f.removeErr
	}
	return f.osFilesystem.Remove(path)
}

func TestCreateEmptyAndDefaultContentDeletion(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	api := NewInstallationsAPI(global)
	require.NoError(t, api.CreateEmpty(global))
	require.NoError(t, os.WriteFile(filepath.Join(global, "settings.toml"), []byte("keep"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(global, "engines"), 0o755))
	require.NoError(t, api.DeleteContent(global, global))
	_, err := os.Stat(filepath.Join(global, "settings.toml"))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(global, "engines"))
	assert.True(t, os.IsNotExist(err))
}

func TestCreateEmptyPropagatesFilesystemFailures(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "install", "slt")
	api := newInstallationsAPI("", failingFilesystem{mkdirErr: errors.New("mkdir failed")})
	require.ErrorContains(t, api.CreateEmpty(path), "mkdir failed")
}

func TestCreateEmptyHandlesExistingLocalAndRenameFailure(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "install", "slt")
	api := NewInstallationsAPI("")
	require.NoError(t, api.CreateEmpty(path))
	require.NoError(t, api.CreateEmpty(path))

	failed := newInstallationsAPI("", failingFilesystem{renameErr: errors.New("rename failed")})
	failedPath := filepath.Join(slttestlib.TempDir(t), "failed", "slt")
	require.ErrorContains(t, failed.CreateEmpty(failedPath), "rename failed")

	tempFailed := newInstallationsAPI("", failingFilesystem{createTempErr: errors.New("temp failed")})
	require.ErrorContains(t, tempFailed.CreateEmpty(filepath.Join(slttestlib.TempDir(t), "temp", "slt")), "temp failed")

	statFailed := newInstallationsAPI("", failingFilesystem{statErr: errors.New("stat failed")})
	require.ErrorContains(t, statFailed.CreateEmpty(filepath.Join(slttestlib.TempDir(t), "stat", "slt")), "stat failed")
}

func TestCreateEmptyTrackedReportsOnlyContentCreatedByThisCall(t *testing.T) {
	api := NewInstallationsAPI("")
	root := slttestlib.TempDir(t)

	createdPath := filepath.Join(root, "created", "slt")
	creation, err := api.CreateEmptyTracked(createdPath)
	require.NoError(t, err)
	assert.True(t, creation.DirectoryCreated)
	assert.True(t, creation.LocalCreated)
	assert.True(t, creation.Created())

	existingDir := filepath.Join(root, "existing", "slt")
	require.NoError(t, os.MkdirAll(existingDir, 0o755))
	creation, err = api.CreateEmptyTracked(existingDir)
	require.NoError(t, err)
	assert.False(t, creation.DirectoryCreated)
	assert.True(t, creation.LocalCreated)

	creation, err = api.CreateEmptyTracked(existingDir)
	require.NoError(t, err)
	assert.False(t, creation.Created())
}

func TestCleanupEmptyCreationRemovesOnlyTrackedContent(t *testing.T) {
	api := NewInstallationsAPI("")
	root := slttestlib.TempDir(t)

	createdPath := filepath.Join(root, "created", "slt")
	require.NoError(t, os.MkdirAll(createdPath, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(createdPath, "local.json"), []byte("[]\n"), 0o600))
	require.NoError(t, api.CleanupEmptyCreation(createdPath, EmptyCreation{DirectoryCreated: true, LocalCreated: true}))
	_, err := os.Stat(createdPath)
	assert.True(t, os.IsNotExist(err))

	existingPath := filepath.Join(root, "existing", "slt")
	require.NoError(t, os.MkdirAll(existingPath, 0o755))
	marker := filepath.Join(existingPath, "keep.txt")
	require.NoError(t, os.WriteFile(marker, []byte("keep"), 0o600))
	local := filepath.Join(existingPath, "local.json")
	require.NoError(t, os.WriteFile(local, []byte("[]\n"), 0o600))
	require.NoError(t, api.CleanupEmptyCreation(existingPath, EmptyCreation{LocalCreated: true}))
	_, err = os.Stat(local)
	assert.True(t, os.IsNotExist(err))
	_, err = os.Stat(marker)
	assert.NoError(t, err)

	require.NoError(t, api.CleanupEmptyCreation(existingPath, EmptyCreation{}))
}

func TestCleanupEmptyCreationPropagatesRemovalFailures(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "install", "slt")
	directoryFailure := newInstallationsAPI("", failingFilesystem{removeAllErr: errors.New("remove directory failed")})
	require.ErrorContains(t, directoryFailure.CleanupEmptyCreation(path, EmptyCreation{DirectoryCreated: true}), "remove directory failed")

	localFailure := newInstallationsAPI("", failingFilesystem{removeErr: errors.New("remove local failed")})
	require.ErrorContains(t, localFailure.CleanupEmptyCreation(path, EmptyCreation{LocalCreated: true}), "remove local failed")
}

func TestDeleteContentPropagatesFilesystemFailure(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "install", "slt")
	api := newInstallationsAPI("", failingFilesystem{removeAllErr: errors.New("remove failed")})
	require.ErrorContains(t, api.DeleteContent(path, filepath.Join("other", "slt")), "remove failed")
	require.ErrorContains(t, api.DeleteContent(path, path), "remove failed")
}

func TestResolveSetPropagatesParentStatFailure(t *testing.T) {
	api := newInstallationsAPI("", failingFilesystem{statErr: errors.New("stat failed")})
	_, err := api.ResolveSet(Catalog{}, filepath.Join(slttestlib.TempDir(t), "install"))
	require.ErrorContains(t, err, "stat failed")
}

func TestDeleteContentRemovesNonDefaultInstallationTree(t *testing.T) {
	root := slttestlib.TempDir(t)
	path := filepath.Join(root, "other", "slt")
	api := NewInstallationsAPI("")
	require.NoError(t, os.MkdirAll(filepath.Join(path, "engines"), 0o755))
	require.NoError(t, api.DeleteContent(path, filepath.Join(root, "default", "slt")))
	_, err := os.Stat(path)
	assert.True(t, os.IsNotExist(err))
}

func TestDeleteContentPreservesAllDefaultGlobalData(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "default", "slt")
	api := NewInstallationsAPI(path)
	require.NoError(t, os.MkdirAll(filepath.Join(path, "daemon"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(path, "temp"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(path, "assets"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(path, "engines"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(path, "installs", "conan"), 0o755))
	for _, name := range []string{"settings.toml", "auth.json", "auth.lock", "core.lock", "daemon/daemon.lock", "temp/deps.json", "local.json", "local.lock", "local.json.copy", "apack_registry.json", "apack_registry.lock", "apack_registry.json.copy"} {
		file := filepath.Join(path, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	}
	require.NoError(t, api.DeleteContent(path, path))
	for _, name := range []string{"settings.toml", "auth.json", "auth.lock", "core.lock", "daemon/daemon.lock", "temp/deps.json"} {
		_, err := os.Stat(filepath.Join(path, filepath.FromSlash(name)))
		assert.NoError(t, err, name)
	}
	for _, name := range defaultInstallationContentToDelete {
		_, err := os.Stat(filepath.Join(path, name))
		assert.True(t, os.IsNotExist(err), name)
	}
}
