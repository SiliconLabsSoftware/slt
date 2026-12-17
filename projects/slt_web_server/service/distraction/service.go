/*******************************************************************************
 * @file
 * @brief Loading and decoding of distraction content for web clients.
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

package distraction

import (
	"encoding/json"
	"fmt"
	"log"
	"slt/slt_libs/assets"
	"slt/slt_libs/util"
	"slt/slt_web_server/api/presenter"
)

var utilSystemAPI util.SystemAPI
var assetsAPI assets.AssetsAPI
var guiDIR string

type Service interface {
	FetchDistractions() (*[]presenter.Distraction, error)
}

type service struct {
}

func NewService() Service {
	utilSystemAPI = util.NewSystemAPI()
	assetsAPI = assets.NewAssetsAPI()
	dir, err := assetsAPI.SyncAssetByType(assets.AssetTypeGui)

	if err == nil {
		guiDIR = dir
	}
	return &service{}
}

func (s *service) FetchDistractions() (*[]presenter.Distraction, error) {
	var fileName = guiDIR + "/distractions.json"
	if utilSystemAPI.OSIsNotExist(fileName) {
		err := fmt.Errorf("cannot find distraction file %v", fileName)
		log.Println(err)
		return nil, err
	}

	data, err := utilSystemAPI.OSReadFile(fileName)
	if err != nil {
		err := fmt.Errorf("could not read distraction file %v with error: %v", fileName, err)
		log.Println(err)
		return nil, err
	}

	var distractions []presenter.Distraction
	if err := json.Unmarshal(data, &distractions); err != nil {
		err = fmt.Errorf("could not unmarshal distractions with error: %v", err)
		log.Println(err)
		return nil, err
	}

	return &distractions, err
}
