/*******************************************************************************
 * @file
 * @brief Tests capture control message serialization and frame boundary detection.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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
	"encoding/binary"
	"testing"
)

func TestMarshallUnmarshall(t *testing.T) {
	tcp := &TalonControlMessage{
		key:     0x1234,
		subkey:  0x5678,
		payload: []byte{0xDE, 0xF0, 0x11, 0x22},
	}

	marshalled := tcp.Marshall()
	unmarshalled, err := UnmarshallTalonControlMessage(marshalled, true)
	if err != nil {
		t.Fatalf("Failed to unmarshall: %v", err)
	}
	if unmarshalled.key != tcp.key || unmarshalled.subkey != tcp.subkey {
		t.Errorf("Unmarshalled values do not match original: got %v, want %v", unmarshalled, tcp)
	}
	if string(unmarshalled.payload) != string(tcp.payload) {
		t.Errorf("Unmarshalled payload does not match original: got %v, want %v", unmarshalled.payload, tcp.payload)
	}
	if len(unmarshalled.payload) != len(tcp.payload) {
		t.Errorf("Unmarshalled payload length does not match original: got %d, want %d", len(unmarshalled.payload), len(tcp.payload))
	}
	// Check if the length of the unmarshalled message matches the expected length
	if len(marshalled) != len(unmarshalled.Marshall()) {
		t.Errorf("Unmarshalled message length does not match original: got %d, want %d", len(unmarshalled.Marshall()), len(marshalled))
	}
	// Check if the first and last bytes are correct
	if unmarshalled.Marshall()[0] != '[' || unmarshalled.Marshall()[len(unmarshalled.Marshall())-1] != ']' {
		t.Errorf("Unmarshalled message does not start with '[' or end with ']': got %v", unmarshalled.Marshall())
	}
}

func TestControlMsgDeframing(t *testing.T) {
	buffer := CreateDchBuffer()
	tcm1 := CreateEmptyTalonControlMessage(0x1234, 0x5678)
	tcm2 := CreateStringTalonControlMessage(0x1854, 0x1677, "Hello")

	x := buffer.AppendAndFlush(0, tcm1.Marshall())
	if len(x) != 1 {
		t.Errorf("Expected one message, got %d", len(x))
	}
	x = buffer.AppendAndFlush(0, tcm2.Marshall())
	if len(x) != 1 {
		t.Errorf("Expected one message, got %d", len(x))
	}
}

func TestSimpleDeframing(t *testing.T) {
	// Create a new TalonDchBuffer
	buffer := CreateDchBuffer()

	// Simulate appending data
	data := []byte{91, 25, 0, 3, 0, 114, 5, 253, 2, 0, 0, 0, 0, 13, 0, 0, 0, 0, 0, 1, 0, 1, 2, 3, 4, 5, 93}
	x := buffer.AppendAndFlush(0, data)
	if len(x) != 1 {
		t.Errorf("Expected one message, got %d", len(x))
	}
}

func TestComplexDeframing(t *testing.T) {
	// Create a new TalonDchBuffer
	buffer := CreateDchBuffer()

	// Simulate appending data
	data := []byte{1, 2, 3, 4, 5, 6}
	x := buffer.AppendAndFlush(0, data)

	if x != nil {
		t.Errorf("Expected nil, got %v", x)
	}

	slice := make([]byte, 10)
	slice[0] = '['
	slice[9] = ']'
	binary.LittleEndian.PutUint16(slice[1:], uint16(8))
	copy(slice[3:], data)
	d := buffer.AppendAndFlush(0, slice)
	if len(d) != 1 {
		t.Errorf("Expected one message, got %d", len(d))
	} else {
		if d[0].DeviceIndex != 0 {
			t.Errorf("Expected DeviceIndex 0, got %d", d[0].DeviceIndex)
		}
		if len(d[0].Data) != 6 {
			t.Errorf("Expected Data length 6, got %d", len(d[0].Data))
		}
	}

	// Two step
	d = buffer.AppendAndFlush(0, slice[0:4])
	if len(d) != 0 {
		t.Errorf("Expected no messages, got %d", len(d))
	}
	d = buffer.AppendAndFlush(0, slice[4:10])
	if len(d) == 0 {
		t.Errorf("Expected non-zero messages, got %d", len(d))
	} else {
		if d[0].DeviceIndex != 0 {
			t.Errorf("Expected DeviceIndex 0, got %d", d[0].DeviceIndex)
		}
		if len(d[0].Data) != 6 {
			t.Errorf("Expected Data length 6, got %d", len(d[0].Data))
		}
	}

	// Two step again
	d = buffer.AppendAndFlush(0, slice[0:4])
	if len(d) > 0 {
		t.Errorf("Expected no messages, got %d", len(d))
	}
	d = buffer.AppendAndFlush(0, slice[4:10])
	if len(d) == 0 {
		t.Errorf("Expected non-zero messages, got %d", len(d))
	} else {
		if d[0].DeviceIndex != 0 {
			t.Errorf("Expected DeviceIndex 0, got %d", d[0].DeviceIndex)
		}
		if len(d[0].Data) != 6 {
			t.Errorf("Expected Data length 6, got %d", len(d[0].Data))
		}
	}

	// One by one
	for i := 0; i < len(slice); i++ {
		d = buffer.AppendAndFlush(0, slice[i:i+1])
		if len(d) > 0 && i != len(slice)-1 {
			t.Errorf("Expected nil, got %v", d)
		} else if len(d) == 0 && i == len(slice)-1 {
			t.Errorf("Expected non nil, got %v", d)
		}
	}

	// Two messages at a time.
	slice = make([]byte, 20)
	slice[0] = '['
	slice[9] = ']'
	binary.LittleEndian.PutUint16(slice[1:], uint16(8))
	copy(slice[3:], data)
	slice[10] = '['
	slice[19] = ']'
	binary.LittleEndian.PutUint16(slice[11:], uint16(8))
	copy(slice[13:], data)
	d = buffer.AppendAndFlush(0, slice)
	if len(d) != 2 {
		t.Errorf("Expected two messages, got %d", len(d))
	} else {
		for i := 0; i < 2; i++ {
			if d[i].DeviceIndex != 0 {
				t.Errorf("Expected DeviceIndex 0, got %d", d[i].DeviceIndex)
			}
			if len(d[i].Data) != 6 {
				t.Errorf("Expected Data length 6, got %d", len(d[i].Data))
			}
		}
	}
	d = buffer.AppendAndFlush(0, []byte{})
	if len(d) != 0 {
		t.Errorf("Expected no messages, got %v", len(d))
	}

}
