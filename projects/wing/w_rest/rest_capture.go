/*******************************************************************************
 * @file
 * @brief REST control of capture interfaces and queries for capture status.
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
	"fmt"
	"slt/wing/w_api"
	"slt/wing/w_http"
)

type CiToken string

const CI_ALL CiToken = "*"

func (t CiToken) IsAll() bool {
	return t == CI_ALL
}

func CaptureList() ([]*w_api.WingCaptureInterface, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.CaptureListURI))
	if err != nil {
		return nil, err
	}

	var captures []*w_api.WingCaptureInterface
	err = json.Unmarshal([]byte(responseData), &captures)
	if err != nil {
		return nil, err
	}

	return captures, nil
}

// CaptureInfo command calls the CaptureInfoURI endpoint
// and returns the capture interface information.
func CaptureInfo(ciToken CiToken) (*w_api.WingCaptureInterface, error) {
	m := make(map[string]string)
	m[w_api.CaptureInfoInput_captureToken] = string(ciToken)

	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.CaptureInfoURI, m))
	if err != nil {
		return nil, err
	}

	var capture w_api.WingCaptureInterface
	err = json.Unmarshal(responseData, &capture)
	if err != nil {
		return nil, err
	}

	return &capture, nil
}

func CaptureIds() ([]*string, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.CaptureListIdsURI))
	if err != nil {
		return nil, err
	}

	var captures []*string
	err = json.Unmarshal([]byte(responseData), &captures)
	if err != nil {
		return nil, err
	}

	return captures, nil
}

func CaptureStatus(ciToken CiToken) (w_api.WingCaptureStatus, error) {
	m := make(map[string]string)
	m[w_api.CaptureInfoInput_captureToken] = string(ciToken)

	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.CaptureStatusURI, m))
	if err != nil {
		return "", err
	}

	var statusStruct w_api.WingCaptureStatusStruct
	err = json.Unmarshal(responseData, &statusStruct)
	if err != nil {
		return "", err
	}

	switch statusStruct.Status {
	case string(w_api.WingCaptureStatus_idle):
		return w_api.WingCaptureStatus_idle, nil
	case string(w_api.WingCaptureStatus_running):
		return w_api.WingCaptureStatus_running, nil
	case string(w_api.WingCaptureStatus_paused):
		return w_api.WingCaptureStatus_paused, nil
	default:
		return "", fmt.Errorf("unknown capture status: %s", statusStruct.Status)
	}
}

func CaptureAnalytics(ciToken CiToken) (*w_api.WingCaptureAnalytics, error) {
	m := make(map[string]string)
	m[w_api.CaptureAnalyticsInput_captureToken] = string(ciToken)

	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.CaptureAnalyticsURI, m))
	if err != nil {
		return nil, err
	}

	var analytics w_api.WingCaptureAnalytics
	err = json.Unmarshal(responseData, &analytics)

	if err != nil {
		return nil, err
	}

	return &analytics, nil
}

func CaptureCreate(name string, outputMode string, pcapngFilePath string, logFilePath string) (*w_api.WingCaptureInterface, error) {
	data := make(map[string]string)
	data[w_api.CaptureCreateInput_name] = name
	data[w_api.CaptureCreateInput_outputMode] = outputMode
	data[w_api.CaptureCreateInput_pcapngPath] = pcapngFilePath
	data[w_api.CaptureCreateInput_logFilePath] = logFilePath

	responseData, err := w_http.RestPost(CreateSimpleURL(w_api.CaptureCreateURI), data)
	if err != nil {
		return nil, err
	}
	var capture w_api.WingCaptureInterface
	err = json.Unmarshal(responseData, &capture)
	if err != nil {
		return nil, err
	}
	return &capture, nil
}

func CaptureDelete(ciToken CiToken) (bool, error) {
	m := make(map[string]string)
	m[w_api.CaptureDeleteInput_captureToken] = string(ciToken)

	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.CaptureDeleteURI, m))
	if err != nil {
		return false, err
	}
	return true, nil
}

func CaptureStart(ciToken CiToken) (bool, error) {
	m := make(map[string]string)
	m[w_api.CaptureStartInput_captureToken] = string(ciToken)

	_, err := w_http.RestPut(CreateURLWithArguments(w_api.CaptureStartURI, m), m)
	if err != nil {
		return false, err
	}
	return true, nil
}

func CaptureStop(ciToken CiToken) (bool, error) {
	m := make(map[string]string)
	m[w_api.CaptureStopInput_captureToken] = string(ciToken)

	_, err := w_http.RestPut(CreateURLWithArguments(w_api.CaptureStopURI, m), m)
	if err != nil {
		return false, err
	}
	return true, nil

}

func CapturePause(ciToken CiToken) (bool, error) {
	m := make(map[string]string)
	m[w_api.CapturePauseInput_captureToken] = string(ciToken)

	_, err := w_http.RestPut(CreateURLWithArguments(w_api.CapturePauseURI, m), m)
	if err != nil {
		return false, err
	}
	return true, nil

}

func CaptureUnpause(ciToken CiToken) (bool, error) {
	m := make(map[string]string)
	m[w_api.CapturePauseInput_captureToken] = string(ciToken)

	_, err := w_http.RestPut(CreateURLWithArguments(w_api.CaptureUnpauseURI, m), m)
	if err != nil {
		return false, err
	}
	return true, nil

}

func CaptureOutput(ciToken CiToken, mode string, pcapngPath string, logPath string) error {
	m := make(map[string]string)

	m[w_api.CaptureSetOutputInput_captureToken] = string(ciToken)
	url := CreateURLWithArguments(w_api.CaptureSetOutputURI, m)

	m[w_api.CaptureSetOutputInput_outputMode] = mode
	m[w_api.CaptureSetOutputInput_pcapngPath] = pcapngPath
	m[w_api.CaptureSetOutputInput_logFilePath] = logPath

	_, err := w_http.RestPut(url, m)
	if err != nil {
		return err
	}
	return nil
}

func CaptureAdapterAdd(ciToken CiToken, adapterId string) (bool, error) {
	m := make(map[string]string)
	m[w_api.CaptureAdapterAddInput_captureToken] = string(ciToken)
	url := CreateURLWithArguments(w_api.CaptureAdapterAddURI, m)

	data := make(map[string]interface{})
	data[w_api.CaptureAdapterAddInput_captureToken] = string(ciToken)
	data[w_api.CaptureAdapterAddInput_tokens] = []string{adapterId}

	_, err := w_http.RestPut(url, data)
	if err != nil {
		return false, err
	}
	return true, nil
}

func CaptureAdapterRemove(ciToken CiToken, adapterId string) (bool, error) {
	m := make(map[string]string)
	m[w_api.CaptureAdapterRemoveInput_captureToken] = string(ciToken)
	url := CreateURLWithArguments(w_api.CaptureAdapterRemoveURI, m)

	data := make(map[string]interface{})
	data[w_api.CaptureAdapterRemoveInput_captureToken] = string(ciToken)
	data[w_api.CaptureAdapterRemoveInput_tokens] = []string{adapterId}

	_, err := w_http.RestPut(url, data)
	if err != nil {
		return false, err
	}
	return true, nil
}

func CaptureRefreshSources(ciToken CiToken) (bool, error) {
	m := make(map[string]string)
	m[w_api.CaptureRefreshSourcesInput_captureToken] = string(ciToken)

	_, err := w_http.RestPut(CreateURLWithArguments(w_api.CaptureRefreshSourcesURI, m), m)
	if err != nil {
		return false, err
	}
	return true, nil
}

func CaptureIsRunning(ciToken CiToken) (bool, error) {
	m := make(map[string]string)
	m[w_api.CaptureIsRunningInput_captureToken] = string(ciToken)

	data, err := w_http.RestGet(CreateURLWithArguments(w_api.CaptureIsRunningURI, m))
	if err != nil {
		return false, err
	}
	var b bool
	err = json.Unmarshal(data, &b)
	if err != nil {
		return false, err
	}
	return b, nil

}

func CaptureRename(ciToken CiToken, newName string) error {
	m := make(map[string]string)
	m[w_api.CaptureRenameInput_captureToken] = string(ciToken)
	m[w_api.CaptureRenameInput_newName] = newName
	url := CreateURLWithArguments(w_api.CaptureRenameURI, m)
	_, err := w_http.RestPut(url, m)
	if err != nil {
		return err
	}
	return nil
}
