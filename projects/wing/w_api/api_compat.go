/*******************************************************************************
 * @file
 * @brief API version compatibility checks for Wing clients and servers.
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

package w_api

import (
	"fmt"
	"strconv"
	"strings"
)

// This file is hand-written. It contains the API compatibility rule from docs/versioning.md.

// parseSemver parses "MAJOR.MINOR.PATCH" with an optional "-prerelease" and "+build" suffix.
// Only major and minor are returned, since the compatibility rule does not need more.
func parseSemver(v string) (major int, minor int, err error) {
	s := strings.TrimSpace(v)
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return 0, 0, fmt.Errorf("invalid semantic version %q", v)
	}
	nums := make([]int, 3)
	for i, p := range parts {
		n, convErr := strconv.Atoi(p)
		if convErr != nil || n < 0 || strings.HasPrefix(p, "+") {
			return 0, 0, fmt.Errorf("invalid semantic version %q", v)
		}
		nums[i] = n
	}
	return nums[0], nums[1], nil
}

// IsApiCompatible checks whether a server exposing API version serverApi supports a client built
// against ApiVersion. A client built against X.Y.* is supported by any server exposing X.Z.*
// where Z >= Y. When the result is false, the returned string explains why. When it is true, the
// returned string is empty.
func IsApiCompatible(serverApi string) (bool, string) {
	return isApiCompatible(ApiVersion, serverApi)
}

func isApiCompatible(clientApi string, serverApi string) (bool, string) {
	cMajor, cMinor, err := parseSemver(clientApi)
	if err != nil {
		return false, fmt.Sprintf("Cannot parse client API version: %v", err)
	}
	sMajor, sMinor, err := parseSemver(serverApi)
	if err != nil {
		return false, fmt.Sprintf("Cannot parse server API version: %v", err)
	}
	if cMajor != sMajor {
		return false, fmt.Sprintf("API major version mismatch: server exposes %v, client was built against %v", serverApi, clientApi)
	}
	if sMinor < cMinor {
		return false, fmt.Sprintf("Server API version %v is older than the API version %v the client was built against; some calls may fail", serverApi, clientApi)
	}
	return true, ""
}
