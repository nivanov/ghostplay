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
	if w.status != statusRope && w.status != statusCount && a.solidIn(p.x, p.y, p.w, p.h) {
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
	for _, entry := range entries {
		id := strings.TrimSuffix(entry.Name(), ".txt")
		lv, err := loadLevel(id)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(id, func(t *testing.T) {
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
		})
	}
}
