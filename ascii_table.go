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
	"slices"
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
// [TableCell] to change the alignment and the padding or to limit the width.
type AsciiTable struct {
	// Margin is the empty space around the table, in characters. Negative values are like 0.
	Margin Insets

	// RowBorders adds a horizontal line between all rows. The default is false.
	RowBorders bool

	// MultiLineBorders adds a horizontal line after rows with several lines. [NewAsciiTable] sets it
	// to true.
	MultiLineBorders bool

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

	// BreakWords splits lines that are too long exactly at MaxWidth, also inside words.
	BreakWords bool

	// LeftPad and RightPad are the numbers of spaces between the text and the sides of the cell. 0
	// means the default, which is one space. Use a negative value for no space.
	LeftPad, RightPad int
}

// tableCell is a cell that is ready to be drawn.
type tableCell struct {
	lines             []string
	align             Align
	leftPad, rightPad int
}

// NewAsciiTable returns a table with the given header cells. Without them the table has no
// header.
func NewAsciiTable(header ...any) *AsciiTable {
	return &AsciiTable{
		MultiLineBorders: true,
		cols:             len(header),
		header:           newTableCells(header, AlignCenter),
	}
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
	widths := make([]int, t.cols) // Column widths, including the padding.
	for _, row := range append([][]tableCell{t.header}, t.rows...) {
		for i, cell := range row {
			for _, line := range cell.lines {
				widths[i] = max(widths[i], visLen(line)+cell.leftPad+cell.rightPad)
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
		if i < len(t.rows)-1 && (t.RowBorders || t.MultiLineBorders && height > 1) {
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
	return t.addMargin(strings.TrimSuffix(sb.String(), "\n"))
}

func (t *AsciiTable) addMargin(s string) string {
	if t.Margin.IsZero() {
		return s
	}
	m := t.Margin.Map(func(d int) int { return max(d, 0) })
	left, right := strings.Repeat(" ", m.Left), strings.Repeat(" ", m.Right)
	s = left + strings.ReplaceAll(s, "\n", right+"\n"+left) + right
	return strings.Repeat(" \n", m.Top) + s + strings.Repeat("\n ", m.Bottom)
}

// Image returns an image of the table, for example to show it in a game. The skin function returns
// the pixel for each character and its position. Control characters are left out.
func (t *AsciiTable) Image(skin func(ch rune, x, y int) Pixel) *Image {
	lines := strings.Split(t.String(), "\n")
	for i, line := range lines {
		lines[i] = strings.Map(func(ch rune) rune {
			if !isVisible(ch) {
				return -1
			}
			return ch
		}, line)
	}
	return ImageFromLines(lines, skin)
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
			left := cell.leftPad
			switch cell.align {
			case AlignCenter:
				left = space / 2
			case AlignRight:
				left = space - cell.rightPad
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
		cells[i] = tableCell{align: c.Align, leftPad: cellPad(c.LeftPad), rightPad: cellPad(c.RightPad)}
		for line := range strings.SplitSeq(fmt.Sprint(c.Value), "\n") {
			if c.BreakWords && c.MaxWidth > 0 {
				cells[i].lines = append(cells[i].lines, cutLine(line, c.MaxWidth)...)
			} else {
				cells[i].lines = append(cells[i].lines, wrapLine(line, c.MaxWidth)...)
			}
		}
	}
	return cells
}

// cellPad returns the number of spaces for a padding option of [TableCell].
func cellPad(pad int) int {
	if pad == 0 {
		return 1
	}
	return max(pad, 0)
}

// cutLine splits a line into lines of width characters. The last one can be shorter.
func cutLine(line string, width int) []string {
	if line == "" {
		return []string{""}
	}
	var lines []string
	for part := range slices.Chunk([]rune(line), width) {
		lines = append(lines, string(part))
	}
	return lines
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

// isVisible reports whether ch takes space on the screen, which control characters don't. A tab
// counts as visible.
func isVisible(ch rune) bool { return ch == '\t' || !unicode.IsControl(ch) }

// visLen returns the number of visible characters in s.
func visLen(s string) int {
	n := 0
	for _, ch := range s {
		if isVisible(ch) {
			n++
		}
	}
	return n
}
