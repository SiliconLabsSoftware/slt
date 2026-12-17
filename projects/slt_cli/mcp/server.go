/*******************************************************************************
 * @file
 * @brief Setup, tool registration, and startup of the SLT MCP server.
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
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"slt/wing/w_go"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"slt/slt_core/commands"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"slt/slt_libs/util"
)

const (
	mcpServerName    = "slt-mcp"
	mcpServerVersion = "0.0.1"
)

// Function variables for dependency injection (allows mocking in tests)
var (
	setupStdoutCaptureFn = setupStdoutCapture
	setLineConsumerFn    = w_go.SetLineConsumer
	serverRunFn          = func(server *mcp.Server, ctx context.Context, transport mcp.Transport) error {
		return server.Run(ctx, transport)
	}
	osStdin  io.ReadCloser = os.Stdin
	osStderr io.Writer     = os.Stderr
)

// sltToolDescription provides comprehensive documentation for the unified slt tool
const sltToolDescription = `Silicon Labs Tool (SLT) - Package manager for Silicon Labs development tools.

Commands (specify via "command" parameter):
- list: List available packages, their details, or dependencies
- install: Install packages by ID or from a recipe file
- uninstall: Uninstall packages by ID or reference
- launch: Launch an application by launch ID, or list launch entries (launchList: true)
- locate: Locate installed packages either globally or via .slconf context
- update: Update packages to the latest available version
- download: Download package metadata (supported for Conan packages only)
- running: Check which packages are currently running

Example usage:
- List all package IDs: {"command": "list", "packageIds": true}
- Install a package: {"command": "install", "refs": ["package-id/1.0.0"]}
- Locate installed packages: {"command": "locate"}
- Launch an app: {"command": "launch", "launchId": "my-app"}
- List launch entries: {"command": "launch", "launchList": true}
- List launch ids only: {"command": "launch", "launchList": true, "listMin": true} (JSON array when JSON output is enabled)`

// NewMCPServer creates and configures a new MCP server with the unified slt tool registered
func NewMCPServer(coreAPI commands.CoreAPI, utilAPI util.UtilAPI, version string) (*mcp.Server, error) {
	// Set the APIs for handlers
	SetCoreAPI(coreAPI)
	SetUtilAPI(utilAPI)

	// Set up a ProgressInfo with a consumer that redirects progress messages to the log file
	// This prevents progress messages (e.g., "Checking for running processes...", "Uninstalling...")
	// from being written to stdout and corrupting the MCP JSON protocol
	progressInfo := &metadata.ProgressInfo{
		ProgressConsumer: func(report metadata.ProgressReport) {
			if report.Label != "" {
				logger.Log("[MCP Progress] " + report.Label)
			}
		},
	}
	if err := coreAPI.SetProgressInfo(progressInfo); err != nil {
		return nil, fmt.Errorf("failed to set progress info: %w", err)
	}

	// Create the server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    mcpServerName,
		Version: version,
	}, nil)

	// Register the unified slt tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "slt",
		Description: sltToolDescription,
	}, handleSLT)

	return server, nil
}

// RunMCPServer runs the MCP server over stdio
func RunMCPServer(server *mcp.Server) error {
	// Set up logging to stderr (not stdout, which is for MCP protocol)
	log.SetOutput(osStderr)
	log.SetPrefix("[MCP] ")
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Set line consumer to redirect any w_go stdout to util.Log (log file)
	// This prevents any stdout from interfering with MCP protocol communication
	setLineConsumerFn(func(s string) {
		logger.Log(s)
	})

	// Set up stdout capture to redirect ALL stray stdout writes to the log file.
	// This works by:
	// 1. Duplicating fd 1 (stdout) to mcpStdout - preserves the original stdout for MCP
	// 2. Redirecting fd 1 to a capture pipe - so fmt.Printf and other direct writes go to log
	// 3. Using IOTransport with mcpStdout - MCP JSON goes to the original stdout
	mcpStdout, cleanup, err := setupStdoutCaptureFn()
	if err != nil {
		return fmt.Errorf("failed to set up stdout capture: %w", err)
	}
	defer cleanup()

	// Run the server using IOTransport with our preserved MCP stdout
	// This ensures MCP JSON goes to the real stdout while all other stdout is captured
	transport := &mcp.IOTransport{
		Reader: osStdin,
		Writer: mcpStdout,
	}
	if err := serverRunFn(server, context.Background(), transport); err != nil {
		return fmt.Errorf("MCP server error: %w", err)
	}

	return nil
}
