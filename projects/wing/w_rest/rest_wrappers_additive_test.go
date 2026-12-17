/*******************************************************************************
 * @file
 * @brief Tests REST error handling, configuration value encoding, and file transfers.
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

package w_rest

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"slt/slt_test_lib"
	"slt/wing/w_api"
)

type additiveRESTCase struct {
	name       string
	method     string
	path       string
	body       string
	parsesJSON bool
	call       func() error
}

func useAdditiveServer(t *testing.T, status int, body string, check func(*http.Request)) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			check(r)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)

	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatal(err)
	}
	original := baseUrl
	SetBaseURL(host, port)
	t.Cleanup(func() { baseUrl = original })
}

func additiveRESTCases() []additiveRESTCase {
	return []additiveRESTCase{
		{"apack list", http.MethodGet, w_api.ApackAllURI, `[{"Id":"a1"}]`, true, func() error {
			got, err := ApackList()
			if err == nil && (len(got) != 1 || got[0].Id != "a1") {
				return fmt.Errorf("unexpected apacks: %#v", got)
			}
			return err
		}},
		{"apack add", http.MethodPost, w_api.ApackAddURI, `{"Path":"installed"}`, true, func() error {
			got, err := ApackAdd("source")
			if err == nil && got != "installed" {
				return fmt.Errorf("path = %q", got)
			}
			return err
		}},
		{"apack info", http.MethodGet, "/api/apack/info/a1", `{"Id":"a1"}`, true, func() error { _, err := ApackInfo("a1"); return err }},
		{"apack remove", http.MethodDelete, "/api/apack/remove/a1", ``, false, func() error { _, err := ApackRemove("a1"); return err }},
		{"apack locate", http.MethodGet, "/api/apack/function-locate/fn", `[{"FunctionName":"fn"}]`, true, func() error { _, err := ApackFnLocate("fn"); return err }},
		{"apack run", http.MethodPost, "/api/apack/function-run/fn", `{"JobId":7}`, true, func() error { _, err := ApackFnRun("fn", map[string]string{"x": "y"}); return err }},

		{"boards all", http.MethodGet, w_api.BoardsAllURI, `[{"Id":"b1"}]`, true, func() error { _, err := GetAllBoards(); return err }},
		{"board info", http.MethodGet, "/api/board/info/b1", `[{"Id":"b1"}]`, true, func() error { _, err := GetBoard("b1"); return err }},
		{"board revision", http.MethodGet, "/api/board/info/b1/r2", `{"Id":"b1","Revision":"r2"}`, true, func() error { _, err := GetBoardRevision("b1", "r2"); return err }},
		{"board search", http.MethodGet, "/api/board/search/needle", `[{"Id":"b1"}]`, true, func() error { _, err := SearchBoard("needle"); return err }},

		{"config list", http.MethodGet, w_api.ConfigurationGetAllTokensURI, `[{"Key":"k"}]`, true, func() error { _, err := ConfigList(); return err }},
		{"config get", http.MethodGet, "/api/config/get-single-token/k/s", `{"Key":"k","Subkey":"s"}`, true, func() error { _, err := ConfigGet("k", "s"); return err }},
		{"config add empty", http.MethodPut, "/api/config/add-to/k/s", `{"Key":"k"}`, true, func() error { _, err := ConfigAddTo("k", "s", nil); return err }},
		{"config add one", http.MethodPut, "/api/config/add-to/k/s", `{"Key":"k"}`, true, func() error { _, err := ConfigAddTo("k", "s", []string{"one"}); return err }},
		{"config remove many", http.MethodPut, "/api/config/remove-from/k/s", `{"Key":"k"}`, true, func() error { _, err := ConfigRemoveFrom("k", "s", []string{"one", "two"}); return err }},
		{"config set", http.MethodPut, "/api/config/set/k/s", `{"Key":"k"}`, true, func() error { _, err := ConfigSet("k", "s", []string{"value"}); return err }},

		{"file list", http.MethodGet, w_api.FileListURI, `[{"Id":"f1"}]`, true, func() error { _, err := FileList(); return err }},
		{"file delete all", http.MethodDelete, w_api.FileDeleteAllURI, `true`, true, func() error { _, err := FileDeleteAll(); return err }},
		{"file delete", http.MethodDelete, "/api/file/delete/f1", `true`, true, func() error { _, err := FileDelete("f1"); return err }},

		{"kits all", http.MethodGet, w_api.KitsAllURI, `[{"Id":"k1"}]`, true, func() error { _, err := GetAllKits(); return err }},
		{"kit info", http.MethodGet, "/api/kit/info/k1", `[{"Id":"k1"}]`, true, func() error { _, err := GetKit("k1"); return err }},
		{"kit revision", http.MethodGet, "/api/kit/info/k1/r1", `{"Id":"k1"}`, true, func() error { _, err := GetKitRevision("k1", "r1"); return err }},

		{"resource lock status", http.MethodGet, "/api/resource-get-lock/r1", `{"ResourceId":"r1","IsLocked":true}`, true, func() error { _, err := ResourceGetLockStatus("r1"); return err }},
		{"resource lock ids", http.MethodGet, w_api.ResourceLockIdsURI, `["r1"]`, true, func() error { _, err := ResourceGetAllLockIds(); return err }},
		{"resource lock", http.MethodPost, "/api/resource-set-lock/r1", `{}`, false, func() error { return ResourceSetLockStatus("r1", "test", "work", 3) }},
		{"resource unlock", http.MethodDelete, "/api/resource-delete-lock/r1", `{}`, false, func() error { return ResourceDeleteLockStatus("r1") }},
		{"adapter lock", http.MethodPost, "/api/adapter/a1/lock-status", `{}`, false, func() error { return AdapterLock("a1", "test", "work", 3) }},
		{"adapter unlock", http.MethodDelete, "/api/adapter/a1/delete-lock-status", `{}`, false, func() error { return AdapterUnlock("a1") }},
		{"adapter lock status", http.MethodGet, "/api/adapter/a1/lock-status", `{"ResourceId":"a1"}`, true, func() error { _, err := AdapterLockStatus("a1"); return err }},

		{"parts all", http.MethodGet, w_api.PartsAllURI, `[{"Id":"p1"}]`, true, func() error { _, err := GetAllParts(); return err }},
		{"part info", http.MethodGet, "/api/part/info/p1", `{"Id":"p1"}`, true, func() error { _, err := GetPart("p1"); return err }},
		{"part search", http.MethodGet, "/api/part/search/needle", `[{"Id":"p1"}]`, true, func() error { _, err := SearchPart("needle"); return err }},

		{"server status", http.MethodGet, w_api.ServerStatusURI, `{"Version":"1.0"}`, true, func() error { _, err := ServerStatus(); return err }},
		{"server stop", http.MethodPost, w_api.ServerShutdownURI, `{}`, false, func() error { _, err := ServerStop(); return err }},
		{"server notify", http.MethodPost, w_api.ServerNotifyURI, `{}`, false, func() error { return ServerNotify("tests") }},
		{"timer", http.MethodGet, "/api/util/timer/25", `{"JobId":25}`, true, func() error { _, err := Timer(25); return err }},
		{"jlink status", http.MethodGet, w_api.JlinkStatusInfoURI, `{"Status":"ready"}`, true, func() error { _, err := JLinkStatus(); return err }},
		{"framers", http.MethodGet, w_api.ServerFramersURI, `["raw"]`, true, func() error { _, err := Framers(); return err }},

		{"tags all", http.MethodGet, w_api.TagListURI, `[{"TagId":1,"Name":"tag"}]`, true, func() error { _, err := GetAllTags(); return err }},
		{"tag create", http.MethodPost, w_api.TagCreateURI, `{"TagId":1,"Name":"tag"}`, true, func() error { _, err := CreateTag("tag", "desc", "blue"); return err }},
		{"tag remove", http.MethodDelete, "/api/tag/delete/1", `{}`, false, func() error { return RemoveTag("1") }},

		{"rps info", http.MethodGet, "/api/util/rpsinfo/f1", `{"JobId":1}`, true, func() error { _, err := GetRpsFileInfo("f1"); return err }},
		{"wireshark info", http.MethodGet, w_api.WiresharkInfoURI, `{"JobId":2}`, true, func() error { _, err := GetWiresharkInfo(); return err }},
		{"extcap setup", http.MethodPost, w_api.WiresharkExtcapSetupURI, `{"JobId":3}`, true, func() error { _, err := ExtcapSetup(); return err }},
		{"extcap setdown", http.MethodDelete, w_api.WiresharkExtcapSetdownURI, `{"JobId":4}`, true, func() error { _, err := ExtcapSetdown(); return err }},
		{"combine binary", http.MethodPost, w_api.UtilSimpleCombineConvertBinariesURI, `{"JobId":5}`, true, func() error { _, err := CombinedBinary("f1", "f2", "0x1000", "out.bin"); return err }},
	}
}

func TestAdditiveRESTWrappersSuccessMalformedAndHTTPError(t *testing.T) {
	for _, tc := range additiveRESTCases() {
		t.Run(tc.name+"/success", func(t *testing.T) {
			useAdditiveServer(t, http.StatusOK, tc.body, func(r *http.Request) {
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Errorf("request = %s %s, want %s %s", r.Method, r.URL.Path, tc.method, tc.path)
				}
			})
			if err := tc.call(); err != nil {
				t.Fatalf("success call failed: %v", err)
			}
		})

		if tc.parsesJSON {
			t.Run(tc.name+"/malformed JSON", func(t *testing.T) {
				useAdditiveServer(t, http.StatusOK, `{`, nil)
				if err := tc.call(); err == nil {
					t.Fatal("malformed JSON unexpectedly succeeded")
				}
			})
		}

		t.Run(tc.name+"/HTTP error", func(t *testing.T) {
			useAdditiveServer(t, http.StatusBadGateway, `{"Message":"test failure"}`, nil)
			if err := tc.call(); err == nil {
				t.Fatal("HTTP error unexpectedly succeeded")
			}
		})
	}
}

func TestAdditiveConfigRequestValueEncoding(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   string
		call   func(string, string, []string) (*w_api.WingConfigCompleteToken, error)
	}{
		{"empty", nil, "", ConfigSet},
		{"single", []string{`a"b`}, `"a\"b"`, ConfigAddTo},
		{"multiple", []string{"a", "b"}, `["a","b"]`, ConfigRemoveFrom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveServer(t, http.StatusOK, `{}`, func(r *http.Request) {
				var body map[string]string
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if got := body["jsonValue"]; got != tc.want {
					t.Errorf("jsonValue = %q, want %q", got, tc.want)
				}
			})
			if _, err := tc.call("key", "subkey", tc.values); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAdditiveFileUploadAndDownload(t *testing.T) {
	dir := slttestlib.TempDir(t)
	source := filepath.Join(dir, "source.txt")
	if err := os.WriteFile(source, []byte("upload contents"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("upload", func(t *testing.T) {
		useAdditiveServer(t, http.StatusOK, `{"Id":"uploaded"}`, func(r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != w_api.FileUploadURI {
				t.Errorf("request = %s %s", r.Method, r.URL.Path)
			}
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("parse multipart: %v", err)
			}
			if got := r.FormValue(w_api.FileUploadInput_uploadName); got != "remote.txt" {
				t.Errorf("upload name = %q", got)
			}
			file, _, err := r.FormFile(w_api.FileUploadInput_uploadFile)
			if err != nil {
				t.Fatalf("form file: %v", err)
			}
			defer file.Close()
			got, _ := io.ReadAll(file)
			if string(got) != "upload contents" {
				t.Errorf("uploaded contents = %q", got)
			}
		})
		info, err := FileUpload("remote.txt", source)
		if err != nil || info.Id != "uploaded" {
			t.Fatalf("FileUpload() = %#v, %v", info, err)
		}
	})

	t.Run("upload missing source", func(t *testing.T) {
		if _, err := FileUpload("", filepath.Join(dir, "missing")); err == nil {
			t.Fatal("missing upload source unexpectedly succeeded")
		}
	})

	t.Run("download", func(t *testing.T) {
		useAdditiveServer(t, http.StatusOK, "download contents", func(r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/api/file/download/remote.txt" {
				t.Errorf("request = %s %s", r.Method, r.URL.Path)
			}
		})
		output := filepath.Join(dir, "download.txt")
		if err := FileDownload("remote.txt", output); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(output)
		if err != nil || string(got) != "download contents" {
			t.Fatalf("downloaded = %q, %v", got, err)
		}
	})

	t.Run("download HTTP error", func(t *testing.T) {
		useAdditiveServer(t, http.StatusNotFound, "missing", nil)
		if err := FileDownload("missing", filepath.Join(dir, "failed.txt")); err == nil {
			t.Fatal("download HTTP error unexpectedly succeeded")
		}
	})
}

func TestAdditivePrintApackBranches(t *testing.T) {
	for _, apack := range []*w_api.WingApack{
		{Id: "valid", Label: "ok", IsValid: true},
		{Id: "invalid", Label: "bad", IsValid: false, ErrorMessage: "broken"},
	} {
		t.Run(apack.Id, func(t *testing.T) {
			old := os.Stdout
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			os.Stdout = writer
			PrintApack(apack, true)
			_ = writer.Close()
			os.Stdout = old
			output, readErr := io.ReadAll(reader)
			_ = reader.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
			if !strings.Contains(string(output), apack.Id) || !strings.Contains(string(output), apack.Label) {
				t.Errorf("output does not describe apack: %q", output)
			}
			if !apack.IsValid && !strings.Contains(string(output), "broken") {
				t.Errorf("invalid output omits error: %q", output)
			}
		})
	}
}
