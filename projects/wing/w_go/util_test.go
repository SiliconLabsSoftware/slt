/*******************************************************************************
 * @file
 * @brief Tests platform detection and filesystem and process helpers.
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
	"runtime"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestPlatformAndOperatingSystemHelpers(t *testing.T) {
	if Platform() != runtime.GOOS {
		t.Fatalf("Platform() = %q, want %q", Platform(), runtime.GOOS)
	}
	if !IsOsMac("darwin") || !IsOsMac("mac") || IsOsMac("windows") {
		t.Fatal("IsOsMac returned unexpected results")
	}
	if !IsOsWindows("windows") || IsOsWindows("linux") {
		t.Fatal("IsOsWindows returned unexpected results")
	}
	if !IsOsLinux("linux") || IsOsLinux("darwin") {
		t.Fatal("IsOsLinux returned unexpected results")
	}
}

func TestIsMatchingLocal(t *testing.T) {
	tests := []struct {
		name string
		os   string
		arch string
		want bool
	}{
		{name: "current OS", os: runtime.GOOS, arch: runtime.GOARCH, want: true},
		{name: "other OS", os: "not-an-os", arch: runtime.GOARCH, want: false},
		{name: "legacy Linux", arch: "linux", want: runtime.GOOS == "linux"},
		{name: "legacy mac", arch: "mac", want: runtime.GOOS == "darwin"},
		{name: "legacy Windows", arch: "windows", want: runtime.GOOS == "windows"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsMatchingLocal(test.os, test.arch); got != test.want {
				t.Fatalf("IsMatchingLocal(%q, %q) = %v, want %v", test.os, test.arch, got, test.want)
			}
		})
	}
}

func TestDirectoryAndFileHelpers(t *testing.T) {
	root := slttestlib.TempDir(t)
	newDirectory := filepath.Join(root, "a", "b")
	if PathExists(newDirectory) {
		t.Fatalf("%s unexpectedly exists", newDirectory)
	}
	if err := EnsureDirectory(newDirectory); err != nil {
		t.Fatalf("EnsureDirectory failed: %v", err)
	}
	if !PathExists(newDirectory) {
		t.Fatalf("%s was not created", newDirectory)
	}
	if err := EnsureDirectory(newDirectory); err != nil {
		t.Fatalf("EnsureDirectory on existing directory failed: %v", err)
	}

	source := filepath.Join(root, "source.txt")
	destination := filepath.Join(root, "destination.txt")
	slttestlib.CreateTestFile(t, source, "copy me")
	if err := CopyFile(source, destination); err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}
	got, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("read copied file: %v", err)
	}
	if string(got) != "copy me" {
		t.Fatalf("copied content = %q, want copy me", got)
	}
	if err := CopyFile(filepath.Join(root, "missing"), destination); err == nil {
		t.Fatal("CopyFile unexpectedly copied a missing source")
	}
}

func TestDoPrintUsesLineConsumer(t *testing.T) {
	var lines []string
	SetLineConsumer(func(line string) {
		lines = append(lines, line)
	})
	t.Cleanup(func() { SetLineConsumer(nil) })

	DoPrint("first")
	DoPrint("second\n")
	if len(lines) != 2 || lines[0] != "first" || lines[1] != "second\n" {
		t.Fatalf("captured lines = %#v", lines)
	}
}

func TestGithubActionsAndBackupFileName(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "true")
	if !IsInsideGithubActions() {
		t.Fatal("IsInsideGithubActions returned false for true")
	}
	t.Setenv("GITHUB_ACTIONS", "false")
	if IsInsideGithubActions() {
		t.Fatal("IsInsideGithubActions returned true for false")
	}

	backup := CreateBackupFileName(filepath.Join("dir", "archive.zip"), 2)
	if filepath.Dir(backup) != "dir" || !strings.HasPrefix(filepath.Base(backup), "archive_") ||
		!strings.HasSuffix(backup, "_2.zip") {
		t.Fatalf("backup filename = %q", backup)
	}
}
