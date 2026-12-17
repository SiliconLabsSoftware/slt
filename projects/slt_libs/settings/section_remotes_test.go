/*******************************************************************************
 * @file
 * @brief Tests validation and editing of manifest remote settings.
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

// Package settings unit tests — [remotes] section: registry wiring,
// LoadRemotes, and SetRemote / RemoveRemote.
//
// EnsureDefaults and the byte-level mutation primitives are exercised
// generically in settings_test.go and mutate_test.go; this file verifies
// remotes-specific behavior on top of them.
package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

// TestRemotesSection_Validate_OK accepts entries with non-empty URLs.
func TestRemotesSection_Validate_OK(t *testing.T) {
	r := RemotesSection{
		Sources: []ManifestRemote{
			{Name: "AR", URL: "https://ar.example.com/"},
			{Name: "GA", URL: "https://ga.example.com/"},
		},
	}
	assert.NoError(t, r.Validate("settings.toml"))
}

// TestRemotesSection_Validate_EmptySources is also OK — emptiness is the
// caller's policy concern (loaders use IsAbsent, accessors decide what to
// do with zero entries); Validate only enforces per-entry invariants.
func TestRemotesSection_Validate_EmptySources(t *testing.T) {
	r := RemotesSection{}
	assert.NoError(t, r.Validate("settings.toml"))
}

// TestRemotesSection_Validate_RejectsEmptyURL covers the only invariant
// owned by this section type: a [[remotes.sources]] entry must have a
// non-empty URL. The path argument is interpolated into the error so the
// loader's filename context survives.
func TestRemotesSection_Validate_RejectsEmptyURL(t *testing.T) {
	r := RemotesSection{
		Sources: []ManifestRemote{
			{Name: "AR", URL: "https://ar.example.com/"},
			{Name: "broken", URL: ""},
		},
	}
	err := r.Validate("/tmp/settings.toml")
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "/tmp/settings.toml")
		assert.Contains(t, err.Error(), "url must be non-empty")
		assert.Contains(t, err.Error(), "broken")
		assert.Contains(t, err.Error(), "#2")
	}
}

// TestLoadRemotes_Missing returns ErrMissing only when the file itself is
// missing — an explicitly-empty [[remotes.sources]] is now honored as an
// "I want zero remotes" intent and returns an empty slice with no error.
func TestLoadRemotes_Missing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	_, err := LoadRemotes(dir)
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestLoadRemotes_EmptySectionReturnsEmpty distinguishes "user blanked the
// section" (empty slice, nil error) from "file missing" (ErrMissing).
func TestLoadRemotes_EmptySectionReturnsEmpty(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), []byte("[remotes]\nsources = []\n"), 0o600))

	got, err := LoadRemotes(dir)
	assert.NoError(t, err)
	assert.Empty(t, got)
}

// TestLoadRemotes_Valid happy path: returns parsed entries in file order.
func TestLoadRemotes_Valid(t *testing.T) {
	dir := slttestlib.TempDir(t)
	content := []byte("" +
		"[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/\"\n")
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "settings.toml"), content, 0o600))

	got, err := LoadRemotes(dir)
	assert.NoError(t, err)
	assert.Equal(t, []ManifestRemote{
		{Name: "AR", URL: "https://ar.example.com/"},
		{Name: "GA", URL: "https://ga.example.com/"},
	}, got)
}

// TestRemotesSection_RegisteredAndBootstraps asserts that the registry
// has remotes wired in (via init()) so a fresh EnsureDefaults populates
// AR + GA with the canonical metadata URLs and emits the section's
// commentary header.
func TestRemotesSection_RegisteredAndBootstraps(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, EnsureDefaults(dir))

	data, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, err)
	str := string(data)

	assert.Contains(t, str, "[remotes] — manifest sources")
	assert.Contains(t, str, `name = "AR"`)
	assert.Contains(t, str, `name = "GA"`)
	assert.Contains(t, str, DefaultRemoteURLAR)
	assert.Contains(t, str, DefaultRemoteURLGA)
	arIdx := strings.Index(str, `name = "AR"`)
	gaIdx := strings.Index(str, `name = "GA"`)
	assert.True(t, arIdx >= 0 && arIdx < gaIdx, "AR must appear before GA in the bootstrap template")
}

// TestRemotesSection_AppendsOnUpgrade simulates the realistic upgrade
// scenario: a pre-existing settings.toml has some other (non-[remotes])
// content that we want byte-preserved, and EnsureDefaults appends the
// missing remotes section without re-encoding the rest of the file.
//
// We use a synthetic root-level comment (the only thing legal as an
// "other" pre-existing section without registering one) plus an unrelated
// — but valid — note. The key invariant is byte-prefix preservation.
func TestRemotesSection_AppendsOnUpgrade(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# user-authored comment that must survive an upgrade\n" +
		"# (no sections declared yet — pretend remotes did not exist in the slt that wrote this file)\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, EnsureDefaults(dir))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(got), string(original)),
		"pre-existing bytes must be a prefix of the appended result")
	assert.Contains(t, string(got), `name = "AR"`)
	assert.Contains(t, string(got), `name = "GA"`)
}

// TestSetRemote_AppendsAndPreserves verifies the canonical SetX pattern:
// the new entry lands in the file, the original bytes are byte-preserved
// as a prefix, and a follow-up Read sees the new entry in last position.
func TestSetRemote_AppendsAndPreserves(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, EnsureDefaults(dir)) // bootstraps AR + GA

	original, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, err)

	assert.NoError(t, SetRemote(dir, ManifestRemote{
		Name: "custom",
		URL:  "https://custom.example.com/m.zip",
	}))

	got, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(got), string(original)),
		"SetRemote must preserve original bytes as a prefix")
	assert.Contains(t, string(got), `name = "custom"`)
	assert.Contains(t, string(got), "https://custom.example.com/m.zip")

	// File still reads cleanly and the new entry is last.
	loaded, err := LoadRemotes(dir)
	if assert.NoError(t, err) {
		if assert.NotEmpty(t, loaded) {
			assert.Equal(t, "custom", loaded[len(loaded)-1].Name)
		}
	}
}

// TestSetRemote_ReplacesExistingByName verifies the Name-is-key contract:
// adding a remote with an existing name rewrites that entry instead of
// creating a duplicate.
func TestSetRemote_ReplacesExistingByName(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# comment before remotes\n\n" +
		"[[remotes.sources]]\nname = \"custom\"\nurl = \"https://old.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, SetRemote(dir, ManifestRemote{Name: "custom", URL: "https://new.example.com/"}))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "# comment before remotes")
	assert.Contains(t, gotStr, `name = "custom"`)
	assert.Contains(t, gotStr, "https://new.example.com/")
	assert.NotContains(t, gotStr, "https://old.example.com/")

	loaded, err := LoadRemotes(dir)
	if assert.NoError(t, err) {
		assert.Equal(t, []ManifestRemote{
			{Name: "custom", URL: "https://new.example.com/"},
			{Name: "GA", URL: "https://ga.example.com/"},
		}, loaded)
	}
}

// TestSetRemote_CollapsesDuplicateNames repairs a manually-edited file
// with duplicate keys by replacing the first matching entry and deleting
// the rest.
func TestSetRemote_CollapsesDuplicateNames(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("" +
		"[[remotes.sources]]\nname = \"dup\"\nurl = \"https://a.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"keep\"\nurl = \"https://k.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"dup\"\nurl = \"https://b.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, SetRemote(dir, ManifestRemote{Name: "dup", URL: "https://canonical.example.com/"}))

	loaded, err := LoadRemotes(dir)
	if assert.NoError(t, err) {
		assert.Equal(t, []ManifestRemote{
			{Name: "dup", URL: "https://canonical.example.com/"},
			{Name: "keep", URL: "https://k.example.com/"},
		}, loaded)
	}
}

// TestSetRemote_ReplacesEmptySentinel verifies that a user can recover
// from the explicit "no remotes" state with SetRemote.
func TestSetRemote_ReplacesEmptySentinel(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# keep this\n[remotes]\n# empty on purpose\nsources = [] # user chose none\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, SetRemote(dir, ManifestRemote{Name: "custom", URL: "https://custom.example.com/"}))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "# keep this")
	assert.Contains(t, gotStr, "# empty on purpose")
	assert.NotContains(t, gotStr, "sources = []")
	assert.Contains(t, gotStr, `name = "custom"`)
}

// TestSetRemote_ReplacesCommentedEmptySentinel verifies trailing comments on
// TOML table headers do not prevent locating `[remotes]`.
func TestSetRemote_ReplacesCommentedEmptySentinel(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# keep this\n[remotes] # table comment\n# empty on purpose\nsources = [] # user chose none\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, SetRemote(dir, ManifestRemote{Name: "custom", URL: "https://custom.example.com/"}))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "[remotes] # table comment")
	assert.Contains(t, gotStr, "# empty on purpose")
	assert.NotContains(t, gotStr, "sources = []")
	assert.Contains(t, gotStr, `name = "custom"`)
}

// TestSetRemote_EmptySentinelWithoutSourcesLineFallsBackToAppend covers a
// defensive branch: BurntSushi can report remotes.sources as defined even
// when the exact `sources = []` line is not in a [remotes] table (for
// example via dotted-key syntax). In that case SetRemote falls back to the
// normal append path and validation decides whether the candidate is legal.
func TestSetRemote_EmptySentinelWithoutSourcesLineFallsBackToAppend(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	assert.NoError(t, os.WriteFile(settingsPath, []byte("remotes.sources = []\n"), 0o600))

	err := SetRemote(dir, ManifestRemote{Name: "custom", URL: "https://custom.example.com/"})
	assert.Error(t, err)

	got, readErr := os.ReadFile(settingsPath)
	assert.NoError(t, readErr)
	assert.Equal(t, "remotes.sources = []\n", string(got), "file must be untouched when fallback candidate is invalid")
}

// TestSetRemote_RejectsEmptyURL verifies pre-write validation in the
// section helper itself; we never even open the file when the input is
// invalid.
func TestSetRemote_RejectsEmptyURL(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, EnsureDefaults(dir))

	original, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, err)

	err = SetRemote(dir, ManifestRemote{Name: "bad", URL: ""})
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "url must be non-empty")
	}
	got, err := os.ReadFile(filepath.Join(dir, "settings.toml"))
	assert.NoError(t, err)
	assert.Equal(t, original, got, "file must be untouched on bad input")
}

// TestSetRemote_RejectsEmptyName enforces the Name-is-key invariant.
func TestSetRemote_RejectsEmptyName(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, EnsureDefaults(dir))

	err := SetRemote(dir, ManifestRemote{Name: "", URL: "https://x/"})
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "name must be non-empty")
	}
}

// TestSetRemote_Missing returns ErrMissing if EnsureDefaults was never
// called — a forcing function for callers to bootstrap first.
func TestSetRemote_Missing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	err := SetRemote(dir, ManifestRemote{Name: "x", URL: "https://x/"})
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}

// TestRemoveRemote_RemovesByName: Remove("GA") drops the GA block while
// leaving AR's entry and any user comments byte-preserved.
func TestRemoveRemote_RemovesByName(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# preserve me!\n\n" +
		"[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n\n" +
		"[[remotes.sources]]\nname = \"GA\"\nurl = \"https://ga.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, RemoveRemote(dir, "GA"))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "# preserve me!")
	assert.Contains(t, gotStr, `name = "AR"`)
	assert.NotContains(t, gotStr, `name = "GA"`)

	loaded, err := LoadRemotes(dir)
	if assert.NoError(t, err) {
		assert.Equal(t, []ManifestRemote{{Name: "AR", URL: "https://ar.example.com/"}}, loaded)
	}
}

// TestRemoveRemote_LastEntryLeavesEmptySentinel prevents a later
// EnsureDefaults call from re-adding AR/GA after the user removed their
// final remote.
func TestRemoveRemote_LastEntryLeavesEmptySentinel(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("# preserve me!\n\n" +
		"[[remotes.sources]]\nname = \"only\"\nurl = \"https://only.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, RemoveRemote(dir, "only"))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "# preserve me!")
	assert.Contains(t, gotStr, "[remotes]")
	assert.Contains(t, gotStr, "sources = []")

	assert.NoError(t, EnsureDefaults(dir))
	afterDefaults, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	assert.Equal(t, got, afterDefaults, "EnsureDefaults must not re-add AR/GA after last removal")
}

// TestRemoveRemote_LastEntryInBareRemotesTableInsertsSentinel verifies the
// empty sentinel is placed inside an existing [remotes] table when one is
// already present.
func TestRemoveRemote_LastEntryInBareRemotesTableInsertsSentinel(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[remotes]\n# user comment inside remotes\n\n[[remotes.sources]]\nname = \"only\"\nurl = \"https://only.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, RemoveRemote(dir, "only"))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "[remotes]\nsources = []\n# user comment inside remotes")
	assert.NotContains(t, gotStr, "[[remotes.sources]]")
}

// TestRemoveRemote_LastEntryInCommentedRemotesTableInsertsSentinel mirrors
// the bare-table case for a legal `[remotes] # comment` table header.
func TestRemoveRemote_LastEntryInCommentedRemotesTableInsertsSentinel(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	original := []byte("[remotes] # table comment\n# user comment inside remotes\n\n[[remotes.sources]]\nname = \"only\"\nurl = \"https://only.example.com/\"\n")
	assert.NoError(t, os.WriteFile(settingsPath, original, 0o600))

	assert.NoError(t, RemoveRemote(dir, "only"))

	got, err := os.ReadFile(settingsPath)
	assert.NoError(t, err)
	gotStr := string(got)
	assert.Contains(t, gotStr, "[remotes] # table comment\nsources = []\n# user comment inside remotes")
	assert.NotContains(t, gotStr, "[[remotes.sources]]")
}

// TestRemoveRemote_RejectsMultilineString covers the remotes wrapper's
// propagation of ErrUnsupported from the byte-level scanner.
func TestRemoveRemote_RejectsMultilineString(t *testing.T) {
	dir := slttestlib.TempDir(t)
	settingsPath := filepath.Join(dir, "settings.toml")
	assert.NoError(t, os.WriteFile(settingsPath, []byte("description = \"\"\"x\"\"\"\n"), 0o600))

	err := RemoveRemote(dir, "anything")
	assert.True(t, errors.Is(err, ErrUnsupported), "got %v", err)
}

// TestRemoveRemote_NotFound: ErrNotFound surfaces so callers wanting an
// idempotent "remove if present" can swallow it.
func TestRemoveRemote_NotFound(t *testing.T) {
	dir := slttestlib.TempDir(t)
	assert.NoError(t, EnsureDefaults(dir))

	err := RemoveRemote(dir, "nope")
	assert.True(t, errors.Is(err, ErrNotFound), "got %v", err)
}

// TestRemoveRemote_Missing returns ErrMissing on a fresh dir.
func TestRemoveRemote_Missing(t *testing.T) {
	dir := slttestlib.TempDir(t)
	err := RemoveRemote(dir, "anything")
	assert.True(t, errors.Is(err, ErrMissing), "got %v", err)
}
