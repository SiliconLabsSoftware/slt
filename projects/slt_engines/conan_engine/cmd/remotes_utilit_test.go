/*******************************************************************************
 * @file
 * @brief Tests temporary Conan remote names, replacement, and configuration file paths.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
)

// Created by GitHub Copilot
func createTempConanHomeWithRemotes(t *testing.T) string {
	t.Helper()
	dir := slttestlib.TempDir(t)
	remotesJSON := `{"remotes": [{"name": "stable", "url": "https://artifactory-local.silabs.net/artifactory/api/conan/gsdk-conan-production", "verify_ssl": true}]}`
	if err := os.WriteFile(filepath.Join(dir, "remotes.json"), []byte(remotesJSON), 0o644); err != nil {
		t.Fatalf("failed to write initial remotes.json: %v", err)
	}
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, dir)
	originalTestsRunning := CONAN_TESTS_RUNNING
	CONAN_TESTS_RUNNING = true
	t.Cleanup(func() { CONAN_TESTS_RUNNING = originalTestsRunning })
	return dir
}

func TestGetRemotesJsonFilePathUsesActiveConanHome(t *testing.T) {
	conanHome := slttestlib.TempDir(t)
	expectedPath := filepath.Join(conanHome, USER_REMOTES_JSON_FILENAME)
	if err := os.WriteFile(expectedPath, []byte(`{"remotes": []}`), 0o644); err != nil {
		t.Fatalf("failed to create remotes.json: %v", err)
	}
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, conanHome)

	actualPath, err := getRemotesJsonFilePath(USER_REMOTES_JSON_FILENAME)

	assert.NoError(t, err)
	assert.Equal(t, expectedPath, actualPath)
}

/*
*
TestReplaceRemotes_Success verifies replacement remotes receive readable temporary names.
*/
func TestReplaceRemotes_Success(t *testing.T) {
	// Arrange a Conan home and remote URLs with unique path basenames.
	_ = createTempConanHomeWithRemotes(t)
	urls := []string{"https://example.com/conan/alpha", "https://example.com/conan/beta"}

	// Replace remotes.json with temporary remote data.
	remotesFilename, backupFilename, remotesJsonStr, err := replaceRemotes(false, urls)
	if err != nil {
		t.Fatalf("replaceRemotes error: %v", err)
	}
	// Load the replacement remote data for assertions.
	data, err := os.ReadFile(remotesFilename)
	if err != nil {
		t.Fatalf("failed to read remotes.json: %v", err)
	}
	var wrapper RemotesWrapper
	if err := json.Unmarshal(data, &wrapper); err != nil {
		t.Fatalf("failed to unmarshal remotes.json: %v", err)
	}
	if len(wrapper.Remotes) != 2 {
		t.Fatalf("expected 2 remotes, got %d", len(wrapper.Remotes))
	}
	if wrapper.Remotes[0].URL != urls[0] || wrapper.Remotes[1].URL != urls[1] {
		t.Fatalf("unexpected remote URLs: %+v", wrapper.Remotes)
	}
	if wrapper.Remotes[0].Name != "alpha" || wrapper.Remotes[1].Name != "beta" {
		t.Fatalf("unexpected temporary remote names: %+v", wrapper.Remotes)
	}
	// Verify the backup preserved the original configured remote.
	backupData, err := os.ReadFile(backupFilename)
	if err != nil {
		t.Fatalf("failed to read backup: %v", err)
	}
	if !strings.Contains(string(backupData), "stable") {
		t.Fatalf("backup does not contain original remote")
	}

	for _, url := range urls {
		assert.True(t, strings.Contains(remotesJsonStr, url), "remotesJsonStr should contain url: %s", url)
	}
}

/*
*
TestGenerateTemporaryRemoteNames_UsesReadableBasenames verifies URL normalization and basename fallback rules.
*/
func TestGenerateTemporaryRemoteNames_UsesReadableBasenames(t *testing.T) {
	testCases := []struct {
		name     string
		urls     []string
		expected []string
	}{
		{
			name:     "normal path",
			urls:     []string{"https://host/artifactory/api/conan/gsdk-conan-production"},
			expected: []string{"gsdk-conan-production"},
		},
		{
			name:     "trailing slash",
			urls:     []string{"https://repo.example.com/conan/stable/"},
			expected: []string{"stable"},
		},
		{
			name:     "unique hostname fallback",
			urls:     []string{"https://repo.example.com/"},
			expected: []string{"repo-example-com"},
		},
		{
			name:     "unsafe path characters",
			urls:     []string{"https://repo.example.com/conan/release%20candidate"},
			expected: []string{"release-candidate"},
		},
		{
			name:     "case and fragment normalization",
			urls:     []string{"HTTPS://REPO.EXAMPLE.COM/conan/Stable#temporary"},
			expected: []string{"Stable"},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Generate names from the test URL set.
			actual, err := generateTemporaryRemoteNames(testCase.urls)

			// Verify URL-derived names match the expected readable values.
			assert.NoError(t, err)
			assert.Equal(t, testCase.expected, actual)
		})
	}
}

/*
*
TestGenerateTemporaryRemoteNames_UsesMinimalParentPaths verifies same-host collisions use minimal parent suffixes.
*/
func TestGenerateTemporaryRemoteNames_UsesMinimalParentPaths(t *testing.T) {
	// Generate names for same-host URLs with matching basenames.
	actual, err := generateTemporaryRemoteNames([]string{
		"https://repo.example.com/conan/development/sdks",
		"https://repo.example.com/conan/production/sdks",
	})

	// Verify both remotes use their minimal distinguishing parent paths.
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"sdks_repo-example-com_development",
		"sdks_repo-example-com_production",
	}, actual)
}

/*
*
TestGenerateTemporaryRemoteNames_UsesHostnameCandidate verifies a cross-host basename collision adds the hostname.
*/
func TestGenerateTemporaryRemoteNames_UsesHostnameCandidate(t *testing.T) {
	// Generate names for matching basenames hosted by different repositories.
	actual, err := generateTemporaryRemoteNames([]string{
		"https://repo-one.example.com/conan/stable",
		"https://repo-two.example.com/conan/stable",
	})

	// Verify the second remote adds its sanitized hostname.
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"stable",
		"stable_repo-two-example-com",
	}, actual)
}

/*
*
TestGenerateTemporaryRemoteNames_UsesCrossHostCandidates verifies different hosts use basename and hostname stages.
*/
func TestGenerateTemporaryRemoteNames_UsesCrossHostCandidates(t *testing.T) {
	// Generate names for the requested same-basename URLs across two hosts.
	actual, err := generateTemporaryRemoteNames([]string{
		"https://repo-one.example.com/conan/stable",
		"https://repo-two.example.com/conan/stable",
		"https://repo-two.example.com/conan/other/stable",
	})

	// Verify the first host uses the basename and the same-host group uses parent suffixes.
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"stable",
		"stable_repo-two-example-com_conan",
		"stable_repo-two-example-com_other",
	}, actual)
}

/*
*
TestGenerateTemporaryRemoteNames_ExpandsParentPaths verifies matching immediate parents expand only as needed.
*/
func TestGenerateTemporaryRemoteNames_ExpandsParentPaths(t *testing.T) {
	// Generate names for URLs whose immediate parent path segments also collide.
	actual, err := generateTemporaryRemoteNames([]string{
		"https://repo.example.com/team-a/environment/sdks",
		"https://repo.example.com/team-b/environment/sdks",
	})

	// Verify names expand with the next parent segment to become unique.
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"sdks_repo-example-com_team-a_environment",
		"sdks_repo-example-com_team-b_environment",
	}, actual)
}

