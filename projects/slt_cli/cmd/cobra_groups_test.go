/*******************************************************************************
 * @file
 * @brief Tests assignment of Cobra commands to help groups.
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

package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
)

func countGroupsWithID(cmd *cobra.Command, id string) int {
	count := 0
	for _, g := range cmd.Groups() {
		if g.ID == id {
			count++
		}
	}
	return count
}

func TestCobraGroups_GroupId_Package(t *testing.T) {
	root := &cobra.Command{Use: "slt"}
	groups := newCobraGroups()

	id := groups.groupId(root, "package")
	assert.Equal(t, "package", id)
	assert.Equal(t, 1, countGroupsWithID(root, "package"))

	id = groups.groupId(root, "package")
	assert.Equal(t, "package", id)
	assert.Equal(t, 1, countGroupsWithID(root, "package"))
}

func TestCobraGroups_GroupId_ProjectLazyOnce(t *testing.T) {
	root := &cobra.Command{Use: "slt"}
	groups := newCobraGroups()

	assert.Equal(t, 0, countGroupsWithID(root, "project"))

	id := groups.groupId(root, "project")
	assert.Equal(t, "project", id)
	assert.Equal(t, 1, countGroupsWithID(root, "project"))

	id = groups.groupId(root, "project")
	assert.Equal(t, "project", id)
	assert.Equal(t, 1, countGroupsWithID(root, "project"))
}

func TestCobraGroups_GroupId_InvalidOrEmpty(t *testing.T) {
	root := &cobra.Command{Use: "slt"}
	groups := newCobraGroups()

	assert.Equal(t, "", groups.groupId(root, "tools"))
	assert.Equal(t, "", groups.groupId(root, ""))
	assert.Equal(t, 0, len(root.Groups()))
}

func TestAddCliCommand_UsesAllowedGroupId(t *testing.T) {
	origRoot := rootCmd
	rootCmd = &cobra.Command{Use: "slt-test"}
	t.Cleanup(func() { rootCmd = origRoot })

	groups := newCobraGroups()
	_ = groups.groupId(rootCmd, "package")

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"flash": {
				Description: "Flash device",
				Category:    "project",
			},
		},
	}
	addCliCommand("flash", apack, "/slt", "", groups)

	cmd, _, err := rootCmd.Find([]string{"flash"})
	require.NoError(t, err)
	assert.Equal(t, "project", cmd.GroupID)
	assert.Equal(t, 1, countGroupsWithID(rootCmd, "project"))
}

func TestAddCliCommand_RejectsUnknownCategory(t *testing.T) {
	origRoot := rootCmd
	rootCmd = &cobra.Command{Use: "slt-test"}
	t.Cleanup(func() { rootCmd = origRoot })

	groups := newCobraGroups()
	_ = groups.groupId(rootCmd, "package")

	apack := &metadata.ApackStruct{
		CliContribution: map[string]metadata.CliContribution{
			"flash": {
				Description: "Flash device",
				Category:    "tools",
			},
		},
	}
	addCliCommand("flash", apack, "/slt", "", groups)

	cmd, _, err := rootCmd.Find([]string{"flash"})
	require.NoError(t, err)
	assert.Equal(t, "", cmd.GroupID)
	assert.Equal(t, 0, countGroupsWithID(rootCmd, "tools"))
	assert.Equal(t, 1, countGroupsWithID(rootCmd, "package"))
}
