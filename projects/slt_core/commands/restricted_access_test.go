/*******************************************************************************
 * @file
 * @brief Tests selection of access guidance for restricted packages.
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

package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
)

// withAuth pins isLoggedIn for the duration of the test. Used by restricted
// access tests here and install gate tests in install_test.go.
func withAuth(t *testing.T, loggedIn bool) {
	t.Helper()
	orig := isLoggedIn
	t.Cleanup(func() { isLoggedIn = orig })
	isLoggedIn = func() bool { return loggedIn }
}

func TestAdvertisedAccessMessage(t *testing.T) {
	tests := []struct {
		name       string
		loggedIn   bool
		contactUrl string
		expected   string
	}{
		{
			name:       "not logged in recommends login only",
			loggedIn:   false,
			contactUrl: "https://example.com/sales",
			expected:   "Run 'slt auth login' for access.",
		},
		{
			name:       "logged in with contact url recommends sales",
			loggedIn:   true,
			contactUrl: "https://example.com/sales",
			expected:   "Contact sales: https://example.com/sales",
		},
		{
			name:       "logged in without contact url falls back to generic sales text",
			loggedIn:   true,
			contactUrl: "",
			expected:   "Contact sales for access.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			withAuth(t, tc.loggedIn)
			p := &metadata.Package{
				RestrictedType: metadata.RestrictedAdvertised,
				ContactUrl:     tc.contactUrl,
			}
			assert.Equal(t, tc.expected, advertisedAccessMessage(p))
		})
	}
}

func TestAdvertisedAccessAction(t *testing.T) {
	tests := []struct {
		name           string
		loggedIn       bool
		restrictedType metadata.RestrictedType
		expected       string
	}{
		{
			name:           "advertised and not logged in -> login",
			loggedIn:       false,
			restrictedType: metadata.RestrictedAdvertised,
			expected:       restrictedActionLogin,
		},
		{
			name:           "advertised and logged in -> contact sales",
			loggedIn:       true,
			restrictedType: metadata.RestrictedAdvertised,
			expected:       restrictedActionContactSales,
		},
		{
			name:           "hidden gets no action",
			loggedIn:       true,
			restrictedType: metadata.RestrictedHidden,
			expected:       restrictedActionNone,
		},
		{
			name:           "unrestricted gets no action",
			loggedIn:       false,
			restrictedType: metadata.RestrictedNone,
			expected:       restrictedActionNone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			withAuth(t, tc.loggedIn)
			p := &metadata.Package{RestrictedType: tc.restrictedType}
			assert.Equal(t, tc.expected, advertisedAccessAction(p))
		})
	}
}
