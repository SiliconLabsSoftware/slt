/*******************************************************************************
 * @file
 * @brief Registered SDK and extension package representations.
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

package metadata

const (
	SDKLtsTagsKey    = "sdkLtsTags"
	SDKLtsTagKey     = "sdkLtsTag"
	ReleaseStreamKey = "releaseStream"
	UserKey          = "user"
)

// SDKPackage is the package shape persisted in sdks.json for external SDK discovery.
type SDKPackage struct {
	Id             string            `json:"id"`
	Version        string            `json:"version"`
	Label          string            `json:"label"`
	Description    string            `json:"description"`
	Icon           string            `json:"icon"`
	PackageType    string            `json:"packageType"`
	SltPropertyMap map[string]string `json:"sltPropertyMap"`
	InstallerType  string            `json:"installerType"`
	Installations  []string          `json:"installations"`
	Dependencies   []SDKPackage      `json:"dependencies"`
	Path           string            `json:"path"`
	SubPackage     bool              `json:"subPackage"`
	Hidden         bool              `json:"hidden"`
	UserAdded      bool              `json:"userAdded"`
	// Restricted-access fields are carried in-memory only (json:"-") so SDK
	// grouping can stay a single algorithm over metadata.SDKPackage without
	// leaking presentation/auth state into the persisted sdks.json. RestrictedType
	// and ContactUrl mirror metadata.Package; RestrictedAction is the
	// server-computed GUI CTA and must never be persisted (it depends on live auth).
	RestrictedType   RestrictedType `json:"-"`
	ContactUrl       string         `json:"-"`
	RestrictedAction string         `json:"-"`
}

// SiSDK represents a Simplicity SDK and the extension packages associated with it.
type SiSDK struct {
	Id          string       `json:"id"`
	Label       string       `json:"label"`
	Description string       `json:"description"`
	Extensions  []SDKPackage `json:"extensions"`
}
