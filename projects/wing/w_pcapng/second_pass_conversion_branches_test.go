/*******************************************************************************
 * @file
 * @brief Tests capture and log conversion, formatting, and input/output failures.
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
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_dch"
)

func TestSecondPassPcapConvertEntrypoints(t *testing.T) {
	dir := slttestlib.TempDir(t)

	if err := PcapConvert(LT_FifteenFourNoFCS, filepath.Join(dir, "missing"), "auto", filepath.Join(dir, "out"), true); err == nil {
		t.Fatal("missing auto input was accepted")
	}
	unknown := filepath.Join(dir, "unknown.txt")
	slttestlib.CreateTestFile(t, unknown, strings.Repeat("ordinary unknown input\n", 32))
	if err := PcapConvert(LT_FifteenFourNoFCS, unknown, "auto", filepath.Join(dir, "unknown.pcapng"), true); err == nil {
		t.Fatal("unknown auto input was accepted")
	}
	if err := PcapConvert(LT_FifteenFourNoFCS, unknown, "log", filepath.Join(dir, "bad-log.pcapng"), true); err == nil {
		t.Fatal("non-log input was accepted as log")
	}
	if err := PcapConvert(LT_FifteenFourNoFCS, unknown, "invalid", filepath.Join(dir, "bad-type.pcapng"), true); err == nil {
		t.Fatal("unknown file-type selector was accepted")
	}

	sim := filepath.Join(dir, "simulator.log")
	slttestlib.CreateTestFile(t, sim, strings.Repeat("[123 node SIM PHY TX] [010203]\n", 24))
	if err := PcapConvert(LT_FifteenFourNoFCS, sim, "log", filepath.Join(dir, "simulator.pcapng"), true); err != nil {
		t.Fatalf("convert simulator log: %v", err)
	}

	isd := filepath.Join(dir, "capture.isd")
	writeSecondPassIsd(t, isd)
	if err := PcapConvert(LT_FifteenFourNoFCS, isd, "isd", filepath.Join(dir, "isd.pcapng"), true); err != nil {
		t.Fatalf("convert ISD: %v", err)
	}
	if err := PcapConvert(LT_FifteenFourNoFCS, filepath.Join(dir, "missing.isd"), "isd", filepath.Join(dir, "missing-out"), true); err == nil {
		t.Fatal("missing ISD was accepted")
	}

	input := filepath.Join(dir, "mixed.pcapng")
	writeSecondPassMixedPcap(t, input)
	output := filepath.Join(dir, "converted.pcapng")
	if err := PcapConvert(LT_FifteenFourNoFCS, input, "auto", output, true); err != nil {
		t.Fatalf("convert pcapng: %v", err)
	}
	in, err := ReadPcapNgFile(output)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	convertedPackets := 0
	for {
		block, err := in.NextBlock()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if block.BlockType() == BT_EnhancedPacket {
			convertedPackets++
		}
	}
	if convertedPackets != 2 {
		t.Fatalf("converted packet count = %d, want 2", convertedPackets)
	}
}

func TestSecondPassLogConversionBranches(t *testing.T) {
	dir := slttestlib.TempDir(t)
	sim := filepath.Join(dir, "branches-sim.log")
	slttestlib.CreateTestFile(t, sim, strings.Join([]string{
		"[1 node SIM LOCATION] [00]",
		"[2 node SIM ENCRYPTION] [00]",
		"[3 node SIM SERIAL1] [00]",
		"[4 node SIM SERIAL0] [00]",
		"[5 node SIM DEBUG] [00]",
		"[6 node SIM PHY RX] [00]",
		"[7 node SIM PHY TX] [GG]",
		"[8 node SIM PHY TX] [0102]",
		"[9 node SIM OTHER] [00]",
	}, "\n")+"\n")
	count, err := convertLogFileToPcapngFile(
		INPUT_TYPE_UNKNOWN, LT_FifteenFourTAP, sim, filepath.Join(dir, "branches-sim.pcapng"),
		true, map[string]int{}, true,
	)
	if err != nil || count != 1 {
		t.Fatalf("simulator conversion = %d, %v", count, err)
	}

	na := filepath.Join(dir, "branches-na.log")
	slttestlib.CreateTestFile(t, na, strings.Join([]string{
		"# (c) Ember - InSight Desktop",
		"[10 a b] [dev] [F801]",
		"[bad a b c] [dev] [F801]: decrypted",
		"[11 a b c] [dev] [FC0203]",
	}, "\n")+"\n")
	count, err = convertLogFileToPcapngFile(
		INPUT_TYPE_UNKNOWN, LT_SilabsDebugChannel, na, filepath.Join(dir, "branches-na.pcapng"),
		true, map[string]int{}, true,
	)
	if err != nil || count != 2 {
		t.Fatalf("NA conversion = %d, %v", count, err)
	}

	if _, err := convertLogFileToPcapngFile(INPUT_TYPE_LOG_NA, LT_FifteenFourNoFCS, filepath.Join(dir, "absent"), filepath.Join(dir, "x"), true, map[string]int{}, true); err == nil {
		t.Fatal("missing log was accepted")
	}
	if _, err := convertLogFileToPcapngFile(INPUT_TYPE_LOG_NA, LT_FifteenFourNoFCS, na, filepath.Join(dir, "absent", "x"), true, map[string]int{}, true); err == nil {
		t.Fatal("invalid output path was accepted")
	}
}

func TestSecondPassConversionAndUtilityErrors(t *testing.T) {
	dir := slttestlib.TempDir(t)
	missing := filepath.Join(dir, "missing.pcapng")
	if _, _, err := convertSilabsPcapngFileToPcapngFile(missing, filepath.Join(dir, "out"), LT_FifteenFourNoFCS, true); err == nil {
		t.Fatal("missing conversion input was accepted")
	}
	input := filepath.Join(dir, "input.pcapng")
	writeSecondPassMixedPcap(t, input)
	if _, _, err := convertSilabsPcapngFileToPcapngFile(input, filepath.Join(dir, "missing-dir", "out"), LT_FifteenFourNoFCS, true); err == nil {
		t.Fatal("invalid conversion output was accepted")
	}
	if err := PcapFilter(missing, filepath.Join(dir, "filtered"), 1); err == nil {
		t.Fatal("missing filter input was accepted")
	}
	if err := PcapFilter(input, filepath.Join(dir, "missing-dir", "filtered"), 1); err == nil {
		t.Fatal("invalid filter output was accepted")
	}

	for name, call := range map[string]func() error{
		"dump":    func() error { return PrintPcapDump(missing, io.Discard) },
		"summary": func() error { return PrintPcapSummary(missing, io.Discard) },
		"csv-in":  func() error { return PcapngToCsv(missing, filepath.Join(dir, "out.csv")) },
		"csv-out": func() error { return PcapngToCsv(input, filepath.Join(dir, "missing-dir", "out.csv")) },
	} {
		if err := call(); err == nil {
			t.Errorf("%s error path returned nil", name)
		}
	}

	truncated := filepath.Join(dir, "truncated.pcapng")
	slttestlib.CreateTestFile(t, truncated, string([]byte{1, 0, 0, 0, 100, 0, 0, 0, 1}))
	if err := PrintPcapDump(truncated, io.Discard); err == nil {
		t.Fatal("dump accepted truncated block")
	}
	if err := PrintPcapSummary(truncated, io.Discard); err == nil {
		t.Fatal("summary accepted truncated block")
	}
}

func TestSecondPassInputOutputAndFormattingEdges(t *testing.T) {
	big := CreatePcapNgBuffer()
	big.SetByteOrder(false)
	big.SetLittleEndian()
	big.SetBigEndian()
	if err := big.WriteSectionHeaderBlock("", "", ""); err != nil {
		t.Fatal(err)
	}
	big.Close()
	in := ReadPcapNgBuffer(big.Bytes())
	block, err := in.NextBlock()
	if err != nil || block.isLittleEndian {
		t.Fatalf("big-endian section = %#v, %v", block, err)
	}

	badBOM := make([]byte, 12)
	binary.LittleEndian.PutUint32(badBOM, uint32(BT_SectionHeader))
	binary.LittleEndian.PutUint32(badBOM[4:], 12)
	binary.LittleEndian.PutUint32(badBOM[8:], 123)
	if _, err := ReadPcapNgBuffer(badBOM).NextBlock(); err == nil {
		t.Fatal("invalid byte-order magic was accepted")
	}
	if _, err := ReadPcapNgBuffer([]byte{1, 2}).NextBlock(); err == nil {
		t.Fatal("truncated header was accepted")
	}

	filePath := filepath.Join(slttestlib.TempDir(t), "append.pcapng")
	fileOut, err := OutputToPcapNgFile(filePath, false)
	if err != nil {
		t.Fatal(err)
	}
	fileOut.SetByteOrder(true)
	fileOut.SetLittleEndian()
	if len(fileOut.Bytes()) != 0 {
		t.Fatal("file-backed output unexpectedly exposed bytes")
	}
	fileOut.Close()

	failing := &PcapngOutput{
		writer:         bufio.NewWriterSize(secondPassErrorWriter{}, 1),
		isLittleEndian: true,
	}
	if err := failing.WriteBlock(CreateBlock(true, BT_Packet, []byte{1})); err == nil {
		t.Fatal("writer failure was not returned")
	}

	if !CreateBlock(true, BT_Packet, nil).IsPacketType() ||
		!CreateBlock(true, BT_SimplePacket, []byte{0, 0, 0, 0}).IsPacketType() ||
		CreateBlock(true, BT_SectionHeader, make([]byte, 16)).IsPacketType() {
		t.Fatal("packet type classification is incorrect")
	}
	if !strings.Contains((DecodedBlock{"empty": []int{}}).Format(), "empty = [  ]") {
		t.Fatal("empty slice formatting is incorrect")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("oversized string option did not panic")
		}
	}()
	CreateOptions(true).AddStringOption(Opt_comment, strings.Repeat("x", 0x10000))
}

type secondPassErrorWriter struct{}

func (secondPassErrorWriter) Write([]byte) (int, error) {
	return 0, errors.New("intentional writer failure")
}

func writeSecondPassMixedPcap(t *testing.T, path string) {
	t.Helper()
	out, err := OutputToPcapNgFile(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := out.WriteSectionHeaderBlock("test", "windows", "second-pass"); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteInterfaceDescriptionBlock(LT_SilabsDebugChannel, SnapLenNoLimit, TR_Microseconds, "dch", ""); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteInterfaceDescriptionBlock(LT_FifteenFourNoFCS, SnapLenNoLimit, TR_Microseconds, "raw", ""); err != nil {
		t.Fatal(err)
	}
	dm, err := w_dch.CreateDebugMessage(w_dch.DCH_VERSION_3, 1, 0x1234, 1, []byte{9, 8, 7})
	if err != nil {
		t.Fatal(err)
	}
	if err := out.WriteEnhancedPacketBlock(0, 1, uint32(len(dm.Raw())), uint32(len(dm.Raw())), dm.Raw()); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteEnhancedPacketBlock(1, 2, 3, 3, []byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteBlock(CreateBlock(true, BT_NameResolution, nil)); err != nil {
		t.Fatal(err)
	}
}

func writeSecondPassIsd(t *testing.T, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(file)
	for name, content := range map[string]string{
		"segments.file": "1:2:1:first.log\n2:3:1:second.log\n",
		"first.log":     "# heading\n[123 a b c] [dev1] [F80102]\n",
		"second.log":    "# heading\n[124 a b c] [dev2] [FC0304]\n",
	} {
		entry, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