/*
*
TestGenerateTemporaryRemoteNames_UsesRemoteFallback verifies repeated hosts without usable paths fall back to remote.
*/
func TestGenerateTemporaryRemoteNames_UsesRemoteFallback(t *testing.T) {
	// Generate names for an unusable path segment and a missing path on the same host.
	actual, err := generateTemporaryRemoteNames([]string{
		"https://repo.example.com/!!!?channel=one",
		"https://repo.example.com/?channel=two",
	})

	// Verify repeated hostnames use remote before deterministic collision handling.
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"remote_repo-example-com",
		"remote_repo-example-com_9d6b05a1",
	}, actual)
}

/*
*
TestGenerateTemporaryRemoteNames_UsesStableHash verifies unreadable candidate collisions receive stable hash suffixes.
*/
func TestGenerateTemporaryRemoteNames_UsesStableHash(t *testing.T) {
	// Generate names for same-path URLs distinguished only by query parameters.
	actual, err := generateTemporaryRemoteNames([]string{
		"https://repo.example.com/conan/stable?channel=one",
		"https://repo.example.com/conan/stable?channel=two",
	})

	// Verify the first readable candidate and the second stable-hash fallback.
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"stable_repo-example-com",
		"stable_repo-example-com_11b194b7",
	}, actual)
}

/*
*
TestRemoveDuplicateRemoteURLs verifies normalized duplicate filtering retains the first original URL in order.
*/
func TestRemoveDuplicateRemoteURLs(t *testing.T) {
	testCases := []struct {
		name     string
		remotes  []string
		expected []string
	}{
		{
			name:     "no duplicates",
			remotes:  []string{"https://example.com/conan/alpha", "https://example.com/conan/beta"},
			expected: []string{"https://example.com/conan/alpha", "https://example.com/conan/beta"},
		},
		{
			name:     "exact duplicates",
			remotes:  []string{"https://example.com/conan/alpha", "https://example.com/conan/alpha"},
			expected: []string{"https://example.com/conan/alpha"},
		},
		{
			name: "case trailing slash and whitespace duplicates",
			remotes: []string{
				"  HTTPS://EXAMPLE.COM/Conan/alpha/  ",
				"https://example.com/Conan/alpha",
			},
			expected: []string{"https://example.com/Conan/alpha"},
		},
		/*{
			name: "fragment variants remain distinct",
			remotes: []string{
				"https://example.com/conan/alpha#one",
				"https://example.com/conan/alpha#two",
			},
			expected: []string{
				"https://example.com/conan/alpha#one",
				"https://example.com/conan/alpha#two",
			},
		},*/
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Filter duplicate URLs from the input remote list.
			actual := removeDuplicateAndNormalizeRemoteURLs(testCase.remotes)

			// Verify retained URLs preserve first-occurrence order and original text.
			assert.Equal(t, testCase.expected, actual)
		})
	}
}

/*
*
TestReplaceRemotes_RemovesDuplicateURLs verifies replacement uses only filtered remote URLs throughout.
*/
func TestReplaceRemotes_RemovesDuplicateURLs(t *testing.T) {
	// Arrange duplicate and unique remotes in their requested precedence order.
	_ = createTempConanHomeWithRemotes(t)
	remotes := []string{
		"https://example.com/conan/alpha  ",
		"  https://example.com/conan/alpha/",
		"https://example.com/conan/beta/  ",
		"  https://example.com/conan/beta",
	}

	// Replace remotes with the deduplicated URL set.
	remotesFilename, _, remotesJSON, err := replaceRemotes(true, remotes)

	// Verify replacement returns and writes only the first occurrence of each URL.
	assert.NoError(t, err)
	var returnedWrapper RemotesWrapper
	assert.NoError(t, json.Unmarshal([]byte(remotesJSON), &returnedWrapper))
	data, readErr := os.ReadFile(remotesFilename)
	assert.NoError(t, readErr)
	var wrapper RemotesWrapper
	assert.NoError(t, json.Unmarshal(data, &wrapper))
	expectedRemotes := []TempRemoteData{
		{Name: "alpha", URL: "https://example.com/conan/alpha", VerifySsl: true},
		{Name: "beta", URL: "https://example.com/conan/beta", VerifySsl: true},
	}
	assert.Equal(t, expectedRemotes, returnedWrapper.Remotes)
	assert.Equal(t, expectedRemotes, wrapper.Remotes)
}

/*
*
TestGenerateTemporaryRemoteNames_RejectsDuplicateNormalizedURLs verifies direct callers still reject normalized duplicates.
*/
func TestGenerateTemporaryRemoteNames_RejectsDuplicateNormalizedURLs(t *testing.T) {
	// Generate names from URLs that differ only by a fragment ignored during normalization.
	_, err := generateTemporaryRemoteNames([]string{
		"https://example.com/conan/alpha",
		"https://example.com/conan/alpha#temporary",
	})

	// Verify name generation rejects duplicate normalized URL identities.
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate normalized remote URL")
}

/*
*
TestReplaceRemotes_RejectsInvalidTemporaryRemoteURLs verifies validation failures leave remotes.json unchanged.
*/
func TestReplaceRemotes_RejectsInvalidTemporaryRemoteURLs(t *testing.T) {
	testCases := []struct {
		name string
		urls []string
	}{
		{name: "non-absolute URL", urls: []string{"not-a-url"}},
		{name: "duplicate normalized URL", urls: []string{
			"https://EXAMPLE.com/conan/stable/",
			"https://example.com/conan/stable#ignored",
		}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Arrange a Conan home and capture the original remotes content.
			conanHome := createTempConanHomeWithRemotes(t)
			remotesPath := filepath.Join(conanHome, "remotes.json")
			original, err := os.ReadFile(remotesPath)
			assert.NoError(t, err)

			// Attempt replacement with invalid temporary remote URLs.
			_, _, _, err = replaceRemotes(true, testCase.urls)

			// Verify the error leaves the configured remotes and backup untouched.
			assert.Error(t, err)
			actual, readErr := os.ReadFile(remotesPath)
			assert.NoError(t, readErr)
			assert.Equal(t, original, actual)
			_, backupErr := os.Stat(filepath.Join(conanHome, "remotes_backup.json"))
			assert.True(t, os.IsNotExist(backupErr))
		})
	}
}

// Created by GitHub Copilot
func TestReplaceRemotes_BackupExistsWithoutForce(t *testing.T) {
	conanHome := createTempConanHomeWithRemotes(t)
	backupPath := filepath.Join(conanHome, "remotes_backup.json")
	if err := os.WriteFile(backupPath, []byte("dummy"), 0o644); err != nil {
		t.Fatalf("failed to precreate backup: %v", err)
	}
	_, _, _, err := replaceRemotes(false, []string{"https://example.com/conan/only"})
	if err == nil || !strings.HasPrefix(err.Error(), "Backup file already exists:") {
		t.Fatalf("expected backup exists error, got: %v", err)
	}
}

// Created by GitHub Copilot
func TestReplaceRemotes_ForceOverwritesBackup(t *testing.T) {
	conanHome := createTempConanHomeWithRemotes(t)
	backupPath := filepath.Join(conanHome, "remotes_backup.json")
	if err := os.WriteFile(backupPath, []byte("old-backup"), 0o644); err != nil {
		t.Fatalf("failed to create backup: %v", err)
	}
	remotesFilename, _, _, err := replaceRemotes(true, []string{"https://example.com/conan/only"})
	if err != nil {
		t.Fatalf("replaceRemotes(force) error: %v", err)
	}
	backupData, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("failed to read backup: %v", err)
	}
	if !strings.Contains(string(backupData), "stable") {
		t.Fatalf("backup not overwritten with original remotes.json")
	}
	data, err := os.ReadFile(remotesFilename)
	if err != nil {
		t.Fatalf("failed to read remotes.json: %v", err)
	}
	var wrapper RemotesWrapper
	if err := json.Unmarshal(data, &wrapper); err != nil {
		t.Fatalf("failed to unmarshal remotes.json: %v", err)
	}
	if len(wrapper.Remotes) != 1 || wrapper.Remotes[0].URL != "https://example.com/conan/only" {
		t.Fatalf("unexpected remotes after force: %+v", wrapper.Remotes)
	}
}

