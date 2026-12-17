/*******************************************************************************
 * @file
 * @brief Tests clearing the Conan download cache.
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

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	slttestlib "slt/slt_test_lib"
)

func TestClearDownloadCacheAdditionalCases(t *testing.T) {
	t.Run("removes populated cache directory", func(t *testing.T) {
		conanHome := slttestlib.TempDir(t)
		cacheName := "download_cache"
		cachePath := filepath.Join(conanHome, cacheName)
		slttestlib.CreateTestFile(t, filepath.Join(cachePath, "nested", "package.zip"), "data")

		require.NoError(t, clearDownloadCache(conanHome, cacheName))
		_, err := os.Stat(cachePath)
		assert.True(t, os.IsNotExist(err))
	})

	t.Run("rejects missing cache directory", func(t *testing.T) {
		conanHome := slttestlib.TempDir(t)

		err := clearDownloadCache(conanHome, "missing")
		require.Error(t, err)
		assert.ErrorContains(t, err, "Directory does not exist")
	})

	t.Run("rejects invalid inputs", func(t *testing.T) {
		assert.EqualError(t, clearDownloadCache("", "download_cache"), "Failed to clear download_cache. Invalid inputs provided.")
		assert.EqualError(t, clearDownloadCache(slttestlib.TempDir(t), ""), "Failed to clear download_cache. Invalid inputs provided.")
		assert.EqualError(t, clearDownloadCache(filepath.Join(slttestlib.TempDir(t), "missing"), "download_cache"), "Failed to clear download_cache. Invalid inputs provided.")
	})
}
