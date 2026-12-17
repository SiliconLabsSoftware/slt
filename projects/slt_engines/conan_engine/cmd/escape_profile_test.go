/*******************************************************************************
 * @file
 * @brief Tests temporary changes to Conan profile replacement rules during dependency resolution.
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
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

var (
	errTestPatchFailed  = errors.New("test patch failed")
	errTestRemoveFailed = errors.New("test remove failed")
)

func setupDefaultConanProfile(t *testing.T, content string) (tempDir, profilePath string) {
	t.Helper()
	tempDir = slttestlib.TempDir(t)
	profilePath = filepath.Join(tempDir, "profiles", "default")
	require.NoError(t, os.MkdirAll(filepath.Dir(profilePath), 0o755))
	require.NoError(t, os.WriteFile(profilePath, []byte(content), 0o644))
	t.Setenv(ENV_VAR_SLT_CONAN_HOME, tempDir)
	return tempDir, profilePath
}

func TestResolveDependenciesProfileName(t *testing.T) {
	assert.Equal(t, "default", resolveDependenciesProfileName(""))
	assert.Equal(t, "default", resolveDependenciesProfileName("   "))
	assert.Equal(t, "windows_amd64", resolveDependenciesProfileName("windows_amd64"))
}

func TestEscapeReplaceRequiresLine(t *testing.T) {
	pkg := ConanPkgRef{
		Name:    "rail",
		Version: "1.0.1",
		User:    "silabs",
		Channel: "2027-06",
		Flags:   []string{FLAG_ESCAPE},
	}
	assert.Equal(t, "rail/*@*/*: rail/1.0.1@silabs/2027-06", escapeReplaceRequiresLine(pkg))
}

