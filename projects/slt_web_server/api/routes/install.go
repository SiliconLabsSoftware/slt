/*******************************************************************************
 * @file
 * @brief Registration of package and installation management routes.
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
	"slt/slt_web_server/service/install"

	"github.com/gofiber/fiber/v2"
)

func InstallRouter(router fiber.Router, service install.Service) {
	router.Get("/installations", handlers.InstallationList(service))
	router.Post("/installations/set", handlers.InstallationSet(service))
	router.Post("/installations/confirm-location", handlers.InstallationConfirmLocation(service))
	router.Post("/installations/delete", handlers.InstallationDelete(service))
	router.Get("/list", handlers.List(service))
	router.Get("/listsisdk", handlers.ListSiSDK(service))
	router.Get("/listrecipe", handlers.ListRecipe(service))
	router.Get("/update", handlers.FetchUpdates(service))
	router.Post("/update/:clientid/:operationid", handlers.Update(service))
	router.Get("/simplicityinstaller/updates/:resource", handlers.SimplicityInstallerUpdates(service))
	router.Get("/technologies", handlers.FetchTechnologies(service))
	router.Post("/importrecipe", handlers.ImportRecipe(service))
	router.Post("/exportrecipe", handlers.ExportRecipe(service))
	router.Post("/install/:clientid/:operationid", handlers.Install(service))
	router.Post("/uninstall/:clientid/:operationid", handlers.Uninstall(service))
	router.Get("/locate", handlers.Locate(service))
	router.Get("/locate/:id", handlers.Locate(service))
	router.Get("/locatesisdk", handlers.LocateSiSDK(service))
	router.Get("/launch-items", handlers.GetLaunchItems(service))
	router.Post("/sync", handlers.Sync(service))
	router.Post("/cancel/:operationid", handlers.Cancel(service))
	router.Post("/launch", handlers.Launch(service))
	router.Post("/running", handlers.Running(service))
	router.Post("/running/stop", handlers.StopRunning(service))
	router.Get("/logs/export", handlers.ExportLogs(service))
}