// Created by GitHub Copilot
func TestRestoreRemotes_Success(t *testing.T) {
	_ = createTempConanHomeWithRemotes(t)
	remotesFilename, backupFilename, _, err := replaceRemotes(false, []string{"https://example.com/conan/alpha"})
	if err != nil {
		t.Fatalf("replaceRemotes error: %v", err)
	}
	if err := restoreRemotes(remotesFilename, backupFilename); err != nil {
		t.Fatalf("restoreRemotes error: %v", err)
	}
	data, err := os.ReadFile(remotesFilename)
	if err != nil {
		t.Fatalf("failed to read remotes.json after restore: %v", err)
	}
	if !strings.Contains(string(data), "stable") {
		t.Fatalf("remotes.json not restored to original")
	}
	if _, err := os.Stat(backupFilename); err == nil || !os.IsNotExist(err) {
		t.Fatalf("expected backup file to be gone after restore")
	}
}

// Created by GitHub Copilot
func TestRestoreRemotes_NoRemotesFile(t *testing.T) {
	dir := slttestlib.TempDir(t)
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, dir)
	err := restoreRemotes("", filepath.Join(dir, "remotes_backup.json"))
	if err == nil || !strings.HasPrefix(err.Error(), "Can not find remotes file:") {
		t.Fatalf("expected error for missing remotes.json, got: %v", err)
	}
}

// Created by GitHub Copilot
func TestCopyFile_Success(t *testing.T) {
	dir := slttestlib.TempDir(t)
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	content := []byte("hello world")
	if err := os.WriteFile(src, content, 0o644); err != nil {
		t.Fatalf("failed to write src: %v", err)
	}
	if err := copyFile(src, dst); err != nil {
		t.Fatalf("copyFile error: %v", err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("failed to read dst: %v", err)
	}
	if string(data) != string(content) {
		t.Fatalf("copied content mismatch: expected %q, got %q", string(content), string(data))
	}
}

// Created by GitHub Copilot
func TestCopyFile_SourceMissing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	src := filepath.Join(dir, "missing.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := copyFile(src, dst); err == nil {
		t.Fatalf("expected error copying missing source file")
	}
}

func TestReplaceRemotesRemotesMissed(t *testing.T) {
	conanHomeDirTest := createTempConanHomeWithRemotes(t)
	os.Remove(filepath.Join(conanHomeDirTest, "remotes.json"))

	var1, var2, _, err := replaceRemotes(false, []string{})

	assert.Empty(t, var1, "var1 shall be empty")
	assert.Empty(t, var2, "var2 shall be empty")
	assert.True(t, strings.Contains(err.Error(), "Can not find remotes file"), err.Error())
}

func copyFileTest(_, _ string) error {
	return fmt.Errorf("copy file error")
}

func TestReplaceErrorCopyFile(t *testing.T) {
	createTempConanHomeWithRemotes(t)
	copyFileOri := remotesUtilityCopyFileFunc
	defer func() { remotesUtilityCopyFileFunc = copyFileOri }()
	remotesUtilityCopyFileFunc = copyFileTest

	_, _, _, err := replaceRemotes(true, []string{"https://example.com/conan/alpha"})

	assert.True(t, strings.Contains(err.Error(), "copy file error"), err.Error())
}

func marshalIndentTest(_ any, _, _ string) ([]byte, error) {
	return nil, fmt.Errorf("json.MarshalIndent error")
}

func TestReplaceErrorJsonMarshal(t *testing.T) {
	createTempConanHomeWithRemotes(t)
	jsonMarshalOri := remotesUtilityJsonMarshalFunc
	defer func() { remotesUtilityJsonMarshalFunc = jsonMarshalOri }()
	remotesUtilityJsonMarshalFunc = marshalIndentTest

	_, _, _, err := replaceRemotes(true, []string{"https://example.com/conan/alpha"})

	assert.True(t, strings.Contains(err.Error(), "json.MarshalIndent error"), err.Error())
}

func writeFileTest(name string, data []byte, perm os.FileMode) error {
	return fmt.Errorf("writeFileTest error")
}

func TestReplaceErrorWriteFile(t *testing.T) {
	createTempConanHomeWithRemotes(t)
	writeFileFuncOri := remotesUtilityWriteFileFunc
	defer func() { remotesUtilityWriteFileFunc = writeFileFuncOri }()
	remotesUtilityWriteFileFunc = writeFileTest

	_, _, _, err := replaceRemotes(true, []string{"https://example.com/conan/alpha"})

	assert.True(t, strings.Contains(err.Error(), "writeFileTest error"), err.Error())
}

func renameTest(_, _ string) error {
	return fmt.Errorf("renameTest error")
}

func TestReplaceErrorRenameFile(t *testing.T) {
	createTempConanHomeWithRemotes(t)
	renameFuncOri := remotesUtilityRenameFunc
	defer func() { remotesUtilityRenameFunc = renameFuncOri }()
	remotesUtilityRenameFunc = renameTest

	_, _, _, err := replaceRemotes(true, []string{"https://example.com/conan/alpha"})

	assert.True(t, strings.Contains(err.Error(), "renameTest error"), err.Error())
}

func TestRestoreRemotesErrorFileNotExist(t *testing.T) {
	err := restoreRemotes("blah-1", "blah-2")

	assert.EqualError(t, err, "Remotes file does not exist: blah-1")

	conanHomeDirTest := createTempConanHomeWithRemotes(t)
	remotesFileName := filepath.Join(conanHomeDirTest, "remotes.json")

	err = restoreRemotes(remotesFileName, "blah-2")

	assert.EqualError(t, err, "Backup file does not exist: blah-2")
}

// TestSetRemotes_TemporaryURLs verifies that temporary URLs replace remotes and populate restore metadata.
func TestRemotesUtility_SetRemotes_TemporaryURLs(t *testing.T) {
	// Arrange a Conan home with an existing remotes file.
	createTempConanHomeWithRemotes(t)
	tempRemoteURLs := []string{"https://silabs.com/conan/stable", "https://silabs.com/conan/testing"}
	remotesFileName := ""
	remotesBackupFilename := ""
	modifiedRemotesJSON := ""
	userRemotesMerged := false

	// Replace the remotes with the temporary URL set.
	err := SetRemotes(tempRemoteURLs, nil, &remotesFileName, &remotesBackupFilename,
		&modifiedRemotesJSON, &userRemotesMerged)
	if err != nil {
		t.Fatalf("SetRemotes returned an unexpected error: %v", err)
	}

	// Verify replacement output and restore metadata.
	assert.NotEmpty(t, remotesFileName)
	assert.NotEmpty(t, remotesBackupFilename)
	assert.Contains(t, modifiedRemotesJSON, tempRemoteURLs[0])
	assert.Contains(t, modifiedRemotesJSON, tempRemoteURLs[1])
	assert.False(t, userRemotesMerged)

	// Restore the original file so the test leaves no backup behind.
	if err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged); err != nil {
		t.Fatalf("UnsetRemotes returned an unexpected cleanup error: %v", err)
	}
}

