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

// lift is a moving platform. x is its left edge and y its upper edge, in subs.
// vx and vy are how far it went in the last tick. A lift is not solid: one can
// only stand on it. A view draws it liftHeight high, and for liftPair the rope
// up to the pulleys at top. A pair with a broken rope is two falling lifts.
type lift struct {
	kind         liftKind
	x, y, w      int
	vx, vy       int
	homeX, homeY int
	distance     int // Subs, for vertical and horizontal.
	other        int // Pairs: offset of the other half in the slice.
	top          int // Pairs: height of the pulleys.
	dir          int // Vertical and horizontal: 1 to the far end, -1 back.
	falling      bool
	gone         bool
}

// newLifts returns the lifts of a line of the level file.
func (w *world) newLifts(d liftDef) []lift {
	width := d.width * tileSize
	if w.quest == 2 {
		width = width * quest2LiftNum / quest2LiftDen
	}
	l := lift{kind: d.kind, x: d.at.col * tileSize, y: d.at.row * tileSize, w: width,
		distance: d.distance * tileSize, top: d.top * tileSize, dir: 1}
	l.homeX, l.homeY = l.x, l.y
	if d.kind != liftPair {
		return []lift{l}
	}
	o := l
	o.x, o.y = d.other.col*tileSize, d.other.row*tileSize
	o.homeX, o.homeY = o.x, o.y
	l.other, o.other = 1, -1
	return []lift{l, o}
}

// over reports whether a body is above the width of a lift.
func (l *lift) over(b *body) bool { return !l.gone && b.x < l.x+l.w && l.x < b.x+b.w }

// holds reports whether the feet of a body are on the lift.
func (l *lift) holds(b *body) bool { return l.over(b) && b.y == l.y }

// onLiftTop reports whether a body stands on some lift. Enemies that only move
// on solid ground can ask it.
func (w *world) onLiftTop(b *body) bool {
	for i := range w.here().lifts {
		if w.here().lifts[i].holds(b) {
			return true
		}
	}
	return false
}

// rides reports whether an enemy can stand on a lift.
func rides(e *enemy) bool {
	switch e.state {
	case stateShell, stateKicked:
		return true
	case stateAsleep, stateWalking:
		return e.info().walks || e.kind == enemyTinker
	}
	return false
}

// catches reports whether a body that doesn't fly up has reached the surface of
// a lift: it stands on it, or it fell through it in its last move.
func (l *lift) catches(b *body) bool {
	return l.over(b) && b.vy >= 0 && b.y >= l.y && b.y-b.vy <= l.y+max(-l.vy, 0)
}

// load counts what stands on a lift: the player, awake enemies and items.
func (w *world) load(i int) int {
	a, n := w.here(), 0
	l := &a.lifts[i]
	if w.p.onGround && w.p.lift == i+1 && l.holds(&w.p.body) {
		n++
	}
	for j := range a.enemies {
		if e := &a.enemies[j]; e.state != stateAsleep && rides(e) && l.holds(&e.body) {
			n++
		}
	}
	for j := range a.items {
		if it := &a.items[j]; it.emerge == 0 && it.kind != itemTinder && l.holds(&it.body) {
			n++
		}
	}
	return n
}

// easedStep is the way of a lift between two ends in one tick, slower near both.
func easedStep(pos, length, dir int) int {
	speed := min(liftSpeed, liftSlowest+max(min(pos, length-pos), 0)/liftEase)
	if dir > 0 {
		return min(speed, length-pos)
	}
	return -min(speed, pos)
}

// updateLift moves a lift. wrapped is true if it left the area and came back at
// the other side, so that it takes nobody along.
func (w *world) updateLift(i int) (wrapped bool) {
	a := w.here()
	l := &a.lifts[i]
	if l.gone {
		return false
	}
	const low, high = -liftHeight, rows*tileSize + liftHeight
	switch l.kind {
	case liftVertical, liftHorizontal:
		pos, home := &l.y, l.homeY
		if l.kind == liftHorizontal {
			pos, home = &l.x, l.homeX
		}
		way, length := sign(l.distance), abs(l.distance)
		if length == 0 {
			return false
		}
		done := (*pos - home) * way
		step := easedStep(done, length, l.dir) * way
		*pos += step
		if done := (*pos - home) * way; done >= length {
			l.dir = -1
		} else if done <= 0 {
			l.dir = 1
		}
		if l.kind == liftHorizontal {
			l.vx = step
		} else {
			l.vy = step
		}
	case liftUp:
		l.vy = -liftSpeed
		if l.y += l.vy; l.y <= low {
			l.y += high - low
			return true
		}
	case liftDown:
		l.vy = liftSpeed
		if l.y += l.vy; l.y >= high {
			l.y -= high - low
			return true
		}
	case liftFalling:
		if !l.falling && w.load(i) > 0 {
			l.falling = true
			w.emit(evLiftFall, l.x+l.w/2, l.y, 0, 0)
		}
		if l.falling {
			l.vy = min(l.vy+liftFallAccel, liftFallMax)
			if l.y += l.vy; l.y >= high {
				l.gone, l.vy = true, 0
			}
		}
	case liftPair:
		if l.other > 0 {
			w.weighPair(i)
		}
		if l.kind == liftPair {
			l.y += l.vy
		}
	}
	return false
}

