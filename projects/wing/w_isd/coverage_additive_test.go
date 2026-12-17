/*******************************************************************************
 * @file
 * @brief Tests validation of ISD capture inputs and segments.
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
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func TestAdditiveIsdResidualValidation(t *testing.T) {
	for _, test := range []struct {
		raw  string
		want string
	}{
		{"bad:2:3:4:5:file", "realTimeStart"},
		{"1:bad:3:4:5:file", "realTimeEnd"},
		{"1:2:3:4:bad:file", "count"},
	} {
		if _, err := createIsdSegment(test.raw); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("createIsdSegment(%q) error = %v, want %q", test.raw, err, test.want)
		}
	}

	input := createIsdInput("temporary", "input.isd")
	if input.TempDir != "temporary" || input.InputFile != "input.isd" || input.RealTime != 0 ||
		input.Segments == nil || input.TotalEvents() != 0 {
		t.Fatalf("createIsdInput = %#v", input)
	}

	notZip := filepath.Join(slttestlib.TempDir(t), "invalid.isd")
	slttestlib.CreateTestFile(t, notZip, "not a zip archive")
	if _, err := OpenIsdFile(notZip); err == nil {
		t.Fatal("OpenIsdFile unexpectedly accepted invalid archive")
	}
	if _, err := OpenIsdFile(filepath.Join(slttestlib.TempDir(t), "missing.isd")); err == nil {
		t.Fatal("OpenIsdFile unexpectedly accepted missing archive")
	}
}
