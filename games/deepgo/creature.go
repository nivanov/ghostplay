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

// This file has the four creatures and the search of ways.

const (
	snufflerTicks = 4
	burrTicks     = 3
	weaverTicks   = 5
	filchTicks    = 3
	thiefStep     = 4 // A Filch with the lantern.
	gnawTicks     = 12
	minStepTicks  = 3 // The anger doesn't make a step shorter.

	gnawWait      = 120 // Ticks without a way before a Snuffler gnaws.
	gnawAngerSecs = 30  // Seconds after the first anger before the second one.
	webEvery      = 3
	maxWebs       = 12
	filchKeeps    = 5 // Steps between a Filch and the player.
	filchSees     = 6 // Steps to a lantern that a Filch runs to.
)

const noWay = int16(-1)

// dists has the steps through open cells from one cell to all others.
type dists struct {
	d     [roundH][roundW]int16
	queue [roundH * roundW]uint16 // Cells as y*roundW+x. It keeps the clone of a world small.
}

// search fills d with the ways to the cell from. This cell needs not be open.
func (w *world) search(d *dists, from pos) {
	for y := range roundH {
		for x := range roundW {
			d.d[y][x] = noWay
		}
	}
	d.d[from.y][from.x] = 0
	d.queue[0] = uint16(from.y*roundW + from.x)
	for i, n := 0, 1; i < n; i++ {
		p := pos{int(d.queue[i]) % roundW, int(d.queue[i]) / roundW}
		for _, dd := range allDirs {
			q := p.step(dd)
			if w.at(q).isOpen() && d.d[q.y][q.x] == noWay {
				d.d[q.y][q.x] = d.d[p.y][p.x] + 1
				d.queue[n] = uint16(q.y*roundW + q.x)
				n++
			}
		}
	}
}

// playerDists returns the ways to the player. They are kept until the player moves or a cell changes.
func (w *world) playerDists() *dists {
	if !w.isToPlayer {
		w.search(&w.toPlayer, w.player.at)
		w.isToPlayer = true
	}
	return &w.toPlayer
}

// nextStep returns the first direction of the shortest way from a cell, which needs not be open.
func (w *world) nextStep(d *dists, from pos) (dir, bool) {
	best, bestDir := noWay, dirNone
	for _, dd := range allDirs {
		q := from.step(dd)
		if w.at(q) == cellRock {
			continue
		}
		if n := d.d[q.y][q.x]; n != noWay && (best == noWay || n < best) {
			best, bestDir = n, dd
		}
	}
	return bestDir, best != noWay
}

// isFree reports whether no other creature is in the cell or goes to it.
func (w *world) isFree(p pos, c *creature) bool {
	for i := range w.creatures {
		if o := &w.creatures[i]; o != c && isWalking(o) && (o.at == p || o.to == p) {
			return false
		}
	}
	return true
}

// canEnter reports whether a creature can step into the cell in the direction.
func (w *world) canEnter(c *creature, d dir) bool {
	q := c.at.step(d)
	return w.at(q).isOpen() && w.isFree(q, c)
}

// walk starts a step. The anger makes it faster.
func (w *world) walk(c *creature, d dir, ticks int) {
	if w.anger > 0 {
		ticks = max(minStepTicks, ticks-1)
	}
	c.look = d
	c.to, c.age, c.ticks = c.at.step(d), 0, ticks
}

func (w *world) tickCreatures() {
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.mood != moodAwake {
			continue
		}
		if c.ticks > 0 {
			if c.age++; c.age < c.ticks {
				continue
			}
			w.arriveCreature(c)
			if c.mood != moodAwake {
				continue
			}
		}
		// A creature that has the player stays until the contact check.
		if c.at == w.player.at && !w.isThief(c) && w.player.safe == 0 {
			continue
		}
		switch c.kind {
		case kindSnuffler:
			w.snuffle(c)
		case kindBurr:
			w.roll(c, burrTicks)
		case kindWeaver:
			w.roll(c, weaverTicks)
		case kindFilch:
			w.sneak(c)
		}
	}
}

// arriveCreature ends a step of a creature.
func (w *world) arriveCreature(c *creature) {
	from := c.at
	c.mover = mover{at: c.to, to: c.to}
	if c.gnaws {
		c.gnaws = false
		switch w.at(c.at) {
		case cellEarth, cellGold:
			w.set(c.at, cellAir)
		case cellRelicEarth:
			w.set(c.at, cellRelic)
		}
		w.emit(event{kind: evGnawed, at: c.at, id: c.id})
	}
	if c.kind == kindWeaver {
		c.strolls++
		if c.strolls >= webEvery && w.webs < maxWebs && w.at(from) == cellAir && w.fire[from.y][from.x] == 0 &&
			from != w.player.at && from != w.player.to && w.isFree(from, c) {
			w.set(from, cellWeb)
			w.webs++
			c.strolls = 0
			w.emit(event{kind: evWeave, at: from, id: c.id})
		}
	}
	// The lantern or a slide can be where the creature arrives.
	for i := range w.slides {
		if w.slides[i].at == c.at {
			w.take(&w.slides[i], c)
			return
		}
	}
	switch {
	case w.canSteal(c) && w.isInReach(c):
		w.steal(c)
	case w.lantern.state == lanternFlies && w.lantern.at == c.at:
		w.dazzle(c)
		w.startReturn()
	case w.isThief(c):
		w.lantern.prev, w.lantern.at = w.lantern.at, c.at
	}
}

