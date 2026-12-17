/*******************************************************************************
 * @file
 * @brief Tests subscription to settings file changes across atomic replacements.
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

package settings

import (
	"errors"
	"os"
	"path/filepath"
	slttestlib "slt/slt_test_lib"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/stretchr/testify/require"
)

func TestSubscribeFileChangesObservesAtomicReplacement(t *testing.T) {
	// Drive events through the fake watcher so this unit test does not depend
	// on a live os.Rename while Windows briefly locks settings.toml (AV /
	// indexer → "Access is denied" under Jenkins load).
	originalWatcher := newSettingsWatcher
	watcher := newFakeSettingsWatcher()
	newSettingsWatcher = func() (settingsWatcher, error) { return watcher, nil }
	t.Cleanup(func() { newSettingsWatcher = originalWatcher })

	dir := slttestlib.TempDir(t)
	path := Path(dir)
	require.NoError(t, os.WriteFile(path, []byte("before\n"), 0o600))

	changes := make(chan uint64, 2)
	unsubscribe, err := SubscribeFileChanges(dir, func(revision uint64) { changes <- revision })
	require.NoError(t, err)
	t.Cleanup(unsubscribe)
	waitForFakeWatcher(t, watcher)

	// Mimic atomic replacement: new bytes on disk, then the parent-dir
	// rename/create event fsnotify would deliver for tmp→settings.toml.
	require.NoError(t, os.WriteFile(path, []byte("after\n"), 0o600))
	watcher.events <- fsnotify.Event{Name: path, Op: fsnotify.Rename | fsnotify.Create}
	assertRevision(t, changes, 1)
	assertNoRevision(t, changes)
}

func TestSettingsMonitorCoalescesDuplicateAtomicReplacementEvents(t *testing.T) {
	dir := slttestlib.TempDir(t)
	path := Path(dir)
	require.NoError(t, os.WriteFile(path, []byte("before\n"), 0o600))

	changes := make(chan uint64, 2)
	monitor := &settingsMonitor{
		path:        path,
		fingerprint: fingerprintSettingsFile(path),
		subscribers: map[uint64]FileChangeCallback{
			1: func(revision uint64) { changes <- revision },
		},
	}

	require.NoError(t, atomicWrite(path, []byte("after\n")))
	monitor.publish() // startup reconciliation or the first fsnotify event
	monitor.publish() // delayed duplicate fsnotify event

	assertRevision(t, changes, 1)
	assertNoRevision(t, changes)
}

func TestSubscribeFileChangesSharesOneRevisionAcrossSubscribers(t *testing.T) {
	originalWatcher := newSettingsWatcher
	watcher := newFakeSettingsWatcher()
	newSettingsWatcher = func() (settingsWatcher, error) { return watcher, nil }
	t.Cleanup(func() { newSettingsWatcher = originalWatcher })

	dir := slttestlib.TempDir(t)
	path := Path(dir)
	require.NoError(t, os.WriteFile(path, []byte("before\n"), 0o600))

	first := make(chan uint64, 1)
	second := make(chan uint64, 1)
	unsubscribeFirst, err := SubscribeFileChanges(dir, func(revision uint64) { first <- revision })
	require.NoError(t, err)
	t.Cleanup(unsubscribeFirst)
	unsubscribeSecond, err := SubscribeFileChanges(dir, func(revision uint64) { second <- revision })
	require.NoError(t, err)
	t.Cleanup(unsubscribeSecond)
	waitForFakeWatcher(t, watcher)

	require.NoError(t, os.WriteFile(path, []byte("after\n"), 0o600))
	watcher.events <- fsnotify.Event{Name: path, Op: fsnotify.Rename | fsnotify.Create}
	assertRevision(t, first, 1)
	assertRevision(t, second, 1)
}

func TestSubscribeFileChangesPollingFallback(t *testing.T) {
	originalWatcher := newSettingsWatcher
	originalInterval := settingsPollInterval
	newSettingsWatcher = func() (settingsWatcher, error) { return nil, errors.New("watch unavailable") }
	settingsPollInterval = 10 * time.Millisecond
	t.Cleanup(func() {
		newSettingsWatcher = originalWatcher
		settingsPollInterval = originalInterval
	})

	dir := slttestlib.TempDir(t)
	path := Path(dir)
	require.NoError(t, os.WriteFile(path, []byte("before\n"), 0o600))
	changes := make(chan uint64, 1)
	unsubscribe, err := SubscribeFileChanges(dir, func(revision uint64) { changes <- revision })
	require.NoError(t, err)
	t.Cleanup(unsubscribe)

	require.NoError(t, atomicWrite(path, []byte("after\n")))
	assertRevision(t, changes, 1)
}

func TestSubscribeFileChangesPollingFallbackAfterWatcherError(t *testing.T) {
	originalWatcher := newSettingsWatcher
	originalInterval := settingsPollInterval
	watcher := newFakeSettingsWatcher()
	newSettingsWatcher = func() (settingsWatcher, error) { return watcher, nil }
	settingsPollInterval = 10 * time.Millisecond
	t.Cleanup(func() {
		newSettingsWatcher = originalWatcher
		settingsPollInterval = originalInterval
	})

	dir := slttestlib.TempDir(t)
	path := Path(dir)
	require.NoError(t, os.WriteFile(path, []byte("before\n"), 0o600))
	changes := make(chan uint64, 1)
	unsubscribe, err := SubscribeFileChanges(dir, func(revision uint64) { changes <- revision })
	require.NoError(t, err)
	t.Cleanup(unsubscribe)
	waitForFakeWatcher(t, watcher)

	watcher.errors <- errors.New("watch stopped")
	require.NoError(t, atomicWrite(path, []byte("after\n")))
	assertRevision(t, changes, 1)
}

func TestSubscribeFileChangesPollingFallbackAfterWatcherStops(t *testing.T) {
	originalWatcher := newSettingsWatcher
	originalInterval := settingsPollInterval
	watcher := newFakeSettingsWatcher()
	newSettingsWatcher = func() (settingsWatcher, error) { return watcher, nil }
	settingsPollInterval = 10 * time.Millisecond
	t.Cleanup(func() {
		newSettingsWatcher = originalWatcher
		settingsPollInterval = originalInterval
	})

	dir := slttestlib.TempDir(t)
	path := Path(dir)
	require.NoError(t, os.WriteFile(path, []byte("before\n"), 0o600))
	changes := make(chan uint64, 1)
	unsubscribe, err := SubscribeFileChanges(dir, func(revision uint64) { changes <- revision })
	require.NoError(t, err)
	t.Cleanup(unsubscribe)
	waitForFakeWatcher(t, watcher)

	close(watcher.events)
	require.NoError(t, atomicWrite(path, []byte("after\n")))
	assertRevision(t, changes, 1)
}

func TestSubscribeFileChangesRejectsNilCallback(t *testing.T) {
	unsubscribe, err := SubscribeFileChanges(slttestlib.TempDir(t), nil)
	require.Nil(t, unsubscribe)
	require.ErrorContains(t, err, "callback is nil")
}

func TestSubscribeFileChangesRejectsEmptyDirectory(t *testing.T) {
	unsubscribe, err := SubscribeFileChanges("", func(uint64) {})
	require.Nil(t, unsubscribe)
	require.ErrorContains(t, err, "settings directory is empty")
}

func TestSubscribeFileChangesUnsubscribeStopsDelivery(t *testing.T) {
	dir := slttestlib.TempDir(t)
	path := Path(dir)
	require.NoError(t, os.WriteFile(path, []byte("before\n"), 0o600))
	changes := make(chan uint64, 1)
	unsubscribe, err := SubscribeFileChanges(dir, func(revision uint64) { changes <- revision })
	require.NoError(t, err)
	unsubscribe()
	unsubscribe()

	require.NoError(t, atomicWrite(path, []byte("after\n")))
	assertNoRevision(t, changes)
}

func assertRevision(t *testing.T, changes <-chan uint64, want uint64) {
	t.Helper()
	select {
	case got := <-changes:
		require.Equal(t, want, got)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for settings change")
	}
}

func assertNoRevision(t *testing.T, changes <-chan uint64) {
	t.Helper()
	select {
	case got := <-changes:
		t.Fatalf("unexpected settings change revision %d", got)
	case <-time.After(150 * time.Millisecond):
	}
}

type fakeSettingsWatcher struct {
	events       chan fsnotify.Event
	errors       chan error
	watching     chan struct{}
	watchingOnce sync.Once
}

func newFakeSettingsWatcher() *fakeSettingsWatcher {
	return &fakeSettingsWatcher{
		events:   make(chan fsnotify.Event),
		errors:   make(chan error, 1),
		watching: make(chan struct{}),
	}
}

func (w *fakeSettingsWatcher) Add(string) error { return nil }
func (w *fakeSettingsWatcher) Close() error     { return nil }
func (w *fakeSettingsWatcher) Events() <-chan fsnotify.Event {
	// Events is first requested only after startup reconciliation has
	// completed and the monitor has entered its watch loop.
	w.watchingOnce.Do(func() { close(w.watching) })
	return w.events
}
func (w *fakeSettingsWatcher) Errors() <-chan error { return w.errors }

func waitForFakeWatcher(t *testing.T, watcher *fakeSettingsWatcher) {
	t.Helper()
	select {
	case <-watcher.watching:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for settings watcher")
	}
}

func TestSameSettingsFile(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "settings.toml")
	require.True(t, sameSettingsFile(path, filepath.Clean(path)))
}
