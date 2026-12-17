/*******************************************************************************
 * @file
 * @brief The CLI entry point for the SLT Model Context Protocol server.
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

//Package cmd implementation
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"slt/slt_cli/mcp"
)

var runMcpServerFunc = mcp.RunMCPServer

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Start MCP server",
	Long:  `Start the Model Context Protocol (MCP) server for AI assistant integration. The server communicates via stdio using JSON-RPC 2.0.`,
	Run: func(cmd *cobra.Command, args []string) {
		// MCP uses JSON-only output
		argJsonOutput = true

		// Create the MCP server
		server, err := mcp.NewMCPServer(coreAPI, utilAPI, sltVersion)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating MCP server: %v\n", err)
			exitFn(1)
			return
		}

		// Run the server (this blocks until client disconnects)
		if err := runMcpServerFunc(server); err != nil {
			fmt.Fprintf(os.Stderr, "Error running MCP server: %v\n", err)
			exitFn(1)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(mcpCmd)
	mcpCmd.Hidden = true // Hidden from help and usage output
}
