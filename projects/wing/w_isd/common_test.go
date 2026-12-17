/*******************************************************************************
 * @file
 * @brief Tests reading ISD capture files and their event segments.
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

package w_isd

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func writeIsdFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	path := filepath.Join(slttestlib.TempDir(t), "fixture.isd")
	output, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(output)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCreateIsdSegment(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want IsdSegment
	}{
		{
			name: "six fields",
			raw:  "10:20:30:40:5:events.log",
			want: IsdSegment{RealTimeStart: 10, RealTimeEnd: 20, MicrosecondStart: 30, MicrosecondEnd: 40, EventCount: 5, FileName: "events.log"},
		},
		{
			name: "legacy four fields",
			raw:  "10:20:5:events.log",
			want: IsdSegment{RealTimeStart: 10, RealTimeEnd: 20, MicrosecondStart: -1, MicrosecondEnd: -1, EventCount: 5, FileName: "events.log"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := createIsdSegment(tt.raw)
			if err != nil {
				t.Fatalf("createIsdSegment() error = %v", err)
			}
			if *got != tt.want {
				t.Errorf("createIsdSegment() = %#v, want %#v", *got, tt.want)
			}
		})
	}
}

func TestCreateIsdSegmentErrors(t *testing.T) {
	tests := []struct {
		raw     string
		message string
	}{
		{raw: "1:2:3", message: "need 6 tokens"},
		{raw: "bad:2:3:file", message: "realTimeStart"},
		{raw: "1:bad:3:file", message: "realTimeEnd"},
		{raw: "1:2:bad:file", message: "count"},
		{raw: "1:2:bad:4:5:file", message: "microsecondStart"},
		{raw: "1:2:3:bad:5:file", message: "microsecondEnd"},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			_, err := createIsdSegment(tt.raw)
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Errorf("createIsdSegment() error = %v, want containing %q", err, tt.message)
			}
		})
	}
}

func TestOpenAndCloseIsdFile(t *testing.T) {
	path := writeIsdFixture(t, map[string]string{
		"segments.file": "10:20:30:40:5:first.log\n20:30:7:second.log\n",
		"info.file":     "realTime=12345\ndecryptorType=aes\nsecurityLevel=7\nstackId=99\n",
	})
	input, err := OpenIsdFile(path)
	if err != nil {
		t.Fatalf("OpenIsdFile() error = %v", err)
	}
	tempDir := input.TempDir
	if len(input.Segments) != 2 || input.TotalEvents() != 12 {
		t.Errorf("unexpected segments: %#v", input.Segments)
	}
	if input.RealTime != 12345 || input.DecryptorType != "aes" || input.SecurityLevel != 7 {
		t.Errorf("unexpected metadata: %#v", input)
	}
	// Characterizes the current case mismatch: stackId= is detected, but
	// parsing trims StackId= and therefore leaves StackId at its zero value.
	if input.StackId != 0 {
		t.Errorf("StackId = %d, want current behavior 0", input.StackId)
	}

	if err := CloseIsdFile(input); err != nil {
		t.Fatalf("CloseIsdFile() error = %v", err)
	}
	if input.TempDir != "" {
		t.Errorf("TempDir = %q after close, want empty", input.TempDir)
	}
	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Errorf("temporary directory still exists after close: %v", err)
	}
}

func TestOpenIsdFileWithoutOptionalFiles(t *testing.T) {
	path := writeIsdFixture(t, map[string]string{"payload.log": "unused"})
	input, err := OpenIsdFile(path)
	if err != nil {
		t.Fatalf("OpenIsdFile() error = %v", err)
	}
	t.Cleanup(func() { _ = CloseIsdFile(input) })
	if len(input.Segments) != 0 || input.TotalEvents() != 0 {
		t.Errorf("unexpected segments without segments.file: %#v", input.Segments)
	}
}

func TestOpenIsdFileRejectsMalformedSegment(t *testing.T) {
	path := writeIsdFixture(t, map[string]string{"segments.file": "not:a:valid:segment\n"})
	if _, err := OpenIsdFile(path); err == nil {
		t.Fatal("OpenIsdFile() accepted malformed segment data")
	}
}
