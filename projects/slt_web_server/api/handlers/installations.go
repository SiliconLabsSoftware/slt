/*******************************************************************************
 * @file
 * @brief HTTP endpoints for listing, selecting, deleting, and confirming installation roots.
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
	"errors"
	"net/http"
	"strings"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/service/install"

	"github.com/gofiber/fiber/v2"
)

type installationMutationRequest struct {
	Path        string `json:"path"`
	StopRunning *bool  `json:"stopRunning"`
	CreateOnly  bool   `json:"createOnly"`
}

func InstallationList(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		result, err := service.InstallationList()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenter.InstallationFailureResponse("installation_list_failed", err.Error(), nil))
		}
		return c.JSON(presenter.InstallationSuccessResponse(result))
	}
}

func InstallationSet(service install.Service) fiber.Handler {
	return installationMutationHandler(service, func(path string, stopRunning, createOnly bool) (metadata.InstallationList, error) {
		if createOnly {
			return service.InstallationCreate(path, stopRunning)
		}
		return service.InstallationSet(path, stopRunning)
	})
}

func InstallationDelete(service install.Service) fiber.Handler {
	return installationMutationHandler(service, func(path string, stopRunning, _ bool) (metadata.InstallationList, error) {
		return service.InstallationDelete(path, stopRunning)
	})
}

func InstallationConfirmLocation(service install.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var request struct {
			Path string `json:"path"`
		}
		if err := c.BodyParser(&request); err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.InstallationFailureResponse("invalid_request", "request body must be valid JSON", nil))
		}
		if strings.TrimSpace(request.Path) == "" {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.InstallationFailureResponse("invalid_request", "path is required", nil))
		}
		result, err := service.InstallationConfirmLocation(request.Path)
		return writeInstallationResult(c, result, err)
	}
}

func installationMutationHandler(
	service install.Service,
	mutate func(path string, stopRunning, createOnly bool) (metadata.InstallationList, error),
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var request installationMutationRequest
		if err := c.BodyParser(&request); err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.InstallationFailureResponse("invalid_request", "request body must be valid JSON", nil))
		}
		if strings.TrimSpace(request.Path) == "" || request.StopRunning == nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenter.InstallationFailureResponse(
				"invalid_request",
				"path and stopRunning are required",
				nil,
			))
		}

		result, err := mutate(request.Path, *request.StopRunning, request.CreateOnly)
		return writeInstallationResult(c, result, err)
	}
}

func writeInstallationResult(c *fiber.Ctx, result metadata.InstallationList, err error) error {
	if err == nil {
		return c.JSON(presenter.InstallationSuccessResponse(result))
	}

	var conflict *commands.InstallationProcessesRunningError
	if errors.As(err, &conflict) {
		c.Status(http.StatusConflict)
		response := presenter.InstallationFailureResponse("installation_processes_running", err.Error(), nil)
		response.Error.TargetSltDir = conflict.TargetSltDir
		response.Error.Running = conflict.Running
		return c.JSON(response)
	}
	var validation *commands.InstallationValidationError
	if errors.As(err, &validation) {
		c.Status(http.StatusBadRequest)
		return c.JSON(presenter.InstallationFailureResponse("installation_validation_failed", err.Error(), nil))
	}

	if result.Active != "" {
		c.Status(http.StatusInternalServerError)
		response := presenter.InstallationFailureResponse(
			"installation_post_commit_failure",
			err.Error(),
			&result,
		)
		response.Error.Committed = true
		return c.JSON(response)
	}

	c.Status(http.StatusInternalServerError)
	return c.JSON(presenter.InstallationFailureResponse("installation_operation_failed", err.Error(), nil))
}
