/*******************************************************************************
 * @file
 * @brief Tests expansion of composite package entries during archive listing.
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

package sltengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
)

func TestProceedCompositePkgsAdditionalCases(t *testing.T) {
	t.Run("versioned dependency updates exact package", func(t *testing.T) {
		ret := []metadata.Package{
			{Id: "sdk", Version: "1.0.0"},
			{Id: "sdk", Version: "2.0.0"},
		}
		dependencies := []metadata.DependencyManifest{{Id: "child", Version: "3.0.0"}}

		proceedCompositePkgs([]metadata.Package{{
			Id: "sdk", Version: "1.0.0", Dependencies: dependencies,
		}}, &ret)

		assert.Equal(t, dependencies, ret[0].Dependencies)
		assert.Empty(t, ret[1].Dependencies)
	})

	t.Run("unversioned dependency updates latest package", func(t *testing.T) {
		ret := []metadata.Package{
			{Id: "sdk", Version: "1.0.0"},
			{Id: "sdk", Version: "2.0.0"},
		}
		dependencies := []metadata.DependencyManifest{{Id: "latest-child"}}

		proceedCompositePkgs([]metadata.Package{{
			Id: "sdk", Dependencies: dependencies,
		}}, &ret)

		assert.Empty(t, ret[0].Dependencies)
		assert.Equal(t, dependencies, ret[1].Dependencies)
	})

	t.Run("missing package is appended", func(t *testing.T) {
		ret := []metadata.Package{{Id: "existing", Version: "1.0.0"}}
		dep := metadata.Package{Id: "new", Version: "1.0.0"}

		proceedCompositePkgs([]metadata.Package{dep}, &ret)

		require.Len(t, ret, 2)
		assert.Equal(t, dep, ret[1])
	})

	t.Run("unversioned invalid candidate set is appended", func(t *testing.T) {
		ret := []metadata.Package{{Id: "other", Version: "1.0.0"}}
		dep := metadata.Package{Id: "missing"}

		proceedCompositePkgs([]metadata.Package{dep}, &ret)

		require.Len(t, ret, 2)
		assert.Equal(t, dep, ret[1])
	})
}
