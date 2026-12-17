/*******************************************************************************
 * @file
 * @brief Assignment of Cobra commands to help groups.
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

//Package cmd implementation
package cmd

import "github.com/spf13/cobra"

type allowedCobraGroup struct {
	ID    string
	Title string
	added bool // whether AddGroup has been called for this entry
}

// cobraGroups is the static allow-list; each entry tracks its own one-shot registration.
type cobraGroups struct {
	groups map[string]*allowedCobraGroup
}

var defaultCobraGroups = []allowedCobraGroup{
	{ID: "package", Title: "Package Commands:"},
	{ID: "project", Title: "Project Commands:"},
}

// Package-level instance used by root + extensible CLI.
var cliGroups *cobraGroups

func newCobraGroups() *cobraGroups {
	g := &cobraGroups{groups: make(map[string]*allowedCobraGroup, len(defaultCobraGroups))}
	for i := range defaultCobraGroups {
		entry := defaultCobraGroups[i] // copy; added starts false
		g.groups[entry.ID] = &entry
	}
	return g
}

// groupId registers the group on rootCmd if needed and returns the ID when valid.
// Returns "" when groupId is not in the allow-list (including empty string).
func (g *cobraGroups) groupId(rootCmd *cobra.Command, groupId string) string {
	if g == nil {
		return ""
	}
	entry, ok := g.groups[groupId]
	if !ok {
		return ""
	}
	if !entry.added {
		rootCmd.AddGroup(&cobra.Group{ID: entry.ID, Title: entry.Title})
		entry.added = true
	}
	return entry.ID
}