// TestSetRemotes_TemporaryURLsError verifies that replacement failures are returned to the caller.
func TestRemotesUtility_SetRemotes_TemporaryURLsError(t *testing.T) {
	// Arrange a Conan home without the required remotes.json file.
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, slttestlib.TempDir(t))
	remotesFileName := ""
	remotesBackupFilename := ""
	modifiedRemotesJSON := ""
	userRemotesMerged := false

	// Attempt to replace remotes and capture the expected error.
	err := SetRemotes([]string{"https://silabs.com/conan/stable"}, nil, &remotesFileName,
		&remotesBackupFilename, &modifiedRemotesJSON, &userRemotesMerged)

	// Verify the replacement error is wrapped by SetRemotes.
	if err == nil {
		t.Fatal("expected SetRemotes to fail when remotes.json is missing")
	}
	assert.Contains(t, err.Error(), "error remotes update")
}

// TestSetRemotes_MergedFiles verifies that default remote files are merged for command execution.
func TestRemotesUtility_SetRemotes_MergedFiles(t *testing.T) {
	// Arrange user and SLT remotes files under a temporary home directory.
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)
	originalGetUserHomeDir := remotesUtilGetConanHomeDirFunc
	defer func() {
		remotesUtilGetConanHomeDirFunc = originalGetUserHomeDir
		setRemotesJsonContent("")
	}()
	remotesUtilGetConanHomeDirFunc = func() (string, error) {
		return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil
	}
	remotesFileName := ""
	remotesBackupFilename := ""
	modifiedRemotesJSON := ""
	userRemotesMerged := false

	// Merge the configured user and SLT remotes.
	err := SetRemotes(nil, nil, &remotesFileName, &remotesBackupFilename,
		&modifiedRemotesJSON, &userRemotesMerged)
	if err != nil {
		t.Fatalf("SetRemotes returned an unexpected error: %v", err)
	}

	// Verify the merge path does not create replacement metadata.
	assert.Empty(t, remotesFileName)
	assert.Empty(t, remotesBackupFilename)
	assert.True(t, userRemotesMerged)
	assert.JSONEq(t, expectedMergedJsonString(), modifiedRemotesJSON)
}

// TestSetRemotes_MergedFilesError verifies that merge failures are returned to the caller.
func TestRemotesUtility_SetRemotes_MergedFilesError(t *testing.T) {
	// Replace home-directory discovery with a deterministic failure.
	originalGetUserHomeDir := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalGetUserHomeDir }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) {
		return "", errors.New("failed to locate remotes")
	}
	remotesFileName := ""
	remotesBackupFilename := ""
	modifiedRemotesJSON := ""
	userRemotesMerged := false

	// Attempt to merge remotes and capture the expected error.
	err := SetRemotes(nil, nil, &remotesFileName, &remotesBackupFilename,
		&modifiedRemotesJSON, &userRemotesMerged)

	// Verify the merge error is wrapped by SetRemotes.
	if err == nil {
		t.Fatal("expected SetRemotes to fail when remotes files cannot be located")
	}
	assert.Contains(t, err.Error(), "failed to merge files")
	assert.False(t, userRemotesMerged)
}

// TestRemotesUtility_UnsetRemotes_ReplacedRemotes verifies that a replacement backup restores the original remotes.
func TestRemotesUtility_UnsetRemotes_ReplacedRemotes(t *testing.T) {
	// Arrange a temporary replacement and retain its restore metadata.
	conanHome := createTempConanHomeWithRemotes(t)
	originalRemotes, err := os.ReadFile(filepath.Join(conanHome, USER_REMOTES_JSON_FILENAME))
	if err != nil {
		t.Fatalf("failed to read original remotes: %v", err)
	}
	remotesFileName := ""
	remotesBackupFilename := ""
	modifiedRemotesJSON := ""
	userRemotesMerged := false
	if err := SetRemotes([]string{"https://silabs.com/conan/testing"}, nil, &remotesFileName,
		&remotesBackupFilename, &modifiedRemotesJSON, &userRemotesMerged); err != nil {
		t.Fatalf("SetRemotes returned an unexpected error: %v", err)
	}

	// Restore the replacement backup.
	if err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged); err != nil {
		t.Fatalf("UnsetRemotes returned an unexpected error: %v", err)
	}

	// Verify remotes.json contains its original content.
	restoredRemotes, err := os.ReadFile(filepath.Join(conanHome, USER_REMOTES_JSON_FILENAME))
	if err != nil {
		t.Fatalf("failed to read restored remotes: %v", err)
	}
	assert.Equal(t, string(originalRemotes), string(restoredRemotes))
}

// TestUnsetRemotes_ReplacedRemotesError verifies that replacement restore failures are returned.
func TestRemotesUtility_UnsetRemotes_ReplacedRemotesError(t *testing.T) {
	// Arrange invalid replacement and backup paths.
	remotesFileName := filepath.Join(slttestlib.TempDir(t), "missing-remotes.json")
	remotesBackupFilename := filepath.Join(slttestlib.TempDir(t), "missing-backup.json")
	userRemotesMerged := false

	// Attempt to restore the missing files.
	err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged)

	// Verify UnsetRemotes wraps the restore failure.
	if err == nil {
		t.Fatal("expected UnsetRemotes to fail for missing replacement files")
	}
	assert.Contains(t, err.Error(), "error restoring remotes")
}

// TestUnsetRemotes_MergedRemotes verifies that merged content is replaced with the saved original content.
func TestRemotesUtilityUnsetRemotes_MergedRemotes(t *testing.T) {
	// Arrange a user remotes file and save its original content for restoration.
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)
	originalGetUserHomeDir := remotesUtilGetConanHomeDirFunc
	defer func() {
		remotesUtilGetConanHomeDirFunc = originalGetUserHomeDir
		setRemotesJsonContent("")
	}()
	remotesUtilGetConanHomeDirFunc = func() (string, error) {
		return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil
	}
	remotesPath := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, USER_REMOTES_JSON_FILENAME)
	originalRemotes, err := os.ReadFile(remotesPath)
	if err != nil {
		t.Fatalf("failed to read original remotes: %v", err)
	}
	setRemotesJsonContent(string(originalRemotes))
	if err := os.WriteFile(remotesPath, []byte(`{"remotes":[]}`), 0o644); err != nil {
		t.Fatalf("failed to write merged remotes fixture: %v", err)
	}
	remotesFileName := ""
	remotesBackupFilename := ""
	userRemotesMerged := true

	// Restore the content captured before the merge.
	if err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged); err != nil {
		t.Fatalf("UnsetRemotes returned an unexpected error: %v", err)
	}

	// Verify the original user remotes content was restored.
	restoredRemotes, err := os.ReadFile(remotesPath)
	if err != nil {
		t.Fatalf("failed to read restored remotes: %v", err)
	}
	assert.Equal(t, string(originalRemotes), string(restoredRemotes))
}

// TestUnsetRemotes_MergedRemotesError verifies that merged-content restore failures are returned.
func TestRemotesUtility_UnsetRemotes_MergedRemotesError(t *testing.T) {
	// Replace home-directory discovery with a deterministic failure.
	originalGetUserHomeDir := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalGetUserHomeDir }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) {
		return "", errors.New("failed to locate remotes")
	}
	remotesFileName := ""
	remotesBackupFilename := ""
	userRemotesMerged := true

	// Attempt to restore merged content.
	err := UnsetRemotes(&remotesFileName, &remotesBackupFilename, &userRemotesMerged)

	// Verify UnsetRemotes wraps the merged-content restore failure.
	if err == nil {
		t.Fatal("expected UnsetRemotes to fail when remotes.json cannot be located")
	}
	assert.Contains(t, err.Error(), "failed to restore remotes.json")
}

