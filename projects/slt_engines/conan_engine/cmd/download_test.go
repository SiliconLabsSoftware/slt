/*******************************************************************************
 * @file
 * @brief Tests retrieval of Conan package metadata into a requested output file.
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

/* Unit test for downloadMetadataCmd happy path without mocks */
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
)

var (
	errorCmdNameTest           string
	errorTextTest              string
	initializeHomeDirWasCalled bool
	downloadInvocations        [][]string
	pkgListPaths               []string
	pkgListContents            []string
	// fakeDownloadMetadataResult is the JSON object (without the leading
	// "--------" delimiter) that the fake `conan slt download-metadata`
	// reports: resolvedPackageId -> cache dir, or null for a miss.
	fakeDownloadMetadataResult string
)

// Created by GitHub Copilot
// fakeExecuteConanCmd imitates ExecuteConanCmdWithProgress behaviour returning canned outputs
func fakeExecuteConanCmd(_ IExecConanCmd, args *[]string, _ ConanCmdOutputListener, _ ConanCmdOutputListener) (string, error) {
	// Simulate behaviour based on first arg (command verb)
	if len(*args) == 0 {
		return "", errors.New("no args")
	}
	switch (*args)[0] {
	case "slt":
		if len(*args) > 1 && (*args)[1] == "download-metadata" {
			recordDownloadInvocation(*args)
			return DEPS_CONTENT_BEGIN_DELIMITER + "\n" + fakeDownloadMetadataResult, nil
		}
		return "", fmt.Errorf("unexpected command %s", strings.Join(*args, " "))
	default:
		return "", fmt.Errorf("unexpected command %s", (*args)[0])
	}
}

func fakeInitializeConanHomeDir() {
	initializeHomeDirWasCalled = true
}

func recordDownloadInvocation(args []string) {
	downloadInvocations = append(downloadInvocations, append([]string{}, args...))
	for i, arg := range args {
		if arg == "--package-file" && i+1 < len(args) {
			pkgListPaths = append(pkgListPaths, args[i+1])
			if content, err := os.ReadFile(args[i+1]); err == nil {
				pkgListContents = append(pkgListContents, string(content))
			}
		}
	}
}

func TestDownloadMetadataCmd_HappyPath(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	// We set the required flags values via globals (cobra command binds them) before invoking RunE
	downloadRef = "meta_pkg/1.0.0@silabs"
	fakeDownloadMetadataResult = `{"meta_pkg/1.0.0@silabs#abcdef1234567890": "/cache/meta_pkg"}`

	// Capture stdout produced by the command using a pipe
	rescueStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"download", "--ref", downloadRef, "--metadata", "meta.bin"})
	execErr := rootCmd.Execute()

	w.Close()
	gotBytes, _ := io.ReadAll(r)
	os.Stdout = rescueStdout
	if execErr != nil {
		t.Fatalf("command returned error: %v", execErr)
	}

	gotOutput := strings.TrimSpace(string(gotBytes))

	// executeDownloadCmd prints json.Marshal of the resolved path map, keyed
	// by <pkgId>/<version> with the @user/#revision stripped off.
	var gotPaths map[string]string
	if err := json.Unmarshal([]byte(gotOutput), &gotPaths); err != nil {
		t.Fatalf("expected JSON path map, got %s: %v", gotOutput, err)
	}
	if gotPaths["meta_pkg/1.0.0"] != "/cache/meta_pkg" {
		t.Fatalf("expected output path /cache/meta_pkg for meta_pkg/1.0.0, got %v", gotPaths)
	}

	assert.True(t, initializeHomeDirWasCalled, "expected InitializeConanHomeDir to be called")
	assertPkgListRemoved(t)
	if assert.Len(t, downloadInvocations, 1) {
		assert.Contains(t, downloadInvocations[0], "download-metadata")
		assert.Contains(t, downloadInvocations[0], "--package-file")
		assert.NotContains(t, downloadInvocations[0], "--check-updates")
	}
	if assert.Len(t, pkgListContents, 1) {
		var content []string
		if assert.NoError(t, json.Unmarshal([]byte(pkgListContents[0]), &content)) {
			assert.Equal(t, []string{"meta_pkg/1.0.0@silabs"}, content)
		}
	}
}

