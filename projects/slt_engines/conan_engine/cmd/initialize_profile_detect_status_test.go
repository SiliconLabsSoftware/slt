/*******************************************************************************
 * @file
 * @brief Tests status messages from Conan profile detection.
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

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetProfileDetectStatusMsgAdditionalCases(t *testing.T) {
	tests := []struct {
		name       string
		output     string
		wantStatus string
		wantError  string
	}{
		{
			name:       "detected profile",
			output:     "Detecting profile\nSaving detected profile to C:/conan/profiles/default\nDone",
			wantStatus: "Saving detected profile to C:/conan/profiles/default",
		},
		{
			name:       "existing profile is success",
			output:     "ERROR: Profile default already exists",
			wantStatus: "ERROR: Profile default already exists",
		},
		{
			name:      "unexpected error",
			output:    "Preparing\nERROR: compiler detection failed",
			wantError: "ERROR: compiler detection failed",
		},
		{
			name:   "empty output",
			output: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, err := GetProfileDetectStatusMsg(tt.output)
			assert.Equal(t, tt.wantStatus, status)
			if tt.wantError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantError)
			}
		})
	}
}
