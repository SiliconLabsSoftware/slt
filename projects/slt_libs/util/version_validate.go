/*******************************************************************************
 * @file
 * @brief Validation of SLT version syntax and range expressions.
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

//Package util implementation
package util

import (
	"fmt"
	"strings"
)

// ValidateVersionAgainstSltSpec validates an SLT version-compatibility expression.
// The spec is here https://confluence.silabs.com/spaces/SS/pages/468749596/SLT+Lock+and+Recipe+Files
//
// Rules enforced (in addition to the examples below):
//
//  1. Only these characters are allowed anywhere in the version: ASCII letters, digits, ~, _, -, .,
//     and the range operator characters '>' and '<' (at the start of a range expression).
//     A trailing SemVer '+' build suffix (e.g. "1.2.3+456") is accepted and ignored for this check.
//     Identifiers are [0-9A-Za-z-]+ separated by '.'; a second '+', '_', or an empty identifier is rejected.
//  2. Core version levels (major, minor, patch, micro, sub-micro, …) are separated by '.'.
//  3. A prerelease suffix starts at the first '-' (the remainder is one label, which may contain
//     '.' and '-'). When there is no '-', only '.' separates segments (each segment follows rule 5).
//  4. The major version (first dot-separated segment, or the first segment after '~') must be numeric.
//  5. After the major, each '.'-separated segment may be all-numeric or a non-empty string built
//     from allowed characters; '~…' and the dot-separated part before the first '-' must be
//     numeric-only.
//  6. There may be any number of dot-separated levels (numeric and/or string segments) before a
//     '-' prerelease, when present.
//  7. Leading and trailing whitespace is trimmed.
//     A single internal space is allowed to combine exactly two range expressions, for example
//     ">=3.0.5 <4.0.0" or "~1.1.0 <1.1.1". More than one space or any other whitespace character
//     (tab, newline, carriage return) is rejected.
//  8. '~' may appear at most once per range expression and only as the first character
//     (compatibility prefix), not in qualifiers or other segments.
//  9. A range expression may optionally start with one of the operators '>', '>=', '<', '<=', '~'.
//     The operator must be immediately followed by the version (no space between). The '^'
//     operator is not allowed. Operators cannot be combined within a single expression (e.g.
//     ">=~1.2.3" is rejected). '~' cannot be combined with any comparison operator across the
//     two expressions either (e.g. "~1.1.0 <1.1.1" and ">=1.2.3 ~2.0.0" are rejected).
//
// Examples (valid: yes):
//
//	""                    -> empty string
//	"~"                   -> compatible with everything
//	"~1", "~1.2", "~1.2.3", "~1.2.3.4.5", "~2.5.2-beta.2"
//	"1.2.3", "1.2.3.4"
//	"1.2.3+456"                      -> SemVer build metadata (suffix ignored here)
//	"1.2.3-full_qualifier"           -> standard semver prerelease
//	"6.0.1-beta.13"                  -> standard semver prerelease
//	"1.2.3.4-full_qualifier"         -> any number of numeric levels plus prerelease
//	"1.2.3.full_qualifier"           -> strings allowed after the major version
//	"1.2.3.4.full_qualifier"
//	"1.my_string.2"                  -> strings allowed after the major version
//	" ~1.2.3", "~1.2.3 "             -> leading/trailing whitespace trimmed
//	">1.2.3", ">=1.2.3", "<1.2.3", "<=1.2.3"  -> single explicit range
//	">=3.0.5 <4.0.0"                 -> two ranges separated by a single space
//	">=1.2.3-beta <4.0.0-rc.1"       -> ranges with prerelease qualifiers
//
// Examples (valid: no):
//
//	"1.*.3", "1.2.3-*", "1.2.3-beta*", "1.2.3.*"   -> '*' is not allowed
//	"my_string.2.3", "my_string", "1_my_string"     -> major version must be numeric
//	"^1.2.3", "^ 1.2.3", "1.2.3-my^string"          -> '^' is not allowed
//	"1.2.my&string"                                 -> '&' is not allowed
//	"> 1.2.3", ">= 1.2.3"                           -> operator must be attached to the version
//	"> 1.2.3 >= 1.2.3", ">=1.0 <2.0 <3.0"            -> at most two range expressions are allowed
//	">=1.2.3  <4.0.0"                               -> only a single space between range expressions
//	">=~1.2.3"                                      -> operators cannot be combined
//	"~1.1.0 <1.1.1", ">=1.2.3 ~2.0.0"               -> '~' cannot be combined with >, >=, <, <=
//	"1.2.my string.4"                              -> internal space outside of range separation
//	"~ 1.2.3"                                       -> '~' operator must be attached to the version
//	"1~2", "~~1", "1.2.3-a~b"                       -> '~' only as first character (rule 8)
//
// Important notes:
//
//   - This function validates only the allowed SLT-style input shapes; Conan-style ".*" wildcards
//     in the version string are not accepted.
//   - It is not a general Conan version-range parser.
func (i *Util) ValidateVersionAgainstSltSpec(version string) error {
	v := strings.TrimSpace(version)

	if v == "" || v == "~" {
		return nil
	}

	if strings.ContainsAny(v, "\t\n\r") {
		return fmt.Errorf("invalid version %q: must not contain whitespace other than a single separating space", version)
	}

	if strings.ContainsRune(v, '*') {
		return fmt.Errorf("invalid version %q: wildcard (*) is not allowed", version)
	}

	if strings.ContainsRune(v, '^') {
		return fmt.Errorf("invalid version %q: range operator '^' is not allowed (allowed: >, >=, <, <=, ~)", version)
	}

	// A single internal space is allowed to combine exactly two range expressions.
	parts := strings.Split(v, " ")
	if len(parts) > 2 {
		return fmt.Errorf("invalid version %q: at most two range expressions separated by a single space are allowed", version)
	}
	// The '~' (compatibility) operator cannot be combined with comparison operators in a compound
	// range expression. For example, "~1.1.0 <1.1.1" and ">=1.2.3 ~2.0.0" are rejected.
	if len(parts) == 2 {
		tildeCount, cmpCount := 0, 0
		for _, p := range parts {
			switch {
			case strings.HasPrefix(p, "~"):
				tildeCount++
			case strings.HasPrefix(p, ">="), strings.HasPrefix(p, "<="),
				strings.HasPrefix(p, ">"), strings.HasPrefix(p, "<"):
				cmpCount++
			}
		}
		if tildeCount > 0 && cmpCount > 0 {
			return fmt.Errorf("invalid version %q: '~' cannot be combined with comparison operators (>, >=, <, <=)", version)
		}
	}
	for _, p := range parts {
		if p == "" {
			return fmt.Errorf("invalid version %q: empty range expression", version)
		}
		if err := validateSltRangeExpression(p, version); err != nil {
			return err
		}
	}
	return nil
}

// validateSltRangeExpression validates a single range expression: optionally prefixed with one of
// '>', '>=', '<', '<=' and followed by a core SLT version (which itself may start with '~').
func validateSltRangeExpression(p, original string) error {
	rest := p
	hadRangeOp := false
	switch {
	case strings.HasPrefix(rest, ">="), strings.HasPrefix(rest, "<="):
		rest = rest[2:]
		hadRangeOp = true
	case strings.HasPrefix(rest, ">"), strings.HasPrefix(rest, "<"):
		rest = rest[1:]
		hadRangeOp = true
	}
	if hadRangeOp {
		if rest == "" {
			return fmt.Errorf("invalid version %q: missing version after range operator", original)
		}
		if rest[0] == '~' {
			return fmt.Errorf("invalid version %q: range operator cannot be combined with '~'", original)
		}
	}
	if strings.ContainsAny(rest, "<>") {
		return fmt.Errorf("invalid version %q: unexpected range operator inside %q", original, p)
	}
	return validateSltCoreVersion(rest, original)
}

// validateSltCoreVersion validates the version portion of a single range expression (after any
// leading '>', '>=', '<', '<=' has been stripped). The input may still start with '~'.
func validateSltCoreVersion(v, original string) error {
	if v == "" {
		return fmt.Errorf("invalid version %q: empty version", original)
	}

	core, build, hasBuild := strings.Cut(v, "+")
	if hasBuild {
		if err := requireValidSemverBuild(build, original); err != nil {
			return err
		}
		if core == "" {
			return fmt.Errorf("invalid version %q: empty version", original)
		}
		v = core
	}

	if strings.ContainsRune(v, '~') {
		if v[0] != '~' || strings.Count(v, "~") != 1 {
			return fmt.Errorf("invalid version %q: '~' is only allowed as the first character", original)
		}
	}

	if err := validateSltVersionCharset(v, original); err != nil {
		return err
	}

	// Tilde form: "~1", "~1.2", "~1.2.3", "~1.2.3.4.5", "~2.5.2-beta.2", ...
	// Core before the first '-' must be dot-separated numeric segments; remainder is prerelease (rule 3).
	if v[0] == '~' {
		rest := v[1:]
		if dashIdx := strings.IndexByte(rest, '-'); dashIdx >= 0 {
			if err := requireAllNumericSegments(rest[:dashIdx], original); err != nil {
				return err
			}
			return requireValidQualifier(rest[dashIdx+1:], original)
		}
		return requireAllNumericSegments(rest, original)
	}

	// Semver-style qualifier: "1.2.3-qualifier", "1.2.3.4-qualifier"
	if dashIdx := strings.IndexByte(v, '-'); dashIdx >= 0 {
		if err := requireAllNumericSegments(v[:dashIdx], original); err != nil {
			return err
		}
		return requireValidQualifier(v[dashIdx+1:], original)
	}

	// Dot-separated form: major must be numeric; further segments may be numeric or non-empty
	// strings of allowed characters (e.g. "1.my_string.2", "1.2.3.qualifier").
	segments := strings.Split(v, ".")
	if len(segments) == 0 {
		return fmt.Errorf("invalid version %q: expected at least one segment", original)
	}
	if segments[0] == "" {
		return fmt.Errorf("invalid version %q: must start with a numeric segment", original)
	}
	if !isAllDigits(segments[0]) {
		return fmt.Errorf("invalid version %q: must start with a numeric segment", original)
	}
	for i := 1; i < len(segments); i++ {
		seg := segments[i]
		if seg == "" {
			return fmt.Errorf("invalid version %q: empty segment", original)
		}
		if isAllDigits(seg) {
			continue
		}
		if err := requireValidQualifier(seg, original); err != nil {
			return err
		}
	}
	return nil
}

func validateSltVersionCharset(v string, original string) error {
	for _, ch := range v {
		if !isAllowedSltVersionRune(ch) {
			return fmt.Errorf("invalid version %q: contains disallowed character %q", original, string(ch))
		}
	}
	return nil
}

func isAllowedSltVersionRune(ch rune) bool {
	if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
		return true
	}
	switch ch {
	case '~', '_', '-', '.':
		return true
	default:
		return false
	}
}

func requireAllNumericSegments(dotSeparated string, original string) error {
	if dotSeparated == "" {
		return fmt.Errorf("invalid version %q: expected numeric segments", original)
	}
	for _, seg := range strings.Split(dotSeparated, ".") {
		if !isAllDigits(seg) {
			return fmt.Errorf("invalid version %q: segment %q is not numeric", original, seg)
		}
	}
	return nil
}

func requireValidQualifier(q string, original string) error {
	if q == "" {
		return fmt.Errorf("invalid version %q: qualifier must not be empty", original)
	}
	for _, ch := range q {
		if !isAllowedSltVersionRune(ch) {
			return fmt.Errorf("invalid version %q: contains disallowed character %q", original, string(ch))
		}
	}
	return nil
}

func requireValidSemverBuild(build, original string) error {
	if build == "" {
		return fmt.Errorf("invalid version %q: build metadata must not be empty", original)
	}
	if strings.ContainsRune(build, '+') {
		return fmt.Errorf("invalid version %q: contains disallowed character %q", original, "+")
	}
	for _, seg := range strings.Split(build, ".") {
		if seg == "" {
			return fmt.Errorf("invalid version %q: empty build metadata identifier", original)
		}
		for _, ch := range seg {
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' {
				continue
			}
			return fmt.Errorf("invalid version %q: contains disallowed character %q", original, string(ch))
		}
	}
	return nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}
