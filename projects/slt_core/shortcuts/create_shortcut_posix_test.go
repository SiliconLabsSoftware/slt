//go:build !windows
// +build !windows

/*******************************************************************************
 * @file
 * @brief Tests the Windows shortcut fallback on POSIX systems.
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

//Package shortcuts unit tests
package shortcuts

import (
	"testing"

	"slt/slt_core/metadata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWinShortcut_PosixStub(t *testing.T) {
	tests := []struct {
		name      string
		pkg       *metadata.LocalPackage
		shortcuts []metadata.PackageShortcutConfig
	}{
		{
			name:      "nil package and nil shortcuts",
			pkg:       nil,
			shortcuts: nil,
		},
		{
			name: "populated package is ignored on non-windows",
			pkg: &metadata.LocalPackage{
				Package: metadata.Package{Id: "demo", Version: "1.0.0"},
				Path:    "/tmp/demo",
			},
			shortcuts: createTestShortcutConfigs("app.exe:Demo"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := (&ShortcutsManager{}).createWinShortcut(tt.pkg, tt.shortcuts)
			require.NoError(t, err)
			if tt.pkg != nil {
				assert.Nil(t, tt.pkg.Shortcuts)
			}
		})
	}
}
