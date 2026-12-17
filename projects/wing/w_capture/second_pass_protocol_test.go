/*******************************************************************************
 * @file
 * @brief Tests capture control session exchanges over a pipe and command failures.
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
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	slttestlib "slt/slt_test_lib"
	"slt/wing/w_api"
)

var secondPassSocketSequence atomic.Uint32

func secondPassShortSocketPath(t *testing.T, prefix string) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "target", "test_data", "w_capture_sockets"))
	if err != nil {
		t.Fatalf("resolve short socket directory: %v", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("create short socket directory: %v", err)
	}
	path := filepath.Join(root, prefix+strconv.FormatUint(uint64(secondPassSocketSequence.Add(1)), 10)+".sock")
	_ = os.Remove(path)
	t.Cleanup(func() { _ = os.Remove(path) })
	return path
}

func TestSecondPassSessionOverNetPipe(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	session := &TalonControlSession{connection: client}
	done := make(chan error, 1)
	go func() {
		request := make([]byte, 8)
		if _, err := io.ReadFull(server, request); err != nil {
			done <- err
			return
		}
		reply := CreateStringTalonControlMessage(
			TCM_Key_System, TCM_Subkey_SystemResponsePong, "pipe-pong",
		).Marshall()
		_, err := server.Write(reply)
		done <- err
	}()

	got, err := session.SendMessage(CreateEmptyTalonControlMessage(
		TCM_Key_System, TCM_Subkey_SystemRequestPing,
	))
	if err != nil || got.GetString() != "pipe-pong" {
		t.Fatalf("SendMessage() = %#v, %v", got, err)
	}
	if err := <-done; err != nil {
		t.Fatalf("pipe peer failed: %v", err)
	}

	writePeer, writeSession := net.Pipe()
	defer writePeer.Close()
	defer writeSession.Close()
	direct := &TalonControlSession{connection: writeSession}
	go func() {
		buf := make([]byte, 3)
		_, _ = io.ReadFull(writePeer, buf)
		done <- nil
	}()
	if n, err := direct.Write([]byte("abc")); err != nil || n != 3 {
		t.Fatalf("Write() = %d, %v", n, err)
	}
	<-done

	go func() {
		_, err := writePeer.Write([]byte("xyz"))
		done <- err
	}()
	buf := make([]byte, 3)
	if n, err := direct.Read(buf); err != nil || n != 3 || !bytes.Equal(buf, []byte("xyz")) {
		t.Fatalf("Read() = %d, %v, %q", n, err, buf)
	}
	if err := <-done; err != nil {
		t.Fatalf("pipe write failed: %v", err)
	}
}

func runSecondPassUnixServer(t *testing.T, reply []byte) string {
	t.Helper()
	socketPath := secondPassShortSocketPath(t, "c")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Skipf("local Unix sockets unavailable: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		request := make([]byte, 8)
		if _, err = io.ReadFull(conn, request); err == nil && reply != nil {
			_, err = conn.Write(reply)
		}
		done <- err
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("local protocol server did not exit")
		}
	})
	return socketPath
}

func runSecondPassPushServer(t *testing.T, data []byte) string {
	t.Helper()
	socketPath := secondPassShortSocketPath(t, "m")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Skipf("local Unix sockets unavailable: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			defer conn.Close()
			_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
			_, err = conn.Write(data)
		}
		done <- err
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("local monitor server did not exit")
		}
	})
	return socketPath
}

func TestSecondPassCommandProtocolAndFailures(t *testing.T) {
	reply := CreateStringTalonControlMessage(
		TCM_Key_System, TCM_Subkey_SystemResponsePong, "ok",
	).Marshall()

	t.Run("status", func(t *testing.T) {
		wci := &w_api.WingCaptureInterface{ControlSocketPath: runSecondPassUnixServer(t, reply)}
		running, status, err := CommGetStatus(&Wcis{}, wci)
		if err != nil || !running || status != "ok" {
			t.Fatalf("CommGetStatus() = %v, %q, %v", running, status, err)
		}
	})
	t.Run("stop EOF is success", func(t *testing.T) {
		wci := &w_api.WingCaptureInterface{ControlSocketPath: runSecondPassUnixServer(t, nil)}
		stopped, err := CommStop(&Wcis{}, wci)
		if err != nil || !stopped {
			t.Fatalf("CommStop() = %v, %v", stopped, err)
		}
	})
	t.Run("pause and unpause", func(t *testing.T) {
		pause := &w_api.WingCaptureInterface{ControlSocketPath: runSecondPassUnixServer(t, reply)}
		if err := CommPause(&Wcis{}, pause); err != nil {
			t.Fatalf("CommPause(): %v", err)
		}
		unpause := &w_api.WingCaptureInterface{ControlSocketPath: runSecondPassUnixServer(t, reply)}
		if err := CommUnpause(&Wcis{}, unpause); err != nil {
			t.Fatalf("CommUnpause(): %v", err)
		}
	})
	t.Run("monitor quit", func(t *testing.T) {
		wci := &w_api.WingCaptureInterface{
			Id:                "monitor",
			ControlSocketPath: runSecondPassPushServer(t, []byte("quit")),
		}
		if err := Monitor(&Wcis{}, wci); err != nil {
			t.Fatalf("Monitor(): %v", err)
		}
	})

	missing := filepath.Join(slttestlib.TempDir(t), "missing.sock")
	wci := &w_api.WingCaptureInterface{ControlSocketPath: missing}
	if running, status, err := CommGetStatus(&Wcis{}, wci); err != nil || running || status != "not running" {
		t.Fatalf("missing CommGetStatus() = %v, %q, %v", running, status, err)
	}
	if stopped, err := CommStop(&Wcis{}, wci); err == nil || stopped {
		t.Fatalf("missing CommStop() = %v, %v", stopped, err)
	}
	if err := CommPause(&Wcis{}, wci); err == nil {
		t.Fatal("CommPause() accepted a missing socket")
	}
	if err := Monitor(&Wcis{}, wci); err == nil {
		t.Fatal("Monitor() accepted a missing socket")
	}
}

func TestSecondPassPrintCaptureInterface(t *testing.T) {
	slttestlib.FakeHome(t)
	wcis := CreateWcis()
	ci := &w_api.WingCaptureInterface{
		Id:                "print-id",
		Name:              "print-name",
		OutputMode:        "pcapng",
		PcapngFilePath:    "capture.pcapng",
		LogFilePath:       "capture.log",
		ControlSocketPath: "capture.sock",
		CreationTimestamp: 1234,
		Sources: []*w_api.WingDebugChannelSource{{
			Token: "source", Hostname: "localhost", Port: 1234,
			CaptureStatus: "running", ConnectionType: "tcp",
		}},
	}
	PrintCaptureInterface(wcis, ci, true)
	PrintCaptureInterface(nil, ci, false)
}
