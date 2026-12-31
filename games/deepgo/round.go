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
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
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

// This file reads round files and checks that a round can be played.

//go:embed rounds/*.txt
var roundFiles embed.FS

const (
	angerSecsMade = 45
	maxHintLen    = 50
)

// loadRounds returns the embedded rounds in the order of their file names.
func loadRounds() ([]*round, error) {
	sub, err := fs.Sub(roundFiles, "rounds")
	if err != nil {
		return nil, err
	}
	return loadRoundFS(sub, "rounds")
}

// loadRoundFolder returns the rounds of all .txt files in a folder, in the order of their names.
func loadRoundFolder(dir string) ([]*round, error) { return loadRoundFS(os.DirFS(dir), dir) }

func loadRoundFS(files fs.FS, dir string) ([]*round, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	var rounds []*round
	for _, e := range entries { // ReadDir sorts by name.
		if e.IsDir() || path.Ext(e.Name()) != ".txt" {
			continue
		}
		data, err := fs.ReadFile(files, e.Name())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path.Join(dir, e.Name()), err)
		}
		r, err := parseRound(path.Join(dir, e.Name()), string(data))
		if err != nil {
			return nil, err
		}
		r.number = len(rounds) + 1
		rounds = append(rounds, r)
	}
	if len(rounds) == 0 {
		return nil, fmt.Errorf("%s: no round files", dir)
	}
	return rounds, nil
}

// parseRound reads the text of a round file. The number of the round is taken from the file name.
func parseRound(file, text string) (*round, error) {
	fail := func(line, col int, format string, args ...any) (*round, error) {
		return nil, fmt.Errorf("%s:%d:%d: %s", file, line, col, fmt.Sprintf(format, args...))
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	r := &round{angerSecs: angerSecsMade}
	r.number, _ = strconv.Atoi(strings.TrimSuffix(path.Base(file), ".txt"))

	n := 0 // Index of the current line.
	for ; n < len(lines) && lines[n] != ""; n++ {
		key, value, found := strings.Cut(lines[n], ":")
		value = strings.TrimSpace(value)
		col := len(key) + 3
		switch {
		case found && key == "name" && value != "":
			r.name = value
		case found && key == "region":
			region, err := strconv.Atoi(value)
			if err != nil || region < 1 || region > 4 {
				return fail(n+1, col, "the region must be 1 to 4")
			}
			r.region = region
		case found && key == "hint":
			if utf8.RuneCountInString(value) > maxHintLen {
				return fail(n+1, col+maxHintLen, "the hint is longer than %d characters", maxHintLen)
			}
			r.hint = value
		default:
			return fail(n+1, 1, "unknown header line %q", lines[n])
		}
	}
	if r.name == "" {
		return fail(n+1, 1, "no name in the header")
	}
	if r.region == 0 {
		return fail(n+1, 1, "no region in the header")
	}
	if n == len(lines) {
		return fail(n+1, 1, "no empty line and map after the header")
	}
	first := n + 1 // Index of the first line of the map.
	if rows := len(lines) - first; rows != roundH {
		return fail(first+min(rows, roundH)+1, 1, "the map has %d lines, it needs %d", rows, roundH)
	}

	starts := 0
	for y := range roundH {
		row := []rune(lines[first+y])
		line := first + y + 1
		if len(row) != roundW {
			return fail(line, min(len(row), roundW)+1, "the line has %d characters, it needs %d", len(row), roundW)
		}
		for x, ch := range row {
			p := pos{x, y}
			c, ok := cellChars[ch]
			switch ch {
			case '@':
				if starts++; starts > 1 {
					return fail(line, x+1, "a second start of the player")
				}
				r.start = p
			case 's', 'b', 'w', 'f':
				k := kind(strings.IndexRune("sbwf", ch))
				r.creatures = append(r.creatures, creatureStart{at: p, kind: k})
			default:
				if !ok {
					return fail(line, x+1, "unknown character %q", ch)
				}
			}
			r.cells[y][x] = c
		}
	}
	if starts == 0 {
		return fail(first+1, 1, "no start of the player")
	}
	if p, msg := r.check(); msg != "" {
		return fail(first+p.y+1, p.x+1, "%s", msg)
	}
	return r, nil
}

// cellChars maps the characters of a map to cells. The starts are air.
var cellChars = map[rune]cell{
	' ': cellAir, '.': cellEarth, '$': cellGold, '#': cellRock, '%': cellGas, '=': cellSlab, 'T': cellProp,
	'*': cellRelicEarth, '@': cellAir, 's': cellAir, 'b': cellAir, 'w': cellAir, 'f': cellAir,
}

// check tests the rules for the map of a round. It returns the place and the text of the first problem, or an
// empty text.
func (r *round) check() (pos, string) {
	relics := 0
	for y := range roundH {
		for x := range roundW {
			c := r.cells[y][x]
			if (x == 0 || y == 0 || x == roundW-1 || y == roundH-1) && c != cellRock {
				return pos{x, y}, "the border must be rock"
			}
			if c == cellRelicEarth {
				if relics++; relics > 1 {
					return pos{x, y}, "a second relic"
				}
			}
		}
	}
	if relics == 0 {
		return pos{}, "no relic"
	}
	if len(r.creatures) == 0 {
		return pos{}, "no creature"
	}
	for _, s := range findSlabs(&r.cells) {
		if len(s.props) == 0 {
			return s.cells[0], "a slab without a prop below it"
		}
	}

	// Everything that the player can get to by walking and digging.
	var seen [roundH][roundW]bool
	seen[r.start.y][r.start.x] = true
	queue := []pos{r.start}
	for i := 0; i < len(queue); i++ {
		for _, d := range allDirs {
			q := queue[i].step(d)
			if q.x < 0 || q.y < 0 || q.x >= roundW || q.y >= roundH || seen[q.y][q.x] {
				continue
			}
			if c := r.cells[q.y][q.x]; c.isOpen() || c.isDiggable() {
				seen[q.y][q.x] = true
				queue = append(queue, q)
			}
		}
	}
	for _, c := range r.creatures {
		if !seen[c.at.y][c.at.x] {
			return c.at, "the player can't get to this creature"
		}
	}
	for y := range roundH {
		for x := range roundW {
			if r.cells[y][x] == cellRelicEarth && !seen[y][x] {
				return pos{x, y}, "the player can't get to the relic"
			}
		}
	}
	return pos{}, ""
}
