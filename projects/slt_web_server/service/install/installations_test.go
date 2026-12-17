/*******************************************************************************
 * @file
 * @brief Tests forwarding installation catalog queries and changes to the core.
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
	"testing"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestInstallationServiceDelegatesToCore(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	originalCore := coreAPI
	t.Cleanup(func() { coreAPI = originalCore })
	coreAPI = mockCoreAPI
	service := &service{}

	result := metadata.InstallationList{Active: `C:\slt`, Installations: []metadata.InstallationInfo{{Path: `C:\slt`}}}
	mockCoreAPI.EXPECT().InstallationList().Return(result, nil)
	mockCoreAPI.EXPECT().InstallationSet(`D:\slt`, false).Return(result, nil)
	mockCoreAPI.EXPECT().InstallationSet(`D:\slt`, true).Return(result, nil)
	mockCoreAPI.EXPECT().InstallationCreate(`D:\slt`, false).Return(result, nil)
	mockCoreAPI.EXPECT().InstallationCreate(`D:\slt`, true).Return(result, nil)
	mockCoreAPI.EXPECT().InstallationDelete(`C:\old`, false).Return(result, nil)
	mockCoreAPI.EXPECT().InstallationDelete(`C:\old`, true).Return(result, nil)

	got, err := service.InstallationList()
	require.NoError(t, err)
	require.Equal(t, result, got)
	got, err = service.InstallationSet(`D:\slt`, false)
	require.NoError(t, err)
	require.Equal(t, result, got)
	got, err = service.InstallationSet(`D:\slt`, true)
	require.NoError(t, err)
	require.Equal(t, result, got)
	got, err = service.InstallationDelete(`C:\old`, false)
	require.NoError(t, err)
	require.Equal(t, result, got)
	got, err = service.InstallationCreate(`D:\slt`, false)
	require.NoError(t, err)
	require.Equal(t, result, got)
	got, err = service.InstallationCreate(`D:\slt`, true)
	require.NoError(t, err)
	require.Equal(t, result, got)
	got, err = service.InstallationDelete(`C:\old`, true)
	require.NoError(t, err)
	require.Equal(t, result, got)
}

var _ commands.CoreAPI = (*mockCore.MockCoreAPI)(nil)

func TestInstallationServiceDelegatesConfirmLocation(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	originalCore := coreAPI
	t.Cleanup(func() { coreAPI = originalCore })
	coreAPI = mockCoreAPI
	service := &service{}

	result := metadata.InstallationList{
		Active:            `C:\slt`,
		Installations:     []metadata.InstallationInfo{{Path: `C:\slt`}},
		LocationConfirmed: true,
	}
	mockCoreAPI.EXPECT().InstallationConfirmLocation(`C:\slt`).Return(result, nil)
	mockCoreAPI.EXPECT().InstallationCreate(gomock.Any(), gomock.Any()).Times(0)
	mockCoreAPI.EXPECT().InstallationSet(gomock.Any(), gomock.Any()).Times(0)
	mockCoreAPI.EXPECT().InstallationDelete(gomock.Any(), gomock.Any()).Times(0)

	got, err := service.InstallationConfirmLocation(`C:\slt`)
	require.NoError(t, err)
	require.Equal(t, result, got)
}
