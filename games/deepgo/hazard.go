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

// This file has gas, fire, props and slabs.

const (
	burnTicks  = 4
	shakeTicks = 8
	landedAge  = -1 // The age of a slab that has fallen. It never moves again.
)

// light sets the gas in a cell on fire from outside, by the lantern or a slide.
func (w *world) light(p pos, kick int) {
	if w.fire[p.y][p.x] > 0 {
		return
	}
	w.emit(event{kind: evIgnite, at: p})
	w.ignite(p, kick)
}

func (w *world) ignite(p pos, kick int) {
	w.fire[p.y][p.x] = burnTicks
	w.fireKick[p.y][p.x] = uint16(kick)
	if c := w.chain(kick); c != nil {
		c.isDouble = true
	}
	w.emit(event{kind: evFire, at: p})
}

// tickFire lets all cells burn that burn now. Cells that they light burn from the next tick on.
func (w *world) tickFire() {
	var burning [roundH * roundW]pos
	n := 0
	for y := range roundH {
		for x := range roundW {
			if w.fire[y][x] > 0 {
				burning[n] = pos{x, y}
				n++
			}
		}
	}
	for _, p := range burning[:n] {
		if w.fire[p.y][p.x] == 0 {
			continue
		}
		kick := int(w.fireKick[p.y][p.x])
		w.burn(p, kick)
		for _, d := range allDirs {
			q := p.step(d)
			w.burn(q, kick)
			if w.at(q) == cellGas && w.fire[q.y][q.x] == 0 {
				w.ignite(q, kick)
			}
		}
		if w.fire[p.y][p.x]--; w.fire[p.y][p.x] == 0 {
			w.fireKick[p.y][p.x] = 0
			w.set(p, cellAir)
		}
	}
}

// burn is what fire does to a burning cell or one next to it.
func (w *world) burn(p pos, kick int) {
	switch w.at(p) {
	case cellEarth, cellGold:
		w.set(p, cellAir)
		w.emit(event{kind: evScorch, at: p})
	case cellRelicEarth:
		w.set(p, cellRelic)
		w.emit(event{kind: evScorch, at: p})
	case cellWeb:
		w.set(p, cellAir)
		w.emit(event{kind: evBurnWeb, at: p})
	case cellProp:
		w.breakProp(p, kick)
	}
	if w.player.at == p && w.player.safe == 0 {
		w.isHit = true
	}
	for i := range w.creatures {
		if c := &w.creatures[i]; isWalking(c) && c.at == p {
			w.kill(c, kick)
		}
	}
}

// kill is the death of a creature by fire or a slab.
func (w *world) kill(c *creature, kick int) {
	if w.isThief(c) {
		w.release()
	}
	c.mood, c.dazzle, c.gnaws = moodDead, 0, false
	c.mover = mover{at: c.at, to: c.at}
	n := 1
	if ch := w.chain(kick); ch != nil {
		ch.killed++
		ch.at = c.at
		n = ch.killed
	}
	w.emit(event{kind: evKill, at: c.at, id: c.id, n: n})
}

// findSlabs returns the blocks of connected slab cells, with the props below them.
func findSlabs(cells *[roundH][roundW]cell) []slab {
	var (
		seen   [roundH][roundW]bool
		result []slab
	)
	for y := range roundH {
		for x := range roundW {
			if cells[y][x] != cellSlab || seen[y][x] {
				continue
			}
			seen[y][x] = true
			s := slab{cells: []pos{{x, y}}}
			for i := 0; i < len(s.cells); i++ {
				p := s.cells[i]
				for _, d := range allDirs {
					q := p.step(d)
					if q.x >= 0 && q.y >= 0 && q.x < roundW && q.y < roundH && !seen[q.y][q.x] && cells[q.y][q.x] == cellSlab {
						seen[q.y][q.x] = true
						s.cells = append(s.cells, q)
					}
				}
				if p.y+1 < roundH && cells[p.y+1][p.x] == cellProp {
					s.props = append(s.props, pos{p.x, p.y + 1})
				}
			}
			result = append(result, s)
		}
	}
	return result
}

