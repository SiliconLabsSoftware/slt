/*******************************************************************************
 * @file
 * @brief Tests HTTP handlers for package queries and installation operations.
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
	"os"
	"slt/slt_core/metadata"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/entities"
	"testing"

	mockInstall "slt/slt_libs/mocks/web_server/service/install"
	"slt/slt_libs/util"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/valyala/fasthttp"
)

var sdkDir = "../../../slt_libs/mocks/data/web_server/sdk"
var input = &[]presenter.Pkg{{Id: "sdm", Version: "0.99.33", Label: "Simplicity Device Manager", Description: "", Icon: "", PackageType: "Other"}, {Id: "commander", Version: "1.16.11", Label: "Simplicity Commander", Description: "", Icon: "", PackageType: "Other"}, {Id: "v6-full", Version: "0.0.1", Label: "Studio V6 Full", Description: "", Icon: "", PackageType: "Other"}}

func TestInstallHandlerList(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().List().Times(1).Return(input, nil)

	handler := List(mockService)
	handler(c)

	response := presenter.ListSuccessResponse(input)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerListError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	err := errors.New("some error")
	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().List().Times(1).Return(nil, err)

	handler := List(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerListSiSDK(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	fileContent, err := os.ReadFile(sdkDir + "/sdks.json")
	assert.Nil(t, err)
	var siSDKs []presenter.SiSDK
	err = json.Unmarshal(fileContent, &siSDKs)
	assert.Nil(t, err)

	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().ListSiSDK().Times(1).Return(&siSDKs, nil)

	handler := ListSiSDK(mockService)
	handler(c)

	response := presenter.ListSiSDKSuccessResponse(&siSDKs)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerListSiSDKError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	err := errors.New("some error")
	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().ListSiSDK().Times(1).Return(nil, err)

	handler := ListSiSDK(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerListFull(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Context().QueryArgs().Add("recipeFile", "full-install.toml")
	mockService.EXPECT().ListRecipe("full-install.toml").Times(1).Return(input, nil)

	handler := ListRecipe(mockService)
	handler(c)

	response := presenter.ListSuccessResponse(input)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerListFullError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})
	err := errors.New("some error")
	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().ListRecipe("").Times(1).Return(nil, err)

	handler := ListRecipe(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerFetchUpdates(t *testing.T) {
	original := &metadata.LocalPackage{
		Package: metadata.Package{
			Id:          "sdm",
			Version:     "0.99.34",
			PackageType: "Other",
		},
	}
	updated := &metadata.LocalPackage{
		Package: metadata.Package{
			Id:          "sdm",
			Version:     "0.99.35",
			PackageType: "Other",
		},
	}
	update := &[]metadata.UpdatePkg{{OriginalPkg: original, UpdatedPkg: updated}}

	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().FetchUpdates().Times(1).Return(update, nil)

	handler := FetchUpdates(mockService)
	handler(c)

	response := presenter.UpdateSuccessResponse(update)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandleFetchUpdatesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	err := errors.New("some error")
	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().FetchUpdates().Times(1).Return(nil, err)

	handler := FetchUpdates(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerSimplicityInstallerUpdates(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	mockService.EXPECT().SimplicityInstallerUpdates("").Times(1).Return("https://updates/latest.yml", nil)

	handler := SimplicityInstallerUpdates(mockService)
	handler(c)

	assert.Equal(t, http.StatusFound, c.Response().StatusCode())
	assert.Equal(t, "https://updates/latest.yml", string(c.Response().Header.Peek("Location")))
}

func TestInstallHandlerSimplicityInstallerUpdatesAppendQueries(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	req := &fasthttp.RequestCtx{}
	req.Request.SetRequestURI("/?someQuery=something")
	c := app.AcquireCtx(req)

	mockService := mockInstall.NewMockService(ctrl)
	mockService.EXPECT().SimplicityInstallerUpdates("").Times(1).Return("https://updates/latest.yml", nil)

	handler := SimplicityInstallerUpdates(mockService)
	handler(c)

	assert.Equal(t, http.StatusFound, c.Response().StatusCode())
	assert.Equal(t, "https://updates/latest.yml?someQuery=something", string(c.Response().Header.Peek("Location")))
}

func TestInstallHandlerSimplicityInstallerUpdatesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("some error")
	mockService.EXPECT().SimplicityInstallerUpdates("").Times(1).Return("", err)

	handler := SimplicityInstallerUpdates(mockService)
	handler(c)

	assert.Equal(t, http.StatusNotFound, c.Response().StatusCode())
}

func TestInstallHandlerRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	pkgs := []entities.Pkg{{Id: "pkgA", Version: "1.0.0"}}
	running := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Package: metadata.Package{Id: "pkgA", Version: "1.0.0"}, Path: "/path/a"}, Processes: []metadata.ProcessInfo{{Pid: 100, Name: "proc"}}},
	}
	mockService := mockInstall.NewMockService(ctrl)
	mockService.EXPECT().Running(gomock.Any()).DoAndReturn(func(p *[]entities.Pkg) (*[]metadata.RunningPackage, error) {
		assert.Len(t, *p, 1)
		assert.Equal(t, "pkgA", (*p)[0].Id)
		assert.Equal(t, "1.0.0", (*p)[0].Version)
		return &running, nil
	}).Times(1)

	body, _ := json.Marshal(pkgs)
	c.Request().AppendBody(body)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	c.Request().Header.SetMethod("POST")

	handler := Running(mockService)
	handler(c)

	response := presenter.RunningResponse(&running, nil)
	expected, _ := json.Marshal(response)
	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerRunningError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("running error")
	mockService.EXPECT().Running(gomock.Any()).Times(1).Return(nil, err)

	c.Request().AppendBody([]byte("[]"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	c.Request().Header.SetMethod("POST")

	handler := Running(mockService)
	handler(c)

	response := presenter.RunningResponse(nil, err)
	expected, _ := json.Marshal(response)
	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerStopRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	pkgs := []entities.Pkg{{Id: "pkgA", Version: "1.0.0"}}
	mockService := mockInstall.NewMockService(ctrl)
	mockService.EXPECT().StopRunning(gomock.Any()).DoAndReturn(func(p *[]entities.Pkg) error {
		assert.Len(t, *p, 1)
		assert.Equal(t, "pkgA", (*p)[0].Id)
		assert.Equal(t, "1.0.0", (*p)[0].Version)
		return nil
	}).Times(1)

	body, _ := json.Marshal(pkgs)
	c.Request().AppendBody(body)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	c.Request().Header.SetMethod("POST")

	handler := StopRunning(mockService)
	handler(c)

	response := presenter.StopRunningSuccessResponse()
	expected, _ := json.Marshal(response)
	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerStopRunningError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("stop error")
	mockService.EXPECT().StopRunning(gomock.Any()).Times(1).Return(err)

	c.Request().AppendBody([]byte(`[{"id":"pkgA","version":"1.0.0"}]`))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	c.Request().Header.SetMethod("POST")

	handler := StopRunning(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)
	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerStopRunningBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().AppendBody([]byte("not json"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	c.Request().Header.SetMethod("POST")

	handler := StopRunning(mockService)
	handler(c)

	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestFetchTechnologies(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	var utilSystemAPI = util.NewSystemAPI()
	data, _ := utilSystemAPI.OSReadFile(technologiesJson)

	var input []presenter.RecipeItem
	json.Unmarshal(data, &input)

	mockService := mockInstall.NewMockService(ctrl)
	mockService.EXPECT().FetchTechnologies().Times(1).Return(&input, nil)

	handler := FetchTechnologies(mockService)
	handler(c)

	response := presenter.RecipeItemsSuccessResponse(&input)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestFetchTechnologiesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("some error")
	mockService.EXPECT().FetchTechnologies().Times(1).Return(nil, err)

	handler := FetchTechnologies(mockService)
	handler(c)

	response := presenter.DistractionErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerExportRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	recipeInput := &[]metadata.RecipePackage{{Id: "doxygen", Version: "1.9.4", PackageType: "software", InstallerType: "conan"}, {Id: "suds-cli", Version: "1.7.0", PackageType: "software", InstallerType: "conan"}}

	response := "[dependency]\n  doxygen = [{ version = \"1.9.4\" }]\n  suds-cli = [{ version = \"1.7.0\" }]\n"

	mockService.EXPECT().ExportRecipe(recipeInput).Times(1).Return([]byte(response), nil)

	handler := ExportRecipe(mockService)
	result, _ := json.Marshal(recipeInput)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	handler(c)

	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
	assert.Equal(t, "application/toml", string(c.Response().Header.ContentType()))
	assert.Equal(t, "attachment; filename=recipe.toml", string(c.Response().Header.Peek("Content-Disposition")))
	assert.Equal(t, response, string(c.Response().Body()))
}

func TestInstallHandlerExportRecipeEntityError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	handler := ExportRecipe(mockService)
	c.Request().AppendBody([]byte("bad body"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	handler(c)

	var requestBody entities.Pkg
	err := c.BodyParser(&requestBody)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestInstallHandlerExportRecipeExportError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("some error")

	mockService.EXPECT().ExportRecipe(gomock.Any()).Times(1).Return(nil, err)

	handler := ExportRecipe(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerExportLogs(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	zipBytes := []byte("PK\x03\x04") // minimal zip bytes
	mockService.EXPECT().ExportLogsDownload().Times(1).Return(zipBytes, "slt_logs.zip", nil)

	handler := ExportLogs(mockService)
	handler(c)

	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
	assert.Equal(t, "application/zip", string(c.Response().Header.ContentType()))
	assert.Equal(t, "attachment; filename=slt_logs.zip", string(c.Response().Header.Peek("Content-Disposition")))
	assert.Equal(t, zipBytes, c.Response().Body())
}

func TestInstallHandlerExportLogsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("export failed")
	mockService.EXPECT().ExportLogsDownload().Times(1).Return(nil, "", err)

	handler := ExportLogs(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)
	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerExportLogsEmptyFilename(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	zipBytes := []byte("PK")
	mockService.EXPECT().ExportLogsDownload().Times(1).Return(zipBytes, "", nil)

	handler := ExportLogs(mockService)
	handler(c)

	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
	assert.Equal(t, "attachment; filename=slt_logs.zip", string(c.Response().Header.Peek("Content-Disposition")))
	assert.Equal(t, zipBytes, c.Response().Body())
}

func TestInstallHandlerImportRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	formdata := "[dependency]\n  doxygen = [{ version = \"1.9.4\" }]\n  suds-cli = [{ version = \"1.7.0\" }]"

	mockService.EXPECT().ImportRecipe([]byte(formdata)).Times(1).Return(input, nil)

	c.Request().Header.SetMultipartFormBoundary("----WebKitFormBoundaryiR1fH4k9EsEhMKp1")
	c.Request().AppendBody([]byte("------WebKitFormBoundaryiR1fH4k9EsEhMKp1\nContent-Disposition: form-data; name=\"file\"; filename=\"recipe.toml\"\nContent-Type: application/octet-stream\n\n" + formdata + "\n------WebKitFormBoundaryiR1fH4k9EsEhMKp1--"))

	handler := ImportRecipe(mockService)
	handler(c)

	response := presenter.ListSuccessResponse(input)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerImportRecipeFormError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().AppendBody([]byte("no form data"))

	handler := ImportRecipe(mockService)
	handler(c)

	var objmap map[string]json.RawMessage
	json.Unmarshal(c.Response().Body(), &objmap)
	var formError string
	json.Unmarshal(objmap["error"], &formError)

	assert.Equal(t, "request Content-Type has bad boundary or is not multipart/form-data", formError)
	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestInstallHandlerImportRecipeImportError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	formdata := "[dependency]\n  doxygen = [{ version = \"1.9.4\" }]\n  suds-cli = [{ version = \"1.7.0\" }]"

	err := errors.New("some error")
	mockService.EXPECT().ImportRecipe([]byte(formdata)).Times(1).Return(nil, err)

	c.Request().Header.SetMultipartFormBoundary("----WebKitFormBoundaryiR1fH4k9EsEhMKp1")
	c.Request().AppendBody([]byte("------WebKitFormBoundaryiR1fH4k9EsEhMKp1\nContent-Disposition: form-data; name=\"file\"; filename=\"recipe.toml\"\nContent-Type: application/octet-stream\n\n" + formdata + "\n------WebKitFormBoundaryiR1fH4k9EsEhMKp1--"))

	handler := ImportRecipe(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerSync(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	tool := &metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "someid",
			Version:       "",
			InstallerType: metadata.ArchiveEngine,
			Label:         "",
			PackageType:   metadata.PackageTypeTools,
			Description:   "",
		},
		Path:      "someexec",
		Overwrite: true,
	}

	result, _ := json.Marshal(tool)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	mockService.EXPECT().SyncTool(tool).Times(1).Return(nil)

	handler := Sync(mockService)
	handler(c)

	response := presenter.SyncSuccessResponse()
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerSyncBadBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().AppendBody([]byte("bad body"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler := Sync(mockService)
	handler(c)

	var requestBody metadata.LocalPackage
	err := c.BodyParser(&requestBody)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestInstallHandlerSyncSyncToolError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	tool := &metadata.LocalPackage{
		Package: metadata.Package{
			Id:            "someid",
			Version:       "",
			InstallerType: metadata.ArchiveEngine,
			Label:         "",
			PackageType:   metadata.PackageTypeTools,
			Description:   "",
		},
		Path:      "someexec",
		Overwrite: true,
	}

	result, _ := json.Marshal(tool)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	err := errors.New("some error")
	mockService.EXPECT().SyncTool(tool).Times(1).Return(err)

	handler := Sync(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerLocate(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	mockService.EXPECT().Locate("").Times(1).Return(input, nil)

	handler := Locate(mockService)
	handler(c)

	response := presenter.ListSuccessResponse(input)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerLocateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	err := errors.New("some error")
	mockService.EXPECT().Locate("").Times(1).Return(nil, err)

	handler := Locate(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerLocateSiSDK(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	fileContent, err := os.ReadFile(sdkDir + "/sdks.json")
	assert.Nil(t, err)
	var siSDKs []presenter.SiSDK
	err = json.Unmarshal(fileContent, &siSDKs)
	assert.Nil(t, err)

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	mockService.EXPECT().LocateSiSDK().Times(1).Return(&siSDKs, nil)

	handler := LocateSiSDK(mockService)
	handler(c)

	response := presenter.ListSiSDKSuccessResponse(&siSDKs)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerLocateSiSDKError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	err := errors.New("some error")
	mockService.EXPECT().LocateSiSDK().Times(1).Return(nil, err)

	handler := LocateSiSDK(mockService)
	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerInstall(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().Install(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(nil)

	handler := Install(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.InstallSuccessResponse()
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerEntityError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	handler := Install(mockService)
	c.Request().AppendBody([]byte("bad body"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	handler(c)

	var requestBody entities.Pkg
	err := c.BodyParser(&requestBody)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestInstallHandlerInstallError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("some error")

	mockService.EXPECT().Install(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(err)

	handler := Install(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(nil)

	handler := Update(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.InstallSuccessResponse()
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestUpdateHandlerEntityError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	handler := Update(mockService)
	c.Request().AppendBody([]byte("bad body"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	handler(c)

	var requestBody entities.Pkg
	err := c.BodyParser(&requestBody)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestInstallHandlerUpateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("some error")

	mockService.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(err)

	handler := Update(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerUninstall(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().Uninstall(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(nil)

	handler := Uninstall(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.InstallSuccessResponse()
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestUinstallHandlerEntityError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	handler := Uninstall(mockService)
	c.Request().AppendBody([]byte("bad body"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)
	handler(c)

	var requestBody entities.Pkg
	err := c.BodyParser(&requestBody)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestInstallHandlerUinstallError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("some error")

	mockService.EXPECT().Uninstall(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(err)

	handler := Uninstall(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerCancel(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	mockService.EXPECT().Cancel("").Times(1).Return(nil)

	handler := Cancel(mockService)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.CancelSuccessResponse()
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerCancelError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)
	err := errors.New("some error")

	mockService.EXPECT().Cancel("").Times(1).Return(err)

	handler := Cancel(mockService)
	result, _ := json.Marshal(input)
	c.Request().AppendBody(result)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}

func TestInstallHandlerLaunch(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	launchable := presenter.Launchable{
		LaunchId:  "launchId",
		PackageId: "packageId",
	}
	body, _ := json.Marshal(launchable)
	mockService.EXPECT().Launch(launchable).Times(1).Return(nil)

	handler := Launch(mockService)
	c.Request().AppendBody(body)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)

	response := presenter.LaunchSuccessResponse()
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestInstallHandlerLaunchBadBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	c.Request().AppendBody([]byte("bad body"))
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler := Launch(mockService)
	handler(c)

	var requestBody presenter.Launchable
	err := c.BodyParser(&requestBody)

	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusBadRequest, c.Response().StatusCode())
}

func TestInstallHandlerLaunchError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockInstall.NewMockService(ctrl)

	launchable := presenter.Launchable{
		LaunchId:  "launchId",
		PackageId: "packageId",
	}
	body, _ := json.Marshal(launchable)
	err := errors.New("some error")

	mockService.EXPECT().Launch(launchable).Times(1).Return(err)

	handler := Launch(mockService)
	c.Request().AppendBody(body)
	c.Request().Header.SetContentType(fiber.MIMEApplicationJSON)

	handler(c)
	response := presenter.PkgErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}
