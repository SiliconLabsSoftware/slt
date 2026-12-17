/*******************************************************************************
 * @file
 * @brief REST queries and commands for server lifecycle and status.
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
	"strconv"
)

// Returns a server status
func ServerStatus() (*w_api.WingServerStatus, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.ServerStatusURI))
	if err != nil {
		return nil, err
	}
	var status w_api.WingServerStatus
	err = json.Unmarshal(responseData, &status)
	if err != nil {
		return nil, err
	}
	return &status, nil
}

// Requests the server shutdown.
func ServerStop() (bool, error) {
	values := map[string]string{"token": "token"}
	_, err := w_http.RestPost(CreateSimpleURL(w_api.ServerShutdownURI), values)
	if err != nil {
		return false, err
	} else {
		return true, nil
	}
}

func ServerNotify(source string) error {
	values := map[string]string{"source": source}
	_, err := w_http.RestPost(CreateSimpleURL(w_api.ServerNotifyURI), values)
	return err
}

func Timer(ms int) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.UtilTimerInput_durationMs] = strconv.Itoa(ms)

	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.UtilTimerURI, m))

	if err != nil {
		return nil, err
	}

	var j w_api.WingJob

	err = json.Unmarshal(responseData, &j)

	if err != nil {
		return nil, err
	}

	return &j, nil
}

func JLinkStatus() (*w_api.WingJlinkStatus, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.JlinkStatusInfoURI))
	if err != nil {
		return nil, err
	}
	var status w_api.WingJlinkStatus
	err = json.Unmarshal(responseData, &status)
	if err != nil {
		return nil, err
	}
	return &status, nil
}

func Framers() ([]string, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.ServerFramersURI))
	if err != nil {
		return nil, err
	}
	var framers []string
	err = json.Unmarshal(responseData, &framers)
	if err != nil {
		return nil, err
	}
	return framers, nil

}
