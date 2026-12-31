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
	"math"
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

// enemyRow is a corridor in row 1: everything below it is solid, and the player is far away.
func enemyRow(t *testing.T) *world {
	t.Helper()
	w := testWorld(t, classicRules, 1, "", "", "###############################")
	w.player.place = placeAt(29, 11)
	return w
}

// enemyWalker sets up an enemy that goes to the right and doesn't choose anything new for a long time.
func enemyWalker(w *world, typ enemyType, x, y int) *enemy {
	e := putEnemy(w, typ, x, y)
	e.left, e.look = 10_000, 255
	return e
}

func TestEnemySpeed(t *testing.T) {
	for typ, want := range []int{1: 30, 45, 45, 60, 15, 30, 60, 60} {
		if typ == 0 {
			continue
		}
		w := enemyRow(t)
		e := enemyWalker(w, enemyType(typ), 1, 1)
		ticks(w, 60, move{})
		if got := 16*e.x + e.u - 24; got != want || e.v != 8 {
			t.Errorf("type %d: %d units per second to the right, want %d", typ, got, want)
		}
	}
}

func TestEnemyLook(t *testing.T) {
	for _, tc := range []struct {
		name   string
		typ    enemyType
		player place
		want   direction // dirNone if it doesn't see them.
	}{
		{"above", typePuff, placeAt(5, 1), dirUp},
		{"below", typePuff, placeAt(5, 9), dirDown},
		{"left", typePuff, placeAt(1, 5), dirLeft},
		{"right", typePuff, placeAt(9, 5), dirRight},
		{"same tile", typePuff, placeAt(5, 5), dirLeft},
		{"elsewhere", typePuff, placeAt(9, 9), dirNone},
		{"Drip in its column", typeDrip, placeAt(5, 1), dirUp},
		{"Drip in its row", typeDrip, placeAt(1, 5), dirNone},
		{"Keg in its row", typeKeg, placeAt(1, 5), dirLeft},
		{"Keg in its column", typeKeg, placeAt(5, 1), dirNone},
	} {
		// The walls don't matter.
		w := testWorld(t, classicRules, 1, "", "", "#####", "", "  #.###")
		w.player.place = tc.player
		e := putEnemy(w, tc.typ, 5, 5)
		e.dir = dirNone
		w.lookFor(e)
		if e.dir != tc.want {
			t.Errorf("%s: looks %d, want %d", tc.name, e.dir, tc.want)
		}
	}
}

// A wanderer looks when its counter gets below the limit of its type.
func TestEnemyLookLimit(t *testing.T) {
	limits := map[enemyType]int{1: 20, 2: 150, 3: 150, 4: 200, 5: 200, 6: 20}
	for typ, limit := range limits {
		for _, tc := range []struct {
			look int
			sees bool
		}{{limit, true}, {limit + 1, false}, {1, true}, {0, false}} { // From 0 it goes to 255.
			w := testWorld(t, classicRules, 1)
			w.player.place = placeAt(5, 1)
			if typ == typeKeg {
				w.player.place = placeAt(1, 5)
			}
			e := putEnemy(w, typ, 5, 5)
			e.left, e.look = 10, uint8(tc.look)
			w.wander(e)
			if sees := e.dir != dirRight; sees != tc.sees || e.look != uint8(tc.look-1) {
				t.Errorf("type %d with %d: sees %v, counter %d", typ, tc.look, sees, e.look)
			}
		}
	}
}

func TestEnemyChooses(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	w.player.place = placeAt(29, 11)
	lefts, dirs := map[int]int{}, map[direction]int{}
	for range 400 {
		w.enemies = [maxEnemies]enemy{}
		e := putEnemy(w, typePuff, 5, 5)
		w.wander(e)
		if e.place != placeAt(5, 5) {
			t.Fatal("it moves in the tick in which it chooses")
		}
		lefts[e.left]++
		dirs[e.dir]++
	}
	if len(lefts) != 4 || lefts[32] == 0 || lefts[64] == 0 || lefts[96] == 0 || lefts[128] == 0 || len(dirs) != 4 {
		t.Errorf("chosen ticks %v and directions %v", lefts, dirs)
	}
}

