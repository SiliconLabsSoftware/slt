/*******************************************************************************
 * @file
 * @brief Normalization and comparison of install identities and revisions.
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

//Package metadata implementation
package metadata

import (
	"fmt"
	"strings"
)

/*
### Problem (brief)

Conan package identity is `name/version@user/channel`. Two installs can share the same `id`/`version` but differ by channel (e.g. `boards/1.2.0@silabs` vs `boards/1.2.0@silabs/2027-06`). They must **coexist** in the local cache and in SLT metadata.

Historically SLT treated **archive and Conan** as `id/version` for match / merge / uninstall / locate. On install, `mergeInstalledLocalPackages` replaced the existing local row when `id`+`version` matched, so installing a stream-aware package **overwrote** the non-stream (or other-channel) row in `local.json`. Uninstall `--all` then only knew about what remained in `local.json`; the other Conan recipe and often a `tools.json` path stayed behind, so `slt locate` still reported packages after a “successful” uninstall.

**Partial fix already in tree:** install merge and Conan uninstall engine refs use shared install identity (`metadata.InstallIdentity` / `SameInstallIdentity`) so both rows can be kept in `local.json` and Conan remove gets `@user[/channel]`. Most other call sites still match on `id`+`version` only — those must move to the same API or dual-stream metadata becomes unsafe (e.g. uninstalling one stream can wipe both local rows).

### Solution

Introduce a single **install identity** string per installed (or to-be-installed) package, and use it everywhere SLT decides “same package” vs “different package”: merge, uninstall engine refs, delete from `local.json`, locate, deps, update, etc.
From local.json, identity is built as:
Conan → normalize the stored ref (|flags and #revision stripped) → id/version@user or id/version@user/channel. If ref is missing, fall back to id/version.
Archive → id/version only (ref is ignored even if present).
*/

// InstallIdentityParts is the parsed form of an install identity string.
// Archive uses Id and Version only. Conan may also set User, Channel and Rrev.
// Rrev is the Conan recipe revision: two SDK versions may pin different revisions
// of the same id/version@user, and both stay installed in the Conan cache.
type InstallIdentityParts struct {
	Id      string
	Version string
	User    string
	Channel string
	Rrev    string
}

// String formats the canonical install identity.
// Archive / incomplete: id or id/version.
// Conan with user: id/version@user or id/version@user/channel.
// A recipe revision, when present, is appended as #rrev.
func (p InstallIdentityParts) String() string {
	if p.Id == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString(p.Id)
	if p.Version != "" {
		b.WriteString("/")
		b.WriteString(p.Version)
	}
	if p.User != "" {
		b.WriteString("@")
		b.WriteString(p.User)
		if p.Channel != "" {
			b.WriteString("/")
			b.WriteString(p.Channel)
		}
	}
	if p.Rrev != "" {
		b.WriteString("#")
		b.WriteString(p.Rrev)
	}
	return b.String()
}

// InstallRefRevision returns the Conan recipe revision (the part after '#') of an
// install ref, or "" when the ref carries no revision.
// Refs may place SLT flags before the revision, e.g. id/version@user|force#rrev.
func InstallRefRevision(ref string) string {
	ref = strings.TrimSpace(ref)
	if i := strings.Index(ref, "#"); i >= 0 {
		return strings.TrimSpace(ref[i+1:])
	}
	return ""
}

// NormalizeInstallRef strips SLT flags (|…) and recipe revision (#…) from an
// install ref, leaving id/version[@user[/channel]]. Safe for archive id/version
// strings (no-op when those suffixes are absent).
func NormalizeInstallRef(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	if i := strings.Index(ref, "#"); i >= 0 {
		ref = ref[:i]
	}
	if i := strings.Index(ref, "|"); i >= 0 {
		ref = ref[:i]
	}
	return strings.TrimSpace(ref)
}

