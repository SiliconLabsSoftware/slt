/*******************************************************************************
 * @file
 * @brief Tests observation and notification of active installation changes.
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

package installations

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_libs/settings"
	slttestlib "slt/slt_test_lib"
)

// writeSettingsAtomically replaces settings.toml via a temp file and rename.
// The settings watcher runs concurrently with these tests; a plain
// os.WriteFile truncates first, so the watcher could read an empty file and
// trigger a first-run migration that rewrites the catalog to the default.
func writeSettingsAtomically(t *testing.T, global string, data []byte) {
	t.Helper()
	tmp := settings.Path(global) + ".tmp"
	require.NoError(t, os.WriteFile(tmp, data, 0o600))
	require.NoError(t, os.Rename(tmp, settings.Path(global)))
}

func TestActiveCatalogServiceEmitsValidatedActiveChange(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	first := global
	second := filepath.Join(filepath.Dir(global), "other", "slt")
	service, err := NewActiveCatalogService(global, first)
	require.NoError(t, err)
	t.Cleanup(service.Close)

	changes := make(chan ActiveInstallationChange, 1)
	unsubscribe, err := service.SubscribeActiveChanges(func(change ActiveInstallationChange) { changes <- change })
	require.NoError(t, err)
	t.Cleanup(unsubscribe)

	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
		Active:  second,
		Entries: []settings.InstallationEntry{{Path: first}, {Path: second}},
	}))

	select {
	case change := <-changes:
		assert.Equal(t, second, change.Active)
		assert.EqualValues(t, 1, change.Generation)
		assert.Equal(t, []string{first, second}, change.Paths)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for active-installation event")
	}
	active, err := service.Active()
	require.NoError(t, err)
	assert.Equal(t, second, active)
}

func TestActiveCatalogServiceEmitsAfterMalformedCatalogRecoversToNewActive(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	second := filepath.Join(filepath.Dir(global), "other", "slt")
	entries := []settings.InstallationEntry{{Path: global}, {Path: second}}
	_, err := settings.EnsureInstallations(global, global)
	require.NoError(t, err)
	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{Active: second, Entries: entries}))
	recovered, err := os.ReadFile(settings.Path(global))
	require.NoError(t, err)
	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{Active: global, Entries: entries}))
	service, err := NewActiveCatalogService(global, global)
	require.NoError(t, err)
	t.Cleanup(service.Close)
	changes := make(chan ActiveInstallationChange, 4)
	_, err = service.SubscribeActiveChanges(func(change ActiveInstallationChange) { changes <- change })
	require.NoError(t, err)
	writeSettingsAtomically(t, global, []byte("invalid = ["))
	// Observe the on-disk snapshot directly: waiting on fsnotify alone is flaky on CI.
	service.cache.Refresh()
	_, err = service.Active()
	require.Error(t, err)
	writeSettingsAtomically(t, global, recovered)
	service.cache.Refresh()
	select {
	case change := <-changes:
		require.Equal(t, second, change.Active)
		require.ElementsMatch(t, []string{global, second}, change.Paths)
	case <-time.After(2 * time.Second):
		t.Fatal("missing active change after recovery")
	}
}

func TestActiveCatalogServiceDoesNotEmitForUnchangedCatalog(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	service, err := NewActiveCatalogService(global, global)
	require.NoError(t, err)
	t.Cleanup(service.Close)

	changes := make(chan ActiveInstallationChange, 1)
	unsubscribe, err := service.SubscribeActiveChanges(func(change ActiveInstallationChange) { changes <- change })
	require.NoError(t, err)
	t.Cleanup(unsubscribe)

	data, err := os.ReadFile(settings.Path(global))
	require.NoError(t, err)
	writeSettingsAtomically(t, global, append(data, []byte("\n[future]\nfeature = \"enabled\"\n")...))
	service.cache.Refresh()

	select {
	case change := <-changes:
		t.Fatalf("unexpected active-installation event %#v", change)
	default:
	}
}

func TestActiveCatalogServiceEmitsOrderedPathChangesWithSameActive(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	second := filepath.Join(root, "second", "slt")
	third := filepath.Join(root, "third", "slt")
	service, err := NewActiveCatalogService(global, global)
	require.NoError(t, err)
	t.Cleanup(service.Close)
	changes := make(chan ActiveInstallationChange, 8)
	_, err = service.SubscribeActiveChanges(func(change ActiveInstallationChange) { changes <- change })
	require.NoError(t, err)
	service.mu.Lock()
	generation := service.generation
	service.mu.Unlock()
	assert.Zero(t, generation, "initial load must not emit")
	assert.Empty(t, changes)

	for index, test := range []struct {
		name  string
		paths []string
	}{
		{"add inactive", []string{global, second, third}},
		{"reorder inactive", []string{global, third, second}},
		{"move active within catalog order", []string{third, global, second}},
		{"delete inactive", []string{third, global}},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Write atomically: the settings watcher runs concurrently, and a plain
			// os.WriteFile truncates first, so the watcher can read an empty file
			// and trigger a first-run migration that rewrites the catalog to
			// just the default path.
			section := settings.InstallationsSection{Active: global}
			for _, path := range test.paths {
				section.Entries = append(section.Entries, settings.InstallationEntry{Path: path})
			}
			require.NoError(t, settings.SetInstallations(global, section))
			service.cache.Refresh()
			select {
			case change := <-changes:
				assert.Equal(t, global, change.Active)
				assert.EqualValues(t, index+1, change.Generation)
				require.Equal(t, test.paths, change.Paths)
				// A subscriber must not be able to mutate the comparison baseline.
				change.Paths[0] = "subscriber changed its snapshot"
			case <-time.After(2 * time.Second):
				t.Fatal("timed out waiting for catalog-only event")
			}
			active, err := service.Active()
			require.NoError(t, err)
			assert.Equal(t, global, active)

			// Rewriting/reloading an identical validated snapshot stays silent.
			require.NoError(t, settings.SetInstallations(global, section))
			require.NoError(t, service.refresh(true))
			select {
			case change := <-changes:
				t.Fatalf("unchanged catalog emitted %#v", change)
			default:
			}
			service.mu.Lock()
			generation := service.generation
			service.mu.Unlock()
			assert.EqualValues(t, index+1, generation)
		})
	}
}

func TestActiveCatalogServiceEmitsCatalogOnlyChangeAfterMalformedRecovery(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	other := filepath.Join(root, "other", "slt")
	// Recovery removes an inactive entry but keeps the same active path.
	require.NoError(t, os.MkdirAll(global, 0o755))
	recovered := []byte(fmt.Sprintf("[installations]\nactive = %q\n[[installations.entries]]\npath = %q\n", global, global))
	initial := string(recovered) + fmt.Sprintf("[[installations.entries]]\npath = %q\n", other)
	require.NoError(t, os.WriteFile(settings.Path(global), []byte(initial), 0o600))
	service, err := NewActiveCatalogService(global, global)
	require.NoError(t, err)
	t.Cleanup(service.Close)
	changes := make(chan ActiveInstallationChange, 4)
	_, err = service.SubscribeActiveChanges(func(change ActiveInstallationChange) { changes <- change })
	require.NoError(t, err)
	writeSettingsAtomically(t, global, []byte("invalid = ["))
	// Observe the on-disk snapshot directly: waiting on fsnotify alone is flaky on CI.
	service.cache.Refresh()
	_, err = service.Active()
	require.Error(t, err)
	assert.Empty(t, changes, "invalid snapshots must not emit")
	writeSettingsAtomically(t, global, recovered)
	service.cache.Refresh()
	select {
	case change := <-changes:
		assert.Equal(t, global, change.Active)
		assert.Equal(t, []string{global}, change.Paths)
		assert.EqualValues(t, 1, change.Generation)
	case <-time.After(2 * time.Second):
		t.Fatal("missing catalog-only event after recovery")
	}
}

func TestActiveCatalogServiceRepairsBeforeEmitting(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
	service, err := NewActiveCatalogService(global, global)
	require.NoError(t, err)
	t.Cleanup(service.Close)

	changes := make(chan ActiveInstallationChange, 1)
	unsubscribe, err := service.SubscribeActiveChanges(func(change ActiveInstallationChange) { changes <- change })
	require.NoError(t, err)
	t.Cleanup(unsubscribe)

	relative := filepath.Join("relative", "slt")
	require.NoError(t, settings.SetInstallations(global, settings.InstallationsSection{
		Active:  relative,
		Entries: []settings.InstallationEntry{{Path: relative}},
	}))

	want, err := filepath.Abs(relative)
	require.NoError(t, err)
	select {
	case change := <-changes:
		assert.Equal(t, want, change.Active)
		assert.EqualValues(t, 1, change.Generation)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for repaired active-installation event")
	}
}

func TestActiveCatalogService_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "constructors and nil or closed service guards",
			run: func(t *testing.T) {
				_, err := NewActiveCatalogService("", "")
				require.ErrorContains(t, err, "settings directory is empty")

				global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
				_, err = NewActiveCatalogService(global, "")
				require.ErrorContains(t, err, "default path is empty")

				var nilService *ActiveCatalogService
				_, err = nilService.Active()
				require.ErrorContains(t, err, "nil service")
				_, err = nilService.SubscribeActiveChanges(func(ActiveInstallationChange) {})
				require.ErrorContains(t, err, "nil service")
				nilService.Close()

				service, err := NewActiveCatalogService(global, global)
				require.NoError(t, err)
				_, err = service.SubscribeActiveChanges(nil)
				require.ErrorContains(t, err, "callback is nil")

				service.Close()
				service.Close()
				_, err = service.Active()
				require.ErrorContains(t, err, "closed")
				_, err = service.SubscribeActiveChanges(func(ActiveInstallationChange) {})
				require.ErrorContains(t, err, "closed")

				unloaded := &ActiveCatalogService{}
				_, err = unloaded.Active()
				require.ErrorContains(t, err, "catalog is not loaded")

				invokeActiveInstallationCallback(func(ActiveInstallationChange) {
					panic("subscriber panic")
				}, ActiveInstallationChange{Active: "x"})
			},
		},
		{
			name: "refresh ignores updates after closed and recovers logging paths",
			run: func(t *testing.T) {
				global := filepath.Join(slttestlib.TempDir(t), "global", "slt")
				service, err := NewActiveCatalogService(global, global)
				require.NoError(t, err)
				t.Cleanup(service.Close)

				service.mu.Lock()
				service.closed = true
				service.mu.Unlock()
				require.NoError(t, service.refresh(true))
			},
		},
		{
			name: "loadValidatedCatalog surfaces repair and save failures",
			run: func(t *testing.T) {
				root := slttestlib.TempDir(t)
				global := filepath.Join(root, "global", "slt")
				parent := filepath.Join(root, "parent")
				child := filepath.Join(parent, "child")
				require.NoError(t, os.MkdirAll(global, 0o755))
				content := fmt.Sprintf(
					"[installations]\nactive = %q\n[[installations.entries]]\npath = %q\n[[installations.entries]]\npath = %q\n",
					parent, parent, child,
				)
				require.NoError(t, os.WriteFile(settings.Path(global), []byte(content), 0o600))
				_, err := NewActiveCatalogService(global, global)
				require.ErrorContains(t, err, "overlap")

				relRoot := filepath.Join(slttestlib.TempDir(t), "rel-global", "slt")
				require.NoError(t, os.MkdirAll(relRoot, 0o755))
				relative := filepath.Join("relative-kit", "slt")
				relContent := fmt.Sprintf(
					"[installations]\nactive = %q\n[[installations.entries]]\npath = %q\n",
					relative, relative,
				)
				require.NoError(t, os.WriteFile(settings.Path(relRoot), []byte(relContent), 0o600))
				cache, err := settings.NewInstallationsCache(relRoot)
				require.NoError(t, err)
				t.Cleanup(cache.Close)
				_, err = cache.LoadOrMigrate(relRoot)
				require.NoError(t, err)
				require.NoError(t, os.Remove(settings.Path(relRoot)))
				require.NoError(t, os.Mkdir(settings.Path(relRoot), 0o755))

				svc := &ActiveCatalogService{
					manager:     &installations{settingsDir: relRoot, fs: osFilesystem{}},
					cache:       cache,
					defaultPath: relRoot,
					subscribers: map[uint64]ActiveInstallationCallback{},
				}
				_, err = svc.loadValidatedCatalog()
				require.Error(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
