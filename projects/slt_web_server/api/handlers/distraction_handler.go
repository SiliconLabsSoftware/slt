/*******************************************************************************
 * @file
 * @brief HTTP retrieval of distraction content.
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
	"net/http"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/service/distraction"

	"github.com/gofiber/fiber/v2"
)

func FetchDistractions(service distraction.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fetched, err := service.FetchDistractions()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.DistractionErrorResponse(err))
		}
		return c.JSON(presenter.DistractionsSuccessResponse(fetched))
	}
}
