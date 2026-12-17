/*******************************************************************************
 * @file
 * @brief Buffering and deframing of Talon DCH data.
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
	"bytes"
	"encoding/binary"
)

type TalonDchBuffer struct {
	cachedData []byte
}

// This is a type used for  each capturing goroutine to send the individual debug message to main thread.
type TalonData struct {
	DeviceIndex uint32 // Index of a device in the orchestrator. This is the same index used in pcapng files.
	Data        []byte // This is the raw debug message data, WITHOUT the '[', ']' and the two length bytes
}

// Create DCH buffer in the initial state.
func CreateDchBuffer() *TalonDchBuffer {
	return &TalonDchBuffer{
		cachedData: nil,
	}
}

// This function is responsible for deframing the message from the readBuffer into the buffer.
// It will then send the data to the dataChannel and reset the cache buffer to what it should be.
// This is esseentially deframing the input debug channel data, and sending the individual
// debug channel messages to the output data channel.
func (buffer *TalonDchBuffer) AppendAndFlush(index uint32, readBuffer []byte) []*TalonData {
	// Append the data into the buffer
	buffer.cachedData = append(buffer.cachedData, readBuffer...)

	// First, find the first '[' character in the buffer
	start := bytes.IndexByte(buffer.cachedData, '[')
	if start == -1 {
		// No start character found, this is all garbage data
		buffer.cachedData = nil
		return nil
	}

	if start > 0 {
		// There is some garbage data before the start character, remove it
		buffer.cachedData = buffer.cachedData[start:]
	}

	if len(buffer.cachedData) < 4 {
		// Not enough data to process, return nil
		return nil
	}

	// Iterate as long as we have more than 4 bytes in the buffer

	messages := []*TalonData{}
	for len(buffer.cachedData) > 4 {
		dchLength := int(binary.LittleEndian.Uint16(buffer.cachedData[1:3]))
		if len(buffer.cachedData) < dchLength+2 {
			// Not enough data to process, return nil
			return messages
		} else {

			// We have enough data to process, so we can extract the message
			msgContent := buffer.cachedData[3 : dchLength+1]
			buffer.cachedData = buffer.cachedData[dchLength+2:]
			messages = append(messages, &TalonData{
				DeviceIndex: index,
				Data:        msgContent,
			})
		}

	}
	return messages

}
