/*******************************************************************************
 * @file
 * @brief Tests launch of installed applications from a web request.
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
	mockCore "slt/slt_libs/mocks/core"
	"slt/slt_web_server/api/presenter"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestLaunch(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	launchable := presenter.Launchable{
		LaunchId:  "launchId",
		PackageId: "packageId",
	}

	var argsMap = commands.Args{}
	argsMap["launchId"] = launchable.LaunchId
	argsMap["packageId"] = launchable.PackageId

	mockCoreAPI.EXPECT().Launch(argsMap).Times(1).Return("24224", nil)

	coreAPI = mockCoreAPI

	err := installService.Launch(launchable)

	assert.Nil(t, err)
}

func TestLaunchError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	launchable := presenter.Launchable{
		LaunchId:  "launchId",
		PackageId: "packageId",
	}

	var argsMap = commands.Args{}
	argsMap["launchId"] = launchable.LaunchId
	argsMap["packageId"] = launchable.PackageId

	mockCoreAPI.EXPECT().Launch(argsMap).Times(1).Return("", errors.New("some error"))

	coreAPI = mockCoreAPI

	err := installService.Launch(launchable)

	assert.Equal(t, "could not launch with error: some error", err.Error())
}
