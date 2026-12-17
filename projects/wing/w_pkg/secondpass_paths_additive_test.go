/*******************************************************************************
 * @file
 * @brief Tests package download wrappers, group updates, removals, and archive selection.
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
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
	"slt/wing/w_go"
)

func secondPassZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for name, contents := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, contents); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func secondPassCache(t *testing.T) string {
	t.Helper()
	cache := slttestlib.TempDir(t)
	oldCache, oldRoot := downloadCacheDirectory, rootDistroUrl
	t.Cleanup(func() {
		downloadCacheDirectory = oldCache
		rootDistroUrl = oldRoot
		w_go.SetCancelToken(false)
	})
	SetDownloadCacheDirectory(cache)
	return cache
}

func secondPassSecurity() *w_go.DownloadOptions {
	sec := w_go.DefaultSecurityOptions()
	sec.SetAllowHttp(true)
	sec.SetShowPercentage(false)
	return sec
}

func TestSecondPassDownloadInstallWrappers(t *testing.T) {
	cache := secondPassCache(t)
	archive := secondPassZip(t, map[string]string{"payload.txt": "local payload"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/fixture.zip" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(archive)
	}))
	defer server.Close()

	pkg := &w_api.WingPackage{
		Id: "fixture", Name: "Fixture", Version: "1.0.0",
		Url: server.URL + "/fixture.zip", Dir: ".", Content: "payload.txt",
	}
	sites := []*w_api.WingSite{{Packages: []*w_api.WingPackage{pkg}}}
	sec := secondPassSecurity()

	gotPkg, downloaded, err := DownloadIndividualPackage("fixture", "1.0.0", nil, sec, sites, false)
	if err != nil || gotPkg != pkg {
		t.Fatalf("DownloadIndividualPackage() = %#v, %q, %v", gotPkg, downloaded, err)
	}
	if _, err := os.Stat(downloaded); err != nil {
		t.Fatal(err)
	}

	local := &w_api.WingLocalInfo{MetaFile: LocalJsonFile()}
	installed, err := InstallDownloadedPackage(pkg, downloaded, false, local)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(installed.InstallPath, "payload.txt")); err != nil || string(data) != "local payload" {
		t.Fatalf("installed payload = %q, %v", data, err)
	}

	// Exercise the top-level wrappers using the already cached, hashless archive.
	sec.SetNoRedownload(true)
	if _, file, err := DownloadPackage("fixture", "1.0.0", false, nil, sec, sites); err != nil || file != downloaded {
		t.Fatalf("DownloadPackage() file=%q err=%v", file, err)
	}
	local2 := &w_api.WingLocalInfo{MetaFile: LocalJsonFile()}
	if got, err := DownloadAndInstallPackage("fixture", "1.0.0", false, nil, sec, sites, local2); err != nil || got.Id != "fixture" {
		t.Fatalf("DownloadAndInstallPackage() = %#v, %v", got, err)
	}

	// A non-archive goes through the misc sideline path.
	misc := filepath.Join(cache, "notes.bin")
	if err := os.WriteFile(misc, []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	miscPkg := &w_api.WingPackage{Id: "notes", Name: "Notes", Version: "1.0.0"}
	if got, err := InstallDownloadedPackage(miscPkg, misc, false, &w_api.WingLocalInfo{}); err != nil ||
		got.InstallPath != filepath.Join(cache, "misc", "notes.bin") {
		t.Fatalf("misc install = %#v, %v", got, err)
	}
}

func TestSecondPassGroupAllowedErrorsAndUpdates(t *testing.T) {
	cache := secondPassCache(t)
	archive := secondPassZip(t, map[string]string{"tool.txt": "v2"})
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/distro-with-bad.json":
			fmt.Fprintf(w, `{"id":"d","featureLevel":3,"sites":[
				{"id":"good","featureLevel":3,"url":%q},
				{"id":"bad","featureLevel":3,"url":%q}]}`, server.URL+"/site.json", server.URL+"/bad.json")
		case "/distro.json":
			fmt.Fprintf(w, `{"id":"d","featureLevel":3,"sites":[{"id":"good","featureLevel":3,"url":%q}]}`, server.URL+"/site.json")
		case "/site.json":
			fmt.Fprintf(w, `{"id":"s","featureLevel":3,"groups":[
				{"id":"bundle","name":"Bundle","version":"1.0.0","groupPackages":[{"id":"tool","version":"2.0.0"}]}],
				"packages":[
					{"id":"tool","name":"Tool","version":"2.0.0","url":%q,"dir":".","content":"tool.txt"},
					{"id":"bundle","name":"Bundle","version":"1.0.0","url":%q,"dir":".","content":"bundle.txt"}]}`,
				server.URL+"/tool.zip", server.URL+"/bundle.zip")
		case "/tool.zip", "/bundle.zip":
			_, _ = w.Write(archive)
		default:
			http.Error(w, "fixture failure", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	SetRootDistroUrl(server.URL + "/distro-with-bad.json")
	sites, _, err := ReadRemoteInfoWithAllowedSiteErrors()
	if err != nil || len(sites) != 2 || sites[0].Id != "s" || len(sites[1].Packages) != 0 {
		t.Fatalf("allowed site errors = %#v, %v", sites, err)
	}

	SetRootDistroUrl(server.URL + "/distro.json")
	sec := secondPassSecurity()
	if err := DownloadAndInstallGroup("bundle", "1.0.0", false, nil, sec); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cache, "tool", "tool.txt")); err != nil {
		t.Fatal(err)
	}

	// No available updates avoids the interactive prompt while covering the
	// non-interactive portion of PerformInteractiveUpdates.
	if err := PerformInteractiveUpdates(true, sec); err != nil {
		t.Fatal(err)
	}

	// Replace local metadata with an older package, then run a complete update.
	oldDir := filepath.Join(cache, "old-tool")
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteLocalInfo(&w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{{
		Id: "tool", Name: "Tool", Version: "1.0.0", InstallPath: oldDir,
	}}}); err != nil {
		t.Fatal(err)
	}
	updates := []*WingPackageUpdate{{
		localPackage:  &w_api.WingLocalPackage{Id: "tool", Name: "Tool", Version: "1.0.0"},
		remotePackage: &w_api.WingPackage{Id: "tool", Name: "Tool", Version: "2.0.0", Url: server.URL + "/tool.zip", Dir: ".", Content: "tool.txt"},
	}}
	if err := PerformUpdates(updates, true, sec); err != nil {
		t.Fatal(err)
	}
	if got := FindLocalPackage("tool"); got == nil || got.Version != "2.0.0" {
		t.Fatalf("updated local package = %#v", got)
	}
}

func TestSecondPassLocalRemovalAndPaths(t *testing.T) {
	cache := secondPassCache(t)
	makePkg := func(id, version, pathPart string) *w_api.WingLocalPackage {
		dir := filepath.Join(cache, id+"-"+version)
		if err := os.MkdirAll(filepath.Join(dir, pathPart), 0o755); err != nil {
			t.Fatal(err)
		}
		download := filepath.Join(cache, id+"-"+version+".zip")
		if err := os.WriteFile(download, []byte("archive"), 0o644); err != nil {
			t.Fatal(err)
		}
		return &w_api.WingLocalPackage{Id: id, Version: version, InstallPath: dir, DownloadFile: download, Path: pathPart}
	}
	one := makePkg("one", "1.0.0", "bin")
	two := makePkg("two", "2.0.0", "tools")
	if err := WriteLocalInfo(&w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{one, two}}); err != nil {
		t.Fatal(err)
	}
	if got := FindLocalPackage("one"); got == nil || got.Version != "1.0.0" {
		t.Fatalf("FindLocalPackage() = %#v", got)
	}
	path, err := PathAddition()
	if err != nil || !strings.Contains(path, filepath.Join(one.InstallPath, "bin")) ||
		!strings.Contains(path, filepath.Join(two.InstallPath, "tools")) {
		t.Fatalf("PathAddition() = %q, %v", path, err)
	}
	wantSep := ":"
	if runtime.GOOS == "windows" {
		wantSep = ";"
	}
	if !strings.Contains(path, wantSep) {
		t.Fatalf("PathAddition() missing separator %q: %q", wantSep, path)
	}

	if removed, err := RemovePackage("one", nil); err != nil || removed.Id != "one" {
		t.Fatalf("RemovePackage() = %#v, %v", removed, err)
	}
	if removed, err := RemoveVersionedPackage("two", "2.0.0", nil); err != nil || removed.Id != "two" {
		t.Fatalf("RemoveVersionedPackage() = %#v, %v", removed, err)
	}

	three := makePkg("three", "3.0.0", "")
	four := makePkg("four", "4.0.0", "")
	if err := WriteLocalInfo(&w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{three, four}}); err != nil {
		t.Fatal(err)
	}
	if count, err := RemoveAllPackages(); err != nil || count != 2 {
		t.Fatalf("RemoveAllPackages() = %d, %v", count, err)
	}

	if _, err := UninstallPackage("missing", "1.0.0", true, true); err == nil {
		t.Fatal("include-dependencies uninstall unexpectedly succeeded")
	}
	five := makePkg("five", "5.0.0", "")
	if err := WriteLocalInfo(&w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{five}}); err != nil {
		t.Fatal(err)
	}
	if removed, err := UninstallPackage("five", "5.0.0", false, true); err != nil || removed.Id != "five" {
		t.Fatalf("UninstallPackage() = %#v, %v", removed, err)
	}
}

func TestSecondPassSearchArchiveAndSmallBranches(t *testing.T) {
	cache := secondPassCache(t)
	if GetGlobalDistroRoot() == "" {
		t.Fatal("empty global distro root")
	}
	if !isOsArchMatch("", "") || !isOsArchMatch(runtime.GOOS, runtime.GOARCH) || isOsArchMatch("not-an-os", runtime.GOARCH) {
		t.Fatal("unexpected OS/architecture matching")
	}

	sites := []*w_api.WingSite{{Packages: []*w_api.WingPackage{
		{Id: "closest", Version: "2.0.0"},
		{Id: "closest", Version: ""},
		{Id: "closest", Version: "1.0.0"},
	}}}
	if got, err := SearchClosestPackage("closest", "1.5.0", nil, sites, true); err != nil || got.Version != "2.0.0" {
		t.Fatalf("closest search = %#v, %v", got, err)
	}
	if _, err := prepareSearch("bad", "~x"); err == nil {
		t.Fatal("invalid compatibility version accepted")
	}
	if _, err := semVerWithoutQualifier("bad"); err == nil {
		t.Fatal("invalid loose version accepted")
	}

	// Cover unpack skip/clean branches without requiring an external tar binary.
	tarPath := filepath.Join(cache, "fixture.tar.gz")
	if err := os.WriteFile(tarPath, []byte("unused"), 0o644); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(cache, "existing")
	if err := os.MkdirAll(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := unpackTar(&w_api.WingPackage{Id: "tar", Dir: "existing"}, tarPath, false, "z"); err != nil || got != existing {
		t.Fatalf("unpackTar skip = %q, %v", got, err)
	}

	zipPath := filepath.Join(cache, "force.zip")
	if err := os.WriteFile(zipPath, secondPassZip(t, map[string]string{"force/file.txt": "forced"}), 0o644); err != nil {
		t.Fatal(err)
	}
	forceDir := filepath.Join(cache, "force")
	if err := os.MkdirAll(forceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(forceDir, "old.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := unpackZip(&w_api.WingPackage{Id: "force", Dir: ""}, zipPath, true); err != nil || got != forceDir {
		t.Fatalf("forced unpackZip = %q, %v", got, err)
	}
}

func TestSecondPassWildcardAndEmzInstallPaths(t *testing.T) {
	cache := secondPassCache(t)
	sec := secondPassSecurity()

	multiInfo := &w_api.WingLocalInfo{}
	multi, err := InstallPackage("virtual", "1.2.3", false, nil, sec, nil, multiInfo, &w_api.WingPackage{
		Id: "virtual", Name: "Virtual", Version: "1.2.3", Url: "*",
	})
	if err != nil {
		t.Fatal(err)
	}
	if multi.InstallPath != filepath.Join(cache, "virtual-v1.2.3") {
		t.Fatalf("wildcard multi install path = %q", multi.InstallPath)
	}
	if again, err := InstallPackage("virtual", "1.2.3", false, nil, sec, nil, multiInfo, &w_api.WingPackage{
		Id: "virtual", Name: "Virtual", Version: "1.2.3", Url: "*",
	}); err != nil || again != multi {
		t.Fatalf("wildcard repeat = %#v, %v", again, err)
	}

	singleInfo := &w_api.WingLocalInfo{}
	singlePkg := &w_api.WingPackage{Id: "single-virtual", Name: "Single Virtual", Version: "2.0.0", Url: "*", ForceClean: true}
	single, err := InstallPackage(singlePkg.Id, singlePkg.Version, false, nil, sec, nil, singleInfo, singlePkg)
	if err != nil || single.InstallPath != filepath.Join(cache, singlePkg.Id) {
		t.Fatalf("wildcard single = %#v, %v", single, err)
	}
	if again, err := InstallPackage(singlePkg.Id, singlePkg.Version, false, nil, sec, nil, singleInfo, singlePkg); err != nil || again != single {
		t.Fatalf("wildcard single repeat = %#v, %v", again, err)
	}

	zipFixture := secondPassZip(t, map[string]string{"fixed/payload.txt": "zip payload"})
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".zip") {
			_, _ = w.Write(zipFixture)
			return
		}
		_, _ = io.WriteString(w, "emz firmware")
	}))
	defer server.Close()
	oldDownload := downloadFileFromUrlFn
	downloadFileFromUrlFn = w_go.GrabDownloadFileFromUrl
	t.Cleanup(func() { downloadFileFromUrlFn = oldDownload })
	emzInfo := &w_api.WingLocalInfo{}
	emzPkg := &w_api.WingPackage{Id: "firmware", Name: "Firmware", Version: "1.0.0", Url: server.URL + "/firmware.emz"}
	emz, err := InstallPackage(emzPkg.Id, emzPkg.Version, false, nil, sec, nil, emzInfo, emzPkg)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(emz.InstallPath); err != nil || string(data) != "emz firmware" {
		t.Fatalf("emz payload = %q, %v", data, err)
	}

	singleEmzPkg := &w_api.WingPackage{
		Id: "single-firmware", Name: "Single Firmware", Version: "1.0.0",
		Url: server.URL + "/single-firmware.emz", ForceClean: true,
	}
	if got, err := InstallPackage(singleEmzPkg.Id, singleEmzPkg.Version, false, nil, sec, nil,
		&w_api.WingLocalInfo{}, singleEmzPkg); err != nil || !strings.HasSuffix(got.DownloadFile, ".emz") {
		t.Fatalf("single emz install = %#v, %v", got, err)
	}

	multiZipPkg := &w_api.WingPackage{
		Id: "fixed-multi", Name: "Fixed Multi", Version: "1.0.0",
		Url: server.URL + "/fixed-multi.zip", Dir: "fixed", Content: "payload.txt",
	}
	if got, err := InstallPackage(multiZipPkg.Id, multiZipPkg.Version, true, nil, sec, nil,
		&w_api.WingLocalInfo{}, multiZipPkg); err != nil || got.InstallPath != filepath.Join(cache, "fixed") {
		t.Fatalf("fixed multi install = %#v, %v", got, err)
	}

	if err := os.RemoveAll(filepath.Join(cache, "fixed")); err != nil {
		t.Fatal(err)
	}
	singleZipPkg := &w_api.WingPackage{
		Id: "fixed-single", Name: "Fixed Single", Version: "1.0.0",
		Url: server.URL + "/fixed-single.zip", Dir: "fixed", Content: "payload.txt", ForceClean: true,
	}
	if got, err := InstallPackage(singleZipPkg.Id, singleZipPkg.Version, true, nil, sec, nil,
		&w_api.WingLocalInfo{}, singleZipPkg); err != nil || got.InstallPath != filepath.Join(cache, "fixed") {
		t.Fatalf("fixed single install = %#v, %v", got, err)
	}

	cachedArchive := filepath.Join(cache, "cached-v1.0.0.zip")
	if err := os.WriteFile(cachedArchive, zipFixture, 0o644); err != nil {
		t.Fatal(err)
	}
	cachedPkg := &w_api.WingPackage{
		Id: "cached", Name: "Cached", Version: "1.0.0",
		Url: server.URL + "/cached.zip", Dir: ".",
	}
	if got, err := InstallPackage(cachedPkg.Id, cachedPkg.Version, false, nil, sec, nil,
		&w_api.WingLocalInfo{}, cachedPkg); err != nil || got.DownloadFile != cachedArchive {
		t.Fatalf("cached archive install = %#v, %v", got, err)
	}

	corruptArchive := filepath.Join(cache, "corrupt-cached-v1.0.0.zip")
	if err := os.WriteFile(corruptArchive, []byte("corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	corruptPkg := &w_api.WingPackage{
		Id: "corrupt-cached", Name: "Corrupt Cached", Version: "1.0.0",
		Url: server.URL + "/corrupt-cached.zip", Dir: ".",
	}
	if _, err := InstallPackage(corruptPkg.Id, corruptPkg.Version, false, nil, sec, nil,
		&w_api.WingLocalInfo{}, corruptPkg); err != nil {
		t.Fatal(err)
	}
}

func TestSecondPassTarAndUnpackDispatch(t *testing.T) {
	cache := secondPassCache(t)
	if _, err := exec.LookPath("tar"); err != nil {
		t.Skip("platform does not provide the tar command required by production")
	}

	tgz := filepath.Join(cache, "fixture.tgz")
	file, err := os.Create(tgz)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(file)
	tw := tar.NewWriter(gz)
	body := []byte("tar payload")
	if err := tw.WriteHeader(&tar.Header{Name: "tar-root/payload.txt", Mode: 0o644, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	directDir := filepath.Join(cache, "direct")
	if err := os.MkdirAll(directDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := doUnpackTar(tgz, directDir, "z"); err != nil {
		t.Fatal(err)
	}
	// Recreate the archive because the legacy extraction below uses the same
	// fixture path but does not remove it.
	if _, err := os.Stat(tgz); err != nil {
		t.Fatal(err)
	}
	install, err := unpackTar(&w_api.WingPackage{Id: "tar", Dir: "tar-root"}, tgz, true, "z")
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(install, "payload.txt")); err != nil || string(data) != "tar payload" {
		t.Fatalf("tar payload = %q, %v", data, err)
	}
	if got, err := unpackTar(&w_api.WingPackage{Id: "tar", Dir: "tar-root", Content: "payload.txt"}, tgz, false, "z"); err != nil || got != install {
		t.Fatalf("content tar skip = %q, %v", got, err)
	}
	if got, err := unpackTar(&w_api.WingPackage{Id: "tar", Dir: "tar-root", Content: "payload.txt"}, tgz, true, "z"); err != nil || got != install {
		t.Fatalf("content tar force = %q, %v", got, err)
	}
	bombTar := filepath.Join(cache, "bomb.tgz")
	data, err := os.ReadFile(tgz)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bombTar, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := unpackTar(&w_api.WingPackage{Id: "tar-bomb", Dir: "."}, bombTar, true, "z"); err != nil ||
		got != filepath.Join(cache, "tar-bomb") {
		t.Fatalf("bomb tar unpack = %q, %v", got, err)
	}

	zipPath := filepath.Join(cache, "shared.zip")
	if err := os.WriteFile(zipPath, secondPassZip(t, map[string]string{"a.txt": "a", "dir/b.txt": "b"}), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := doUnpack(zipPath, filepath.Join(cache, "shared"), true)
	if err != nil || len(files) != 2 {
		t.Fatalf("sharing unzip = %#v, %v", files, err)
	}
	if files, err := doUnpack("", cache, false); err != nil || files != nil {
		t.Fatalf("empty unpack = %#v, %v", files, err)
	}
	bad := filepath.Join(cache, "unsupported.rar")
	if err := os.WriteFile(bad, []byte("bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := doUnpack(bad, filepath.Join(cache, "bad"), false); err == nil {
		t.Fatal("unsupported archive unexpectedly unpacked")
	}
}

func TestSecondPassDeterministicErrorBranches(t *testing.T) {
	cache := secondPassCache(t)
	sec := secondPassSecurity()
	info := &w_api.WingLocalInfo{}

	w_go.SetCancelToken(true)
	if got, err := InstallPackage("cancelled", "1.0.0", false, nil, sec, nil, info,
		&w_api.WingPackage{Id: "cancelled", Version: "1.0.0", Url: "*"}); err != nil || got != nil {
		t.Fatalf("cancelled install = %#v, %v", got, err)
	}
	w_go.SetCancelToken(false)
	for _, pkg := range []*w_api.WingPackage{
		{Id: "bad-version", Version: "not-semver", Url: "*"},
		{Id: "unsupported", Version: "1.0.0", Url: "file.txt"},
		{Id: "save-tar", Version: "1.0.0", Url: "file.tgz", SaveContent: true},
	} {
		if _, err := InstallPackage(pkg.Id, pkg.Version, false, nil, sec, nil, info, pkg); err == nil {
			t.Fatalf("invalid package %#v unexpectedly installed", pkg)
		}
	}
	if _, err := downloadArchive(&w_api.WingPackage{Id: "bad-url", Url: "%"}, sec, ""); err == nil {
		t.Fatal("malformed download URL accepted")
	}
	oldDownload := downloadFileFromUrlFn
	downloadFileFromUrlFn = func(string, string, *w_go.DownloadOptions, string) error {
		return fmt.Errorf("fixture download failure")
	}
	if _, err := downloadArchive(&w_api.WingPackage{Id: "failure", Url: "http://local/failure.zip"}, sec,
		filepath.Join(cache, "failure.zip")); err == nil {
		t.Fatal("download failure not returned")
	}
	downloadFileFromUrlFn = oldDownload

	corrupt := filepath.Join(cache, "corrupt.zip")
	if err := os.WriteFile(corrupt, []byte("not zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := doUnpack(corrupt, filepath.Join(cache, "corrupt-out"), false); err == nil {
		t.Fatal("corrupt zip unexpectedly unpacked")
	}
	if _, err := os.Stat(corrupt); !os.IsNotExist(err) {
		t.Fatalf("corrupt archive was not removed: %v", err)
	}

	missingDistro := (&url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(cache, "missing.json"))}).String()
	SetRootDistroUrl(missingDistro)
	if _, _, err := Distro(); err == nil {
		t.Fatal("missing distro unexpectedly loaded")
	}
	invalidDistro := filepath.Join(cache, "invalid-distro.json")
	if err := os.WriteFile(invalidDistro, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	SetRootDistroUrl((&url.URL{Scheme: "file", Path: filepath.ToSlash(invalidDistro)}).String())
	if _, _, err := Distro(); err == nil {
		t.Fatal("invalid distro JSON unexpectedly loaded")
	}

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/invalid":
			_, _ = io.WriteString(w, "{")
		case "/future":
			_, _ = io.WriteString(w, `{"id":"future","featureLevel":99}`)
		default:
			http.Error(w, "failed", http.StatusInternalServerError)
		}
	}))
	defer server.Close()
	for _, path := range []string{"/invalid", "/future", "/failure"} {
		if _, err := Site(&w_api.WingSiteInfo{Url: server.URL + path}); err == nil {
			t.Fatalf("Site(%q) unexpectedly succeeded", path)
		}
	}

	badPackageSites := []*w_api.WingSite{{Packages: []*w_api.WingPackage{{Id: "bad", Version: "invalid"}}}}
	for _, version := range []string{"", "~1", "1.0.0"} {
		if _, err := SearchClosestPackage("bad", version, nil, badPackageSites, version == "1.0.0"); err == nil {
			t.Fatalf("invalid package version accepted for search %q", version)
		}
	}
	badGroupSites := []*w_api.WingSite{{Groups: []*w_api.WingGroup{{Id: "bad", Version: "invalid"}}}}
	for _, version := range []string{"", "~1", "1.0.0"} {
		if _, err := SearchClosestCompositePackage("bad", version, badGroupSites, version == "1.0.0"); err == nil {
			t.Fatalf("invalid group version accepted for search %q", version)
		}
	}

	emptySites := []*w_api.WingSite{{}}
	if _, _, err := DownloadSpecifiedPackage(PackageSpecifier{PackageId: "missing"}, sec, emptySites, false); err == nil {
		t.Fatal("missing specified package unexpectedly downloaded")
	}
	if _, _, err := DownloadPackage("missing", "", false, nil, sec, emptySites); err == nil {
		t.Fatal("missing top-level package unexpectedly downloaded")
	}
	if _, err := DownloadAndInstallPackage("missing", "", false, nil, sec, emptySites, info); err == nil {
		t.Fatal("missing package unexpectedly installed")
	}
	SetRootDistroUrl(server.URL + "/failure")
	if err := PerformInteractiveUpdates(true, sec); err == nil {
		t.Fatal("interactive update unexpectedly ignored remote failure")
	}
	if err := PrintPackageList(true); err == nil {
		t.Fatal("package list unexpectedly ignored remote failure")
	}
}

func TestSecondPassSortingAndLocalErrorViews(t *testing.T) {
	cache := secondPassCache(t)
	comparisons := []struct {
		a, b *w_api.WingPackage
	}{
		{&w_api.WingPackage{Os: "a"}, &w_api.WingPackage{Os: "b"}},
		{&w_api.WingPackage{Os: "a", Arch: "a"}, &w_api.WingPackage{Os: "a", Arch: "b"}},
		{&w_api.WingPackage{Id: "a"}, &w_api.WingPackage{Id: "b"}},
		{&w_api.WingPackage{Id: "a", Version: "1"}, &w_api.WingPackage{Id: "a", Version: "2"}},
		{&w_api.WingPackage{Id: "a", Version: "1", Build: "1"}, &w_api.WingPackage{Id: "a", Version: "1", Build: "2"}},
	}
	for _, comparison := range comparisons {
		if !(PackageByPlatform{comparison.a, comparison.b}).Less(0, 1) {
			t.Fatalf("expected %#v before %#v", comparison.a, comparison.b)
		}
	}

	if err := os.WriteFile(filepath.Join(cache, "local.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := PrintLocalPackages(true); err == nil {
		t.Fatal("PrintLocalPackages unexpectedly accepted invalid local metadata")
	}
	if got := FindLocalPackage("missing"); got != nil {
		t.Fatalf("FindLocalPackage with invalid metadata = %#v", got)
	}
	if _, err := PathAddition(); err == nil {
		t.Fatal("PathAddition unexpectedly accepted invalid local metadata")
	}
	if _, err := RemovePackage("missing", nil); err == nil {
		t.Fatal("RemovePackage unexpectedly accepted invalid local metadata")
	}
	if _, err := RemoveVersionedPackage("missing", "1.0.0", nil); err == nil {
		t.Fatal("RemoveVersionedPackage unexpectedly accepted invalid local metadata")
	}
	if _, err := RemoveAllPackages(); err == nil {
		t.Fatal("RemoveAllPackages unexpectedly accepted invalid local metadata")
	}
}

func TestSecondPassLegacyTarDispatchAndRemovalErrors(t *testing.T) {
	cache := secondPassCache(t)
	for _, tc := range []struct {
		suffix string
		id     string
	}{
		{".tbz", "tbz-tool"},
		{".txz", "txz-tool"},
		{".tgz", "tgz-tool"},
	} {
		archive := filepath.Join(cache, tc.id+tc.suffix)
		if err := os.WriteFile(archive, []byte("unused"), 0o644); err != nil {
			t.Fatal(err)
		}
		install := filepath.Join(cache, tc.id+"-installed")
		if err := os.MkdirAll(install, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := InstallDownloadedPackage(
			&w_api.WingPackage{Id: tc.id, Version: "1.0.0", Dir: filepath.Base(install)},
			archive, false, &w_api.WingLocalInfo{},
		)
		if err != nil || got.InstallPath != install {
			t.Fatalf("%s dispatch = %#v, %v", tc.suffix, got, err)
		}
	}

	if _, err := UninstallPackage("missing", "1.0.0", false, true); err == nil {
		t.Fatal("missing uninstall unexpectedly succeeded")
	}
	if err := PerformUpdates([]*WingPackageUpdate{{
		localPackage:  &w_api.WingLocalPackage{Id: "missing", Name: "Missing", Version: "1.0.0"},
		remotePackage: &w_api.WingPackage{Id: "missing", Version: "2.0.0"},
	}}, true, secondPassSecurity()); err == nil {
		t.Fatal("update with missing local package unexpectedly succeeded")
	}

	destinationAsDir := filepath.Join(cache, "hash-target.zip")
	if err := os.MkdirAll(destinationAsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, needed, err := preparePackageDownload(&w_api.WingPackage{
		Id: "hash-error", Url: "https://invalid.local/hash-target.zip", Hash: "not-a-hash",
	}, secondPassSecurity(), false); err != nil || !needed {
		t.Fatalf("hash error preparation = needed %v, err %v", needed, err)
	}
}

func TestSecondPassFinalFailurePaths(t *testing.T) {
	cache := secondPassCache(t)
	sec := secondPassSecurity()
	unreachable := []*w_api.WingSite{{Packages: []*w_api.WingPackage{{
		Id: "offline", Version: "1.0.0", Url: "http://127.0.0.1:1/offline.zip",
	}}}}
	if _, _, err := DownloadSpecifiedPackage(PackageSpecifier{PackageId: "offline", Version: "1.0.0"},
		sec, unreachable, false); err == nil {
		t.Fatal("unreachable package unexpectedly downloaded")
	}
	if _, err := sidelineMisc(&w_api.WingPackage{Id: "missing"}, filepath.Join(cache, "missing.bin"), false); err == nil {
		t.Fatal("missing misc file unexpectedly sidelined")
	}

	badDownloadDir := filepath.Join(cache, "cannot-remove.zip")
	if err := os.MkdirAll(badDownloadDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDownloadDir, "child"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	install := filepath.Join(cache, "broken-install")
	if err := os.MkdirAll(install, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteLocalInfo(&w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{{
		Id: "broken", Version: "1.0.0", DownloadFile: badDownloadDir, InstallPath: install,
	}}}); err != nil {
		t.Fatal(err)
	}
	if count, err := RemoveAllPackages(); err == nil || count != 0 {
		t.Fatalf("RemoveAllPackages failure = %d, %v", count, err)
	}

	oldInstall := filepath.Join(cache, "old-update")
	if err := os.MkdirAll(oldInstall, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteLocalInfo(&w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{{
		Id: "update-offline", Name: "Offline", Version: "1.0.0", InstallPath: oldInstall,
	}}}); err != nil {
		t.Fatal(err)
	}
	SetRootDistroUrl("http://127.0.0.1:1/distro.json")
	allowErrors := secondPassSecurity()
	allowErrors.SetAllowSiteErrors(true)
	if _, _, err := DownloadPackage("offline", "", false, nil, allowErrors, nil); err == nil {
		t.Fatal("allowed-site-errors download unexpectedly reached an unavailable distro")
	}
	if _, _, err := DownloadSpecifiedPackage(PackageSpecifier{PackageId: "offline"}, sec, nil, false); err == nil {
		t.Fatal("specified download unexpectedly reached an unavailable distro")
	}
	if err := PrintRemotePackages([]string{"offline"}, true); err == nil {
		t.Fatal("remote print unexpectedly reached an unavailable distro")
	}
	if err := PerformUpdates([]*WingPackageUpdate{{
		localPackage:  &w_api.WingLocalPackage{Id: "update-offline", Name: "Offline", Version: "1.0.0"},
		remotePackage: &w_api.WingPackage{Id: "update-offline", Name: "Offline", Version: "2.0.0"},
	}}, true, sec); err == nil {
		t.Fatal("offline update unexpectedly succeeded")
	}

	localDistro := &w_api.WingLocalInfo{Distro: []string{"different"}}
	recordDistroIntoLocalInfo(localDistro)
	if len(localDistro.Distro) != 2 {
		t.Fatalf("distro was not appended: %#v", localDistro.Distro)
	}
	if got := findLocalPackageInInfo("invalid-version", "", &w_api.WingLocalInfo{Packages: []*w_api.WingLocalPackage{{
		Id: "invalid-version", Version: "invalid",
	}}}, nil); got == nil {
		t.Fatal("invalid local version was not handled as a fallback")
	}

	if err := os.WriteFile(LocalJsonFile(), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	dummy := filepath.Join(cache, "dummy.bin")
	if err := os.WriteFile(dummy, []byte("dummy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallDownloadedPackage(&w_api.WingPackage{Id: "dummy"}, dummy, false, nil); err == nil {
		t.Fatal("install unexpectedly accepted invalid local metadata")
	}
}

func TestSecondPassSearchVariantsAndExtensions(t *testing.T) {
	_ = secondPassCache(t)
	site := &w_api.WingSite{
		Packages: []*w_api.WingPackage{
			{Id: "tool", Version: "1.0.0", Tags: []string{"stable"}},
			{Id: "tool", Version: "1.5.0", Tags: []string{"stable"}},
			{Id: "tool", Version: "2.0.0", Tags: []string{"stable"}},
		},
		Groups: []*w_api.WingGroup{
			{Id: "group", Version: "1.0.0"},
			{Id: "group", Version: "1.5.0"},
			{Id: "group", Version: "2.0.0"},
		},
	}
	sites := []*w_api.WingSite{site}
	for _, tc := range []struct {
		version string
		closest bool
		want    string
	}{
		{"", false, "2.0.0"},
		{"~1.0", false, "2.0.0"},
		{"1.2.0", true, "2.0.0"},
		{"1.5.0", false, "1.5.0"},
	} {
		got, err := SearchClosestPackage("tool", tc.version, []string{"stable"}, sites, tc.closest)
		if err != nil || got.Version != tc.want {
			t.Fatalf("package search %q = %#v, %v", tc.version, got, err)
		}
		group, err := SearchClosestCompositePackage("group", tc.version, sites, tc.closest)
		if err != nil || group.Version != tc.want {
			t.Fatalf("group search %q = %#v, %v", tc.version, group, err)
		}
	}
	if _, err := SearchClosestCompositePackage("missing", "", sites, false); err == nil {
		t.Fatal("missing group unexpectedly found")
	}
	if _, err := SearchClosestPackage("tool", "", []string{"missing"}, sites, false); err == nil {
		t.Fatal("tag-mismatched package unexpectedly found")
	}
	emptyVariants := []*w_api.WingSite{{
		Packages: []*w_api.WingPackage{{Id: "empty", Version: "2.0.0"}, {Id: "empty", Version: ""}},
		Groups:   []*w_api.WingGroup{{Id: "empty-group", Version: "2.0.0"}, {Id: "empty-group", Version: ""}},
	}}
	if got, err := SearchClosestPackage("empty", "~1", nil, emptyVariants, false); err != nil || got.Version != "2.0.0" {
		t.Fatalf("empty package variant = %#v, %v", got, err)
	}
	if got, err := SearchClosestCompositePackage("empty-group", "~1", emptyVariants, false); err != nil || got.Version != "2.0.0" {
		t.Fatalf("empty group variant = %#v, %v", got, err)
	}

	extensions := map[string]string{
		"https://local/a.zip?q=.tgz": "zip",
		"a.tar.bz":                   "tar.bz", "a.tbz": "tbz", "a.tar.xz": "tar.xz",
		"a.txz": "txz", "a.tar.gz": "tar.gz", "a.tgz": "tgz",
		"a.emz": "emz", "*": "*", "a.txt": "",
	}
	for input, want := range extensions {
		if got := getExtension(input); got != want {
			t.Errorf("getExtension(%q) = %q, want %q", input, got, want)
		}
	}
}
