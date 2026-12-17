/*******************************************************************************
 * @file
 * @brief Tests download options, chunk transfers, hashing errors, and feedback formatting.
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
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestAdditiveDownloadOptionsEmojiAndFeedback(t *testing.T) {
	opts := DefaultSecurityOptions()
	opts.SetSkipCertCheck(true)
	opts.SetAllowHttp(true)
	opts.SetShowPercentage(false)
	opts.SetAllowSiteErrors(true)
	opts.SetNoRedownload(true)
	opts.SetOverride("plan9", "mips")
	if !opts.skipCertCheck || !opts.allowHttp || opts.showPercentage || !opts.GetAllowSiteErrors() ||
		!opts.NoRedownload() || opts.GetOverrideOs() != "plan9" || opts.GetOverrideArch() != "mips" {
		t.Fatalf("setters did not preserve values: %#v", opts)
	}
	if err := opts.SetProxy("http://localhost:1234"); err != nil || opts.GetProxy() != "http://localhost:1234" {
		t.Fatalf("proxy setter: %q, %v", opts.GetProxy(), err)
	}
	t.Setenv("WING_TEST_PROXY", "http://localhost:4321")
	if err := opts.SetProxyFromEnvVar("WING_TEST_PROXY"); err != nil || opts.GetProxy() != "http://localhost:4321" {
		t.Fatalf("environment proxy setter: %q, %v", opts.GetProxy(), err)
	}
	t.Setenv("WING_TEST_PROXY", "")
	if err := opts.SetProxyFromEnvVar("WING_TEST_PROXY"); err != nil || opts.GetProxy() != "" {
		t.Fatalf("empty environment proxy did not clear proxy")
	}
	if err := opts.SetProxy(""); err != nil || opts.GetProxy() != "" {
		t.Fatalf("empty proxy did not clear proxy")
	}

	for i := range emojiArray {
		e := EmojiType(i)
		if e.Emoji(false) != emojiArray[i] || e.Emoji(true) != noEmojiArray[i] {
			t.Fatalf("emoji %d mismatch", i)
		}
	}
	if EmojiCheckOrFail(true, true) != "=>" || EmojiCheckOrFail(false, true) != "(!)" {
		t.Fatal("check/fail emoji mismatch")
	}
	if got := EmojiSuccessOrFailure(true, "yes", "no", true); got != "=> yes" {
		t.Fatalf("success formatting = %q", got)
	}
	if got := EmojiSuccessOrFailure(false, "yes", "no", true); got != "(!) no" {
		t.Fatalf("failure formatting = %q", got)
	}
	if Plural("file", 1) != "file" || Plural("file", 2) != "files" {
		t.Fatal("plural formatting mismatch")
	}

	style := FeedbackStyle{NoEmoji: true}
	if got := style.Emoji(EmojiRobot); got != "(--)" {
		t.Fatalf("feedback emoji = %q", got)
	}
	if got := style.FormatAiContent("one\ntwo", true); !strings.Contains(got, "< (--) one") || !strings.Contains(got, "< (--) two") {
		t.Fatalf("LLM content formatting = %q", got)
	}
	if got := style.FormatAiContent("question", false); !strings.Contains(got, ":| > question") {
		t.Fatalf("user content formatting = %q", got)
	}
}

func TestAdditiveConcurrentDownloadAndHelpers(t *testing.T) {
	content := []byte(strings.Repeat("range-data-", 300))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", fmt.Sprint(len(content)))
			return
		}
		var start, end int
		if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &start, &end); err != nil {
			http.Error(w, "range required", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(content)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(content[start : end+1])
	}))
	defer server.Close()

	dir := slttestlib.TempDir(t)
	target := filepath.Join(dir, "concurrent.bin")
	opts := DefaultSecurityOptions()
	opts.SetAllowHttp(true)
	opts.SetShowPercentage(false)
	sum := sha256.Sum256(content)
	if err := ConcurentDownloadFileFromUrlWithOptions(server.URL, target, opts, "sha256-"+fmt.Sprintf("%x", sum)); err != nil {
		t.Fatalf("concurrent download failed: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != string(content) {
		t.Fatalf("downloaded content mismatch: %v", err)
	}

	if calculateOptimalWorkers(MinChunkSize) != 1 ||
		calculateOptimalWorkers(3*MinChunkSize) != DefaultNumWorkers ||
		calculateOptimalWorkers(100*MinChunkSize) != MaxNumWorkers {
		t.Fatal("worker calculation mismatch")
	}
	client := createHTTPClient(opts)
	if size, err := getFileSize(client, server.URL); err != nil || size != int64(len(content)) {
		t.Fatalf("file size = %d, %v", size, err)
	}
	if err := ConcurentDownloadFileFromUrl(server.URL, filepath.Join(dir, "blocked")); err == nil {
		t.Fatal("default concurrent download unexpectedly allowed HTTP")
	}
	if err := ConcurentDownloadFileFromUrlWithOptions("http://[::1", target, opts, ""); err == nil {
		t.Fatal("invalid URL unexpectedly accepted")
	}
}

func TestAdditiveChunkV2AndMultipleDownloads(t *testing.T) {
	payload := []byte(strings.Repeat("x", 1500))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad":
			http.Error(w, "no ranges", http.StatusOK)
		default:
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload)
		}
	}))
	defer server.Close()

	dir := slttestlib.TempDir(t)
	target := filepath.Join(dir, "chunk.bin")
	slttestlib.CreateTestFile(t, target, strings.Repeat("\x00", len(payload)))
	results := make(chan ChunkDownloadResult, 1)
	errorsCh := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	downloadChunkV2(http.DefaultClient, server.URL+"/ok", target, 2, 0, int64(len(payload)-1), results, errorsCh, &wg)
	wg.Wait()
	result := <-results
	if result.Error != nil || result.Downloaded != int64(len(payload)) {
		t.Fatalf("chunk V2 result = %#v", result)
	}

	wg.Add(1)
	downloadChunkV2(http.DefaultClient, server.URL+"/bad", target, 3, 0, 3, results, errorsCh, &wg)
	wg.Wait()
	if result := <-results; result.Error == nil {
		t.Fatal("chunk V2 unexpectedly accepted status 200")
	}

	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, strings.TrimPrefix(r.URL.Path, "/"))
	}))
	defer plain.Close()
	opts := DefaultSecurityOptions()
	opts.SetAllowHttp(true)
	opts.SetShowPercentage(false)
	instructions := []DownloadInstruction{
		{UrlAsString: plain.URL + "/alpha", DestinationPath: filepath.Join(dir, "alpha")},
		{UrlAsString: plain.URL + "/beta", DestinationPath: filepath.Join(dir, "beta")},
	}
	if err := DownloadMultipleFiles(nil, opts); err != nil {
		t.Fatalf("empty multiple download: %v", err)
	}
	if err := DownloadMultipleFiles(instructions, opts); err != nil {
		t.Fatalf("multiple download failed: %v", err)
	}
	for _, instruction := range instructions {
		data, err := os.ReadFile(instruction.DestinationPath)
		if err != nil || string(data) != strings.TrimPrefix(instruction.UrlAsString[len(plain.URL):], "/") {
			t.Fatalf("multiple download output %s = %q, %v", instruction.DestinationPath, data, err)
		}
	}
	bad := append(instructions, DownloadInstruction{UrlAsString: "http://127.0.0.1:1/fail", DestinationPath: filepath.Join(dir, "fail")})
	if err := DownloadMultipleFiles(bad, opts); err == nil || !strings.Contains(err.Error(), "failed to download") {
		t.Fatalf("multiple download aggregate error = %v", err)
	}
}

func TestAdditiveCryptoAndDownloadErrorPaths(t *testing.T) {
	dir := slttestlib.TempDir(t)
	missing := filepath.Join(dir, "missing")
	if _, err := HashFile(missing); err == nil {
		t.Fatal("HashFile unexpectedly accepted missing file")
	}
	if _, err := HashFileMatches(missing, "bad"); err == nil {
		t.Fatal("malformed hash unexpectedly accepted")
	}
	if _, err := HashFileMatches(missing, "md5-deadbeef"); err == nil {
		t.Fatal("unsupported hash unexpectedly accepted")
	}
	if _, err := HashFileMatches(missing, "sha256-nothex"); err == nil {
		t.Fatal("invalid hex unexpectedly accepted")
	}
	if _, err := HashBytesMatch([]byte("x"), "sha256-nothex"); err == nil {
		t.Fatal("invalid byte hash unexpectedly accepted")
	}

	opts := DefaultSecurityOptions()
	opts.SetProxy("%")
	if _, err := url.Parse("%"); err == nil {
		t.Fatal("test assumption: malformed URL parsed")
	}
	if err := DownloadFile(DownloadInstruction{UrlAsString: "http://example.invalid/x", DestinationPath: missing}, nil); err == nil {
		t.Fatal("default downloader unexpectedly allowed HTTP")
	}
}
