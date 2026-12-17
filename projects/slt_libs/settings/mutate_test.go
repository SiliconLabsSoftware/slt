/*******************************************************************************
 * @file
 * @brief Tests targeted updates to TOML arrays of tables while preserving surrounding settings.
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

// Package settings unit tests — generic mutation primitives.
//
// These tests cover the section-agnostic helpers in mutate.go: the
// ArraySection[T] descriptor and its set/remove flow, the byte-level
// primitives (appendBlock, upsertArrayOfTablesEntry,
// deleteArrayOfTablesEntries), the empty-array sentinel helpers
// (replaceEmptyArraySentinel, ensureEmptyArraySentinel), and the
// loadSnapshot read+validate gate. Section-specific behavior (SetRemote /
// RemoveRemote) is exercised in section_remotes_test.go; the line-based
// byte scanner (scanArrayOfTablesRanges, tableRange, etc.) is exercised
// in scanner_test.go.
package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

// TestLoadSnapshot_EmptyDir rejects programmer error before any
// filesystem access; covers the early sltDir check.
func TestLoadSnapshot_EmptyDir(t *testing.T) {
	_, err := loadSnapshot("")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sltDir is empty")
}

// TestLoadSnapshot_Missing surfaces ErrMissing so every mutation helper
// can refuse to operate on a not-yet-bootstrapped file uniformly.
func TestLoadSnapshot_Missing(t *testing.T) {
	_, err := loadSnapshot(slttestlib.TempDir(t))
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestLoadSnapshot_Multiline rejects multi-line strings before parsing,
// so the line-based scanner is never asked to traverse them.
func TestLoadSnapshot_Multiline(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), []byte("description = \"\"\"x\"\"\"\n"), 0o600))

	_, err := loadSnapshot(dir)
	assert.True(t, errors.Is(err, ErrUnsupported), "got %v", err)
}

// TestLoadSnapshot_ParseError documents that loadSnapshot refuses to hand
// out a snapshot of a malformed file; mutation helpers therefore can't
// silently corrupt user content from a broken parse.
func TestLoadSnapshot_ParseError(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), []byte("not = valid = toml"), 0o600))

	_, err := loadSnapshot(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "parse error")
	}
}

// TestLoadSnapshot_ValidateError covers the schema-validation gate: a file
// that parses but fails RemotesSection.Validate is not snapshotted.
func TestLoadSnapshot_ValidateError(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"),
		[]byte("[[remotes.sources]]\nname = \"oops\"\nurl = \"\"\n"), 0o600))

	_, err := loadSnapshot(dir)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "url must be non-empty")
	}
}

// TestLoadSnapshot_Valid happy path: returns a snapshot whose raw bytes
// equal what was on disk and whose typed view is populated.
func TestLoadSnapshot_Valid(t *testing.T) {
	dir := slttestlib.TempDir(t)
	original := []byte("[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n")
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), original, 0o600))

	snap, err := loadSnapshot(dir)
	if assert.NoError(t, err) {
		assert.Equal(t, original, snap.raw)
		assert.Equal(t, filepath.Join(dir, "settings.toml"), snap.path)
		if assert.NotNil(t, snap.s) {
			assert.Equal(t, []ManifestRemote{{Name: "AR", URL: "https://ar.example.com/"}}, snap.s.Remotes.Sources)
		}
		assert.True(t, snap.md.IsDefined("remotes", "sources"))
	}
}

// TestReplaceEmptyArraySentinel_RejectsMalformedHeader documents that the
// public-internal wrapper surfaces arraySectionTableKey errors when a
// caller passes a header that lacks the required "<parent>.<key>" shape.
func TestReplaceEmptyArraySentinel_RejectsMalformedHeader(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"),
		[]byte("[remotes]\nsources = []\n"), 0o600))

	err := replaceEmptyArraySentinel(dir, "sources", remoteEntryTemplate)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "must include a parent table and key")
	}
}

// TestEnsureEmptyArraySentinel_RejectsMalformedHeader mirrors the
// replace-side guard.
func TestEnsureEmptyArraySentinel_RejectsMalformedHeader(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"),
		[]byte("[remotes]\n# nothing\n"), 0o600))

	err := ensureEmptyArraySentinel(dir, "sources")
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "must include a parent table and key")
	}
}

// TestAppendBlock_Missing returns ErrMissing on a fresh dir so callers
// know to EnsureDefaults first rather than silently creating a malformed
// file.
func TestAppendBlock_Missing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	err := appendBlock(dir, "[[remotes.sources]]\nname=\"X\"\nurl=\"https://x.example.com/\"\n")
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestAppendBlock_EmptyDir rejects programmer error before touching the
// filesystem.
func TestAppendBlock_EmptyDir(t *testing.T) {
	err := appendBlock("", "[[remotes.sources]]\nname=\"X\"\nurl=\"https://x.example.com/\"\n")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sltDir is empty")
}

// TestAppendBlock_PreservesExistingBytes is the headline guarantee of
// AppendBlock: every byte in the file before the call is a byte-prefix of
// the file after the call.
func TestAppendBlock_PreservesExistingBytes(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# my custom header\n\n" +
		"[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	block := "[[remotes.sources]]\nname = \"new\"\nurl = \"https://new.example.com/\"\n"
	assert.NoError(t, appendBlock(dir, block))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.True(t, strings.HasPrefix(gotStr, string(original)),
		"AppendBlock must preserve original bytes as a prefix; got=%q", gotStr)
	assert.Contains(t, gotStr, `name = "new"`)
}

// TestAppendBlock_ValidatesAndAborts ensures a candidate that would fail
// validation never lands on disk. We trigger the unknown-key path by
// appending a block with a non-schema key.
func TestAppendBlock_ValidatesAndAborts(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	bad := "[[remotes.sources]]\nname = \"x\"\nurl = \"https://x.example.com/\"\nfoo = 1\n"
	err := appendBlock(dir, bad)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "unknown key")
	}

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got, "file must be untouched when validation fails")

	// And no leftover .tmp files in the directory.
	entries, err := os.ReadDir(dir)
	assert.NoError(t, err)
	for _, e := range entries {
		assert.False(t, strings.Contains(e.Name(), ".tmp."), "leftover tmp file: %s", e.Name())
	}
}

// TestAppendBlock_PreservesExistingFileMode guards against settings
// mutations loosening permissions on a user-owned settings.toml.
func TestAppendBlock_PreservesExistingFileMode(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, appendBlock(dir, "[[remotes.sources]]\nname=\"X\"\nurl=\"https://x.example.com/\"\n"))

	info, err := os.Stat(settingsPath)
	assert.NoError(t, err)
	if runtime.GOOS == "windows" {
		assert.Equal(t, os.FileMode(0o666), info.Mode().Perm())
	} else {
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}
}

// TestAppendBlock_RejectsMultilineString verifies the defensive guard.
// The byte scanner cannot reliably traverse multi-line strings, so the
// helper refuses rather than risk corruption.
func TestAppendBlock_RejectsMultilineString(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	// Note: this file is technically not valid against today's schema —
	// appendBlock checks the multiline guard BEFORE parsing, so we still
	// observe ErrUnsupported.
	assert.NoError(t, os.WriteFile(settingsPath, []byte("description = \"\"\"x\"\"\"\n"), 0o600))

	err := appendBlock(dir, "[[remotes.sources]]\nname=\"x\"\nurl=\"https://x.example.com/\"\n")
	assert.True(t, errors.Is(err, ErrUnsupported), "got %v", err)
}

// TestArraySectionDescriptorValidation documents the required descriptor
// fields for section authors adding a new array-of-tables setting.
func TestArraySectionDescriptorValidation(t *testing.T) {
	tests := []struct {
		name string
		sec  ArraySection[ManifestRemote]
		want string
	}{
		{
			name: "missing header",
			sec: ArraySection[ManifestRemote]{
				Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
				Key:    func(r ManifestRemote) string { return r.Name },
				Render: func(r ManifestRemote) string { return remoteEntryTemplate },
			},
			want: "header is empty",
		},
		{
			name: "missing load",
			sec: ArraySection[ManifestRemote]{
				Header: "remotes.sources",
				Key:    func(r ManifestRemote) string { return r.Name },
				Render: func(r ManifestRemote) string { return remoteEntryTemplate },
			},
			want: "Load is nil",
		},
		{
			name: "header missing parent table",
			sec: ArraySection[ManifestRemote]{
				Header: "sources",
				Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
				Key:    func(r ManifestRemote) string { return r.Name },
				Render: func(r ManifestRemote) string { return remoteEntryTemplate },
			},
			want: "must include a parent table and key",
		},
		{
			name: "missing key",
			sec: ArraySection[ManifestRemote]{
				Header: "remotes.sources",
				Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
				Render: func(r ManifestRemote) string { return remoteEntryTemplate },
			},
			want: "Key is nil",
		},
		{
			name: "missing render",
			sec: ArraySection[ManifestRemote]{
				Header: "remotes.sources",
				Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
				Key:    func(r ManifestRemote) string { return r.Name },
			},
			want: "Render is nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateArraySectionDescriptor(tt.sec)
			if assert.Error(t, err) {
				assert.Contains(t, err.Error(), tt.want)
			}
		})
	}
}

// TestRegisterArraySection_PanicsOnInvalidDescriptor verifies the
// init-time fail-loud contract: a malformed ArraySection produces a panic
// at registration so the bug surfaces at startup, not at first SetX call.
func TestRegisterArraySection_PanicsOnInvalidDescriptor(t *testing.T) {
	saved := sectionRegistry
	t.Cleanup(func() { sectionRegistry = saved })

	assert.PanicsWithValue(t,
		"settings.RegisterArraySection: array section header is empty",
		func() {
			RegisterArraySection(ArraySection[ManifestRemote]{
				// Header omitted on purpose.
				Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
				Key:    func(r ManifestRemote) string { return r.Name },
				Render: func(r ManifestRemote) string { return remoteEntryTemplate },
			}, ArraySectionOpts{BootstrapTemplate: "x\n"})
		})
}

// TestRegisterArraySection_RegistersDerivedDefaults verifies the helper
// registers a SectionDefaults whose Name and IsAbsent are derived from
// sec.Header (so section authors do not pass them by hand).
func TestRegisterArraySection_RegistersDerivedDefaults(t *testing.T) {
	saved := sectionRegistry
	t.Cleanup(func() { sectionRegistry = saved })
	sectionRegistry = nil

	const tmpl = "# fake bootstrap\n"
	RegisterArraySection(ArraySection[ManifestRemote]{
		Header: "remotes.sources",
		Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
		Key:    func(r ManifestRemote) string { return r.Name },
		Render: func(r ManifestRemote) string { return remoteEntryTemplate },
	}, ArraySectionOpts{BootstrapTemplate: tmpl})

	if assert.Len(t, sectionRegistry, 1) {
		got := sectionRegistry[0]
		assert.Equal(t, "remotes", got.Name, "Name must be derived from Header's parent")
		assert.Equal(t, tmpl, got.BootstrapTemplate)
		if assert.NotNil(t, got.IsAbsent) {
			// File never declared `remotes.sources` → IsAbsent.
			dir := slttestlib.TempDir(t)
			path := filepath.Join(dir, "settings.toml")
			assert.NoError(t, os.WriteFile(path, []byte("# empty\n"), 0o600))
			md, _, err := readWithMetadata(dir)
			assert.NoError(t, err)
			assert.True(t, got.IsAbsent(md), "absent file → IsAbsent true")

			// File declares `[remotes]` `sources = []` → defined-but-empty;
			// IsAbsent must report false so EnsureDefaults leaves it alone.
			assert.NoError(t, os.WriteFile(path, []byte("[remotes]\nsources = []\n"), 0o600))
			md, _, err = readWithMetadata(dir)
			assert.NoError(t, err)
			assert.False(t, got.IsAbsent(md), "explicit empty section → IsAbsent false")
		}
	}
}

// TestSetArraySection_ValidationErrorReturnsBeforeIO verifies the descriptor
// can reject caller input before reading settings.toml.
func TestSetArraySection_ValidationErrorReturnsBeforeIO(t *testing.T) {
	err := setArraySection(slttestlib.TempDir(t), ArraySection[ManifestRemote]{
		Header:        "remotes.sources",
		Load:          func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
		Key:           func(r ManifestRemote) string { return r.Name },
		Render:        func(r ManifestRemote) string { return remoteEntryTemplate },
		ValidateEntry: func(ManifestRemote) error { return assert.AnError },
	}, ManifestRemote{Name: "x", URL: "https://x/"})

	assert.ErrorIs(t, err, assert.AnError)
}

// TestSetArraySection_ExplicitEmptyUsesGenericSentinel verifies an array
// descriptor can replace `[parent] key = []` without section-local byte logic.
func TestSetArraySection_ExplicitEmptyUsesGenericSentinel(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), []byte("[remotes]\nsources = []\n"), 0o600))

	err := setArraySection(dir, ArraySection[ManifestRemote]{
		Header: "remotes.sources",
		Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
		Key:    func(r ManifestRemote) string { return r.Name },
		Render: func(r ManifestRemote) string {
			return fmt.Sprintf(remoteEntryTemplate, r.Name, r.URL)
		},
	}, ManifestRemote{Name: "x", URL: "https://x/"})

	assert.NoError(t, err)
	got, readErr := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, readErr)
	assert.Contains(t, string(got), `name = "x"`)
	assert.NotContains(t, string(got), "sources = []")
}

// TestRemoveArraySection_LastEntryUsesGenericSentinel verifies the generic
// remove helper leaves a `[parent] key = []` sentinel after the last entry.
func TestRemoveArraySection_LastEntryUsesGenericSentinel(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"),
		[]byte("[[remotes.sources]]\nname=\"x\"\nurl=\"https://x/\"\n"), 0o600))

	err := removeArraySection(dir, "x", ArraySection[ManifestRemote]{
		Header: "remotes.sources",
		Load:   func(s *SettingsToml) []ManifestRemote { return s.Remotes.Sources },
		Key:    func(r ManifestRemote) string { return r.Name },
		Render: func(r ManifestRemote) string {
			return fmt.Sprintf(remoteEntryTemplate, r.Name, r.URL)
		},
	})

	assert.NoError(t, err)
	got, readErr := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, readErr)
	assert.Contains(t, string(got), "[remotes]")
	assert.Contains(t, string(got), "sources = []")
}

// TestReplaceEmptyArraySentinel_Missing documents the internal helper's
// missing-file behavior for the SetX empty-sentinel path.
func TestReplaceEmptyArraySentinel_Missing(t *testing.T) {
	err := replaceEmptyArraySentinel(slttestlib.TempDir(t), "remotes.sources", remoteEntryTemplate)
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestReplaceEmptyArraySentinel_RejectsMultilineString mirrors the public
// mutation guard in the empty-sentinel path.
func TestReplaceEmptyArraySentinel_RejectsMultilineString(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), []byte("description = \"\"\"x\"\"\"\n"), 0o600))

	err := replaceEmptyArraySentinel(dir, "remotes.sources", remoteEntryTemplate)
	assert.True(t, errors.Is(err, ErrUnsupported), "got %v", err)
}

// TestEnsureEmptyArraySentinel_Missing documents the helper's missing-file
// behavior for the last-remove path.
func TestEnsureEmptyArraySentinel_Missing(t *testing.T) {
	err := ensureEmptyArraySentinel(slttestlib.TempDir(t), "remotes.sources")
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestEnsureEmptyArraySentinel_RejectsMultilineString mirrors the scanner
// guard in the last-remove path.
func TestEnsureEmptyArraySentinel_RejectsMultilineString(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), []byte("description = \"\"\"x\"\"\"\n"), 0o600))

	err := ensureEmptyArraySentinel(dir, "remotes.sources")
	assert.True(t, errors.Is(err, ErrUnsupported), "got %v", err)
}

// TestEnsureEmptyArraySentinel_NoOpWhenAlreadyDefined verifies the early
// return used after RemoveX when the array is already explicitly defined.
func TestEnsureEmptyArraySentinel_NoOpWhenAlreadyDefined(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[remotes]\nsources = []\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, ensureEmptyArraySentinel(dir, "remotes.sources"))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got)
}

// TestAppendBlock_EmptyBlockDocumentsSpacing locks in the helper's simple
// newline behavior for the degenerate empty-fragment case. Section helpers
// do not normally pass empty blocks, but keeping this explicit makes the
// primitive's contract unambiguous.
func TestAppendBlock_EmptyBlockDocumentsSpacing(t *testing.T) {
	got := buildAppended([]byte("a = 1"), "")
	assert.Equal(t, []byte("a = 1\n\n\n"), got)
}

// TestValidateBytes_ParseError covers the mutation gate used before every
// write: syntactically invalid TOML is rejected before it can land on disk.
func TestValidateBytes_ParseError(t *testing.T) {
	err := validateBytes([]byte("not = valid = toml"), "settings.toml")
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "parse error")
	}
}

// TestAtomicWrite_CreatesParentAndUsesDefaultMode covers first-create
// semantics: parent directories are created and new files default to 0644.
func TestAtomicWrite_CreatesParentAndUsesDefaultMode(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "nested", "settings.toml")

	assert.NoError(t, atomicWrite(path, []byte("[remotes]\nsources = []\n")))

	got, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, "[remotes]\nsources = []\n", string(got))
	info, err := os.Stat(path)
	assert.NoError(t, err)
	if runtime.GOOS == "windows" {
		assert.Equal(t, os.FileMode(0o666), info.Mode().Perm())
	} else {
		assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())
	}
}

// TestAtomicWrite_EnsureDirError uses a regular file where a parent
// directory is expected, covering the early directory-creation failure.
func TestAtomicWrite_EnsureDirError(t *testing.T) {
	root := slttestlib.TempDir(t)
	parentFile := filepath.Join(root, "not-a-dir")
	assert.NoError(t, os.WriteFile(parentFile, []byte("x"), 0o600))

	err := atomicWrite(filepath.Join(parentFile, "settings.toml"), []byte("x"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ensure")
}

// TestAtomicWrite_RenameErrorDirectoryTarget covers the final rename error
// branch without depending on permissions: replacing an existing directory
// with a regular temp file fails on supported platforms.
func TestAtomicWrite_RenameErrorDirectoryTarget(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "settings.toml")
	assert.NoError(t, os.Mkdir(path, 0o755))

	err := atomicWrite(path, []byte("x"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "rename")
}

// TestDeleteArrayOfTablesEntries_RemovesMatchingByteRange verifies the
// surgical-delete behavior: only the matching block is removed; comments
// and other entries around it are byte-preserved.
func TestDeleteArrayOfTablesEntries_RemovesMatchingByteRange(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# header comment that must survive\n\n" +
		"[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"third\"\nurl = \"https://third.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	err := deleteArrayOfTablesEntries(dir, "remotes.sources",
		func(i int, s *SettingsToml) bool {
			return s.Remotes.Sources[i].Name == "GA"
		})
	assert.NoError(t, err)

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "# header comment that must survive")
	assert.Contains(t, gotStr, `name = "AR"`)
	assert.Contains(t, gotStr, `name = "third"`)
	assert.NotContains(t, gotStr, `name = "GA"`)
	assert.NotContains(t, gotStr, "https://ga.example.com/")
}

// TestDeleteArrayOfTablesEntries_NoMatch returns ErrNotFound so callers
// can decide whether "remove if present" is acceptable.
func TestDeleteArrayOfTablesEntries_NoMatch(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	err := deleteArrayOfTablesEntries(dir, "remotes.sources",
		func(i int, s *SettingsToml) bool {
			return s.Remotes.Sources[i].Name == "does-not-exist"
		})
	assert.True(t, errors.Is(err, ErrNotFound), "got %v", err)

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got, "file must be untouched on no-match")
}

// TestDeleteArrayOfTablesEntries_NoEntriesAtAll: the array-of-tables has
// no entries (or its parent header was never written). The helper still
// returns ErrNotFound rather than silently succeeding.
func TestDeleteArrayOfTablesEntries_NoEntriesAtAll(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[remotes]\nsources = []\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	err := deleteArrayOfTablesEntries(dir, "remotes.sources",
		func(i int, s *SettingsToml) bool { return true })
	assert.True(t, errors.Is(err, ErrNotFound), "got %v", err)
}

// TestDeleteArrayOfTablesEntries_Missing returns ErrMissing on a fresh
// dir.
func TestDeleteArrayOfTablesEntries_Missing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	err := deleteArrayOfTablesEntries(dir, "remotes.sources",
		func(i int, s *SettingsToml) bool { return true })
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestDeleteArrayOfTablesEntries_EmptyDir rejects programmer error before
// the helper reads from disk.
func TestDeleteArrayOfTablesEntries_EmptyDir(t *testing.T) {
	err := deleteArrayOfTablesEntries("", "remotes.sources",
		func(i int, s *SettingsToml) bool { return true })
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sltDir is empty")
}

// TestDeleteArrayOfTablesEntries_RejectsNilMatch verifies programmer-error
// handling before the helper reads the file.
func TestDeleteArrayOfTablesEntries_RejectsNilMatch(t *testing.T) {
	err := deleteArrayOfTablesEntries(slttestlib.TempDir(t), "remotes.sources", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "match is nil")
}

// TestDeleteArrayOfTablesEntries_ParseError leaves malformed settings files
// untouched and returns the parse error rather than attempting byte edits.
func TestDeleteArrayOfTablesEntries_ParseError(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("not = valid = toml")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	err := deleteArrayOfTablesEntries(dir, "remotes.sources",
		func(i int, s *SettingsToml) bool { return true })
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "parse error")
	}
	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got)
}

// TestDeleteArrayOfTablesEntries_RejectsMultilineString mirrors appendBlock:
// the line scanner refuses files it cannot safely traverse.
func TestDeleteArrayOfTablesEntries_RejectsMultilineString(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	assert.NoError(t, os.WriteFile(settingsPath, []byte("description = \"\"\"x\"\"\"\n"), 0o600))

	err := deleteArrayOfTablesEntries(dir, "remotes.sources",
		func(i int, s *SettingsToml) bool { return true })
	assert.True(t, errors.Is(err, ErrUnsupported), "got %v", err)
}

// TestDeleteArrayOfTablesEntries_RemovesAllMatches: when multiple entries
// satisfy the predicate (same name appearing twice), all are removed in a
// single atomic write.
func TestDeleteArrayOfTablesEntries_RemovesAllMatches(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("" +
		"[[remotes.sources]]\nname = \"dup\"\nurl = \"https://a.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"keep\"\nurl = \"https://k.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"dup\"\nurl = \"https://b.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, deleteArrayOfTablesEntries(dir, "remotes.sources",
		func(i int, s *SettingsToml) bool {
			return s.Remotes.Sources[i].Name == "dup"
		}))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.NotContains(t, gotStr, `name = "dup"`)
	assert.Contains(t, gotStr, `name = "keep"`)
	// And the result must Read cleanly with exactly one remaining entry.
	s, err := Read(dir)
	assert.NoError(t, err)
	if assert.NotNil(t, s) {
		assert.Equal(t, []ManifestRemote{{Name: "keep", URL: "https://k.example.com/"}}, s.Remotes.Sources)
	}
}

// TestUpsertArrayOfTablesEntry_RejectsNilMatch verifies the same
// programmer-error guard on the upsert primitive used by SetRemote.
func TestUpsertArrayOfTablesEntry_RejectsNilMatch(t *testing.T) {
	err := upsertArrayOfTablesEntry(slttestlib.TempDir(t), "remotes.sources", "", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "match is nil")
}

// TestUpsertArrayOfTablesEntry_EmptyDir rejects programmer error before
// reading from disk.
func TestUpsertArrayOfTablesEntry_EmptyDir(t *testing.T) {
	err := upsertArrayOfTablesEntry("", "remotes.sources", "", func(i int, s *SettingsToml) bool { return true })
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sltDir is empty")
}

// TestUpsertArrayOfTablesEntry_Missing returns ErrMissing if the caller
// skipped EnsureDefaults.
func TestUpsertArrayOfTablesEntry_Missing(t *testing.T) {
	err := upsertArrayOfTablesEntry(slttestlib.TempDir(t), "remotes.sources",
		"[[remotes.sources]]\nname=\"x\"\nurl=\"https://x/\"\n",
		func(i int, s *SettingsToml) bool { return false })
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestUpsertArrayOfTablesEntry_ParseError verifies the helper refuses to
// mutate a malformed file before it tries to identify matching entries.
func TestUpsertArrayOfTablesEntry_ParseError(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("not = valid = toml")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	err := upsertArrayOfTablesEntry(dir, "remotes.sources",
		"[[remotes.sources]]\nname=\"x\"\nurl=\"https://x/\"\n",
		func(i int, s *SettingsToml) bool { return true })
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "parse error")
	}
	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, original, got)
}

// TestUpsertArrayOfTablesEntry_RejectsMultilineString verifies the scanner
// guard on the upsert primitive.
func TestUpsertArrayOfTablesEntry_RejectsMultilineString(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	assert.NoError(t, os.WriteFile(settingsPath, []byte("description = \"\"\"x\"\"\"\n"), 0o600))

	err := upsertArrayOfTablesEntry(dir, "remotes.sources",
		"[[remotes.sources]]\nname=\"x\"\nurl=\"https://x/\"\n",
		func(i int, s *SettingsToml) bool { return false })
	assert.True(t, errors.Is(err, ErrUnsupported), "got %v", err)
}
