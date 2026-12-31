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

// bombWorld is a world with the player out of the way of bombs in row 1.
func bombWorld(t *testing.T, r *rules, rows ...string) *world {
	t.Helper()
	w := testWorld(t, r, 1, rows...)
	w.player.place = placeAt(1, 11)
	return w
}

// bombDuration runs ticks, and returns for how many of them in a row something was true.
func bombDuration(w *world, isTrue func() bool) int {
	n := 0
	for range 1000 {
		w.tick(move{})
		if isTrue() {
			n++
		} else if n > 0 {
			break
		}
	}
	return n
}

func TestBombTimes(t *testing.T) {
	w := bombWorld(t, classicRules)
	w.player.place = placeAt(1, 1)
	w.tick(move{bomb: true})
	w.player.place = placeAt(1, 11)
	// The tick in which the bomb was placed can count as one of the 160.
	if n := ticksUntil(t, w, evExplosion, 200); n < 159 || n > 160 {
		t.Errorf("the bomb explodes in tick %d, want 160 ticks of fuse", n)
	}

	for _, tc := range []struct {
		kind  worldKind
		flame int
	}{{kindStage, 32}, {kindBonus, 16}} {
		w := bombWorld(t, classicRules, "", " o")
		if tc.kind == kindBonus {
			w = newBonusWorld(classicRules, 5, startPowers(), 1)
			w.addBomb(w.cell(2, 1), fuseTicks, false)
		}
		w.bombs[0].fuse = 2
		cell := w.cell(2, 1)
		if n := bombDuration(w, func() bool { return w.flames[cell] > 0 }); n != tc.flame {
			t.Errorf("kind %d: a flame burns for %d ticks, want %d", tc.kind, n, tc.flame)
		}
	}

	w = bombWorld(t, classicRules, "", " ob")
	w.bombs[0].fuse = 2
	cell := w.cell(2, 1)
	if n := bombDuration(w, func() bool { return w.burning[cell] > 0 }); n != 28 || w.tiles[cell] != tileFloor {
		t.Errorf("a brick burns for %d ticks, want 28, and is then tile %d", n, w.tiles[cell])
	}
}

func TestBombRange(t *testing.T) {
	for reach := 1; reach <= 5; reach++ {
		w := bombWorld(t, classicRules, "", "", "", "", "", "       o")
		w.powers.Flame = reach
		w.bombs[0].fuse = 1
		w.tick(move{})
		num := 0
		for i := range w.w * w.h {
			if w.flames[i] > 0 {
				num++
			}
		}
		for _, c := range []int{w.cell(7+reach, 5), w.cell(7-reach, 5), w.cell(7, 5+reach), w.cell(7, 5-reach)} {
			if w.flames[c] == 0 && reach <= 4 { // Up and down, the border is 5 tiles away.
				x, y := w.xy(c)
				t.Errorf("range %d: no flame at %d, %d", reach, x, y)
			}
		}
		want := 1 + 4*reach
		if reach == 5 {
			want-- // The bomb is in row 5, so the arm up ends at the border.
		}
		if num != want {
			t.Errorf("range %d: %d tiles burn, want %d", reach, num, want)
		}
	}
}

func TestBombArmStops(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tile  string
		check func(w *world, cell int) bool
	}{
		{"solid", "#", func(w *world, c int) bool { return w.tiles[c] == tileSolid }},
		{"brick", "b", func(w *world, c int) bool { return w.burning[c] > 0 }},
		{"exit brick", "E", func(w *world, c int) bool { return w.tiles[c] == tileExit && w.numLiving() == 0 }},
		{"power brick", "P", func(w *world, c int) bool { return w.tiles[c] == tilePower && w.numLiving() == 0 }},
		{"exit", "e", func(w *world, c int) bool { return w.tiles[c] == tileExit && w.numLiving() == 10 }},
		{"power-up", "p", func(w *world, c int) bool { return w.tiles[c] == tileFloor && w.numLiving() == 10 }},
		{"bomb", "o", func(w *world, c int) bool { return w.bombs[1].state == bombLit }},
	} {
		w := bombWorld(t, classicRules, "", " o."+tc.tile)
		w.powers.Flame = 5
		w.bombs[0].fuse = 1
		w.tick(move{})
		cell := w.cell(3, 1)
		if w.flames[w.cell(2, 1)] == 0 || w.flames[cell] != 0 || w.flames[w.cell(4, 1)] != 0 {
			t.Errorf("%s: flames %v at 2 to 4", tc.name, w.flames[w.cell(2, 1):w.cell(5, 1)])
		}
		if !tc.check(w, cell) {
			t.Errorf("%s: wrong effect, tile %d, %d enemies", tc.name, w.tiles[cell], w.numLiving())
		}
	}
}

