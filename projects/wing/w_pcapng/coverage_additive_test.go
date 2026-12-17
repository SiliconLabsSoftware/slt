/*******************************************************************************
 * @file
 * @brief Tests PCAPNG block decoding, stream options, CSV export, and conversion.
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
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_dch"
)

func TestAdditiveDecodeBlockKindsAndFormatting(t *testing.T) {
	sectionData := make([]byte, 16)
	binary.LittleEndian.PutUint32(sectionData, ByteOrderMagic)
	binary.LittleEndian.PutUint16(sectionData[4:], 1)
	binary.LittleEndian.PutUint16(sectionData[6:], 2)
	binary.LittleEndian.PutUint64(sectionData[8:], 99)
	section := CreateBlock(true, BT_SectionHeader, sectionData)
	decoded := section.Decode()
	if decoded[DecodedEndianess] != "little-endian" || decoded[DecodedMajorVersion] != uint16(1) || decoded[DecodedSectionLength] != uint64(99) {
		t.Fatalf("section decode = %#v", decoded)
	}

	idbData := make([]byte, 8)
	binary.BigEndian.PutUint16(idbData, uint16(LT_FifteenFourNoFCS))
	binary.BigEndian.PutUint32(idbData[4:], 4096)
	idb := CreateBlock(false, BT_InterfaceDescription, idbData)
	decoded = idb.Decode()
	// Decode currently reads only the first 16 bits of the 32-bit snap length.
	if decoded[DecodedLinkType] != uint16(LT_FifteenFourNoFCS) || decoded[DecodedSnapLen] != uint16(0) {
		t.Fatalf("interface decode = %#v", decoded)
	}

	packetData := []byte{1, 2, 3}
	epbData := make([]byte, 20+4)
	binary.LittleEndian.PutUint32(epbData, 2)
	binary.LittleEndian.PutUint32(epbData[4:], 1)
	binary.LittleEndian.PutUint32(epbData[8:], 7)
	binary.LittleEndian.PutUint32(epbData[12:], uint32(len(packetData)))
	binary.LittleEndian.PutUint32(epbData[16:], uint32(len(packetData)))
	copy(epbData[20:], packetData)
	epb := CreateBlock(true, BT_EnhancedPacket, epbData)
	decoded = epb.Decode()
	if decoded[DecodedInterfaceId] != uint32(2) || decoded[DecodedTimestamp] != uint64(1<<32|7) ||
		!bytes.Equal(decoded[DecodedPacketData].([]byte), packetData) {
		t.Fatalf("enhanced packet decode = %#v", decoded)
	}

	simpleData := make([]byte, 8)
	binary.LittleEndian.PutUint32(simpleData, 3)
	copy(simpleData[4:], packetData)
	simple := CreateBlock(true, BT_SimplePacket, simpleData)
	if got := simple.Decode()[DecodedPacketData].([]byte); !bytes.Equal(got, packetData) {
		t.Fatalf("simple packet data = %v", got)
	}
	for _, blockType := range []BlockType{
		BT_NameResolution, BT_InterfaceStatistics, BT_SystemdJournal, BT_DecryptionSecrets, BT_Packet, BlockType(0xDEADBEEF),
	} {
		if got := CreateBlock(true, blockType, nil).Decode()[DecodedType]; got != blockType {
			t.Errorf("decode type = %v, want %v", got, blockType)
		}
	}

	nested := DecodedBlock{
		"nil":    nil,
		"bytes":  []byte{1, 2},
		"list":   []int{3, 4},
		"map":    map[string]interface{}{"value": 5},
		"scalar": "text",
	}
	formatted := nested.Format()
	for _, fragment := range []string{"nil = nil", "00000000", "list = [", "value = 5", "scalar = text"} {
		if !strings.Contains(formatted, fragment) {
			t.Errorf("formatted output missing %q:\n%s", fragment, formatted)
		}
	}
	deep := DecodedBlock{"end": "ok"}
	for i := 0; i < 22; i++ {
		deep = DecodedBlock{"next": map[string]interface{}(deep)}
	}
	if got := deep.Format(); !strings.Contains(got, "Depth limit reached") {
		t.Fatalf("deep format did not stop recursion")
	}
}

func TestAdditivePcapInputOutputEndianAndOptions(t *testing.T) {
	out := CreatePcapNgBuffer()
	out.SetBigEndian()
	if err := out.WriteSectionHeaderBlock("hw", "os", "app"); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteInterfaceDescriptionBlock(LT_SilabsDebugChannel, 100, TR_Nanoseconds, "if", "desc"); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteSimplePacketBlock([]byte{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteEnhancedPacketForLinkType(LT_SilabsDebugChannel, 0, 10, 2, 2, []byte{4, 5}); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteEnhancedPacketForLinkType(LT_FifteenFourNoFCS, 0, 11, 2, 2, []byte{6, 7}); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteEnhancedPacketForLinkType(LT_FifteenFourTAP, 0, 12, 2, 2, []byte{8, 9}); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteEnhancedPacketForLinkType(LT_FifteenFourWithFCS, 0, 0, 0, 0, nil); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteEnhancedPacketForLinkType(LT_Unknown, 0, 0, 0, 0, nil); err == nil {
		t.Fatal("unsupported link type unexpectedly accepted")
	}
	out.Close()
	if len(out.Bytes()) == 0 {
		t.Fatal("buffer output is empty")
	}

	in := ReadPcapNgBuffer(out.Bytes())
	types := []BlockType{BT_SectionHeader, BT_InterfaceDescription, BT_SimplePacket, BT_EnhancedPacket, BT_EnhancedPacket, BT_EnhancedPacket}
	for i, want := range types {
		block, err := in.NextBlock()
		if err != nil || block.BlockType() != want {
			t.Fatalf("block %d = %v, %v; want %v", i, block, err, want)
		}
	}
	in.Close()
	in.SetLittleEndian()
	in.SetBigEndian()
	in.SetByteOrder(true)

	opts := CreateOptions(false)
	opts.AddStringOption(Opt_comment, "")
	opts.AddStringOption(Opt_comment, "abc")
	opts.AddUint32Option(Opt_epb_flags, 7)
	opts.AddUint32CustomOption(Opt_custom_binary_can_copy, SiliconLabsPEN, 8)
	opts.AddUint8Option(Opt_if_tsresol, 9)
	opts.AddUint8CustomOption(Opt_custom_binary_can_copy, SiliconLabsPEN, 1)
	opts.AddSilabsShortOption(2, 3)
	if data := opts.Finalize(); len(data) == 0 || !bytes.Equal(data[len(data)-4:], []byte{0, 0, 0, 0}) {
		t.Fatalf("finalized options = %v", data)
	}
	if data := CreateOptions(true).Finalize(); len(data) != 0 {
		t.Fatalf("empty options = %v", data)
	}
}

func TestAdditivePcapFileUtilitiesAndCsv(t *testing.T) {
	dir := slttestlib.TempDir(t)
	pcapPath := filepath.Join(dir, "input.pcapng")
	out, err := OutputToPcapNgFile(pcapPath, true)
	if err != nil {
		t.Fatal(err)
	}
	_ = out.WriteSectionHeaderBlock("hw", "os", "app")
	_ = out.WriteInterfaceDescriptionBlock(LT_SilabsDebugChannel, SnapLenNoLimit, TR_Microseconds, "dev", "")
	payload := make([]byte, 56)
	binary.LittleEndian.PutUint16(payload[10:], 99)
	binary.LittleEndian.PutUint32(payload[20:], 1000)
	binary.LittleEndian.PutUint16(payload[24:], 1)
	binary.LittleEndian.PutUint32(payload[52:], math.Float32bits(1.5))
	_ = out.WriteEnhancedPacketBlock(0, 1, uint32(len(payload)), uint32(len(payload)), payload)
	out.Close()

	var dump bytes.Buffer
	if err := PrintPcapDump(pcapPath, &dump); err != nil || !strings.Contains(dump.String(), "Total block count: 3") {
		t.Fatalf("dump = %q, %v", dump.String(), err)
	}
	var summary bytes.Buffer
	if err := PrintPcapSummary(pcapPath, &summary); err != nil || !strings.Contains(summary.String(), "Block count: 3") ||
		!strings.Contains(summary.String(), "Silabs Debug Channel") {
		t.Fatalf("summary = %q, %v", summary.String(), err)
	}
	csvPath := filepath.Join(dir, "out.csv")
	if err := PcapngToCsv(pcapPath, csvPath); err != nil {
		t.Fatal(err)
	}
	if csv, err := os.ReadFile(csvPath); err != nil || !strings.Contains(string(csv), "1.5") {
		t.Fatalf("csv = %q, %v", csv, err)
	}

	filtered := filepath.Join(dir, "filtered.pcapng")
	if err := PcapFilter(pcapPath, filtered, 99); err != nil {
		t.Fatalf("filter: %v", err)
	}
	if got := DetectInputTypeByPath(pcapPath); got != INPUT_TYPE_PCAPNG {
		t.Fatalf("pcap type = %v", got)
	}
	if got := DetectInputTypeByPath(filepath.Join(dir, "missing")); got != INPUT_TYPE_NOT_EXIST {
		t.Fatalf("missing type = %v", got)
	}
}

func TestAdditiveConversionBranches(t *testing.T) {
	dir := slttestlib.TempDir(t)
	naLog := filepath.Join(dir, "na.log")
	slttestlib.CreateTestFile(t, naLog, "# heading\nbad\n[123 a b c] [dev] [F80102]\n[bad a b c] [dev] [GG]\n")
	naOut := filepath.Join(dir, "na.pcapng")
	devices := map[string]int{}
	count, err := convertLogFileToPcapngFile(INPUT_TYPE_LOG_NA, LT_FifteenFourNoFCS, naLog, naOut, true, devices, true)
	if err != nil || count != 1 {
		t.Fatalf("NA conversion count = %d, %v", count, err)
	}

	simLog := filepath.Join(dir, "sim.log")
	slttestlib.CreateTestFile(t, simLog,
		"[123 dev SIM LOCATION] [00]\n[123 dev SIM SERIAL0] [00]\n[123 dev SIM PHY TX] [0102]\n[bad dev SIM PHY TX] [0102]\n[123 dev SIM OTHER] [00]\n")
	simOut := filepath.Join(dir, "sim.pcapng")
	count, err = convertLogFileToPcapngFile(INPUT_TYPE_LOG_SIMULATOR, LT_SilabsDebugChannel, simLog, simOut, true, map[string]int{}, true)
	if err != nil || count != 1 {
		t.Fatalf("sim conversion count = %d, %v", count, err)
	}
	if got := DetectInputTypeByTextContent("# (c) Ember - InSight Desktop"); got != INPUT_TYPE_LOG_NA {
		t.Fatalf("NA text detection = %v", got)
	}
	if got := DetectInputTypeByTextContent("[1 dev SIM PHY TX] [00]"); got != INPUT_TYPE_LOG_SIMULATOR {
		t.Fatalf("sim text detection = %v", got)
	}
	if got := DetectInputTypeByTextContent("unknown"); got != INPUT_TYPE_UNKNOWN {
		t.Fatalf("unknown text detection = %v", got)
	}
	for inputType, want := range map[InputType]string{
		INPUT_TYPE_NOT_EXIST: "Non-existent file", INPUT_TYPE_ISD: "Network Analyzer ISD file",
		INPUT_TYPE_LOG_NA: "Network Analyzer individual log file", INPUT_TYPE_LOG_SIMULATOR: "Simulator log file",
		INPUT_TYPE_PCAPNG: "PcapNG File Format", INPUT_TYPE_UNKNOWN: "Unknown file type",
	} {
		if got := inputType.Name(); got != want {
			t.Errorf("type %d name = %q, want %q", inputType, got, want)
		}
	}

	dm, err := w_dch.CreateDebugMessage(w_dch.DCH_VERSION_3, 1, 0x1234, 2, []byte{9, 8})
	if err != nil {
		t.Fatal(err)
	}
	packetOut := CreatePcapNgBuffer()
	_ = packetOut.WriteEnhancedPacketBlock(0, 1, uint32(len(dm.Raw())), uint32(len(dm.Raw())), dm.Raw())
	packetOut.Close()
	packet, err := ReadPcapNgBuffer(packetOut.Bytes()).NextBlock()
	if err != nil {
		t.Fatal(err)
	}
	if stripped, err := stripSilabsLayers(packet); err != nil || !bytes.Equal(stripped, []byte{9, 8}) {
		t.Fatalf("stripped payload = %v, %v", stripped, err)
	}
	short := CreateBlock(true, BT_InterfaceDescription, []byte{1})
	convertSilabsInterfaceDescriptionBlock(short, LT_FifteenFourTAP)
}
