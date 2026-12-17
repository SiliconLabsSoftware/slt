/*******************************************************************************
 * @file
 * @brief REST operations for adapter and resource locks.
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
	"strconv"
)

func ResourceGetLockStatus(resourceId string) (*w_api.WingResourceLockStatus, error) {
	arg := make(map[string]string)
	arg[w_api.ResourceDeleteLockStatusInput_resourceId] = resourceId

	data, err := w_http.RestGet(CreateURLWithArguments(w_api.ResourceGetLockStatusURI, arg))

	if err != nil {
		return nil, err
	}

	var lockStatus w_api.WingResourceLockStatus
	err = json.Unmarshal(data, &lockStatus)
	if err != nil {
		return nil, err
	}

	return &lockStatus, nil
}

func ResourceGetAllLockIds() ([]string, error) {
	data, err := w_http.RestGet(CreateSimpleURL(w_api.ResourceLockIdsURI))

	if err != nil {
		return nil, err
	}

	var lockIds []string
	err = json.Unmarshal(data, &lockIds)
	if err != nil {
		return nil, err
	}

	return lockIds, nil
}

func ResourceSetLockStatus(resourceId string, source string, activity string, mask int) error {
	arg := make(map[string]string)
	arg[w_api.ResourceSetLockStatusInput_resourceId] = resourceId
	arg[w_api.ResourceSetLockStatusInput_source] = source
	arg[w_api.ResourceSetLockStatusInput_activity] = activity
	arg[w_api.ResourceSetLockStatusInput_mask] = strconv.Itoa(mask)

	_, err := w_http.RestPost(CreateURLWithArguments(w_api.ResourceSetLockStatusURI, arg), arg)
	return err
}

func ResourceDeleteLockStatus(resourceId string) error {
	arg := make(map[string]string)
	arg[w_api.ResourceSetLockStatusInput_resourceId] = resourceId

	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.ResourceDeleteLockStatusURI, arg))
	return err
}

func AdapterLock(adapterId string, source string, activity string, mask int) error {
	arg := make(map[string]string)
	arg[w_api.AdapterSetLockStatusInput_adapterId] = adapterId
	arg[w_api.AdapterSetLockStatusInput_source] = source
	arg[w_api.AdapterSetLockStatusInput_activity] = activity
	arg[w_api.AdapterSetLockStatusInput_mask] = strconv.Itoa(mask)
	_, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterSetLockStatusURI, arg), arg)
	return err
}

func AdapterUnlock(adapterId string) error {
	arg := make(map[string]string)
	arg[w_api.AdapterDeleteLockStatusInput_adapterId] = adapterId
	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.AdapterDeleteLockStatusURI, arg))
	return err
}

func AdapterLockStatus(adapterId string) (*w_api.WingResourceLockStatus, error) {
	arg := make(map[string]string)
	arg[w_api.AdapterGetLockStatusInput_adapterId] = adapterId
	data, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterGetLockStatusURI, arg))

	if err != nil {
		return nil, err
	}

	var lockStatus w_api.WingResourceLockStatus
	err = json.Unmarshal(data, &lockStatus)
	if err != nil {
		return nil, err
	}

	return &lockStatus, nil
}
