/*******************************************************************************
 * @file
 * @brief Tests loading, validation, and initialization of SLT settings sections.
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

// Package settings unit tests — Read and EnsureDefaults primitives.
package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

// TestRead_Missing returns ErrMissing on a fresh dir.
func TestRead_Missing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	_, err := Read(dir)
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestEnsureDefaults_EmptyDir rejects programmer error before any
// filesystem mutation.
func TestEnsureDefaults_EmptyDir(t *testing.T) {
	err := EnsureDefaults("")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sltDir is empty")
}

// TestRead_Valid happy-path parse.
func TestRead_Valid(t *testing.T) {
	dir := slttestlib.TempDir(t)
	content := []byte("[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n")
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), content, 0o600))

	s, err := Read(dir)
	if assert.NoError(t, err) && assert.NotNil(t, s) {
		assert.Equal(t, []ManifestRemote{{Name: "AR", URL: "https://ar.example.com/"}}, s.Remotes.Sources)
	}
}

// TestRead_RejectsUnknownTopLevelKey ensures stray top-level keys are flagged
// so we do not silently accept new properties.
func TestRead_RejectsUnknownTopLevelKey(t *testing.T) {
	dir := slttestlib.TempDir(t)
	content := []byte("" +
		"foo = \"bar\"\n\n" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/\"\n")
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), content, 0o600))

	_, err := Read(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "unknown key")
		assert.Contains(t, err.Error(), "foo")
	}
}

// TestRead_RejectsUnknownPerEntryKey ensures per-source extra keys (e.g.
// priority, restricted, foo) are flagged.
func TestRead_RejectsUnknownPerEntryKey(t *testing.T) {
	dir := slttestlib.TempDir(t)
	content := []byte("" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/\"\npriority = 1\n")
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), content, 0o600))

	_, err := Read(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "unknown key")
		assert.Contains(t, err.Error(), "priority")
	}
}

// TestRead_RejectsEmptyURL exercises the section-Validate dispatch path —
// the rejection is owned by RemotesSection.Validate, not by the generic
// package, but the error must surface through Read with full context.
func TestRead_RejectsEmptyURL(t *testing.T) {
	dir := slttestlib.TempDir(t)
	content := []byte("[[remotes.sources]]\nname = \"oops\"\nurl = \"\"\n")
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), content, 0o600))

	_, err := Read(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "url must be non-empty")
		assert.Contains(t, err.Error(), "oops")
	}
}

// TestRead_ParseError surfaces malformed TOML as an error (and
// EnsureDefaults will then leave the file alone).
func TestRead_ParseError(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), []byte("not = valid = toml"), 0o600))

	_, err := Read(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "parse error")
	}
}

// TestEnsureDefaults_WritesWhenMissing creates the file from scratch and
// verifies every registered section's BootstrapTemplate is present along
// with the file-level header.
func TestEnsureDefaults_WritesWhenMissing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, EnsureDefaults(dir))

	data, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, err)
	str := string(data)

	// Generic file-level header.
	assert.Contains(t, str, "auto-generated on first run")

	// remotes section was registered, so its defaults must be present.
	assert.Contains(t, str, `name = "AR"`)
	assert.Contains(t, str, `name = "GA"`)
	assert.Contains(t, str, DefaultRemoteURLAR)
	assert.Contains(t, str, DefaultRemoteURLGA)
	arIdx := strings.Index(str, `name = "AR"`)
	gaIdx := strings.Index(str, `name = "GA"`)
	assert.True(t, arIdx >= 0 && arIdx < gaIdx, "AR must appear before GA in the file")
}

// TestEnsureDefaults_NoOpWhenAllSectionsDeclared verifies the happy
// "everything's already there" path is byte-stable.
func TestEnsureDefaults_NoOpWhenAllSectionsDeclared(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# my carefully crafted file\n\n" +
		"[[remotes.sources]]\nname = \"mine\"\nurl = \"https://x.example.com/m.zip\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, EnsureDefaults(dir))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got, "EnsureDefaults must not touch a file whose sections are all declared")
}

// TestEnsureDefaults_PreservesEmptyDeclaredSection is the key new behavior:
// a user who declared [[remotes.sources]] but emptied it must NOT be
// "helpfully" re-bootstrapped. md.IsDefined separates "never declared"
// from "declared empty".
func TestEnsureDefaults_PreservesEmptyDeclaredSection(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	// Declare the section header with no entries — TOML's array-of-tables
	// requires at least one [[...]] block to "define" the path. We use
	// the explicit empty-array form so the key is defined.
	original := []byte("[remotes]\nsources = []\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, EnsureDefaults(dir))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got, "an explicit empty section must be honored, not re-bootstrapped")
}

// TestEnsureDefaults_LeavesInvalidFileAlone verifies that a corrupt or
// schema-violating settings.toml is NOT overwritten.
func TestEnsureDefaults_LeavesInvalidFileAlone(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[[remotes.sources]]\nname = \"mine\"\nurl = \"https://x.example.com/m.zip\"\npriority = 1\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, EnsureDefaults(dir))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got, "invalid file must be preserved so the user can fix it")
}

// TestEnsureDefaults_AppendsAbsentSection covers the upgrade scenario via
// a synthetic registered section: we wire in a fake "fake" section that is
// "absent" by construction, run EnsureDefaults, and assert that the
// pre-existing remotes content is byte-preserved while the fake section's
// template is appended at the end.
func TestEnsureDefaults_AppendsAbsentSection(t *testing.T) {
	const fakeMarker = "## --- fake-section-marker ---\n"
	const fakeTemplate = fakeMarker + "# (would-be section body would go here)\n"

	// Register a synthetic section that is always "absent" so we exercise
	// the append branch deterministically. We deregister it on cleanup.
	saved := sectionRegistry
	t.Cleanup(func() { sectionRegistry = saved })
	RegisterSection(SectionDefaults{
		Name:              "fake",
		IsAbsent:          func(toml.MetaData) bool { return true },
		BootstrapTemplate: fakeTemplate,
	})

	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# my preserved comments\n\n" +
		"[[remotes.sources]]\nname = \"mine\"\nurl = \"https://x.example.com/m.zip\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, EnsureDefaults(dir))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)

	// Original bytes are byte-preserved at the head of the file.
	assert.True(t, strings.HasPrefix(gotStr, string(original)),
		"original file content must be a byte-prefix of the result; got=%q", gotStr)
	// Fake section was appended.
	assert.Contains(t, gotStr, fakeMarker)
}

// TestEnsureDefaults_BootstrapValidationFailure uses a synthetic invalid
// section template to prove first-run defaults are validated before being
// written.
func TestEnsureDefaults_BootstrapValidationFailure(t *testing.T) {
	saved := sectionRegistry
	t.Cleanup(func() { sectionRegistry = saved })
	sectionRegistry = nil
	RegisterSection(SectionDefaults{
		Name:              "bad",
		BootstrapTemplate: "unknown = true\n",
	})

	dir := slttestlib.TempDir(t)
	err := EnsureDefaults(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "unknown key")
	}
	_, statErr := os.Stat(filepath.Join(dir, "settings.toml"))
	assert.True(t, os.IsNotExist(statErr), "invalid bootstrap should not create settings.toml")
}

// TestEnsureDefaults_AppendValidationFailure uses a synthetic invalid
// upgrade section to prove append-on-upgrade is also validated and leaves
// the existing file untouched.
func TestEnsureDefaults_AppendValidationFailure(t *testing.T) {
	saved := sectionRegistry
	t.Cleanup(func() { sectionRegistry = saved })
	sectionRegistry = []SectionDefaults{
		{
			Name:              "bad",
			IsAbsent:          func(toml.MetaData) bool { return true },
			BootstrapTemplate: "unknown = true\n",
		},
	}

	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[remotes]\nsources = []\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	err := EnsureDefaults(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "unknown key")
	}
	got, readErr := os.ReadFile(settingsPath)
	assert.NoError(t, readErr)
	assert.Equal(t, original, got)
}
