/*******************************************************************************
 * @file
 * @brief Tests capture of test output and creation of file fixtures.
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

package slttestlib

import (
	"io"
	"os"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Using both standard out/err and the color out/err, we write some test and we expect it is returned by
// the function, before confirming we didn't leave stdout/stderr in a bad state.
func TestStealOutErrAndReport(t *testing.T) {
	// get references to what the out/err used to be
	oldStdout := os.Stdout
	oldStderr := os.Stderr
	oldColourOut := color.Output
	oldColourErr := color.Error

	// mock out testing.T -- the passed testing is being tested, not part of our test!
	mockTesting := testing.T{}

	// do our test
	stdout, stderr := StealOutErrAndReport(&mockTesting, func() {
		os.Stdout.WriteString("forgotten jade")
		os.Stderr.WriteString("forgotten emerald")
		testWriteString(t, color.Output, " forgotten ruby")
		testWriteString(t, color.Error, " forgotten sapphire")
	})

	// ensure that stdout/stderr and color output are restored
	assert.Same(t, oldStdout, os.Stdout)
	assert.Same(t, oldStderr, os.Stderr)
	assert.Same(t, oldColourOut, color.Output)
	assert.Same(t, oldColourErr, color.Error)

	// ensure that our mock testing.T captured the expected output
	assert.Equal(t, "forgotten jade forgotten ruby", stdout)
	assert.Equal(t, "forgotten emerald forgotten sapphire", stderr)
}

// For writing to io.Writers full strings for testing when the underlying type doesn't expose anything
// more than the standard byte[] write.
func testWriteString(t *testing.T, w io.Writer, s string) {
	_, err := w.Write([]byte(s))
	require.NoError(t, err)
}

func TestWindowsPathUnix(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Single backslashed paths",
			input:    "C:\\path\\to\\file",
			expected: "C:/path/to/file",
		},
		{
			name:     "Double backslashed paths",
			input:    "D:\\\\another\\\\path\\\\to\\\\file",
			expected: "D:/another/path/to/file",
		},
		{
			name:     "No-op paths",
			input:    "noop/another/path/to/file",
			expected: "noop/another/path/to/file",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, MakeWindowsPathUnixSeparators(tc.input))
		})
	}
}
