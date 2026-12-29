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

func TestGuardChoosesMove(t *testing.T) {
	for _, tt := range []struct {
		name string
		rows []string
		want direction
	}{
		{"same floor, right", []string{"GG    PP"}, dirRight},
		{"same floor, left", []string{"PP    GG"}, dirLeft},
		{"walls on the way are ignored", []string{
			"GG  %   PP",
		}, dirRight},
		{"over a ladder and a floor", []string{
			"PP      GG",
			"%%[]^^^^##",
			"  []      ",
		}, dirLeft},
		{"gap on the way", []string{ // The way down on the left is closer than the one on the right.
			"  GG       PP",
			"[]####   ####",
			"[]           ",
		}, dirLeft},
		{"up in its own column", []string{
			"[]    PP",
			"[]######",
			"        ",
		}, dirUp},
		{"down in its own column", []string{
			"GG      ",
			"[]######",
			"[]    PP",
		}, dirDown},
		{"up at a ladder on the right", []string{
			"PP   []  ",
			"#####[]##",
			"  GG []  ",
		}, dirRight},
		{"the nearer way to the player's row", []string{
			" PP            ",
			"[]#########[]##",
			"[]    GG   []  ",
		}, dirRight}, // 5 columns to the right, 6 to the left.
		{"down at the end of the floor", []string{
			"   GG  ",
			"  #####",
			"  #####",
			"PP     ",
		}, dirLeft},
		{"a way that ends above the player is better than one below", []string{
			"[]  GG []",
			"[]#####[]",
			"[]##PP#  ",
			"[]#####  ",
		}, dirRight},
		{"no way", []string{
			"   PP   ",
			"########",
			"#  GG  #",
		}, dirNone},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newTestWorld(t, tt.rows...)
			if tt.name == "up in its own column" {
				w.guards[0].actor = newActor(1, 13)
			}
			if got := w.chooseMove(&w.guards[0]); got != tt.want {
				t.Errorf("move = %d, want %d", got, tt.want)
			}
		})
	}
}

// If the player falls, the guard doesn't run to them in the same row.
func TestGuardIgnoresFallingPlayer(t *testing.T) {
	w := newTestWorld(t,
		"GG    PP",
		"####    ",
		"        ",
	)
	if got := w.chooseMove(&w.guards[0]); got != dirRight {
		t.Fatalf("move = %d, want right", got)
	}
	w.player.falling = true
	if w.canWalkToPlayer(&w.guards[0]) {
		t.Error("the guard should scan the floor")
	}
}

func TestScanPaths(t *testing.T) {
	w := newTestWorld(t,
		"            ",
		"[]^^^^^^^^  ",
		"[]          ",
		"[]^^^[]     ",
		"     []     ",
		"##   []   []",
	) // Rows 9 to 14.
	for _, tt := range []struct {
		x, y, playerY int
		down, up      int // Row where the path ends.
		downOK, upOK  bool
		left, right   int
	}{
		{x: 1, y: 9, playerY: 14, down: 12, downOK: true, left: 1, right: 11},
		{x: 1, y: 9, playerY: 9, down: 11, downOK: true, left: 1, right: 11}, // On top of a ladder.
		{x: 1, y: 10, playerY: 12, down: 12, downOK: true, up: 9, upOK: true, left: 1, right: 3},
		{x: 1, y: 11, playerY: 11, down: 11, downOK: true, up: 9, upOK: true, left: 1, right: 8}, // On a ladder.
		{x: 1, y: 12, playerY: 9, down: 12, up: 9, upOK: true, left: 1, right: 3},
		{x: 1, y: 12, playerY: 11, down: 12, up: 11, upOK: true, left: 1, right: 3},
		{x: 11, y: 9, playerY: 12, down: 14, downOK: true, left: 1, right: 11}, // It falls onto a ladder.
		{x: 4, y: 9, playerY: 14, down: 9, left: 1, right: 11},                 // The floor holds it.
		{x: 6, y: 14, playerY: 9, down: 14, up: 11, upOK: true, left: 3, right: 11},
	} {
		s := scan{w: w, x: tt.x, y: tt.y, playerY: tt.playerY}
		if y, ok := s.down(tt.x); ok != tt.downOK || ok && y != tt.down {
			t.Errorf("(%d, %d): down = %d, %t; want %d, %t", tt.x, tt.y, y, ok, tt.down, tt.downOK)
		}
		if y, ok := s.up(tt.x); ok != tt.upOK || ok && y != tt.up {
			t.Errorf("(%d, %d): up = %d, %t; want %d, %t", tt.x, tt.y, y, ok, tt.up, tt.upOK)
		}
		if left, right := w.floorEnds(tt.x, tt.y); left != tt.left || right != tt.right {
			t.Errorf("(%d, %d): floor = %d to %d, want %d to %d", tt.x, tt.y, left, right, tt.left, tt.right)
		}
	}
}

