/*******************************************************************************
 * @file
 * @brief Preparation of a downloadable archive of SLT logs.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

package install

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	mkdirTempFunc = os.MkdirTemp
	readFileFunc  = os.ReadFile
)

func (s *service) ExportLogsDownload() (zipBytes []byte, filename string, err error) {
	tempDir, err := mkdirTempFunc("", "slt-logs")
	if err != nil {
		return nil, "", fmt.Errorf("failed to create temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	zipPath, _ := coreAPI.ExportLogs(tempDir, true)
	zipBytes, err = readFileFunc(zipPath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read zip file: %w", err)
	}
	return zipBytes, filepath.Base(zipPath), nil
}
