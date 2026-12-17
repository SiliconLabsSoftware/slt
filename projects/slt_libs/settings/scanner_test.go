/*******************************************************************************
 * @file
 * @brief Tests identification of TOML table ranges during settings edits.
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

// Package settings unit tests — line-based byte scanner primitives.
//
// These tests pin down the contract of the section-agnostic byte
// scanners in scanner.go (forEachLine / forEachLineFrom,
// scanArrayOfTablesRanges / findNextHeaderOffset, tableRange,
// isEmptyArrayLine, replaceEmptyArrayLine / insertEmptyArrayLine,
// containsMultilineString). They are exercised in detail here so the
// higher-level mutation tests can stay focused on observable settings.toml
// outcomes.
package settings

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestScanArrayOfTablesRanges_BasicShape directly exercises the scanner so
// the byte boundaries are documented and locked in.
func TestScanArrayOfTablesRanges_BasicShape(t *testing.T) {
	data := []byte("# preamble\n\n" + // 12 bytes
		"[[remotes.sources]]\nname=\"A\"\nurl=\"https://a/\"\n\n" + // block 1
		"[other.section]\nx = 1\n\n" + // unrelated section
		"[[remotes.sources]]\nname=\"B\"\nurl=\"https://b/\"\n") // block 2

	ranges := scanArrayOfTablesRanges(data, "remotes.sources")
	if !assert.Len(t, ranges, 2) {
		return
	}

	// Block 1 starts after preamble + blank line.
	block1Start := strings.Index(string(data), "[[remotes.sources]]")
	assert.Equal(t, block1Start, ranges[0][0])
	// Block 1 ends at the start of "[other.section]".
	block1End := strings.Index(string(data), "[other.section]")
	assert.Equal(t, block1End, ranges[0][1])

	// Block 2 starts at the LAST [[remotes.sources]] occurrence.
	block2Start := strings.LastIndex(string(data), "[[remotes.sources]]")
	assert.Equal(t, block2Start, ranges[1][0])
	// Block 2 runs to EOF.
	assert.Equal(t, len(data), ranges[1][1])
}

// TestScanArrayOfTablesRanges_None on a file with no matching headers.
func TestScanArrayOfTablesRanges_None(t *testing.T) {
	data := []byte("# nothing to see\n[other.section]\nx = 1\n")
	assert.Nil(t, scanArrayOfTablesRanges(data, "remotes.sources"))
}

// TestScanArrayOfTablesRanges_RejectsHeaderPrefixCollisions ensures the
// scanner does not match `[[remotes.sources]]` prefixes that are
// extended into a different (longer) header on the same line.
func TestScanArrayOfTablesRanges_RejectsHeaderPrefixCollisions(t *testing.T) {
	data := []byte("[[remotes.sources.deeper]]\nx = 1\n")
	assert.Nil(t, scanArrayOfTablesRanges(data, "remotes.sources"))
}

// TestContainsMultilineString covers both delimiter forms; the byte
// scanner refuses files that contain either.
func TestContainsMultilineString(t *testing.T) {
	assert.True(t, containsMultilineString([]byte(`x = """abc"""`)))
	assert.True(t, containsMultilineString([]byte("x = '''abc'''")))
	assert.False(t, containsMultilineString([]byte(`x = "abc"`)))
	assert.False(t, containsMultilineString([]byte("x = 'abc'")))
}

// TestTableRange_Found locates the first `[<table>]` header line and
// returns the byte range covering it through the start of the next table
// header (or EOF).
func TestTableRange_Found(t *testing.T) {
	data := []byte("# preamble\n[remotes]\nsources = []\n[other]\nx = 1\n")
	start, end, ok := tableRange(data, "remotes")
	assert.True(t, ok)
	assert.Equal(t, strings.Index(string(data), "[remotes]"), start)
	assert.Equal(t, strings.Index(string(data), "[other]"), end)
}

// TestTableRange_FoundWithTrailingComment verifies TOML's legal
// `[table] # comment` form is treated as the matching table header.
func TestTableRange_FoundWithTrailingComment(t *testing.T) {
	data := []byte("# preamble\n[remotes] # user note\nsources = []\n[other]\nx = 1\n")
	start, end, ok := tableRange(data, "remotes")
	assert.True(t, ok)
	assert.Equal(t, strings.Index(string(data), "[remotes]"), start)
	assert.Equal(t, strings.Index(string(data), "[other]"), end)
}

// TestTableRange_Missing returns ok=false when the table header is not
// present; callers fall back to appending a fresh [<table>] block.
func TestTableRange_Missing(t *testing.T) {
	data := []byte("# preamble\n[other]\nx = 1\n")
	_, _, ok := tableRange(data, "remotes")
	assert.False(t, ok)
}

// TestTableRange_LastTable returns end=len(data) when the matched table
// is the last in the file.
func TestTableRange_LastTable(t *testing.T) {
	data := []byte("[other]\nx = 1\n[remotes]\nsources = []\n")
	start, end, ok := tableRange(data, "remotes")
	assert.True(t, ok)
	assert.Equal(t, strings.Index(string(data), "[remotes]"), start)
	assert.Equal(t, len(data), end)
}

// TestIsEmptyArrayLine covers the matcher's tolerance to surrounding
// whitespace and trailing # comments, and its rejection of unrelated
// keys / non-empty arrays.
func TestIsEmptyArrayLine(t *testing.T) {
	assert.True(t, isEmptyArrayLine([]byte("sources = []"), "sources"))
	assert.True(t, isEmptyArrayLine([]byte("  sources   =   []   "), "sources"))
	assert.True(t, isEmptyArrayLine([]byte("sources = [] # opted out"), "sources"))
	assert.True(t, isEmptyArrayLine([]byte("\tsources\t=\t[]"), "sources"))
	assert.False(t, isEmptyArrayLine([]byte("sources = [\"x\"]"), "sources"))
	assert.False(t, isEmptyArrayLine([]byte("# sources = []"), "sources"))
	assert.False(t, isEmptyArrayLine([]byte("other = []"), "sources"))
}

// TestReplaceEmptyArrayLine replaces a `<key> = []` line found inside a
// matching `[<table>]` table with the supplied replacement.
func TestReplaceEmptyArrayLine(t *testing.T) {
	data := []byte("[remotes]\nsources = []\n[other]\nx = 1\n")
	replacement := "[[remotes.sources]]\nname = \"AR\"\nurl = \"https://ar.example.com/\"\n"
	out, ok := replaceEmptyArrayLine(data, "remotes", "sources", replacement)
	if assert.True(t, ok) {
		assert.Contains(t, string(out), "[[remotes.sources]]")
		assert.NotContains(t, string(out), "sources = []")
		assert.Contains(t, string(out), "[other]")
	}
}

// TestReplaceEmptyArrayLine_TableMissing returns ok=false so callers can
// fall back to an append.
func TestReplaceEmptyArrayLine_TableMissing(t *testing.T) {
	data := []byte("[other]\nx = 1\n")
	out, ok := replaceEmptyArrayLine(data, "remotes", "sources", "[[remotes.sources]]\n")
	assert.False(t, ok)
	assert.Nil(t, out)
}

// TestInsertEmptyArrayLine inserts a `<key> = []\n` line directly after
// the `[<table>]` header, preserving any user content already inside the
// table.
func TestInsertEmptyArrayLine(t *testing.T) {
	data := []byte("[remotes]\n# user-authored note\n[other]\nx = 1\n")
	out, ok := insertEmptyArrayLine(data, "remotes", "sources")
	if assert.True(t, ok) {
		assert.Contains(t, string(out), "[remotes]\nsources = []\n# user-authored note")
		assert.Contains(t, string(out), "[other]")
	}
}

// TestForEachLine emits every line and exposes its starting offset; the
// final line is yielded whether or not the file ends in '\n'.
func TestForEachLine(t *testing.T) {
	data := []byte("a\nb\nc")
	var got []string
	var offsets []int
	forEachLine(data, func(off int, line []byte) {
		offsets = append(offsets, off)
		got = append(got, string(line))
	})
	assert.Equal(t, []string{"a", "b", "c"}, got)
	assert.Equal(t, []int{0, 2, 4}, offsets)
}

// TestForEachLineFrom_StopsEarly verifies the early-return contract: when
// fn returns false, iteration stops without visiting later lines.
func TestForEachLineFrom_StopsEarly(t *testing.T) {
	data := []byte("a\nb\nc\nd\n")
	var got []string
	forEachLineFrom(data, 2, func(off int, line []byte) bool {
		got = append(got, string(line))
		return string(line) != "c"
	})
	assert.Equal(t, []string{"b", "c"}, got)
}
