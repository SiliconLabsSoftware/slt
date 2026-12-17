/*******************************************************************************
 * @file
 * @brief REST operations for listing, inspecting, adding, and removing apacks.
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
	"slt/wing/w_go"
	"slt/wing/w_http"
)

func PrintApack(apack *w_api.WingApack, noEmoji bool) {
	var validEmoji w_go.EmojiType
	var errorMessage string
	if apack.IsValid {
		validEmoji = w_go.EmojiPointRight
		errorMessage = ""
	} else {
		validEmoji = w_go.EmojiFail
		errorMessage = " [ " + apack.ErrorMessage + "]"
	}
	fmt.Printf("%v Adapter pack: %v %v\n", validEmoji.Emoji(noEmoji), apack.Id, errorMessage)
	fmt.Printf("  %v Label: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.Label)
	fmt.Printf("  %v Description: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.Description)
	fmt.Printf("  %v Feature level: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.FeatureLevel)
	fmt.Printf("  %v Path: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.Path)
	fmt.Printf("  %v Functions: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.Functions)
	fmt.Printf("  %v Executables: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.Executables)
	fmt.Printf("  %v Tests: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.Tests)
	fmt.Printf("  %v Options: %v\n", w_go.EmojiSubtree.Emoji(noEmoji), apack.Options)
}

func ApackList() (info []w_api.WingApack, err error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.ApackAllURI))
	if err != nil {
		return nil, err
	}

	var apacks []w_api.WingApack
	err = json.Unmarshal(responseData, &apacks)
	if err != nil {
		return nil, err
	}

	return apacks, nil
}

func ApackAdd(path string) (apackId string, err error) {
	m := make(map[string]string)
	m[w_api.ApackAddInput_path] = path
	responseData, err := w_http.RestPost(CreateSimpleURL(w_api.ApackAddURI), m)
	if err != nil {
		return "", err
	}

	var resp w_api.WingApack

	err = json.Unmarshal(responseData, &resp)
	if err != nil {
		return "", err
	}

	return resp.Path, nil
}

func ApackInfo(aid string) (info *w_api.WingApack, err error) {
	m := make(map[string]string)
	m[w_api.ApackInfoInput_apackId] = aid
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.ApackInfoURI, m))
	if err != nil {
		return nil, err
	}
	var apack w_api.WingApack
	err = json.Unmarshal(responseData, &apack)
	if err != nil {
		return nil, err
	} else {
		return &apack, nil
	}
}

func ApackRemove(aid string) (bool, error) {
	m := make(map[string]string)
	m[w_api.ApackRemoveInput_apackId] = aid
	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.ApackRemoveURI, m))
	if err != nil {
		return false, err
	}
	return true, nil
}

func ApackFnLocate(function string) ([]w_api.WingApackFunction, error) {
	m := make(map[string]string)
	m[w_api.ApackFunctionLocateInput_functionId] = function
	retData, err := w_http.RestGet(CreateURLWithArguments(w_api.ApackFunctionLocateURI, m))
	if err != nil {
		return nil, err
	}
	var resp []w_api.WingApackFunction
	err = json.Unmarshal(retData, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func ApackFnRun(function string, args map[string]string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.ApackFunctionRunInput_functionId] = function

	retData, err := w_http.RestPost(CreateURLWithArguments(w_api.ApackFunctionRunURI, m), args)
	if err != nil {
		return nil, err
	}
	var runResult w_api.WingJob
	err = json.Unmarshal([]byte(retData), &runResult)
	if err != nil {
		return nil, err
	}
	return &runResult, nil
}
