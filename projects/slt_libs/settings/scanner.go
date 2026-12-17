/*******************************************************************************
 * @file
 * @brief Identification of TOML table ranges during settings edits.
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

// Package settings — line-based byte scanner primitives.
//
// These helpers locate TOML structures in the raw bytes of settings.toml
// without round-tripping through a TOML encoder, which is how mutate.go
// preserves user comments and formatting. They are intentionally line-
// oriented and assume the caller has already rejected files containing
// multi-line strings (containsMultilineString); inside a multi-line
// string a `[header]` line could be falsely matched.
//
// The primitives are pure compute over a []byte and have no I/O. They
// underlie the higher-level edit operations (upsertArrayOfTablesEntry,
// deleteArrayOfTablesEntries, the empty-array sentinel maintenance) but
// are deliberately section-agnostic: nothing here knows about [remotes]
// or any specific schema field.
package settings

import (
	"bytes"
	"fmt"
)

// containsMultilineString reports whether data contains a TOML multi-line
// string delimiter (`"""` or `”'`). The byte-level scanner is line-based
// and would mis-locate headers inside such strings; mutation helpers fail
// fast rather than silently corrupt the file. (Today's settings.toml
// schema has no such fields, so this guard is purely defensive.)
func containsMultilineString(data []byte) bool {
	return bytes.Contains(data, []byte(`"""`)) || bytes.Contains(data, []byte(`'''`))
}

// scanArrayOfTablesRanges returns [start, end) byte ranges for every
// [[<header>]] block in data, in file order.
//
//   - start is the start of the [[ header line (including any leading
//     whitespace).
//   - end is the start of the next line whose first non-whitespace
//     character is '[' (i.e. the next table or array-of-tables header,
//     of any kind), or len(data) if the block is the last in the file.
//
// Lines inside multi-line strings are NOT handled; callers must reject
// such files via containsMultilineString.
func scanArrayOfTablesRanges(data []byte, header string) [][2]int {
	target := []byte("[[" + header + "]]")
	var starts []int
	forEachLine(data, func(off int, line []byte) {
		trim := bytes.TrimLeft(line, " \t")
		if !bytes.HasPrefix(trim, target) {
			return
		}
		// After the target, only whitespace, CR, or a # comment may
		// follow on the same line. Anything else means we matched the
		// prefix but it is not a valid header (defensive).
		rest := bytes.TrimLeft(trim[len(target):], " \t")
		if len(rest) == 0 || rest[0] == '#' || rest[0] == '\r' {
			starts = append(starts, off)
		}
	})
	if len(starts) == 0 {
		return nil
	}
	ranges := make([][2]int, len(starts))
	for i, s := range starts {
		ranges[i] = [2]int{s, findNextHeaderOffset(data, s)}
	}
	return ranges
}

// findNextHeaderOffset returns the byte offset of the next line (strictly
// after the line containing `from`) whose first non-whitespace character
// is '[', or len(data) if no such line exists.
func findNextHeaderOffset(data []byte, from int) int {
	// Advance past the current line (the [[header]] line itself).
	i := from
	for i < len(data) && data[i] != '\n' {
		i++
	}
	if i < len(data) {
		i++ // step over the '\n'
	}
	end := len(data)
	forEachLineFrom(data, i, func(off int, line []byte) bool {
		trim := bytes.TrimLeft(line, " \t")
		if len(trim) > 0 && trim[0] == '[' {
			end = off
			return false
		}
		return true
	})
	return end
}

// tableRange locates the first `[<table>]` header line in data and
// returns the byte range [start, end) covering it through the start of
// the next table header (or EOF).
//
// Assumption: the caller passes a file already accepted by BurntSushi
// (TOML rejects table redefinition), so matching the FIRST `[<table>]`
// header line is unambiguous in any well-formed settings.toml. TOML
// permits trailing comments on table headers, so `[<table>] # comment`
// is treated as the same table.
func tableRange(data []byte, table string) (int, int, bool) {
	start := -1
	end := len(data)
	target := []byte("[" + table + "]")
	forEachLine(data, func(off int, line []byte) {
		if start >= 0 && end != len(data) {
			return
		}
		trim := bytes.TrimSpace(line)
		if start < 0 {
			if isHeaderLine(trim, target) {
				start = off
			}
			return
		}
		if len(trim) > 0 && trim[0] == '[' {
			end = off
		}
	})
	if start < 0 {
		return 0, 0, false
	}
	return start, end, true
}

func isHeaderLine(trimmedLine, target []byte) bool {
	if !bytes.HasPrefix(trimmedLine, target) {
		return false
	}
	rest := bytes.TrimLeft(trimmedLine[len(target):], " \t")
	return len(rest) == 0 || rest[0] == '#'
}

// isEmptyArrayLine reports whether line is a `<key> = []` line for the
// given key, ignoring whitespace and trailing # comments. It does NOT
// match the multi-line empty-array form (`<key> = [\n]`); callers should
// not rely on isEmptyArrayLine for user-authored exotic forms.
func isEmptyArrayLine(line []byte, key string) bool {
	trim := bytes.TrimSpace(line)
	if i := bytes.IndexByte(trim, '#'); i >= 0 {
		trim = bytes.TrimSpace(trim[:i])
	}
	trim = bytes.ReplaceAll(trim, []byte(" "), nil)
	trim = bytes.ReplaceAll(trim, []byte("\t"), nil)
	return bytes.Equal(trim, []byte(key+"=[]"))
}

// replaceEmptyArrayLine replaces a `<key> = []` line found inside
// `[<table>]` with replacement. Returns (candidate, true) on success and
// (nil, false) if either the table or the empty-array line is missing.
func replaceEmptyArrayLine(data []byte, table, key, replacement string) ([]byte, bool) {
	return editEmptyArrayLine(data, table, key, []byte(replacement), true)
}

// insertEmptyArrayLine inserts a `<key> = []\n` line immediately after
// the `[<table>]` header. Returns (candidate, true) on success and
// (nil, false) if the table is missing (caller should fall back to
// appending a fresh `[<table>]\n<key> = []\n` block).
func insertEmptyArrayLine(data []byte, table, key string) ([]byte, bool) {
	return editEmptyArrayLine(data, table, key, []byte(fmt.Sprintf("%s = []\n", key)), false)
}

func editEmptyArrayLine(data []byte, table, key string, replacement []byte, replace bool) ([]byte, bool) {
	tableStart, tableEnd, ok := tableRange(data, table)
	if !ok {
		return nil, false
	}
	if replace {
		var lineStart, lineEnd int
		found := false
		forEachLineFrom(data, tableStart, func(off int, line []byte) bool {
			if off >= tableEnd {
				return false
			}
			if isEmptyArrayLine(line, key) {
				lineStart = off
				lineEnd = off + len(line)
				if lineEnd < len(data) && data[lineEnd] == '\n' {
					lineEnd++
				}
				found = true
				return false
			}
			return true
		})
		if !found {
			return nil, false
		}
		out := append([]byte(nil), data[:lineStart]...)
		out = append(out, replacement...)
		out = append(out, data[lineEnd:]...)
		return out, true
	}
	insertAt := tableStart
	for insertAt < len(data) && data[insertAt] != '\n' {
		insertAt++
	}
	if insertAt < len(data) {
		insertAt++
	}
	out := append([]byte(nil), data[:insertAt]...)
	out = append(out, replacement...)
	out = append(out, data[insertAt:]...)
	return out, true
}

// forEachLine invokes fn(offset, lineBytes) for every line in data,
// where offset is the byte index of the first character of the line
// and lineBytes does NOT include the trailing '\n'. The final line is
// emitted whether or not it ends in '\n'.
func forEachLine(data []byte, fn func(off int, line []byte)) {
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			fn(start, data[start:i])
			start = i + 1
		}
	}
	if start < len(data) {
		fn(start, data[start:])
	}
}

// forEachLineFrom is forEachLine starting at byte offset `from`. fn may
// return false to stop iteration early.
func forEachLineFrom(data []byte, from int, fn func(off int, line []byte) bool) {
	start := from
	for i := from; i < len(data); i++ {
		if data[i] == '\n' {
			if !fn(start, data[start:i]) {
				return
			}
			start = i + 1
		}
	}
	if start < len(data) {
		fn(start, data[start:])
	}
}
