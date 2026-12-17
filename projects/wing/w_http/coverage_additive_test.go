/*******************************************************************************
 * @file
 * @brief Tests TLS and JSON request handling, malformed requests, and file transfer failures.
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
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	slttestlib "slt/slt_test_lib"
)

type additiveFailingReader struct{}

func (additiveFailingReader) Read([]byte) (int, error) { return 0, errors.New("read failure") }
func (additiveFailingReader) Close() error             { return nil }

type additiveFailingWriter struct{}

func (additiveFailingWriter) Write([]byte) (int, error) { return 0, errors.New("write failure") }

func TestAdditiveTLSAndJSONMethods(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != ContentTypeJson {
			t.Errorf("content type = %q", r.Header.Get("Content-Type"))
		}
		_, _ = io.WriteString(w, r.Method)
	}))
	defer server.Close()

	SetSkipCertificateVerification(true)
	t.Cleanup(func() { SetSkipCertificateVerification(false) })
	if got, err := RestPostWithJson(server.URL, []byte(`{"a":1}`)); err != nil || string(got) != http.MethodPost {
		t.Fatalf("TLS POST = %q, %v", got, err)
	}
	if got, err := RestPutWithJson(server.URL, []byte(`{"a":1}`)); err != nil || string(got) != http.MethodPut {
		t.Fatalf("TLS PUT = %q, %v", got, err)
	}
	if client := createHttpClient(); client.Transport.(*http.Transport).TLSClientConfig.InsecureSkipVerify != true {
		t.Fatal("TLS skip-verification flag not applied")
	}
	if _, err := RestPut(server.URL, make(chan int)); err == nil {
		t.Fatal("RestPut unexpectedly marshaled a channel")
	}
}

func TestAdditiveHTTPErrorAndMalformedRequestPaths(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"Message":"denied"}`, http.StatusForbidden)
	}))
	defer server.Close()

	calls := []func() error{
		func() error { return RestGetDownload(server.URL, io.Discard) },
		func() error { _, err := RestPostWithJson(server.URL, nil); return err },
		func() error { _, err := RestPutWithJson(server.URL, nil); return err },
		func() error { _, err := RestDelete(server.URL); return err },
	}
	for i, call := range calls {
		if err := call(); err == nil {
			t.Errorf("error call %d unexpectedly succeeded", i)
		}
	}

	malformed := ":// bad"
	requestCalls := []func() error{
		func() error { _, err := RestGet(malformed); return err },
		func() error { return RestGetDownload(malformed, io.Discard) },
		func() error { _, err := RestPostWithJson(malformed, nil); return err },
		func() error { _, err := RestPutWithJson(malformed, nil); return err },
		func() error { _, err := RestDelete(malformed); return err },
	}
	for i, call := range requestCalls {
		if err := call(); err == nil {
			t.Errorf("malformed request call %d unexpectedly succeeded", i)
		}
	}

	response := &http.Response{
		Status:     "500 Broken",
		StatusCode: http.StatusInternalServerError,
		Body:       additiveFailingReader{},
	}
	if err := createError(response); err == nil || err.Error() != "500 Broken" {
		t.Fatalf("createError read failure = %v", err)
	}
}

func TestAdditiveHTTPBodyAndFileFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "content")
	}))
	defer server.Close()
	if err := RestGetDownload(server.URL, additiveFailingWriter{}); err == nil {
		t.Fatal("download unexpectedly ignored writer failure")
	}
	missing := filepath.Join(slttestlib.TempDir(t), "missing")
	if _, err := RestPostUpload(server.URL, missing, "file", nil); err == nil {
		t.Fatal("upload unexpectedly accepted missing file")
	}

	short := filepath.Join(slttestlib.TempDir(t), "short.txt")
	slttestlib.CreateTestFile(t, short, "short")
	contentType, buffer, err := DetectContentType(short)
	if err != nil || contentType == "" || len(buffer) != 512 {
		t.Fatalf("short content detection = %q, %d, %v", contentType, len(buffer), err)
	}
}
