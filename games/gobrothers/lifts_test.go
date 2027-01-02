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

// liftWorld is a floor at row 12 with lifts, and the player standing on the
// first one, which is at column 10 and row 8.
func liftWorld(t *testing.T, f form, header string, lower ...string) *world {
	t.Helper()
	if lower == nil {
		lower = []string{"  @", "########"}
	}
	w := mapWorld(t, f, mapLevel(t, header, "", lower...))
	ontoLift(w, 0, 10)
	return w
}

// onto puts the player onto a lift at a column.
func ontoLift(w *world, i, col int) {
	place(w, col)
	l := &w.here().lifts[i]
	w.p.y, w.p.lift, w.p.onGround = l.y, i+1, true
	w.setScroll(w.p.x - arrivalLead)
}

func riding(t *testing.T, w *world, i int) {
	t.Helper()
	if l := &w.here().lifts[i]; !w.p.onGround || w.p.y != l.y || w.p.lift != i+1 {
		t.Fatalf("tick %d: not on lift %d: feet %d, lift %d", w.ticks, i, w.p.y, l.y)
	}
}

func TestVerticalLift(t *testing.T) {
	w := liftWorld(t, formSmall, "lift: 10 8 3 vertical -4")
	l := &w.here().lifts[0]
	w.tick(idle)
	if l.vy != -liftSlowest {
		t.Errorf("starts with %d", l.vy)
	}
	fastest, top, turns := 0, l.y, 0
	for i := range 600 {
		last := l.dir
		w.tick(idle)
		riding(t, w, 0)
		fastest, top = max(fastest, abs(l.vy)), min(top, l.y)
		if l.dir != last {
			turns++
			if abs(l.vy) > liftSlowest+climbSpeed/4 {
				t.Errorf("tick %d: turns with speed %d", i, l.vy)
			}
		}
		if l.y < 4*tileSize || l.y > 8*tileSize {
			t.Fatalf("lift at %d", l.y)
		}
	}
	if fastest != liftSpeed || top != 4*tileSize || turns < 2 {
		t.Errorf("fastest %d, top %d, turns %d", fastest, top, turns)
	}
}

// A player on a lift of each kind can stand, walk and jump, and lands again.
func TestStandWalkAndJumpOnLifts(t *testing.T) {
	for _, header := range []string{
		"lift: 10 8 5 vertical -4", "lift: 10 4 5 vertical 4", "lift: 10 8 5 horizontal 5",
		"lift: 10 8 5 up", "lift: 10 4 5 down", "lift: 10 8 5 pair 30 8 0",
	} {
		t.Run(header, func(t *testing.T) {
			w := liftWorld(t, formSmall, header)
			for range 20 {
				w.tick(idle)
				riding(t, w, 0)
			}
			for range 8 {
				w.tick(right)
				riding(t, w, 0)
			}
			w.tick(jump)
			if w.p.onGround || w.p.lift != 0 {
				t.Fatal("did not jump")
			}
			until(t, w, jump, 120, func() bool { return w.p.onGround })
			riding(t, w, 0)
		})
	}
}

func TestHorizontalLiftCarries(t *testing.T) {
	w := liftWorld(t, formSmall, "lift: 10 8 3 horizontal 5")
	l := &w.here().lifts[0]
	off := w.p.x - l.x
	for range 500 {
		w.tick(idle)
		riding(t, w, 0)
		if w.p.x-l.x != off {
			t.Fatalf("tick %d: slid on the lift", w.ticks)
		}
	}
}

func TestUpAndDownLiftsWrap(t *testing.T) {
	for _, c := range []struct {
		header string
		way    int
	}{{"lift: 10 8 3 up", -1}, {"lift: 10 8 3 down", 1}} {
		w := liftWorld(t, formSmall, c.header)
		l := &w.here().lifts[0]
		// Rider first: up they are left behind, down they are lost below.
		for range 300 {
			w.tick(idle)
		}
		if c.way > 0 && w.status != statusDead || c.way < 0 && w.status != statusPlay {
			t.Errorf("%s: status %d after the ride", c.header, w.status)
		}
		// Then only the lift is watched.
		w = liftWorld(t, formSmall, c.header)
		l = &w.here().lifts[0]
		w.scroll = 0
		place(w, 2)
		w.p.y, w.p.lift = 12*tileSize, 0
		wraps := 0
		for range 600 {
			last := l.y
			w.tick(idle)
			if sign(l.y-last) != c.way {
				wraps++
				if c.way < 0 && l.y <= last || c.way > 0 && l.y >= last {
					t.Fatalf("%s: wrong way", c.header)
				}
			}
		}
		if wraps == 0 {
			t.Errorf("%s: never came again", c.header)
		}
	}
}

