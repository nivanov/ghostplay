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
	"testing"
)

/*
   ______________              ___________________
/*
   __  ____/__  /________________  /___  __ \__  /_____ _____  __
   _  / __ __  __ \  __ \_  ___/  __/_  /_/ /_  /_  __ `/_  / / /
   / /_/ / _  / / / /_/ /(__  )/ /_ _  ____/_  / / /_/ /_  /_/ /
   \____/  /_/ /_/\____//____/ \__/ /_/     /_/  \__,_/ _\__, /
                                                        /____/

                    2D ASCII GAME ENGINE FOR GO
                     (C) 2027 Rowan Games, Inc.
                        All rights reserved.
*/

// This file checks that each of the made rounds has what its row in the table of the spec asks for.

// roundRows is the table: the creatures of each round as Snufflers, Burrs, Weavers and Filches.
var roundRows = [numRounds][4]int{
	{3, 0, 0, 0}, {4, 0, 0, 0}, {3, 1, 0, 0}, {4, 0, 0, 0}, {3, 1, 0, 0}, {3, 2, 0, 0},
	{3, 1, 0, 0}, {4, 1, 0, 0}, {3, 3, 1, 0}, {3, 2, 1, 0}, {3, 3, 1, 0}, {2, 2, 3, 0},
	{3, 2, 0, 1}, {2, 4, 0, 1}, {3, 3, 0, 1}, {2, 3, 0, 1}, {3, 3, 1, 1}, {2, 2, 2, 2},
	{3, 2, 1, 1}, {2, 3, 1, 1}, {2, 4, 1, 1}, {0, 8, 0, 0}, {3, 4, 1, 1}, {3, 3, 2, 2},
}

// littleEarth are the rounds that don't have 55 to 75% earth: round 1 as the spec draws it, the rock corridors
// of round 16 and the round with almost no earth, 20.
var littleEarth = map[int]bool{1: true, 16: true, 20: true}

// areas returns the sizes and widths of the connected areas of the cells for which is returns true.
func areas(r *round, is func(cell) bool) (result []struct {
	size, width int
	isInner     bool
}) {
	var seen [roundH][roundW]bool
	for y := range roundH {
		for x := range roundW {
			if seen[y][x] || !is(r.cells[y][x]) {
				continue
			}
			seen[y][x] = true
			queue := []pos{{x, y}}
			lo, hi, isInner := x, x, true
			for i := 0; i < len(queue); i++ {
				p := queue[i]
				lo, hi = min(lo, p.x), max(hi, p.x)
				isInner = isInner && p.x > 0 && p.y > 0 && p.x < roundW-1 && p.y < roundH-1
				for _, d := range allDirs {
					q := p.step(d)
					if q.x >= 0 && q.y >= 0 && q.x < roundW && q.y < roundH && !seen[q.y][q.x] && is(r.cells[q.y][q.x]) {
						seen[q.y][q.x] = true
						queue = append(queue, q)
					}
				}
			}
			result = append(result, struct {
				size, width int
				isInner     bool
			}{len(queue), hi - lo + 1, isInner})
		}
	}
	return result
}

func countCells(r *round, cells ...cell) int {
	n := 0
	for y := range roundH {
		for x := range roundW {
			for _, c := range cells {
				if r.cells[y][x] == c {
					n++
				}
			}
		}
	}
	return n
}

func TestMadeRounds(t *testing.T) {
	rounds, err := loadRounds()
	if err != nil {
		t.Fatal(err)
	}
	if len(rounds) != numRounds {
		t.Fatalf("%d rounds", len(rounds))
	}
	names := map[string]bool{}
	for i, r := range rounds {
		n := i + 1
		if r.number != n || r.region != i/6+1 || names[r.name] {
			t.Errorf("round %d: number %d, region %d, name %q", n, r.number, r.region, r.name)
		}
		names[r.name] = true

		var kinds [4]int
		for _, c := range r.creatures {
			kinds[c.kind]++
		}
		if kinds != roundRows[i] {
			t.Errorf("round %d: creatures %v, want %v", n, kinds, roundRows[i])
		}
		inner := (roundW - 2) * (roundH - 2)
		share := 100 * countCells(r, cellEarth, cellGold, cellRelicEarth) / inner
		if !littleEarth[n] && (share < 55 || share > 75) {
			t.Errorf("round %d: %d%% earth", n, share)
		}
		gas := areas(r, func(c cell) bool { return c == cellGas })
		slabs := findSlabs(&r.cells)
		if (n < 7 && len(gas) > 0) || (n < 4 && len(slabs) > 0) {
			t.Errorf("round %d: gas or a slab too early", n)
		}

		isRight := true
		switch n {
		case 2:
			isRight = countCells(r, cellGold) >= 30
		case 4, 6:
			isRight = len(slabs) >= 1
		case 5:
			// A ring is a way around an island that doesn't reach the border.
			isRight = false
			for _, a := range areas(r, func(c cell) bool { return !c.isOpen() }) {
				isRight = isRight || a.isInner && a.size >= 20
			}
		case 7:
			isRight = len(gas) >= 1
		case 8:
			isRight = false
			for _, s := range slabs {
				for _, p := range s.props {
					for _, d := range allDirs {
						isRight = isRight || r.cells[p.step(d).y][p.step(d).x] == cellGas
					}
				}
			}
		case 10:
			long := 0
			for x := range roundW {
				run := 0
				for y := range roundH {
					if run++; !r.cells[y][x].isOpen() {
						run = 0
					}
					long = max(long, run)
				}
			}
			isRight = long >= 12
		case 11:
			isRight = len(gas) == 3
		case 15:
			isRight = len(slabs) == 2 && len(slabs[0].props) == 1 && len(slabs[1].props) == 1 &&
				abs(slabs[0].props[0].x-slabs[1].props[0].x) <= 2 && slabs[0].props[0].y == slabs[1].props[0].y
		case 16:
			isRight = share < 25 && countCells(r, cellRock) > inner/2
		case 17:
			isRight = false
			for _, a := range gas {
				isRight = isRight || a.width >= 20
			}
		case 20:
			isRight = share < 15
		case 21:
			isRight = len(slabs) == 4
		case 23:
			isRight = countCells(r, cellGas) >= 150
		}
		if !isRight {
			t.Errorf("round %d: %q doesn't have what its row asks for", n, r.name)
		}
	}
}

// Nothing may happen to a player who looks around for the first 3 seconds.
func TestMadeRoundsStartSafe(t *testing.T) {
	rounds, err := loadRounds()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rounds {
		for seed := range uint64(20) {
			w := newWorld(r, seed)
			for tick := range 3 * ticksPerSecond {
				w.tick(action{})
				if w.phase != phasePlays || w.creaturesLeft() != len(r.creatures) {
					t.Fatalf("round %d, seed %d: something dies in tick %d", r.number, seed, tick)
				}
			}
		}
	}
}
