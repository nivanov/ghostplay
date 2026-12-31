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
	"cmp"
	"math"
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

// This file has the bot. It plays with the same actions as a player. When the player can act, it tries some
// plans on clones of the world and takes the first action of the plan that ends best. It doesn't know the
// random moves of the creatures, the clones have their own random numbers.

const (
	botHorizon = 36    // Ticks that a plan is tried.
	botSettle  = 24    // Ticks more for a slide, fire or slab that still runs.
	botGoals   = 8     // Goals that are tried.
	botDecay   = 0.985 // Later things count less, for each tick.
	botFar     = 1 << 20

	botKill   = 1000.0
	botDazzle = 220.0
	botDeath  = -20_000.0
)

// botGoal is a cell that the bot wants to go to, and what it does there.
type botGoal struct {
	at      pos
	dir     dir
	isThrow bool // Else it steps in the direction, or it only goes to the cell.
	worth   float64
	rank    float64
}

type bot struct {
	rng  uint64
	last botGoal // The goal of the last decision, to stay with it.
	left int     // Creatures at the last decision.
	idle int     // Decisions since a creature was lost.

	goals []botGoal
	paths grid // The ways of the player.
}

// grid has the ways of the player from one cell: the ticks they take and the way back.
type grid struct {
	cost [roundH][roundW]int
	from [roundH][roundW]dir // The direction of the step into the cell.
}

func newBot(seed uint64) *bot { return &bot{rng: seed ^ 0x5851f42d4c957f2d} }

