/*******************************************************************************
 * @file
 * @brief Parsing and comparison of Wing package versions.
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

package w_pkg

import "github.com/Masterminds/semver/v3"

type WingVersion struct {
	isLatest bool
	ver      *semver.Version
}

// Version parsing function
func ParseVersion(version string) (*WingVersion, error) {
	if version == "latest" {
		// Latest version. The ver stays nil.
		return &WingVersion{isLatest: true}, nil
	}

	ver, err := semver.NewVersion(version)
	if err != nil {
		return nil, err
	}
	return &WingVersion{ver: ver}, nil
}

// Version comparison function
func (v *WingVersion) Compare(other *WingVersion) int {
	if v.isLatest && other.isLatest {
		return 0
	} else if v.isLatest {
		return 1
	} else if other.isLatest {
		return -1
	}
	return v.ver.Compare(other.ver)
}
