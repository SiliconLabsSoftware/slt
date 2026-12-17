/*******************************************************************************
 * @file
 * @brief HTTP endpoints for login authorization, status, and logout.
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
	"log"
	"net/http"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/service/auth"

	"github.com/gofiber/fiber/v2"
)

func FetchAuthorizeUrl(service auth.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		deviceCodeResp, err := service.FetchDeviceCode()
		if err != nil {
			log.Println("Error fetching device code:", err)
			return c.Status(http.StatusInternalServerError).JSON(presenter.AuthErrorResponse(err))
		}
		return c.JSON(presenter.AuthSuccessResponse(*deviceCodeResp))
	}
}

func CheckAuthStatus(service auth.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authStatus, err := service.CheckAuthStatus()
		if err != nil {
			log.Println("Error checking auth status:", err)
			return c.Status(http.StatusInternalServerError).JSON(presenter.AuthErrorResponse(err))
		}

		return c.JSON(presenter.AuthStatusSuccessResponse(*authStatus))
	}
}

func Logout(service auth.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := service.Logout()
		if err != nil {
			log.Println("Error logging out:", err)
			return c.Status(http.StatusInternalServerError).JSON(presenter.AuthErrorResponse(err))
		}

		return c.JSON(presenter.LogoutSuccessResponse())
	}
}
