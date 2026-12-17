/*******************************************************************************
 * @file
 * @brief Listing, creation, and deletion of tags over REST.
 *******************************************************************************
 * # License
 * <b>Copyright 2023 Silicon Laboratories Inc. www.silabs.com</b>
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

func GetAllTags() ([]w_api.WingTag, error) {
	data, err := w_http.RestGet(CreateSimpleURL(w_api.TagListURI))

	if err != nil {
		return nil, err
	}

	var tags []w_api.WingTag
	err = json.Unmarshal(data, &tags)
	if err != nil {
		return nil, err
	}

	return tags, nil
}

func CreateTag(name string, description string, color string) (*w_api.WingTag, error) {
	data := make(map[string]string)
	data[w_api.TagCreateInput_name] = name
	data[w_api.TagCreateInput_description] = description
	data[w_api.TagCreateInput_color] = color

	responseData, err := w_http.RestPost(CreateSimpleURL(w_api.TagCreateURI), data)
	if err != nil {
		return nil, err
	}
	var tag w_api.WingTag
	err = json.Unmarshal(responseData, &tag)
	if err != nil {
		return nil, err
	}
	return &tag, nil

}

func RemoveTag(id string) error {
	data := make(map[string]string)
	data[w_api.TagDeleteInput_tagId] = id

	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.TagDeleteURI, data))
	if err != nil {
		return err
	}
	return nil
}
