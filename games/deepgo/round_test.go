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
	"os"
	"path/filepath"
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

// goodMap returns the lines of a round file that the parser accepts.
func goodMap() []string {
	lines := []string{"name: Test", "region: 2", "hint: A hint.", ""}
	wall := strings.Repeat("#", roundW)
	lines = append(lines, wall)
	for range roundH - 2 {
		lines = append(lines, "#"+strings.Repeat(".", roundW-2)+"#")
	}
	lines = append(lines, wall)
	lines[5] = "#@ s *" + lines[5][6:]
	return lines
}

func TestParse(t *testing.T) {
	r, err := parseRound("x/07.txt", strings.Join(goodMap(), "\r\n")+"\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.name != "Test" || r.region != 2 || r.hint != "A hint." || r.number != 7 || r.angerSecs != 45 ||
		r.start != (pos{1, 1}) || len(r.creatures) != 1 || r.creatures[0].at != (pos{3, 1}) || r.cells[1][5] != cellRelicEarth {
		t.Errorf("%+v", r)
	}
}

func TestParseErrors(t *testing.T) {
	put := func(line, col int, text string) func([]string) []string {
		return func(l []string) []string {
			s := l[line-1]
			l[line-1] = s[:col-1] + text + s[col-1+len(text):]
			return l
		}
	}
	line := func(n int, text string) func([]string) []string {
		return func(l []string) []string { l[n-1] = text; return l }
	}
	tests := []struct {
		name, want string
		change     func([]string) []string
	}{
		{"short line", "7:30:", line(7, "#"+strings.Repeat(".", 27)+"#")},
		{"long line", "7:31:", line(7, "#"+strings.Repeat(".", 29)+"#")},
		{"few lines", "24:1:", func(l []string) []string { return l[:len(l)-1] }},
		{"many lines", "25:1:", func(l []string) []string { return append(l, l[len(l)-1]) }},
		{"unknown", "8:4: unknown character", put(8, 4, "x")},
		{"border", "8:1: the border", put(8, 1, ".")},
		{"two starts", "8:4: a second start", put(8, 4, "@")},
		{"no start", "no start", put(6, 2, " ")},
		{"two relics", "8:4: a second relic", put(8, 4, "*")},
		{"no relic", "no relic", put(6, 6, ".")},
		{"no creature", "no creature", put(6, 4, ".")},
		{"slab", "10:5: a slab without a prop", put(10, 5, "==")},
		{"creature", "10:10: the player can't get to this creature", func(l []string) []string {
			return put(11, 9, "###")(put(10, 9, "#s#")(put(9, 9, "###")(l)))
		}},
		{"relic", "10:10: the player can't get to the relic", func(l []string) []string {
			return put(11, 9, "###")(put(10, 9, "#*#")(put(9, 9, "###")(put(6, 6, ".")(l))))
		}},
		{"region", "2:9: the region", line(2, "region: 5")},
		{"no region", "no region", line(2, "hint: x")},
		{"no name", "no name", line(1, "hint: x")},
		{"long hint", "3:57: the hint", line(3, "hint: "+strings.Repeat("a", 51))},
		{"header", "3:1: unknown header", line(3, "autor: x")},
		{"no map", "4:1: no empty line and map", func(l []string) []string { return l[:3] }},
	}
	for _, c := range tests {
		_, err := parseRound("t.txt", strings.Join(c.change(goodMap()), "\n"))
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "t.txt:") {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

func TestLoadRounds(t *testing.T) {
	rounds, err := loadRounds()
	if err != nil {
		t.Fatal(err)
	}
	if r := rounds[0]; r.number != 1 || r.name != "First Light" || len(r.creatures) != 3 {
		t.Errorf("%+v", r)
	}
	dir := t.TempDir()
	if _, err := loadRoundFolder(dir); err == nil {
		t.Error("an empty folder loads")
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte(strings.Join(goodMap(), "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	if rounds, err := loadRoundFolder(dir); err != nil || len(rounds) != 1 || rounds[0].number != 1 {
		t.Errorf("%v %v", rounds, err)
	}
}
