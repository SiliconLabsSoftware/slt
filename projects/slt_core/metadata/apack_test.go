/*******************************************************************************
 * @file
 * @brief Tests decoding and validation of apack function and association declarations.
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

//Package metadata implementation
package metadata

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeFunctionMap(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]ApackFunction
		expected map[string]ApackFunction
	}{
		{
			name:     "nil map",
			input:    nil,
			expected: nil,
		},
		{
			name: "bare function name unchanged",
			input: map[string]ApackFunction{
				"list": {Cmd: "$(exe) list"},
			},
			expected: map[string]ApackFunction{
				"list": {Cmd: "$(exe) list"},
			},
		},
		{
			name: "single compatibility split out",
			input: map[string]ApackFunction{
				"list:(?i)EFR32.*": {Cmd: "$(exe) list"},
			},
			expected: map[string]ApackFunction{
				"list": {
					Cmd:           "$(exe) list",
					Compatibility: []string{"(?i)EFR32.*"},
				},
			},
		},
		{
			name: "multiple compatibilities split out",
			input: map[string]ApackFunction{
				"install:(?i)EFR32.*,(?i)SiW.*,(?i)brd.*": {Cmd: "$(exe) install"},
			},
			expected: map[string]ApackFunction{
				"install": {
					Cmd:           "$(exe) install",
					Compatibility: []string{"(?i)EFR32.*", "(?i)SiW.*", "(?i)brd.*"},
				},
			},
		},
		{
			name: "trims whitespace around compatibility values",
			input: map[string]ApackFunction{
				"check: (?i)EFR32.* , (?i)SiW.* ": {Cmd: "$(exe) check"},
			},
			expected: map[string]ApackFunction{
				"check": {
					Cmd:           "$(exe) check",
					Compatibility: []string{"(?i)EFR32.*", "(?i)SiW.*"},
				},
			},
		},
		{
			name: "empty compatibility after colon yields bare name",
			input: map[string]ApackFunction{
				"list:": {Cmd: "$(exe) list"},
			},
			expected: map[string]ApackFunction{
				"list": {Cmd: "$(exe) list"},
			},
		},
		{
			name: "preserves existing Compatibility when key has no colon",
			input: map[string]ApackFunction{
				"list": {
					Cmd:           "$(exe) list",
					Compatibility: []string{"(?i)EFR32.*"},
				},
			},
			expected: map[string]ApackFunction{
				"list": {
					Cmd:           "$(exe) list",
					Compatibility: []string{"(?i)EFR32.*"},
				},
			},
		},
		{
			name: "duplicate normalized names keep first sorted key",
			input: map[string]ApackFunction{
				"list:(?i)EFR32.*": {Cmd: "$(exe) list-compat"},
				"list":             {Cmd: "$(exe) list-bare"},
			},
			expected: map[string]ApackFunction{
				"list": {Cmd: "$(exe) list-bare"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeFunctionMap(tt.input)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestApackStruct_UnmarshalJSON_SplitsFunctionCompatibility(t *testing.T) {
	raw := `{
		"id": "test_apack",
		"function": {
			"list:(?i)EFR32.*,(?i)SiW.*": {
				"cmd": "$(test_apack) list"
			},
			"install": {
				"cmd": "$(test_apack) install"
			}
		}
	}`

	var apack ApackStruct
	err := json.Unmarshal([]byte(raw), &apack)
	require.NoError(t, err)

	require.Contains(t, apack.Function, "list")
	require.NotContains(t, apack.Function, "list:(?i)EFR32.*,(?i)SiW.*")
	assert.Equal(t, "$(test_apack) list", apack.Function["list"].Cmd)
	assert.Equal(t, []string{"(?i)EFR32.*", "(?i)SiW.*"}, apack.Function["list"].Compatibility)

	require.Contains(t, apack.Function, "install")
	assert.Equal(t, "$(test_apack) install", apack.Function["install"].Cmd)
	assert.Empty(t, apack.Function["install"].Compatibility)
}

func TestApackStruct_MarshalRoundTrip_CompatibilityField(t *testing.T) {
	apack := ApackStruct{
		Id: "test_apack",
		Function: map[string]ApackFunction{
			"list": {
				Cmd:           "$(test_apack) list",
				Compatibility: []string{"(?i)EFR32.*", "(?i)SiW.*"},
			},
		},
	}

	data, err := json.Marshal(apack)
	require.NoError(t, err)

	var decoded ApackStruct
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	require.Contains(t, decoded.Function, "list")
	assert.Equal(t, []string{"(?i)EFR32.*", "(?i)SiW.*"}, decoded.Function["list"].Compatibility)
	assert.Equal(t, "$(test_apack) list", decoded.Function["list"].Cmd)
}
