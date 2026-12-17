/*******************************************************************************
 * @file
 * @brief Tests retrieval and decoding of launchable items for web clients.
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

package install

import (
	"encoding/json"
	"errors"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestGetLaunchItems(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	items := []metadata.LaunchListItem{
		{LaunchId: "simplicity-studio", PackageId: "v6-base", PackageVersion: "6.1.5-244", Label: "Simplicity Studio 6"},
		{LaunchId: "commander-ui", PackageId: "commander", PackageVersion: "1.23.1", Label: "Commander"},
	}
	data, _ := json.Marshal(items)

	mockCoreAPI.EXPECT().Launch(commands.Args{"list": true, metadata.ArgJsonOutput: true}).Times(1).Return(string(data), nil)

	coreAPI = mockCoreAPI

	res, err := installService.GetLaunchItems()

	assert.Nil(t, err)
	assert.Len(t, res, 2)
	assert.Equal(t, "simplicity-studio", res[0].LaunchId)
	assert.Equal(t, "commander-ui", res[1].LaunchId)
}

func TestGetLaunchItemsLaunchError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().Launch(commands.Args{"list": true, metadata.ArgJsonOutput: true}).Times(1).Return("", errors.New("apack failed"))

	coreAPI = mockCoreAPI

	res, err := installService.GetLaunchItems()

	assert.Nil(t, res)
	assert.ErrorContains(t, err, "could not list launch items")
}

func TestGetLaunchItemsUnmarshalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().Launch(commands.Args{"list": true, metadata.ArgJsonOutput: true}).Times(1).Return("not-json", nil)

	coreAPI = mockCoreAPI

	res, err := installService.GetLaunchItems()

	assert.Nil(t, res)
	assert.ErrorContains(t, err, "could not unmarshal launch items")
}

func TestGetLaunchItemsEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().Launch(commands.Args{"list": true, metadata.ArgJsonOutput: true}).Times(1).Return("[]", nil)

	coreAPI = mockCoreAPI

	res, err := installService.GetLaunchItems()

	assert.Nil(t, err)
	assert.Empty(t, res)
}