// TestUnsetRemotes_NoOp verifies that incomplete restore metadata leaves remotes unchanged.
func TestRemotesUtility_UnsetRemotes_NoOp(t *testing.T) {
	// Exercise each no-op combination of replacement metadata.
	testCases := []struct {
		name                  string
		remotesFileName       string
		remotesBackupFilename string
	}{
		{name: "both paths empty"},
		{name: "backup path empty", remotesFileName: "remotes.json"},
		{name: "remotes path empty", remotesBackupFilename: "remotes_backup.json"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Invoke UnsetRemotes without a complete replacement or merge state.
			userRemotesMerged := false
			err := UnsetRemotes(&testCase.remotesFileName, &testCase.remotesBackupFilename, &userRemotesMerged)

			// Verify incomplete metadata is treated as a successful no-op.
			if err != nil {
				t.Errorf("UnsetRemotes returned an unexpected error: %v", err)
			}
		})
	}
}

//======== TEST MERGE =============

func TestRemotesUtility_Merge_MergeRemotesJson_Success(t *testing.T) {
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	_, mergeErr := mergeRemotesJson()

	if mergeErr != nil {
		t.Errorf("Unexpected error merging remotes. Error: %v\n", mergeErr)
	}

	/*remote1 := `{"name":"studio-conan-development","url":"https://silabs.net/studio-conan-development","verify_ssl":true}`
	remote2 := `{"name":"silabs-internal-prod","url":"https://artifactory.silabs.net/silabs-conan-production","verify_ssl":true}`
	remote3 := `{"name":"conan-silabs-net","url":"https://conan.silabs.net","verify_ssl":true}`
	remote6 := `{"name":"conan-silabs-prerelease","url":"https://conan-prerelease-aus.silabs.net","verify_ssl":true,"disabled":true}`
	remote4 := `{"name":"conan-silabs-net","url":"https://conan-aus.silabs.net","verify_ssl":true}`
	expectedMergedJson := fmt.Sprintf(`{"remotes":[%s,%s,%s,%s,%s]}`, remote1, remote2, remote3, remote6, remote4)*/
	expectedMergedJson := expectedMergedJsonString()

	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, USER_REMOTES_JSON_FILENAME)
	actualMergedJsonBytes, actuaMergedJsonErr := os.ReadFile(remotesFile)
	if actuaMergedJsonErr != nil {
		t.Errorf("Unexpected reading merged content from file. Error: %v\n", actuaMergedJsonErr)
	}

	var actualMergedJson bytes.Buffer
	json.Compact(&actualMergedJson, actualMergedJsonBytes)
	if actualMergedJson.String() != expectedMergedJson {
		t.Errorf("Expected merged JSON to match.\nExpected:'%s'\nActual:'%s'\n", expectedMergedJson, actualMergedJson.String())
	}

	setRemotesJsonContent("")
}

func TestRemotesUtility_Merge_MergeRemotesJson_Success_MissingSltRemotesJson(t *testing.T) {
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)
	// delete slt-remotes.json to simulate missing file
	sltRemotesJsonFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, SLT_REMOTES_JSON_FILENAME)
	rmFileErr := os.Remove(sltRemotesJsonFile)
	if rmFileErr != nil {
		t.Errorf("Failed to delete %s. Error: %v", sltRemotesJsonFile, rmFileErr)
	}

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	_, mergeErr := mergeRemotesJson()

	if mergeErr != nil {
		t.Errorf("Unexpected error merging remotes. Error: %v\n", mergeErr)
	}

	remote1 := `{"name":"studio-conan-development","url":"https://silabs.net/studio-conan-development","verify_ssl":true}`
	remote2 := `{"name":"silabs-internal-prod","url":"https://artifactory.silabs.net/silabs-conan-production","verify_ssl":true,"enabled":true}`
	remote3 := `{"name":"conan-silabs-net","url":"https://conan.silabs.net","verify_ssl":true}`
	remote6 := `{"name":"conan-silabs-prerelease","url":"https://conan-prerelease-aus.silabs.net","verify_ssl":true,"disabled":true}`
	expectedMergedJson := fmt.Sprintf(`{"remotes":[%s,%s,%s,%s]}`, remote1, remote2, remote3, remote6)

	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, USER_REMOTES_JSON_FILENAME)
	actualMergedJsonBytes, actuaMergedJsonErr := os.ReadFile(remotesFile)
	if actuaMergedJsonErr != nil {
		t.Errorf("Unexpected reading merged content from file. Error: %v\n", actuaMergedJsonErr)
	}

	var actualMergedJson bytes.Buffer
	json.Compact(&actualMergedJson, actualMergedJsonBytes)
	if actualMergedJson.String() != expectedMergedJson {
		t.Errorf("Expected merged JSON to match.\nExpected:'%s'\nActual:'%s'\n", expectedMergedJson, actualMergedJson.String())
	}

	setRemotesJsonContent("")
}

func TestRemotesUtility_Merge_MergeRemotesJson_Error_RemotesFileNotFound(t *testing.T) {
	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	errMsg := "fail to find remotes.json file"
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return "", errors.New(errMsg) }

	_, mergeErr := mergeRemotesJson()

	if mergeErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(mergeErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match. Suffix: %s\nError: %s\n", errMsg, mergeErr)
	}

}

func TestRemotesUtility_Merge_MergeRemotesJson_Error_CombineRemotesJsonError(t *testing.T) {
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	// temporarily replace json.MarshallIndent() function pointer with func that returns temp path
	originalFunc2 := remotesUtilJsonMarshallIndentFunc
	defer func() { remotesUtilJsonMarshallIndentFunc = originalFunc2 }()
	errMsg := "fail to convert remotes objects to JSON string"
	remotesUtilJsonMarshallIndentFunc = func(_ any, _ string, _ string) ([]byte, error) { return nil, errors.New(errMsg) }

	_, mergeErr := mergeRemotesJson()

	if mergeErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(mergeErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match. Suffix: %s\nError: %s\n", errMsg, mergeErr)
	}

}

func TestRemotesUtility_Merge_MergeRemotesJson_Error_WriteMergedRemotesJsonError(t *testing.T) {
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	// temporarily replace writeRemotesFile() function pointer with func that returns temp path
	originalFunc2 := remotesUtilWriteRemotesFileFunc
	defer func() { remotesUtilWriteRemotesFileFunc = originalFunc2 }()
	errMsg := "fail to write merged remotes JSON to file remotes.json"
	remotesUtilWriteRemotesFileFunc = func(_ string, _ string) error { return errors.New(errMsg) }

	_, mergeErr := mergeRemotesJson()

	if mergeErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(mergeErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match. Suffix: %s\nError: %s\n", errMsg, mergeErr)
	}
}

