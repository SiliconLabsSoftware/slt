/*******************************************************************************
 * @file
 * @brief Tests capture interface requests, status handling, and malformed responses.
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
	"fmt"
	"net/http"
	"reflect"
	"slt/wing/w_api"
	"strings"
	"testing"
)

func TestAdditiveCiTokenIsAll(t *testing.T) {
	if !CI_ALL.IsAll() {
		t.Fatal("CI_ALL should report IsAll")
	}
	if CiToken("capture-1").IsAll() {
		t.Fatal("ordinary capture token should not report IsAll")
	}
}

func TestAdditiveCaptureRequestsAndSuccesses(t *testing.T) {
	const token = CiToken("capture-1")
	calls := []additiveRESTCall{
		{"list", http.MethodGet, "/api/capture/list", `[{}]`, nil, func() error {
			captures, err := CaptureList()
			if err == nil && len(captures) != 1 {
				return fmt.Errorf("captures length = %d", len(captures))
			}
			return err
		}},
		{"info", http.MethodGet, "/api/capture/info/capture-1", `{}`, nil, func() error { _, err := CaptureInfo(token); return err }},
		{"ids", http.MethodGet, "/api/capture/list-ids", `["capture-1"]`, nil, func() error {
			ids, err := CaptureIds()
			if err == nil && (len(ids) != 1 || *ids[0] != "capture-1") {
				return fmt.Errorf("ids = %#v", ids)
			}
			return err
		}},
		{"status idle", http.MethodGet, "/api/capture/status/capture-1", `{"Status":"idle"}`, nil, func() error {
			status, err := CaptureStatus(token)
			if err == nil && status != w_api.WingCaptureStatus_idle {
				return fmt.Errorf("status = %q", status)
			}
			return err
		}},
		{"analytics", http.MethodGet, "/api/capture/analytics/capture-1", `{}`, nil, func() error { _, err := CaptureAnalytics(token); return err }},
		{"create", http.MethodPost, "/api/capture/create", `{}`, map[string]any{"name": "test", "outputMode": "both", "pcapngPath": "capture.pcapng", "logFilePath": "capture.log"}, func() error { _, err := CaptureCreate("test", "both", "capture.pcapng", "capture.log"); return err }},
		{"delete", http.MethodDelete, "/api/capture/delete/capture-1", `{}`, nil, func() error {
			ok, err := CaptureDelete(token)
			if err == nil && !ok {
				return fmt.Errorf("delete returned false")
			}
			return err
		}},
		{"start", http.MethodPut, "/api/capture/start/capture-1", `{}`, map[string]any{"captureToken": string(token)}, func() error {
			ok, err := CaptureStart(token)
			if err == nil && !ok {
				return fmt.Errorf("start returned false")
			}
			return err
		}},
		{"stop", http.MethodPut, "/api/capture/stop/capture-1", `{}`, nil, func() error { _, err := CaptureStop(token); return err }},
		{"pause", http.MethodPut, "/api/capture/pause/capture-1", `{}`, nil, func() error { _, err := CapturePause(token); return err }},
		{"unpause", http.MethodPut, "/api/capture/unpause/capture-1", `{}`, nil, func() error { _, err := CaptureUnpause(token); return err }},
		{"output", http.MethodPut, "/api/capture/set-output/capture-1", `{}`, map[string]any{"outputMode": "pcap", "pcapngPath": "out.pcapng", "logFilePath": "out.log"}, func() error { return CaptureOutput(token, "pcap", "out.pcapng", "out.log") }},
		{"adapter add", http.MethodPut, "/api/capture/add/capture-1", `{}`, map[string]any{"captureToken": string(token), "tokens": []any{"adapter-1"}}, func() error { _, err := CaptureAdapterAdd(token, "adapter-1"); return err }},
		{"adapter remove", http.MethodPut, "/api/capture/remove/capture-1", `{}`, map[string]any{"tokens": []any{"adapter-1"}}, func() error { _, err := CaptureAdapterRemove(token, "adapter-1"); return err }},
		{"refresh sources", http.MethodPut, "/api/capture/refresh-sources/capture-1", `{}`, nil, func() error { _, err := CaptureRefreshSources(token); return err }},
		{"is running true", http.MethodGet, "/api/capture/is-running/capture-1", `true`, nil, func() error {
			running, err := CaptureIsRunning(token)
			if err == nil && !running {
				return fmt.Errorf("is-running returned false")
			}
			return err
		}},
		{"rename", http.MethodPut, "/api/capture/rename/capture-1/new-name", `{}`, map[string]any{"newName": "new-name"}, func() error { return CaptureRename(token, "new-name") }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) { runAdditiveRESTCall(t, tc) })
	}
}

func TestAdditiveCaptureStatusBranches(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     w_api.WingCaptureStatus
		wantErr  string
	}{
		{"running", `{"Status":"running"}`, w_api.WingCaptureStatus_running, ""},
		{"paused", `{"Status":"paused"}`, w_api.WingCaptureStatus_paused, ""},
		{"unknown", `{"Status":"unexpected"}`, "", "unknown capture status"},
		{"malformed", `{`, "", "unexpected end"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(tc.response)) })
			got, err := CaptureStatus(CiToken("capture-1"))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("CaptureStatus() = %q, %v; want %q, nil", got, err, tc.want)
			}
		})
	}
}

func TestAdditiveCaptureMalformedJSON(t *testing.T) {
	tests := []struct {
		name string
		call func() error
	}{
		{"list", func() error { _, err := CaptureList(); return err }},
		{"info", func() error { _, err := CaptureInfo("capture-1"); return err }},
		{"ids", func() error { _, err := CaptureIds(); return err }},
		{"analytics", func() error { _, err := CaptureAnalytics("capture-1"); return err }},
		{"create", func() error { _, err := CaptureCreate("name", "mode", "pcap", "log"); return err }},
		{"is running", func() error { _, err := CaptureIsRunning("capture-1"); return err }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{`)) })
			if err := tc.call(); err == nil {
				t.Fatal("expected JSON decoding error")
			}
		})
	}
}

func TestAdditiveCaptureHTTPErrorsReturnFalse(t *testing.T) {
	tests := []struct {
		name string
		call func() (bool, error)
	}{
		{"delete", func() (bool, error) { return CaptureDelete("capture-1") }},
		{"start", func() (bool, error) { return CaptureStart("capture-1") }},
		{"stop", func() (bool, error) { return CaptureStop("capture-1") }},
		{"pause", func() (bool, error) { return CapturePause("capture-1") }},
		{"unpause", func() (bool, error) { return CaptureUnpause("capture-1") }},
		{"adapter add", func() (bool, error) { return CaptureAdapterAdd("capture-1", "adapter-1") }},
		{"adapter remove", func() (bool, error) { return CaptureAdapterRemove("capture-1", "adapter-1") }},
		{"refresh", func() (bool, error) { return CaptureRefreshSources("capture-1") }},
		{"is running", func() (bool, error) { return CaptureIsRunning("capture-1") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "forced failure", http.StatusBadGateway)
			})
			got, err := tc.call()
			if got || err == nil || !strings.Contains(err.Error(), "502") {
				t.Fatalf("result = %v, %v; want false and HTTP 502 error", got, err)
			}
		})
	}
}

func TestAdditiveCaptureOutputAndRenameHTTPErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"output", func() error { return CaptureOutput("capture-1", "mode", "pcap", "log") }},
		{"rename", func() error { return CaptureRename("capture-1", "renamed") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "forced failure", http.StatusServiceUnavailable)
			})
			if err := tc.call(); err == nil {
				t.Fatal("expected HTTP error")
			}
		})
	}
}

func TestAdditiveCaptureListValues(t *testing.T) {
	useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"Token":"capture-1"}]`))
	})
	captures, err := CaptureList()
	if err != nil {
		t.Fatal(err)
	}
	if len(captures) != 1 {
		t.Fatalf("captures = %#v", captures)
	}
	// This assertion intentionally avoids depending on any server outside httptest.
	if reflect.ValueOf(captures[0]).IsNil() {
		t.Fatal("decoded capture is nil")
	}
}
