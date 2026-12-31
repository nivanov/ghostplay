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

import "slices"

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

// This file makes the rounds of the endless mode. A round depends only on the seed and the depth.

const (
	genTries  = 20                      // Sub-seeds before the last round that passes the checks is used.
	genTicks  = 3 * 60 * ticksPerSecond // Game time that the bot has to win a round.
	maxBeasts = 10
)

// generator builds one round from its own random numbers.
type generator struct {
	rng   uint64
	r     *round
	caves []cave
}

// cave is a box of air.
type cave struct{ x, y, w, h int }

// generateRound returns the endless round with the depth, starting with 1. The bot has won it, unless all
// sub-seeds have failed.
func generateRound(seed uint64, depth int) *round {
	depth = max(1, depth)
	var last *round
	for sub := 0; sub < genTries || last == nil; sub++ {
		r := buildRound(seed, depth, sub)
		if r == nil {
			continue
		}
		if _, msg := r.check(); msg != "" {
			continue
		}
		last = r
		if isBeaten(r, subSeed(seed, depth, sub)) {
			break
		}
	}
	return last
}

// isBeaten lets the bot play the round with 3 lives.
func isBeaten(r *round, seed uint64) bool {
	w, b := newWorld(r, seed), newBot(seed)
	for range genTicks {
		if w.phase == phaseWon || w.phase == phaseLost {
			break
		}
		w.tick(b.next(w))
	}
	return w.phase == phaseWon
}

func subSeed(seed uint64, depth, sub int) uint64 {
	g := generator{rng: seed}
	g.rng = g.next() ^ uint64(depth)
	g.rng = g.next() ^ uint64(sub)
	return g.next()
}

