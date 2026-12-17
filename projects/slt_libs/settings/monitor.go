/*******************************************************************************
 * @file
 * @brief Subscription to settings file changes across atomic replacements.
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

// Package settings — cross-platform settings.toml change monitoring.
package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"slt/slt_libs/logger"
)

const settingsWatchDebounce = 50 * time.Millisecond

var settingsPollInterval = time.Second

// FileChangeCallback receives a monotonically increasing revision for one
// watched settings.toml. It must return promptly. Callbacks run outside the
// monitor lock, so subscribing code may safely unsubscribe or subscribe again.
type FileChangeCallback func(revision uint64)

// settingsWatcher is a narrow seam around fsnotify for monitor tests.
type settingsWatcher interface {
	Add(name string) error
	Close() error
	Events() <-chan fsnotify.Event
	Errors() <-chan error
}

type fsnotifyWatcher struct {
	*fsnotify.Watcher
}

func (w fsnotifyWatcher) Events() <-chan fsnotify.Event { return w.Watcher.Events }
func (w fsnotifyWatcher) Errors() <-chan error          { return w.Watcher.Errors }

var newSettingsWatcher = func() (settingsWatcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	return fsnotifyWatcher{Watcher: w}, nil
}

// settingsMonitorRegistry shares one parent-directory monitor between all
// subscribers for the same settings directory. A monitor stops when its last
// subscriber unsubscribes, so tests and short-lived callers do not leak a
// goroutine or an OS watch handle.
var settingsMonitorRegistry = struct {
	sync.Mutex
	monitors map[string]*settingsMonitor
}{
	monitors: make(map[string]*settingsMonitor),
}

type settingsMonitor struct {
	dir  string
	path string

	mu          sync.Mutex
	subscribers map[uint64]FileChangeCallback
	nextID      uint64
	revision    uint64
	done        chan struct{}
	fingerprint settingsFileFingerprint
}

type settingsFileFingerprint struct {
	exists bool
	size   int64
	mtime  int64
	err    string
}

// SubscribeFileChanges subscribes to raw changes of <sltDir>/settings.toml.
//
// The parent directory is watched rather than the file, because settings
// mutations replace settings.toml atomically. A polling fallback preserves
// change detection when an OS watch cannot be created or stops unexpectedly.
// The returned function is idempotent and releases the monitor when it was the
// final subscription. No callback is made for the initial file state.
func SubscribeFileChanges(sltDir string, callback FileChangeCallback) (func(), error) {
	if callback == nil {
		return nil, fmt.Errorf("SubscribeFileChanges: callback is nil")
	}
	dir, key, err := normalizeSettingsDir(sltDir)
	if err != nil {
		return nil, err
	}

	settingsMonitorRegistry.Lock()
	m := settingsMonitorRegistry.monitors[key]
	if m == nil {
		m = &settingsMonitor{
			dir:         dir,
			path:        Path(dir),
			subscribers: make(map[uint64]FileChangeCallback),
			done:        make(chan struct{}),
		}
		m.fingerprint = fingerprintSettingsFile(m.path)
		settingsMonitorRegistry.monitors[key] = m
		go m.run()
	}
	m.mu.Lock()
	m.nextID++
	id := m.nextID
	m.subscribers[id] = callback
	m.mu.Unlock()
	settingsMonitorRegistry.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() { unsubscribeFileChanges(key, m, id) })
	}, nil
}

func unsubscribeFileChanges(key string, m *settingsMonitor, id uint64) {
	settingsMonitorRegistry.Lock()
	defer settingsMonitorRegistry.Unlock()

	m.mu.Lock()
	delete(m.subscribers, id)
	empty := len(m.subscribers) == 0
	if empty && settingsMonitorRegistry.monitors[key] == m {
		delete(settingsMonitorRegistry.monitors, key)
		close(m.done)
	}
	m.mu.Unlock()
}

// normalizeSettingsDir returns an absolute directory and a comparison key that
// follows host path semantics. The key permits Windows callers using different
// path casing to share one monitor/cache instance.
func normalizeSettingsDir(sltDir string) (dir, key string, err error) {
	if strings.TrimSpace(sltDir) == "" {
		return "", "", fmt.Errorf("SubscribeFileChanges: settings directory is empty")
	}
	dir, err = filepath.Abs(filepath.Clean(sltDir))
	if err != nil {
		return "", "", fmt.Errorf("SubscribeFileChanges: resolve settings directory: %w", err)
	}
	key = dir
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	return dir, key, nil
}

func (m *settingsMonitor) run() {
	w, err := newSettingsWatcher()
	if err == nil {
		if err = w.Add(m.dir); err == nil {
			logger.Log("settings monitor: watching %s", m.path)
			// A replacement can happen between the initial fingerprint and the
			// parent-directory watch becoming active. Close that startup window
			// before relying on fsnotify events alone.
			m.publish()
			m.watch(w)
			return
		}
		_ = w.Close()
	}
	logger.Log("settings monitor: fsnotify unavailable for %s; using polling fallback: %v", m.path, err)
	m.poll()
}

// watch coalesces the several create/rename/write events generated by one
// atomic replacement into one revision. If fsnotify reports an error or closes
// either channel, control falls back to polling rather than losing updates.
func (m *settingsMonitor) watch(w settingsWatcher) {
	defer w.Close()

	var timer *time.Timer
	var timerC <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()

	schedule := func() {
		if timer == nil {
			timer = time.NewTimer(settingsWatchDebounce)
			timerC = timer.C
			return
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(settingsWatchDebounce)
	}

	for {
		select {
		case <-m.done:
			return
		case event, ok := <-w.Events():
			if !ok {
				logger.Log("settings monitor: watcher closed for %s; using polling fallback", m.path)
				m.poll()
				return
			}
			if sameSettingsFile(event.Name, m.path) {
				schedule()
			}
		case _, ok := <-w.Errors():
			if !ok {
				logger.Log("settings monitor: watcher error channel closed for %s; using polling fallback", m.path)
				m.poll()
				return
			}
			logger.Log("settings monitor: watcher error for %s; using polling fallback", m.path)
			m.poll()
			return
		case <-timerC:
			m.publish()
			timer = nil
			timerC = nil
		}
	}
}

func (m *settingsMonitor) poll() {
	ticker := time.NewTicker(settingsPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.done:
			return
		case <-ticker.C:
			m.publish()
		}
	}
}

func (m *settingsMonitor) publish() {
	current := fingerprintSettingsFile(m.path)
	if current == m.fingerprint {
		return
	}
	m.fingerprint = current

	m.mu.Lock()
	m.revision++
	revision := m.revision
	callbacks := make([]FileChangeCallback, 0, len(m.subscribers))
	for _, callback := range m.subscribers {
		callbacks = append(callbacks, callback)
	}
	m.mu.Unlock()
	logger.Log("settings monitor: detected settings.toml change: %s (revision %d)", m.path, revision)

	for _, callback := range callbacks {
		invokeFileChangeCallback(callback, revision)
	}
}

func invokeFileChangeCallback(callback FileChangeCallback, revision uint64) {
	defer func() { _ = recover() }()
	callback(revision)
}

func sameSettingsFile(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func fingerprintSettingsFile(path string) settingsFileFingerprint {
	info, err := os.Stat(path)
	if err == nil {
		return settingsFileFingerprint{exists: true, size: info.Size(), mtime: info.ModTime().UnixNano()}
	}
	if os.IsNotExist(err) {
		return settingsFileFingerprint{}
	}
	return settingsFileFingerprint{err: err.Error()}
}
