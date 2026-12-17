/*******************************************************************************
 * @file
 * @brief REST queries for boards and board revisions.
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

func GetAllBoards() ([]w_api.WingBoardReference, error) {
	data, err := w_http.RestGet(CreateSimpleURL(w_api.BoardsAllURI))

	if err != nil {
		return nil, err
	}

	var boards []w_api.WingBoardReference
	err = json.Unmarshal(data, &boards)
	if err != nil {
		return nil, err
	}

	return boards, nil
}

func GetBoard(id string) ([]*w_api.WingBoard, error) {
	m := make(map[string]string)
	m[w_api.BoardInfoInput_boardId] = id

	data, err := w_http.RestGet(CreateURLWithArguments(w_api.BoardInfoURI, m))
	if err != nil {
		return nil, err
	}

	var boards []*w_api.WingBoard

	err = json.Unmarshal(data, &boards)
	if err != nil {
		return nil, err
	}

	return boards, nil

}

func GetBoardRevision(id string, rev string) (*w_api.WingBoard, error) {
	m := make(map[string]string)
	m[w_api.BoardRevisionInfoInput_boardId] = id
	m[w_api.BoardRevisionInfoInput_revisionId] = rev
	data, err := w_http.RestGet(CreateURLWithArguments(w_api.BoardRevisionInfoURI, m))
	if err != nil {
		return nil, err
	}
	var board w_api.WingBoard

	err = json.Unmarshal(data, &board)
	if err != nil {
		return nil, err
	}

	return &board, nil
}

func SearchBoard(searchWord string) ([]*w_api.WingBoard, error) {
	m := make(map[string]string)
	m[w_api.BoardSearchInput_searchWord] = searchWord
	data, err := w_http.RestGet(CreateURLWithArguments(w_api.BoardSearchURI, m))
	if err != nil {
		return nil, err
	}
	var boards []*w_api.WingBoard
	err = json.Unmarshal(data, &boards)

	if err != nil {
		return nil, err
	}

	return boards, nil
}
