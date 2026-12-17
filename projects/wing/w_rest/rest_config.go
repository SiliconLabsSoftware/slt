/*******************************************************************************
 * @file
 * @brief Retrieval and modification of configuration values over REST.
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

// Returns a list of all configuration values
func ConfigList() ([]w_api.WingConfigToken, error) {

	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.ConfigurationGetAllTokensURI))
	if err != nil {
		return nil, err
	}
	var configTokens []w_api.WingConfigToken
	err = json.Unmarshal(responseData, &configTokens)
	if err != nil {
		return nil, err
	}

	return configTokens, nil
}

// Returns a value for a given config key/subkey
func ConfigGet(key string, subkey string) (*w_api.WingConfigCompleteToken, error) {

	m := make(map[string]string)
	m[w_api.ConfigurationGetSingleTokenInput_key] = key
	m[w_api.ConfigurationGetSingleTokenInput_subkey] = subkey

	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.ConfigurationGetSingleTokenURI, m))
	if err != nil {
		return nil, err
	}

	var configToken w_api.WingConfigCompleteToken
	err = json.Unmarshal(responseData, &configToken)
	if err != nil {
		return nil, err
	}

	return &configToken, nil

}

func ConfigAddTo(key string, subkey string, values []string) (*w_api.WingConfigCompleteToken, error) {
	m := make(map[string]string)
	var val string
	var err error

	if len(values) == 0 {
		val = ""
	} else if len(values) == 1 {
		b, err := json.Marshal(values[0])
		if err != nil {
			return nil, err
		}
		val = string(b)
	} else {
		b, err := json.Marshal(values)
		if err != nil {
			return nil, err
		}
		val = string(b)
	}

	m[w_api.ConfigurationAddToTokenInput_key] = key
	m[w_api.ConfigurationAddToTokenInput_subkey] = subkey
	m[w_api.ConfigurationAddToTokenInput_jsonValue] = val

	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.ConfigurationAddToTokenURI, m), m)
	if err != nil {
		return nil, err
	}
	var configToken w_api.WingConfigCompleteToken
	err = json.Unmarshal(responseData, &configToken)
	if err != nil {
		return nil, err
	}

	return &configToken, nil
}

func ConfigRemoveFrom(key string, subkey string, values []string) (*w_api.WingConfigCompleteToken, error) {
	m := make(map[string]string)
	var val string
	var err error

	if len(values) == 0 {
		val = ""
	} else if len(values) == 1 {
		b, err := json.Marshal(values[0])
		if err != nil {
			return nil, err
		}
		val = string(b)
	} else {
		b, err := json.Marshal(values)
		if err != nil {
			return nil, err
		}
		val = string(b)
	}

	m[w_api.ConfigurationRemoveFromTokenInput_key] = key
	m[w_api.ConfigurationRemoveFromTokenInput_subkey] = subkey
	m[w_api.ConfigurationRemoveFromTokenInput_jsonValue] = val

	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.ConfigurationRemoveFromTokenURI, m), m)
	if err != nil {
		return nil, err
	}
	var configToken w_api.WingConfigCompleteToken
	err = json.Unmarshal(responseData, &configToken)
	if err != nil {
		return nil, err
	}

	return &configToken, nil
}

// Sets a value for a given key/subkey
func ConfigSet(key string, subkey string, values []string) (*w_api.WingConfigCompleteToken, error) {
	m := make(map[string]string)
	var val string
	var err error

	if len(values) == 0 {
		val = ""
	} else if len(values) == 1 {
		b, err := json.Marshal(values[0])
		if err != nil {
			return nil, err
		}
		val = string(b)
	} else {
		b, err := json.Marshal(values)
		if err != nil {
			return nil, err
		}
		val = string(b)
	}

	m[w_api.ConfigurationSetTokenInput_key] = key
	m[w_api.ConfigurationSetTokenInput_subkey] = subkey
	m[w_api.ConfigurationSetTokenInput_jsonValue] = val

	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.ConfigurationSetTokenURI, m), m)
	if err != nil {
		return nil, err
	}
	var configToken w_api.WingConfigCompleteToken
	err = json.Unmarshal(responseData, &configToken)
	if err != nil {
		return nil, err
	}

	return &configToken, nil
}
