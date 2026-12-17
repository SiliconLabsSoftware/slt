/*******************************************************************************
 * @file
 * @brief Tests discovery and execution of package updates requested by web clients.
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
	mockUtil "slt/slt_libs/mocks/util"
	mockWebutil "slt/slt_libs/mocks/web_server/webutil"
	"slt/slt_web_server/entities"
	"sync"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestFetchUpdates(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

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
	expected := &[]metadata.UpdatePkg{{OriginalPkg: original, UpdatedPkg: updated}}

	var argsMap = commands.Args{}
	argsMap["list"] = true

	mockCoreAPI.EXPECT().Update(argsMap).Times(1).Return(*expected, nil)
	coreAPI = mockCoreAPI

	res, err := installService.FetchUpdates()

	assert.Equal(t, expected, res)
	assert.Nil(t, err)
}

func TestFetchUpdatesError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["list"] = true

	inputerr := errors.New("some error")
	mockCoreAPI.EXPECT().Update(argsMap).Times(1).Return(nil, inputerr)
	coreAPI = mockCoreAPI

	res, err := installService.FetchUpdates()

	assert.Equal(t, (*[]metadata.UpdatePkg)(nil), res)
	assert.Equal(t, "could not get updates with error: some error", err.Error())
}

func TestUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["ids"] = []string{"sdm"}
	argsMap[metadata.ArgSkipRunningCheck] = true
	var expected = []metadata.UpdatePkg{
		{
			UpdatedPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "sdm",
					Version: "0.99.34",
					Label:   "Simplicity Device Manager",
				},
				Path: "test-path",
			},
		},
	}
	wg := sync.WaitGroup{}
	wg.Add(1)
	mockCoreAPI.EXPECT().Update(argsMap).Times(1).Return(expected, nil).Do(func(arg0 interface{}) {
		defer wg.Done()
	})
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	err := installService.Update(clientId, "operationId", &[]entities.Pkg{{Id: "sdm", Version: "0.99.34", Label: "Simplicity Device Manager"}})
	wg.Wait()

	assert.Nil(t, err)
}

func TestUpdateError(t *testing.T) {
	installService := NewService()

	err := installService.Update("clientId", "operationId", &[]entities.Pkg{})

	assert.Equal(t, "package list cannot be empty when updating", err.Error())
}

func TestDoUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["noLock"] = true

	var expected = []metadata.UpdatePkg{
		{
			UpdatedPkg: &metadata.LocalPackage{
				Package: metadata.Package{
					Id:      "sdm",
					Version: "0.99.34",
					Label:   "Simplicity Device Manager",
				},
				Path: "test-path",
			},
		},
	}
	mockCoreAPI.EXPECT().Update(argsMap).Times(1).Return(expected, nil)
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoUpdate(clientId, "operationId", argsMap)

	assert.Equal(t, &expected, res)
	assert.Nil(t, err)
	assert.Equal(t, len(coreApiInstances), 0)
}

func TestDoUpdateProgressInfoError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true

	var expected []metadata.UpdatePkg = nil

	inputerr := errors.New("some progress status error")
	clientId := "clientId"
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(nil, inputerr)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoUpdate(clientId, "operationId", argsMap)

	assert.Equal(t, "could not set progress info for update with error: some progress status error", err.Error())
	assert.Equal(t, &expected, res)
}

func TestDoUpdateCoreError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["noLock"] = true

	var expected []metadata.UpdatePkg = nil
	inputerr := errors.New("some update error")
	clientId := "clientId"
	mockCoreAPI.EXPECT().Update(argsMap).Times(1).Return(expected, inputerr)
	mockWebUtilAPI.EXPECT().GetCoreInstance(clientId, gomock.Any()).Times(1).Return(mockCoreAPI, nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.DoUpdate(clientId, "operationId", argsMap)

	assert.Equal(t, "update failed with error: some update error", err.Error())
	assert.Equal(t, &expected, res)
}

func TestSimplicityInstallerUpdates(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	updateSite := "https://artifactory.silabs.net/artifactory/studio-generic-development/updates"
	resource := "latest.yml"
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("simplicityInstallerUpdates").Times(1).Return(updateSite, nil)

	utilAPI = mockUtilAPI
	res, err := installService.SimplicityInstallerUpdates(resource)

	assert.Nil(t, err)
	assert.Equal(t, updateSite+"/"+resource, res)
}

func TestSimplicityInstallerUpdatesNoResource(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	updateSite := "https://artifactory.silabs.net/artifactory/studio-generic-development/updates"
	resource := ""
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("simplicityInstallerUpdates").Times(1).Return(updateSite, nil)

	utilAPI = mockUtilAPI
	res, err := installService.SimplicityInstallerUpdates(resource)

	assert.Nil(t, err)
	assert.Equal(t, updateSite, res)
}

func TestSimplicityInstallerUpdatesTrim(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	updateSite := "https://artifactory.silabs.net/artifactory/studio-generic-development/updates"
	resource := "latest.yml"
	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
	mockUtilAPI.EXPECT().GetConfigVal("simplicityInstallerUpdates").Times(1).Return(updateSite+"/", nil)

	utilAPI = mockUtilAPI
	res, err := installService.SimplicityInstallerUpdates("/" + resource)

	assert.Nil(t, err)
	assert.Equal(t, updateSite+"/"+resource, res)
}

func TestSimplicityInstallerUpdatesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)

	inputerr := errors.New("some getconfigerror error")
	mockUtilAPI.EXPECT().GetConfigVal("simplicityInstallerUpdates").Times(1).Return("", inputerr)

	utilAPI = mockUtilAPI

	res, err := installService.SimplicityInstallerUpdates("")
	assert.Equal(t, "", res)
	assert.Equal(t, "could not get Simplicity Installer update site with error:: some getconfigerror error", err.Error())

}
