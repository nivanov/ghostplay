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

// This file has the world of a round, the order of a tick, the points and the lives. The same round, seed and
// actions always give the same result.

const (
	startLives = 3
	maxLives   = 6
	safeTicks  = 20 // After a restart.

	firstLifeScore = 10_000
	nextLifeScore  = 25_000

	earthPoints = 1
	goldPoints  = 25
	relicPoints = 500
	timePoints  = 10 // For each second before the anger.

	goldTrailTicks = 15 // A gold that comes later starts a new trail.
)

// killPoints are the points for the creatures that one chain has killed, 4 and more.
var killPoints = [...]int{0, 200, 600, 1500, 3000}

// chain is all that one kick, or one throw of the lantern, has started. Its points are given when it is over.
type chain struct {
	id       int
	killed   int
	isDouble bool // It has lit gas or dropped a slab.
	at       pos  // The place of the last kill.
}

type world struct {
	round     *round
	cells     [roundH][roundW]cell
	fire      [roundH][roundW]uint8  // Ticks a cell still burns, 0 for none.
	fireKick  [roundH][roundW]uint16 // The chain of a burning cell.
	player    player
	creatures []creature
	lantern   lantern
	slides    []slide
	slabs     []slab
	phase     phase
	score     int
	lives     int
	anger     int // 0, 1 or 2.
	time      int // Ticks since the last (re)start.

	relicFound bool

	rng       uint64
	chains    []chain
	kicks     int // Number of the last chain.
	throwKick int // Chain of the current throw, 0 for none.
	webs      int // Webs that have been made.
	golds     int // Golds of the current trail.
	goldAge   int // Ticks since the last gold.
	isHit     bool

	events []event

	// Buffers for the search of ways.
	toPlayer   dists
	isToPlayer bool // toPlayer is valid.
	other      dists
}

// newWorld returns the start of a round. The seed is for the ways of the creatures.
func newWorld(r *round, seed uint64) *world {
	w := &world{round: r, cells: r.cells, lives: startLives, rng: seed}
	w.player = player{mover: mover{at: r.start, to: r.start}, start: r.start, look: dirRight}
	for i, c := range r.creatures {
		w.creatures = append(w.creatures, creature{
			mover: mover{at: c.at, to: c.at}, id: i, kind: c.kind, start: c.at,
		})
	}
	w.lantern = lantern{at: r.start, prev: r.start}
	w.slabs = findSlabs(&w.cells)
	return w
}

// clone returns an independent copy, for the bot.
func (w *world) clone() *world {
	c := *w
	c.events = nil
	c.creatures = slices.Clone(w.creatures)
	c.chains = slices.Clone(w.chains)
	c.slides = slices.Clone(w.slides)
	for i := range c.slides {
		c.slides[i].riders = slices.Clone(c.slides[i].riders)
	}
	c.slabs = slices.Clone(w.slabs)
	for i := range c.slabs {
		c.slabs[i].cells = slices.Clone(c.slabs[i].cells)
		c.slabs[i].props = slices.Clone(c.slabs[i].props)
	}
	return &c
}

// tick moves the world forward. The events are valid until the next tick.
func (w *world) tick(in action) []event {
	w.events = w.events[:0]
	switch {
	case w.phase == phaseLost || w.phase == phaseWon:
		return w.events
	case w.phase == phaseDead:
		w.restart()
		return w.events
	}
	w.isToPlayer, w.isHit = false, false
	if in.giveUp {
		w.die()
		return w.events
	}
	w.tickPlayer(in)
	w.checkContact()
	w.tickLantern()
	w.tickSlides()
	w.checkContact()
	w.tickFire()
	w.tickSlabs()
	w.tickCreatures()
	w.checkContact()
	w.tickTimers()
	w.endChains(false)
	if w.isHit {
		w.die()
	}
	w.checkWon()
	return w.events
}

// canAct reports whether an action would be used in the next tick: the player is at a cell then.
func (w *world) canAct() bool {
	return w.phase == phasePlays && (w.player.ticks == 0 || w.player.age+1 >= w.player.ticks)
}

// at returns what is in a cell. All outside of the round is rock.
func (w *world) at(p pos) cell {
	if p.x < 0 || p.y < 0 || p.x >= roundW || p.y >= roundH {
		return cellRock
	}
	return w.cells[p.y][p.x]
}

func (w *world) set(p pos, c cell) {
	w.cells[p.y][p.x] = c
	w.isToPlayer = false
}

// creaturesLeft returns the number of creatures that live.
func (w *world) creaturesLeft() int {
	n := 0
	for i := range w.creatures {
		if w.creatures[i].mood != moodDead {
			n++
		}
	}
	return n
}

// angerIn returns the ticks until the creatures get angry.
func (w *world) angerIn() int { return max(0, w.angerTicks()-w.time) }

func (w *world) angerTicks() int {
	secs := w.round.angerSecs
	if secs <= 0 {
		secs = angerSecsMade
	}
	return secs * ticksPerSecond
}

// random returns a number from 0 to n-1 (splitmix64).
func (w *world) random(n int) int {
	w.rng += 0x9e3779b97f4a7c15
	z := w.rng
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return int((z ^ (z >> 31)) % uint64(n))
}

func (w *world) emit(e event) { w.events = append(w.events, e) }

// addScore gives points and the extra lives that come with them.
func (w *world) addScore(n int) {
	lives := func(score int) int {
		if score < firstLifeScore {
			return 0
		}
		return 1 + (score-firstLifeScore)/nextLifeScore
	}
	before := lives(w.score)
	w.score += n
	for range lives(w.score) - before {
		if w.lives < maxLives && w.phase != phaseLost {
			w.lives++
			w.emit(event{kind: evExtraLife, at: w.player.at})
		}
	}
}

