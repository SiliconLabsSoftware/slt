/*******************************************************************************
 * @file
 * @brief Tests adapter and configuration response handling and local ping exchanges.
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

package w_rest

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"slt/slt_test_lib"
	"slt/wing/w_api"
	"slt/wing/w_dch"
	"slt/wing/w_pcapng"
)

func secondPassAdapterCalls() []struct {
	name string
	call func() error
} {
	const id = "second-pass-adapter"
	return []struct {
		name string
		call func() error
	}{
		{"hardware", func() error { _, err := GetAdapterHardware(id); return err }},
		{"info", func() error { _, err := GetAdapterInfo(id); return err }},
		{"connections", func() error { _, err := GetAdapterConnections(id); return err }},
		{"upgrade info", func() error { _, err := AdapterUpgradeInfo(id); return err }},
		{"property set", func() error { _, err := AdapterPropertySet(id, "p", "v"); return err }},
		{"property get", func() error { _, err := AdapterPropertyGet(id, "p"); return err }},
		{"property metadata", func() error { _, err := AdapterPropertyMeta(id, "p"); return err }},
		{"property list", func() error { _, err := AdapterPropertyList(id); return err }},
		{"full flash", func() error { _, err := AdapterFullFlash(id, &w_api.WingFlashOptions{}); return err }},
		{"post job", func() error { _, err := AdapterFlash(id, "image.hex"); return err }},
		{"tag list", func() error { _, err := AdapterTagList(id); return err }},
		{"run ability", func() error { _, err := AdapterRunAbility(id, "ability"); return err }},
		{"mass erase", func() error { _, err := AdapterMassErase(id); return err }},
		{"reset", func() error { _, err := AdapterReset(id); return err }},
		{"target reset", func() error { _, err := AdapterTargetReset(id, 1); return err }},
		{"time sync", func() error { _, err := AdaptersTimeSync([]string{id}); return err }},
		{"cached ids", func() error { _, err := GetAllCachedAdapterIds(); return err }},
		{"cached adapter", func() error { _, err := GetCachedAdapter(id); return err }},
		{"ci create", func() error { _, err := AdapterCiCreate(id); return err }},
		{"ci find", func() error { _, err := AdapterCiFind(id); return err }},
		{"ci delete", func() error { _, err := AdapterCiDelete(id); return err }},
		{"ctune get", func() error { _, err := AdapterCtuneGet(id); return err }},
		{"ctune set", func() error { _, err := AdapterCtuneSet(id, 1); return err }},
		{"ctune autoset", func() error { _, err := AdapterCtuneAutoset(id); return err }},
		{"port info", func() error { _, err := AdapterPortInfo(id, "port"); return err }},
		{"port framer", func() error { _, err := AdapterPortFramerSet(id, "port", "a", "b"); return err }},
		{"capture config", func() error {
			_, err := AdapterSetCaptureConfiguration(id, &w_api.WingAdapterCaptureConfiguration{})
			return err
		}},
		{"firmware versions", func() error { _, err := AdapterListFwVersions(); return err }},
	}
}

func TestSecondPassAdapterMalformedResponses(t *testing.T) {
	for _, tc := range secondPassAdapterCalls() {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{`))
			})
			if err := tc.call(); err == nil {
				t.Fatal("malformed response unexpectedly succeeded")
			}
		})
	}
}

func TestSecondPassAdapterHTTPFailures(t *testing.T) {
	for _, tc := range secondPassAdapterCalls() {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "second-pass failure", http.StatusBadGateway)
			})
			if err := tc.call(); err == nil {
				t.Fatal("HTTP failure unexpectedly succeeded")
			}
		})
	}
}

func TestSecondPassConfigValueShapes(t *testing.T) {
	calls := []struct {
		name string
		call func() error
	}{
		{"add many", func() error { _, err := ConfigAddTo("k", "s", []string{"a", "b"}); return err }},
		{"remove empty", func() error { _, err := ConfigRemoveFrom("k", "s", nil); return err }},
		{"remove one", func() error { _, err := ConfigRemoveFrom("k", "s", []string{"a"}); return err }},
		{"set one", func() error { _, err := ConfigSet("k", "s", []string{"a"}); return err }},
		{"set many", func() error { _, err := ConfigSet("k", "s", []string{"a", "b"}); return err }},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			useAdditiveTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{}`))
			})
			if err := tc.call(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func useSecondPassWebsocket(t *testing.T, handler func(*websocket.Conn)) {
	t.Helper()
	upgrader := websocket.Upgrader{}
	useAdditiveTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		handler(conn)
	})
}

func withSecondPassBlockingInput(t *testing.T, text string) {
	t.Helper()
	original := terminalInput
	reader, writer := io.Pipe()
	terminalInput = bufio.NewReader(io.MultiReader(strings.NewReader(text), reader))
	t.Cleanup(func() {
		_ = writer.Close()
		_ = reader.Close()
		terminalInput = original
	})
}

func TestSecondPassPingLocalFlow(t *testing.T) {
	withSecondPassBlockingInput(t, "client ping\n")
	useSecondPassWebsocket(t, func(conn *websocket.Conn) {
		_ = conn.WriteMessage(websocket.TextMessage, []byte("server ping"))
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, _, _ = conn.ReadMessage()
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
	})
	if err := RunPing(1, 1); err != nil {
		t.Fatal(err)
	}
}

func TestSecondPassCaptureMonitorLocalFlow(t *testing.T) {
	withSecondPassBlockingInput(t, "monitor command\n")
	useSecondPassWebsocket(t, func(conn *websocket.Conn) {
		_ = conn.WriteMessage(websocket.TextMessage, []byte("capture event"))
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, _, _ = conn.ReadMessage()
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
	})
	if err := MonitorCaptureInterface("local-token"); err != nil {
		t.Fatal(err)
	}
}

func TestSecondPassTerminalLocalFlow(t *testing.T) {
	withSecondPassBlockingInput(t, "")
	useSecondPassWebsocket(t, func(conn *websocket.Conn) {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, message, err := conn.ReadMessage()
		if err == nil && string(message) != "version" {
			t.Errorf("command = %q", message)
		}
		_ = conn.WriteMessage(websocket.TextMessage, []byte("ok"))
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
	})
	if err := RunTerminal("adapter", "connection", []string{"version"}, false, 0); err != nil {
		t.Fatal(err)
	}
}

func TestSecondPassWebsocketDialFailures(t *testing.T) {
	original := baseUrl
	SetBaseURL("127.0.0.1", 1)
	t.Cleanup(func() { baseUrl = original })
	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"ping", func() error { return RunPing(1, 1) }},
		{"monitor", func() error { return MonitorCaptureInterface("token") }},
		{"terminal", func() error { return RunTerminal("a", "c", nil, false, 0) }},
		{"direct capture", func() error {
			return RunDirectCapture("a", filepath.Join(slttestlib.TempDir(t), "out.pcapng"), false, false, w_pcapng.LT_SilabsDebugChannel, "", 0, true)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); err == nil {
				t.Fatal("dial unexpectedly succeeded")
			}
		})
	}
}

func TestSecondPassDirectCaptureLocalDisconnect(t *testing.T) {
	useSecondPassWebsocket(t, func(_ *websocket.Conn) {})
	output := filepath.Join(slttestlib.TempDir(t), "local.pcapng")
	if err := RunDirectCapture("local", output, true, true, w_pcapng.LT_SilabsDebugChannel, "wisun", 1, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
}

func TestSecondPassWritePacketModes(t *testing.T) {
	pcap := w_pcapng.CreatePcapNgBuffer()
	if err := pcap.WriteSectionHeaderBlock("hw", "os", "app"); err != nil {
		t.Fatal(err)
	}
	if err := pcap.WriteInterfaceDescriptionBlock(w_pcapng.LT_SilabsDebugChannel, w_pcapng.SnapLenNoLimit, w_pcapng.TR_Nanoseconds, "debug", ""); err != nil {
		t.Fatal(err)
	}
	if err := pcap.WriteInterfaceDescriptionBlock(w_pcapng.LT_FifteenFourNoFCS, w_pcapng.SnapLenNoLimit, w_pcapng.TR_Nanoseconds, "wisun", ""); err != nil {
		t.Fatal(err)
	}
	plain, err := w_dch.CreateDebugMessage(w_dch.DCH_VERSION_3, 10, 1, 1, []byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	writePacketForCaptureMode(pcap, w_pcapng.LT_SilabsDebugChannel, "", 10, plain)
	for _, payload := range [][]byte{{0xF8, 3, 0, 1, 2}, {0x01, 0x00, 3, 4}} {
		message, createErr := w_dch.CreateDebugMessage(w_dch.DCH_VERSION_3, 11, 1, 1, payload)
		if createErr != nil {
			t.Fatal(createErr)
		}
		writePacketForCaptureMode(pcap, w_pcapng.LT_SilabsDebugChannel, "wisun", 11, message)
	}
}

func TestSecondPassSystemListenerMalformedAndTimeout(t *testing.T) {
	t.Run("malformed message", func(t *testing.T) {
		useSecondPassWebsocket(t, func(conn *websocket.Conn) {
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`{`))
		})
		context, err := SetupSystemListener(SystemMessagePrinter, true)
		if err != nil {
			t.Fatal(err)
		}
		select {
		case <-context.DoneChannel:
		case <-time.After(2 * time.Second):
			t.Fatal("listener did not stop after malformed JSON")
		}
		_ = context.Connection.Close()
	})

	t.Run("periodic completion", func(t *testing.T) {
		useSecondPassWebsocket(t, func(conn *websocket.Conn) {
			time.Sleep(1500 * time.Millisecond)
			_ = conn.Close()
		})
		context, err := SetupSystemListener(func(_ *WebsocketListenContext, message *w_api.WingSystemMessage, _ int) (bool, error) {
			return message == nil, nil
		}, true)
		if err != nil {
			t.Fatal(err)
		}
		context.allJobsAdded = true
		select {
		case <-context.DoneChannel:
		case <-time.After(2 * time.Second):
			t.Fatal("listener periodic completion timed out")
		}
		_ = context.Connection.Close()
	})
}

func TestSecondPassListenContextClose(t *testing.T) {
	useSecondPassWebsocket(t, func(conn *websocket.Conn) {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, _, _ = conn.ReadMessage()
	})
	u := fmt.Sprintf("ws://%s/api/test-close", HostAndPort())
	conn, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		t.Fatal(err)
	}
	context := &WebsocketListenContext{
		Connection:       conn,
		DoneChannel:      make(chan bool),
		InterruptChannel: make(chan os.Signal),
	}
	context.Close()
}
