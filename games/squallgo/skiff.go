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

// skiffPos returns the center of the skiff.
func (w *world) skiffPos() vec { return vec{w.skiff.x, toFix(skiffY)} }

// skiffBox returns the box of the skiff that can be hit.
func (w *world) skiffBox() rect { return boxAt(w.skiffPos(), skiffHitW, skiffHitH) }

// vulnerable reports that a hit destroys the skiff now.
func (w *world) vulnerable() bool { return w.skiff.alive && w.skiff.safe == 0 && !w.lost }

// stepSkiff moves the skiff. The push of the Gustlings is the one of the last tick.
func (w *world) stepSkiff(in action) {
	s := &w.skiff
	if !s.alive {
		return
	}
	full := perTick(skiffSpeed)
	want := fix(min(max(in.dir, -1), 1)) * full
	accel := (full + skiffAccel - 1) / skiffAccel
	if s.vx < want {
		s.vx = min(s.vx+accel, want)
	} else {
		s.vx = max(s.vx-accel, want)
	}
	lo, hi := toFix(skiffW/2), toFix(fieldW-skiffW/2)-1
	s.x += s.vx + s.push
	if s.x <= lo || s.x >= hi {
		s.x, s.vx = min(max(s.x, lo), hi), 0
	}
}

// stepShots moves the shots of the skiff and fires a new one.
func (w *world) stepShots(in action) {
	n := 0
	for _, s := range w.shots {
		s.pos.y += s.vel.y
		if s.pos.y > toFix(-shotH) {
			w.shots[n] = s
			n++
		}
	}
	w.shots = w.shots[:n]
	s := &w.skiff
	if !in.fire || !s.alive || s.cooldown > 0 || len(w.shots) >= maxShots {
		return
	}
	s.cooldown = w.shotPause()
	p := vec{s.x, toFix(mastY)}
	w.shots = append(w.shots, shot{pos: p, vel: vec{0, -perTick(shotSpeed)}})
	w.emit(evShot, p, event{})
}

// shotPause is the time from one shot to the next.
func (w *world) shotPause() int {
	if w.st.kind == stageBoss {
		return bossShotGap
	}
	return shotGap
}

// checkLost takes a life if the skiff was hit, and brings a new skiff later.
func (w *world) checkLost() {
	s := &w.skiff
	if w.lost {
		pos := w.skiffPos()
		s.alive, s.gone, s.sparks, s.vx, s.push = false, 0, 0, 0, 0
		w.lives--
		w.emit(evSkiffLost, pos, event{n: w.lives})
		w.endOverload()
		return
	}
	if s.alive {
		return
	}
	if s.gone++; s.gone < lostTicks {
		return
	}
	if w.lives <= 0 {
		w.setPhase(phOver)
		w.emit(evOver, w.skiffPos(), event{})
		return
	}
	w.calmDown()
	*s = skiff{x: toFix(fieldW / 2), alive: true, safe: safeTicks}
	w.emit(evSkiffNew, w.skiffPos(), event{})
}

// calmDown sends the divers back and removes all shots, before a new skiff comes.
func (w *world) calmDown() {
	for i := range w.creatures {
		c := &w.creatures[i]
		switch c.state {
		case stWarning:
			c.state, c.timer, c.glow = stSlot, 0, false
		case stDiving:
			w.sendBack(c)
		}
	}
	w.shots, w.enemyShots, w.hail = w.shots[:0], w.enemyShots[:0], w.hail[:0]
	w.threats = w.threats[:0]
	w.diveWait = 0
}

// hits finds what the shots and the skiff ran into.
func (w *world) hits() {
	n := 0
	for _, s := range w.shots {
		if !w.shotHits(s) {
			w.shots[n] = s
			n++
		}
	}
	w.shots = w.shots[:n]
	if !w.vulnerable() {
		return
	}
	box := w.skiffBox()
	for _, s := range w.enemyShots {
		if boxAt(s.pos, enemyW, enemyH).hits(box) {
			w.lost = true
		}
	}
	for _, h := range w.hail {
		if boxAt(h.pos, hailW, hailH).hits(box) {
			w.lost = true
		}
	}
	if w.bossHits(box) {
		w.lost = true
	}
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.state != stWaiting && creatureBox(c).hits(box) {
			w.lost = true
			w.emit(evKill, c.pos, event{creature: c.kind})
			w.remove(i)
			break
		}
	}
}

// shotHits lets a shot hit the lowest creature in its way, or a boss.
func (w *world) shotHits(s shot) bool {
	box := boxAt(s.pos, shotW, shotH)
	best := -1
	for i := range w.creatures {
		c := &w.creatures[i]
		if c.state != stWaiting && creatureBox(c).hits(box) && (best < 0 || c.pos.y > w.creatures[best].pos.y) {
			best = i
		}
	}
	if best < 0 {
		return w.bossShot(box)
	}
	c := &w.creatures[best]
	if c.health--; c.health > 0 {
		c.flash = flashTicks
		w.emit(evHit, c.pos, event{creature: c.kind})
		return true
	}
	n := 1
	if c.kind == stormcrown {
		n = crownSparks
	}
	w.dropSparks(c.pos, n)
	w.kill(best, 0)
	return true
}