func TestDownloadMetadataCmd_ProgressOutput(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	// We set the required flags values via globals (cobra command binds them) before invoking RunE
	downloadRef = "meta_pkg/1.0.0@silabs"
	fakeDownloadMetadataResult = `{"meta_pkg/1.0.0@silabs#abcdef1234567890": "/cache/meta_pkg"}`

	// Capture stdout produced by the command using a pipe
	rescueStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs([]string{"download", "--ref", downloadRef, "--metadata", "meta.bin", "--show-progress"})
	execErr := rootCmd.Execute()

	w.Close()
	gotBytes, _ := io.ReadAll(r)
	os.Stdout = rescueStdout
	if execErr != nil {
		t.Fatalf("command returned error: %v", execErr)
	}

	gotOutput := strings.TrimSpace(string(gotBytes))

	assert.NotEmpty(t, gotOutput)
	assert.Contains(t, gotOutput, "Progress::downloading metadata for")
	assert.Contains(t, gotOutput, "Progress::DONE")
	downloadTestCleanup()
}

func downloadTestCleanup() {
	downloadRef = ""
	downloadMetadataFilename = ""
	downloadReleaseStream = ""
	downloadShowProgress = false
	downloadCheckUpdates = false
	conanDownloadStdErr = strings.Builder{}
	executeConanCmdWithProgressFn = ExecuteConanCmdWithProgress
	errorCmdNameTest = ""
	errorTextTest = ""
	downloadInitializeHomeDirFn = InitializeConanHomeDir
	initializeHomeDirWasCalled = false
	checkAndRestoreRemotesFromBackupFn = checkAndRestoreRemotesFromBackup
	mergeRemotesJsonFn = mergeRemotesJson
	restoreRemotesJsonFileContentFn = restoreRemotesJsonFileContent
	downloadInvocations = nil
	pkgListPaths = nil
	pkgListContents = nil
	fakeDownloadMetadataResult = ""
}

func fakeMergeSuccessFunc() (string, error) {
	return "", nil
}

func fakeSuccessFunc() error {
	return nil
}

func downloadTestSetup(t *testing.T) {
	t.Helper()
	prevSetDir := TestInitialize_ConanHome_SetDir
	TestInitialize_ConanHome_SetDir = false
	t.Cleanup(func() { TestInitialize_ConanHome_SetDir = prevSetDir })
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, slttestlib.TempDir(t))

	// Arrange: override the global function pointer
	executeConanCmdWithProgressFn = fakeExecuteConanCmd
	downloadInitializeHomeDirFn = fakeInitializeConanHomeDir
	initializeHomeDirWasCalled = false
	checkAndRestoreRemotesFromBackupFn = fakeSuccessFunc
	mergeRemotesJsonFn = fakeMergeSuccessFunc
	restoreRemotesJsonFileContentFn = fakeSuccessFunc
	downloadInvocations = nil
	pkgListPaths = nil
	pkgListContents = nil
	fakeDownloadMetadataResult = "{}"
}

func assertPkgListRemoved(t *testing.T) {
	t.Helper()
	home := os.Getenv(ENV_VAR_SLT_CONAN_HOME)
	matches, err := filepath.Glob(filepath.Join(home, "temp", "sltPkgList*.json"))
	assert.NoError(t, err)
	assert.Empty(t, matches)
}

func fakeExecuteConanCmdError(executor IExecConanCmd, conanCmdArgs *[]string, stdoutListener ConanCmdOutputListener,
	stderrListener ConanCmdOutputListener) (string, error) {
	if slices.Contains(*conanCmdArgs, errorCmdNameTest) {
		stderrListener(errorTextTest)
		return "", errors.New(errorTextTest)
	}
	return fakeExecuteConanCmd(executor, conanCmdArgs, stdoutListener, stderrListener)
}

