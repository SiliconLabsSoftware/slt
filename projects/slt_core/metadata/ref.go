/*******************************************************************************
 * @file
 * @brief Construction of package references from IDs and versions.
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

//Package metadata implementation
package metadata

import (
	"fmt"
	"strings"
)

// Ref struct, contains id and version
type Ref struct {
	Id      string
	Version string
}

// IdVersion returns the id and version as a string
func (r *Ref) IdVersion() string {
	if r.Version != "" {
		return fmt.Sprintf("%s/%s", r.Id, r.Version)
	}
	return r.Id
}

// MakeRef func - converts id/version into Ref; version might be missed
func MakeRef(s string) (*Ref, error) {
	if s == "" {
		return nil, fmt.Errorf("cannot make ref from empty string")
	}
	data := strings.Split(s, "/")
	if len(data) == 1 {
		return &Ref{Id: s}, nil
	} else if len(data) == 2 {
		return &Ref{Id: data[0], Version: data[1]}, nil
	}
	return nil, fmt.Errorf("wrong string to make ref: %s", s)
}