// InstallIdentity returns the canonical install identity string.
// Archive (and non-Conan): id/version (or id if version empty).
// Conan: normalized ref (id/version@user[/channel]); falls back to id/version if ref empty.
func InstallIdentity(installerType, id, version, ref string) string {
	fallback := id
	if version != "" {
		fallback = id + "/" + version
	}
	if installerType != ConanEngine {
		return fallback
	}
	if normalized := NormalizeInstallRef(ref); normalized != "" {
		return normalized
	}
	return fallback
}

// InstallIdentity returns the canonical install identity for a local package.
func (p LocalPackage) InstallIdentity() string {
	return InstallIdentity(p.InstallerType, p.Id, p.Version, p.Reference)
}

// InstallIdentity returns the canonical install identity for a recipe package.
// When InstallerType is Conan and Reference is empty, builds from Id/Version/User/Channel.
func (p RecipePackage) InstallIdentity() string {
	ref := p.Reference
	if p.InstallerType == ConanEngine && strings.TrimSpace(ref) == "" {
		tmp := p
		tmp.PreRelease = false
		tmp.Force = false
		tmp.Escape = false
		tmp.PackageType = ""
		ref = tmp.MakeRef()
	}
	return InstallIdentity(p.InstallerType, p.Id, p.Version, ref)
}

// SameInstallIdentity reports whether two locals are the same installed package,
// ignoring the Conan recipe revision. Use this for query matching (locate, uninstall,
// shortcuts) where a bare ref must match every installed revision.
func SameInstallIdentity(a, b LocalPackage) bool {
	if a.InstallerType != b.InstallerType {
		return false
	}
	return a.InstallIdentity() == b.InstallIdentity()
}

// SameInstallIdentityWithRevision reports whether two locals are the same physical
// install, treating different Conan recipe revisions as distinct packages.
// Use this when deciding whether an incoming install replaces an existing local row:
// two SDK versions may pin different revisions of the same id/version@user, and both
// remain installed and referenced.
func SameInstallIdentityWithRevision(a, b LocalPackage) bool {
	if a.InstallerType != b.InstallerType {
		return false
	}
	if a.InstallIdentity() != b.InstallIdentity() {
		return false
	}
	if a.InstallerType != ConanEngine {
		return true
	}
	return InstallRefRevision(a.Reference) == InstallRefRevision(b.Reference)
}

// ParseInstallIdentity parses an install identity or CLI-style package ref.
// Accepted forms (after stripping |flags and #revision):
//
//	id
//	id/version
//	id/version@user
//	id/version@user/channel
func ParseInstallIdentity(s string) (InstallIdentityParts, error) {
	rrev := InstallRefRevision(s)
	s = NormalizeInstallRef(s)
	if s == "" {
		return InstallIdentityParts{}, fmt.Errorf("empty install identity")
	}

	var parts InstallIdentityParts
	parts.Rrev = rrev
	main := s
	userPart := ""
	if at := strings.Index(s, "@"); at >= 0 {
		main = s[:at]
		userPart = s[at+1:]
	}

	if main == "" {
		return InstallIdentityParts{}, fmt.Errorf("invalid install identity %q: missing name", s)
	}
	if slash := strings.Index(main, "/"); slash >= 0 {
		parts.Id = main[:slash]
		parts.Version = main[slash+1:]
		if parts.Id == "" || parts.Version == "" {
			return InstallIdentityParts{}, fmt.Errorf("invalid install identity %q: expected id/version", s)
		}
		if strings.Contains(parts.Version, "/") {
			return InstallIdentityParts{}, fmt.Errorf("invalid install identity %q: unexpected '/' in version", s)
		}
	} else {
		parts.Id = main
	}

	if userPart != "" {
		if slash := strings.Index(userPart, "/"); slash >= 0 {
			parts.User = userPart[:slash]
			parts.Channel = userPart[slash+1:]
			if parts.User == "" || parts.Channel == "" {
				return InstallIdentityParts{}, fmt.Errorf("invalid install identity %q: expected @user/channel", s)
			}
			if strings.Contains(parts.Channel, "/") {
				return InstallIdentityParts{}, fmt.Errorf("invalid install identity %q: unexpected '/' in channel", s)
			}
		} else {
			parts.User = userPart
		}
	}

	return parts, nil
}