func (b *bot) random() uint64 {
	b.rng += 0x9e3779b97f4a7c15
	z := b.rng
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// next returns the action for the next tick of the world.
func (b *bot) next(w *world) action {
	if !w.canAct() {
		return action{}
	}
	// The player is at the end of a step or stands. Plan from the cell where they act.
	here := w.player.at
	if w.player.ticks > 0 {
		here = w.player.to
	}
	if n := w.creaturesLeft(); n != b.left {
		b.left, b.idle = n, 0
	} else {
		b.idle++
	}
	b.search(w, here)
	b.findGoals(w, here)

	seed := b.random()
	held := w.lantern.state == lanternHeld
	best, bestValue, bestGoal := action{}, math.Inf(-1), botGoal{}
	try := func(first action, path []dir, g botGoal) {
		// A bit of chance ends endless loops.
		v := b.try(w, seed, first, path, g) + float64(b.random()%1000)/1000*min(400, float64(b.idle))
		if v > bestValue {
			best, bestValue, bestGoal = first, v, g
		}
	}
	try(action{}, nil, botGoal{})
	for _, d := range allDirs {
		if !isBlocked(w.at(here.step(d))) {
			try(action{dir: d}, nil, botGoal{})
		}
		if held {
			try(action{dir: d, isThrow: true}, nil, botGoal{})
		}
	}
	var path [roundH * roundW]dir
	for _, g := range b.goals {
		n := b.path(here, g.at, path[:])
		first := action{}
		switch {
		case n > 0:
			first.dir = path[0]
		case g.isThrow && held:
			first = action{dir: g.dir, isThrow: true}
			if !b.isWorthThrowing(w, here, g.dir) {
				first = action{} // Wait for a creature.
			}
		case !g.isThrow && g.dir != dirNone:
			first.dir = g.dir
		default:
			continue
		}
		try(first, path[:n], g)
	}
	b.last = bestGoal
	return best
}

// isWorthThrowing reports whether a throw in the direction can do something at once.
func (b *bot) isWorthThrowing(w *world, from pos, d dir) bool {
	p := from
	for range lanternRange {
		p = p.step(d)
		c := w.at(p)
		if c == cellProp || c == cellGas {
			return true
		}
		if !c.isOpen() {
			return false
		}
		for i := range w.creatures {
			if o := &w.creatures[i]; o.mood == moodAwake && (o.at == p || o.to == p) {
				return true
			}
		}
	}
	return false
}

// try plays a plan on a clone of the world and returns its value.
func (b *bot) try(w *world, seed uint64, first action, path []dir, g botGoal) float64 {
	c := w.clone()
	c.rng = seed
	value, weight := 0.0, 1.0
	score, left := c.score, c.creaturesLeft()
	step := 0
	if len(path) > 0 {
		step = 1
	}
	isDone := len(path) == 0 && g.worth > 0
	in := first
	t := 0
	for ; t < botHorizon+botSettle; t++ {
		if t >= botHorizon && !isRunning(c) {
			break
		}
		if t > 0 {
			in = action{}
			if c.canAct() {
				in = b.react(c, path, &step, g, &isDone)
			}
		}
		var dazzled uint64 // Creatures that were dazzled before the tick.
		for i := range c.creatures {
			if c.creatures[i].mood == moodDazzled {
				dazzled |= 1 << i
			}
		}
		for _, e := range c.tick(in) {
			switch e.kind {
			case evDazzle:
				// A throw at a dazzled creature is worth nothing, or the bot would never kick it.
				if dazzled&(1<<e.id) == 0 {
					value += botDazzle * weight
				}
			case evSteal:
				value -= 150 * weight
			}
		}
		if n := c.creaturesLeft(); n != left {
			value += botKill * float64(left-n) * weight
			left = n
		}
		if c.score != score {
			value += float64(c.score-score) * 0.5 * weight
			score = c.score
		}
		if c.phase == phaseDead || c.phase == phaseLost {
			return value + botDeath + float64(t)*100
		}
		if c.phase == phaseWon {
			return value + 5000*weight
		}
		weight *= botDecay
	}
	// What is still open at the end.
	for i := range c.slides {
		value += botKill * float64(len(c.slides[i].riders)) * weight
	}
	at := c.player.at
	near := botFar
	for i := range c.creatures {
		o := &c.creatures[i]
		d := abs(o.at.x-at.x) + abs(o.at.y-at.y)
		switch {
		case o.mood == moodDazzled:
			value += max(0, botDazzle-12*float64(d)) * weight
		case o.mood == moodAwake && !c.isThief(o):
			near = min(near, d)
		}
	}
	if near <= 1 {
		value -= 250
	} else if near == 2 {
		value -= 80
	}
	switch {
	case g.worth > 0 && !isDone:
		// The goal is still ahead: it counts less the farther it is.
		ahead := b.paths.cost[g.at.y][g.at.x]
		done := 0
		if step > 0 && len(path) > 0 {
			p := w.player.at
			if w.player.ticks > 0 {
				p = w.player.to
			}
			for _, d := range path[:min(step, len(path))] {
				p = p.step(d)
			}
			done = b.paths.cost[p.y][p.x]
		}
		value += g.worth * math.Pow(botDecay, float64(ahead-done+botHorizon))
	case g.worth == 0:
		best := 0.0
		for i := range b.goals {
			h := &b.goals[i]
			d := abs(h.at.x-at.x) + abs(h.at.y-at.y)
			best = max(best, h.worth*math.Pow(botDecay, float64(3*d+botHorizon)))
		}
		value += best * 0.8
	}
	if g.worth > 0 && g.at == b.last.at && g.dir == b.last.dir && b.last.worth > 0 {
		value += 25
	}
	return value
}

// isRunning reports whether a slide, fire or a slab is on the way.
func isRunning(w *world) bool {
	return slices.ContainsFunc(w.chains, func(c chain) bool { return w.isChainRunning(c.id) })
}

// react is what the bot does inside a plan: kick what is at hand, throw at what is in line, run from what is
// near, and else follow the plan.
func (b *bot) react(c *world, path []dir, step *int, g botGoal, isDone *bool) action {
	here := c.player.at
	if c.player.ticks > 0 {
		here = c.player.to
	}
	isNear := false
	for i := range c.creatures {
		o := &c.creatures[i]
		if o.mood == moodAwake && !c.isThief(o) && abs(o.at.x-here.x)+abs(o.at.y-here.y) <= 3 {
			isNear = true
		}
	}
	if c.lantern.state == lanternHeld {
		for _, d := range allDirs {
			p := here
			for range lanternRange - 1 {
				p = p.step(d)
				if !c.at(p).isOpen() {
					break
				}
				if i := c.creatureAt(p); i >= 0 && c.creatures[i].mood == moodAwake && !c.isThief(&c.creatures[i]) {
					return action{dir: d, isThrow: true}
				}
			}
		}
	}
	for _, d := range allDirs {
		if i := c.creatureAt(here.step(d)); i >= 0 {
			if o := &c.creatures[i]; o.mood == moodDazzled || c.isThief(o) {
				return action{dir: d}
			}
		}
	}
	if isNear {
		if d, ok := flee(c, here); ok {
			return action{dir: d}
		}
	}
	if *step < len(path) {
		// Still on the path?
		to := here.step(path[*step])
		if !isBlocked(c.at(to)) {
			d := path[*step]
			*step++
			return action{dir: d}
		}
		return action{}
	}
	if g.worth > 0 && !*isDone && here == g.at {
		switch {
		case g.isThrow && c.lantern.state == lanternHeld:
			if b.isWorthThrowing(c, here, g.dir) {
				*isDone = true
				return action{dir: g.dir, isThrow: true}
			}
		case !g.isThrow:
			*isDone = true
			return action{dir: g.dir}
		}
	}
	return action{}
}

// flee returns the step away from the awake creatures, if one of them is close. dirNone means to stay.
func flee(w *world, here pos) (dir, bool) {
	var (
		dist  [roundH][roundW]uint8 // Steps plus 1 from the nearest creature, 0 for far.
		queue [roundH * roundW]pos
	)
	n := 0
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.mood != moodAwake || w.isThief(c) {
			continue
		}
		for _, p := range [...]pos{c.at, c.to} {
			if dist[p.y][p.x] == 0 {
				dist[p.y][p.x] = 1
				queue[n] = p
				n++
			}
		}
	}
	for i := 0; i < n; i++ {
		p := queue[i]
		if dist[p.y][p.x] >= 5 {
			continue
		}
		for _, d := range allDirs {
			q := p.step(d)
			if w.at(q).isOpen() && dist[q.y][q.x] == 0 {
				dist[q.y][q.x] = dist[p.y][p.x] + 1
				queue[n] = q
				n++
			}
		}
	}
	far := func(p pos) int {
		if v := dist[p.y][p.x]; v > 0 {
			return int(v)
		}
		return 7
	}
	if far(here) > 3 {
		return dirNone, false
	}
	best, bestDir := far(here)*2+1, dirNone
	for _, d := range allDirs {
		q := here.step(d)
		if isBlocked(w.at(q)) || w.creatureAt(q) >= 0 {
			continue
		}
		v := far(q) * 2
		if w.at(q).isDiggable() {
			v-- // Digging is slower.
		}
		if v > best {
			best, bestDir = v, d
		}
	}
	return bestDir, true
}

