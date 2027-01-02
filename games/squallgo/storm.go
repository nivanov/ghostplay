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

// The storm: the eye, the rings, the order of a stage and the choice of dives.

// startStorm puts all creatures of the stage into the world. The squads wait.
func (w *world) startStorm() {
	st := w.st
	w.eye = vec{toFix(eyeX), toFix(eyeY)}
	for _, q := range st.squads {
		w.slots[q.ring] += len(q.kinds)
	}
	for r, n := range w.slots {
		if n > 0 {
			w.rings[r], w.ringsY[r] = st.radiusX[r], st.radiusY[r]
		}
	}
	if st.crown {
		// The crown comes in last, when the rings are there to cover it.
		last := 0
		for _, q := range st.squads {
			last = max(last, q.start+(len(q.kinds)-1)*q.gap)
		}
		c := w.addCreature(stormcrown, -1, 0, -1)
		c.state = stWaiting
		c.brain.path, _ = pathIndex("dive-in-left")
		c.brain.delay = last + crownAfter
		c.pos = paths[c.brain.path].at(0)
	}
	var next [3]int
	for i, q := range st.squads {
		for j, k := range q.kinds {
			c := w.addCreature(k, q.ring, next[q.ring], i)
			next[q.ring]++
			c.state = stWaiting
			c.brain.path = q.path
			c.brain.delay = q.start + j*q.gap
			c.pos = paths[q.path].at(0)
		}
		w.squads = append(w.squads, squadState{left: len(q.kinds)})
	}
	w.turnRings()
	w.placeSlots()
}

// addCreature adds a creature in its slot, or in the eye for ring -1. The
// pointer is valid until the next creature is added or removed.
func (w *world) addCreature(k creatureKind, ring, slot, squad int) *creature {
	w.nextID++
	c := creature{id: w.nextID, kind: k, state: stSlot, health: creatureHealth[k], ring: ring, slot: slot, squad: squad}
	c.pos = w.slotPos(&c)
	w.creatures = append(w.creatures, c)
	return &w.creatures[len(w.creatures)-1]
}

// slotPos returns the place of a creature in the storm now.
func (w *world) slotPos(c *creature) vec {
	r := c.ring
	if r < 0 || w.slots[r] == 0 {
		return w.eye
	}
	a := w.turned[r] + int32(c.slot*turnFull/w.slots[r])
	if w.boss == bossEye {
		// The rings of the Eye are rectangles. Their sides are a picture or more
		// apart, so no two Drizzlets overlap and none covers the eye.
		co, si := int64(cosine(a)), int64(sine(a))
		m := max(co, -co, si, -si)
		return vec{w.eye.x + fix(int64(w.rings[r])*co/m), w.eye.y + fix(int64(w.ringsY[r])*si/m)}
	}
	return vec{w.eye.x + scale(w.rings[r], cosine(a)), w.eye.y + scale(w.ringsY[r], sine(a))}
}

// placeSlots moves the creatures that sit in the storm along with it.
func (w *world) placeSlots() {
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.state == stSlot || c.state == stWarning {
			p := w.slotPos(c)
			c.vel = vec{p.x - c.pos.x, p.y - c.pos.y}
			c.pos = p
		}
	}
}

// turnRings sets the eye and the angles of the rings from how far they have turned.
func (w *world) turnRings() {
	st := w.st
	w.eye.x = toFix(eyeX) + scale(toFix(st.drift), sine(int32(w.driftTime%driftTicks*turnFull/driftTicks)))
	for r := range w.turned {
		a := int32(w.spin[r] >> 8)
		if st.step[r] && w.slots[r] > 0 {
			// Rest for three quarters of a slot, then jump to the next one.
			slot := int32(turnFull / w.slots[r])
			in := a % slot
			a += max(0, in-slot*3/4)*4 - in
		}
		dir := ringDir[r]
		if st.turn[r] < 0 {
			dir = -dir
		}
		w.turned[r] = int32(dir)*a + st.offset[r]
	}
}