// weighPair sets the speed of both lifts on a rope: the one with more on it
// goes down. The rope breaks when one of them is at the pulleys.
func (w *world) weighPair(i int) {
	a := w.here()
	l, o := &a.lifts[i], &a.lifts[i+a.lifts[i].other]
	target := sign(w.load(i)-w.load(i+l.other)) * liftPairMax
	if l.vy < target {
		l.vy = min(l.vy+liftPairAccel, target)
	} else {
		l.vy = max(l.vy-liftPairAccel, target)
	}
	o.vy = -l.vy
	high := l
	if o.y+o.vy < l.y+l.vy {
		high = o
	}
	if high.y+high.vy > high.top {
		return
	}
	for _, h := range []*lift{l, o} {
		h.kind, h.falling, h.vy = liftFalling, true, max(h.vy, 0)
	}
	x, y := high.x+high.w/2, high.y
	w.emit(evRopeBreak, x, y, 0, 0)
	w.addPoints(liftRopePoints, x, y)
}

// updateLifts moves the lifts. Whoever stands on one moves with it in the same
// tick. It also lets a vine grow.
func (w *world) updateLifts() {
	w.updateVineGrowth()
	a := w.here()
	for i := range a.lifts {
		old := a.lifts[i]
		if w.updateLift(i) {
			if w.p.lift == i+1 {
				w.p.lift = 0
			}
			continue
		}
		l := &a.lifts[i]
		dx, dy := l.x-old.x, l.y-old.y
		if w.p.onGround && w.p.lift == i+1 && old.holds(&w.p.body) {
			w.carry(dx, dy)
		}
		for j := range a.enemies {
			if e := &a.enemies[j]; rides(e) && old.catches(&e.body) && w.ride(&e.body, dx, l.y) {
				w.turnAtLiftEdge(e, l)
			}
		}
		for j := range a.items {
			it := &a.items[j]
			if it.emerge > 0 || it.kind == itemTinder || !old.catches(&it.body) {
				continue
			}
			if w.ride(&it.body, dx, l.y) && it.kind == itemComet {
				it.vy = -cometHopSpeed
			}
		}
	}
	// A lift can carry the player out at the bottom.
	if w.p.y-w.p.h >= rows*tileSize && !w.fellOut() {
		w.die(deathPit)
	}
}

// ride puts a body onto the new surface of its lift, unless a tile is in the way.
func (w *world) ride(b *body, dx, y int) bool {
	a := w.here()
	if a.solidIn(b.x, y, b.w, b.h) {
		return false
	}
	b.y, b.vy = y, 0
	if !a.solidIn(b.x+dx, b.y, b.w, b.h) {
		b.x += dx
	}
	return true
}

// turnAtLiftEdge turns a walker that turns at edges before it leaves its lift.
func (w *world) turnAtLiftEdge(e *enemy, l *lift) {
	if e.state != stateWalking || !e.info().stopsEdge || w.here().supported(&e.body) {
		return
	}
	speed := w.speed(enemySpeed)
	if e.dir < 0 && e.x-speed < l.x || e.dir > 0 && e.x+e.w+speed > l.x+l.w {
		e.dir = -e.dir
	}
}

// carry moves the player with their lift. It never moves them into a tile.
func (w *world) carry(dx, dy int) {
	p, a := &w.p, w.here()
	// A lift that goes down leaves a player who also stands on a tile.
	if dy > 0 && a.supported(&p.body) {
		p.lift = 0
		return
	}
	if !a.solidIn(p.x+dx, p.y, p.w, p.h) && p.x+dx >= w.scroll {
		p.x += dx
	}
	switch {
	case !a.solidIn(p.x, p.y+dy, p.w, p.h):
		p.y += dy
	case dy > 0:
		p.y, p.lift = (p.y+dy)>>16<<16, 0 // Onto the tile.
	default:
		p.lift = 0 // A ceiling: the lift goes on without the player.
	}
}

// onLift reports whether the player stands on a lift, which may be another one
// than before.
func (w *world) onLift() bool {
	a := w.here()
	if i := w.p.lift - 1; i >= 0 && a.lifts[i].holds(&w.p.body) {
		return true
	}
	for i := range a.lifts {
		if a.lifts[i].holds(&w.p.body) {
			w.p.lift = i + 1
			return true
		}
	}
	return false
}

// landOnLift puts a falling player onto a lift that their feet cross. It is
// called before the move, so a lift that has moved up a little in the last tick
// still counts. A lift inside of a tile catches nobody.
func (w *world) landOnLift() bool {
	p, a := &w.p, w.here()
	best := -1
	for i := range a.lifts {
		l := &a.lifts[i]
		if !l.over(&p.body) || p.y > l.y+max(-l.vy, 0) || p.y+p.vy < l.y || a.solidIn(p.x, l.y, p.w, p.h) {
			continue
		}
		if best < 0 || l.y < a.lifts[best].y {
			best = i
		}
	}
	if best < 0 {
		return false
	}
	p.y, p.vy, p.lift = a.lifts[best].y, 0, best+1
	return true
}
