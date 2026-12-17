/*******************************************************************************
 * @file
 * @brief Tests conversion of apack engine options and dependency values.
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

package enginesmanager

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
	enginesapi "slt/slt_engines/engines_api"
)

func TestEngineOptionHelpersAdditionalCases(t *testing.T) {
	assert.Empty(t, engineReleaseStream(nil))
	assert.Empty(t, engineReleaseStream(&enginesapi.EngineOptions{}))
	assert.Empty(t, engineReleaseStream(&enginesapi.EngineOptions{Options: map[string]any{
		enginesapi.EngineOptionsReleaseStream: 42,
	}}))
	assert.Equal(t, "2026-12", engineReleaseStream(&enginesapi.EngineOptions{Options: map[string]any{
		enginesapi.EngineOptionsReleaseStream: " 2026-12 ",
	}}))

	assert.False(t, hasEngineRemotesOverride(nil, "conan"))
	assert.False(t, hasEngineRemotesOverride(&enginesapi.EngineOptions{Options: map[string]any{
		"remotes": "wrong type",
	}}, "conan"))
	assert.False(t, hasEngineRemotesOverride(&enginesapi.EngineOptions{Options: map[string]any{
		"remotes": map[string][]string{"conan": {}},
	}}, "conan"))
	assert.True(t, hasEngineRemotesOverride(&enginesapi.EngineOptions{Options: map[string]any{
		"remotes": map[string][]string{"conan": {"restricted.json"}},
	}}, "conan"))
}

func TestApplyEngineDepsOptionAdditionalShapes(t *testing.T) {
	tests := []struct {
		name    string
		options *enginesapi.EngineOptions
		args    metadata.ApackArgsMap
		want    string
		wantSet bool
	}{
		{name: "nil options", args: metadata.ApackArgsMap{}},
		{name: "nil args", options: &enginesapi.EngineOptions{Options: map[string]any{"deps": []string{"a"}}}},
		{
			name: "flat slice",
			options: &enginesapi.EngineOptions{Options: map[string]any{
				"deps": []string{"a/1", "b/2"},
			}},
			args: metadata.ApackArgsMap{}, want: "a/1;b/2", wantSet: true,
		},
		{
			name: "empty slice",
			options: &enginesapi.EngineOptions{Options: map[string]any{
				"deps": []string{},
			}},
			args: metadata.ApackArgsMap{},
		},
		{
			name: "blank string",
			options: &enginesapi.EngineOptions{Options: map[string]any{
				"deps": " ",
			}},
			args: metadata.ApackArgsMap{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			applyEngineDepsOption(tt.args, tt.options, "conan")
			got, ok := tt.args["deps"]
			assert.Equal(t, tt.wantSet, ok)
			if tt.wantSet {
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
