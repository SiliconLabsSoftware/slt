/*******************************************************************************
 * @file
 * @brief Conversion of authentication state into web status responses.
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
	"fmt"
	"slt/slt_web_server/api/presenter"
)

// CheckAuthStatus checks if a user is authenticated and returns their status
func (s *service) CheckAuthStatus() (*presenter.AuthStatusResponse, error) {
	// Use core auth to check status
	authStatus, err := authAPI.CheckAuthStatus()
	if err != nil {
		return nil, fmt.Errorf("failed to check auth status: %w", err)
	}

	// Convert to presenter format
	var userInfo *presenter.UserInfo
	if authStatus.UserInfo != nil {
		userInfo = &presenter.UserInfo{
			UserID:    authStatus.UserInfo.UserID,
			Email:     authStatus.UserInfo.Email,
			FirstName: authStatus.UserInfo.FirstName,
			LastName:  authStatus.UserInfo.LastName,
		}
	}

	return &presenter.AuthStatusResponse{
		Authenticated: authStatus.Authenticated,
		UserInfo:      userInfo,
	}, nil
}
