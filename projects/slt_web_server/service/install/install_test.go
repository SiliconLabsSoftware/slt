/*******************************************************************************
 * @file
 * @brief Tests orchestration of package installations requested by web clients.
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
	mockWebutil "slt/slt_libs/mocks/web_server/webutil"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/entities"
	"slt/slt_web_server/webutil"
	"sync"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestInstall(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true
	argsMap["refs"] = []string{"sdm/0.99.33"}
	argsMap[metadata.ArgCheckUpdates] = true

	expected := "Installed something"

	wg := sync.WaitGroup{}
	wg.Add(1)
	mockCoreAPI.EXPECT().Install(argsMap).Times(1).Return(expected, nil).Do(func(arg0 interface{}) {
		defer wg.Done()
	})
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	err := installService.Install(clientId, "operationId", &[]entities.Pkg{{Id: "sdm", Version: "0.99.33", Label: "Simplicity Device Manager", Description: "", Icon: "", PackageType: "Other"}})
	wg.Wait()

	assert.Nil(t, err)
}

func TestInstallError(t *testing.T) {
	installService := NewService()
	err := installService.Install("clientId", "operationId", &[]entities.Pkg{})

	assert.Equal(t, "package list cannot be empty when installing", err.Error())
}

func TestDoInstall(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true
	argsMap["refs"] = []string{"sdm/0.99.33"}
	argsMap[metadata.ArgCheckUpdates] = true

	expected := []presenter.Pkg{{Id: "sdm", Version: "0.99.33", Installations: []string{"/sdm"}, Installed: true}}
	input := &[]entities.Pkg{{Id: "sdm", Version: "0.99.33"}}

	coreResult, _ := json.Marshal([]presenter.Pkg{{Id: "sdm", Version: "0.99.33", Installations: []string{"/sdm"}}})
	mockCoreAPI.EXPECT().Install(argsMap).Times(1).Return(string(coreResult), nil)
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoInstall(clientId, "operationId", input)

	assert.Equal(t, expected, res)
	assert.Nil(t, err)
	assert.Equal(t, len(coreApiInstances), 0)
}

func TestDoInstallAggregatedResult(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	expected := []presenter.Pkg{{Id: "sdm", Version: "0.99.33"}, {Id: "sdm", Version: "0.100.33"}}
	input := &[]entities.Pkg{{Id: "sdm", Version: "0.99.33"}, {Id: "sdm", Version: "0.100.33"}}

	marshaledInput, _ := json.Marshal(input)
	mockCoreAPI.EXPECT().Install(commands.Args{
		"json":                   true,
		"noLock":                 true,
		"refs":                   []string{"sdm/0.99.33"},
		metadata.ArgCheckUpdates: true,
	}).Times(1).Return(string(marshaledInput), nil)
	mockCoreAPI.EXPECT().Install(commands.Args{
		"json":                   true,
		"noLock":                 true,
		"refs":                   []string{"sdm/0.100.33"},
		metadata.ArgCheckUpdates: true,
	}).Times(1).Return(string(marshaledInput), nil)
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoInstall(clientId, "operationId", input)

	assert.ElementsMatch(t, expected, res)
	assert.Nil(t, err)
	assert.Equal(t, len(coreApiInstances), 0)
}

func TestDoInstallProgressInfoError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true
	argsMap[metadata.ArgCheckUpdates] = true

	inputerr := errors.New("some line consumer error")
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(nil, inputerr)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoInstall(clientId, "operationId", &[]entities.Pkg{})

	assert.Equal(t, "installation failed with error: could not set progress info for install with error: some line consumer error", err.Error())
	assert.Nil(t, res)
}

func TestDoInstallCoreError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true
	argsMap["refs"] = []string{"sdm/0.99.33"}
	argsMap[metadata.ArgCheckUpdates] = true
	input := &[]entities.Pkg{{Id: "sdm", Version: "0.99.33"}}

	inputerr := errors.New("some install error")
	clientId := "clientId"
	mockCoreAPI.EXPECT().Install(argsMap).Times(1).Return("", inputerr)
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoInstall(clientId, "operationId", input)

	assert.Equal(t, "installation failed with error: some install error", err.Error())
	assert.Equal(t, []presenter.Pkg{}, res)
}

func TestDoInstallCoreErrorAggregated(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	input := &[]entities.Pkg{{Id: "sdm", Version: "0.99.33"}, {Id: "sdm", Version: "0.100.33"}}

	inputerr1 := errors.New("install error 1")
	inputerr2 := errors.New("install error 2")
	clientId := "clientId"
	mockCoreAPI.EXPECT().Install(commands.Args{
		"json":                   true,
		"noLock":                 true,
		"refs":                   []string{"sdm/0.99.33"},
		metadata.ArgCheckUpdates: true,
	}).Return("", inputerr1).Times(1)
	mockCoreAPI.EXPECT().Install(commands.Args{
		"json":                   true,
		"noLock":                 true,
		"refs":                   []string{"sdm/0.100.33"},
		metadata.ArgCheckUpdates: true,
	}).Return("", inputerr2).Times(1)
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoInstall(clientId, "operationId", input)

	assert.Equal(t, "installation failed with error: install error 1\ninstall error 2", err.Error())
	assert.Equal(t, []presenter.Pkg{}, res)
}

func TestNewServiceSetsSltVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
	}{
		{name: "propagates release version from webutil", version: "1.2.1-101"},
		{name: "propagates empty version from webutil", version: ""},
	}

	origNewCoreAPI := newCoreAPI
	defer func() {
		newCoreAPI = origNewCoreAPI
		webutil.SetSltVersion("")
	}()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

			webutil.SetSltVersion(tt.version)
			mockCoreAPI.EXPECT().SetSltVersion(tt.version).Times(1)

			newCoreAPI = func() commands.CoreAPI { return mockCoreAPI }
			NewService()
		})
	}
}
