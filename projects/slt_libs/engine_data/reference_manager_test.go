/*******************************************************************************
 * @file
 * @brief Tests construction of installer-specific references from release-stream metadata.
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

//Package engine_data implementation
package engine_data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"slt/slt_core/metadata"
)

func TestBuildStreamAwareIndex(t *testing.T) {
	index := BuildStreamAwareIndex([]metadata.Package{
		{Id: "matter", SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: "2026-12"}},
		{Id: "matter", SltPropertyMap: map[string]string{metadata.ReleaseStreamKey: ""}},
		{Id: "zap", SltPropertyMap: map[string]string{"other": "x"}},
		{Id: "aiml", SltPropertyMap: nil},
	})
	assert.True(t, index["matter"])
	assert.False(t, index["zap"])
	assert.False(t, index["aiml"])
	assert.Empty(t, BuildStreamAwareIndex(nil))
}

func TestResolveRecipePackageReleaseStream(t *testing.T) {
	index := map[string]bool{"matter": true}
	relStream := "2026-12"

	t.Run("skip when already resolved", func(t *testing.T) {
		pkg := metadata.RecipePackage{Id: "matter", ReleaseStreamResolved: true, ReleaseStream: "keep"}
		ResolveRecipePackageReleaseStream(&pkg, index, relStream)
		assert.Equal(t, "keep", pkg.ReleaseStream)
	})

	t.Run("escape clears stream", func(t *testing.T) {
		pkg := metadata.RecipePackage{Id: "matter", Escape: true}
		ResolveRecipePackageReleaseStream(&pkg, index, relStream)
		assert.Empty(t, pkg.ReleaseStream)
		assert.True(t, pkg.ReleaseStreamResolved)
	})

	t.Run("stream-aware id gets rel stream", func(t *testing.T) {
		pkg := metadata.RecipePackage{Id: "matter"}
		ResolveRecipePackageReleaseStream(&pkg, index, relStream)
		assert.Equal(t, relStream, pkg.ReleaseStream)
		assert.True(t, pkg.ReleaseStreamResolved)
	})

	t.Run("non stream-aware id gets empty", func(t *testing.T) {
		pkg := metadata.RecipePackage{Id: "zap"}
		ResolveRecipePackageReleaseStream(&pkg, index, relStream)
		assert.Empty(t, pkg.ReleaseStream)
		assert.True(t, pkg.ReleaseStreamResolved)
	})

	t.Run("nil pkg is no-op", func(t *testing.T) {
		assert.NotPanics(t, func() {
			ResolveRecipePackageReleaseStream(nil, index, relStream)
		})
	})
}

func TestCreateEngineReference(t *testing.T) {
	t.Run("archive ignores release stream", func(t *testing.T) {
		pkg := metadata.RecipePackage{
			Id:            "tool",
			Version:       "1.0",
			ReleaseStream: "2026-12",
		}
		assert.Equal(t, "tool/1.0", CreateEngineReference(metadata.ArchiveEngine, pkg))
	})

	t.Run("archive uses explicit ref", func(t *testing.T) {
		pkg := metadata.RecipePackage{Reference: "tool/9.9", ReleaseStream: "2026-12"}
		assert.Equal(t, "tool/9.9", CreateEngineReference(metadata.ArchiveEngine, pkg))
	})

	t.Run("conan without release stream uses make ref", func(t *testing.T) {
		pkg := metadata.RecipePackage{
			Id:      "pkgA",
			Version: "1.2.3",
			User:    "silabs",
			Channel: "2025-12",
		}
		assert.Equal(t, "pkgA/1.2.3@silabs/2025-12", CreateEngineReference(metadata.ConanEngine, pkg))
	})

	t.Run("conan without release stream uses explicit ref", func(t *testing.T) {
		pkg := metadata.RecipePackage{Reference: "aiml/1.0@silabs/2025-12"}
		assert.Equal(t, "aiml/1.0@silabs/2025-12", CreateEngineReference(metadata.ConanEngine, pkg))
	})

	t.Run("conan overwrites channel when release stream set", func(t *testing.T) {
		pkg := metadata.RecipePackage{
			Id:            "matter",
			Version:       "~",
			User:          "silabs",
			Channel:       "2025-12",
			ReleaseStream: "2026-12",
		}
		assert.Equal(t, "matter/~@silabs/2026-12", CreateEngineReference(metadata.ConanEngine, pkg))
	})

	t.Run("conan release stream defaults user silabs when user empty", func(t *testing.T) {
		pkg := metadata.RecipePackage{
			Id:            "aiml",
			Version:       ">=3.0.1 <3.0.2",
			PreRelease:    true,
			ReleaseStream: "2027-06",
		}
		assert.Equal(t, "aiml/>=3.0.1 <3.0.2@silabs/2027-06|prerelease", CreateEngineReference(metadata.ConanEngine, pkg))
	})

	t.Run("conan overwrites channel in explicit ref", func(t *testing.T) {
		pkg := metadata.RecipePackage{
			Reference:     "aiml/1.0@silabs/2025-12",
			ReleaseStream: "2026-12",
		}
		assert.Equal(t, "aiml/1.0@silabs/2026-12", CreateEngineReference(metadata.ConanEngine, pkg))
	})

	t.Run("conan escape leaves ref unchanged when stream empty", func(t *testing.T) {
		pkg := metadata.RecipePackage{
			Id:      "rail",
			Version: "1.0.1",
			User:    "silabs",
			Channel: "2027-06",
			Escape:  true,
		}
		assert.Equal(t, "rail/1.0.1@silabs/2027-06|escape", CreateEngineReference(metadata.ConanEngine, pkg))
	})
}
