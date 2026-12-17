/*******************************************************************************
 * @file
 * @brief Tests short EFR32 frames and combinations of appended radio information.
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

func TestSecondPassAppendedInfoCombinations(t *testing.T) {
	for _, value := range []uint8{
		0x50, 0x58, // Rx RSSI and radio config (one/two bytes).
		0x68, 0x70, // Rx RSSI and syncword, then all fields.
		0x28, 0x30, // Tx syncword and radio config (one/two bytes).
	} {
		details, err := DecodeAppendedInfo(value)
		if err != nil {
			t.Fatalf("DecodeAppendedInfo(%#x): %v", value, err)
		}
		if details.Length < 4 {
			t.Fatalf("DecodeAppendedInfo(%#x) returned %+v", value, details)
		}
	}
}

func TestSecondPassPhrLengthBranches(t *testing.T) {
	tests := []struct {
		name       string
		payload    []byte
		protocolID uint8
		radioLen   uint8
		wantLength int
		wantOffset int
	}{
		{"two-byte PHR", []byte{0, 1, 0x80, 0}, 1, 1, 2, 1},
		{"one-byte PHR", []byte{0, 1, 0x00, 0}, 2, 1, 1, 1},
		{"other protocol", []byte{0, 1, 0x40, 0}, 15, 1, 1, 1},
		{"radio config guard", []byte{0, 1}, 1, 3, 1, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			length, offset := getPhrLength(
				test.payload, 1, test.protocolID, len(test.payload), test.radioLen,
			)
			if length != test.wantLength || offset != test.wantOffset {
				t.Fatalf("getPhrLength() = (%d, %d), want (%d, %d)",
					length, offset, test.wantLength, test.wantOffset)
			}
		})
	}
}

func TestSecondPassDecodeEFR32ShortFrameErrors(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
		want    string
	}{
		{
			name:    "invalid appended info",
			payload: []byte{0, 0, 0, 0, 0x18},
			want:    "invalid appended info length",
		},
		{
			name:    "invalid PHR length",
			payload: []byte{0, 0x40, 0, 0x01, 0x08},
			want:    "invalid PHR length",
		},
		{
			name:    "missing HW end",
			payload: []byte{0, 0x0b, 0, 0x07, 0x00},
			want:    "missing HW End",
		},
		{
			name:    "missing RSSI",
			payload: []byte{0, 0, 0, 0x0f, 0x48},
			want:    "missing RSSI",
		},
		{
			name:    "missing syncword",
			payload: []byte{0, 0, 0, 0, 0, 0x0f, 0x68},
			want:    "missing Syncword",
		},
		{
			name:    "missing radio config",
			payload: []byte{0, 0, 0, 0x0f, 0x08},
			want:    "missing Radio Config",
		},
		{
			name:    "missing radio info",
			payload: []byte{0, 0, 0, 0x0f, 0x00},
			want:    "missing Radio Info",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := DecodeEFR32(test.payload)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("DecodeEFR32() error = %v, want %q", err, test.want)
			}
		})
	}
}
