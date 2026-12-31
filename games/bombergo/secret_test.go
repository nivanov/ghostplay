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

func TestSecretOfStage(t *testing.T) {
	want := []secret{secretMask, secretFounder, secretConsole, secretSoda, secretWrecker, secretTarget,
		secretMask, secretTarget} // For stage%8 from 1 to 7 and 0.
	for stage := 1; stage <= 50; stage++ {
		if got := secretOf(stage); got != want[(stage-1)%8] {
			t.Errorf("stage %d has item %d, want %d", stage, got, want[(stage-1)%8])
		}
	}
	names := []string{"Target", "Mask", "Founder", "Console", "Soda", "Wrecker"}
	for i, points := range []int{10_000, 20_000, 10_000_000, 500_000, 30_000, 20_000_000} {
		if secretNames[i] != names[i] || secretPoints[i] != points {
			t.Errorf("item %d is %s with %d points", i, secretNames[i], secretPoints[i])
		}
	}
}

// secretStages has a stage for each item.
var secretStages = [numSecrets]int{secretTarget: 8, secretMask: 1, secretFounder: 2, secretConsole: 3,
	secretSoda: 4, secretWrecker: 5}

// secretWorld has an open exit next to the player, and an enemy that waits for a long time.
func secretWorld(t *testing.T, s secret) *world {
	t.Helper()
	w := testWorld(t, classicRules, secretStages[s], "", " @e")
	putEnemy(w, typePuff, 29, 11).wait = 1_000_000
	return w
}

// secretAppears runs a tick without a move, and reports whether the item appears.
func secretAppears(w *world) bool { return len(eventsOf(w.tick(move{}), evSecret)) > 0 }

func TestSecretConditions(t *testing.T) {
	allDead := func(w *world) { w.enemies = [maxEnemies]enemy{} }
	// corners lets the player visit all 4 corners on the outer ring.
	corners := func(w *world, between ...place) {
		for _, p := range []place{placeAt(1, 1), placeAt(29, 1), placeAt(29, 11)} {
			w.player.place = p
			w.tick(move{})
		}
		for _, p := range between {
			w.player.place = p
			w.tick(move{})
		}
		w.player.place = placeAt(1, 11)
	}
	atExit := func(w *world) {
		w.player.place = placeAt(2, 1)
	}
	// soda visits the exit, and walks against the wall.
	soda := func(w *world, n int) {
		atExit(w)
		w.tick(move{})
		w.player.place = placeAt(1, 1)
		ticks(w, n, move{dir: dirLeft})
	}
	wrecker := func(w *world, bricks, hits int) {
		allDead(w)
		w.secret.bricks, w.secret.exitHits = bricks, hits
	}
	for _, tc := range []struct {
		name string
		item secret
		do   func(*world)
		move move
		want bool
	}{
		{"Target at the exit", secretTarget, atExit, move{}, true},
		{"Target after a kill", secretTarget, func(w *world) { w.secret.kills = 1; atExit(w) }, move{}, false},
		{"Target elsewhere", secretTarget, func(*world) {}, move{}, false},
		{"Mask", secretMask, func(w *world) { allDead(w); corners(w) }, move{}, true},
		{"Mask with enemies", secretMask, func(w *world) { corners(w) }, move{}, false},
		{"Mask through the middle", secretMask, func(w *world) { allDead(w); corners(w, placeAt(3, 3)) }, move{}, false},
		{"Mask along the ring", secretMask, func(w *world) { allDead(w); corners(w, placeAt(1, 5)) }, move{}, true},
		{"Founder", secretFounder, allDead, move{}, true},
		{"Founder with enemies", secretFounder, func(*world) {}, move{}, false},
		{"Founder after a brick", secretFounder, func(w *world) { allDead(w); w.secret.bricks = 1 }, move{}, false},
		{"Console", secretConsole, func(w *world) { w.secret.bombs = 248 }, move{}, true},
		{"Console one short", secretConsole, func(w *world) { w.secret.bombs = 247 }, move{}, false},
		{"Soda", secretSoda, func(w *world) { soda(w, 991) }, move{dir: dirLeft}, true},
		{"Soda one short", secretSoda, func(w *world) { soda(w, 990) }, move{dir: dirLeft}, false},
		{"Soda after a stop", secretSoda, func(w *world) { soda(w, 991); w.tick(move{}) }, move{dir: dirLeft}, false},
		{"Soda without the exit", secretSoda, func(w *world) { ticks(w, 1000, move{dir: dirLeft}) },
			move{dir: dirLeft}, false},
		{"Wrecker", secretWrecker, func(w *world) { wrecker(w, 60, 3) }, move{}, true},
		{"Wrecker with a brick left", secretWrecker, func(w *world) { wrecker(w, 59, 3) }, move{}, false},
		{"Wrecker with 2 hits", secretWrecker, func(w *world) { wrecker(w, 60, 2) }, move{}, false},
		{"Wrecker with 4 hits", secretWrecker, func(w *world) { wrecker(w, 60, 4) }, move{}, false},
		{"Wrecker after a kill", secretWrecker, func(w *world) { wrecker(w, 60, 3); w.secret.kills = 1 }, move{}, false},
	} {
		w := secretWorld(t, tc.item)
		tc.do(w)
		events := w.tick(tc.move)
		if got := len(eventsOf(events, evSecret)) > 0; got != tc.want {
			t.Errorf("%s: appears %v", tc.name, got)
		}
	}
}

