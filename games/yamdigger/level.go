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
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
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

// The size of a map in cells. Row 0 is at the top.
const (
	mapW = 50
	mapH = 16
)

// Where the actors start, as the left one of their two cells.
const (
	playerStartX = 1
	playerStartY = 14
)

var guardStartX = [2]int{15, 30} // In row 0.

// cell is what is in one cell of a map. The lava phases are next to each other and in order.
type cell uint8

const (
	cellEmpty cell = iota
	cellSolid
	cellBrick
	cellHole // A brick that was shot. See [hole].
	cellFloor
	cellLadderL
	cellLadderR
	cellYam
	cellLava1
	cellLava2
	cellLava3
	cellLava4
	cellDoorL
	cellDoorR
	numCells
)

// mapCells are the cells for the characters of a map file.
var mapCells = map[rune]cell{
	' ': cellEmpty,
	'?': cellEmpty, // Two of the LAND maps have one.
	'#': cellSolid,
	'%': cellBrick,
	'^': cellFloor,
	'[': cellLadderL,
	']': cellLadderR,
	'$': cellYam,
	'1': cellLava1,
	'2': cellLava2,
	'3': cellLava3,
	'4': cellLava4,
	'<': cellDoorL,
	'>': cellDoorR,
}

// cellMap has the cells of a level, as [x][y].
type cellMap [mapW][mapH]cell

// level is a map as it is at the start.
type level struct {
	name  string // Name of the file.
	cells cellMap
	yams  int
	doorX int // Column of the left half of the door, which is in row 0.
}

//go:embed levels/*.map levels/warmup/*.map
var levelFiles embed.FS

// embeddedLevels returns the maps of the game: the 5 warm-up maps, from easy to harder, and then the 15
// maps of LAND.
func embeddedLevels() ([]*level, error) {
	var levels []*level
	for _, folder := range []string{"levels/warmup", "levels"} {
		dir, err := fs.Sub(levelFiles, folder)
		if err != nil {
			return nil, err
		}
		l, err := loadLevels(dir)
		if err != nil {
			return nil, err
		}
		levels = append(levels, l...)
	}
	return levels, nil
}

// loadLevels loads all .map files in the root of fsys, sorted by name.
func loadLevels(fsys fs.FS) ([]*level, error) {
	entries, err := fs.ReadDir(fsys, ".") // They are sorted.
	if err != nil {
		return nil, err
	}
	var levels []*level
	for _, e := range entries {
		if e.IsDir() || path.Ext(e.Name()) != ".map" {
			continue
		}
		data, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, err
		}
		l, err := parseLevel(e.Name(), string(data))
		if err != nil {
			return nil, err
		}
		levels = append(levels, l)
	}
	if len(levels) == 0 {
		return nil, errors.New("no .map files")
	}
	return levels, nil
}

// parseLevel reads a map file. The map is in the 16 lines after the line {, and all other lines are
// ignored. Errors have the name, the line and the column, which start with 1.
func parseLevel(name, text string) (*level, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	first := 0 // Index of the line with row 0.
	for first < len(lines) && strings.TrimSpace(lines[first]) != "{" {
		first++
	}
	if first == len(lines) {
		return nil, fmt.Errorf("%s:%d:1: no line with {", name, len(lines))
	}
	first++
	for first < len(lines) && isRuler(lines[first]) {
		first++
	}
	errAt := func(x, y int, format string, args ...any) error {
		return fmt.Errorf("%s:%d:%d: %s", name, first+y+1, x+1, fmt.Sprintf(format, args...))
	}

	l := &level{name: name, doorX: -1}
	for y := range mapH {
		if first+y >= len(lines) || strings.TrimSpace(lines[first+y]) == "}" {
			return nil, errAt(0, y, "the map has %d rows, want %d", y, mapH)
		}
		row := []rune(lines[first+y])
		for x, ch := range row[:min(len(row), mapW)] {
			c, ok := mapCells[ch]
			if !ok {
				return nil, errAt(x, y, "unknown character %q", ch)
			}
			l.cells[x][y] = c
		}
		if len(row) != mapW {
			return nil, errAt(min(len(row), mapW), y, "the row has %d columns, want %d", len(row), mapW)
		}
	}
	if err := l.checkBorder(errAt); err != nil {
		return nil, err
	}
	for _, x := range guardStartX {
		l.cells[x][0], l.cells[x+1][0] = cellEmpty, cellEmpty
	}
	if err := l.checkDoor(errAt); err != nil {
		return nil, err
	}
	for x := playerStartX; x <= playerStartX+1; x++ {
		if l.cells[x][playerStartY].is(isWall) {
			return nil, errAt(x, playerStartY, "the player starts in a wall")
		}
	}
	for _, col := range l.cells {
		for _, c := range col {
			if c == cellYam {
				l.yams++
			}
		}
	}
	if l.yams == 0 {
		return nil, errAt(0, 0, "the map has no yams")
	}
	return l, nil
}

// isRuler reports whether line has only column numbers. One of the LAND maps has them above row 0.
func isRuler(line string) bool {
	return strings.Trim(line, " 0123456789") == "" && strings.TrimSpace(line) != ""
}

// checkBorder checks that the border is solid, except for the door and two gaps of 2 cells in row 0.
// The gaps can be anywhere, because some LAND maps don't have them where the guards start.
func (l *level) checkBorder(errAt func(x, y int, format string, args ...any) error) error {
	gaps := 0
	for y := range mapH {
		for x := range mapW {
			if x > 0 && x < mapW-1 && y > 0 && y < mapH-1 {
				continue
			}
			c := l.cells[x][y]
			if c == cellSolid || c == cellDoorL || c == cellDoorR { // See checkDoor.
				continue
			}
			if y == 0 && x > 0 && x < mapW-1 && c == cellEmpty && gaps < 4 {
				gaps++
				continue
			}
			return errAt(x, y, "the border isn't solid")
		}
	}
	return nil
}

func (l *level) checkDoor(errAt func(x, y int, format string, args ...any) error) error {
	for y := range mapH {
		for x := range mapW {
			switch l.cells[x][y] {
			case cellDoorL:
				if y > 0 {
					return errAt(x, y, "the door isn't in the first row")
				}
				if l.doorX >= 0 {
					return errAt(x, y, "there is more than one door")
				}
				if x+1 == mapW || l.cells[x+1][y] != cellDoorR {
					return errAt(x, y, "the door has no right half")
				}
				l.doorX = x
			case cellDoorR:
				if x == 0 || l.cells[x-1][y] != cellDoorL {
					return errAt(x, y, "the door has no left half")
				}
			}
		}
	}
	if l.doorX < 0 {
		return errAt(0, 0, "there is no door")
	}
	return nil
}
