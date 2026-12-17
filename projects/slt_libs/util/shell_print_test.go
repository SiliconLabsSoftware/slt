/*******************************************************************************
 * @file
 * @brief Tests terminal-width-aware column and table formatting.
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

//Package util implementation
package util

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func formatLines(items []string, format ColumnFormat) []string {
	return strings.Split(strings.TrimSuffix(FormatInColumns(items, format), "\n"), "\n")
}

func TestNewColumnFormatForWidth(t *testing.T) {
	// maxLen=5 ("ccccc"), buffer=3 → colWidth=8; termWidth=20 → 2 cols.
	f := NewColumnFormatForWidth(20, 3, []string{"a"}, []string{"ccccc", "dd"})
	assert.Equal(t, ColumnFormat{MaxItemLen: 5, SpaceBuffer: 3, TerminalWidth: 20, Columns: 2}, f)
	assert.Equal(t, 8, f.ColumnWidth())
}

func TestNewColumnFormatForWidth_WideItemForcesOneColumn(t *testing.T) {
	f := NewColumnFormatForWidth(10, 2, []string{"verylongname"})
	assert.Equal(t, 1, f.Columns)
}

func TestNewColumnFormatForWidth_ClampsNonPositiveInputs(t *testing.T) {
	f := NewColumnFormatForWidth(0, -1, []string{"ab"})
	assert.Equal(t, 1, f.TerminalWidth)
	assert.Equal(t, 0, f.SpaceBuffer)
	assert.Equal(t, 1, f.Columns)
}

func TestNewColumnFormat_UsesTerminalWidth(t *testing.T) {
	f := NewColumnFormat(2, []string{"x"})
	assert.Equal(t, TerminalWidth(), f.TerminalWidth)
}

func TestFormatInColumns_Empty(t *testing.T) {
	f := NewColumnFormatForWidth(80, 2, []string{"x"})
	assert.Equal(t, "", FormatInColumns(nil, f))
	assert.Equal(t, "", FormatInColumns([]string{}, f))
}

func TestFormatInColumns_ColumnMajor(t *testing.T) {
	// colWidth = 1+1 = 2, termWidth 4 → 2 cols, 2 rows.
	items := []string{"a", "b", "c", "d"}
	f := NewColumnFormatForWidth(4, 1, items)
	assert.Equal(t, []string{"a c", "b d"}, formatLines(items, f))
}

func TestFormatInColumns_UsesMaxLenPlusBuffer(t *testing.T) {
	// colWidth = 3+2 = 5; termWidth=10 → 2 cols; 3 items → 2 rows.
	items := []string{"aaa", "bbb", "ccc"}
	f := NewColumnFormatForWidth(10, 2, items)
	assert.Equal(t, []string{"aaa  ccc", "bbb"}, formatLines(items, f))
}

func TestFormatInColumns_WideItemForcesOneColumn(t *testing.T) {
	items := []string{"verylongname", "short"}
	f := NewColumnFormatForWidth(10, 2, items)
	assert.Equal(t, []string{"verylongname", "short"}, formatLines(items, f))
}

func TestFormatInColumns_ZeroBufferHasNoGap(t *testing.T) {
	items := []string{"ab", "cd"}
	f := NewColumnFormatForWidth(4, -1, items)
	assert.Equal(t, []string{"abcd"}, formatLines(items, f))
}

func TestFormatInColumns_SharedFormatAcrossGroups(t *testing.T) {
	// Groups printed separately with one shared format line up identically,
	// regardless of their own longest item.
	groupA := []string{"a", "b", "c", "d"}
	groupB := []string{"longname", "e", "f", "g"}
	f := NewColumnFormatForWidth(20, 2, groupA, groupB) // colWidth=10 → 2 cols

	linesA := formatLines(groupA, f)
	linesB := formatLines(groupB, f)
	assert.Equal(t, []string{"a         c", "b         d"}, linesA)
	assert.Equal(t, []string{"longname  f", "e         g"}, linesB)
	assert.Equal(t, strings.Index(linesA[0], "c"), strings.Index(linesB[0], "f"))
}

func TestFormatInColumns_FewerItemsThanColumns(t *testing.T) {
	items := []string{"a", "b"}
	f := NewColumnFormatForWidth(80, 1, items)
	assert.Equal(t, []string{"a b"}, formatLines(items, f))
}

func TestMaxItemLen(t *testing.T) {
	assert.Equal(t, 0, MaxItemLen())
	assert.Equal(t, 0, MaxItemLen(nil, []string{}))
	assert.Equal(t, 3, MaxItemLen([]string{"a", "bbb"}))
	assert.Equal(t, 5, MaxItemLen([]string{"a"}, []string{"ccccc", "dd"}))
}

func TestTerminalWidth_FallbackConstant(t *testing.T) {
	assert.Equal(t, 80, DefaultTerminalWidth)
}

func TestNewTableFormat_PerColumnWidthIncludesHeader(t *testing.T) {
	f := NewTableFormat(3,
		[]string{"id", "longer"},
		[]string{"name", "n"},
	)
	assert.Equal(t, TableFormat{Widths: []int{9, 7}, SpaceBuffer: 3}, f)
}

func TestNewTableFormat_ClampsNegativeBuffer(t *testing.T) {
	f := NewTableFormat(-2, []string{"ab"})
	assert.Equal(t, 0, f.SpaceBuffer)
	assert.Equal(t, []int{2}, f.Widths)
}

func TestNewTableFormat_EmptyColumnUsesMinimumWidth(t *testing.T) {
	f := NewTableFormat(0, []string{""}, nil)
	assert.Equal(t, []int{1, 1}, f.Widths)
}

func TestFormatTable_Empty(t *testing.T) {
	f := NewTableFormat(2, []string{"a"})
	assert.Equal(t, "", FormatTable(nil, f))
	assert.Equal(t, "", FormatTable([][]string{}, f))
}

func TestFormatTable_AlignsAndLeavesLastUnpadded(t *testing.T) {
	f := NewTableFormat(3,
		[]string{"launchId", "lid", "longer"},
		[]string{"label", "My Tool", ""},
		[]string{"packagePath", "/p", "/longer/path"},
	)
	got := FormatTable([][]string{
		{"launchId", "label", "packagePath"},
		{"lid", "My Tool", "/p"},
		{"longer", "", "/longer/path"},
	}, f)
	assert.Equal(t, ""+
		"launchId   label     packagePath\n"+
		"lid        My Tool   /p\n"+
		"longer               /longer/path\n", got)
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	pathAt := strings.Index(lines[0], "packagePath")
	assert.Equal(t, pathAt, strings.Index(lines[1], "/p"))
	assert.Equal(t, pathAt, strings.Index(lines[2], "/longer/path"))
	for _, line := range lines {
		assert.Equal(t, strings.TrimRight(line, " "), line)
	}
}

func TestFormatTable_ShortRowAndExtraCells(t *testing.T) {
	f := NewTableFormat(1, []string{"aa"}, []string{"bb"})
	got := FormatTable([][]string{
		{},
		{"only"},
		{"aa", "bb", "extra"},
	}, f)
	assert.Equal(t, "\nonly\naa bb extra\n", got)
}
