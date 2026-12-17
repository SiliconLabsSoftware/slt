/*******************************************************************************
 * @file
 * @brief Capture of test output and creation of file fixtures.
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
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatih/color"
)

// functions related to helpful test mocking with io routines.

// Mocks the standard output and error and then calls the passed function. Anything sent to standard output and
// standard error will then be returned by this function (first return is standard output, second is standard error)
// If there are any errors stealing output, this will fail the test.
// The passed function may contain asserts and fail tests.
// Since color output is used in SLT, this will also mock out the color package's Output and Error
// to go to our mocks too. This does mean that some output may contain ANSI color schemes. If this complicates
// a test, the test should set color.NoColor and restore it with a defer.
func StealOutErrAndReport(t *testing.T, f func()) (string, string) {
	oldStdout := os.Stdout
	oldStderr := os.Stderr
	// capture our colour package output too
	oldColourOut := color.Output
	oldColourErr := color.Error

	// If everything else errors worst case this is just basically a no-op
	defer func() {
		os.Stdout = oldStdout
		os.Stderr = oldStderr
		color.Output = oldColourOut
		color.Error = oldColourErr
	}()

	// mock out
	mockStdoutR, mockStdoutW, err := os.Pipe()
	if err != nil {
		t.Fatalf("could not setup mock stdout: error creating stdout pipe: %v", err)
	}
	os.Stdout = mockStdoutW
	color.Output = mockStdoutW

	// mock error
	mockStderrR, mockStderrW, err := os.Pipe()
	if err != nil {
		t.Fatalf("could not setup mock stderr: error creating stderr pipe: %v", err)
	}
	os.Stderr = mockStderrW
	color.Error = mockStderrW

	// mocks are now set up. Call the function.
	f()

	// pull out the actual output and error and return to the caller
	mockStdoutW.Close()
	mockStderrW.Close()
	stdout, err := io.ReadAll(mockStdoutR)
	if err != nil {
		t.Fatalf("could not read standard out for test. %v", err)
	}
	stderr, err := io.ReadAll(mockStderrR)
	if err != nil {
		t.Fatalf("could not read standard error for test. %v", err)
	}

	return string(stdout), string(stderr)
}

// Creates the file at the given path, creating any directories as needed. If the file creation
// fails, this fails the test. otherwise, the file can be assumed to be created with the expected content
// in UTF-8 format at the given location.
func CreateTestFile(t *testing.T, path string, content string) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("could not create directory %q: %v", dir, err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("could not create test file %q: %v", path, err)
	}
}

// if the passed path is a windows style path (it has \ or \\ instead of /) this kills that and returns
// a unix form. Intended for tests that may otherwise have issues with cross-platform running due to path equality
// checks even if the path is semantically identical. Usage is to modify the paths in-place before using a form of
// equality checking.
// This is NOT about making a windows path a unix path. it's entirely about fixing separators that might get flipped
// in certain algorithms.
func MakeWindowsPathUnixSeparators(possibleWinPath string) string {
	firstPass := strings.ReplaceAll(possibleWinPath, "\\", "/")
	// If there were doubled up backslashes, we need to remove the converted double forward slashes
	return strings.ReplaceAll(firstPass, "//", "/")
}
