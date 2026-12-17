/*******************************************************************************
 * @file
 * @brief Tests display labels, package matching, and filesystem locations for Wing API types.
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
	"runtime"
	"sort"
	"strings"
	"testing"
)

func TestDescriptionsAndLabels(t *testing.T) {
	if got := (&WingBoardReference{Id: "brd1"}).ShortDescription(); got != "Board brd1, <no revision>" {
		t.Errorf("unexpected board reference description: %q", got)
	}
	if got := (&WingBoard{Id: "brd2", Revision: "A01"}).ShortDescription(); got != "Board brd2, revision A01" {
		t.Errorf("unexpected board description: %q", got)
	}
	if got := (&WingKitReference{Id: "kit1", Opn: "OPN-1"}).ShortDescription(); got != "Kit kit1: OPN-1" {
		t.Errorf("unexpected kit description: %q", got)
	}

	pkg := &WingPackage{Id: "tool", Version: "1.2.3", Build: "4", Os: "linux", Arch: "amd64", Name: "Tool"}
	if got := pkg.Label(); got != "tool 1.2.3+4 (linux/amd64): Tool" {
		t.Errorf("unexpected package label: %q", got)
	}
	local := &WingLocalPackage{Id: "tool", Version: "1.2.3", Build: "4", Name: "Tool"}
	if got := local.Label(); got != "tool 1.2.3+4: Tool" {
		t.Errorf("unexpected local package label: %q", got)
	}
}

func TestWingPackageTagsAndArchitectureMatch(t *testing.T) {
	pkg := WingPackage{Tags: []string{"sdk", "stable"}}
	tests := []struct {
		name string
		tags []string
		want bool
	}{
		{name: "none requested", want: true},
		{name: "one present", tags: []string{"sdk"}, want: true},
		{name: "all present", tags: []string{"stable", "sdk"}, want: true},
		{name: "missing", tags: []string{"preview"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pkg.TagsMatch(tt.tags); got != tt.want {
				t.Errorf("TagsMatch(%v) = %v, want %v", tt.tags, got, tt.want)
			}
		})
	}
	if (&WingPackage{}).TagsMatch([]string{"sdk"}) {
		t.Error("package without tags matched a requested tag")
	}

	if !(WingPackage{}).ArchMatches() {
		t.Error("package without platform constraints should match")
	}
	if !(WingPackage{Os: runtime.GOOS, Arch: runtime.GOARCH}).ArchMatches() {
		t.Error("local platform should match")
	}
	if (WingPackage{Os: "not-an-os", Arch: "not-an-arch"}).ArchMatches() {
		t.Error("non-local platform should not match")
	}
}

/**
 * TestWingPackageShortcutConfigsJSONRoundTrip verifies that site package shortcut configuration metadata is retained.
 *
 * @param t the Go test context.
 * @return none.
 */
func TestWingPackageShortcutConfigsJSONRoundTrip(t *testing.T) {
	// Decode a representative site package with a nested shortcut configuration.
	input := []byte(`{"packages":[{"id":"tool","shortcutConfigs":{"configs":[{"os":"windows","targetPath":"tool.exe","locations":["startMenu"],"iconPath":"tool.ico"}]}}]}`)
	var site WingSite
	if err := json.Unmarshal(input, &site); err != nil {
		t.Fatalf("unmarshal site package: %v", err)
	}

	// Verify the generated Wing model retains every configuration field.
	configs := site.Packages[0].ShortcutConfigs
	if configs == nil || len(configs.Configs) != 1 {
		t.Fatalf("unexpected shortcut configs: %#v", configs)
	}
	config := configs.Configs[0]
	if config.OS != "windows" || config.TargetPath != "tool.exe" ||
		len(config.Locations) != 1 || config.Locations[0] != "startMenu" || config.IconPath != "tool.ico" {
		t.Fatalf("unexpected shortcut config: %#v", config)
	}

	// Marshal the site again to prove the field uses the site.json JSON contract.
	output, err := json.Marshal(site)
	if err != nil {
		t.Fatalf("marshal site package: %v", err)
	}
	if !strings.Contains(string(output), `"shortcutConfigs"`) {
		t.Fatalf("marshaled site package lost shortcutConfigs: %s", output)
	}
}

