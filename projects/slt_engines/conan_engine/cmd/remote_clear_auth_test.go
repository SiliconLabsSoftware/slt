/*******************************************************************************
 * @file
 * @brief Tests logout and cleanup of SLT-managed Conan remote credentials.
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

package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRemoteClearAuth_NoSidecarIsNoOp(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	// Sanity: sidecar must not exist.
	_, statErr := os.Stat(filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME))
	assert.True(t, os.IsNotExist(statErr))

	// isInitialize=false so we don't depend on conan config resources, and
	// suppressOutput=true so the test doesn't pollute stdout.
	err := ExecuteRemoteClearAuthCmd(false, true)
	assert.NoError(t, err)
}

func TestRemoteClearAuth_EmptyRemotesRemovesSidecarAndReturnsNil(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	// Pre-populate sidecar with no remotes; clear-auth should treat as no-op
	// and remove the file.
	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{}))
	path := filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME)
	_, statErr := os.Stat(path)
	assert.NoError(t, statErr)

	err := ExecuteRemoteClearAuthCmd(false, true)
	assert.NoError(t, err)

	_, statErr = os.Stat(path)
	assert.True(t, os.IsNotExist(statErr), "expected sidecar to be removed when remotes list is empty")
}

func TestRemoteClearAuth_ReadErrorPropagates(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	// Write malformed JSON; readManagedRemotes will return a parse error.
	assert.NoError(t, os.WriteFile(filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME), []byte("not-json"), 0600))

	err := ExecuteRemoteClearAuthCmd(false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read managed remotes sidecar")
}

func TestRemoteClearAuth_MergeManagedAndCurrentRemotes_NameConflict(t *testing.T) {
	managed := &SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{Name: "restricted", URL: "https://a.example.com/conan"}},
	}
	current := &ConanRemoteJson{
		{Name: "restricted", Url: "https://b.example.com/conan"},
	}

	_, err := mergeManagedAndCurrentRemotes(managed, current)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `remote name "restricted" maps to multiple URLs`)
}

func TestRemoteClearAuth_MergeManagedAndCurrentRemotes_DedupByURL(t *testing.T) {
	managed := &SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{Name: "restricted-a", URL: "https://secure.example.com/conan/"}},
	}
	current := &ConanRemoteJson{
		{Name: "restricted-b", Url: "https://secure.example.com/conan"},
		{Name: "restricted-c", Url: "https://other.example.com/conan"},
	}

	merged, err := mergeManagedAndCurrentRemotes(managed, current)
	assert.NoError(t, err)
	assert.Len(t, merged, 2)
	assert.Equal(t, "restricted-a", merged[0].Name)
	assert.Equal(t, "restricted-c", merged[1].Name)
}

func TestRemoteClearAuth_ExecuteRemoteClearAuthCmd_LogsOutAndRemovesSidecar(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()
	defer func() {
		TestConanCmdExecutors = nil
		TestRemoteClearAuth_LoggedOutRemotes = ""
	}()

	// User remotes file required for temporary merge/revert.
	remotesPath := filepath.Join(dir, USER_REMOTES_JSON_FILENAME)
	assert.NoError(t, os.WriteFile(remotesPath, []byte(`{"remotes":[]}`), 0600))

	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{Name: "restricted-a", URL: "https://secure.example.com/a"}},
	}))

	remoteFile := filepath.Join(dir, "conan-remotes.json")
	assert.NoError(t, os.WriteFile(remoteFile, []byte(`{"remotes":[{"name":"restricted-b","url":"https://secure.example.com/b","verify_ssl":true}]}`), 0600))

	TestConanCmdExecutors = append(TestConanCmdExecutors, &TestExecConanCmd{}, &TestExecConanCmd{})
	TestRemoteClearAuth_LoggedOutRemotes = "capture"

	TestRemoteClearAuth_SidecarPath = "capture"
	err := ExecuteRemoteClearAuthCmd(false, false, []string{remoteFile})
	assert.NoError(t, err)
	assert.Equal(t, "restricted-a,restricted-b", TestRemoteClearAuth_LoggedOutRemotes)
	assert.Equal(t, filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME), TestRemoteClearAuth_SidecarPath)

	_, statErr := os.Stat(filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME))
	assert.True(t, os.IsNotExist(statErr))
}

func TestRemoteClearAuth_ExecuteRemoteClearAuthCmd_LogoutFailureStillRemovesSidecar(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()
	defer func() {
		TestConanCmdExecutors = nil
		TestRemoteClearAuth_FirstError = ""
	}()

	assert.NoError(t, os.WriteFile(filepath.Join(dir, USER_REMOTES_JSON_FILENAME), []byte(`{"remotes":[]}`), 0600))
	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{Name: "restricted-a", URL: "https://secure.example.com/a"}},
	}))

	TestConanCmdExecutors = append(TestConanCmdExecutors, &TestExecConanCmd{ErrorMessage: "logout failed"})
	TestRemoteClearAuth_FirstError = "capture"

	err := ExecuteRemoteClearAuthCmd(false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "logout failed")
	assert.Contains(t, TestRemoteClearAuth_FirstError, "logout failed")

	_, statErr := os.Stat(filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME))
	assert.True(t, os.IsNotExist(statErr))
}

func TestRemoteClearAuth_RunConanRemoteLogout_OutputError(t *testing.T) {
	defer func() { TestConanCmdExecutors = nil }()

	TestConanCmdExecutors = append(TestConanCmdExecutors, &TestExecConanCmd{StderrSource: "ERROR: logout denied"})
	err := runConanRemoteLogout("restricted")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "logout denied")
}

func TestRemoteClearAuth_ExecuteRemoteClearAuthCmd_RemoteFileReadError(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{Name: "restricted-a", URL: "https://secure.example.com/a"}},
	}))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, USER_REMOTES_JSON_FILENAME), []byte(`{"remotes":[]}`), 0600))

	badRemoteFile := filepath.Join(dir, "bad-conan-remotes.json")
	assert.NoError(t, os.WriteFile(badRemoteFile, []byte(`{"remotes":[}`), 0600))

	err := ExecuteRemoteClearAuthCmd(false, true, []string{badRemoteFile})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read remote files for clear-auth")
}

func TestRemoteClearAuth_ExecuteRemoteClearAuthCmd_MergeErrorWhenUserRemotesMissing(t *testing.T) {
	_, cleanup := withConanHome(t)
	defer cleanup()

	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{Name: "restricted-a", URL: "https://secure.example.com/a"}},
	}))

	err := ExecuteRemoteClearAuthCmd(false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to merge remotes for clear-auth")
}

func TestRemoteClearAuth_ExecuteRemoteClearAuthCmd_ManagedCurrentConflictError(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{Name: "restricted-a", URL: "https://secure.example.com/a"}},
	}))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, USER_REMOTES_JSON_FILENAME), []byte(`{"remotes":[]}`), 0600))

	remoteFile := filepath.Join(dir, "conan-remotes.json")
	assert.NoError(t, os.WriteFile(remoteFile, []byte(`{"remotes":[{"name":"restricted-a","url":"https://other.example.com/a","verify_ssl":true}]}`), 0600))

	err := ExecuteRemoteClearAuthCmd(false, true, []string{remoteFile})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `maps to multiple URLs during clear-auth`)
}

func TestRemoteClearAuth_ExecuteRemoteClearAuthCmd_EmptySidecarRemoveErrorIsNonFatal(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	// Create an empty sidecar so clear-auth enters the "no managed remotes"
	// branch and attempts to remove the file.
	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{}))
	sidecarPath := filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME)
	_, statErr := os.Stat(sidecarPath)
	assert.NoError(t, statErr)

	originalRemoveManagedRemotesFn := removeManagedRemotesFn
	removeManagedRemotesFn = func() error { return errors.New("remove failed") }
	defer func() { removeManagedRemotesFn = originalRemoveManagedRemotesFn }()

	err := ExecuteRemoteClearAuthCmd(false, true)
	assert.NoError(t, err)

	// File remains because removal failed, but command still succeeds.
	_, statErr = os.Stat(sidecarPath)
	assert.NoError(t, statErr)
}
