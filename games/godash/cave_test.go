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

func TestC64Rand(t *testing.T) {
	// Calculated by hand from the rules of the 6502: seed 0 gives 0+0+0x13, seed 10 starts with 5.
	for _, tt := range []struct {
		seed int
		want []int
	}{
		{0, []int{0, 9}},
		{10, []int{5, 147}},
	} {
		r := c64Rand{b: tt.seed}
		for i, want := range tt.want {
			if got := r.next(); got != want {
				t.Errorf("seed %d: number %d = %d, want %d", tt.seed, i, got, want)
			}
		}
	}
}

func TestGlibRand(t *testing.T) {
	var r glibRand
	r.seed(5489)
	if got := r.next(); got != 3499211612 {
		t.Errorf("first number = %d", got)
	}
	for range 9998 {
		r.next()
	}
	if got := r.next(); got != 4123659995 { // The number that the C++ standard gives for a check.
		t.Errorf("number 10000 = %d", got)
	}
	r.seed(5489)
	if got := r.intn(1000); got != 612 {
		t.Errorf("intn(1000) = %d, want the first number modulo 1000", got)
	}
	a := r
	if a.next() != r.next() {
		t.Error("a copy should go on with the same numbers")
	}
}

// caveText returns a file with one cave.
func caveText(props, objects string) string {
	return "[BDCFF]\n[game]\nName=Test\n[cave]\n" + props + "\n[objects]\nPoint=1 1 INBOX\nPoint=2 1 OUTBOX\n" + objects +
		"\n[/objects]\n[/cave]\n[/game]\n[/BDCFF]\n"
}

func parseOne(t *testing.T, props, objects string) *cave {
	t.Helper()
	set, err := parseCaves("test.bd", caveText(props, objects))
	if err != nil {
		t.Fatal(err)
	}
	return set.caves[0]
}

func TestCaveDefaults(t *testing.T) {
	c := parseOne(t, "Unknown=1 2 x\nCaveTime=\nTitleScreen=abc=", "")
	if c.diamonds != (perLevel{10, 10, 10, 10, 10}) || c.time[4] != 999 || c.timeValue != (perLevel{1, 2, 3, 4, 5}) ||
		c.scheduling != schedulingMS || c.frameTime[0] != 200 || c.isPAL || c.hatchingTime[0] != 2 ||
		c.hatchingTick[0] != 21 || c.seed != (perLevel{0, 1, 2, 3, 4}) || c.initialFill != elDirt ||
		c.amoebaTime[0] != 999 || c.magicTime[0] != 999 || c.amoebaThreshold[0] != 200 || !c.amoebaImmediately ||
		!c.magicStopsAmoeba || c.slimePermeability[0] != 0 || c.visible != [4]int{0, 0, 39, 21} || c.isIntermission {
		t.Errorf("wrong defaults: %+v", c)
	}
}

func TestCaveProperties(t *testing.T) {
	// The properties go on after another section.
	c := parseOne(t, "Name=Cave X\nCaveTime=5\n[highscore]\nCaveTime=7\n10 nobody\n[/highscore]\nIntermission=true\n"+
		"Size=40 22 0 0 19 11\nDiamondsRequired=1 2 3 4 5\ndiamondvalue=3 4\nCaveScheduling=BD2\nPALTiming=TRUE\n"+
		"InitialFill=SPACE\nRandomFill=BOULDER 100 FIREFLYl 5\nMagicWallProperties.convertamoeba=false\n"+
		"AmoebaProperties.immediately=false\nColors=Black Red\n"+
		"[replay]\nLevel=3\nRandomSeed=7\nScore=9\nCheckSum=-5\nMovements=.2 ur R2 dl u\n[/replay]", "")
	if c.name != "Cave X" || c.time[3] != 5 || !c.isIntermission || c.visible != [4]int{0, 0, 19, 11} ||
		c.diamonds != (perLevel{1, 2, 3, 4, 5}) || c.diamondValue != [2]int{3, 4} || c.scheduling != schedulingBD2 ||
		!c.isPAL || c.initialFill != elSpace || c.magicStopsAmoeba || c.amoebaImmediately ||
		!slices.Equal(c.randomFill, []fill{{elBoulder, 100}, {elFirefly, 5}}) || !slices.Equal(c.colors, []string{"Black", "Red"}) {
		t.Errorf("wrong properties: %+v", c)
	}
	right := action{dir: dirRight}
	snap := action{dir: dirRight, isSnap: true}
	want := []action{{}, {}, right, snap, snap, {dir: dirLeft}, {dir: dirUp}}
	if r := c.replays[0]; r.level != 2 || r.seed != 7 || r.score != 9 || r.checksum != -5 || !slices.Equal(r.moves, want) {
		t.Errorf("wrong replay: %+v", r)
	}
}

