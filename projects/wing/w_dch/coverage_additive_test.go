/*******************************************************************************
 * @file
 * @brief Tests formatting of debug message versions and handling of invalid DCH frames.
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
	"bytes"
	"strings"
	"testing"
)

func TestAdditiveDebugMessageVersionsAndFormatting(t *testing.T) {
	tests := []struct {
		version   uint16
		timestamp uint64
		sequence  uint16
	}{
		{DCH_VERSION_2, 0x0000123456789ABC, 0x34},
		{DCH_VERSION_3, 0x123456789ABCDEF0, 0x3456},
	}
	for _, test := range tests {
		dm, err := CreateDebugMessage(test.version, test.timestamp, 0x2A, test.sequence, []byte{0xAB, 0xCD})
		if err != nil {
			t.Fatalf("version %d: %v", test.version, err)
		}
		if dm.Version() != test.version || dm.Timestamp() != test.timestamp || dm.Type() != 0x2A ||
			dm.Sequence() != test.sequence || !bytes.Equal(dm.Payload(), []byte{0xAB, 0xCD}) {
			t.Fatalf("version %d fields mismatch: %s", test.version, dm.Format())
		}
		if dm.Length() != uint32(len(dm.Raw())) || dm.RawPayloadHex() != "AB CD" {
			t.Fatalf("version %d length/hex mismatch", test.version)
		}
		eventType, name := dm.NetworkAnalyzerEventType()
		if eventType != 0x0102002A || name != "PKT" {
			t.Fatalf("event type = %08x %q", eventType, name)
		}
		framed := dm.Framed()
		roundTrip, err := DeframeDebugMessage(framed)
		if err != nil || !bytes.Equal(roundTrip.Raw(), dm.Raw()) {
			t.Fatalf("framed round trip = %v, %v", roundTrip, err)
		}
		if !strings.Contains(dm.Format(), "abcd") {
			t.Fatalf("format = %q", dm.Format())
		}
	}
	if _, err := CreateDebugMessage(DCH_VERSION_1, 0, 0, 0, nil); err == nil {
		t.Fatal("version 1 unexpectedly accepted")
	}
	if _, err := CreateDebugMessageFromRawPayload([]byte{1, 0}); err == nil {
		t.Fatal("raw version 1 unexpectedly accepted")
	}
	if _, err := CreateCurrentDebugMessage(1, 2, []byte{3}); err != nil {
		t.Fatalf("current message: %v", err)
	}
}

func TestAdditiveDeframeErrorsAndUnsupportedPanics(t *testing.T) {
	valid, _ := CreateDebugMessage(DCH_VERSION_3, 1, 2, 3, nil)
	framed := valid.Framed()
	cases := [][]byte{
		append([]byte{'!'}, framed[1:]...),
		append(append([]byte(nil), framed[:len(framed)-1]...), '!'),
		append([]byte(nil), framed...),
	}
	cases[2][1]++
	for i, data := range cases {
		if _, err := DeframeDebugMessage(data); err == nil {
			t.Errorf("bad framing %d unexpectedly accepted", i)
		}
	}

	for _, call := range []func(){
		func() { (&DebugMessage{raw: []byte{1, 0}}).Timestamp() },
		func() { (&DebugMessage{raw: []byte{1, 0}}).Type() },
		func() { (&DebugMessage{raw: []byte{1, 0}}).Sequence() },
		func() { (&DebugMessage{raw: []byte{1, 0}}).Payload() },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("unsupported version did not panic")
				}
			}()
			call()
		}()
	}
}
