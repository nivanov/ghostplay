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

// hazRuns returns the sizes of the connected parts of the tiles that match.
func hazRuns(w *world, is func(cell int) bool) (sizes []int) {
	seen := map[int]bool{}
	for i := range w.w * w.h {
		if !is(i) || seen[i] {
			continue
		}
		queue := []int{i}
		seen[i] = true
		for j := 0; j < len(queue); j++ {
			for d := dirRight; d <= dirDown; d++ {
				if c := w.next(queue[j], d); c >= 0 && c < w.w*w.h && is(c) && !seen[c] {
					seen[c] = true
					queue = append(queue, c)
				}
			}
		}
		sizes = append(sizes, len(queue))
	}
	return sizes
}

func TestHazardPlacement(t *testing.T) {
	seeds := uint64(150)
	if testing.Short() {
		seeds = 10
	}
	for stage := 1; stage <= numStages; stage++ {
		world, inWorld := (stage-1)/10+1, (stage-1)%10+1
		has := inWorld >= 2 && !(world == 1 && inWorld < 3)
		for seed := range seeds {
			w := newWorld(normalRules, stage, startPowers(), seed)
			count := map[ground]int{}
			for i := range w.w * w.h {
				g := w.extras.ground[i]
				if g == groundPlain {
					continue
				}
				count[g]++
				x, y := w.xy(i)
				if x < 5 && y < 5 || w.tiles[i] != tileFloor && w.tiles[i] != tileBrick || w.extras.hidden[i] != 0 {
					t.Fatalf("stage %d, seed %d: hazard %d at %d, %d on tile %d", stage, seed, g, x, y, w.tiles[i])
				}
				if (g == groundBeltLeft || g == groundBeltRight) && y%2 != 1 {
					t.Fatalf("stage %d, seed %d: belt in row %d", stage, seed, y)
				}
			}
			total := 0
			for _, n := range count {
				total += n
			}
			if !has {
				if total != 0 {
					t.Fatalf("stage %d has hazards", stage)
				}
				continue
			}
			isGround := func(g ...ground) func(int) bool {
				return func(i int) bool { return slices.Contains(g, w.extras.ground[i]) }
			}
			ok := false
			switch world {
			case 1:
				runs := hazRuns(w, isGround(groundGrass))
				// Patches can touch each other, so there can be fewer and larger parts.
				ok = total == count[groundGrass] && total >= 18 && total <= 50 && len(runs) <= 5 && slices.Min(runs) >= 6
			case 2:
				runs := hazRuns(w, isGround(groundBeltLeft, groundBeltRight))
				ok = total == count[groundBeltLeft]+count[groundBeltRight] && total >= 3*7 && total <= 5*11 &&
					len(runs) <= 5 && slices.Min(runs) >= 7
			case 3:
				ok = total == count[groundIce] && total == 249*35/100
			case 4:
				p := w.extras.portals
				ok = total == 4 && count[groundPortal] == 4 &&
					w.distance(p[0], p[1]) >= 10 && w.distance(p[2], p[3]) >= 10
			case 5:
				ok = total == 25 && count[groundCrack] == 25
			}
			if !ok {
				t.Fatalf("stage %d, seed %d: wrong amount %v", stage, seed, count)
			}
		}
		if stage%5 == 0 {
			w := newBonusWorld(normalRules, stage, startPowers(), 1)
			if i := slices.IndexFunc(w.extras.ground[:], func(g ground) bool { return g != groundPlain }); i >= 0 {
				t.Fatalf("bonus stage %d has a hazard", stage)
			}
		}
	}
}

// hazFireTicks returns the tick in which each tile of a row starts to burn and stops.
func hazFireTicks(t *testing.T, w *world, xs []int) (start, end map[int]int) {
	t.Helper()
	start, end = map[int]int{}, map[int]int{}
	for range 400 {
		n := w.n
		w.tick(move{})
		for _, x := range xs {
			on := w.isOnFire(w.cell(x, 1))
			if _, ok := start[x]; on && !ok {
				start[x] = n
			} else if _, gone := end[x]; !on && ok && !gone {
				end[x] = n
			}
		}
	}
	return start, end
}

// hazGrass returns a row of grass from x = 3 to 9, with the player out of the way.
func hazGrass(t *testing.T) *world {
	t.Helper()
	w := exWorld(t, 3, "", "#")
	w.player.place = placeAt(1, 5)
	for x := 3; x <= 9; x++ {
		exGround(w, groundGrass, [2]int{x, 1})
	}
	return w
}

