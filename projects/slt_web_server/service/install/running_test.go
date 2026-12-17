/*******************************************************************************
 * @file
 * @brief Tests querying and stopping running package processes from the web service.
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
	"errors"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	"slt/slt_web_server/entities"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	ref1 := "id1/20.2.1"
	var argsMap = commands.Args{}
	argsMap["refs"] = []string{ref1}
	argsMap["json"] = true

	input := &[]entities.Pkg{
		entities.Pkg{
			Id:            "id1",
			Version:       "20.2.1",
			InstallerType: metadata.ArchiveEngine,
			Label:         "label",
			PackageType:   metadata.PackageTypeTools,
			Description:   "description",
		}}

	output := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Path: "somepath"}},
	}
	mockCoreAPI.EXPECT().Running(argsMap).Times(1).Return(output, nil)

	coreAPI = mockCoreAPI

	res, err := installService.Running(input)

	assert.Nil(t, err)
	assert.Equal(t, "somepath", (*res)[0].Path)
}
func TestRunningAll(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	var refs []string
	var argsMap = commands.Args{}
	argsMap["refs"] = refs
	argsMap["json"] = true

	input := &[]entities.Pkg{}

	output := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Path: "somepath"}},
	}
	mockCoreAPI.EXPECT().Running(argsMap).Times(1).Return(output, nil)

	coreAPI = mockCoreAPI

	res, err := installService.Running(input)

	assert.Nil(t, err)
	assert.Equal(t, "somepath", (*res)[0].Path)
}

func TestRunningError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	var refs []string
	var argsMap = commands.Args{}
	argsMap["refs"] = refs
	argsMap["json"] = true

	input := &[]entities.Pkg{}

	output := []metadata.RunningPackage{
		{LocalPackage: metadata.LocalPackage{Path: "somepath"}},
	}
	mockCoreAPI.EXPECT().Running(argsMap).Times(1).Return(output, errors.New("some error"))

	coreAPI = mockCoreAPI

	res, err := installService.Running(input)

	assert.NotNil(t, err)
	assert.Equal(t, "somepath", (*res)[0].Path)
}

func TestStopRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	argsMap := commands.Args{
		"refs": []string{"id1/20.2.1"},
		"json": true,
	}
	input := &[]entities.Pkg{
		{Id: "id1", Version: "20.2.1"},
	}
	mockCoreAPI.EXPECT().StopRunning(argsMap).Times(1).Return(nil)

	coreAPI = mockCoreAPI

	err := installService.StopRunning(input)
	assert.Nil(t, err)
}

func TestStopRunningMultiplePkgs(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	argsMap := commands.Args{
		"refs": []string{"pkgA/1.0.0", "pkgB/2.0.0"},
		"json": true,
	}
	input := &[]entities.Pkg{
		{Id: "pkgA", Version: "1.0.0"},
		{Id: "pkgB", Version: "2.0.0"},
	}
	mockCoreAPI.EXPECT().StopRunning(argsMap).Times(1).Return(nil)

	coreAPI = mockCoreAPI

	err := installService.StopRunning(input)
	assert.Nil(t, err)
}

func TestStopRunningError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	argsMap := commands.Args{
		"refs": []string{"id1/1.0.0"},
		"json": true,
	}
	input := &[]entities.Pkg{
		{Id: "id1", Version: "1.0.0"},
	}
	coreErr := errors.New("terminate failed")
	mockCoreAPI.EXPECT().StopRunning(argsMap).Times(1).Return(coreErr)

	coreAPI = mockCoreAPI

	err := installService.StopRunning(input)
	assert.Error(t, err)
	assert.Equal(t, coreErr, err)
}
