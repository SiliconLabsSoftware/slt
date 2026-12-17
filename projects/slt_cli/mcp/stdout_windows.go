//go:build windows

/*******************************************************************************
 * @file
 * @brief Separation of Windows process stdout from the MCP protocol stream.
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
	"slt/slt_libs/logger"
	"sync"

	"golang.org/x/sys/windows"
)

// setupStdoutCapture duplicates stdout for MCP protocol and redirects
// os.Stdout to a capture pipe. Returns the MCP writer and a cleanup function.
func setupStdoutCapture() (io.WriteCloser, func(), error) {
	// Get the current stdout handle
	originalStdout := os.Stdout
	stdoutHandle := windows.Handle(originalStdout.Fd())

	// Duplicate the stdout handle for MCP protocol
	var mcpStdoutHandle windows.Handle
	currentProcess := windows.CurrentProcess()
	err := windows.DuplicateHandle(
		currentProcess,
		stdoutHandle,
		currentProcess,
		&mcpStdoutHandle,
		0,
		true,
		windows.DUPLICATE_SAME_ACCESS,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to duplicate stdout handle: %w", err)
	}
	mcpStdout := os.NewFile(uintptr(mcpStdoutHandle), "mcp-stdout")

	// Create a pipe to capture any stray stdout writes
	r, w, err := os.Pipe()
	if err != nil {
		mcpStdout.Close()
		return nil, nil, fmt.Errorf("failed to create stdout capture pipe: %w", err)
	}

	// Redirect stdout to our capture pipe
	err = windows.SetStdHandle(windows.STD_OUTPUT_HANDLE, windows.Handle(w.Fd()))
	if err != nil {
		mcpStdout.Close()
		r.Close()
		w.Close()
		return nil, nil, fmt.Errorf("failed to redirect stdout: %w", err)
	}

	// Also update os.Stdout to use the pipe
	os.Stdout = w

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
	var cleanupOnce sync.Once
	cleanup := func() {
		cleanupOnce.Do(func() {
			// Restore the original handle instead of the duplicate that is about
			// to be closed.
			windows.SetStdHandle(windows.STD_OUTPUT_HANDLE, stdoutHandle)
			os.Stdout = originalStdout
			w.Close()
			r.Close()
			mcpStdout.Close()
		})
	}

	return mcpStdout, cleanup, nil
}