// search finds the fastest ways of the player from a cell, around the creatures.
func (b *bot) search(w *world, from pos) {
	var danger [roundH][roundW]int
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.mood != moodAwake || w.isThief(c) {
			continue
		}
		for y := max(0, c.at.y-2); y <= min(roundH-1, c.at.y+2); y++ {
			for x := max(0, c.at.x-2); x <= min(roundW-1, c.at.x+2); x++ {
				if d := abs(x-c.at.x) + abs(y-c.at.y); d <= 2 && w.cells[y][x].isOpen() {
					danger[y][x] += 24 / (d + 1)
				}
			}
		}
	}
	g := &b.paths
	for y := range roundH {
		for x := range roundW {
			g.cost[y][x] = botFar
			g.from[y][x] = dirNone
		}
	}
	// A queue of buckets: a step costs little.
	var buckets [64][]pos
	g.cost[from.y][from.x] = 0
	buckets[0] = append(buckets[0], from)
	for cost, open := 0, 1; open > 0; cost++ {
		k := cost % len(buckets)
		for i := 0; i < len(buckets[k]); i++ {
			p := buckets[k][i]
			open--
			if g.cost[p.y][p.x] != cost {
				continue
			}
			for _, d := range allDirs {
				q := p.step(d)
				c := w.at(q)
				if isBlocked(c) || w.fire[q.y][q.x] > 0 {
					continue
				}
				n := openTicks
				switch {
				case c.isDiggable():
					n = earthTicks
				case c == cellWeb:
					n = webTicks
				}
				n += danger[q.y][q.x]
				if cost+n < g.cost[q.y][q.x] {
					g.cost[q.y][q.x], g.from[q.y][q.x] = cost+n, d
					buckets[(cost+n)%len(buckets)] = append(buckets[(cost+n)%len(buckets)], q)
					open++
				}
			}
		}
		buckets[k] = buckets[k][:0]
	}
}

