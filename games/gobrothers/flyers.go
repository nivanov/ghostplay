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

// Skips, Tinkers, the Magpie and burrs.

// updateSkip: slate ones hop forward, amber ones go up and down in the air
// over 4 tiles, with their start as the lowest point.
func (w *world) updateSkip(e *enemy) {
	if e.kind == enemySkipAmber {
		e.phase = (e.phase + 1) % skipFlyPeriod
		deg := e.phase * 360 / skipFlyPeriod
		y := e.homeY - skipFlyPeak/2*(sineOne-cosine(deg))/sineOne
		e.vy = y - e.y
		e.y = y
		return
	}
	a := w.here()
	if e.vy >= 0 && (a.supported(&e.body) || w.onLiftTop(&e.body)) {
		e.vy = -skipHopSpeed
		w.emit(evSkipHop, e.midX(), e.y, 0, 0)
	}
	e.vx = e.dir * w.speed(enemySpeed)
	if _, hit := a.moveX(&e.body); hit {
		e.dir = -e.dir
	}
	if landed, _ := a.moveY(&e.body); !landed {
		e.fall(enemyGravity, enemyMaxFall)
	}
}

// updateTinker walks over 2 tiles, hops between platforms and throws spanners
// at the player. After 30 seconds it walks toward the player. e.dir is where it
// looks, e.pace where it walks, e.phase the height that a hop ends at (0 on the
// ground) and e.n the spanners that are left in a row.
func (w *world) updateTinker(e *enemy) {
	e.age++
	e.dir = 1
	if w.p.midX() < e.midX() {
		e.dir = -1
	}
	if e.timer--; e.timer <= 0 {
		if e.n == 0 {
			e.n = w.rng.between(1, tinkerBurstMax)
		}
		w.throwSpanner(e.midX(), e.y-e.h, e.dir)
		e.timer = tinkerBurstGap
		if e.n--; e.n == 0 {
			e.timer = w.rng.between(tinkerThrowMin, tinkerThrowMax)
		}
	}
	a := w.here()
	if e.phase != 0 {
		// A hop goes through the platforms.
		e.y += e.vy
		e.fall(enemyGravity, enemyMaxFall)
		if e.vy > 0 && e.y >= e.phase {
			e.y, e.vy, e.phase = e.phase, 0, 0
		}
		return
	}
	if !a.supported(&e.body) && !w.onLiftTop(&e.body) {
		if landed, _ := a.moveY(&e.body); !landed {
			e.fall(enemyGravity, enemyMaxFall)
		}
		return
	}
	seeks := e.age > tinkerSeekTicks
	if !seeks {
		if e.clock--; e.clock <= 0 {
			e.clock = w.rng.between(tinkerHopMin, tinkerHopMax)
			if w.tinkerHop(e) {
				return
			}
		}
	}
	speed := w.speed(enemySpeed)
	if seeks {
		e.pace = e.dir
	} else {
		front := e.x + e.w - 1 + speed
		if e.pace < 0 {
			front = e.x - speed
		}
		left, right := e.homeX-tinkerWalk/2, e.homeX+tinkerWalk/2
		if e.pace < 0 && e.x-speed < left || e.pace > 0 && e.x+speed > right ||
			!a.tileAt(front>>16, e.y>>16).solid() {
			e.pace = -e.pace
			return
		}
	}
	e.vx = e.pace * speed
	if _, hit := a.moveX(&e.body); hit && !seeks {
		e.pace = -e.pace
	}
}

// tinkerHop starts a hop to another platform above or below, if there is one.
func (w *world) tinkerHop(e *enemy) bool {
	a := w.here()
	floor := e.y >> 16
	var found [2 * tinkerHopRows]int
	n := 0
	for row := max(floor-tinkerHopRows, 2); row <= min(floor+tinkerHopRows, rows-1); row++ {
		if row != floor && a.solidRow(e.x, e.w, row) && !a.solidIn(e.x, row*tileSize, e.w, e.h) {
			found[n] = row
			n++
		}
	}
	if n == 0 {
		return false
	}
	e.phase = found[w.rng.between(0, n-1)] * tileSize
	e.vx, e.vy = 0, -tinkerHopDown
	if e.phase < e.y {
		e.vy = -jumpTo(e.y-e.phase+tinkerHopClear, enemyGravity)
	}
	return true
}

// updateMagpie flies at the height of its start, follows the player and drops
// burrs. e.phase is 1 when it leaves, e.clock counts to the next burr and e.n
// is the end of the level.
func (w *world) updateMagpie(e *enemy) {
	if e.phase == 0 && w.p.midX() >= e.n-magpieLeave {
		e.phase = 1
	}
	if e.phase == 1 {
		e.dir, e.vx, e.vy = -1, -magpieExitX, -magpieExitY
		e.x += e.vx
		e.y += e.vy
		if e.y < 0 {
			e.state = stateGone
		}
		return
	}
	a := w.here()
	e.vx = min(max((w.p.midX()+w.p.vx*magpieLead-e.midX())/magpieEase, -magpieSpeed), magpieSpeed)
	e.x = min(max(e.x+e.vx, w.scroll-magpieBehind, 0), a.def.width*tileSize-e.w)
	e.dir = 1
	if w.p.midX() < e.midX() {
		e.dir = -1
	}
	if e.clock++; e.clock < magpieDrop {
		return
	}
	e.clock = 0
	burrs := 0
	for _, o := range a.enemies {
		if o.kind == enemyBurr && o.alive() {
			burrs++
		}
	}
	info := &enemyInfos[enemyBurr]
	x, y := e.midX()-info.w*unit/2, e.y
	if burrs >= magpieMaxBurrs || a.solidIn(x, y, info.w*unit, info.h*unit) {
		return
	}
	w.emit(evMagpie, e.midX(), e.y, 0, 0)
	w.addEnemy(enemyBurr, x, y, e.dir)
}

// awaitMagpie brings the next Magpie, from the right of the view, unless the
// player is near the end of the level.
func (w *world) awaitMagpie(e *enemy) {
	if e.timer--; e.timer > 0 {
		return
	}
	if w.p.midX() >= e.n-magpieLeave {
		e.state = stateGone
		return
	}
	e.state = stateWalking
	e.x, e.y = min(w.scroll+viewTiles*tileSize, w.here().def.width*tileSize-e.w), e.homeY
	e.vx, e.vy, e.phase, e.clock = 0, 0, 0, 0
}

// updateBurr falls, and then rolls toward where the player was when it landed.
// e.phase is 1 after the landing.
func (w *world) updateBurr(e *enemy) {
	a := w.here()
	if e.phase == 1 {
		w.walk(e, w.speed(burrSpeed))
		return
	}
	if !a.supported(&e.body) {
		if landed, _ := a.moveY(&e.body); !landed {
			e.fall(enemyGravity, enemyMaxFall)
			return
		}
	}
	e.phase, e.dir = 1, 1
	if w.p.midX() < e.midX() {
		e.dir = -1
	}
	w.emit(evBurrLand, e.midX(), e.y, 0, 0)
}
