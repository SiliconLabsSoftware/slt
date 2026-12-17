/*******************************************************************************
 * @file
 * @brief Tests archive hook package lookup and logging of absent hook results.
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

//Package commands unit tests
package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
)

func TestFindArchivePackageByRefAdditionalCases(t *testing.T) {
	localPkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "tool", Version: "1.0.0", InstallerType: metadata.ArchiveEngine}},
		{Package: metadata.Package{Id: "tool", Version: "2.0.0", InstallerType: metadata.ArchiveEngine}},
		{Package: metadata.Package{Id: "tool", Version: "9.0.0", InstallerType: metadata.ConanEngine}},
	}

	got, err := findArchivePackageByRef(localPkgs, &metadata.Ref{Id: "tool"})
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", got.Version)

	got, err = findArchivePackageByRef(localPkgs, &metadata.Ref{Id: "tool", Version: "1.0.0"})
	require.NoError(t, err)
	assert.Equal(t, metadata.ArchiveEngine, got.InstallerType)

	_, err = findArchivePackageByRef(localPkgs, &metadata.Ref{Id: "missing"})
	assert.EqualError(t, err, "package missing not found in installed packages")

	_, err = findArchivePackageByRef(localPkgs, &metadata.Ref{Id: "tool", Version: "9.0.0"})
	assert.EqualError(t, err, "package tool version 9.0.0 not found in installed packages")
}

func TestFindArchivePackageByRefReportsInvalidLatestVersion(t *testing.T) {
	localPkgs := []metadata.LocalPackage{
		{Package: metadata.Package{Id: "tool", Version: "not-semver", InstallerType: metadata.ArchiveEngine}},
	}

	_, err := findArchivePackageByRef(localPkgs, &metadata.Ref{Id: "tool"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to determine latest version")
}

func TestLogHookResultAcceptsNil(t *testing.T) {
	assert.NotPanics(t, func() {
		logHookResult("postinstall", "tool/1.0.0", nil)
	})
}
