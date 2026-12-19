/*******************************************************************************
 * @file
 * @brief Tests for Wing API version compatibility checks.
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

import "testing"

func TestIsApiCompatible(t *testing.T) {
	cases := []struct {
		client, server string
		ok             bool
	}{
		{"1.2.3", "1.2.3", true},
		{"1.2.3", "1.2.0", true},
		{"1.2.3", "1.3.0", true},
		{"1.2.3", "1.10.0", true},
		{"1.2.3", "1.1.9", false},
		{"1.2.3", "2.2.3", false},
		{"1.2.3", "0.9.0", false},
		{"1.0.0", "1.0.0-rc.1", true},
		{"1.0.0", "1.0.1+build.5", true},
		{"1.0.0", "", false},
		{"1.0.0", "1.0", false},
		{"1.0.0", "1.x.0", false},
		{"1.0.0", "1.-1.0", false},
		{"bogus", "1.0.0", false},
	}
	for _, c := range cases {
		ok, msg := isApiCompatible(c.client, c.server)
		if ok != c.ok {
			t.Errorf("client %q, server %q: expected %v, got %v (%s)", c.client, c.server, c.ok, ok, msg)
		}
		if ok && msg != "" {
			t.Errorf("client %q, server %q: compatible but got message %q", c.client, c.server, msg)
		}
		if !ok && msg == "" {
			t.Errorf("client %q, server %q: incompatible but no message", c.client, c.server)
		}
	}
}

func TestIsApiCompatibleUsesBuiltApiVersion(t *testing.T) {
	if ok, msg := IsApiCompatible(ApiVersion); !ok {
		t.Errorf("server at the client's own API version must be compatible: %s", msg)
	}
}
