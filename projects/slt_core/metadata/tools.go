/*******************************************************************************
 * @file
 * @brief Comparison and storage of registered tool package metadata.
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

// ToolsPackage struct - represents package from ~/.silabs/tools.json
type ToolsPackage struct {
	Id      string `json:"id,omitempty"`
	Version string `json:"version,omitempty"`
	Path    string `json:"path,omitempty"`
	Type    string `json:"type,omitempty"`
}

// ToolsPackagesMap type - map of ToolsPackage objects
type ToolsPackagesMap map[string][]ToolsPackage

// Equal func
// compares two ToolsPackage objects
func (t *ToolsPackage) Equal(other ToolsPackage) bool {
	return t.Id == other.Id && t.Version == other.Version && t.Path == other.Path && t.Type == other.Type
}