// path fills path with the steps to a cell and returns their number. It is 0 if there is no way.
func (b *bot) path(from, to pos, path []dir) int {
	n := 0
	for p := to; p != from; n++ {
		d := b.paths.from[p.y][p.x]
		if d == dirNone {
			return 0
		}
		path[n] = d
		p = p.step(d.back())
	}
	slices.Reverse(path[:n])
	return n
}

// findGoals collects what the bot can go for and keeps the best.
func (b *bot) findGoals(w *world, here pos) {
	b.goals = b.goals[:0]
	add := func(at pos, d dir, isThrow bool, worth float64) {
		if isBlocked(w.at(at)) {
			return
		}
		cost := b.paths.cost[at.y][at.x]
		if cost >= botFar {
			return
		}
		g := botGoal{at: at, dir: d, isThrow: isThrow, worth: worth,
			rank: worth * math.Pow(botDecay, float64(cost))}
		for i := range b.goals {
			if h := &b.goals[i]; h.at == at && h.dir == d && h.isThrow == isThrow {
				if g.rank > h.rank {
					*h = g
				}
				return
			}
		}
		b.goals = append(b.goals, g)
	}
	// lanes adds the cells from which a throw gets to the target.
	lanes := func(target pos, worth float64) {
		for _, d := range allDirs {
			p := target
			for k := 1; k < lanternRange; k++ {
				p = p.step(d.back())
				v := worth
				if k == 1 {
					v *= 0.7 // Too close.
				}
				add(p, d, true, v)
				if !w.at(p).isOpen() {
					break
				}
			}
		}
	}
	for i := range w.creatures {
		c := &w.creatures[i]
		if !isWalking(c) {
			continue
		}
		switch {
		case w.isThief(c):
			add(c.at, dirNone, false, 700)
		case c.mood == moodDazzled:
			for _, d := range allDirs {
				from := c.at.step(d.back())
				if isBlocked(w.at(from)) || b.paths.cost[from.y][from.x] > c.dazzle {
					continue
				}
				// The more creatures the slide takes, the better.
				taken, length := 0, 0
				for p := c.at.step(d); w.at(p).isOpen() && length < roundW; p = p.step(d) {
					length++
					if w.creatureAt(p) >= 0 {
						taken++
					}
				}
				add(from, d, false, 900+700*float64(taken)+2*float64(length))
			}
		default:
			lanes(c.at, 450)
		}
	}
	// A prop under a slab, and gas, with creatures that they can get.
	for i := range w.slabs {
		s := &w.slabs[i]
		if s.state != slabRests || len(s.props) == 0 {
			continue
		}
		under := 0
		for j := range w.creatures {
			c := &w.creatures[j]
			for _, p := range s.cells {
				if isWalking(c) && c.at.x == p.x && c.at.y > p.y && c.at.y <= p.y+8 {
					under++
					break
				}
			}
		}
		for _, p := range s.props {
			lanes(p, 60+600*float64(under))
		}
	}
	for y := range roundH {
		for x := range roundW {
			if w.cells[y][x] != cellGas {
				continue
			}
			n := 0
			for i := range w.creatures {
				if c := &w.creatures[i]; isWalking(c) && abs(c.at.x-x)+abs(c.at.y-y) <= 2 {
					n++
				}
			}
			if n > 0 {
				lanes(pos{x, y}, 550*float64(n))
			}
		}
	}
	for y := range roundH {
		for x := range roundW {
			switch w.cells[y][x] {
			case cellRelicEarth, cellRelic:
				add(pos{x, y}, dirNone, false, 120)
			case cellGold:
				add(pos{x, y}, dirNone, false, 25)
			}
		}
	}
	slices.SortStableFunc(b.goals, func(a, c botGoal) int { return cmp.Compare(c.rank, a.rank) })
	b.goals = b.goals[:min(botGoals, len(b.goals))]
}
