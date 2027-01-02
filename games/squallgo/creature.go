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

// The creatures: the way in, the dives, the return, and what they leave behind.

func creatureBox(c *creature) rect { return boxAt(c.pos, creatureW[c.kind], creatureH[c.kind]) }

// inField reports that the center of a creature is on the field.
func inField(p vec) bool {
	return p.x >= 0 && p.x < toFix(fieldW) && p.y >= 0 && p.y < toFix(fieldH)
}

func (w *world) stepCreatures() {
	push := fix(0)
	for i := range w.creatures {
		c := &w.creatures[i]
		old := c.pos
		switch c.state {
		case stWaiting:
			if w.phase != phCard && w.phase != phOver {
				if c.brain.delay <= 0 {
					c.state, c.timer = stArriving, 0
				}
				c.brain.delay--
			}
			continue
		case stArriving:
			w.arrive(c)
			w.entryShot(c)
		case stSlot:
			continue // Moved by placeSlots.
		case stWarning:
			wait := warnTicks
			if c.kind == hailback {
				wait = warnHailback
			}
			if c.timer >= wait {
				w.startDive(c)
			}
			continue
		case stDiving:
			w.dive(c)
		case stReturning:
			w.fly(c)
		}
		c.vel = vec{c.pos.x - old.x, c.pos.y - old.y}
		if w.gusts(c) {
			if !c.brain.gusting {
				w.emit(evGust, c.pos, event{creature: c.kind})
			}
			c.brain.gusting = true
			if w.skiff.x < c.pos.x {
				push -= perTick(gustPush)
			} else {
				push += perTick(gustPush)
			}
		} else {
			c.brain.gusting = false
		}
	}
	w.skiff.push = min(max(push, -perTick(gustPush)), perTick(gustPush))
	for i := range w.creatures {
		c := &w.creatures[i]
		c.hidden = w.inFog(c.pos)
	}
}

// gusts reports that a creature pushes the skiff.
func (w *world) gusts(c *creature) bool {
	return c.kind == gustling && c.state == stDiving && w.skiff.alive &&
		c.pos.y > toFix(gustBelow) && absFix(c.pos.x-w.skiff.x) <= toFix(gustReach)
}

// inFog reports that a point is behind fog and outside of the beam.
func (w *world) inFog(p vec) bool {
	if w.beamW > 0 && absFix(p.x-w.beamX) <= toFix(w.beamW)/2 {
		return false
	}
	for _, f := range w.fogs {
		if absFix(p.x-f.pos.x) <= toFix(f.w)/2 && absFix(p.y-f.pos.y) <= toFix(f.h)/2 {
			return true
		}
	}
	return false
}

// arrive moves a creature on the path of its squad, and from its end to its slot.
func (w *world) arrive(c *creature) {
	p := &paths[c.brain.path]
	c.brain.dist += perTick(pathSpeed)
	if c.brain.dist < p.length() {
		c.pos = p.at(c.brain.dist)
		return
	}
	w.fly(c)
}

// fly moves a creature toward its slot, and lets it sit down there.
func (w *world) fly(c *creature) {
	p, there := toward(c.pos, w.slotPos(c), perTick(returnSpeed))
	c.pos = p
	if !there {
		return
	}
	c.state, c.timer = stSlot, 0
	if c.squad >= 0 && c.squad < len(w.squads) {
		w.squads[c.squad].arrived = true
	}
}

// sendBack ends a dive.
func (w *world) sendBack(c *creature) {
	c.state, c.timer, c.glow = stReturning, 0, false
	c.brain.gusting = false
}

func (w *world) startDive(c *creature) {
	c.state, c.timer = stDiving, 0
	b := &c.brain
	b.start, b.theta, b.heading, b.lineX, b.fired, b.shots = c.pos, 0, 0, c.pos.x, 0, 0
	if b.side == 0 {
		b.side = sideOf(c.pos.x < w.eye.x)
	}
	b.shots = w.shotsOfDive(c.kind)
	if c.glow {
		b.shots += crownShots
	}
	if c.kind == gustling {
		b.lineX = w.skiff.x
	}
	w.emit(evDive, c.pos, event{creature: c.kind})
}

