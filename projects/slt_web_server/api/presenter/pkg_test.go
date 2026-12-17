/*******************************************************************************
 * @file
 * @brief Tests HTTP response models for package listings, launch items, updates, and processes.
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
	"errors"
	"testing"

	"slt/slt_core/metadata"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPresenterResponses_CoverageGaps(t *testing.T) {
	errBoom := errors.New("boom")

	tests := []struct {
		name string
		got  func() *fiber.Map
		want fiber.Map
	}{
		{
			name: "ListSuccessResponse with packages",
			got: func() *fiber.Map {
				data := []Pkg{{Id: "commander", Version: "1.0.0"}}
				return ListSuccessResponse(&data)
			},
			want: fiber.Map{
				"status": true,
				"data":   &[]Pkg{{Id: "commander", Version: "1.0.0"}},
				"error":  nil,
			},
		},
		{
			name: "ListSuccessResponse replaces nil slice with empty",
			got: func() *fiber.Map {
				var data []Pkg
				return ListSuccessResponse(&data)
			},
			want: fiber.Map{
				"status": true,
				"data":   &[]Pkg{},
				"error":  nil,
			},
		},
		{
			name: "LaunchItemsSuccessResponse with items",
			got: func() *fiber.Map {
				return LaunchItemsSuccessResponse([]metadata.LaunchListItem{{LaunchId: "launch-1", PackageId: "pkg"}})
			},
			want: fiber.Map{
				"status": true,
				"data":   []metadata.LaunchListItem{{LaunchId: "launch-1", PackageId: "pkg"}},
				"error":  nil,
			},
		},
		{
			name: "LaunchItemsSuccessResponse replaces nil slice with empty",
			got:    func() *fiber.Map { return LaunchItemsSuccessResponse(nil) },
			want: fiber.Map{
				"status": true,
				"data":   []metadata.LaunchListItem{},
				"error":  nil,
			},
		},
		{
			name: "ListSiSDKSuccessResponse with sdks",
			got: func() *fiber.Map {
				data := []SiSDK{{Id: "sisdk", Label: "Simplicity SDK"}}
				return ListSiSDKSuccessResponse(&data)
			},
			want: fiber.Map{
				"status": true,
				"data":   &[]SiSDK{{Id: "sisdk", Label: "Simplicity SDK"}},
				"error":  nil,
			},
		},
		{
			name: "ListSiSDKSuccessResponse replaces nil slice with empty",
			got: func() *fiber.Map {
				var data []SiSDK
				return ListSiSDKSuccessResponse(&data)
			},
			want: fiber.Map{
				"status": true,
				"data":   &[]SiSDK{},
				"error":  nil,
			},
		},
		{
			name: "UpdateSuccessResponse with updates",
			got: func() *fiber.Map {
				data := []metadata.UpdatePkg{{
					UpdatedPkg: &metadata.LocalPackage{Package: metadata.Package{Id: "pkg", Version: "2.0.0"}},
				}}
				return UpdateSuccessResponse(&data)
			},
			want: fiber.Map{
				"status": true,
				"data": &[]metadata.UpdatePkg{{
					UpdatedPkg: &metadata.LocalPackage{Package: metadata.Package{Id: "pkg", Version: "2.0.0"}},
				}},
				"error": nil,
			},
		},
		{
			name: "UpdateSuccessResponse replaces nil slice with empty",
			got: func() *fiber.Map {
				var data []metadata.UpdatePkg
				return UpdateSuccessResponse(&data)
			},
			want: fiber.Map{
				"status": true,
				"data":   &[]metadata.UpdatePkg{},
				"error":  nil,
			},
		},
		{
			name: "RunningResponse with packages and nil error",
			got: func() *fiber.Map {
				data := []metadata.RunningPackage{{
					LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "running"}},
				}}
				return RunningResponse(&data, nil)
			},
			want: fiber.Map{
				"status": true,
				"data": &[]metadata.RunningPackage{{
					LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "running"}},
				}},
				"error": error(nil),
			},
		},
		{
			name: "RunningResponse replaces nil data pointer with empty",
			got:    func() *fiber.Map { return RunningResponse(nil, errBoom) },
			want: fiber.Map{
				"status": true,
				"data":   &[]metadata.RunningPackage{},
				"error":  errBoom,
			},
		},
		{
			name: "RunningResponse replaces nil slice with empty",
			got: func() *fiber.Map {
				var data []metadata.RunningPackage
				return RunningResponse(&data, nil)
			},
			want: fiber.Map{
				"status": true,
				"data":   &[]metadata.RunningPackage{},
				"error":  error(nil),
			},
		},
		{
			name: "StopRunningSuccessResponse",
			got:    StopRunningSuccessResponse,
			want: fiber.Map{
				"status": true,
				"data":   "Processes stopped",
				"error":  nil,
			},
		},
		{
			name: "PkgErrorResponse",
			got:    func() *fiber.Map { return PkgErrorResponse(errBoom) },
			want: fiber.Map{
				"status": false,
				"data":   nil,
				"error":  "boom",
			},
		},
		{
			name: "InstallSuccessResponse",
			got:    InstallSuccessResponse,
			want: fiber.Map{
				"status": true,
				"data":   "Installation started",
				"error":  nil,
			},
		},
		{
			name: "CancelSuccessResponse",
			got:    CancelSuccessResponse,
			want: fiber.Map{
				"status": true,
				"data":   "Operation cancelled",
				"error":  nil,
			},
		},
		{
			name: "LaunchSuccessResponse",
			got:    LaunchSuccessResponse,
			want: fiber.Map{
				"status": true,
				"data":   "Application launched",
				"error":  nil,
			},
		},
		{
			name: "SyncSuccessResponse",
			got:    SyncSuccessResponse,
			want: fiber.Map{
				"status": true,
				"data":   "Tool has been synced to tools.json",
				"error":  nil,
			},
		},
		{
			name: "AuthSuccessResponse",
			got: func() *fiber.Map {
				return AuthSuccessResponse(DeviceCodeResponse{
					UserCode:        "ABCD-EFGH",
					VerificationUri: "https://login.example/connect",
				})
			},
			want: fiber.Map{
				"status": true,
				"data": DeviceCodeResponse{
					UserCode:        "ABCD-EFGH",
					VerificationUri: "https://login.example/connect",
				},
				"error": nil,
			},
		},
		{
			name: "AuthStatusSuccessResponse authenticated",
			got: func() *fiber.Map {
				return AuthStatusSuccessResponse(AuthStatusResponse{
					Authenticated: true,
					UserInfo: &UserInfo{
						UserID:    "user-1",
						Email:     "user@example.com",
						FirstName: "Test",
						LastName:  "User",
					},
				})
			},
			want: fiber.Map{
				"status": true,
				"data": AuthStatusResponse{
					Authenticated: true,
					UserInfo: &UserInfo{
						UserID:    "user-1",
						Email:     "user@example.com",
						FirstName: "Test",
						LastName:  "User",
					},
				},
				"error": nil,
			},
		},
		{
			name: "AuthStatusSuccessResponse unauthenticated",
			got: func() *fiber.Map {
				return AuthStatusSuccessResponse(AuthStatusResponse{Authenticated: false})
			},
			want: fiber.Map{
				"status": true,
				"data":   AuthStatusResponse{Authenticated: false},
				"error":  nil,
			},
		},
		{
			name: "LogoutSuccessResponse",
			got:    LogoutSuccessResponse,
			want: fiber.Map{
				"status": true,
				"data":   map[string]interface{}{"message": "Logged out successfully"},
				"error":  nil,
			},
		},
		{
			name: "AuthErrorResponse",
			got:    func() *fiber.Map { return AuthErrorResponse(errBoom) },
			want: fiber.Map{
				"status": false,
				"data":   nil,
				"error":  "boom",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.got()
			require.NotNil(t, got)
			assert.Equal(t, tt.want, *got)
		})
	}
}

func TestInstallationPresenterResponses(t *testing.T) {
	list := metadata.InstallationList{
		Active: "/slt",
		Installations: []metadata.InstallationInfo{
			{Path: "/slt"},
		},
		LocationConfirmed: true,
	}

	tests := []struct {
		name string
		got  *InstallationResponse
		want *InstallationResponse
	}{
		{
			name: "InstallationSuccessResponse",
			got:  InstallationSuccessResponse(list),
			want: &InstallationResponse{Status: true, Data: &list},
		},
		{
			name: "InstallationFailureResponse with data",
			got:   InstallationFailureResponse("processes_running", "still running", &list),
			want: &InstallationResponse{
				Status: false,
				Data:   &list,
				Error: &InstallationAPIError{
					Code:    "processes_running",
					Message: "still running",
				},
			},
		},
		{
			name: "InstallationFailureResponse without data",
			got:   InstallationFailureResponse("invalid_path", "bad destination", nil),
			want: &InstallationResponse{
				Status: false,
				Data:   nil,
				Error: &InstallationAPIError{
					Code:    "invalid_path",
					Message: "bad destination",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotNil(t, tt.got)
			assert.Equal(t, tt.want, tt.got)
		})
	}
}

func TestDistractionPresenterResponses(t *testing.T) {
	errBoom := errors.New("boom")
	distractions := []Distraction{{
		Id:          "news",
		URL:         "https://example.com",
		Label:       "News",
		Description: "Latest updates",
		ButtonLabel: "Open",
		Icon:        "news.svg",
	}}
	recipes := []RecipeItem{{
		Id:          "starter",
		RecipeFile:  "starter.slt",
		Label:       "Starter",
		Description: "Starter recipe",
		Icon:        "starter.svg",
		IconColor:   "#00aa00",
		Selected:    true,
		Required:    false,
	}}

	tests := []struct {
		name string
		got  func() *fiber.Map
		want fiber.Map
	}{
		{
			name: "DistractionsSuccessResponse",
			got:  func() *fiber.Map { return DistractionsSuccessResponse(&distractions) },
			want: fiber.Map{
				"status": true,
				"data":   &distractions,
				"error":  nil,
			},
		},
		{
			name: "DistractionErrorResponse",
			got:   func() *fiber.Map { return DistractionErrorResponse(errBoom) },
			want: fiber.Map{
				"status": false,
				"data":   "",
				"error":  "boom",
			},
		},
		{
			name: "OpenDistractionSuccessResponse",
			got:   OpenDistractionSuccessResponse,
			want: fiber.Map{
				"status": true,
				"data":   "Opened successfully",
				"error":  nil,
			},
		},
		{
			name: "RecipeItemsSuccessResponse",
			got:   func() *fiber.Map { return RecipeItemsSuccessResponse(&recipes) },
			want: fiber.Map{
				"status": true,
				"data":   &recipes,
				"error":  nil,
			},
		},
		{
			name: "RecipeItemErrorResponse",
			got:   func() *fiber.Map { return RecipeItemErrorResponse(errBoom) },
			want: fiber.Map{
				"status": false,
				"data":   "",
				"error":  "boom",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.got()
			require.NotNil(t, got)
			assert.Equal(t, tt.want, *got)
		})
	}
}
