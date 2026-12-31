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

// This file has the lantern: the throw, the flight, the way back and the thief.

const (
	lanternRange = 9
	dazzleTicks  = 45
	thiefTicks   = 150 // A Filch drops the lantern then.
	thiefPause   = 30  // Ticks before the same Filch can take it again.
)

func (w *world) throw() {
	l := &w.lantern
	*l = lantern{state: lanternFlies, at: w.player.at, prev: w.player.at, dir: w.player.look}
	w.throwKick = 0
	w.emit(event{kind: evThrow, at: l.at, dir: l.dir})
}

// throwChain returns the chain of the current throw, for gas and props.
func (w *world) throwChain() int {
	if w.chain(w.throwKick) == nil {
		w.throwKick = w.newChain()
	}
	return w.throwKick
}

func (w *world) startReturn() {
	w.lantern.state = lanternReturns
	w.emit(event{kind: evReturn, at: w.lantern.at})
}

func (w *world) catch() {
	p := w.player.at
	w.lantern = lantern{at: p, prev: p}
	w.emit(event{kind: evCatch, at: p})
}

func (w *world) tickLantern() {
	l := &w.lantern
	l.prev = l.at
	switch l.state {
	case lanternHeld:
		l.at, l.prev = w.player.at, w.player.at
	case lanternFlies:
		w.flyOut()
	case lanternReturns:
		w.flyBack()
	case lanternTaken:
		l.at = w.creatures[l.thief].at
	}
}

func (w *world) flyOut() {
	l := &w.lantern
	next := l.at.step(l.dir)
	if !w.at(next).isOpen() {
		var turns [2]dir
		n := 0
		for _, d := range allDirs {
			if d != l.dir && d != l.dir.back() && w.at(l.at.step(d)).isOpen() {
				turns[n] = d
				n++
			}
		}
		if n != 1 {
			if w.at(next) == cellProp {
				w.breakProp(next, w.throwChain())
			}
			w.startReturn()
			return
		}
		l.dir = turns[0]
		next = l.at.step(l.dir)
		w.emit(event{kind: evTurn, at: l.at, dir: l.dir})
	}
	l.at = next
	l.cells++
	w.touchCell(next)
	if i := w.creatureAt(next); i >= 0 {
		if c := &w.creatures[i]; !w.isThief(c) {
			w.dazzle(c)
			w.startReturn()
			return
		}
	}
	if l.cells >= lanternRange {
		w.startReturn()
	}
}

// touchCell is what the lantern does to a cell that it flies through.
func (w *world) touchCell(p pos) {
	switch w.at(p) {
	case cellWeb:
		w.set(p, cellAir)
		w.emit(event{kind: evBurnWeb, at: p})
	case cellGas:
		w.light(p, w.throwChain())
	}
}

// flyBack moves the lantern one cell on the shortest open way to the player, or straight through the earth if
// there is none.
func (w *world) flyBack() {
	l := &w.lantern
	if l.at == w.player.at {
		w.catch()
		return
	}
	d, ok := w.nextStep(w.playerDists(), l.at)
	next := l.at.step(d)
	if !ok {
		next = l.at
		switch to := w.player.at; {
		case to.x < next.x:
			next.x--
		case to.x > next.x:
			next.x++
		case to.y < next.y:
			next.y--
		default:
			next.y++
		}
	}
	l.at = next
	for _, e := range allDirs {
		if l.prev.step(e) == next {
			l.dir = e
		}
	}
	w.touchCell(next)
	// A Filch there or in the next cell takes it.
	for i := range w.creatures {
		if c := &w.creatures[i]; next != w.player.at && w.canSteal(c) && w.isInReach(c) {
			w.steal(c)
			return
		}
	}
	if next == w.player.at {
		w.catch()
	}
}

// dazzle stops a creature where it is.
func (w *world) dazzle(c *creature) {
	c.mood, c.dazzle, c.gnaws = moodDazzled, dazzleTicks, false
	c.mover = mover{at: c.at, to: c.at}
	w.emit(event{kind: evDazzle, at: c.at, id: c.id})
}

func (w *world) isThief(c *creature) bool {
	return w.lantern.state == lanternTaken && w.lantern.thief == c.id
}

func (w *world) canSteal(c *creature) bool {
	return c.kind == kindFilch && c.mood == moodAwake && c.waits == 0 &&
		(w.lantern.state == lanternFlies || w.lantern.state == lanternReturns)
}

func (w *world) steal(c *creature) {
	w.lantern = lantern{state: lanternTaken, at: c.at, prev: w.lantern.prev, thief: c.id}
	w.emit(event{kind: evSteal, at: c.at, id: c.id})
}

// isInReach reports whether a Filch can take the lantern from where it is: in its own cell, and on the way
// back also from the next one.
func (w *world) isInReach(c *creature) bool {
	d := distance(c.at, w.lantern.at)
	return d == 0 || d == 1 && w.lantern.state == lanternReturns
}

// release lets the lantern fly back from the thief.
func (w *world) release() {
	l := &w.lantern
	at := w.creatures[l.thief].at
	*l = lantern{state: lanternReturns, at: at, prev: at}
}

// takeBack is the touch of a Filch with the lantern: the player has it again, and the Filch is dazzled.
func (w *world) takeBack(c *creature) {
	w.catch()
	w.dazzle(c)
}
