/*******************************************************************************
 * @file
 * @brief HTTP response models for device authorization, login status, and logout.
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

type DeviceCodeResponse struct {
	UserCode        string `json:"user_code"`
	VerificationUri string `json:"verification_uri"`
}

type UserInfo struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	FirstName string `json:"given_name"`
	LastName  string `json:"family_name"`
}

type AuthStatusResponse struct {
	Authenticated bool      `json:"authenticated"`
	UserInfo      *UserInfo `json:"user_info,omitempty"`
}

func AuthSuccessResponse(deviceCodeResp DeviceCodeResponse) *fiber.Map {

	return &fiber.Map{
		"status": true,
		"data":   deviceCodeResp,
		"error":  nil,
	}
}

func AuthStatusSuccessResponse(authStatus AuthStatusResponse) *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   authStatus,
		"error":  nil,
	}
}

func LogoutSuccessResponse() *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   map[string]interface{}{"message": "Logged out successfully"},
		"error":  nil,
	}
}

func AuthErrorResponse(err error) *fiber.Map {
	return &fiber.Map{
		"status": false,
		"data":   nil,
		"error":  err.Error(),
	}
}
