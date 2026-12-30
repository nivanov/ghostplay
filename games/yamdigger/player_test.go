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
	"math/rand/v2"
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

func TestShotTiming(t *testing.T) {
	w := newTestWorld(t, "PP  %%")
	type step struct {
		pose    pose
		bulletX int // 0 if there is none.
		cells   string
	}
	for i, want := range []step{
		{poseShoot, 0, "    %%"},
		{poseShoot, 2, "    %%"}, // The bullet starts in the right cell of the player.
		{poseShoot, 2, "    %%"},
		{poseShoot, 3, "    %%"},
		{poseStand, 3, "    %%"},
		{poseStand, 4, "    %%"},
		{poseStand, 4, "    %%"},
		{poseStand, 0, "    o%"},
	} {
		in := actNone
		if i == 0 {
			in = actShootRight
		}
		events := slices.Clone(w.tick(in))
		if got := (step{w.player.pose(), w.bullets[0].x, row(w, 14, 6)}); got != want {
			t.Fatalf("tick %d: %+v, want %+v", i+1, got, want)
		}
		var wantEvents []event
		switch i {
		case 1:
			wantEvents = []event{{evShot, 2, 14}}
		case 7:
			wantEvents = []event{{evBrickHit, 5, 14}}
		}
		if !slices.Equal(events, wantEvents) {
			t.Errorf("tick %d: events = %v, want %v", i+1, events, wantEvents)
		}
	}
	wantAt(t, w, 1, 14)
	if w.player.last != dirRight {
		t.Errorf("last = %v, want right", w.player.last)
	}
}

func TestShootLeft(t *testing.T) {
	w := newTestWorld(t, "%%PP")
	play(w, actShootLeft, 4)
	if got := row(w, 14, 4); got != "%o  " {
		t.Errorf("row = %q", got)
	}
	play(w, actNone, reloadTicks-4)
	play(w, actShootLeft, 6) // The next shot goes through the hole.
	if got := row(w, 14, 4); got != "oo  " {
		t.Errorf("row = %q", got)
	}
}

func TestBulletPassesEverythingButWalls(t *testing.T) {
	w := newTestWorld(t, "PP ^[]$12% ")
	play(w, actShootRight, 4+2*9)
	if got := w.cells[10][14]; got != cellHole {
		t.Errorf("cell = %v, want a hole", got)
	}
	if w.cells[4][14] != cellFloor || w.cells[7][14] != cellYam {
		t.Error("the bullet should change only the brick")
	}
	w = newTestWorld(t, "PP #%")
	play(w, actShootRight, 20)
	if got := row(w, 14, 5); got != "   #%" || numBullets(w) != 0 {
		t.Errorf("row = %q, bullets = %+v", got, w.bullets)
	}
}

// A shot between two cells starts in the next cell, and deletes the direction.
func TestShootWhileRunning(t *testing.T) {
	w := newTestWorld(t, "PP        %")
	play(w, actRight, 1)
	play(w, actShootRight, 1)
	wantAt(t, w, 2, 14)
	if w.player.shot != 0 {
		t.Error("the shot should start in the next tick")
	}
	play(w, actNone, 20)
	wantAt(t, w, 2, 14)
	if w.cells[11][14] != cellHole {
		t.Error("no hole")
	}
}

// Directions that are pressed during a shot are kept.
func TestTurnDuringShot(t *testing.T) {
	w := newTestWorld(t, "PP    ")
	play(w, actShootLeft, 2)
	play(w, actRight, 2)
	wantAt(t, w, 1, 14)
	play(w, actNone, 2)
	wantAt(t, w, 2, 14)
}

func TestShootOverGap(t *testing.T) {
	w := newTestWorld(t,
		"PP      ",
		"^^      ",
		"        ",
	)
	play(w, actRight, 3)
	play(w, actShootRight, 5)
	wantAt(t, w, 3, 12)
	play(w, actNone, 1)
	if !w.player.falling {
		t.Error("the player should fall after the shot")
	}
	if len(play(w, actShootLeft, 1)) != 0 || w.player.aim != dirNone {
		t.Error("the player can't shoot during a fall")
	}
}

