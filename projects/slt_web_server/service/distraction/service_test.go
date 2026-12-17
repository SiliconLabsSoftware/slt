/*******************************************************************************
 * @file
 * @brief Tests loading and decoding of distraction content for web clients.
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

package distraction

import (
	"encoding/json"
	"errors"
	"slt/slt_web_server/api/presenter"
	"testing"

	mock_util "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

var testGuiDIR = "../../../slt_libs/mocks/data/gui"

func TestFetchDistractions(t *testing.T) {
	distractionService := NewService()
	guiDIR = testGuiDIR

	data, _ := utilSystemAPI.OSReadFile(testGuiDIR + "/distractions.json")
	var expected []presenter.Distraction
	json.Unmarshal(data, &expected)

	res, err := distractionService.FetchDistractions()

	assert.Equal(t, &expected, res)
	assert.Nil(t, err)
}

func TestFetchDistractionsFileNotExist(t *testing.T) {
	distractionService := NewService()
	guiDIR = testGuiDIR + "/somenotexistingpath"

	res, err := distractionService.FetchDistractions()

	var expected *[]presenter.Distraction

	assert.Equal(t, expected, res)
	assert.Equal(t, "cannot find distraction file ../../../slt_libs/mocks/data/gui/somenotexistingpath/distractions.json", err.Error())
}

func TestFetchDistractionsErrorReading(t *testing.T) {
	distractionService := NewService()
	guiDIR = testGuiDIR

	ctrl := gomock.NewController(t)
	systemAPIMock := mock_util.NewMockSystemAPI(ctrl)
	utilSystemAPI = systemAPIMock

	fileName := testGuiDIR + "/distractions.json"
	inputError := errors.New("some error")
	systemAPIMock.EXPECT().OSIsNotExist(fileName).Times(1).Return(false)
	systemAPIMock.EXPECT().OSReadFile(fileName).Times(1).Return(nil, inputError)

	res, err := distractionService.FetchDistractions()

	var expected *[]presenter.Distraction

	assert.Equal(t, expected, res)
	assert.Equal(t, "could not read distraction file ../../../slt_libs/mocks/data/gui/distractions.json with error: some error", err.Error())
}

func TestFetchDistractionsErrorUnmarshal(t *testing.T) {
	distractionService := NewService()
	guiDIR = testGuiDIR

	ctrl := gomock.NewController(t)
	systemAPIMock := mock_util.NewMockSystemAPI(ctrl)
	utilSystemAPI = systemAPIMock

	fileName := testGuiDIR + "/distractions.json"

	systemAPIMock.EXPECT().OSIsNotExist(fileName).Times(1).Return(false)
	systemAPIMock.EXPECT().OSReadFile(fileName).Times(1).Return([]byte("invalid struct"), nil)

	res, err := distractionService.FetchDistractions()

	var expected *[]presenter.Distraction

	assert.Equal(t, expected, res)
	assert.Equal(t, "could not unmarshal distractions with error: invalid character 'i' looking for beginning of value", err.Error())
}
