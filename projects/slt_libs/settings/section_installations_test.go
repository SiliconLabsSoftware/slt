/*******************************************************************************
 * @file
 * @brief Tests validation and migration of the installations settings section.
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

// Package settings tests the dynamic [installations] settings section.
package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	slttestlib "slt/slt_test_lib"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureInstallations_MigratesAndPreservesExistingSettings(t *testing.T) {
	dir := slttestlib.TempDir(t)
	path := Path(dir)
	original := "# preserve this comment\n\n[install]\ncheck_updates = true\n\n[future]\nfeature_flag = \"enabled\"\nnotes = \"\"\"\nfuture multi-line setting\n\"\"\"\n\n[[remotes.sources]]\nname = \"mine\"\nurl = \"https://example.test/\"\n"
	require.NoError(t, os.WriteFile(path, []byte(original), 0o600))

	defaultPath := filepath.Join(dir, "default", "slt")
	section, err := EnsureInstallations(dir, defaultPath)
	require.NoError(t, err)
	assert.Equal(t, defaultPath, section.Active)
	assert.Equal(t, []InstallationEntry{{Path: defaultPath}}, section.Entries)

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(got), original))
	assert.Contains(t, string(got), "[install]\ncheck_updates = true")
	assert.Contains(t, string(got), "[future]\nfeature_flag = \"enabled\"")
	assert.Contains(t, string(got), "future multi-line setting")
	assert.Contains(t, string(got), "[installations]")
	assert.Contains(t, string(got), fmt.Sprintf("active = %q", defaultPath))
	loaded, err := LoadInstallations(dir)
	require.NoError(t, err)
	assert.Equal(t, section, loaded)
}

func TestEnsureInstallations_BootstrapsDynamicDefault(t *testing.T) {
	dir := slttestlib.TempDir(t)
	defaultPath := filepath.Join(dir, "work", "slt")
	section, err := EnsureInstallations(dir, defaultPath)
	require.NoError(t, err)
	assert.Equal(t, defaultPath, section.Active)

	loaded, err := LoadInstallations(dir)
	require.NoError(t, err)
	assert.Equal(t, section, loaded)
}

func TestInspectInstallationsDoesNotMigrate(t *testing.T) {
	dir := slttestlib.TempDir(t)
	section, defined, err := InspectInstallations(dir)
	require.NoError(t, err)
	assert.False(t, defined)
	assert.Equal(t, InstallationsSection{}, section)

	path := Path(dir)
	original := "[install]\ncheck_updates = true\n"
	require.NoError(t, os.WriteFile(path, []byte(original), 0o600))
	section, defined, err = InspectInstallations(dir)
	require.NoError(t, err)
	assert.False(t, defined)
	assert.Equal(t, InstallationsSection{}, section)
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, original, string(after))
}

func TestInstallationsSection_RejectsMalformedDeclaredSection(t *testing.T) {
	dir := slttestlib.TempDir(t)
	path := filepath.Join(dir, "settings.toml")
	original := "[installations]\nactive = \"\"\n"
	require.NoError(t, os.WriteFile(path, []byte(original), 0o600))

	_, err := EnsureInstallations(dir, filepath.Join(dir, "work", "slt"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "active must be non-empty")
	got, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, original, string(got))
}

func TestSetInstallations_ReplacesWholeSectionAndPreservesOutsideBytes(t *testing.T) {
	dir := slttestlib.TempDir(t)
	first := filepath.Join(dir, "one", "slt")
	second := filepath.Join(dir, "two", "slt")
	_, err := EnsureInstallations(dir, first)
	require.NoError(t, err)
	path := Path(dir)
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	legacy := "\n[install]\ncheck_updates = true\n\n[future]\nfeature_flag = \"enabled\"\nnotes = \"\"\"\nfuture multi-line setting\n\"\"\"\n"
	before = append(before, legacy...)
	require.NoError(t, os.WriteFile(path, before, 0o600))

	want := InstallationsSection{
		Active:  second,
		Entries: []InstallationEntry{{Path: first}, {Path: second}},
	}
	require.NoError(t, SetInstallations(dir, want))
	loaded, err := LoadInstallations(dir)
	require.NoError(t, err)
	assert.Equal(t, want, loaded)

	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(after), "[remotes]")
	assert.Contains(t, string(before), "[remotes]")
	assert.Contains(t, string(after), "[install]\ncheck_updates = true")
	assert.Contains(t, string(after), "[future]\nfeature_flag = \"enabled\"")
	assert.Contains(t, string(after), "future multi-line setting")
}

func TestInstallationsSection_RejectsUnknownInstallationsKey(t *testing.T) {
	dir := slttestlib.TempDir(t)
	path := Path(dir)
	original := "[install]\ncheck_updates = true\n\n[installations]\nactive = \"/work/slt\"\ntypo = true\n"
	require.NoError(t, os.WriteFile(path, []byte(original), 0o600))

	_, err := EnsureInstallations(dir, "/work/slt")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown key")
	assert.Contains(t, err.Error(), "installations.typo")

	after, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, original, string(after))
}

func TestSetInstallations_InvalidCandidateDoesNotWrite(t *testing.T) {
	dir := slttestlib.TempDir(t)
	_, err := EnsureInstallations(dir, filepath.Join(dir, "one", "slt"))
	require.NoError(t, err)
	path := Path(dir)
	before, err := os.ReadFile(path)
	require.NoError(t, err)

	err = SetInstallations(dir, InstallationsSection{})
	require.Error(t, err)
	after, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, before, after)
}

func TestInstallationsCacheLoadsOnceAndDefensivelyCopiesSection(t *testing.T) {
	dir := slttestlib.TempDir(t)
	first := filepath.Join(dir, "one", "slt")
	cache, err := NewInstallationsCache(dir)
	require.NoError(t, err)
	t.Cleanup(cache.Close)

	loaded, err := cache.LoadOrMigrate(first)
	require.NoError(t, err)
	loaded.Entries[0].Path = "caller-mutation"

	again, err := cache.LoadOrMigrate(first)
	require.NoError(t, err)
	assert.Equal(t, first, again.Active)
	assert.Equal(t, []InstallationEntry{{Path: first}}, again.Entries)
}

func TestInstallationsCacheRefreshesImmediatelyAfterLocalSet(t *testing.T) {
	dir := slttestlib.TempDir(t)
	first := filepath.Join(dir, "one", "slt")
	second := filepath.Join(dir, "two", "slt")
	initial := InstallationsSection{
		Active:  first,
		Entries: []InstallationEntry{{Path: first}},
	}
	// Seed before the cache opens its settings monitor. LoadOrMigrate would
	// otherwise create settings.toml; the monitor refresh can still hold that
	// file open on Windows when SetInstallations tries its atomic rename, which
	// fails with "Access is denied" under Jenkins load.
	require.NoError(t, os.WriteFile(Path(dir), []byte(renderInstallations(initial)), 0o600))

	cache, err := NewInstallationsCache(dir)
	require.NoError(t, err)
	t.Cleanup(cache.Close)
	got, err := cache.Load()
	require.NoError(t, err)
	assert.Equal(t, initial, got)

	want := InstallationsSection{
		Active:  second,
		Entries: []InstallationEntry{{Path: first}, {Path: second}},
	}
	require.NoError(t, setInstallationsRetrying(t, dir, want))

	got, err = cache.Load()
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestInstallationsCacheRefreshesAfterExternalAtomicReplacement(t *testing.T) {
	dir := slttestlib.TempDir(t)
	first := filepath.Join(dir, "one", "slt")
	second := filepath.Join(dir, "two", "slt")
	cache, err := NewInstallationsCache(dir)
	require.NoError(t, err)
	t.Cleanup(cache.Close)
	_, err = cache.LoadOrMigrate(first)
	require.NoError(t, err)

	want := InstallationsSection{
		Active:  second,
		Entries: []InstallationEntry{{Path: first}, {Path: second}},
	}
	require.NoError(t, atomicWrite(Path(dir), []byte(renderInstallations(want))))
	waitForInstallationsCache(t, cache, want)
}

func TestInstallationsCacheToleratesLegacyAndFutureSettings(t *testing.T) {
	dir := slttestlib.TempDir(t)
	first := filepath.Join(dir, "one", "slt")
	original := "[install]\ncheck_updates = true\n\n[future]\nfeature = \"enabled\"\n"
	require.NoError(t, os.WriteFile(Path(dir), []byte(original), 0o600))

	cache, err := NewInstallationsCache(dir)
	require.NoError(t, err)
	t.Cleanup(cache.Close)
	got, err := cache.LoadOrMigrate(first)
	require.NoError(t, err)
	assert.Equal(t, first, got.Active)

	after, err := os.ReadFile(Path(dir))
	require.NoError(t, err)
	assert.Contains(t, string(after), "[install]\ncheck_updates = true")
	assert.Contains(t, string(after), "[future]\nfeature = \"enabled\"")
}

func TestInstallationsCacheSharesStateUntilFinalClose(t *testing.T) {
	dir := slttestlib.TempDir(t)
	first, err := NewInstallationsCache(dir)
	require.NoError(t, err)
	second, err := NewInstallationsCache(dir)
	require.NoError(t, err)
	assert.Same(t, first.state, second.state)

	first.Close()
	installationsCacheRegistry.Lock()
	refs := first.state.refs
	installationsCacheRegistry.Unlock()
	assert.Equal(t, 1, refs)
	second.Close()
	_, key, err := normalizeSettingsDir(dir)
	require.NoError(t, err)
	installationsCacheRegistry.Lock()
	_, found := installationsCacheRegistry.states[key]
	installationsCacheRegistry.Unlock()
	assert.False(t, found)
}

func waitForInstallationsCache(t *testing.T, cache *InstallationsCache, want InstallationsSection) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got, err := cache.Load()
		if err == nil && assert.ObjectsAreEqual(got, want) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for installations cache to become %#v", want)
}

// setInstallationsRetrying retries SetInstallations when Windows briefly denies
// replacing settings.toml (AV or a concurrent monitor refresh holding the file).
func setInstallationsRetrying(t *testing.T, dir string, want InstallationsSection) error {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	var err error
	for time.Now().Before(deadline) {
		err = SetInstallations(dir, want)
		if err == nil {
			return nil
		}
		if !strings.Contains(err.Error(), "Access is denied") &&
			!strings.Contains(err.Error(), "being used by another process") {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return err
}

func TestLocationConfirmedPersistence(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "missing field reads as not confirmed",
			run: func(t *testing.T) {
				dir := slttestlib.TempDir(t)
				active := filepath.Join(dir, "work", "slt")
				require.NoError(t, os.WriteFile(Path(dir), []byte(fmt.Sprintf(
					"[installations]\nactive = %q\n\n[[installations.entries]]\npath = %q\n",
					active, active,
				)), 0o600))

				section, err := LoadInstallations(dir)
				require.NoError(t, err)
				assert.False(t, section.LocationConfirmed)
				assert.Equal(t, active, section.Active)
				assert.Equal(t, []InstallationEntry{{Path: active}}, section.Entries)
			},
		},
		{
			name: "true value round-trips",
			run: func(t *testing.T) {
				dir := slttestlib.TempDir(t)
				active := filepath.Join(dir, "work", "slt")
				_, err := EnsureInstallations(dir, active)
				require.NoError(t, err)
				want := InstallationsSection{
					Active:            active,
					Entries:           []InstallationEntry{{Path: active}},
					LocationConfirmed: true,
				}
				require.NoError(t, SetInstallations(dir, want))

				loaded, err := LoadInstallations(dir)
				require.NoError(t, err)
				assert.Equal(t, want, loaded)
				raw, err := os.ReadFile(Path(dir))
				require.NoError(t, err)
				assert.Contains(t, string(raw), "location_confirmed = true")
			},
		},
		{
			name: "flag-only update does not change active or entries",
			run: func(t *testing.T) {
				dir := slttestlib.TempDir(t)
				first := filepath.Join(dir, "one", "slt")
				second := filepath.Join(dir, "two", "slt")
				_, err := EnsureInstallations(dir, first)
				require.NoError(t, err)
				require.NoError(t, SetInstallations(dir, InstallationsSection{
					Active:  first,
					Entries: []InstallationEntry{{Path: first}, {Path: second}},
				}))

				require.NoError(t, SetInstallationsLocationConfirmed(dir, true))
				loaded, err := LoadInstallations(dir)
				require.NoError(t, err)
				assert.True(t, loaded.LocationConfirmed)
				assert.Equal(t, first, loaded.Active)
				assert.Equal(t, []InstallationEntry{{Path: first}, {Path: second}}, loaded.Entries)

				require.NoError(t, SetInstallationsLocationConfirmed(dir, false))
				loaded, err = LoadInstallations(dir)
				require.NoError(t, err)
				assert.False(t, loaded.LocationConfirmed)
				assert.Equal(t, first, loaded.Active)
				assert.Equal(t, []InstallationEntry{{Path: first}, {Path: second}}, loaded.Entries)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestSectionInstallations_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "Validate rejects empty entry paths",
			run: func(t *testing.T) {
				err := (&InstallationsSection{
					Active:  "/a",
					Entries: []InstallationEntry{{Path: "/a"}, {Path: ""}},
				}).Validate(true, "settings.toml")
				require.ErrorContains(t, err, "path must be non-empty")
				require.NoError(t, (&InstallationsSection{}).Validate(false, "settings.toml"))
			},
		},
		{
			name: "LoadInspectEnsure and location helpers cover missing and no-op paths",
			run: func(t *testing.T) {
				_, err := LoadInstallations("")
				require.ErrorContains(t, err, "sltDir is empty")

				dir := slttestlib.TempDir(t)
				require.NoError(t, os.WriteFile(Path(dir), []byte("[install]\ncheck_updates = true\n"), 0o600))
				_, err = LoadInstallations(dir)
				require.ErrorContains(t, err, "installations section is missing")

				section, defined, err := InspectInstallations(dir)
				require.NoError(t, err)
				assert.False(t, defined)
				assert.Equal(t, InstallationsSection{}, section)

				_, defined, err = InspectInstallations("")
				require.Error(t, err)
				assert.False(t, defined)

				_, err = EnsureInstallations(dir, "")
				require.ErrorContains(t, err, "default path is empty")

				active := filepath.Join(dir, "work", "slt")
				_, err = EnsureInstallations(dir, active)
				require.NoError(t, err)
				again, err := EnsureInstallations(dir, active)
				require.NoError(t, err)
				assert.Equal(t, active, again.Active)

				loaded, defined, err := InspectInstallations(dir)
				require.NoError(t, err)
				assert.True(t, defined)
				assert.Equal(t, active, loaded.Active)

				require.NoError(t, SetInstallationsLocationConfirmed(dir, false))
				require.Error(t, SetInstallationsLocationConfirmed(slttestlib.TempDir(t), true))
				require.Error(t, SetInstallations(slttestlib.TempDir(t), InstallationsSection{Active: active}))
			},
		},
		{
			name: "InstallationsCache SubscribeChanges Load guards and Close nil",
			run: func(t *testing.T) {
				var nilCache *InstallationsCache
				nilCache.Close()
				_, err := nilCache.Load()
				require.ErrorContains(t, err, "nil cache")
				_, err = nilCache.SubscribeChanges(func() {})
				require.ErrorContains(t, err, "nil cache")

				dir := slttestlib.TempDir(t)
				active := filepath.Join(dir, "one", "slt")
				require.NoError(t, os.WriteFile(Path(dir), []byte(renderInstallations(InstallationsSection{
					Active:  active,
					Entries: []InstallationEntry{{Path: active}},
				})), 0o600))

				cache, err := NewInstallationsCache(dir)
				require.NoError(t, err)
				t.Cleanup(cache.Close)

				_, err = cache.SubscribeChanges(nil)
				require.ErrorContains(t, err, "callback is nil")

				calls := 0
				unsubscribe, err := cache.SubscribeChanges(func() { calls++ })
				require.NoError(t, err)
				unsubscribe()
				unsubscribe()

				panicked := 0
				_, err = cache.SubscribeChanges(func() {
					panicked++
					panic("subscriber boom")
				})
				require.NoError(t, err)

				_, err = cache.Load()
				require.NoError(t, err)

				second := filepath.Join(dir, "two", "slt")
				want := InstallationsSection{
					Active:  second,
					Entries: []InstallationEntry{{Path: active}, {Path: second}},
				}
				require.NoError(t, setInstallationsRetrying(t, dir, want))
				waitForInstallationsCache(t, cache, want)
				assert.GreaterOrEqual(t, panicked, 1)
				assert.Equal(t, 0, calls, "unsubscribed callback must not run")

				_, err = NewInstallationsCache("")
				require.Error(t, err)
				refreshInstallationsCache("")
			},
		},
		{
			name: "helpers cover equality mismatch replace without trailing newline and load failures",
			run: func(t *testing.T) {
				assert.False(t, installationsSectionsEqual(
					InstallationsSection{Active: "a", Entries: []InstallationEntry{{Path: "a"}}},
					InstallationsSection{Active: "a", Entries: []InstallationEntry{{Path: "b"}}},
				))
				assert.True(t, installationsSectionsEqual(
					InstallationsSection{Active: "a", Entries: []InstallationEntry{{Path: "a"}}},
					InstallationsSection{Active: "a", Entries: []InstallationEntry{{Path: "a"}}},
				))

				block := []byte(renderInstallations(InstallationsSection{
					Active:            "/x",
					Entries:           []InstallationEntry{{Path: "/x"}},
					LocationConfirmed: true,
				}))
				got := replaceInstallationsSection([]byte("legacy = true"), block)
				assert.Contains(t, string(got), "legacy = true")
				assert.Contains(t, string(got), "[installations]")

				_, err := loadInstallationsSnapshot("")
				require.ErrorContains(t, err, "sltDir is empty")

				dir := slttestlib.TempDir(t)
				path := Path(dir)
				require.NoError(t, os.WriteFile(path, []byte("not = [toml"), 0o600))
				_, err = loadInstallationsSnapshot(dir)
				require.ErrorContains(t, err, "parse error")

				require.NoError(t, os.Remove(path))
				require.NoError(t, os.Mkdir(path, 0o755))
				_, err = loadInstallationsSnapshot(dir)
				require.Error(t, err)
				assert.False(t, errors.Is(err, ErrMissing))
			},
		},
		{
			name: "cache Load surfaces loader failure and storeLocked clears section",
			run: func(t *testing.T) {
				dir := slttestlib.TempDir(t)
				require.NoError(t, os.WriteFile(Path(dir), []byte("[install]\ncheck_updates = true\n"), 0o600))
				cache, err := NewInstallationsCache(dir)
				require.NoError(t, err)
				t.Cleanup(cache.Close)

				_, err = cache.Load()
				require.ErrorContains(t, err, "installations section is missing")

				_, err = cache.LoadOrMigrate("")
				require.ErrorContains(t, err, "default path is empty")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestLocationConfirmationDefinitionAndInitialization(t *testing.T) {
	t.Run("definition follows missing true and explicit false values", func(t *testing.T) {
		tests := []struct {
			name        string
			line        string
			wantValue   bool
			wantDefined bool
		}{
			{name: "missing"},
			{name: "explicit true", line: "location_confirmed = true\n", wantValue: true, wantDefined: true},
			{name: "explicit false", line: "location_confirmed = false\n", wantDefined: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				dir := slttestlib.TempDir(t)
				active := filepath.Join(dir, "active")
				slttestlib.CreateTestFile(t, Path(dir), fmt.Sprintf(
					"[installations]\nactive = %q\n%s\n[[installations.entries]]\npath = %q\n",
					active, tt.line, active,
				))

				section, err := LoadInstallations(dir)

				require.NoError(t, err)
				assert.Equal(t, tt.wantValue, section.LocationConfirmed)
				assert.Equal(t, tt.wantDefined, section.LocationConfirmedDefined())
			})
		}
	})

	t.Run("initializer classifies only a missing value", func(t *testing.T) {
		tests := []struct {
			name             string
			existing         *bool
			initialize       bool
			startWithoutFile bool
			want             bool
		}{
			{name: "missing becomes true", initialize: true, want: true},
			{name: "missing becomes explicit false", initialize: false},
			{name: "missing file creates explicit false", initialize: false, startWithoutFile: true},
			{name: "explicit false is preserved", existing: boolPointer(false), initialize: true},
			{name: "explicit true is preserved", existing: boolPointer(true), initialize: false, want: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				dir := slttestlib.TempDir(t)
				active := filepath.Join(dir, "active")
				if !tt.startWithoutFile {
					_, err := EnsureInstallations(dir, active)
					require.NoError(t, err)
				}
				if tt.existing != nil {
					require.NoError(t, SetInstallationsLocationConfirmed(dir, *tt.existing))
				}

				err := InitializeInstallationsLocationConfirmed(dir, active, tt.initialize)

				require.NoError(t, err)
				section, defined, err := InspectInstallations(dir)
				require.NoError(t, err)
				require.True(t, defined)
				assert.Equal(t, tt.want, section.LocationConfirmed)
				assert.True(t, section.LocationConfirmedDefined())
				assert.Equal(t, active, section.Active)
				assert.Equal(t, []InstallationEntry{{Path: active}}, section.Entries)
			})
		}
	})

	t.Run("setting missing value to false persists an explicit false", func(t *testing.T) {
		dir := slttestlib.TempDir(t)
		active := filepath.Join(dir, "active")
		_, err := EnsureInstallations(dir, active)
		require.NoError(t, err)

		require.NoError(t, SetInstallationsLocationConfirmed(dir, false))
		first, err := os.ReadFile(Path(dir))
		require.NoError(t, err)
		assert.Contains(t, string(first), "location_confirmed = false")

		require.NoError(t, SetInstallationsLocationConfirmed(dir, false))
		second, err := os.ReadFile(Path(dir))
		require.NoError(t, err)
		assert.Equal(t, first, second)
	})

	t.Run("clone equality and rendering preserve definition metadata", func(t *testing.T) {
		missing := InstallationsSection{Active: "active", Entries: []InstallationEntry{{Path: "active"}}}
		explicitFalse := cloneInstallationsSection(missing)
		explicitFalse.SetLocationConfirmed(false)

		assert.False(t, installationsSectionsEqual(missing, explicitFalse))
		assert.True(t, installationsSectionsEqual(explicitFalse, cloneInstallationsSection(explicitFalse)))
		assert.NotContains(t, renderInstallations(missing), "location_confirmed")
		assert.Contains(t, renderInstallations(explicitFalse), "location_confirmed = false")
	})
}

func boolPointer(value bool) *bool {
	return &value
}
