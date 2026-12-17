/*******************************************************************************
 * @file
 * @brief Tests formatting of running packages and their process information.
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

//Package metadata implementation
package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatRunningPackagesForDisplay(t *testing.T) {
	got := FormatRunningPackagesForDisplay(nil)
	assert.Empty(t, got)

	got = FormatRunningPackagesForDisplay([]RunningPackage{})
	assert.Empty(t, got)

	got = FormatRunningPackagesForDisplay([]RunningPackage{
		{
			LocalPackage: LocalPackage{Package: Package{Id: "sdm", Version: "0.101.4"}},
			Processes:    []ProcessInfo{{Pid: 82663, Name: "sdm-gui"}},
		},
	})
	assert.Contains(t, got, "  sdm/0.101.4")
	assert.Contains(t, got, "    sdm-gui (PID 82663)")

	// empty process name becomes "Process"
	got = FormatRunningPackagesForDisplay([]RunningPackage{
		{
			LocalPackage: LocalPackage{Package: Package{Id: "pkg", Version: "1.0.0"}},
			Processes:    []ProcessInfo{{Pid: 42, Name: ""}},
		},
	})
	assert.Contains(t, got, "  pkg/1.0.0")
	assert.Contains(t, got, "    Process (PID 42)")
}
