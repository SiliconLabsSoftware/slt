/*******************************************************************************
 * @file
 * @brief Installation catalog entries and the catalog management interface.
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

// Entry is a catalogued installation directory.
type Entry struct{ Path string }

// Catalog has creation-ordered entries and one active entry.
type Catalog struct {
	Active  string
	Entries []Entry
}

// Target is the result of resolving a set/delete argument.
type Target struct {
	Path     string
	Existing bool // true when set selected an existing catalog entry
}

// EmptyCreation identifies the filesystem content created by CreateEmptyTracked.
// It lets a caller safely undo only content created by its failed operation.
type EmptyCreation struct {
	DirectoryCreated bool
	LocalCreated     bool
}

// Created reports whether CreateEmptyTracked changed the filesystem.
func (creation EmptyCreation) Created() bool {
	return creation.DirectoryCreated || creation.LocalCreated
}

// InstallationsAPI is intentionally independent of util to avoid an import
// cycle when util later resolves the active installation.
type InstallationsAPI interface {
	// PrepareLoadOrMigrate validates and repairs the catalog without writing.
	// needsPersistence reports whether LoadOrMigrate must later persist a
	// migration or repair while the caller holds its operation lock.
	PrepareLoadOrMigrate(defaultPath string) (catalog Catalog, needsPersistence bool, err error)
	// LoadOrMigrate loads, repairs, and persists the catalog, creating the
	// default installation entry when an upgrade has no catalog yet.
	LoadOrMigrate(defaultPath string) (Catalog, error)
	// Save validates and atomically persists a complete catalog.
	Save(Catalog) error
	// NormalizeSetInput resolves a set request to a clean absolute local path
	// without consulting or changing the catalog.
	NormalizeSetInput(input string) (string, error)
	// ResolveSet uses the normalized input as-is, then selects a catalog entry or
	// validates the destination as a new absent or empty installation directory.
	ResolveSet(c Catalog, input string) (Target, error)
	// ResolveDelete validates an exact catalogued installation directory.
	ResolveDelete(c Catalog, input string) (Target, error)
	// CreateEmpty creates an installation directory with an empty local.json.
	CreateEmpty(path string) error
	// CreateEmptyTracked creates an empty installation and reports which
	// filesystem content was created by this call.
	CreateEmptyTracked(path string) (EmptyCreation, error)
	// CleanupEmptyCreation removes only content identified as created by
	// CreateEmptyTracked.
	CleanupEmptyCreation(path string, creation EmptyCreation) error
	// DeleteContent removes all content for a non-default installation, or only
	// installation-dependent content when the target is the default installation.
	DeleteContent(path, defaultPath string) error
	// IsDefault reports whether path identifies the default installation.
	IsDefault(path, defaultPath string) bool
}

type installations struct {
	settingsDir string
	fs          filesystem
}

// NewInstallationsAPI creates a manager for settings.toml under globalSltDir.
func NewInstallationsAPI(globalSltDir string) InstallationsAPI {
	return newInstallationsAPI(globalSltDir, osFilesystem{})
}

// newInstallationsAPI injects filesystem behavior for package tests.
func newInstallationsAPI(globalSltDir string, fs filesystem) InstallationsAPI {
	return &installations{settingsDir: globalSltDir, fs: fs}
}