func TestExecuteDownloadCmd_Errors(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()
	executeConanCmdWithProgressFn = fakeExecuteConanCmdError
	errorCmdNameTest = "download-metadata"
	errorTextTest = "download error"

	rescueStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	executeDownloadCmd([]string{"meta_pkg/1.0.0@silabs"}, "meta.bin")
	w.Close()
	gotBytes, _ := io.ReadAll(r)
	os.Stderr = rescueStderr
	gotOutput := strings.TrimSpace(string(gotBytes))

	assert.Contains(t, gotOutput, errorTextTest)
	assert.Contains(t, conanDownloadStdErr.String(), errorTextTest)
}

var testState int

const checkAndRestoreRemotesFromBackupError = "checkAndRestoreRemotesFromBackup error"
const mergeRemotesJsonError = "mergeRemotesJson error"
const restoreRemotesJsonFileContentError = "restoreRemotesJsonFileContent error"

func fakeCheckAndRestoreRemotesFromBackupFailure() error {
	if testState == 0 {
		return errors.New(checkAndRestoreRemotesFromBackupError)
	}
	return nil
}

func fakeMergeRemotesJsonFailure() (string, error) {
	if testState == 1 {
		return "", errors.New(mergeRemotesJsonError)
	}
	return "", nil
}

func fakeRestoreRemotesJsonFileContentFailure() error {
	if testState == 2 {
		return errors.New(restoreRemotesJsonFileContentError)
	}
	return nil
}

func TestExecuteDownloadCmd_ErrorsOthers(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()
	defer func() {
		testState = 0
	}()

	checkAndRestoreRemotesFromBackupFn = fakeCheckAndRestoreRemotesFromBackupFailure
	mergeRemotesJsonFn = fakeMergeRemotesJsonFailure
	restoreRemotesJsonFileContentFn = fakeRestoreRemotesJsonFileContentFailure

	tests := []struct {
		testName  string
		state     int
		errorText string
	}{
		{"testCheckAndRestoreRemotesFromBackup", 0, checkAndRestoreRemotesFromBackupError},
		{"testMergeRemotesJson", 1, mergeRemotesJsonError},
		{"testRestoreRemotesJsonFileContent", 2, restoreRemotesJsonFileContentError},
	}

	for _, tc := range tests {
		t.Run(tc.testName, func(t *testing.T) {
			testState = tc.state
			errorTextTest = tc.errorText

			rescueStderr := os.Stderr
			r, w, _ := os.Pipe()
			os.Stderr = w
			executeDownloadCmd([]string{"meta_pkg/1.0.0@silabs"}, "meta.bin")
			w.Close()
			gotBytes, _ := io.ReadAll(r)
			os.Stderr = rescueStderr
			gotOutput := strings.TrimSpace(string(gotBytes))

			assert.Contains(t, gotOutput, tc.errorText, fmt.Sprintf("case %s, expected error: %s, output: %s", tc.testName, tc.errorText, gotOutput))
		})
	}
}

// A single call to `conan slt download-metadata` resolves every ref, no
// matter how many packages are requested.
func TestExecuteDownloadCmd_MultipleRefs(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	fakeDownloadMetadataResult = `{
		"pkgA/1.0.0@silabs#aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa": "/cache/a",
		"pkgB/2.0.0@silabs#bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb": "/cache/b"
	}`

	res, err := doExecuteDownloadList([]string{"pkgA/1.0.0@silabs", "pkgB/2.0.0@silabs"}, "meta.bin")
	assert.NoError(t, err)
	assert.Len(t, downloadInvocations, 1, "both refs are resolved with a single download-metadata call")

	if assert.Len(t, pkgListContents, 1) {
		var content []string
		if assert.NoError(t, json.Unmarshal([]byte(pkgListContents[0]), &content)) {
			assert.ElementsMatch(t, []string{"pkgA/1.0.0@silabs", "pkgB/2.0.0@silabs"}, content)
		}
	}

	var paths map[string]string
	if assert.NoError(t, json.Unmarshal([]byte(res), &paths)) {
		assert.Equal(t, "/cache/a", paths["pkgA/1.0.0"])
		assert.Equal(t, "/cache/b", paths["pkgB/2.0.0"])
	}
	assertPkgListRemoved(t)
}

