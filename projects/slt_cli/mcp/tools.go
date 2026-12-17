/*******************************************************************************
 * @file
 * @brief MCP tool input and output schemas for SLT operations.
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

//Package mcp implementation
package mcp

// SLTInput defines the unified input parameters for the slt tool
// The command field determines which operation to execute
type SLTInput struct {
	// Command discriminator - determines which operation to execute
	Command string `json:"command" jsonschema:"required,Command to execute: list, install, uninstall, launch, locate, update, download, running"`

	// === List command parameters ===
	// IDs is used by: list, locate, update
	IDs []string `json:"ids,omitempty" jsonschema:"List of package IDs (id/version) to list details for"`
	// PackageIDs is used by: list
	PackageIDs bool `json:"packageIds,omitempty" jsonschema:"List all available package IDs only"`
	// Deps is used by: list
	Deps bool `json:"deps,omitempty" jsonschema:"Show dependencies for given IDs"`
	// ListVersions is used by: list
	ListVersions bool `json:"listVersions,omitempty" jsonschema:"List all available versions for a single package ID"`
	// FilterVersion is used by: list
	FilterVersion string `json:"filterVersion,omitempty" jsonschema:"Filter content for specific version"`

	// === Install command parameters ===
	// Refs is used by: install, uninstall, running, download
	Refs []string `json:"refs,omitempty" jsonschema:"List of package references (id/version) to install or download"`
	// NoLock is used by: install
	NoLock bool `json:"noLock,omitempty" jsonschema:"Skip lock file generation"`
	// Force is used by: install, uninstall
	Force bool `json:"force,omitempty" jsonschema:"Force reinstall even if already installed"`
	// CheckUpdates is used by: install, download
	CheckUpdates bool `json:"checkUpdates,omitempty" jsonschema:"Check for updates during dependency resolution"`

	// === Common parameters ===
	// FileName is used by: list, install, download
	FileName string `json:"fileName,omitempty" jsonschema:"Path to recipe file"`
	// Engine is used by: list, install, download
	Engine string `json:"engine,omitempty" jsonschema:"Engine name"`
	// Settings is used by: list, install
	Settings string `json:"settings,omitempty" jsonschema:"Path to local settings file"`

	// === Uninstall/Update parameters ===
	// SkipRunningCheck is used by: uninstall, update
	SkipRunningCheck bool `json:"skipRunningCheck,omitempty" jsonschema:"Skip check for running processes (unsafe)"`

	// === Launch command parameters ===
	// LaunchID is used by: launch (required unless launchList is true)
	LaunchID string `json:"launchId,omitempty" jsonschema:"Launch ID for the application"`
	// PackageID is used by: launch
	PackageID string `json:"packageId,omitempty" jsonschema:"Package ID (can be id/version) to specify app version"`
	// Args is used by: launch
	Args []string `json:"args,omitempty" jsonschema:"Additional arguments for the application"`
	// LaunchList is used by: launch
	LaunchList bool `json:"launchList,omitempty" jsonschema:"If true, list launchable UI entries from installed packages (JSON output)"`
	// ListMin is used by: launch (with launchList)
	ListMin bool `json:"listMin,omitempty" jsonschema:"With launchList, return unique launch ids only (comma-separated, or JSON array if JSON output is requested)"`

	// === Locate command parameters ===
	// All is used by: locate, update
	All bool `json:"all,omitempty" jsonschema:"Show all installed packages, not just latest versions"`
	// SlconfFile is used by: locate
	SlconfFile string `json:"slconfFile,omitempty" jsonschema:"Path to slconf file to use for context"`
	// IgnoreSlconf is used by: locate
	IgnoreSlconf bool `json:"ignoreSlconf,omitempty" jsonschema:"Ignore auto-detection of .slconf files"`

	// === Update command parameters ===
	// List is used by: update
	List bool `json:"list,omitempty" jsonschema:"List packages available for update"`
	// Path is used by: update
	Path string `json:"path,omitempty" jsonschema:"Path to single package folder to update"`
	// NoCleanup is used by: update
	NoCleanup bool `json:"noCleanup,omitempty" jsonschema:"Do not remove current version"`

	// === Download command parameters ===
	// Package is used by: download (required for download command)
	Package string `json:"package,omitempty" jsonschema:"Package reference (id or id/version)"`
}

// SLTOutput defines the unified output for the slt tool
type SLTOutput struct {
	Result string `json:"result" jsonschema:"Operation result in JSON format"`
}