func TestEnemyBlocked(t *testing.T) {
	for _, tc := range []struct {
		tile     string
		typ      enemyType
		dir      direction
		left     int
		look     uint8
		hasMoved bool
	}{
		{"#", typePuff, dirRight, 0, 99, false},
		{"b", typePuff, dirRight, 0, 99, false},
		{"b", typeGloop, dirRight, 9, 99, true},
		{"o", typePuff, dirLeft, 96, 0, false},
		{"E", typeGloop, dirLeft, 96, 0, false},
		{"P", typeWisp, dirLeft, 96, 0, false},
		{"e", typePuff, dirRight, 9, 99, true},
		{"p", typePuff, dirRight, 9, 99, true},
	} {
		w := testWorld(t, classicRules, 1, "", " ."+tc.tile)
		w.player.place = placeAt(29, 11)
		e := putEnemy(w, tc.typ, 1, 1)
		e.left, e.look = 10, 100
		w.wander(e)
		if e.dir != tc.dir || e.left != tc.left || e.look != tc.look || (e.u != 8) != tc.hasMoved {
			t.Errorf("type %d before %q: %+v, want %+v", tc.typ, tc.tile, e, tc)
		}
	}
}

func TestEnemyCorrects(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	e := putEnemy(w, typeGrin, 3, 1)
	e.u, e.dir, e.left, e.look = 4, dirDown, 10, 255
	w.wander(e)
	if e.u != 5 || e.v != 9 {
		t.Errorf("at %+v", e.place)
	}
}

func TestEnemyHunterBlind(t *testing.T) {
	for _, tc := range []struct {
		blind    int
		hasMoved bool
		sees     bool
	}{{0, true, true}, {1, false, false}, {2, true, false}} {
		w := enemyRow(t)
		w.player.place = placeAt(1, 1)
		e := putEnemy(w, typeFang, 9, 1) // It looks to the right, with the player on the left.
		e.blind = tc.blind
		e.u = 10
		w.hunt(e)
		sees := e.dir == dirLeft
		moved := e.u != 10
		if moved != tc.hasMoved || sees != tc.sees || e.blind != max(tc.blind-1, 0) {
			t.Errorf("blind %d: moved %v, sees %v, then %d", tc.blind, moved, sees, e.blind)
		}
	}
}

func TestEnemyHunterHand(t *testing.T) {
	for _, tc := range []struct {
		dir  direction
		isLH bool
		side direction
	}{
		{dirRight, false, dirDown}, {dirUp, false, dirRight}, {dirLeft, false, dirUp}, {dirDown, false, dirLeft},
		{dirRight, true, dirUp}, {dirUp, true, dirLeft}, {dirLeft, true, dirDown}, {dirDown, true, dirRight},
	} {
		w := testWorld(t, classicRules, 1)
		w.player.place = placeAt(29, 11)
		// A crossing has both sides free.
		e := putEnemy(w, typeFang, 3, 3)
		e.dir, e.isLH, e.steps = tc.dir, tc.isLH, 20
		if tc.dir.isHorizontal() {
			e.place = placeAt(3, 3)
		}
		w.hunt(e)
		if e.dir != tc.side || e.isLH == tc.isLH || e.steps != 1 {
			t.Errorf("going %d, left hand %v: turns %d, left hand %v, %d steps",
				tc.dir, tc.isLH, e.dir, e.isLH, e.steps)
		}
	}
}

func TestEnemyHunterSteps(t *testing.T) {
	for _, tc := range []struct {
		steps, after uint8
		changes      bool
	}{{0, 1, false}, {29, 30, false}, {30, 31, true}, {31, 32, true}, {254, 255, true}, {255, 0, false}} {
		w := enemyRow(t)
		e := putEnemy(w, typeSpark, 2, 1) // Pillar and border on both sides.
		e.steps = tc.steps
		w.hunt(e)
		if e.steps != tc.after || e.isLH != tc.changes {
			t.Errorf("after %d steps: %d, hand changed %v", tc.steps, e.steps, e.isLH)
		}
	}
}