// --check-updates is forwarded to `conan slt download-metadata` only when set;
// cross-remote version comparison itself now lives in cmd_slt.py.
func TestDoExecuteDownloadList_CheckUpdatesFlag(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	t.Run("omitted by default", func(t *testing.T) {
		downloadCheckUpdates = false
		_, err := doExecuteDownloadList([]string{"pkg/1.0.0@silabs"}, "meta.bin")
		assert.NoError(t, err)
		if assert.Len(t, downloadInvocations, 1) {
			assert.NotContains(t, downloadInvocations[0], "--check-updates")
		}
	})

	t.Run("forwarded when set", func(t *testing.T) {
		downloadInvocations = nil
		downloadCheckUpdates = true
		_, err := doExecuteDownloadList([]string{"pkg/1.0.0@silabs"}, "meta.bin")
		assert.NoError(t, err)
		if assert.Len(t, downloadInvocations, 1) {
			assert.Contains(t, downloadInvocations[0], "--check-updates")
		}
	})
}

// This is the scenario idVersion stripping exists for: the caller has no
// concrete version (a range), only Conan's resolved answer does, so the
// output key must reflect what Conan resolved, not the input range.
func TestDoExecuteDownloadList_ResolvedVersionReplacesRange(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	fakeDownloadMetadataResult = `{"aiml2/3.0.2@silabs#abcdef1234567890abcdef1234567890": "/cache/aiml2"}`

	res, err := doExecuteDownloadList([]string{"aiml2/~"}, "meta.bin")
	assert.NoError(t, err)

	if assert.Len(t, pkgListContents, 1) {
		var content []string
		if assert.NoError(t, json.Unmarshal([]byte(pkgListContents[0]), &content)) {
			assert.Equal(t, []string{"aiml2/[>0]@silabs"}, content)
		}
	}

	var paths map[string]string
	if assert.NoError(t, json.Unmarshal([]byte(res), &paths)) {
		assert.Equal(t, "/cache/aiml2", paths["aiml2/3.0.2"])
		assert.NotContains(t, paths, "aiml2/[>0]", "the unresolved range must not leak into the output key")
	}
}

// A package that could not be resolved on any remote is reported with an
// empty path, keyed by <pkgId>/<version> the same as a hit.
func TestDoExecuteDownloadList_MissingPackage(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	fakeDownloadMetadataResult = `{"missing/1.0.0@silabs": null}`

	res, err := doExecuteDownloadList([]string{"missing/1.0.0@silabs"}, "meta.bin")
	assert.NoError(t, err)

	var paths map[string]string
	if assert.NoError(t, json.Unmarshal([]byte(res), &paths)) {
		path, ok := paths["missing/1.0.0"]
		assert.True(t, ok)
		assert.Empty(t, path)
	}
}

func TestDoExecuteDownloadList_MalformedResultError(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()
	fakeDownloadMetadataResult = "not valid json"

	_, err := doExecuteDownloadList([]string{"pkg/1.0.0@silabs"}, "meta.bin")
	assert.Error(t, err)
}

// The "--------" delimiter is expected, but a direct JSON object (no
// delimiter) is still parsed, matching the fallback cachePath.go uses for
// the same kind of `conan slt` output.
func TestDoExecuteDownloadList_NoDelimiterFallback(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	executeConanCmdWithProgressFn = func(_ IExecConanCmd, args *[]string, _, _ ConanCmdOutputListener) (string, error) {
		if len(*args) > 1 && (*args)[1] == "download-metadata" {
			recordDownloadInvocation(*args)
			return `{"pkg/1.0.0@silabs#abcdef1234567890abcdef1234567890": "/cache/pkg"}`, nil
		}
		return fakeExecuteConanCmd(nil, args, nil, nil)
	}

	res, err := doExecuteDownloadList([]string{"pkg/1.0.0@silabs"}, "meta.bin")
	assert.NoError(t, err)

	var paths map[string]string
	if assert.NoError(t, json.Unmarshal([]byte(res), &paths)) {
		assert.Equal(t, "/cache/pkg", paths["pkg/1.0.0"])
	}
}