func TestShootOnLadder(t *testing.T) {
	w := newTestWorld(t,
		"[]  %",
		"[]  #",
	)
	w.player.actor = newActor(1, 14)
	play(w, actUp, 1)
	play(w, actShootRight, 20)
	wantAt(t, w, 1, 13)
	if w.cells[5][13] != cellHole {
		t.Error("no hole")
	}
}

func numBullets(w *world) int {
	n := 0
	for _, b := range w.bullets {
		if b.dir != dirNone {
			n++
		}
	}
	return n
}

// A shot to the other side starts in the tick of the key, also in each tick of the first shot, and the
// first bullet is never lost.
func TestShootOtherSideAtOnce(t *testing.T) {
	for wait := 1; wait <= shotTicks+2; wait++ {
		for _, keys := range [][2]action{{actShootRight, actShootLeft}, {actShootLeft, actShootRight}} {
			w := newTestWorld(t, "%    PP    %")
			w.player.actor = newActor(6, 14)
			kinds := play(w, keys[0], wait)
			kinds = append(kinds, play(w, keys[1], 1)...)
			if w.player.shot != 1 || w.player.pose() != poseShoot || w.player.last != w.player.aim {
				t.Errorf("wait %d: player = %+v, want a new shot", wait, w.player)
			}
			kinds = append(kinds, play(w, actNone, 1)...)
			if numBullets(w) != 2 {
				t.Errorf("wait %d: bullets = %+v, want 2", wait, w.bullets)
			}
			kinds = append(kinds, play(w, actNone, 20)...)
			if want := []eventKind{evShot, evShot, evBrickHit, evBrickHit}; !slices.Equal(kinds, want) {
				t.Errorf("wait %d: events = %v, want %v", wait, kinds, want)
			}
			if got := row(w, 14, 12); got != "o          o" {
				t.Errorf("wait %d: row = %q", wait, got)
			}
		}
	}
}

// The delay is the same if the bullet is still flying and if it has already hit.
func TestReload(t *testing.T) {
	for name, row := range map[string]string{"flying": "PP" + strings.Repeat(" ", 40) + "%", "hit": "PP%%"} {
		t.Run(name, func(t *testing.T) {
			w := newTestWorld(t, row)
			play(w, actShootRight, reloadTicks-1)
			if play(w, actShootRight, 1); w.player.aim != dirNone { // 1 tick too early.
				t.Fatal("the player shoots too early")
			}
			if play(w, actShootRight, 1); w.player.aim != dirRight || w.player.shot != 1 {
				t.Errorf("player = %+v, want a shot", w.player)
			}
		})
	}
}

// A key that comes too early doesn't stop the player.
func TestEarlyShotIsIgnored(t *testing.T) {
	w := newTestWorld(t, "PP                %")
	play(w, actShootRight, 6)
	play(w, actRight, 1)
	play(w, actShootRight, 1)
	if w.player.aim != dirNone || w.player.dir != dirRight {
		t.Errorf("player = %+v", w.player)
	}
	if kinds := play(w, actNone, 60); !slices.Equal(kinds, []eventKind{evBrickHit}) {
		t.Errorf("events = %v", kinds)
	}
}

// The player can shoot left and right in every tick. In the widest row there is a place for each bullet.
func TestAlternatingShots(t *testing.T) {
	const n = 40 * reloadTicks
	w := newTestWorld(t, strings.Repeat(" ", mapW-2))
	for _, x := range []int{1, mapW / 2, mapW - 3} {
		w.player.actor = newActor(x, 14)
		shots, most := 0, 0
		for i := range n {
			for _, k := range play(w, actShootLeft+action(i%2), 1) {
				if k == evShot {
					shots++
				}
			}
			most = max(most, numBullets(w))
		}
		if shots < n-1 || most >= maxBullets {
			t.Errorf("column %d: %d shots in %d ticks, up to %d bullets", x, shots, n, most)
		}
	}
}

