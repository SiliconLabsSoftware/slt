/*******************************************************************************
 * @file
 * @brief Tests comparison and storage of registered tool package metadata.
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

package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToolsPackageEqual(t *testing.T) {
	tests := []struct {
		name     string
		pkg1     ToolsPackage
		pkg2     ToolsPackage
		expected bool
	}{
		{
			name: "Equal - all fields match",
			pkg1: ToolsPackage{
				Id:      "tool1",
				Version: "1.0.0",
				Path:    "/usr/local/bin/tool1",
				Type:    "binary",
			},
			pkg2: ToolsPackage{
				Id:      "tool1",
				Version: "1.0.0",
				Path:    "/usr/local/bin/tool1",
				Type:    "binary",
			},
			expected: true,
		},
		{
			name:     "Equal - both empty",
			pkg1:     ToolsPackage{},
			pkg2:     ToolsPackage{},
			expected: true,
		},
		{
			name: "Different Id",
			pkg1: ToolsPackage{Id: "tool1", Version: "1.0.0", Path: "/path", Type: "binary"},
			pkg2: ToolsPackage{Id: "tool2", Version: "1.0.0", Path: "/path", Type: "binary"},
			expected: false,
		},
		{
			name: "Different Version",
			pkg1: ToolsPackage{Id: "tool1", Version: "1.0.0", Path: "/path", Type: "binary"},
			pkg2: ToolsPackage{Id: "tool1", Version: "2.0.0", Path: "/path", Type: "binary"},
			expected: false,
		},
		{
			name: "Different Path",
			pkg1: ToolsPackage{Id: "tool1", Version: "1.0.0", Path: "/path/a", Type: "binary"},
			pkg2: ToolsPackage{Id: "tool1", Version: "1.0.0", Path: "/path/b", Type: "binary"},
			expected: false,
		},
		{
			name: "Different Type",
			pkg1: ToolsPackage{Id: "tool1", Version: "1.0.0", Path: "/path", Type: "binary"},
			pkg2: ToolsPackage{Id: "tool1", Version: "1.0.0", Path: "/path", Type: "script"},
			expected: false,
		},
		{
			name:     "One empty, one populated",
			pkg1:     ToolsPackage{},
			pkg2:     ToolsPackage{Id: "tool1", Version: "1.0.0", Path: "/path", Type: "binary"},
			expected: false,
		},
		{
			name:     "Only Id set and matching",
			pkg1:     ToolsPackage{Id: "tool1"},
			pkg2:     ToolsPackage{Id: "tool1"},
			expected: true,
		},
		{
			name:     "Only Id set and different",
			pkg1:     ToolsPackage{Id: "tool1"},
			pkg2:     ToolsPackage{Id: "tool2"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pkg1.Equal(tt.pkg2)
			assert.Equal(t, tt.expected, got)

			got2 := tt.pkg2.Equal(tt.pkg1)
			assert.Equal(t, tt.expected, got2, "symmetry check failed")
		})
	}
}
