/*******************************************************************************
 * @file
 * @brief Tests the CLI entry point for the SLT Model Context Protocol server.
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

//Package cmd unit tests
package cmd

import (
	"bytes"
	"errors"
	"testing"

	mockCore "slt/slt_libs/mocks/core"
	mockUtil "slt/slt_libs/mocks/util"
	slttestlib "slt/slt_test_lib"

	"github.com/golang/mock/gomock"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPCmd_CoverageGaps(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "mcp command is registered and hidden",
			run: func(t *testing.T) {
				cmd, _, err := rootCmd.Find([]string{"mcp"})
				require.NoError(t, err)
				require.NotNil(t, cmd)
				assert.Equal(t, "mcp", cmd.Use)
				assert.True(t, cmd.Hidden)
				assert.Contains(t, cmd.Short, "MCP")
				assert.Contains(t, cmd.Long, "stdio")
			},
		},
		{
			name: "mcp Run exits when MCP server creation fails",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
				utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)
				origCore := coreAPI
				origUtil := utilAPI
				origJSON := argJsonOutput
				origExit := exitFn
				coreAPI = coreAPIMock
				utilAPI = utilAPIMock
				argJsonOutput = false
				t.Cleanup(func() {
					coreAPI = origCore
					utilAPI = origUtil
					argJsonOutput = origJSON
					exitFn = origExit
					clearAllCommandLine()
				})

				coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Return(errors.New("progress info unavailable"))

				exitCode := 0
				exitCalled := false
				exitFn = func(code int) {
					exitCalled = true
					exitCode = code
				}

				stderrBuf := &bytes.Buffer{}
				stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
					mcpCmd.SetOut(stderrBuf)
					mcpCmd.SetErr(stderrBuf)
					mcpCmd.Run(mcpCmd, nil)
				})

				assert.True(t, argJsonOutput, "mcp command forces JSON output")
				assert.True(t, exitCalled)
				assert.Equal(t, 1, exitCode)
				combined := stdout + stderr + stderrBuf.String()
				assert.Contains(t, combined, "Error creating MCP server")
				assert.Contains(t, combined, "progress info unavailable")
			},
		},
		{
			name: "mcp Run exits when runMcpServerFunc fails",
			run: func(t *testing.T) {
				clearAllCommandLine()
				ctrl := gomock.NewController(t)
				coreAPIMock := mockCore.NewMockCoreAPI(ctrl)
				utilAPIMock := mockUtil.NewMockUtilAPI(ctrl)
				origCore := coreAPI
				origUtil := utilAPI
				origJSON := argJsonOutput
				origExit := exitFn
				origRun := runMcpServerFunc
				coreAPI = coreAPIMock
				utilAPI = utilAPIMock
				argJsonOutput = false
				t.Cleanup(func() {
					coreAPI = origCore
					utilAPI = origUtil
					argJsonOutput = origJSON
					exitFn = origExit
					runMcpServerFunc = origRun
					clearAllCommandLine()
				})

				coreAPIMock.EXPECT().SetProgressInfo(gomock.Any()).Return(nil)
				runMcpServerFunc = func(_ *mcp.Server) error {
					return errors.New("stdio transport failed")
				}

				exitCode := 0
				exitCalled := false
				exitFn = func(code int) {
					exitCalled = true
					exitCode = code
				}

				stderrBuf := &bytes.Buffer{}
				stdout, stderr := slttestlib.StealOutErrAndReport(t, func() {
					mcpCmd.SetOut(stderrBuf)
					mcpCmd.SetErr(stderrBuf)
					mcpCmd.Run(mcpCmd, nil)
				})

				assert.True(t, argJsonOutput, "mcp command forces JSON output")
				assert.True(t, exitCalled)
				assert.Equal(t, 1, exitCode)
				combined := stdout + stderr + stderrBuf.String()
				assert.Contains(t, combined, "Error running MCP server")
				assert.Contains(t, combined, "stdio transport failed")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
}
