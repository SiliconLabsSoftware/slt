/*******************************************************************************
 * @file
 * @brief Installed package records, shortcuts, and file association state.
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
	"reflect"
	"strings"
)

// LocalPackage struct
type LocalPackage struct {
	Package
	Path              string            `json:"path,omitempty"`
	Overwrite         bool              `json:"overwrite,omitempty"`
	Content           string            `json:"content,omitempty"`
	Subpackages       []LocalSubPackage `json:"subpackages,omitempty"`
	DownloadFile      string            `json:"downloadFile,omitempty"`
	Shortcuts         []string          `json:"shortcuts,omitempty"`
	Editable          bool              `json:"editable,omitempty"`
	// FileAssociations records the OS file associations SLT registered for this
	// package, so they can be removed without the apack.json.
	FileAssociations []FileAssociationRecord `json:"fileAssociations,omitempty"`
}

// FileAssociationRecord stores what SLT created for one registered file extension.
type FileAssociationRecord struct {
	Extension string `json:"extension"`
	ExePath   string `json:"exePath,omitempty"`
	// OwnerId is the ProgID (Windows), desktop file id (Linux) or bundle id (macOS).
	OwnerId string `json:"ownerId,omitempty"`
	// Paths lists files or bundles created on disk.
	Paths []string `json:"paths,omitempty"`
	// ClaimedDefault is true when SLT set itself as the default handler.
	ClaimedDefault bool `json:"claimedDefault,omitempty"`
	// Mime is the MIME type registered (Linux), kept to clean up defaults.
	Mime string `json:"mime,omitempty"`
}

// LocalSubPackage struct
type LocalSubPackage struct {
	Id      string `json:"id"`
	Version string `json:"version,omitempty"`
	Path    string `json:"path,omitempty"`
}

// Shortcut locations for shortcuts
const ShortcutLocDesktop = "desktop"                                  // All OS: ~/Desktop
const ShortcutLocStartMenu = "startMenu"                              // Windows: ~/AppData/Roaming/Microsoft/Windows/Start Menu/SiliconLabs/SimplicityStudio/*.lnk
const ShortcutLocUserAppDir = "userAppDir"                            // Mac: ~/Applications/SiliconLabs/*.app
const ShortcutLocUserLocalAppDir = "userLocalAppDir"                  // Linux: ~/.local/share/applications/*.desktop
const ShortcutLocUserLocalAppVirtualFolder = "userLocalAppVirtualDir" // Linux: Virtual Folder 'SiliconLabs' for  ~/.local/share/applications/SiliconLabs-Dir-*.desktop

// IdVersion func
func (p *LocalSubPackage) IdVersion() string {
	if p.Version != "" {
		return fmt.Sprintf("%s/%s", p.Id, p.Version)
	}
	return p.Id
}

// Equal func
func (p LocalSubPackage) Equal(other LocalSubPackage) bool {
	return reflect.DeepEqual(p, other)
}

// String func
func (p *LocalPackage) String(format FormatType) string {
	var sb strings.Builder
	sb.WriteString(p.Package.String(format))
	if p.Path != "" {
		sb.WriteString(fmt.Sprintf("  Path: %s\n", p.Path))
	}
	if p.Reference != "" {
		sb.WriteString(fmt.Sprintf("  Reference: %s\n", p.Reference))
	}
	if p.Editable {
		sb.WriteString("  Editable: true\n")
	}
	if len(p.Subpackages) > 0 {
		sb.WriteString("  Subpackages:\n")
		for _, sub := range p.Subpackages {
			sb.WriteString(fmt.Sprintf("    Id: %s\n", sub.Id))
			if sub.Version != "" {
				sb.WriteString(fmt.Sprintf("    Version: %s\n", sub.Version))
			}
			if sub.Path != "" {
				sb.WriteString(fmt.Sprintf("    Path: %s\n", sub.Path))
			}
		}
	}
	return sb.String()
}

// DeepEqual func
func (p LocalPackage) DeepEqual(other LocalPackage) bool {
	return reflect.DeepEqual(p, other)
}

// PartialEqual func
// returns true if pkgs have same id, version and location
func (p LocalPackage) PartialEqual(other LocalPackage) bool {
	return p.Id == other.Id && p.Version == other.Version && p.Path == other.Path
}

// ConvertToPackage func - converts LocalPackage to Package
func (p *LocalPackage) ConvertToPackage() *Package {
	ret := p.Package
	return &ret
}

// Copy func - makes a hard copy of p
func (p LocalPackage) Copy() *LocalPackage {
	if ret, err := CopyStructViaReflect(p); err == nil {
		return &ret
	}
	return nil
}

// CompareVersions func
// returns:
// 1 if p is newer than other,
// -1 if p is older than other,
// 0 if they are the same version or cannot be compared
func (p LocalPackage) CompareVersions(other *LocalPackage) int {
	if other == nil {
		return 0
	}

	// If any versions are empty or both versions are empty strings, return 0
	if p.Version == "" || other.Version == "" {
		return 0
	}

	// Convert both versions to semantic versions for comparison
	pVersion, err1 := PkgSemVer(p.Version, p.InstallerType)
	otherVersion, err2 := PkgSemVer(other.Version, other.InstallerType)

	// If either version cannot be parsed, return 0 (cannot be compared)
	if err1 != nil || err2 != nil {
		return 0
	}

	// Compare the semantic versions
	result := pVersion.Compare(otherVersion)

	// Return normalized result: 1 for newer, -1 for older, 0 for same
	if result > 0 {
		return 1
	} else if result < 0 {
		return -1
	}
	return 0
}
