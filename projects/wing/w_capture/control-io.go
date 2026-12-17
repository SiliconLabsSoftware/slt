/*******************************************************************************
 * @file
 * @brief Serialization and parsing of Talon capture control messages.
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
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"slt/wing/w_api"
)

type TalonControlMessage struct {
	key     TalonControlMessageKey
	subkey  TalonControlMessageSubkey
	payload []byte
}

type TalonControlMessageKey uint16
type TalonControlMessageSubkey uint16

// Toplevel keys
const (
	TCM_Key_System  TalonControlMessageKey = 0
	TCM_Key_Capture TalonControlMessageKey = 1
)

// System subkey
const (
	TCM_Subkey_SystemRequestStop        TalonControlMessageSubkey = 0
	TCM_Subkey_SystemRequestPause       TalonControlMessageSubkey = 1
	TCM_Subkey_SystemRequestUnpause     TalonControlMessageSubkey = 2
	TCM_Subkey_SystemRequestPing        TalonControlMessageSubkey = 3
	TCM_Subkey_SystemResponsePong       TalonControlMessageSubkey = 4
	TCM_Subkey_SystemRequestStatistics  TalonControlMessageSubkey = 5
	TCM_Subkey_SystemResponseStatistics TalonControlMessageSubkey = 6
	TCM_Subkey_SystemErrorMessage       TalonControlMessageSubkey = 7
	TCM_Subkey_SystemWarningMessage     TalonControlMessageSubkey = 8
	TCM_Subkey_SystemInfoMessage        TalonControlMessageSubkey = 9
)

// Capture subkeys
const (
	TCM_Subkey_CaptureDeviceData       TalonControlMessageSubkey = 0
	TCM_Subkey_CaptureFeedback         TalonControlMessageSubkey = 1
	TCM_Subkey_CaptureSequenceProblem  TalonControlMessageSubkey = 2
	TCM_Subkey_CaptureDeviceDisconnect TalonControlMessageSubkey = 3
	TCM_Subkey_CaptureDeviceReconnect  TalonControlMessageSubkey = 4
	TCM_Subkey_CaptureChangeOutputMode TalonControlMessageSubkey = 5
	TCM_Subkey_CaptureRefreshCi        TalonControlMessageSubkey = 6 // Triggers a refresh of the CI, it rereads data from the JSON and adapts.
	TCM_Subkey_CaptureIndexReport      TalonControlMessageSubkey = 7 // Reports the index information about a device.
)

// Prepends the message with the '[', character, 2 byte length, then the message, then the ']' character
// The lengts INCLUDES the 2 byte length but not the '[', ']' characters,
// just like the DCH protocol format.
func (m *TalonControlMessage) Marshall() []byte {
	msgLen := len(m.payload) + 6
	data := make([]byte, 8+len(m.payload))
	data[0] = '['
	binary.LittleEndian.PutUint16(data[1:3], uint16(msgLen))
	binary.LittleEndian.PutUint16(data[3:5], uint16(m.key))
	binary.LittleEndian.PutUint16(data[5:7], uint16(m.subkey))
	copy(data[7:], m.payload)
	data[len(data)-1] = ']'
	return data
}

func (m *TalonControlMessage) ToString() string {
	return fmt.Sprintf("[key: %d, subkey: %d, payload: %s]", m.key, m.subkey, hex.EncodeToString(m.payload))
}

func (m *TalonControlMessage) Resize(u int) {
	if u > len(m.payload) {
		m.payload = append(m.payload, make([]byte, u-len(m.payload))...)
	} else {
		m.payload = m.payload[:u]
	}
}

func (m *TalonControlMessage) GetUint8(index int) (uint8, error) {
	if len(m.payload) < index+1 {
		return 0, fmt.Errorf("not enough data to extract a byte")
	} else {
		return m.payload[index], nil
	}
}

func (m *TalonControlMessage) PutUint32(u uint32, index int) {
	binary.LittleEndian.PutUint32(m.payload[index:], u)
}

func (m *TalonControlMessage) PutUint16(u uint16, index int) {
	binary.LittleEndian.PutUint16(m.payload[index:], u)
}

func (m *TalonControlMessage) PutBytes(u []byte, index int) {
	copy(m.payload[index:], u)
}

func (m *TalonControlMessage) Matches(key TalonControlMessageKey, subkey TalonControlMessageSubkey) bool {
	return m.key == key && m.subkey == subkey
}

func (m *TalonControlMessage) Print() string {
	return fmt.Sprintf("TalonControlMessage{key: %d, subkey: %d, payload: %v}", m.key, m.subkey, m.payload)
}

// CreateEmptyTalonControlMessage creates a new TalonControlMessage with the given key and subkey, and an empty payload.
func CreateEmptyTalonControlMessage(key TalonControlMessageKey, subkey TalonControlMessageSubkey) *TalonControlMessage {
	return &TalonControlMessage{
		key:     key,
		subkey:  subkey,
		payload: []byte{},
	}
}

// CreateStringTalonControlMessage creates a new TalonControlMessage with the given key, subkey, and string payload.
func CreateStringTalonControlMessage(key TalonControlMessageKey, subkey TalonControlMessageSubkey, payload string) *TalonControlMessage {
	return &TalonControlMessage{
		key:     key,
		subkey:  subkey,
		payload: []byte(payload),
	}
}

func CreatePayloadTalonControlMessage(key TalonControlMessageKey, subkey TalonControlMessageSubkey, payload []byte) *TalonControlMessage {
	return &TalonControlMessage{
		key:     key,
		subkey:  subkey,
		payload: payload,
	}
}

func (m *TalonControlMessage) GetString() string {
	return string(m.payload)
}

// If has Framing is true, the data must start with a '[' character and end with a ']' character and
// include the 2-byte length. If it's falst, then these 4 bytes do not exist.
func UnmarshallTalonControlMessage(data []byte, hasFraming bool) (*TalonControlMessage, error) {
	if hasFraming && len(data) < 8 {
		return nil, fmt.Errorf("data too short")
	}
	if hasFraming && (data[0] != '[' || data[len(data)-1] != ']') {
		return nil, fmt.Errorf("invalid message format")
	}

	if hasFraming {
		msgLen := int(binary.LittleEndian.Uint16(data[1:3]))
		if msgLen != len(data)-2 {
			return nil, fmt.Errorf("length mismatch")
		}
	}

	var key TalonControlMessageKey
	var subkey TalonControlMessageSubkey
	var payload []byte
	if hasFraming {
		key = TalonControlMessageKey(binary.LittleEndian.Uint16(data[3:5]))
		subkey = TalonControlMessageSubkey(binary.LittleEndian.Uint16(data[5:7]))
		payload = data[7 : len(data)-1]
	} else {
		key = TalonControlMessageKey(binary.LittleEndian.Uint16(data[0:2]))
		subkey = TalonControlMessageSubkey(binary.LittleEndian.Uint16(data[2:4]))
		payload = data[4:]

	}

	return CreatePayloadTalonControlMessage(key, subkey, payload), nil
}

type TalonControlSession struct {
	connection net.Conn
}

func (session *TalonControlSession) Close() {
	session.connection.Close()
}

func (session *TalonControlSession) Write(data []byte) (int, error) {
	return session.connection.Write(data)
}

func (session *TalonControlSession) Read(data []byte) (int, error) {
	return session.connection.Read(data)
}

func (session *TalonControlSession) SendMessage(msg *TalonControlMessage) (*TalonControlMessage, error) {
	data := msg.Marshall()
	_, err := session.Write(data)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 2024)
	n, err := session.Read(buf)
	if err != nil {
		return nil, err
	}
	return UnmarshallTalonControlMessage(buf[:n], true)
}

func createNewSession(socketPath string) (*TalonControlSession, error) {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, err
	} else {
		return &TalonControlSession{
			connection: conn,
		}, nil

	}
}

// Connects to the socket at the given path and returns the status of the capture interface.
func CommGetStatus(wcis *Wcis, wci *w_api.WingCaptureInterface) (bool, string, error) {
	actualPath := wcis.ResolvePath(wci.ControlSocketPath)
	session, err := createNewSession(actualPath)
	if err != nil {
		// Socket is not functional, so talon is not running.
		// we here also delete the socket path.
		os.Remove(actualPath)
		return false, "not running", nil
	}
	defer session.Close()
	_, err = session.SendMessage(CreateEmptyTalonControlMessage(TCM_Key_System, TCM_Subkey_SystemRequestPing))
	return true, "ok", err
}

func CommStop(wcis *Wcis, wci *w_api.WingCaptureInterface) (bool, error) {
	actualPath := wcis.ResolvePath(wci.ControlSocketPath)
	session, err := createNewSession(actualPath)
	if err != nil {
		// Socket is not functional, so talon is not running.
		// we here also delete the socket path.
		os.Remove(actualPath)
		return false, err
	}
	defer session.Close()
	_, err = session.SendMessage(CreateEmptyTalonControlMessage(TCM_Key_System, TCM_Subkey_SystemRequestStop))
	// check if err is EOF
	if err != nil && err != io.EOF {
		return false, err
	} else {
		return true, nil
	}
}

func oneLinerCommand(wcis *Wcis, wci *w_api.WingCaptureInterface, key TalonControlMessageKey, subkey TalonControlMessageSubkey) error {
	actualPath := wcis.ResolvePath(wci.ControlSocketPath)
	session, err := createNewSession(actualPath)
	if err != nil {
		// Socket is not functional, so talon is not running.
		// we here also delete the socket path.
		os.Remove(actualPath)
		return err
	}
	defer session.Close()
	_, err = session.SendMessage(CreateEmptyTalonControlMessage(key, subkey))
	return err
}

func CommPause(wcis *Wcis, wci *w_api.WingCaptureInterface) error {
	return oneLinerCommand(wcis, wci, TCM_Key_System, TCM_Subkey_SystemRequestPause)
}

func CommUnpause(wcis *Wcis, wci *w_api.WingCaptureInterface) error {
	return oneLinerCommand(wcis, wci, TCM_Key_System, TCM_Subkey_SystemRequestUnpause)
}

func Monitor(wcis *Wcis, ci *w_api.WingCaptureInterface) error {
	fmt.Printf("Monitoring capture interface %s...\n", ci.Id)

	path := wcis.ResolvePath(ci.ControlSocketPath)

	s, err := createNewSession(path)
	if err != nil {
		return err
	}
	defer s.Close()

	for {
		buf := make([]byte, 1024)
		n, err := s.Read(buf)
		if err != nil {
			if err == io.EOF {
				fmt.Println("Connection closed by server")
				break
			}
			return err
		}

		message := string(buf[:n])
		fmt.Printf("Received: %s\n", message)

		if message == "quit" {
			break
		}
		fmt.Println("Received unknown message:", message)
	}

	return nil
}
