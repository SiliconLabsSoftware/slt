/*******************************************************************************
 * @file
 * @brief Tests HTTP endpoints for login authorization, status, and logout.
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
	"encoding/json"
	"errors"
	"net/http"
	"slt/slt_web_server/api/presenter"
	"testing"

	mockAuth "slt/slt_libs/mocks/web_server/service/auth"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/valyala/fasthttp"
)

func TestFetchAuthorizeUrl(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockAuth.NewMockService(ctrl)

	expectedDeviceCodeResp := &presenter.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		VerificationUri: "https://login.salesforce.com/setup/connect?user_code=ABCD-EFGH",
	}

	mockService.EXPECT().FetchDeviceCode().Times(1).Return(expectedDeviceCodeResp, nil)

	handler := FetchAuthorizeUrl(mockService)
	handler(c)

	response := presenter.AuthSuccessResponse(*expectedDeviceCodeResp)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestFetchAuthorizeUrlError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	err := errors.New("failed to fetch device code")
	mockService := mockAuth.NewMockService(ctrl)

	mockService.EXPECT().FetchDeviceCode().Times(1).Return(nil, err)

	handler := FetchAuthorizeUrl(mockService)
	handler(c)

	response := presenter.AuthErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestCheckAuthStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockAuth.NewMockService(ctrl)

	expectedAuthStatus := &presenter.AuthStatusResponse{
		Authenticated: true,
		UserInfo: &presenter.UserInfo{
			UserID:    "test_user",
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}

	mockService.EXPECT().CheckAuthStatus().Times(1).Return(expectedAuthStatus, nil)

	handler := CheckAuthStatus(mockService)
	handler(c)

	response := presenter.AuthStatusSuccessResponse(*expectedAuthStatus)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestCheckAuthStatusNotAuthenticated(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockAuth.NewMockService(ctrl)

	expectedAuthStatus := &presenter.AuthStatusResponse{
		Authenticated: false,
		UserInfo:      nil,
	}

	mockService.EXPECT().CheckAuthStatus().Times(1).Return(expectedAuthStatus, nil)

	handler := CheckAuthStatus(mockService)
	handler(c)

	response := presenter.AuthStatusSuccessResponse(*expectedAuthStatus)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestCheckAuthStatusError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	err := errors.New("failed to check auth status")
	mockService := mockAuth.NewMockService(ctrl)

	mockService.EXPECT().CheckAuthStatus().Times(1).Return(nil, err)

	handler := CheckAuthStatus(mockService)
	handler(c)

	response := presenter.AuthErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestLogout(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockAuth.NewMockService(ctrl)

	mockService.EXPECT().Logout().Times(1).Return(nil)

	handler := Logout(mockService)
	handler(c)

	response := presenter.LogoutSuccessResponse()
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestLogoutError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	err := errors.New("failed to logout")
	mockService := mockAuth.NewMockService(ctrl)

	mockService.EXPECT().Logout().Times(1).Return(err)

	handler := Logout(mockService)
	handler(c)

	response := presenter.AuthErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}
