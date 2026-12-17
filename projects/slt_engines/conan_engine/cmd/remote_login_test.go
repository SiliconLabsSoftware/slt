/*******************************************************************************
 * @file
 * @brief Tests authentication of Conan remotes described by remote files.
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
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

// withConanHome creates a temp dir, points ENV_VAR_SLT_CONAN_HOME at it for
// the duration of the test, and returns the dir along with a cleanup func.
// Mirrors the pattern used by Setup_Tests but scoped to a single test so we
// don't interfere with the package-wide test suite state.
func withConanHome(t *testing.T) (string, func()) {
	t.Helper()
	dir := slttestlib.TempDir(t)
	prev, hadPrev := os.LookupEnv(ENV_VAR_SLT_CONAN_HOME)
	prevSetDir := TestInitialize_ConanHome_SetDir
	prevDirPath := TestInitialize_ConanHome_DirPath
	prevConanTestsRunning := CONAN_TESTS_RUNNING
	os.Setenv(ENV_VAR_SLT_CONAN_HOME, dir)
	TestInitialize_ConanHome_SetDir = false
	TestInitialize_ConanHome_DirPath = ""
	CONAN_TESTS_RUNNING = true
	return dir, func() {
		if hadPrev {
			os.Setenv(ENV_VAR_SLT_CONAN_HOME, prev)
		} else {
			os.Unsetenv(ENV_VAR_SLT_CONAN_HOME)
		}
		TestInitialize_ConanHome_SetDir = prevSetDir
		TestInitialize_ConanHome_DirPath = prevDirPath
		CONAN_TESTS_RUNNING = prevConanTestsRunning
		os.RemoveAll(dir)
	}
}

func writeConanRemotesFile(t *testing.T, path string, remotes string) {
	t.Helper()
	content := `{"remotes":` + remotes + `}`
	assert.NoError(t, os.WriteFile(path, []byte(content), 0600))
}

func TestRemoteLogin_NormalizeRemoteURL(t *testing.T) {
	cases := map[string]string{
		"":                                "",
		" https://Conan.Example.com/  ":   "https://conan.example.com",
		"https://conan.example.com/":      "https://conan.example.com",
		"https://Conan.Example.com/path/": "https://conan.example.com/path",
		"HTTPS://CONAN.EXAMPLE.COM":       "https://conan.example.com",
	}
	for in, want := range cases {
		assert.Equal(t, want, normalizeRemoteURL(in), "input=%q", in)
	}
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_ValidationErrors(t *testing.T) {
	// Make sure CONAN_HOME never points at a real one for these calls.
	_, cleanup := withConanHome(t)
	defer cleanup()

	// no remote files
	err := ExecuteRemoteLoginCmd(nil, "foo", false, true)
	assert.ErrorContains(t, err, "missing required argument 'remote-files'")

	// no user
	err = ExecuteRemoteLoginCmd([]string{"https://x"}, "", false, true)
	assert.ErrorContains(t, err, "missing required argument 'user'")
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_MissingTokenEnvVar(t *testing.T) {
	_, cleanup := withConanHome(t)
	defer cleanup()
	os.Unsetenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR)

	err := ExecuteRemoteLoginCmd([]string{"https://x"}, "foo", false, true)
	assert.ErrorContains(t, err, SLT_CONAN_AUTH_TOKEN_ENV_VAR)
}

func TestRemoteLogin_ManagedRemotesSidecar_LifecycleAndDedupe(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	// Initial read on a fresh dir should yield an empty struct (file absent).
	got, err := readManagedRemotes()
	assert.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got.Remotes)

	// Merge a first batch: file is created with the supplied remotes.
	path, err := mergeManagedRemotes([]RemoteLoginEntry{
		{Name: "a", URL: "https://example.com/a", TokenFingerprint: fingerprintToken("token-a")},
		{Name: "b", URL: "https://example.com/b", TokenFingerprint: fingerprintToken("token-b")},
	})
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME), path)
	got, err = readManagedRemotes()
	assert.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, remoteNamesFromEntries(got.Remotes))

	// Merging again with overlap must dedupe; new ones append in input order.
	_, err = mergeManagedRemotes([]RemoteLoginEntry{
		{Name: "b", URL: "https://example.com/b", TokenFingerprint: fingerprintToken("token-b2")},
		{Name: "c", URL: "https://example.com/c", TokenFingerprint: fingerprintToken("token-c")},
		{Name: "a", URL: "https://example.com/a", TokenFingerprint: fingerprintToken("token-a2")},
		{Name: "d", URL: "https://example.com/d", TokenFingerprint: fingerprintToken("token-d")},
	})
	assert.NoError(t, err)
	got, err = readManagedRemotes()
	assert.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c", "d"}, remoteNamesFromEntries(got.Remotes))
	assert.Equal(t, fingerprintToken("token-a2"), got.Remotes[0].TokenFingerprint)
	assert.Equal(t, fingerprintToken("token-b2"), got.Remotes[1].TokenFingerprint)

	// Removal cleans up; subsequent read returns an empty struct.
	assert.NoError(t, removeManagedRemotes())
	_, statErr := os.Stat(path)
	assert.True(t, os.IsNotExist(statErr))
	got, err = readManagedRemotes()
	assert.NoError(t, err)
	assert.Empty(t, got.Remotes)

	// Remove again is a no-op (no error when file absent).
	assert.NoError(t, removeManagedRemotes())
}

func TestRemoteLogin_ManagedRemotes_PermissionsAreRestrictive(t *testing.T) {
	if IsWindowsOS() {
		t.Skip("Windows does not expose Unix permission bits reliably via os.FileMode")
	}

	dir, cleanup := withConanHome(t)
	defer cleanup()

	_, err := mergeManagedRemotes([]RemoteLoginEntry{{
		Name:             "r1",
		URL:              "https://example.com/r1",
		TokenFingerprint: fingerprintToken("token"),
	}})
	assert.NoError(t, err)

	info, err := os.Stat(filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME))
	assert.NoError(t, err)
	// 0600 is the security expectation; on Windows the mode bits may not be
	// honored, but where they are we assert no group/world bits leak.
	if info.Mode().Perm()&0077 != 0 {
		t.Errorf("expected sidecar to be 0600 (no group/world bits); got %#o", info.Mode().Perm())
	}
}

func TestRemoteLogin_ReadManagedRemotes_MalformedJSONErrors(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	// Write garbage to the sidecar and confirm we return a typed parse error.
	bad := filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME)
	assert.NoError(t, os.WriteFile(bad, []byte("not-json"), 0600))
	_, err := readManagedRemotes()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse")
}

func TestRemoteLogin_ReadManagedRemotes_EmptyFileIsOK(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	empty := filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME)
	assert.NoError(t, os.WriteFile(empty, []byte{}, 0600))
	got, err := readManagedRemotes()
	assert.NoError(t, err)
	assert.Empty(t, got.Remotes)
}

func TestRemoteLogin_ManagedRemotes_RoundTripJSONShape(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	want := &SltManagedRemotesData{Remotes: []RemoteLoginEntry{{
		Name:             "r1",
		URL:              "https://example.com/r1",
		TokenFingerprint: fingerprintToken("token"),
	}}}
	assert.NoError(t, writeManagedRemotes(want))

	raw, err := os.ReadFile(filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME))
	assert.NoError(t, err)
	var got SltManagedRemotesData
	assert.NoError(t, json.Unmarshal(raw, &got))
	assert.Equal(t, want.Remotes, got.Remotes)
}

func TestRemoteLogin_ManagedRemotes_TokenFingerprintMatchesAndUpdates(t *testing.T) {
	_, cleanup := withConanHome(t)
	defer cleanup()

	oldFingerprint := fingerprintToken("old-token")
	newFingerprint := fingerprintToken("new-token")
	remotes := []RemoteLoginEntry{{
		Name:             "restricted",
		URL:              "https://Conan.Example.com/conan/",
		TokenFingerprint: oldFingerprint,
	}}
	_, err := mergeManagedRemotes(remotes)
	assert.NoError(t, err)

	got, err := readManagedRemotes()
	assert.NoError(t, err)
	assert.True(t, managedRemoteMatches(got, "restricted", "https://conan.example.com/conan", oldFingerprint))
	assert.False(t, managedRemoteMatches(got, "restricted", "https://conan.example.com/conan", newFingerprint))

	_, err = mergeManagedRemotes([]RemoteLoginEntry{{
		Name:             "restricted",
		URL:              "https://conan.example.com/conan",
		TokenFingerprint: newFingerprint,
	}})
	assert.NoError(t, err)

	got, err = readManagedRemotes()
	assert.NoError(t, err)
	assert.Len(t, got.Remotes, 1)
	assert.True(t, managedRemoteMatches(got, "restricted", "https://conan.example.com/conan/", newFingerprint))
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_AllRemotesAlreadyAuthenticatedSkipsConan(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	userRemotesPath := filepath.Join(dir, USER_REMOTES_JSON_FILENAME)
	writeConanRemotesFile(t, userRemotesPath, `[]`)

	remoteFile := filepath.Join(dir, "conan-remotes.json")
	writeConanRemotesFile(t, remoteFile, `[{"name":"restricted","url":"https://secure.example.com/conan","verify_ssl":true}]`)

	token := "token-123"
	t.Setenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR, token)
	assert.NoError(t, writeManagedRemotes(&SltManagedRemotesData{
		Remotes: []RemoteLoginEntry{{
			Name:             "restricted",
			URL:              "https://secure.example.com/conan/",
			TokenFingerprint: fingerprintToken(token),
		}},
	}))

	// If ExecuteRemoteLoginCmd reaches conan invocation here the test would fail
	// in this environment ("conan executable not found"), so nil confirms skip.
	err := ExecuteRemoteLoginCmd([]string{remoteFile}, "foo", false, true)
	assert.NoError(t, err)
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_PartialFailurePersistsSuccess(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()
	defer func() {
		TestConanCmdExecutors = nil
		TestRemoteLogin_LoggedInRemotes = ""
	}()

	userRemotesPath := filepath.Join(dir, USER_REMOTES_JSON_FILENAME)
	originalRemotes := `{"remotes":[{"name":"user","url":"https://user.example.com/conan","verify_ssl":true}]}`
	assert.NoError(t, os.WriteFile(userRemotesPath, []byte(originalRemotes), 0600))

	remoteFile := filepath.Join(dir, "conan-remotes.json")
	writeConanRemotesFile(t, remoteFile, `[
		{"name":"restricted-a","url":"https://secure.example.com/a","verify_ssl":true},
		{"name":"restricted-b","url":"https://secure.example.com/b","verify_ssl":true}
	]`)
	t.Setenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR, "token-abc")

	// First login fails, second succeeds.
	TestConanCmdExecutors = append(TestConanCmdExecutors,
		&TestExecConanCmd{ErrorMessage: "login failed"},
		&TestExecConanCmd{})
	TestRemoteLogin_LoggedInRemotes = "capture"

	err := ExecuteRemoteLoginCmd([]string{remoteFile}, "foo", false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "remote login failed for restricted-a")
	assert.Equal(t, "restricted-b", TestRemoteLogin_LoggedInRemotes)

	managed, readErr := readManagedRemotes()
	assert.NoError(t, readErr)
	assert.Len(t, managed.Remotes, 1)
	if assert.Len(t, managed.Remotes, 1) {
		assert.Equal(t, "restricted-b", managed.Remotes[0].Name)
		assert.True(t, strings.HasPrefix(managed.Remotes[0].TokenFingerprint, "sha256:"))
	}

	restored, fileErr := os.ReadFile(userRemotesPath)
	assert.NoError(t, fileErr)
	assert.JSONEq(t, originalRemotes, string(restored))
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_EmptyMergedRemoteSetIsNoOp(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	userRemotesPath := filepath.Join(dir, USER_REMOTES_JSON_FILENAME)
	writeConanRemotesFile(t, userRemotesPath, `[]`)

	remoteFile := filepath.Join(dir, "conan-remotes.json")
	writeConanRemotesFile(t, remoteFile, `[]`)
	t.Setenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR, "token")

	assert.NoError(t, ExecuteRemoteLoginCmd([]string{remoteFile}, "foo", false, true))
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_ManagedSidecarReadError(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	userRemotesPath := filepath.Join(dir, USER_REMOTES_JSON_FILENAME)
	writeConanRemotesFile(t, userRemotesPath, `[]`)

	remoteFile := filepath.Join(dir, "conan-remotes.json")
	writeConanRemotesFile(t, remoteFile, `[{"name":"restricted","url":"https://secure.example.com/conan","verify_ssl":true}]`)
	t.Setenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR, "token")
	assert.NoError(t, os.WriteFile(filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME), []byte("{bad-json"), 0600))

	err := ExecuteRemoteLoginCmd([]string{remoteFile}, "foo", false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read managed remotes sidecar")
}

func TestRemoteLogin_RunConanRemoteLogin_Errors(t *testing.T) {
	defer func() {
		TestConanCmdExecutors = nil
		TestRemoteLogin_CmdArgs = ""
		TestRemoteLogin_CmdOutputError = ""
	}()

	// command execution error
	TestConanCmdExecutors = append(TestConanCmdExecutors, &TestExecConanCmd{ErrorMessage: "boom"})
	TestRemoteLogin_CmdOutputError = "capture"
	err := runConanRemoteLogin("restricted", "foo", "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "conan remote login failed")
	assert.Equal(t, "boom", TestRemoteLogin_CmdOutputError)

	// command output contains an error marker
	TestConanCmdExecutors = append(TestConanCmdExecutors, &TestExecConanCmd{StderrSource: "ERROR: auth failed"})
	err = runConanRemoteLogin("restricted", "foo", "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "auth failed")
}

func TestRemoteLogin_RunConanRemoteLogin_SuccessMasksPasswordInCapturedArgs(t *testing.T) {
	defer func() {
		TestConanCmdExecutors = nil
		TestRemoteLogin_CmdArgs = ""
	}()

	TestConanCmdExecutors = append(TestConanCmdExecutors, &TestExecConanCmd{})
	TestRemoteLogin_CmdArgs = "capture"
	err := runConanRemoteLogin("restricted", "foo", "secret-token")
	assert.NoError(t, err)
	assert.Contains(t, TestRemoteLogin_CmdArgs, "remote login restricted foo -p ***")
	assert.NotContains(t, TestRemoteLogin_CmdArgs, "secret-token")
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_SuccessCapturesManagedSidecarPath(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()
	defer func() {
		TestConanCmdExecutors = nil
		TestRemoteLogin_ManagedSidecarPath = ""
		TestRemoteLogin_LoggedInRemotes = ""
	}()

	writeConanRemotesFile(t, filepath.Join(dir, USER_REMOTES_JSON_FILENAME), `[]`)
	remoteFile := filepath.Join(dir, "conan-remotes.json")
	writeConanRemotesFile(t, remoteFile, `[{"name":"restricted","url":"https://secure.example.com/conan","verify_ssl":true}]`)
	t.Setenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR, "token")

	TestConanCmdExecutors = append(TestConanCmdExecutors, &TestExecConanCmd{})
	TestRemoteLogin_ManagedSidecarPath = "capture"
	TestRemoteLogin_LoggedInRemotes = "capture"

	assert.NoError(t, ExecuteRemoteLoginCmd([]string{remoteFile}, "foo", false, false))
	assert.Equal(t, filepath.Join(dir, SLT_MANAGED_REMOTES_FILENAME), TestRemoteLogin_ManagedSidecarPath)
	assert.Equal(t, "restricted", TestRemoteLogin_LoggedInRemotes)
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_MalformedRemoteFileReturnsError(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	writeConanRemotesFile(t, filepath.Join(dir, USER_REMOTES_JSON_FILENAME), `[]`)
	remoteFile := filepath.Join(dir, "bad-conan-remotes.json")
	assert.NoError(t, os.WriteFile(remoteFile, []byte(`{"remotes":[}`), 0600))
	t.Setenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR, "token")

	err := ExecuteRemoteLoginCmd([]string{remoteFile}, "foo", false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read remote files for login")
}

func TestRemoteLogin_ExecuteRemoteLoginCmd_MergeErrorWhenUserRemotesMissing(t *testing.T) {
	dir, cleanup := withConanHome(t)
	defer cleanup()

	remoteFile := filepath.Join(dir, "conan-remotes.json")
	writeConanRemotesFile(t, remoteFile, `[{"name":"restricted","url":"https://secure.example.com/conan","verify_ssl":true}]`)
	t.Setenv(SLT_CONAN_AUTH_TOKEN_ENV_VAR, "token")

	err := ExecuteRemoteLoginCmd([]string{remoteFile}, "foo", false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to merge remotes for login")
}
