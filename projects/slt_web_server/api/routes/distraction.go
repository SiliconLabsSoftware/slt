/*******************************************************************************
 * @file
 * @brief Registration of distraction content routes.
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
	"slt/slt_web_server/service/distraction"

	"github.com/gofiber/fiber/v2"
)

func DistractionRouter(router fiber.Router, service distraction.Service) {
	router.Get("/distractions", handlers.FetchDistractions(service))
}
