/*******************************************************************************
 * @file
 * @brief Tests Wing API helpers and overrides for the download cache directory.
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

package w_api

import (
	"path/filepath"
	slttestlib "slt/slt_test_lib"
	"testing"
)

func TestApi(t *testing.T) {
	if FeatureLevel < 1 {
		t.Errorf("Feature level is too small.")
	}
}

func TestDownloadCacheDirectoryOverride(t *testing.T) {
	cacheDirectory := filepath.Join(slttestlib.TempDir(t), "archive-cache")
	SetDownloadCacheDirectory(cacheDirectory)
	t.Cleanup(func() {
		SetDownloadCacheDirectory("")
	})

	if got := DownloadCacheDirectory(); got != cacheDirectory {
		t.Fatalf("DownloadCacheDirectory() = %q, want %q", got, cacheDirectory)
	}
}
