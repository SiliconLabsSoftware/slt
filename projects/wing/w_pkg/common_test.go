/*******************************************************************************
 * @file
 * @brief Tests platform-specific package ordering and package cache configuration.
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

package w_pkg

import (
	"sort"
	"strings"
	"testing"
)

func TestPackageByPlatformSort(t *testing.T) {
	packages := PackageByPlatform{
		{Id: "z", Os: "linux", Arch: "amd64", Version: "1", Build: "1"},
		{Id: "a", Os: "linux", Arch: "amd64", Version: "2", Build: "1"},
		{Id: "a", Os: "linux", Arch: "amd64", Version: "1", Build: "2"},
		{Id: "a", Os: "darwin", Arch: "arm64", Version: "1", Build: "1"},
	}
	sort.Sort(packages)
	if packages[0].Os != "darwin" ||
		packages[1].Version != "1" ||
		packages[2].Version != "2" ||
		packages[3].Id != "z" {
		t.Fatalf("unexpected package order: %#v", packages)
	}
}

func TestValidateFeatureLevel(t *testing.T) {
	if err := validateFeatureLevel(PackageLibraryFeatureLevel, "site"); err != nil {
		t.Errorf("current feature level rejected: %v", err)
	}
	err := validateFeatureLevel(PackageLibraryFeatureLevel+1, "test site")
	if err == nil || !strings.Contains(err.Error(), "test site") || !strings.Contains(err.Error(), "Please upgrade") {
		t.Errorf("unexpected newer feature-level error: %v", err)
	}
}

func TestDistroURLSetters(t *testing.T) {
	original := rootDistroUrl
	t.Cleanup(func() { rootDistroUrl = original })

	SetRootDistroUrl("file:///custom/distro.json")
	if got := GetRootDistroUrl(); got != "file:///custom/distro.json" {
		t.Errorf("GetRootDistroUrl() = %q", got)
	}
	SetGlobalDistroUrl()
	if got := GetRootDistroUrl(); got != globalDistroUrl {
		t.Errorf("SetGlobalDistroUrl() set %q, want %q", got, globalDistroUrl)
	}
	SetWingDistroUrl()
	if got := GetRootDistroUrl(); got != wingDistroUrl {
		t.Errorf("SetWingDistroUrl() set %q, want %q", got, wingDistroUrl)
	}
}

func TestSetDownloadCacheDirectory(t *testing.T) {
	original := downloadCacheDirectory
	t.Cleanup(func() { downloadCacheDirectory = original })

	SetDownloadCacheDirectory("custom-cache")
	if got := DownloadCacheDirectory(); got != "custom-cache" {
		t.Errorf("DownloadCacheDirectory() = %q, want custom-cache", got)
	}
}