// A metadata path with * is a Conan pattern, not a filepath glob, so it reaches
// Conan untouched.
func TestDoExecuteDownloadList_WildcardMetadataPassedThrough(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	_, err := doExecuteDownloadList([]string{"meta_pkg/1.0.0@silabs"}, "studio/*")
	assert.NoError(t, err)

	if assert.Len(t, downloadInvocations, 1) {
		idx := slices.Index(downloadInvocations[0], "--metadata-path")
		if assert.NotEqual(t, -1, idx) && assert.Less(t, idx+1, len(downloadInvocations[0])) {
			assert.Equal(t, "studio/*", downloadInvocations[0][idx+1])
		}
	}
}

func TestMetadataListQuery(t *testing.T) {
	downloadTestSetup(t)
	defer downloadTestCleanup()

	tests := []struct {
		ref  string
		want string
	}{
		{ref: "pkg/1.0.0", want: "pkg/1.0.0@silabs"},
		{ref: "aiml/~1.3", want: "aiml/[~1.3]@silabs"},
		{ref: "pkg/~", want: "pkg/[>0]@silabs"},
		{ref: "pkg/~1.3|prerelease", want: "pkg/[~1.3,include_prerelease]@silabs"},
		{ref: "pkg/1.0.0@user#abc123", want: "pkg/1.0.0@user#abc123"},
	}
	for _, tc := range tests {
		t.Run(tc.ref, func(t *testing.T) {
			assert.Equal(t, tc.want, metadataListQuery(tc.ref))
		})
	}
}

// idVersion strips @user, /channel, and #revision off a resolved Conan
// reference, returning the bare SLT-style <pkgId>/<version>.
func TestIdVersion(t *testing.T) {
	tests := []struct {
		name string
		ref  string
		want string
	}{
		{name: "strips user and revision", ref: "pkg/1.0.0@silabs#abcdef1234567890", want: "pkg/1.0.0"},
		{name: "strips user, channel, and revision", ref: "pkg/1.0.0@silabs/2026-12#abcdef1234567890", want: "pkg/1.0.0"},
		{name: "no user or revision to strip", ref: "pkg/1.0.0", want: "pkg/1.0.0"},
		{name: "empty input returns empty", ref: "", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, idVersion(tc.ref))
		})
	}
}

func TestDownload_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "splitRefPieces quoted list empty pieces and whitespace",
			run: func(t *testing.T) {
				cases := []struct {
					in   string
					want []string
				}{
					{in: `"pkgA;pkgB"`, want: []string{"pkgA", "pkgB"}},
					{in: "pkgA;;pkgB", want: []string{"pkgA", "pkgB"}},
					{in: " pkgA ; ; pkgB ", want: []string{"pkgA", "pkgB"}},
					{in: "", want: nil},
					{in: ";;;", want: nil},
				}
				for _, tc := range cases {
					assert.Equal(t, tc.want, splitRefPieces(tc.in), "input %q", tc.in)
				}
			},
		},
		{
			name: "conanDownloadStdoutListener logs and returns false",
			run: func(t *testing.T) {
				assert.False(t, conanDownloadStdoutListener("download stdout line"))
			},
		},
		{
			name: "metadataListQuery with empty ref",
			run: func(t *testing.T) {
				assert.Equal(t, "", metadataListQuery(""))
			},
		},
		{
			name: "doExecuteDownloadList rejects empty refs",
			run: func(t *testing.T) {
				downloadTestSetup(t)
				defer downloadTestCleanup()

				rescueStderr := os.Stderr
				r, w, _ := os.Pipe()
				os.Stderr = w
				got, err := doExecuteDownloadList(nil, "meta.bin")
				w.Close()
				stderrBytes, _ := io.ReadAll(r)
				os.Stderr = rescueStderr

				assert.Empty(t, got)
				assert.EqualError(t, err, "no package references supplied")
				assert.Contains(t, string(stderrBytes), "no package references supplied")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
