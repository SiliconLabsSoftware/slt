/*******************************************************************************
 * @file
 * @brief Tests ordering of padded versions for latest-version and range selection.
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

package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPickLatestVersionString(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		got, ok := PickLatestVersionString(nil)
		assert.False(t, ok)
		assert.Empty(t, got)
	})

	t.Run("release streams use SLT ordering not lexicographic sort", func(t *testing.T) {
		streams := []string{"2025-6-1", "2026-12", "2027-6"}
		got, ok := PickLatestVersionString(streams)
		assert.True(t, ok)
		assert.Equal(t, "2027-6", got)
	})

	t.Run("single element", func(t *testing.T) {
		got, ok := PickLatestVersionString([]string{"2026-12"})
		assert.True(t, ok)
		assert.Equal(t, "2026-12", got)
	})
}

func TestPaddedVersionsStayEqualForRangesAndShorterSortsOlder(t *testing.T) {
	assert.Equal(t, 0, sltExtendedCompare("1.2", "1.2.0"))
	assert.Equal(t, 0, sltExtendedCompare("1.2.3", "1.2.3.0"))
	assert.Equal(t, 0, sltExtendedCompare("1.0.0-rc", "1.0.0-rc.0"))

	assert.Equal(t, -1, CompareVersionStrings("1.2", "1.2.0"))
	assert.Equal(t, 1, CompareVersionStrings("1.2.0", "1.2"))
	assert.Equal(t, -1, CompareVersionStrings("1.2.3", "1.2.3.0"))
	assert.Equal(t, -1, CompareVersionStrings("1.0.0-rc", "1.0.0-rc.0"))
	assert.Equal(t, -1, CompareVersionStrings("1.0.0-rc.2", "1.0.0-rc.10"))

	loose := sltManifestComparator{allStrict: false}
	assert.True(t, sltSearchManifestCompareSatisfied(loose, "1.2", sltManifestCompareExpr{op: ">=", version: "1.2.0"}))
	assert.False(t, sltSearchManifestCompareSatisfied(loose, "1.3", sltManifestCompareExpr{op: "<", version: "1.3.0"}))

	strict := sltManifestComparator{allStrict: true}
	assert.Equal(t, 0, strict.compare("1.2", "1.2.0"))
	assert.Equal(t, -1, strict.order("1.2", "1.2.0"))

	got, ok := PickLatestVersionString([]string{"1.2", "1.2.0", "1.1.9"})
	assert.True(t, ok)
	assert.Equal(t, "1.2.0", got)
}
