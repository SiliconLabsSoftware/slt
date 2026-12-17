/*******************************************************************************
 * @file
 * @brief Tests directory storage lifecycle and URI component handling.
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

func TestDirectoryStorageResidualLifecycle(t *testing.T) {
	dir := filepath.Join(slttestlib.TempDir(t), "store")
	ds := NewDirectoryStorage(dir, false)
	if ds.Directory() != dir {
		t.Fatalf("Directory() = %q, want %q", ds.Directory(), dir)
	}
	if age, err := ds.SinceLastTouch(); err != nil || age != -1 {
		t.Fatalf("missing touch age = %v, %v", age, err)
	}
	if keys, err := ds.List(); err != nil || len(keys) != 0 {
		t.Fatalf("empty List() = %v, %v", keys, err)
	}
	if ds.Exists("missing") {
		t.Fatal("missing key unexpectedly exists")
	}

	if err := ds.Save("encoded key", JsonData("value")); err != nil {
		t.Fatal(err)
	}
	if !ds.Exists("encoded key") {
		t.Fatal("saved encoded key does not exist")
	}
	if age, err := ds.SinceLastTouch(); err != nil || age < 0 || age > time.Second {
		t.Fatalf("touch age = %v, %v", age, err)
	}

	before, err := os.Stat(ds.touchFile)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := ds.Save("second", JsonData("other")); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(ds.touchFile)
	if err != nil {
		t.Fatal(err)
	}
	if after.ModTime().Before(before.ModTime()) {
		t.Fatal("touch modification time moved backwards")
	}

	legacyKey := "legacy"
	legacyPath := ds.keyToFileNameLegacy(legacyKey)
	if err := os.WriteFile(legacyPath, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !ds.Exists(legacyKey) {
		t.Fatal("legacy key does not exist")
	}
	if err := ds.Delete(legacyKey); err != nil {
		t.Fatal(err)
	}
	if ds.Exists(legacyKey) {
		t.Fatal("legacy key survived deletion")
	}

	if err := ds.DeleteAll(); err != nil {
		t.Fatal(err)
	}
	if err := ds.DeleteAll(); err != nil {
		t.Fatalf("repeated DeleteAll failed: %v", err)
	}
	if err := ds.DeleteLock(); err != nil {
		t.Fatalf("deleting a missing lock failed: %v", err)
	}
}

func TestURIComponentHelpers(t *testing.T) {
	const key = "spaces / query?& plus+unicode-µ"
	encoded := encodeURIComponent(key)
	decoded, err := decodeURIComponent(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if decoded != key {
		t.Fatalf("round trip = %q, want %q", decoded, key)
	}
	if _, err := decodeURIComponent("%zz"); err == nil {
		t.Fatal("malformed escape unexpectedly decoded")
	}
}
