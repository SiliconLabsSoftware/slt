/*******************************************************************************
 * @file
 * @brief Tests lookup of the cached package path during Conan removal.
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
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCachePackagePathUsesCachePathCommand(t *testing.T) {
	packageID := "sdk/1.0.0@silabs:0123456789abcdef"
	wantPath := "/conan/cache/sdk/package"
	args := []string{"cache", "path", "-f", "json", packageID}
	Setup_Executor_For_Tests(
		&args,
		fmt.Sprintf(`{"cache_path": %q}`, wantPath),
		"",
		"",
		"0ms",
		nil,
		nil,
		nil,
		nil,
	)

	assert.Equal(t, wantPath, GetCachePackagePath(packageID))
}
