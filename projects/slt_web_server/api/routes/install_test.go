/*******************************************************************************
 * @file
 * @brief Tests registration of package and installation management routes.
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
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"slt/slt_core/metadata"
	mockAuth "slt/slt_libs/mocks/web_server/service/auth"
	mockDistraction "slt/slt_libs/mocks/web_server/service/distraction"
	mockInstall "slt/slt_libs/mocks/web_server/service/install"
	"slt/slt_web_server/api/presenter"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestInstallRouterInstallationRoutes(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mockInstall.NewMockService(ctrl)
	result := metadata.InstallationList{Active: "/slt", Installations: []metadata.InstallationInfo{{Path: "/slt"}}}
	service.EXPECT().InstallationList().Return(result, nil)
	service.EXPECT().InstallationSet("/new", false).Return(result, nil)
	service.EXPECT().InstallationDelete("/old", true).Return(result, nil)

	app := fiber.New()
	InstallRouter(app, service)
	requests := []struct {
		method string
		path   string
		body   string
	}{
		{method: "GET", path: "/installations"},
		{method: "POST", path: "/installations/set", body: `{"path":"/new","stopRunning":false}`},
		{method: "POST", path: "/installations/delete", body: `{"path":"/old","stopRunning":true}`},
	}
	for _, request := range requests {
		req := httptest.NewRequest(request.method, request.path, strings.NewReader(request.body))
		if request.body != "" {
			req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		}
		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, 200, resp.StatusCode)
		var response presenter.InstallationResponse
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&response))
		require.True(t, response.Status)
		require.Equal(t, &result, response.Data)
		require.NoError(t, resp.Body.Close())
	}
}

func TestInstallRouterConfirmLocationRoute(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mockInstall.NewMockService(ctrl)
	result := metadata.InstallationList{
		Active:            "/slt",
		Installations:     []metadata.InstallationInfo{{Path: "/slt"}},
		LocationConfirmed: true,
	}
	service.EXPECT().InstallationConfirmLocation("/slt").Return(result, nil)
	service.EXPECT().InstallationCreate(gomock.Any(), gomock.Any()).Times(0)
	service.EXPECT().InstallationSet(gomock.Any(), gomock.Any()).Times(0)
	service.EXPECT().InstallationDelete(gomock.Any(), gomock.Any()).Times(0)

	app := fiber.New()
	InstallRouter(app, service)
	req := httptest.NewRequest("POST", "/installations/confirm-location", strings.NewReader(`{"path":"/slt"}`))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	var response presenter.InstallationResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&response))
	require.True(t, response.Status)
	require.Equal(t, &result, response.Data)
	require.True(t, response.Data.LocationConfirmed)
	require.NoError(t, resp.Body.Close())
}

func TestAuthRouterRoutes(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mockAuth.NewMockService(ctrl)

	deviceCode := &presenter.DeviceCodeResponse{
		UserCode:        "ABCD-EFGH",
		VerificationUri: "https://login.example/connect",
	}
	authStatus := &presenter.AuthStatusResponse{
		Authenticated: true,
		UserInfo: &presenter.UserInfo{
			UserID:    "user-1",
			Email:     "user@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}
	service.EXPECT().FetchDeviceCode().Return(deviceCode, nil)
	service.EXPECT().CheckAuthStatus().Return(authStatus, nil)
	service.EXPECT().Logout().Return(nil)

	app := fiber.New()
	AuthRouter(app, service)

	tests := []struct {
		name   string
		method string
		path   string
		check  func(t *testing.T, body []byte)
	}{
		{
			name:   "authorize-url",
			method: "GET",
			path:   "/sf/authorize-url",
			check: func(t *testing.T, body []byte) {
				var response struct {
					Status bool                         `json:"status"`
					Data   presenter.DeviceCodeResponse `json:"data"`
				}
				require.NoError(t, json.Unmarshal(body, &response))
				require.True(t, response.Status)
				require.Equal(t, *deviceCode, response.Data)
			},
		},
		{
			name:   "status",
			method: "GET",
			path:   "/status",
			check: func(t *testing.T, body []byte) {
				var response struct {
					Status bool                         `json:"status"`
					Data   presenter.AuthStatusResponse `json:"data"`
				}
				require.NoError(t, json.Unmarshal(body, &response))
				require.True(t, response.Status)
				require.Equal(t, *authStatus, response.Data)
			},
		},
		{
			name:   "logout",
			method: "POST",
			path:   "/logout",
			check: func(t *testing.T, body []byte) {
				var response struct {
					Status bool `json:"status"`
				}
				require.NoError(t, json.Unmarshal(body, &response))
				require.True(t, response.Status)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			require.Equal(t, 200, resp.StatusCode)
			defer resp.Body.Close()
			var raw json.RawMessage
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&raw))
			tt.check(t, raw)
		})
	}
}

func TestDistractionRouterRoutes(t *testing.T) {
	ctrl := gomock.NewController(t)
	service := mockDistraction.NewMockService(ctrl)
	distractions := []presenter.Distraction{{
		Id:          "docs",
		URL:         "https://example.com/docs",
		Label:       "Docs",
		Description: "Documentation",
		ButtonLabel: "Open",
		Icon:        "docs",
	}}
	service.EXPECT().FetchDistractions().Return(&distractions, nil)

	app := fiber.New()
	DistractionRouter(app, service)

	req := httptest.NewRequest("GET", "/distractions", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	defer resp.Body.Close()

	var response struct {
		Status bool                     `json:"status"`
		Data   []presenter.Distraction  `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&response))
	require.True(t, response.Status)
	require.Equal(t, distractions, response.Data)
}