func TestBombChain(t *testing.T) {
	w := bombWorld(t, classicRules, "", " oooooooooo")
	w.bombs[0].fuse = 2
	var got []int
	for range 60 {
		n := w.n
		for _, e := range eventsOf(w.tick(move{}), evExplosion) {
			if x, _ := w.xy(e.cell); x != len(got)+1 {
				t.Errorf("explosion %d is at column %d", len(got)+1, x)
			}
			got = append(got, n)
		}
	}
	if want := []int{1, 5, 9, 13, 17, 21, 25, 29, 33, 37}; !slices.Equal(got, want) {
		t.Errorf("explosions in ticks %v, want %v", got, want)
	}
}

// A bomb that was hit has no arm back to where the flame came from.
func TestBombMissingArm(t *testing.T) {
	w := bombWorld(t, classicRules, "", " o.o")
	w.powers.Flame = 2
	w.bombs[0].fuse = 1
	ticks(w, 5, move{}) // Steps in ticks 0 and 4.
	if back, on := w.flames[w.cell(2, 1)], w.flames[w.cell(4, 1)]; back != 7 || on != 8 {
		t.Errorf("flames %d back and %d on, want 7 and 8", back, on)
	}
}

func TestBombDetonator(t *testing.T) {
	w := bombWorld(t, classicRules)
	w.powers.Detonator, w.powers.Bombs = true, 2
	place := func(x int) {
		w.player.place = placeAt(x, 1)
		wantEvent(t, w.tick(move{bomb: true}), evBomb)
		w.player.place = placeAt(1, 11)
	}
	detonate := func(x int) {
		t.Helper()
		events := w.tick(move{detonate: true})
		if got, _ := w.xy(wantEvent(t, events, evExplosion).cell); got != x {
			t.Errorf("the bomb in column %d explodes, want %d", got, x)
		}
		if n := len(eventsOf(events, evExplosion)); n != 1 {
			t.Errorf("%d explosions for one key", n)
		}
	}
	place(5)
	place(9)
	if events := ticks(w, 1000, move{}); len(eventsOf(events, evExplosion)) != 0 {
		t.Fatal("the fuse goes on with the Detonator")
	}
	detonate(5)
	place(13) // It takes the place in memory of the first one, but it is younger than the second.
	detonate(9)
	detonate(13)

	w = bombWorld(t, classicRules, "", " o")
	if events := w.tick(move{detonate: true}); len(eventsOf(events, evExplosion)) != 0 {
		t.Error("the key works without the Detonator")
	}
}

func TestBombFlamesKill(t *testing.T) {
	for _, tc := range []struct {
		name   string
		powers func(*powers)
		isDead bool
	}{
		{"no power-up", func(*powers) {}, true},
		{"Flame pass", func(p *powers) { p.FlamePass = true }, false},
		{"Mystery", func(p *powers) { p.Mystery = 100 }, false},
	} {
		w := bombWorld(t, classicRules, "", " o")
		tc.powers(&w.powers)
		w.bombs[0].fuse = 1
		w.tick(move{})
		w.player.place = placeAt(2, 1) // Walks into a flame that already burns.
		ticks(w, 4, move{})
		if w.isDying() != tc.isDead {
			t.Errorf("%s: the player dies: %v", tc.name, w.isDying())
		}
	}
}

// No flame burns on the tile of an open exit, a power-up or a brick that hid one, but a burning brick kills.
func TestBombSafeTiles(t *testing.T) {
	for _, tc := range []struct {
		tile   string
		isDead bool
	}{{".", true}, {"e", false}, {"p", false}, {"b", true}, {"E", false}, {"P", false}} {
		w := bombWorld(t, classicRules, "", " o"+tc.tile)
		w.powers.WallPass = true
		w.player.place = placeAt(2, 1)
		w.player.u = 10 // At the center, the player takes the power-up.
		w.bombs[0].fuse = 1
		ticks(w, 28, move{}) // Enemies from the exit start to move after 30.
		if w.isDying() != tc.isDead {
			t.Errorf("player on %q: dies %v, want %v", tc.tile, w.isDying(), tc.isDead)
		}
		if tc.tile != "E" && tc.tile != "P" {
			w = bombWorld(t, classicRules, "", " o"+tc.tile)
			e := putEnemy(w, typeSpark, 2, 1)
			e.stun = 1000
			w.bombs[0].fuse = 1
			w.tick(move{})
			if e.isLiving() == tc.isDead {
				t.Errorf("enemy on %q: lives %v", tc.tile, e.isLiving())
			}
		}
	}
}