func (g *generator) next() uint64 {
	g.rng += 0x9e3779b97f4a7c15
	z := g.rng
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// between returns a number from lo to hi.
func (g *generator) between(lo, hi int) int { return lo + int(g.next()%uint64(hi-lo+1)) }

// buildRound makes the map of one sub-seed, or returns nil if the creatures don't fit.
func buildRound(seed uint64, depth, sub int) *round {
	g := &generator{rng: subSeed(seed, depth, sub)}
	g.r = &round{
		number: depth, isEndless: true, region: 1 + (depth-1)/4%4, angerSecs: max(angerSecsMade-depth, 25),
	}
	g.name()
	for y := range roundH {
		for x := range roundW {
			g.r.cells[y][x] = cellEarth
			if x == 0 || y == 0 || x == roundW-1 || y == roundH-1 {
				g.r.cells[y][x] = cellRock
			}
		}
	}
	g.rocks()
	if !g.digCaves() || !g.placeCreatures(depth) {
		return nil
	}
	g.slabs()
	g.gas()
	g.gold()
	if !g.relic() {
		return nil
	}
	return g.r
}

// name gives the round a name from the words of its region.
func (g *generator) name() {
	first := [...][]string{
		{"Mossy", "Crooked", "Damp", "Tangled", "Old"},
		{"Rusted", "Ticking", "Brass", "Grinding", "Oiled"},
		{"Frozen", "Still", "Mirrored", "Pale", "Deep"},
		{"Smoldering", "Ashen", "Scorched", "Red", "Molten"},
	}[g.r.region-1]
	second := [...]string{"Hollows", "Burrows", "Galleries", "Pockets", "Warren", "Cellars", "Drifts", "Vaults"}
	g.r.name = first[g.between(0, len(first)-1)] + " " + second[g.between(0, len(second)-1)]
}

func (g *generator) at(p pos) cell { return g.r.cells[p.y][p.x] }

func (g *generator) set(p pos, c cell) { g.r.cells[p.y][p.x] = c }

func isInner(p pos) bool { return p.x > 0 && p.y > 0 && p.x < roundW-1 && p.y < roundH-1 }

// rocks places 3 to 6 pieces of 2 to 6 cells: bars and corners.
func (g *generator) rocks() {
	for range g.between(3, 6) {
		p := pos{g.between(3, roundW-4), g.between(3, roundH-4)}
		d := allDirs[g.between(0, 3)]
		n := g.between(2, 6)
		turn := g.between(1, n) // A corner, if it is before the end.
		for i := range n {
			if !isInner(p) {
				break
			}
			g.set(p, cellRock)
			if i == turn {
				if d == dirUp || d == dirDown {
					d = []dir{dirLeft, dirRight}[g.between(0, 1)]
				} else {
					d = []dir{dirUp, dirDown}[g.between(0, 1)]
				}
			}
			p = p.step(d)
		}
	}
}

// digCaves digs 4 to 7 caves, at least 2 cells apart, and puts the player into the first one. Of some
// places it takes the one that is farthest from the other caves, so that they spread over the round.
func (g *generator) digCaves() bool {
	want := g.between(4, 7)
	for len(g.caves) < want {
		var best cave
		bestGap := 0
		for range 40 {
			c := cave{w: g.between(3, 9), h: g.between(1, 2)}
			if g.between(0, 2) == 0 {
				c.w, c.h = c.h, c.w
			}
			c.x, c.y = g.between(1, roundW-1-c.w), g.between(1, roundH-1-c.h)
			gap := botFar
			for _, o := range g.caves {
				// The cells between the two, along the axis on which they are farther apart.
				dx := max(o.x-(c.x+c.w), c.x-(o.x+o.w))
				dy := max(o.y-(c.y+c.h), c.y-(o.y+o.h))
				gap = min(gap, max(dx, dy))
			}
			if gap >= 2 && min(gap, 8) > bestGap {
				best, bestGap = c, min(gap, 8)
			}
		}
		if bestGap == 0 {
			break
		}
		g.caves = append(g.caves, best)
		for y := best.y; y < best.y+best.h; y++ {
			for x := best.x; x < best.x+best.w; x++ {
				g.set(pos{x, y}, cellAir) // Also through rock.
			}
		}
	}
	if len(g.caves) < 4 {
		return false
	}
	c := g.caves[0]
	g.r.start = pos{c.x + (c.w-1)/2, c.y + c.h - 1}
	return true
}

// placeCreatures puts the creatures into the other caves in turn, at least 8 cells from the start.
func (g *generator) placeCreatures(depth int) bool {
	var free [][]pos
	for _, c := range g.caves[1:] {
		var cells []pos
		for y := c.y; y < c.y+c.h; y++ {
			for x := c.x; x < c.x+c.w; x++ {
				if p := (pos{x, y}); distance(p, g.r.start) >= 8 {
					cells = append(cells, p)
				}
			}
		}
		free = append(free, cells)
	}
	kinds := []kind{kindSnuffler, kindBurr}
	if depth >= 2 {
		kinds = append(kinds, kindWeaver)
	}
	if depth >= 4 {
		kinds = append(kinds, kindFilch)
	}
	want, filches, i := min(4+depth/2, maxBeasts), 0, g.between(0, len(free)-1)
	for misses := 0; len(g.r.creatures) < want; i++ {
		cells := &free[i%len(free)]
		if len(*cells) == 0 {
			if misses++; misses >= len(free) {
				return false
			}
			continue
		}
		misses = 0
		k := kinds[g.between(0, len(kinds)-1)]
		// A Snuffler and a Burr first: every round has the hunter.
		if n := len(g.r.creatures); n < 2 {
			k = kinds[n]
		}
		if k == kindFilch {
			if filches++; filches > 2 {
				k = kindBurr
			}
		}
		j := g.between(0, len(*cells)-1)
		g.r.creatures = append(g.r.creatures, creatureStart{at: (*cells)[j], kind: k})
		(*cells)[j] = (*cells)[len(*cells)-1]
		*cells = (*cells)[:len(*cells)-1]
	}
	return true
}

func (g *generator) hasCreature(p pos) bool {
	for _, c := range g.r.creatures {
		if c.at == p {
			return true
		}
	}
	return false
}

// slabs puts up to 3 slabs above caves, with 1 or 2 props that stand in the caves or in the earth.
func (g *generator) slabs() {
	want := g.between(0, 3)
	for range 60 {
		if want == 0 {
			return
		}
		c := g.caves[g.between(1, len(g.caves)-1)]
		width := g.between(3, 6)
		x, y := g.between(c.x-2, c.x+c.w-1), c.y-g.between(1, 2)
		if y < 1 || y+2 >= roundH || x < 1 || x+width >= roundW {
			continue
		}
		// The slab replaces earth or air and touches no other slab.
		isFree := true
		for i := -1; i <= width && isFree; i++ {
			for dy := -1; dy <= 1; dy++ {
				p := pos{x + i, y + dy}
				switch cl := g.at(p); {
				case cl == cellSlab || cl == cellProp:
					isFree = false
				case dy == 0 && i >= 0 && i < width:
					isFree = isFree && (cl == cellEarth || cl == cellAir) && !g.hasCreature(p) &&
						distance(p, g.r.start) >= 5
				}
			}
		}
		props := []pos{{x + g.between(0, width-1), y + 1}}
		if g.between(0, 1) == 0 {
			props = []pos{{x, y + 1}, {x + width - 1, y + 1}}
		}
		for _, p := range props {
			isFree = isFree && (g.at(p) == cellEarth || g.at(p) == cellAir) && !g.hasCreature(p) &&
				distance(p, g.r.start) >= 5
		}
		if !isFree {
			continue
		}
		for i := range width {
			g.set(pos{x + i, y}, cellSlab)
		}
		for _, p := range props {
			g.set(p, cellProp)
		}
		want--
	}
}

// gas lays up to 3 pockets of 3 to 8 cells, at least 5 cells from the start.
func (g *generator) gas() {
	for range g.between(0, 3) {
		for range 20 {
			p := pos{g.between(1, roundW-2), g.between(1, roundH-2)}
			var pocket []pos
			// A pocket doesn't touch another one.
			fits := func(p pos) bool {
				return isInner(p) && g.at(p) == cellEarth && distance(p, g.r.start) >= 5 &&
					!slices.ContainsFunc(allDirs[:], func(d dir) bool {
						return g.at(p.step(d)) == cellGas && !slices.Contains(pocket, p.step(d))
					})
			}
			if !fits(p) {
				continue
			}
			pocket = append(pocket, p)
			g.set(p, cellGas)
			want := g.between(3, 8)
			for range 60 {
				if len(pocket) == want {
					break
				}
				// Pockets are wider than they are high.
				d := []dir{dirLeft, dirRight, dirLeft, dirRight, dirUp, dirDown}[g.between(0, 5)]
				if q := pocket[g.between(0, len(pocket)-1)].step(d); fits(q) {
					g.set(q, cellGas)
					pocket = append(pocket, q)
				}
			}
			if len(pocket) >= 3 {
				break
			}
			for _, q := range pocket {
				g.set(q, cellEarth)
			}
		}
	}
}

// gold lays 3 to 6 trails through the earth, straight or with one corner.
func (g *generator) gold() {
	want := g.between(3, 6)
	for range 80 {
		if want == 0 {
			return
		}
		p := pos{g.between(1, roundW-2), g.between(1, roundH-2)}
		d := []dir{dirLeft, dirRight, dirDown}[g.between(0, 2)]
		n := g.between(3, 7)
		turn := g.between(2, 8)
		var trail []pos
		for i := range n {
			if !isInner(p) || g.at(p) != cellEarth {
				break
			}
			trail = append(trail, p)
			if i == turn {
				if d == dirDown {
					d = dirRight
				} else {
					d = dirDown
				}
			}
			p = p.step(d)
		}
		if len(trail) < 3 {
			continue
		}
		for _, q := range trail {
			g.set(q, cellGold)
		}
		want--
	}
}

// relic buries the relic in the earth that is the longest way from the start.
func (g *generator) relic() bool {
	var seen [roundH][roundW]bool
	seen[g.r.start.y][g.r.start.x] = true
	queue := []pos{g.r.start}
	far, found := pos{}, false
	for i := 0; i < len(queue); i++ {
		// The search is by distance, so the last earth cell is the farthest.
		if g.at(queue[i]) == cellEarth {
			far, found = queue[i], true
		}
		for _, d := range allDirs {
			q := queue[i].step(d)
			if c := g.at(q); (c.isOpen() || c.isDiggable()) && !seen[q.y][q.x] {
				seen[q.y][q.x] = true
				queue = append(queue, q)
			}
		}
	}
	if found {
		g.set(far, cellRelicEarth)
	}
	return found
}
