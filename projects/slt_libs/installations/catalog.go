/*******************************************************************************
 * @file
 * @brief Loading, migration, repair, and persistence of installation catalogs.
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

// Package installations owns installation catalog and filesystem primitives.
package installations

import (
	"fmt"
	"os"

	"slt/slt_libs/settings"
)

const localFileStr = "local.json"

// defaultInstallationContentToDelete lists installation-specific content that
// must be removed while preserving the default installation's global data.
var defaultInstallationContentToDelete = [...]string{
	localFileStr,
	"local.lock",
	"local.json.copy",
	"apack_registry.json",
	"apack_registry.lock",
	"apack_registry.json.copy",
	"assets",
	"engines",
	"installs",
}

// PrepareLoadOrMigrate validates and repairs the catalog without changing
// settings.toml. needsPersistence reports whether LoadOrMigrate must later
// persist a first-run migration or repair under the caller's operation lock.
func (i *installations) PrepareLoadOrMigrate(defaultPath string) (catalog Catalog, needsPersistence bool, err error) {
	def, err := i.normalize(defaultPath)
	if err != nil {
		return Catalog{}, false, fmt.Errorf("default installation: %w", err)
	}
	section, defined, err := settings.InspectInstallations(i.settingsDir)
	if err != nil {
		return Catalog{}, false, err
	}
	if !defined {
		return Catalog{Active: def, Entries: []Entry{{Path: def}}}, true, nil
	}
	repaired, changed, err := i.repair(catalogFromSettings(section))
	if err != nil {
		return Catalog{}, false, err
	}
	return repaired, changed, nil
}

// LoadOrMigrate bootstraps the default catalog entry and atomically persists
// any repair needed for legacy or manually edited catalog content.
func (i *installations) LoadOrMigrate(defaultPath string) (Catalog, error) {
	def, err := i.normalize(defaultPath)
	if err != nil {
		return Catalog{}, fmt.Errorf("default installation: %w", err)
	}
	s, err := settings.EnsureInstallations(i.settingsDir, def)
	if err != nil {
		return Catalog{}, err
	}
	c := catalogFromSettings(s)
	repaired, changed, err := i.repair(c)
	if err != nil {
		return Catalog{}, err
	}
	if changed {
		if err := i.Save(repaired); err != nil {
			return Catalog{}, err
		}
	}
	return repaired, nil
}

// Save validates a catalog before replacing the complete settings section.
func (i *installations) Save(c Catalog) error {
	repaired, _, err := i.repair(c)
	if err != nil {
		return err
	}
	section := catalogToSettings(repaired)
	existing, defined, err := settings.InspectInstallations(i.settingsDir)
	if err != nil {
		return err
	}
	if defined {
		if existing.LocationConfirmedDefined() {
			section.SetLocationConfirmed(existing.LocationConfirmed)
		}
	}
	return settings.SetInstallations(i.settingsDir, section)
}

// repair normalizes entries, removes duplicates, appends a missing active
// entry, and rejects overlap. The bool reports whether persistence is needed.
func (i *installations) repair(c Catalog) (Catalog, bool, error) {
	active, err := i.normalizeCatalogPath(c.Active, "active installation")
	if err != nil {
		return Catalog{}, false, err
	}
	out := Catalog{Active: active}
	changed := active != c.Active
	for _, e := range c.Entries {
		p, err := i.normalizeCatalogPath(e.Path, "installation entry")
		if err != nil {
			return Catalog{}, false, err
		}
		if !has(out.Entries, p) {
			out.Entries = append(out.Entries, Entry{Path: p})
		} else {
			changed = true
		}
		if p != e.Path {
			changed = true
		}
	}
	if !has(out.Entries, active) {
		out.Entries = append(out.Entries, Entry{Path: active})
		changed = true
	}
	for n := range out.Entries {
		for m := n + 1; m < len(out.Entries); m++ {
			if overlaps(out.Entries[n].Path, out.Entries[m].Path) {
				return Catalog{}, false, fmt.Errorf("installation paths overlap: %q and %q", out.Entries[n].Path, out.Entries[m].Path)
			}
		}
	}
	return out, changed, nil
}

// normalizeCatalogPath canonicalizes one catalog path. A catalog path is the
// directory the user supplied; it is not required to end in slt.
func (i *installations) normalizeCatalogPath(path, subject string) (string, error) {
	normalized, err := i.normalize(path)
	if err != nil {
		return "", fmt.Errorf("invalid %s: %w", subject, err)
	}
	return normalized, nil
}

// catalogFromSettings creates an independent catalog view of the settings
// section, preserving entry order.
func catalogFromSettings(section settings.InstallationsSection) Catalog {
	catalog := Catalog{Active: section.Active, Entries: make([]Entry, len(section.Entries))}
	for n, entry := range section.Entries {
		catalog.Entries[n] = Entry{Path: entry.Path}
	}
	return catalog
}

// catalogToSettings creates an independent settings section for atomic
// persistence, preserving catalog entry order.
func catalogToSettings(catalog Catalog) settings.InstallationsSection {
	section := settings.InstallationsSection{
		Active:  catalog.Active,
		Entries: make([]settings.InstallationEntry, len(catalog.Entries)),
	}
	for n, entry := range catalog.Entries {
		section.Entries[n] = settings.InstallationEntry{Path: entry.Path}
	}
	return section
}

// NormalizeSetInput resolves enough of a set request to identify the requested
// path before Core acquires its global mutation lock. Catalog-dependent
// validation is performed again after reloading the catalog under that lock.
func (i *installations) NormalizeSetInput(input string) (string, error) {
	return i.normalize(input)
}

// ResolveSet uses the normalized input as the installation path. It selects a
// catalog match or validates a new absent or empty destination.
func (i *installations) ResolveSet(c Catalog, input string) (Target, error) {
	p, err := i.NormalizeSetInput(input)
	if err != nil {
		return Target{}, err
	}
	if has(c.Entries, p) {
		return Target{Path: p, Existing: true}, nil
	}
	for _, e := range c.Entries {
		if overlaps(p, e.Path) {
			return Target{}, fmt.Errorf("new installation %q overlaps existing installation %q", p, e.Path)
		}
	}
	info, err := i.fs.Stat(p)
	if err != nil && !os.IsNotExist(err) {
		return Target{}, fmt.Errorf("stat installation destination %q: %w", p, err)
	}
	if err == nil {
		if !info.IsDir() {
			return Target{}, fmt.Errorf("installation destination %q is not a directory", p)
		}
		entries, err := i.fs.ReadDir(p)
		if err != nil {
			return Target{}, fmt.Errorf("read installation destination %q: %w", p, err)
		}
		if len(entries) != 0 {
			return Target{}, fmt.Errorf("installation destination %q is not empty; choose an empty folder or a new destination", p)
		}
	}
	if err := i.writableParent(p); err != nil {
		return Target{}, err
	}
	return Target{Path: p}, nil
}

// ResolveDelete accepts only an exact, complete catalogued installation path.
func (i *installations) ResolveDelete(c Catalog, input string) (Target, error) {
	p, err := i.normalize(input)
	if err != nil {
		return Target{}, err
	}
	if !has(c.Entries, p) {
		return Target{}, fmt.Errorf("installation %q is not in the catalog", p)
	}
	return Target{Path: p, Existing: true}, nil
}

// CreateEmpty creates only the installation directory and an empty local.json.
func (i *installations) CreateEmpty(path string) error {
	_, err := i.CreateEmptyTracked(path)
	return err
}

// CreateEmptyTracked creates an empty installation and records only the
// filesystem content that this invocation created.
func (i *installations) CreateEmptyTracked(path string) (EmptyCreation, error) {
	creation := EmptyCreation{}
	if _, err := i.fs.Stat(path); err == nil {
		// The directory already exists; preserve its content if a later catalog
		// write needs to be rolled back.
	} else if os.IsNotExist(err) {
		creation.DirectoryCreated = true
	} else {
		return EmptyCreation{}, err
	}
	if err := i.fs.MkdirAll(path, 0o755); err != nil {
		return EmptyCreation{}, fmt.Errorf("create installation %q: %w", path, err)
	}
	local := join(path, localFileStr)
	if _, err := i.fs.Stat(local); err == nil {
		return creation, nil
	} else if !os.IsNotExist(err) {
		return EmptyCreation{}, err
	}
	tmp, err := i.fs.CreateTemp(path, localFileStr+".tmp.*")
	if err != nil {
		return EmptyCreation{}, err
	}
	tmpName := tmp.Name()
	defer i.fs.Remove(tmpName)
	if _, err := tmp.WriteString("[]\n"); err != nil {
		tmp.Close()
		return EmptyCreation{}, err
	}
	if err := tmp.Close(); err != nil {
		return EmptyCreation{}, err
	}
	if err := i.fs.Rename(tmpName, local); err != nil {
		return EmptyCreation{}, err
	}
	creation.LocalCreated = true
	return creation, nil
}

// CleanupEmptyCreation removes only the installation content created by
// CreateEmptyTracked. A pre-existing directory is never removed wholesale.
func (i *installations) CleanupEmptyCreation(path string, creation EmptyCreation) error {
	if creation.DirectoryCreated {
		return i.fs.RemoveAll(path)
	}
	if creation.LocalCreated {
		if err := i.fs.Remove(join(path, localFileStr)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// DeleteContent preserves default-install global control data via an explicit
// allowlist, while non-default installation directories are removed wholesale.
func (i *installations) DeleteContent(path, defaultPath string) error {
	if !i.IsDefault(path, defaultPath) {
		return i.fs.RemoveAll(path)
	}
	for _, name := range defaultInstallationContentToDelete {
		if err := i.fs.RemoveAll(join(path, name)); err != nil {
			return err
		}
	}
	return nil
}

// IsDefault compares paths with the current host OS path semantics.
func (i *installations) IsDefault(path, defaultPath string) bool { return samePath(path, defaultPath) }