// steer turns a diver toward the skiff. Below steerFloor it keeps its course.
func (w *world) steer(c *creature) {
	if !w.skiff.alive || c.pos.y >= toFix(steerFloor) {
		return
	}
	step := degrees(steerPerSec) / tickRate
	if w.overloaded {
		step = step * overloadSteer / 100
	}
	b := &c.brain
	dx := int64(w.skiff.x - b.lineX)
	dy := int64(toFix(skiffY) - c.pos.y)
	cross := dx*int64(cosine(b.heading)) - dy*int64(sine(b.heading))
	if cross > 0 {
		b.heading += step
	} else if cross < 0 {
		b.heading -= step
	}
	b.heading = min(max(b.heading, -degrees(steerMax)), degrees(steerMax))
}

func (w *world) dive(c *creature) {
	s := w.st.difficulty
	b := &c.brain
	lo, hi := toFix(creatureW[c.kind]/2), toFix(fieldW-creatureW[c.kind]/2)-1
	switch c.kind {
	case drizzlet:
		v := diveSpeed(drizzletSpeed, s)
		w.steer(c)
		b.lineX = min(max(b.lineX+scale(v, sine(b.heading)), lo), hi)
		b.theta += turnFull / slalomTicks
		c.pos.x = b.lineX + scale(toFix(slalomDots*b.side), sine(b.theta))
		c.pos.y += scale(v, cosine(b.heading))
	case gustling:
		v := diveSpeed(gustlingSpeed, s)
		if w.skiff.alive && c.pos.y < toFix(steerFloor) {
			aim := perTick(loopAim)
			if w.overloaded {
				aim = aim * overloadSteer / 100
			}
			b.lineX += min(max(w.skiff.x-b.lineX, -aim), aim)
		}
		deep := max(toFix(steerFloor)-b.start.y, toFix(8))
		round := fix(355 * int64(toFix(loopBulge)+deep/2) / 113) // Half of the way around.
		b.theta += int32(int64(v) * turnHalf / int64(round))
		theta := min(b.theta, turnFull)
		half := (unit - cosine(theta)) / 2
		c.pos.x = b.start.x + scale(b.lineX-b.start.x, half) + scale(toFix(loopBulge*b.side), sine(theta))
		c.pos.y = b.start.y + scale(deep, half)
		if b.theta >= turnFull {
			b.side = 0
			w.sendBack(c)
		}
	case murk:
		v := diveSpeed(murkSpeed, s)
		w.steer(c)
		c.pos.x += scale(v, sine(b.heading))
		b.lineX = c.pos.x
		depth := toFix(murkDepth)
		c.pos.y += min(max(depth-c.pos.y, -v), v)
		if c.pos.y == depth {
			pos := vec{min(max(c.pos.x, lo), hi), depth}
			w.fogs = append(w.fogs, fogBank{pos: pos, w: fogW, h: fogH, left: fogTicks})
			w.emit(evFog, pos, event{creature: murk})
			w.sendBack(c)
		}
	case hailback:
		c.pos.y += diveSpeed(hailbackSpeed, s)
	}
	c.pos.x = min(max(c.pos.x, lo), hi)
	w.diverShoots(c)
	if c.state == stDiving && c.pos.y >= toFix(fieldH+creatureH[c.kind]/2) {
		c.pos.y = -toFix(creatureH[c.kind] / 2)
		b.side = 0
		w.sendBack(c)
	}
}

// diverShoots fires the shots of a dive, as far as the limits allow.
func (w *world) diverShoots(c *creature) {
	b := &c.brain
	if c.state != stDiving || b.shots == 0 || c.timer < firstShotAfter+betweenShots*b.fired {
		return
	}
	if c.pos.y >= toFix(shotFloor) {
		b.shots = 0
		return
	}
	s := w.st.difficulty
	if w.still > 0 || w.shotWait > 0 || len(w.enemyShots) >= maxEnemyShots(s) {
		return
	}
	b.shots--
	b.fired++
	w.addEnemyShot(c.pos, w.aimedShot(c.pos))
}

