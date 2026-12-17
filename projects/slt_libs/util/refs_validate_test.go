/*******************************************************************************
 * @file
 * @brief Tests validation of package reference syntax and identifiers.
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

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidatePackageRefs(t *testing.T) {
	u := &Util{}

	assert.NoError(t, u.ValidateRefs(nil))
	assert.NoError(t, u.ValidateRefs([]string{}))

	cases := []struct {
		refs    []string
		isValid bool
	}{
		{[]string{"slc-cli"}, true},
		{[]string{"  slc-cli  "}, true},
		{[]string{"com.vendor.feature"}, true},
		{[]string{"slc_cli/1.2.3"}, true},
		{[]string{"pkg/1.2.3.*"}, false},
		{[]string{"pkg/~1.2"}, true},
		{[]string{"a", "b/2.0.0"}, true},
		{[]string{"*"}, true},

		{[]string{""}, false},
		{[]string{"   "}, false},
		{[]string{"pkg /1"}, false},
		{[]string{"pkg/"}, false},
		{[]string{"/1.2.3"}, false},
		{[]string{"pkg/^1"}, false},
		{[]string{"bad id"}, false},
		{[]string{"pkg@user"}, false},
		{[]string{"bad!"}, false},
	}
	for _, tc := range cases {
		err := u.ValidateRefs(tc.refs)
		if tc.isValid {
			assert.NoError(t, err, "refs %v", tc.refs)
		} else {
			assert.Error(t, err, "refs %v", tc.refs)
		}
	}
}
