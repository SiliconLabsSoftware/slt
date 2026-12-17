/*******************************************************************************
 * @file
 * @brief Tests listing and extraction of ZIP archive entries.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

package w_go

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	slttestlib "slt/slt_test_lib"
)

// testSingleZipPath resolves w_pkg/testdata/install_testpackage/test_single.zip from this test package.
func testSingleZipPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "w_pkg", "testdata", "install_testpackage", "test_single.zip"))
}

func TestListZipFiles(t *testing.T) {
	zipPath := testSingleZipPath(t)
	_, err := os.Stat(zipPath)
	require.NoError(t, err, "expected test zip at %s", zipPath)

	// test_single.zip contains: test-single/studio/studio.txt (plus directory entries, ignored by ListZipFiles)
	const entryName = "test-single/studio/studio.txt"

	t.Run("empty dest", func(t *testing.T) {
		got, err := ListZipFiles(zipPath, "")
		require.NoError(t, err)
		want := []string{filepath.Join("", entryName)}
		assert.Equal(t, want, got)
	})

	t.Run("dest is unpack folder path", func(t *testing.T) {
		dest := slttestlib.TempDir(t)
		got, err := ListZipFiles(zipPath, dest)
		require.NoError(t, err)
		want := []string{filepath.Join(dest, entryName)}
		assert.Equal(t, want, got)
	})
}
