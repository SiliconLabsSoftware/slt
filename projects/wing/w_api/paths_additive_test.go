/*******************************************************************************
 * @file
 * @brief Tests home-relative SDM directories, apack links, and site ordering.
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

package w_api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestMain(m *testing.M) {
	os.Exit(slttestlib.RunTests(m))
}

func TestSilabsAndSdmDirectoriesUseHome(t *testing.T) {
	home := slttestlib.FakeHome(t)
	silabs := SilabsDirectory()
	if want := filepath.Join(home, SilabsRootDirectory); silabs != want {
		t.Fatalf("SilabsDirectory() = %q, want %q", silabs, want)
	}
	if info, err := os.Stat(silabs); err != nil || !info.IsDir() {
		t.Fatalf("SilabsDirectory was not created: %v", err)
	}
	if got, want := SdmAppDirectory(), filepath.Join(silabs, "sdm"); got != want {
		t.Fatalf("SdmAppDirectory() = %q, want %q", got, want)
	}
}

func TestDownloadCacheDirectoryInitializesApackLink(t *testing.T) {
	home := slttestlib.FakeHome(t)
	cache := DownloadCacheDirectory()
	want := filepath.Join(home, SilabsRootDirectory, SilabsRelativeInstallDirectory)
	if cache != want {
		t.Fatalf("DownloadCacheDirectory() = %q, want %q", cache, want)
	}
	linkPath := filepath.Join(cache, "apack-link.json")
	raw, err := os.ReadFile(linkPath)
	if err != nil {
		t.Fatal(err)
	}
	var link map[string]any
	if err := json.Unmarshal(raw, &link); err != nil {
		t.Fatalf("invalid apack link JSON: %v", err)
	}
	if link["version"] != "2" {
		t.Fatalf("unexpected apack link: %#v", link)
	}

	const sentinel = `{"version":"sentinel"}`
	if err := os.WriteFile(linkPath, []byte(sentinel), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = DownloadCacheDirectory()
	raw, err = os.ReadFile(linkPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != sentinel {
		t.Fatalf("existing apack link was overwritten: %q", raw)
	}
}

func TestRemainingDescriptionsAndSiteOrdering(t *testing.T) {
	if got := (&WingBoardReference{Id: "brd", Revision: "A02"}).ShortDescription(); got != "Board brd, revision A02" {
		t.Fatalf("unexpected board reference description %q", got)
	}
	if got := (&WingBoard{Id: "brd"}).ShortDescription(); got != "Board brd, <no revision>" {
		t.Fatalf("unexpected board description %q", got)
	}
	if !(&WingGroup{}).TagsMatch([]string{"anything"}) {
		t.Fatal("group tag matching should accept tags")
	}

	site := WingSite{Packages: []*WingPackage{
		{Id: "a", Os: "linux", Arch: "arm64", Version: "1", Build: "1"},
		{Id: "a", Os: "linux", Arch: "amd64", Version: "1", Build: "2"},
		{Id: "a", Os: "linux", Arch: "amd64", Version: "1", Build: "1"},
	}}
	if site.Len() != 3 || !site.Less(1, 0) || !site.Less(2, 1) {
		t.Fatalf("unexpected site ordering behavior: %#v", site.Packages)
	}
	site.Swap(0, 2)
	if site.Packages[0].Build != "1" {
		t.Fatalf("site swap failed: %#v", site.Packages)
	}
}
