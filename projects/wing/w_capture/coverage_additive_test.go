/*******************************************************************************
 * @file
 * @brief Tests capture control message accessors, session state, and DCH buffering.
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

package w_capture

import (
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

type additiveAddr string

func (a additiveAddr) Network() string { return string(a) }
func (a additiveAddr) String() string  { return string(a) }

type additiveConn struct {
	readData []byte
	written  []byte
	readErr  error
	writeErr error
	closed   bool
}

func (c *additiveConn) Read(p []byte) (int, error) {
	if c.readErr != nil {
		return 0, c.readErr
	}
	return copy(p, c.readData), nil
}
func (c *additiveConn) Write(p []byte) (int, error) {
	if c.writeErr != nil {
		return 0, c.writeErr
	}
	c.written = append(c.written, p...)
	return len(p), nil
}
func (c *additiveConn) Close() error                     { c.closed = true; return nil }
func (c *additiveConn) LocalAddr() net.Addr              { return additiveAddr("local") }
func (c *additiveConn) RemoteAddr() net.Addr             { return additiveAddr("remote") }
func (c *additiveConn) SetDeadline(time.Time) error      { return nil }
func (c *additiveConn) SetReadDeadline(time.Time) error  { return nil }
func (c *additiveConn) SetWriteDeadline(time.Time) error { return nil }

func TestAdditiveControlMessageAccessorsAndFraming(t *testing.T) {
	msg := CreateEmptyTalonControlMessage(TCM_Key_Capture, TCM_Subkey_CaptureIndexReport)
	msg.Resize(10)
	msg.PutUint32(0x78563412, 0)
	msg.PutUint16(0xABCD, 4)
	msg.PutBytes([]byte{6, 7, 8}, 6)
	if got, err := msg.GetUint8(4); err != nil || got != 0xCD {
		t.Fatalf("GetUint8 = %x, %v", got, err)
	}
	if _, err := msg.GetUint8(20); err == nil {
		t.Fatal("GetUint8 unexpectedly accepted out-of-range index")
	}
	if !msg.Matches(TCM_Key_Capture, TCM_Subkey_CaptureIndexReport) {
		t.Fatal("message key did not match")
	}
	if !strings.Contains(msg.ToString(), "12345678") || !strings.Contains(msg.Print(), "key: 1") {
		t.Fatalf("message strings = %q / %q", msg.ToString(), msg.Print())
	}
	msg.Resize(5)
	if len(msg.payload) != 5 {
		t.Fatalf("resize shrink length = %d", len(msg.payload))
	}

	framed := msg.Marshall()
	decoded, err := UnmarshallTalonControlMessage(framed, true)
	if err != nil || decoded.GetString() != msg.GetString() {
		t.Fatalf("framed round trip = %#v, %v", decoded, err)
	}
	unframed, err := UnmarshallTalonControlMessage(framed[3:len(framed)-1], false)
	if err != nil || !unframed.Matches(msg.key, msg.subkey) {
		t.Fatalf("unframed round trip = %#v, %v", unframed, err)
	}
	badCases := [][]byte{
		{},
		[]byte("[short]"),
		append([]byte("!"), framed[1:]...),
		append([]byte(nil), framed...),
	}
	badCases[3][1]++
	for i, data := range badCases {
		if _, err := UnmarshallTalonControlMessage(data, true); err == nil {
			t.Errorf("bad framed case %d unexpectedly accepted", i)
		}
	}
	stringMsg := CreateStringTalonControlMessage(TCM_Key_System, TCM_Subkey_SystemInfoMessage, "hello")
	if stringMsg.GetString() != "hello" {
		t.Fatalf("string payload = %q", stringMsg.GetString())
	}
}

func TestAdditiveControlSessionWithoutSockets(t *testing.T) {
	reply := CreateStringTalonControlMessage(TCM_Key_System, TCM_Subkey_SystemResponsePong, "pong").Marshall()
	conn := &additiveConn{readData: reply}
	session := &TalonControlSession{connection: conn}
	got, err := session.SendMessage(CreateEmptyTalonControlMessage(TCM_Key_System, TCM_Subkey_SystemRequestPing))
	if err != nil || got.GetString() != "pong" || len(conn.written) == 0 {
		t.Fatalf("SendMessage = %#v, %v", got, err)
	}
	session.Close()
	if !conn.closed {
		t.Fatal("session did not close connection")
	}

	session = &TalonControlSession{connection: &additiveConn{writeErr: errors.New("write")}}
	if _, err := session.SendMessage(CreateEmptyTalonControlMessage(0, 0)); err == nil {
		t.Fatal("SendMessage ignored write failure")
	}
	session = &TalonControlSession{connection: &additiveConn{readErr: io.ErrUnexpectedEOF}}
	if _, err := session.SendMessage(CreateEmptyTalonControlMessage(0, 0)); err == nil {
		t.Fatal("SendMessage ignored read failure")
	}
}

func TestAdditiveDchBufferDeframing(t *testing.T) {
	first := []byte{1, 2, 3}
	second := []byte{4, 5}
	frame := func(data []byte) []byte {
		length := len(data) + 2
		return append(append([]byte{'[', byte(length), byte(length >> 8)}, data...), ']')
	}

	buffer := CreateDchBuffer()
	if got := buffer.AppendAndFlush(7, []byte("garbage")); got != nil {
		t.Fatalf("garbage produced messages: %#v", got)
	}
	combined := append([]byte("junk"), frame(first)...)
	combined = append(combined, frame(second)...)
	got := buffer.AppendAndFlush(7, combined[:6])
	if got != nil {
		t.Fatalf("partial frame produced messages: %#v", got)
	}
	got = buffer.AppendAndFlush(7, combined[6:])
	if len(got) != 2 || got[0].DeviceIndex != 7 || string(got[0].Data) != string(first) || string(got[1].Data) != string(second) {
		t.Fatalf("deframed messages = %#v", got)
	}
}
