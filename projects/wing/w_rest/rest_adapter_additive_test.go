/*******************************************************************************
 * @file
 * @brief Tests adapter requests and handling of malformed responses and HTTP errors.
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
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slt/wing/w_api"
	"strings"
	"testing"
)

type additiveRESTCall struct {
	name       string
	method     string
	path       string
	response   string
	bodyValues map[string]any
	call       func() error
}

func useAdditiveTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	original := baseUrl
	server := httptest.NewServer(handler)
	parsed, err := url.Parse(server.URL)
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	SetBaseURL(parsed.Hostname(), mustAdditivePort(t, parsed))
	t.Cleanup(func() {
		baseUrl = original
		server.Close()
	})
	return server
}

func mustAdditivePort(t *testing.T, parsed *url.URL) int {
	t.Helper()
	var port int
	if _, err := fmt.Sscanf(parsed.Port(), "%d", &port); err != nil {
		t.Fatalf("parse test server port: %v", err)
	}
	return port
}

func runAdditiveRESTCall(t *testing.T, tc additiveRESTCall) {
	t.Helper()
	useAdditiveTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != tc.method {
			t.Errorf("method = %q, want %q", r.Method, tc.method)
		}
		if r.URL.EscapedPath() != tc.path {
			t.Errorf("path = %q, want %q", r.URL.EscapedPath(), tc.path)
		}
		if tc.bodyValues != nil {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request body: %v", err)
			}
			for key, want := range tc.bodyValues {
				if got := body[key]; !reflect.DeepEqual(got, want) {
					t.Errorf("body[%q] = %#v, want %#v", key, got, want)
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tc.response))
	})
	if err := tc.call(); err != nil {
		t.Fatalf("call returned error: %v", err)
	}
}

func TestAdditiveAdapterRequestsAndSuccesses(t *testing.T) {
	const id = "adapter-1"
	calls := []additiveRESTCall{
		{"get all", http.MethodGet, "/api/adapters", `[]`, nil, func() error { _, err := GetAllAdapters(); return err }},
		{"hardware", http.MethodGet, "/api/adapter/adapter-1/hardware", `{}`, nil, func() error { _, err := GetAdapterHardware(id); return err }},
		{"unset board", http.MethodDelete, "/api/adapter/adapter-1/board-override-unset/board-1/A", `{}`, nil, func() error { return AdapterOverrideUnsetBoard(id, "board-1", "A") }},
		{"add board", http.MethodPost, "/api/adapter/adapter-1/board-override-add/board-1/A", `{}`, map[string]any{"adapterId": id, "boardId": "board-1", "boardRevision": "A"}, func() error { return AdapterOverrideAddBoard(id, "board-1", "A") }},
		{"remove board", http.MethodPost, "/api/adapter/adapter-1/board-override-remove/board-1/A", `{}`, nil, func() error { return AdapterOverrideRemoveBoard(id, "board-1", "A") }},
		{"unset part", http.MethodDelete, "/api/adapter/adapter-1/part-override-unset/part-1", `{}`, nil, func() error { return AdapterOverrideUnsetPart(id, "part-1") }},
		{"add part", http.MethodPost, "/api/adapter/adapter-1/part-override-add/part-1", `{}`, nil, func() error { return AdapterOverrideAddPart(id, "part-1") }},
		{"remove part", http.MethodPost, "/api/adapter/adapter-1/part-override-remove/part-1", `{}`, nil, func() error { return AdapterOverrideRemovePart(id, "part-1") }},
		{"clear overrides", http.MethodDelete, "/api/adapter/adapter-1/override-clear", `{}`, nil, func() error { return AdapterOverrideClear(id) }},
		{"info", http.MethodGet, "/api/adapter/adapter-1/get-info", `{}`, nil, func() error { _, err := GetAdapterInfo(id); return err }},
		{"unprepare", http.MethodPost, "/api/adapter/adapter-1/unprepare", `{}`, nil, func() error { return AdapterUnprepare(id) }},
		{"connections", http.MethodGet, "/api/adapter/adapter-1/list-connections", `[]`, nil, func() error { _, err := GetAdapterConnections(id); return err }},
		{"upgrade info", http.MethodGet, "/api/adapter/adapter-1/upgrade-info", `{}`, nil, func() error { _, err := AdapterUpgradeInfo(id); return err }},
		{"upgrade file", http.MethodPost, "/api/adapter/upgrade/adapter-1/fw.gbl", `{}`, map[string]any{"firmwareFile": "fw.gbl"}, func() error { _, err := AdapterUpgradeFirmware(id, "fw.gbl"); return err }},
		{"property set", http.MethodPut, "/api/adapter/adapter-1/property/nickname", `{}`, map[string]any{"propertyValue": "desk"}, func() error { _, err := AdapterPropertySet(id, "nickname", "desk"); return err }},
		{"property get", http.MethodGet, "/api/adapter/adapter-1/property/nickname", `{}`, nil, func() error { _, err := AdapterPropertyGet(id, "nickname"); return err }},
		{"property metadata", http.MethodGet, "/api/adapter/adapter-1/property-metadata/nickname", `{}`, nil, func() error { _, err := AdapterPropertyMeta(id, "nickname"); return err }},
		{"property list", http.MethodGet, "/api/adapter/adapter-1/properties", `["nickname"]`, nil, func() error {
			values, err := AdapterPropertyList(id)
			if err == nil && !reflect.DeepEqual(values, []string{"nickname"}) {
				return fmt.Errorf("properties = %#v", values)
			}
			return err
		}},
		{"upgrade version", http.MethodPost, "/api/adapter/upgrade-version/adapter-1/1.2.3", `{}`, nil, func() error { _, err := AdapterUpgradeFirmwareVersion(id, "1.2.3"); return err }},
		{"load rps", http.MethodPost, "/api/adapter/load-rps/adapter-1/image.rps", `{}`, nil, func() error { _, err := AdapterLoadRps(id, "image.rps"); return err }},
		{"flash", http.MethodPost, "/api/adapter/flash/adapter-1/image.hex", `{}`, nil, func() error { _, err := AdapterFlash(id, "image.hex"); return err }},
		{"full flash", http.MethodPost, "/api/adapter/flash-full/adapter-1", `{}`, map[string]any{"adapterId": id}, func() error { _, err := AdapterFullFlash(id, &w_api.WingFlashOptions{}); return err }},
		{"tag add", http.MethodPut, "/api/adapter/adapter-1/tag/add", `{}`, map[string]any{"adapterId": id, "tags": []any{"one", "two"}}, func() error { return AdapterTagAdd(id, []string{"one", "two"}) }},
		{"tag remove", http.MethodPut, "/api/adapter/adapter-1/tag/remove", `{}`, map[string]any{"tags": []any{"one"}}, func() error { return AdapterTagRemove(id, []string{"one"}) }},
		{"tag list", http.MethodGet, "/api/adapter/adapter-1/tags", `["one"]`, nil, func() error { _, err := AdapterTagList(id); return err }},
		{"run ability", http.MethodPost, "/api/adapter/run-ability/adapter-1/debug", `{}`, nil, func() error { _, err := AdapterRunAbility(id, "debug"); return err }},
		{"mass erase", http.MethodPut, "/api/adapter/adapter-1/mass-erase", `{}`, nil, func() error { _, err := AdapterMassErase(id); return err }},
		{"reset", http.MethodPost, "/api/adapter/adapter-1/reset", `{}`, nil, func() error { _, err := AdapterReset(id); return err }},
		{"target reset", http.MethodPost, "/api/adapter/adapter-1/target-reset/125", `{}`, map[string]any{"delayMs": "125"}, func() error { _, err := AdapterTargetReset(id, 125); return err }},
		{"time sync", http.MethodPost, "/api/adapter/time-sync", `{}`, map[string]any{"adapterIds": []any{id, "adapter-2"}}, func() error { _, err := AdaptersTimeSync([]string{id, "adapter-2"}); return err }},
		{"cached ids", http.MethodGet, "/api/adapters-cached", `["adapter-1"]`, nil, func() error { _, err := GetAllCachedAdapterIds(); return err }},
		{"cached adapter", http.MethodGet, "/api/adapter-cached/adapter-1", `{}`, nil, func() error { _, err := GetCachedAdapter(id); return err }},
		{"ci create", http.MethodPut, "/api/adapter/adapter-1/ci-create", `{}`, nil, func() error { _, err := AdapterCiCreate(id); return err }},
		{"ci find", http.MethodGet, "/api/adapter/adapter-1/ci-find", `{}`, nil, func() error { _, err := AdapterCiFind(id); return err }},
		{"ci delete", http.MethodDelete, "/api/adapter/adapter-1/ci-delete", `{}`, nil, func() error { _, err := AdapterCiDelete(id); return err }},
		{"ctune get", http.MethodGet, "/api/adapter/adapter-1/ctune-get", `{}`, nil, func() error { _, err := AdapterCtuneGet(id); return err }},
		{"ctune set", http.MethodPut, "/api/adapter/adapter-1/ctune-set", `{}`, map[string]any{"ctune": "42"}, func() error { _, err := AdapterCtuneSet(id, 42); return err }},
		{"ctune autoset", http.MethodPut, "/api/adapter/adapter-1/ctune-autoset", `{}`, nil, func() error { _, err := AdapterCtuneAutoset(id); return err }},
		{"port info", http.MethodGet, "/api/adapter/adapter-1/port/uart/info", `{}`, nil, func() error { _, err := AdapterPortInfo(id, "uart"); return err }},
		{"port framer", http.MethodPut, "/api/adapter/adapter-1/port/uart/framer", `{}`, map[string]any{"outgoingFramer": "out", "incomingFramer": "in"}, func() error { _, err := AdapterPortFramerSet(id, "uart", "out", "in"); return err }},
		{"clear all", http.MethodDelete, "/api/adapter/remove-all", `{}`, nil, func() error { return AdaptersClearAll() }},
		{"scan again", http.MethodPost, "/api/adapter/scan-again", `{}`, nil, func() error { return AdaptersScanAgain() }},
		{"clear and scan", http.MethodPost, "/api/adapter/clear-and-scan", `{}`, nil, func() error { return AdaptersClearAndScan() }},
		{"capture configuration", http.MethodPut, "/api/adapter/adapter-1/capture-configuration", `{}`, map[string]any{"adapterId": id}, func() error {
			_, err := AdapterSetCaptureConfiguration(id, &w_api.WingAdapterCaptureConfiguration{IncludeAem: true})
			return err
		}},
		{"firmware versions", http.MethodGet, "/api/fwpackage/list", `{}`, nil, func() error { _, err := AdapterListFwVersions(); return err }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) { runAdditiveRESTCall(t, tc) })
	}
}

func TestAdditiveAdapterMalformedJSONAndHTTPErrors(t *testing.T) {
	malformed := []struct {
		name string
		call func() error
	}{
		{"list", func() error { _, err := GetAllAdapters(); return err }},
		{"object", func() error { _, err := GetAdapterHardware("adapter-1"); return err }},
		{"job", func() error { _, err := AdapterReset("adapter-1"); return err }},
		{"strings", func() error { _, err := AdapterPropertyList("adapter-1"); return err }},
	}
	for _, tc := range malformed {
		t.Run("malformed "+tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{`)) })
			if err := tc.call(); err == nil {
				t.Fatal("expected JSON decoding error")
			}
		})
	}

	errorCalls := []struct {
		name string
		call func() error
	}{
		{"get", func() error { _, err := GetAllAdapters(); return err }},
		{"post", func() error { return AdapterUnprepare("adapter-1") }},
		{"put", func() error { _, err := AdapterMassErase("adapter-1"); return err }},
		{"delete", func() error { return AdapterOverrideClear("adapter-1") }},
	}
	for _, tc := range errorCalls {
		t.Run("http error "+tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "forced failure", http.StatusInternalServerError)
			})
			err := tc.call()
			if err == nil || !strings.Contains(err.Error(), "500") {
				t.Fatalf("error = %v, want HTTP 500 error", err)
			}
		})
	}
}
