/*******************************************************************************
 * @file
 * @brief Tests package display, preparation of downloads, and local installations.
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
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
	"slt/wing/w_go"
)

func captureAdditiveOutput(t *testing.T, fn func() error) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()
	err = fn()
	_ = w.Close()
	var out bytes.Buffer
	_, copyErr := io.Copy(&out, r)
	_ = r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if copyErr != nil {
		t.Fatal(copyErr)
	}
	return out.String()
}

func TestPrintHelpersAndPackageViews(t *testing.T) {
	cache := slttestlib.TempDir(t)
	oldCache, oldRoot := downloadCacheDirectory, rootDistroUrl
	t.Cleanup(func() {
		downloadCacheDirectory = oldCache
		rootDistroUrl = oldRoot
	})
	SetDownloadCacheDirectory(cache)

	installPath := filepath.Join(cache, "installed")
	if err := os.MkdirAll(installPath, 0o755); err != nil {
		t.Fatal(err)
	}
	local := &w_api.WingLocalInfo{
		FeatureLevel: PackageLibraryFeatureLevel,
		Packages: []*w_api.WingLocalPackage{{
			Id: "tool", Name: "Local Tool", Version: "1.0.0", Build: "1",
			InstallPath: installPath, Path: "bin", Tags: []string{"stable"},
		}},
	}
	if err := WriteLocalInfo(local); err != nil {
		t.Fatal(err)
	}

	siteJSON := `{
	  "id":"local","description":"Local fixtures","featureLevel":0,
	  "groups":[{"id":"bundle","name":"Bundle","version":"1.0.0","groupPackages":[
	    {"id":"tool","version":"2.0.0","independentPackage":true}]}],
	  "packages":[
	    {"id":"tool","name":"Remote Tool","version":"2.0.0","build":"2","os":"linux","arch":"amd64",
	     "path":"bin","dir":"tool","content":"tool","url":"archive.zip","hash":"hash","readmeUrl":"README",
	     "releaseNotesUrl":"notes","tags":["stable"],"forceClean":true,"compatibleVersion":"1","independentPackage":true},
	    {"id":"portable","name":"Portable","version":"1.0.0","build":"1"}
	  ]}`
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/distro.json":
			fmt.Fprintf(w, `{"id":"fixture","featureLevel":0,"sites":[{"id":"local","description":"Local","featureLevel":0,"url":%q}]}`, server.URL+"/site.json")
		case "/site.json":
			_, _ = io.WriteString(w, siteJSON)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	SetRootDistroUrl(server.URL + "/distro.json")

	out := captureAdditiveOutput(t, func() error {
		if err := PrintLocalPackages(true); err != nil {
			return err
		}
		if err := PrintRemotePackages([]string{"tool", "bundle", "missing"}, true); err != nil {
			return err
		}
		return PrintPackageList(true)
	})
	for _, want := range []string{"Installed 1 package", "Remote Tool", "Bundle", "not found", "Distro url:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}

	updates, err := PrintUpgradeList(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(updates) != 1 || updates[0].localPackage.Id != "tool" || updates[0].remotePackage.Version != "2.0.0" {
		t.Fatalf("unexpected updates: %#v", updates)
	}

	out = captureAdditiveOutput(t, func() error {
		printPackageTags(nil)
		printPackageTags([]string{"one", "two"})
		printGroupPackages(true, nil)
		printGroupPackages(true, []*w_api.WingGroupPackage{{Id: "tool", Version: "2", IndependentPackage: true}})
		return nil
	})
	if !strings.Contains(out, "one, two") || !strings.Contains(out, "tool:2") {
		t.Fatalf("unexpected helper output %q", out)
	}
}

func TestPrepareDownloadAndLocalInstallBranches(t *testing.T) {
	cache := slttestlib.TempDir(t)
	oldCache := downloadCacheDirectory
	t.Cleanup(func() { downloadCacheDirectory = oldCache })
	SetDownloadCacheDirectory(cache)

	sec := w_go.DefaultSecurityOptions()
	if _, _, err := preparePackageDownload(&w_api.WingPackage{Id: "bad", Url: "%"}, sec, false); err == nil {
		t.Fatal("malformed URL unexpectedly accepted")
	}

	cached := filepath.Join(cache, "archive.zip")
	if err := os.WriteFile(cached, []byte("cached"), 0o644); err != nil {
		t.Fatal(err)
	}
	sec.SetNoRedownload(true)
	got, needed, err := preparePackageDownload(&w_api.WingPackage{Id: "tool", Url: "https://invalid.example/archive.zip"}, sec, false)
	if err != nil || needed || got != cached {
		t.Fatalf("no-redownload result = %q, %v, %v", got, needed, err)
	}
	site := []*w_api.WingSite{{Packages: []*w_api.WingPackage{{
		Id: "tool", Version: "1.0.0", Url: "https://invalid.example/archive.zip",
	}}}}
	pkg, got, err := DownloadSpecifiedPackage(PackageSpecifier{PackageId: "tool"}, sec, site, false)
	if err != nil || pkg.Id != "tool" || got != cached {
		t.Fatalf("cached specified download = %#v, %q, %v", pkg, got, err)
	}

	sec.SetNoRedownload(false)
	hash, err := w_go.HashFile(cached)
	if err != nil {
		t.Fatal(err)
	}
	_, needed, err = preparePackageDownload(&w_api.WingPackage{
		Id: "tool", Url: "https://invalid.example/archive.zip", Hash: hash,
	}, sec, false)
	if err != nil || needed {
		t.Fatalf("matching hash should skip download: needed=%v err=%v", needed, err)
	}
	_, needed, err = preparePackageDownload(&w_api.WingPackage{
		Id: "tool", Url: "https://invalid.example/archive.zip", Hash: hash,
	}, sec, true)
	if err != nil || !needed {
		t.Fatalf("force clean should require download: needed=%v err=%v", needed, err)
	}
	if _, err := os.Stat(cached); !os.IsNotExist(err) {
		t.Fatalf("force clean did not remove cache file: %v", err)
	}

	source := filepath.Join(cache, "zip-source")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "payload.txt"), []byte("payload"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(cache, "payload.zip")
	if err := w_go.Zip(source, zipPath); err != nil {
		t.Fatal(err)
	}
	installDir, err := unpackZip(&w_api.WingPackage{Id: "zip-tool", Dir: "."}, zipPath, false)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(installDir, "payload.txt")); err != nil || string(data) != "payload" {
		t.Fatalf("unexpected unpacked payload %q, %v", data, err)
	}
	if again, err := unpackZip(&w_api.WingPackage{Id: "zip-tool", Dir: "."}, zipPath, false); err != nil || again != installDir {
		t.Fatalf("repeat unpack = %q, %v", again, err)
	}

	miscFile := filepath.Join(cache, "readme.txt")
	if err := os.WriteFile(miscFile, []byte("readme"), 0o644); err != nil {
		t.Fatal(err)
	}
	localInfo := &w_api.WingLocalInfo{MetaFile: LocalJsonFile()}
	added, err := InstallDownloadedPackage(
		&w_api.WingPackage{Id: "readme", Name: "Readme", Version: "1.0.0"},
		miscFile, false, localInfo,
	)
	if err != nil {
		t.Fatal(err)
	}
	if added.InstallPath != filepath.Join(cache, "misc", "readme.txt") {
		t.Fatalf("misc install path = %q", added.InstallPath)
	}
}