func TestObjects(t *testing.T) {
	for _, tt := range []struct {
		objects string
		x, y    int // Of the part to compare.
		want    string
	}{
		{"Point=5 5 WALL", 4, 4, "...|.w.|..."},
		{"Point=-1 5 WALL", 38, 3, ".W|.w|.W"},
		{"Point=41 5 WALL", 0, 5, "W.|Ww"},
		{"Line=5 5 9 5 WALL", 4, 5, ".wwwww."},
		{"Line=9 5 5 5 WALL", 4, 5, ".wwwww."},
		{"Line=5 5 7 7 WALL", 5, 5, "w..|.w.|..w"},
		{"Line=5 5 9 7 WALL", 5, 5, "w....|.ww..|...ww"},
		{"Line=5 5 6 8 WALL", 5, 5, "w.|w.|.w|.w"},
		{"Rectangle=5 5 7 7 WALL", 5, 5, "www|w.w|www"},
		{"FillRect=5 5 7 7 WALL", 5, 5, "www|www|www"},
		{"FillRect=7 7 5 5 WALL SPACE", 5, 5, "www|w w|www"},
		{"Raster=5 5 3 2 2 3 WALL", 5, 5, "w.w.w.|......|......|w.w.w.|......"},
		{"Point=5 5 WALL\nPoint=7 5 WALL\nAdd=0 1 WALL DIAMOND", 5, 5, "w.w|d.d"},
	} {
		c := parseOne(t, "", tt.objects)
		m, _ := c.build(0)
		for dy, row := range strings.Split(tt.want, "|") {
			for dx := range len(row) {
				if got := infos[m[(tt.y+dy)*mapW+tt.x+dx]].char; got != row[dx] {
					t.Errorf("%q: %q at %d,%d, want %q", tt.objects, got, tt.x+dx, tt.y+dy, row[dx])
				}
			}
		}
	}
	// What is above or below the map isn't drawn.
	c := parseOne(t, "", "Point=5 -1 WALL\nPoint=5 22 WALL\nPoint=-1 0 WALL")
	m, _ := c.build(0)
	for i, e := range m {
		if e == elWall {
			t.Errorf("a wall at %d,%d", i%mapW, i/mapW)
		}
	}
}

