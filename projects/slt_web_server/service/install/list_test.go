/*******************************************************************************
 * @file
 * @brief Tests package, recipe, and SDK listings for the web API.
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
	"path/filepath"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mock_util "slt/slt_libs/mocks/util"
	mockWebutil "slt/slt_libs/mocks/web_server/webutil"
	"slt/slt_web_server/api/presenter"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

var testGuiDIR = filepath.Join("..", "..", "..", "slt_libs", "mocks", "data", "gui")
var testRecipeFile = filepath.Join(testGuiDIR, "recipes", "full-install.slt")

func TestList(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	input := "[\"sdm\",\"v6-full\"]"
	var pkgids []string
	json.Unmarshal([]byte(input), &pkgids)

	mock1 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(input, nil)

	listtxt, _ := utilSystemAPI.OSReadFile("../../../slt_libs/mocks/data/web_server/list.txt")
	mock2 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(string(listtxt), nil)

	gomock.InOrder(
		mock1,
		mock2,
	)

	coreAPI = mockCoreAPI
	fetched, err := installService.List()
	expected := &[]presenter.Pkg{presenter.Pkg{Id: "sdm", Version: "0.99.33", Label: "Simplicity Device Manager", Description: "", Icon: "", PackageType: "Other", InstallerType: "archive", Installations: []string(nil), Dependencies: []presenter.Pkg{presenter.Pkg{Id: "sdm-cli", Version: "0.99.33", Label: "", Description: "", Icon: "", PackageType: "", InstallerType: "", Installations: []string(nil), Dependencies: []presenter.Pkg(nil)}}}, presenter.Pkg{Id: "v6-full", Version: "0.0.1", Label: "Studio V6 Full", Description: "", Icon: "", PackageType: "studio", InstallerType: "archive", Installations: []string(nil), Dependencies: []presenter.Pkg(nil)}}

	assert.Equal(t, expected, fetched)
	assert.Nil(t, err)
}

func TestListErrorFirst(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	inputerr := errors.New("some core error first")
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return("", inputerr)

	coreAPI = mockCoreAPI

	res, err := installService.List()

	var pkgs *[]presenter.Pkg

	assert.Equal(t, "could not list with error: some core error first", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestListUnmarshalErrorFirst(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return("invalid data first", nil)

	coreAPI = mockCoreAPI

	res, err := installService.List()

	var pkgs *[]presenter.Pkg

	assert.Equal(t, "could not unmarshal with error: invalid character 'i' looking for beginning of value", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestListErrorSecond(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	input := "[\"sdm\",\"v6-full\"]"
	var pkgids []string
	json.Unmarshal([]byte(input), &pkgids)

	mock1 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(input, nil)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["packageIds"] = false
	argsMap["ids"] = pkgids

	inputerr := errors.New("some core error second")
	mock2 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return("", inputerr)

	gomock.InOrder(
		mock1,
		mock2,
	)

	coreAPI = mockCoreAPI
	res, err := installService.List()

	var pkgs *[]presenter.Pkg

	assert.Equal(t, "could not list with error: some core error second", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestListUnmarshalErrorSecond(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	input := "[\"sdm\",\"v6-full\"]"
	var pkgids []string
	json.Unmarshal([]byte(input), &pkgids)

	mock1 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(input, nil)

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["packageIds"] = false
	argsMap["ids"] = pkgids

	mock2 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return("invalid data second", nil)

	gomock.InOrder(
		mock1,
		mock2,
	)

	coreAPI = mockCoreAPI
	res, err := installService.List()

	var pkgs *[]presenter.Pkg

	assert.Equal(t, "could not unmarshal with error: invalid character 'i' looking for beginning of value", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestListSiSDK(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	input := `["simplicity-sdk","aiml"]`
	var pkgids []string
	json.Unmarshal([]byte(input), &pkgids)

	sdkPkg := presenter.Pkg{
		Id:             "simplicity-sdk",
		Version:        "2024.12.1",
		Label:          "Simplicity SDK",
		PackageType:    metadata.PackageTypeSdk,
		SltPropertyMap: map[string]string{metadata.SDKLtsTagKey: "2024.12.1"},
		Dependencies:   []presenter.Pkg{},
		Path:           "/sdk",
	}
	extPkg := presenter.Pkg{
		Id:               "aiml",
		Version:          "2.0.0",
		Label:            "AI/ML",
		PackageType:      "Other",
		SltPropertyMap:   map[string]string{metadata.SDKLtsTagsKey: "['2024.12.1']"},
		Dependencies:     []presenter.Pkg{},
		Path:             "/aiml",
		RestrictedType:   "advertised-restricted",
		ContactUrl:       "https://example.com/sales",
		RestrictedAction: "login",
	}
	pkgsJSON, err := json.Marshal([]presenter.Pkg{sdkPkg, extPkg})
	assert.NoError(t, err)

	expectedSDKPkg := sdkPkg
	expectedSDKPkg.Installed = true
	expectedExtPkg := extPkg
	expectedExtPkg.Installed = true
	expected := []presenter.SiSDK{
		{
			Id:          "2024.12.1",
			Label:       "Simplicity SDK 2024.12.1",
			Description: "Silicon Labs Simplicity SDK 2024.12.1",
			Extensions:  []presenter.Pkg{expectedSDKPkg, expectedExtPkg},
		},
	}
	mock1 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(input, nil)

	mock2 := mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(string(pkgsJSON), nil)

	gomock.InOrder(
		mock1,
		mock2,
	)

	coreAPI = mockCoreAPI
	fetched, err := installService.ListSiSDK()

	assert.Equal(t, &expected, fetched)
	assert.Nil(t, err)
}

func TestListSiSDKError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	inputerr := errors.New("some core error")
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return("", inputerr)

	coreAPI = mockCoreAPI

	res, err := installService.ListSiSDK()

	var pkgs *[]presenter.SiSDK

	assert.Equal(t, "could not list with error: some core error", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestListRecipe(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)

	mockCoreAPI.EXPECT().ReadRecipeFile(testRecipeFile).Times(1).Return(coreAPI.ReadRecipeFile(testRecipeFile))

	listtxt, _ := utilSystemAPI.OSReadFile("../../../slt_libs/mocks/data/web_server/list.txt")
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(string(listtxt), nil)

	coreAPI = mockCoreAPI
	webUtilAPI = mockWebUtilAPI

	fetched, err := installService.ListRecipe("full-install.slt")
	expected := &[]presenter.Pkg{presenter.Pkg{Id: "sdm", Version: "0.99.33", Label: "Simplicity Device Manager", Description: "", Icon: "", PackageType: "Other", InstallerType: "archive", Installations: []string(nil), Dependencies: []presenter.Pkg{presenter.Pkg{Id: "sdm-cli", Version: "0.99.33", Label: "", Description: "", Icon: "", PackageType: "", InstallerType: "", Installations: []string(nil), Dependencies: []presenter.Pkg(nil)}}}, presenter.Pkg{Id: "v6-full", Version: "0.0.1", Label: "Studio V6 Full", Description: "", Icon: "", PackageType: "studio", InstallerType: "archive", Installations: []string(nil), Dependencies: []presenter.Pkg(nil)}}

	assert.Equal(t, expected, fetched)
	assert.Nil(t, err)
}

func TestListRecipeGetGuiDirError(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	inputerr := errors.New("some gui dir error")
	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return("", inputerr)

	webUtilAPI = mockWebUtilAPI

	res, err := installService.ListRecipe("full-install.slt")

	var pkgs *[]presenter.Pkg
	assert.Equal(t, inputerr, err)
	assert.Equal(t, pkgs, res)
}

func TestListRecipeReadRecipeError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)

	inputerr := errors.New("some recipe error")
	mockCoreAPI.EXPECT().ReadRecipeFile(testRecipeFile).Times(1).Return(nil, inputerr)

	mockCoreAPI.EXPECT().List(gomock.Any()).Times(0)

	coreAPI = mockCoreAPI
	webUtilAPI = mockWebUtilAPI

	res, err := installService.ListRecipe("full-install.slt")

	var pkgs *[]presenter.Pkg
	assert.Equal(t, "could not read full install recipe with error: some recipe error", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestListRecipeRecipeEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)

	mockCoreAPI.EXPECT().ReadRecipeFile(testRecipeFile).Times(1).Return(&metadata.Recipe{Version: 0, ConanRepos: []string(nil), ArchiveRepos: []string(nil), Packages: []metadata.RecipePackage{}}, nil)

	mockCoreAPI.EXPECT().List(gomock.Any()).Times(0)

	coreAPI = mockCoreAPI
	webUtilAPI = mockWebUtilAPI

	fetched, err := installService.ListRecipe("full-install.slt")
	var pkgs []presenter.Pkg

	assert.Equal(t, &pkgs, fetched)
	assert.Nil(t, err)
}

func TestListRecipeCoreError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)

	// TODO: is there a better way to just make sure the function gets called when mocking?
	mockCoreAPI.EXPECT().ReadRecipeFile(testRecipeFile).Times(1).Return(coreAPI.ReadRecipeFile(testRecipeFile))
	inputerr := errors.New("some core error")
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return("", inputerr)

	coreAPI = mockCoreAPI
	webUtilAPI = mockWebUtilAPI

	res, err := installService.ListRecipe("full-install.slt")

	var pkgs *[]presenter.Pkg

	assert.Equal(t, "could not list recipe with error: some core error", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestListRecipeUnmarshalError(t *testing.T) {
	ctrl := gomock.NewController(t)

	installService := NewService()

	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)

	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)

	// TODO: is there a better way to just make sure the function gets called when mocking?
	mockCoreAPI.EXPECT().ReadRecipeFile(testRecipeFile).Times(1).Return(coreAPI.ReadRecipeFile(testRecipeFile))
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return("invalid data", nil)

	coreAPI = mockCoreAPI
	webUtilAPI = mockWebUtilAPI

	res, err := installService.ListRecipe("full-install.slt")

	var pkgs *[]presenter.Pkg

	assert.Equal(t, "could not unmarshal recipe with error: invalid character 'i' looking for beginning of value", err.Error())
	assert.Equal(t, pkgs, res)
}

func TestFetchTechnologies(t *testing.T) {
	installService := NewService()
	ctrl := gomock.NewController(t)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)
	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)
	webUtilAPI = mockWebUtilAPI
	data, _ := utilSystemAPI.OSReadFile(testGuiDIR + "/technologies.json")

	var expected []presenter.RecipeItem
	json.Unmarshal(data, &expected)
	res, err := installService.FetchTechnologies()

	assert.Equal(t, &expected, res)
	assert.Nil(t, err)
}

func TestFetchTechnologiesFileNotExist(t *testing.T) {
	installService := NewService()
	ctrl := gomock.NewController(t)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)
	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return("/somenotexistingpath", nil)
	webUtilAPI = mockWebUtilAPI

	res, err := installService.FetchTechnologies()

	var expected *[]presenter.RecipeItem

	assert.Equal(t, expected, res)
	assert.Equal(t, "cannot find technologies file /somenotexistingpath/technologies.json", err.Error())
}

func TestFetchTechnologiesErrorReading(t *testing.T) {
	installService := NewService()
	ctrl := gomock.NewController(t)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)
	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)
	webUtilAPI = mockWebUtilAPI

	systemAPIMock := mock_util.NewMockSystemAPI(ctrl)
	utilSystemAPI = systemAPIMock

	fileName := testGuiDIR + "/technologies.json"
	inputError := errors.New("some error")
	systemAPIMock.EXPECT().OSIsNotExist(fileName).Times(1).Return(false)
	systemAPIMock.EXPECT().OSReadFile(fileName).Times(1).Return(nil, inputError)
	res, err := installService.FetchTechnologies()

	var expected *[]presenter.RecipeItem

	assert.Equal(t, expected, res)
	assert.Equal(t, "could not read technologies file "+fileName+" with error: some error", err.Error())

}

func TestFetchTechnologiesErrorUnmarshal(t *testing.T) {
	installService := NewService()
	ctrl := gomock.NewController(t)
	mockWebUtilAPI := mockWebutil.NewMockWebUtilAPI(ctrl)
	mockWebUtilAPI.EXPECT().GetGuiDir().Times(1).Return(testGuiDIR, nil)
	webUtilAPI = mockWebUtilAPI

	systemAPIMock := mock_util.NewMockSystemAPI(ctrl)
	utilSystemAPI = systemAPIMock

	fileName := testGuiDIR + "/technologies.json"

	systemAPIMock.EXPECT().OSIsNotExist(fileName).Times(1).Return(false)
	systemAPIMock.EXPECT().OSReadFile(fileName).Times(1).Return([]byte("invalid struct"), nil)

	res, err := installService.FetchTechnologies()

	var expected *[]presenter.RecipeItem

	assert.Equal(t, expected, res)
	assert.Equal(t, "could not unmarshal technologies with error: invalid character 'i' looking for beginning of value", err.Error())
}

func TestListPreservesRestrictedType(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	pkgIds := "[\"restricted-pkg\"]"
	listJSON := `[{"id":"restricted-pkg","version":"1.0.0","label":"R","installerType":"archive","restrictedType":"hidden-restricted","packageType":"sdk"}]`

	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(pkgIds, nil)
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(listJSON, nil)

	coreAPI = mockCoreAPI
	fetched, err := installService.List()
	assert.Nil(t, err)
	assert.Len(t, *fetched, 1)
	assert.Equal(t, "hidden-restricted", (*fetched)[0].RestrictedType)
	assert.Equal(t, "sdk", (*fetched)[0].PackageType)
}

// TestListPreservesContactUrl pins that contactUrl from the core list JSON
// passes through to presenter.Pkg untouched so the GUI can render the
// "Contact Sales" CTA for advertised-restricted packages.
func TestListPreservesContactUrl(t *testing.T) {
	ctrl := gomock.NewController(t)
	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	pkgIds := "[\"advertised-pkg\",\"plain-pkg\"]"
	listJSON := `[
		{"id":"advertised-pkg","version":"1.0.0","label":"A","installerType":"conan","restrictedType":"advertised-restricted","contactUrl":"https://example.com/sales","restrictedAction":"contact-sales"},
		{"id":"plain-pkg","version":"2.0.0","label":"P","installerType":"archive"}
	]`

	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(pkgIds, nil)
	mockCoreAPI.EXPECT().List(gomock.Any()).Times(1).Return(listJSON, nil)

	coreAPI = mockCoreAPI
	fetched, err := installService.List()
	assert.Nil(t, err)
	assert.Len(t, *fetched, 2)

	byID := map[string]presenter.Pkg{}
	for _, p := range *fetched {
		byID[p.Id] = p
	}
	assert.Equal(t, "advertised-restricted", byID["advertised-pkg"].RestrictedType)
	assert.Equal(t, "https://example.com/sales", byID["advertised-pkg"].ContactUrl)
	assert.Equal(t, "contact-sales", byID["advertised-pkg"].RestrictedAction)
	assert.Equal(t, "", byID["plain-pkg"].ContactUrl)
	assert.Equal(t, "", byID["plain-pkg"].RestrictedAction)
}
