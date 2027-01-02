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

// The Wardens. The world of the level says which one it is: 1 Dimmer, 2 Brine,
// 3 Gloam, 4 Thresher, 5 Rime, 6 Slagg, 7 Gale, 8 the Hush. What Thresher and
// Rime have of their own is the bridge, and that is in the map.

const (
	worldBrine = 2
	worldGloam = 3
	worldSlagg = 6
	worldGale  = 7
	worldHush  = 8

	mouthTicks     = 30 // The mouth is open this long before a ring.
	wardenHitTicks = 20 // A hit shows this long.
)

// ringHeights are the heights of the lower edge of a ring above the bridge, in
// units. The low one is jumped over, below the middle one a small or ducking
// player fits, and below the high one a big one that stands.
var ringHeights = [3]int{0, 13, 28}

// bossState is what an area keeps for its Warden, besides the enemy itself.
type bossState struct {
	breath   int  // Ticks to the next attack, 0 before the first one.
	hop      int  // Ticks on the ground to the next hop.
	turn     int  // Attacks so far.
	burst    int  // Spanners that are left in this attack.
	gap      int  // Ticks to the next spanner.
	outside  int  // Ticks to the next ring from outside of the view.
	lamps    int  // Ticks for which the lamps are out.
	revealed bool // The Hush is an empty bell.
	freed    bool // The bell was freed after the lever.
}

// dark reports whether the lamps are out.
func (w *world) dark() bool { return w.here().boss.lamps > 0 }

// mouthOpen reports whether the Warden is about to breathe a ring.
func (w *world) mouthOpen() bool {
	b := &w.here().boss
	ring, _ := w.nextAttack()
	return ring && b.breath > 0 && b.breath <= mouthTicks
}

// warden returns the index of the Warden that is still on its feet, or -1.
func (a *area) warden() int {
	for i := range a.enemies {
		if e := &a.enemies[i]; e.kind == enemyWarden && (e.state == stateAsleep || e.state == stateWalking) {
			return i
		}
	}
	return -1
}

// updateWarden: walks, hops and, while it is in the view, attacks. The empty
// bell of the Hush only walks and hops.
func (w *world) updateWarden(e *enemy) {
	if e.timer > 0 {
		e.timer--
	}
	w.moveWarden(e)
	b := &w.here().boss
	if b.revealed || e.x-w.scroll >= viewTiles*tileSize {
		b.burst = 0
		return
	}
	if b.burst > 0 {
		if b.gap > 0 {
			b.gap--
		} else {
			w.throwArc(e)
			b.burst, b.gap = b.burst-1, tinkerBurstGap-1
		}
	}
	if b.breath == 0 {
		b.breath = w.attackTicks()
	}
	if b.breath--; b.breath > 0 {
		return
	}
	ring, arcs := w.nextAttack()
	if ring {
		w.breathe(e)
	}
	if arcs {
		b.burst, b.gap = w.rng.between(1, tinkerBurstMax), 0
	}
	b.turn++
	b.breath = w.attackTicks()
}

// moveWarden walks to the left of its start and back, over 4 tiles and not
// past the ends of the bridge, and hops.
func (w *world) moveWarden(e *enemy) {
	a := w.here()
	b := &a.boss
	lo, hi := e.homeX-wardenWalk, e.homeX
	if br := a.def.bridge; br.width > 0 {
		lo = max(lo, br.col*tileSize)
		hi = min(hi, (br.col+br.width)*tileSize-e.w)
	}
	e.vx = e.dir * w.speed(wardenSpeed)
	if _, hit := a.moveX(&e.body); hit {
		e.dir = -e.dir
	}
	switch {
	case e.x <= lo:
		e.dir = 1
	case e.x >= hi:
		e.dir = -1
	}
	// phase is 1 in the air.
	if e.phase == 0 && a.supported(&e.body) {
		if b.hop == 0 {
			b.hop = w.rng.between(wardenHopMin, wardenHopMax)
		}
		if b.hop--; b.hop > 0 {
			return
		}
		e.vy = -wardenHop
		if w.lv.world == worldBrine {
			e.vy = -brineHop
		}
	}
	e.phase = 1
	if landed, _ := a.moveY(&e.body); landed {
		e.phase = 0
		w.emit(evWardenHop, e.midX(), e.y, 0, 0)
		return
	}
	e.fall(enemyGravity, enemyMaxFall)
}

