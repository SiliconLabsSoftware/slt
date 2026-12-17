/*******************************************************************************
 * @file
 * @brief Tests typed command argument extraction and engine option construction.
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

//Package commands unit tests
package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
)

func TestExtractOptionDirect(t *testing.T) {
	value, err := extractOption(Args{}, "missing", "default")
	require.NoError(t, err)
	assert.Equal(t, "default", value)

	value, err = extractOption(Args{"name": "value"}, "name", "default")
	require.NoError(t, err)
	assert.Equal(t, "value", value)

	value, err = extractOption(Args{"name": 7}, "name", "default")
	assert.Equal(t, "default", value)
	assert.EqualError(t, err, "wrong arg type - expected string but got int")
}

func TestCreateEngineOptionsDirect(t *testing.T) {
	options, err := createEngineOptions(Args{})
	require.NoError(t, err)
	assert.Empty(t, options.Options)

	options, err = createEngineOptions(Args{metadata.ArgCheckUpdates: true})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		enginesapi.EngineOptionsCheckUpdates: true,
		enginesapi.EngineOptionsUpdate:       true,
	}, options.Options)

	_, err = createEngineOptions(Args{metadata.ArgCheckUpdates: "true"})
	require.Error(t, err)
	assert.ErrorContains(t, err, metadata.ArgCheckUpdates+" parameter of wrong type")
	assert.ErrorContains(t, err, "(expected bool)")
}

func TestWrongTypeWarningDirect(t *testing.T) {
	assert.EqualError(t, wrongTypeWarning(42, "", "value"), "value parameter of wrong type: 42 (expected string)")
}
