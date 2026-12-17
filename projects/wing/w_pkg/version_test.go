/*******************************************************************************
 * @file
 * @brief Tests parsing and comparison of Wing package versions.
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

package w_pkg

import "testing"

func TestParseVersionAndCompare(t *testing.T) {
	latest, err := ParseVersion("latest")
	if err != nil {
		t.Fatalf("ParseVersion(latest) failed: %v", err)
	}
	alsoLatest, err := ParseVersion("latest")
	if err != nil {
		t.Fatalf("second ParseVersion(latest) failed: %v", err)
	}
	v1, err := ParseVersion("1.2.3")
	if err != nil {
		t.Fatalf("ParseVersion(1.2.3) failed: %v", err)
	}
	v2, err := ParseVersion("2.0.0")
	if err != nil {
		t.Fatalf("ParseVersion(2.0.0) failed: %v", err)
	}

	tests := []struct {
		name  string
		left  *WingVersion
		right *WingVersion
		want  int
	}{
		{name: "latest equals latest", left: latest, right: alsoLatest, want: 0},
		{name: "latest after semantic version", left: latest, right: v2, want: 1},
		{name: "semantic version before latest", left: v2, right: latest, want: -1},
		{name: "lower semantic version", left: v1, right: v2, want: -1},
		{name: "higher semantic version", left: v2, right: v1, want: 1},
		{name: "equal semantic version", left: v1, right: v1, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.left.Compare(test.right); got != test.want {
				t.Fatalf("Compare() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestParseVersionRejectsInvalidVersion(t *testing.T) {
	if _, err := ParseVersion("not-a-version"); err == nil {
		t.Fatal("ParseVersion accepted an invalid version")
	}
}
