/*******************************************************************************
 * @file
 * @brief Tests ending the web user's authenticated session.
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
	"errors"
	mockAuthCore "slt/slt_libs/mocks/core/auth"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// Note: These tests verify the service layer error handling logic.
// The actual core auth functions (auth.DeleteAuth) are tested in slt_core/auth package tests.

func TestLogoutSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	service := NewService()

	mockAuthCoreAPI.EXPECT().DeleteAuth().Times(1).Return(nil)

	err := service.Logout()

	assert.NoError(t, err)
}

func TestLogoutError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	service := NewService()

	expectedErr := errors.New("failed to delete auth data")
	mockAuthCoreAPI.EXPECT().DeleteAuth().Times(1).Return(expectedErr)

	err := service.Logout()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to delete auth data")
}

func TestLogoutCallsDeleteAuth(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	service := NewService()

	// Verify that Logout calls DeleteAuth which handles atomic deletion
	// of both token data (from keyring and auth.json) and user info (from auth.json)
	mockAuthCoreAPI.EXPECT().DeleteAuth().Times(1).Return(nil)

	err := service.Logout()

	assert.NoError(t, err)
}
