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

import "testing"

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

// playerUnits returns the position of the player in units.
func playerUnits(w *world) (int, int) { return 16*w.player.x + w.player.u, 16*w.player.y + w.player.v }

func TestPlayerSpeed(t *testing.T) {
	for _, tc := range []struct {
		hasSpeed bool
		units    int
	}{{false, 45}, {true, 60}} {
		w := testWorld(t, classicRules, 1)
		w.powers.Speed = tc.hasSpeed
		ticks(w, 60, move{dir: dirRight})
		if x, _ := playerUnits(w); x-24 != tc.units {
			t.Errorf("speed %v: %d units per second, want %d", tc.hasSpeed, x-24, tc.units)
		}
	}
}

// A turn works from both sides of the center, and the player goes to the center line at the same time.
func TestPlayerCorners(t *testing.T) {
	for name, tc := range map[string]struct {
		from place
		dir  direction
		want place
	}{
		"down from the left":   {place{3, 1, 5, 8}, dirDown, place{3, 1, 6, 9}},
		"down from the right":  {place{3, 1, 12, 8}, dirDown, place{3, 1, 11, 9}},
		"up from the left":     {place{3, 3, 2, 8}, dirUp, place{3, 3, 3, 7}},
		"up from the right":    {place{3, 3, 15, 8}, dirUp, place{3, 3, 14, 7}},
		"right from above":     {place{1, 3, 8, 3}, dirRight, place{1, 3, 9, 4}},
		"right from below":     {place{1, 3, 8, 13}, dirRight, place{1, 3, 9, 12}},
		"left from above":      {place{3, 3, 8, 0}, dirLeft, place{3, 3, 7, 1}},
		"left from below":      {place{3, 3, 8, 10}, dirLeft, place{3, 3, 7, 9}},
		"blocked by a pillar":  {place{2, 1, 12, 8}, dirDown, place{2, 1, 12, 8}},
		"blocked by the wall":  {place{1, 1, 8, 8}, dirLeft, place{1, 1, 8, 8}},
		"on to the center":     {place{1, 1, 12, 8}, dirLeft, place{1, 1, 11, 8}},
		"over to the next one": {place{1, 1, 15, 8}, dirRight, place{2, 1, 0, 8}},
	} {
		w := testWorld(t, classicRules, 1)
		w.player.place, w.n = tc.from, 1
		w.tick(move{dir: tc.dir})
		if w.player.place != tc.want {
			t.Errorf("%s: at %+v, want %+v", name, w.player.place, tc.want)
		}
	}
}

func TestPlayerTiles(t *testing.T) {
	for _, tc := range []struct {
		name string
		tile string
		pass func(power) bool // Whether the player gets in with a power-up.
	}{
		{"floor", ".", func(power) bool { return true }},
		{"solid", "#", func(power) bool { return false }},
		{"brick", "b", func(p power) bool { return p == powerWallPass }},
		{"exit brick", "E", func(p power) bool { return p == powerWallPass }},
		{"power brick", "P", func(p power) bool { return p == powerWallPass }},
		{"bomb", "o", func(p power) bool { return p == powerBombPass }},
		{"exit", "e", func(power) bool { return true }},
		{"power-up", "p", func(power) bool { return true }},
	} {
		for p := powerNone; p <= powerMystery; p++ {
			w := testWorld(t, classicRules, 1, "", " @"+tc.tile)
			w.powers.add(p)
			w.n = 1
			w.tick(move{dir: dirRight})
			if got := w.player.u != 8; got != tc.pass(p) {
				t.Errorf("%s with %q: moved %v, want %v", tc.name, p, got, tc.pass(p))
			}
		}
	}
}

func TestPlayerLeavesBomb(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	wantEvent(t, w.tick(move{bomb: true}), evBomb)
	// Halfway out, the player can still go back to the center.
	w.n = 1
	ticks(w, 3, move{dir: dirRight})
	w.n = 5
	ticks(w, 3, move{dir: dirLeft})
	if w.player.place != placeAt(1, 1) {
		t.Fatalf("at %+v, want the center of the bomb", w.player.place)
	}
	ticks(w, 30, move{dir: dirRight})
	ticks(w, 60, move{dir: dirLeft})
	if w.player.place != placeAt(2, 1) {
		t.Errorf("at %+v, want the center next to the bomb", w.player.place)
	}
}

func TestPlayerPlacesBombs(t *testing.T) {
	for _, row := range []string{" e", " p"} {
		w := testWorld(t, classicRules, 1, "", row)
		w.player.u = 10 // At the center, the power-up is taken first.
		if events := w.tick(move{bomb: true}); len(eventsOf(events, evBomb)) != 0 {
			t.Errorf("a bomb on %q", row)
		}
	}
	for _, num := range []int{1, 3, 10} {
		w := testWorld(t, classicRules, 1)
		w.powers.Bombs, w.powers.Speed, w.powers.Detonator = num, true, true
		placed := 0
		for range 12 {
			placed += len(eventsOf(w.tick(move{bomb: true}), evBomb))
			placed += len(eventsOf(w.tick(move{bomb: true}), evBomb)) // Not two on one tile.
			ticks(w, 16, move{dir: dirRight})
		}
		if placed != num || w.bombsLeft() != 0 {
			t.Errorf("%d bombs placed, want %d", placed, num)
		}
	}
}

func TestPlayerDeath(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	putEnemy(w, typePuff, 1, 1).stun = 1000
	events := w.tick(move{})
	wantEvent(t, events, evPlayerDied)
	n := 1
	for ; w.state == statePlaying && n < 200; n++ {
		events = w.tick(move{dir: dirRight, bomb: true})
		if len(events) != 0 {
			t.Fatalf("a dead player does something: %v", events)
		}
	}
	// The tick of the death can count as one of the 128.
	if w.state != stateDied || n < 128 || n > 129 || w.player.place != placeAt(1, 1) {
		t.Errorf("state %d after %d ticks at %+v", w.state, n, w.player.place)
	}
}

// The world goes on while the player dies.
func TestPlayerDeathWorldGoesOn(t *testing.T) {
	w := testWorld(t, classicRules, 1, "", " @", "", "", "", " o")
	putEnemy(w, typePuff, 1, 1).stun = 1
	w.bombs[0].fuse = 20
	wantEvent(t, ticks(w, 40, move{}), evExplosion)
}

func TestPlayerTakesPower(t *testing.T) {
	w := testWorld(t, classicRules, 4, "", " @p") // Stage 4 has Speed.
	w.powers.Speed = false
	var events []event
	for w.player.place != placeAt(2, 1) {
		if len(eventsOf(events, evPowerTaken)) != 0 || w.n > 100 {
			t.Fatalf("taken before the center, at %+v", w.player.place)
		}
		events = w.tick(move{dir: dirRight})
	}
	e := wantEvent(t, events, evPowerTaken)
	if e.n != int(powerSpeed) || !w.powers.Speed || w.points != 1000 || w.tiles[w.cell(2, 1)] != tileFloor {
		t.Errorf("event %+v, %d points, powers %+v", e, w.points, w.powers)
	}
}

func TestPlayerGivesUp(t *testing.T) {
	w := testWorld(t, classicRules, 1)
	w.powers.Mystery = 100
	wantEvent(t, w.giveUp(), evPlayerDied)
	ticks(w, 130, move{})
	if w.state != stateDied {
		t.Errorf("state %d", w.state)
	}
}
