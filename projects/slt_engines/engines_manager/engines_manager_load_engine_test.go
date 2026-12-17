/*******************************************************************************
 * @file
 * @brief Tests engine version selection and cache updates after loading an engine.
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

package enginesmanager

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
	sltengine "slt/slt_engines/slt_engine"
)

func TestLoadEngineNormalizesLegacySltVersionAndAppendsLocal(t *testing.T) {
	manifest := []metadata.Package{{Id: "conan", Version: "3.0.0"}}
	var captured *sltengine.InstallEngineParams
	manager := &EngineManager{
		sltVersion: "0.0.1",
		installEngineFn: func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
			captured = params
			return &metadata.LocalPackage{Package: metadata.Package{
				Id: "conan", Version: "3.0.0", InstallerType: metadata.ArchiveEngine,
			}}, nil
		},
	}
	locals := []metadata.LocalPackage{}

	version, err := manager.loadEngine("conan", &locals, manifest)
	require.NoError(t, err)
	assert.Equal(t, "3.0.0", version)
	require.NotNil(t, captured)
	assert.Empty(t, captured.EngineVersion)
	assert.Equal(t, manifest, captured.Manifest)
	require.Len(t, locals, 1)
	assert.Equal(t, "conan", locals[0].Id)
}

func TestLoadEnginePassesRequestedVersion(t *testing.T) {
	manager := &EngineManager{
		sltVersion: "2.4.0",
		installEngineFn: func(params *sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
			assert.Equal(t, "2.4.0", params.EngineVersion)
			return &metadata.LocalPackage{Package: metadata.Package{Version: "2.4.0"}}, nil
		},
	}
	locals := []metadata.LocalPackage{}

	version, err := manager.loadEngine("git", &locals, nil)
	require.NoError(t, err)
	assert.Equal(t, "2.4.0", version)
	assert.Len(t, locals, 1)
}

func TestLoadEnginePropagatesInstallErrorWithoutAppending(t *testing.T) {
	installErr := errors.New("install failed")
	manager := &EngineManager{
		installEngineFn: func(*sltengine.InstallEngineParams) (*metadata.LocalPackage, error) {
			return nil, installErr
		},
	}
	locals := []metadata.LocalPackage{{Package: metadata.Package{Id: "existing"}}}

	version, err := manager.loadEngine("conan", &locals, nil)
	assert.Empty(t, version)
	assert.ErrorIs(t, err, installErr)
	assert.Len(t, locals, 1)
}
