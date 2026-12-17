/*******************************************************************************
 * @file
 * @brief Lookup of package and SDK installation paths for web clients.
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
	"slt/slt_core/commands"
	"slt/slt_web_server/api/presenter"
)

func (s *service) Locate(id string) (*[]presenter.Pkg, error) {
	var result []presenter.Pkg
	var argsMap = commands.Args{}
	if id != "" {
		argsMap["ids"] = []string{id}
	}

	argsMap["json"] = true
	res, err := coreAPI.Locate(argsMap)

	if err != nil {
		if err.Error() == "no results found" {
			empty := []presenter.Pkg{}
			return &empty, nil
		}
		err = fmt.Errorf("could not locate tool with error: %v", err)
		log.Println(err)
		return nil, err
	}

	if err := json.Unmarshal([]byte(res), &result); err != nil {
		err = fmt.Errorf("could not unmarshal LocalPackage with error: %v", err)
		log.Println(err)
		return nil, err
	}
	finalizeInstalled(result)
	return &result, err
}

func (s *service) LocateSiSDK() (*[]presenter.SiSDK, error) {
	siSDKs, err := coreAPI.SyncSDKs(nil, commands.SimplicitySDKRootID)
	if err != nil {
		return nil, err
	}
	presenterSiSDKs := metadataSiSDKsToPresenter(siSDKs)
	finalizeSiSDKInstalled(*presenterSiSDKs)
	return presenterSiSDKs, nil
}
