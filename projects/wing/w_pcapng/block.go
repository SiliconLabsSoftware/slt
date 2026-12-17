/*******************************************************************************
 * @file
 * @brief Reading fields and lengths from individual PCAPNG blocks.
 *******************************************************************************
 * # License
 * <b>Copyright 2023 Silicon Laboratories Inc. www.silabs.com</b>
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

/*
Author: timotej.ecimovic@silabs.com
*/

// Block is one individual part of the stream.
package w_pcapng

type PcapngBlock struct {
	isLittleEndian bool
	raw            []byte
}

func (b *PcapngBlock) IsPacketType() bool {
	bt := b.BlockType()
	return bt == BT_Packet || bt == BT_SimplePacket || bt == BT_EnhancedPacket
}

func (b *PcapngBlock) BlockType() BlockType {
	return BlockType(ByteOrder(b.isLittleEndian).Uint32(b.raw))
}

func (b *PcapngBlock) BlockLength() uint32 {
	return ByteOrder(b.isLittleEndian).Uint32(b.raw[4:])
}

func (b *PcapngBlock) BodyLength() uint32 {
	return b.BlockLength() - 12
}

func (b *PcapngBlock) ReadUint16(index int) uint16 {
	return ByteOrder(b.isLittleEndian).Uint16(b.raw[index:])
}

func (b *PcapngBlock) ReadUint32(index int) uint32 {
	return ByteOrder(b.isLittleEndian).Uint32(b.raw[index:])
}

func (b *PcapngBlock) ReadUint64(index int) uint64 {
	return ByteOrder(b.isLittleEndian).Uint64(b.raw[index:])
}

func (b *PcapngBlock) Body() []byte {
	return b.raw[8 : len(b.raw)-4]
}

// This method creates a raw block
func CreateBlock(isLittleEndian bool, blockType BlockType, data []byte) *PcapngBlock {
	l := len(data)
	paddingLength := paddingLength(l)
	totalLength := l + paddingLength + 12

	output := make([]byte, totalLength)
	bo := ByteOrder(isLittleEndian)

	bo.PutUint32(output, uint32(blockType))
	bo.PutUint32(output[4:], uint32(totalLength))
	copy(output[8:], data)
	pad(&output, totalLength-5, paddingLength)
	bo.PutUint32(output[totalLength-4:], uint32(totalLength))

	return &PcapngBlock{raw: output, isLittleEndian: isLittleEndian}
}
