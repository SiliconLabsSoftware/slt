/*******************************************************************************
 * @file
 * @brief REST queries for kits and their revisions.
 *******************************************************************************
 * # License
 * <b>Copyright 2024 Silicon Laboratories Inc. www.silabs.com</b>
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

package w_rest

import (
	"encoding/json"
	"slt/wing/w_api"
	"slt/wing/w_http"
)

func GetAllKits() ([]w_api.WingKitReference, error) {
	data, err := w_http.RestGet(CreateSimpleURL(w_api.KitsAllURI))

	if err != nil {
		return nil, err
	}

	var kits []w_api.WingKitReference
	err = json.Unmarshal(data, &kits)
	if err != nil {
		return nil, err
	}

	return kits, nil
}

func GetKit(id string) ([]*w_api.WingKit, error) {
	m := make(map[string]string)
	m[w_api.KitInfoInput_kitId] = id

	data, err := w_http.RestGet(CreateURLWithArguments(w_api.KitInfoURI, m))
	if err != nil {
		return nil, err
	}

	var kits []*w_api.WingKit

	err = json.Unmarshal(data, &kits)
	if err != nil {
		return nil, err
	}

	return kits, nil

}

func GetKitRevision(id string, rev string) (*w_api.WingKit, error) {
	m := make(map[string]string)
	m[w_api.KitRevisionInfoInput_kitId] = id
	m[w_api.KitRevisionInfoInput_revisionId] = rev
	data, err := w_http.RestGet(CreateURLWithArguments(w_api.KitRevisionInfoURI, m))
	if err != nil {
		return nil, err
	}
	var board w_api.WingKit

	err = json.Unmarshal(data, &board)
	if err != nil {
		return nil, err
	}

	return &board, nil
}