func TestRemotesUtility_Merge_LoadRemotes_Success(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	remotesFileContent := `{"remotes":[{"name":"studio-conan","url":"https://studio.silabs.net/conan","verify_ssl":true}]}`
	createTestRemotesJsonFile(remotesFile, remotesFileContent, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	isStoreContent := true
	remotesArr, actualPath, pathErr := loadRemotes(filename, isStoreContent)

	if pathErr != nil {
		t.Errorf("Unexpected error getting path to remote file. Error: %v\n", pathErr)
	}

	if actualPath != remotesFile {
		t.Errorf("Expected remotes file path to match. Expected: '%s'\nActual: '%s'\n", remotesFile, actualPath)
	}

	// confirm remotes are in correct order
	expectedNames := []string{"studio-conan", "conan-silabs-net"}
	expectedUrls := []string{"https://studio.silabs.net/conan"}
	for index, remote := range *remotesArr {
		if remote.Name != expectedNames[index] && remote.Url != expectedUrls[index] {
			t.Errorf("Unexpected values for remote. Expected Name: %s / Expected URL: %s\nActual Remote: %v\n", expectedNames[index], expectedUrls[index], (*remotesArr)[index])
		}
	}

	if getRemotesJsonContent() != remotesFileContent {
		t.Errorf("Expected stored remotes content to match.\nExpected: '%s'\nActual: '%s'\n", remotesFileContent, getRemotesJsonContent())
	}

	setRemotesJsonContent("")
}

func TestRemotesUtility_Merge_LoadRemotes_Error_LoadRemotesFileError(t *testing.T) {
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	// temporarily replace loadRemotes() function pointer with func that returns temp path
	originalFunc2 := remotesUtilLoadRemotesFunc
	defer func() { remotesUtilLoadRemotesFunc = originalFunc2 }()
	errMsg := "fail to load remotes from file"
	remotesUtilLoadRemotesFunc = func(_ string) (*ConanRemoteJson, error) { return nil, errors.New(errMsg) }

	_, _, mergeErr := loadRemotes(USER_REMOTES_JSON_FILENAME, false)

	if mergeErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(mergeErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match.\nSuffix: '%s'\nError:'%s'\n", errMsg, mergeErr)
	}

	setRemotesJsonContent("")
}

func TestRemotesUtility_Merge_LoadRemotes_Error_StoreRemotesContentError(t *testing.T) {
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	// temporarily replace os.ReadFile() function pointer with func that returns temp path
	originalFunc2 := remotesUtilOsReadFileFunc
	defer func() { remotesUtilOsReadFileFunc = originalFunc2 }()
	errMsg := "fail to read remotes content"
	remotesUtilOsReadFileFunc = func(_ string) ([]byte, error) { return nil, errors.New(errMsg) }

	isStoreContent := true
	_, _, mergeErr := loadRemotes(USER_REMOTES_JSON_FILENAME, isStoreContent)

	if mergeErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(mergeErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match.\nSuffix: '%s'\nError: '%s'\n", errMsg, mergeErr)
	}
	setRemotesJsonContent("")
}

func TestRemotesUtility_Merge_GetRemotesJsonFilePath_Success(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	remotesFileContent := `{"remotes":[{"name":"studio-conan","url":"https://studio.silabs.net/conan","verify_ssl":true}]}`
	createTestRemotesJsonFile(remotesFile, remotesFileContent, t)

	// set original remotes json
	originalRemotesFileContent := `{"remotes":[{"name":"conan-silabs-net","url":"https://conan-aus.silabs.net","verify_ssl":true}]}`
	setRemotesJsonContent(originalRemotesFileContent)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	actualPath, pathErr := getRemotesJsonFilePath(filename)

	if pathErr != nil {
		t.Errorf("Unexpected error getting path to remote file. Error: %v\n", pathErr)
	}

	if actualPath != remotesFile {
		t.Errorf("Expected remotes file path to match. Expected: '%s'\nActual: '%s'\n", remotesFile, actualPath)
	}
}

func TestRemotesUtility_Merge_GetRemotesJsonFilePath_Error_UserHomeDirError(t *testing.T) {
	userHomeDir := slttestlib.TempDir(t)
	setupTestRemotesJsonFiles(userHomeDir, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	errMsg := "fail to get home dir"
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return "", errors.New(errMsg) }

	_, mergeErr := getRemotesJsonFilePath(USER_REMOTES_JSON_FILENAME)

	if mergeErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(mergeErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match.\nSuffix: '%s'\nError: '%s'\n", errMsg, mergeErr)
	}

}

func TestRemotesUtility_Merge_GetRemotesJsonFilePath_Error_FileNotExistError(t *testing.T) {

	userHomeDir := slttestlib.TempDir(t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	// temporarily replace od.Stat() function pointer with func that returns temp path
	originalFunc2 := remotesUtilOsStatFunc
	defer func() { remotesUtilOsStatFunc = originalFunc2 }()
	errMsg := "fail to does not exist"
	remotesUtilOsStatFunc = func(_ string) (os.FileInfo, error) { return nil, errors.New(errMsg) }

	_, mergeErr := getRemotesJsonFilePath(USER_REMOTES_JSON_FILENAME)

	if mergeErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.Contains(mergeErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match.\nSuffix: '%s'\nError: '%s'\n", errMsg, mergeErr)
	}
}

func TestRemotesUtility_Merge_LoadRemotesFromJsonFile_Success(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	remotesFileContent := `{"remotes":[{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true},{"name": "conan-silabs-net","url": "https://conan.silabs.net","verify_ssl": true}]}`
	createTestRemotesJsonFile(remotesFile, remotesFileContent, t)

	remotesArr, loadRemotesErr := loadRemotesFromJsonFile(remotesFile)

	if loadRemotesErr != nil {
		t.Errorf("Unexpected error loading remotes from file. Error: %v\n", loadRemotesErr)
	}

	if len(*remotesArr) != 2 {
		t.Errorf("Expected 2 remotes loaded, but count was %v\n", len(*remotesArr))
	}

	// confirm remotes are in correct order
	expectedNames := []string{"studio-conan-development", "conan-silabs-net"}
	expectedUrls := []string{"https://silabs.net/studio-conan-development", "https://conan.silabs.net"}
	for index, remote := range *remotesArr {
		if remote.Name != expectedNames[index] && remote.Url != expectedUrls[index] {
			t.Errorf("Unexpected values for remote. Expected Name: %s / Expected URL: %s\nActual Remote: %v\n", expectedNames[index], expectedUrls[index], (*remotesArr)[index])
		}
	}
}

func TestRemotesUtility_Merge_LoadRemotesFromJsonFile_Error_ReadFileError(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	remotesFileContent := `{"remotes":[{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true},{"name": "conan-silabs-net","url": "https://conan.silabs.net","verify_ssl": true}]}`
	createTestRemotesJsonFile(remotesFile, remotesFileContent, t)

	// temporarily replace os.ReadFile() function pointer with func that returns temp path
	originalFunc := remotesUtilOsReadFileFunc
	defer func() { remotesUtilOsReadFileFunc = originalFunc }()
	errMsg := "fail to read remotes file"
	remotesUtilOsReadFileFunc = func(_ string) ([]byte, error) { return nil, errors.New(errMsg) }

	_, loadRemotesErr := loadRemotesFromJsonFile(remotesFile)

	if loadRemotesErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(loadRemotesErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match.\nSuffix: '%s'\nError: '%s'\n", errMsg, loadRemotesErr)
	}
}

func TestRemotesUtility_Merge_LoadRemotesFromJsonFile_Error_ParseRemotesError(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	// json array missing starting '['
	remotesFileContent := `{"remotes":{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true},{"name": "conan-silabs-net","url": "https://conan.silabs.net","verify_ssl": true}]}`
	createTestRemotesJsonFile(remotesFile, remotesFileContent, t)

	_, loadRemotesErr := loadRemotesFromJsonFile(remotesFile)

	if loadRemotesErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.Contains(loadRemotesErr.Error(), ERR_MSG_REMOTELIST_OUTPUT_NO_JSON) {
		t.Errorf("Expected error message to contain error status.\nStats: '%s'\nError: '%s'\n", ERR_MSG_REMOTELIST_OUTPUT_NO_JSON, loadRemotesErr)
	}
}

func TestRemotesUtility_Merge_combineRemotes_Success(t *testing.T) {
	userRemotesJson := `[{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true},{"name": "conan-silabs-net","url": "https://conan.silabs.net","verify_ssl": true}]`
	userRemotes, userRemotesErr := ParseRemotesJson(userRemotesJson)
	if userRemotesErr != nil {
		t.Errorf("Unexpected error parsing user remotes json.\nJson: '%s'\nError: %v\n", userRemotesJson, userRemotesErr)
	}

	sltRemotesJson := `[{"name": "conan-silabs-net","url": "https://conan-aus.silabs.net","verify_ssl": true}]`
	sltRemotes, sltRemotesErr := ParseRemotesJson(sltRemotesJson)
	if sltRemotesErr != nil {
		t.Errorf("Unexpected error parsing slt remotes json.\nJson: '%s'\nError: %v\n", sltRemotesJson, sltRemotesErr)
	}
	expectedMergedJson := `{"remotes":[{"name":"studio-conan-development","url":"https://silabs.net/studio-conan-development","verify_ssl":true},{"name":"conan-silabs-net","url":"https://conan.silabs.net","verify_ssl":true},{"name":"conan-silabs-net","url":"https://conan-aus.silabs.net","verify_ssl":true}]}`
	mergedRemotesJson, mergedRemotesErr := combineRemotes(userRemotes, sltRemotes)

	if mergedRemotesErr != nil {
		t.Errorf("Unexpected error during merge JSOn. Error: %v\n", mergedRemotesErr)
	}

	var actualMergedJson bytes.Buffer
	json.Compact(&actualMergedJson, []byte(mergedRemotesJson))
	if actualMergedJson.String() != expectedMergedJson {
		t.Errorf("Expected merged JSON to match.\nExpected:'%s'\nActual:'%s'\n", expectedMergedJson, actualMergedJson.String())
	}
}

func TestRemotesUtility_Merge_CombineRemotes_Success_RemoveDuplicates(t *testing.T) {
	userRemotesJson := `[{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true},{"name": "conan-silabs-net","url": "https://conan-aus.silabs.net","verify_ssl": true}]`
	userRemotes, userRemotesErr := ParseRemotesJson(userRemotesJson)
	if userRemotesErr != nil {
		t.Errorf("Unexpected error parsing user remotes json.\nJson: '%s'\nError: %v\n", userRemotesJson, userRemotesErr)
	}

	sltRemotesJson := `[{"name": "conan-silabs-net","url": "https://conan-aus.silabs.net","verify_ssl": true}]`
	sltRemotes, sltRemotesErr := ParseRemotesJson(sltRemotesJson)
	if sltRemotesErr != nil {
		t.Errorf("Unexpected error parsing slt remotes json.\nJson: '%s'\nError: %v\n", sltRemotesJson, sltRemotesErr)
	}
	expectedMergedJson := `{"remotes":[{"name":"studio-conan-development","url":"https://silabs.net/studio-conan-development","verify_ssl":true},{"name":"conan-silabs-net","url":"https://conan-aus.silabs.net","verify_ssl":true}]}`
	mergedRemotesJson, mergedRemotesErr := combineRemotes(userRemotes, sltRemotes)

	if mergedRemotesErr != nil {
		t.Errorf("Unexpected error during merge JSOn. Error: %v\n", mergedRemotesErr)
	}

	var actualMergedJson bytes.Buffer
	json.Compact(&actualMergedJson, []byte(mergedRemotesJson))
	if actualMergedJson.String() != expectedMergedJson {
		t.Errorf("Expected merged JSON to match.\nExpected:'%s'\nActual:'%s'\n", expectedMergedJson, actualMergedJson.String())
	}
}

func TestRemotesUtility_Merge_CombineRemotes_Error_RemotesObjsToJsonError(t *testing.T) {
	userRemotesJson := `[{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true},{"name": "conan-silabs-net","url": "https://conan.silabs.net","verify_ssl": true}]`
	userRemotes, userRemotesErr := ParseRemotesJson(userRemotesJson)
	if userRemotesErr != nil {
		t.Errorf("Unexpected error parsing user remotes json.\nJson: '%s'\nError: %v\n", userRemotesJson, userRemotesErr)
	}

	sltRemotesJson := `[{"name": "conan-silabs-net","url": "https://conan-aus.silabs.net","verify_ssl": true}]`
	sltRemotes, sltRemotesErr := ParseRemotesJson(sltRemotesJson)
	if sltRemotesErr != nil {
		t.Errorf("Unexpected error parsing slt remotes json.\nJson: '%s'\nError: %v\n", sltRemotesJson, sltRemotesErr)
	}

	// temporarily replace json.MarshallIndent() function pointer with func that returns temp path
	originalFunc2 := remotesUtilJsonMarshallIndentFunc
	defer func() { remotesUtilJsonMarshallIndentFunc = originalFunc2 }()
	errMsg := "fail to convert remotes objects to JSON string"
	remotesUtilJsonMarshallIndentFunc = func(_ any, _ string, _ string) ([]byte, error) { return nil, errors.New(errMsg) }

	_, mergedRemotesErr := combineRemotes(userRemotes, sltRemotes)

	if mergedRemotesErr == nil {
		t.Error("Expected error but was nil")
	}

	if !strings.HasSuffix(mergedRemotesErr.Error(), errMsg) {
		t.Errorf("Expected error suffix to match. Suffix: %s\nError: %s\n", errMsg, mergedRemotesErr)
	}

}

func TestRemotesUtility_Merge_CombineRemotes_Error_NilInput(t *testing.T) {
	_, combineErr := combineRemotes(nil, nil)

	if combineErr == nil {
		t.Error("Expected error to not be nil")
	}
	expectedErrMsg := "no user remotes provided"
	if combineErr.Error() != expectedErrMsg {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual:%s\n", expectedErrMsg, combineErr)
	}

	userRemotesJson := `[{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true},{"name": "conan-silabs-net","url": "https://conan.silabs.net","verify_ssl": true}]`
	userRemotes, _ := ParseRemotesJson(userRemotesJson)
	_, combineErr = combineRemotes(userRemotes, nil)

	if combineErr == nil {
		t.Error("Expected error to not be nil")
	}
	expectedErrMsg = "no slt remotes provided"
	if combineErr.Error() != expectedErrMsg {
		t.Errorf("Expected error message to match.\nExpected: %s\nActual:%s\n", expectedErrMsg, combineErr)
	}
}

func TestRemotesUtility_Merge_writeRemotesJsonToFile_Success(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	originalRemotesFileContent := ""
	createTestRemotesJsonFile(remotesFile, originalRemotesFileContent, t)

	remotesFileContent := `{"remotes":[{"name":"studio-conan","url":"https://studio.silabs.net/conan","verify_ssl":true}]}`

	writeErr := writeRemotesJsonToFile(remotesFile, remotesFileContent)

	if writeErr != nil {
		t.Errorf("Expected error to be nil. Error: %v\n", writeErr)
	}

	actualContent, _ := os.ReadFile(remotesFile)
	actualContentStr := string(actualContent)
	if actualContentStr != remotesFileContent {
		t.Errorf("Expected json content to match.\nExpected: '%s'\nActual: '%s'\n", remotesFileContent, actualContentStr)
	}
}

func TestRemotesUtility_Merge_writeRemotesJsonToFile_Error_WriteFileError(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)

	remotesFileContent := `{"remotes":[{"name":"studio-conan","url":"https://studio.silabs.net/conan","verify_ssl":true}]}`

	writeErr := writeRemotesJsonToFile(remotesFile, remotesFileContent)

	if writeErr == nil {
		t.Errorf("Expected error to be nil. Error: %v\n", writeErr)
	}

	if !strings.Contains(writeErr.Error(), remotesFile) {
		t.Errorf("Expected error to contain error path.\nPath: %s\nError: %s\n", remotesFile, writeErr)
	}

}

func TestRemotesUtility_Merge_RestoreRemotesJsonFileContent_Success(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	remotesFileContent := `{"remotes":[{"name":"studio-conan","url":"https://studio.silabs.net/conan","verify_ssl":true}]}`
	createTestRemotesJsonFile(remotesFile, remotesFileContent, t)

	// set original remotes json
	originalRemotesFileContent := `{"remotes":[{"name":"conan-silabs-net","url":"https://conan-aus.silabs.net","verify_ssl":true}]}`
	setRemotesJsonContent(originalRemotesFileContent)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	err := restoreRemotesJsonFileContent()

	if err != nil {
		t.Errorf("Expected nil for error. Error: %v\n", err)
	}

	actualContent, _ := os.ReadFile(remotesFile)
	actualContentStr := string(actualContent)
	if actualContentStr != originalRemotesFileContent {
		t.Errorf("Expected json content to match.\nExpected: '%s'\nActual: '%s'\n", originalRemotesFileContent, actualContentStr)
	}

}

func TestRemotesUtility_Merge_RestoreRemotesJsonFileContent_Error_FileNotExistError(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	restoreErr := restoreRemotesJsonFileContent()

	if restoreErr == nil {
		t.Error("Expected error to not be nil")
	}

	if !strings.Contains(restoreErr.Error(), USER_REMOTES_JSON_FILENAME) {
		t.Errorf("Expected error to contain file.\nPath: %s\nError: %s\n", remotesFile, restoreErr)
	}

}

func TestRemotesUtility_Merge_RestoreRemotesJsonFileContent_Error_WriteFileError(t *testing.T) {
	// create test remotes.json
	filename := USER_REMOTES_JSON_FILENAME
	userHomeDir := slttestlib.TempDir(t)
	remotesFile := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename)
	originalFileContent := ""
	createTestRemotesJsonFile(remotesFile, originalFileContent, t)

	// temporarily replace getUserHomeDirPath() function pointer with func that returns temp path
	originalFunc := remotesUtilGetConanHomeDirFunc
	defer func() { remotesUtilGetConanHomeDirFunc = originalFunc }()
	remotesUtilGetConanHomeDirFunc = func() (string, error) { return filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH), nil }

	// temporarily replace writeRemotesJsonToFile() function pointer with func that returns temp path
	originalFunc2 := remotesUtilWriteRemotesFileFunc
	defer func() { remotesUtilWriteRemotesFileFunc = originalFunc2 }()
	errMsg := "failed to write to file"
	remotesUtilWriteRemotesFileFunc = func(_, _ string) error { return errors.New(errMsg) }

	remotesFileContent := `{"remotes":[{"name":"studio-conan","url":"https://studio.silabs.net/conan","verify_ssl":true}]}`
	setRemotesJsonContent(remotesFileContent)

	writeErr := restoreRemotesJsonFileContent()

	if writeErr == nil {
		t.Error("Expected error to not be nil")
	}

	if !strings.Contains(writeErr.Error(), errMsg) {
		t.Errorf("Expected error to contain message.\nMessage: %s\nError: %s\n", errMsg, writeErr)
	}
	setRemotesJsonContent("")
}

