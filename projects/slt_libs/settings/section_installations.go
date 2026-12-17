/*******************************************************************************
 * @file
 * @brief Validation and migration of the installations settings section.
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

// Package settings — [installations] section: the persisted installation
// catalog. The catalog is intentionally mutated as one unit because changing
// active and entries separately can expose an invalid intermediate state.
package settings

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/BurntSushi/toml"

	"slt/slt_libs/logger"
)

// InstallationsSection models the installation catalog. Entries retain their
// TOML order, which is the installation creation order. LocationConfirmed
// records whether the UI location has been confirmed. The unexported migration
// metadata distinguishes an explicitly stored false from a missing key; true
// is inherently explicit because it cannot result from TOML's zero value.
type InstallationsSection struct {
	Active            string              `toml:"active"`
	Entries           []InstallationEntry `toml:"entries"`
	LocationConfirmed bool                `toml:"location_confirmed"`
	// Distinguishes location_confirmed = false from an absent TOML key.
	locationConfirmedExplicitFalse bool
}

// LocationConfirmedDefined reports whether location_confirmed was explicitly
// present in TOML or initialized through SetLocationConfirmed.
func (i InstallationsSection) LocationConfirmedDefined() bool {
	return i.LocationConfirmed || i.locationConfirmedExplicitFalse
}

// SetLocationConfirmed initializes location_confirmed to an explicit value.
func (i *InstallationsSection) SetLocationConfirmed(confirmed bool) {
	i.LocationConfirmed = confirmed
	i.locationConfirmedExplicitFalse = !confirmed
}

// InstallationEntry is one catalogued installation directory.
type InstallationEntry struct {
	Path string `toml:"path"`
}

// Validate enforces schema-local catalog invariants. Files without an
// installations section are valid upgrade inputs; EnsureInstallations is the
// explicit runtime migration path that adds the dynamic default directory.
func (i *InstallationsSection) Validate(defined bool, path string) error {
	if !defined {
		return nil
	}
	if i.Active == "" {
		return fmt.Errorf("%s [installations]: active must be non-empty", path)
	}
	for n, entry := range i.Entries {
		if entry.Path == "" {
			return fmt.Errorf("%s [[installations.entries]] entry #%d: path must be non-empty", path, n+1)
		}
	}
	return nil
}

func init() {
	RegisterSection(SectionDefaults{
		Name:     "installations",
		IsAbsent: func(md toml.MetaData) bool { return !md.IsDefined("installations") },
		// The default path is user-specific, so this section deliberately has
		// no static bootstrap template. EnsureInstallations appends it at
		// runtime after the caller resolves GlobalSltDir().
		Validate: func(md toml.MetaData, s *SettingsToml, path string) error {
			return s.Installations.Validate(md.IsDefined("installations"), path)
		},
	})
}

// LoadInstallations returns the complete catalog. It returns ErrMissing when
// settings.toml does not exist and an error when the installations section has
// not yet been migrated.
func LoadInstallations(sltDir string) (InstallationsSection, error) {
	snap, err := loadInstallationsSnapshot(sltDir)
	if err != nil {
		return InstallationsSection{}, err
	}
	if !snap.md.IsDefined("installations") {
		return InstallationsSection{}, fmt.Errorf("%s: installations section is missing", Path(sltDir))
	}
	return snap.s.Installations, nil
}

// InspectInstallations reads the installations section without migration or
// persistence. defined is false when settings.toml or the installations
// section is absent, allowing an installations-specific caller to decide when
// it must serialize a subsequent migration write.
func InspectInstallations(sltDir string) (section InstallationsSection, defined bool, err error) {
	snap, err := loadInstallationsSnapshot(sltDir)
	if errors.Is(err, ErrMissing) {
		return InstallationsSection{}, false, nil
	}
	if err != nil {
		return InstallationsSection{}, false, err
	}
	if !snap.md.IsDefined("installations") {
		return InstallationsSection{}, false, nil
	}
	return snap.s.Installations, true, nil
}

// EnsureInstallations performs the dynamic first-run/upgrade migration. It
// preserves existing settings bytes and appends exactly one catalog section
// when absent; an explicitly malformed declared section is rejected.
func EnsureInstallations(sltDir, defaultPath string) (InstallationsSection, error) {
	section, err := ensureInstallationsWithLocation(sltDir, defaultPath, nil)
	if err != nil {
		return InstallationsSection{}, err
	}
	refreshInstallationsCache(sltDir)
	return section, nil
}

func ensureInstallations(sltDir, defaultPath string) (InstallationsSection, error) {
	return ensureInstallationsWithLocation(sltDir, defaultPath, nil)
}

// InitializeInstallationsLocationConfirmed ensures the dynamic installations
// section exists and initializes a missing location_confirmed value. An
// explicit value is never replaced.
func InitializeInstallationsLocationConfirmed(sltDir, defaultPath string, confirmed bool) error {
	_, err := ensureInstallationsWithLocation(sltDir, defaultPath, &confirmed)
	if err != nil {
		return err
	}
	refreshInstallationsCache(sltDir)
	return nil
}

func ensureInstallationsWithLocation(sltDir, defaultPath string, initialLocationConfirmed *bool) (InstallationsSection, error) {
	if defaultPath == "" {
		return InstallationsSection{}, fmt.Errorf("EnsureInstallations: default path is empty")
	}
	snap, err := ensureInstallationsSnapshot(sltDir)
	if err != nil {
		return InstallationsSection{}, err
	}
	if snap.md.IsDefined("installations") {
		section := snap.s.Installations
		if initialLocationConfirmed == nil || section.LocationConfirmedDefined() {
			return section, nil
		}
		section.SetLocationConfirmed(*initialLocationConfirmed)
		if err := setInstallationsSnapshot(snap, section); err != nil {
			return InstallationsSection{}, err
		}
		return section, nil
	}
	section := InstallationsSection{
		Active:  defaultPath,
		Entries: []InstallationEntry{{Path: defaultPath}},
	}
	if initialLocationConfirmed != nil {
		section.SetLocationConfirmed(*initialLocationConfirmed)
	}
	if err := setInstallationsSnapshot(snap, section); err != nil {
		return InstallationsSection{}, err
	}
	return section, nil
}

// SetInstallationsLocationConfirmed changes only location_confirmed. The
// catalog active path and entries are left as they are.
func SetInstallationsLocationConfirmed(sltDir string, confirmed bool) error {
	section, err := LoadInstallations(sltDir)
	if err != nil {
		return err
	}
	if section.LocationConfirmed == confirmed && section.LocationConfirmedDefined() {
		return nil
	}
	section.SetLocationConfirmed(confirmed)
	return SetInstallations(sltDir, section)
}

// SetInstallations atomically replaces the complete installations section.
// It is intentionally all-or-nothing so callers cannot persist a new active
// path separately from its entries.
func SetInstallations(sltDir string, section InstallationsSection) error {
	snap, err := loadInstallationsSnapshot(sltDir)
	if err != nil {
		return err
	}
	if err := setInstallationsSnapshot(snap, section); err != nil {
		return err
	}
	refreshInstallationsCache(sltDir)
	return nil
}

// InstallationsCache is a closeable handle to the one cached installations
// section for a settings directory. It owns no separate active-path cache:
// several handles for the same directory share one synchronized state and one
// raw settings-file subscription.
type InstallationsCache struct {
	state *installationsCacheState
	once  sync.Once
}

type installationsCacheState struct {
	dir string

	mu                sync.Mutex
	section           InstallationsSection
	loaded            bool
	refs              int
	changeSubscribers map[uint64]func()
	nextSubscriberID  uint64

	unsubscribe func()
}

var installationsCacheRegistry = struct {
	sync.Mutex
	states map[string]*installationsCacheState
}{
	states: make(map[string]*installationsCacheState),
}

// NewInstallationsCache opens a shared cached view of the installations
// section under sltDir. Call Close when its long-lived owner shuts down.
func NewInstallationsCache(sltDir string) (*InstallationsCache, error) {
	dir, key, err := normalizeSettingsDir(sltDir)
	if err != nil {
		return nil, err
	}

	installationsCacheRegistry.Lock()
	defer installationsCacheRegistry.Unlock()
	if state := installationsCacheRegistry.states[key]; state != nil {
		state.refs++
		return &InstallationsCache{state: state}, nil
	}

	state := &installationsCacheState{
		dir:               dir,
		refs:              1,
		changeSubscribers: make(map[uint64]func()),
	}
	unsubscribe, err := SubscribeFileChanges(dir, func(uint64) { state.refresh() })
	if err != nil {
		return nil, err
	}
	state.unsubscribe = unsubscribe
	installationsCacheRegistry.states[key] = state
	return &InstallationsCache{state: state}, nil
}

// LoadOrMigrate returns the cached section when available. On first access it
// performs the same first-run/upgrade migration as EnsureInstallations, then
// stores that validated result for subsequent cheap reads.
func (c *InstallationsCache) LoadOrMigrate(defaultPath string) (InstallationsSection, error) {
	return c.load(func(sltDir string) (InstallationsSection, error) {
		// Call the inner helper so a first cache read does not synchronously
		// refresh and re-enter this same cache state.
		return ensureInstallations(sltDir, defaultPath)
	})
}

// Load returns the cached section when available, otherwise reads the current
// declared installations section without performing migration.
func (c *InstallationsCache) Load() (InstallationsSection, error) {
	return c.load(LoadInstallations)
}

// load provides the shared cache-hit, first-load, copy-isolation, and
// subscriber-notification behavior for Load and LoadOrMigrate. The loader is
// called with the state lock held, matching the previous behavior so only one
// goroutine reads or migrates an uninitialized cache.
func (c *InstallationsCache) load(loader func(string) (InstallationsSection, error)) (InstallationsSection, error) {
	if c == nil || c.state == nil {
		return InstallationsSection{}, fmt.Errorf("InstallationsCache: nil cache")
	}
	state := c.state
	state.mu.Lock()
	if state.loaded {
		section := cloneInstallationsSection(state.section)
		state.mu.Unlock()
		return section, nil
	}

	section, err := loader(state.dir)
	callbacks := state.storeLocked(section, err)
	state.mu.Unlock()
	invokeInstallationsCacheCallbacks(callbacks)
	if err != nil {
		return InstallationsSection{}, err
	}
	return cloneInstallationsSection(section), nil
}

// SubscribeChanges registers a callback that runs after this cache accepts a
// changed installations section. The callback receives no raw file event and
// runs outside the cache lock; section-specific consumers may re-read the
// cache safely. The returned function is idempotent.
func (c *InstallationsCache) SubscribeChanges(callback func()) (func(), error) {
	if c == nil || c.state == nil {
		return nil, fmt.Errorf("InstallationsCache: nil cache")
	}
	if callback == nil {
		return nil, fmt.Errorf("InstallationsCache: callback is nil")
	}
	c.state.mu.Lock()
	c.state.nextSubscriberID++
	id := c.state.nextSubscriberID
	c.state.changeSubscribers[id] = callback
	c.state.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			c.state.mu.Lock()
			delete(c.state.changeSubscribers, id)
			c.state.mu.Unlock()
		})
	}, nil
}

// Refresh reloads the installations section from disk and notifies subscribers
// when the accepted snapshot changes. It matches the settings-file monitor
// path, so callers that already know the file changed (tests, or writers that
// bypass SetInstallations) do not have to wait on fsnotify.
func (c *InstallationsCache) Refresh() {
	if c == nil || c.state == nil {
		return
	}
	c.state.refresh()
}

// Close releases this handle. The shared monitor/cache is stopped after the
// final handle for its settings directory has been closed.
func (c *InstallationsCache) Close() {
	if c == nil || c.state == nil {
		return
	}
	c.once.Do(func() { releaseInstallationsCache(c.state) })
}

func releaseInstallationsCache(state *installationsCacheState) {
	_, key, err := normalizeSettingsDir(state.dir)
	if err != nil {
		return
	}

	installationsCacheRegistry.Lock()
	if installationsCacheRegistry.states[key] == state {
		state.refs--
		if state.refs == 0 {
			delete(installationsCacheRegistry.states, key)
			state.unsubscribe()
		}
	}
	installationsCacheRegistry.Unlock()
}

// RefreshInstallationsCache reloads any shared installations cache for sltDir
// from disk and notifies subscribers when the accepted snapshot changes. It is
// a no-op when no cache is open. Use it after an out-of-band settings.toml
// write (tests, or writers that bypass SetInstallations) instead of waiting on
// fsnotify.
func RefreshInstallationsCache(sltDir string) {
	refreshInstallationsCache(sltDir)
}

func refreshInstallationsCache(sltDir string) {
	_, key, err := normalizeSettingsDir(sltDir)
	if err != nil {
		return
	}
	installationsCacheRegistry.Lock()
	state := installationsCacheRegistry.states[key]
	installationsCacheRegistry.Unlock()
	if state != nil {
		state.refresh()
	}
}

func (state *installationsCacheState) refresh() {
	state.mu.Lock()
	section, err := LoadInstallations(state.dir)
	callbacks := state.storeLocked(section, err)
	state.mu.Unlock()
	if err == nil {
		logger.Log("installations: active directory refreshed and cached: %s", section.Active)
	}
	invokeInstallationsCacheCallbacks(callbacks)
}

func (state *installationsCacheState) storeLocked(section InstallationsSection, err error) []func() {
	changed := state.loaded != (err == nil)
	if err == nil && (!state.loaded || !installationsSectionsEqual(state.section, section)) {
		changed = true
	}
	state.loaded = err == nil
	if err == nil {
		state.section = cloneInstallationsSection(section)
	} else {
		state.section = InstallationsSection{}
	}
	if !changed {
		return nil
	}
	callbacks := make([]func(), 0, len(state.changeSubscribers))
	for _, callback := range state.changeSubscribers {
		callbacks = append(callbacks, callback)
	}
	return callbacks
}

func cloneInstallationsSection(section InstallationsSection) InstallationsSection {
	clone := InstallationsSection{
		Active:                         section.Active,
		LocationConfirmed:              section.LocationConfirmed,
		locationConfirmedExplicitFalse: section.locationConfirmedExplicitFalse,
	}
	clone.Entries = append([]InstallationEntry(nil), section.Entries...)
	return clone
}

func installationsSectionsEqual(a, b InstallationsSection) bool {
	if a.Active != b.Active ||
		a.LocationConfirmed != b.LocationConfirmed ||
		a.locationConfirmedExplicitFalse != b.locationConfirmedExplicitFalse ||
		len(a.Entries) != len(b.Entries) {
		return false
	}
	for n := range a.Entries {
		if a.Entries[n] != b.Entries[n] {
			return false
		}
	}
	return true
}

func invokeInstallationsCacheCallbacks(callbacks []func()) {
	for _, callback := range callbacks {
		func() {
			defer func() { _ = recover() }()
			callback()
		}()
	}
}

func setInstallationsSnapshot(snap installationsSnapshot, section InstallationsSection) error {
	if err := section.Validate(true, snap.path); err != nil {
		return err
	}
	block := []byte(renderInstallations(section))
	candidate := replaceInstallationsSection(snap.raw, block)
	return commitInstallationsCandidate(snap, candidate)
}

// installationsSnapshot is a parsed settings.toml view for catalog-only
// operations. Unlike fileSnapshot, it deliberately does not validate other
// settings namespaces: settings.toml may contain user or legacy data that is
// outside the installations feature's ownership.
type installationsSnapshot struct {
	path string
	raw  []byte
	md   toml.MetaData
	s    *SettingsToml
}

// ensureInstallationsSnapshot creates a complete strict settings file on a
// first run. For an existing file, it retains the generic defaults behavior
// only when the entire file passes generic validation. A legacy/unknown
// setting therefore cannot block installation migration or produce a noisy
// generic-validation error.
func ensureInstallationsSnapshot(sltDir string) (installationsSnapshot, error) {
	snap, err := loadInstallationsSnapshot(sltDir)
	if errors.Is(err, ErrMissing) {
		if err := EnsureDefaults(sltDir); err != nil {
			return installationsSnapshot{}, err
		}
		return loadInstallationsSnapshot(sltDir)
	}
	if err != nil {
		return installationsSnapshot{}, err
	}

	if validate(snap.md, snap.s, snap.path) != nil {
		return snap, nil
	}
	if err := EnsureDefaults(sltDir); err != nil {
		return installationsSnapshot{}, err
	}
	return loadInstallationsSnapshot(sltDir)
}

// loadInstallationsSnapshot parses settings.toml and validates only the
// installations namespace. It is intentionally separate from loadSnapshot,
// whose full-schema validation remains the contract for generic settings APIs.
func loadInstallationsSnapshot(sltDir string) (installationsSnapshot, error) {
	if sltDir == "" {
		return installationsSnapshot{}, fmt.Errorf("loadInstallationsSnapshot: sltDir is empty")
	}
	path := Path(sltDir)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return installationsSnapshot{}, ErrMissing
		}
		return installationsSnapshot{}, fmt.Errorf("loadInstallationsSnapshot: read %s: %w", path, err)
	}
	var s SettingsToml
	md, err := toml.Decode(string(raw), &s)
	if err != nil {
		return installationsSnapshot{}, fmt.Errorf("%s parse error: %w", path, err)
	}
	if err := validateInstallationsSection(md, &s, path); err != nil {
		return installationsSnapshot{}, err
	}
	s.Installations.locationConfirmedExplicitFalse =
		md.IsDefined("installations", "location_confirmed") && !s.Installations.LocationConfirmed
	return installationsSnapshot{path: path, raw: raw, md: md, s: &s}, nil
}

// validateInstallationsSection rejects unknown keys inside the installations
// namespace and applies its catalog invariants. Unknown keys in every other
// namespace remain the responsibility of the generic strict settings APIs.
func validateInstallationsSection(md toml.MetaData, section *SettingsToml, path string) error {
	var keys []string
	for _, key := range md.Undecoded() {
		if len(key) > 0 && key[0] == "installations" {
			keys = append(keys, key.String())
		}
	}
	if len(keys) > 0 {
		return fmt.Errorf("%s [installations] contains unknown key(s): %v", path, keys)
	}
	return section.Installations.Validate(md.IsDefined("installations"), path)
}

// commitInstallationsCandidate validates only the catalog namespace before
// atomically replacing settings.toml. It preserves the generic full-schema
// validation performed by commitCandidate for all non-installations helpers.
func commitInstallationsCandidate(snap installationsSnapshot, candidate []byte) error {
	var s SettingsToml
	md, err := toml.Decode(string(candidate), &s)
	if err != nil {
		return fmt.Errorf("%s parse error: %w", snap.path, err)
	}
	if err := validateInstallationsSection(md, &s, snap.path); err != nil {
		return err
	}
	return atomicWrite(snap.path, candidate)
}

func renderInstallations(section InstallationsSection) string {
	var b bytes.Buffer
	b.WriteString("[installations]\n")
	fmt.Fprintf(&b, "active = %q\n", section.Active)
	if section.LocationConfirmedDefined() {
		fmt.Fprintf(&b, "location_confirmed = %t\n", section.LocationConfirmed)
	}
	for _, entry := range section.Entries {
		b.WriteString("\n[[installations.entries]]\n")
		fmt.Fprintf(&b, "path = %q\n", entry.Path)
	}
	return b.String()
}

// replaceInstallationsSection rewrites only the [installations] table and
// its [[installations.entries]] children. Bytes outside that section remain
// untouched; comments inside it are replaced with the canonical rendering.
func replaceInstallationsSection(raw, block []byte) []byte {
	start, end, found := installationsRange(raw)
	if !found {
		out := append([]byte(nil), raw...)
		if len(out) > 0 && out[len(out)-1] != '\n' {
			out = append(out, '\n')
		}
		if len(out) > 0 {
			out = append(out, '\n')
		}
		return append(out, block...)
	}
	out := append([]byte(nil), raw[:start]...)
	out = append(out, block...)
	out = append(out, raw[end:]...)
	return out
}

func installationsRange(raw []byte) (int, int, bool) {
	start, _, found := tableRange(raw, "installations")
	if !found {
		return 0, 0, false
	}
	end := len(raw)
	forEachLineFrom(raw, start, func(off int, line []byte) bool {
		if off == start {
			return true
		}
		trim := bytes.TrimSpace(line)
		if len(trim) == 0 || trim[0] != '[' {
			return true
		}
		if bytes.Equal(trim, []byte("[[installations.entries]]")) ||
			bytes.HasPrefix(trim, []byte("[[installations.entries]] #")) {
			return true
		}
		end = off
		return false
	})
	return start, end, true
}