func TestHazardFireSpreads(t *testing.T) {
	for _, c := range []struct {
		name string
		from int
		xs   []int
	}{{"rightwards", 3, []int{3, 4, 5, 6}}, {"leftwards", 9, []int{9, 8, 7, 6}}} {
		t.Run(c.name, func(t *testing.T) {
			w := hazGrass(t)
			w.flames[w.cell(c.from, 1)] = 1
			w.ignite(w.cell(c.from, 1), 0)
			start, end := hazFireTicks(t, w, c.xs)
			for i, x := range c.xs {
				if got := end[x] - start[x]; got != fireTicks && i > 0 {
					t.Errorf("x %d burns for %d ticks, want %d", x, got, fireTicks)
				}
				if i < 2 {
					continue
				}
				if got := start[x] - start[c.xs[i-1]]; got != fireSpreadTicks {
					t.Errorf("fire from x %d to %d takes %d ticks, want %d", c.xs[i-1], x, got, fireSpreadTicks)
				}
			}
			if w.extras.ground[w.cell(c.from, 1)] != groundPlain {
				t.Error("no plain floor after the fire")
			}
		})
	}
}

func TestHazardFireLeavesThingsAndExplodesBombs(t *testing.T) {
	w := exWorld(t, 3, "", "#..bEe", "#")
	w.player.place = placeAt(1, 5)
	w.tiles[w.cell(7, 1)] = tilePower
	for _, x := range []int{2, 6, 8} {
		exGround(w, groundGrass, [2]int{x, 1})
		w.ignite(w.cell(x, 1), 0)
	}
	want := slices.Clone(w.tiles[w.cell(1, 1):w.cell(9, 1)])
	ticks(w, 100, move{})
	if !slices.Equal(w.tiles[w.cell(1, 1):w.cell(9, 1)], want) {
		t.Errorf("fire changes %v to %v", want, w.tiles[w.cell(1, 1):w.cell(9, 1)])
	}
	w = hazGrass(t)
	w.addBomb(w.cell(3, 1), 600, false)
	w.ignite(w.cell(4, 1), 0)
	if len(eventsOf(ticks(w, 20, move{}), evExplosion)) == 0 {
		t.Error("fire doesn't explode the bomb next to it")
	}
}

func TestHazardFireKills(t *testing.T) {
	for _, flamePass := range []bool{false, true} {
		w := hazGrass(t)
		w.powers.FlamePass = flamePass
		w.player.place = placeAt(3, 1)
		e := putEnemy(w, typePuff, 9, 1)
		e.wait = 1000
		w.ignite(w.cell(3, 1), 0)
		w.ignite(w.cell(9, 1), 0)
		ticks(w, 5, move{})
		if w.isDying() == flamePass || e.isLiving() {
			t.Errorf("flame pass %t: dying %t, enemy lives %t", flamePass, w.isDying(), e.isLiving())
		}
	}
}

func TestHazardBeltPlayer(t *testing.T) {
	w := exWorld(t, 12, "", "#@")
	for x := 1; x <= 9; x++ {
		exGround(w, groundBeltRight, [2]int{x, 1})
	}
	ticks(w, 40, move{})
	if x, _ := exUnits(w.player.place); x != 16+8+10 {
		t.Errorf("player at unit %d after 40 ticks, want %d", x, 34)
	}
	w.tiles[w.cell(4, 1)] = tileBrick
	ticks(w, 300, move{})
	if w.player.place != placeAt(3, 1) {
		t.Errorf("player at %+v before a brick", w.player.place)
	}
}

func TestHazardBeltBombAndEnemy(t *testing.T) {
	w := exWorld(t, 12, "", "#")
	w.player.place = placeAt(1, 5)
	for x := 1; x <= 20; x++ {
		exGround(w, groundBeltRight, [2]int{x, 1})
	}
	w.tiles[w.cell(6, 1)] = tileBrick
	w.addBomb(w.cell(3, 1), 600, false)
	ticks(w, 10, move{})
	if x, _ := exUnits(w.bombs[0].place); x != 3*16+8+5 {
		t.Errorf("bomb at unit %d after 10 ticks, want %d", x, 61)
	}
	ticks(w, 100, move{})
	if w.bombs[0].place != placeAt(5, 1) {
		t.Errorf("bomb at %+v before a brick", w.bombs[0].place)
	}
	// Enemies walk at their own speed on a belt.
	for _, g := range []ground{groundPlain, groundBeltLeft} {
		w := exWorld(t, 12, "", "#")
		w.player.place = placeAt(1, 5)
		for x := 3; x <= 20; x++ {
			exGround(w, g, [2]int{x, 1})
		}
		e := putEnemy(w, typeFang, 10, 1)
		ticks(w, 8, move{})
		if x, _ := exUnits(e.place); x != 10*16+8+8 {
			t.Errorf("ground %d: enemy at unit %d, want %d", g, x, 176)
		}
	}
}