func TestScanRating(t *testing.T) {
	s := scan{x: 10, playerY: 5, rating: maxRating}
	for _, tt := range []struct {
		x, y   int
		dir    direction
		rating int
		best   direction
	}{
		{10, 8, dirDown, 203, dirDown},
		{12, 8, dirRight, 203, dirDown}, // The first one wins.
		{12, 2, dirRight, 103, dirRight},
		{7, 5, dirLeft, 3, dirLeft},
		{11, 4, dirRight, 3, dirLeft},
	} {
		if s.rate(tt.x, tt.y, tt.dir); s.rating != tt.rating || s.best != tt.best {
			t.Errorf("(%d, %d): rating = %d, best = %d; want %d, %d", tt.x, tt.y, s.rating, s.best, tt.rating, tt.best)
		}
	}
}

// Each guard moves in every third tick, so it has 1/3 of the speed of the player.
func TestGuardSpeed(t *testing.T) {
	w := newTestWorld(t, "GG            PP")
	for i, want := range []int{3, 3, 3, 4, 4, 4, 5} {
		if w.tick(actNone); w.guards[0].px != want {
			t.Errorf("tick %d: px = %d, want %d", i+1, w.guards[0].px, want)
		}
	}
	w = newTestWorld(t, "PP            GG")
	w.guards[0], w.guards[1] = w.guards[1], w.guards[0]
	for i, want := range []int{30, 29, 29, 29, 28} {
		if w.tick(actNone); w.guards[1].px != want {
			t.Errorf("tick %d: px = %d, want %d", i+1, w.guards[1].px, want)
		}
	}
}

func TestGuardFallsIntoHole(t *testing.T) {
	w := newTestWorld(t,
		"GG    PP",
		"##%%####",
		"        ",
	)
	w.cells[3][13], w.cells[4][13] = cellHole, cellHole
	if got := w.chooseMove(&w.guards[0]); got != dirRight {
		t.Fatalf("move = %d, the guard shouldn't know about the holes", got)
	}
	play(w, actNone, 30)
	if g := &w.guards[0]; g.y() < 13 {
		t.Errorf("the guard is at (%d, %d), it should fall", g.x(), g.y())
	}
}

func TestGuardIsWallForGuard(t *testing.T) {
	w := newTestWorld(t, "GG  GG      PP%PP")
	w.player.actor = newActor(16, 14)
	w.guards[0].actor, w.guards[1].actor = newActor(1, 14), newActor(12, 14)
	play(w, actNone, 100)
	if a, b := w.guards[0].x(), w.guards[1].x(); a != 11 || b != 13 {
		t.Errorf("the guards are at %d and %d, want 11 and 13", a, b)
	}
	// Two guards in the same place can leave it.
	w.guards[0].actor, w.guards[1].actor = newActor(3, 14), newActor(3, 14)
	play(w, actNone, 100)
	if a, b := w.guards[0].x(), w.guards[1].x(); max(a, b) != 13 || min(a, b) != 11 {
		t.Errorf("the guards are at %d and %d, want 11 and 13", a, b)
	}
}

func TestGuardKillsPlayer(t *testing.T) {
	w := newTestWorld(t, "GG  PP") // 6 columns.
	kinds := play(w, actNone, 16)
	if w.state != stateDied || !slices.Equal(kinds, []eventKind{evPlayerDied}) || w.ticks != 16 {
		t.Errorf("state = %v, events = %v, tick %d", w.state, kinds, w.ticks)
	}
	for _, tt := range []struct {
		dx, dy int
		want   bool
	}{{0, 0, true}, {2, 1, true}, {-2, -1, true}, {3, 0, false}, {-3, 0, false}, {0, 2, false}, {0, -2, false}} {
		w := newTestWorld(t, "    ", "    ")
		w.guards[0].px, w.guards[0].py = w.player.px+tt.dx, w.player.py+tt.dy
		if got := w.isCaught(); got != tt.want {
			t.Errorf("guard at (%d, %d): caught = %t", tt.dx, tt.dy, got)
		}
		w.guards[0].reborn = 1
		if w.isCaught() {
			t.Error("a guard that is being reborn is harmless")
		}
	}
}

