/*******************************************************************************
 * @file
 * @brief Tests HTTP retrieval of distraction content.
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

	mockDistraction "slt/slt_libs/mocks/web_server/service/distraction"
	"slt/slt_libs/util"

	"github.com/gofiber/fiber/v2"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/valyala/fasthttp"
)

var distractionsJson = "../../../slt_libs/mocks/data/gui/distractions.json"
var technologiesJson = "../../../slt_libs/mocks/data/gui/technologies.json"

func TestFetchDistractions(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	var utilSystemAPI = util.NewSystemAPI()
	data, _ := utilSystemAPI.OSReadFile(distractionsJson)

	var input []presenter.Distraction
	json.Unmarshal(data, &input)

	mockService := mockDistraction.NewMockService(ctrl)
	mockService.EXPECT().FetchDistractions().Times(1).Return(&input, nil)

	handler := FetchDistractions(mockService)
	handler(c)

	response := presenter.DistractionsSuccessResponse(&input)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusOK, c.Response().StatusCode())
}

func TestFetchDistractionsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})

	mockService := mockDistraction.NewMockService(ctrl)
	err := errors.New("some error")
	mockService.EXPECT().FetchDistractions().Times(1).Return(nil, err)

	handler := FetchDistractions(mockService)
	handler(c)

	response := presenter.DistractionErrorResponse(err)
	expected, _ := json.Marshal(response)

	assert.Equal(t, expected, c.Response().Body())
	assert.Equal(t, http.StatusInternalServerError, c.Response().StatusCode())
}