func TestRemotesUtility_Merge_GetRemotesJsonContent(t *testing.T) {

	content := "A Man A Plan A Canal Panama"

	setRemotesJsonContent(content)
	actual := getRemotesJsonContent()

	if content != actual {
		t.Errorf("Expected content to match. \nExpected: '%s'\nActual: '%s'\n", content, actual)
	}

}

//============ HELPER METHODS =========

func createTestRemotesJsonFile(filePath string, fileContent string, t *testing.T) {
	srcCreateDirErr := os.MkdirAll(filepath.Dir(filePath), 0775)
	if srcCreateDirErr != nil {
		t.Errorf("Failed to create source dir for tests. Error: %v\n", srcCreateDirErr)
	}

	sourceJsonFileErr := os.WriteFile(filePath, []byte(fileContent), 0775)
	if sourceJsonFileErr != nil {
		t.Errorf("Failed to create source remotes.json for tests. Error: %v\n", sourceJsonFileErr)
	}

}

func setupTestRemotesJsonFiles(userHomeDir string, t *testing.T) {
	// create test remotes.json
	filename1 := USER_REMOTES_JSON_FILENAME
	remotesFile1 := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename1)
	remote1 := `{"name": "studio-conan-development","url": "https://silabs.net/studio-conan-development","verify_ssl": true}`
	remote2 := `{"name": "silabs-internal-prod","url": "https://artifactory.silabs.net/silabs-conan-production","verify_ssl": true, "enabled": true}`
	remote3 := `{"name": "conan-silabs-net","url": "https://conan.silabs.net","verify_ssl": true}`
	remote6 := `{"name": "conan-silabs-prerelease","url": "https://conan-prerelease-aus.silabs.net","verify_ssl": true, "disabled": true}`

	remotesFileContent1 := fmt.Sprintf(`{"remotes":[%s,%s,%s,%s]}`, remote1, remote2, remote3, remote6)
	createTestRemotesJsonFile(remotesFile1, remotesFileContent1, t)

	// create test slt-remotes.json
	filename2 := SLT_REMOTES_JSON_FILENAME
	remotesFile2 := filepath.Join(userHomeDir, SLT_CONAN_HOME_DEFAULT_DIR_PATH, filename2)
	remote4 := `{"name":"conan-silabs-net","url":"https://conan-aus.silabs.net","verify_ssl":true}`
	remotesFileContent2 := fmt.Sprintf(`{"remotes":[%s,%s]}`, remote2, remote4)
	createTestRemotesJsonFile(remotesFile2, remotesFileContent2, t)
}

