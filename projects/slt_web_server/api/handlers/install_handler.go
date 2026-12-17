/*******************************************************************************
 * @file
 * @brief HTTP handlers for package queries and installation operations.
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
	"bytes"
	"io"
	"log"
	"net/http"
	"slt/slt_core/metadata"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/entities"
	"slt/slt_web_server/service/install"
	"slt/slt_web_server/webutil"

	"github.com/gofiber/fiber/v2"
)

var webUtilAPI = webutil.NewWebUtilAPI()

func List(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fetched, err := service.List()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.ListSuccessResponse(fetched))
	}
}

func ListSiSDK(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fetched, err := service.ListSiSDK()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.ListSiSDKSuccessResponse(fetched))
	}
}

func ListRecipe(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		recipeFile := c.Query("recipeFile", "")
		fetched, err := service.ListRecipe(recipeFile)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.ListSuccessResponse(fetched))
	}
}

func FetchUpdates(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fetched, err := service.FetchUpdates()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.UpdateSuccessResponse(fetched))
	}
}

func FetchTechnologies(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fetched, err := service.FetchTechnologies()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.RecipeItemErrorResponse(err))
		}
		return c.JSON(presenter.RecipeItemsSuccessResponse(fetched))
	}
}

func ExportRecipe(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var requestBody []metadata.RecipePackage
		err := c.BodyParser(&requestBody)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}

		data, err := service.ExportRecipe(&requestBody)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		c.Response().Header.Add("Content-Disposition", "attachment; filename=recipe.toml")
		c.Response().Header.Add("Content-Type", "application/toml")
		return c.SendString(string(data))
	}
}

func ExportLogs(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		zipBytes, filename, err := service.ExportLogsDownload()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		if filename == "" {
			filename = "slt_logs.zip"
		}
		c.Response().Header.Add("Content-Disposition", "attachment; filename="+filename)
		c.Response().Header.Add("Content-Type", "application/zip")
		return c.Send(zipBytes)
	}
}

func ImportRecipe(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		file, err := fileHeader.Open()

		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		defer file.Close()
		buf := bytes.NewBuffer(nil)
		if _, err := io.Copy(buf, file); err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		data := buf.Bytes()
		fetched, err := service.ImportRecipe(data)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.ListSuccessResponse(fetched))
	}
}

func Locate(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := ""
		// this check is necessary because c.route can be empty in tests and no option to set it
		if len(c.Route().Params) != 0 {
			id = c.Params("id", "")
		}

		fetched, err := service.Locate(id)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.ListSuccessResponse(fetched))
	}
}

func GetLaunchItems(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fetched, err := service.GetLaunchItems()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.LaunchItemsSuccessResponse(fetched))
	}
}

func LocateSiSDK(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		fetched, err := service.LocateSiSDK()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.ListSiSDKSuccessResponse(fetched))
	}
}

func Sync(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var requestBody metadata.LocalPackage
		err := c.BodyParser(&requestBody)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}

		err = service.SyncTool(&requestBody)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}

		return c.JSON(presenter.SyncSuccessResponse())
	}
}

func Install(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		clientId := ""
		operationId := ""
		// this check is necessary because c.route can be empty in tests and no option to set it
		if len(c.Route().Params) != 0 {
			clientId = c.Params("clientid", "")
			operationId = c.Params("operationid", "")
		}
		var requestBody []entities.Pkg

		err := c.BodyParser(&requestBody)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		err = service.Install(clientId, operationId, &requestBody)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.InstallSuccessResponse())
	}
}

func Update(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		clientId := ""
		operationId := ""
		// this check is necessary because c.route can be empty in tests and no option to set it
		if len(c.Route().Params) != 0 {
			clientId = c.Params("clientid", "")
			operationId = c.Params("operationid", "")
		}
		var requestBody []entities.Pkg

		err := c.BodyParser(&requestBody)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}

		err = service.Update(clientId, operationId, &requestBody)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.InstallSuccessResponse())
	}
}

func SimplicityInstallerUpdates(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		resource := ""
		// this check is necessary because c.route can be empty in tests and no option to set it
		if len(c.Route().Params) != 0 {
			resource = c.Params("resource", "")
		}
		updateSite, err := service.SimplicityInstallerUpdates(resource)
		if err != nil {
			return c.SendStatus(http.StatusNotFound)
		}
		if c.Request().URI().QueryString() != nil {
			updateSite += "?" + string(c.Request().URI().QueryString())
		}

		log.Println("Redirecting to Simplicity Installer updates:", updateSite)
		return c.Redirect(updateSite, http.StatusFound)
	}
}

func Uninstall(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		clientId := ""
		operationId := ""
		// this check is necessary because c.route can be empty in tests and no option to set it
		if len(c.Route().Params) != 0 {
			clientId = c.Params("clientid", "")
			operationId = c.Params("operationid", "")
		}
		var requestBody []entities.Pkg

		err := c.BodyParser(&requestBody)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		err = service.Uninstall(clientId, operationId, &requestBody)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.InstallSuccessResponse())
	}
}

func Cancel(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		operationId := ""
		// this check is necessary because c.route can be empty in tests and no option to set it
		if len(c.Route().Params) != 0 {
			operationId = c.Params("operationid", "")
		}
		err := service.Cancel(operationId)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}

		return c.JSON(presenter.CancelSuccessResponse())
	}
}

func Launch(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var requestBody presenter.Launchable

		err := c.BodyParser(&requestBody)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		err = service.Launch(requestBody)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}

		return c.JSON(presenter.LaunchSuccessResponse())
	}
}

func Running(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var requestBody []entities.Pkg
		c.BodyParser(&requestBody)
		fetched, err := service.Running(&requestBody)
		return c.JSON(presenter.RunningResponse(fetched, err))
	}
}

func StopRunning(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var requestBody []entities.Pkg
		if err := c.BodyParser(&requestBody); err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		err := service.StopRunning(&requestBody)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.PkgErrorResponse(err))
		}
		return c.JSON(presenter.StopRunningSuccessResponse())
	}
}
