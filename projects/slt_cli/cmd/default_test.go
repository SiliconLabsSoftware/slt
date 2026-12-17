/*******************************************************************************
 * @file
 * @brief Tests display of effective SLT configuration defaults.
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

package cmd

import (
	"errors"
	"testing"

	"slt/slt_libs/assets"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestDefaultCmdPrintsAssetsManifest(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	const manifestURL = "https://updates.silabs.com/studio/v6/updates/update_site/manifest.zip"

	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)
	utilAPIMock.EXPECT().GetConfigVal(assets.AssetTypeManifest).Times(1).Return(manifestURL, nil)
	prevUtilAPI := utilAPI
	utilAPI = utilAPIMock
	defer func() { utilAPI = prevUtilAPI }()

	rootCmd.SetArgs([]string{"default"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Empty(t, stderr)
	assert.Equal(t, manifestURL+"\n", stdout)
}

func TestDefaultCmdConfigError(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)
	utilAPIMock.EXPECT().GetConfigVal(assets.AssetTypeManifest).Times(1).Return("", errors.New("config file is missed or corrupted"))
	prevUtilAPI := utilAPI
	utilAPI = utilAPIMock
	defer func() { utilAPI = prevUtilAPI }()

	rootCmd.SetArgs([]string{"default"})

	_, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Contains(t, string(stderr), "config file is missed or corrupted")
}

func TestDefaultCmdPrintsAllSettings(t *testing.T) {
	clearAllCommandLine()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	settings := map[string]string{
		"assetsManifest": "https://updates.silabs.com/studio/v6/updates/update_site/manifest.zip",
		"engines":        "archive conan",
		"logging":        "true",
	}

	utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)
	utilAPIMock.EXPECT().GetSettings().Times(1).Return(settings)
	prevUtilAPI := utilAPI
	utilAPI = utilAPIMock
	defer func() { utilAPI = prevUtilAPI }()

	rootCmd.SetArgs([]string{"default", "--all"})

	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})

	assert.Empty(t, stderr)
	assert.Equal(t, "assetsManifest: https://updates.silabs.com/studio/v6/updates/update_site/manifest.zip\n"+
		"engines: archive conan\n"+
		"logging: true\n", stdout)
}