func TestSecretCounts(t *testing.T) {
	// Bombs that go off by the fuse or by another bomb count, those of the Detonator don't.
	w := testWorld(t, classicRules, 3, "", " oo")
	w.player.place = placeAt(1, 11)
	w.bombs[0].fuse = 1
	ticks(w, 12, move{})
	if w.secret.bombs != 2 {
		t.Errorf("%d bombs counted, want 2", w.secret.bombs)
	}
	w.powers.Detonator = true
	w.addBomb(w.cell(5, 1), fuseTicks, false)
	w.tick(move{detonate: true})
	if w.secret.bombs != 2 {
		t.Errorf("%d bombs counted after the key, want 2", w.secret.bombs)
	}

	// A kill resets the corners.
	w.secret.corners = [4]bool{true, true, true, true}
	w.killEnemy(putEnemy(w, typePuff, 9, 9), 0)
	if w.secret.corners != [4]bool{} || w.secret.kills != 1 {
		t.Errorf("secret state %+v after a kill", w.secret)
	}
}

// The item stays for 512 ticks, is taken by going there, and appears once.
func TestSecretItem(t *testing.T) {
	appear := func() *world {
		w := secretWorld(t, secretFounder)
		w.enemies = [maxEnemies]enemy{}
		if !secretAppears(w) {
			t.Fatal("no item")
		}
		if i := w.secret.cell; w.tiles[i] != tileFloor {
			t.Fatalf("the item is on tile %d", w.tiles[i])
		}
		w.player.place = placeAt(1, 1)
		if w.secret.cell == w.cell(1, 1) {
			w.player.place = placeAt(3, 1)
		}
		return w
	}

	w := appear()
	n := ticksUntil(t, w, evSecretGone, 600)
	if n != 512 {
		t.Errorf("the item is gone in tick %d, want 512", n)
	}
	if events := ticks(w, 100, move{}); len(eventsOf(events, evSecret)) != 0 {
		t.Error("the item appears twice")
	}

	w = appear()
	ticks(w, 500, move{})
	x, y := w.xy(w.secret.cell)
	w.player.place = placeAt(x, y)
	e := wantEvent(t, w.tick(move{}), evSecretTaken)
	if e.n != 10_000_000 || w.points != 10_000_000 {
		t.Errorf("%d points, event %+v", w.points, e)
	}
	if events := ticks(w, 100, move{}); len(eventsOf(events, evSecret))+len(eventsOf(events, evSecretTaken)) != 0 {
		t.Error("the item comes back")
	}
}
