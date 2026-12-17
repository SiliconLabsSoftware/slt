/*******************************************************************************
 * @file
 * @brief Tests registration of incoming WebSocket connections.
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

package handlers

import (
	"net"
	"testing"
	"time"

	mockWebsocket "slt/slt_libs/mocks/web_server/service/websocket"

	fiberWebSocket "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	gorillaWebsocket "github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
)

func TestInstallHandlerSocket(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockWebsocket.NewMockService(ctrl)
	// TODO: after 101 Switching Protocols we might need to open a conncetion to make sure RegisterConnection actually gets called?
	//mockService.EXPECT().RegisterConnection(c).Times(1)
	handler := Socket(mockService)

	c.Request().Header.SetMethod("GET")
	c.Request().Header.Add("Upgrade", "websocket")
	c.Request().Header.Add("Connection", "Upgrade")
	c.Request().Header.Add("Sec-WebSocket-Version", "13")
	c.Request().Header.Add("Sec-WebSocket-Key", "sK7U8b8VGTCJ6piHBDTa/w==")
	err := handler(c)
	assert.Nil(t, err)

}

func TestSocketRegistersConnection(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockService := mockWebsocket.NewMockService(ctrl)
	registered := make(chan struct{}, 1)
	mockService.EXPECT().RegisterConnection(gomock.Any()).Do(func(_ *fiberWebSocket.Conn) {
		registered <- struct{}{}
	}).Times(1)

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/ws/:id", Socket(mockService))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() { _ = app.Shutdown() })

	conn, _, err := gorillaWebsocket.DefaultDialer.Dial("ws://"+listener.Addr().String()+"/ws/test", nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	select {
	case <-registered:
	case <-time.After(5 * time.Second):
		t.Fatal("RegisterConnection was not called")
	}
}
