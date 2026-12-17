/*******************************************************************************
 * @file
 * @brief Tests synchronization of registered tools from a web request.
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
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestSyncTool(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	tool := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "id",
			Version:       "version",
			InstallerType: metadata.ArchiveEngine,
			Label:         "label",
			PackageType:   metadata.PackageTypeTools,
			Description:   "description",
		},
		Path:      "somepath",
		Overwrite: false,
	}}

	mockCoreAPI.EXPECT().SyncTools(tool, nil).Times(1).Return(nil, nil)

	coreAPI = mockCoreAPI

	err := installService.SyncTool(&tool[0])

	assert.Nil(t, err)
}

func TestSyncToolError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	tool := []metadata.LocalPackage{{
		Package: metadata.Package{
			Id:            "someid",
			Version:       "version",
			InstallerType: metadata.ArchiveEngine,
			Label:         "label",
			PackageType:   metadata.PackageTypeTools,
			Description:   "description",
		},
		Path:      "somepath",
		Overwrite: false,
	}}

	mockCoreAPI.EXPECT().SyncTools(tool, nil).Times(1).Return(nil, errors.New("some error"))

	coreAPI = mockCoreAPI

	err := installService.SyncTool(&tool[0])

	assert.Equal(t, "could not sync someid to tools.json with error: some error", err.Error())
}
