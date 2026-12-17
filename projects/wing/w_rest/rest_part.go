/*******************************************************************************
 * @file
 * @brief REST queries for part listings, details, and searches.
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

func GetAllParts() ([]w_api.WingPartReference, error) {
	data, err := w_http.RestGet(CreateSimpleURL(w_api.PartsAllURI))

	if err != nil {
		return nil, err
	}

	var parts []w_api.WingPartReference
	err = json.Unmarshal(data, &parts)
	if err != nil {
		return nil, err
	}

	return parts, nil
}

func GetPart(id string) (*w_api.WingPart, error) {
	m := make(map[string]string)
	m[w_api.PartInfoInput_partId] = id

	data, err := w_http.RestGet(CreateURLWithArguments(w_api.PartInfoURI, m))
	if err != nil {
		return nil, err
	}

	var part *w_api.WingPart

	err = json.Unmarshal(data, &part)
	if err != nil {
		return nil, err
	}

	return part, nil

}
func SearchPart(searchWord string) ([]*w_api.WingPart, error) {
	m := make(map[string]string)
	m[w_api.PartSearchInput_searchWord] = searchWord
	data, err := w_http.RestGet(CreateURLWithArguments(w_api.PartSearchURI, m))
	if err != nil {
		return nil, err
	}
	var parts []*w_api.WingPart
	err = json.Unmarshal(data, &parts)

	if err != nil {
		return nil, err
	}

	return parts, nil
}