// entryShot lets a creature of a storm shoot on its way in.
func (w *world) entryShot(c *creature) {
	s := w.st.difficulty
	if w.st.kind != stageStorm || c.timer == 0 || c.timer%entryShotAfter != 0 || c.timer > 2*entryShotAfter {
		return
	}
	if !w.skiff.alive || !inField(c.pos) || c.pos.y >= toFix(shotFloor) || w.random(100) >= entryPercent(s) {
		return
	}
	if w.still > 0 || w.shotWait > 0 || len(w.enemyShots) >= maxEnemyShots(s) {
		return
	}
	w.addEnemyShot(c.pos, w.aimedShot(c.pos))
}

// shotsOfDive is diveShots in a storm. In a boss fight only a Drizzlet shoots, once.
func (w *world) shotsOfDive(k creatureKind) int {
	if w.st.kind != stageBoss {
		return diveShots(k, w.st.difficulty)
	}
	if k == drizzlet {
		return 1
	}
	return 0
}

// aimedShot returns the speed of a shot that leans toward the skiff.
func (w *world) aimedShot(p vec) vec {
	if w.st.kind == stageBoss {
		return vec{0, fanSpeed(w.st.difficulty)} // Straight down, and slower.
	}
	v := enemyShotSpeed(w.st.difficulty)
	most := v * fix(aimPercent(w.st.difficulty)) / 100
	lean := fix(int64(w.skiff.x-p.x) * int64(v) / int64(max(toFix(skiffY)-p.y, fixOne)))
	return vec{min(max(lean, -most), most), v}
}

// addEnemyShot starts a shot that destroys the skiff.
func (w *world) addEnemyShot(pos, vel vec) {
	w.enemyShots = append(w.enemyShots, shot{pos: pos, vel: vel})
	w.shotWait = enemyShotGap
	w.emit(evEnemyShot, pos, event{})
}

// breakHail drops the three pieces of a Hailback.
func (w *world) breakHail(p vec) {
	v := perTick(hailSpeed)
	for _, a := range [3]int32{-degrees(hailAngle), 0, degrees(hailAngle)} {
		w.hail = append(w.hail, hailstone{pos: p, vel: vec{scale(v, sine(a)), scale(v, cosine(a))}})
	}
	w.emit(evHailBreak, p, event{creature: hailback})
}

// stepEnemy moves the enemy shots and the hail.
func (w *world) stepEnemy() {
	sea := toFix(seaY + 1)
	n := 0
	for _, s := range w.enemyShots {
		s.pos.x += s.vel.x
		s.pos.y += s.vel.y
		if s.pos.y < sea {
			w.enemyShots[n] = s
			n++
		}
	}
	w.enemyShots = w.enemyShots[:n]
	n = 0
	for _, h := range w.hail {
		h.pos.x += h.vel.x
		h.pos.y += h.vel.y
		if h.pos.y < sea {
			w.hail[n] = h
			n++
		}
	}
	w.hail = w.hail[:n]
}

// points returns what a creature is worth now.
func points(c *creature) int {
	switch c.state {
	case stArriving, stDiving, stReturning:
		return divePoints[c.kind]
	}
	return ringPoints[c.kind]
}

// kill removes creature i with its points. place is its place in a bolt, 0 for a shot.
func (w *world) kill(i, place int) {
	c := w.creatures[i]
	p := points(&c) * max(place, 1)
	w.emit(evKill, c.pos, event{creature: c.kind, points: p, n: place})
	w.remove(i)
	w.addScore(p)
	if c.kind == hailback && c.state == stDiving {
		w.breakHail(c.pos)
	}
}

// remove takes creature i out of the world.
func (w *world) remove(i int) {
	c := w.creatures[i]
	w.creatures = append(w.creatures[:i], w.creatures[i+1:]...)
	if c.kind == stormcrown && w.st.crown {
		w.crownDead, w.still, w.crownUp = true, crownStill, 0
		w.emit(evCrownKilled, c.pos, event{creature: stormcrown})
	}
	if c.squad >= 0 && c.squad < len(w.squads) {
		q := &w.squads[c.squad]
		if q.left--; q.left == 0 && !q.arrived {
			w.emit(evSquadBonus, c.pos, event{points: squadPoints})
			w.addScore(squadPoints)
		}
	}
}
