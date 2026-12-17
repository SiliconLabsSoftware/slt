/*******************************************************************************
 * @file
 * @brief Tests preservation of the cached manifest when a refresh fails.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

package assets

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"slt/slt_core/metadata"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	manifestSiteURL       = "https://remote.example/manifest.zip"
	cachedManifestBody    = "cached-package\n"
	refreshedManifestBody = "refreshed-package\n"
	cachedRemotesBody     = `{"remotes":["cached"]}`
	refreshedRemotesBody  = `{"remotes":["refreshed"]}`
	cachedTimestamp       = "100"
	refreshedTimestamp    = "200"
)

func TestSyncAssetByURL_CachedTimestampFetchFailsUsesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)
	srv.Close()

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	_, err := os.Stat(zipPath)
	require.NoError(t, err)
	assert.Equal(t, connectCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
}

func TestSyncAssetByURL_CachedZipDownloadFailsUsesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	originalZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	srv := newManifestRefreshServer(t, refreshedTimestamp, nil, http.StatusInternalServerError)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	gotZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	assert.Equal(t, originalZip, gotZip)
	assert.Equal(t, connectCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
}

func TestSyncAssetByURL_CachedInvalidZipUsesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	originalZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	srv := newManifestRefreshServer(t, refreshedTimestamp, []byte("not a zip"), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	gotZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	assert.Equal(t, originalZip, gotZip)
	assert.Equal(t, loadCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
}

func TestSyncAssetByURL_CachedLocalTimestampNotANumberUsesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	require.NoError(t, os.WriteFile(zipPath+".timestamp", []byte("not-a-number"), 0o644))
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, loadCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
}

func TestSyncAssetByURL_CachedDownloadedTimestampNotANumberUsesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	originalZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	srv := newManifestRefreshServer(t, "not-a-number", manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	gotZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	assert.Equal(t, originalZip, gotZip)
	assert.Equal(t, loadCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
}

func TestSyncAssetByURL_NoCacheTimestampFetchFails(t *testing.T) {
	sltDir := slttestlib.TempDir(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)
	srv.Close()

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.Error(t, got.err)
	inner := errors.Unwrap(got.err)
	require.Error(t, inner)
	assert.Contains(t, inner.Error(), "error downloading timestamp")
	assert.Empty(t, got.dir)
	assert.Equal(t, connectLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Showing packages from previously loaded data")
}

func TestSyncAssetByURL_NoCacheInvalidZip(t *testing.T) {
	sltDir := slttestlib.TempDir(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp, []byte("not a zip"), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.Error(t, got.err)
	assert.Empty(t, got.dir)
	assert.Equal(t, loadLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
	assert.NotContains(t, stderr, "Showing packages from previously loaded data")
}

func TestSyncAssetByURL_NoCacheDownloadedTimestampNotANumber(t *testing.T) {
	sltDir := slttestlib.TempDir(t)
	srv := newManifestRefreshServer(t, "not-a-number", manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.Error(t, got.err)
	assert.Empty(t, got.dir)
	assert.Equal(t, loadLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
	assert.NotContains(t, stderr, "Showing packages from previously loaded data")
	_, err := os.Stat(manifestExtractDir(t, sltDir))
	assert.True(t, os.IsNotExist(err))
}

func TestSyncAssetByURL_NewerValidZipReplacesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, refreshedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	assert.Empty(t, strings.TrimSpace(stderr))
}

func TestSyncAssetByURL_NewZipExtractsManifestRemotes(t *testing.T) {
	sltDir := slttestlib.TempDir(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp,
		manifestZipBytesWithRemotes(t, refreshedManifestBody, refreshedRemotesBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(got.dir, "packages.json")))
	assert.Equal(t, refreshedRemotesBody,
		readFileString(t, filepath.Join(filepath.Dir(got.dir), "remotes", "conan-remotes.json")))
	assert.Empty(t, strings.TrimSpace(stderr))
}

func TestSyncAssetByURL_NewZipExtractsAllTopLevelDirectories(t *testing.T) {
	sltDir := slttestlib.TempDir(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp,
		manifestZipBytesWithEntries(t, refreshedManifestBody, []manifestZipEntry{
			{path: "metadata/conan.json", body: `{"metadata":"refreshed"}`},
			{path: "plugins/example.json", body: `{"plugin":"refreshed"}`},
		}), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	cacheRoot := filepath.Dir(got.dir)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(got.dir, "packages.json")))
	assert.Equal(t, `{"metadata":"refreshed"}`, readFileString(t, filepath.Join(cacheRoot, "metadata", "conan.json")))
	assert.Equal(t, `{"plugin":"refreshed"}`, readFileString(t, filepath.Join(cacheRoot, "plugins", "example.json")))
	assert.Empty(t, strings.TrimSpace(stderr))
}

func TestSyncAssetByURL_RefreshReplacesManifestRemotes(t *testing.T) {
	sltDir, _, extractDir := seedCachedManifest(t)
	remotesFile := filepath.Join(filepath.Dir(extractDir), "remotes", "conan-remotes.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(remotesFile), 0o755))
	require.NoError(t, os.WriteFile(remotesFile, []byte(cachedRemotesBody), 0o644))
	srv := newManifestRefreshServer(t, refreshedTimestamp,
		manifestZipBytesWithRemotes(t, refreshedManifestBody, refreshedRemotesBody), http.StatusOK)

	got, _ := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(got.dir, "packages.json")))
	assert.Equal(t, refreshedRemotesBody, readFileString(t, remotesFile))
}

func TestSyncAssetByURL_RemotePromotionFailureKeepsCachedManifest(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	remotesFile := filepath.Join(filepath.Dir(extractDir), "remotes", "conan-remotes.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(remotesFile), 0o755))
	require.NoError(t, os.WriteFile(remotesFile, []byte(cachedRemotesBody), 0o644))
	srv := newManifestRefreshServer(t, refreshedTimestamp,
		manifestZipBytesWithRemotes(t, refreshedManifestBody, refreshedRemotesBody), http.StatusOK)

	got, stderr := syncManifestSiteWithSystem(t, sltDir, srv,
		failManifestRemotesPromotionSystem{
			SystemAPI:     util.NewSystemAPI(),
			stagedRemotes: filepath.Join(extractDir+".stage", "remotes"),
		})

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, cachedRemotesBody, readFileString(t, remotesFile))
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	assert.Equal(t, loadCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
}

func TestSyncAssetByURL_CachedTimestampWriteFailsUsesNewManifest(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSiteWithSystem(t, sltDir, srv, failTimestampWriteSystem{SystemAPI: util.NewSystemAPI()})

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	// The old timestamp stays, so the next run refreshes again.
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	assert.Equal(t, downloadErrorLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "previously loaded data")
}

func TestSyncAssetByURL_NoCacheTimestampWriteFailsUsesNewManifest(t *testing.T) {
	sltDir := slttestlib.TempDir(t)
	_, extractDir := manifestCachePaths(t, sltDir)
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSiteWithSystem(t, sltDir, srv, failTimestampWriteSystem{SystemAPI: util.NewSystemAPI()})

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, downloadErrorLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "previously loaded data")
}

func TestSyncAssetByURL_BlankLocalTimestampRefreshes(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	require.NoError(t, os.WriteFile(zipPath+".timestamp", []byte("\n"), 0o644))
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, refreshedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	assert.Empty(t, strings.TrimSpace(stderr))
}

func TestSyncAssetByURL_ZipMissingManifestFolderUsesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	originalZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytesInFolder(t, "other", refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	gotZip, err := os.ReadFile(zipPath)
	require.NoError(t, err)
	assert.Equal(t, originalZip, gotZip)
	assert.Equal(t, loadCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
}

func TestSyncAssetByURL_MissingExtractReextractsLocalZip(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	require.NoError(t, os.RemoveAll(extractDir))
	var zipHits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".timestamp") {
			_, _ = io.WriteString(w, cachedTimestamp)
			return
		}
		zipHits++
		_, _ = w.Write(manifestZipBytes(t, refreshedManifestBody))
	}))
	t.Cleanup(srv.Close)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	assert.Equal(t, cachedTimestamp, strings.TrimSpace(readFileString(t, zipPath+".timestamp")))
	assert.Empty(t, strings.TrimSpace(stderr))
	assert.Equal(t, 0, zipHits)
}

func TestSyncAssetByURL_MissingExtractCorruptLocalZip(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	require.NoError(t, os.WriteFile(zipPath, []byte("not a zip"), 0o644))
	require.NoError(t, os.RemoveAll(extractDir))
	srv := newManifestRefreshServer(t, cachedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.Error(t, got.err)
	assert.Empty(t, got.dir)
	assert.Equal(t, loadLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
	assert.NotContains(t, stderr, "Showing packages from previously loaded data")
	_, err := os.Stat(extractDir)
	assert.True(t, os.IsNotExist(err))
}

func TestSyncAssetByURL_LocalTimestampIsDirectoryUsesCache(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	require.NoError(t, os.Remove(zipPath+".timestamp"))
	require.NoError(t, os.Mkdir(zipPath+".timestamp", 0o755))
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSite(t, sltDir, srv)

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, cachedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	_, err := os.Stat(zipPath)
	require.NoError(t, err)
	assert.Equal(t, loadCachedLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "Unable to connect to remote at")
}

func TestSyncAssetByURL_TimestampWriteStringFailsUsesNewManifest(t *testing.T) {
	sltDir, zipPath, extractDir := seedCachedManifest(t)
	srv := newManifestRefreshServer(t, refreshedTimestamp, manifestZipBytes(t, refreshedManifestBody), http.StatusOK)

	got, stderr := syncManifestSiteWithSystem(t, sltDir, srv, failTimestampWriteStringSystem{SystemAPI: util.NewSystemAPI()})

	require.NoError(t, got.err)
	assert.Equal(t, extractDir, got.dir)
	assert.Equal(t, refreshedManifestBody, readFileString(t, filepath.Join(extractDir, "packages.json")))
	// OSCreate truncates the timestamp before the write fails, so the file is empty
	// and the next run downloads again.
	assert.Empty(t, readFileString(t, zipPath+".timestamp"))
	assert.Equal(t, downloadErrorLine(manifestSiteURL), strings.TrimSpace(stderr))
	assert.NotContains(t, stderr, "previously loaded data")
}

type syncManifestResult struct {
	dir string
	err error
}

func syncManifestSite(t *testing.T, sltDir string, srv *httptest.Server) (syncManifestResult, string) {
	t.Helper()
	return syncManifestSiteWithSystem(t, sltDir, srv, util.NewSystemAPI())
}

func syncManifestSiteWithSystem(t *testing.T, sltDir string, srv *httptest.Server, system util.SystemAPI) (syncManifestResult, string) {
	t.Helper()
	assetsAPI := &Assets{
		util:      &manifestCacheUtil{sltDir: sltDir},
		wing:      httpAllowWing{WingGoAPI: util.NewWingGoAPI()},
		system:    system,
		fileMutex: NewFileMutexAPI(),
	}
	var got syncManifestResult
	stderr := captureStderr(t, func() {
		got.dir, got.err = assetsAPI.SyncAssetByURL(manifestSiteURL, srv.URL+"/manifest.zip", srv.URL+"/manifest.zip.timestamp")
	})
	return got, stderr
}

func seedCachedManifest(t *testing.T) (sltDir string, zipPath string, extractDir string) {
	t.Helper()
	sltDir = slttestlib.TempDir(t)
	zipPath, extractDir = manifestCachePaths(t, sltDir)
	require.NoError(t, os.MkdirAll(extractDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(extractDir, "packages.json"), []byte(cachedManifestBody), 0o644))
	require.NoError(t, os.WriteFile(zipPath, manifestZipBytes(t, cachedManifestBody), 0o644))
	require.NoError(t, os.WriteFile(zipPath+".timestamp", []byte(cachedTimestamp), 0o644))
	return sltDir, zipPath, extractDir
}

func manifestExtractDir(t *testing.T, sltDir string) string {
	t.Helper()
	_, extractDir := manifestCachePaths(t, sltDir)
	return extractDir
}

func manifestCachePaths(t *testing.T, sltDir string) (zipPath string, extractDir string) {
	t.Helper()
	parsed, err := url.ParseRequestURI(manifestSiteURL)
	require.NoError(t, err)
	name := filepath.Base(parsed.String())
	sum := sha256.Sum256([]byte(parsed.String()))
	dirName := hex.EncodeToString(sum[:])[:16]
	zipPath = filepath.Join(sltDir, "assets", dirName, name)
	extractDir = strings.TrimSuffix(zipPath, filepath.Ext(zipPath))
	return zipPath, extractDir
}

func newManifestRefreshServer(t *testing.T, timestampBody string, zipBody []byte, zipStatus int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".timestamp") {
			_, _ = io.WriteString(w, timestampBody)
			return
		}
		if zipStatus != 0 && zipStatus != http.StatusOK {
			w.WriteHeader(zipStatus)
		}
		_, _ = w.Write(zipBody)
	}))
	t.Cleanup(func() {
		srv.Close()
	})
	return srv
}

func manifestZipBytes(t *testing.T, body string) []byte {
	t.Helper()
	return manifestZipBytesInFolder(t, "manifest", body)
}

func manifestZipBytesInFolder(t *testing.T, folder string, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	entry, err := zw.Create(folder + "/packages.json")
	require.NoError(t, err)
	_, err = entry.Write([]byte(body))
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func manifestZipBytesWithRemotes(t *testing.T, manifestBody string, remotesBody string) []byte {
	return manifestZipBytesWithEntries(t, manifestBody, []manifestZipEntry{
		{path: "remotes/conan-remotes.json", body: remotesBody},
	})
}

type manifestZipEntry struct {
	path string
	body string
}

func manifestZipBytesWithEntries(t *testing.T, manifestBody string, entries []manifestZipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	manifest, err := zw.Create("manifest/packages.json")
	require.NoError(t, err)
	_, err = manifest.Write([]byte(manifestBody))
	require.NoError(t, err)
	for _, entry := range entries {
		file, err := zw.Create(entry.path)
		require.NoError(t, err)
		_, err = file.Write([]byte(entry.body))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func connectLine(site string) string {
	return fmt.Sprintf("Unable to connect to remote at %s", site)
}

func connectCachedLine(site string) string {
	return connectLine(site) + ". Showing packages from previously loaded data"
}

func downloadErrorLine(site string) string {
	return fmt.Sprintf("Error connecting to remote at %s. Some packages may be stale.", site)
}

func loadLine(site string) string {
	return fmt.Sprintf("Unable to load packages from remote at %s", site)
}

func loadCachedLine(site string) string {
	return loadLine(site) + ". Showing packages from previously loaded data"
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	previous := os.Stderr
	os.Stderr = writer
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, reader)
		close(done)
	}()
	fn()
	require.NoError(t, writer.Close())
	<-done
	os.Stderr = previous
	require.NoError(t, reader.Close())
	return buf.String()
}

// httpAllowWing downloads over plain HTTP so httptest can stand in for a manifest site.
// Filesystem operations stay on the real wing API.
type httpAllowWing struct {
	util.WingGoAPI
}

func (w httpAllowWing) DownloadFileFromURL(rawURL string, destinationPath string, _ string) error {
	resp, err := http.Get(rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("URL %s; HTTP error: %v", rawURL, resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(destinationPath, data, 0o644)
}

// failTimestampWriteSystem fails only the creation of a final .timestamp file,
// which is the last step of a refresh after the new manifest is already in place.
type failTimestampWriteSystem struct {
	util.SystemAPI
}

func (s failTimestampWriteSystem) OSCreate(name string) (*os.File, error) {
	if strings.HasSuffix(name, ".timestamp") {
		return nil, fmt.Errorf("simulated timestamp write failure for %s", name)
	}
	return s.SystemAPI.OSCreate(name)
}

// failTimestampWriteStringSystem lets OSCreate truncate the timestamp, then fails the write.
type failTimestampWriteStringSystem struct {
	util.SystemAPI
}

func (s failTimestampWriteStringSystem) FileWriteString(f *os.File, str string) (int, error) {
	return 0, fmt.Errorf("simulated timestamp write failure")
}

type failManifestRemotesPromotionSystem struct {
	util.SystemAPI
	stagedRemotes string
}

func (s failManifestRemotesPromotionSystem) OSRename(oldpath string, newpath string) error {
	if oldpath == s.stagedRemotes {
		return fmt.Errorf("simulated remotes promotion failure")
	}
	return s.SystemAPI.OSRename(oldpath, newpath)
}

type manifestCacheUtil struct {
	sltDir string
}

func (u *manifestCacheUtil) SltDir() string { return u.sltDir }

func (u *manifestCacheUtil) CleanupDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err = os.RemoveAll(filepath.Join(dir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func (u *manifestCacheUtil) GetConfigVal(string) (string, error) { panic("unused") }
func (u *manifestCacheUtil) GlobalSltDir() string                { panic("unused") }
func (u *manifestCacheUtil) ResolveActiveSltDir() (string, error) {
	panic("unused")
}
func (u *manifestCacheUtil) ResetConfig()                          {}
func (u *manifestCacheUtil) DeleteConfig() error                   { panic("unused") }
func (u *manifestCacheUtil) ZipDir(string, string) (string, error) { panic("unused") }
func (u *manifestCacheUtil) GetDistro() (*metadata.Distro, error)  { panic("unused") }
func (u *manifestCacheUtil) ReadLocals() ([]metadata.LocalPackage, error) {
	panic("unused")
}
func (u *manifestCacheUtil) SaveLocals([]metadata.LocalPackage) error { panic("unused") }
func (u *manifestCacheUtil) LoadSettings(string) (map[string]string, error) {
	panic("unused")
}
func (u *manifestCacheUtil) UpdateSettings(map[string]string) error { panic("unused") }
func (u *manifestCacheUtil) GetSettings() map[string]string         { panic("unused") }
func (u *manifestCacheUtil) ConvertToFromUnc(bool, string) string   { panic("unused") }
func (u *manifestCacheUtil) FileMutexLock(string) (func(), error)   { panic("unused") }
func (u *manifestCacheUtil) FileMutexUnlock(func(), string)         { panic("unused") }
func (u *manifestCacheUtil) ValidateRefs([]string) error            { panic("unused") }
func (u *manifestCacheUtil) ValidateVersionAgainstSltSpec(string) error {
	panic("unused")
}
func (u *manifestCacheUtil) UpdateDependenciesWithLocalPkgs([]metadata.Dependency, []metadata.LocalPackage) {
	panic("unused")
}
func (u *manifestCacheUtil) NormalizeAbsolutePath(string) (string, error)   { panic("unused") }
func (u *manifestCacheUtil) NormalizeLockRecipePath(string) (string, error) { panic("unused") }
func (u *manifestCacheUtil) DeriveLockFilePath(string) string               { panic("unused") }
func (u *manifestCacheUtil) NormalizeLockCreatePaths(string, string) (string, string, error) {
	panic("unused")
}
func (u *manifestCacheUtil) NormalizeLockUpdatePaths(string, string) (string, string, error) {
	panic("unused")
}
func (u *manifestCacheUtil) FileExists(string) bool { panic("unused") }

var _ util.UtilAPI = (*manifestCacheUtil)(nil)
