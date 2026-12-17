/*******************************************************************************
 * @file
 * @brief Package service contracts, dependencies, and result counts.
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
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/util"
	"slt/slt_web_server/api/presenter"
	"slt/slt_web_server/entities"
	"slt/slt_web_server/webutil"
)

var newCoreAPI = commands.NewCoreAPI
var coreAPI commands.CoreAPI
var webUtilAPI webutil.WebUtilAPI
var utilSystemAPI util.SystemAPI
var utilAPI util.UtilAPI
var coreApiInstances map[string]commands.CoreAPI

type Config map[string]interface{}

const logCoreAPIList string = "coreAPI.List list with args"
const logListResult string = "list result"

type Service interface {
	InstallationList() (metadata.InstallationList, error)
	InstallationSet(path string, stopRunning bool) (metadata.InstallationList, error)
	InstallationCreate(path string, stopRunning bool) (metadata.InstallationList, error)
	InstallationConfirmLocation(path string) (metadata.InstallationList, error)
	InstallationDelete(path string, stopRunning bool) (metadata.InstallationList, error)
	List() (*[]presenter.Pkg, error)
	ListSiSDK() (*[]presenter.SiSDK, error)
	ListRecipe(recipeFile string) (*[]presenter.Pkg, error)
	FetchUpdates() (*[]metadata.UpdatePkg, error)
	FetchTechnologies() (*[]presenter.RecipeItem, error)
	ImportRecipe(recipeContent []byte) (*[]presenter.Pkg, error)
	ExportRecipe(pkgs *[]metadata.RecipePackage) ([]byte, error)
	Install(clientId string, operationId string, pkgs *[]entities.Pkg) error
	DoInstall(clientId string, operationId string, pkgs *[]entities.Pkg) ([]presenter.Pkg, error)
	Uninstall(clientId string, operationId string, pkgs *[]entities.Pkg) error
	DoUninstall(clientId string, operationId string, argsMap commands.Args) (string, error)
	Update(id string, operationId string, pkgs *[]entities.Pkg) error
	DoUpdate(id string, operationId string, argsMap commands.Args) (*[]metadata.UpdatePkg, error)
	SimplicityInstallerUpdates(resource string) (string, error)
	Locate(id string) (*[]presenter.Pkg, error)
	LocateSiSDK() (*[]presenter.SiSDK, error)
	GetLaunchItems() ([]metadata.LaunchListItem, error)
	Running(pkgs *[]entities.Pkg) (*[]metadata.RunningPackage, error)
	StopRunning(pkgs *[]entities.Pkg) error
	SyncTool(tool *metadata.LocalPackage) error
	Cancel(clientId string) error
	Launch(launchable presenter.Launchable) error
	ExportLogsDownload() (zipBytes []byte, filename string, err error)
}

type service struct {
}

func NewService() Service {
	coreAPI = newCoreAPI()
	coreAPI.SetSltVersion(webutil.GetSltVersion())
	webUtilAPI = webutil.NewWebUtilAPI()
	utilAPI = util.NewUtilAPI()
	utilSystemAPI = util.NewSystemAPI()
	coreApiInstances = make(map[string]commands.CoreAPI)

	//sync gui dir on start
	webUtilAPI.GetGuiDir()

	return &service{}
}

func countResult(result []presenter.Pkg) int {
	count := 0
	for _, pkg := range result {
		if !pkg.Hidden && !pkg.SubPackage && pkg.PackageType != "system" {
			count++
		}
	}
	return count
}
