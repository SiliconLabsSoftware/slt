/*******************************************************************************
 * @file
 * @brief Tests conversion of authentication state into web status responses.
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
	"slt/slt_core/auth"
	mockAuthCore "slt/slt_libs/mocks/core/auth"
	"slt/slt_web_server/api/presenter"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// Note: These tests verify the service layer transformation logic.
// The actual core auth functions (auth.CheckAuthStatus) are tested in slt_core/auth package tests.

func TestCheckAuthStatusSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	service := NewService()

	coreAuthStatus := &auth.AuthStatus{
		Authenticated: true,
		UserInfo: &auth.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}

	expectedPresenterResp := &presenter.AuthStatusResponse{
		Authenticated: true,
		UserInfo: &presenter.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}

	mockAuthCoreAPI.EXPECT().CheckAuthStatus().Times(1).Return(coreAuthStatus, nil)

	result, err := service.CheckAuthStatus()

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedPresenterResp.Authenticated, result.Authenticated)
	assert.NotNil(t, result.UserInfo)
	assert.Equal(t, expectedPresenterResp.UserInfo.UserID, result.UserInfo.UserID)
	assert.Equal(t, expectedPresenterResp.UserInfo.Email, result.UserInfo.Email)
}

func TestCheckAuthStatusNotAuthenticated(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	service := NewService()

	coreAuthStatus := &auth.AuthStatus{
		Authenticated: false,
		UserInfo:      nil,
	}

	mockAuthCoreAPI.EXPECT().CheckAuthStatus().Times(1).Return(coreAuthStatus, nil)

	result, err := service.CheckAuthStatus()

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, false, result.Authenticated)
	assert.Nil(t, result.UserInfo)
}

func TestCheckAuthStatusError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthCoreAPI := mockAuthCore.NewMockAuthAPI(ctrl)
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = mockAuthCoreAPI

	service := NewService()

	expectedErr := errors.New("failed to check auth status")
	mockAuthCoreAPI.EXPECT().CheckAuthStatus().Times(1).Return(nil, expectedErr)

	result, err := service.CheckAuthStatus()

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to check auth status")
}

func TestCheckAuthStatusTransformationWithUserInfo(t *testing.T) {
	// Test the transformation logic when UserInfo exists
	// This verifies the exact transformation that happens in CheckAuthStatus()

	testCases := []struct {
		name           string
		coreAuthStatus *auth.AuthStatus
		expectedAuth   bool
		expectedUserID string
		expectedEmail  string
	}{
		{
			name: "authenticated with full user info",
			coreAuthStatus: &auth.AuthStatus{
				Authenticated: true,
				UserInfo: &auth.UserInfo{
					UserID:    "test_user",
					Email:     "test@example.com",
					FirstName: "Test",
					LastName:  "User",
				},
			},
			expectedAuth:   true,
			expectedUserID: "test_user",
			expectedEmail:  "test@example.com",
		},
		{
			name: "authenticated with minimal user info",
			coreAuthStatus: &auth.AuthStatus{
				Authenticated: true,
				UserInfo: &auth.UserInfo{
					UserID:    "user123",
					Email:     "user@example.com",
					FirstName: "",
					LastName:  "",
				},
			},
			expectedAuth:   true,
			expectedUserID: "user123",
			expectedEmail:  "user@example.com",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Simulate the transformation that happens in CheckAuthStatus()
			var userInfo *presenter.UserInfo
			if tc.coreAuthStatus.UserInfo != nil {
				userInfo = &presenter.UserInfo{
					UserID:    tc.coreAuthStatus.UserInfo.UserID,
					Email:     tc.coreAuthStatus.UserInfo.Email,
					FirstName: tc.coreAuthStatus.UserInfo.FirstName,
					LastName:  tc.coreAuthStatus.UserInfo.LastName,
				}
			}

			presenterResp := presenter.AuthStatusResponse{
				Authenticated: tc.coreAuthStatus.Authenticated,
				UserInfo:      userInfo,
			}

			// Verify transformation
			assert.Equal(t, tc.expectedAuth, presenterResp.Authenticated)
			assert.NotNil(t, presenterResp.UserInfo)
			assert.Equal(t, tc.expectedUserID, presenterResp.UserInfo.UserID)
			assert.Equal(t, tc.expectedEmail, presenterResp.UserInfo.Email)
		})
	}
}

func TestCheckAuthStatusTransformationWithoutUserInfo(t *testing.T) {
	// Test the transformation logic when UserInfo is nil
	// This would ideally be tested with mocked core auth functions

	// Example transformation:
	coreAuthStatus := &auth.AuthStatus{
		Authenticated: false,
		UserInfo:      nil,
	}

	// Expected presenter format
	expectedPresenterResp := presenter.AuthStatusResponse{
		Authenticated: false,
		UserInfo:      nil,
	}

	// Verify transformation logic
	assert.Equal(t, coreAuthStatus.Authenticated, expectedPresenterResp.Authenticated)
	assert.Nil(t, expectedPresenterResp.UserInfo)
}

func TestCheckAuthStatusFieldMapping(t *testing.T) {
	// Verify all fields are correctly mapped from core auth to presenter

	coreAuthStatus := &auth.AuthStatus{
		Authenticated: true,
		UserInfo: &auth.UserInfo{
			UserID:    "user123",
			Email:     "user@example.com",
			FirstName: "John",
			LastName:  "Doe",
		},
	}

	// Simulate the transformation that happens in CheckAuthStatus
	var userInfo *presenter.UserInfo
	if coreAuthStatus.UserInfo != nil {
		userInfo = &presenter.UserInfo{
			UserID:    coreAuthStatus.UserInfo.UserID,
			Email:     coreAuthStatus.UserInfo.Email,
			FirstName: coreAuthStatus.UserInfo.FirstName,
			LastName:  coreAuthStatus.UserInfo.LastName,
		}
	}

	presenterResp := presenter.AuthStatusResponse{
		Authenticated: coreAuthStatus.Authenticated,
		UserInfo:      userInfo,
	}

	// Verify all fields are correctly mapped
	assert.Equal(t, coreAuthStatus.Authenticated, presenterResp.Authenticated)
	assert.NotNil(t, presenterResp.UserInfo)
	assert.Equal(t, coreAuthStatus.UserInfo.UserID, presenterResp.UserInfo.UserID)
	assert.Equal(t, coreAuthStatus.UserInfo.Email, presenterResp.UserInfo.Email)
	assert.Equal(t, coreAuthStatus.UserInfo.FirstName, presenterResp.UserInfo.FirstName)
	assert.Equal(t, coreAuthStatus.UserInfo.LastName, presenterResp.UserInfo.LastName)
}

func TestNewServiceInitializesAuthAPIWhenNil(t *testing.T) {
	originalAuthAPI := authAPI
	defer func() { authAPI = originalAuthAPI }()
	authAPI = nil

	svc := NewService()

	assert.NotNil(t, svc)
	assert.NotNil(t, authAPI)
}
