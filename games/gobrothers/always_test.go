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
	"fmt"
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

// randomActions holds keys for a while, mostly to the right.
func randomActions(seed uint64, n int) []action {
	r := rand.New(rand.NewPCG(seed, 1))
	all := make([]action, 0, n)
	var in action
	for len(all) < n {
		in = action{dir: []int{1, 1, 1, 1, 0, -1}[r.IntN(6)], jump: r.IntN(2) == 0,
			run: r.IntN(2) == 0, duck: r.IntN(12) == 0, climb: r.IntN(12) == 0}
		for range r.IntN(30) + 1 {
			all = append(all, in)
		}
	}
	return all[:n]
}

// checkWorld reports what must never be true after a tick.
func checkWorld(t *testing.T, w *world) {
	t.Helper()
	a, p := w.here(), &w.p
	if w.status == statusDead || w.status == statusDying {
		return
	}
	if w.status != statusRope && w.status != statusCount && w.status != statusFlue && w.warp == 0 && a.solidIn(p.x, p.y, p.w, p.h) {
		t.Fatalf("tick %d: player inside of a tile at %d,%d", w.ticks, p.x/unit, p.y/unit)
	}
	width := a.def.width * tileSize
	if p.x < 0 || p.x+p.w > width || p.y-p.h > rows*tileSize || p.y < -8*tileSize || w.scroll < 0 || w.scroll > w.maxScroll() {
		t.Fatalf("tick %d: out of limits: player %d,%d scroll %d", w.ticks, p.x/unit, p.y/unit, w.scroll/unit)
	}
	for _, e := range a.enemies {
		walker := e.info().walks && (e.alive())
		if walker && (a.solidIn(e.x, e.y, e.w, e.h) || e.x < 0 || e.x+e.w > width) {
			t.Fatalf("tick %d: %s inside of a tile at %d,%d", w.ticks, e.info().name, e.x/unit, e.y/unit)
		}
	}
	for _, it := range a.items {
		if it.emerge == 0 && it.kind != itemTinder && a.solidIn(it.x, it.y, it.w, it.h) {
			t.Fatalf("tick %d: item inside of a tile", w.ticks)
		}
	}
	if w.sparks() > maxSparks {
		t.Fatalf("tick %d: %d sparks", w.ticks, w.sparks())
	}
}

func TestAlwaysTrue(t *testing.T) {
	seeds := 50
	if testing.Short() {
		seeds = 5
	}
	entries, err := levelFiles.ReadDir("levels")
	if err != nil {
		t.Fatal(err)
	}
	levels := []*level{waysLevel(t)}
	for _, entry := range entries {
		lv, err := loadLevel(strings.TrimSuffix(entry.Name(), ".txt"))
		if err != nil {
			t.Fatal(err)
		}
		levels = append(levels, lv)
	}
	for _, lv := range levels {
		t.Run(lv.id, func(t *testing.T) { randomPlay(t, lv, seeds) })
	}
}

// randomPlay plays a level from random places with random keys and checks what
// must never be true. It is played twice with the same result.
func randomPlay(t *testing.T, lv *level, seeds int) {
	t.Helper()
	for seed := range uint64(seeds) {
		p := newPlayerState()
		p.form = form(seed % 3)
		a := newWorld(lv, seed, p, 1+int(seed%2))
		b := newWorld(lv, seed, p, 1+int(seed%2))
		// Random places, so that the whole level is played.
		a.p.x = int(seed) * (lv.areas[0].width - 8) / seeds * tileSize
		a.p.y = 0
		a.p.onGround = false
		a.setScroll(a.p.x - arrivalLead)
		b.p, b.scroll = a.p, a.scroll
		for _, in := range randomActions(seed, 1500) {
			ea, eb := a.tick(in), b.tick(in)
			checkWorld(t, a)
			if a.p != b.p || a.ps != b.ps || !slices.Equal(ea, eb) {
				t.Fatalf("seed %d tick %d: the same seed gives another result", seed, a.ticks)
			}
		}
	}
}