func TestAppendLinesToProfileSection(t *testing.T) {
	line := "rail/*@*/*: rail/1.0.1@silabs/2027-06"
	toolLine := "cmake/*@*/*: cmake/3.24.2@silabs/stable"

	tests := []struct {
		name          string
		content       string
		sectionHeader string
		newLines      []string
		want          string
	}{
		{
			name:          "empty content creates section",
			content:       "",
			sectionHeader: profileSectionReplaceRequires,
			newLines:      []string{line},
			want:          profileSectionReplaceRequires + "\n" + line + "\n",
		},
		{
			name:          "missing section appends at end",
			content:       "[settings]\nos=Linux\narch=x86_64\n",
			sectionHeader: profileSectionReplaceRequires,
			newLines:      []string{line},
			want:          "[settings]\nos=Linux\narch=x86_64\n" + profileSectionReplaceRequires + "\n" + line + "\n",
		},
		{
			name: "insert before next section",
			content: `[settings]
os=Linux
[replace_requires]
existing/*@*/*: existing/1.0@silabs/stable
[tool_requires]
`,
			sectionHeader: profileSectionReplaceRequires,
			newLines:      []string{line},
			want: `[settings]
os=Linux
[replace_requires]
existing/*@*/*: existing/1.0@silabs/stable
` + line + `
[tool_requires]
`,
		},
		{
			name: "dedupe within same section",
			content: `[replace_requires]
` + line + `
[settings]
os=Linux
`,
			sectionHeader: profileSectionReplaceRequires,
			newLines:      []string{line},
			want: `[replace_requires]
` + line + `
[settings]
os=Linux
`,
		},
		{
			name: "same line in different section is added",
			content: `[replace_requires]
` + line + `
[settings]
os=Linux
`,
			sectionHeader: profileSectionReplaceToolRequires,
			newLines:      []string{line},
			want: `[replace_requires]
` + line + `
[settings]
os=Linux
` + profileSectionReplaceToolRequires + "\n" + line + "\n",
		},
		{
			name:          "empty newLines is no-op",
			content:       "[settings]\nos=Linux\n",
			sectionHeader: profileSectionReplaceRequires,
			newLines:      nil,
			want:          "[settings]\nos=Linux\n",
		},
		{
			name:          "append tool-requires section",
			content:       "[settings]\nos=Linux\narch=x86_64\n",
			sectionHeader: profileSectionReplaceToolRequires,
			newLines:      []string{toolLine},
			want:          "[settings]\nos=Linux\narch=x86_64\n" + profileSectionReplaceToolRequires + "\n" + toolLine + "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendLinesToProfileSection(tt.content, tt.sectionHeader, tt.newLines)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDedupeReplaceRequiresLines(t *testing.T) {
	line := "rail/*@*/*: rail/1.0.1@silabs/2027-06"
	got := dedupeReplaceRequiresLines([]string{line, line, "other/*@*/*: other/1.0@silabs/stable"})
	require.Len(t, got, 2)
	assert.Equal(t, line, got[0])
}

func TestApplyAndRestoreEscapeProfile(t *testing.T) {
	_, profilePath := setupDefaultConanProfile(t, `[settings]
os=Linux
arch=x86_64
`)
	original, err := os.ReadFile(profilePath)
	require.NoError(t, err)

	escaped := []ConanPkgRef{{
		Name: "rail", Version: "1.0.1", User: "silabs", Channel: "2027-06",
		Flags: []string{FLAG_ESCAPE},
	}}
	profileName, backup, err := applyEscapeReplaceRequiresToProfile("default", escaped)
	require.NoError(t, err)
	require.NotNil(t, backup)
	assert.True(t, strings.HasPrefix(profileName, escapeTempProfilePrefix))

	tempProfilePath, err := conanProfileFilePath(profileName)
	require.NoError(t, err)
	patched, err := os.ReadFile(tempProfilePath)
	require.NoError(t, err)
	assert.Contains(t, string(patched), profileSectionReplaceRequires)
	assert.Contains(t, string(patched), "rail/*@*/*: rail/1.0.1@silabs/2027-06")

	baseContent, err := os.ReadFile(profilePath)
	require.NoError(t, err)
	assert.Equal(t, string(original), string(baseContent))

	require.NoError(t, restoreProfileEscapeBackup(backup))
	_, err = os.Stat(tempProfilePath)
	assert.True(t, os.IsNotExist(err))

	restored, err := os.ReadFile(profilePath)
	require.NoError(t, err)
	assert.Equal(t, string(original), string(restored))
}

func TestApplyEscapeProfile_EmptyRefsReturnsBaseProfile(t *testing.T) {
	tempDir, profilePath := setupDefaultConanProfile(t, "[settings]\nos=Linux\n")
	original, err := os.ReadFile(profilePath)
	require.NoError(t, err)

	profileName, backup, err := applyEscapeReplaceRequiresToProfile("default", nil)
	require.NoError(t, err)
	assert.Equal(t, "default", profileName)
	assert.Nil(t, backup)

	profilesDir := filepath.Join(tempDir, "profiles")
	entries, err := os.ReadDir(profilesDir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.False(t, strings.HasPrefix(entry.Name(), escapeTempProfilePrefix))
	}

	baseContent, err := os.ReadFile(profilePath)
	require.NoError(t, err)
	assert.Equal(t, string(original), string(baseContent))
}

func TestApplyEscapeProfile_ToolRequiresRouting(t *testing.T) {
	setupDefaultConanProfile(t, "[settings]\nos=Linux\n")

	escaped := []ConanPkgRef{{
		Name: "cmake", Version: "3.24.2", User: "silabs", Channel: "stable",
		Flags: []string{FLAG_ESCAPE, FLAG_TOOL_REQUIRES},
	}}
	profileName, backup, err := applyEscapeReplaceRequiresToProfile("default", escaped)
	require.NoError(t, err)
	require.NotNil(t, backup)
	t.Cleanup(func() { _ = restoreProfileEscapeBackup(backup) })

	tempProfilePath, err := conanProfileFilePath(profileName)
	require.NoError(t, err)
	content, err := os.ReadFile(tempProfilePath)
	require.NoError(t, err)
	contentStr := string(content)
	toolLine := "cmake/*@*/*: cmake/3.24.2@silabs/stable"
	assert.Contains(t, contentStr, profileSectionReplaceToolRequires)
	assert.Contains(t, contentStr, toolLine)
	assert.NotContains(t, contentStr, profileSectionReplaceRequires)
}

func TestApplyEscapeProfile_DuplicateRefsProduceSingleLine(t *testing.T) {
	setupDefaultConanProfile(t, "[settings]\nos=Linux\n")

	ref := ConanPkgRef{
		Name: "rail", Version: "1.0.1", User: "silabs", Channel: "2027-06",
		Flags: []string{FLAG_ESCAPE},
	}
	profileName, backup, err := applyEscapeReplaceRequiresToProfile("default", []ConanPkgRef{ref, ref})
	require.NoError(t, err)
	require.NotNil(t, backup)
	t.Cleanup(func() { _ = restoreProfileEscapeBackup(backup) })

	tempProfilePath, err := conanProfileFilePath(profileName)
	require.NoError(t, err)
	content, err := os.ReadFile(tempProfilePath)
	require.NoError(t, err)
	line := "rail/*@*/*: rail/1.0.1@silabs/2027-06"
	assert.Equal(t, 1, strings.Count(string(content), line))
}

func TestApplyEscapeProfile_PatchFailureRemovesTempAndLeavesBaseUntouched(t *testing.T) {
	_, profilePath := setupDefaultConanProfile(t, `[settings]
os=Linux
`)
	original, err := os.ReadFile(profilePath)
	require.NoError(t, err)

	escaped := []ConanPkgRef{{
		Name: "rail", Version: "1.0.1", User: "silabs", Channel: "2027-06",
		Flags: []string{FLAG_ESCAPE},
	}}

	removeCalls := 0
	ops := escapeProfileOps{
		copyProfile: copyConanProfile,
		patch: func(string, []ConanPkgRef) error {
			return errTestPatchFailed
		},
		remove: func(tempProfilePath string) error {
			removeCalls++
			return removeEscapeTempProfile(tempProfilePath)
		},
	}

	profileName, backup, applyErr := applyEscapeReplaceRequiresToProfileWithOps("default", escaped, ops)
	require.Error(t, applyErr)
	assert.ErrorIs(t, applyErr, errTestPatchFailed)
	assert.Empty(t, profileName)
	assert.Nil(t, backup)
	assert.Equal(t, 1, removeCalls)

	baseContent, err := os.ReadFile(profilePath)
	require.NoError(t, err)
	assert.Equal(t, string(original), string(baseContent))

	profilesDir := filepath.Dir(profilePath)
	entries, err := os.ReadDir(profilesDir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.False(t, strings.HasPrefix(entry.Name(), escapeTempProfilePrefix),
			"temporary escape profile should be removed after patch failure")
	}
}

func TestApplyEscapeProfile_PatchFailureJoinsCleanupError(t *testing.T) {
	setupDefaultConanProfile(t, "[settings]\nos=Linux\n")

	escaped := []ConanPkgRef{{
		Name: "rail", Version: "1.0.1", User: "silabs", Channel: "2027-06",
		Flags: []string{FLAG_ESCAPE},
	}}

	removeCalls := 0
	ops := escapeProfileOps{
		copyProfile: func(string) (string, string, error) {
			return "slt-escape-test", filepath.Join(slttestlib.TempDir(t), "unused"), nil
		},
		patch: func(string, []ConanPkgRef) error {
			return errTestPatchFailed
		},
		remove: func(string) error {
			removeCalls++
			return errTestRemoveFailed
		},
	}

	profileName, backup, applyErr := applyEscapeReplaceRequiresToProfileWithOps("default", escaped, ops)
	require.Error(t, applyErr)
	assert.ErrorIs(t, applyErr, errTestPatchFailed)
	assert.ErrorIs(t, applyErr, errTestRemoveFailed)
	assert.Empty(t, profileName)
	assert.Nil(t, backup)
	assert.Equal(t, 1, removeCalls)
}

func TestRestoreProfileEscapeBackup(t *testing.T) {
	assert.NoError(t, restoreProfileEscapeBackup(nil))
	assert.NoError(t, restoreProfileEscapeBackup(&profileEscapeBackup{applied: false}))

	tempDir := slttestlib.TempDir(t)
	tempProfilePath := filepath.Join(tempDir, "slt-escape-restore")
	require.NoError(t, os.WriteFile(tempProfilePath, []byte("[settings]\n"), 0o644))

	backup := &profileEscapeBackup{tempProfilePath: tempProfilePath, applied: true}
	require.NoError(t, restoreProfileEscapeBackup(backup))
	_, err := os.Stat(tempProfilePath)
	assert.True(t, os.IsNotExist(err))

	require.NoError(t, restoreProfileEscapeBackup(backup))
}

func TestCollectEscapedConanRefs(t *testing.T) {
	refs := []ConanPkgRef{
		{Name: "a", Flags: []string{FLAG_ESCAPE}},
		{Name: "b", Flags: []string{FLAG_PRERELEASE}},
	}
	got := collectEscapedConanRefs(refs)
	require.Len(t, got, 1)
	assert.Equal(t, "a", got[0].Name)
}

func TestBuildConanSltDependenciesCmd_DefaultProfile(t *testing.T) {
	var cmdBldr []string
	err := BuildConanSltDependenciesCmd(&cmdBldr, false, false, "", "/path/to/recipe.py",
		"", nil, false, "")
	require.NoError(t, err)

	profileIdx := slices.Index(cmdBldr, "--profile")
	require.NotEqual(t, -1, profileIdx)
	require.Less(t, profileIdx+1, len(cmdBldr))
	assert.Equal(t, "default", cmdBldr[profileIdx+1])
}

func TestBuildConanSltDependenciesCmd_EscapeTempProfile(t *testing.T) {
	var cmdBldr []string
	tempProfile := "slt-escape-12345"
	err := BuildConanSltDependenciesCmd(&cmdBldr, false, false, tempProfile, "/path/to/recipe.py",
		"", nil, false, "")
	require.NoError(t, err)

	profileIdx := slices.Index(cmdBldr, "--profile")
	require.NotEqual(t, -1, profileIdx)
	require.Less(t, profileIdx+1, len(cmdBldr))
	assert.Equal(t, tempProfile, cmdBldr[profileIdx+1])
	assert.NotContains(t, cmdBldr, "default")
}

func TestCopyConanProfile_CreatesDistinctTempProfiles(t *testing.T) {
	setupDefaultConanProfile(t, "[settings]\nos=Linux\n")

	name1, path1, err := copyConanProfile("default")
	require.NoError(t, err)
	name2, path2, err := copyConanProfile("default")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = os.Remove(path1)
		_ = os.Remove(path2)
	})

	assert.NotEqual(t, name1, name2)
	assert.NotEqual(t, path1, path2)
	assert.True(t, strings.HasPrefix(name1, escapeTempProfilePrefix))
	assert.True(t, strings.HasPrefix(name2, escapeTempProfilePrefix))
}

func TestCopyConanProfile_UsesRestrictivePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("CreateTemp file mode checks are Unix-specific")
	}

	setupDefaultConanProfile(t, "[settings]\nos=Linux\n")

	_, tempProfilePath, err := copyConanProfile("default")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Remove(tempProfilePath) })

	info, err := os.Stat(tempProfilePath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm()&0o777)
}
