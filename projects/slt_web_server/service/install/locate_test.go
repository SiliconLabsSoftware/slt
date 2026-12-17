/*******************************************************************************
 * @file
 * @brief Tests lookup of package and SDK installation paths for web clients.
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
	"slt/slt_web_server/api/presenter"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestLocate(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	id := "id"
	var argsMap = commands.Args{}
	argsMap["ids"] = []string{id}
	argsMap["json"] = true

	tools := &[]presenter.Pkg{
		{
			Id:            "id",
			Version:       "version",
			InstallerType: metadata.ArchiveEngine,
			Label:         "label",
			PackageType:   metadata.PackageTypeTools,
			Description:   "description",
			Path:          "somepath",
		}}
	inp, _ := json.Marshal(tools)

	mockCoreAPI.EXPECT().Locate(argsMap).Times(1).Return(string(inp), nil)

	coreAPI = mockCoreAPI

	res, err := installService.Locate(id)

	assert.Nil(t, err)
	expected := &[]presenter.Pkg{
		{
			Id:            "id",
			Version:       "version",
			InstallerType: metadata.ArchiveEngine,
			Label:         "label",
			PackageType:   metadata.PackageTypeTools,
			Description:   "description",
			Path:          "somepath",
			Installed:     true,
		},
	}
	assert.Equal(t, expected, res)
}

func TestLocateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	id := "id"
	var argsMap = commands.Args{}
	argsMap["ids"] = []string{id}
	argsMap["json"] = true

	mockCoreAPI.EXPECT().Locate(argsMap).Times(1).Return("", errors.New("some error"))

	coreAPI = mockCoreAPI

	res, err := installService.Locate(id)

	assert.Nil(t, res)
	assert.Equal(t, "could not locate tool with error: some error", err.Error())
}

func TestLocateNoResultsFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	id := "id"
	var argsMap = commands.Args{}
	argsMap["ids"] = []string{id}
	argsMap["json"] = true

	mockCoreAPI.EXPECT().Locate(argsMap).Times(1).Return("", errors.New("no results found"))

	coreAPI = mockCoreAPI

	res, err := installService.Locate(id)

	assert.Nil(t, err)
	assert.Equal(t, &[]presenter.Pkg{}, res)
}

func TestLocateUnmarshalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	id := "id"
	var argsMap = commands.Args{}
	argsMap["ids"] = []string{id}
	argsMap["json"] = true

	mockCoreAPI.EXPECT().Locate(argsMap).Times(1).Return("invalid data", nil)

	coreAPI = mockCoreAPI

	res, err := installService.Locate(id)

	assert.Nil(t, res)
	assert.Equal(t, "could not unmarshal LocalPackage with error: invalid character 'i' looking for beginning of value", err.Error())
}

func TestLocateSiSDK(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	expectedCore := []metadata.SiSDK{
		{
			Id:    "12.0",
			Label: "Simplicity SDK",
			Extensions: []metadata.SDKPackage{
				{Id: "sdk-ext", Version: "1.0.0", Dependencies: []metadata.SDKPackage{}, Path: "/sdk-ext"},
			},
		},
	}
	expected := []presenter.SiSDK{
		{
			Id:    "12.0",
			Label: "Simplicity SDK",
			Extensions: []presenter.Pkg{
				{Id: "sdk-ext", Version: "1.0.0", Dependencies: []presenter.Pkg{}, Path: "/sdk-ext", Installed: true},
			},
		},
	}
	mockCoreAPI.EXPECT().SyncSDKs(gomock.Nil(), commands.SimplicitySDKRootID).Times(1).Return(expectedCore, nil)

	coreAPI = mockCoreAPI

	res, err := installService.LocateSiSDK()

	assert.Nil(t, err)
	assert.Equal(t, &expected, res)
}

func TestLocateSiSDKError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().SyncSDKs(gomock.Nil(), commands.SimplicitySDKRootID).Times(1).Return(nil, errors.New("some error"))

	coreAPI = mockCoreAPI

	res, err := installService.LocateSiSDK()

	assert.Nil(t, res)
	assert.Equal(t, "some error", err.Error())
}