// snuffle goes to the player, or gnaws toward them after a wait.
func (w *world) snuffle(c *creature) {
	d := w.playerDists()
	if here := d.d[c.at.y][c.at.x]; here != noWay {
		c.waits = 0
		for _, dd := range allDirs {
			q := c.at.step(dd)
			if w.at(q).isOpen() && d.d[q.y][q.x] == here-1 && w.isFree(q, c) {
				w.walk(c, dd, snufflerTicks)
				return
			}
		}
		return
	}
	c.waits++
	if c.waits < gnawWait && w.anger < 2 {
		return
	}
	// Straight toward the player, first along the longer distance.
	dx, dy := w.player.at.x-c.at.x, w.player.at.y-c.at.y
	h, v := dirNone, dirNone
	if dx < 0 {
		h = dirLeft
	} else if dx > 0 {
		h = dirRight
	}
	if dy < 0 {
		v = dirUp
	} else if dy > 0 {
		v = dirDown
	}
	if abs(dy) > abs(dx) {
		h, v = v, h
	}
	for _, dd := range [...]dir{h, v} {
		if dd == dirNone {
			continue
		}
		q := c.at.step(dd)
		if isBlocked(w.at(q)) || !w.isFree(q, c) {
			continue
		}
		if w.at(q).isOpen() {
			w.walk(c, dd, snufflerTicks)
		} else {
			w.walk(c, dd, gnawTicks)
			c.gnaws = true
			w.emit(event{kind: evGnaw, at: q, dir: dd, id: c.id})
		}
		return
	}
}

// roll goes straight on, and picks a random way at walls and junctions.
func (w *world) roll(c *creature, ticks int) {
	var ways [4]dir
	n, isStraight := 0, false
	for _, d := range allDirs {
		if (c.look == dirNone || d != c.look.back()) && w.at(c.at.step(d)).isOpen() {
			ways[n] = d
			n++
			isStraight = isStraight || d == c.look
		}
	}
	d := dirNone
	switch {
	case isStraight && n == 1:
		d = c.look
	case n > 0:
		d = ways[w.random(n)]
	}
	if d != dirNone && w.canEnter(c, d) {
		w.walk(c, d, ticks)
		return
	}
	// Another creature is in the way, or it is a dead end.
	for _, e := range ways[:n] {
		if w.canEnter(c, e) {
			w.walk(c, e, ticks)
			return
		}
	}
	if c.look != dirNone && w.canEnter(c, c.look.back()) {
		w.walk(c, c.look.back(), ticks)
	}
}

// sneak keeps away from the player, takes a flying lantern that is near, and runs with it.
func (w *world) sneak(c *creature) {
	if w.canSteal(c) {
		if w.isInReach(c) {
			w.steal(c)
		} else {
			// The lantern can be in a blocked cell, then there is no way.
			w.search(&w.other, w.lantern.at)
			if n := w.other.d[c.at.y][c.at.x]; n != noWay && n <= filchSees {
				for _, d := range allDirs {
					q := c.at.step(d)
					if w.canEnter(c, d) && w.other.d[q.y][q.x] == n-1 {
						w.walk(c, d, filchTicks)
						return
					}
				}
				return
			}
		}
	}
	dists := w.playerDists()
	here := dists.d[c.at.y][c.at.x]
	if here == noWay {
		return
	}
	isThief := w.isThief(c)
	ticks := filchTicks
	if isThief {
		ticks = thiefStep
	}
	// The best step is the one that is farthest, or nearest to the distance that it keeps.
	rate := func(n int16) int16 {
		if isThief {
			return n
		}
		return -max(n-filchKeeps, filchKeeps-n)
	}
	best, bestDir := rate(here), dirNone
	for _, d := range allDirs {
		q := c.at.step(d)
		if !w.canEnter(c, d) || q == w.player.at {
			continue
		}
		if n := dists.d[q.y][q.x]; n != noWay && rate(n) > best {
			best, bestDir = rate(n), d
		}
	}
	if bestDir != dirNone {
		w.walk(c, bestDir, ticks)
	}
}

func abs(n int) int { return max(n, -n) }

// distance is the number of steps between two cells without anything in the way.
func distance(a, b pos) int { return abs(a.x-b.x) + abs(a.y-b.y) }