// The water and castle maps that are not among the levels yet.
func TestAlwaysTrueInWaterAndCastles(t *testing.T) {
	seeds := 50
	if testing.Short() {
		seeds = 5
	}
	t.Run("water", func(t *testing.T) {
		lv := testLevel(t, "kind: water\ncurrent: 30 4",
			"",
			"   P          BBBB      ?       XX",
			"  @     j          c      XXXX       d",
			"##########  ##########XXX     ####    ######")
		randomPlay(t, lv, seeds)
	})
	for _, world := range []int{1, 3, 6, 8} {
		t.Run(fmt.Sprintf("castle %d", world), func(t *testing.T) {
			header := fmt.Sprintf("kind: castle\nworld: %d\nbridge: 60 10 14\nwater: 40 48 6\nloop: 16 32 at 20 right 1 ways 3-6 7-9", world)
			lv := testLevel(t, header,
				"                      ======          ===",
				"",
				"",
				"                  ==========",
				"                                                               !",
				"",
				"  @      P                                              G             !",
				"########################################################"+"####==============##########",
				"############################################################^^^^^^^^^^^^^^##########")
			randomPlay(t, lv, seeds)
		})
	}
}

// allKindsMap has each kind of enemy, on a floor with platforms, flues, bronze,
// water and a lying flue. Each thing is put at a column.
func allKindsMap() []string {
	const width = 90
	lines := make([][]byte, 11)
	for i := range lines {
		lines[i] = []byte(strings.Repeat(" ", width))
	}
	put := func(row, col int, s string) { copy(lines[row-2][col:], s) }
	put(2, 8, "M")
	put(2, 70, "W")
	put(6, 20, "R")
	put(6, 40, "BBBBB")
	put(7, 58, "w")
	put(8, 38, "t      t")
	put(9, 36, "=====   =====")
	put(9, 12, "j     d        D")
	put(9, 73, "k")
	put(8, 66, "e")
	put(9, 66, "[]")
	put(10, 66, "()")
	put(11, 2, "@    c  f r F a")
	put(11, 31, "u")
	put(11, 45, "k            G")
	put(10, 26, "e")
	put(11, 26, "[]")
	put(11, 75, "c c")
	put(12, 0, strings.Repeat("#", 49)+"^^^"+strings.Repeat("#", 38))
	all := make([]string, len(lines))
	for i, l := range lines {
		all[i] = string(l)
	}
	return all
}

func TestAlwaysTrueAllKinds(t *testing.T) {
	seeds := 50
	if testing.Short() {
		seeds = 5
	}
	lv := testLevel(t, "water: 8 30 2\nlying: 84 10 3", allKindsMap()...)
	seen := map[enemyKind]bool{}
	for seed := range uint64(seeds) {
		p := newPlayerState()
		p.form = form(seed % 3)
		a := newWorld(lv, seed, p, 1+int(seed%2))
		a.p.x = int(seed%10) * 7 * tileSize
		a.p.y, a.p.onGround = 0, false
		a.setScroll(a.p.x - arrivalLead)
		b := a.clone()
		for _, in := range randomActions(seed, 3000) {
			// Small players die early: they are kept alive for a while.
			if seed%2 == 0 && a.ticks < 2400 {
				a.p.safe, b.p.safe = 2, 2
			}
			ea, eb := a.tick(in), b.tick(in)
			checkWorld(t, a)
			if a.p != b.p || a.ps != b.ps || !slices.Equal(ea, eb) ||
				!slices.Equal(a.here().enemies, b.here().enemies) || !slices.Equal(a.here().shots, b.here().shots) {
				t.Fatalf("seed %d tick %d: the clone gives another result", seed, a.ticks)
			}
			for _, e := range a.here().enemies {
				if e.state != stateAsleep {
					seen[e.kind] = true
				}
			}
		}
	}
	for kind := range enemyKindCount {
		if !seen[kind] && kind != enemyRolySlate {
			t.Errorf("%s was never awake", enemyInfos[kind].name)
		}
	}
}