func TestFallingLift(t *testing.T) {
	w := liftWorld(t, formSmall, "lift: 10 8 3 falling")
	w.p.y, w.p.lift, w.p.onGround = 6*tileSize, 0, false
	l := &w.here().lifts[0]
	var events []event
	for range 60 {
		events = append(events, w.tick(idle)...)
		if w.p.onGround {
			break
		}
		if l.y != 8*tileSize {
			t.Fatalf("fell before anyone stood on it: %d", l.y)
		}
	}
	events = append(events, steps(w, idle, 20)...)
	riding(t, w, 0)
	if l.y <= 8*tileSize || l.vy <= liftFallAccel || count(events, evLiftFall) != 1 {
		t.Errorf("y %d, vy %d, events %d", l.y, l.vy, count(events, evLiftFall))
	}
	w.tick(jump)
	if w.p.onGround || w.p.vy >= 0 {
		t.Error("no jump from a falling lift")
	}
}

func TestLiftsInPairs(t *testing.T) {
	w := liftWorld(t, formSmall, "lift: 10 8 3 pair 16 8 5")
	a, b := &w.here().lifts[0], &w.here().lifts[1]
	var events []event
	for range 30 {
		events = append(events, w.tick(idle)...)
		riding(t, w, 0)
		if a.y-8*tileSize != 8*tileSize-b.y {
			t.Fatalf("the rope changed its length: %d and %d", a.y, b.y)
		}
	}
	if a.y <= 8*tileSize {
		t.Fatal("the heavy one did not go down")
	}
	points := w.ps.points
	until(t, w, idle, 300, func() bool { return a.kind == liftFalling })
	if b.kind != liftFalling || b.y > 5*tileSize+liftPairMax || w.ps.points != points+liftRopePoints {
		t.Errorf("rope: kind %d, y %d, points %d", b.kind, b.y, w.ps.points-points)
	}
	y := b.y
	steps(w, idle, 40)
	if b.y <= y {
		t.Error("the upper one does not fall")
	}
}

func TestPairCountsEnemies(t *testing.T) {
	// A Roly on the right half, nobody on the left one.
	w := mapWorld(t, formSmall, mapLevel(t, "lift: 5 8 3 pair 10 8 2", "",
		"           r", "", "", "", "  @", "########"))
	a, b := &w.here().lifts[0], &w.here().lifts[1]
	steps(w, idle, 30)
	e := &w.here().enemies[0]
	if b.y <= 8*tileSize || a.y >= 8*tileSize || e.y != b.y {
		t.Fatalf("lifts %d and %d, Roly %d", a.y, b.y, e.y)
	}
	// With the player on the other one both are equal and come to rest.
	ontoLift(w, 0, 6)
	w.p.safe = safeTicks
	steps(w, idle, 200)
	if a.vy != 0 || b.vy != 0 {
		t.Errorf("still moving: %d %d", a.vy, b.vy)
	}
	riding(t, w, 0)
}

func TestEnemiesAndItemsOnLifts(t *testing.T) {
	for _, header := range []string{"lift: 10 8 5 vertical -3", "lift: 10 8 5 horizontal 5", "lift: 10 8 5 pair 30 8 0"} {
		w := mapWorld(t, formSmall, mapLevel(t, header, "",
			"           r", "", "", "", "  @", "########"))
		l := &w.here().lifts[0]
		turns, dir := 0, -1
		pair := l.kind == liftPair
		n := 500
		if pair {
			n = 60 // It soon leaves the level with the Roly.
		}
		for range n {
			w.tick(idle)
			e := &w.here().enemies[0]
			if e.y != l.y || !l.over(&e.body) {
				t.Fatalf("%s, tick %d: Roly off its lift at %d,%d", header, w.ticks, e.x/unit, e.y/unit)
			}
			if e.dir != dir {
				turns, dir = turns+1, e.dir
			}
		}
		if !pair && turns < 2 {
			t.Errorf("%s: amber Roly turned %d times", header, turns)
		}
	}
	w := liftWorld(t, formSmall, "lift: 10 8 5 vertical -3")
	ontoLift(w, 0, 10)
	w.spawnItem(itemLoaf, 13, 6)
	it := &w.here().items[0]
	it.emerge, it.vx, it.y = 0, 0, 7*tileSize
	l := &w.here().lifts[0]
	until(t, w, idle, 60, func() bool { return it.y == l.y })
	for range 100 {
		w.tick(idle)
		if it.y != l.y {
			t.Fatalf("loaf at %d, lift at %d", it.y, l.y)
		}
	}
}

