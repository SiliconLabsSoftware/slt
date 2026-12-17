/*******************************************************************************
 * @file
 * @brief Loading, validation, and initialization of SLT settings sections.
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

// Package settings owns the on-disk slt user settings file
// (<sltDir>/settings.toml). It exposes Read, EnsureDefaults, and typed,
// section-specific mutation helpers (e.g. SetRemote / RemoveRemote) over
// the strictly-typed SettingsToml struct, plus a section registry that lets each
// concern (remotes, etc.) plug in its own validation, absence-detection,
// and bootstrap template without touching this file.
//
// There is intentionally NO public Write API. settings.toml is a
// human-edited file with comments and formatting that round-tripping
// through toml.Encode would silently destroy. All mutations therefore go
// through EnsureDefaults (appends absent sections without re-encoding) or
// section-specific helpers that delegate to the internal byte-level
// primitives in mutate.go (entry add/remove with surgical byte edits and
// atomic + validated writes).
//
// # Adding a new array-of-tables section
//
// The 90% case: your section is an array of named entries (e.g.
// [[mysection.items]]) and you want load + bootstrap + Set/Remove
// helpers. The canonical example is section_remotes.go.
//
// 1. Add the typed schema. In SettingsToml below, add a field:
//
//	type SettingsToml struct {
//	    Remotes  RemotesSection  `toml:"remotes"`
//	    MySection MySection      `toml:"mysection"`
//	}
//
// 2. Create slt_libs/settings/section_mysection.go with the section's
//    schema, Validate method, descriptor, init(), and typed wrappers:
//
//	type MySection struct {
//	    Items []MyItem `toml:"items"`
//	}
//	func (m *MySection) Validate(path string) error { ... }
//
//	type MyItem struct {
//	    Key string `toml:"key"`
//	    Val string `toml:"val"`
//	}
//
//	const mySectionBootstrap = `# [mysection] — ...
//	[[mysection.items]]
//	key = "default"
//	val = "..."
//	`
//
//	var mySection = ArraySection[MyItem]{
//	    Header: "mysection.items", // MUST be "<parent>.<key>"
//	    Load:   func(s *SettingsToml) []MyItem { return s.MySection.Items },
//	    Key:    func(it MyItem) string { return it.Key },
//	    Render: func(it MyItem) string {
//	        return fmt.Sprintf("[[mysection.items]]\nkey = %q\nval = %q\n",
//	            it.Key, it.Val)
//	    },
//	    ValidateEntry: func(it MyItem) error { ... },
//	}
//
//	func init() {
//	    RegisterArraySection(mySection, ArraySectionOpts{
//	        BootstrapTemplate: mySectionBootstrap,
//	        Validate: func(s *SettingsToml, path string) error {
//	            return s.MySection.Validate(path)
//	        },
//	    })
//	}
//
//	func LoadMyItems(d string) ([]MyItem, error)        { return loadArraySection(d, mySection) }
//	func SetMyItem(d string, it MyItem) error           { return setArraySection(d, mySection, it) }
//	func RemoveMyItem(d, k string) error                { return removeArraySection(d, k, mySection) }
//
// That is the entire integration. RegisterArraySection derives the
// registry-level Name and IsAbsent from sec.Header (the "<parent>.<key>"
// shape is the single source of truth), validates the descriptor at
// init time, and panics on a malformed one — so mis-wired sections fail
// at startup of every binary that imports this package, not at first
// SetX call.
//
// Conventions:
//   - Header must follow `<parent>.<key>` (e.g. `mysection.items`).
//     A single-segment header is rejected at init by
//     validateArraySectionDescriptor.
//   - Mutation helpers are named after the section's own concept of
//     identity (here: Key; for remotes: Name). Section authors decide.
//   - Bare validation lives in the typed <Section>.Validate method
//     (called by the closure passed to ArraySectionOpts.Validate). The
//     generic mutators rely on the package's validate pipeline to reject
//     bad candidates before any bytes are written.
//   - Section files never touch the filesystem directly. They produce a
//     descriptor and delegate to loadArraySection / setArraySection /
//     removeArraySection, which are atomic, validated, and comment-
//     preserving.
//   - LoadX returns ErrMissing when settings.toml has not been
//     bootstrapped (callers should EnsureDefaults at startup).
//   - RemoveX returns ErrNotFound when no entry matches; callers
//     wanting "remove if present" semantics should swallow that error.
//
// # Non-array sections
//
// SettingsToml is not restricted to array-of-tables sections — a future
// section could be a singleton table or scalar group with no entry-
// level Set/Remove. Such a section bypasses ArraySection entirely and
// calls RegisterSection directly with its own Name / IsAbsent /
// BootstrapTemplate / Validate. Today every section is an array, so
// RegisterArraySection is the documented path; RegisterSection is the
// lower-level seam.
//
// The package's public API is deliberately section-agnostic: this file
// never names a specific section.
package settings

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"slt/slt_libs/logger"
)

// settingsTomlName is the canonical filename of the slt user settings file.
// The file lives at <sltDir>/settings.toml (e.g. ~/.silabs/slt/settings.toml).
const settingsTomlName = "settings.toml"

// fileHeader is written verbatim at the top of a freshly-bootstrapped
// settings.toml. Section-specific commentary lives in each section's
// BootstrapTemplate and is appended below this header on first creation.
const fileHeader = `# slt user settings — auto-generated on first run.
#
# Edit freely. slt will not overwrite a section once it has been declared
# in this file (even if you blank it out — that is interpreted as an
# explicit "I want this empty"). New sections introduced by future slt
# versions are appended below your existing content; comments and edits
# you have made elsewhere are byte-preserved.
#
# The schema is strictly typed: any key not declared in
# settings.SettingsToml is rejected at load time.
`

// ErrMissing is returned by Read when settings.toml does not exist on disk.
// Callers that want bootstrap-on-missing semantics should branch on
// errors.Is(err, settings.ErrMissing).
var ErrMissing = errors.New("settings.toml does not exist")

// SettingsToml is the strictly-typed schema for the slt user settings file
// at <sltDir>/settings.toml (e.g. ~/.silabs/slt/settings.toml).
//
// Each top-level field corresponds to one section of the file. New sections
// are added by extending this struct (and by convention, adding section-
// specific helpers in section_<name>.go files); any TOML key not declared
// here is rejected at load time so the on-disk schema stays explicit.
type SettingsToml struct {
	Remotes       RemotesSection       `toml:"remotes"`
	Installations InstallationsSection `toml:"installations"`
}

// SectionDefaults is the contract a section file fulfills via init() to
// participate in validation and EnsureDefaults. Every callback is required
// except where noted; nil callbacks are skipped.
type SectionDefaults struct {
	// Name is used only in log messages, e.g. "remotes".
	Name string

	// Validate runs section-local invariants (e.g. "remotes.sources entries
	// must have a non-empty url"). path is provided for error decoration.
	// Optional; nil means the section has no extra invariants.
	Validate func(md toml.MetaData, s *SettingsToml, path string) error

	// IsAbsent reports whether the section was never declared in the
	// loaded file. Implementations should consult toml.MetaData.IsDefined
	// (NOT struct emptiness) so that a user who deliberately blanks a
	// section is honored on subsequent runs.
	IsAbsent func(md toml.MetaData) bool

	// BootstrapTemplate is the verbatim TOML fragment (with friendly
	// comments) written into settings.toml when the section is absent. An
	// empty value marks a validation-only section whose bootstrap requires
	// runtime data. The fragment must include any leading blank line it wants
	// between itself and previous content; EnsureDefaults will not insert one.
	BootstrapTemplate string
}

// sectionRegistry holds every SectionDefaults registered at init() time.
// Iteration order matches registration order, which determines the order
// of sections in a freshly-bootstrapped file.
var sectionRegistry []SectionDefaults

// RegisterSection adds a SectionDefaults to the registry. Intended to be
// called from each section file's init() so registration is automatic at
// import time.
func RegisterSection(d SectionDefaults) {
	sectionRegistry = append(sectionRegistry, d)
}

// Path returns the canonical settings.toml path under sltDir without
// touching the filesystem.
func Path(sltDir string) string {
	return filepath.Join(sltDir, settingsTomlName)
}

// Read parses and validates <sltDir>/settings.toml and returns the fully
// populated SettingsToml.
//
//   - Returns ErrMissing when the file does not exist.
//   - Returns a descriptive error when the file is unparseable, contains
//     unknown keys, or fails a section's Validate. The on-disk file is
//     never mutated by this function.
func Read(sltDir string) (*SettingsToml, error) {
	_, s, err := readWithMetadata(sltDir)
	return s, err
}

// readWithMetadata is the internal twin of Read that also surfaces the
// toml.MetaData so EnsureDefaults can ask "was this key actually defined
// in the on-disk file?" via md.IsDefined.
func readWithMetadata(sltDir string) (toml.MetaData, *SettingsToml, error) {
	path := Path(sltDir)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return toml.MetaData{}, nil, ErrMissing
		}
		return toml.MetaData{}, nil, fmt.Errorf("read %s: %w", path, err)
	}

	var s SettingsToml
	md, err := toml.Decode(string(data), &s)
	if err != nil {
		return toml.MetaData{}, nil, fmt.Errorf("%s parse error: %w", path, err)
	}
	if err := validate(md, &s, path); err != nil {
		return toml.MetaData{}, nil, err
	}
	return md, &s, nil
}

// EnsureDefaults guarantees that every registered section with a static
// BootstrapTemplate has been declared in <sltDir>/settings.toml. A section
// with an empty template is validation-only and may use a dedicated runtime
// bootstrap API when its defaults depend on host state. Behavior:
//
//   - File missing → assemble fileHeader + every section's BootstrapTemplate
//     and write the result verbatim. First-run users get a fully-populated,
//     comment-rich settings.toml.
//   - File parses cleanly, some section absent (per IsAbsent / MetaData) →
//     append just those sections' BootstrapTemplates to the existing file
//     as raw bytes. Pre-existing content (including user comments) is
//     byte-preserved.
//   - File parses cleanly, every section declared → no-op, even if some
//     section was deliberately emptied.
//   - File fails validation/parse → log and leave the file alone so the
//     user can fix it without losing edits.
func EnsureDefaults(sltDir string) error {
	if sltDir == "" {
		return fmt.Errorf("EnsureDefaults: sltDir is empty")
	}
	if err := os.MkdirAll(sltDir, 0o755); err != nil {
		return fmt.Errorf("EnsureDefaults: ensure %s: %w", sltDir, err)
	}

	path := Path(sltDir)
	md, _, err := readWithMetadata(sltDir)
	switch {
	case errors.Is(err, ErrMissing):
		return writeBootstrap(path)
	case err == nil:
		return appendAbsentSections(path, md)
	default:
		logger.LogError("EnsureDefaults: %v (leaving file untouched so you can fix it by hand)", err)
		return nil
	}
}

// writeBootstrap creates a brand-new settings.toml from the header plus
// every registered section's BootstrapTemplate, in registration order.
func writeBootstrap(path string) error {
	var buf bytes.Buffer
	buf.WriteString(fileHeader)
	for _, sec := range sectionRegistry {
		if sec.BootstrapTemplate == "" {
			continue
		}
		buf.WriteByte('\n')
		buf.WriteString(sec.BootstrapTemplate)
	}
	data := buf.Bytes()
	if err := validateBytes(data, path); err != nil {
		return err
	}
	if err := atomicWrite(path, data); err != nil {
		return fmt.Errorf("EnsureDefaults: write %s: %w", path, err)
	}
	logger.Log("EnsureDefaults: wrote bootstrap settings.toml at %s", path)
	return nil
}

// appendAbsentSections tacks any section whose IsAbsent reports true onto
// the existing file as raw bytes — never re-encoded — so user comments and
// formatting elsewhere in the file are untouched.
func appendAbsentSections(path string, md toml.MetaData) error {
	var missing []SectionDefaults
	for _, sec := range sectionRegistry {
		if sec.BootstrapTemplate != "" && sec.IsAbsent != nil && sec.IsAbsent(md) {
			missing = append(missing, sec)
		}
	}
	if len(missing) == 0 {
		return nil
	}

	existing, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("EnsureDefaults: re-read %s: %w", path, err)
	}
	if len(existing) > 0 && existing[len(existing)-1] != '\n' {
		existing = append(existing, '\n')
	}
	for _, sec := range missing {
		existing = append(existing, '\n')
		existing = append(existing, sec.BootstrapTemplate...)
	}
	if err := validateBytes(existing, path); err != nil {
		return err
	}
	if err := atomicWrite(path, existing); err != nil {
		return fmt.Errorf("EnsureDefaults: append %s: %w", path, err)
	}
	names := make([]string, len(missing))
	for i, sec := range missing {
		names[i] = sec.Name
	}
	logger.Log("EnsureDefaults: appended missing section(s) %v to %s", names, path)
	return nil
}

// validate runs the unknown-key check (file-wide) and dispatches to every
// registered section's Validate. It deliberately names no section so that
// adding a new section is a registry-side change only.
func validate(md toml.MetaData, s *SettingsToml, path string) error {
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, len(undecoded))
		for i, k := range undecoded {
			keys[i] = k.String()
		}
		return fmt.Errorf("%s contains unknown key(s): %v (the schema is fixed; if you want a new property, add it to settings.SettingsToml)", path, keys)
	}
	for _, sec := range sectionRegistry {
		if sec.Validate == nil {
			continue
		}
		if err := sec.Validate(md, s, path); err != nil {
			return err
		}
	}
	return nil
}
