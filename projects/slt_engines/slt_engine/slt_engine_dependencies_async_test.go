/*******************************************************************************
 * @file
 * @brief Tests extraction of asynchronously loaded local packages for dependency resolution.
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

package sltengine

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	"slt/slt_libs/util"
)

func TestExtractLocalPkgsAdditionalCases(t *testing.T) {
	t.Run("returns provided locals when channel is nil", func(t *testing.T) {
		locals := []metadata.LocalPackage{{Package: metadata.Package{Id: "sdk", Version: "1.0.0"}}}

		got, err := extractLocalPkgs(locals, nil)
		require.NoError(t, err)
		assert.Equal(t, locals, got)
	})

	t.Run("extracts async locals", func(t *testing.T) {
		locals := []metadata.LocalPackage{{Package: metadata.Package{Id: "sdk", Version: "2.0.0"}}}
		results := make(chan util.AsyncResult, 1)
		results <- util.AsyncResult{Data: locals}
		close(results)

		got, err := extractLocalPkgs(nil, results)
		require.NoError(t, err)
		assert.Equal(t, locals, got)
	})

	t.Run("propagates async error", func(t *testing.T) {
		results := make(chan util.AsyncResult, 1)
		results <- util.AsyncResult{Error: errors.New("read locals failed")}
		close(results)

		got, err := extractLocalPkgs(nil, results)
		assert.Nil(t, got)
		assert.EqualError(t, err, "read locals failed")
	})

	t.Run("rejects unexpected async type", func(t *testing.T) {
		results := make(chan util.AsyncResult, 1)
		results <- util.AsyncResult{Data: "not local packages"}
		close(results)

		got, err := extractLocalPkgs(nil, results)
		assert.Nil(t, got)
		assert.ErrorContains(t, err, "unexpected type for ReadLocals result")
	})
}
