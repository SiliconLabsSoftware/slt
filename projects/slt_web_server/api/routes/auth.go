/*******************************************************************************
 * @file
 * @brief Registration of authentication HTTP routes.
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

package routes

import (
	"slt/slt_web_server/api/handlers"
	"slt/slt_web_server/service/auth"

	"github.com/gofiber/fiber/v2"
)

func AuthRouter(router fiber.Router, service auth.Service) {
	router.Get("/sf/authorize-url", handlers.FetchAuthorizeUrl(service))
	router.Get("/status", handlers.CheckAuthStatus(service))
	router.Post("/logout", handlers.Logout(service))
}
