/*******************************************************************************
 * @file
 * @brief Tests detection of capture formats from file paths and text contents.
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

package w_pcapng

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestInputTypeNames(t *testing.T) {
	tests := []struct {
		input InputType
		want  string
	}{
		{input: INPUT_TYPE_NOT_EXIST, want: "Non-existent file"},
		{input: INPUT_TYPE_UNKNOWN, want: "Unknown file type"},
		{input: INPUT_TYPE_ISD, want: "Network Analyzer ISD file"},
		{input: INPUT_TYPE_LOG_NA, want: "Network Analyzer individual log file"},
		{input: INPUT_TYPE_LOG_SIMULATOR, want: "Simulator log file"},
		{input: INPUT_TYPE_PCAPNG, want: "PcapNG File Format"},
		{input: InputType(999), want: "Unknown file type"},
	}

	for _, test := range tests {
		if got := test.input.Name(); got != test.want {
			t.Errorf("InputType(%d).Name() = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestDetectInputTypeByTextContent(t *testing.T) {
	tests := []struct {
		name string
		text string
		want InputType
	}{
		{
			name: "Network Analyzer",
			text: "# (c) Ember - InSight Desktop\n[123 device] [payload]",
			want: INPUT_TYPE_LOG_NA,
		},
		{
			name: "simulator",
			text: "[123 node SIM PHY TX] [AABB]",
			want: INPUT_TYPE_LOG_SIMULATOR,
		},
		{
			name: "unknown",
			text: "ordinary text",
			want: INPUT_TYPE_UNKNOWN,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := DetectInputTypeByTextContent(test.text); got != test.want {
				t.Fatalf("DetectInputTypeByTextContent() = %s, want %s", got.Name(), test.want.Name())
			}
		})
	}
}

func TestDetectInputTypeByPath(t *testing.T) {
	root := slttestlib.TempDir(t)

	if got := DetectInputTypeByPath(filepath.Join(root, "missing")); got != INPUT_TYPE_NOT_EXIST {
		t.Fatalf("missing path type = %s, want non-existent", got.Name())
	}

	naLog := filepath.Join(root, "network-analyzer.log")
	slttestlib.CreateTestFile(t, naLog, strings.Repeat("# (c) Ember - InSight Desktop\n", 24))
	if got := DetectInputTypeByPath(naLog); got != INPUT_TYPE_LOG_NA {
		t.Fatalf("Network Analyzer log type = %s", got.Name())
	}

	simulatorLog := filepath.Join(root, "simulator.log")
	slttestlib.CreateTestFile(t, simulatorLog, strings.Repeat("[123 node SIM PHY TX] [AABB]\n", 24))
	if got := DetectInputTypeByPath(simulatorLog); got != INPUT_TYPE_LOG_SIMULATOR {
		t.Fatalf("simulator log type = %s", got.Name())
	}

	unknownText := filepath.Join(root, "unknown.txt")
	slttestlib.CreateTestFile(t, unknownText, strings.Repeat("ordinary text without a known marker\n", 24))
	if got := DetectInputTypeByPath(unknownText); got != INPUT_TYPE_UNKNOWN {
		t.Fatalf("unknown text type = %s, want unknown", got.Name())
	}

	isd := filepath.Join(root, "capture.isd")
	createDetectionZip(t, isd)
	if got := DetectInputTypeByPath(isd); got != INPUT_TYPE_ISD {
		t.Fatalf("zip type = %s, want ISD", got.Name())
	}

	pcapPath := filepath.Join(root, "capture.pcapng")
	createDetectionPcapng(t, pcapPath)
	if got := DetectInputTypeByPath(pcapPath); got != INPUT_TYPE_PCAPNG {
		t.Fatalf("pcapng type = %s, want pcapng", got.Name())
	}

}

func createDetectionZip(t *testing.T, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	writer := zip.NewWriter(file)
	entry, err := writer.CreateHeader(&zip.FileHeader{Name: "segments.file", Method: zip.Store})
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := entry.Write([]byte(strings.Repeat("segment data\n", 64))); err != nil {
		t.Fatalf("write zip entry: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close zip file: %v", err)
	}
}

func createDetectionPcapng(t *testing.T, path string) {
	t.Helper()
	output, err := OutputToPcapNgFile(path, true)
	if err != nil {
		t.Fatalf("create pcapng: %v", err)
	}
	if err := output.WriteSectionHeaderBlock("test", "test", "test"); err != nil {
		t.Fatalf("write section header: %v", err)
	}
	if err := output.WriteInterfaceDescriptionBlock(
		LT_SilabsDebugChannel, SnapLenNoLimit, TR_Microseconds, "test", "test",
	); err != nil {
		t.Fatalf("write interface description: %v", err)
	}
	payload := make([]byte, 64)
	for i := 0; i < 10; i++ {
		if err := output.WriteEnhancedPacketBlock(0, uint64(i), 64, 64, payload); err != nil {
			t.Fatalf("write packet: %v", err)
		}
	}
	output.Close()
}