func (w *world) stepStorm() {
	st := w.st
	if w.beamW > 0 {
		// The beam goes to the right and back.
		t := w.time % (2 * beamTicks)
		if t > beamTicks {
			t = 2*beamTicks - t
		}
		w.beamX = toFix(fieldW) * fix(t) / beamTicks
	}
	if w.still > 0 {
		if w.still--; w.still == 0 {
			w.emit(evCrownResume, w.eye, event{})
		}
	} else {
		w.driftTime++
		for r, t := range st.turn {
			rate := int64(turnFull*256) / int64(max(t, -t, 1))
			if w.phase == phAttack && st.kind == stageStorm && len(w.creatures) <= fewLeft {
				rate *= 2
			}
			if w.crownDead {
				rate = rate * 3 / 2
			}
			w.spin[r] = (w.spin[r] + rate) % (turnFull * 256)
			if st.step[r] && w.slots[r] > 0 {
				// A ring in steps must not lose its place at the wrap.
				w.spin[r] %= int64(turnFull/w.slots[r]*w.slots[r]) * 256
			}
		}
	}
	w.turnRings()
	w.placeSlots()
	if st.kind != stageStorm {
		return
	}
	switch w.phase {
	case phArrive:
		if w.allArrived() || w.timer >= w.firstStart()+arriveTicks {
			w.setPhase(phAttack)
			w.emit(evAttackBegins, w.eye, event{})
		}
	case phAttack:
		if st.bell > 0 && w.timer%st.bell == 0 {
			w.emit(evBell, w.eye, event{})
		}
		w.stepCrown()
		w.stepDives()
	}
}

func (w *world) firstStart() int {
	first := 0
	for i, q := range w.st.squads {
		if i == 0 || q.start < first {
			first = q.start
		}
	}
	return first
}

func (w *world) allArrived() bool {
	for i := range w.creatures {
		if s := w.creatures[i].state; s == stWaiting || s == stArriving {
			return false
		}
	}
	return true
}

func (w *world) creatureIndex(id int) int {
	for i := range w.creatures {
		if w.creatures[i].id == id {
			return i
		}
	}
	return -1
}

// stepCrown lets the Stormcrown choose the next diver.
func (w *world) stepCrown() {
	crown := -1
	for i := range w.creatures {
		if w.creatures[i].kind == stormcrown && w.creatures[i].state == stSlot {
			crown = i
		}
	}
	if crown < 0 || w.still > 0 {
		w.crownUp = 0
		return
	}
	for i := range w.creatures {
		if w.creatures[i].glow {
			w.crownUp = 0
			return
		}
	}
	w.crownTimer++
	w.crownUp = min(w.crownTimer*(crownPointsLit+1)/crownEvery, crownPointsLit)
	if w.crownTimer < crownEvery {
		return
	}
	if i := w.pick(func(c *creature) bool { return true }); i >= 0 {
		w.creatures[i].glow = true
		w.crownTimer, w.crownUp = 0, 0
		w.emit(evCrownChooses, w.creatures[i].pos, event{creature: w.creatures[i].kind})
	}
}

// pick returns a random creature that is free to dive and fits, or -1.
func (w *world) pick(fits func(*creature) bool) int {
	free := func(c *creature) bool { return c.state == stSlot && c.kind != stormcrown && fits(c) }
	n := 0
	for i := range w.creatures {
		if free(&w.creatures[i]) {
			n++
		}
	}
	if n == 0 {
		return -1
	}
	n = w.random(n)
	for i := range w.creatures {
		if free(&w.creatures[i]) {
			if n == 0 {
				return i
			}
			n--
		}
	}
	return -1
}

// divers returns the number of creatures that are out of the storm for a dive.
func (w *world) divers() int {
	n := 0
	for i := range w.creatures {
		if s := w.creatures[i].state; s == stWarning || s == stDiving || s == stReturning {
			n++
		}
	}
	return n
}

// diverLimit returns how many may dive at the same time.
func (w *world) diverLimit() int {
	if len(w.creatures) <= fewLeft {
		return len(w.creatures)
	}
	return maxDivers(w.st.difficulty)
}

func (w *world) stepDives() {
	st := w.st
	w.diveWait++
	if w.still > 0 || w.diveWait < diveInterval(st.difficulty) {
		return
	}
	if st.bell > 0 && w.timer%st.bell != 0 {
		return
	}
	free := w.diverLimit() - w.divers()
	if free <= 0 {
		return
	}
	i := -1
	for j := range w.creatures {
		if c := &w.creatures[j]; c.glow && c.state == stSlot {
			i = j
		}
	}
	if i < 0 {
		i = w.pick(func(*creature) bool { return true })
	}
	if i < 0 {
		return
	}
	w.diveWait = 0
	w.warn(&w.creatures[i])
	if !st.pairs || w.creatures[i].kind != gustling || free < 2 {
		return
	}
	// A second Gustling comes from the other side.
	left := w.creatures[i].pos.x < w.eye.x
	if j := w.pick(func(c *creature) bool { return c.kind == gustling && (c.pos.x < w.eye.x) != left }); j >= 0 {
		w.creatures[i].brain.side = sideOf(left)
		w.creatures[j].brain.side = sideOf(!left)
		w.warn(&w.creatures[j])
	}
}

func sideOf(left bool) int {
	if left {
		return -1
	}
	return 1
}

// warn starts the warning of a dive.
func (w *world) warn(c *creature) {
	c.state, c.timer = stWarning, 0
	w.emit(evWarning, c.pos, event{creature: c.kind})
}
