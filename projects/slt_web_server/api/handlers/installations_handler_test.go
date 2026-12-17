/*******************************************************************************
 * @file
 * @brief Tests installation HTTP request validation and dispatch to the service layer.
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
	"fmt"
	"net/http"
	"testing"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockInstall "slt/slt_libs/mocks/web_server/service/install"
	"slt/slt_web_server/api/presenter"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
)

func installationHandlerContext(body string) (*fiber.App, *fiber.Ctx) {
	app := fiber.New()
	ctx := app.AcquireCtx(&fasthttp.RequestCtx{})
	ctx.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	ctx.Request().AppendBodyString(body)
	return app, ctx
}

func TestInstallationListHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, ctx := installationHandlerContext("")
	defer ctx.App().ReleaseCtx(ctx)
	result := metadata.InstallationList{Active: "/slt", Installations: []metadata.InstallationInfo{{Path: "/slt"}}}
	service := mockInstall.NewMockService(ctrl)
	service.EXPECT().InstallationList().Return(result, nil)

	require.NoError(t, InstallationList(service)(ctx))
	require.Equal(t, http.StatusOK, ctx.Response().StatusCode())
	var response presenter.InstallationResponse
	require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
	require.True(t, response.Status)
	require.Equal(t, &result, response.Data)
}

func TestInstallationMutationRequiresPathAndExplicitStopRunning(t *testing.T) {
	for _, body := range []string{`{}`, `{"path":"/slt"}`, `{"stopRunning":false}`} {
		t.Run(body, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			_, ctx := installationHandlerContext(body)
			defer ctx.App().ReleaseCtx(ctx)
			service := mockInstall.NewMockService(ctrl)

			require.NoError(t, InstallationSet(service)(ctx))
			require.Equal(t, http.StatusBadRequest, ctx.Response().StatusCode())
		})
	}
}

func TestInstallationSetHandlerPassesStopRunningAuthorization(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, ctx := installationHandlerContext(`{"path":"/slt","stopRunning":true}`)
	defer ctx.App().ReleaseCtx(ctx)
	result := metadata.InstallationList{Active: "/slt"}
	service := mockInstall.NewMockService(ctrl)
	service.EXPECT().InstallationSet("/slt", true).Return(result, nil)

	require.NoError(t, InstallationSet(service)(ctx))
	require.Equal(t, http.StatusOK, ctx.Response().StatusCode())
}

func TestInstallationSetHandlerDispatchesCreateOnly(t *testing.T) {
	for _, stop := range []bool{false, true} {
		t.Run(fmt.Sprint(stop), func(t *testing.T) {
			ctrl := gomock.NewController(t)
			_, ctx := installationHandlerContext(fmt.Sprintf(`{"path":"/new/slt","stopRunning":%t,"createOnly":true}`, stop))
			defer ctx.App().ReleaseCtx(ctx)
			service := mockInstall.NewMockService(ctrl)
			result := metadata.InstallationList{Active: "/new/slt"}
			service.EXPECT().InstallationCreate("/new/slt", stop).Return(result, nil)
			require.NoError(t, InstallationSet(service)(ctx))
			require.Equal(t, http.StatusOK, ctx.Response().StatusCode())
			var response presenter.InstallationResponse
			require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
			require.Equal(t, &result, response.Data)
		})
	}
}

func TestInstallationCreateHandlerRetainsMutationErrorContracts(t *testing.T) {
	committed := metadata.InstallationList{Active: "/new/slt"}
	for _, test := range []struct {
		name   string
		err    error
		result metadata.InstallationList
		status int
		code   string
	}{
		{"registered or invalid", &commands.InstallationValidationError{Err: errors.New("already registered")}, metadata.InstallationList{}, http.StatusBadRequest, "installation_validation_failed"},
		{"processes", &commands.InstallationProcessesRunningError{TargetSltDir: "/old/slt"}, metadata.InstallationList{}, http.StatusConflict, "installation_processes_running"},
		{"committed", errors.New("projection failed"), committed, http.StatusInternalServerError, "installation_post_commit_failure"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			_, ctx := installationHandlerContext(`{"path":"/new/slt","stopRunning":false,"createOnly":true}`)
			defer ctx.App().ReleaseCtx(ctx)
			service := mockInstall.NewMockService(ctrl)
			service.EXPECT().InstallationCreate("/new/slt", false).Return(test.result, test.err)
			require.NoError(t, InstallationSet(service)(ctx))
			require.Equal(t, test.status, ctx.Response().StatusCode())
			var response presenter.InstallationResponse
			require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
			require.False(t, response.Status)
			require.Equal(t, test.code, response.Error.Code)
			if test.result.Active != "" {
				require.True(t, response.Error.Committed)
				require.Equal(t, &committed, response.Data)
			} else {
				require.Nil(t, response.Data)
			}
		})
	}
}

func TestInstallationDeleteHandlerProcessConflict(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, ctx := installationHandlerContext(`{"path":"/old","stopRunning":false}`)
	defer ctx.App().ReleaseCtx(ctx)
	running := []metadata.RunningPackage{{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "sim"}}}}
	conflict := &commands.InstallationProcessesRunningError{TargetSltDir: "/old", Running: running}
	service := mockInstall.NewMockService(ctrl)
	service.EXPECT().InstallationDelete("/old", false).Return(metadata.InstallationList{}, conflict)

	require.NoError(t, InstallationDelete(service)(ctx))
	require.Equal(t, http.StatusConflict, ctx.Response().StatusCode())
	var response presenter.InstallationResponse
	require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
	require.False(t, response.Status)
	require.Equal(t, "installation_processes_running", response.Error.Code)
	require.Equal(t, "/old", response.Error.TargetSltDir)
	require.Equal(t, running, response.Error.Running)
}

func TestInstallationMutationValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, ctx := installationHandlerContext(`{"path":"relative","stopRunning":false}`)
	defer ctx.App().ReleaseCtx(ctx)
	service := mockInstall.NewMockService(ctrl)
	service.EXPECT().InstallationSet("relative", false).Return(metadata.InstallationList{}, &commands.InstallationValidationError{Err: errors.New("invalid path")})

	require.NoError(t, InstallationSet(service)(ctx))
	require.Equal(t, http.StatusBadRequest, ctx.Response().StatusCode())
	var response presenter.InstallationResponse
	require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
	require.Equal(t, "installation_validation_failed", response.Error.Code)
}

func TestInstallationMutationReportsCommittedCatalogOnPostCommitError(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, ctx := installationHandlerContext(`{"path":"/new","stopRunning":false}`)
	defer ctx.App().ReleaseCtx(ctx)
	result := metadata.InstallationList{Active: "/new", Installations: []metadata.InstallationInfo{{Path: "/new"}}}
	service := mockInstall.NewMockService(ctrl)
	service.EXPECT().InstallationSet("/new", false).Return(result, errors.New("refresh failed"))

	require.NoError(t, InstallationSet(service)(ctx))
	require.Equal(t, http.StatusInternalServerError, ctx.Response().StatusCode())
	var response presenter.InstallationResponse
	require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
	require.Equal(t, "installation_post_commit_failure", response.Error.Code)
	require.True(t, response.Error.Committed)
	require.Equal(t, &result, response.Data)
}

func TestInstallationMutationRejectsMalformedJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, ctx := installationHandlerContext("not-json")
	defer ctx.App().ReleaseCtx(ctx)
	service := mockInstall.NewMockService(ctrl)

	require.NoError(t, InstallationDelete(service)(ctx))
	require.Equal(t, http.StatusBadRequest, ctx.Response().StatusCode())
}

func TestInstallationConfirmLocationHandler(t *testing.T) {
	result := metadata.InstallationList{
		Active:            "/slt",
		Installations:     []metadata.InstallationInfo{{Path: "/slt"}},
		LocationConfirmed: true,
	}
	tests := []struct {
		name   string
		body   string
		setup  func(*mockInstall.MockService)
		status int
		code   string
		data   *metadata.InstallationList
	}{
		{
			name: "success",
			body: `{"path":"/slt"}`,
			setup: func(service *mockInstall.MockService) {
				service.EXPECT().InstallationConfirmLocation("/slt").Return(result, nil)
			},
			status: http.StatusOK,
			data:   &result,
		},
		{
			name:   "missing path",
			body:   `{}`,
			status: http.StatusBadRequest,
			code:   "invalid_request",
		},
		{
			name:   "malformed JSON",
			body:   "not-json",
			status: http.StatusBadRequest,
			code:   "invalid_request",
		},
		{
			name: "validation error",
			body: `{"path":"/other"}`,
			setup: func(service *mockInstall.MockService) {
				service.EXPECT().InstallationConfirmLocation("/other").Return(
					metadata.InstallationList{},
					&commands.InstallationValidationError{Err: errors.New("not the active installation")},
				)
			},
			status: http.StatusBadRequest,
			code:   "installation_validation_failed",
		},
		{
			name: "operation failure",
			body: `{"path":"/slt"}`,
			setup: func(service *mockInstall.MockService) {
				service.EXPECT().InstallationConfirmLocation("/slt").Return(
					metadata.InstallationList{},
					errors.New("lock failed"),
				)
			},
			status: http.StatusInternalServerError,
			code:   "installation_operation_failed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			_, ctx := installationHandlerContext(tt.body)
			defer ctx.App().ReleaseCtx(ctx)
			service := mockInstall.NewMockService(ctrl)
			if tt.setup != nil {
				tt.setup(service)
			}

			require.NoError(t, InstallationConfirmLocation(service)(ctx))
			require.Equal(t, tt.status, ctx.Response().StatusCode())
			var response presenter.InstallationResponse
			require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
			if tt.status == http.StatusOK {
				require.True(t, response.Status)
				require.Equal(t, tt.data, response.Data)
				require.True(t, response.Data.LocationConfirmed)
				return
			}
			require.False(t, response.Status)
			require.Equal(t, tt.code, response.Error.Code)
			require.Nil(t, response.Data)
		})
	}
}

func TestInstallationListHandlerReturnsLocationConfirmed(t *testing.T) {
	for _, confirmed := range []bool{false, true} {
		t.Run(fmt.Sprintf("confirmed=%t", confirmed), func(t *testing.T) {
			ctrl := gomock.NewController(t)
			_, ctx := installationHandlerContext("")
			defer ctx.App().ReleaseCtx(ctx)
			result := metadata.InstallationList{
				Active:            "/slt",
				Installations:     []metadata.InstallationInfo{{Path: "/slt"}},
				LocationConfirmed: confirmed,
			}
			service := mockInstall.NewMockService(ctrl)
			service.EXPECT().InstallationList().Return(result, nil)

			require.NoError(t, InstallationList(service)(ctx))
			var response presenter.InstallationResponse
			require.NoError(t, json.Unmarshal(ctx.Response().Body(), &response))
			require.True(t, response.Status)
			require.Equal(t, confirmed, response.Data.LocationConfirmed)
		})
	}
}
