/*******************************************************************************
 * @file
 * @brief Tests execution and progress reporting of web-requested package removals.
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
	mockWebutil "slt/slt_libs/mocks/web_server/webutil"
	"slt/slt_web_server/entities"
	"sync"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestUninstall(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["refs"] = []string{"sdm/0.99.33"}
	argsMap["force"] = true
	argsMap[metadata.ArgSkipRunningCheck] = true

	expected := "Uninstalled something"

	wg := sync.WaitGroup{}
	wg.Add(1)
	mockCoreAPI.EXPECT().Uninstall(argsMap).Times(1).Return(expected, nil).Do(func(arg0 interface{}) {
		defer wg.Done()
	})
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	err := installService.Uninstall(clientId, "operationId", &[]entities.Pkg{{Id: "sdm", Version: "0.99.33", Label: "Simplicity Device Manager", Description: "", Icon: "", PackageType: "Other"}})
	wg.Wait()

	assert.Nil(t, err)
}

func TestUninstallError(t *testing.T) {
	installService := NewService()

	err := installService.Uninstall("clientId", "operationId", &[]entities.Pkg{})

	assert.Equal(t, "package list cannot be empty when uninstalling", err.Error())
}

func TestDoUninstall(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true
	argsMap[metadata.ArgSkipRunningCheck] = true

	expected := "Uninstalled something"
	mockCoreAPI.EXPECT().Uninstall(argsMap).Times(1).Return(expected, nil)
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoUninstall(clientId, "operationId", argsMap)

	assert.Equal(t, expected, res)
	assert.Nil(t, err)
	assert.Equal(t, len(coreApiInstances), 0)
}

func TestDoUninstallProgressInfoError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true

	expected := ""
	inputerr := errors.New("some line consumer error")
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(nil, inputerr)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoUninstall(clientId, "operationId", argsMap)

	assert.Equal(t, "could not set progress info for uninstall with error: some line consumer error", err.Error())
	assert.Equal(t, expected, res)
}

func TestDoUinstallCoreError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true

	expected := ""
	inputerr := errors.New("some uninstall error")
	clientId := "clientId"
	mockCoreAPI.EXPECT().Uninstall(argsMap).Times(1).Return(expected, inputerr)
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoUninstall(clientId, "operationId", argsMap)

	assert.Equal(t, "uninstall failed with error: some uninstall error", err.Error())
	assert.Equal(t, expected, res)
}
