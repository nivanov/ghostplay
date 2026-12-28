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
	"slices"
	"strings"
	"testing"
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

func checkTable(t *testing.T, name string, tbl *AsciiTable, want string) {
	t.Helper()
	if got, want := tbl.String(), strings.Join(ArtLinesMargin('#', want), "\n"); got != want {
		t.Errorf("%s: got\n%s\nwant\n%s", name, got, want)
	}
}

// The expected tables in this test are the output of the Scala code.
func TestAsciiTable(t *testing.T) {
	tbl := NewAsciiTable("ID", "Two\nlines", "Even")
	tbl.AddRow(1, "a\n\nccc", true)
	tbl.AddRow(22, "x", "")
	tbl.AddRow(3, "d\ne", "last")
	checkTable(t, "lines", tbl, `
		#+===================+
		#| ID |  Two  | Even |
		#|    | lines |      |
		#+===================+
		#| 1  | a     | true |
		#|    |       |      |
		#|    | ccc   |      |
		#+----+-------+------+
		#| 22 | x     |      |
		#| 3  | d     | last |
		#|    | e     |      |
		#+-------------------+
	`)

	tbl = NewAsciiTable()
	tbl.AddRow("no", "header")
	checkTable(t, "no header", tbl, `
		#+-------------+
		#| no | header |
		#+-------------+
	`)

	checkTable(t, "only header", NewAsciiTable("only", "header"), `
		#+===============+
		#| only | header |
		#+===============+
	`)

	tbl = NewAsciiTable("Left", "Center", "Right")
	for _, s := range []string{"a", "long text"} {
		tbl.AddRow(s, TableCell{Value: s, Align: AlignCenter}, TableCell{Value: s, Align: AlignRight})
	}
	checkTable(t, "align", tbl, `
		#+===================================+
		#|   Left    |  Center   |   Right   |
		#+===================================+
		#| a         |     a     |         a |
		#| long text | long text | long text |
		#+-----------------------------------+
	`)

	if s := NewAsciiTable().String(); s != "" {
		t.Errorf("an empty table is %q", s)
	}
}

