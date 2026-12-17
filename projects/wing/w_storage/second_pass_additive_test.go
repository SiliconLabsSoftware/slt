/*******************************************************************************
 * @file
 * @brief Tests storage metadata, malformed paths, lock contention, and cleanup.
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

package w_storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	slttestlib "slt/slt_test_lib"
)

func secondPassStore(t *testing.T, name string) *DirectoryStorage {
	t.Helper()
	return NewDirectoryStorage(filepath.Join(slttestlib.TempDir(t), name), false)
}

func TestSecondPassMetadataAndMalformedPaths(t *testing.T) {
	ds := secondPassStore(t, "metadata")

	if got := ds.Directory(); got != ds.directory {
		t.Fatalf("Directory() = %q, want %q", got, ds.directory)
	}
	if age, err := ds.SinceLastTouch(); err != nil || age != -1 {
		t.Fatalf("SinceLastTouch() on missing file = %v, %v", age, err)
	}

	ds.touchFile = "\x00"
	if _, err := ds.SinceLastTouch(); err == nil {
		t.Fatal("SinceLastTouch() accepted a malformed path")
	}
	ds.lockFile = "\x00"
	if _, _, err := ds.CheckLock(); err == nil {
		t.Fatal("CheckLock() accepted a malformed path")
	}
}

func TestSecondPassListErrorsAndLegacyNames(t *testing.T) {
	root := slttestlib.TempDir(t)
	notDirectory := filepath.Join(root, "plain-file")
	if err := os.WriteFile(notDirectory, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDirectoryStorage(notDirectory, false).List(); err == nil {
		t.Fatal("List() succeeded when storage path was a file")
	}

	ds := secondPassStore(t, "list-legacy")
	if err := os.MkdirAll(ds.directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ds.directory, "%zz.json"), []byte("legacy"), 0o644); err != nil {
		t.Fatal(err)
	}
	keys, err := ds.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0] != "%zz" {
		t.Fatalf("List() = %v, want legacy key %%zz", keys)
	}
}

func TestSecondPassLockReleaseContentionAndExpiry(t *testing.T) {
	const (
		waitTimeout  = 200 * time.Millisecond
		pollInterval = 20 * time.Millisecond
	)

	t.Run("defaults", func(t *testing.T) {
		ds := secondPassStore(t, "default-timing")
		if ds.lockWaitTimeout != DefaultLockWaitTimeout || ds.lockPollInterval != DefaultLockPollInterval {
			t.Fatalf("defaults = %v/%v, want %v/%v",
				ds.lockWaitTimeout, ds.lockPollInterval, DefaultLockWaitTimeout, DefaultLockPollInterval)
		}
		ds.SetLockTiming(0, -1)
		if ds.lockWaitTimeout != DefaultLockWaitTimeout || ds.lockPollInterval != DefaultLockPollInterval {
			t.Fatal("SetLockTiming() applied non-positive values")
		}
		ds.SetLockTiming(waitTimeout, pollInterval)
		if ds.lockWaitTimeout != waitTimeout || ds.lockPollInterval != pollInterval {
			t.Fatalf("SetLockTiming() = %v/%v, want %v/%v",
				ds.lockWaitTimeout, ds.lockPollInterval, waitTimeout, pollInterval)
		}
	})

	t.Run("zero-fields-fall-back-to-defaults", func(t *testing.T) {
		ds := &DirectoryStorage{lockFile: filepath.Join(slttestlib.TempDir(t), ".lock")}
		// No lock file exists, so this returns before sleeping; it must not loop forever
		// or divide by a zero interval.
		if err := ds.waitForLockRelease(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("release", func(t *testing.T) {
		ds := secondPassStore(t, "released-lock")
		ds.SetLockTiming(10*time.Second, pollInterval)
		if err := ds.CreateLock(); err != nil {
			t.Fatal(err)
		}
		releaseAfter := 3 * pollInterval
		go func() {
			time.Sleep(releaseAfter)
			_ = os.Remove(ds.lockFile)
		}()
		start := time.Now()
		if err := ds.waitForLockRelease(); err != nil {
			t.Fatal(err)
		}
		// Lower bound: the lock was held for releaseAfter, so the wait cannot finish sooner.
		// Upper bound: well below the 10s timeout proves the release, not expiry, ended the wait.
		if elapsed := time.Since(start); elapsed < releaseAfter || elapsed > 5*time.Second {
			t.Fatalf("waitForLockRelease() waited %v", elapsed)
		}
	})

	t.Run("expiry-clears-lock", func(t *testing.T) {
		ds := secondPassStore(t, "expired-lock")
		ds.SetLockTiming(waitTimeout, pollInterval)
		if err := ds.CreateLock(); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		if err := ds.waitForLockRelease(); err != nil {
			t.Fatal(err)
		}
		// time.Sleep never returns early, so the wait is at least waitTimeout. There is no
		// tight upper bound: on a loaded CI host each poll can overshoot significantly.
		if elapsed := time.Since(start); elapsed < waitTimeout {
			t.Fatalf("expiry wait took %v, want >= %v", elapsed, waitTimeout)
		}
		if locked, _, err := ds.CheckLock(); err != nil || locked {
			t.Fatalf("expired lock remains: locked=%v err=%v", locked, err)
		}
	})

	t.Run("status-error", func(t *testing.T) {
		ds := secondPassStore(t, "invalid-lock")
		ds.lockFile = "\x00"
		if err := ds.waitForLockRelease(); err == nil {
			t.Fatal("waitForLockRelease() ignored lock status error")
		}
	})
}

func TestSecondPassAutoLockFailureAndCleanup(t *testing.T) {
	t.Run("create-lock-error", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		notDirectory := filepath.Join(root, "plain-file")
		if err := os.WriteFile(notDirectory, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		ds := NewDirectoryStorage(notDirectory, true)
		ds.lockFile = filepath.Join(root, "missing-lock")
		if err := ds.Save("key", JsonData("value")); err == nil {
			t.Fatal("auto-locked Save() succeeded with invalid directory")
		}
	})

	t.Run("operation-error-cleans-lock", func(t *testing.T) {
		ds := secondPassStore(t, "operation-error")
		ds.autoLock = true
		ds.touchFile = "\x00"
		if err := ds.Save("key", JsonData("value")); err == nil {
			t.Fatal("Save() ignored touch error")
		}
		if locked, _, err := ds.CheckLock(); err != nil || locked {
			t.Fatalf("deferred lock cleanup failed: locked=%v err=%v", locked, err)
		}
	})

	t.Run("no-auto-lock-operation", func(t *testing.T) {
		ds := secondPassStore(t, "no-auto-lock")
		called := false
		if err := ds.handleAutoLock(func() error {
			called = true
			return nil
		}); err != nil || !called {
			t.Fatalf("handleAutoLock() = called %v, err %v", called, err)
		}
	})
}

func TestSecondPassCreateAndDeleteLockErrors(t *testing.T) {
	t.Run("mkdir", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		notDirectory := filepath.Join(root, "plain-file")
		if err := os.WriteFile(notDirectory, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := NewDirectoryStorage(notDirectory, false).CreateLock(); err == nil {
			t.Fatal("CreateLock() succeeded beneath a file")
		}
	})

	t.Run("write", func(t *testing.T) {
		ds := secondPassStore(t, "lock-is-directory")
		if err := os.MkdirAll(ds.lockFile, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := ds.CreateLock(); err == nil {
			t.Fatal("CreateLock() overwrote a directory")
		}
	})

	t.Run("retry-failure", func(t *testing.T) {
		ds := secondPassStore(t, "undeletable-lock")
		if err := os.MkdirAll(filepath.Join(ds.lockFile, "child"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := ds.DeleteLock(); err == nil {
			t.Fatal("DeleteLock() removed a non-empty directory as a file")
		}
	})
}

func TestSecondPassInternalSaveAndLoadErrors(t *testing.T) {
	t.Run("save-mkdir", func(t *testing.T) {
		root := slttestlib.TempDir(t)
		notDirectory := filepath.Join(root, "plain-file")
		if err := os.WriteFile(notDirectory, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := NewDirectoryStorage(notDirectory, false).internalSave("key", JsonData("value")); err == nil {
			t.Fatal("internalSave() succeeded beneath a file")
		}
	})

	t.Run("save-write", func(t *testing.T) {
		ds := secondPassStore(t, "save-write")
		if err := os.MkdirAll(ds.keyToFileName("key"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := ds.internalSave("key", JsonData("value")); err == nil {
			t.Fatal("internalSave() overwrote a directory")
		}
	})

	t.Run("load-encoded", func(t *testing.T) {
		ds := secondPassStore(t, "load-encoded")
		if err := os.MkdirAll(ds.keyToFileName("key"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := ds.internalLoad("key"); err == nil {
			t.Fatal("internalLoad() read an encoded directory")
		}
	})

	t.Run("load-legacy", func(t *testing.T) {
		ds := secondPassStore(t, "load-legacy")
		if err := os.MkdirAll(ds.keyToFileNameLegacy("legacy key"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := ds.internalLoad("legacy key"); err == nil {
			t.Fatal("internalLoad() read a legacy directory")
		}
	})
}

func TestSecondPassInternalDeleteBranches(t *testing.T) {
	t.Run("encoded-remove-error", func(t *testing.T) {
		ds := secondPassStore(t, "delete-encoded-error")
		if err := os.MkdirAll(filepath.Join(ds.keyToFileName("key"), "child"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := ds.internalDelete("key"); err == nil {
			t.Fatal("internalDelete() removed a non-empty encoded directory as a file")
		}
	})

	t.Run("encoded-touch-error", func(t *testing.T) {
		ds := secondPassStore(t, "delete-encoded-touch")
		if err := os.MkdirAll(ds.directory, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ds.keyToFileName("key"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		ds.touchFile = "\x00"
		if err := ds.internalDelete("key"); err == nil {
			t.Fatal("internalDelete() ignored encoded touch error")
		}
	})

	t.Run("legacy-success", func(t *testing.T) {
		ds := secondPassStore(t, "delete-legacy")
		if err := os.MkdirAll(ds.directory, 0o755); err != nil {
			t.Fatal(err)
		}
		key := "legacy key"
		if err := os.WriteFile(ds.keyToFileNameLegacy(key), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := ds.internalDelete(key); err != nil {
			t.Fatal(err)
		}
		if ds.Exists(key) {
			t.Fatal("legacy file survived internalDelete()")
		}
	})

	t.Run("legacy-remove-error", func(t *testing.T) {
		ds := secondPassStore(t, "delete-legacy-error")
		key := "legacy key"
		if err := os.MkdirAll(filepath.Join(ds.keyToFileNameLegacy(key), "child"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := ds.internalDelete(key); err == nil {
			t.Fatal("internalDelete() removed a non-empty legacy directory as a file")
		}
	})

	t.Run("legacy-touch-error", func(t *testing.T) {
		ds := secondPassStore(t, "delete-legacy-touch")
		if err := os.MkdirAll(ds.directory, 0o755); err != nil {
			t.Fatal(err)
		}
		key := "legacy key"
		if err := os.WriteFile(ds.keyToFileNameLegacy(key), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		ds.touchFile = "\x00"
		if err := ds.internalDelete(key); err == nil {
			t.Fatal("internalDelete() ignored legacy touch error")
		}
	})

	t.Run("malformed-legacy-remove", func(t *testing.T) {
		ds := secondPassStore(t, "delete-malformed")
		if err := ds.internalDelete("\x00"); err == nil {
			t.Fatal("internalDelete() accepted malformed legacy path")
		}
	})
}

func TestSecondPassDeleteAllMalformedPath(t *testing.T) {
	ds := NewDirectoryStorage("\x00", false)
	if err := ds.internalDeleteAll(); err == nil {
		t.Fatal("internalDeleteAll() accepted malformed path")
	}
}
