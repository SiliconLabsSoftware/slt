/*******************************************************************************
 * @file
 * @brief Formatting of running packages and their process information.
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
	"fmt"
	"strings"
)

// ProcessInfo holds top-level running process details for a package.
type ProcessInfo struct {
	Pid  int32  `json:"pid"`
	Name string `json:"name"`
}

// RunningPackage is used only for the Running API response (list/stop running processes).
// It is not persisted to local.json. Process info is runtime-only.
type RunningPackage struct {
	LocalPackage
	Processes []ProcessInfo `json:"processes,omitempty"`
}

// FormatRunningPackagesForDisplay returns a string listing packages and their processes
// (same format as the "running" prompt / error details).
func FormatRunningPackagesForDisplay(pkgs []RunningPackage) string {
	var b strings.Builder
	for _, pkg := range pkgs {
		fmt.Fprintf(&b, "  %s\n", pkg.IdVersion())
		for _, proc := range pkg.Processes {
			name := proc.Name
			if name == "" {
				name = "Process"
			}
			fmt.Fprintf(&b, "    %s (PID %d)\n", name, proc.Pid)
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}
