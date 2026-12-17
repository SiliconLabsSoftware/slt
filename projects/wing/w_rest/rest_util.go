/*******************************************************************************
 * @file
 * @brief REST helpers for binary files, Wireshark, and external capture setup.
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

// Returns the RPS info for a given file Id.
func GetRpsFileInfo(fileId string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.UtilRpsInfoInput_fileId] = fileId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.UtilRpsInfoURI, m))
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

func GetWiresharkInfo() (*w_api.WingJob, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.WiresharkInfoURI))
	if err != nil {
		return nil, err
	}
	var job w_api.WingJob
	err = json.Unmarshal(responseData, &job)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func ExtcapSetup() (*w_api.WingJob, error) {
	m := make(map[string]string)
	responseData, err := w_http.RestPost(CreateSimpleURL(w_api.WiresharkExtcapSetupURI), m)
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

func ExtcapSetdown() (*w_api.WingJob, error) {
	responseData, err := w_http.RestDelete(CreateSimpleURL(w_api.WiresharkExtcapSetdownURI))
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

func CombinedBinary(fileId1 string, fileId2 string, address string, outputFileName string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.UtilSimpleCombineConvertBinariesInput_file1] = fileId1
	m[w_api.UtilSimpleCombineConvertBinariesInput_file2] = fileId2
	m[w_api.UtilSimpleCombineConvertBinariesInput_address] = address
	m[w_api.UtilSimpleCombineConvertBinariesInput_outputFileName] = outputFileName
	responseData, err := w_http.RestPost(CreateSimpleURL(w_api.UtilSimpleCombineConvertBinariesURI), m)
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