// TestAsciiTableControlChars is a port of CPAsciiTableTests.equalityTest, which only prints
// the table.
func TestAsciiTableControlChars(t *testing.T) {
	const c = "\x02\a"
	tbl := NewAsciiTable("Header 1", "Header "+c+c+c+"2", "Header 3")
	tbl.AddRow("Cell 1.1", "Cell 1.2", "Cell "+c+" 1.3")
	tbl.AddSeparator()
	tbl.AddRow("Cell "+strings.Repeat(c, 7)+"2.1", "Cell 2.2", "Cell 2.3")

	want := strings.Join(ArtLinesMargin('#', `
		#+=================================+
		#| Header 1 | Header 2 | Header 3  |
		#+=================================+
		#| Cell 1.1 | Cell 1.2 | Cell  1.3 |
		#+---------------------------------+
		#| Cell 2.1 | Cell 2.2 | Cell 2.3  |
		#+---------------------------------+
	`), "\n")
	if got := strings.NewReplacer("\x02", "", "\a", "").Replace(tbl.String()); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestAsciiTableMaxWidth(t *testing.T) {
	tbl := NewAsciiTable()
	tbl.AddRow(TableCell{Value: "one two\nthree", MaxWidth: 5}, 1)
	checkTable(t, "max width", tbl, `
		#+-----------+
		#| one   | 1 |
		#| two   |   |
		#| three |   |
		#+-----------+
	`)
}

func TestAsciiTableRowSize(t *testing.T) {
	expectPanic(t, "a row without cells", func() { NewAsciiTable().AddRow() })
	expectPanic(t, "a short row", func() { NewAsciiTable("a", "b").AddRow(1) })
	expectPanic(t, "uneven rows", func() {
		tbl := NewAsciiTable()
		tbl.AddRow(1)
		tbl.AddRow(1, 2)
	})
}

func TestWrapLine(t *testing.T) {
	tests := []struct {
		line  string
		width int
		want  []string
	}{
		{"", 3, []string{""}},
		{"one two", 0, []string{"one two"}},
		{"one two", 7, []string{"one two"}},
		{"one two", 6, []string{"one", "two"}},
		{"one two", 3, []string{"one", "two"}},
		{"one   two  ", 4, []string{"one", "two"}},
		{"one two verylongword end", 5, []string{"one", "two", "veryl", "ongwo", "rd", "end"}},
		{"  one two", 5, []string{"  one", "  two"}},
		{"  abcdef", 4, []string{"  ab", "  cd", "  ef"}},
		{"    abcd", 3, []string{"abc", "d"}},
		{"     ", 3, []string{""}},
		{"яяя яя", 3, []string{"яяя", "яя"}},
	}
	for _, tt := range tests {
		if got := wrapLine(tt.line, tt.width); !slices.Equal(got, tt.want) {
			t.Errorf("wrapLine(%q, %d) = %q, want %q", tt.line, tt.width, got, tt.want)
		}
	}
}

// TestVisLen is a port of CPAsciiTableTests.visLengthTest.
func TestVisLen(t *testing.T) {
	const c = "\x02\a"
	for s, want := range map[string]int{c: 0, "ab" + c + c + "ef" + c + "\t": 5, c + " ": 1, "яя": 2} {
		if got := visLen(s); got != want {
			t.Errorf("visLen(%q) = %d, want %d", s, got, want)
		}
	}
}

// TestAsciiTableOptions compares tables with the output of the Scala version.
func TestAsciiTableOptions(t *testing.T) {
	newTable := func() *AsciiTable {
		tbl := NewAsciiTable(TableCell{Value: "A", LeftPad: 3, RightPad: -1, Align: AlignLeft}, "Bcd")
		tbl.AddRow(
			TableCell{Value: "x\nyy", LeftPad: -1, RightPad: 2, Align: AlignRight},
			TableCell{Value: 1, LeftPad: 2, RightPad: 3, Align: AlignCenter},
		)
		tbl.AddRow("z", 2)
		tbl.AddRow("w", 3)
		return tbl
	}
	checkTable(t, "padding", newTable(), `
		#+===========+
		#|   A| Bcd  |
		#+===========+
		#| x  |  1   |
		#|yy  |      |
		#+----+------+
		#| z  | 2    |
		#| w  | 3    |
		#+-----------+
	`)

	tbl := newTable()
	tbl.RowBorders = true
	checkTable(t, "row borders", tbl, `
		#+===========+
		#|   A| Bcd  |
		#+===========+
		#| x  |  1   |
		#|yy  |      |
		#+----+------+
		#| z  | 2    |
		#+----+------+
		#| w  | 3    |
		#+-----------+
	`)

	tbl = newTable()
	tbl.MultiLineBorders = false
	checkTable(t, "no borders", tbl, `
		#+===========+
		#|   A| Bcd  |
		#+===========+
		#| x  |  1   |
		#|yy  |      |
		#| z  | 2    |
		#| w  | 3    |
		#+-----------+
	`)

	tbl = NewAsciiTable()
	tbl.AddRow(TableCell{Value: "one two three", MaxWidth: 4, BreakWords: true})
	checkTable(t, "BreakWords", tbl, `
		#+------+
		#| one  |
		#| two  |
		#| thre |
		#| e    |
		#+------+
	`)
}

func TestAsciiTableMargin(t *testing.T) {
	tbl := NewAsciiTable("a")
	tbl.Margin = Insets{Top: 1, Left: 3, Bottom: 2, Right: 2}
	want := " \n   +===+  \n   | a |  \n   +===+  \n \n "
	if got := tbl.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	tbl.Margin = UniformInsets(-1)
	checkTable(t, "negative margin", tbl, `
		#+===+
		#| a |
		#+===+
	`)
}

func TestAsciiTableImage(t *testing.T) {
	tbl := NewAsciiTable("a\x02b")
	tbl.Margin = Insets{Top: 1, Left: 1}
	img := tbl.Image(func(ch rune, _, _ int) Pixel { return NewPixel(ch, ColorWhite) })
	checkImage(t, "Image", img, "       ", " +====+", " | ab |", " +====+")
}
