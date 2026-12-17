/*******************************************************************************
 * @file
 * @brief HTTP response models for distraction content and recipe items.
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

package presenter

import (
	"github.com/gofiber/fiber/v2"
)

type Distraction struct {
	Id          string `json:"id"`
	URL         string `json:"url"`
	Label       string `json:"label"`
	Description string `json:"description"`
	ButtonLabel string `json:"buttonLabel"`
	Icon        string `json:"icon"`
}

type RecipeItem struct {
	Id          string `json:"id"`
	RecipeFile  string `json:"recipeFile"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	IconColor   string `json:"iconColor"`
	Selected    bool   `json:"selected"`
	Required    bool   `json:"required"`
}

func DistractionsSuccessResponse(data *[]Distraction) *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func DistractionErrorResponse(err error) *fiber.Map {
	return &fiber.Map{
		"status": false,
		"data":   "",
		"error":  err.Error(),
	}
}

func OpenDistractionSuccessResponse() *fiber.Map {

	return &fiber.Map{
		"status": true,
		"data":   "Opened successfully",
		"error":  nil,
	}
}

func RecipeItemsSuccessResponse(data *[]RecipeItem) *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func RecipeItemErrorResponse(err error) *fiber.Map {
	return &fiber.Map{
		"status": false,
		"data":   "",
		"error":  err.Error(),
	}
}