func (w *world) newChain() int {
	w.kicks++
	w.chains = append(w.chains, chain{id: w.kicks})
	return w.kicks
}

// chain returns the chain with a number, or nil if it is over.
func (w *world) chain(id int) *chain {
	for i := range w.chains {
		if w.chains[i].id == id {
			return &w.chains[i]
		}
	}
	return nil
}

func (w *world) isChainRunning(id int) bool {
	for i := range w.slides {
		if w.slides[i].kick == id {
			return true
		}
	}
	for i := range w.slabs {
		if w.slabs[i].state != slabRests && w.slabs[i].kick == id {
			return true
		}
	}
	for y := range roundH {
		for x := range roundW {
			if w.fire[y][x] > 0 && int(w.fireKick[y][x]) == id {
				return true
			}
		}
	}
	return false
}

// endChains gives the points of the chains that are over, or of all chains.
func (w *world) endChains(all bool) {
	n := 0
	for _, c := range w.chains {
		if !all && w.isChainRunning(c.id) {
			w.chains[n] = c
			n++
			continue
		}
		if c.killed > 0 {
			points := killPoints[min(c.killed, len(killPoints)-1)]
			if c.isDouble {
				points *= 2
			}
			w.emit(event{kind: evScore, at: c.at, n: c.killed, points: points})
			w.addScore(points)
		}
	}
	w.chains = w.chains[:n]
}

// die takes a life.
func (w *world) die() {
	w.lives--
	w.phase = phaseDead
	w.emit(event{kind: evDeath, at: w.player.at})
	if w.lives <= 0 {
		w.lives = 0
		w.phase = phaseLost
		w.endChains(true) // No tick follows that could give the points.
	}
}

// restart puts the player and the creatures at their starts. The tunnels stay, and slides, fire and slabs go
// on in the next ticks.
func (w *world) restart() {
	w.phase = phasePlays
	p := &w.player
	at := w.freeCell(p.start, func(pos) bool { return false })
	p.mover = mover{at: at, to: at}
	p.look, p.safe = dirRight, safeTicks
	w.lantern = lantern{at: at, prev: at}
	w.throwKick = 0

	// The creatures that have not been placed yet don't block a place.
	placed := func(n int) func(pos) bool {
		return func(q pos) bool {
			for i := range n {
				if c := &w.creatures[i]; isWalking(c) && c.at == q {
					return true
				}
			}
			return false
		}
	}
	for i := range w.creatures {
		c := &w.creatures[i]
		if !isWalking(c) {
			continue
		}
		at := w.freeCell(c.start, placed(i))
		*c = creature{mover: mover{at: at, to: at}, id: c.id, kind: c.kind, start: c.start}
	}
	// Without creatures the round is over, and the time for the bonus stays.
	if w.creaturesLeft() > 0 {
		w.time, w.anger = 0, 0
	}
	w.emit(event{kind: evRestart, at: at})
}

// freeCell returns the start if it is open and free. Else it returns the nearest open and free cell, also
// behind earth or slabs.
func (w *world) freeCell(start pos, isTaken func(pos) bool) pos {
	var seen [roundH][roundW]bool
	var queue [roundH * roundW]pos
	seen[start.y][start.x] = true
	queue[0] = start
	for i, n := 0, 1; i < n; i++ {
		p := queue[i]
		if w.at(p).isOpen() && !isTaken(p) {
			return p
		}
		for _, d := range allDirs {
			q := p.step(d)
			if w.at(q) != cellRock && !seen[q.y][q.x] {
				seen[q.y][q.x] = true
				queue[n] = q
				n++
			}
		}
	}
	return start
}

// checkContact kills the player if they share a cell with an awake creature. A Filch with the lantern gives it
// back instead.
func (w *world) checkContact() {
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.mood != moodAwake || c.at != w.player.at {
			continue
		}
		if w.isThief(c) {
			w.takeBack(c)
		} else if w.player.safe == 0 {
			w.isHit = true
		}
	}
}

func (w *world) tickTimers() {
	w.time++
	w.goldAge++
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.kind == kindFilch && c.waits > 0 && !w.isThief(c) {
			c.waits--
		}
		if c.mood == moodDazzled {
			if c.dazzle--; c.dazzle <= 0 {
				c.dazzle, c.mood = 0, moodAwake
				w.emit(event{kind: evWake, at: c.at, id: c.id})
			}
		}
	}
	if w.lantern.state == lanternTaken {
		if w.lantern.held++; w.lantern.held >= thiefTicks {
			c := &w.creatures[w.lantern.thief]
			c.waits = thiefPause
			w.release()
			w.emit(event{kind: evDrop, at: c.at, id: c.id})
		}
	}
	level := 0
	if w.time >= w.angerTicks() {
		level = 1
	}
	if w.time >= w.angerTicks()+gnawAngerSecs*ticksPerSecond {
		level = 2
	}
	if level > w.anger {
		w.anger = level
		w.emit(event{kind: evAnger, at: w.player.at, n: level})
	}
	if w.player.safe > 0 {
		w.player.safe--
	}
}

// checkWon ends the round if no creature is left and nothing runs that still has points to give.
func (w *world) checkWon() {
	if w.phase != phasePlays || w.creaturesLeft() > 0 {
		return
	}
	for _, c := range w.chains {
		if c.killed > 0 {
			return
		}
	}
	w.endChains(true)
	points := w.angerIn() / ticksPerSecond * timePoints
	w.addScore(points)
	w.phase = phaseWon
	w.emit(event{kind: evWon, at: w.player.at, points: points})
}
