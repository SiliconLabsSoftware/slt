/*******************************************************************************
 * @file
 * @brief Validation and editing of manifest remote settings.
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

// Package settings — [remotes] section: defaults registration, typed
// accessor, and set/remove mutators. This file is the canonical example
// for new section authors: pattern your section file on this one.
//
// Pattern (followed below):
//
//   - Declare the typed schema (RemotesSection, ManifestRemote) and a
//     Validate(path string) error method that owns section-local
//     invariants. The schema field on SettingsToml in settings.go
//     (`Remotes RemotesSection \`toml:"remotes"\``) anchors the section.
//   - Declare an ArraySection[T] descriptor (here: remotesSection) that
//     teaches the generic mutation helpers how to load entries, derive a
//     key, render a TOML block, and validate caller input. The
//     "explicitly empty" sentinel and the registry's Name + IsAbsent are
//     derived from sec.Header — section authors do NOT write them.
//   - Register the section in init() via RegisterArraySection. That
//     helper validates the descriptor at init time and panics on a
//     malformed one, so wiring bugs surface at startup of every binary
//     that imports this package — not at first SetRemote call.
//   - Expose typed wrappers (LoadRemotes / SetRemote / RemoveRemote)
//     that delegate to loadArraySection / setArraySection /
//     removeArraySection. Section authors do NOT write their own file
//     I/O — they delegate.
//
// Section-local invariants are enforced by RemotesSection.Validate — this
// file hands that method to the registry as a closure via
// ArraySectionOpts.Validate.
package settings

import "fmt"

// RemotesSection models the [remotes] section of settings.toml.
type RemotesSection struct {
	Sources []ManifestRemote `toml:"sources"`
}

// Validate enforces section-local invariants on [remotes]. The path argument
// is used purely to decorate error messages with the source filename.
func (r *RemotesSection) Validate(path string) error {
	for i, src := range r.Sources {
		if src.URL == "" {
			return fmt.Errorf("%s [[remotes.sources]] entry #%d (name=%q): url must be non-empty", path, i+1, src.Name)
		}
	}
	return nil
}

// ManifestRemote is a named remote manifest source stored in settings.toml.
type ManifestRemote struct {
	Name string `toml:"name" json:"name"`
	URL  string `toml:"url"  json:"url"`
}

// Default remote names and URLs used when bootstrapping settings.toml.
//
// GA = General Availability (public manifest).
// AR = Advertised Restricted (gated manifest whose package metadata is
// public but whose archives require entitlement).
const (
	DefaultRemoteNameGA = "GA"
	DefaultRemoteNameAR = "AR"

	DefaultRemoteURLGA = "https://updates.silabs.com/studio/v6/updates/update_site/"
	DefaultRemoteURLAR = "https://updates.silabs.com/studio/v6/advertised_restricted/"
)

// remotesBootstrapTemplate is the verbatim TOML written for the [remotes]
// section on first creation, or appended on first run after slt has added
// the section in a newer version. The two %s slots receive the AR and GA
// URLs in that order.
const remotesBootstrapTemplate = `# [remotes] — manifest sources slt fetches from.
#
# Order matters: entries higher in the list win on duplicate id/version.
# Hidden-restricted (HR) remotes returned by Salesforce are injected at
# runtime directly above the "AR" entry (case-insensitive). If "AR" is
# absent, they go above "GA"; if both are absent, they are appended at the
# bottom.
#
# Each entry under [[remotes.sources]] supports exactly two keys:
#   name = "..."   short identifier; "AR" / "GA" anchor HR injection
#   url  = "..."   manifest base URL (manifest.zip is appended automatically)
# Any other key is rejected to keep the schema small and predictable.

[[remotes.sources]]
name = "AR"
url = "%s"

[[remotes.sources]]
name = "GA"
url = "%s"
`

// init wires the [remotes] section into the registry. The descriptor
// (remotesSection) is the single source of truth for header, load, key,
// render, and validate-entry; RegisterArraySection derives the registry-
// level Name and IsAbsent from sec.Header and panics on a malformed
// descriptor at init time, so any wiring bug shows up at startup of
// every binary that imports this package — not at first SetRemote.
//
// Practical consequences of the derived IsAbsent for hand-editing users:
//
//   - To opt into "no remotes": write the empty-array form
//     [remotes]
//     sources = []
//     `remotes.sources` is then defined-but-empty, IsAbsent is false,
//     and EnsureDefaults will leave the file alone forever.
//
//   - DO NOT achieve "no remotes" by deleting every [[remotes.sources]]
//     block (or by leaving only a bare [remotes] header). From the
//     file's perspective `sources` was never defined, so the next
//     EnsureDefaults call will re-append the AR/GA defaults — exactly
//     the same behavior as a fresh upgrade where remotes had not yet
//     existed.
func init() {
	RegisterArraySection(remotesSection, ArraySectionOpts{
		BootstrapTemplate: fmt.Sprintf(remotesBootstrapTemplate,
			DefaultRemoteURLAR, DefaultRemoteURLGA),
		Validate: func(s *SettingsToml, path string) error {
			return s.Remotes.Validate(path)
		},
	})
}

// LoadRemotes is a thin convenience wrapper around Read that returns just
// the [[remotes.sources]] entries.
//
//   - File missing on disk → ErrMissing.
//   - File present, section declared but empty → returns an empty slice
//     (the user has explicitly opted into "no remotes"; callers decide
//     what to do).
//   - File present with entries → returns them in file order.
func LoadRemotes(sltDir string) ([]ManifestRemote, error) {
	return loadArraySection(sltDir, remotesSection)
}

// remoteEntryTemplate is the verbatim shape of one [[remotes.sources]]
// block produced by SetRemote. It must remain a self-contained, valid
// TOML fragment.
const remoteEntryTemplate = `[[remotes.sources]]
name = %q
url = %q
`

var remotesSection = ArraySection[ManifestRemote]{
	Header: "remotes.sources",
	Load: func(s *SettingsToml) []ManifestRemote {
		return s.Remotes.Sources
	},
	Key: func(r ManifestRemote) string {
		return r.Name
	},
	Render: func(r ManifestRemote) string {
		return fmt.Sprintf(remoteEntryTemplate, r.Name, r.URL)
	},
	ValidateEntry: func(r ManifestRemote) error {
		if r.Name == "" {
			return fmt.Errorf("SetRemote: name must be non-empty")
		}
		if r.URL == "" {
			return fmt.Errorf("SetRemote: url must be non-empty")
		}
		return nil
	},
}

// SetRemote sets a [[remotes.sources]] entry by Name.
//
// Behavior:
//
//   - Name and URL must be non-empty; otherwise the function returns an
//     error and does not touch the file.
//   - If a remote with the same name already exists, it is replaced in
//     place. If duplicates already exist, the first is replaced and the
//     rest are removed, restoring the "Name is the key" invariant.
//   - If the user previously opted into no remotes via `[remotes]` /
//     `sources = []`, that sentinel is replaced by the new entry.
//   - Returns ErrMissing if settings.toml has not been bootstrapped yet
//     (call EnsureDefaults first).
//
// Comment-preservation contract:
//
//   - Comments and formatting OUTSIDE the matched [[remotes.sources]]
//     block are byte-preserved.
//   - Comments INSIDE a replaced entry's own block are NOT preserved —
//     the block is rewritten from the entry's Name and URL wholesale.
//   - The pure-add path (no name match) only appends, so existing
//     entries' inline comments stay untouched.
//
// This function is the canonical example of how a section file builds an
// SetX helper on top of the mutation helpers in mutate.go; copy this shape
// for new sections.
func SetRemote(sltDir string, r ManifestRemote) error {
	return setArraySection(sltDir, remotesSection, r)
}

// RemoveRemote deletes every [[remotes.sources]] entry whose Name matches
// the given name. Comments and formatting elsewhere in the file are
// byte-preserved.
//
// Behavior:
//
//   - Returns ErrMissing if settings.toml does not exist.
//   - Returns ErrNotFound if no entry matches; callers wanting an
//     idempotent "remove if present" should swallow that error
//     (errors.Is(err, settings.ErrNotFound)).
//   - When multiple entries share the same name, all of them are removed
//     in a single atomic write.
//   - If the removed entry was the last remote, the file is left with an
//     explicit `[remotes]` / `sources = []` sentinel so EnsureDefaults
//     will not re-add AR/GA later.
//
// This function is the canonical example of how a section file builds a
// RemoveX helper on top of the mutation helpers in mutate.go; copy this
// shape for new sections.
func RemoveRemote(sltDir, name string) error {
	return removeArraySection(sltDir, name, remotesSection)
}
