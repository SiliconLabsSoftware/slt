/*******************************************************************************
 * @file
 * @brief Tests CLI reporting of paths for installed package references.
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

package cmd

import (
	"fmt"
	"runtime"
	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"
	"testing"

	"github.com/fatih/color"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestWhereNoResultsFound(t *testing.T) {
	prevNoColor := color.NoColor
	color.NoColor = true
	defer func() { color.NoColor = prevNoColor }()

	ctrl := gomock.NewController(t)
	coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
	coreAPIMock.EXPECT().Locate(gomock.Any()).Return("", fmt.Errorf("no results found"))
	coreAPI = coreAPIMock
	rootCmd.SetArgs([]string{"where", "never_gonna_give_you_up"})

	var err error
	stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
		err = rootCmd.Execute()
	})
	if assert.Nil(t, err) {
		assert.Equal(t, "", string(stdout))
		assert.Contains(t, string(stderr), "no results found", string(stderr))
	}
}

func TestWhereSeesAllArgs(t *testing.T) {
	testCases := []struct {
		name string
		args []string
		// output: the expected arguments that are essentially sent to the core api's Locate command (which services 'where')
		expected commands.Args
	}{
		{
			name: "Where for a basic sunny day run",
			args: []string{"where", "never_gonna_give_you_up", "--json", "--use-unc", "--ignore-slconf"},
			expected: commands.Args{
				"ids":                          []string{"never_gonna_give_you_up"},
				"uncOutput":                    runtime.GOOS == "windows",
				"machineReadable":              true,
				metadata.ArgJsonOutput:         true,
				metadata.ArgSlconfFile:         "",
				metadata.ArgUseSlconf:          false,
				metadata.ArgLimitLatestVersion: true,
			},
		},
		{
			name: "Where command to respect --slconf directive",
			args: []string{"where", "never_gonna_give_you_up", "--use-unc", "--slconf", "gold-goldfish"},
			expected: commands.Args{
				"ids":                          []string{"never_gonna_give_you_up"},
				"uncOutput":                    runtime.GOOS == "windows",
				"machineReadable":              true,
				metadata.ArgJsonOutput:         false,
				metadata.ArgSlconfFile:         "gold-goldfish",
				metadata.ArgUseSlconf:          true,
				metadata.ArgLimitLatestVersion: true,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clearAllCommandLine()
			ctrl := gomock.NewController(t)
			сoreAPIMock := mockCore.NewMockCoreAPI(ctrl)
			// replace global core api handler with our mock
			coreAPI = сoreAPIMock
			сoreAPIMock.EXPECT().Locate(tc.expected).Times(1).Return("rick/rolled", nil)
			mockUtilAPI := mockUtil.NewMockUtilAPI(ctrl)
			mockUtilAPI.EXPECT().ValidateRefs(gomock.Any()).Return(nil).Times(1)
			utilAPI = mockUtilAPI

			// Windows test should ensure we can respect the UNC path request.
			rootCmd.SetArgs(tc.args)

			var err error
			data, _ := slttestlib.StealOutErrAndReport(t, func() {
				err = rootCmd.Execute()
			})

			if assert.Nil(t, err) {
				// basic sanity check that it returns what locate responds with, but remember this is mocked and is
				// not a true locate command output
				assert.Equal(t, "rick/rolled\n", string(data))
			}
		})
	}
}