func TestGuardTakesAndDropsYam(t *testing.T) {
	w := newTestWorld(t,
		"GG $                                     ##PP",
		"^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^",
		"^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^",
	)
	g := &w.guards[0]
	if kinds := play(w, actNone, 10); !slices.Equal(kinds, []eventKind{evGuardYam}) || !g.hasYam || w.cells[4][12] != cellEmpty {
		t.Fatalf("events = %v, guard = %+v", kinds, g)
	}
	if g.yamSteps < minYamSteps || g.yamSteps > maxYamSteps || w.yamsLeft != 1 {
		t.Errorf("yamSteps = %d, yamsLeft = %d", g.yamSteps, w.yamsLeft)
	}
	g.yamSteps = 3
	x := g.x()
	play(w, actNone, 16)
	if !g.hasYam || g.yamSteps != 1 {
		t.Fatalf("guard = %+v", g)
	}
	if kinds := play(w, actNone, 3); !slices.Equal(kinds, []eventKind{evGuardDrop}) || g.hasYam {
		t.Fatalf("events = %v, guard = %+v", kinds, g)
	}
	drop := x + 3
	if w.cells[drop][12] != cellYam || w.yamsLeft != 1 {
		t.Errorf("no yam at %d: %q", drop, row(w, 12, 20))
	}
	play(w, actNone, 60) // It doesn't take the yam again while it goes away.
	if g.hasYam || g.hasDropped || w.cells[drop][12] != cellYam {
		t.Errorf("guard = %+v", g)
	}
	// It takes it again when it comes back.
	w.player.actor = newActor(1, 12)
	if kinds := play(w, actNone, 90); !slices.Contains(kinds, evGuardYam) {
		t.Errorf("events = %v, want a yam", kinds)
	}
}

func TestGuardDropsYamOnlyInFreePlace(t *testing.T) {
	for _, tt := range []struct {
		rows []string
		want bool
	}{
		{[]string{"GG", "^ "}, true},
		{[]string{"GG", "[]"}, true},
		{[]string{"GG", "%#"}, true},
		{[]string{"GG", " #"}, false},
		{[]string{"$ ", "##"}, false},
		{[]string{"[]", "[]"}, false},
	} {
		w := newTestWorld(t, tt.rows...)
		g := &w.guards[0]
		g.actor = newActor(1, 13)
		g.hasYam = true
		if w.carryYam(g); g.hasYam == tt.want {
			t.Errorf("%q: dropped = %t", tt.rows, !g.hasYam)
		}
	}
}

func TestClosedHoleKillsGuard(t *testing.T) {
	w := newTestWorld(t, "GG  #PP", "##^^^^^")
	w.cells[1][13] = cellHole
	w.holes[0], w.numHoles = hole{x: 1, y: 13, left: 1}, 1
	g := &w.guards[0]
	g.hasYam, g.yamSteps = true, 50
	w.yamsLeft = 1
	r := newRound(0)
	r.add(w.tick(actNone))
	if g.reborn != rebornTicks || g.px != guardStartX[0]*cellW || g.py != 0 || g.hasYam || w.yamsLeft != 0 || r.score != 75 {
		t.Fatalf("guard = %+v, yamsLeft = %d, score = %d", g, w.yamsLeft, r.score)
	}
	// The guard moves again after 8 ticks. The door opens in the next one.
	w.cells[g.startX][1], w.cells[g.startX+1][1] = cellEmpty, cellEmpty
	if kinds := play(w, actNone, rebornTicks); !slices.Equal(kinds, []eventKind{evDoorOpen}) {
		t.Errorf("events = %v, want an open door", kinds)
	}
	if g.reborn != 0 || g.sub != 0 {
		t.Errorf("guard = %+v", g)
	}
	play(w, actNone, 2)
	if !g.falling || g.sub != 1 {
		t.Errorf("guard = %+v, it should fall", g)
	}
}

func TestLavaKillsGuard(t *testing.T) {
	w := newTestWorld(t, "GG     #PP", "##  ######", "##12######")
	w.guards[0].actor = newActor(3, 13)
	w.guards[0].falling = true
	r := newRound(0)
	var kinds []eventKind
	for range 20 {
		events := w.tick(actNone)
		r.add(events)
		for _, e := range events {
			kinds = append(kinds, e.kind)
		}
	}
	if !slices.Equal(kinds, []eventKind{evGuardKilled}) || r.score != 75 || w.yamsLeft != 1 {
		t.Errorf("events = %v, score = %d, yamsLeft = %d", kinds, r.score, w.yamsLeft)
	}
}
