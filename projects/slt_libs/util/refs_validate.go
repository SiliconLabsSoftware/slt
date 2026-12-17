/*******************************************************************************
 * @file
 * @brief Validation of package reference syntax and identifiers.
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

// ValidatePackageRefs checks each entry in refs as an SLT package reference: either a bare id
// or id/version, where the version part (if present) must satisfy ValidateVersionAgainstSltSpec.
// Leading and trailing whitespace on each ref is ignored. An empty slice or nil is valid.
// The whole ref "*" is accepted (wildcard used elsewhere in the stack).
func (i *Util) ValidateRefs(refs []string) error {
	for _, ref := range refs {
		if err := i.validateOnePackageRef(ref); err != nil {
			return err
		}
	}
	return nil
}

func (i *Util) validateOnePackageRef(ref string) error {
	r := strings.TrimSpace(ref)
	if r == "" {
		return fmt.Errorf("invalid package id %q: empty", ref)
	}
	if r == "*" {
		return nil
	}
	if strings.ContainsAny(r, " \t\n\r") {
		return fmt.Errorf("invalid package id %q: must not contain whitespace", ref)
	}
	slash := strings.IndexByte(r, '/')
	if slash < 0 {
		return validatePackageRefID(r, ref)
	}
	id := r[:slash]
	ver := r[slash+1:]
	if id == "" {
		return fmt.Errorf("invalid package id %q: missing id before '/'", ref)
	}
	if ver == "" {
		return fmt.Errorf("invalid package id %q: missing version after '/'", ref)
	}
	if err := validatePackageRefID(id, ref); err != nil {
		return err
	}
	return i.ValidateVersionAgainstSltSpec(ver)
}

func validatePackageRefID(id string, original string) error {
	if id == "" {
		return fmt.Errorf("invalid package id %q: empty id", original)
	}
	for _, ch := range id {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '.' || ch == '_' || ch == '-' {
			continue
		}
		return fmt.Errorf("invalid package id %q: id contains invalid character %q", original, string(ch))
	}
	return nil
}
