/*******************************************************************************
 * @file
 * @brief Remote file listing, transfer, and deletion.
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
	"os"
	"slt/wing/w_api"
	"slt/wing/w_http"
)

// Returns the list of all available files on the server
func FileList() ([]*w_api.WingFileInfo, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.FileListURI))
	if err != nil {
		return nil, err
	}

	var files []*w_api.WingFileInfo
	err = json.Unmarshal(responseData, &files)
	if err != nil {
		return nil, err
	}

	return files, nil
}

// Uploads a file under a given name from the local path.
// If name is empty, then name will be assigned by the server
func FileUpload(name string, path string) (*w_api.WingFileInfo, error) {
	m := make(map[string]string)
	if len(name) > 0 {
		m[w_api.FileUploadInput_uploadName] = name
	}

	data, err := w_http.RestPostUpload(CreateSimpleURL(w_api.FileUploadURI), path, w_api.FileUploadInput_uploadFile, m)
	if err != nil {
		return nil, err
	}

	var uf w_api.WingFileInfo
	err = json.Unmarshal(data, &uf)
	if err != nil {
		return nil, err
	}

	return &uf, nil
}

// Downloads a file and stores it into path
func FileDownload(serverFilename string, localOutputPath string) error {
	m := make(map[string]string)
	m[w_api.FileDownloadInput_fileName] = serverFilename

	f, err := os.Create(localOutputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	err = w_http.RestGetDownload(CreateURLWithArguments(w_api.FileDownloadURI, m), f)
	return err
}

func FileDeleteAll() (bool, error) {
	res, err := w_http.RestDelete(CreateSimpleURL(w_api.FileDeleteAllURI))
	if err != nil {
		return false, err
	}
	var wasDeleted bool
	err = json.Unmarshal(res, &wasDeleted)
	if err != nil {
		return false, err
	}
	return wasDeleted, nil
}

// Deletes a file on a server
func FileDelete(name string) (bool, error) {
	m := make(map[string]string)
	m[w_api.FileDeleteInput_fileName] = name
	res, err := w_http.RestDelete(CreateURLWithArguments(w_api.FileDeleteURI, m))
	if err != nil {
		return false, err
	}
	var wasDeleted bool
	err = json.Unmarshal(res, &wasDeleted)
	if err != nil {
		return false, err
	}
	return wasDeleted, nil
}
