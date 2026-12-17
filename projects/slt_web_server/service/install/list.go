/*******************************************************************************
 * @file
 * @brief Package, recipe, and SDK listings for the web API.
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
	"fmt"
	"log"
	"path/filepath"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_web_server/api/presenter"
)

func unmarshal(ret string, pkgs *[]presenter.Pkg) error {
	err := json.Unmarshal([]byte(ret), &pkgs)
	for i := 0; i < len(*pkgs); i++ {
		if (*pkgs)[i].PackageType == "" {
			(*pkgs)[i].PackageType = "Other"
		}
	}
	finalizeInstalled(*pkgs)
	return err
}

func (s *service) List() (*[]presenter.Pkg, error) {
	var pkgs []presenter.Pkg
	var argsMap = commands.Args{}

	argsMap["packageIds"] = true
	argsMap["json"] = true

	log.Println(logCoreAPIList, argsMap)

	ret, err := coreAPI.List(argsMap)

	log.Println(logListResult, ret)

	if err != nil {
		err = fmt.Errorf("could not list with error: %v", err)
		log.Println(err)
		return nil, err
	}

	var pkgids []string
	err = json.Unmarshal([]byte(ret), &pkgids)

	if err != nil {
		err = fmt.Errorf("could not unmarshal with error: %v", err)
		log.Println(err)
		return nil, err
	}

	argsMap["packageIds"] = false
	argsMap["ids"] = pkgids

	log.Println(logCoreAPIList, argsMap)

	ret, err = coreAPI.List(argsMap)
	if err != nil {
		err = fmt.Errorf("could not list with error: %v", err)
		log.Println(err)
		return nil, err
	}
	log.Println(logListResult, ret)

	err = unmarshal(ret, &pkgs)

	if err != nil {
		err = fmt.Errorf("could not unmarshal with error: %v", err)
		log.Println(err)
		return nil, err
	}

	return &pkgs, err
}

func (s *service) ListSiSDK() (*[]presenter.SiSDK, error) {
	var pkgs, err = s.List()
	if err != nil {
		return nil, err
	}
	siSDKs := commands.CreateSiSDKs(presenterPkgsToSDKPackages(*pkgs), commands.SimplicitySDKRootID)
	presenterSiSDKs := metadataSiSDKsToPresenter(siSDKs)
	finalizeSiSDKInstalled(*presenterSiSDKs)
	return presenterSiSDKs, nil
}

func listRecipe(recipe *metadata.Recipe) (*[]presenter.Pkg, error) {
	var pkgs []presenter.Pkg
	if len(recipe.Packages) == 0 {
		return &pkgs, nil
	}

	var argsMap = commands.Args{}
	argsMap["json"] = true
	argsMap["packageIds"] = false

	var pkgids []string

	for _, recipePkg := range recipe.Packages {
		pkgids = append(pkgids, recipePkg.Id+"/"+recipePkg.Version)
	}
	argsMap["ids"] = pkgids

	log.Println(logCoreAPIList, argsMap)
	ret, err := coreAPI.List(argsMap)

	if err != nil {
		err = fmt.Errorf("could not list recipe with error: %v", err)
		log.Println(err)
		return nil, err
	}

	log.Println(logListResult, ret)

	err = unmarshal(ret, &pkgs)

	if err != nil {
		err = fmt.Errorf("could not unmarshal recipe with error: %v", err)
		log.Println(err)
		return nil, err
	}

	return &pkgs, err
}

func (s *service) ListRecipe(recipeFile string) (*[]presenter.Pkg, error) {
	guiDir, err := webUtilAPI.GetGuiDir()
	if err != nil {
		return nil, err
	}
	fullInstallFile := filepath.Join(guiDir, "recipes", recipeFile)
	log.Println("full install recipe: ", fullInstallFile)

	recipe, err := coreAPI.ReadRecipeFile(fullInstallFile)

	if err != nil {
		err = fmt.Errorf("could not read full install recipe with error: %v", err)
		log.Println(err)
		return nil, err
	}
	return listRecipe(recipe)
}

func (s *service) FetchTechnologies() (*[]presenter.RecipeItem, error) {
	guiDir, err := webUtilAPI.GetGuiDir()
	if err != nil {
		return nil, err
	}
	var fileName = guiDir + "/technologies.json"
	if utilSystemAPI.OSIsNotExist(fileName) {
		err := fmt.Errorf("cannot find technologies file %v", fileName)
		log.Println(err)
		return nil, err
	}

	data, err := utilSystemAPI.OSReadFile(fileName)
	if err != nil {
		err := fmt.Errorf("could not read technologies file %v with error: %v", fileName, err)
		log.Println(err)
		return nil, err
	}

	var technologies []presenter.RecipeItem
	if err := json.Unmarshal(data, &technologies); err != nil {
		err = fmt.Errorf("could not unmarshal technologies with error: %v", err)
		log.Println(err)
		return nil, err
	}

	return &technologies, err
}
