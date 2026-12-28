/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ghostplay

import (
	"fmt"
	"strings"
	"unicode"
)

/*
   ______________              ___________________
   __  ____/__  /________________  /___  __ \__  /_____ _____  __
   _  / __ __  __ \  __ \_  ___/  __/_  /_/ /_  /_  __ `/_  / / /
   / /_/ / _  / / / /_/ /(__  )/ /_ _  ____/_  / / /_/ /_  /_/ /
   \____/  /_/ /_/\____//____/ \__/ /_/     /_/  \__,_/ _\__, /
                                                        /____/

                    2D ASCII GAME ENGINE FOR GO
                     (C) 2027 Rowan Games, Inc.
                        All rights reserved.
*/

// AsciiTable is a text table, mostly used for logging:
//
//	tbl := NewAsciiTable("Name", "Value")
//	tbl.AddRow("Game ID", 42)
//	tbl.AddRow("Game name", "My Cool Game")
//	log.Infof("Game initialized:\n%v", tbl)
//
// The table in the log is:
//
//	+==========================+
//	|   Name    |    Value     |
//	+==========================+
//	| Game ID   | 42           |
//	| Game name | My Cool Game |
//	+--------------------------+
//
// A cell can be any value, and it is formatted like in [fmt.Print]. Text with '\n' takes
// several lines, and then there is a horizontal line between the row and the next one. Use
// [TableCell] to change the alignment or limit the width.
type AsciiTable struct {
	cols   int
	header []tableCell
	rows   [][]tableCell // A nil row is a separator.
}

// TableCell is a value in an [AsciiTable] with its own style.
type TableCell struct {
	Value any

	// Align is the alignment in the column. With [AlignNone] headers are centered and
	// other cells are aligned to the left.
	Align Align

	// MaxWidth is the maximum number of characters in a line. Longer lines are split at
	// spaces, or inside a word if it is too long. 0 means no limit.
	MaxWidth int
}

// tableCell is a cell that is ready to be drawn.
type tableCell struct {
	lines []string
	align Align
}

// NewAsciiTable returns a table with the given header cells. Without them the table has no
// header.
func NewAsciiTable(header ...any) *AsciiTable {
	return &AsciiTable{cols: len(header), header: newTableCells(header, AlignCenter)}
}

// AddRow adds a row. It panics if there are no cells, or if their number is not the same as
// in the header and the other rows.
func (t *AsciiTable) AddRow(cells ...any) {
	if t.cols == 0 {
		t.cols = len(cells)
	}
	if len(cells) == 0 || len(cells) != t.cols {
		panic(fmt.Sprintf("ghostplay: table row has %d cells, want %d", len(cells), max(t.cols, 1)))
	}
	t.rows = append(t.rows, newTableCells(cells, AlignLeft))
}

// AddSeparator adds a horizontal line.
func (t *AsciiTable) AddSeparator() { t.rows = append(t.rows, nil) }

// String returns the table without a newline at the end. A table without a header and rows
// is an empty string.
func (t *AsciiTable) String() string {
	if t.cols == 0 {
		return ""
	}
	widths := make([]int, t.cols) // Column widths, including a space on both sides.
	for _, row := range append([][]tableCell{t.header}, t.rows...) {
		for i, cell := range row {
			for _, line := range cell.lines {
				widths[i] = max(widths[i], visLen(line)+2)
			}
		}
	}
	tableWidth := t.cols - 1
	for _, w := range widths {
		tableWidth += w
	}
	headerLine := "+" + strings.Repeat("=", tableWidth) + "+\n"
	line := "+" + strings.Repeat("-", tableWidth) + "+\n"

	var sb strings.Builder
	if len(t.header) > 0 {
		sb.WriteString(headerLine)
		writeTableRow(&sb, t.header, widths)
		sb.WriteString(headerLine)
	} else {
		sb.WriteString(line)
	}
	for i, row := range t.rows {
		if row == nil {
			sb.WriteString(line)
			continue
		}
		height := writeTableRow(&sb, row, widths)
		if height > 1 && i < len(t.rows)-1 {
			sb.WriteByte('+')
			for _, w := range widths {
				sb.WriteString(strings.Repeat("-", w))
				sb.WriteByte('+')
			}
			sb.WriteByte('\n')
		}
	}
	if len(t.rows) > 0 {
		sb.WriteString(line)
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

// writeTableRow writes the lines of a row and returns their number.
func writeTableRow(sb *strings.Builder, row []tableCell, widths []int) int {
	height := 0
	for _, cell := range row {
		height = max(height, len(cell.lines))
	}
	for y := range height {
		sb.WriteByte('|')
		for i, cell := range row {
			text := ""
			if y < len(cell.lines) {
				text = cell.lines[y]
			}
			space := widths[i] - visLen(text)
			left := 1
			switch cell.align {
			case AlignCenter:
				left = space / 2
			case AlignRight:
				left = space - 1
			}
			sb.WriteString(strings.Repeat(" ", left))
			sb.WriteString(text)
			sb.WriteString(strings.Repeat(" ", space-left))
			sb.WriteByte('|')
		}
		sb.WriteByte('\n')
	}
	return height
}

func newTableCells(vals []any, defaultAlign Align) []tableCell {
	cells := make([]tableCell, len(vals))
	for i, val := range vals {
		c, ok := val.(TableCell)
		if !ok {
			c.Value = val
		}
		if c.Align == AlignNone {
			c.Align = defaultAlign
		}
		cells[i].align = c.Align
		for line := range strings.SplitSeq(fmt.Sprint(c.Value), "\n") {
			cells[i].lines = append(cells[i].lines, wrapLine(line, c.MaxWidth)...)
		}
	}
	return cells
}

// wrapLine splits a line into lines of up to width characters. Lines after the first one
// get the same indent. If width is not positive, the line is not split.
func wrapLine(line string, width int) []string {
	rest := []rune(line)
	if width <= 0 || len(rest) <= width {
		return []string{line}
	}
	text := strings.TrimLeft(line, " ")
	indent := line[:len(line)-len(text)]
	if len(indent) >= width {
		indent = ""
	}
	rest = []rune(indent + strings.TrimRight(text, " "))

	var lines []string
	for len(rest) > width {
		end := width // Inside a word, if there is no space to split at.
		for i := width; i > len(indent); i-- {
			if rest[i] == ' ' {
				end = i
				break
			}
		}
		lines = append(lines, strings.TrimRight(string(rest[:end]), " "))
		rest = []rune(indent + strings.TrimLeft(string(rest[end:]), " "))
	}
	return append(lines, string(rest))
}

// visLen returns the number of characters in s without control characters, which take no
// space on the screen. A tab counts as one character.
func visLen(s string) int {
	n := 0
	for _, ch := range s {
		if ch == '\t' || !unicode.IsControl(ch) {
			n++
		}
	}
	return n
}