// Create merged remotes based on ones in setupTestRemotesJsonFiles()
func expectedMergedJsonString() string {
	remote1 := `{"name":"studio-conan-development","url":"https://silabs.net/studio-conan-development","verify_ssl":true}`
	remote2 := `{"name":"silabs-internal-prod","url":"https://artifactory.silabs.net/silabs-conan-production","verify_ssl":true,"enabled":true}`
	remote3 := `{"name":"conan-silabs-net","url":"https://conan.silabs.net","verify_ssl":true}`
	remote6 := `{"name":"conan-silabs-prerelease","url":"https://conan-prerelease-aus.silabs.net","verify_ssl":true,"disabled":true}`
	remote4 := `{"name":"conan-silabs-net","url":"https://conan-aus.silabs.net","verify_ssl":true}`
	expectedMergedJson := fmt.Sprintf(`{"remotes":[%s,%s,%s,%s,%s]}`, remote1, remote2, remote3, remote6, remote4)
	return expectedMergedJson
}

// Created by GitHub Copilot
func TestCheckAndRestoreRemotesFromBackup_Success(t *testing.T) {
	conanHome := createTempConanHomeWithRemotes(t)
	backupPath := filepath.Join(conanHome, "remotes_backup.json")
	backupContent := `{"remotes": [{"name":"backup","url":"https://example.com/backup","verify_ssl":true}]}`
	if err := os.WriteFile(backupPath, []byte(backupContent), 0o644); err != nil {
		t.Errorf("failed to write backup: %v", err)
	}
	if err := checkAndRestoreRemotesFromBackup(); err != nil {
		t.Errorf("checkAndRestoreRemotesFromBackup error: %v", err)
	}
	remotesPath := filepath.Join(conanHome, "remotes.json")
	data, err := os.ReadFile(remotesPath)
	if err != nil {
		t.Errorf("failed to read remotes.json: %v", err)
	}
	if !strings.Contains(string(data), "backup") {
		t.Errorf("remotes.json not restored from backup")
	}
	if _, err := os.Stat(backupPath); err == nil || !os.IsNotExist(err) {
		t.Errorf("expected backup file to be removed after restore")
	}
}
