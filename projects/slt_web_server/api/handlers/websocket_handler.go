/*******************************************************************************
 * @file
 * @brief Registration of incoming WebSocket connections.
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
	"slt/slt_web_server/service/websocket"

	fiberWebSocket "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

func Socket(service websocket.Service) fiber.Handler {
	return fiberWebSocket.New(func(c *fiberWebSocket.Conn) {
		service.RegisterConnection(c)
	})
}
