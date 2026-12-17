/*******************************************************************************
 * @file
 * @brief Tests listener port exhaustion and simulated adapter discovery files.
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

package w_net

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestMain(m *testing.M) {
	os.Exit(slttestlib.RunTests(m))
}

func TestOpenServerOnNextAvailablePortAndExhaustion(t *testing.T) {
	occupied, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	port := occupied.Addr().(*net.TCPAddr).Port

	if _, err := OpenServerOnNextAvailablePort(port, port); err == nil {
		t.Fatal("expected an exhausted port range to fail")
	}

	result, err := OpenServerOnNextAvailablePort(port, port+20)
	if err != nil {
		t.Fatal(err)
	}
	defer (*result.Listener).Close()
	if result.Port <= port || result.Port > port+20 {
		t.Fatalf("selected port %d outside expected range", result.Port)
	}
}

func TestAdapterDiscoveryFiles(t *testing.T) {
	home := slttestlib.FakeHome(t)
	first, err := DetermineAdapterDiscoveryFile("sim")
	if err != nil {
		t.Fatal(err)
	}
	wantDir := filepath.Join(home, ".silabs", "sdm", ".adapter")
	if filepath.Dir(first) != wantDir || filepath.Base(first) != "sim.0" {
		t.Fatalf("unexpected discovery path %q", first)
	}
	if err := os.WriteFile(first, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	second, err := DetermineAdapterDiscoveryFile("sim")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(second) != "sim.1" {
		t.Fatalf("expected next discovery file, got %q", second)
	}

	server := NewSimAdapter()
	server.Ports["debug"] = &PortAndListener{Port: 12345}
	id, err := WriteAdapterDiscoveryFileWithHardware(
		"simulator", second, server, "1.2.3", "adapter-id",
		[]string{"BRD1"}, []string{"EFR32"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if id != "adapter-id" {
		t.Fatalf("unexpected adapter id %q", id)
	}
	var data map[string]any
	raw, err := os.ReadFile(second)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if data["type"] != "simulator" || data["firmwareVersion"] != "1.2.3" ||
		data["debugPort"] != float64(12345) {
		t.Fatalf("unexpected discovery JSON: %#v", data)
	}
	if _, ok := data["firmwareBuild"]; !ok {
		t.Fatal("firmware build timestamp was not written")
	}

	third := filepath.Join(wantDir, "plain.0")
	got, err := WriteAdapterDiscoveryFile("plain", third, NewSimAdapter(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Base(third) {
		t.Fatalf("fallback id = %q, want %q", got, filepath.Base(third))
	}
}