func TestEnemyHunterTurns(t *testing.T) {
	// Walls on all sides: right, up, left, down, right.
	w := testWorld(t, classicRules, 1, "", "", "   #", "  #.#", "   #")
	w.player.place = placeAt(29, 11)
	e := putEnemy(w, typeFang, 3, 3)
	for _, want := range []direction{dirUp, dirLeft, dirDown, dirRight} {
		w.hunt(e)
		if e.dir != want || e.place != placeAt(3, 3) {
			t.Errorf("turns %d at %+v, want %d", e.dir, e.place, want)
		}
	}
	// Bombs turn it around and make it blind.
	w = testWorld(t, classicRules, 1, "", "", "   o", "  o.o", "   o")
	w.player.place = placeAt(29, 11)
	e = putEnemy(w, typeFang, 3, 3)
	w.hunt(e)
	if e.dir != dirLeft || e.blind != 96 {
		t.Errorf("at a bomb: direction %d, blind %d", e.dir, e.blind)
	}
}

func TestEnemyComesLate(t *testing.T) {
	w := enemyRow(t)
	w.addLateEnemy(typeSpark, w.cell(5, 1))
	e := &w.enemies[0]
	ticks(w, 30, move{})
	if e.place != placeAt(5, 1) {
		t.Fatalf("it moves while it waits: %+v", e.place)
	}
	w.tick(move{})
	if e.place == placeAt(5, 1) {
		t.Error("it doesn't move after 30 ticks")
	}
}

func TestEnemyKillsAndDies(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	e := putEnemy(w, typePuff, 1, 1)
	w.killEnemy(e, 0)
	wantEvent(t, ticks(w, 249, move{}), evAllDead)
	if w.isDying() || e.typ != typePuff || w.numLiving() != 0 {
		t.Errorf("a killed enemy: player dies %v, %+v", w.isDying(), e)
	}
	w.tick(move{})
	if e.typ != noEnemy {
		t.Errorf("the place isn't free after 250 ticks: %+v", e)
	}
}

// enemyTries lets a single enemy look for a player who stands still, and returns the share of the tries in
// which it got there in 60 seconds, and the median time of those in ticks.
func enemyTries(t *testing.T, typ enemyType, hasBricks bool) (share float64, median int) {
	t.Helper()
	const tries, limit = 200, 60 * 60
	var times []int
	d := newDice(uint64(typ), 1)
	for seed := range uint64(tries) {
		var w *world
		if hasBricks {
			w = newWorld(classicRules, 1, startPowers(), seed)
			w.enemies = [maxEnemies]enemy{}
		} else {
			w = testWorld(t, classicRules, 1)
			w.dice = newDice(seed, 2)
		}
		freeTile := func(isGood func(x, y int) bool) (int, int) {
			for {
				x, y := 1+d.intN(w.w-2), 1+d.intN(w.h-2)
				if w.isPlain(w.cell(x, y)) && isGood(x, y) {
					return x, y
				}
			}
		}
		px, py := freeTile(func(x, _ int) bool { return x < 12 })
		ex, ey := freeTile(func(x, y int) bool { return abs(x-px)+abs(y-py) > 8 })
		w.player.place = placeAt(px, py)
		w.addEnemy(typ, w.cell(ex, ey), 0)
		for n := range limit {
			w.tick(move{})
			if w.isDying() {
				times = append(times, n)
				break
			}
		}
	}
	if len(times) == 0 {
		return 0, 0
	}
	slices.Sort(times)
	return 100 * float64(len(times)) / tries, times[len(times)/2]
}

func TestEnemyStatistics(t *testing.T) {
	want := []struct{ open, stage1 float64 }{
		1: {27, 3}, {52, 4}, {76, 8}, {86, 8}, {52, 53}, {35, 34}, {73, 4}, {69, 60},
	}
	for typ := typePuff; typ <= typeSpark; typ++ {
		for _, hasBricks := range []bool{false, true} {
			share, median := enemyTries(t, typ, hasBricks)
			w := want[typ].open
			if hasBricks {
				w = want[typ].stage1
			}
			t.Logf("type %d, stage 1 %v: %.1f%% (spec %.0f%%), half within %.1f s", typ, hasBricks, share, w,
				float64(median)/60)
			if math.Abs(share-w) > 12 {
				t.Errorf("type %d, stage 1 %v: reaches the player in %.1f%%, want %.0f%%", typ, hasBricks, share, w)
			}
			// The hunters have "half of them within 6 seconds" without bricks.
			if !hasBricks && typ >= typeFang && median > 7*60 {
				t.Errorf("type %d: half of them take more than %.1f seconds", typ, float64(median)/60)
			}
		}
	}
}