func TestWingLocalInfoPackageLifecycle(t *testing.T) {
	info := &WingLocalInfo{}
	source := &WingPackage{
		Id: "sdk", Name: "SDK", Os: "linux", Arch: "amd64", Version: "1.0.0",
		Build: "2", Content: "content", ReadmeUrl: "readme", Tags: []string{"stable"}, Path: "bin",
	}
	added := info.AddDownload(source, "sdk.zip", "installs/sdk")
	if info.Count() != 1 || added.DownloadFile != "sdk.zip" || added.InstallPath != "installs/sdk" {
		t.Fatalf("AddDownload did not preserve package and install data: %#v", added)
	}

	info.AddDownload(&WingPackage{Id: "sdk", Version: "2.0.0"}, "sdk2.zip", "installs/sdk2")
	info.AddDownload(&WingPackage{Id: "other", Version: "1.0.0"}, "other.zip", "installs/other")
	info.RemoveVersionedPackage("sdk", "1.0.0")
	if info.Count() != 2 || info.Packages[0].Version != "2.0.0" {
		t.Fatalf("versioned removal produced unexpected packages: %#v", info.Packages)
	}
	info.RemovePackage("sdk")
	if info.Count() != 1 || info.Packages[0].Id != "other" {
		t.Fatalf("package removal produced unexpected packages: %#v", info.Packages)
	}
}

func TestWingLocalPackageIsSameAs(t *testing.T) {
	base := &WingLocalPackage{Id: "tool", Version: "1", Build: "2", Tags: []string{"a", "b"}}
	if !base.IsSameAs(&WingLocalPackage{Id: "tool", Version: "1", Build: "2", Tags: []string{"a", "b"}}) {
		t.Error("identical packages should match")
	}
	for _, other := range []*WingLocalPackage{
		{Id: "other", Version: "1", Build: "2", Tags: []string{"a", "b"}},
		{Id: "tool", Version: "2", Build: "2", Tags: []string{"a", "b"}},
		{Id: "tool", Version: "1", Build: "3", Tags: []string{"a", "b"}},
		{Id: "tool", Version: "1", Build: "2", Tags: []string{"b", "a"}},
	} {
		if base.IsSameAs(other) {
			t.Errorf("different packages should not match: %#v", other)
		}
	}
}

func TestWingSiteAndCaptureSources(t *testing.T) {
	site := WingSite{Packages: []*WingPackage{
		{Id: "z", Os: "linux", Arch: "amd64", Version: "1", Build: "1"},
		{Id: "a", Os: "linux", Arch: "amd64", Version: "2", Build: "1"},
		{Id: "a", Os: "linux", Arch: "amd64", Version: "1", Build: "2"},
		{Id: "a", Os: "darwin", Arch: "arm64", Version: "1", Build: "1"},
	}}
	sort.Sort(site)
	gotIds := []string{site.Packages[0].Os + "/" + site.Packages[0].Id, site.Packages[1].Version, site.Packages[2].Version, site.Packages[3].Id}
	wantIds := []string{"darwin/a", "1", "2", "z"}
	for i := range wantIds {
		if gotIds[i] != wantIds[i] {
			t.Fatalf("unexpected sorted packages: %#v", site.Packages)
		}
	}
	if site.Package("z") == nil || site.Package("missing") != nil {
		t.Error("WingSite.Package lookup returned an unexpected result")
	}

	ci := &WingCaptureInterface{}
	ci.AddSource(&WingDebugChannelSource{Token: "one"})
	ci.AddSource(&WingDebugChannelSource{Token: "two"})
	ci.RemoveSource("one")
	ci.RemoveSource("missing")
	if len(ci.Sources) != 1 || ci.Sources[0].Token != "two" {
		t.Errorf("unexpected capture sources: %#v", ci.Sources)
	}
}

func TestConfigArrayTypePredicates(t *testing.T) {
	if !IsTypeStringArray(string(WingConfigType_stringarray)) || IsTypeStringArray(string(WingConfigType_string)) {
		t.Error("unexpected string array classification")
	}
	if !IsTypeBoolArray(string(WingConfigType_boolarray)) || IsTypeBoolArray(string(WingConfigType_bool)) {
		t.Error("unexpected bool array classification")
	}
	if !IsTypeNumberArray(string(WingConfigType_numberarray)) || IsTypeNumberArray(string(WingConfigType_number)) {
		t.Error("unexpected number array classification")
	}
}