// middle returns the middle of a block.
func (s *slab) middle() pos {
	var m pos
	for _, p := range s.cells {
		m.x += p.x
		m.y += p.y
	}
	return pos{m.x / len(s.cells), m.y / len(s.cells)}
}

// breakProp destroys a prop. A slab that loses its last prop begins to shake.
func (w *world) breakProp(p pos, kick int) {
	w.set(p, cellAir)
	w.emit(event{kind: evPropBreaks, at: p})
	for i := range w.slabs {
		s := &w.slabs[i]
		j := slices.Index(s.props, p)
		if j < 0 {
			continue
		}
		s.props = slices.Delete(s.props, j, j+1)
		if len(s.props) == 0 && s.state == slabRests && s.age != landedAge {
			s.state, s.age, s.kick = slabShakes, 0, kick
			if c := w.chain(kick); c != nil {
				c.isDouble = true
			}
			w.emit(event{kind: evSlabShakes, at: s.middle()})
		}
	}
}

func (w *world) tickSlabs() {
	for i := range w.slabs {
		switch s := &w.slabs[i]; s.state {
		case slabShakes:
			if s.age++; s.age >= shakeTicks {
				s.state, s.age = slabFalls, 0
				w.emit(event{kind: evSlabFalls, at: s.middle()})
			}
		case slabFalls:
			s.age++
			w.fall(s)
		}
	}
}

// fall moves a falling block down by one cell, or lets it land.
func (w *world) fall(s *slab) {
	for _, p := range s.cells {
		q := pos{p.x, p.y + 1}
		if slices.Contains(s.cells, q) {
			continue
		}
		if w.at(q) == cellSlab && w.isMovingSlab(q) {
			return // Wait for the block below.
		}
		if !w.at(q).isOpen() {
			s.state, s.age = slabRests, landedAge
			w.emit(event{kind: evSlabLands, at: s.middle(), n: len(s.cells)})
			return
		}
		if q == w.player.at && w.player.safe > 0 {
			return // It hangs over a player that nothing can kill.
		}
	}
	// The cells that the block enters.
	var entered [roundH * roundW]pos
	n := 0
	for _, p := range s.cells {
		if q := (pos{p.x, p.y + 1}); !slices.Contains(s.cells, q) {
			entered[n] = q
			n++
		}
	}
	for _, p := range s.cells {
		w.set(p, cellAir)
	}
	for j := range s.cells {
		s.cells[j].y++
	}
	for _, p := range s.cells {
		w.set(p, cellSlab)
	}
	for _, p := range entered[:n] {
		w.crush(p, s.kick)
	}
}

func (w *world) isMovingSlab(p pos) bool {
	for i := range w.slabs {
		if s := &w.slabs[i]; s.state != slabRests && slices.Contains(s.cells, p) {
			return true
		}
	}
	return false
}

// crush kills all in a cell that a slab has entered, and stops all steps into it.
func (w *world) crush(p pos, kick int) {
	w.fire[p.y][p.x], w.fireKick[p.y][p.x] = 0, 0
	pl := &w.player
	if pl.at == p {
		w.isHit = true
	}
	if pl.to == p {
		pl.mover = mover{at: pl.at, to: pl.at}
	}
	for i := range w.creatures {
		c := &w.creatures[i]
		switch {
		case !isWalking(c):
		case c.at == p:
			w.kill(c, kick)
		case c.to == p:
			c.mover = mover{at: c.at, to: c.at}
			c.gnaws = false
		}
	}
	n := 0
	for i := range w.slides {
		if w.slides[i].at == p {
			w.burst(&w.slides[i])
			continue
		}
		w.slides[n] = w.slides[i]
		n++
	}
	clear(w.slides[n:])
	w.slides = w.slides[:n]
	// The lantern is never lost: it comes back from here.
	if w.lantern.state == lanternFlies && w.lantern.at == p {
		w.startReturn()
	}
}