func TestHazardIce(t *testing.T) {
	ice := func(rows ...string) *world {
		w := exWorld(t, 22, rows...)
		for y := 1; y <= 5; y++ {
			for x := 1; x <= 9; x++ {
				exGround(w, groundIce, [2]int{x, y})
			}
		}
		return w
	}
	t.Run("stop", func(t *testing.T) {
		w := ice("", "#@")
		ticks(w, 6, move{dir: dirRight})
		ticks(w, 60, move{})
		if w.player.place != placeAt(2, 1) {
			t.Errorf("player stops at %+v, want the center of the next tile", w.player.place)
		}
	})
	t.Run("turn", func(t *testing.T) {
		w := ice("", "#.@")
		ticks(w, 6, move{dir: dirRight})
		ticks(w, 8, move{dir: dirDown}) // Still on the way to 3, 1.
		if w.player.y != 1 || w.player.v != halfUnit {
			t.Errorf("turns between two centers: %+v", w.player.place)
		}
		ticks(w, 40, move{dir: dirDown})
		if w.player.x != 3 || w.player.y < 2 {
			t.Errorf("no turn at the next center: %+v", w.player.place)
		}
	})
	t.Run("plain floor", func(t *testing.T) {
		w := exWorld(t, 22, "", "#@")
		ticks(w, 6, move{dir: dirRight})
		at := w.player.place
		if ticks(w, 30, move{}); w.player.place != at {
			t.Errorf("slides from %+v to %+v", at, w.player.place)
		}
	})
}

// hazPortals returns a world with portals at 5, 1 and 9, 5.
func hazPortals(t *testing.T, rows ...string) *world {
	t.Helper()
	w := exWorld(t, 32, rows...)
	exGround(w, groundPortal, [2]int{5, 1}, [2]int{9, 5})
	a, b := w.cell(5, 1), w.cell(9, 5)
	w.extras.portals = [4]int{a, b, a, b}
	return w
}

func TestHazardPortalPlayer(t *testing.T) {
	w := hazPortals(t, "", "#...@")
	for range 30 {
		if len(eventsOf(w.tick(move{dir: dirRight}), evPortal)) > 0 {
			break
		}
	}
	if w.player.place != placeAt(9, 5) {
		t.Fatalf("player at %+v, want the other portal", w.player.place)
	}
	// Back to the center without leaving the tile does nothing.
	ticks(w, 5, move{dir: dirRight})
	if ev := ticks(w, 10, move{dir: dirLeft}); len(eventsOf(ev, evPortal)) > 0 {
		t.Error("goes back without leaving the tile")
	}
	ticks(w, 12, move{dir: dirLeft})
	if ev := ticks(w, 40, move{dir: dirRight}); len(eventsOf(ev, evPortal)) != 1 || w.player.x >= 9 {
		t.Errorf("no way back: %+v", w.player.place)
	}
}

func TestHazardPortalBlockedByBomb(t *testing.T) {
	w := hazPortals(t, "", "#...@")
	w.addBomb(w.cell(9, 5), 600, false)
	ticks(w, 40, move{dir: dirRight})
	if w.player.y != 1 || w.player.x <= 5 {
		t.Errorf("player at %+v, want to walk over the blocked portal", w.player.place)
	}
}

func TestHazardPortalBomb(t *testing.T) {
	w := hazPortals(t, "", "#.@o")
	ev := ticks(w, 2, move{dir: dirRight})
	wantEvent(t, ev, evKick)
	for w.bombs[0].y == 1 {
		w.tick(move{})
		if w.n > 100 {
			t.Fatalf("bomb at %+v didn't go through", w.bombs[0].place)
		}
	}
	ticks(w, 8, move{})
	if b := w.bombs[0]; b.y != 5 || b.x < 9 || b.x > 10 || b.v != halfUnit {
		t.Errorf("bomb at %+v, want to go on to the right of the other portal", b.place)
	}
}

