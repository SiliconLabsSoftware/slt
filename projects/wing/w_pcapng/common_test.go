/*******************************************************************************
 * @file
 * @brief Tests PCAPNG block and link types, byte ordering, and alignment.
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
	"encoding/binary"
	"strings"
	"testing"
)

func TestResolveDltName(t *testing.T) {
	for name, want := range SupportedLinkTypes {
		t.Run(name, func(t *testing.T) {
			got, err := ResolveDltName(name)
			if err != nil {
				t.Fatalf("ResolveDltName(%q) error = %v", name, err)
			}
			if got != want {
				t.Errorf("ResolveDltName(%q) = %d, want %d", name, got, want)
			}
		})
	}

	got, err := ResolveDltName("invalid")
	if err == nil || got != LT_Unknown || !strings.Contains(err.Error(), "invalid link type") {
		t.Errorf("ResolveDltName(invalid) = %d, %v", got, err)
	}
}

func TestBlockTypeNames(t *testing.T) {
	tests := map[BlockType]string{
		BT_InterfaceDescription: "Interface Description",
		BT_Packet:               "Packet",
		BT_SimplePacket:         "Simple Packet",
		BT_EnhancedPacket:       "Enhanced Packet",
		BT_SectionHeader:        "Section Header",
		BlockType(0xffffffff):   "Unknown",
	}
	for blockType, want := range tests {
		if got := blockType.Name(); got != want {
			t.Errorf("BlockType(%#x).Name() = %q, want %q", blockType, got, want)
		}
	}
}

func TestByteOrderAndPadding(t *testing.T) {
	if ByteOrder(true) != binary.LittleEndian {
		t.Error("ByteOrder(true) did not return little endian")
	}
	if ByteOrder(false) != binary.BigEndian {
		t.Error("ByteOrder(false) did not return big endian")
	}
	for length, want := range map[int]int{0: 0, 1: 3, 2: 2, 3: 1, 4: 0, 5: 3} {
		if got := paddingLength(length); got != want {
			t.Errorf("paddingLength(%d) = %d, want %d", length, got, want)
		}
	}
}

func TestLinkTypeDescriptions(t *testing.T) {
	tests := map[LinkType]string{
		LT_SilabsDebugChannel: "298 [Silabs Debug Channel]",
		LT_FifteenFourNoFCS:   "230 [802.15.4 no FCS]",
		LT_FifteenFourTAP:     "283 [802.15.4 TAP]",
		LT_FifteenFourWithFCS: "195 [802.15.4 with FCS]",
		LT_Unknown:            "0",
	}
	for linkType, want := range tests {
		if got := linkType.Description(); got != want {
			t.Errorf("LinkType(%d).Description() = %q, want %q", linkType, got, want)
		}
	}
}
