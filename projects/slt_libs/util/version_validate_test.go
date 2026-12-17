/*******************************************************************************
 * @file
 * @brief Tests validation of SLT version syntax and range expressions.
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

func TestValidateVersionAgainstSltSpec(t *testing.T) {
	u := &Util{}

	cases := []struct {
		version string
		isValid bool
	}{
		// Spec table (Confluence): valid
		{"", true},
		{"~", true},
		{"~1", true},
		{"~1.2", true},
		{"~1.2.3", true},
		{"~1.2.3.4.5", true},
		{"~2.5.2-beta.2", true},
		{"1.2.3", true},
		{"1.2.3.4", true},
		{"1.2.3-full_qualifier", true},
		{"6.0.1-beta.13", true},
		{"1.2.3.4-full_qualifier", true},
		{"1.2.3.full_qualifier", true},
		{"1.2.3.4.full_qualifier", true},
		{"1.my_string.2", true},
		{" ~1.2.3", true},
		{"~1.2.3 ", true},

		// Spec table (Confluence): invalid
		{"1.*.3", false},
		{"1.2.3-*", false},
		{"1.2.3-beta*", false},
		{"1.2.3.*", false},
		{"my_string.2.3", false},
		{"my_string", false},
		{"1_my_string", false},
		{"^ 1.2.3", false},
		{"1.2.3-my^string", false},
		{"1.2.my&string", false},
		{"> 1.2.3", false},
		{">= 1.2.3", false},
		{"> 1.2.3 >= 1.2.3", false},
		{"1.2.my string.4", false},
		{"~ 1.2.3", false},

		// '~' only as first character (rule 8)
		{"1~2", false},
		{"~~1", false},
		{"1.2.3-a~b", false},

		// Empty / tilde-only (extra)
		{"  ", true},
		{" ~ ", true},

		// Pure numeric
		{"1", true},
		{"1.2", true},
		{"1.2.3", true},
		{"1.2.3.4", true},
		{"1.2.3.4.5", true},
		{"0.0.0", true},
		{"10.20.30", true},
		{"999.999.999.999", true},

		// Tilde + numeric
		{"~1.2.3.4", true},
		{"~0.0.0", true},
		{"~1.1.0", true},

		// Tilde + semver prerelease (same rules as non-tilde)
		{"~6.0.1-beta.13", true},
		{"~1.0.0-alpha.1", true},

		// Tilde invalid
		{"~abc", false},
		{"~1.2.abc", false},
		{"~1.2.3.abc", false},
		{"~1.2.3-", false},
		{"~1.2.", false},
		{"~.", false},
		{"~1..2", false},

		// Semver-style dash qualifier
		{"1.2.3-alpha", true},
		{"1.2.3-beta1", true},
		{"1.2.3-rc_1", true},
		{"1.2.3-SNAPSHOT", true},
		{"1.2.3.4-qualifier", true},
		{"1.0.0-pre-release", true},
		{"1.2.3-a_b-c", true},
		{"6.0.1-beta.13", true},
		{"1.0.0-alpha.1", true},

		// Semver-style dash qualifier invalid
		{"1.2.3-", false},
		{"1.2.3-qual!fier", false},
		{"1.2.3-qual fier", false},
		{"abc-qualifier", false},
		{"1.2.abc-qualifier", false},
		{"6.0.0-*", false},

		// OSGi-style dot qualifier
		{"1.2.3.qualifier", true},
		{"1.2.3.rc1", true},
		{"1.2.3.4.qualifier", true},
		{"1.2.3.RELEASE", true},
		{"1.2.3.v20250101", true},
		{"12.2.rel1", true},
		{"1.mystring", true},
		{"mystring", false},
		{"2mystring", false},
		{"mystring.2", false},

		// OSGi-style dot qualifier invalid
		{"abc.def", false},
		{"1.abc.2.qualifier", true},
		{"1.2.qual.3", true},

		// Wildcard in version string (rejected)
		{"1.2.3.*", false},
		{"1.2.3.4.*", false},
		{"1.*", false},
		{"1.2.*", false},
		{"*", false},
		{"abc.*", false},
		{"1.2.abc.*", false},

		// Explicit range operators (allowed: >, >=, <, <=, ~)
		{">1.2.3", true},
		{">=1.2.3", true},
		{"<1.2.3", true},
		{"<=1.2.3", true},
		{">0", true},
		{"<0", true},
		{">=0.0.1", true},
		{"<=999.999.999", true},
		{">=1.2.3-beta.1", true},
		{"<1.2.3.4", true},
		{">1.2.3.qualifier", true},

		// Two range expressions separated by a single space
		{">=3.0.5 <4.0.0", true},
		{">3.0.5 <=4.0.0", true},
		{">=1.0 <=2.0", true},
		{"1.2.3 2.3.4", true},
		{" >=3.0.5 <4.0.0 ", true},
		{">=1.2.3-beta <4.0.0-rc.1", true},

		// '~' cannot be combined with comparison operators in a compound range
		{"~1.1.0 <1.1.1", false},
		{"~1.2.3 <4.0.0", false},
		{"~1.2.3 <=4.0.0", false},
		{"~1.2.3 >2.0.0", false},
		{"~1.2.3 >=2.0.0", false},
		{">=1.2.3 ~2.0.0", false},
		{"<1.2.3 ~0.5.0", false},

		// '^' operator stays disallowed
		{"^1.2.3", false},

		// Operator without an attached version
		{">=", false},
		{">", false},
		{"<", false},
		{"<=", false},
		{">= ", false},

		// Space between operator and version is still invalid
		{"> 1.2.3", false},
		{">= 1.2.3", false},
		{"< 1.2.3", false},
		{"<= 1.2.3", false},

		// More than two range expressions / more than one space
		{">=1.0 <2.0 <3.0", false},
		{">=1.0  <2.0", false},

		// Mixing or repeating operators
		{">=~1.2.3", false},
		{"<=~1.2.3", false},
		{"~>=1.2.3", false},
		{">>1.2.3", false},
		{"><1.2.3", false},
		{">=1.2.3<4.0.0", false},

		// Disallowed characters within a range
		{">=1.2.*", false},
		{">=@1.2.3", false},
		{">=1.2.3^", false},

		// Whitespace trimming (leading/trailing only)
		{"  1.2.3  ", true},

		// Internal whitespace (non-space) rejected
		{"1.2.3. *", false},
		{"1 .2.3", false},
		{"1.2.3 .4", false},
		{"1.2.3\t.*", false},
		{">=1.2.3\t<4.0.0", false},

		// Edge cases
		{".", false},
		{"..", false},
		{"1.", false},
		{".1", false},
		{"1..2", false},
		{"abc", false},
		{"abc.def.ghi", false},
		{"/1.2.3", false},
		{"1.2.3/", false},
		{"@1.2.3", false},

		// Custom: compound/range expressions and embedded @
		{"~1.1.0 <1.1.1@silabs", false},
		{"~1.1.0@silabs", false},

		// SemVer build metadata (suffix stripped, then core validated)
		{"1.2.3+456", true},
		{"1.2.3+", false},
		{"+456", false},
		{"1.2.3++1", false},
		{"1.2.3+456+789", false},
		{"1.2.3+foo_bar", false},
		{"1.2.3+.", false},
		{"1.2.3+456.", false},
	}

	for _, tc := range cases {
		err := u.ValidateVersionAgainstSltSpec(tc.version)
		if tc.isValid {
			assert.NoError(t, err, "expected %q to be valid", tc.version)
		} else {
			assert.Error(t, err, "expected %q to be invalid", tc.version)
		}
	}
}

func TestValidateVersion_ErrorMessagesIncludeInput(t *testing.T) {
	u := &Util{}
	cases := []string{"^1.0", "~abc", "1.2.3-", "1.abc.*", ">= 1.2.3", ">=~1.2.3", ">=1.0 <2.0 <3.0"}
	for _, v := range cases {
		err := u.ValidateVersionAgainstSltSpec(v)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), v, "error message should contain the original input %q", v)
	}
}

func TestValidateVersion_CaretOperatorErrorMessage(t *testing.T) {
	u := &Util{}
	inputs := []string{"^1.2.3", "^ 1.2.3", "1.2.3^"}
	for _, v := range inputs {
		err := u.ValidateVersionAgainstSltSpec(v)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "'^'", "error for %q should mention the '^' operator", v)
	}
}

func TestValidateVersion_ExplicitRanges(t *testing.T) {
	u := &Util{}

	valid := []string{
		">=3.0.5 <4.0.0",
		">3.0.5",
		">=3.0.5",
		"<4.0.0",
		"<=4.0.0",
		"~3.0.5",
		">=1.2.3-beta.1 <2.0.0",
		">=0 <1000",
	}
	for _, v := range valid {
		err := u.ValidateVersionAgainstSltSpec(v)
		assert.NoError(t, err, "expected %q to be valid", v)
	}

	invalid := []string{
		"^1.2.3",
		"> 1.2.3",
		">= 1.2.3",
		">=",
		">=~1.2.3",
		">=1.0 <2.0 <3.0",
		">=1.0  <2.0",
		">=1.2.*",
		">=@1.2.3",
		"~1.1.0 <1.1.1",
		"~1.2.3 >=4.0.0",
		">=1.2.3 ~2.0.0",
	}
	for _, v := range invalid {
		err := u.ValidateVersionAgainstSltSpec(v)
		assert.Error(t, err, "expected %q to be invalid", v)
	}
}
