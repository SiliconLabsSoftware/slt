/*******************************************************************************
 * @file
 * @brief The web authentication service interface and its dependencies.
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

package auth

import (
	"slt/slt_core/auth"
	"slt/slt_web_server/api/presenter"
)

// Package-level variable that can be swapped for testing
var authAPI auth.AuthAPI

type Service interface {
	FetchDeviceCode() (*presenter.DeviceCodeResponse, error)
	CheckAuthStatus() (*presenter.AuthStatusResponse, error)
	Logout() error
}

type service struct {
}

func NewService() Service {
	// Initialize authAPI if not already set (allows tests to override)
	if authAPI == nil {
		authAPI = auth.NewAuthAPI()
	}
	return &service{}
}
