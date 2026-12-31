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
	"flag"
	"slices"
	"testing"
	"time"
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

// This file checks the endless rounds and the bot, and reports how often the bot wins.

var report = flag.Bool("report", false, "print how often the bot wins in the endless mode, and its times")

// endlessSeeds returns the seeds for the checks: 3 in short mode.
func endlessSeeds() int {
	if testing.Short() {
		return 3
	}
	return 20
}

func TestEndless(t *testing.T) {
	for seed := range uint64(endlessSeeds()) {
		for depth := 1; depth <= 30; depth++ {
			// The checks don't need the trial of the bot: it only picks the sub-seed.
			var r *round
			for sub := 0; r == nil && sub < genTries; sub++ {
				r = buildRound(seed, depth, sub)
				if r != nil {
					if _, msg := r.check(); msg != "" {
						r = nil
					}
				}
			}
			if r == nil {
				t.Fatalf("seed %d depth %d: no round", seed, depth)
			}
			checkEndless(t, seed, depth, r)
		}
	}
}

func checkEndless(t *testing.T, seed uint64, depth int, r *round) {
	t.Helper()
	fail := func(format string, args ...any) {
		t.Helper()
		t.Fatalf("seed %d depth %d: "+format, append([]any{seed, depth}, args...)...)
	}
	if _, msg := r.check(); msg != "" {
		fail("%s", msg)
	}
	if want := min(4+depth/2, maxBeasts); len(r.creatures) != want {
		fail("%d creatures, want %d", len(r.creatures), want)
	}
	filches := 0
	for _, c := range r.creatures {
		if distance(c.at, r.start) < 8 {
			fail("a creature %d cells from the start", distance(c.at, r.start))
		}
		if c.kind == kindFilch {
			filches++
		}
		if c.kind == kindWeaver && depth < 2 || c.kind == kindFilch && depth < 4 {
			fail("kind %d is too early", c.kind)
		}
	}
	if filches > 2 {
		fail("%d Filches", filches)
	}
	for y := range roundH {
		for x := range roundW {
			if c := r.cells[y][x]; (c == cellGas || c == cellSlab) && distance(pos{x, y}, r.start) < 5 {
				fail("gas or slab near the start")
			}
		}
	}
	pockets := areas(r, func(c cell) bool { return c == cellGas })
	if len(pockets) > 3 {
		fail("%d gas pockets", len(pockets))
	}
	for _, a := range pockets {
		if a.size < 3 || a.size > 8 {
			fail("a gas pocket of %d cells", a.size)
		}
	}
	if len(findSlabs(&r.cells)) > 3 {
		fail("more than 3 slabs")
	}
	if r.angerSecs != max(45-depth, 25) || r.region < 1 || r.region > 4 || !r.isEndless || r.number != depth {
		fail("bad header: %+v", *r)
	}
}

func TestEndlessIsStable(t *testing.T) {
	for seed := range uint64(endlessSeeds()) {
		depth := 1 + int(seed*7)%30
		a, b := generateRound(seed, depth), generateRound(seed, depth)
		if a.name != b.name || a.cells != b.cells || a.start != b.start || !slices.Equal(a.creatures, b.creatures) {
			t.Fatalf("seed %d depth %d: two different rounds", seed, depth)
		}
		checkEndless(t, seed, depth, a)
	}
}

// TestBotIsStable also checks that the bot leaves the world as it is.
func TestBotIsStable(t *testing.T) {
	r := generateRound(1, 9)
	a, _ := playBot(r, 3, 600)
	b, _ := playBot(r, 3, 600)
	if !slices.Equal(a.actions, b.actions) {
		t.Fatal("the same seed gives other actions")
	}
}

func TestBotReport(t *testing.T) {
	if !*report {
		t.Skip("no -report flag")
	}
	const seeds = 24
	var calls []time.Duration
	var gens []time.Duration
	var sum [3]int
	t.Log("depth | first sub-seed | final round | mean s of game | mean s to generate | max")
	for depth := 1; depth <= 30; depth++ {
		first, final, ticks := 0, 0, 0
		var genSum, genMax time.Duration
		for seed := range uint64(seeds) {
			seed += 100
			if r := buildRound(seed, depth, 0); r != nil {
				if _, msg := r.check(); msg == "" && isBeaten(r, subSeed(seed, depth, 0)) {
					first++
				}
			}
			start := time.Now()
			r := generateRound(seed, depth)
			d := time.Since(start)
			genSum, genMax = genSum+d, max(genMax, d)
			gens = append(gens, d)

			// The play is with other random moves than in the trial.
			w, b := newWorld(r, seed*31+uint64(depth)), newBot(seed)
			for range genTicks {
				if w.phase == phaseWon || w.phase == phaseLost {
					break
				}
				start := time.Now()
				a := b.next(w)
				calls = append(calls, time.Since(start))
				w.tick(a)
				ticks++
			}
			if w.phase == phaseWon {
				final++
			}
		}
		sum[0], sum[1], sum[2] = sum[0]+first, sum[1]+final, sum[2]+seeds
		t.Logf("%5d | %8d/%d | %7d/%d | %6.0f | %8.3f | %6.3f", depth, first, seeds, final, seeds,
			float64(ticks)/seeds/ticksPerSecond, (genSum / seeds).Seconds(), genMax.Seconds())
	}
	t.Logf("all: first sub-seed %d/%d, final %d/%d", sum[0], sum[2], sum[1], sum[2])
	for _, s := range []struct {
		name string
		d    []time.Duration
	}{{"bot call", calls}, {"generate", gens}} {
		slices.Sort(s.d)
		var total time.Duration
		for _, d := range s.d {
			total += d
		}
		n := len(s.d)
		t.Logf("%s: mean %v, median %v, 99%% %v, 99.9%% %v, max %v", s.name, total/time.Duration(n), s.d[n/2],
			s.d[n*99/100], s.d[n*999/1000], s.d[n-1])
	}
}

// Caves are 1 or 2 cells wide and 3 to 9 long, in both directions.
func TestCaveSizes(t *testing.T) {
	longest := [2]int{}
	for seed := range uint64(200) {
		g := &generator{rng: seed, r: &round{}}
		g.digCaves()
		for _, c := range g.caves {
			long, side, i := c.w, c.h, 0
			if c.h > 2 {
				long, side, i = c.h, c.w, 1
			}
			if long < 3 || long > 9 || side < 1 || side > 2 {
				t.Fatalf("seed %d: cave %+v", seed, c)
			}
			longest[i] = max(longest[i], long)
		}
	}
	if longest != [2]int{9, 9} {
		t.Errorf("longest caves %v", longest)
	}
}