// attackTicks is the time between two attacks.
func (w *world) attackTicks() int {
	if w.lv.world == worldSlagg {
		return w.rng.between(tinkerThrowMin, tinkerThrowMax)
	}
	return dimmerRingTicks
}

// nextAttack says what the next attack is made of.
func (w *world) nextAttack() (ring, arcs bool) {
	switch w.lv.world {
	case worldSlagg:
		return false, true
	case worldGale:
		ring = w.here().boss.turn%2 == 0
		return ring, !ring
	case worldHush:
		return true, true
	}
	return true, false
}

// towardPlayer is the direction from the enemy to the player.
func (w *world) towardPlayer(e *enemy) int {
	if w.p.midX() > e.midX() {
		return 1
	}
	return -1
}

// breathe lets a ring start at the Warden, at one of three heights.
func (w *world) breathe(e *enemy) {
	floor := e.homeY
	if br := w.here().def.bridge; br.width > 0 {
		floor = br.row * tileSize
	}
	dir, h := w.towardPlayer(e), w.rng.between(0, len(ringHeights)-1)
	x := e.x - ringWidth
	if dir > 0 {
		x = e.x + e.w
	}
	w.addRing(x, floor-ringHeights[h]*unit, dir, h)
}

// addRing adds a ring of silence with its lower edge at y.
func (w *world) addRing(x, y, dir, height int) {
	s := shot{kind: shotRing}
	s.x, s.y, s.w, s.h, s.vx = x, y, ringWidth, ringHeight, dir*ringSpeed
	a := w.here()
	a.shots = append(a.shots, s)
	w.emit(evRing, s.midX(), y, dir, height)
	if w.lv.world == worldGloam {
		// updateCastle counts one off in the same tick.
		a.boss.lamps = lampsOutTicks + 1
		w.emit(evLampsOut, s.midX(), y, lampsOutTicks, 0)
	}
}

// ringsFromOutside sends rings at the height of the player from 12 tiles before
// the bridge on, as long as the Warden is right of the view.
func (w *world) ringsFromOutside() {
	a := w.here()
	br, b := a.def.bridge, &a.boss
	if br.width == 0 || w.lv.world == worldSlagg || b.revealed || w.p.midX() < (br.col-ringStartTiles)*tileSize {
		return
	}
	i := a.warden()
	if i < 0 || a.enemies[i].x-w.scroll < viewTiles*tileSize {
		return
	}
	if b.outside > 0 {
		b.outside--
		return
	}
	b.outside = dimmerRingTicks - 1
	y := w.p.y - w.p.h/2 + ringHeight/2
	w.addRing(w.scroll+viewTiles*tileSize, y, -1, min(max((br.row*tileSize-y)/tileSize, 0), 2))
}

// throwArc throws a spanner in an arc toward the player, near or far.
func (w *world) throwArc(e *enemy) {
	dir := w.towardPlayer(e)
	s := shot{kind: shotSpanner}
	s.w, s.h = shotSize, shotSize
	s.x, s.y = e.midX()-s.w/2, e.y-e.h
	s.vx, s.vy = dir*w.rng.between(spannerSpeedX, 2*spannerSpeedX), -spannerJump
	a := w.here()
	a.shots = append(a.shots, s)
	w.emit(evSpanner, s.midX(), s.y, dir, 0)
}

// sparkHitsWarden counts a spark. The fifth one beats the Warden, which falls
// out of the picture; the bridge stays, and the lever ends the level. The Hush
// is not beaten: it turns out to be an empty bell, which only the lever drops.
func (w *world) sparkHitsWarden(e *enemy) {
	b := &w.here().boss
	if b.revealed {
		return
	}
	e.n++
	e.timer = wardenHitTicks // For the view.
	w.emit(evWardenHit, e.midX(), e.y, max(wardenSparks-e.n, 0), 0)
	if e.n < wardenSparks {
		return
	}
	b.lamps, b.burst, b.breath = 0, 0, 0
	if w.lv.world == worldHush {
		b.revealed = true
		w.emit(evReveal, e.midX(), e.y, 0, 0)
		return
	}
	w.flip(e, sign(e.midX()-w.p.midX()))
	w.emit(evWardenFall, e.midX(), e.y, 0, 0)
	w.addPoints(wardenPoints, e.midX(), e.y)
}

// updateRing: a ring of silence flies straight, also through walls.
func (w *world) updateRing(s *shot) { s.x += s.vx }
