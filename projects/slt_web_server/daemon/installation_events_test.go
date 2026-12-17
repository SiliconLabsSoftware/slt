/*******************************************************************************
 * @file
 * @brief Tests delivery of active installation changes to WebSocket clients.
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

package daemon

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/gofiber/fiber/v2"
	gorillaWebSocket "github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"slt/slt_libs/settings"
	slttestlib "slt/slt_test_lib"
	"slt/slt_web_server/api/handlers"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/service/websocket"
)

// Write the same TOML section as a CLI process would, using atomic replacement,
// then reload the shared installations cache. Atomic replacement prevents
// concurrent readers from observing a truncated file and retries transient
// Windows sharing violations.
func writeExternalInstallationCatalog(t *testing.T, global, active string, paths ...string) {
	t.Helper()
	section := settings.InstallationsSection{Active: active}
	for _, path := range paths {
		section.Entries = append(section.Entries, settings.InstallationEntry{Path: path})
	}
	var content bytes.Buffer
	require.NoError(t, toml.NewEncoder(&content).Encode(struct {
		Installations settings.InstallationsSection `toml:"installations"`
	}{section}))
	replaceTestFileAtomically(t, settings.Path(global), content.Bytes())
	settings.RefreshInstallationsCache(global)
}

func replaceTestFileAtomically(t *testing.T, path string, data []byte) {
	t.Helper()
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp.*")
	require.NoError(t, err)
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		require.NoError(t, err)
	}
	require.NoError(t, tmp.Close())

	deadline := time.Now().Add(2 * time.Second)
	for {
		err = os.Rename(tmpName, path)
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			require.NoError(t, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func readInstallationEvent(t *testing.T, connection *gorillaWebSocket.Conn) (presenter.ActiveInstallationChanged, int64) {
	t.Helper()
	require.NoError(t, connection.SetReadDeadline(time.Now().Add(5*time.Second)))
	_, data, err := connection.ReadMessage()
	require.NoError(t, err)
	var event struct {
		Type      string                              `json:"type"`
		Data      presenter.ActiveInstallationChanged `json:"data"`
		Timestamp int64                               `json:"timestamp"`
	}
	require.NoError(t, json.Unmarshal(data, &event))
	require.Equal(t, presenter.MessageTypeActiveInstallationChanged, event.Type)
	require.Positive(t, event.Timestamp)
	return event.Data, event.Timestamp
}

func TestInstallationEventsExternalFileChangeReachesWebSocket(t *testing.T) {
	root := slttestlib.TempDir(t)
	global := filepath.Join(root, "global", "slt")
	other := filepath.Join(root, "other", "slt")
	require.NoError(t, os.MkdirAll(global, 0o755))
	require.NoError(t, os.MkdirAll(other, 0o755))
	writeExternalInstallationCatalog(t, global, global, global, other)

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/ws/:id", handlers.Socket(websocket.NewService()))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	listening := make(chan struct{})
	app.Hooks().OnListen(func(fiber.ListenData) error {
		close(listening)
		return nil
	})
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() { _ = app.Shutdown() })
	select {
	case <-listening:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for websocket listener")
	}
	connection, _, err := gorillaWebSocket.DefaultDialer.Dial("ws://"+listener.Addr().String()+"/ws/test-installations", nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	// Echo handshake ensures registration before starting the event source.
	require.NoError(t, connection.SetReadDeadline(time.Now().Add(5*time.Second)))
	require.NoError(t, connection.WriteMessage(gorillaWebSocket.TextMessage, []byte("ready")))
	_, echo, err := connection.ReadMessage()
	require.NoError(t, err)
	require.Equal(t, "ready", string(echo))
	stop := startInstallationEvents(global, websocket.SendMessageToClient)
	t.Cleanup(stop)

	writeExternalInstallationCatalog(t, global, other, global, other)
	data, _ := readInstallationEvent(t, connection)
	require.Equal(t, other, data.Active)
	require.ElementsMatch(t, []string{global, other}, data.Paths)
	require.EqualValues(t, 1, data.Generation)
	require.NotEmpty(t, data.Instance)

	writeExternalInstallationCatalog(t, global, global, global, other)
	data, _ = readInstallationEvent(t, connection)
	require.Equal(t, global, data.Active)
	require.EqualValues(t, 2, data.Generation)
	instance := data.Instance
	third := filepath.Join(root, "third", "slt")
	require.NoError(t, os.MkdirAll(third, 0o755))
	for index, test := range []struct {
		name  string
		paths []string
	}{
		{"add inactive", []string{global, other, third}},
		{"reorder inactive", []string{global, third, other}},
		{"delete inactive", []string{global, third}},
	} {
		t.Run(test.name, func(t *testing.T) {
			writeExternalInstallationCatalog(t, global, global, test.paths...)
			data, _ := readInstallationEvent(t, connection)
			require.Equal(t, global, data.Active)
			require.Equal(t, test.paths, data.Paths)
			require.EqualValues(t, index+3, data.Generation)
			require.Equal(t, instance, data.Instance)
		})
		if t.Failed() {
			return // A timed-out WebSocket cannot be reused by the next subtest.
		}
	}
	stop()
	stop() // idempotent lifecycle cleanup
}

func TestInstallationEventsRecoverFromInvalidStartupSettings(t *testing.T) {
	global := filepath.Join(slttestlib.TempDir(t), "slt")
	require.NoError(t, os.MkdirAll(global, 0o755))
	require.NoError(t, os.WriteFile(settings.Path(global), []byte("invalid = ["), 0o600))
	messages := make(chan presenter.WebSocketMessage, 4)
	stop := startInstallationEvents(global, func(_ string, event presenter.WebSocketMessage) {
		select {
		case messages <- event:
		default:
		}
	})
	t.Cleanup(stop)

	// Repair the malformed startup file atomically. Until the production retry
	// attaches, alternate valid snapshots; the first write after attachment
	// emits the event that proves recovery. Keep the loop on the test goroutine
	// so assertion helpers are never called from require.Eventually's goroutine.
	writeExternalInstallationCatalog(t, global, global, global)
	other := filepath.Join(filepath.Dir(global), "other", "slt")
	require.NoError(t, os.MkdirAll(other, 0o755))
	active := global
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if active == global {
			active = other
		} else {
			active = global
		}
		writeExternalInstallationCatalog(t, global, active, global, other)
		select {
		case event := <-messages:
			require.Equal(t, presenter.MessageTypeActiveInstallationChanged, event.Type)
			data, ok := event.Data.(presenter.ActiveInstallationChanged)
			require.True(t, ok)
			require.Equal(t, active, data.Active)
			return
		default:
			time.Sleep(100 * time.Millisecond)
		}
	}
	t.Fatal("timed out waiting for active-installation event after recovery")
}
