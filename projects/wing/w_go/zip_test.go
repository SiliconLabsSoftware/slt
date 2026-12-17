/*******************************************************************************
 * @file
 * @brief Tests creation of ZIP archives.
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

package w_go

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestZipRoundTrip(t *testing.T) {
	source := slttestlib.TempDir(t)
	slttestlib.CreateTestFile(t, filepath.Join(source, "root.txt"), "root contents")
	slttestlib.CreateTestFile(t, filepath.Join(source, "nested", "child.txt"), "child contents")

	archiveDirectory := slttestlib.TempDir(t)
	archive := filepath.Join(archiveDirectory, "fixture.zip")
	if err := Zip(source, archive); err != nil {
		t.Fatalf("Zip failed: %v", err)
	}

	listed, err := ListZipFiles(archive, "destination")
	if err != nil {
		t.Fatalf("ListZipFiles failed: %v", err)
	}
	sort.Strings(listed)
	wantListed := []string{
		filepath.Join("destination", "nested", "child.txt"),
		filepath.Join("destination", "root.txt"),
	}
	for i := range wantListed {
		if listed[i] != wantListed[i] {
			t.Fatalf("listed files = %#v, want %#v", listed, wantListed)
		}
	}

	firstFolder, err := GetFolderFromZip(archive)
	if err != nil {
		t.Fatalf("GetFolderFromZip failed: %v", err)
	}
	if firstFolder != "nested" {
		t.Fatalf("first folder = %q, want nested", firstFolder)
	}

	SetCancelToken(false)
	t.Cleanup(func() { SetCancelToken(false) })
	destination := slttestlib.TempDir(t)
	if err := Unzip(archive, destination); err != nil {
		t.Fatalf("Unzip failed: %v", err)
	}

	assertFileContent(t, filepath.Join(destination, "root.txt"), "root contents")
	assertFileContent(t, filepath.Join(destination, "nested", "child.txt"), "child contents")
}

func TestZipAndUnzipErrors(t *testing.T) {
	root := slttestlib.TempDir(t)
	if err := Zip(filepath.Join(root, "missing"), filepath.Join(root, "missing.zip")); err == nil {
		t.Fatal("Zip unexpectedly accepted a missing source directory")
	}
	absentArchive := filepath.Join(root, "absent.zip")
	if err := Unzip(absentArchive, filepath.Join(root, "output")); err == nil {
		t.Fatal("Unzip unexpectedly accepted a missing archive")
	}
	if _, err := GetFolderFromZip(absentArchive); err == nil {
		t.Fatal("GetFolderFromZip unexpectedly accepted a missing archive")
	}
	if _, err := ListZipFiles(absentArchive, root); err == nil {
		t.Fatal("ListZipFiles unexpectedly accepted a missing archive")
	}
}

func assertFileContent(t *testing.T, path string, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(got) != want {
		t.Fatalf("%s content = %q, want %q", path, got, want)
	}
}
