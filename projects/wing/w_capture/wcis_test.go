/*******************************************************************************
 * @file
 * @brief Tests persistence and path resolution of capture interface registrations.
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

package w_capture

import (
	"os"
	"path/filepath"
	"testing"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
)

func TestWcisCaptureInterfaceLifecycle(t *testing.T) {
	home := slttestlib.FakeHome(t)
	wcis := CreateWcis()
	wantStorage := filepath.Join(home, w_api.SilabsRootDirectory, "capture")
	if got := wcis.storage.Directory(); got != wantStorage {
		t.Fatalf("storage directory = %q, want %q", got, wantStorage)
	}

	first, err := wcis.CreateCaptureInterface("", "pcapng", "", "")
	if err != nil {
		t.Fatalf("CreateCaptureInterface() error = %v", err)
	}
	if first.Id != "wci-0" || first.Name != "Capture Interface 0" {
		t.Errorf("unexpected generated identity: %#v", first)
	}
	if first.PcapngFilePath != "wci-0.pcapng" || first.LogFilePath != "wci-0.log" || first.ControlSocketPath != "wci-0.sock" {
		t.Errorf("unexpected generated paths: %#v", first)
	}
	if first.CaptureStatus != string(w_api.WingCaptureStatus_idle) ||
		first.OutputMode != string(w_api.WingCaptureInterfaceOutputMode_pcapng) ||
		first.CreationTimestamp <= 0 {
		t.Errorf("unexpected generated defaults: %#v", first)
	}

	second, err := wcis.CreateCaptureInterface("Named", "pcapng", "capture.pcapng", "capture.log")
	if err != nil {
		t.Fatalf("second CreateCaptureInterface() error = %v", err)
	}
	if second.Id != "wci-1" || second.Name != "Named" || second.PcapngFilePath != "capture.pcapng" || second.LogFilePath != "capture.log" {
		t.Errorf("unexpected explicit capture interface: %#v", second)
	}

	second.Sources = []*w_api.WingDebugChannelSource{{Token: "source-1", Hostname: "localhost", Port: 4900}}
	if err := wcis.SaveCaptureInterface(second); err != nil {
		t.Fatalf("SaveCaptureInterface() error = %v", err)
	}
	loaded, err := wcis.CaptureInterface(second.Id)
	if err != nil {
		t.Fatalf("CaptureInterface() error = %v", err)
	}
	if loaded.Name != second.Name || len(loaded.Sources) != 1 || loaded.Sources[0].Token != "source-1" {
		t.Errorf("loaded interface does not match saved interface: %#v", loaded)
	}

	ids, err := wcis.CaptureInterfaceIds()
	if err != nil {
		t.Fatalf("CaptureInterfaceIds() error = %v", err)
	}
	if len(ids) != 2 {
		t.Errorf("CaptureInterfaceIds() = %v, want two IDs", ids)
	}
	if err := wcis.DeleteCaptureInterface(first.Id); err != nil {
		t.Fatalf("DeleteCaptureInterface() error = %v", err)
	}
	if _, err := wcis.CaptureInterface(first.Id); err == nil {
		t.Error("deleted capture interface could still be loaded")
	}
}

func TestWcisResolvePath(t *testing.T) {
	slttestlib.FakeHome(t)
	wcis := CreateWcis()

	if got := wcis.ResolvePath(""); got != "" {
		t.Errorf("ResolvePath(empty) = %q", got)
	}
	absolute := filepath.Join(filepath.VolumeName(wcis.storage.Directory())+string(os.PathSeparator), "captures", "file.pcapng")
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(wcis.storage.Directory(), "absolute.pcapng")
	}
	if got := wcis.ResolvePath(absolute); got != absolute {
		t.Errorf("ResolvePath(absolute) = %q, want %q", got, absolute)
	}
	if got, want := wcis.ResolvePath("relative.pcapng"), filepath.Join(wcis.storage.Directory(), "relative.pcapng"); got != want {
		t.Errorf("ResolvePath(relative) = %q, want %q", got, want)
	}
}

func TestWcisRejectsMalformedStoredJSON(t *testing.T) {
	slttestlib.FakeHome(t)
	wcis := CreateWcis()
	if err := wcis.storage.Save("broken", []byte("{")); err != nil {
		t.Fatalf("failed to seed malformed JSON: %v", err)
	}
	if _, err := wcis.CaptureInterface("broken"); err == nil {
		t.Fatal("CaptureInterface() accepted malformed JSON")
	}
}
