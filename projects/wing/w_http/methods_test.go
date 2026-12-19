/*******************************************************************************
 * @file
 * @brief Tests HTTP requests, response handling, file transfers, and content type detection.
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
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
)

func TestRestMethodsAndClientHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get(string(w_api.WingHttpHeaders_wingClientVersion)); got != w_api.Version {
			t.Errorf("client version header = %q, want %q", got, w_api.Version)
		}
		if got := r.Header.Get(string(w_api.WingHttpHeaders_wingApiVersion)); got != w_api.ApiVersion {
			t.Errorf("API version header = %q, want %q", got, w_api.ApiVersion)
		}
		if got := r.Header.Get(string(w_api.WingHttpHeaders_wingClientFeatureLevel)); got != strconv.Itoa(w_api.FeatureLevel) {
			t.Errorf("feature-level header = %q", got)
		}
		if got := r.Header.Get(string(w_api.WingHttpHeaders_wingClientName)); got != "wing-go" {
			t.Errorf("client name header = %q, want wing-go", got)
		}

		switch r.URL.Path {
		case "/get":
			if r.Method != http.MethodGet {
				t.Errorf("method = %s, want GET", r.Method)
			}
		case "/post":
			assertJSONRequest(t, r, http.MethodPost, map[string]any{"key": "value"})
		case "/put":
			assertJSONRequest(t, r, http.MethodPut, map[string]any{"number": float64(42)})
		case "/delete":
			if r.Method != http.MethodDelete {
				t.Errorf("method = %s, want DELETE", r.Method)
			}
		default:
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, r.Method)
	}))
	defer server.Close()

	tests := []struct {
		name string
		call func() ([]byte, error)
		want string
	}{
		{name: "get", call: func() ([]byte, error) { return RestGet(server.URL + "/get") }, want: "GET"},
		{name: "post", call: func() ([]byte, error) {
			return RestPost(server.URL+"/post", map[string]string{"key": "value"})
		}, want: "POST"},
		{name: "put", call: func() ([]byte, error) {
			return RestPut(server.URL+"/put", map[string]int{"number": 42})
		}, want: "PUT"},
		{name: "delete", call: func() ([]byte, error) { return RestDelete(server.URL + "/delete") }, want: "DELETE"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body, err := test.call()
			if err != nil {
				t.Fatalf("%s request failed: %v", test.name, err)
			}
			if string(body) != test.want {
				t.Fatalf("response = %q, want %q", body, test.want)
			}
		})
	}
}

func assertJSONRequest(t *testing.T, r *http.Request, method string, want map[string]any) {
	t.Helper()
	if r.Method != method {
		t.Errorf("method = %s, want %s", r.Method, method)
	}
	if got := r.Header.Get("Content-Type"); got != ContentTypeJson {
		t.Errorf("Content-Type = %q, want %q", got, ContentTypeJson)
	}
	var got map[string]any
	if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
		t.Errorf("decode request body: %v", err)
		return
	}
	for key, wantValue := range want {
		if got[key] != wantValue {
			t.Errorf("JSON field %q = %#v, want %#v", key, got[key], wantValue)
		}
	}
}

func TestRestErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "wing JSON error",
			body: `{"Message":"request failed","Data":"bad input","Stack":"handler"}`,
			want: []string{"400 Bad Request", "request failed", "Data: bad input", "Stack: handler"},
		},
		{
			name: "legacy HTML error",
			body: `<html><pre>first line<br>second line</pre></html>`,
			want: []string{"400 Bad Request", "first linesecond line"},
		},
		{
			name: "plain response fallback",
			body: "plain failure",
			want: []string{"400 Bad Request", "plain failure"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, test.body)
			}))
			defer server.Close()

			_, err := RestGet(server.URL)
			if err == nil {
				t.Fatal("RestGet unexpectedly succeeded")
			}
			for _, fragment := range test.want {
				if !strings.Contains(err.Error(), fragment) {
					t.Errorf("error %q does not contain %q", err, fragment)
				}
			}
		})
	}

	if got, err := extractCleanError("no structured error"); err == nil || got != "" {
		t.Fatalf("extractCleanError fallback = %q, %v; want empty result and error", got, err)
	}
}

func TestRestDownloadAndUpload(t *testing.T) {
	const fileContent = "uploaded file contents"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/download":
			_, _ = io.WriteString(w, "downloaded contents")
		case "/upload":
			if r.Method != http.MethodPost {
				t.Errorf("upload method = %s, want POST", r.Method)
			}
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse multipart form: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if got := r.FormValue("description"); got != "fixture" {
				t.Errorf("description field = %q, want fixture", got)
			}
			file, _, err := r.FormFile("payload")
			if err != nil {
				t.Errorf("read payload part: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			defer file.Close()
			got, _ := io.ReadAll(file)
			if string(got) != fileContent {
				t.Errorf("uploaded content = %q, want %q", got, fileContent)
			}
			_, _ = io.WriteString(w, "uploaded")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var downloaded bytes.Buffer
	if err := RestGetDownload(server.URL+"/download", &downloaded); err != nil {
		t.Fatalf("download failed: %v", err)
	}
	if downloaded.String() != "downloaded contents" {
		t.Fatalf("downloaded %q, want downloaded contents", downloaded.String())
	}

	uploadPath := filepath.Join(slttestlib.TempDir(t), "payload.txt")
	slttestlib.CreateTestFile(t, uploadPath, fileContent)
	response, err := RestPostUpload(
		server.URL+"/upload", uploadPath, "payload", map[string]string{"description": "fixture"},
	)
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}
	if string(response) != "uploaded" {
		t.Fatalf("upload response = %q, want uploaded", response)
	}
}

func TestDetectContentType(t *testing.T) {
	path := filepath.Join(slttestlib.TempDir(t), "fixture.json")
	slttestlib.CreateTestFile(t, path, strings.Repeat(`{"key":"value"}`, 40))

	contentType, buffer, err := DetectContentType(path)
	if err != nil {
		t.Fatalf("DetectContentType failed: %v", err)
	}
	if !strings.HasPrefix(contentType, "text/plain") {
		t.Fatalf("content type = %q, want text/plain", contentType)
	}
	if len(buffer) != 512 {
		t.Fatalf("buffer length = %d, want 512", len(buffer))
	}

	if _, _, err := DetectContentType(filepath.Join(slttestlib.TempDir(t), "missing")); err == nil {
		t.Fatal("DetectContentType unexpectedly accepted a missing file")
	}
}