func TestParseErrors(t *testing.T) {
	good := caveText("", "")
	for _, tt := range []struct{ name, text, want string }{
		{"unknown element", caveText("", "Point=1 2 BOMB"), "test.bd:9: unknown element \"BOMB\""},
		{"unknown fill", caveText("InitialFill=BOMB", ""), "test.bd:5: unknown element"},
		{"unknown random fill", caveText("RandomFill=BOMB 3", ""), "test.bd:5: unknown element"},
		{"odd random fill", caveText("RandomFill=WALL", ""), "test.bd:5: RandomFill"},
		{"unknown object", caveText("", "Maze=1 2 WALL"), "test.bd:9: unknown object \"maze\""},
		{"missing number", caveText("", "Point=1 WALL"), "test.bd:9: point has 2 values"},
		{"bad number", caveText("", "Point=1 x WALL"), "test.bd:9: invalid number \"x\""},
		{"bad level number", caveText("CaveTime=1 x", ""), "test.bd:5: invalid number \"x\""},
		{"bad bool", caveText("PALTiming=maybe", ""), "test.bd:5: \"maybe\" must be true or false"},
		{"scheduling", caveText("CaveScheduling=plck", ""), "test.bd:5: unknown CaveScheduling"},
		{"size", caveText("Size=20 12 0 0 19 11", ""), "test.bd:5: the size is 20x12"},
		{"visible part", caveText("Size=40 22 0 0 40 21", ""), "test.bd:5: the visible part"},
		{"seed", caveText("RandSeed=-1", ""), "test.bd:4: a negative RandSeed"},
		{"no inbox", strings.Replace(good, "INBOX", "WALL", 1), "test.bd:4: the cave has no INBOX"},
		{"no exit", strings.Replace(good, "OUTBOX", "WALL", 1), "test.bd:4: the cave has no OUTBOX"},
		{"map", caveText("[map]\n[/map]", ""), "test.bd:5: [map] isn't supported"},
		{"objects for levels", caveText("", "[Level=1]\n[/Level]"), "test.bd:9: [level=1] isn't supported"},
		{"wrong end", caveText("[/replay]", ""), "test.bd:5: [/replay] without its start"},
		{"no end", "[cave]\nName=x\n", "test.bd:2: [cave] has no end"},
		{"cave in cave", "[cave]\n[cave]\n", "test.bd:2: [cave] inside of another one"},
		{"bad move", caveText("[replay]\nMovements=u z\n[/replay]", ""), "test.bd:6: invalid move \"z\""},
		{"huge number", caveText("", "Raster=1 1 2000000000 2000000000 1 1 WALL"), "test.bd:9: 2000000000 is too large"},
		{"huge move", caveText("[replay]\nMovements=u2000000000\n[/replay]", ""), "test.bd:6: invalid move \"u2000000000\""},
		{"replay level", caveText("[replay]\nLevel=6\n[/replay]", ""), "test.bd:6: the level must be"},
		{"empty", "", "test.bd: no caves"},
	} {
		if set, err := parseCaves("test.bd", tt.text); err == nil || !strings.HasPrefix(err.Error(), tt.want) || set != nil {
			t.Errorf("%s: error = %v, want %q", tt.name, err, tt.want)
		}
	}
	if _, err := parseCaves("test.bd", strings.ReplaceAll(good, "\n", "\r\n")); err != nil {
		t.Errorf("Windows line ends: %v", err)
	}
}

func TestEmbeddedCaves(t *testing.T) {
	sets, err := embeddedCaves()
	if err != nil {
		t.Fatal(err)
	}
	if len(sets) != 2 {
		t.Fatalf("%d games, want 2", len(sets))
	}
	want := "A B C D i1 E F G H i2 I J K L i3 M N O P i4"
	for _, set := range sets {
		if got := strings.Join(labels(set), " "); got != want {
			t.Errorf("%s: caves %s, want %s", set.name, got, want)
		}
		for _, c := range set.caves {
			if want := [4]int{0, 0, 19, 11}; c.isIntermission && c.visible != want {
				t.Errorf("%s: visible = %v", c.name, c.visible)
			}
			for level := range numLevels {
				m, _ := c.build(level)
				inboxes, exits := 0, 0
				for _, e := range m {
					if e == elInbox {
						inboxes++
					}
					if e == elExitClosed {
						exits++
					}
				}
				if inboxes != 1 || exits != 1 {
					t.Errorf("%s, level %d: %d inboxes and %d exits", c.name, level+1, inboxes, exits)
				}
			}
		}
	}
}

// TestOriginalCavesCanBeWon wins the original caves of the first game for which there are recorded games.
func TestOriginalCavesCanBeWon(t *testing.T) {
	sets, err := embeddedCaves()
	if err != nil {
		t.Fatal(err)
	}
	example, expert := loadTestCaves(t, exampleFile), loadTestCaves(t, expert1File)
	names := labels(sets[0])
	find := func(set *caveSet, name string) *cave { return set.caves[slices.Index(labels(set), name)] }
	for _, tt := range []struct {
		from  *caveSet
		caves string
	}{
		{example, "A B C D F H I K L M i1"},
		{expert, "E J i2 i4"},
	} {
		for _, name := range strings.Fields(tt.caves) {
			c := sets[0].caves[slices.Index(names, name)]
			isWon := false
			for _, r := range find(tt.from, name).replays {
				r.level = 0
				w, _ := playReplay(c, &r)
				isWon = isWon || w.state == stateWon
			}
			if !isWon {
				t.Errorf("no recorded game wins cave %s", name)
			}
		}
	}
}
