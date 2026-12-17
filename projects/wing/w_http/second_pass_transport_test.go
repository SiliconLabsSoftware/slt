/*******************************************************************************
 * @file
 * @brief Tests truncated HTTP responses, transport failures, and empty upload files.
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

package w_http

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestSecondPassTruncatedResponseBodies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = io.WriteString(w, "short")
	}))
	defer server.Close()

	calls := []struct {
		name string
		call func() error
	}{
		{"get", func() error { _, err := RestGet(server.URL); return err }},
		{"post", func() error { _, err := RestPostWithJson(server.URL, []byte("{}")); return err }},
		{"put", func() error { _, err := RestPutWithJson(server.URL, []byte("{}")); return err }},
		{"delete", func() error { _, err := RestDelete(server.URL); return err }},
	}
	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); err == nil {
				t.Fatal("truncated response unexpectedly succeeded")
			}
		})
	}
}

func TestSecondPassUploadRequestAndResponseErrors(t *testing.T) {
	filePath := filepath.Join(slttestlib.TempDir(t), "upload.txt")
	slttestlib.CreateTestFile(t, filePath, "upload")

	if _, err := RestPostUpload(":// malformed", filePath, "payload", map[string]string{"a": "b"}); err == nil {
		t.Fatal("RestPostUpload accepted a malformed URL")
	}

	errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, `{"Message":"upload rejected"}`)
	}))
	defer errorServer.Close()
	if _, err := RestPostUpload(errorServer.URL, filePath, "payload", nil); err == nil ||
		!strings.Contains(err.Error(), "upload rejected") {
		t.Fatalf("upload HTTP error = %v", err)
	}

	truncatedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = io.WriteString(w, "short")
	}))
	defer truncatedServer.Close()
	if _, err := RestPostUpload(truncatedServer.URL, filePath, "payload", nil); err == nil {
		t.Fatal("upload accepted a truncated response")
	}
}

func TestSecondPassClientTransportErrors(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := closed.URL
	closed.Close()

	calls := []struct {
		name string
		call func() error
	}{
		{"get", func() error { _, err := RestGet(url); return err }},
		{"download", func() error { return RestGetDownload(url, io.Discard) }},
		{"post", func() error { _, err := RestPost(url, map[string]string{"a": "b"}); return err }},
		{"put", func() error { _, err := RestPutWithJson(url, nil); return err }},
		{"delete", func() error { _, err := RestDelete(url); return err }},
	}
	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); err == nil {
				t.Fatal("request to a closed local server unexpectedly succeeded")
			}
		})
	}
}

func TestSecondPassDetectContentTypeEmptyFile(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "empty")
	slttestlib.CreateTestFile(t, path, "")
	if _, _, err := DetectContentType(path); err == nil {
		t.Fatal("DetectContentType accepted an empty file")
	}
}
