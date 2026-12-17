/*******************************************************************************
 * @file
 * @brief Tests conversion of apack arguments to named values.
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

//Package apack implementation
// apack engine; see here
package apack

import (
	"slt/slt_core/metadata"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestArgsToMap tests argsToMap function with examples from header documentation
func TestArgsToMap(t *testing.T) {
	type testCase struct {
		name       string
		cmd        string
		args       []string
		expected   metadata.ApackArgsMap
		shouldFail bool
		errorMsg   string
		slConf     string
		slt        string
	}

	cases := []testCase{
		{
			name: "test 1: --token ${value}",
			cmd:  "$(python) build.py [ --slconf ${my-conf} ]",
			args: []string{"build.py", "--slconf", "my-slconf.slconf"},
			expected: metadata.ApackArgsMap{
				"my-conf": "my-slconf.slconf",
			},
			shouldFail: false,
		},
		{
			name:       "test 2: -t ${value}",
			cmd:        "$(python) build.py [ --slconf ${my-conf} ]",
			args:       []string{"build.py", "my-slconf", "my-slconf.slconf"},
			expected:   metadata.ApackArgsMap{},
			shouldFail: false,
		},
		{
			name: "test 3: ${token?value1:value2}",
			cmd:  "$(conan_engine) initialize [ ${silent?--silent:} ]",
			args: []string{"initialize", "silent"},
			expected: metadata.ApackArgsMap{
				"silent": "true",
			},
			shouldFail: false,
		},
		{
			name: "test 4: ${token?value1:value2}",
			cmd:  "$(conan_engine) initialize [ --source ${source} ] [ ${silent?--silent:} ]",
			args: []string{"initialize", "silent", "--source", "my-source"},
			expected: metadata.ApackArgsMap{
				"silent": "true",
				"source": "my-source",
			},
			shouldFail: false,
		},
		{
			name: "test 5: ${array:arg}",
			cmd:  "$(python) build.py [ --slconf ${slconf} ]  ${array:arg}",
			args: []string{"build.py", "--slconf", "my-confl", "--token1", "value1", "-t", "value2"},
			expected: metadata.ApackArgsMap{
				"slconf": "my-confl",
				"arg":    []string{"--token1", "value1", "-t", "value2"},
			},
			shouldFail: false,
		},
		{
			name: "test 6: ${...arg}",
			cmd:  "$(python) build.py [ --slconf ${slconf} ]  ${...arg}",
			args: []string{"build.py", "--token3", "value3", "--slconf", "my-confl", "--token1", "value1", "-t", "value2"},
			expected: metadata.ApackArgsMap{
				"slconf": "my-confl",
				"arg":    []string{"--token3", "value3", "--token1", "value1", "-t", "value2"},
			},
			shouldFail: false,
		},
		{
			name: "test 7: slconf",
			cmd:  "$(python) build.py --slt-location ${slt}  [ --my-slconf ${slconf} ] ${...arg}",
			args: []string{"build.py"},
			expected: metadata.ApackArgsMap{
				"slconf": "my-slconf",
			},
			shouldFail: false,
			slConf:     "my-slconf",
		},
		{
			name: "test 8: slt",
			cmd:  "$(python) build.py --slt-location ${slt}  [ --my-slconf ${slconf} ] ${...arg}",
			args: []string{"build.py", "boom-1", "boom-2"},
			expected: metadata.ApackArgsMap{
				"slconf": "my-slconf",
				"slt":    "my-slt",
				"arg":    []string{"boom-1", "boom-2"},
			},
			shouldFail: false,
			slConf:     "my-slconf",
			slt:        "my-slt",
		},
	}

	for _, theCase := range cases {
		t.Run(theCase.name, func(t *testing.T) {
			result, err := argsToMap(theCase.cmd, theCase.args, theCase.slConf, theCase.slt)

			if theCase.shouldFail {
				assert.Error(t, err)
				if theCase.errorMsg != "" {
					assert.Contains(t, err.Error(), theCase.errorMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, theCase.expected, result)
			}
		})
	}
}
