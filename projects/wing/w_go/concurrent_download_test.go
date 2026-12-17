/*******************************************************************************
 * @file
 * @brief Tests selection of worker counts for parallel downloads.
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

package w_go

import "testing"

func TestCalculateOptimalWorkers(t *testing.T) {
	tests := []struct {
		name     string
		fileSize int64
		want     int
	}{
		{name: "empty", fileSize: 0, want: 1},
		{name: "below parallel threshold", fileSize: 2*MinChunkSize - 1, want: 1},
		{name: "minimum parallel size", fileSize: 2 * MinChunkSize, want: DefaultNumWorkers},
		{name: "scales by chunk", fileSize: 8 * MinChunkSize, want: 8},
		{name: "caps workers", fileSize: 100 * MinChunkSize, want: MaxNumWorkers},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calculateOptimalWorkers(tt.fileSize); got != tt.want {
				t.Errorf("calculateOptimalWorkers(%d) = %d, want %d", tt.fileSize, got, tt.want)
			}
		})
	}
}
