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
	"errors"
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

// goodLevel is a level file with one of everything that has a header line. The
// map starts in line 13.
const goodHeader = `name: N
kind: castle
time: 300
next: 1-2
flue: 4 room r 2      # a comment
lift: 8 3 3 vertical 5
lift: 20 3 3 pair 26 3 1
wheel: 30 5 fast reverse
current: 10 2
water: 0 3 9
loop: 10 40 at 20 right 2 ways 2-4 6-7 notes 1 5
`

func goodMap() []string {
	m := make([]string, rows)
	for i := range m {
		m[i] = strings.Repeat(" ", 48)
	}
	set := func(row, col int, s string) { m[row] = m[row][:col] + s + m[row][col+len(s):] }
	set(5, 30, "w")
	set(8, 4, "e")
	set(9, 2, "@")
	set(9, 4, "[]")
	set(10, 4, "()")
	set(10, 44, "!")
	set(11, 0, strings.Repeat("#", 48))
	return m
}

const goodRoom = "\nroom: r underground\nexit: 13 main 4\nlying: 13 9 3\n"

func roomMap() []string {
	m := make([]string, rows)
	for i := range m {
		m[i] = strings.Repeat(" ", 16)
	}
	return m
}

func build(header string, m []string, room string, r []string) string {
	return header + "\nmap:\n" + strings.Join(m, "\n") + "\n" + room + strings.Join(r, "\n") + "\n"
}

func TestParser(t *testing.T) {
	lv, err := parseLevel("levels/3-4.txt", build(goodHeader, goodMap(), goodRoom, roomMap()))
	if err != nil {
		t.Fatal(err)
	}
	m, r := lv.areas[0], lv.areas[1]
	if lv.world != 3 || lv.id != "3-4" || lv.time != 300 || m.width != 48 || len(m.lifts) != 2 || len(m.loops) != 1 {
		t.Errorf("%+v %+v", lv, m)
	}
	if l := m.links[0]; l.at != (point{4, 9}) || l.area != 1 || l.arrive != 2 {
		t.Errorf("flue %+v", l)
	}
	if l := r.links[0]; l.at != (point{13, 9}) || !l.lying || l.area != 0 || r.tiles[9*16+13] != tileLyingMouthTop {
		t.Errorf("exit %+v", l)
	}
	for _, s := range m.spawns {
		if s.kind == enemyWheel && !(s.fast && s.reverse) {
			t.Error("wheel options are lost")
		}
	}
}

func TestParserErrors(t *testing.T) {
	const mapLine = 13 // Line of "map:", after 11 header lines and a blank one.
	set := func(row, col int, s string) func(m []string) []string {
		return func(m []string) []string {
			m[row] = m[row][:col] + s + m[row][col+len(s):]
			return m
		}
	}
	keep := func(m []string) []string { return m }
	line := func(old, new string) string { return strings.Replace(goodHeader, old, new, 1) }
	for _, c := range []struct {
		name      string
		header    string
		change    func([]string) []string
		room      string
		line, col int
		msg       string
	}{
		{"unknown key", line("next: 1-2", "nxet: 1-2"), keep, goodRoom, 4, 1, "unknown key"},
		{"unknown character", goodHeader, set(3, 7, "Q"), goodRoom, mapLine + 4, 8, "unknown character"},
		{"unknown room", line("room r 2", "room q 2"), keep, goodRoom, 5, 7, "unknown room"},
		{"row length", goodHeader, func(m []string) []string { m[2] += " "; return m }, goodRoom, mapLine + 3, 49, "length"},
		{"12 rows", goodHeader, func(m []string) []string { return m[1:] }, goodRoom, mapLine, 1, "12 rows"},
		{"14 rows", goodHeader, func(m []string) []string { return append(m, m[0]) }, goodRoom, mapLine + 14, 1, "more than 13"},
		{"no start", goodHeader, set(9, 2, " "), goodRoom, mapLine, 1, "no start"},
		{"no end", goodHeader, set(10, 44, " "), goodRoom, mapLine, 1, "no end"},
		{"half a flue", goodHeader, set(3, 7, "["), goodRoom, mapLine + 4, 8, "half a flue"},
		{"body without rim", goodHeader, set(3, 7, "()"), goodRoom, mapLine + 4, 8, "half a flue"},
		{"lift outside", line("8 3 3 vertical", "47 3 3 vertical"), keep, goodRoom, 6, 7, "outside"},
		{"lift moves outside", line("vertical 5", "vertical 11"), keep, goodRoom, 6, 7, "outside"},
		{"flue without exit", goodHeader, keep, "\nroom: r underground\nlying: 13 9 3\n", 5, 7, "without an exit"},
		{"no flue there", line("flue: 4", "flue: 6"), keep, goodRoom, 5, 7, "no flue"},
		{"no length of time", line("time: 300", "time:"), keep, goodRoom, 3, 6, "time is empty"},
		{"missing time", line("time: 300\n", ""), keep, goodRoom, mapLine - 1, 1, "missing time"},
		{"missing name", line("name: N\n", ""), keep, goodRoom, mapLine - 1, 1, "missing name"},
		{"missing length of a lift", line("vertical 5", "vertical"), keep, goodRoom, 6, 7, "missing"},
		{"bad number", line("current: 10 2", "current: 10 x"), keep, goodRoom, 9, 13, "not a number"},
		{"eel without flue", goodHeader, set(3, 7, "e"), goodRoom, mapLine + 4, 8, "eel"},
		{"vine without line", goodHeader, set(3, 7, "v"), goodRoom, mapLine + 4, 8, "vine"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := parseLevel("levels/3-4.txt", build(c.header, c.change(goodMap()), c.room, roomMap()))
			var pe *parseError
			if !errors.As(err, &pe) {
				t.Fatalf("error is %v", err)
			}
			if pe.file != "levels/3-4.txt" || pe.line != c.line || pe.col != c.col || !strings.Contains(pe.msg, c.msg) {
				t.Errorf("error is %q, want line %d column %d with %q", err, c.line, c.col, c.msg)
			}
		})
	}
}

func TestAllEmbeddedLevelsLoad(t *testing.T) {
	entries, err := levelFiles.ReadDir("levels")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, err := loadLevel(strings.TrimSuffix(e.Name(), ".txt")); err != nil {
			t.Error(err)
		}
	}
}
