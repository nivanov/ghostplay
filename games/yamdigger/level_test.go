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

package main

import (
	"strings"
	"testing"
	"testing/fstest"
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

// validMap returns the lines of a map file with row 0 in line 3.
func validMap() []string {
	lines := []string{"Stage #1", "{", "#<>" + strings.Repeat("#", 12) + "  " + strings.Repeat("#", 13) + "  " + strings.Repeat("#", 18)}
	for range 13 {
		lines = append(lines, "#[]"+strings.Repeat(" ", 46)+"#")
	}
	return append(lines, "#[]$%^1234"+strings.Repeat(" ", 39)+"#", strings.Repeat("#", 50), "}", "Legend: x")
}

func TestParseLevel(t *testing.T) {
	for _, sep := range []string{"\n", "\r\n"} {
		l, err := parseLevel("a.map", strings.Join(validMap(), sep))
		if err != nil {
			t.Fatal(err)
		}
		if l.name != "a.map" || l.yams != 1 || l.doorX != 1 {
			t.Errorf("name = %q, yams = %d, doorX = %d", l.name, l.yams, l.doorX)
		}
		var row [11]cell
		for x := range row {
			row[x] = l.cells[x][14]
		}
		want := [11]cell{
			cellSolid, cellLadderL, cellLadderR, cellYam, cellBrick, cellFloor,
			cellLava1, cellLava2, cellLava3, cellLava4, cellEmpty,
		}
		if row != want {
			t.Errorf("row 14 = %v, want %v", row, want)
		}
	}
}

func TestParseLevelErrors(t *testing.T) {
	// set replaces the character at a line and a column, which start with 1.
	set := func(line, col int, s string) func([]string) []string {
		return func(lines []string) []string {
			old := lines[line-1]
			lines[line-1] = old[:col-1] + s + old[col-1+len(s):]
			return lines
		}
	}
	for _, tt := range []struct {
		name string
		edit func([]string) []string
		want string
	}{
		{"character", set(6, 10, "x"), "a.map:6:10: unknown character 'x'"},
		{"no brace", func([]string) []string { return []string{"a", "b"} }, "a.map:2:1: no line with {"},
		{"short row", func(l []string) []string { l[4] = l[4][:49]; return l }, "a.map:5:50: the row has 49 columns, want 50"},
		{"long row", func(l []string) []string { l[4] += "#"; return l }, "a.map:5:51: the row has 51 columns, want 50"},
		{"few rows", func(l []string) []string { return append(l[:10], "}") }, "a.map:11:1: the map has 8 rows, want 16"},
		{"end of file", func(l []string) []string { return l[:10] }, "a.map:11:1: the map has 8 rows, want 16"},
		{"left border", set(6, 1, " "), "a.map:6:1: the border isn't solid"},
		{"right border", set(6, 50, "%"), "a.map:6:50: the border isn't solid"},
		{"bottom border", set(18, 7, "^"), "a.map:18:7: the border isn't solid"},
		{"third gap", set(3, 40, " "), "a.map:3:40: the border isn't solid"},
		{"no door", set(3, 2, "##"), "a.map:3:1: there is no door"},
		{"two doors", set(3, 41, "<>"), "a.map:3:41: there is more than one door"},
		{"left half of a door", set(3, 3, "#"), "a.map:3:2: the door has no right half"},
		{"right half of a door", set(3, 2, "#"), "a.map:3:3: the door has no left half"},
		{"low door", set(9, 5, "<>"), "a.map:9:5: the door isn't in the first row"},
		{"start", set(17, 2, " %"), "a.map:17:3: the player starts in a wall"},
		{"no yams", set(17, 4, " "), "a.map:3:1: the map has no yams"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseLevel("a.map", strings.Join(tt.edit(validMap()), "\n"))
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %s", err, tt.want)
			}
		})
	}
}

// Some LAND maps have these things, which aren't errors.
func TestParseLevelOddities(t *testing.T) {
	lines := validMap()
	lines[2] = strings.Replace(lines[2], "  #############  ###", "  ###########  #####", 1) // Second gap at column 28.
	lines[7] = "#[ ?" + strings.Repeat(" ", 45) + "#"
	lines = append(lines[:2], append([]string{"          1111111111", "01234567890123456789"}, lines[2:]...)...)
	l, err := parseLevel("a.map", strings.Join(lines, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if l.cells[1][5] != cellLadderL || l.cells[3][5] != cellEmpty {
		t.Errorf("cells = %v and %v", l.cells[1][5], l.cells[3][5])
	}
	for _, x := range []int{15, 16, 28, 29, 30, 31} {
		if l.cells[x][0] != cellEmpty {
			t.Errorf("column %d of row 0 should be empty", x)
		}
	}
}

func TestLoadLevels(t *testing.T) {
	file := func(lines []string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(strings.Join(lines, "\n"))}
	}
	fsys := fstest.MapFS{"b.map": file(validMap()), "a.map": file(validMap()), "a.txt": file(nil)}
	levels, err := loadLevels(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(levels) != 2 || levels[0].name != "a.map" || levels[1].name != "b.map" {
		t.Errorf("levels = %v", levels)
	}
	fsys["c.map"] = file(nil)
	if _, err := loadLevels(fsys); err == nil {
		t.Error("want an error for a bad map")
	}
	if _, err := loadLevels(fstest.MapFS{}); err == nil {
		t.Error("want an error for no maps")
	}
}

func TestEmbeddedLevels(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	if len(levels) != 20 {
		t.Fatalf("%d levels, want 20", len(levels))
	}
	for i, want := range []string{"1.map", "2.map", "3.map", "4.map", "5.map", "001.map"} {
		if levels[i].name != want {
			t.Errorf("level %d is %s, want %s", i+1, levels[i].name, want)
		}
	}
	for _, l := range levels {
		if l.doorX != 1 || l.yams == 0 {
			t.Errorf("%s: doorX = %d, yams = %d", l.name, l.doorX, l.yams)
		}
	}
}
