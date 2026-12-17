/*******************************************************************************
 * @file
 * @brief Terminal-width-aware column and table formatting.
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
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// DefaultTerminalWidth is used when the terminal size cannot be determined.
const DefaultTerminalWidth = 80

// TerminalWidth returns the number of columns of stdout, or DefaultTerminalWidth
// if the size cannot be determined (e.g. non-TTY or error).
func TerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return DefaultTerminalWidth
	}
	return width
}

// ColumnFormat describes a column layout shared by one or more lists of items.
// Build it with NewColumnFormat so every list printed with it uses the same
// column width and column count.
type ColumnFormat struct {
	MaxItemLen    int
	SpaceBuffer   int
	TerminalWidth int
	Columns       int
}

// ColumnWidth returns the padded width of each column.
func (f ColumnFormat) ColumnWidth() int {
	return max(f.MaxItemLen+f.SpaceBuffer, 1)
}

// NewColumnFormat calculates a ColumnFormat for the current stdout terminal
// width, sized to the longest item across all given lists plus spaceBuffer.
func NewColumnFormat(spaceBuffer int, lists ...[]string) ColumnFormat {
	return NewColumnFormatForWidth(TerminalWidth(), spaceBuffer, lists...)
}

// NewColumnFormatForWidth is NewColumnFormat with an explicit terminal width.
func NewColumnFormatForWidth(termWidth, spaceBuffer int, lists ...[]string) ColumnFormat {
	f := ColumnFormat{
		MaxItemLen:    MaxItemLen(lists...),
		SpaceBuffer:   max(spaceBuffer, 0),
		TerminalWidth: max(termWidth, 1),
	}
	f.Columns = max(f.TerminalWidth/f.ColumnWidth(), 1)
	return f
}

// MaxItemLen returns the length of the longest item across all given lists.
func MaxItemLen(lists ...[]string) int {
	maxLen := 0
	for _, items := range lists {
		for _, item := range items {
			maxLen = max(maxLen, len(item))
		}
	}
	return maxLen
}

// FormatInColumns lays out items in column-major order (down, then across)
// using the column width and column count from format.
func FormatInColumns(items []string, format ColumnFormat) string {
	if len(items) == 0 {
		return ""
	}
	colWidth := format.ColumnWidth()
	cols := min(max(format.Columns, 1), len(items))
	rows := (len(items) + cols - 1) / cols

	var sb strings.Builder
	for r := range rows {
		for c := range cols {
			idx := c*rows + r
			if idx >= len(items) {
				continue
			}
			item := items[idx]
			isLastInRow := true
			for nc := c + 1; nc < cols; nc++ {
				if nc*rows+r < len(items) {
					isLastInRow = false
					break
				}
			}
			if isLastInRow {
				sb.WriteString(item)
			} else {
				fmt.Fprintf(&sb, "%-*s", colWidth, item)
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// TableFormat describes a row-oriented layout shared by a header and every data row.
// Build it with NewTableFormat so each column has one width: the longest cell in
// that column plus SpaceBuffer. FormatTable does not pad the last cell in a row.
type TableFormat struct {
	Widths      []int
	SpaceBuffer int
}

// NewTableFormat sizes each column from the longest cell in that column plus spaceBuffer.
// A non-positive spaceBuffer is treated as zero. Each width is at least 1.
func NewTableFormat(spaceBuffer int, columns ...[]string) TableFormat {
	spaceBuffer = max(spaceBuffer, 0)
	widths := make([]int, len(columns))
	for i, col := range columns {
		widths[i] = max(MaxItemLen(col)+spaceBuffer, 1)
	}
	return TableFormat{Widths: widths, SpaceBuffer: spaceBuffer}
}

// FormatTable left-aligns each cell to the column width from format.
// The last cell in a row is not padded. Each row ends with a newline.
// An empty row list returns an empty string.
func FormatTable(rows [][]string, format TableFormat) string {
	if len(rows) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, row := range rows {
		for c, cell := range row {
			if c == len(row)-1 || c >= len(format.Widths) {
				sb.WriteString(cell)
				continue
			}
			fmt.Fprintf(&sb, "%-*s", format.Widths[c], cell)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
