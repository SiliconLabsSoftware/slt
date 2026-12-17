/*******************************************************************************
 * @file
 * @brief Tests import and export of installation recipes for web clients.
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
	"slt/slt_web_server/api/presenter"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestImportRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	content := "[dependency]\n  doxygen = [{ version = \"1.9.4\" }]\n  suds-cli = [{ version = \"1.7.0\" }]\n"

	mockCoreAPI.EXPECT().ReadRecipeContent([]byte(content)).Times(1).Return(coreAPI.ReadRecipeContent([]byte(content)))

	listtxt, _ := utilSystemAPI.OSReadFile("../../../slt_libs/mocks/data/web_server/list.txt")
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(string(listtxt), nil)

	coreAPI = mockCoreAPI

	fetched, err := installService.ImportRecipe([]byte(content))
	expected := &[]presenter.Pkg{presenter.Pkg{Id: "sdm", Version: "0.99.33", Label: "Simplicity Device Manager", Description: "", Icon: "", PackageType: "Other", InstallerType: "archive", Installations: []string(nil), Dependencies: []presenter.Pkg{presenter.Pkg{Id: "sdm-cli", Version: "0.99.33", Label: "", Description: "", Icon: "", PackageType: "", InstallerType: "", Installations: []string(nil), Dependencies: []presenter.Pkg(nil)}}}, presenter.Pkg{Id: "v6-full", Version: "0.0.1", Label: "Studio V6 Full", Description: "", Icon: "", PackageType: "studio", InstallerType: "archive", Installations: []string(nil), Dependencies: []presenter.Pkg(nil)}}

	assert.Equal(t, expected, fetched)
	assert.Nil(t, err)
}

func TestImportRecipeReadRecipeContentError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	content := "[dependency]\n  doxygen = [{ version = \"1.9.4\" }]\n  suds-cli = [{ version = \"1.7.0\" }]\n"

	inputerr := errors.New("some recipe error")
	mockCoreAPI.EXPECT().ReadRecipeContent([]byte(content)).Times(1).Return(nil, inputerr)

	mockCoreAPI.EXPECT().List(gomock.Any()).Times(0)

	coreAPI = mockCoreAPI

	res, err := installService.ImportRecipe([]byte(content))

	var pkgs *[]presenter.Pkg
	assert.Equal(t, "could not read import recipe content with error: some recipe error", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestExportRecipe(t *testing.T) {
	installService := NewService()
	recipeInput := &[]metadata.RecipePackage{{Id: "doxygen", Version: "1.9.4", PackageType: "software", InstallerType: "conan"}, {Id: "suds-cli", Version: "1.7.0", PackageType: "software", InstallerType: "conan"}}

	fetched, err := installService.ExportRecipe(recipeInput)

	expected := "\n[dependency]\n  doxygen = [{ installer = \"conan\", type = \"software\", version = \"1.9.4\" }]\n  suds-cli = [{ installer = \"conan\", type = \"software\", version = \"1.7.0\" }]\n"

	assert.Nil(t, err)
	assert.Equal(t, expected, string(fetched))
}
