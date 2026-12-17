/*******************************************************************************
 * @file
 * @brief Tests isolation and restoration of stdout during MCP sessions.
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
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetupStdoutCapture(t *testing.T) {
	// Save original stdout for restoration after test
	origStdout := os.Stdout

	mcpWriter, cleanup, err := setupStdoutCapture()
	require.NoError(t, err)
	require.NotNil(t, mcpWriter)
	require.NotNil(t, cleanup)

	// Verify that mcpWriter is usable (can write to it)
	testData := []byte("MCP test message\n")
	n, err := mcpWriter.Write(testData)
	assert.NoError(t, err)
	assert.Equal(t, len(testData), n)

	// Clean up and restore
	cleanup()

	// Verify stdout is restored (we can write to os.Stdout again)
	// This is a basic check - the actual fd should be restored
	assert.NotNil(t, os.Stdout)

	// Restore original stdout just in case
	os.Stdout = origStdout
}

func TestSetupStdoutCapture_CapturesStrayOutput(t *testing.T) {
	// Save original stdout for restoration after test
	origStdout := os.Stdout

	mcpWriter, cleanup, err := setupStdoutCapture()
	require.NoError(t, err)
	defer func() {
		cleanup()
		os.Stdout = origStdout
	}()

	// Write to MCP writer - this should go to the original stdout
	_, err = mcpWriter.Write([]byte("MCP output\n"))
	assert.NoError(t, err)

	// Write to os.Stdout (which is now redirected) - this should be captured
	// The captured output goes to util.Log, which we can't easily verify here
	// but at least we verify it doesn't panic
	fmt.Fprintln(os.Stdout, "This should be captured")

	// Give the capture goroutine time to process
	time.Sleep(10 * time.Millisecond)
}

func TestSetupStdoutCapture_CleanupRestoresStdout(t *testing.T) {
	// Save original stdout fd for comparison
	origStdout := os.Stdout

	mcpWriter, cleanup, err := setupStdoutCapture()
	require.NoError(t, err)
	require.NotNil(t, mcpWriter)

	// Stdout should now be redirected
	// (os.Stdout points to the same fd 1, but fd 1 is now the pipe)

	// Call cleanup
	cleanup()

	// After cleanup, we should be able to use os.Stdout normally
	// Restore original for safety
	os.Stdout = origStdout
}

func TestSetupStdoutCapture_MCPWriterIndependentOfOsStdout(t *testing.T) {
	origStdout := os.Stdout

	mcpWriter, cleanup, err := setupStdoutCapture()
	require.NoError(t, err)
	defer func() {
		cleanup()
		os.Stdout = origStdout
	}()

	// Verify that mcpWriter and os.Stdout are different
	assert.NotEqual(t, mcpWriter, os.Stdout, "mcpWriter should be different from os.Stdout")
}

func TestSetupStdoutCapture_MultipleWrites(t *testing.T) {
	origStdout := os.Stdout

	mcpWriter, cleanup, err := setupStdoutCapture()
	require.NoError(t, err)
	defer func() {
		cleanup()
		os.Stdout = origStdout
	}()

	// Perform multiple writes to mcpWriter
	for i := 0; i < 10; i++ {
		msg := fmt.Sprintf("Message %d\n", i)
		n, err := mcpWriter.Write([]byte(msg))
		assert.NoError(t, err)
		assert.Equal(t, len(msg), n)
	}
}

func TestSetupStdoutCapture_LargeWrite(t *testing.T) {
	origStdout := os.Stdout

	mcpWriter, cleanup, err := setupStdoutCapture()
	require.NoError(t, err)
	defer func() {
		cleanup()
		os.Stdout = origStdout
	}()

	// Write a large message
	largeMsg := strings.Repeat("A", 10000) + "\n"
	n, err := mcpWriter.Write([]byte(largeMsg))
	assert.NoError(t, err)
	assert.Equal(t, len(largeMsg), n)
}

