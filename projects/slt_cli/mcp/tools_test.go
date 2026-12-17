/*******************************************************************************
 * @file
 * @brief Tests MCP tool input and output schemas for SLT operations.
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

//Package mcp implementation
package mcp

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSLTInputJSON_List(t *testing.T) {
	input := SLTInput{
		Command:       "list",
		IDs:           []string{"pkg1", "pkg2"},
		PackageIDs:    true,
		FileName:      "test.slt",
		Deps:          true,
		ListVersions:  true,
		FilterVersion: "1.0.0",
		Engine:        "conan",
		Settings:      "settings.ini",
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTInputJSON_Install(t *testing.T) {
	input := SLTInput{
		Command:      "install",
		Refs:         []string{"pkg1/1.0.0"},
		FileName:     "recipe.slt",
		Engine:       "conan",
		NoLock:       true,
		Force:        true,
		CheckUpdates: true,
		Settings:     "settings.ini",
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTInputJSON_Uninstall(t *testing.T) {
	input := SLTInput{
		Command:          "uninstall",
		Refs:             []string{"pkg1/1.0.0"},
		Force:            true,
		SkipRunningCheck: true,
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTInputJSON_Launch(t *testing.T) {
	input := SLTInput{
		Command:   "launch",
		LaunchID:  "app1",
		PackageID: "pkg1/1.0.0",
		Args:      []string{"arg1", "arg2"},
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTInputJSON_Locate(t *testing.T) {
	input := SLTInput{
		Command:      "locate",
		IDs:          []string{"pkg1"},
		All:          true,
		SlconfFile:   "test.slconf",
		IgnoreSlconf: true,
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTInputJSON_Update(t *testing.T) {
	input := SLTInput{
		Command:          "update",
		IDs:              []string{"pkg1"},
		List:             true,
		All:              true,
		Path:             "/path/to/pkg",
		NoCleanup:        true,
		SkipRunningCheck: true,
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTInputJSON_Download(t *testing.T) {
	input := SLTInput{
		Command:      "download",
		Package:      "pkg1/1.0.0",
		FileName:     "path/to/file",
		Engine:       "conan",
		CheckUpdates: true,
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTInputJSON_Running(t *testing.T) {
	input := SLTInput{
		Command: "running",
		Refs:    []string{"pkg1/1.0.0"},
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	var unmarshaled SLTInput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, input, unmarshaled)
}

func TestSLTOutputJSON(t *testing.T) {
	// Test output type can be marshaled
	output := SLTOutput{Result: "test result"}
	data, err := json.Marshal(output)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "test result")

	// Test unmarshaling
	var unmarshaled SLTOutput
	err = json.Unmarshal(data, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, output, unmarshaled)
}

func TestSLTInputJSON_CommandField(t *testing.T) {
	// Test that command field is properly serialized
	testCases := []string{"list", "install", "uninstall", "launch", "locate", "update", "download", "running"}

	for _, cmd := range testCases {
		t.Run(cmd, func(t *testing.T) {
			input := SLTInput{Command: cmd}
			data, err := json.Marshal(input)
			assert.NoError(t, err)
			assert.Contains(t, string(data), cmd)

			var unmarshaled SLTInput
			err = json.Unmarshal(data, &unmarshaled)
			assert.NoError(t, err)
			assert.Equal(t, cmd, unmarshaled.Command)
		})
	}
}

func TestSLTInputJSON_OmitEmpty(t *testing.T) {
	// Test that optional fields with zero values are omitted
	input := SLTInput{
		Command: "list",
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)

	// Should only contain command field
	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(result))
	assert.Equal(t, "list", result["command"])
}