func TestHoleCloses(t *testing.T) {
	w := newTestWorld(t, "PP%")
	play(w, actShootRight, 4)
	if len(w.openHoles()) != 1 || w.openHoles()[0] != (hole{x: 3, y: 14, left: holeTicks}) {
		t.Fatalf("holes = %+v", w.openHoles())
	}
	play(w, actNone, holeTicks-closingTicks-1)
	if _, ok := w.openHoles()[0].closing(); ok {
		t.Error("the hole closes too early")
	}
	play(w, actNone, 1)
	if n, ok := w.openHoles()[0].closing(); !ok || n != 0 {
		t.Errorf("closing = %d, %t", n, ok)
	}
	play(w, actNone, closingTicks-1)
	if !w.canGoRight(1, 14) || w.openHoles()[0].age() != holeTicks-1 {
		t.Error("the hole should be open until the end")
	}
	if got := w.tick(actNone); !slices.Equal(got, []event{{evHoleClosed, 3, 14}}) {
		t.Errorf("events = %v", got)
	}
	if row(w, 14, 3) != "  %" || w.numHoles != 0 || w.state != statePlaying {
		t.Errorf("row = %q, holes = %d, state = %v", row(w, 14, 3), w.numHoles, w.state)
	}
}

// An actor can walk through a hole that is 1 cell wide.
func TestWalkThroughHole(t *testing.T) {
	w := newTestWorld(t, "PP%  ")
	play(w, actShootRight, 4)
	play(w, actRight, 6)
	wantAt(t, w, 4, 14)
}

func TestClosedHoleKillsPlayer(t *testing.T) {
	for _, tt := range []struct {
		px   int
		dies bool
	}{{6, true}, {5, true}, {4, false}, {9, true}, {10, false}} { // The hole is at 8 and 9.
		w := newTestWorld(t, "         ")
		w.cells[4][14] = cellHole
		w.holes[0], w.numHoles = hole{x: 4, y: 14, left: 1}, 1
		w.player.px = tt.px
		w.player.dir = dirNone
		kinds := play(w, actNone, 1)
		if got := w.state == stateDied; got != tt.dies {
			t.Errorf("px %d: dies = %t", tt.px, got)
		}
		if got := slices.Contains(kinds, evPlayerDied); got != tt.dies {
			t.Errorf("px %d: events = %v", tt.px, kinds)
		}
	}
}

// TestRandomPlay checks after each tick that no actor is in a wall, and that no yam is lost.
func TestRandomPlay(t *testing.T) {
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(5, 6))
	seen := map[eventKind]int{}
	for i := range 60 * len(levels) {
		w := newWorld(levels[i%len(levels)], rng)
		for w.state == statePlaying && w.ticks < 5000 {
			in := actNone
			if rng.IntN(8) == 0 {
				in = action(rng.IntN(int(numActions)))
			}
			for _, e := range w.tick(in) {
				seen[e.kind]++
			}
			if w.state == stateDied {
				break
			}
			for _, a := range []*actor{&w.player.actor, &w.guards[0].actor, &w.guards[1].actor} {
				for x := a.x(); x <= a.x()+2; x++ {
					for y := a.y(); y <= a.y()+1; y++ {
						if w.cells[x][y].is(isWall) && a.touches(x, y) {
							t.Fatalf("%s, tick %d: %+v is in the wall at (%d, %d)", levels[i%len(levels)].name, w.ticks, a, x, y)
						}
					}
				}
			}
			yams := 0
			for _, col := range w.cells {
				for _, c := range col {
					if c == cellYam {
						yams++
					}
				}
			}
			for _, g := range w.guards {
				if g.hasYam {
					yams++
				}
			}
			if yams != w.yamsLeft {
				t.Fatalf("%s, tick %d: yamsLeft = %d, want %d", levels[i%len(levels)].name, w.ticks, w.yamsLeft, yams)
			}
		}
	}
	for _, kind := range []eventKind{evFall, evLand, evShot, evBrickHit, evHoleClosed, evYam, evGuardYam, evGuardDrop, evGuardKilled, evPlayerDied} {
		if seen[kind] == 0 {
			t.Errorf("no event of kind %d, so this isn't tested", kind)
		}
	}
}

func TestTouchesBetweenRows(t *testing.T) {
	a := newActor(1, 5)
	if a.touches(1, 6) || !a.touches(1, 5) || !a.touches(2, 5) || a.touches(3, 5) {
		t.Error("an aligned actor touches only its cells")
	}
	a.dir = dirDown
	for i := 1; i <= 3; i++ {
		a.step()
		if !a.touches(1, 5) || !a.touches(1, 6) {
			t.Errorf("after %d steps the actor should touch both rows", i)
		}
	}
	a.step()
	if a.touches(1, 5) || !a.touches(1, 6) {
		t.Error("the actor should be in the next row")
	}
}
