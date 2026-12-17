/*******************************************************************************
 * @file
 * @brief Tests validation of package references supplied to CLI commands.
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

package cmd

import (
	"slt/slt_libs/util"
	slttestlib "slt/slt_test_lib"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateRefs(t *testing.T) {
	type testCase = struct {
		name                 string
		args                 []string
		containsErrorMessage string
	}
	exitFn = func(int) {
		panic("exitFn called")
	}
	defer func() {
		exitFn = exitFnTest
	}()

	cases := []testCase{
		{
			name:                 "update",
			args:                 []string{"update", "blah/12.34.^56"},
			containsErrorMessage: "invalid version",
		},
		{
			name:                 "list",
			args:                 []string{"list", "blah/12.~"},
			containsErrorMessage: "invalid version",
		},
		{
			name:                 "install",
			args:                 []string{"install", "pkg/1.*.3"},
			containsErrorMessage: "invalid version",
		},
		{
			name:                 "launch",
			args:                 []string{"launch", "app-id", "-p", "pkg/1.2.^3"},
			containsErrorMessage: "invalid version",
		},
		{
			name:                 "download",
			args:                 []string{"download", "-p", ".", "pkg/2.0.>1"},
			containsErrorMessage: "invalid version",
		},
		{
			name:                 "uninstall",
			args:                 []string{"uninstall", "pkg/1.2.3*bad"},
			containsErrorMessage: "invalid version",
		},
		{
			name:                 "where",
			args:                 []string{"where", "bad!/1.0.0"},
			containsErrorMessage: "invalid package id",
		},
		{
			name:                 "where full ref",
			args:                 []string{"where", "boards/1.2.0@silabs"},
			containsErrorMessage: "invalid version",
		},
		{
			name:                 "locate",
			args:                 []string{"locate", "x/9.*.9"},
			containsErrorMessage: "invalid version",
		},
	}
	utilAPI = util.NewUtilAPI()

	for _, theCase := range cases {
		t.Run(theCase.name, func(t *testing.T) {
			clearAllCommandLine()
			exitFn = func(int) {
				panic("exitFn called")
			}
			rootCmd.SetArgs(theCase.args)
			stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
				defer func() {
					if r := recover(); r != nil {
						if r != "exitFn called" {
							panic(r)
						}
					}
				}()
				_ = rootCmd.Execute()
			})
			out := stdout + stderr
			assert.Contains(t, out, theCase.containsErrorMessage)
		})
	}
}
