/*******************************************************************************
 * @file
 * @brief Tests Conan download output handling and creation of package list JSON.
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
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConanDownloadStdoutListener(t *testing.T) {
	assert.False(t, conanDownloadStdoutListener("download output"))
}

func TestWriteDownloadPkgListCreatesJSONInConanHome(t *testing.T) {
	conanHome, cleanup := withConanHome(t)
	defer cleanup()
	pkglist := []string{"pkg/1.0.0@silabs#revision"}

	path, err := writeDownloadPkgList(pkglist)
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Remove(path) })
	assert.Equal(t, filepath.Join(conanHome, "temp"), filepath.Dir(path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var decoded []string
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, pkglist, decoded)
}

func TestIdVersion_EdgeCases(t *testing.T) {
	assert.Equal(t, "", idVersion(""))
	assert.Equal(t, "pkg/1.0.0", idVersion("pkg/1.0.0@silabs#deadbeef"))
}
