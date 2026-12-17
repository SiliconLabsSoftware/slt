/*******************************************************************************
 * @file
 * @brief Tests decoding of EFR32 capture frames and appended radio metadata.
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

package w_dch

import (
	"strings"
	"testing"
)

func TestDecodeAppendedInfo(t *testing.T) {
	tests := []struct {
		name        string
		value       uint8
		rssi        bool
		syncword    bool
		radioConfig bool
		radioCfgLen uint8
		length      uint8
		wantError   bool
	}{
		{name: "tx none", value: 0x00, length: 3},
		{name: "tx radio config", value: 0x08, radioConfig: true, radioCfgLen: 1, length: 4},
		{name: "tx extended radio config", value: 0x10, radioConfig: true, radioCfgLen: 2, length: 5},
		{name: "tx syncword", value: 0x20, syncword: true, length: 4},
		{name: "rx rssi", value: 0x48, rssi: true, length: 4},
		{name: "rx all extended", value: 0x78, rssi: true, syncword: true, radioConfig: true, radioCfgLen: 2, length: 7},
		{name: "invalid tx length", value: 0x18, wantError: true},
		{name: "invalid rx length", value: 0x40, wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := DecodeAppendedInfo(test.value)
			if test.wantError {
				if err == nil {
					t.Fatal("DecodeAppendedInfo unexpectedly succeeded")
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeAppendedInfo failed: %v", err)
			}
			if got.HasRssi != test.rssi || got.HasSyncword != test.syncword ||
				got.HasRadioCfg != test.radioConfig || got.RadioCfgLen != test.radioCfgLen ||
				got.Length != test.length {
				t.Fatalf("decoded details = %+v", got)
			}
		})
	}
}

func TestDecodeEFR32(t *testing.T) {
	if _, err := DecodeEFR32([]byte{1, 2, 3, 4}); err == nil ||
		!strings.Contains(err.Error(), "payload too short") {
		t.Fatalf("short payload error = %v", err)
	}

	payload := []byte{
		0xAA, // HW start
		0x01, // PHR
		0xBB, // OTA payload
		0xCC, // HW end
		0xDD, // radio info
		0x0F, // status and unknown protocol ID (no CRC)
		0x00, // TX appended info with no optional fields
	}
	msg, err := DecodeEFR32(payload)
	if err != nil {
		t.Fatalf("DecodeEFR32 failed: %v", err)
	}
	if msg.HwStart != 0xAA || len(msg.Phr) != 1 || msg.Phr[0] != 0x01 ||
		len(msg.OtaPayload) != 1 || msg.OtaPayload[0] != 0xBB ||
		msg.HwEnd != 0xCC || msg.RadioInfo != 0xDD || msg.ProtocolID != 0x0F {
		t.Fatalf("decoded message = %+v", msg)
	}

	zWave := append([]byte(nil), payload...)
	zWave[len(zWave)-2] = 0x06
	if _, err := DecodeEFR32(zWave); err == nil || !strings.Contains(err.Error(), "Z-Wave not supported") {
		t.Fatalf("Z-Wave error = %v", err)
	}
}

func TestDecodeEFR32RxRssi(t *testing.T) {
	payload := []byte{
		0x10, // HW start
		0x20, // PHR
		0x30, // OTA payload
		0x40, // HW end
		0x70, // RSSI; version 1 applies -0x32
		0x60, // radio info
		0x0F, // status, unknown protocol with no CRC
		0x49, // Rx, varLen 1, version 1
	}

	msg, err := DecodeEFR32(payload)
	if err != nil {
		t.Fatalf("DecodeEFR32 with RSSI failed: %v", err)
	}
	if msg.Rssi != 0x70-0x32 || msg.RadioInfo != 0x60 {
		t.Fatalf("decoded RSSI fields = %+v", msg)
	}
}

func TestGetPhrLengthAndCRC(t *testing.T) {
	payload := []byte{0xAA, 0x0B, 0x01, 0x40, 0x00}
	if length, offset := getPhrLength(payload, 1, 7, len(payload), 1); length != 4 || offset != 2 {
		t.Fatalf("Wi-SUN PHR result = (%d, %d), want (4, 2)", length, offset)
	}

	if got := getCrc(0); got != 2 {
		t.Fatalf("custom CRC length = %d, want 2", got)
	}
	if got := getCrc(3); got != 3 {
		t.Fatalf("BLE CRC length = %d, want 3", got)
	}
	if got := getCrc(7); got != 4 {
		t.Fatalf("Wi-SUN CRC length = %d, want 4", got)
	}
	if got := getCrc(6); got != -1 {
		t.Fatalf("Z-Wave CRC length = %d, want -1", got)
	}
}

func TestEfr32MessageFormat(t *testing.T) {
	msg := &Efr32Message{
		HwStart: 0x01, Phr: []byte{0x02}, OtaPayload: []byte{0x03},
		HwEnd: 0x04, Rssi: -50, Syncword: 0x12345678, RadioCfg: 0x05,
		RadioInfo: 0x06, Status: 0x07, AppendedInfo: 0x08, ProtocolID: 9,
	}
	formatted := msg.Format()
	for _, want := range []string{
		"HW Start: 0x01", "PHR: 02", "RSSI: -50 dBm",
		"Syncword: 0x12345678", "ProtocolID: 9", "OTA Payload: 03",
	} {
		if !strings.Contains(formatted, want) {
			t.Errorf("Format() output does not contain %q:\n%s", want, formatted)
		}
	}
}
