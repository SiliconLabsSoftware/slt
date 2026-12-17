/*******************************************************************************
 * @file
 * @brief Tests engine source URL resolution and manifest lookup.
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
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slt/slt_core/metadata"
)

func TestEngineSourceURLAdditionalCases(t *testing.T) {
	manifest := []metadata.Package{
		{Id: "conan", Version: "1.0.0", SourceUrl: "https://example.invalid/conan.zip"},
	}

	assert.Equal(t, "https://example.invalid/conan.zip", engineSourceURL("conan", "1.0.0", manifest))
	assert.Empty(t, engineSourceURL("missing", "", manifest))
}

func TestSearchEngineInManifestAdditionalCases(t *testing.T) {
	t.Run("matches current OS with unspecified architecture", func(t *testing.T) {
		manifest := []metadata.Package{{
			Id:      "conan",
			Version: "2.0.0",
			Archives: []metadata.Archive{{
				OS: runtime.GOOS, URL: "https://example.invalid/conan.zip", Signature: "signature",
			}},
		}}

		url, version, signature, err := searchEngineInManifest("conan", "", manifest)
		require.NoError(t, err)
		assert.Equal(t, "https://example.invalid/conan.zip", url)
		assert.Equal(t, "2.0.0", version)
		assert.Equal(t, "signature", signature)
	})

	t.Run("matches current OS and architecture", func(t *testing.T) {
		manifest := []metadata.Package{{
			Id:      "git",
			Version: "1.0.0",
			Archives: []metadata.Archive{{
				OS: runtime.GOOS, Arch: runtime.GOARCH, URL: "https://example.invalid/git.zip",
			}},
		}}

		url, version, _, err := searchEngineInManifest("git", "1.0.0", manifest)
		require.NoError(t, err)
		assert.Equal(t, "https://example.invalid/git.zip", url)
		assert.Equal(t, "1.0.0", version)
	})

	t.Run("reports missing engine", func(t *testing.T) {
		_, _, _, err := searchEngineInManifest("missing", "1.0.0", nil)
		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot find engine missing/1.0.0 in manifest")
	})

	t.Run("reports missing platform archive", func(t *testing.T) {
		manifest := []metadata.Package{{
			Id: "conan", Version: "1.0.0",
			Archives: []metadata.Archive{{OS: "unsupported-os", Arch: "unsupported-arch", URL: "url"}},
		}}

		_, _, _, err := searchEngineInManifest("conan", "1.0.0", manifest)
		require.Error(t, err)
		assert.ErrorContains(t, err, "no URL found")
	})
}