func TestNoTunnelingThroughLifts(t *testing.T) {
	for _, header := range []string{
		"lift: 10 8 3 vertical -6", "lift: 10 8 3 up", "lift: 10 2 3 down", "lift: 10 8 3 falling",
	} {
		for offset := 0; offset < maxFall; offset += maxFall / 37 {
			w := liftWorld(t, formSmall, header)
			l := &w.here().lifts[0]
			w.p.y, w.p.vy, w.p.lift, w.p.onGround = l.y-tileSize-offset, maxFall, 0, false
			for range 20 {
				w.tick(idle)
				if w.p.onGround {
					break
				}
				if w.p.y > l.y+max(-l.vy, 0) {
					t.Fatalf("%s, offset %d: through the lift", header, offset)
				}
			}
			riding(t, w, 0)
		}
	}
	// The fastest lift upwards: the light half of a pair at full speed.
	for offset := 0; offset < maxFall; offset += maxFall / 37 {
		w := liftWorld(t, formSmall, "lift: 10 10 3 pair 16 10 0")
		l := &w.here().lifts[0]
		l.vy = -liftPairMax
		w.here().lifts[1].vy = liftPairMax
		w.p.y, w.p.vy, w.p.lift, w.p.onGround = l.y-tileSize-offset, maxFall, 0, false
		for range 20 {
			w.tick(idle)
			if w.p.onGround {
				break
			}
		}
		riding(t, w, 0)
	}
}

func TestLiftsNeverPushIntoTiles(t *testing.T) {
	check := func(w *world) {
		t.Helper()
		if w.here().solidIn(w.p.x, w.p.y, w.p.w, w.p.h) {
			t.Fatalf("tick %d: in a tile at %d,%d", w.ticks, w.p.x/unit, w.p.y/unit)
		}
	}
	// A ceiling above an upward lift, and a wall at the end of a horizontal one.
	w := liftWorld(t, formBig, "lift: 10 10 3 vertical -6",
		"          XXX", "", "", "", "", "", "", "  @", "########")
	for range 400 {
		w.tick(idle)
		check(w)
	}
	w = liftWorld(t, formSmall, "lift: 10 8 3 horizontal 6", "             X", "", "", "", "  @", "########")
	for range 400 {
		w.tick(idle)
		check(w)
	}
	// A lift that goes down through the floor leaves the player on it.
	w = liftWorld(t, formSmall, "lift: 10 8 3 vertical 4", "  @", "#########XXXXX", "")
	for range 400 {
		w.tick(idle)
		check(w)
	}
	if !slices.Contains([]int{11 * tileSize}, w.p.y) && w.p.y != w.here().lifts[0].y {
		t.Errorf("player at %d", w.p.y)
	}
}

// Enemies that move on solid ground stand on a lift over nothing too.
func TestOnLiftTop(t *testing.T) {
	w := mapWorld(t, formSmall, mapLevel(t, "lift: 10 8 5 vertical 0", "",
		"           F", "", "", "", "  @", "########"))
	l := &w.here().lifts[0]
	e := &w.here().enemies[0]
	if !w.onLiftTop(&e.body) {
		t.Fatal("the Skip is not on the lift")
	}
	above := e.body
	above.y--
	beside := e.body
	beside.x = l.x + l.w
	if w.onLiftTop(&above) || w.onLiftTop(&beside) {
		t.Error("on a lift without touching it")
	}
	hops := 0
	for range 20 {
		hops += count(w.tick(idle), evSkipHop)
	}
	if e := &w.here().enemies[0]; hops == 0 || e.y >= l.y {
		t.Errorf("%d hops, feet %d, lift %d", hops, e.y/unit, l.y/unit)
	}
	w.here().enemies[0] = w.newEnemy(spawn{kind: enemyTinker, at: point{12, 7}})
	w.here().enemies[0].clock = 1000 // No hop to another platform.
	for range 200 {
		w.tick(idle)
		if e := &w.here().enemies[0]; e.y != l.y {
			t.Fatalf("tick %d: the Tinker fell to %d", w.ticks, e.y/unit)
		}
	}
}
