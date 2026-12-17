/*******************************************************************************
 * @file
 * @brief Tests registration of WebSocket clients and delivery of service messages.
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

package websocket

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"slt/slt_web_server/api/presenter"

	fiberWebSocket "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"

	gorillaWebsocket "github.com/gorilla/websocket"
)

func Socket(service Service) fiber.Handler {
	return fiberWebSocket.New(func(c *fiberWebSocket.Conn) {
		service.RegisterConnection(c)
	})
}

func createApp() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "SLT Web Server",
	})

	app.Use("/ws", func(c *fiber.Ctx) error {
		if fiberWebSocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	websocketService := NewService()
	app.Get("/ws/:id", Socket(websocketService))

	return app
}

func TestRun(t *testing.T) {
	wg := sync.WaitGroup{}
	wg.Add(1)
	app := createApp()

	app.Hooks().OnListen(func(listenData fiber.ListenData) error {
		defer wg.Done()
		return nil
	})

	url := "127.0.0.1:54300"

	go func() {
		app.Listen(url)
	}()
	wg.Wait()
	id := "123"

	ws, _, err := gorillaWebsocket.DefaultDialer.Dial(fmt.Sprintf("ws://%s/ws/%s", url, id), nil)

	assert.Nil(t, err)
	defer ws.Close()
	time.Sleep(100 * time.Millisecond)

	message := presenter.WebSocketMessage{
		Type:      "test",
		Data:      "Hello",
		Timestamp: time.Now().UnixMilli(),
	}
	SendMessageToClient(id, message)

	_, p, err := ws.ReadMessage()
	assert.Nil(t, err)
	// The message is JSON marshaled, so check that it contains "Hello"
	assert.Contains(t, string(p), "Hello")

	err = app.Shutdown()
	assert.Nil(t, err)
}
