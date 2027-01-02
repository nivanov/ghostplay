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
// A lift is not solid: one can only stand on it.
type lift struct {
	kind         liftKind
	x, y, w      int
	vx, vy       int
	homeX, homeY int
	distance     int // Subs, for vertical and horizontal.
	other        int // Pairs: offset of the other half in the slice.
	top          int // Pairs: height of the pulleys.
	timer        int
	gone         bool
}

// newLifts returns the lifts of a line of the level file.
func (w *world) newLifts(d liftDef) []lift {
	width := d.width * tileSize
	if w.quest == 2 {
		width = width * quest2LiftNum / quest2LiftDen
	}
	l := lift{kind: d.kind, x: d.at.col * tileSize, y: d.at.row * tileSize, w: width,
		distance: d.distance * tileSize, top: d.top * tileSize}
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

// updateLift moves a lift and returns how far it went. Stub: lifts stand still.
func (w *world) updateLift(i int) (dx, dy int) { return 0, 0 }

// updateLifts moves the lifts. A player on a lift moves with it in the same
// tick.
func (w *world) updateLifts() {
	a := w.here()
	for i := range a.lifts {
		dx, dy := w.updateLift(i)
		if w.p.lift == i+1 {
			w.carry(dx, dy)
		}
	}
}

// carry moves the player with a lift, unless a tile is in the way.
func (w *world) carry(dx, dy int) {
	p, a := &w.p, w.here()
	if !a.solidIn(p.x+dx, p.y, p.w, p.h) && p.x+dx >= w.scroll {
		p.x += dx
	}
	if !a.solidIn(p.x, p.y+dy, p.w, p.h) {
		p.y += dy
	} else {
		p.lift = 0
	}
}

// over reports whether the player is above the width of a lift.
func (l *lift) over(p *player) bool { return !l.gone && p.x < l.x+l.w && l.x < p.x+p.w }

// onLift reports whether the player still stands on their lift.
func (w *world) onLift() bool {
	if w.p.lift == 0 {
		return false
	}
	l := &w.here().lifts[w.p.lift-1]
	return l.over(&w.p) && w.p.y == l.y
}

// landOnLift puts a falling player onto a lift that their feet cross. It is
// called before the move, so a lift that has moved up a little in the last tick
// still counts.
func (w *world) landOnLift() bool {
	p, a := &w.p, w.here()
	for i := range a.lifts {
		l := &a.lifts[i]
		if !l.over(p) || p.y > l.y+max(-l.vy, 0) || p.y+p.vy < l.y {
			continue
		}
		p.y, p.vy, p.lift = l.y, 0, i+1
		return true
	}
	return false
}
