/*******************************************************************************
 * @file
 * @brief Tests finalization of package results and formatting of progress errors.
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

package install

import (
	"errors"
	"slt/slt_web_server/api/presenter"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFinalizeInstalled(t *testing.T) {
	tests := []struct {
		name     string
		pkgs     []presenter.Pkg
		expected []bool
		assert   func(t *testing.T, pkgs []presenter.Pkg)
	}{
		{
			name: "real package installed even with missing dependency",
			pkgs: []presenter.Pkg{
				{
					Id:            "ml-profiler",
					Installations: []string{"/tools/ml-profiler"},
					Dependencies: []presenter.Pkg{
						{Id: "commander"},
					},
				},
			},
			expected: []bool{true},
			assert: func(t *testing.T, pkgs []presenter.Pkg) {
				require.Len(t, pkgs[0].Dependencies, 1)
				assert.False(t, pkgs[0].Dependencies[0].Installed)
			},
		},
		{
			name: "virtual package installed when every dependency is installed",
			pkgs: []presenter.Pkg{
				{
					Id:      "group",
					Virtual: true,
					Dependencies: []presenter.Pkg{
						{Id: "dep-a", Installations: []string{"/dep-a"}},
						{Id: "dep-b", Path: "/dep-b"},
					},
				},
			},
			expected: []bool{true},
		},
		{
			name: "virtual package missing dependency is not installed",
			pkgs: []presenter.Pkg{
				{
					Id:      "group",
					Virtual: true,
					Dependencies: []presenter.Pkg{
						{Id: "dep-a", Installations: []string{"/dep-a"}},
						{Id: "dep-b"},
					},
				},
			},
			expected: []bool{false},
		},
		{
			name: "empty package is not installed",
			pkgs: []presenter.Pkg{
				{Id: "empty"},
			},
			expected: []bool{false},
		},
		{
			name: "nested virtual dependencies are finalized",
			pkgs: []presenter.Pkg{
				{
					Id:      "outer",
					Virtual: true,
					Dependencies: []presenter.Pkg{
						{
							Id:      "inner",
							Virtual: true,
							Dependencies: []presenter.Pkg{
								{Id: "leaf", Path: "/leaf"},
							},
						},
					},
				},
			},
			expected: []bool{true},
			assert: func(t *testing.T, pkgs []presenter.Pkg) {
				require.Len(t, pkgs[0].Dependencies, 1)
				assert.True(t, pkgs[0].Dependencies[0].Installed)
				require.Len(t, pkgs[0].Dependencies[0].Dependencies, 1)
				assert.True(t, pkgs[0].Dependencies[0].Dependencies[0].Installed)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			finalizeInstalled(tt.pkgs)

			require.Len(t, tt.pkgs, len(tt.expected))
			for idx, expected := range tt.expected {
				assert.Equal(t, expected, tt.pkgs[idx].Installed)
			}
			if tt.assert != nil {
				tt.assert(t, tt.pkgs)
			}
		})
	}
}

func TestSplitErrorDetails(t *testing.T) {
	tests := []struct {
		name     string
		errText  string
		expected []string
	}{
		{
			name:     "single line",
			errText:  "something went wrong",
			expected: []string{"something went wrong"},
		},
		{
			name:     "multi-line splits into separate rows",
			errText:  "line one\nline two\nline three",
			expected: []string{"line one", "line two", "line three"},
		},
		{
			name:     "blank and whitespace-only lines are filtered out",
			errText:  "line one\n\n  \nline two",
			expected: []string{"line one", "line two"},
		},
		{
			name:     "leading and trailing whitespace is trimmed",
			errText:  "  first  \n  second  ",
			expected: []string{"first", "second"},
		},
		{
			name:     "windows line endings are normalised",
			errText:  "first\r\nsecond\r\nthird",
			expected: []string{"first", "second", "third"},
		},
		{
			name:     "empty input returns nil",
			errText:  "",
			expected: nil,
		},
		{
			name:     "whitespace-only input returns nil",
			errText:  "  \n  ",
			expected: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitErrorDetails(tt.errText)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSetProgressErrorPopulatesAllFields(t *testing.T) {
	progress := presenter.Progress{}
	err := errors.New("first failure\nsecond failure\n")

	setProgressError(&progress, "Installation failed", err)

	assert.Equal(t, err.Error(), progress.Error)
	assert.Equal(t, "Installation failed", progress.ErrorSummary)
	assert.Equal(t, []string{"first failure", "second failure"}, progress.ErrorDetails)
}

func TestSetProgressErrorNilErrorIsNoOp(t *testing.T) {
	progress := presenter.Progress{
		Error:        "pre-existing error",
		ErrorSummary: "pre-existing summary",
	}

	setProgressError(&progress, "Should not overwrite", nil)

	assert.Equal(t, "pre-existing error", progress.Error)
	assert.Equal(t, "pre-existing summary", progress.ErrorSummary)
	assert.Nil(t, progress.ErrorDetails)
}
