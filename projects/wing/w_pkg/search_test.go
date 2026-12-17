/*******************************************************************************
 * @file
 * @brief Tests matching of package versions, tags, platforms, and architectures.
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
	"runtime"
	"strings"
	"testing"

	"slt/wing/w_api"
)

func packageSearchSites() []*w_api.WingSite {
	return []*w_api.WingSite{{
		Id: "test-site",
		Packages: []*w_api.WingPackage{
			{Id: "tool", Version: "1.0.0", Os: runtime.GOOS, Arch: runtime.GOARCH, Tags: []string{"stable"}},
			{Id: "tool", Version: "1.2.0", Os: runtime.GOOS, Arch: runtime.GOARCH, Tags: []string{"stable", "recommended"}},
			{Id: "tool", Version: "1.3.0-beta.1", Os: runtime.GOOS, Arch: runtime.GOARCH, Tags: []string{"preview"}},
			{Id: "tool", Version: "2.0.0", Os: "test-os", Arch: "test-arch", Tags: []string{"stable"}},
			{Id: "portable", Version: "3.0.0"},
		},
		Groups: []*w_api.WingGroup{
			{Id: "bundle", Version: "1.0.0"},
			{Id: "bundle", Version: "1.4.0"},
			{Id: "bundle", Version: "2.0.0"},
		},
	}}
}

func TestSearchClosestPackageExactLatestAndTags(t *testing.T) {
	sites := packageSearchSites()

	exact, err := SearchClosestPackage("tool", "1.0.0", []string{"stable"}, sites, false)
	if err != nil {
		t.Fatalf("exact search failed: %v", err)
	}
	if exact.Version != "1.0.0" {
		t.Fatalf("exact search returned %q, want 1.0.0", exact.Version)
	}

	latest, err := SearchClosestPackage("tool", "", []string{"stable"}, sites, false)
	if err != nil {
		t.Fatalf("latest search failed: %v", err)
	}
	if latest.Version != "1.2.0" {
		t.Fatalf("latest stable search returned %q, want 1.2.0", latest.Version)
	}

	preview, err := SearchClosestPackage("tool", "", []string{"preview"}, sites, false)
	if err != nil {
		t.Fatalf("tag-filtered compatibility search failed: %v", err)
	}
	if preview.Version != "1.3.0-beta.1" {
		t.Fatalf("preview search returned %q, want 1.3.0-beta.1", preview.Version)
	}
}

func TestSearchClosestPackageOverrideAndPortablePackage(t *testing.T) {
	sites := packageSearchSites()

	overridden, err := SearchClosestPackageWithOverride(
		"tool", "2.0.0", []string{"stable"}, sites, false, "test-os", "test-arch",
	)
	if err != nil {
		t.Fatalf("override search failed: %v", err)
	}
	if overridden.Version != "2.0.0" {
		t.Fatalf("override search returned %q, want 2.0.0", overridden.Version)
	}

	portable, err := SearchClosestPackageWithOverride(
		"portable", "", nil, sites, false, "different-os", "different-arch",
	)
	if err != nil {
		t.Fatalf("portable package search failed: %v", err)
	}
	if portable.Version != "3.0.0" {
		t.Fatalf("portable search returned %q, want 3.0.0", portable.Version)
	}
}

func TestSearchClosestPackageClosestAndErrors(t *testing.T) {
	sites := packageSearchSites()

	closest, err := SearchClosestPackage("tool", "1.1.0", []string{"stable"}, sites, true)
	if err != nil {
		t.Fatalf("closest search failed: %v", err)
	}
	if closest.Version != "1.2.0" {
		t.Fatalf("closest search returned %q, want 1.2.0", closest.Version)
	}

	if _, err := SearchClosestPackage("missing", "", nil, sites, false); err == nil {
		t.Fatal("missing package search unexpectedly succeeded")
	}
	if _, err := SearchClosestPackage("tool", "~bad", nil, sites, false); err == nil ||
		!strings.Contains(err.Error(), "compatibility format error") {
		t.Fatalf("invalid compatibility search error = %v", err)
	}
	if _, err := SearchClosestPackage("tool", "not-a-version", nil, sites, false); err == nil ||
		!strings.Contains(err.Error(), "version conversion error") {
		t.Fatalf("invalid version search error = %v", err)
	}
}

func TestSearchClosestCompositePackage(t *testing.T) {
	sites := packageSearchSites()

	exact, err := SearchClosestCompositePackage("bundle", "1.0.0", sites, false)
	if err != nil {
		t.Fatalf("exact group search failed: %v", err)
	}
	if exact.Version != "1.0.0" {
		t.Fatalf("exact group search returned %q, want 1.0.0", exact.Version)
	}

	latest, err := SearchClosestCompositePackage("bundle", "", sites, false)
	if err != nil {
		t.Fatalf("latest group search failed: %v", err)
	}
	if latest.Version != "2.0.0" {
		t.Fatalf("latest group search returned %q, want 2.0.0", latest.Version)
	}

	compatibleSites := []*w_api.WingSite{{
		Groups: []*w_api.WingGroup{
			{Id: "bundle", Version: "1.0.0"},
			{Id: "bundle", Version: "1.4.0"},
		},
	}}
	compatible, err := SearchClosestCompositePackage("bundle", "~1.0", compatibleSites, false)
	if err != nil {
		t.Fatalf("compatible group search failed: %v", err)
	}
	if compatible.Version != "1.4.0" {
		t.Fatalf("compatible group search returned %q, want 1.4.0", compatible.Version)
	}

	if _, err := SearchClosestCompositePackage("missing", "", sites, false); err == nil {
		t.Fatal("missing group search unexpectedly succeeded")
	}
}

func TestPackageSemVerFallback(t *testing.T) {
	got, err := pkgSemVer("1.2.3#vendor")
	if err != nil {
		t.Fatalf("qualified version fallback failed: %v", err)
	}
	if got.String() != "1.2.3" {
		t.Fatalf("parsed version = %q, want 1.2.3", got.String())
	}

	if _, err := semVerWithoutQualifier("invalid"); err == nil {
		t.Fatal("invalid fallback version unexpectedly parsed")
	}
}
