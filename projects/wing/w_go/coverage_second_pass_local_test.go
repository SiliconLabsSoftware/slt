/*******************************************************************************
 * @file
 * @brief Tests local HTTP transfers, cancellation, proxy settings, and fallback downloads.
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
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	slttestlib "slt/slt_test_lib"
)

type secondPassRoundTripper func(*http.Request) (*http.Response, error)

func (f secondPassRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type secondPassErrorReader struct {
	data []byte
	read bool
}

func (r *secondPassErrorReader) Read(p []byte) (int, error) {
	if !r.read {
		r.read = true
		return copy(p, r.data), nil
	}
	return 0, errors.New("injected body read failure")
}

func (r *secondPassErrorReader) Close() error { return nil }

func secondPassDownloadOptions() *DownloadOptions {
	opts := DefaultSecurityOptions()
	opts.SetAllowHttp(true)
	opts.SetShowPercentage(false)
	return opts
}

func TestSecondPassGrabDownloaderLocalSuccessAndFailures(t *testing.T) {
	payload := []byte(strings.Repeat("grab-local-", 200))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/empty":
			w.Header().Set("Content-Length", "0")
		case "/failure":
			http.Error(w, "no", http.StatusNotFound)
		default:
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			_, _ = w.Write(payload)
		}
	}))
	defer server.Close()

	dir := slttestlib.TempDir(t)
	opts := secondPassDownloadOptions()
	sum := sha256.Sum256(payload)
	target := filepath.Join(dir, "grab.bin")
	if err := GrabDownloadFileFromUrl(server.URL+"/file", target, opts, "sha256-"+fmt.Sprintf("%x", sum)); err != nil {
		t.Fatalf("grab local success: %v", err)
	}
	if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("grab output mismatch: %v", err)
	}

	if err := GrabDownloadFileFromUrl(server.URL+"/file", filepath.Join(dir, "bad-hash.bin"), opts, "sha256-deadbeef"); err == nil ||
		!strings.Contains(err.Error(), "hash mismatch") {
		t.Fatalf("grab hash mismatch = %v", err)
	}
	if err := GrabDownloadFileFromUrl(server.URL+"/empty", filepath.Join(dir, "empty.bin"), opts, ""); err == nil ||
		!strings.Contains(err.Error(), "zero length") {
		t.Fatalf("grab empty response = %v", err)
	}
	if err := GrabDownloadFileFromUrl(server.URL+"/failure", filepath.Join(dir, "failure.bin"), opts, ""); err == nil {
		t.Fatal("grab unexpectedly accepted HTTP failure")
	}
	if err := GrabDownloadFileFromUrl(server.URL+"/file", filepath.Join(dir, "blocked.bin"), nil, ""); err == nil {
		t.Fatal("grab unexpectedly allowed HTTP with defaults")
	}
	if err := GrabDownloadFileFromUrl("http://[::1", filepath.Join(dir, "invalid.bin"), opts, ""); err == nil {
		t.Fatal("grab unexpectedly accepted malformed URL")
	}

	renameTarget := filepath.Join(dir, "existing-directory")
	if err := os.Mkdir(renameTarget, 0755); err != nil {
		t.Fatal(err)
	}
	if err := GrabDownloadFileFromUrl(server.URL+"/file", renameTarget, opts, ""); err == nil ||
		!strings.Contains(err.Error(), "failed to rename") {
		t.Fatalf("grab rename failure = %v", err)
	}
	if err := GrabDownloadFileFromUrl(server.URL+"/file", filepath.Join(dir, "bad-hash-format.bin"), opts, "malformed"); err == nil ||
		!strings.Contains(err.Error(), "hashing error") {
		t.Fatalf("grab hashing error = %v", err)
	}
}

func TestSecondPassGrabTLSProxyAndCancellation(t *testing.T) {
	payload := []byte("secure local payload")
	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer tlsServer.Close()

	dir := slttestlib.TempDir(t)
	tlsOpts := DefaultSecurityOptions()
	tlsOpts.SetSkipCertCheck(true)
	tlsOpts.SetShowPercentage(false)
	if err := GrabDownloadFileFromUrl(tlsServer.URL, filepath.Join(dir, "tls.bin"), tlsOpts, ""); err != nil {
		t.Fatalf("grab TLS download: %v", err)
	}

	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer proxy.Close()
	proxyOpts := secondPassDownloadOptions()
	if err := proxyOpts.SetProxy(proxy.URL); err != nil {
		t.Fatal(err)
	}
	if err := GrabDownloadFileFromUrl("http://download.invalid/file", filepath.Join(dir, "proxy.bin"), proxyOpts, ""); err != nil {
		t.Fatalf("grab proxy download: %v", err)
	}

	streaming := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("x"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	SetCancelToken(true)
	err := GrabDownloadFileFromUrl(streaming.URL, filepath.Join(dir, "cancel.bin"), secondPassDownloadOptions(), "")
	SetCancelToken(false)
	streaming.Close()
	if err == nil {
		t.Fatal("cancelled grab download unexpectedly succeeded")
	}
}

func TestSecondPassConcurrentDownloaderFallbackAndFailures(t *testing.T) {
	payload := []byte("unknown-length-content")
	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			return
		}
		w.(http.Flusher).Flush()
		_, _ = w.Write(payload)
	}))
	defer fallback.Close()

	dir := slttestlib.TempDir(t)
	opts := secondPassDownloadOptions()
	target := filepath.Join(dir, "fallback.bin")
	if err := ConcurentDownloadFileFromUrlWithOptions(fallback.URL, target, opts, ""); err != nil {
		t.Fatalf("unknown-size fallback failed: %v", err)
	}
	if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("fallback output mismatch: %q, %v", got, err)
	}

	headFailure := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "head failed", http.StatusServiceUnavailable)
	}))
	defer headFailure.Close()
	if err := ConcurentDownloadFileFromUrlWithOptions(headFailure.URL, filepath.Join(dir, "head.bin"), opts, ""); err == nil ||
		!strings.Contains(err.Error(), "HEAD request failed with status") {
		t.Fatalf("HEAD status failure = %v", err)
	}

	noRanges := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4")
		if r.Method != http.MethodHead {
			_, _ = io.WriteString(w, "data")
		}
	}))
	defer noRanges.Close()
	noRangeTarget := filepath.Join(dir, "no-range.bin")
	if err := ConcurentDownloadFileFromUrlWithOptions(noRanges.URL, noRangeTarget, opts, ""); err == nil ||
		!strings.Contains(err.Error(), "does not support range") {
		t.Fatalf("range failure = %v", err)
	}
	if PathExists(noRangeTarget) {
		t.Fatal("failed concurrent download left its destination")
	}

	rangeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4")
		if r.Method != http.MethodHead {
			w.WriteHeader(http.StatusPartialContent)
			_, _ = io.WriteString(w, "data")
		}
	}))
	defer rangeServer.Close()
	if err := ConcurentDownloadFileFromUrlWithOptions(rangeServer.URL, filepath.Join(dir, "hash.bin"), opts, "sha256-deadbeef"); err == nil ||
		!strings.Contains(err.Error(), "hash mismatch") {
		t.Fatalf("concurrent hash mismatch = %v", err)
	}

	SetCancelToken(true)
	cancelTarget := filepath.Join(dir, "cancel-concurrent.bin")
	err := ConcurentDownloadFileFromUrlWithOptions(rangeServer.URL, cancelTarget, opts, "")
	SetCancelToken(false)
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("concurrent cancellation = %v", err)
	}
	if PathExists(cancelTarget) {
		t.Fatal("cancelled concurrent download left its destination")
	}

	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closed.URL
	closed.Close()
	if _, err := getFileSize(http.DefaultClient, closedURL); err == nil ||
		!strings.Contains(err.Error(), "HEAD request failed") {
		t.Fatalf("closed HEAD request = %v", err)
	}
}

func TestSecondPassChunkDownloadErrorSurfaces(t *testing.T) {
	dir := slttestlib.TempDir(t)
	target := filepath.Join(dir, "chunk.bin")
	slttestlib.CreateTestFile(t, target, strings.Repeat("\x00", 8))

	run := func(t *testing.T, client *http.Client, rawURL, destination string, cancel bool) ChunkDownloadResult {
		t.Helper()
		SetCancelToken(cancel)
		defer SetCancelToken(false)
		results := make(chan ChunkDownloadResult, 1)
		errs := make(chan error, 1)
		var wg sync.WaitGroup
		wg.Add(1)
		downloadChunk(client, rawURL, destination, 7, 0, 3, results, errs, &wg)
		wg.Wait()
		select {
		case result := <-results:
			return result
		case err := <-errs:
			return ChunkDownloadResult{Error: err}
		default:
			t.Fatal("chunk produced no result")
			return ChunkDownloadResult{}
		}
	}

	if result := run(t, http.DefaultClient, "http://[::1", target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "create request") {
		t.Fatalf("request creation result = %#v", result)
	}
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closed.URL
	closed.Close()
	if result := run(t, http.DefaultClient, closedURL, target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "execute request") {
		t.Fatalf("request execution result = %#v", result)
	}

	statusClient := &http.Client{Transport: secondPassRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("data"))}, nil
	})}
	if result := run(t, statusClient, "http://local/status", target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "does not support range") {
		t.Fatalf("status result = %#v", result)
	}

	successClient := &http.Client{Transport: secondPassRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusPartialContent, Body: io.NopCloser(strings.NewReader("data"))}, nil
	})}
	if result := run(t, successClient, "http://local/data", filepath.Join(dir, "missing", "file"), false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "open destination") {
		t.Fatalf("open result = %#v", result)
	}
	if result := run(t, successClient, "http://local/data", target, true); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "cancelled") {
		t.Fatalf("cancel result = %#v", result)
	}

	readErrorClient := &http.Client{Transport: secondPassRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusPartialContent, Body: &secondPassErrorReader{data: []byte("ab")}}, nil
	})}
	if result := run(t, readErrorClient, "http://local/read", target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "error reading response") {
		t.Fatalf("read result = %#v", result)
	}

	var downloaded int64
	done := make(chan struct{})
	close(done)
	reportDownloadProgress(10, &downloaded, 1, "Bytes", true, done)
	reportDownloadProgress(10, &downloaded, 1, "Bytes", false, make(chan struct{}))
}

func TestSecondPassChunkV2ErrorSurfaces(t *testing.T) {
	dir := slttestlib.TempDir(t)
	target := filepath.Join(dir, "chunk-v2.bin")
	slttestlib.CreateTestFile(t, target, strings.Repeat("\x00", 8))

	run := func(t *testing.T, client *http.Client, rawURL, destination string, cancel bool) ChunkDownloadResult {
		t.Helper()
		SetCancelToken(cancel)
		defer SetCancelToken(false)
		results := make(chan ChunkDownloadResult, 1)
		errs := make(chan error, 1)
		var wg sync.WaitGroup
		wg.Add(1)
		downloadChunkV2(client, rawURL, destination, 9, 0, 3, results, errs, &wg)
		wg.Wait()
		select {
		case result := <-results:
			return result
		case err := <-errs:
			return ChunkDownloadResult{Error: err}
		default:
			t.Fatal("chunk V2 produced no result")
			return ChunkDownloadResult{}
		}
	}

	if result := run(t, http.DefaultClient, "http://[::1", target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "create request") {
		t.Fatalf("V2 request creation result = %#v", result)
	}
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closed.URL
	closed.Close()
	if result := run(t, http.DefaultClient, closedURL, target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "execute request") {
		t.Fatalf("V2 request execution result = %#v", result)
	}

	successClient := &http.Client{Transport: secondPassRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusPartialContent, Body: io.NopCloser(strings.NewReader("data"))}, nil
	})}
	if result := run(t, successClient, "http://local/data", filepath.Join(dir, "missing", "file"), false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "open destination") {
		t.Fatalf("V2 open result = %#v", result)
	}
	if result := run(t, successClient, "http://local/data", target, true); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "cancelled") {
		t.Fatalf("V2 cancel result = %#v", result)
	}

	shortClient := &http.Client{Transport: secondPassRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusPartialContent, Body: io.NopCloser(strings.NewReader("ab"))}, nil
	})}
	if result := run(t, shortClient, "http://local/short", target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "expected to download") {
		t.Fatalf("V2 short result = %#v", result)
	}
	readErrorClient := &http.Client{Transport: secondPassRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusPartialContent, Body: &secondPassErrorReader{}}, nil
	})}
	if result := run(t, readErrorClient, "http://local/read", target, false); result.Error == nil ||
		!strings.Contains(result.Error.Error(), "error reading response") {
		t.Fatalf("V2 read result = %#v", result)
	}
}

func TestSecondPassSequentialDownloadAndClientBranches(t *testing.T) {
	dir := slttestlib.TempDir(t)
	opts := secondPassDownloadOptions()
	opts.SetSkipCertCheck(true)
	proxyURL, err := http.NewRequest(http.MethodGet, "http://localhost:43210", nil)
	if err != nil {
		t.Fatal(err)
	}
	opts.proxyUrl = proxyURL.URL
	client := createHTTPClient(opts)
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy == nil || !transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatalf("client options were not applied: %#v", client.Transport)
	}

	zero := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "0")
	}))
	defer zero.Close()
	local := secondPassDownloadOptions()
	if err := DownloadFileFromUrl(zero.URL, filepath.Join(dir, "zero.bin"), local, ""); err == nil ||
		!strings.Contains(err.Error(), "zero length") {
		t.Fatalf("zero-length download = %v", err)
	}

	payload := []byte(strings.Repeat("sequential-", 20))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer server.Close()
	if err := DownloadFileFromUrl(server.URL, filepath.Join(dir, "missing", "output"), local, ""); err == nil ||
		!strings.Contains(err.Error(), "cannot create destination") {
		t.Fatalf("destination create failure = %v", err)
	}

	SetCancelToken(true)
	cancelled := filepath.Join(dir, "cancelled.bin")
	if err := DownloadFileFromUrl(server.URL, cancelled, local, ""); err != nil {
		t.Fatalf("cancelled sequential download = %v", err)
	}
	SetCancelToken(false)
	if PathExists(cancelled) {
		t.Fatal("cancelled sequential download left its destination")
	}
	if err := DownloadFileFromUrl(server.URL, filepath.Join(dir, "hash-mismatch.bin"), local, "sha256-deadbeef"); err == nil ||
		!strings.Contains(err.Error(), "hash mismatch") {
		t.Fatalf("sequential hash mismatch = %v", err)
	}
	if err := DownloadFileFromUrl(server.URL, filepath.Join(dir, "hash-error.bin"), local, "malformed"); err == nil ||
		!strings.Contains(err.Error(), "hashing error") {
		t.Fatalf("sequential hashing error = %v", err)
	}
	if err := DownloadFileFromUrl("http://[::1", filepath.Join(dir, "invalid.bin"), local, ""); err == nil ||
		!strings.Contains(err.Error(), "invalid url") {
		t.Fatalf("sequential invalid URL = %v", err)
	}

	status := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "failure", http.StatusBadGateway)
	}))
	defer status.Close()
	if err := DownloadFileFromUrl(status.URL, filepath.Join(dir, "status.bin"), local, ""); err == nil ||
		!strings.Contains(err.Error(), "HTTP error") {
		t.Fatalf("sequential status error = %v", err)
	}

	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer proxy.Close()
	proxyOpts := secondPassDownloadOptions()
	if err := proxyOpts.SetProxy(proxy.URL); err != nil {
		t.Fatal(err)
	}
	if err := DownloadFileFromUrl("http://download.invalid/file", filepath.Join(dir, "proxy-sequential.bin"), proxyOpts, ""); err != nil {
		t.Fatalf("sequential proxy download = %v", err)
	}

	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer tlsServer.Close()
	if err := DownloadMultipleFiles([]DownloadInstruction{{
		UrlAsString: tlsServer.URL, DestinationPath: filepath.Join(dir, "default-options.bin"),
	}}, nil); err == nil {
		t.Fatal("default options unexpectedly trusted local test certificate")
	}

	if divisor, unit := conversionDivisor(2 * 1024 * gb); divisor != gb || unit != "GB" {
		t.Fatalf("large conversion = %d %s", divisor, unit)
	}
}

func TestSecondPassSynchronizedProgressTick(t *testing.T) {
	printed := make(chan string, 1)
	originalConsumer := wGoLineConsumer
	SetLineConsumer(func(s string) {
		select {
		case printed <- s:
		default:
		}
	})
	defer SetLineConsumer(originalConsumer)

	var downloaded int64 = 5
	done := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		reportDownloadProgress(10, &downloaded, 1, "Bytes", true, done)
		close(returned)
	}()
	select {
	case message := <-printed:
		if !strings.Contains(message, "50%") {
			t.Fatalf("progress message = %q", message)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("progress reporter did not emit its scheduled update")
	}
	close(done)
	<-returned
}

func TestSecondPassUnzipCryptoFeedbackAndLoggingErrors(t *testing.T) {
	dir := slttestlib.TempDir(t)
	if err := Unzip(filepath.Join(dir, "missing.zip"), filepath.Join(dir, "out")); err == nil {
		t.Fatal("Unzip unexpectedly accepted missing archive")
	}
	if _, err := GetFolderFromZip(filepath.Join(dir, "missing.zip")); err == nil {
		t.Fatal("GetFolderFromZip unexpectedly accepted missing archive")
	}
	if _, err := ListZipFiles(filepath.Join(dir, "missing.zip"), dir); err == nil {
		t.Fatal("ListZipFiles unexpectedly accepted missing archive")
	}

	makeZip := func(name, entry, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		writer := zip.NewWriter(file)
		part, err := writer.Create(entry)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(part, content); err != nil {
			t.Fatal(err)
		}
		if err = writer.Close(); err != nil {
			t.Fatal(err)
		}
		if err = file.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}

	escapeZip := makeZip("escape.zip", "../escape.txt", "bad")
	if err := Unzip(escapeZip, filepath.Join(dir, "escape-out")); err == nil ||
		!strings.Contains(err.Error(), "illegal file path") {
		t.Fatalf("zip-slip error = %v", err)
	}
	validZip := makeZip("valid.zip", "root/file.txt", "ok")
	destinationFile := filepath.Join(dir, "destination-file")
	slttestlib.CreateTestFile(t, destinationFile, "not a directory")
	if err := Unzip(validZip, destinationFile); err == nil ||
		!strings.Contains(err.Error(), "creating destination directory") {
		t.Fatalf("destination directory error = %v", err)
	}

	SetCancelToken(true)
	if err := Unzip(validZip, filepath.Join(dir, "cancelled")); err != nil {
		t.Fatalf("cancelled unzip = %v", err)
	}
	SetCancelToken(false)
	if folder, err := GetFolderFromZip(validZip); err != nil || folder != "root" {
		t.Fatalf("root folder = %q, %v", folder, err)
	}

	directoryZipPath := filepath.Join(dir, "directory.zip")
	directoryZipFile, err := os.Create(directoryZipPath)
	if err != nil {
		t.Fatal(err)
	}
	directoryWriter := zip.NewWriter(directoryZipFile)
	header := &zip.FileHeader{Name: "folder/"}
	header.SetMode(os.ModeDir | 0755)
	if _, err = directoryWriter.CreateHeader(header); err != nil {
		t.Fatal(err)
	}
	symlink := &zip.FileHeader{Name: "folder/link"}
	symlink.SetMode(os.ModeSymlink | 0777)
	linkWriter, err := directoryWriter.CreateHeader(symlink)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(linkWriter, "file.txt"); err != nil {
		t.Fatal(err)
	}
	if err = directoryWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err = directoryZipFile.Close(); err != nil {
		t.Fatal(err)
	}
	symlinkErr := Unzip(directoryZipPath, filepath.Join(dir, "directory-out"))
	if symlinkErr != nil && !strings.Contains(symlinkErr.Error(), "creating symlink") {
		t.Fatalf("unexpected symlink extraction error: %v", symlinkErr)
	}
	if folder, err := GetFolderFromZip(directoryZipPath); err != nil || folder != "folder" {
		t.Fatalf("directory root folder = %q, %v", folder, err)
	}
	emptyZipPath := filepath.Join(dir, "empty.zip")
	emptyZipFile, err := os.Create(emptyZipPath)
	if err != nil {
		t.Fatal(err)
	}
	emptyWriter := zip.NewWriter(emptyZipFile)
	if err = emptyWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err = emptyZipFile.Close(); err != nil {
		t.Fatal(err)
	}
	if folder, err := GetFolderFromZip(emptyZipPath); err != nil || folder != "" {
		t.Fatalf("empty root folder = %q, %v", folder, err)
	}

	deepZip := makeZip("deep.zip", "one/two/three.txt", "deep")
	if folder, err := GetFolderFromZip(deepZip); err != nil || folder != "one" {
		t.Fatalf("deep root folder = %q, %v", folder, err)
	}

	missing := filepath.Join(dir, "missing")
	if _, err := verifySignature(missing, "not-base64"); err == nil ||
		!strings.Contains(err.Error(), "error reading file") {
		t.Fatalf("missing signature target = %v", err)
	}
	dataFile := filepath.Join(dir, "signature.bin")
	slttestlib.CreateTestFile(t, dataFile, "payload")
	if _, err := verifySignature(dataFile, "not-base64"); err == nil ||
		!strings.Contains(err.Error(), "decode signature") {
		t.Fatalf("signature decode error = %v", err)
	}
	originalKey := publicKey
	publicKey = "not a pem"
	if _, err := verifySignature(dataFile, "AA=="); err == nil ||
		!strings.Contains(err.Error(), "failed to decode PEM") {
		t.Fatalf("PEM decode error = %v", err)
	}
	publicKey = originalKey

	style := &FeedbackStyle{Quiet: true}
	style.Printf("suppressed")
	style.Quiet = false
	style.Printf("%s", "")
	style.PrintfAnyway("%s", "")

	originalConsumer := wGoLineConsumer
	SetLineConsumer(nil)
	DoPrint("\n")
	DoPrint("second-pass")
	SetLineConsumer(originalConsumer)

	var logged bytes.Buffer
	originalLogger := logger
	logger = log.New(&logged, "", 0)
	logToFile("second pass")
	logger = originalLogger
	if !strings.Contains(logged.String(), "second pass") {
		t.Fatalf("log output = %q", logged.String())
	}

	var n int64 = 3
	if got := atomic.LoadInt64(&n); got != 3 {
		t.Fatalf("atomic sanity = %d", got)
	}
}

func TestSecondPassPipedInputAndLoggerInitialization(t *testing.T) {
	dir := slttestlib.TempDir(t)
	originalStdin := os.Stdin
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(writePipe, "answer\n"); err != nil {
		t.Fatal(err)
	}
	if err = writePipe.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdin = readPipe
	answer, err := ReadUserInput("prompt")
	os.Stdin = originalStdin
	if closeErr := readPipe.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || answer != "answer" {
		t.Fatalf("piped input = %q, %v", answer, err)
	}

	originalLogger := logger
	logger = nil
	originalDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	logToFile("initialized logger")
	if file, ok := logger.Writer().(*os.File); ok {
		if err = file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.Chdir(originalDirectory); err != nil {
		t.Fatal(err)
	}
	logger = originalLogger
	data, err := os.ReadFile(filepath.Join(dir, "grab.log"))
	if err != nil || !strings.Contains(string(data), "initialized logger") {
		t.Fatalf("initialized log = %q, %v", data, err)
	}

	if err := Zip(dir, filepath.Join(dir, "missing", "archive.zip")); err == nil {
		t.Fatal("Zip unexpectedly created a destination below a missing directory")
	}
	if err := CopyFile(filepath.Join(dir, "grab.log"), filepath.Join(dir, "missing", "copy.log")); err == nil {
		t.Fatal("CopyFile unexpectedly created a destination below a missing directory")
	}
}
