//go:build darwin


/*******************************************************************************
 * @file
 * @brief Tests discovery of launch items in macOS application bundle resources.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

package apack

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	mock_util "slt/slt_libs/mocks/util"
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
)

func TestListLaunchItemsMacOSBundleContentsResources(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	res := filepath.Join(root, "Contents", "Resources")
	assert.NoError(t, os.MkdirAll(res, 0o755))
	writeMinimalLaunchApack(t, filepath.Join(res, "apack.json"), "in-bundle", "x")

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "app", Version: "1"}, Path: root},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, "in-bundle", items[0].LaunchId)
	assert.Equal(t, "app", items[0].PackageId)
}

func TestListLaunchItemsMacOSBundleSkipsFilePaths(t *testing.T) {
	ctrl := gomock.NewController(t)
	utilMock := mock_util.NewMockUtilAPI(ctrl)
	root := slttestlib.TempDir(t)
	filePath := filepath.Join(root, "firmware.emz")
	assert.NoError(t, os.WriteFile(filePath, []byte("firmware"), 0o644))

	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "firmware", Version: "1"}, Path: filePath},
	}, nil)

	api := NewApackAPIExt(NewCmdUtilAPI(), utilMock, util.NewWingGoAPI(), util.NewSystemAPI())
	items, err := api.ListLaunchItems()
	assert.NoError(t, err)
	assert.Empty(t, items)
}
