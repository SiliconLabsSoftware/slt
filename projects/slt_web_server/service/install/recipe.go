/*******************************************************************************
 * @file
 * @brief Import and export of installation recipes for web clients.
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
	"fmt"
	"log"
	"slt/slt_core/metadata"
	"slt/slt_web_server/api/presenter"

	"github.com/pelletier/go-toml"
)

func (s *service) ImportRecipe(recipeContent []byte) (*[]presenter.Pkg, error) {
	recipe, err := coreAPI.ReadRecipeContent(recipeContent)

	if err != nil {
		err = fmt.Errorf("could not read import recipe content with error: %v", err)
		log.Println(err)
		return nil, err
	}
	return listRecipe(recipe)
}

func (s *service) ExportRecipe(pkgs *[]metadata.RecipePackage) ([]byte, error) {
	recipeFile := metadata.RecipeFileDeprecated{}

	recipeFile.Dependency = make(map[string]interface{})
	for _, pkg := range *pkgs {
		var j []interface{}
		var ok bool
		j, ok = recipeFile.Dependency[pkg.Id].([]interface{})
		if !ok {
			j = make([]interface{}, 0)
		}
		j = append(j, pkg)
		recipeFile.Dependency[pkg.Id] = j
	}
	return toml.Marshal(recipeFile)
}
