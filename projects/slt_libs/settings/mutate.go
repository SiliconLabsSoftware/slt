/*******************************************************************************
 * @file
 * @brief Targeted updates to TOML arrays of tables while preserving surrounding settings.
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

// Package settings — comment-preserving mutation primitives.
//
// This file provides the layered API that section files (e.g.
// section_remotes.go) build typed, section-specific Set/Remove helpers on.
// The design rule is simple: NEVER round-trip through toml.NewEncoder —
// that would silently destroy user comments file-wide. Instead, every
// mutation is a precisely-targeted byte edit on a snapshot taken once per
// call.
//
// # Layers
//
// Public to section authors (consume a descriptor):
//   - ArraySection[T] — describes one array-of-tables section.
//   - loadArraySection / setArraySection / removeArraySection — the typed
//     entry points wrappers like LoadRemotes / SetRemote / RemoveRemote
//     delegate to.
//
// Internal byte-level primitives (called by the generic helpers):
//   - appendBlock — append a verbatim TOML fragment to the file.
//   - upsertArrayOfTablesEntry — set/replace an [[<header>]] entry by
//     typed predicate, collapsing duplicates.
//   - deleteArrayOfTablesEntries — byte-delete every [[<header>]] block
//     whose parsed entry matches a typed predicate.
//   - replaceEmptyArraySentinel / ensureEmptyArraySentinel — maintain the
//     `[parent] key = []` "I want zero entries" marker derived from the
//     descriptor's Header.
//
// Every entry point shares the same four guarantees:
//   - Refuses to operate when settings.toml is missing (returns
//     ErrMissing; callers must EnsureDefaults first).
//   - Refuses to operate when the file contains TOML multi-line strings
//     ("""/'''), since the line-based scanner cannot safely traverse them.
//     Today's SettingsToml schema has no such fields, so this is purely
//     defensive.
//   - Validates the candidate result by parsing it in memory through the
//     same `validate` pipeline as Read; if validation fails the on-disk
//     file is never modified.
//   - Persists atomically (tmp file + rename) and preserves the existing
//     file's mode, so partial writes cannot leave settings.toml in a
//     broken state.
//
// Snapshot model: each mutation reads the file once into a fileSnapshot
// (raw bytes + parsed metadata + typed struct, all validated). Helpers
// then operate on snap.raw rather than reopening the file, so a single
// SetRemote / RemoveRemote does at most one read and one write.
package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// ErrNotFound is returned by mutation helpers when the requested target
// (e.g. an entry matching a predicate) does not exist in settings.toml.
// Callers may branch on errors.Is(err, settings.ErrNotFound) to make
// "remove if present" idempotent.
var ErrNotFound = errors.New("settings: entry not found")

// ErrUnsupported is returned by mutation helpers when settings.toml uses a
// TOML feature the byte-level scanner cannot safely traverse. The
// canonical example is multi-line strings; the file is left untouched.
var ErrUnsupported = errors.New("settings: file uses an unsupported TOML feature")

// ArraySection describes an array-of-tables settings section whose entries
// are keyed by a section-local identifier. Section files provide one
// descriptor and then expose tiny typed wrappers (LoadX / SetX / RemoveX)
// around loadArraySection, setArraySection, and removeArraySection.
//
// The descriptor owns section meaning (how to load entries, how to derive a
// key, how to render a TOML block, and how to represent "explicitly empty").
// The generic helpers own mutation mechanics (preserve comments, validate
// before writing, collapse duplicates, atomic writes).
type ArraySection[T any] struct {
	// Header is the array-of-tables header without brackets, in the form
	// "<parent>.<key>" (e.g. "remotes.sources" for [[remotes.sources]]).
	// Header is the single source of truth for the section's identity:
	// the empty-sentinel helpers derive `[parent] key = []` from it,
	// RegisterArraySection derives Name and IsAbsent from it, and
	// setArraySection's "user opted into zero entries" check is
	// md.IsDefined(parent, key) && len(Load(s)) == 0. A single-segment
	// header is rejected by validateArraySectionDescriptor.
	Header string

	// Load returns the section's entries from the parsed SettingsToml.
	Load func(*SettingsToml) []T

	// Key returns the section-local identity for an entry.
	Key func(T) string

	// Render returns a complete [[Header]] TOML block for one entry.
	Render func(T) string

	// ValidateEntry checks caller input before any file I/O or mutation.
	ValidateEntry func(T) error
}

// ArraySectionOpts is what RegisterArraySection asks of section authors
// beyond the descriptor itself: the bootstrap fragment written on first
// run and (optionally) a section-local validator. Everything else
// (registry name, "is the section absent?" predicate, header well-
// formedness) is derived from sec.Header.
type ArraySectionOpts struct {
	// BootstrapTemplate is written verbatim under the section's parent
	// table when settings.toml is created or the section is appended to
	// an existing file. It must include the parent table header and
	// whatever default-comment block the section wants users to see.
	BootstrapTemplate string

	// Validate is the section-local invariants check called by the
	// package's validate pipeline. Optional — pass nil if the section's
	// Go struct tags already capture every constraint.
	Validate func(s *SettingsToml, path string) error
}

// RegisterArraySection wires an ArraySection[T] descriptor into the
// SectionDefaults registry. Its job is to remove the boilerplate from
// each section's init():
//
//   - Name and IsAbsent are derived from sec.Header — the "<parent>.<key>"
//     contract is the single source of truth, so authors do not pass
//     "remotes" or md.IsDefined(...) by hand.
//   - validateArraySectionDescriptor runs at registration time and a
//     malformed descriptor panics here, not at first SetX/RemoveX call.
//     Section descriptors are package-level values, so an init-time
//     panic surfaces the bug at startup of any binary that imports this
//     package.
//
// Section files therefore reduce to:
//
//	var mySection = ArraySection[MyItem]{ Header: "my.items", ... }
//
//	func init() {
//	    RegisterArraySection(mySection, ArraySectionOpts{
//	        BootstrapTemplate: mySectionBootstrap,
//	        Validate:          validateMySection,
//	    })
//	}
func RegisterArraySection[T any](sec ArraySection[T], opts ArraySectionOpts) {
	if err := validateArraySectionDescriptor(sec); err != nil {
		panic(fmt.Sprintf("settings.RegisterArraySection: %v", err))
	}
	parent, _, _ := arraySectionTableKey(sec.Header) // already validated
	headerSegs := strings.Split(sec.Header, ".")
	RegisterSection(SectionDefaults{
		Name: parent,
		Validate: func(_ toml.MetaData, s *SettingsToml, path string) error {
			if opts.Validate == nil {
				return nil
			}
			return opts.Validate(s, path)
		},
		// "Absent" means the section's array key was never declared
		// in the on-disk file. A user who writes the empty-sentinel
		//   [<parent>]
		//   <key> = []
		// has declared the key (defined-but-empty), so EnsureDefaults
		// will leave the file alone — that is the canonical way to
		// opt into "no entries".
		IsAbsent:          func(md toml.MetaData) bool { return !md.IsDefined(headerSegs...) },
		BootstrapTemplate: opts.BootstrapTemplate,
	})
}

// fileSnapshot is the validated on-disk view of settings.toml that mutation
// helpers operate on. It is taken once per call (see loadSnapshot) so a
// single SetX / RemoveX call results in at most one read and one write —
// the helper layer never reopens the file mid-call.
type fileSnapshot struct {
	path string
	raw  []byte
	md   toml.MetaData
	s    *SettingsToml
}

// loadSnapshot reads <sltDir>/settings.toml, applies the multi-line guard,
// parses, and validates. Mutation helpers consume this snapshot and never
// re-open the file mid-call.
//
// Errors:
//   - sltDir == "" → programmer error.
//   - File missing → ErrMissing.
//   - File contains multi-line strings → ErrUnsupported.
//   - Parse error / validation error → wrapped descriptive error.
func loadSnapshot(sltDir string) (fileSnapshot, error) {
	if sltDir == "" {
		return fileSnapshot{}, fmt.Errorf("loadSnapshot: sltDir is empty")
	}
	path := Path(sltDir)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fileSnapshot{}, ErrMissing
		}
		return fileSnapshot{}, fmt.Errorf("loadSnapshot: read %s: %w", path, err)
	}
	if containsMultilineString(raw) {
		return fileSnapshot{}, fmt.Errorf("%w: multi-line strings present in %s", ErrUnsupported, path)
	}
	var s SettingsToml
	md, err := toml.Decode(string(raw), &s)
	if err != nil {
		return fileSnapshot{}, fmt.Errorf("%s parse error: %w", path, err)
	}
	if err := validate(md, &s, path); err != nil {
		return fileSnapshot{}, err
	}
	return fileSnapshot{path: path, raw: raw, md: md, s: &s}, nil
}

func loadArraySection[T any](sltDir string, sec ArraySection[T]) ([]T, error) {
	s, err := Read(sltDir)
	if err != nil {
		return nil, err
	}
	return sec.Load(s), nil
}

// setArraySection adds or replaces the entry whose Key matches in the
// section described by sec, preserving every byte outside the matched
// block. Duplicate matches are collapsed so the section's "Key is
// identity" invariant is restored even after manual edits.
//
// Comment-preservation contract: comments and formatting OUTSIDE the
// matched [[<sec.Header>]] block are byte-preserved. Comments INSIDE a
// replaced entry's own block are NOT preserved — the block is rewritten
// from sec.Render(entry) wholesale. The pure-add path (no match) only
// appends, so existing block comments stay untouched.
func setArraySection[T any](sltDir string, sec ArraySection[T], entry T) error {
	if err := validateArraySectionDescriptor(sec); err != nil {
		return err
	}
	if sec.ValidateEntry != nil {
		if err := sec.ValidateEntry(entry); err != nil {
			return err
		}
	}
	snap, err := loadSnapshot(sltDir)
	if err != nil {
		return err
	}
	block := sec.Render(entry)

	var candidate []byte
	if isExplicitlyEmptyArraySection(sec, snap.md, snap.s) {
		// Header is already validated by validateArraySectionDescriptor,
		// so the error path here is unreachable in section-API flows.
		candidate, err = replaceEmptyArraySentinelOnBytes(snap.raw, sec.Header, block)
		if err != nil {
			return err
		}
	} else {
		key := sec.Key(entry)
		candidate = upsertArrayOfTablesEntryOnBytes(snap, sec.Header, block,
			func(i int, s *SettingsToml) bool {
				entries := sec.Load(s)
				return i < len(entries) && sec.Key(entries[i]) == key
			})
	}
	return commitCandidate(snap, candidate)
}

// isExplicitlyEmptyArraySection reports whether the parsed file has
// declared the section's array key with zero entries (e.g.
// `[remotes] sources = []`). This is the "user opted into zero entries"
// signal that setArraySection treats specially: instead of appending a
// new [[<header>]] block (which would conflict with the empty-array
// declaration in TOML), it replaces the sentinel line.
//
// Derived purely from sec.Header and sec.Load — section authors used to
// write this predicate by hand; today it is a property of the descriptor.
func isExplicitlyEmptyArraySection[T any](sec ArraySection[T], md toml.MetaData, s *SettingsToml) bool {
	return md.IsDefined(strings.Split(sec.Header, ".")...) && len(sec.Load(s)) == 0
}

// removeArraySection deletes every entry in the section described by sec
// whose Key matches `key`. If the section becomes empty as a result, the
// explicit `[parent] key = []` sentinel is written in the same atomic
// commit so EnsureDefaults will not later re-bootstrap the section.
//
// Returns ErrNotFound if no entry matches; callers wanting an idempotent
// "remove if present" should swallow it (errors.Is(err,
// settings.ErrNotFound)).
func removeArraySection[T any](sltDir, key string, sec ArraySection[T]) error {
	if err := validateArraySectionDescriptor(sec); err != nil {
		return err
	}
	snap, err := loadSnapshot(sltDir)
	if err != nil {
		return err
	}
	originalCount := len(sec.Load(snap.s))

	candidate, deleted, err := deleteArrayOfTablesEntriesOnBytes(snap, sec.Header,
		func(i int, s *SettingsToml) bool {
			entries := sec.Load(s)
			return i < len(entries) && sec.Key(entries[i]) == key
		})
	if err != nil {
		return err
	}
	if originalCount-deleted == 0 {
		candidate, err = ensureEmptyArraySentinelOnBytes(candidate, sec.Header)
		if err != nil {
			return err
		}
	}
	return commitCandidate(snap, candidate)
}

// validateArraySectionDescriptor checks the static well-formedness of an
// ArraySection descriptor. Section authors hit these errors at startup
// rather than at first SetX/RemoveX call, since the descriptor is a
// package-level value.
func validateArraySectionDescriptor[T any](sec ArraySection[T]) error {
	switch {
	case sec.Header == "":
		return fmt.Errorf("array section header is empty")
	case sec.Load == nil:
		return fmt.Errorf("array section [[%s]] Load is nil", sec.Header)
	case sec.Key == nil:
		return fmt.Errorf("array section [[%s]] Key is nil", sec.Header)
	case sec.Render == nil:
		return fmt.Errorf("array section [[%s]] Render is nil", sec.Header)
	}
	if _, _, err := arraySectionTableKey(sec.Header); err != nil {
		return err
	}
	return nil
}

// arraySectionTableKey splits a descriptor Header ("parent.key", possibly
// nested as "a.b.key") into its parent table and final key segments. The
// empty-sentinel helpers use this to derive the `[parent] key = []` shape
// from a descriptor.
func arraySectionTableKey(header string) (string, string, error) {
	i := strings.LastIndex(header, ".")
	if i <= 0 || i == len(header)-1 {
		return "", "", fmt.Errorf("array section header %q must include a parent table and key", header)
	}
	return header[:i], header[i+1:], nil
}

// commitCandidate validates a candidate result against the same pipeline
// as Read and then writes it atomically. Mutation helpers funnel through
// this so "what hits disk" and "what would Read accept" are the same set.
func commitCandidate(snap fileSnapshot, candidate []byte) error {
	if err := validateBytes(candidate, snap.path); err != nil {
		return err
	}
	return atomicWrite(snap.path, candidate)
}

// upsertArrayOfTablesEntryOnBytes computes the candidate result of an
// upsert against snap.raw without touching the filesystem. The match
// predicate sees snap.s (already parsed and validated by loadSnapshot);
// positional [[<header>]] indexing matches scanArrayOfTablesRanges' file
// order. If no entry matches, the block is appended; if multiple entries
// match, the first is replaced and the rest are deleted.
//
// Caller contract: match must be non-nil (the public-internal wrappers
// guard this; setArraySection always passes a closure).
func upsertArrayOfTablesEntryOnBytes(snap fileSnapshot, header, block string, match func(idx int, s *SettingsToml) bool) []byte {
	ranges := scanArrayOfTablesRanges(snap.raw, header)
	var matches []int
	for i := range ranges {
		if match(i, snap.s) {
			matches = append(matches, i)
		}
	}
	if len(matches) == 0 {
		return buildAppended(snap.raw, block)
	}

	first := matches[0]
	toEdit := append([]int(nil), matches...)
	sort.Sort(sort.Reverse(sort.IntSlice(toEdit)))
	candidate := append([]byte(nil), snap.raw...)
	for _, i := range toEdit {
		r := ranges[i]
		if i == first {
			candidate = replaceRange(candidate, r[0], r[1], []byte(block))
			continue
		}
		candidate = append(candidate[:r[0]], candidate[r[1]:]...)
	}
	return candidate
}

// deleteArrayOfTablesEntriesOnBytes computes the candidate result of a
// delete against snap.raw without touching the filesystem. It returns the
// number of [[<header>]] blocks removed so callers can decide whether the
// section is now empty and a sentinel needs writing. ErrNotFound is
// returned both when the section has no entries and when no entry
// matches.
//
// Caller contract: match must be non-nil (the public-internal wrappers
// guard this; removeArraySection always passes a closure).
func deleteArrayOfTablesEntriesOnBytes(snap fileSnapshot, header string, match func(idx int, s *SettingsToml) bool) ([]byte, int, error) {
	ranges := scanArrayOfTablesRanges(snap.raw, header)
	if len(ranges) == 0 {
		return nil, 0, fmt.Errorf("%w: no [[%s]] entries in %s", ErrNotFound, header, snap.path)
	}
	var toDelete []int
	for i := range ranges {
		if match(i, snap.s) {
			toDelete = append(toDelete, i)
		}
	}
	if len(toDelete) == 0 {
		return nil, 0, fmt.Errorf("%w: no [[%s]] entry matched in %s", ErrNotFound, header, snap.path)
	}
	// Delete from highest index to lowest so byte ranges of remaining
	// targets stay valid.
	sort.Sort(sort.Reverse(sort.IntSlice(toDelete)))
	candidate := append([]byte(nil), snap.raw...)
	for _, i := range toDelete {
		r := ranges[i]
		candidate = append(candidate[:r[0]], candidate[r[1]:]...)
	}
	return candidate, len(toDelete), nil
}

// replaceEmptyArraySentinelOnBytes rewrites a `[parent] key = []` line
// (derived from header) with the given block. If the file has no such
// line — for example because the user authored `parent.key = []` as a
// dotted key — the block is appended; the subsequent validateBytes step
// will catch any TOML conflict the fallback creates.
func replaceEmptyArraySentinelOnBytes(raw []byte, header, block string) ([]byte, error) {
	table, key, err := arraySectionTableKey(header)
	if err != nil {
		return nil, err
	}
	if candidate, replaced := replaceEmptyArrayLine(raw, table, key, block); replaced {
		return candidate, nil
	}
	return buildAppended(raw, block), nil
}

// ensureEmptyArraySentinelOnBytes writes a `[parent] key = []` sentinel
// (derived from header) into raw — inserting a `key = []` line under an
// existing `[parent]` table if one exists, or appending a fresh
// `[parent] key = []\n` block at EOF otherwise. The sentinel is the
// machine-readable "user intent: zero entries" marker that EnsureDefaults
// honors instead of re-bootstrapping the section.
func ensureEmptyArraySentinelOnBytes(raw []byte, header string) ([]byte, error) {
	table, key, err := arraySectionTableKey(header)
	if err != nil {
		return nil, err
	}
	if candidate, inserted := insertEmptyArrayLine(raw, table, key); inserted {
		return candidate, nil
	}
	return buildAppended(raw, fmt.Sprintf("[%s]\n%s = []\n", table, key)), nil
}

// appendBlock appends a complete TOML fragment to <sltDir>/settings.toml,
// preserving every byte that was already there. Use this for entry-add
// operations on array-of-tables sections (e.g. add a new
// [[remotes.sources]] entry).
//
// The block must be the verbatim text the caller wants to land in the
// file, including its [[header]] line and any inline comments. appendBlock
// will:
//
//   - Ensure exactly one blank line of separation between existing
//     content and the new block (so consecutive Append calls keep the
//     file readable).
//   - Ensure the file ends with a newline.
//   - Validate the resulting file by parsing it in memory through Read's
//     pipeline. If validation fails, the on-disk file is NOT modified
//     and the validation error is returned.
//
// Returns ErrMissing if settings.toml does not exist (callers must
// EnsureDefaults first), and ErrUnsupported if the file contains
// multi-line strings.
//
// This helper is the canonical building block for SetX-style functions in
// section files. See SetRemote in section_remotes.go for the idiomatic pattern.
func appendBlock(sltDir, block string) error {
	snap, err := loadSnapshot(sltDir)
	if err != nil {
		return err
	}
	return commitCandidate(snap, buildAppended(snap.raw, block))
}

// upsertArrayOfTablesEntry adds a new [[<header>]] entry or replaces every
// existing entry matching `match` with a single canonical block. If multiple
// entries match, the first matching block is replaced and the rest are
// deleted. If none match, block is appended to EOF.
func upsertArrayOfTablesEntry(sltDir, header, block string, match func(idx int, s *SettingsToml) bool) error {
	if match == nil {
		return fmt.Errorf("upsertArrayOfTablesEntry: match is nil")
	}
	snap, err := loadSnapshot(sltDir)
	if err != nil {
		return err
	}
	return commitCandidate(snap, upsertArrayOfTablesEntryOnBytes(snap, header, block, match))
}

// deleteArrayOfTablesEntries deletes every [[<header>]] block whose
// corresponding parsed entry satisfies `match`. The match function
// receives the entry's index (position among same-header blocks in file
// order) and the parsed settings struct, and returns true to delete.
//
// Behavior:
//
//   - Returns ErrMissing if settings.toml does not exist.
//   - Returns ErrUnsupported if the file contains multi-line strings.
//   - Returns ErrNotFound if no entry matches (so callers can decide
//     whether to treat that as "no-op" or "error"; idempotent removers
//     should swallow ErrNotFound).
//   - The on-disk file is byte-preserved everywhere outside the deleted
//     blocks; comments and formatting around other entries are kept.
//   - Atomic + validated; on validation failure the file is unchanged.
func deleteArrayOfTablesEntries(sltDir, header string, match func(idx int, s *SettingsToml) bool) error {
	if match == nil {
		return fmt.Errorf("deleteArrayOfTablesEntries: match is nil")
	}
	snap, err := loadSnapshot(sltDir)
	if err != nil {
		return err
	}
	candidate, _, err := deleteArrayOfTablesEntriesOnBytes(snap, header, match)
	if err != nil {
		return err
	}
	return commitCandidate(snap, candidate)
}

// replaceEmptyArraySentinel replaces the `[parent] key = []` sentinel
// (derived from header) with the given block, atomically and with the
// usual validate-before-write gate.
func replaceEmptyArraySentinel(sltDir, header, block string) error {
	snap, err := loadSnapshot(sltDir)
	if err != nil {
		return err
	}
	candidate, err := replaceEmptyArraySentinelOnBytes(snap.raw, header, block)
	if err != nil {
		return err
	}
	return commitCandidate(snap, candidate)
}

// ensureEmptyArraySentinel writes a `[parent] key = []` sentinel into
// settings.toml unless the array key is already defined (in which case
// this is a no-op so existing user intent survives).
func ensureEmptyArraySentinel(sltDir, header string) error {
	snap, err := loadSnapshot(sltDir)
	if err != nil {
		return err
	}
	if snap.md.IsDefined(strings.Split(header, ".")...) {
		return nil
	}
	candidate, err := ensureEmptyArraySentinelOnBytes(snap.raw, header)
	if err != nil {
		return err
	}
	return commitCandidate(snap, candidate)
}

// replaceRange returns a new byte slice with data[start:end] replaced by
// replacement. It is used to in-place rewrite a single [[<header>]] block
// while keeping the rest of the file byte-identical.
func replaceRange(data []byte, start, end int, replacement []byte) []byte {
	out := make([]byte, 0, len(data)-(end-start)+len(replacement))
	out = append(out, data[:start]...)
	out = append(out, replacement...)
	out = append(out, data[end:]...)
	return out
}

// buildAppended returns existing + a separating blank line + block,
// guaranteeing the result ends in exactly one newline.
func buildAppended(existing []byte, block string) []byte {
	out := append([]byte(nil), existing...)
	if len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, '\n')
	}
	if len(out) > 0 {
		out = append(out, '\n')
	}
	out = append(out, block...)
	if len(block) == 0 || block[len(block)-1] != '\n' {
		out = append(out, '\n')
	}
	return out
}

// validateBytes runs the same parse + validate pipeline as Read against an
// in-memory candidate. Used to gate every mutation: nothing lands on disk
// unless the candidate would Read cleanly.
func validateBytes(candidate []byte, path string) error {
	var s SettingsToml
	md, err := toml.Decode(string(candidate), &s)
	if err != nil {
		return fmt.Errorf("%s parse error: %w", path, err)
	}
	return validate(md, &s, path)
}

// atomicWrite replaces path's contents with data via tmp file + rename.
// The destination directory is created if it does not exist. Existing file
// permissions are preserved; new files are created 0644.
//
// On Windows, replacing an existing file can fail with "Access is denied" when
// another handle briefly holds it (AV scan, indexer, or a concurrent reader).
// The final rename is retried for those transient sharing errors.
func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("atomicWrite: ensure %s: %w", dir, err)
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("atomicWrite: stat %s: %w", path, err)
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp.*")
	if err != nil {
		return fmt.Errorf("atomicWrite: tmp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		cleanup()
		return fmt.Errorf("atomicWrite: write tmp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("atomicWrite: close tmp: %w", err)
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		cleanup()
		return fmt.Errorf("atomicWrite: chmod tmp: %w", err)
	}
	if err := replaceFile(tmpName, path); err != nil {
		cleanup()
		return fmt.Errorf("atomicWrite: rename %s: %w", path, err)
	}
	return nil
}

const atomicReplaceAttempts = 50

func replaceFile(tmpName, path string) error {
	var err error
	for attempt := 0; attempt < atomicReplaceAttempts; attempt++ {
		err = os.Rename(tmpName, path)
		if err == nil {
			return nil
		}
		if !isTransientReplaceError(err) {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return err
}

func isTransientReplaceError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Access is denied") ||
		strings.Contains(msg, "being used by another process")
}
