/*******************************************************************************
 * @file
 * @brief Tests changelog output and error reporting.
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

package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	slttestlib "slt/slt_test_lib"
)

func TestChangeLogOutputs(t *testing.T) {
	originalChangeLog := changeLog
	originalExecutableFunc := changeLogExecutableFunc
	originalWriteFileFunc := changeLogWriteFileFunc
	defer func() {
		changeLog = originalChangeLog
		changeLogExecutableFunc = originalExecutableFunc
		changeLogWriteFileFunc = originalWriteFileFunc
	}()

	changeLog = "1.2\n    older\n\n1.10\n    newest\n\n1.3\n    middle"
	tempDir := slttestlib.TempDir(t)
	expectedPath := filepath.Join(tempDir, changeLogOutputFileName)
	writtenPath := ""
	writtenData := []byte(nil)
	changeLogExecutableFunc = func() (string, error) {
		return filepath.Join(tempDir, "slt.exe"), nil
	}
	changeLogWriteFileFunc = func(path string, data []byte, _ os.FileMode) error {
		writtenPath = path
		writtenData = append([]byte(nil), data...)
		return nil
	}

	core := &Core{}

	t.Run("json", func(t *testing.T) {
		actual := core.ChangeLog(true)
		assert.Contains(t, actual, "\n")
		assert.JSONEq(t, `[{"version":"1.10","changes":["newest"]},{"version":"1.3","changes":["middle"]},{"version":"1.2","changes":["older"]}]`, actual)
	})

	t.Run("plain", func(t *testing.T) {
		actual := core.ChangeLog(false)
		assert.Equal(t, "1.10\n\tnewest\n\n1.3\n\tmiddle\n"+expectedPath, actual)
		assert.Equal(t, expectedPath, writtenPath)
		assert.Equal(t, "1.10\n\tnewest\n\n1.3\n\tmiddle\n\n1.2\n\tolder", string(writtenData))
	})
}

func TestChangeLogErrorOutput(t *testing.T) {
	originalChangeLog := changeLog
	originalExecutableFunc := changeLogExecutableFunc
	originalWriteFileFunc := changeLogWriteFileFunc
	defer func() {
		changeLog = originalChangeLog
		changeLogExecutableFunc = originalExecutableFunc
		changeLogWriteFileFunc = originalWriteFileFunc
	}()

	core := &Core{}

	t.Run("parse error", func(t *testing.T) {
		changeLog = "bad-header\n    orphan"
		assert.Equal(t, `change log line 1: change entry without version`, core.ChangeLog(false))
	})

	t.Run("write error replaces path", func(t *testing.T) {
		changeLog = "1.2\n    older\n\n1.10\n    newest\n\n1.3\n    middle"
		tempDir := slttestlib.TempDir(t)
		expectedPath := filepath.Join(tempDir, changeLogOutputFileName)
		changeLogExecutableFunc = func() (string, error) {
			return filepath.Join(tempDir, "slt.exe"), nil
		}
		changeLogWriteFileFunc = func(path string, data []byte, _ os.FileMode) error {
			assert.Equal(t, expectedPath, path)
			assert.Equal(t, "1.10\n\tnewest\n\n1.3\n\tmiddle\n\n1.2\n\tolder", string(data))
			return assert.AnError
		}

		assert.Equal(t, "1.10\n\tnewest\n\n1.3\n\tmiddle\nwrite changelog file "+expectedPath+": assert.AnError general error for testing", core.ChangeLog(false))
	})
}
