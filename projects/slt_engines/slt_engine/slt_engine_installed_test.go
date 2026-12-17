/*******************************************************************************
 * @file
 * @brief Tests enumeration and latest-version selection of locally installed archive packages.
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

//Package sltengine unit tests
package sltengine

import (
	"errors"
	"testing"

	"slt/slt_core/metadata"
	mockUtil "slt/slt_libs/mocks/util"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSltEngineGetInstalledPackages(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "slc-cli", Version: "6.0.20", InstallerType: metadata.ArchiveEngine}, Path: "/a"},
		{Package: metadata.Package{Id: "slc-cli", Version: "6.0.23", InstallerType: metadata.ArchiveEngine}, Path: "/b"},
		{Package: metadata.Package{Id: "sdm", Version: "0.99.10", InstallerType: metadata.ArchiveEngine}, Path: "/c"},
		{Package: metadata.Package{Id: "platform", Version: "1.0.0", InstallerType: "conan"}, Path: "/d"},
		{Package: metadata.Package{Id: "sys", Version: "1.0.0", InstallerType: metadata.ArchiveEngine, PackageType: metadata.PackageTypeSystem}, Path: "/e"},
	}, nil)

	engine := NewSltEngineExt(utilMock, nil, nil)
	pkgs, err := engine.GetInstalledPackages()
	require.NoError(t, err)
	require.Len(t, pkgs, 2)

	byID := map[string]metadata.LocalPackage{}
	for _, pkg := range pkgs {
		byID[pkg.Id] = pkg
	}
	assert.Equal(t, "6.0.23", byID["slc-cli"].Version)
	assert.Equal(t, "/b", byID["slc-cli"].Path)
	assert.Equal(t, "0.99.10", byID["sdm"].Version)
	assert.NotContains(t, byID, "platform")
	assert.NotContains(t, byID, "sys")
}

func TestSltEngineGetInstalledPackagesReadLocalsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Return(nil, errors.New("read locals failed"))

	engine := NewSltEngineExt(utilMock, nil, nil)
	pkgs, err := engine.GetInstalledPackages()
	assert.Nil(t, pkgs)
	assert.ErrorContains(t, err, "read locals failed")
}

func TestSltEngineGetInstalledPackagesEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilMock := mockUtil.NewMockUtilAPI(ctrl)
	utilMock.EXPECT().ReadLocals().Return([]metadata.LocalPackage{}, nil)

	engine := NewSltEngineExt(utilMock, nil, nil)
	pkgs, err := engine.GetInstalledPackages()
	require.NoError(t, err)
	assert.Empty(t, pkgs)
}

func TestLatestLocalPackagesPerIDInvalidVersion(t *testing.T) {
	_, err := latestLocalPackagesPerID([]metadata.LocalPackage{
		{Package: metadata.Package{Id: "pkg", Version: "not-a-version", InstallerType: metadata.ArchiveEngine}},
		{Package: metadata.Package{Id: "pkg", Version: "1.0.0", InstallerType: metadata.ArchiveEngine}},
	})
	assert.Error(t, err)
}
