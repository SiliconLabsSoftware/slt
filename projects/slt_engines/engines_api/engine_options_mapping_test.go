/*******************************************************************************
 * @file
 * @brief Tests scalar and list conversion of engine options into command arguments.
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

package enginesapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEngineOptionsToCmdMappingZeroValue(t *testing.T) {
	var options EngineOptions

	got := options.EngineOptionsToCmdMapping("|", "conan")

	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestEngineOptionsToCmdMappingScalarAndSliceConversions(t *testing.T) {
	options := EngineOptions{Options: map[string]any{
		"string": "value",
		"int":    42,
		"float":  1.5,
		"true":   true,
		"false":  false,
		"slice":  []string{"one", "two"},
		"empty":  []string{},
	}}

	got := options.EngineOptionsToCmdMapping(";", "conan")

	assert.Equal(t, "value", got["string"])
	assert.Equal(t, "42", got["int"])
	assert.Equal(t, "1.5", got["float"])
	assert.Equal(t, "true", got["true"])
	assert.NotContains(t, got, "false")
	assert.Equal(t, "one;two", got["slice"])
	assert.Equal(t, "", got["empty"])
}

func TestEngineOptionsToCmdMappingUsesSpaceForSliceWithoutDelimiter(t *testing.T) {
	options := EngineOptions{Options: map[string]any{
		"slice": []string{"one", "two", "three"},
	}}

	got := options.EngineOptionsToCmdMapping("", "conan")

	assert.Equal(t, "one two three", got["slice"])
}

func TestEngineOptionsToCmdMappingEngineKeyMatchingIsCaseSensitive(t *testing.T) {
	options := EngineOptions{Options: map[string]any{
		"remotes": map[string][]string{
			"Conan": {"upper-case-key"},
			"conan": {"exact-key"},
		},
	}}

	exact := options.EngineOptionsToCmdMapping("|", "conan")
	differentCase := options.EngineOptionsToCmdMapping("|", "CONAN")

	assert.Equal(t, "exact-key", exact["remotes"])
	assert.NotContains(t, differentCase, "remotes")
}