func TestHazardPortalFlame(t *testing.T) {
	w := hazPortals(t, "", "#..o")
	w.player.place = placeAt(1, 9)
	w.powers.Flame = 5
	w.bombs[0].fuse = 1
	ticks(w, 4, move{})
	// 2 tiles lead to the portal, so 3 are left for the other one.
	for _, c := range [][3]int{{4, 1, 1}, {5, 1, 1}, {9, 5, 1}, {10, 5, 1}, {11, 5, 1}, {12, 5, 1}, {13, 5, 0}, {6, 1, 0}} {
		if got := w.flames[w.cell(c[0], c[1])] > 0; got != (c[2] == 1) {
			t.Errorf("flame at %d, %d: %t", c[0], c[1], got)
		}
	}
}

// hazCrack breaks the tile at 3, 1 by walking over it.
func hazCrack(t *testing.T) *world {
	t.Helper()
	w := exWorld(t, 42, "", "#.@")
	exGround(w, groundCrack, [2]int{3, 1})
	return w
}

func TestHazardCrackBreaksAfterThePlayer(t *testing.T) {
	w := hazCrack(t)
	left := -1
	for left < 0 && w.n < 100 {
		w.tick(move{dir: dirRight})
		if w.player.x == 4 {
			left = w.n - 1
		}
	}
	n := ticksUntil(t, w, evHole, 100)
	// The tick in which the player leaves can count as the first one.
	if got := n - left; got < crackTicks-1 || got > crackTicks {
		t.Errorf("breaks %d ticks after the player left, want %d", got, crackTicks)
	}
	if got := ticksUntil(t, w, evHoleClosed, holeTicks+1) - n; got != holeTicks {
		t.Errorf("floor is back after %d ticks, want %d", got, holeTicks)
	}
	if w.extras.ground[w.cell(3, 1)] != groundCrack {
		t.Error("the floor isn't cracked again")
	}
}

func TestHazardCrackWaitsForWhoIsOnIt(t *testing.T) {
	for _, what := range []string{"player", "bomb", "enemy"} {
		w := hazCrack(t)
		w.crack(w.cell(3, 1))
		switch what {
		case "player":
			w.player.place = placeAt(3, 1)
		case "bomb":
			w.addBomb(w.cell(3, 1), 600, false)
		case "enemy":
			putEnemy(w, typePuff, 3, 1).wait = 1000
		}
		if ev := ticks(w, 90, move{}); len(eventsOf(ev, evHole)) > 0 {
			t.Errorf("breaks with a %s on it", what)
			continue
		}
		w.player.place = placeAt(1, 1)
		w.enemies = [maxEnemies]enemy{}
		w.bombs[0], w.bombGrid[w.cell(3, 1)] = bomb{}, 0
		if n, start := ticksUntil(t, w, evHole, 5), 90; n > start+1 {
			t.Errorf("%s gone: breaks only in tick %d", what, n)
		}
	}
}

func TestHazardHole(t *testing.T) {
	w := exWorld(t, 42, "", "#.@")
	hole := w.cell(3, 1)
	w.extras.ground[hole], w.extras.timer[hole] = groundHole, holeTicks
	for typ := typePuff; typ <= typeSpark; typ++ {
		passes := typ == typeGloop || typ == typeWisp || typ == typeSpark
		if got := w.enemyHit(typ, hole) == hitNone; got != passes {
			t.Errorf("enemy %d passes the hole: %t", typ, got)
		}
	}
	if ticks(w, 40, move{dir: dirRight}); w.player.place != placeAt(2, 1) {
		t.Errorf("player at %+v", w.player.place)
	}
	w.player.place = placeAt(1, 1)
	w.addBomb(w.cell(2, 1), 1, false)
	w.powers.Flame = 3
	ticks(w, 4, move{})
	if w.flames[hole] == 0 || w.flames[w.cell(4, 1)] == 0 {
		t.Error("the hole stops a flame")
	}
}

func TestHazardFlameCracks(t *testing.T) {
	w := hazCrack(t)
	w.player.place = placeAt(1, 5)
	w.addBomb(w.cell(2, 1), 1, false)
	n := ticksUntil(t, w, evCrack, 8)
	if got := ticksUntil(t, w, evHole, 40) - n; got < crackTicks-1 || got > crackTicks {
		t.Errorf("breaks %d ticks after the flame, want %d", got, crackTicks)
	}
}
