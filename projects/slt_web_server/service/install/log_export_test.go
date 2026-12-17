/*******************************************************************************
 * @file
 * @brief Tests preparation of a downloadable archive of SLT logs.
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
	mockCore "slt/slt_libs/mocks/core"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestExportLogsDownload_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().ExportLogs(gomock.Any(), true).DoAndReturn(func(dir string, _ bool) (string, error) {
		zipPath := filepath.Join(dir, "slt_logs.zip")
		if err := os.WriteFile(zipPath, []byte("zip content"), 0644); err != nil {
			return "", err
		}
		return zipPath, nil
	}).Times(1)

	coreAPI = mockCoreAPI

	zipBytes, filename, err := installService.ExportLogsDownload()

	assert.NoError(t, err)
	assert.Equal(t, "slt_logs.zip", filename)
	assert.Equal(t, []byte("zip content"), zipBytes)
}

func TestExportLogsDownload_MkdirTempError(t *testing.T) {
	restore := func() {
		mkdirTempFunc = os.MkdirTemp
	}
	defer restore()

	mkdirTempFunc = func(_, _ string) (string, error) {
		return "", fmt.Errorf("mkdir failed")
	}

	installService := &service{}
	zipBytes, filename, err := installService.ExportLogsDownload()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create temporary directory")
	assert.Nil(t, zipBytes)
	assert.Empty(t, filename)
}

func TestExportLogsDownload_ReadFileError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	// Return a path that does not exist so ReadFile fails
	mockCoreAPI.EXPECT().ExportLogs(gomock.Any(), true).Return("/nonexistent/slt_logs.zip", nil).Times(1)

	coreAPI = mockCoreAPI

	zipBytes, filename, err := installService.ExportLogsDownload()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read zip file")
	assert.Nil(t, zipBytes)
	assert.Empty(t, filename)
}

func TestExportLogsDownload_NumberedFilename(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	installService := NewService()
	mockCoreAPI := mockCore.NewMockCoreAPI(ctrl)

	mockCoreAPI.EXPECT().ExportLogs(gomock.Any(), true).DoAndReturn(func(dir string, _ bool) (string, error) {
		zipPath := filepath.Join(dir, "slt_logs_01.zip")
		if err := os.WriteFile(zipPath, []byte("zip"), 0644); err != nil {
			return "", err
		}
		return zipPath, nil
	}).Times(1)

	coreAPI = mockCoreAPI

	zipBytes, filename, err := installService.ExportLogsDownload()

	assert.NoError(t, err)
	assert.Equal(t, "slt_logs_01.zip", filename)
	assert.Equal(t, []byte("zip"), zipBytes)
}
