//go:build !windows

/*******************************************************************************
 * @file
 * @brief Separation of Unix process stdout from the MCP protocol stream.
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
	"fmt"
	"io"
	"os"

	"golang.org/x/sys/unix"
	"slt/slt_libs/logger"
)

const stdoutFd = 1 // Unix stdout file descriptor

// setupStdoutCapture duplicates stdout for MCP protocol and redirects
// os.Stdout to a capture pipe. Returns the MCP writer and a cleanup function.
func setupStdoutCapture() (io.WriteCloser, func(), error) {
	// Duplicate the original stdout fd (1) before we redirect it
	// This preserves the real stdout for MCP protocol communication
	mcpStdoutFd, err := unix.Dup(stdoutFd)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to dup stdout: %w", err)
	}
	mcpStdout := os.NewFile(uintptr(mcpStdoutFd), "mcp-stdout")

	// Create a pipe to capture any stray stdout writes
	r, w, err := os.Pipe()
	if err != nil {
		mcpStdout.Close()
		return nil, nil, fmt.Errorf("failed to create stdout capture pipe: %w", err)
	}

	// Redirect fd 1 (stdout) to our capture pipe
	// This means os.Stdout and any direct fd 1 writes go to the pipe
	if err := unix.Dup2(int(w.Fd()), stdoutFd); err != nil {
		mcpStdout.Close()
		r.Close()
		w.Close()
		return nil, nil, fmt.Errorf("failed to redirect stdout: %w", err)
	}

	// Drain captured stdout to log file in background
	go func() {
		buf := make([]byte, 4096)
		for {
			n, readErr := r.Read(buf)
			if n > 0 {
				logger.Log("[stdout captured] " + string(buf[:n]))
			}
			if readErr != nil {
				break
			}
		}
	}()

	// Return cleanup function
	cleanup := func() {
		// Restore original stdout
		unix.Dup2(mcpStdoutFd, stdoutFd)
		mcpStdout.Close()
		w.Close()
		r.Close()
	}

	return mcpStdout, cleanup, nil
}
